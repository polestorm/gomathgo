package formula

import "unicode/utf8"

// Odstępy TeX-a w em (3, 4 i 5 mu).
const (
	thinSpace   = "0.1667em"
	mediumSpace = "0.2222em"
	thickSpace  = "0.2778em"
)

// Stała lista wartości atrybutu style. MathML Core nie ma atrybutów wyrównania kolumn, ramki ani
// odstępu ujemnego; zostawia je CSS (docs/adr/0002-mathml-mapping.md). Wartości nie zależą od
// wejścia.
const (
	styleLeft      = "text-align:left;justify-items:start"
	styleRight     = "text-align:right;justify-items:end"
	stylePairRight = "text-align:right;justify-items:end;padding-right:0"
	stylePairLeft  = "text-align:left;justify-items:start;padding-left:0"
	// alignat: amsmath nie daje odstępu także między parami kolumn (odstępy pisze autor)
	styleTightRight = "text-align:right;justify-items:end;padding-left:0;padding-right:0"
	styleTightLeft  = "text-align:left;justify-items:start;padding-left:0;padding-right:0"
	styleBox        = "border:0.06em solid;padding:0.2em"
	styleOverline   = "border-top:0.05em solid;padding-top:0.1em"
	// \cancel: kreska od lewego dolnego do prawego górnego rogu, grubości 0,06 em
	styleCancel = "background:linear-gradient(to top left,transparent calc(50% - 0.03em),currentColor calc(50% - 0.03em),currentColor calc(50% + 0.03em),transparent calc(50% + 0.03em))"
	// Kreski w array. Odstęp od kreski równy domyślnemu odstępowi komórki (MathML Core, arkusz
	// przeglądarki: padding 0.5ex 0.4em) podajemy wprost, bo Firefox zeruje go na zewnętrznych
	// krawędziach tabeli i treść dotykała tam kreski.
	styleRuleLeft   = "border-left:0.04em solid;padding-left:0.4em"
	styleRuleRight  = "border-right:0.04em solid;padding-right:0.4em"
	styleRuleTop    = "border-top:0.04em solid;padding-top:0.5ex"
	styleRuleBottom = "border-bottom:0.04em solid;padding-bottom:0.5ex"
	styleNegPrefix  = "margin-left:"
	xmlns           = "http://www.w3.org/1998/Math/MathML"
	applyFunction   = "<mo>&#x2061;</mo>"
	emptyRow        = "<mrow></mrow>"
	zeroSpaceAttrs  = ` lspace="0" rspace="0"`
	stretchyAttrs   = ` stretchy="true" symmetric="true"`
	noStretchAttr   = ` stretchy="false"`
	uprightAttr     = ` mathvariant="normal"`
	displayAttrs    = ` displaystyle="true" scriptlevel="0"`
	textStyleAttrs  = ` displaystyle="false" scriptlevel="0"`
	scriptAttrs     = ` displaystyle="false" scriptlevel="1"`
	scriptScriptAtt = ` displaystyle="false" scriptlevel="2"`
)

var negativeSpaces = map[string]string{
	"-0.1667em": "margin-left:-0.1667em",
	"-0.2222em": "margin-left:-0.2222em",
	"-0.2778em": "margin-left:-0.2778em",
}

type writer struct {
	buf []byte
	// layout: wynik dla własnego silnika składu, nie dla przeglądarki (internal/hook)
	layout bool
}

func (w *writer) str(s string) { w.buf = append(w.buf, s...) }

// text zapisuje tekst pochodzący z wejścia. Znaki niewidoczne idą jako odwołania liczbowe, żeby
// wynik dało się czytać.
func (w *writer) text(s string) {
	for _, r := range s {
		switch r {
		case '&':
			w.str("&amp;")
		case '<':
			w.str("&lt;")
		case '>':
			w.str("&gt;")
		case '"':
			w.str("&quot;")
		case '\'':
			w.str("&#39;")
		case 0xA0:
			w.str("&#xA0;")
		default:
			w.buf = utf8.AppendRune(w.buf, r)
		}
	}
}

func (w *writer) element(tag, attrs, text string) {
	w.str("<")
	w.str(tag)
	w.str(attrs)
	w.str(">")
	w.text(text)
	w.str("</")
	w.str(tag)
	w.str(">")
}

// isFunc: nazwa funkcji, także z indeksami albo dopiskiem (\underset{x}{\operatorname{argmin}}).
func isFunc(n *node) bool {
	for n.kind == nScript || n.kind == nStack || n.kind == nRow && !n.fenced && len(n.kids) == 1 {
		n = n.kids[0]
	}
	return n.kind == nFunc || n.kind == nClass && n.class == cOp
}

