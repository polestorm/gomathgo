// Command svglayout measures criterion M8: the size of a formula laid out by the engine of gomathgo
// (the SVG output) against the size headless Chrome gives the same MathML with the same font.
// Method and caveats: docs/methodology.md, "SVG layout". It lives in the main module because it
// uses the layout engine with an option that the public API does not offer (no script forms of
// glyphs, as in Chrome); it needs only the standard library and a Chrome executable.
//
//	go run ./tools/svglayout            # all corpora extracted into out/ by tools/coverage
//	go run ./tools/svglayout -show 40   # also print the LaTeX of the formulas furthest away
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"bufio"
	"flag"
	"math"

	"github.com/polestorm/gomathgo/fonts/stixtwo"
	"github.com/polestorm/gomathgo/formula"
	"github.com/polestorm/gomathgo/internal/layout"
	"github.com/polestorm/gomathgo/internal/mathml"
	"github.com/polestorm/gomathgo/internal/opentype"
)

var (
	chromePath = flag.String("chrome", "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome", "the Chrome or Chromium executable")
	showWorst  = flag.Int("show", 0, "print the LaTeX source of this many formulas furthest away per corpus (local inspection only)")
	root       = flag.String("root", ".", "repository root")
)

const (
	layoutChunk = 1000
	// Wymiary poniżej 8 px porównujemy z 8 px, żeby jeden piksel na małym znaku nie dawał 20%.
	minExtent = 8.0
)

const layoutHead = `<!doctype html><meta charset="utf-8"><style>
body{font-size:20px;width:4000px;margin:0}
math{font-family:"STIX Two Math"}
</style>`

type box struct{ W, H float64 }

// differ: największa względna różnica szerokości albo wysokości.
func differ(a, b box) float64 {
	d := func(x, y float64) float64 { return math.Abs(x-y) / math.Max(math.Max(x, y), minExtent) }
	return math.Max(d(a.W, b.W), d(a.H, b.H))
}

type entry struct {
	Set     string `json:"set"`
	File    string `json:"file"`
	Index   int    `json:"index"`
	Display bool   `json:"display"`
	TeX     string `json:"tex"`
}

func readList(path string) ([]entry, error) {
	fh, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer fh.Close()
	var list []entry
	sc := bufio.NewScanner(fh)
	sc.Buffer(nil, 1<<24)
	for sc.Scan() {
		var e entry
		if err := json.Unmarshal(sc.Bytes(), &e); err != nil {
			return nil, err
		}
		list = append(list, e)
	}
	return list, sc.Err()
}

func ownCorpus() ([]entry, error) {
	paths, err := filepath.Glob("testdata/corpus/*.tex")
	if err != nil {
		return nil, err
	}
	sort.Strings(paths)
	var list []entry
	for _, p := range paths {
		data, err := os.ReadFile(p)
		if err != nil {
			return nil, err
		}
		lines := strings.Split(string(data), "\n")
		display := false
		for len(lines) > 0 && strings.HasPrefix(lines[0], "%") {
			if strings.TrimSpace(lines[0]) == "% display" {
				display = true
			}
			lines = lines[1:]
		}
		list = append(list, entry{Set: "gomathgo", File: filepath.Base(p), Index: 1, Display: display, TeX: strings.Join(lines, "\n")})
	}
	return list, nil
}

