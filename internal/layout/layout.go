// Pakiet layout składa drzewo MathML Core w pudełka z glifami na miejscach, według algorytmów ze
// specyfikacji MathML Core (rozdział 3) i stałych z tabeli OpenType MATH czcionki. Wynik nie zależy
// od sposobu zapisu: to lista „glif w miejscu” i „prostokąt w miejscu” z wymiarami całości.
package layout

import (
	"strconv"
	"strings"

	"github.com/polestorm/gomathgo/internal/mathml"
	"github.com/polestorm/gomathgo/internal/opentype"
)

// Item to jeden element rysunku. Współrzędne są w em pisma podstawowego; oś y rośnie w górę,
// a (0, 0) to lewy koniec linii bazowej wzoru.
type Item struct {
	Glyph int     // numer glifu; dla prostokąta bez znaczenia
	X, Y  float64 // początek glifu na linii bazowej albo lewy dolny róg prostokąta
	Scale float64 // rozmiar glifu względem pisma podstawowego
	Rect  bool
	W, H  float64 // wymiary prostokąta
	Color string  // "" albo #rrggbb
}

// Result to złożony wzór.
type Result struct {
	Width  float64 // szerokość w em
	Height float64 // część nad linią bazową
	Depth  float64 // część pod linią bazową
	Items  []Item
	// Display mówi, że wzór jest wystawiony (display="block").
	Display bool
}

// ErrorCode to stały kod błędu składu.
type ErrorCode string

// Kody błędów składu.
const (
	ErrUnsupportedElement   ErrorCode = "unsupported-element"   // element spoza MathML Core albo jeszcze nieskładany
	ErrUnsupportedAttribute ErrorCode = "unsupported-attribute" // wartość atrybutu, której skład nie rozumie
	ErrInvalidStructure     ErrorCode = "invalid-structure"     // zła liczba dzieci elementu
	ErrMissingGlyph         ErrorCode = "missing-glyph"         // czcionka nie ma znaku
	ErrFont                 ErrorCode = "invalid-font"          // czcionka bez tabeli MATH albo z błędnym zarysem
)

// Error to błąd składu z kodem i położeniem elementu w wejściu MathML.
type Error struct {
	Code   ErrorCode
	Line   int
	Column int
	Detail string
}

func (e *Error) Error() string {
	return "layout: " + strconv.Itoa(e.Line) + ":" + strconv.Itoa(e.Column) + ": " + string(e.Code) + ": " + e.Detail
}

// box to złożony fragment: szerokość, wysokość nad i głębokość pod linią bazową, poprawka kursywy
// i rysunek względem lewego końca linii bazowej.
type box struct {
	w, asc, desc float64
	italic       float64
	items        []Item
	op           *operator // różne od nil dla operatora (także ozdobionego indeksami)
}

// operator to własności operatora po uwzględnieniu słownika i atrybutów; odstępy w em.
type operator struct {
	lspace, rspace float64
	largeOp        bool
	stretchy       bool         // rozciągany w pionie (do wysokości wiersza)
	node           *mathml.Node // element <mo>, do komunikatu błędu
}

// context to styl, w którym składany jest element.
type context struct {
	display bool   // displaystyle
	level   int    // scriptlevel
	compact bool   // math-shift: compact (indeks górny niżej)
	color   string // mathcolor
	form    mathml.Form
	hasForm bool // postać operatora wynika z położenia w wierszu
}

type engine struct {
	font *opentype.Font
	math *opentype.Math
	ink  map[int][2]float64 // glif → wysokość i głębokość rysunku w jednostkach czcionki
}

