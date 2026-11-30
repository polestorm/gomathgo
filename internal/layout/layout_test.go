package layout

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/polestorm/gomathgo/fonts/stixtwo"
	"github.com/polestorm/gomathgo/formula"
	"github.com/polestorm/gomathgo/internal/mathml"
	"github.com/polestorm/gomathgo/internal/opentype"
)

func stix(t testing.TB) *opentype.Font {
	t.Helper()
	f, err := opentype.Parse(stixtwo.Data())
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func render(t testing.TB, font *opentype.Font, tex string, display bool) (string, *Result, error) {
	t.Helper()
	mml, err := formula.MathML(tex, formula.Options{Display: display})
	if err != nil {
		t.Fatalf("%s: %v", tex, err)
	}
	root, err := mathml.Parse(string(mml))
	if err != nil {
		t.Fatalf("%s: %v", tex, err)
	}
	res, err := Layout(root, font)
	if err != nil {
		return string(mml), nil, err
	}
	svg, err := SVG(res, font)
	if err != nil {
		t.Fatal(err)
	}
	return string(mml) + "\x00" + string(svg), res, nil
}

// Pomocniczy zrzut: wzory jako MathML (składa przeglądarka) i jako nasz SVG, obok siebie.
func TestDumpPage(t *testing.T) {
	out := os.Getenv("LAYOUT_DUMP")
	if out == "" {
		t.Skip()
	}
	font := stix(t)
	var b strings.Builder
	b.WriteString(`<!doctype html><meta charset="utf-8"><style>@font-face{font-family:T;src:url(STIX.otf)} body{margin:16px;font:28px T} math{font-family:T} td{padding:6px 24px 6px 0;border-bottom:1px solid #ddd} .n{font:12px monospace;color:#666}</style><table>`)
	for _, tex := range strings.Split(os.Getenv("LAYOUT_FORMULAS"), "\n") {
		if tex == "" {
			continue
		}
		both, _, err := render(t, font, tex, false)
		mml, svg, _ := strings.Cut(both, "\x00")
		if err != nil {
			svg = "<span class=n>" + err.Error() + "</span>"
		}
		fmt.Fprintf(&b, "<tr><td>a%sb</td><td>a%sb</td><td class=n>%s</td></tr>\n", mml, svg, strings.ReplaceAll(tex, "<", "&lt;"))
	}
	b.WriteString("</table>")
	os.WriteFile(out, []byte(b.String()), 0o644)
}

func near(a, b float64) bool { return a-b < 1e-9 && b-a < 1e-9 }

// REQ: LAY-001
// Token: szerokość to szerokość glifu, wysokość i głębokość to granice rysunku; pojedyncza litera
// w <mi> jest kursywą matematyczną.
func TestTokens(t *testing.T) {
	font := stix(t)
	_, r, err := render(t, font, "x", false)
	if err != nil {
		t.Fatal(err)
	}
	g := font.GlyphID(0x1d465) // 𝑥
	o, _ := font.Outline(g)
	if len(r.Items) != 1 || r.Items[0].Glyph != g {
		t.Fatalf("items: %+v, want the glyph of italic x", r.Items)
	}
	// szerokość wiersza obejmuje poprawkę kursywy ostatniego glifu (MathML Core 3.3.1.2)
	want := float64(font.Advance(g)+font.Math.ItalicsCorrection(g)) / 1000
	if !near(r.Width, want) || !near(r.Height, o.YMax/1000) || !near(r.Depth, -o.YMin/1000) {
		t.Errorf("x: %.4f × %.4f + %.4f, want %.4f × %.4f + %.4f", r.Width, r.Height, r.Depth, want, o.YMax/1000, -o.YMin/1000)
	}
	_, r, _ = render(t, font, `\mathrm{x}`, false)
	if r.Items[0].Glyph != font.GlyphID('x') {
		t.Error(`\mathrm{x} is not the upright x`)
	}
	_, r, _ = render(t, font, "12", false)
	if len(r.Items) != 2 || !near(r.Width, float64(font.Advance(font.GlyphID('1'))+font.Advance(font.GlyphID('2')))/1000) {
		t.Errorf("12: %+v", r)
	}
}

// REQ: LAY-002
// Wiersz: operator dostaje odstępy ze słownika; minus bez lewego argumentu nie ma odstępów.
func TestRowSpacing(t *testing.T) {
	font := stix(t)
	width := func(tex string) float64 {
		_, r, err := render(t, font, tex, false)
		if err != nil {
			t.Fatal(err)
		}
		return r.Width
	}
	adv := func(r rune) float64 { return float64(font.Advance(font.GlyphID(r))) / 1000 }
	if got, want := width("1+2"), adv('1')+adv('+')+adv('2')+2*4.0/18; !near(got, want) {
		t.Errorf("1+2 is %.4f wide, want %.4f", got, want)
	}
	if got, want := width("1=2"), adv('1')+adv('=')+adv('2')+2*5.0/18; !near(got, want) {
		t.Errorf("1=2 is %.4f wide, want %.4f", got, want)
	}
	if got, want := width("-1"), adv('−')+adv('1'); !near(got, want) {
		t.Errorf("-1 is %.4f wide, want %.4f", got, want)
	}
	if got, want := width(`1\,2`), adv('1')+adv('2')+0.1667; !near(got, want) {
		t.Errorf(`1\,2 is %.4f wide, want %.4f`, got, want)
	}
	if got, want := width(`1\!2`), adv('1')+adv('2')-0.1667; !near(got, want) {
		t.Errorf(`1\!2 is %.4f wide, want %.4f`, got, want)
	}
}

// REQ: LAY-003
// Indeksy: mniejsze pismo według stałych czcionki, przesunięcia nie mniejsze niż stałe, odstęp
// między indeksem górnym a dolnym nie mniejszy niż SubSuperscriptGapMin.
func TestScripts(t *testing.T) {
	font := stix(t)
	m := font.Math
	k := func(c opentype.Constant) float64 { return float64(m.Constant(c)) / 1000 }
	_, r, err := render(t, font, "x^2", false)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Items) != 2 {
		t.Fatalf("x^2: %+v", r.Items)
	}
	two := r.Items[1]
	if !near(two.Scale, k(opentype.ScriptPercentScaleDown)*10) || two.Y < k(opentype.SuperscriptShiftUp)-1e-9 {
		t.Errorf("superscript: scale %.3f, shift %.3f", two.Scale, two.Y)
	}
	_, r, _ = render(t, font, "x_2", false)
	if two = r.Items[1]; two.Y > -k(opentype.SubscriptShiftDown)+1e-9 {
		t.Errorf("subscript shift %.3f", two.Y)
	}
	_, r, _ = render(t, font, "x_2^3", false)
	sub, sup := r.Items[1], r.Items[2]
	g2, _ := font.Outline(sub.Glyph)
	g3, _ := font.Outline(sup.Glyph)
	gap := (sup.Y + g3.YMin/1000*sup.Scale) - (sub.Y + g2.YMax/1000*sub.Scale)
	if gap < k(opentype.SubSuperscriptGapMin)-1e-9 {
		t.Errorf("gap between the scripts is %.4f, want at least %.4f", gap, k(opentype.SubSuperscriptGapMin))
	}
	_, r, _ = render(t, font, "x^{y^z}", false)
	if z := r.Items[2]; !near(z.Scale, k(opentype.ScriptScriptPercentScaleDown)*10) {
		t.Errorf("second-level script scale %.3f", z.Scale)
	}
	// indeks górny w indeksie dolnym stoi niżej (styl ścieśniony)
	_, a, _ := render(t, font, "x^2", false)
	_, b, _ := render(t, font, "y_{x^2}", false)
	if !(b.Items[2].Y-b.Items[1].Y < a.Items[1].Y*a.Items[1].Scale+1e-9) && m.Constant(opentype.SuperscriptShiftUpCramped) < m.Constant(opentype.SuperscriptShiftUp) {
		t.Errorf("superscript in a subscript is not lower: %.4f and %.4f", b.Items[2].Y-b.Items[1].Y, a.Items[1].Y)
	}
}

