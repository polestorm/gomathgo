package mathsvg_test

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/polestorm/gomathgo/fonts/stixtwo"
	"github.com/polestorm/gomathgo/formula"
	"github.com/polestorm/gomathgo/mathsvg"
)

var update = flag.Bool("update", false, "przepisz wzorzec testdata/corpus.tsv")

func font(t testing.TB) *mathsvg.Font {
	t.Helper()
	f, err := mathsvg.ParseFont(stixtwo.Data())
	if err != nil {
		t.Fatal(err)
	}
	return f
}

type corpusFile struct {
	name    string
	src     string
	display bool
}

// corpus czyta korpus biblioteki: wiersze zaczynające się od % to nagłówek („% display” oznacza
// wzór wystawiony), reszta to wzór.
func corpus(t testing.TB) []corpusFile {
	t.Helper()
	paths, _ := filepath.Glob("../testdata/corpus/*.tex")
	if len(paths) < 80 {
		t.Fatalf("%d corpus files", len(paths))
	}
	sort.Strings(paths)
	var out []corpusFile
	for _, p := range paths {
		data, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		c := corpusFile{name: strings.TrimSuffix(filepath.Base(p), ".tex")}
		var body []string
		for _, line := range strings.Split(string(data), "\n") {
			if strings.HasPrefix(line, "%") && len(body) == 0 {
				if strings.TrimSpace(strings.TrimPrefix(line, "%")) == "display" {
					c.display = true
				}
				continue
			}
			body = append(body, line)
		}
		c.src = strings.Join(body, "\n")
		out = append(out, c)
	}
	return out
}