// Layout składa element <math>.
func Layout(root *mathml.Node, font *opentype.Font) (res *Result, err error) {
	if font == nil || font.Math == nil {
		return nil, &Error{Code: ErrFont, Line: 1, Column: 1, Detail: "the font has no MATH table"}
	}
	e := &engine{font: font, math: font.Math, ink: map[int][2]float64{}}
	defer func() {
		if r := recover(); r != nil {
			le, ok := r.(*Error)
			if !ok {
				panic(r)
			}
			res, err = nil, le
		}
	}()
	c := context{}
	if v, ok := root.Attr("display"); ok {
		switch v {
		case "block":
			c.display = true
		case "inline":
		default:
			e.fail(root, ErrUnsupportedAttribute, `display="`+v+`"`)
		}
	}
	display := c.display
	c = e.style(root, c)
	b := e.row(root, root.Children, c, true)
	return &Result{Width: b.w, Height: b.asc, Depth: b.desc, Items: b.items, Display: display}, nil
}

func (e *engine) fail(n *mathml.Node, code ErrorCode, detail string) {
	panic(&Error{Code: code, Line: n.Line, Column: n.Column, Detail: detail})
}

// size zwraca rozmiar pisma na danym poziomie indeksów względem pisma podstawowego
// (MathML Core 4.5: math-depth zmniejsza pismo według stałych czcionki).
func (e *engine) size(level int) float64 {
	switch {
	case level <= 0:
		return 1
	case level == 1:
		return float64(e.math.Constant(opentype.ScriptPercentScaleDown)) / 100
	}
	return float64(e.math.Constant(opentype.ScriptScriptPercentScaleDown)) / 100
}

// constant zwraca stałą składu w em pisma podstawowego dla danego poziomu.
func (e *engine) constant(k opentype.Constant, c context) float64 {
	return float64(e.math.Constant(k)) / float64(e.font.UnitsPerEm) * e.size(c.level)
}

func (e *engine) units(v int, c context) float64 {
	return float64(v) / float64(e.font.UnitsPerEm) * e.size(c.level)
}

// style stosuje atrybuty stylu wspólne dla elementów: displaystyle, scriptlevel, mathcolor.
func (e *engine) style(n *mathml.Node, c context) context {
	for _, a := range n.Attrs {
		switch a.Name {
		case "displaystyle":
			switch a.Value {
			case "true":
				c.display = true
			case "false":
				c.display = false
			default:
				e.fail(n, ErrUnsupportedAttribute, `displaystyle="`+a.Value+`"`)
			}
		case "scriptlevel":
			v, err := strconv.Atoi(a.Value)
			if err != nil || v < 0 || v > 100 || strings.HasPrefix(a.Value, "+") {
				e.fail(n, ErrUnsupportedAttribute, `scriptlevel="`+a.Value+`"`)
			}
			c.level = v
		case "mathcolor":
			if !isHexColor(a.Value) {
				e.fail(n, ErrUnsupportedAttribute, `mathcolor="`+a.Value+`"`)
			}
			c.color = a.Value
		}
	}
	return c
}

func isHexColor(s string) bool {
	if len(s) != 7 || s[0] != '#' {
		return false
	}
	for _, c := range []byte(s[1:]) {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F') {
			return false
		}
	}
	return true
}

// allowed: atrybuty, które element może mieć; inne dają błąd, żeby nic nie było pomijane po cichu.
var common = map[string]bool{"displaystyle": true, "scriptlevel": true, "mathcolor": true}

func (e *engine) attrs(n *mathml.Node, own ...string) {
next:
	for _, a := range n.Attrs {
		if common[a.Name] {
			continue
		}
		for _, o := range own {
			if a.Name == o {
				continue next
			}
		}
		e.fail(n, ErrUnsupportedAttribute, a.Name+` on <`+n.Name+`>`)
	}
}

func (e *engine) children(n *mathml.Node, want int) {
	if len(n.Children) != want {
		e.fail(n, ErrInvalidStructure, "<"+n.Name+"> has "+strconv.Itoa(len(n.Children))+" children, not "+strconv.Itoa(want))
	}
}