// REQ: SVG-001 SVG-002
// Zapis SVG: tylko elementy i atrybuty ze stałej listy, bez tekstu z wejścia; ten sam wynik
// przy każdym przebiegu.
func TestSVGOutput(t *testing.T) {
	font := stix(t)
	for _, tex := range []string{"x", "a+b=c", `x_i^2 + \textcolor{red}{y}`, `\text{<a href="x">} \& x`, `f'(x) \le \Gamma`} {
		both, _, err := render(t, font, tex, true)
		if err != nil {
			t.Errorf("%s: %v", tex, err)
			continue
		}
		_, svg, _ := strings.Cut(both, "\x00")
		again, _, _ := render(t, font, tex, true)
		if again != both {
			t.Errorf("%s: the output differs between runs", tex)
		}
		root, err := mathmlParseSVG(svg)
		if err != nil {
			t.Errorf("%s: %v\n%s", tex, err, svg)
			continue
		}
		if !strings.HasPrefix(svg, `<svg xmlns="http://www.w3.org/2000/svg" width="`) {
			t.Errorf("%s: start of the output: %.80s", tex, svg)
		}
		for _, p := range root {
			allowed := map[string]string{"path": " transform fill d ", "rect": " x y width height fill "}[p.name]
			if allowed == "" {
				t.Errorf("%s: element <%s>", tex, p.name)
			}
			for _, a := range p.attrs {
				if !strings.Contains(allowed, " "+a+" ") {
					t.Errorf("%s: attribute %s on <%s>", tex, a, p.name)
				}
			}
		}
	}
	both, _, _ := render(t, font, `\textcolor{red}{y}`, false)
	if !strings.Contains(both, `fill="#ff0000"`) {
		t.Error("the colour is not in the output")
	}
}