// nextClass: klasa następnego atomu w liście; odstępy nie są atomami.
func nextClass(kids []*node, i int) class {
	for i++; i < len(kids); i++ {
		if kids[i].kind != nSpace {
			return kids[i].class
		}
	}
	return cNone
}

// row zapisuje listę. Stosuje dwie reguły TeX-a, których przeglądarka sama nie zna
// (The TeXbook, rozdział 18 i dodatek G):
//   - działanie dwuargumentowe bez lewego albo prawego argumentu jest zwykłym znakiem,
//   - nazwa funkcji dostaje wąski odstęp od sąsiedniego zwykłego atomu.
//   - między dwiema sąsiednimi relacjami nie ma odstępu.
func (w *writer) row(kids []*node, prev class) {
	prevFunc := false
	// onlyText: przed bieżącym atomem stoi w wierszu sam tekst (i odstępy). MathML Core pomija
	// mtext i mspace, gdy ustala postać operatora (3.2.4.2), więc działanie po samym tekście
	// (`\text{A} + \text{B}`) byłoby operatorem przedrostkowym bez odstępów; zapisujemy mu
	// postać wrostkową wprost. To samo dotyczy pustej grupy (`{} + x`), która w TeX-u jest atomem,
	// a w MathML pustym, pomijanym wierszem.
	onlyText, any := true, false
	for i, n := range kids {
		if n.kind == nSpace {
			w.node(n, false)
			any = true
			continue
		}
		cl := n.class
		tight := false
		if cl == cBin {
			switch prev {
			case cNone, cBin, cOp, cRel, cOpen, cPunct:
				tight = true
			}
			switch nextClass(kids, i) {
			case cNone, cRel, cClose, cPunct:
				tight = true
			}
			if tight {
				cl = cOrd
			}
		}
		if prevFunc {
			switch cl {
			case cOrd, cInner, cOpen, cOp:
				w.str(applyFunction)
			}
			if cl == cOrd || cl == cInner || isFunc(n) {
				w.space(thinSpace)
			}
		} else if isFunc(n) {
			switch prev {
			case cOrd, cClose, cInner:
				w.space(thinSpace)
			}
		}
		switch {
		case n.kind == nStyle:
			w.style(n, prev)
		case n.kind == nOper && cl == cRel && (prev == cRel || nextClass(kids, i) == cRel):
			// dwie sąsiednie relacje stoją bez odstępu między sobą (The TeXbook, tabela odstępów
			// w rozdziale 18): `:=`, `\leq =`
			o := *n
			if o.lspace == "" {
				o.lspace, o.rspace = thickSpace, thickSpace
			}
			if prev == cRel {
				o.lspace = "0"
			}
			if nextClass(kids, i) == cRel {
				o.rspace = "0"
			}
			w.oper(&o, false, "")
		case n.kind == nOper && cl == cBin && onlyText && any && n.form == "":
			o := *n
			o.form = "infix"
			w.oper(&o, false, "")
		default:
			w.node(n, tight)
		}
		if n.kind != nText && !(n.kind == nRow && !n.fenced && len(n.kids) == 0) { // tekst albo pusta grupa {}
			onlyText = false
		}
		any = true
		prev, prevFunc = cl, isFunc(n)
	}
}

func (w *writer) space(width string) {
	switch {
	case width == "nbsp":
		w.str("<mtext>&#xA0;</mtext>")
	case width[0] == '-':
		w.str(`<mspace style="`)
		w.str(negativeSpaces[width])
		w.str(`"/>`)
	default:
		w.str(`<mspace width="`)
		w.str(width)
		w.str(`"/>`)
	}
}

func (w *writer) style(n *node, prev class) {
	w.str("<mstyle")
	switch {
	case n.color != "":
		w.str(` mathcolor="`)
		w.str(n.color)
		w.str(`"`)
		w.str(">")
		w.row(n.kids, prev)
		w.str("</mstyle>")
		return
	}
	switch n.text {
	case "displaystyle":
		w.str(displayAttrs)
	case "textstyle":
		w.str(textStyleAttrs)
	case "scriptstyle":
		w.str(scriptAttrs)
	default:
		w.str(scriptScriptAtt)
	}
	w.str(">")
	w.row(n.kids, prev)
	w.str("</mstyle>")
}