// node składa jeden element.
func (e *engine) node(n *mathml.Node, c context) box {
	switch n.Name {
	case "mrow":
		e.attrs(n)
		return e.row(n, n.Children, e.style(n, c), false)
	case "mstyle":
		e.attrs(n)
		return e.row(n, n.Children, e.style(n, c), false)
	case "mi":
		e.attrs(n, "mathvariant")
		return e.identifier(n, e.style(n, c))
	case "mn", "mtext":
		e.attrs(n)
		return e.text(n, n.Text, e.style(n, c))
	case "mo":
		return e.operator(n, c)
	case "mspace":
		e.attrs(n, "width", "height", "depth", "style")
		return e.space(n, c)
	case "mfrac":
		e.attrs(n, "linethickness")
		e.children(n, 2)
		return e.fraction(n, e.style(n, c))
	case "msub":
		e.attrs(n)
		e.children(n, 2)
		return e.scripts(n, n.Children[0], n.Children[1], nil, e.style(n, c))
	case "msup":
		e.attrs(n)
		e.children(n, 2)
		return e.scripts(n, n.Children[0], nil, n.Children[1], e.style(n, c))
	case "msubsup":
		e.attrs(n)
		e.children(n, 3)
		return e.scripts(n, n.Children[0], n.Children[1], n.Children[2], e.style(n, c))
	}
	e.fail(n, ErrUnsupportedElement, "<"+n.Name+">")
	return box{}
}

// glyph zwraca numer glifu znaku na danym poziomie indeksów (z kształtem ssty) albo zgłasza brak.
func (e *engine) glyph(n *mathml.Node, r rune, c context) int {
	g := e.font.GlyphID(r)
	if g == 0 {
		e.fail(n, ErrMissingGlyph, "the font has no glyph for U+"+strings.ToUpper(strconv.FormatInt(int64(r), 16)))
	}
	return e.font.ScriptVariant(g, c.level)
}

// extent zwraca wysokość i głębokość rysunku glifu w jednostkach czcionki.
func (e *engine) extent(n *mathml.Node, g int) (asc, desc float64) {
	if v, ok := e.ink[g]; ok {
		return v[0], v[1]
	}
	o, err := e.font.Outline(g)
	if err != nil {
		e.fail(n, ErrFont, err.Error())
	}
	v := [2]float64{}
	if !o.Empty {
		v = [2]float64{o.YMax, -o.YMin}
	}
	e.ink[g] = v
	return v[0], v[1]
}

// run składa ciąg znaków jako tekst (MathML Core 3.2.1.1): szerokość to suma szerokości glifów,
// wysokość i głębokość to granice rysunku. Jeden glif niesie poprawkę kursywy.
func (e *engine) run(n *mathml.Node, text string, c context) box {
	var b box
	scale := e.size(c.level)
	count, last := 0, 0
	first := true
	for _, r := range text {
		if r == ' ' {
			r = 0xa0
		}
		g := e.glyph(n, r, c)
		asc, desc := e.extent(n, g)
		asc, desc = asc/float64(e.font.UnitsPerEm)*scale, desc/float64(e.font.UnitsPerEm)*scale
		if first || asc > b.asc {
			b.asc = asc
		}
		if first || desc > b.desc {
			b.desc = desc
		}
		first = false
		b.items = append(b.items, Item{Glyph: g, X: b.w, Scale: scale, Color: c.color})
		b.w += e.units(e.font.Advance(g), c)
		count, last = count+1, g
	}
	if count == 1 {
		b.italic = e.units(e.math.ItalicsCorrection(last), c)
	}
	return b
}

func (e *engine) text(n *mathml.Node, text string, c context) box { return e.run(n, text, c) }

// identifier składa <mi>: pojedyncza litera jest zamieniana na kursywę matematyczną (MathML Core,
// dodatek C.1), chyba że element ma mathvariant="normal".
func (e *engine) identifier(n *mathml.Node, c context) box {
	text := n.Text
	if v, ok := n.Attr("mathvariant"); ok {
		if v != "normal" {
			e.fail(n, ErrUnsupportedAttribute, `mathvariant="`+v+`"`)
		}
		return e.run(n, text, c)
	}
	if r := []rune(text); len(r) == 1 {
		text = string(italic(r[0]))
	}
	return e.run(n, text, c)
}

