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
		both, _, err := render(t, font, tex, os.Getenv("LAYOUT_DISPLAY") != "")
		mml, svg, _ := strings.Cut(both, "\x00")
		if err != nil {
			svg = "<span class=n>" + err.Error() + "</span>"
		}
		fmt.Fprintf(&b, "<tr><td>%s</td><td>%s</td><td class=n>%s</td></tr>\n", mml, svg, strings.ReplaceAll(tex, "<", "&lt;"))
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
		if !strings.Contains(" xmlns width height viewBox fill overflow style ", " "+a+" ") {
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
	root0, _ := mathml.Parse(`<math><mi>x</mi><menclose notation="box"><mi>y</mi></menclose></math>`)
	_, err := Layout(root0, font)
	e, ok := err.(*Error)
	if !ok || e.Code != ErrUnsupportedElement || e.Line != 1 || e.Column != 17 {
		t.Errorf("menclose: %v", err)
	}
	root, _ := mathml.Parse(`<math><mi mathvariant="looped">x</mi></math>`)
	if _, err := Layout(root, font); err == nil || err.(*Error).Code != ErrUnsupportedAttribute {
		t.Errorf("mathvariant looped: %v", err)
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

// extents zwraca górną i dolną krawędź rysunku całego wzoru (z zarysów glifów i prostokątów).
func extents(t testing.TB, font *opentype.Font, r *Result) (top, bottom float64) {
	t.Helper()
	first := true
	for _, it := range r.Items {
		hi, lo := it.Y+it.H, it.Y
		if !it.Rect {
			o, err := font.Outline(it.Glyph)
			if err != nil {
				t.Fatal(err)
			}
			if o.Empty {
				continue
			}
			hi, lo = it.Y+o.YMax/1000*it.Scale, it.Y+o.YMin/1000*it.Scale
		}
		if first || hi > top {
			top = hi
		}
		if first || lo < bottom {
			bottom = lo
		}
		first = false
	}
	return top, bottom
}

// REQ: LAY-006
// REQ: LAY-019
// Nawias rozciągany obejmuje treść i jest symetryczny względem osi wzoru; rośnie przez warianty,
// a potem przez złożenie z części, które pokrywa dowolną wysokość.
func TestStretchyDelimiters(t *testing.T) {
	font := stix(t)
	axis := float64(font.Math.Constant(opentype.AxisHeight)) / 1000
	for _, tex := range []string{
		`\left( x \right)`,
		`\left( \frac{a}{b} \right)`,
		`\left( \dfrac{\dfrac{a}{b}}{\dfrac{c}{d}} \right)`,
		`\left[ \dfrac{\dfrac{\dfrac{a}{b}}{c}}{\dfrac{\dfrac{d}{e}}{\dfrac{f}{g}}} \right]`,
	} {
		_, whole, err := render(t, font, tex, true)
		if err != nil {
			t.Fatalf("%s: %v", tex, err)
		}
		_, inner, err := render(t, font, tex[strings.Index(tex, " ")+1:strings.LastIndex(tex, ` \right`)], true)
		if err != nil {
			t.Fatal(err)
		}
		// lewy ogranicznik to pierwsze glify wzoru; obejmuje treść z tolerancją TeX-a (reguła 19
		// dodatku G: co najmniej 0,901 potrzebnej wysokości i najwyżej 0,5 em mniej)
		k := (len(whole.Items) - len(inner.Items)) / 2
		top, bottom := extents(t, font, &Result{Items: whole.Items[:k]})
		need := 2 * max(inner.Height-axis, inner.Depth+axis)
		if got := top - bottom; got < max(need*0.901, need-0.5)-0.01 {
			t.Errorf("%s: delimiter %.3f tall for content that needs %.3f", tex, got, need)
		}
		if d := (top - axis) - (-bottom + axis); d > 0.02 || d < -0.02 {
			t.Errorf("%s: not symmetric about the axis: %.3f above, %.3f below", tex, top-axis, -bottom+axis)
		}
		// box zgodny z rysunkiem
		top, bottom = extents(t, font, whole)
		if top > whole.Height+0.01 || -bottom > whole.Depth+0.01 {
			t.Errorf("%s: ink %.3f/%.3f outside the box %.3f/%.3f", tex, top, -bottom, whole.Height, whole.Depth)
		}
	}
	// treść niewiele wyższa od nawiasu (indeks dolny) nie powiększa go: tolerancja TeX-a
	_, sub, _ := render(t, font, `\left( x_i \right)`, false)
	_, par, _ := render(t, font, `\left( x \right)`, false)
	if sub.Items[0].Glyph != par.Items[0].Glyph {
		t.Errorf(`\left( x_i \right) uses a larger parenthesis than \left( x \right)`)
	}
	// stała wielkość: \Big jest wyższe od \big i nie zależy od treści
	_, small, _ := render(t, font, `\big( x`, false)
	_, large, _ := render(t, font, `\Bigg( x`, false)
	if !(large.Height+large.Depth > small.Height+small.Depth+0.5) {
		t.Errorf(`\Bigg( is %.3f tall, \big( is %.3f`, large.Height+large.Depth, small.Height+small.Depth)
	}
	// zwykły nawias nie rośnie
	_, plain, _ := render(t, font, `(\frac{a}{b})`, true)
	_, frac, _ := render(t, font, `\frac{a}{b}`, true)
	if !near(plain.Height, frac.Height) || !near(plain.Depth, frac.Depth) {
		t.Errorf("a plain parenthesis changed the height: %.3f+%.3f and %.3f+%.3f", plain.Height, plain.Depth, frac.Height, frac.Depth)
	}
}

// REQ: LAY-006
// Złożenie z części (MathML Core 5.3.1): rozmiar nie mniejszy od żądanego, zakładki części
// w granicach łączników i nie mniejsze niż najmniejsza zakładka czcionki.
func TestAssembly(t *testing.T) {
	font := stix(t)
	e := &engine{font: font, math: font.Math, ink: map[int][2]float64{}}
	n := &mathml.Node{Name: "mo", Line: 1, Column: 1}
	for _, r := range []rune{'(', '{', '[', '|', 0x221a, 0x222b} {
		con := font.Math.Vertical(font.GlyphID(r))
		if con == nil || con.Assembly == nil {
			continue
		}
		for _, target := range []float64{1000, 2500, 4000, 7777, 20000} {
			a, ok := e.assemble(n, con.Assembly, target)
			if !ok {
				t.Errorf("U+%04X: the assembly is not usable", r)
				break
			}
			if a.size < target-0.5 {
				t.Errorf("U+%04X: size %.1f for target %.0f", r, a.size, target)
			}
			smallest, _ := e.assemble(n, con.Assembly, 0) // złożenie bez części powtarzalnych
			if a.size > max(target, smallest.size)+float64(maxPartAdvance(con.Assembly)) {
				t.Errorf("U+%04X: size %.1f far above the target %.0f", r, a.size, target)
			}
			for i := 1; i < len(a.parts); i++ {
				if a.parts[i].at <= a.parts[i-1].at {
					t.Errorf("U+%04X: parts are not in increasing order", r)
				}
			}
		}
	}
}

func maxPartAdvance(a *opentype.Assembly) int {
	m := 0
	for _, p := range a.Parts {
		if p.FullAdvance > m {
			m = p.FullAdvance
		}
	}
	return m
}

// REQ: LAY-007
// Operator n-arny we wzorze wystawionym jest powiększony co najmniej do DisplayOperatorMinHeight
// i stoi symetrycznie względem osi; w wierszu ma zwykły rozmiar.
func TestLargeOperators(t *testing.T) {
	font := stix(t)
	m := font.Math
	min := float64(m.Constant(opentype.DisplayOperatorMinHeight)) / 1000
	axis := float64(m.Constant(opentype.AxisHeight)) / 1000
	_, inline, _ := render(t, font, `\int x`, false)
	_, display, err := render(t, font, `\int x`, true)
	if err != nil {
		t.Fatal(err)
	}
	if display.Height+display.Depth < min-1e-9 {
		t.Errorf("display integral is %.3f tall, want at least %.3f", display.Height+display.Depth, min)
	}
	if !(inline.Height+inline.Depth < display.Height+display.Depth-0.3) {
		t.Errorf("inline integral %.3f, display %.3f", inline.Height+inline.Depth, display.Height+display.Depth)
	}
	if d := (display.Height - axis) - (display.Depth + axis); d > 0.02 || d < -0.02 {
		t.Errorf("display integral is not centred on the axis: %.3f above, %.3f below", display.Height-axis, display.Depth+axis)
	}
}

// REQ: LAY-008
// Pierwiastek: kreska grubości z czcionki nad treścią, w odstępie co najmniej RadicalVerticalGap,
// znak sięga od kreski do dołu treści; stopień jest pismem mniejszym o dwa stopnie.
func TestRoots(t *testing.T) {
	font := stix(t)
	m := font.Math
	k := func(c opentype.Constant) float64 { return float64(m.Constant(c)) / 1000 }
	for _, tex := range []string{`\sqrt{x}`, `\sqrt{\frac{a}{b}}`, `\sqrt{\dfrac{\dfrac{a}{b}}{\dfrac{c}{d}}}`} {
		_, r, err := render(t, font, tex, false)
		if err != nil {
			t.Fatalf("%s: %v", tex, err)
		}
		_, inner, _ := render(t, font, tex[len(`\sqrt{`):len(tex)-1], false)
		var bar Item
		for _, it := range r.Items {
			if it.Rect && it.Y > bar.Y {
				bar = it
			}
		}
		if !near(bar.H, k(opentype.RadicalRuleThickness)) {
			t.Errorf("%s: bar %.4f thick, want %.4f", tex, bar.H, k(opentype.RadicalRuleThickness))
		}
		if gap := bar.Y - inner.Height; gap < k(opentype.RadicalVerticalGap)-1e-9 {
			t.Errorf("%s: gap under the bar %.4f, want at least %.4f", tex, gap, k(opentype.RadicalVerticalGap))
		}
		if !near(r.Height, bar.Y+bar.H+k(opentype.RadicalExtraAscender)) {
			t.Errorf("%s: height %.4f, bar top %.4f", tex, r.Height, bar.Y+bar.H)
		}
		top, bottom := extents(t, font, r)
		if top > r.Height+0.01 || -bottom > r.Depth+0.01 || -bottom < inner.Depth-0.01 {
			t.Errorf("%s: ink %.3f/%.3f, box %.3f/%.3f, content depth %.3f", tex, top, -bottom, r.Height, r.Depth, inner.Depth)
		}
	}
	_, r, err := render(t, font, `\sqrt[3]{x}`, false)
	if err != nil {
		t.Fatal(err)
	}
	if three := r.Items[0]; !near(three.Scale, k(opentype.ScriptScriptPercentScaleDown)*10) || three.Y <= 0 {
		t.Errorf("index of the root: %+v", three)
	}
}

// REQ: LAY-009
// Dopiski nad i pod: wyśrodkowane, mniejszym pismem, w odstępie od podstawy; we wzorze w wierszu
// granice operatora przechodzą na bok; akcent stoi tuż nad podstawą i nie jest zmniejszany.
func TestUnderOver(t *testing.T) {
	font := stix(t)
	m := font.Math
	k := func(c opentype.Constant) float64 { return float64(m.Constant(c)) / 1000 }
	script := k(opentype.ScriptPercentScaleDown) * 10

	// suma z granicami: we wzorze wystawionym nad i pod znakiem, w wierszu z boku
	_, display, err := render(t, font, `\sum_{i}^{n}`, true)
	if err != nil {
		t.Fatal(err)
	}
	var sum, lower, upper Item
	for _, it := range display.Items {
		switch {
		case it.Scale == 1:
			sum = it
		case it.Y < 0:
			lower = it
		default:
			upper = it
		}
	}
	if !near(lower.Scale, script) || !near(upper.Scale, script) {
		t.Errorf("limits: scales %.3f and %.3f", lower.Scale, upper.Scale)
	}
	so, _ := font.Outline(sum.Glyph)
	lo, _ := font.Outline(lower.Glyph)
	uo, _ := font.Outline(upper.Glyph)
	if gap := sum.Y + so.YMin/1000 - (lower.Y + lo.YMax/1000*script); gap < k(opentype.LowerLimitGapMin)-1e-9 {
		t.Errorf("gap under the sum %.4f, want at least %.4f", gap, k(opentype.LowerLimitGapMin))
	}
	if gap := upper.Y + uo.YMin/1000*script - (sum.Y + so.YMax/1000); gap < k(opentype.UpperLimitGapMin)-1e-9 {
		t.Errorf("gap over the sum %.4f, want at least %.4f", gap, k(opentype.UpperLimitGapMin))
	}
	centre := func(it Item, o *opentype.Outline) float64 { return it.X + (o.XMin+o.XMax)/2000*it.Scale }
	if d := centre(lower, lo) - centre(sum, so); d > 0.08 || d < -0.08 {
		t.Errorf("lower limit is %.3f off the centre of the sum", d)
	}
	_, inline, _ := render(t, font, `\sum_{i}^{n}`, false)
	if !(inline.Width > display.Width+0.2) || !(inline.Height < display.Height-0.3) {
		t.Errorf("inline sum %.3f × %.3f, display %.3f × %.3f", inline.Width, inline.Height, display.Width, display.Height)
	}

	// akcent: ten sam rozmiar pisma, dół akcentu nie niżej niż AccentBaseHeight i nie niżej niż podstawa
	for _, tex := range []string{`\hat{x}`, `\hat{A}`, `\bar{b}`, `\tilde{n}`} {
		_, r, err := render(t, font, tex, false)
		if err != nil {
			t.Fatalf("%s: %v", tex, err)
		}
		base, accent := r.Items[0], r.Items[1]
		bo, _ := font.Outline(base.Glyph)
		ao, _ := font.Outline(accent.Glyph)
		if accent.Scale != 1 {
			t.Errorf("%s: accent scale %.3f", tex, accent.Scale)
		}
		bottom := accent.Y + ao.YMin/1000
		want := max(bo.YMax/1000, k(opentype.AccentBaseHeight))
		if !near(bottom, want) {
			t.Errorf("%s: bottom of the accent at %.4f, want %.4f", tex, bottom, want)
		}
	}
	// dopisek, który nie jest akcentem: mniejsze pismo i odstęp OverbarVerticalGap
	_, r, _ := render(t, font, `\overset{a}{b}`, false)
	if a := r.Items[1]; !near(a.Scale, script) {
		t.Errorf("overset: scale %.3f", a.Scale)
	}
}

// REQ: LAY-010
// Rozciąganie w poziomie: strzałka i klamra rosną do szerokości tego, nad czym albo pod czym stoją.
func TestInlineStretch(t *testing.T) {
	font := stix(t)
	for _, c := range []struct{ wide, narrow string }{
		{`\xrightarrow{abcdefgh}`, `\xrightarrow{a}`},
		{`\overbrace{a+b+c+d+e}`, `\overbrace{a}`},
		{`\underbrace{a+b+c+d+e}`, `\underbrace{a}`},
		{`\widehat{abcdef}`, `\widehat{a}`},
		{`\overrightarrow{ABCDEF}`, `\overrightarrow{A}`},
		{`\overleftrightarrow{ABCDEF}`, `\overleftrightarrow{A}`},
	} {
		_, wide, err := render(t, font, c.wide, false)
		if err != nil {
			t.Fatalf("%s: %v", c.wide, err)
		}
		_, narrow, _ := render(t, font, c.narrow, false)
		if !(wide.Width > narrow.Width+0.5) {
			t.Errorf("%s is %.3f wide, %s is %.3f", c.wide, wide.Width, c.narrow, narrow.Width)
		}
		// rysunek rozciągniętego znaku sięga co najmniej 80% szerokości całości
		left, right := 1e9, -1e9
		for _, it := range wide.Items {
			o, _ := font.Outline(it.Glyph)
			if it.Rect || o.Empty {
				continue
			}
			left, right = min(left, it.X+o.XMin/1000*it.Scale), max(right, it.X+o.XMax/1000*it.Scale)
		}
		if right-left < 0.8*wide.Width {
			t.Errorf("%s: ink spans %.3f of %.3f", c.wide, right-left, wide.Width)
		}
	}
}

// REQ: LAY-011
// Kreska nad wzorem, ramka i skreślenie (stałe wartości style z naszego MathML), element niewidoczny.
func TestDecorations(t *testing.T) {
	font := stix(t)
	_, plain, _ := render(t, font, `\mathrm{\mathrm{AB}}`, false)
	_, over, err := render(t, font, `\overline{\mathrm{AB}}`, false)
	if err != nil {
		t.Fatal(err)
	}
	if !near(over.Width, plain.Width) || !near(over.Height, plain.Height+0.15) {
		t.Errorf("overline: %.3f × %.3f, plain %.3f × %.3f", over.Width, over.Height, plain.Width, plain.Height)
	}
	_, boxed, err := render(t, font, `\boxed{\mathrm{AB}}`, false)
	if err != nil {
		t.Fatal(err)
	}
	rects := 0
	for _, it := range boxed.Items {
		if it.Rect {
			rects++
		}
	}
	if rects != 4 || !near(boxed.Width, plain.Width+0.52) || !near(boxed.Height, plain.Height+0.26) {
		t.Errorf("boxed: %d rules, %.3f × %.3f", rects, boxed.Width, boxed.Height)
	}
	both, cancel, err := render(t, font, `\cancel{\mathrm{AB}}`, false)
	if err != nil {
		t.Fatal(err)
	}
	if last := cancel.Items[len(cancel.Items)-1]; len(last.Poly) != 4 || !near(cancel.Width, plain.Width) {
		t.Errorf("cancel: %+v", last)
	}
	if !strings.Contains(both, `<path d="M`) {
		t.Error("the stroke of cancel is not in the output")
	}
	_, phantom, err := render(t, font, `\phantom{\mathrm{AB}}`, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(phantom.Items) != 0 || !near(phantom.Width, plain.Width) || !near(phantom.Height, plain.Height) {
		t.Errorf("phantom: %d items, %.3f × %.3f", len(phantom.Items), phantom.Width, phantom.Height)
	}
	_, hp, _ := render(t, font, `\hphantom{\mathrm{AB}}`, false)
	_, vp, _ := render(t, font, `\vphantom{\mathrm{AB}}`, false)
	if !near(hp.Width, plain.Width) || hp.Height != 0 || vp.Width != 0 || !near(vp.Height, plain.Height) {
		t.Errorf("hphantom %.3f × %.3f, vphantom %.3f × %.3f", hp.Width, hp.Height, vp.Width, vp.Height)
	}
}

// REQ: LAY-012
// Tabela: kolumny o szerokości najszerszej komórki, wiersze na wspólnej linii bazowej, środek
// tabeli na osi wzoru, wyrównanie i kreski ze stałych wartości style.
func TestTables(t *testing.T) {
	font := stix(t)
	axis := float64(font.Math.Constant(opentype.AxisHeight)) / 1000
	_, r, err := render(t, font, `\begin{matrix} 1 & 222 \\ 33 & 4 \end{matrix}`, true)
	if err != nil {
		t.Fatal(err)
	}
	if d := (r.Height - axis) - (r.Depth + axis); d > 1e-9 || d < -1e-9 {
		t.Errorf("the table is not centred on the axis: %.4f above, %.4f below", r.Height-axis, r.Depth+axis)
	}
	if len(r.Items) != 7 {
		t.Fatalf("%d glyphs, want 7", len(r.Items))
	}
	// wiersze: 1 i 222 na jednej linii bazowej, 33 i 4 na drugiej, niżej
	if !near(r.Items[0].Y, r.Items[1].Y) || !near(r.Items[4].Y, r.Items[6].Y) || !(r.Items[4].Y < r.Items[0].Y-0.5) {
		t.Errorf("baselines: %.3f %.3f %.3f %.3f", r.Items[0].Y, r.Items[1].Y, r.Items[4].Y, r.Items[6].Y)
	}
	// kolumny: środek „1” nad środkiem „33”, środek „222” nad środkiem „4”
	w := func(it Item) float64 { return float64(font.Advance(it.Glyph)) / 1000 }
	if c1, c33 := r.Items[0].X+w(r.Items[0])/2, r.Items[4].X+w(r.Items[4]); !near(c1, c33) {
		t.Errorf("first column: centres %.4f and %.4f", c1, c33)
	}
	if c222, c4 := r.Items[2].X+w(r.Items[2])/2, r.Items[6].X+w(r.Items[6])/2; !near(c222, c4) {
		t.Errorf("second column: centres %.4f and %.4f", c222, c4)
	}
	// wyrównanie do lewej w cases, do prawej i lewej w aligned
	_, r, _ = render(t, font, `\begin{cases} 1 \\ 222 \end{cases}`, true)
	var glyphs []Item
	for _, it := range r.Items {
		if it.Scale == 1 && it.Glyph == font.GlyphID('1') || it.Glyph == font.GlyphID('2') {
			glyphs = append(glyphs, it)
		}
	}
	if len(glyphs) != 4 || !near(glyphs[0].X, glyphs[1].X) {
		t.Errorf("cases: cells are not left-aligned: %+v", glyphs)
	}
	_, r, _ = render(t, font, `\begin{aligned} 1 &= 2 \\ 333 &= 4 \end{aligned}`, true)
	eq := font.GlyphID('=')
	var signs []Item
	for _, it := range r.Items {
		if it.Glyph == eq {
			signs = append(signs, it)
		}
	}
	if len(signs) != 2 || !near(signs[0].X, signs[1].X) {
		t.Errorf("aligned: the equals signs are not aligned: %+v", signs)
	}
	// kreski w array: pionowa i pozioma
	_, r, err = render(t, font, `\begin{array}{r|l} a & b \\ \hline c & d \end{array}`, true)
	if err != nil {
		t.Fatal(err)
	}
	vertical, horizontal := 0, 0
	for _, it := range r.Items {
		if it.Rect && it.H > it.W {
			vertical++
		} else if it.Rect {
			horizontal++
		}
	}
	if vertical != 2 || horizontal != 2 {
		t.Errorf("array: %d vertical and %d horizontal rule pieces, want 2 and 2", vertical, horizontal)
	}
	// nawiasy macierzy obejmują tabelę
	_, p, _ := render(t, font, `\begin{pmatrix} a \\ b \\ c \end{pmatrix}`, true)
	_, m, _ := render(t, font, `\begin{matrix} a \\ b \\ c \end{matrix}`, true)
	if p.Height < m.Height-1e-9 || p.Depth < m.Depth-1e-9 {
		t.Errorf("parentheses %.3f+%.3f do not cover the matrix %.3f+%.3f", p.Height, p.Depth, m.Height, m.Depth)
	}
	root, _ := mathml.Parse(`<math><mtable><mtd><mi>x</mi></mtd></mtable></math>`)
	if _, err := Layout(root, font); err == nil || err.(*Error).Code != ErrInvalidStructure {
		t.Errorf("mtd directly in mtable: %v", err)
	}
	root, _ = mathml.Parse(`<math><mtable><mtr><mtd style="color:red"><mi>x</mi></mtd></mtr></mtable></math>`)
	if _, err := Layout(root, font); err == nil || err.(*Error).Code != ErrUnsupportedAttribute {
		t.Errorf("unknown style on mtd: %v", err)
	}
}

// REQ: LAY-013
// Indeksy przed podstawą: dosunięte do niej prawą krawędzią, na tych samych wysokościach co indeksy
// za podstawą; sam odstęp ujemny nie daje ujemnej szerokości.
func TestPrescripts(t *testing.T) {
	font := stix(t)
	_, r, err := render(t, font, `\prescript{14}{6}{C}`, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Items) != 4 {
		t.Fatalf("items: %+v", r.Items)
	}
	six, one, four, c := r.Items[0], r.Items[1], r.Items[2], r.Items[3]
	w := func(it Item) float64 { return float64(font.Advance(it.Glyph)) / 1000 * it.Scale }
	if !(six.Y < 0 && one.Y > 0 && near(one.Y, four.Y)) {
		t.Errorf("heights: sub %.3f, sup %.3f %.3f", six.Y, one.Y, four.Y)
	}
	if !near(six.X+w(six), four.X+w(four)) || !(c.X >= four.X+w(four)-1e-9) {
		t.Errorf("prescripts are not right-aligned before the base: %.3f, %.3f, base at %.3f", six.X+w(six), four.X+w(four), c.X)
	}
	_, post, _ := render(t, font, `C_6^{14}`, false)
	if !near(post.Items[1].Y, six.Y) || !near(post.Items[2].Y, one.Y) {
		t.Errorf("prescripts at %.3f and %.3f, postscripts at %.3f and %.3f", six.Y, one.Y, post.Items[1].Y, post.Items[2].Y)
	}
	_, neg, err := render(t, font, `\!`, false)
	if err != nil || neg.Width != 0 {
		t.Errorf(`\!: width %v, %v`, neg.Width, err)
	}
	root, _ := mathml.Parse(`<math><mmultiscripts><mi>x</mi><mi>a</mi></mmultiscripts></math>`)
	if _, err := Layout(root, font); err == nil || err.(*Error).Code != ErrInvalidStructure {
		t.Errorf("odd number of scripts: %v", err)
	}
}

func layoutSource(t testing.TB, font *opentype.Font, src string) *Result {
	t.Helper()
	root, err := mathml.Parse(src)
	if err != nil {
		t.Fatalf("%s: %v", src, err)
	}
	r, err := Layout(root, font)
	if err != nil {
		t.Fatalf("%s: %v", src, err)
	}
	return r
}

func sameLayout(a, b *Result) bool {
	if !near(a.Width, b.Width) || !near(a.Height, b.Height) || !near(a.Depth, b.Depth) || len(a.Items) != len(b.Items) {
		return false
	}
	for i := range a.Items {
		x, y := a.Items[i], b.Items[i]
		if x.Glyph != y.Glyph || !near(x.X, y.X) || !near(x.Y, y.Y) || !near(x.Scale, y.Scale) || x.Color != y.Color {
			return false
		}
	}
	return true
}

// REQ: LAY-014
// <semantics> jest składany jak wiersz z pierwszym dzieckiem; adnotacje nie są rysowane, a atrybuty
// bez wpływu na skład (class, id, data-*) są pomijane.
func TestSemanticsAndInertAttributes(t *testing.T) {
	font := stix(t)
	plain := layoutSource(t, font, `<math><mrow><mi>x</mi><mo>+</mo><mn>1</mn></mrow></math>`)
	for _, src := range []string{
		`<math><semantics><mrow><mi>x</mi><mo>+</mo><mn>1</mn></mrow><annotation encoding="application/x-tex">x+1 &amp; y</annotation></semantics></math>`,
		`<math><semantics><mrow><mi>x</mi><mo>+</mo><mn>1</mn></mrow><annotation-xml encoding="MathML-Content"><apply><plus/></apply></annotation-xml></semantics></math>`,
		// adnotacja z HTML: tekst w dowolnych elementach, element w tokenie i nieznana nazwa znaku
		`<math><semantics><mrow><mi>x</mi><mo>+</mo><mn>1</mn></mrow><annotation-xml encoding="text/html"><p title="&copy;">x <b>plus</b> one<br/></p><mi><i>x</i></mi>&hellip;</annotation-xml></semantics></math>`,
		`<math class="a b" id="f1"><mrow data-x="1"><mi class="v">x</mi><mo tabindex="0">+</mo><mn nonce="n">1</mn></mrow></math>`,
	} {
		if got := layoutSource(t, font, src); !sameLayout(plain, got) {
			t.Errorf("%s: layout differs from the plain formula", src)
		}
	}
	// operator w <semantics> zachowuje odstępy operatora ozdobionego
	a := layoutSource(t, font, `<math><mi>a</mi><semantics><mo>=</mo><annotation>=</annotation></semantics><mi>b</mi></math>`)
	b := layoutSource(t, font, `<math><mi>a</mi><mo>=</mo><mi>b</mi></math>`)
	if !sameLayout(a, b) {
		t.Errorf("an operator inside <semantics> lost its spacing: %.3f, want %.3f", a.Width, b.Width)
	}
	for _, src := range []string{`<math><semantics></semantics></math>`, `<math><mi href="x">x</mi></math>`, `<math><mi onclick="x">x</mi></math>`} {
		root, _ := mathml.Parse(src)
		if _, err := Layout(root, font); err == nil {
			t.Errorf("%s: no error", src)
		}
	}
}

// REQ: LAY-015
// mathvariant na elementach tokenów zamienia znaki na ich postać w bloku matematycznym Unicode.
func TestMathVariant(t *testing.T) {
	font := stix(t)
	for _, c := range []struct {
		variant, in string
		want        rune
	}{
		{"bold", "A", 0x1d400}, {"bold", "z", 0x1d433}, {"bold", "7", 0x1d7d5}, {"bold", "α", 0x1d6c2}, {"bold", "Ω", 0x1d6c0},
		{"italic", "h", 0x210e}, {"italic", "x", 0x1d465}, {"bold-italic", "x", 0x1d499}, {"bold-italic", "π", 0x1d745},
		{"double-struck", "R", 0x211d}, {"double-struck", "A", 0x1d538}, {"double-struck", "1", 0x1d7d9},
		{"script", "L", 0x2112}, {"script", "A", 0x1d49c}, {"script", "e", 0x212f}, {"bold-script", "L", 0x1d4db},
		{"fraktur", "g", 0x1d524}, {"fraktur", "H", 0x210c}, {"bold-fraktur", "H", 0x1d573},
		{"sans-serif", "A", 0x1d5a0}, {"bold-sans-serif", "Σ", 0x1d768}, {"sans-serif-italic", "a", 0x1d622},
		{"sans-serif-bold-italic", "α", 0x1d7aa}, {"sans-serif-bold-italic", "ω", 0x1d7c2}, {"monospace", "0", 0x1d7f6}, {"normal", "x", 'x'},
		{"double-struck", "+", '+'},
	} {
		if got := variant([]rune(c.in)[0], c.variant); got != c.want && c.variant != "normal" {
			t.Errorf("variant(%s, %s) = U+%X, want U+%X", c.in, c.variant, got, c.want)
		}
		r := layoutSource(t, font, `<math><mi mathvariant="`+c.variant+`">`+c.in+`</mi></math>`)
		if len(r.Items) != 1 || r.Items[0].Glyph != font.GlyphID(c.want) {
			t.Errorf("<mi mathvariant=%q>%s</mi>: glyph %d, want the glyph of U+%X", c.variant, c.in, r.Items[0].Glyph, c.want)
		}
	}
	// każdy znak tokenu, także w mn, mtext i mo
	r := layoutSource(t, font, `<math><mn mathvariant="bold">12</mn><mtext mathvariant="double-struck">R</mtext><mo mathvariant="bold">+</mo></math>`)
	want := []rune{0x1d7cf, 0x1d7d0, 0x211d, '+'}
	if len(r.Items) != len(want) {
		t.Fatalf("items: %+v", r.Items)
	}
	for i, w := range want {
		if r.Items[i].Glyph != font.GlyphID(w) {
			t.Errorf("item %d: glyph %d, want the glyph of U+%X", i, r.Items[i].Glyph, w)
		}
	}
}

// REQ: LAY-016
// Kolory nazwane CSS i #rgb, względny scriptlevel, zero w dowolnej jednostce, długości w ex.
func TestForeignValues(t *testing.T) {
	font := stix(t)
	for src, want := range map[string]string{
		`<math><mi mathcolor="red">x</mi></math>`:       "#ff0000",
		`<math><mi mathcolor="RoyalBlue">x</mi></math>`: "#4169e1",
		`<math><mi mathcolor="#f80">x</mi></math>`:      "#ff8800",
		`<math><mi mathcolor="#0000FF">x</mi></math>`:   "#0000FF",
	} {
		if r := layoutSource(t, font, src); r.Items[0].Color != want {
			t.Errorf("%s: colour %q, want %q", src, r.Items[0].Color, want)
		}
	}
	for _, src := range []string{`<math><mi mathcolor="OliveGreen">x</mi></math>`, `<math><mi mathcolor="rgb(1,2,3)">x</mi></math>`,
		`<math><mspace width="3px"/></math>`, `<math><mspace width="1pt"/></math>`} {
		root, _ := mathml.Parse(src)
		if _, err := Layout(root, font); err == nil || err.(*Error).Code != ErrUnsupportedAttribute {
			t.Errorf("%s: %v", src, err)
		}
	}
	up := layoutSource(t, font, `<math><msup><mi>x</mi><mstyle scriptlevel="-1"><mi>y</mi></mstyle></msup></math>`)
	down := layoutSource(t, font, `<math><mstyle scriptlevel="+1"><mi>y</mi></mstyle></math>`)
	sup := layoutSource(t, font, `<math><msup><mi>x</mi><mi>y</mi></msup></math>`)
	if !near(up.Items[1].Scale, 1) || !near(down.Items[0].Scale, sup.Items[1].Scale) {
		t.Errorf("relative scriptlevel: scales %.3f and %.3f", up.Items[1].Scale, down.Items[0].Scale)
	}
	if r := layoutSource(t, font, `<math><mstyle scriptlevel="-5"><mi>y</mi></mstyle></math>`); !near(r.Items[0].Scale, 1) {
		t.Errorf("scriptlevel below zero: scale %.3f", r.Items[0].Scale)
	}
	for _, zero := range []string{"0pt", "0px", "0.0cm", "0%"} {
		if r := layoutSource(t, font, `<math><mspace width="`+zero+`"/></math>`); r.Width != 0 {
			t.Errorf("width=%q: %.3f", zero, r.Width)
		}
	}
	ex := layoutSource(t, font, `<math><mspace width="2ex"/></math>`)
	if want := 2 * float64(font.XHeight) / float64(font.UnitsPerEm); !near(ex.Width, want) {
		t.Errorf("2ex: %.4f, want %.4f", ex.Width, want)
	}
}

// REQ: LAY-017
// mpadded przesuwa treść o lspace i voffset bez zmiany własnych wymiarów; <mover> bez atrybutu
// accent bierze go z operatora w dopisku (zapis pandoc).
func TestPaddedOffsetsAndOperatorAccent(t *testing.T) {
	font := stix(t)
	plain := layoutSource(t, font, `<math><mpadded><mi>x</mi></mpadded></math>`)
	moved := layoutSource(t, font, `<math><mpadded lspace="0.5em" voffset="0.25em"><mi>x</mi></mpadded></math>`)
	if !near(moved.Items[0].X, plain.Items[0].X+0.5) || !near(moved.Items[0].Y, plain.Items[0].Y-0.25) {
		t.Errorf("content at %.3f, %.3f; without offsets at %.3f, %.3f", moved.Items[0].X, moved.Items[0].Y, plain.Items[0].X, plain.Items[0].Y)
	}
	if !near(moved.Height, plain.Height) || !near(moved.Depth, plain.Depth) {
		t.Errorf("box changed: %.3f+%.3f, want %.3f+%.3f", moved.Height, moved.Depth, plain.Height, plain.Depth)
	}
	onMover := layoutSource(t, font, `<math><mover accent="true"><mi>x</mi><mo>^</mo></mover></math>`)
	onOperator := layoutSource(t, font, `<math><mover><mi>x</mi><mo accent="true">^</mo></mover></math>`)
	wrapped := layoutSource(t, font, `<math><mover><mi>x</mi><mrow><mo accent="true">^</mo></mrow></mover></math>`)
	none := layoutSource(t, font, `<math><mover><mi>x</mi><mo>^</mo></mover></math>`)
	overridden := layoutSource(t, font, `<math><mover accent="false"><mi>x</mi><mo accent="true">^</mo></mover></math>`)
	if !sameLayout(onMover, onOperator) || !sameLayout(onMover, wrapped) {
		t.Errorf("accent on the operator is not the default of <mover>")
	}
	if sameLayout(onMover, none) || !sameLayout(none, overridden) {
		t.Errorf("accent on <mover> does not override the operator")
	}
}

// REQ: LAY-018
// Atrybuty tabeli z MathML 3: odstępy, wyrównanie kolumn, kreski i ramka.
func TestTableAttributes(t *testing.T) {
	font := stix(t)
	cells := `<mtr><mtd><mi>a</mi></mtd><mtd><mn>100</mn></mtd></mtr><mtr><mtd><mn>100</mn></mtd><mtd><mi>b</mi></mtd></mtr>`
	plain := layoutSource(t, font, `<math><mtable>`+cells+`</mtable></math>`)
	// wartości domyślne MathML 3 dają to samo, co arkusz MathML Core
	same := layoutSource(t, font, `<math><mtable rowspacing="1ex" columnspacing="0.8em" columnalign="center" rowalign="baseline">`+cells+`</mtable></math>`)
	if !sameLayout(plain, same) {
		t.Errorf("the default values of MathML 3 change the table")
	}
	wide := layoutSource(t, font, `<math><mtable columnspacing="2em" rowspacing="0em">`+cells+`</mtable></math>`)
	if !near(wide.Width, plain.Width+1.2) {
		t.Errorf("columnspacing=2em: width %.3f, want %.3f", wide.Width, plain.Width+1.2)
	}
	ex := float64(font.XHeight) / float64(font.UnitsPerEm)
	if !near(wide.Height+wide.Depth, plain.Height+plain.Depth-ex) {
		t.Errorf("rowspacing=0: height %.3f, want %.3f", wide.Height+wide.Depth, plain.Height+plain.Depth-ex)
	}
	// wyrównanie: tabela, wiersz i komórka, w tej kolejności pierwszeństwa
	left := layoutSource(t, font, `<math><mtable columnalign="left right">`+cells+`</mtable></math>`)
	if !(left.Items[0].X < plain.Items[0].X) || !(left.Items[len(left.Items)-1].X > plain.Items[len(plain.Items)-1].X) {
		t.Errorf("columnalign on the table has no effect")
	}
	row := layoutSource(t, font, `<math><mtable columnalign="left"><mtr columnalign="right"><mtd><mi>a</mi></mtd></mtr><mtr><mtd><mn>100</mn></mtd></mtr></mtable></math>`)
	cell := layoutSource(t, font, `<math><mtable columnalign="left"><mtr columnalign="left"><mtd columnalign="right"><mi>a</mi></mtd></mtr><mtr><mtd><mn>100</mn></mtd></mtr></mtable></math>`)
	if !near(row.Items[0].X, cell.Items[0].X) || !(row.Items[0].X > row.Items[1].X) {
		t.Errorf("columnalign on the row or the cell: a at %.3f and %.3f", row.Items[0].X, cell.Items[0].X)
	}
	rects := func(r *Result) (n int) {
		for _, it := range r.Items {
			if it.Rect {
				n++
			}
		}
		return n
	}
	if n := rects(layoutSource(t, font, `<math><mtable columnlines="solid" rowlines="solid">`+cells+`</mtable></math>`)); n != 4 {
		t.Errorf("lines between two rows and two columns: %d rectangles, want 4", n)
	}
	framed := layoutSource(t, font, `<math><mtable frame="solid"><mtr><mtd><mi>a</mi></mtd><mtd><mi>b</mi></mtd></mtr><mtr><mtd><mi>c</mi></mtd></mtr></mtable></math>`)
	if n := rects(framed); n != 8 {
		t.Errorf("frame around a table with a short row: %d rectangles, want 8", n)
	}
	for _, src := range []string{
		`<math><mtable columnlines="dashed">` + cells + `</mtable></math>`,
		`<math><mtable rowalign="top">` + cells + `</mtable></math>`,
		`<math><mtable columnalign="middle">` + cells + `</mtable></math>`,
		`<math><mtable rowspacing="3px">` + cells + `</mtable></math>`,
		`<math><mtable width="100%">` + cells + `</mtable></math>`,
		`<math><mtable equalrows="true">` + cells + `</mtable></math>`,
	} {
		root, _ := mathml.Parse(src)
		if _, err := Layout(root, font); err == nil || err.(*Error).Code != ErrUnsupportedAttribute {
			t.Errorf("%s: %v", src, err)
		}
	}
}