// solo zapisuje argument jako dokładnie jeden element. Operator, który jest w argumencie sam,
// traci odstępy (w TeX-u {=} jest zwykłym atomem).
func (w *writer) solo(n *node) {
	for n.kind == nRow && !n.fenced && len(n.kids) == 1 {
		n = n.kids[0]
	}
	if n.kind == nRow {
		if len(n.kids) == 0 {
			w.str(emptyRow)
			return
		}
		w.str("<mrow>")
		w.row(n.kids, cNone)
		w.str("</mrow>")
		return
	}
	w.node(n, true)
}

func (w *writer) oper(n *node, tight bool, movable string) {
	w.str("<mo")
	if n.form != "" {
		w.str(` form="`)
		w.str(n.form)
		w.str(`"`)
	}
	switch {
	case n.explicit:
		w.str(stretchyAttrs)
	case n.stretchy < 0:
		w.str(noStretchAttr)
	}
	if n.size != "" {
		w.str(` minsize="`)
		w.str(n.size)
		w.str(`" maxsize="`)
		w.str(n.size)
		w.str(`"`)
	}
	switch {
	case n.lspace != "" && !tight:
		w.str(` lspace="`)
		w.str(n.lspace)
		w.str(`" rspace="`)
		w.str(n.rspace)
		w.str(`"`)
	case tight || n.explicit || n.class == cOrd:
		w.str(zeroSpaceAttrs)
	}
	if movable != "" {
		w.str(` movablelimits="`)
		w.str(movable)
		w.str(`"`)
	}
	w.str(">")
	w.text(n.text)
	w.str("</mo>")
}

// base zapisuje podstawę indeksów albo dopisku. Operator w tej roli zachowuje swoje odstępy:
// przeglądarka przenosi je na cały element (operator „ozdobiony”, MathML Core 3.2.4.1).
func (w *writer) base(n *node) {
	b := n
	for b.kind == nRow && !b.fenced && len(b.kids) == 1 {
		b = b.kids[0]
	}
	if b.kind == nOper {
		w.oper(b, false, "")
		return
	}
	w.solo(n)
}

// stackBase zapisuje podstawę \\overset, \\underset i \\stackrel. Strzałka albo inny znak, który
// słownik operatorów ma za rozciągany, dostaje stretchy="false": inaczej przeglądarka traktuje go
// jak operator rozciągany w poziomie i odsuwa dopisek (w TeX-u podstawa się nie rozciąga).
func (w *writer) stackBase(n *node) {
	b := n
	for b.kind == nRow && !b.fenced && len(b.kids) == 1 {
		b = b.kids[0]
	}
	if b.kind == nOper && b.stretchy == 0 && !b.explicit {
		o := *b
		o.stretchy = -1
		w.oper(&o, false, "")
		return
	}
	w.base(n)
}

// scriptBase zapisuje podstawę z indeksami nad i pod.
func (w *writer) scriptBase(n *node, fixed bool) {
	base := n
	for base.kind == nRow && !base.fenced && len(base.kids) == 1 {
		base = base.kids[0]
	}
	switch base.kind {
	case nFunc:
		movable := "true"
		if fixed {
			movable = "false"
		}
		w.oper(&node{kind: nOper, class: cOp, text: base.text}, true, movable)
	case nOper:
		movable := ""
		if fixed {
			movable = "false"
		}
		w.oper(base, false, movable)
	default:
		w.solo(n)
	}
}