func output(name string, args ...string) string {
	out, err := exec.Command(name, args...).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func main() {
	flag.Parse()
	if err := os.Chdir(*root); err != nil {
		fmt.Fprintln(os.Stderr, "svglayout:", err)
		os.Exit(1)
	}
	if *imagesMode {
		if err := svgImages(); err != nil {
			fmt.Fprintln(os.Stderr, "svglayout:", err)
			os.Exit(1)
		}
		return
	}
	if err := svgLayout(); err != nil {
		fmt.Fprintln(os.Stderr, "svglayout:", err)
		os.Exit(1)
	}
}

// svgPixels: rozmiar pisma strony pomiarowej; wymiary SVG w em mnożymy przez tę liczbę.
const svgPixels = 20.0

// Strona mierzy sam element <math> (pudełko treści wzoru), nie wiersz tekstu wokół niego.
const svgScript = `<script>
var out=[];document.querySelectorAll("math").forEach(function(e){var r=e.getBoundingClientRect();
out.push([Math.round(r.width*100)/100,Math.round(r.height*100)/100]);});
document.documentElement.innerHTML="<body><pre id=r>"+JSON.stringify(out)+"</pre></body>";
</script>`

func measureMath(dir string, formulas []string) ([]box, error) {
	var page bytes.Buffer
	page.WriteString(layoutHead)
	for _, f := range formulas {
		// wzór wystawiony mierzymy bez rozciągania na szerokość strony
		page.WriteString(`<div style="width:max-content">`)
		page.WriteString(f)
		page.WriteString("</div>\n")
	}
	page.WriteString(svgScript)
	path := filepath.Join(dir, "svg.html")
	if err := os.WriteFile(path, page.Bytes(), 0o644); err != nil {
		return nil, err
	}
	cmd := exec.Command(*chromePath, "--headless=new", "--disable-gpu", "--no-first-run", "--user-data-dir="+filepath.Join(dir, "profile"), "--dump-dom", "file://"+path)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	dom, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("chrome: %w: %s", err, stderr.String())
	}
	_, rest, ok := bytes.Cut(dom, []byte(`<pre id="r">`))
	if !ok {
		return nil, fmt.Errorf("chrome: no result in the page %s", path)
	}
	data, _, _ := bytes.Cut(rest, []byte("</pre>"))
	var raw [][2]float64
	if err := json.Unmarshal([]byte(html.UnescapeString(string(data))), &raw); err != nil {
		return nil, err
	}
	if len(raw) != len(formulas) {
		return nil, fmt.Errorf("chrome: %d boxes for %d formulas", len(raw), len(formulas))
	}
	boxes := make([]box, len(raw))
	for i, r := range raw {
		boxes[i] = box{r[0], r[1]}
	}
	return boxes, nil
}

type svgRow struct {
	e      entry
	ours   box
	chrome box
	diff   float64
	quirk  bool // wzór zawiera konstrukcję, którą Chrome składa inaczej, niż mówi specyfikacja
}

// Konstrukcje, przy których Chrome 158 odbiega od specyfikacji MathML Core albo od danych czcionki
// (docs/methodology.md, "SVG layout"). Wzory z nimi liczymy osobno, żeby reszta mierzyła nasz skład.
var chromeQuirks = []string{
	`stretchy="true"`, `form="prefix"`, `form="postfix"`, "<msqrt>", "<mroot>", // szerokość znaku rozciąganego
	"<mi>f</mi>",                             // wysokość kursywnego f liczona z glifu prostego
	"<msub><mo", "<msup><mo", "<msubsup><mo", // operator z indeksami: bez odstępów operatora
	"<mo>∑", "<mo>∏", "<mo>∫", "<mo>∮", "<mo>⋃", "<mo>⋂", "<mo>⨁", "<mo>⨂", // duży operator: szerokość jak wyżej
}