// REQ: SVG-003
// Każdy plik korpusu biblioteki daje SVG, a jego skrót i wymiary zgadzają się z zapisanym wzorcem:
// zmiana składu albo zapisu nie przejdzie niezauważona. Po zamierzonej zmianie wzorzec przepisuje
// `go test ./mathsvg -update`, a zmienione wzory trzeba obejrzeć.
func TestCorpusGolden(t *testing.T) {
	f := font(t)
	var b strings.Builder
	b.WriteString("file\tsha256\tbytes\twidth\theight\tdepth\n")
	for _, c := range corpus(t) {
		img, err := mathsvg.FromLaTeX(c.src, f, formula.Options{Display: c.display})
		if err != nil {
			t.Errorf("%s: %v", c.name, err)
			continue
		}
		sum := sha256.Sum256(img.SVG)
		fmt.Fprintf(&b, "%s\t%s\t%d\t%.4f\t%.4f\t%.4f\n", c.name, hex.EncodeToString(sum[:8]), len(img.SVG), img.Width, img.Height, img.Depth)
		if img.Display != c.display {
			t.Errorf("%s: Display = %v", c.name, img.Display)
		}
	}
	const path = "testdata/corpus.tsv"
	if *update {
		if err := os.MkdirAll("testdata", 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(b.String()), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := b.String(); got != string(want) {
		gotLines, wantLines := strings.Split(got, "\n"), strings.Split(string(want), "\n")
		for i := range gotLines {
			if i >= len(wantLines) || gotLines[i] != wantLines[i] {
				t.Errorf("%s differs from the golden file at line %d:\n got  %s\n want %s", path, i+1, gotLines[i], strings.Join(wantLines[min(i, len(wantLines)-1):min(i+1, len(wantLines))], ""))
				break
			}
		}
	}
}

// REQ: SVG-004
func TestFromMathML(t *testing.T) {
	f := font(t)
	img, err := mathsvg.FromMathML([]byte(`<math display="block"><mfrac><mi>a</mi><mn>2</mn></mfrac></math>`), f)
	if err != nil {
		t.Fatal(err)
	}
	if !img.Display || img.Width <= 0 || img.Height <= 0 || img.Depth <= 0 {
		t.Errorf("image: %+v", img)
	}
	svg := string(img.SVG)
	if !strings.HasPrefix(svg, `<svg xmlns="http://www.w3.org/2000/svg" `) || !strings.HasSuffix(svg, "</svg>") || strings.Count(svg, "<rect ") != 1 || strings.Count(svg, "<path ") != 2 {
		t.Errorf("svg: %.200s", svg)
	}
	// wynik z LaTeX-u i z jego MathML jest ten sam
	mml, _ := formula.MathML(`\frac{a}{2}`, formula.Options{Display: true})
	a, err1 := mathsvg.FromMathML(mml, f)
	b, err2 := mathsvg.FromLaTeX(`\frac{a}{2}`, f, formula.Options{Display: true})
	if err1 != nil || err2 != nil || string(a.SVG) != string(b.SVG) || string(a.SVG) != svg {
		t.Errorf("LaTeX and MathML give different results: %v %v", err1, err2)
	}
}

// REQ: SVG-004
// Błędy: z LaTeX-u typu *formula.Error, pozostałe typu *mathsvg.Error z kodem i położeniem.
func TestErrors(t *testing.T) {
	f := font(t)
	_, err := mathsvg.FromLaTeX(`a + \foo`, f, formula.Options{})
	var fe *formula.Error
	if !errors.As(err, &fe) || fe.Code != formula.ErrUnknownCommand || fe.Column != 5 {
		t.Errorf("LaTeX error: %v", err)
	}
	if _, err := mathsvg.FromLaTeX(`\R`, f, formula.Options{Strict: true}); err == nil {
		t.Error("strict mode is not passed on")
	}
	for _, c := range []struct {
		src    string
		code   mathsvg.ErrorCode
		line   int
		column int
	}{
		{`<math><mi>x</mi>`, mathsvg.ErrUnbalancedElement, 1, 1},
		{`<mi>x</mi>`, mathsvg.ErrNotMath, 1, 1},
		{`<math><mi>&foo;</mi></math>`, mathsvg.ErrUnknownEntity, 1, 11},
		{"<math>\n<menclose><mi>x</mi></menclose></math>", mathsvg.ErrUnsupportedElement, 2, 1},
		{`<math><mi mathvariant="looped">x</mi></math>`, mathsvg.ErrUnsupportedAttribute, 1, 7},
		{`<math><mfrac><mi>x</mi></mfrac></math>`, mathsvg.ErrInvalidStructure, 1, 7},
		{`<math><mi>中</mi></math>`, mathsvg.ErrMissingGlyph, 1, 7},
		{`<math><mi a="1" a="2">x</mi></math>`, mathsvg.ErrDuplicateAttribute, 1, 17},
		{`<math>x</math>`, mathsvg.ErrMisplacedText, 1, 7},
		{`<math><mi>x</mi`, mathsvg.ErrMalformedMarkup, 1, 16},
		{"<math>\x01</math>", mathsvg.ErrInvalidCharacter, 1, 7},
		{"<math>" + strings.Repeat("<mrow>", 1100), mathsvg.ErrNestingTooDeep, 1, 6007},
	} {
		img, err := mathsvg.FromMathML([]byte(c.src), f)
		var e *mathsvg.Error
		if !errors.As(err, &e) || img != nil {
			t.Errorf("%.40q: %v", c.src, err)
			continue
		}
		if e.Code != c.code || e.Line != c.line || e.Column != c.column {
			t.Errorf("%.40q: %s at %d:%d, want %s at %d:%d", c.src, e.Code, e.Line, e.Column, c.code, c.line, c.column)
		}
		if !strings.HasPrefix(e.Error(), "mathsvg: ") {
			t.Errorf("message %q", e.Error())
		}
	}
	for _, data := range [][]byte{nil, []byte("not a font"), stixtwo.Data()[:5000]} {
		if _, err := mathsvg.ParseFont(data); err == nil || err.(*mathsvg.Error).Code != mathsvg.ErrInvalidFont {
			t.Errorf("bad font: %v", err)
		}
	}
	if _, err := mathsvg.FromMathML([]byte("<math></math>"), nil); err == nil {
		t.Error("no error without a font")
	}
}

// REQ: SVG-005
// \widetilde rozciąga się we własnym składzie (znak łączący z wariantami w czcionce), choć
// w MathML dla przeglądarek zostaje tylda ASCII.
func TestWideTilde(t *testing.T) {
	f := font(t)
	wide, err := mathsvg.FromLaTeX(`\widetilde{abcdef}`, f, formula.Options{})
	if err != nil {
		t.Fatal(err)
	}
	narrow, _ := mathsvg.FromLaTeX(`\tilde{abcdef}`, f, formula.Options{})
	if string(wide.SVG) == string(narrow.SVG) {
		t.Error(`\widetilde is drawn like \tilde`)
	}
	mml, _ := formula.MathML(`\widetilde{abcdef}`, formula.Options{})
	if !strings.Contains(string(mml), ">~<") {
		t.Errorf("the MathML for browsers changed: %s", mml)
	}
}

// REQ: SVG-002
// Font służy wielu wzorom naraz, a wynik jest powtarzalny.
func TestConcurrentAndDeterministic(t *testing.T) {
	f := font(t)
	const tex = `\sum_{i=1}^n \left( \frac{x_i^2}{\sqrt{1+y}} \right) \begin{pmatrix} a & b \\ c & d \end{pmatrix}`
	first, err := mathsvg.FromLaTeX(tex, f, formula.Options{Display: true})
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for k := 0; k < 20; k++ {
				img, err := mathsvg.FromLaTeX(tex, f, formula.Options{Display: true})
				if err != nil || string(img.SVG) != string(first.SVG) {
					t.Errorf("a different result: %v", err)
					return
				}
			}
		}()
	}
	wg.Wait()
}