func (w *writer) node(n *node, tight bool) {
	switch n.kind {
	case nIdent:
		attrs := ""
		if n.upright && utf8.RuneCountInString(n.text) == 1 {
			attrs = uprightAttr
		}
		w.element("mi", attrs, n.text)
	case nNumber:
		w.element("mn", "", n.text)
	case nOper:
		if tight && n.class != cBin && n.class != cRel && n.class != cPunct {
			tight = false // tylko te klasy tracą odstępy, gdy stoją same
		}
		w.oper(n, tight, "")
	case nText:
		w.element("mtext", "", n.text)
	case nSpace:
		w.space(n.text)
	case nFunc:
		w.element("mi", "", n.text)
	case nRow:
		if n.fenced {
			w.str("<mrow>")
			w.row(n.kids, cNone)
			w.str("</mrow>")
			return
		}
		w.solo(n)
	case nStyle:
		w.style(n, cNone)
	case nFrac:
		w.str("<mfrac")
		if n.noLine {
			w.str(` linethickness="0"`)
		}
		switch n.style {
		case "d":
			w.str(displayAttrs)
		case "t":
			w.str(textStyleAttrs)
		}
		w.str(">")
		w.solo(n.kids[0])
		w.solo(n.kids[1])
		w.str("</mfrac>")
	case nSqrt:
		if len(n.kids) == 1 {
			w.str("<msqrt>")
			w.solo(n.kids[0])
			w.str("</msqrt>")
			return
		}
		w.str("<mroot>")
		w.solo(n.kids[0])
		w.solo(n.kids[1])
		w.str("</mroot>")
	case nScript:
		w.script(n)
	case nMulti:
		w.str("<mmultiscripts>")
		w.solo(n.kids[0])
		w.str("<mprescripts/>")
		w.solo(n.sub)
		w.solo(n.sup)
		w.str("</mmultiscripts>")
	case nAccent:
		a := n.accent
		if a.rule {
			w.str(`<mrow style="` + styleOverline + `">`)
			if k := n.kids[0]; k.kind == nRow && !k.fenced {
				w.row(k.kids, cNone)
			} else {
				w.node(k, true)
			}
			w.str("</mrow>")
			return
		}
		tag, attr := "mover", ` accent="true"`
		if a.under {
			tag, attr = "munder", ` accentunder="true"`
		}
		if a.plain {
			attr = ""
		}
		w.str("<" + tag + attr + ">")
		w.solo(n.kids[0])
		mark := &node{kind: nOper, class: cOrd, text: a.mark, stretchy: -1}
		if a.stretchy {
			mark.stretchy = 1
		}
		w.accentMark(mark)
		w.str("</" + tag + ">")
	case nStack:
		tag := "mover"
		if n.text == "underset" {
			tag = "munder"
		}
		w.str("<" + tag + ">")
		w.stackBase(n.kids[0])
		w.solo(n.kids[1])
		w.str("</" + tag + ">")
	case nPhantom:
		switch n.text {
		case "h":
			w.str(`<mpadded height="0" depth="0"><mphantom>`)
		case "v":
			w.str(`<mpadded width="0"><mphantom>`)
		default:
			w.str("<mphantom>")
		}
		w.solo(n.kids[0])
		w.str("</mphantom>")
		if n.text != "p" {
			w.str("</mpadded>")
		}
	case nBoxed:
		w.str(`<mrow style="` + styleBox + `">`)
		w.solo(n.kids[0])
		w.str("</mrow>")
	case nCancel:
		w.str(`<mrow style="` + styleCancel + `">`)
		w.solo(n.kids[0])
		w.str("</mrow>")
	case nTable:
		if n.env.small {
			w.str("<mstyle" + scriptAttrs + ">")
			w.table(n)
			w.str("</mstyle>")
			return
		}
		w.table(n)
	case nClass:
		w.classed(n, tight)
	case nArrow:
		tag := "mover"
		if n.sub != nil {
			tag = "munderover"
		}
		w.str("<" + tag + `><mo stretchy="true">`)
		w.text(n.text)
		w.str("</mo>")
		if n.sub != nil {
			w.padded(n.sub)
		}
		w.padded(n.kids[0])
		w.str("</" + tag + ">")
	}
}

// padded zapisuje napis nad albo pod strzałką z odstępem po bokach, żeby strzałka była od niego dłuższa.
func (w *writer) padded(n *node) {
	w.str("<mrow>")
	w.space(thickSpace)
	w.solo(n)
	w.space(thickSpace)
	w.str("</mrow>")
}

// classed zapisuje argument \mathrel, \mathbin, \mathop albo \mathord. Sam operator dostaje odstępy
// swojej nowej klasy atrybutami; inna zawartość dostaje je jako <mspace> po obu stronach.
func (w *writer) classed(n *node, tight bool) {
	gap := ""
	switch n.class {
	case cRel:
		gap = thickSpace
	case cBin:
		gap = mediumSpace
	}
	if tight || gap == "" {
		w.solo(n.kids[0])
		return
	}
	inner := n.kids[0]
	for inner.kind == nRow && !inner.fenced && len(inner.kids) == 1 {
		inner = inner.kids[0]
	}
	if inner.kind == nOper {
		o := *inner
		o.class, o.lspace, o.rspace = n.class, gap, gap
		w.oper(&o, false, "")
		return
	}
	w.str("<mrow>")
	w.space(gap)
	w.solo(n.kids[0])
	w.space(gap)
	w.str("</mrow>")
}