// italic to odwzorowanie liter na kursywę matematyczną z dodatku C.1 specyfikacji MathML Core.
func italic(r rune) rune {
	switch {
	case r == 'h':
		return 0x210e
	case r >= 'A' && r <= 'Z':
		return r - 'A' + 0x1d434
	case r >= 'a' && r <= 'z':
		return r - 'a' + 0x1d44e
	case r == 0x131:
		return 0x1d6a4
	case r == 0x237:
		return 0x1d6a5
	case r >= 0x391 && r <= 0x3a1:
		return r - 0x391 + 0x1d6e2
	case r == 0x3f4:
		return 0x1d6f3
	case r >= 0x3a3 && r <= 0x3a9:
		return r - 0x3a3 + 0x1d6f4
	case r == 0x2207:
		return 0x1d6fb
	case r >= 0x3b1 && r <= 0x3c9:
		return r - 0x3b1 + 0x1d6fc
	case r == 0x2202:
		return 0x1d715
	case r == 0x3f5:
		return 0x1d716
	case r == 0x3d1:
		return 0x1d717
	case r == 0x3f0:
		return 0x1d718
	case r == 0x3d5:
		return 0x1d719
	case r == 0x3f1:
		return 0x1d71a
	case r == 0x3d6:
		return 0x1d71b
	}
	return r
}

// length czyta długość atrybutu: liczba z jednostką em albo zero bez jednostki.
func (e *engine) length(n *mathml.Node, name, value string, c context) float64 {
	v := strings.TrimSpace(value)
	if v == "0" {
		return 0
	}
	num, ok := strings.CutSuffix(v, "em")
	f, err := strconv.ParseFloat(num, 64)
	if !ok || err != nil || f != f || f > 1000 || f < -1000 {
		e.fail(n, ErrUnsupportedAttribute, name+`="`+value+`"`)
	}
	return f * e.size(c.level)
}

// operator składa <mo> (MathML Core 3.2.4): własności ze słownika według postaci, nadpisane
// atrybutami. Rozciąganie i duże operatory dochodzą w etapie B3.
func (e *engine) operator(n *mathml.Node, c context) box {
	e.attrs(n, "form", "lspace", "rspace", "stretchy", "symmetric", "largeop", "movablelimits", "minsize", "maxsize", "fence", "separator")
	form, explicit := c.form, false
	if !c.hasForm {
		form = mathml.Infix
	}
	if v, ok := n.Attr("form"); ok {
		explicit = true
		switch v {
		case "prefix":
			form = mathml.Prefix
		case "infix":
			form = mathml.Infix
		case "postfix":
			form = mathml.Postfix
		default:
			e.fail(n, ErrUnsupportedAttribute, `form="`+v+`"`)
		}
	}
	c = e.style(n, c)
	c.hasForm = false
	text := n.Text
	if text == "-" { // MathML Core 3.2.4.3: łącznik w operatorze to znak minus
		text = "−"
	}
	dict := mathml.Lookup(n.Text, form, explicit)
	b := e.run(n, text, c)
	op := &operator{
		lspace:  float64(dict.LSpace) / 18 * e.size(c.level),
		rspace:  float64(dict.RSpace) / 18 * e.size(c.level),
		largeOp: dict.LargeOp,
	}
	stretchy := dict.Stretchy
	if v, ok := n.Attr("stretchy"); ok {
		switch v {
		case "true":
			stretchy = true
		case "false":
			stretchy = false
		default:
			e.fail(n, ErrUnsupportedAttribute, `stretchy="`+v+`"`)
		}
	}
	op.stretchy, op.node = stretchy && !mathml.InlineAxis(n.Text), n
	// Do etapu B3 skład nie powiększa operatorów: zamiast wyniku przybliżonego jest błąd.
	if _, ok := n.Attr("minsize"); ok {
		e.fail(n, ErrUnsupportedElement, "an operator of fixed size (minsize) is not laid out yet")
	}
	if op.largeOp && c.display {
		e.fail(n, ErrUnsupportedElement, "a large operator in display style is not laid out yet")
	}
	if v, ok := n.Attr("lspace"); ok {
		op.lspace = e.length(n, "lspace", v, c)
	}
	if v, ok := n.Attr("rspace"); ok {
		op.rspace = e.length(n, "rspace", v, c)
	}
	b.op = op
	return b
}