type svgElement struct {
	name  string
	attrs []string
}

// mathmlParseSVG czyta wynik prostym skanerem: elementy wewnątrz <svg> i nazwy ich atrybutów.
// Wynik nie może zawierać tekstu ani zagnieżdżeń.
func mathmlParseSVG(svg string) ([]svgElement, error) {
	body, ok := strings.CutSuffix(svg, "</svg>")
	i := strings.Index(body, ">")
	if !ok || i < 0 {
		return nil, fmt.Errorf("not an svg element")
	}
	head := body[:i]
	for _, a := range attrNames(head[len("<svg"):]) {
		if !strings.Contains(" xmlns width height viewBox overflow style ", " "+a+" ") {
			return nil, fmt.Errorf("attribute %s on <svg>", a)
		}
	}
	var out []svgElement
	for rest := body[i+1:]; rest != ""; {
		end := strings.Index(rest, "/>")
		if !strings.HasPrefix(rest, "<") || end < 0 {
			return nil, fmt.Errorf("text or an open element in the output: %.40s", rest)
		}
		tag := rest[1:end]
		name, attrs, _ := strings.Cut(tag, " ")
		if strings.ContainsAny(tag, "<>") {
			return nil, fmt.Errorf("nested markup: %.40s", tag)
		}
		out = append(out, svgElement{name, attrNames(" " + attrs)})
		rest = rest[end+2:]
	}
	return out, nil
}

func attrNames(s string) []string {
	var names []string
	for _, part := range strings.Split(s, `" `) {
		if name, _, ok := strings.Cut(strings.TrimSpace(part), "="); ok {
			names = append(names, name)
		}
	}
	return names
}