func svgLayout() error {
	tmp, err := os.MkdirTemp("", "gomathgo-svg")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	chromeVersion := output(*chromePath, "--version")
	if chromeVersion == "" {
		return fmt.Errorf("no Chrome at %s; pass -chrome", *chromePath)
	}
	font, err := opentype.Parse(stixtwo.Data())
	if err != nil {
		return err
	}
	var report, tsv strings.Builder
	tsv.WriteString("corpus\tset\tfile\tindex\tsha256\tsvg_w\tsvg_h\tchrome_w\tchrome_h\tdifference\n") // tylko wzory bez konstrukcji z listy chromeQuirks
	fmt.Fprintf(&report, "date %s, commit %s, %s, font STIX Two Math, %.0fpx\n", output("date", "-u", "+%Y-%m-%d"), output("git", "rev-parse", "--short", "HEAD"), chromeVersion, svgPixels)
	report.WriteString("the size of a formula laid out by gomathgo in its comparison mode (as Chrome does: no script forms of glyphs, no italic correction, script sizes shrinking below the second level) against the size Chrome gives the <math> element of the same MathML;\n")
	report.WriteString("difference: the larger relative difference of width and height (extents below 8px count as 8px)\n")

	own, err := ownCorpus()
	if err != nil {
		return err
	}
	inputs := []struct {
		name string
		list []entry
	}{{"own", own}}
	for _, name := range []string{"wikipedia-level5", "wikipedia-technology", "wikipedia-physical", "wikipedia", "docx"} {
		path := "out/formulas-" + name + ".jsonl"
		if name == "docx" {
			path = "out/formulas.jsonl"
		}
		list, err := readList(path)
		if err != nil {
			fmt.Fprintf(os.Stderr, "skipping %s: %v\n", name, err)
			continue
		}
		inputs = append(inputs, struct {
			name string
			list []entry
		}{name, list})
	}
	for _, in := range inputs {
		seen := map[string]bool{}
		var rows []svgRow
		var mml []string
		failed := map[string]int{}
		for _, e := range in.list {
			key := fmt.Sprint(e.Display) + e.TeX
			if seen[key] {
				continue
			}
			seen[key] = true
			out, err := formula.MathML(e.TeX, formula.Options{Display: e.Display})
			if err != nil {
				continue
			}
			// Ten sam MathML, który dostaje Chrome, i zwykłe glify w indeksach, jak w Chrome.
			tree, err := mathml.Parse(string(out))
			if err != nil {
				failed[err.Error()]++
				continue
			}
			img, err := layout.LayoutWith(tree, font, layout.Options{LikeChrome: true})
			if err != nil {
				failed[err.Error()]++
				continue
			}
			row := svgRow{e: e, ours: box{img.Width * svgPixels, (img.Height + img.Depth) * svgPixels}}
			for _, q := range chromeQuirks {
				if strings.Contains(string(out), q) {
					row.quirk = true
					break
				}
			}
			rows = append(rows, row)
			mml = append(mml, string(out))
		}
		for start := 0; start < len(rows); start += layoutChunk {
			end := min(start+layoutChunk, len(rows))
			fmt.Fprintf(os.Stderr, "%s: %d of %d\n", in.name, start, len(rows))
			boxes, err := measureMath(tmp, mml[start:end])
			if err != nil {
				return err
			}
			for i, b := range boxes {
				rows[start+i].chrome = b
				rows[start+i].diff = differ(rows[start+i].ours, b)
			}
		}
		limits := []float64{0.01, 0.02, 0.05, 0.10}
		within := make([]int, len(limits))
		plainWithin := make([]int, len(limits))
		plain := 0
		for _, r := range rows {
			if !r.quirk {
				plain++
			}
			for i, l := range limits {
				if r.diff <= l {
					within[i]++
					if !r.quirk {
						plainWithin[i]++
					}
				}
			}
		}
		fmt.Fprintf(&report, "\ncorpus %q: %d distinct formulas converted to MathML, %d typeset as SVG\n", in.name, len(rows)+total(failed), len(rows))
		fmt.Fprintf(&report, "  formulas without the constructs Chrome lays out differently from the specification: %s\n", pct(plain, len(rows)))
		for i, l := range limits {
			fmt.Fprintf(&report, "    of those, within %2.0f%% of Chrome: %s\n", l*100, pct(plainWithin[i], plain))
		}
		fmt.Fprintf(&report, "    of those, further away:         %s\n", pct(plain-plainWithin[len(limits)-1], plain))
		fmt.Fprintln(&report, "  all formulas:")
		for i, l := range limits {
			fmt.Fprintf(&report, "    within %2.0f%% of Chrome: %s\n", l*100, pct(within[i], len(rows)))
		}
		fmt.Fprintf(&report, "    further away:         %s\n", pct(len(rows)-within[len(limits)-1], len(rows)))
		for msg, n := range failed {
			fmt.Fprintf(&report, "  not typeset: %d  %s\n", n, msg)
		}
		sort.SliceStable(rows, func(i, j int) bool { return rows[i].diff > rows[j].diff })
		shown := 0
		for _, r := range rows {
			if r.diff <= 0.05 {
				break
			}
			if r.quirk {
				continue
			}
			h := sha256.Sum256([]byte(r.e.TeX))
			fmt.Fprintf(&tsv, "%s\t%s\t%s\t%d\t%s\t%.2f\t%.2f\t%.2f\t%.2f\t%.3f\n", in.name, r.e.Set, r.e.File, r.e.Index,
				hex.EncodeToString(h[:8]), r.ours.W, r.ours.H, r.chrome.W, r.chrome.H, r.diff)
			if shown++; shown <= *showWorst {
				fmt.Printf("%s %.3f  svg %.1f×%.1f  chrome %.1f×%.1f  %s\n", in.name, r.diff, r.ours.W, r.ours.H, r.chrome.W, r.chrome.H, r.e.TeX)
			}
		}
	}
	fmt.Print(report.String())
	if err := os.WriteFile("docs/results/svg-layout.txt", []byte(report.String()), 0o644); err != nil {
		return err
	}
	return os.WriteFile("docs/results/svg-layout.tsv", []byte(tsv.String()), 0o644)
}

func total(m map[string]int) int {
	n := 0
	for _, v := range m {
		n += v
	}
	return n
}

func pct(n, of int) string {
	if of == 0 {
		return "0"
	}
	return fmt.Sprintf("%d (%.2f%%)", n, 100*float64(n)/float64(of))
}