// space składa <mspace>. Ujemny odstęp zapisujemy sami stałą wartością style (MML-009).
func (e *engine) space(n *mathml.Node, c context) box {
	var b box
	if v, ok := n.Attr("width"); ok {
		b.w = e.length(n, "width", v, c)
	}
	if v, ok := n.Attr("height"); ok {
		b.asc = e.length(n, "height", v, c)
	}
	if v, ok := n.Attr("depth"); ok {
		b.desc = e.length(n, "depth", v, c)
	}
	if v, ok := n.Attr("style"); ok {
		num, found := strings.CutPrefix(v, "margin-left:")
		if !found {
			e.fail(n, ErrUnsupportedAttribute, `style="`+v+`"`)
		}
		b.w += e.length(n, "style", num, c)
	}
	return b
}

// spaceLike: elementy, które nie liczą się przy ustalaniu postaci operatora (MathML Core 3.2.5.1).
func spaceLike(n *mathml.Node) bool {
	switch n.Name {
	case "mspace", "mtext":
		return true
	case "mrow", "mstyle", "mphantom", "mpadded":
		for _, c := range n.Children {
			if !spaceLike(c) {
				return false
			}
		}
		return true
	}
	return false
}

// embellished mówi, czy element jest operatorem ozdobionym (MathML Core 3.2.4.1).
func embellished(n *mathml.Node) bool {
	switch n.Name {
	case "mo":
		return true
	case "msub", "msup", "msubsup", "munder", "mover", "munderover", "mmultiscripts", "mfrac":
		return len(n.Children) > 0 && embellished(n.Children[0])
	case "mrow", "mstyle", "mphantom", "mpadded":
		var only *mathml.Node
		for _, c := range n.Children {
			if spaceLike(c) {
				continue
			}
			if only != nil {
				return false
			}
			only = c
		}
		return only != nil && embellished(only)
	}
	return false
}

