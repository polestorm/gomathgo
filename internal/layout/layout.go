// Pakiet layout składa drzewo MathML Core w pudełka z glifami na miejscach, według algorytmów ze
// specyfikacji MathML Core (rozdział 3) i stałych z tabeli OpenType MATH czcionki. Wynik nie zależy
// od sposobu zapisu: to lista „glif w miejscu” i „prostokąt w miejscu” z wymiarami całości.
package layout

import (
	"math"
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
	// Poly to wielokąt wypełniony (kreska skreślenia); punkty w em względem X, Y.
	Poly [][2]float64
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
	// attach to pozioma współrzędna punktu zaczepienia akcentu (dla pojedynczego glifu, który ma
	// ją w czcionce); hasAttach mówi, czy jest podana.
	attach    float64
	hasAttach bool
}

// operator to własności operatora po uwzględnieniu słownika i atrybutów; odstępy w em.
type operator struct {
	lspace, rspace float64
	largeOp        bool
	stretchy       bool // rozciągany w pionie (do wysokości wiersza)
	stretchyInline bool // rozciągany w poziomie (do szerokości podstawy albo dopisku)
	movableLimits  bool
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
	// vstretch to wysokość i głębokość, do których ma urosnąć operator rozciągany w pionie
	// (MathML Core: block stretch size constraint); nil poza drugim przejściem wiersza.
	vstretch *[2]float64
	// hstretch to szerokość, do której ma urosnąć operator rozciągany w poziomie.
	hstretch *float64
}

// Options zmienia sposób składu.
type Options struct {
	// LikeChrome wyłącza dwie rzeczy, których Chrome nie robi, żeby wymiary dało się z nim porównać
	// (tools/svglayout): kształty glifów dla indeksów (cecha ssty; w indeksach stoi wtedy zwykły
	// glif zmniejszony) i doliczenie poprawki kursywy ostatniego glifu do szerokości całego wzoru.
	// Wynik biblioteki robi jedno i drugie.
	LikeChrome bool
}

type engine struct {
	opt  Options
	font *opentype.Font
	math *opentype.Math
	ink  map[int][2]float64 // glif → wysokość i głębokość rysunku w jednostkach czcionki
}

// Layout składa element <math>.
func Layout(root *mathml.Node, font *opentype.Font) (*Result, error) {
	return LayoutWith(root, font, Options{})
}

// LayoutWith składa element <math> z opcjami.
func LayoutWith(root *mathml.Node, font *opentype.Font, opt Options) (res *Result, err error) {
	if font == nil || font.Math == nil {
		return nil, &Error{Code: ErrFont, Line: 1, Column: 1, Detail: "the font has no MATH table"}
	}
	e := &engine{opt: opt, font: font, math: font.Math, ink: map[int][2]float64{}}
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
	e.semantics(root)
	c = e.style(root, c)
	b := e.row(root, root.Children, c, true)
	if !opt.LikeChrome {
		b.w += b.italic
	}
	// sam odstęp ujemny (np. \!) nie może dać rysunku o ujemnych wymiarach
	// Pudełko całego wzoru zawsze obejmuje linię bazową (znak wiszący nad nią, np. kropka mnożenia,
	// nie daje ujemnej głębokości).
	return &Result{Width: max(b.w, 0), Height: max(b.asc, 0), Depth: max(b.desc, 0), Items: b.items, Display: display}, nil
}