func ExampleFromLaTeX() {
	font, err := mathsvg.ParseFont(stixtwo.Data())
	if err != nil {
		fmt.Println(err)
		return
	}
	img, err := mathsvg.FromLaTeX(`\frac{1}{2}`, font, formula.Options{})
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Printf("%.3f em wide, %.3f em above and %.3f em below the baseline\n", img.Width, img.Height, img.Depth)
	fmt.Println(string(img.SVG[:38]))
	// Output:
	// 0.492 em wide, 1.052 em above and 0.585 em below the baseline
	// <svg xmlns="http://www.w3.org/2000/svg
}

// REQ: SVG-001 SVG-004
// Dowolne wejście: błąd albo SVG z dozwolonych elementów, nigdy panika; tekst wejścia nie trafia
// do wyniku.
func FuzzFromLaTeX(f *testing.F) {
	fnt, err := mathsvg.ParseFont(stixtwo.Data())
	if err != nil {
		f.Fatal(err)
	}
	for _, c := range corpus(f) {
		f.Add(c.src, c.display)
	}
	f.Fuzz(func(t *testing.T, src string, display bool) {
		img, err := mathsvg.FromLaTeX(src, fnt, formula.Options{Display: display})
		if err != nil {
			var fe *formula.Error
			var me *mathsvg.Error
			if !errors.As(err, &fe) && !errors.As(err, &me) {
				t.Fatalf("error of type %T: %v", err, err)
			}
			// wzór przyjęty przez zamianę na MathML musi dać się złożyć, chyba że brakuje glifu
			if me != nil && me.Code != mathsvg.ErrMissingGlyph && me.Code != mathsvg.ErrUnsupportedElement {
				t.Fatalf("%q: %v", src, err)
			}
			return
		}
		checkSVG(t, string(img.SVG))
		if img.Width < 0 || img.Width > 1e6 || img.Height+img.Depth < 0 {
			t.Fatalf("%q: size %v × %v + %v", src, img.Width, img.Height, img.Depth)
		}
	})
}

func FuzzFromMathML(f *testing.F) {
	fnt, err := mathsvg.ParseFont(stixtwo.Data())
	if err != nil {
		f.Fatal(err)
	}
	for _, c := range corpus(f) {
		if mml, err := formula.MathML(c.src, formula.Options{Display: c.display}); err == nil {
			f.Add(string(mml))
		}
	}
	f.Fuzz(func(t *testing.T, src string) {
		img, err := mathsvg.FromMathML([]byte(src), fnt)
		if err != nil {
			var me *mathsvg.Error
			if !errors.As(err, &me) {
				t.Fatalf("error of type %T: %v", err, err)
			}
			return
		}
		checkSVG(t, string(img.SVG))
	})
}

// checkSVG sprawdza postać wyniku: jeden element svg, w nim tylko path i rect z dozwolonymi
// atrybutami, wartości z liczb, liter poleceń ścieżki i koloru.
func checkSVG(t *testing.T, svg string) {
	t.Helper()
	body, ok := strings.CutSuffix(svg, "</svg>")
	i := strings.Index(body, ">")
	if !ok || i < 0 || !strings.HasPrefix(body, `<svg xmlns="http://www.w3.org/2000/svg" width="`) {
		t.Fatalf("not one svg element: %.80s", svg)
	}
	for rest := body[i+1:]; rest != ""; {
		end := strings.Index(rest, "/>")
		if !strings.HasPrefix(rest, "<path ") && !strings.HasPrefix(rest, "<rect ") || end < 0 {
			t.Fatalf("unexpected content: %.60s", rest)
		}
		for _, attr := range strings.Split(rest[6:end], `" `) {
			name, value, _ := strings.Cut(attr, `="`)
			if !strings.Contains(" transform fill d x y width height ", " "+name+" ") {
				t.Fatalf("attribute %q", name)
			}
			if strings.Trim(strings.TrimSuffix(value, `"`), "0123456789.- MLCZ#abcdefABCDEF()translate") != "" && !strings.HasPrefix(value, "translate(") {
				t.Fatalf("value of %s: %.60q", name, value)
			}
		}
		rest = rest[end+2:]
	}
}