// row składa wiersz (MathML Core 3.3.1.2): dzieci jedno za drugim na linii bazowej, operatory
// z odstępami, poprawka kursywy między glifem pochyłym a następnym prostym.
func (e *engine) row(n *mathml.Node, kids []*mathml.Node, c context, isMath bool) box {
	// postać operatora: pierwszy z kilku to przedrostek, ostatni to przyrostek, pozostałe wrostki
	first, last, counted := -1, -1, 0
	for i, k := range kids {
		if !spaceLike(k) {
			if first < 0 {
				first = i
			}
			last = i
			counted++
		}
	}
	inheritForm := c.hasForm && counted == 1 // wiersz z jednym dzieckiem przekazuje postać dalej
	addSpace := isMath || !embellished(n)
	var b, others box
	var stretch []box
	prevItalic := 0.0
	x := 0.0
	firstBox := true
	for i, k := range kids {
		kc := c
		if !inheritForm {
			kc.hasForm = true
			switch {
			case counted > 1 && i == first:
				kc.form = mathml.Prefix
			case counted > 1 && i == last:
				kc.form = mathml.Postfix
			default:
				kc.form = mathml.Infix
			}
		}
		kb := e.node(k, kc)
		if kb.op != nil && kb.op.stretchy && k.Name == "mo" {
			stretch = append(stretch, kb)
		} else {
			others.asc, others.desc = max(others.asc, kb.asc), max(others.desc, kb.desc)
		}
		slanted := kb.op == nil && kb.italic != 0
		if !slanted {
			x += prevItalic
		}
		if kb.op != nil && addSpace {
			x += kb.op.lspace
		}
		for _, it := range kb.items {
			it.X += x
			b.items = append(b.items, it)
		}
		x += kb.w
		prevItalic = 0
		if slanted {
			prevItalic = kb.italic
		}
		if kb.op != nil && addSpace {
			x += kb.op.rspace
		}
		if firstBox || kb.asc > b.asc {
			b.asc = kb.asc
		}
		if firstBox || kb.desc > b.desc {
			b.desc = kb.desc
		}
		firstBox = false
		if kb.op != nil && !addSpace {
			b.op = kb.op
		}
	}
	// Operator rozciągany rośnie do wysokości pozostałych elementów wiersza (MathML Core 3.3.1.2).
	// Do etapu B3 zgłaszamy błąd, gdy musiałby urosnąć.
	if len(stretch) > 0 {
		for _, s := range stretch {
			if others.asc > s.asc+1e-9 || others.desc > s.desc+1e-9 {
				e.fail(s.op.node, ErrUnsupportedElement, "a stretched operator is not laid out yet")
			}
		}
	}
	b.w = x + prevItalic
	b.italic = prevItalic
	if !addSpace && b.op == nil {
		b.op = &operator{}
	}
	return b
}

// scripts składa indeks dolny, górny albo oba (MathML Core 3.4.1).
func (e *engine) scripts(n, baseNode, subNode, supNode *mathml.Node, c context) box {
	bc := c
	base := e.node(baseNode, bc)
	sc := c
	sc.level++
	sc.display = false
	sc.hasForm = false
	largeOp := base.op != nil && base.op.largeOp
	italic := base.italic
	if largeOp {
		italic = 0
	}
	largeItalic := 0.0
	if largeOp {
		largeItalic = base.italic
	}
	after := e.constant(opentype.SpaceAfterScript, c)

	b := box{asc: base.asc, desc: base.desc, op: base.op}
	b.items = append(b.items, base.items...)
	var sub, sup box
	subShift, supShift := 0.0, 0.0
	if subNode != nil {
		cc := sc
		cc.compact = true
		sub = e.node(subNode, cc)
		subShift = max(e.constant(opentype.SubscriptShiftDown, c),
			sub.asc-e.constant(opentype.SubscriptTopMax, c),
			e.constant(opentype.SubscriptBaselineDropMin, c)+base.desc)
	}
	if supNode != nil {
		sup = e.node(supNode, sc)
		shift := opentype.SuperscriptShiftUp
		if c.compact {
			shift = opentype.SuperscriptShiftUpCramped
		}
		supShift = max(e.constant(shift, c),
			e.constant(opentype.SuperscriptBottomMin, c)+sup.desc,
			base.asc-e.constant(opentype.SuperscriptBaselineDropMax, c))
	}
	if subNode != nil && supNode != nil {
		gap := (subShift - sub.asc) + (supShift - sup.desc)
		if min := e.constant(opentype.SubSuperscriptGapMin, c); gap < min {
			if d := e.constant(opentype.SuperscriptBottomMaxWithSubscript, c) - (supShift - sup.desc); d > 0 {
				d = minf(d, min-gap)
				supShift += d
				gap += d
			}
			if d := min - gap; d > 0 {
				subShift += d
			}
		}
	}
	if subNode != nil {
		x := base.w - largeItalic
		for _, it := range sub.items {
			it.X += x
			it.Y -= subShift
			b.items = append(b.items, it)
		}
		b.w = max(b.w, x+sub.w+after)
		b.asc = max(b.asc, sub.asc-subShift)
		b.desc = max(b.desc, sub.desc+subShift)
	}
	if supNode != nil {
		x := base.w + italic
		for _, it := range sup.items {
			it.X += x
			it.Y += supShift
			b.items = append(b.items, it)
		}
		b.w = max(b.w, x+sup.w+after)
		b.asc = max(b.asc, sup.asc+supShift)
		b.desc = max(b.desc, sup.desc-supShift)
	}
	return b
}