// semantics sprowadza <semantics> do wiersza z pierwszym dzieckiem: arkusz MathML Core (dodatek A)
// ukrywa pozostałe dzieci (adnotacje), a element jest składany jak <mrow> (3.6). Drzewo jest
// zmieniane w miejscu; należy do wywołania.
func (e *engine) semantics(n *mathml.Node) {
	if n.Name == "semantics" {
		if len(n.Children) == 0 {
			e.fail(n, ErrInvalidStructure, "<semantics> has no children")
		}
		n.Name, n.Children = "mrow", n.Children[:1]
	}
	for _, k := range n.Children {
		e.semantics(k)
	}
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
	second := float64(e.math.Constant(opentype.ScriptScriptPercentScaleDown)) / 100
	if e.opt.LikeChrome {
		// CSS (math-depth, css-fonts-4) zmniejsza pismo dalej, o 0,71 na każdy poziom ponad drugi;
		// my, jak TeX, zatrzymujemy się na rozmiarze drugiego poziomu (ADR 0010, odstępstwa).
		for ; level > 2; level-- {
			second *= 0.71
		}
	}
	return second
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
			// MathML Core 3.1.6: liczba ze znakiem zmienia poziom względem bieżącego
			v, err := strconv.Atoi(a.Value)
			if err != nil || v < -100 || v > 100 {
				e.fail(n, ErrUnsupportedAttribute, `scriptlevel="`+a.Value+`"`)
			}
			if strings.HasPrefix(a.Value, "+") || strings.HasPrefix(a.Value, "-") {
				v += c.level
			}
			c.level = max(v, 0)
		case "mathcolor":
			v, ok := color(a.Value)
			if !ok {
				e.fail(n, ErrUnsupportedAttribute, `mathcolor="`+a.Value+`"`)
			}
			c.color = v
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

// inert: atrybuty wspólne MathML Core (2.1.3), które bez arkusza stylów i skryptów autora nie
// zmieniają składu; pomijamy je, bo tak samo składa je przeglądarka bez arkusza autora.
var inert = map[string]bool{"class": true, "id": true, "nonce": true, "tabindex": true}

func (e *engine) attrs(n *mathml.Node, own ...string) {
next:
	for _, a := range n.Attrs {
		if common[a.Name] || inert[a.Name] || strings.HasPrefix(a.Name, "data-") {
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
		e.attrs(n, "style")
		b := e.row(n, n.Children, e.style(n, c), false)
		if v, ok := n.Attr("style"); ok {
			b = e.decorate(n, b, v, c)
		}
		return b
	case "mphantom":
		e.attrs(n)
		b := e.row(n, n.Children, e.style(n, c), false)
		b.items = nil
		return b
	case "mpadded":
		e.attrs(n, "width", "height", "depth", "lspace", "voffset")
		b := e.row(n, n.Children, e.style(n, c), false)
		// MathML Core 3.3.6.1: treść przesunięta o lspace w prawo i voffset w górę; własne
		// wymiary pudełka zostają, chyba że podano width, height albo depth
		var dx, dy float64
		if v, ok := n.Attr("lspace"); ok {
			dx = max(e.length(n, "lspace", v, c), 0)
		}
		if v, ok := n.Attr("voffset"); ok {
			dy = e.length(n, "voffset", v, c)
		}
		if dx != 0 || dy != 0 {
			b.items = shift(b.items, dx, -dy)
			b.italic, b.hasAttach = 0, false
		}
		if v, ok := n.Attr("width"); ok {
			b.w, b.italic = e.length(n, "width", v, c), 0
		}
		if v, ok := n.Attr("height"); ok {
			b.asc = e.length(n, "height", v, c)
		}
		if v, ok := n.Attr("depth"); ok {
			b.desc = e.length(n, "depth", v, c)
		}
		return b
	case "mtable":
		e.attrs(n, "rowspacing", "columnspacing", "columnalign", "rowalign", "rowlines", "columnlines", "frame")
		return e.table(n, c)
	case "munder":
		e.attrs(n, "accentunder")
		e.children(n, 2)
		return e.underOver(n, n.Children[0], n.Children[1], nil, e.style(n, c))
	case "mover":
		e.attrs(n, "accent")
		e.children(n, 2)
		return e.underOver(n, n.Children[0], nil, n.Children[1], e.style(n, c))
	case "munderover":
		e.attrs(n, "accent", "accentunder")
		e.children(n, 3)
		return e.underOver(n, n.Children[0], n.Children[1], n.Children[2], e.style(n, c))
	case "mstyle":
		e.attrs(n)
		return e.row(n, n.Children, e.style(n, c), false)
	case "mi":
		e.attrs(n, "mathvariant")
		c.vstretch = nil
		return e.identifier(n, e.style(n, c))
	case "mn", "mtext":
		e.attrs(n, "mathvariant")
		return e.text(n, e.styled(n, n.Text), e.style(n, c))
	case "mo":
		return e.operator(n, c)
	case "mspace":
		e.attrs(n, "width", "height", "depth", "style")
		return e.space(n, c)
	case "mfrac":
		e.attrs(n, "linethickness")
		e.children(n, 2)
		return e.fraction(n, e.style(n, c))
	case "msqrt":
		e.attrs(n)
		return e.root(n, nil, e.style(n, c))
	case "mroot":
		e.attrs(n)
		e.children(n, 2)
		return e.root(n, n.Children[1], e.style(n, c))
	case "mmultiscripts":
		e.attrs(n)
		return e.multiscripts(n, e.style(n, c))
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
	if e.opt.LikeChrome {
		return g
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
		if x, ok := e.math.TopAccentAttachment(last); ok {
			b.attach, b.hasAttach = e.units(x, c), true
		}
	}
	return b
}

func (e *engine) text(n *mathml.Node, text string, c context) box { return e.run(n, text, c) }

// styled stosuje mathvariant elementu tokenu do jego tekstu (MathML 3, 3.2.2; variant.go).
func (e *engine) styled(n *mathml.Node, text string) string {
	v, ok := n.Attr("mathvariant")
	if !ok || v == "normal" {
		return text
	}
	if !knownVariant(v) {
		e.fail(n, ErrUnsupportedAttribute, `mathvariant="`+v+`"`)
	}
	return strings.Map(func(r rune) rune { return variant(r, v) }, text)
}

// identifier składa <mi>: pojedyncza litera jest zamieniana na kursywę matematyczną (MathML Core,
// dodatek C.1), chyba że element ma mathvariant: wtedy decyduje jego wartość (styled).
func (e *engine) identifier(n *mathml.Node, c context) box {
	text := n.Text
	if _, ok := n.Attr("mathvariant"); ok {
		return e.run(n, e.styled(n, text), c)
	}
	if r := []rune(text); len(r) == 1 {
		text = string(italic(r[0]))
	}
	return e.run(n, text, c)
}

// length czyta długość atrybutu: liczba z jednostką em albo zero bez jednostki.
func (e *engine) length(n *mathml.Node, name, value string, c context) float64 {
	v := strings.TrimSpace(value)
	if v == "0" {
		return 0
	}
	// Zero ma tę samą długość w każdej jednostce. Długość niezerowa w jednostkach bezwzględnych
	// (px, pt, cm…) wymagałaby rozmiaru pisma, którego rysunek w em nie zna: zostaje błędem.
	for _, unit := range zeroUnits {
		if num, ok := strings.CutSuffix(v, unit); ok {
			if f, err := strconv.ParseFloat(num, 64); err == nil && f == 0 {
				return 0
			}
		}
	}
	if num, ok := strings.CutSuffix(v, "ex"); ok {
		f, err := strconv.ParseFloat(num, 64)
		if err != nil || f != f || f > 1000 || f < -1000 {
			e.fail(n, ErrUnsupportedAttribute, name+`="`+value+`"`)
		}
		x := float64(e.font.XHeight)
		if x == 0 {
			x = float64(e.font.UnitsPerEm) / 2
		}
		return f * x / float64(e.font.UnitsPerEm) * e.size(c.level)
	}
	num, ok := strings.CutSuffix(v, "em")
	f, err := strconv.ParseFloat(num, 64)
	if !ok || err != nil || f != f || f > 1000 || f < -1000 {
		e.fail(n, ErrUnsupportedAttribute, name+`="`+value+`"`)
	}
	return f * e.size(c.level)
}

var zeroUnits = []string{"px", "pt", "pc", "cm", "mm", "in", "Q", "ch", "rem", "%"}

// operator składa <mo> (MathML Core 3.2.4): własności ze słownika według postaci, nadpisane
// atrybutami. Rozciąganie i duże operatory dochodzą w etapie B3.
func (e *engine) operator(n *mathml.Node, c context) box {
	e.attrs(n, "form", "lspace", "rspace", "stretchy", "symmetric", "largeop", "movablelimits", "minsize", "maxsize", "fence", "separator", "accent", "mathvariant")
	e.flag(n, "accent", false)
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
	_ = n
	text := n.Text
	if text == "-" { // MathML Core 3.2.4.3: łącznik w operatorze to znak minus
		text = "−"
	}
	dict := mathml.Lookup(n.Text, form, explicit)
	b := e.run(n, e.styled(n, text), c)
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
	// Oś rozciągania podaje specyfikacja (dodatek B.1). Znak, dla którego czcionka ma tylko
	// konstrukcję poziomą (np. tylda łącząca U+0303, której lista specyfikacji nie obejmuje,
	// choć obejmuje daszek U+0302), też rozciągamy w poziomie.
	inlineAxis := mathml.InlineAxis(n.Text)
	if r := []rune(n.Text); !inlineAxis && len(r) == 1 {
		if g := e.font.GlyphID(r[0]); g != 0 && e.math.Horizontal(g) != nil && e.math.Vertical(g) == nil {
			inlineAxis = true
		}
	}
	op.stretchy, op.node = stretchy && !inlineAxis, n
	symmetric := e.flag(n, "symmetric", dict.Symmetric)
	op.largeOp = e.flag(n, "largeop", dict.LargeOp)
	op.movableLimits = e.flag(n, "movablelimits", dict.MovableLimits)
	op.stretchyInline = stretchy && inlineAxis
	if r := []rune(text); len(r) == 1 {
		g := e.font.GlyphID(r[0])
		axis := e.constant(opentype.AxisHeight, c)
		switch {
		case g != 0 && op.stretchyInline && c.hstretch != nil && e.math.Horizontal(g) != nil:
			b = e.shapeHorizontal(n, g, *c.hstretch, c)
		case g == 0 || e.math.Vertical(g) == nil:
			// brak konstrukcji w czcionce: zwykły tekst (MathML Core 3.2.4.3)
		case op.stretchy && c.vstretch != nil:
			b = e.stretchOperator(n, g, c, symmetric, axis)
		case op.largeOp && c.display:
			b = e.shapeVertical(n, g, e.constant(opentype.DisplayOperatorMinHeight, c), c)
			if symmetric {
				d := (b.asc-b.desc)/2 - axis
				b.items, b.asc, b.desc = shift(b.items, 0, -d), b.asc-d, b.desc+d
			}
		}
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
	// Operatory rozciągane w pionie rosną do wysokości pozostałych elementów wiersza (MathML Core
	// 3.3.1.1): najpierw składamy wszystko bez rozciągania, potem operatory rozciągane jeszcze raz,
	// z wysokością i głębokością reszty. Wiersz, który sam jest operatorem ozdobionym, przekazuje
	// otrzymane wymiary swojemu operatorowi.
	incoming, incomingInline := c.vstretch, c.hstretch
	c.vstretch, c.hstretch = nil, nil
	boxes := make([]box, len(kids))
	contexts := make([]context, len(kids))
	var target [2]float64
	anyStretch, anyOther := false, false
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
		if (incoming != nil || incomingInline != nil) && embellished(k) {
			kc.vstretch, kc.hstretch = incoming, incomingInline
		}
		contexts[i] = kc
		boxes[i] = e.node(k, kc)
		if boxes[i].op != nil && boxes[i].op.stretchy && incoming == nil {
			anyStretch = true
		} else {
			anyOther = true
			target[0], target[1] = max(target[0], boxes[i].asc), max(target[1], boxes[i].desc)
		}
	}
	if anyStretch {
		if !anyOther {
			target = [2]float64{}
		}
		for i, k := range kids {
			if boxes[i].op != nil && boxes[i].op.stretchy {
				kc := contexts[i]
				kc.vstretch = &target
				boxes[i] = e.node(k, kc)
			}
		}
	}
	var b box
	prevItalic := 0.0
	x := 0.0
	firstBox := true
	for i := range kids {
		kb := boxes[i]
		slanted := kb.op == nil && kb.italic != 0
		if !slanted && !e.opt.LikeChrome { // Chrome nie dolicza poprawki kursywy wewnątrz wiersza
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
	// Poprawka kursywy ostatniego glifu nie wchodzi do szerokości wiersza: dolicza ją ten, kto
	// stawia za wierszem coś niepochyłego, a na końcu całego wzoru Layout. Specyfikacja dolicza ją
	// w każdym wierszu i zarazem przekazuje wyżej, co przy zagnieżdżeniu liczyłoby ją wielokrotnie
	// (ADR 0010).
	b.w = x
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
	sc.vstretch, sc.hstretch = nil, nil
	largeOp := base.op != nil && base.op.largeOp
	italic := base.italic
	if largeOp || e.opt.LikeChrome { // Chrome stawia indeks górny bez poprawki kursywy podstawy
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
	kc.vstretch, kc.hstretch = nil, nil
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

// flag czyta atrybut logiczny operatora; bez atrybutu obowiązuje wartość ze słownika.
func (e *engine) flag(n *mathml.Node, name string, def bool) bool {
	v, ok := n.Attr(name)
	switch {
	case !ok:
		return def
	case v == "true":
		return true
	case v == "false":
		return false
	}
	e.fail(n, ErrUnsupportedAttribute, name+`="`+v+`"`)
	return def
}

// glyphBox to pudełko jednego glifu bez zmiany kształtu: szerokość z czcionki, wysokość
// i głębokość rysunku.
func (e *engine) glyphBox(n *mathml.Node, g int, c context) box {
	asc, desc := e.extent(n, g)
	k := e.size(c.level) / float64(e.font.UnitsPerEm)
	return box{
		w: float64(e.font.Advance(g)) * k, asc: asc * k, desc: desc * k,
		italic: float64(e.math.ItalicsCorrection(g)) * k,
		items:  []Item{{Glyph: g, Scale: e.size(c.level), Color: c.color}},
	}
}

// shapeVertical powiększa glif w pionie do rozmiaru target (MathML Core 5.3.2): glif w zwykłym
// rozmiarze, pierwszy wystarczająco duży wariant, złożenie z części, a gdy nic nie wystarcza,
// ostatnia z prób. Glif musi mieć konstrukcję pionową w czcionce.
func (e *engine) shapeVertical(n *mathml.Node, g int, target float64, c context) box {
	con := e.math.Vertical(g)
	k := e.size(c.level) / float64(e.font.UnitsPerEm)
	b := e.glyphBox(n, g, c)
	if b.asc+b.desc >= target {
		return b
	}
	for _, v := range con.Variants {
		if v.Glyph <= 0 || v.Glyph >= e.font.NumGlyphs {
			e.fail(n, ErrFont, "a glyph variant outside the font")
		}
		b = e.glyphBox(n, v.Glyph, c)
		if float64(v.Advance)*k >= target {
			return b
		}
	}
	if a, ok := e.assemble(n, con.Assembly, target/k); ok {
		out := box{asc: a.size * k, italic: float64(con.Assembly.ItalicsCorrection) * k}
		for _, p := range a.parts {
			_, desc := e.extent(n, p.glyph)
			// część stoi dolną krawędzią rysunku na wysokości p.at
			out.items = append(out.items, Item{Glyph: p.glyph, Y: (p.at + desc) * k, Scale: e.size(c.level), Color: c.color})
			out.w = max(out.w, float64(e.font.Advance(p.glyph))*k)
		}
		return out
	}
	return b
}

type placedPart struct {
	glyph int
	at    float64 // położenie początku części wzdłuż kierunku wzrostu, w jednostkach czcionki
}

type assembly struct {
	size  float64
	parts []placedPart
}

// maxAssemblyGlyphs ogranicza złożenie: wzór nie może zażądać operatora z milionów części.
const maxAssemblyGlyphs = 2000

// assemble buduje złożenie glifu z części dla rozmiaru target w jednostkach czcionki (MathML Core
// 5.3.1): części powtarzalne powtórzone najmniejszą wystarczającą liczbę razy, wszystkie złączenia
// z tą samą zakładką. Zwraca fałsz dla złożenia, którego specyfikacja każe nie używać.
func (e *engine) assemble(n *mathml.Node, a *opentype.Assembly, target float64) (assembly, bool) {
	if a == nil || len(a.Parts) == 0 {
		return assembly{}, false
	}
	omin := float64(e.math.MinConnectorOverlap)
	var nExt, nNon int
	var sExt, sNon float64
	// W złączeniu biorą udział: koniec każdej części poza ostatnią i początek każdej poza pierwszą
	// (część powtarzalna łączy się też sama ze sobą). Zewnętrzne łączniki skrajnych części mają
	// w czcionkach długość 0 i nie są sprawdzane. Specyfikacja opisuje te wyjątki odwrotnie
	// (początek poza ostatnią, koniec poza pierwszą), co dla prawdziwych czcionek dawałoby zakładkę
	// zerową; przyjmujemy odczytanie zgodne z geometrią złożenia (ADR 0010).
	joins := func(i int, p opentype.Part) (start, end bool) {
		return i > 0 || p.Extender, i < len(a.Parts)-1 || p.Extender
	}
	// Specyfikacja każe odrzucić złożenie, w którym łącznik jest krótszy od najmniejszej zakładki.
	// W czcionce STIX Two Math 2.13 grot strzałki w prawo (U+2192, U+2194) ma łącznik początkowy
	// długości 0, więc strzałka by się nie rozciągała (tak jest w Chrome). Takie złożenie składamy
	// z zakładką, na jaką łączniki pozwalają, także zerową (ADR 0010).
	for _, p := range a.Parts {
		if p.Glyph <= 0 || p.Glyph >= e.font.NumGlyphs {
			e.fail(n, ErrFont, "an assembly part outside the font")
		}
		if p.Extender {
			nExt++
			sExt += float64(p.FullAdvance)
		} else {
			nNon++
			sNon += float64(p.FullAdvance)
		}
	}
	nonOverlapping := sExt - omin*float64(nExt)
	if nExt == 0 || nonOverlapping <= 0 {
		return assembly{}, false
	}
	r := 0
	if need := (target - sNon + omin*float64(nNon-1)) / nonOverlapping; need > 0 {
		if need > maxAssemblyGlyphs {
			e.fail(n, ErrUnsupportedElement, "an operator stretched beyond the limit of "+strconv.Itoa(maxAssemblyGlyphs)+" parts")
		}
		r = int(need)
		if float64(r) < need {
			r++
		}
	}
	count := nNon + r*nExt
	if count > maxAssemblyGlyphs {
		e.fail(n, ErrUnsupportedElement, "an operator stretched beyond the limit of "+strconv.Itoa(maxAssemblyGlyphs)+" parts")
	}
	overlap := 0.0
	if count > 1 {
		overlap = (sNon + float64(r)*sExt - target) / float64(count-1)
		for i, p := range a.Parts {
			start, end := joins(i, p)
			if start {
				overlap = minf(overlap, float64(p.StartConnector))
			}
			if end {
				overlap = minf(overlap, float64(p.EndConnector))
			}
		}
	}
	out := assembly{}
	at := 0.0
	for _, p := range a.Parts {
		times := 1
		if p.Extender {
			times = r
		}
		for i := 0; i < times; i++ {
			out.parts = append(out.parts, placedPart{glyph: p.Glyph, at: at})
			at += float64(p.FullAdvance) - overlap
		}
	}
	out.size = sNon + float64(r)*sExt - overlap*float64(count-1)
	return out, true
}

// stretchOperator rozciąga operator w pionie do wymiarów podanych przez wiersz (MathML Core
// 3.2.4.3): operator symetryczny rośnie jednakowo nad i pod osią wzoru, minsize i maxsize
// ograniczają rozmiar, a gotowy glif jest przesuwany tak, żeby jego środek leżał w środku celu.
const (
	delimiterFactor    = 0.901
	delimiterShortfall = 0.5
)

func (e *engine) stretchOperator(n *mathml.Node, g int, c context, symmetric bool, axis float64) box {
	asc, desc := c.vstretch[0], c.vstretch[1]
	if symmetric {
		half := max(asc-axis, desc+axis)
		asc, desc = half+axis, half-axis
	}
	// Tolerancja TeX-a (The TeXbook, dodatek G, reguła 19): ogranicznik nie musi pokryć całej
	// wysokości treści, wystarczy \delimiterfactor (901/1000) i najwyżej \delimitershortfall (5 pt
	// przy piśmie 10 pt, czyli 0,5 em) mniej. MathML Core tej tolerancji nie ma (5.3: znak co
	// najmniej wysokości treści), przez co nawias przy x_i rośnie o stopień; tu trzymamy się TeX-a
	// (ADR 0010, odstępstwa).
	if t := asc + desc; t > 0 && !e.opt.LikeChrome {
		need := max(t*delimiterFactor, t-delimiterShortfall*e.size(c.level))
		asc, desc = (asc-axis)*need/t+axis, (desc+axis)*need/t-axis
	}
	base := e.glyphBox(n, g, c)
	size := func(name string, def float64) float64 {
		v, ok := n.Attr(name)
		if !ok {
			return def
		}
		if num, isPercent := strings.CutSuffix(strings.TrimSpace(v), "%"); isPercent {
			f, err := strconv.ParseFloat(num, 64)
			if err != nil || f != f || f < 0 || f > 100000 {
				e.fail(n, ErrUnsupportedAttribute, name+`="`+v+`"`)
			}
			return f / 100 * (base.asc + base.desc)
		}
		return e.length(n, name, v, c)
	}
	const unlimited = 1e9
	minsize := max(size("minsize", base.asc+base.desc), 0)
	maxsize := max(size("maxsize", unlimited), minsize)
	switch t := asc + desc; {
	case t <= 0:
		asc = minsize/2 + axis
		desc = minsize - asc
	case t < minsize:
		asc = max(0, (asc-axis)*minsize/t+axis)
		desc = minsize - asc
	case maxsize < t:
		asc = max(0, (asc-axis)*maxsize/t+axis)
		desc = maxsize - asc
	}
	b := e.shapeVertical(n, g, asc+desc, c)
	d := ((b.asc - b.desc) - (asc - desc)) / 2
	b.items, b.asc, b.desc = shift(b.items, 0, -d), b.asc-d, b.desc+d
	return b
}

// root składa pierwiastek (MathML Core 3.3.3): znak pierwiastka powiększony do wysokości treści,
// kreska nad treścią, a dla <mroot> stopień przy znaku.
func (e *engine) root(n, index *mathml.Node, c context) box {
	c.vstretch, c.hstretch = nil, nil
	c.hasForm = false
	bc := c
	bc.compact = true
	var base box
	if index == nil {
		base = e.row(n, n.Children, bc, true)
		base.op = nil
	} else {
		base = e.node(n.Children[0], bc)
	}
	g := e.font.GlyphID(0x221a)
	if g == 0 {
		e.fail(n, ErrMissingGlyph, "the font has no radical sign")
	}
	gap := e.constant(opentype.RadicalVerticalGap, c)
	if c.display {
		gap = e.constant(opentype.RadicalDisplayStyleVerticalGap, c)
	}
	thickness := e.constant(opentype.RadicalRuleThickness, c)
	extra := e.constant(opentype.RadicalExtraAscender, c)
	surd := e.glyphBox(n, g, c)
	if e.math.Vertical(g) != nil {
		surd = e.shapeVertical(n, g, thickness+gap+base.asc+base.desc, c)
	}
	b := box{}
	b.asc = max(base.asc, base.asc+gap+thickness+extra)
	b.desc = max(base.desc, surd.asc+surd.desc+extra-b.asc)
	top := b.asc - extra // górna krawędź kreski
	b.items = append(b.items, shift(surd.items, 0, top-surd.asc)...)
	b.items = append(b.items, shift(base.items, surd.w, 0)...)
	b.items = append(b.items, Item{Rect: true, X: surd.w, Y: top - thickness, W: base.w, H: thickness, Color: c.color})
	b.w = surd.w + base.w
	if index == nil {
		return b
	}
	ic := c
	ic.level += 2
	ic.display = false
	ib := e.node(index, ic)
	before := max(0, e.constant(opentype.RadicalKernBeforeDegree, c))
	after := max(-ib.w, e.constant(opentype.RadicalKernAfterDegree, c))
	raise := float64(e.math.Constant(opentype.RadicalDegreeBottomRaisePercent)) / 100 * (b.asc + b.desc)
	y := -b.desc + raise + ib.desc // linia bazowa stopnia
	out := box{w: before + ib.w + after + b.w}
	out.asc = max(b.asc, y+ib.asc)
	out.desc = max(b.desc, ib.desc-y)
	out.items = append(out.items, shift(ib.items, before, y)...)
	out.items = append(out.items, shift(b.items, before+ib.w+after, 0)...)
	return out
}

// shapeHorizontal powiększa glif w poziomie do szerokości target (MathML Core 5.3.2). Glif musi
// mieć konstrukcję poziomą w czcionce.
func (e *engine) shapeHorizontal(n *mathml.Node, g int, target float64, c context) box {
	con := e.math.Horizontal(g)
	k := e.size(c.level) / float64(e.font.UnitsPerEm)
	attach := func(b box, g int) box {
		if x, ok := e.math.TopAccentAttachment(g); ok {
			b.attach, b.hasAttach = float64(x)*k, true
		}
		return b
	}
	b := attach(e.glyphBox(n, g, c), g)
	if b.w >= target {
		return b
	}
	for _, v := range con.Variants {
		if v.Glyph <= 0 || v.Glyph >= e.font.NumGlyphs {
			e.fail(n, ErrFont, "a glyph variant outside the font")
		}
		b = attach(e.glyphBox(n, v.Glyph, c), v.Glyph)
		// znak łączący ma w czcionce szerokość zerową; jego rozmiarem jest miara wariantu
		if b.w == 0 {
			b = e.inkBox(n, b, v.Glyph, c)
		}
		if float64(v.Advance)*k >= target {
			return b
		}
	}
	if a, ok := e.assemble(n, con.Assembly, target/k); ok {
		out := box{w: a.size * k, italic: float64(con.Assembly.ItalicsCorrection) * k}
		first := true
		for _, p := range a.parts {
			asc, desc := e.extent(n, p.glyph)
			if first || asc*k > out.asc {
				out.asc = asc * k
			}
			if first || desc*k > out.desc {
				out.desc = desc * k
			}
			first = false
			out.items = append(out.items, Item{Glyph: p.glyph, X: p.at * k, Scale: e.size(c.level), Color: c.color})
		}
		return out
	}
	return b
}

// inkBox zamienia pudełko glifu o zerowej szerokości (znak łączący rysowany na lewo od swojego
// początku) na pudełko obejmujące rysunek: początek w lewej krawędzi rysunku.
func (e *engine) inkBox(n *mathml.Node, b box, g int, c context) box {
	o, err := e.font.Outline(g)
	if err != nil {
		e.fail(n, ErrFont, err.Error())
	}
	if o.Empty {
		return b
	}
	k := e.size(c.level) / float64(e.font.UnitsPerEm)
	b.items = shift(b.items, -o.XMin*k, 0)
	b.w = (o.XMax - o.XMin) * k
	b.attach, b.hasAttach = b.w/2, true
	return b
}

// underOver składa dopisek pod, nad albo oba (MathML Core 3.4.2). We wzorze w wierszu operator
// z własnością movablelimits dostaje dopiski jako indeksy.
// operatorAccent: wartość atrybutu accent operatora, którym jest dopisek (także owiniętego w wiersz).
func (e *engine) operatorAccent(n *mathml.Node) bool {
	for n.Name != "mo" {
		if (n.Name != "mrow" && n.Name != "mstyle") || len(n.Children) != 1 {
			return false
		}
		n = n.Children[0]
	}
	return e.flag(n, "accent", false)
}

func (e *engine) underOver(n, baseNode, underNode, overNode *mathml.Node, c context) box {
	incomingV, incomingH := c.vstretch, c.hstretch
	c.vstretch, c.hstretch = nil, nil
	c.hasForm = false
	accent, accentUnder := false, false
	// MathML 3 (3.4.4): bez atrybutu accent na <mover> decyduje atrybut accent operatora
	// w dopisku; tak zapisuje akcenty pandoc. MathML Core tego domyślnego nie ma.
	if overNode != nil {
		accent = e.flag(n, "accent", e.operatorAccent(overNode))
	}
	if underNode != nil {
		accentUnder = e.flag(n, "accentunder", e.operatorAccent(underNode))
	}
	bc := c
	bc.vstretch, bc.hstretch = incomingV, incomingH
	if accent {
		bc.compact = true
	}
	base := e.node(baseNode, bc)
	if !c.display && base.op != nil && base.op.movableLimits {
		cc := c
		cc.vstretch, cc.hstretch = incomingV, incomingH
		return e.scripts(n, baseNode, underNode, overNode, cc)
	}
	scriptContext := func(isAccent, under bool) context {
		sc := c
		sc.display = false
		if !isAccent {
			sc.level++
		}
		if under {
			sc.compact = true
		}
		return sc
	}
	var under, over box
	uc, oc := scriptContext(accentUnder, true), scriptContext(accent, false)
	if underNode != nil {
		under = e.node(underNode, uc)
	}
	if overNode != nil {
		over = e.node(overNode, oc)
	}
	// rozciąganie w poziomie (3.4.2.2): elementy rozciągane rosną do szerokości pozostałych
	inline := func(b box) bool { return b.op != nil && b.op.stretchyInline }
	target, others := 0.0, false
	note := func(b box, present bool) {
		if present && !inline(b) {
			target, others = max(target, b.w), true
		}
	}
	note(base, incomingH == nil)
	note(under, underNode != nil)
	note(over, overNode != nil)
	if !others {
		target = 0
	}
	if inline(base) && incomingH == nil {
		bc.hstretch = &target
		base = e.node(baseNode, bc)
	}
	if underNode != nil && inline(under) {
		uc.hstretch = &target
		under = e.node(underNode, uc)
	}
	if overNode != nil && inline(over) {
		oc.hstretch = &target
		over = e.node(overNode, oc)
	}

	largeOp := base.op != nil && base.op.largeOp
	baseInline := inline(base)
	loic := 0.0
	if largeOp {
		loic = base.italic
	}
	// położenia poziome względem środka podstawy
	hi, lo := base.w/2, -base.w/2
	attach := over.w / 2
	if over.hasAttach {
		attach = over.attach
	}
	if underNode != nil {
		hi, lo = max(hi, under.w/2-loic/2), min(lo, -under.w/2-loic/2)
	}
	if overNode != nil {
		hi, lo = max(hi, over.w-attach+loic/2), min(lo, -attach+loic/2)
	}
	b := box{w: hi - lo, asc: base.asc, desc: base.desc, op: base.op}
	b.items = append(b.items, shift(base.items, -lo-base.w/2, 0)...)
	if underNode != nil {
		var shiftDown, extra float64
		switch {
		case largeOp:
			shiftDown = max(e.constant(opentype.LowerLimitBaselineDropMin, c), e.constant(opentype.LowerLimitGapMin, c)+under.asc)
		case baseInline:
			shiftDown = max(e.constant(opentype.StretchStackBottomShiftDown, c), e.constant(opentype.StretchStackGapAboveMin, c)+under.asc)
		default:
			// odstęp liczony od dołu podstawy do górnej krawędzi dopisku
			if !accentUnder {
				shiftDown = e.constant(opentype.UnderbarVerticalGap, c)
			}
			shiftDown += under.asc
			extra = e.constant(opentype.UnderbarExtraDescender, c)
		}
		y := -(base.desc + shiftDown)
		b.items = append(b.items, shift(under.items, -lo-under.w/2-loic/2, y)...)
		b.asc = max(b.asc, under.asc+y)
		b.desc = max(b.desc, under.desc-y+extra)
	}
	if overNode != nil {
		var shiftUp, extra float64
		switch {
		case largeOp:
			shiftUp = max(e.constant(opentype.UpperLimitBaselineRiseMin, c), e.constant(opentype.UpperLimitGapMin, c)+over.desc)
		case baseInline:
			shiftUp = max(e.constant(opentype.StretchStackTopShiftUp, c), e.constant(opentype.StretchStackGapBelowMin, c)+over.desc)
		default:
			// odstęp liczony od góry podstawy do dolnej krawędzi dopisku; akcent zaczyna się nie niżej
			// niż AccentBaseHeight nad linią bazową
			if accent {
				shiftUp = max(0, e.constant(opentype.AccentBaseHeight, c)-base.asc)
			} else {
				shiftUp = e.constant(opentype.OverbarVerticalGap, c)
			}
			shiftUp += over.desc
			extra = e.constant(opentype.OverbarExtraAscender, c)
		}
		y := base.asc + shiftUp
		b.items = append(b.items, shift(over.items, -lo-attach+loic/2, y)...)
		b.asc = max(b.asc, over.asc+y+extra)
		b.desc = max(b.desc, over.desc-y)
	}
	return b
}

// Stałe wartości style, które sami zapisujemy na <mrow> (MML-009).
const (
	styleOverline = "border-top:0.05em solid;padding-top:0.1em"
	styleBoxed    = "border:0.06em solid;padding:0.2em"
	styleCancel   = "background:linear-gradient(to top left,transparent calc(50% - 0.03em),currentColor calc(50% - 0.03em),currentColor calc(50% + 0.03em),transparent calc(50% + 0.03em))"
)

// decorate rysuje to, co w naszym MathML zapisuje stała wartość style: kreskę nad wzorem, ramkę
// albo skreślenie. Długości są w em pisma elementu.
func (e *engine) decorate(n *mathml.Node, b box, style string, c context) box {
	s := e.size(c.level)
	rect := func(x, y, w, h float64) Item { return Item{Rect: true, X: x, Y: y, W: w, H: h, Color: c.color} }
	switch style {
	case styleOverline:
		line, pad := 0.05*s, 0.1*s
		b.items = append(b.items, rect(0, b.asc+pad, b.w, line))
		b.asc += pad + line
	case styleBoxed:
		line, pad := 0.06*s, 0.2*s
		d := line + pad
		b.items = shift(b.items, d, 0)
		w, top, bottom := b.w+2*d, b.asc+d, -(b.desc + d)
		b.items = append(b.items,
			rect(0, top-line, w, line), rect(0, bottom, w, line),
			rect(0, bottom, line, top-bottom), rect(w-line, bottom, line, top-bottom))
		b.w, b.asc, b.desc = w, top, -bottom
	case styleCancel:
		// kreska od lewego dolnego do prawego górnego rogu, grubości 0,06 em
		h := b.asc + b.desc
		length := max(1e-9, sqrt(b.w*b.w+h*h))
		// wektor prostopadły do przekątnej o długości połowy grubości
		px, py := -h/length*0.03*s, b.w/length*0.03*s
		b.items = append(b.items, Item{X: 0, Y: -b.desc, Color: c.color, Poly: [][2]float64{
			{px, py}, {b.w + px, h + py}, {b.w - px, h - py}, {-px, -py},
		}})
	default:
		e.fail(n, ErrUnsupportedAttribute, `style="`+style+`"`)
	}
	return b
}

func sqrt(v float64) float64 { return math.Sqrt(v) }

// cellStyle to to, co stała lista wartości style mówi o komórce tabeli: wyrównanie, odstępy
// wewnętrzne i kreski (w em pisma podstawowego).
type cellStyle struct {
	align                      int // -1 do lewej, 0 środek, 1 do prawej
	padL, padR, padT, padB     float64
	lineL, lineR, lineT, lineB float64
}

// cssLength czyta długość z deklaracji style: zero albo liczba z jednostką em lub ex.
func (e *engine) cssLength(n *mathml.Node, decl, value string, c context) float64 {
	if num, ok := strings.CutSuffix(value, "ex"); ok {
		f, err := strconv.ParseFloat(num, 64)
		if err != nil || f != f || f < 0 || f > 100 {
			e.fail(n, ErrUnsupportedAttribute, "style: "+decl)
		}
		x := float64(e.font.XHeight)
		if x == 0 {
			x = float64(e.font.UnitsPerEm) / 2
		}
		return f * x / float64(e.font.UnitsPerEm) * e.size(c.level)
	}
	if value != "0" && !strings.HasSuffix(value, "em") || strings.HasPrefix(value, "-") {
		e.fail(n, ErrUnsupportedAttribute, "style: "+decl)
	}
	return e.length(n, "style", value, c)
}

// tableStyle to atrybuty tabeli z MathML 3 (3.5.1), których MathML Core nie ma, a które piszą inne
// narzędzia (KaTeX): odstępy między wierszami i kolumnami, wyrównanie kolumn, kreski i ramka.
// Ostatnia wartość listy obowiązuje dla dalszych wierszy i kolumn.
type tableStyle struct {
	rowGaps, colGaps   []float64
	hasRows, hasCols   bool
	aligns             []int
	rowLines, colLines []bool
	frame              bool
}

// tableRule: grubość kresek tabeli z atrybutów MathML 3; specyfikacja jej nie podaje, bierzemy
// tę, którą sami piszemy dla \hline i kresek array.
const tableRule = 0.04

func pick[T any](list []T, i int, def T) T {
	switch {
	case len(list) == 0:
		return def
	case i < len(list):
		return list[i]
	}
	return list[len(list)-1]
}

// alignments czyta listę columnalign elementu (pusta, gdy atrybutu nie ma).
func (e *engine) alignments(n *mathml.Node) []int {
	v, ok := n.Attr("columnalign")
	if !ok {
		return nil
	}
	var out []int
	for _, f := range strings.Fields(v) {
		switch f {
		case "left":
			out = append(out, -1)
		case "center":
			out = append(out, 0)
		case "right":
			out = append(out, 1)
		default:
			e.fail(n, ErrUnsupportedAttribute, `columnalign="`+v+`"`)
		}
	}
	if len(out) == 0 {
		e.fail(n, ErrUnsupportedAttribute, `columnalign="`+v+`"`)
	}
	return out
}

// baselineOnly: wiersze tabeli stoją na wspólnej linii bazowej; inne wartości rowalign są błędem.
func (e *engine) baselineOnly(n *mathml.Node) {
	if v, ok := n.Attr("rowalign"); ok {
		for _, f := range strings.Fields(v) {
			if f != "baseline" {
				e.fail(n, ErrUnsupportedAttribute, `rowalign="`+v+`"`)
			}
		}
	}
}

func (e *engine) tableStyle(n *mathml.Node, c context) tableStyle {
	var t tableStyle
	gaps := func(name string) ([]float64, bool) {
		v, ok := n.Attr(name)
		if !ok {
			return nil, false
		}
		var out []float64
		for _, f := range strings.Fields(v) {
			out = append(out, max(e.length(n, name, f, c), 0))
		}
		if len(out) == 0 {
			e.fail(n, ErrUnsupportedAttribute, name+`="`+v+`"`)
		}
		return out, true
	}
	lines := func(name string) []bool {
		v, _ := n.Attr(name)
		var out []bool
		for _, f := range strings.Fields(v) {
			switch f {
			case "none":
				out = append(out, false)
			case "solid":
				out = append(out, true)
			default: // dashed: kreski przerywanej nie rysujemy
				e.fail(n, ErrUnsupportedAttribute, name+`="`+v+`"`)
			}
		}
		return out
	}
	t.rowGaps, t.hasRows = gaps("rowspacing")
	t.colGaps, t.hasCols = gaps("columnspacing")
	t.aligns = e.alignments(n)
	t.rowLines, t.colLines = lines("rowlines"), lines("columnlines")
	t.frame = pick(lines("frame"), 0, false)
	e.baselineOnly(n)
	return t
}

// cell czyta styl komórki. Wartości domyślne pochodzą z arkusza MathML Core: treść na środku,
// odstęp wewnętrzny 0,5 ex w pionie i 0,4 em w poziomie.
func (e *engine) cell(n *mathml.Node, s cellStyle, c context) cellStyle {
	e.attrs(n, "style", "columnalign", "rowalign", "columnspan", "rowspan")
	for _, name := range []string{"columnspan", "rowspan"} {
		if v, ok := n.Attr(name); ok && v != "1" {
			e.fail(n, ErrUnsupportedAttribute, name+`="`+v+`"`)
		}
	}
	if a := e.alignments(n); len(a) > 0 {
		s.align = a[0]
	}
	e.baselineOnly(n)
	style, _ := n.Attr("style")
	for _, decl := range strings.Split(style, ";") {
		if decl == "" {
			continue
		}
		if strings.TrimSpace(decl) == "" {
			continue
		}
		name, value, ok := strings.Cut(decl, ":")
		if !ok {
			e.fail(n, ErrUnsupportedAttribute, "style: "+decl)
		}
		name, value = strings.TrimSpace(name), strings.TrimSpace(value)
		switch name {
		case "text-align":
			switch value {
			case "left":
				s.align = -1
			case "right":
				s.align = 1
			case "center":
				s.align = 0
			default:
				e.fail(n, ErrUnsupportedAttribute, "style: "+decl)
			}
		case "justify-items":
			if value != "start" && value != "end" && value != "center" {
				e.fail(n, ErrUnsupportedAttribute, "style: "+decl)
			}
		case "padding-left":
			s.padL = e.cssLength(n, decl, value, c)
		case "padding-right":
			s.padR = e.cssLength(n, decl, value, c)
		case "padding-top":
			s.padT = e.cssLength(n, decl, value, c)
		case "padding-bottom":
			s.padB = e.cssLength(n, decl, value, c)
		case "border-left", "border-right", "border-top", "border-bottom":
			width, solid := strings.CutSuffix(value, " solid")
			if !solid {
				e.fail(n, ErrUnsupportedAttribute, "style: "+decl)
			}
			w := e.cssLength(n, decl, width, c)
			switch name {
			case "border-left":
				s.lineL = w
			case "border-right":
				s.lineR = w
			case "border-top":
				s.lineT = w
			default:
				s.lineB = w
			}
		default:
			e.fail(n, ErrUnsupportedAttribute, "style: "+decl)
		}
	}
	return s
}

// maxCells ogranicza rozmiar tabeli.
const maxCells = 100000

// table składa <mtable> (MathML Core 3.5) jak tabelę CSS bez scalania komórek: kolumna ma szerokość
// najszerszej komórki, komórki wiersza stoją na wspólnej linii bazowej, a środek tabeli leży na
// osi wzoru. Treść komórek jest w stylu tekstowym, chyba że tabela ma displaystyle="true".
func (e *engine) table(n *mathml.Node, c context) box {
	c.vstretch, c.hstretch = nil, nil
	c.hasForm = false
	c.display = false
	c = e.style(n, c)
	ts := e.tableStyle(n, c)
	columns := 0
	for _, row := range n.Children {
		columns = max(columns, len(row.Children))
	}
	padX, padY := e.cssLength(n, "", "0.4em", c), e.cssLength(n, "", "0.5ex", c)
	rule := tableRule * e.size(c.level)
	type placed struct {
		b     box
		s     cellStyle
		color string
	}
	rows := make([][]placed, len(n.Children))
	var widths []float64
	rowAsc := make([]float64, len(rows))
	rowDesc := make([]float64, len(rows))
	cells := 0
	for r, row := range n.Children {
		if row.Name != "mtr" {
			e.fail(row, ErrInvalidStructure, "<"+row.Name+"> directly inside <mtable>")
		}
		e.attrs(row, "columnalign", "rowalign")
		e.baselineOnly(row)
		rowAligns := e.alignments(row)
		rc := e.style(row, c)
		cellNodes := row.Children
		if ts.frame || len(ts.colLines) > 0 || len(ts.rowLines) > 0 {
			// kreski rysujemy przy komórkach, więc krótszy wiersz dopełniamy pustymi
			cellNodes = append(cellNodes[:len(cellNodes):len(cellNodes)], make([]*mathml.Node, columns-len(cellNodes))...)
		}
		for i, cellNode := range cellNodes {
			if cellNode == nil {
				cellNode = &mathml.Node{Name: "mtd", Line: row.Line, Column: row.Column}
			}
			if cellNode.Name != "mtd" {
				e.fail(cellNode, ErrInvalidStructure, "<"+cellNode.Name+"> directly inside <mtr>")
			}
			if cells++; cells > maxCells {
				e.fail(n, ErrUnsupportedElement, "a table with more than "+strconv.Itoa(maxCells)+" cells")
			}
			cc := e.style(cellNode, rc)
			// domyślne odstępy z arkusza MathML Core; odstęp z atrybutu tabeli dzielimy po połowie
			// między sąsiednie komórki, a kreska stoi w jego środku
			base := cellStyle{padL: padX, padR: padX, padT: padY, padB: padY}
			base.align = pick(rowAligns, i, pick(ts.aligns, i, 0))
			last, bottom := i == columns-1, r == len(n.Children)-1
			if ts.hasCols {
				if i > 0 {
					base.padL = pick(ts.colGaps, i-1, 0) / 2
				}
				if !last {
					base.padR = pick(ts.colGaps, i, 0) / 2
				}
			}
			if ts.hasRows {
				if r > 0 {
					base.padT = pick(ts.rowGaps, r-1, 0) / 2
				}
				if !bottom {
					base.padB = pick(ts.rowGaps, r, 0) / 2
				}
			}
			if !last && pick(ts.colLines, i, false) || last && ts.frame {
				base.lineR = rule
			}
			if !bottom && pick(ts.rowLines, r, false) || bottom && ts.frame {
				base.lineB = rule
			}
			if ts.frame && i == 0 {
				base.lineL = rule
			}
			if ts.frame && r == 0 {
				base.lineT = rule
			}
			s := e.cell(cellNode, base, cc)
			b := e.row(cellNode, cellNode.Children, cc, true)
			rows[r] = append(rows[r], placed{b, s, cc.color})
			if i == len(widths) {
				widths = append(widths, 0)
			}
			widths[i] = max(widths[i], s.lineL+s.padL+b.w+s.padR+s.lineR)
			rowAsc[r] = max(rowAsc[r], s.lineT+s.padT+b.asc)
			rowDesc[r] = max(rowDesc[r], b.desc+s.padB+s.lineB)
		}
	}
	height := 0.0
	for r := range rows {
		height += rowAsc[r] + rowDesc[r]
	}
	axis := e.constant(opentype.AxisHeight, c)
	out := box{asc: height/2 + axis, desc: height/2 - axis}
	for _, w := range widths {
		out.w += w
	}
	top := out.asc
	for r, row := range rows {
		x := 0.0
		baseline := top - rowAsc[r]
		bottom := baseline - rowDesc[r]
		for i, cell := range row {
			s, w := cell.s, widths[i]
			inner := w - s.lineL - s.padL - s.padR - s.lineR
			dx := s.lineL + s.padL
			switch s.align {
			case 0:
				dx += (inner - cell.b.w) / 2
			case 1:
				dx += inner - cell.b.w
			}
			out.items = append(out.items, shift(cell.b.items, x+dx, baseline)...)
			rule := func(rx, ry, rw, rh float64) {
				if rw > 0 && rh > 0 {
					out.items = append(out.items, Item{Rect: true, X: rx, Y: ry, W: rw, H: rh, Color: cell.color})
				}
			}
			rule(x, bottom, s.lineL, top-bottom)
			rule(x+w-s.lineR, bottom, s.lineR, top-bottom)
			rule(x, top-s.lineT, w, s.lineT)
			rule(x, bottom, w, s.lineB)
			x += w
		}
		top = bottom
	}
	return out
}

// pairShifts liczy przesunięcia pary indeksów dolnego i górnego przy podstawie tak, jak dla
// <msubsup> (MathML Core 3.4.1.4).
func (e *engine) pairShifts(base, sub, sup box, c context) (subShift, supShift float64) {
	subShift = max(e.constant(opentype.SubscriptShiftDown, c),
		sub.asc-e.constant(opentype.SubscriptTopMax, c),
		e.constant(opentype.SubscriptBaselineDropMin, c)+base.desc)
	up := opentype.SuperscriptShiftUp
	if c.compact {
		up = opentype.SuperscriptShiftUpCramped
	}
	supShift = max(e.constant(up, c),
		e.constant(opentype.SuperscriptBottomMin, c)+sup.desc,
		base.asc-e.constant(opentype.SuperscriptBaselineDropMax, c))
	gap := (subShift - sub.asc) + (supShift - sup.desc)
	if least := e.constant(opentype.SubSuperscriptGapMin, c); gap < least {
		if d := e.constant(opentype.SuperscriptBottomMaxWithSubscript, c) - (supShift - sup.desc); d > 0 {
			d = minf(d, least-gap)
			supShift += d
			gap += d
		}
		if d := least - gap; d > 0 {
			subShift += d
		}
	}
	return subShift, supShift
}

// maxScriptPairs ogranicza liczbę par indeksów jednego elementu.
const maxScriptPairs = 1000

// multiscripts składa <mmultiscripts> (MathML Core 3.4.3): pary indeksów za podstawą i, po
// elemencie <mprescripts/>, przed nią. Wszystkie pary mają wspólne przesunięcia.
func (e *engine) multiscripts(n *mathml.Node, c context) box {
	if len(n.Children) == 0 {
		e.fail(n, ErrInvalidStructure, "<mmultiscripts> has no base")
	}
	var post, pre []*mathml.Node
	seenPre := false
	for _, k := range n.Children[1:] {
		switch {
		case k.Name == "mprescripts" && !seenPre && len(k.Children) == 0:
			seenPre = true
		case k.Name == "mprescripts":
			e.fail(k, ErrInvalidStructure, "a second or non-empty <mprescripts>")
		case seenPre:
			pre = append(pre, k)
		default:
			post = append(post, k)
		}
	}
	if len(post)%2 != 0 || len(pre)%2 != 0 || len(post)+len(pre) > 2*maxScriptPairs {
		e.fail(n, ErrInvalidStructure, "the scripts of <mmultiscripts> do not come in pairs")
	}
	base := e.node(n.Children[0], c)
	sc := c
	sc.level++
	sc.display = false
	sc.hasForm = false
	sc.vstretch, sc.hstretch = nil, nil
	subContext := sc
	subContext.compact = true
	type pair struct{ sub, sup box }
	layoutPairs := func(nodes []*mathml.Node) []pair {
		var out []pair
		for i := 0; i < len(nodes); i += 2 {
			out = append(out, pair{e.node(nodes[i], subContext), e.node(nodes[i+1], sc)})
		}
		return out
	}
	prePairs, postPairs := layoutPairs(pre), layoutPairs(post)
	subShift, supShift := 0.0, 0.0
	for _, p := range append(append([]pair{}, prePairs...), postPairs...) {
		a, b := e.pairShifts(base, p.sub, p.sup, c)
		subShift, supShift = max(subShift, a), max(supShift, b)
	}
	largeOp := base.op != nil && base.op.largeOp
	italic, largeItalic := base.italic, 0.0
	if largeOp {
		italic, largeItalic = 0, base.italic
	}
	after := e.constant(opentype.SpaceAfterScript, c)
	out := box{asc: base.asc, desc: base.desc, op: base.op}
	place := func(p pair, subX, supX float64) {
		out.items = append(out.items, shift(p.sub.items, subX, -subShift)...)
		out.items = append(out.items, shift(p.sup.items, supX, supShift)...)
		out.asc = max(out.asc, p.sub.asc-subShift, p.sup.asc+supShift)
		out.desc = max(out.desc, p.sub.desc+subShift, p.sup.desc-supShift)
	}
	x := 0.0
	for _, p := range prePairs {
		x += after
		w := max(p.sub.w, p.sup.w)
		place(p, x+w-p.sub.w, x+w-p.sup.w)
		x += w
	}
	out.items = append(out.items, shift(base.items, x, 0)...)
	x += base.w
	out.w = x
	for _, p := range postPairs {
		place(p, x-largeItalic, x+italic)
		out.w = max(out.w, x+p.sub.w-largeItalic, x+p.sup.w+italic)
		x += max(p.sub.w, p.sup.w) + after
		out.w = max(out.w, x)
	}
	return out
}