// REQ: LAY-004
// Element, którego skład jeszcze nie umie, daje błąd z kodem i położeniem, nie wynik przybliżony.
func TestUnsupported(t *testing.T) {
	font := stix(t)
	_, _, err := render(t, font, `\sqrt{a}`, false)
	e, ok := err.(*Error)
	if !ok || e.Code != ErrUnsupportedElement || e.Line != 1 || e.Column < 2 {
		t.Errorf("root: %v", err)
	}
	root, _ := mathml.Parse(`<math><mi mathvariant="bold">x</mi></math>`)
	if _, err := Layout(root, font); err == nil || err.(*Error).Code != ErrUnsupportedAttribute {
		t.Errorf("mathvariant bold: %v", err)
	}
	root, _ = mathml.Parse(`<math><msup><mi>x</mi></msup></math>`)
	if _, err := Layout(root, font); err == nil || err.(*Error).Code != ErrInvalidStructure {
		t.Errorf("msup with one child: %v", err)
	}
	root, _ = mathml.Parse(`<math><mi>中</mi></math>`)
	if _, err := Layout(root, font); err == nil || err.(*Error).Code != ErrMissingGlyph {
		t.Errorf("missing glyph: %v", err)
	}
	root, _ = mathml.Parse(`<math><mspace width="3px"/></math>`)
	if _, err := Layout(root, font); err == nil || err.(*Error).Code != ErrUnsupportedAttribute {
		t.Errorf("width in px: %v", err)
	}
	if _, err := Layout(root, nil); err == nil || err.(*Error).Code != ErrFont {
		t.Errorf("no font: %v", err)
	}
}

// REQ: LAY-005
// Ułamek: kreska na osi wzoru o grubości z czcionki, licznik i mianownik wyśrodkowane i odsunięte
// od kreski co najmniej o odstęp z czcionki; we wzorze wystawionym pismo zostaje, w wierszu maleje.
func TestFraction(t *testing.T) {
	font := stix(t)
	m := font.Math
	k := func(c opentype.Constant) float64 { return float64(m.Constant(c)) / 1000 }
	for _, display := range []bool{false, true} {
		_, r, err := render(t, font, `\frac{1}{23}`, display)
		if err != nil {
			t.Fatal(err)
		}
		var bar Item
		var glyphs []Item
		for _, it := range r.Items {
			if it.Rect {
				bar = it
			} else {
				glyphs = append(glyphs, it)
			}
		}
		scale := 1.0
		gapNum, gapDen := k(opentype.FractionNumDisplayStyleGapMin), k(opentype.FractionDenomDisplayStyleGapMin)
		if !display {
			scale = k(opentype.ScriptPercentScaleDown) * 10
			gapNum, gapDen = k(opentype.FractionNumeratorGapMin), k(opentype.FractionDenominatorGapMin)
		}
		if len(glyphs) != 3 || !near(glyphs[0].Scale, scale) {
			t.Fatalf("display %v: glyphs %+v", display, glyphs)
		}
		if !near(bar.H, k(opentype.FractionRuleThickness)) || !near(bar.Y+bar.H/2, k(opentype.AxisHeight)) {
			t.Errorf("display %v: bar %+v", display, bar)
		}
		one, _ := font.Outline(glyphs[0].Glyph)
		two, _ := font.Outline(glyphs[1].Glyph)
		if gap := glyphs[0].Y + one.YMin/1000*scale - (bar.Y + bar.H); gap < gapNum-1e-9 {
			t.Errorf("display %v: gap above the bar %.4f, want at least %.4f", display, gap, gapNum)
		}
		if gap := bar.Y - (glyphs[1].Y + two.YMax/1000*scale); gap < gapDen-1e-9 {
			t.Errorf("display %v: gap below the bar %.4f, want at least %.4f", display, gap, gapDen)
		}
		// licznik wyśrodkowany nad mianownikiem
		w1 := float64(font.Advance(glyphs[0].Glyph)) / 1000 * scale
		w23 := float64(font.Advance(glyphs[1].Glyph)+font.Advance(glyphs[2].Glyph)) / 1000 * scale
		if !near(glyphs[0].X+w1/2, glyphs[1].X+w23/2) || !near(bar.W, w23) {
			t.Errorf("display %v: numerator at %.4f, denominator at %.4f, bar %.4f wide", display, glyphs[0].X+w1/2, glyphs[1].X+w23/2, bar.W)
		}
	}
	// symbol Newtona nie ma kreski
	root, _ := mathml.Parse(`<math><mfrac linethickness="0"><mi>n</mi><mi>k</mi></mfrac></math>`)
	r, err := Layout(root, font)
	if err != nil {
		t.Fatal(err)
	}
	for _, it := range r.Items {
		if it.Rect {
			t.Error("a fraction with linethickness 0 has a bar")
		}
	}
}