func minf(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}

// fractionPadding to odstęp po bokach ułamka. Specyfikacja podaje 1 piksel (arkusz przeglądarki:
// mfrac { padding-inline: 1px }); wynik SVG nie ma pikseli, więc przyjmujemy 1/16 em, czyli
// piksel przy piśmie 16 px.
const fractionPadding = 1.0 / 16

// shift przesuwa rysunek pudełka.
func shift(items []Item, dx, dy float64) []Item {
	out := make([]Item, len(items))
	for i, it := range items {
		it.X += dx
		it.Y += dy
		out[i] = it
	}
	return out
}

// fraction składa <mfrac> (MathML Core 3.3.2): licznik i mianownik wyśrodkowane, kreska na osi
// wzoru; bez kreski (linethickness="0") jako stos.
func (e *engine) fraction(n *mathml.Node, c context) box {
	kc := c
	kc.hasForm = false
	if c.display {
		kc.display = false
	} else {
		kc.level++
	}
	num := e.node(n.Children[0], kc)
	dc := kc
	dc.compact = true
	den := e.node(n.Children[1], dc)

	k := func(compact, normal opentype.Constant) float64 {
		if c.display {
			return e.constant(normal, c)
		}
		return e.constant(compact, c)
	}
	thickness := e.constant(opentype.FractionRuleThickness, c)
	if v, ok := n.Attr("linethickness"); ok {
		if thickness = e.length(n, "linethickness", v, c); thickness < 0 {
			thickness = 0
		}
	}
	axis := e.constant(opentype.AxisHeight, c)
	var numShift, denShift float64
	b := box{}
	if thickness > 0 {
		numShift = max(k(opentype.FractionNumeratorShiftUp, opentype.FractionNumeratorDisplayStyleShiftUp),
			axis+thickness/2+k(opentype.FractionNumeratorGapMin, opentype.FractionNumDisplayStyleGapMin)+num.desc)
		denShift = max(k(opentype.FractionDenominatorShiftDown, opentype.FractionDenominatorDisplayStyleShiftDown),
			thickness/2+k(opentype.FractionDenominatorGapMin, opentype.FractionDenomDisplayStyleGapMin)+den.asc-axis)
		b.asc = max(numShift+num.asc, -denShift+den.asc, axis+thickness/2)
		b.desc = max(-numShift+num.desc, denShift+den.desc, -axis+thickness/2, 0)
	} else {
		numShift = k(opentype.StackTopShiftUp, opentype.StackTopDisplayStyleShiftUp)
		denShift = k(opentype.StackBottomShiftDown, opentype.StackBottomDisplayStyleShiftDown)
		gap := (denShift - den.asc) + (numShift - num.desc)
		if d := k(opentype.StackGapMin, opentype.StackDisplayStyleGapMin) - gap; d > 0 {
			numShift += d / 2
			denShift += d - d/2
		}
		b.asc = max(numShift+num.asc, -denShift+den.asc)
		b.desc = max(-numShift+num.desc, denShift+den.desc, 0)
	}
	inner := max(num.w, den.w)
	b.w = inner + 2*fractionPadding
	b.items = append(b.items, shift(num.items, fractionPadding+(inner-num.w)/2, numShift)...)
	b.items = append(b.items, shift(den.items, fractionPadding+(inner-den.w)/2, -denShift)...)
	if thickness > 0 {
		b.items = append(b.items, Item{Rect: true, X: fractionPadding, Y: axis - thickness/2, W: inner, H: thickness, Color: c.color})
	}
	return b
}