func (w *writer) accentMark(n *node) {
	if n.stretchy > 0 {
		w.str(`<mo stretchy="true"` + zeroSpaceAttrs + ">")
	} else {
		w.str("<mo" + noStretchAttr + zeroSpaceAttrs + ">")
	}
	if w.layout && n.text == "~" && n.stretchy > 0 {
		// \widetilde: przeglądarki rozciągają tyldę ASCII własnymi środkami, a czcionka ma warianty
		// tylko dla znaku łączącego (ADR 0007)
		w.text("\u0303")
	} else {
		w.text(n.text)
	}
	w.str("</mo>")
}

func (w *writer) script(n *node) {
	var tag string
	switch {
	case n.under && n.sub != nil && n.sup != nil:
		tag = "munderover"
	case n.under && n.sub != nil:
		tag = "munder"
	case n.under:
		tag = "mover"
	case n.sub != nil && n.sup != nil:
		tag = "msubsup"
	case n.sub != nil:
		tag = "msub"
	default:
		tag = "msup"
	}
	w.str("<" + tag + ">")
	if n.under {
		w.scriptBase(n.kids[0], n.fixed)
	} else {
		w.base(n.kids[0])
	}
	if n.sub != nil {
		w.solo(n.sub)
	}
	if n.sup != nil {
		w.solo(n.sup)
	}
	w.str("</" + tag + ">")
}

func (w *writer) table(n *node) {
	env := n.env
	fenced := env.open != "" || env.close != ""
	if fenced {
		w.str("<mrow>")
		if env.open != "" {
			w.element("mo", ` form="prefix"`, env.open)
		}
	}
	if env.display {
		w.str(`<mtable displaystyle="true">`)
	} else {
		w.str("<mtable>")
	}
	for r, cells := range n.rows {
		w.str("<mtr>")
		for i, cell := range cells {
			align := n.cols[i%len(n.cols)]
			if n.vlines != nil || n.hlines != nil {
				w.ruledCell(n, r, i, align)
				w.row(cell.kids, cNone)
				w.str("</mtd>")
				continue
			}
			switch {
			case align == 'r' && env.count:
				w.str(`<mtd columnalign="right" style="` + styleTightRight + `">`)
			case align == 'l' && env.count:
				w.str(`<mtd columnalign="left" style="` + styleTightLeft + `">`)
			case align == 'r' && env.pairs:
				w.str(`<mtd columnalign="right" style="` + stylePairRight + `">`)
			case align == 'l' && env.pairs:
				w.str(`<mtd columnalign="left" style="` + stylePairLeft + `">`)
			case align == 'r':
				w.str(`<mtd columnalign="right" style="` + styleRight + `">`)
			case align == 'l':
				w.str(`<mtd columnalign="left" style="` + styleLeft + `">`)
			default:
				w.str("<mtd>")
			}
			w.row(cell.kids, cNone)
			w.str("</mtd>")
		}
		w.str("</mtr>")
	}
	w.str("</mtable>")
	if fenced {
		if env.close != "" {
			w.element("mo", ` form="postfix"`, env.close)
		}
		w.str("</mrow>")
	}
}

// ruledCell otwiera komórkę tabeli array z kreskami. Wartość style składa się ze stałych kawałków
// w stałej kolejności: wyrównanie, kreska lewa, prawa, górna, dolna.
func (w *writer) ruledCell(n *node, r, i int, align byte) {
	var parts []string
	w.str("<mtd")
	switch align {
	case 'r':
		w.str(` columnalign="right"`)
		parts = append(parts, styleRight)
	case 'l':
		w.str(` columnalign="left"`)
		parts = append(parts, styleLeft)
	}
	if i == 0 && len(n.vlines) > 0 && n.vlines[0] {
		parts = append(parts, styleRuleLeft)
	}
	if i+1 < len(n.vlines) && n.vlines[i+1] {
		parts = append(parts, styleRuleRight)
	}
	if n.hlines[r] {
		parts = append(parts, styleRuleTop)
	}
	if r == len(n.rows)-1 && n.hlines[len(n.rows)] {
		parts = append(parts, styleRuleBottom)
	}
	if len(parts) > 0 {
		w.str(` style="`)
		for k, part := range parts {
			if k > 0 {
				w.str(";")
			}
			w.str(part)
		}
		w.str(`"`)
	}
	w.str(">")
}

func render(root *node, display, layout bool) []byte {
	w := &writer{buf: make([]byte, 0, 256), layout: layout}
	w.str(`<math xmlns="` + xmlns + `" display="`)
	if display {
		w.str("block")
	} else {
		w.str("inline")
	}
	w.str(`">`)
	w.row(root.kids, cNone)
	w.str("</math>")
	return w.buf
}
