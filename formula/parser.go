package formula

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

type parser struct {
	lx      lexer
	tok     token
	has     bool
	depth   int
	variant variant
	strict  bool // tylko LaTeX i amsmath: skróty Wikipedii są błędem
}

// lookup szuka polecenia symbolu: w tabeli LaTeX-a, a poza trybem ścisłym także wśród skrótów Wikipedii.
func (p *parser) lookup(name string) (symbol, bool) {
	if s, ok := symbols[name]; ok {
		return s, true
	}
	if !p.strict {
		if s, ok := wikiSymbols[name]; ok {
			return s, true
		}
	}
	return symbol{}, false
}

func (p *parser) peek() token {
	if !p.has {
		p.tok = p.lx.next()
		p.has = true
	}
	return p.tok
}

func (p *parser) next() token {
	t := p.peek()
	p.has = false
	return t
}

func (p *parser) enter(pos int) {
	p.depth++
	if p.depth > MaxNestingDepth {
		fail(ErrNestingTooDeep, pos, "", "")
	}
}

func (p *parser) leave() { p.depth-- }

func tokenText(t token) string {
	switch t.kind {
	case tCmd:
		return `\` + t.name
	case tChar:
		return string(t.r)
	case tOpen:
		return "{"
	case tClose:
		return "}"
	case tSup:
		return "^"
	case tSub:
		return "_"
	case tAlign:
		return "&"
	case tPrime:
		return "'"
	}
	return ""
}

// unexpected zgłasza element, który kończy listę w miejscu, gdzie nikt na niego nie czeka.
func unexpected(t token) {
	switch {
	case t.kind == tClose:
		fail(ErrUnbalancedBraces, t.pos, "}", "no matching {")
	case t.kind == tAlign, t.kind == tCmd && t.name == `\`:
		fail(ErrMisplacedAlignment, t.pos, tokenText(t), "only allowed inside an environment")
	case t.kind == tCmd && t.name == "end":
		fail(ErrUnbalancedEnvironment, t.pos, `\end`, `no matching \begin`)
	case t.kind == tCmd:
		fail(ErrUnbalancedDelimiters, t.pos, `\`+t.name, `no matching \left`)
	}
	fail(ErrMissingArgument, t.pos, tokenText(t), "")
}

func isTerminator(t token) bool {
	if t.kind != tCmd {
		return false
	}
	switch t.name {
	case "right", "middle", "end", `\`:
		return true
	}
	return false
}

var styles = map[string]bool{
	"displaystyle": true, "textstyle": true, "scriptstyle": true, "scriptscriptstyle": true,
}

// parseList czyta elementy do znaku, który kończy listę: końca źródła, „}”, „&”, \\, \right,
// \middle, \end, a w argumencie opcjonalnym także „]”. Znaku końca nie zjada.
func (p *parser) parseList(optional bool) []*node {
	return p.parseItems(optional, true)
}

// infixFractions: ułamki z plain TeX pisane między licznikiem a mianownikiem; dzielą całą grupę.
var infixFractions = map[string]bool{"over": true, "atop": true, "choose": true}

// parseItems to parseList z jedną różnicą: mianownik ułamka pisanego przez \over nie może
// zawierać następnego takiego polecenia (TeX uznaje to za dwuznaczne).
func (p *parser) parseItems(optional, infix bool) []*node {
	// przełącznik kroju (\rm, \bf…) działa do końca tej listy
	defer func(v variant) { p.variant = v }(p.variant)
	var l list
	for {
		t := p.peek()
		switch t.kind {
		case tEOF, tClose, tAlign:
			return l.done()
		case tChar:
			if optional && t.r == ']' {
				return l.done()
			}
		case tCmd:
			if isTerminator(t) {
				return l.done()
			}
			if v, ok := fontSwitches[t.name]; ok {
				p.next()
				p.variant = v
				continue
			}
			if t.name == "color" {
				// kolor, jak przełącznik stylu, obejmuje resztę listy
				p.next()
				p.enter(t.pos)
				n := &node{kind: nStyle, class: cOrd, color: p.colorName(t), kids: p.parseItems(optional, infix)}
				p.leave()
				l.add(n)
				return l.done()
			}
			if infixFractions[t.name] {
				if !infix {
					fail(ErrInvalidArgument, t.pos, `\`+t.name, "ambiguous: a second fraction in one group; use braces")
				}
				p.next()
				p.enter(t.pos)
				n := &node{kind: nFrac, class: cOrd, noLine: t.name != "over"}
				n.kids = []*node{row(l.done()), row(p.parseItems(optional, false))}
				p.leave()
				if t.name == "choose" {
					n = parenthesized(n)
				}
				return []*node{n}
			}
			if styles[t.name] {
				// przełącznik stylu obejmuje resztę listy; liczymy go do głębokości, bo
				// każdy kolejny zagnieżdża drzewo
				p.next()
				p.enter(t.pos)
				n := &node{kind: nStyle, class: cOrd, text: t.name, kids: p.parseItems(optional, infix)}
				p.leave()
				l.add(n)
				return l.done()
			}
		}
		l.add(p.parseItem())
	}
}

// list zbiera elementy i skleja sąsiednie cyfry w jedną liczbę, a litery kroju tekstowego w jeden
// wyraz. Tekst sklejamy w buforze, bo dopisywanie do napisu dałoby czas kwadratowy.
type list struct {
	out []*node
	run *node
	buf strings.Builder
}

func (l *list) add(n *node) {
	mergeable := n.kind == nNumber || n.kind == nIdent && n.word
	if l.run != nil && mergeable && l.run.kind == n.kind && l.run.v == n.v {
		l.buf.WriteString(n.text)
		return
	}
	l.flush()
	l.out = append(l.out, n)
	if mergeable {
		l.run = n
		l.buf.WriteString(n.text)
	}
}

func (l *list) flush() {
	if l.run != nil {
		l.run.text = l.buf.String()
		l.buf.Reset()
		l.run = nil
	}
}

func (l *list) done() []*node {
	l.flush()
	return l.out
}

func (p *parser) parseItem() *node {
	t := p.peek()
	var base *node
	if t.kind == tSup || t.kind == tSub || t.kind == tPrime {
		base = row(nil) // indeks bez podstawy: podstawa pusta, jak w TeX-u
	} else {
		p.next()
		base = p.atom(t)
	}
	return p.scripts(base)
}

func primes(n int) string {
	switch n {
	case 1:
		return "′"
	case 2:
		return "″"
	case 3:
		return "‴"
	case 4:
		return "⁗"
	}
	return strings.Repeat("′", n)
}

func (p *parser) scripts(base *node) *node {
	var sub, sup *node
	limits := 0
	for {
		t := p.peek()
		switch {
		case t.kind == tSup:
			if sup != nil {
				fail(ErrDoubleSuperscript, t.pos, "^", "")
			}
			p.next()
			sup = p.parseArg(t)
			continue
		case t.kind == tSub:
			if sub != nil {
				fail(ErrDoubleSubscript, t.pos, "_", "")
			}
			p.next()
			sub = p.parseArg(t)
			continue
		case t.kind == tPrime:
			if sup != nil {
				fail(ErrDoubleSuperscript, t.pos, "'", "")
			}
			n := 0
			for p.peek().kind == tPrime {
				p.next()
				n++
			}
			sup = &node{kind: nOper, class: cOrd, text: primes(n)}
			if u := p.peek(); u.kind == tSup {
				p.next()
				sup = row([]*node{sup, p.parseArg(u)})
			}
			continue
		case t.kind == tCmd && (t.name == "limits" || t.name == "nolimits"):
			isOp := base.kind == nFunc || (base.kind == nOper || base.kind == nClass) && base.class == cOp
			if !isOp || sub != nil || sup != nil {
				fail(ErrMisplacedLimits, t.pos, `\`+t.name, "must directly follow an operator")
			}
			p.next()
			limits = 1
			if t.name == "nolimits" {
				limits = -1
			}
			continue
		}
		break
	}
	if sub == nil && sup == nil {
		return base
	}
	n := &node{kind: nScript, class: base.class, kids: []*node{base}, sub: sub, sup: sup}
	switch {
	case limits != 0:
		n.under = limits > 0
		n.fixed = limits > 0
	case base.kind == nOper || base.kind == nFunc || base.kind == nClass:
		n.under = base.limits
	case base.kind == nAccent:
		n.under = base.accent.brace
	}
	return n
}

// parseArg czyta argument: grupę albo jeden element bez indeksów.
func (p *parser) parseArg(cmd token) *node {
	t := p.next()
	switch t.kind {
	case tOpen:
		return p.group(t)
	case tEOF, tClose, tAlign, tSup, tSub, tPrime:
		fail(ErrMissingArgument, t.pos, tokenText(cmd), "")
	case tCmd:
		if isTerminator(t) || styles[t.name] || t.name == "limits" || t.name == "nolimits" {
			fail(ErrMissingArgument, t.pos, tokenText(cmd), "")
		}
	}
	p.enter(t.pos)
	n := p.atom(t)
	p.leave()
	return n
}

func (p *parser) group(open token) *node {
	p.enter(open.pos)
	kids := p.parseList(false)
	t := p.next()
	if t.kind == tEOF {
		fail(ErrUnbalancedBraces, open.pos, "{", "no matching }")
	}
	if t.kind != tClose {
		unexpected(t)
	}
	p.leave()
	return row(kids)
}

func (p *parser) ident(text string, upright bool) *node {
	return &node{kind: nIdent, class: cOrd, text: text, upright: upright}
}

func (p *parser) symbol(s symbol) *node {
	if s.flags&fIdent == 0 {
		n := &node{kind: nOper, class: s.class, text: s.text, limits: s.flags&fLimits != 0}
		switch s.class {
		case cOpen, cClose:
			n.stretchy = -1
			if s.text == "|" || s.text == "‖" {
				n.form = "prefix"
				if s.class == cClose {
					n.form = "postfix"
				}
			}
		case cOrd:
			if s.text == "|" || s.text == "‖" {
				n.stretchy = -1
			}
		case cRel:
			if s.text == ":" {
				n.lspace, n.rspace = "0.2778em", "0.2778em"
			}
		}
		return n
	}
	n := p.ident(s.text, s.flags&fUpright != 0)
	r := []rune(s.text)
	if len(r) == 1 {
		if g, ok := mapGreek(p.variant, r[0]); ok {
			n.text, n.upright = string(g), false
		}
	}
	return n
}

func (p *parser) char(t token) *node {
	r := t.r
	switch {
	case r < 0x80 && isLetter(byte(r)):
		n := p.ident(string(mapRune(p.variant, r)), p.variant == vRoman)
		n.v, n.word = p.variant, p.variant.wordLike()
		return n
	case r < 0x80 && isDigit(byte(r)):
		return &node{kind: nNumber, class: cOrd, text: string(mapRune(p.variant, r)), v: p.variant}
	case r == '.' && p.lx.pos < len(p.lx.src) && isDigit(p.lx.src[p.lx.pos]):
		return &node{kind: nNumber, class: cOrd, text: ".", v: p.variant} // przecinek dziesiętny
	case r == '~':
		return &node{kind: nSpace, text: "nbsp"}
	}
	if s, ok := asciiSymbols[r]; ok {
		return p.symbol(s)
	}
	if r >= 0x80 {
		if s, ok := symbolOf[r]; ok {
			return p.symbol(s)
		}
		if unicode.IsLetter(r) {
			return p.ident(string(r), false)
		}
	}
	fail(ErrUnsupportedCharacter, t.pos, string(r), "")
	return nil
}

func (p *parser) delimiter(cmd token) string {
	t := p.next()
	switch t.kind {
	case tChar:
		if d, ok := charDelimiters[t.r]; ok {
			return d
		}
	case tCmd:
		if d, ok := commandDelimiters[t.name]; ok {
			return d
		}
		if d, ok := wikiDelimiters[t.name]; ok && !p.strict {
			return d
		}
	}
	fail(ErrInvalidDelimiter, t.pos, `\`+cmd.name, "must be followed by a delimiter")
	return ""
}

// fence buduje ogranicznik rozciągany; pusty („.”) nie daje węzła.
func fence(d, form string, cl class) *node {
	n := &node{kind: nOper, class: cl, text: d}
	if form == "infix" {
		n.explicit = true // \middle: słownik nie ma dla tej postaci rozciągania
		return n
	}
	n.form = form
	n.explicit = !isFence(d)
	return n
}

func (p *parser) left(cmd token) *node {
	p.enter(cmd.pos)
	var kids []*node
	if d := p.delimiter(cmd); d != "" {
		kids = append(kids, fence(d, "prefix", cOpen))
	}
	for {
		kids = append(kids, p.parseList(false)...)
		t := p.next()
		if t.kind == tCmd && t.name == "middle" {
			if d := p.delimiter(t); d != "" {
				kids = append(kids, fence(d, "infix", cOrd))
			}
			continue
		}
		if t.kind == tCmd && t.name == "right" {
			if d := p.delimiter(t); d != "" {
				kids = append(kids, fence(d, "postfix", cClose))
			}
			break
		}
		if t.kind == tEOF {
			fail(ErrUnbalancedDelimiters, cmd.pos, `\left`, `no matching \right`)
		}
		unexpected(t)
	}
	p.leave()
	return &node{kind: nRow, class: cInner, kids: kids, fenced: true}
}

func (p *parser) big(cmd token, size string, side byte) *node {
	d := p.delimiter(cmd)
	if d == "" {
		return row(nil)
	}
	n := &node{kind: nOper, class: cOrd, text: d, explicit: true, size: size}
	switch side {
	case 'l':
		n.class = cOpen
	case 'r':
		n.class = cClose
	case 'm':
		n.class = cRel
		n.lspace, n.rspace = "0.2778em", "0.2778em"
	}
	return n
}

// rawGroup czyta argument o stałej postaci (nazwa środowiska, kolumny, nazwa operatora): tekst
// w nawiasach klamrowych bez zagnieżdżenia. Poleceń w nim nie ma, chyba że wywołujący na nie
// pozwala i sam je sprawdza.
func (p *parser) rawGroup(cmd token, commands bool) (string, int) {
	t := p.next()
	if t.kind != tOpen {
		fail(ErrMissingArgument, t.pos, `\`+cmd.name, "")
	}
	start := p.lx.pos
	for i := start; i < len(p.lx.src); {
		switch c := p.lx.src[i]; {
		case c == '}':
			p.lx.pos = i + 1
			return p.lx.src[start:i], start
		case c == '{', c == '%', c == '\n', c == '\\' && !commands:
			fail(ErrInvalidArgument, i, `\`+cmd.name, "plain text in braces expected")
		}
		_, size := p.lx.runeAt(i)
		i += size
	}
	fail(ErrUnbalancedBraces, t.pos, "{", "no matching }")
	return "", 0
}

// rawText czyta argument \text: tekst, nie wzór. Odstępy zwijają się do jednego, jak w LaTeX-u.
func (p *parser) rawText(cmd token, v variant) *node {
	open := p.next()
	if open.kind == tChar && open.r < 0x80 && (isLetter(byte(open.r)) || isDigit(byte(open.r))) {
		// argument bez klamer to jeden znak, jak w TeX-u: \textbf x
		return &node{kind: nText, class: cOrd, text: string(mapRune(v, open.r))}
	}
	if open.kind != tOpen {
		fail(ErrMissingArgument, open.pos, `\`+cmd.name, "the text must be in braces")
	}
	src := p.lx.src
	var b strings.Builder
	depth, i, space := 1, p.lx.pos, false
	put := func(r rune) {
		if space && b.Len() > 0 {
			b.WriteByte(' ')
		}
		if space && b.Len() == 0 {
			b.WriteRune(0xA0)
		}
		space = false
		b.WriteRune(r)
	}
loop:
	for {
		if i >= len(src) {
			fail(ErrUnbalancedBraces, open.pos, "{", "no matching }")
		}
		switch c := src[i]; c {
		case '{':
			depth++
			i++
		case '}':
			depth--
			i++
			if depth == 0 {
				break loop
			}
		case ' ', '\t', '\n', '\r':
			space = true
			i++
		case '~':
			put(0xA0)
			i++
		case '%':
			for i < len(src) && src[i] != '\n' {
				_, size := p.lx.runeAt(i)
				i += size
			}
		case '$':
			fail(ErrInvalidArgument, i, `\`+cmd.name, "math inside text is not supported")
		case '\\':
			if i+1 >= len(src) {
				fail(ErrUnbalancedBraces, open.pos, "{", "no matching }")
			}
			switch e := src[i+1]; e {
			case '{', '}', '$', '%', '&', '#', '_':
				put(rune(e))
			case ' ':
				space = true
			default:
				j := i + 1
				for j < len(src) && isLetter(src[j]) {
					j++
				}
				if j == i+1 {
					_, size := p.lx.runeAt(j)
					j += size
				}
				fail(ErrUnknownCommand, i, src[i:j], "not supported inside text")
			}
			i += 2
		default:
			r, size := p.lx.runeAt(i)
			put(mapRune(v, r))
			i += size
		}
	}
	if space {
		b.WriteRune(0xA0)
	}
	p.lx.pos = i
	return &node{kind: nText, class: cOrd, text: b.String()}
}

// plainName czyta nazwę operatora z liter, cyfr, „-” i \, zapisaną w klamrach od pozycji i
// (tuż za „{”). Gdy w klamrach jest coś innego, zwraca ok == false i niczego nie zmienia.
func plainName(src string, i int) (name string, end int, ok bool) {
	var b strings.Builder
	for ; i < len(src); i++ {
		c := src[i]
		switch {
		case isLetter(c), isDigit(c), c == '-':
			b.WriteByte(c)
		case c == ' ', c == '\t':
		case c == '\\' && i+1 < len(src) && src[i+1] == ',':
			b.WriteString("\u2009") // wąska spacja w nazwie, np. arg max
			i++
		case c == '}':
			return b.String(), i + 1, b.Len() > 0
		default:
			return "", 0, false
		}
	}
	return "", 0, false
}

// operatorName: nazwa prosta daje jeden <mi>, jak nazwy wbudowane. Każdy inny argument
// (\operatorname{\mathbb E}, \operatorname{p.v.}) jest wzorem pisanym prosto i dostaje klasę operatora.
func (p *parser) operatorName(cmd token) *node {
	limits := false
	if p.lx.pos < len(p.lx.src) && p.lx.src[p.lx.pos] == '*' {
		p.lx.pos++
		limits = true
	}
	i := p.lx.pos
	for i < len(p.lx.src) && (p.lx.src[i] == ' ' || p.lx.src[i] == '\t' || p.lx.src[i] == '\n') {
		i++
	}
	if i < len(p.lx.src) && p.lx.src[i] == '{' {
		if name, end, ok := plainName(p.lx.src, i+1); ok {
			p.lx.pos = end
			return &node{kind: nFunc, class: cOp, text: name, limits: limits}
		}
	}
	at := p.peek().pos
	arg := p.withVariant(cmd, vRoman)
	inner := arg
	for inner.kind == nRow && !inner.fenced && len(inner.kids) == 1 {
		inner = inner.kids[0]
	}
	switch {
	case inner.kind == nRow && len(inner.kids) == 0:
		fail(ErrInvalidArgument, at, `\operatorname`, "empty name")
	case inner.kind == nIdent && inner.word:
		return &node{kind: nFunc, class: cOp, text: inner.text, limits: limits}
	}
	return &node{kind: nClass, class: cOp, kids: []*node{arg}, limits: limits}
}

// colorName czyta nazwę koloru i zwraca wartość ze stałej tabeli. Modelu koloru w argumencie
// opcjonalnym (\color[rgb]{…}) nie ma: wartość atrybutu nie może pochodzić z wejścia.
func (p *parser) colorName(cmd token) string {
	if t := p.peek(); t.kind == tChar && t.r == '[' {
		fail(ErrInvalidArgument, t.pos, `\`+cmd.name, "colour models are not supported; use a colour name")
	}
	raw, pos := p.rawGroup(cmd, false)
	value, ok := colors[strings.TrimSpace(raw)]
	if !ok {
		fail(ErrInvalidArgument, pos, `\`+cmd.name, "unknown colour name")
	}
	return value
}

// arraySpec czyta specyfikację kolumn: litery l, c, r i kreski pionowe między nimi.
func (p *parser) arraySpec(cmd token, n *node) {
	spec, at := p.rawGroup(cmd, false)
	var b strings.Builder
	lines := []bool{false}
	for i := 0; i < len(spec); i++ {
		switch c := spec[i]; c {
		case 'l', 'c', 'r':
			b.WriteByte(c)
			lines = append(lines, false)
		case '|':
			if lines[len(lines)-1] {
				fail(ErrInvalidArgument, at+i, `\begin{array}`, "column specification: a double rule is not supported")
			}
			lines[len(lines)-1] = true
		case ' ':
		default:
			fail(ErrInvalidArgument, at+i, `\begin{array}`, "column specification: only l, c, r and | are supported")
		}
	}
	if b.Len() == 0 {
		fail(ErrInvalidArgument, at, `\begin{array}`, "empty column specification")
	}
	n.cols = b.String()
	n.vlines = lines
	n.env.maxCols = b.Len()
}

// parenthesized: symbol Newtona to ułamek bez kreski w nawiasach.
func parenthesized(n *node) *node {
	return &node{kind: nRow, class: cOrd, fenced: true, kids: []*node{
		{kind: nOper, class: cOpen, text: "(", form: "prefix"},
		n,
		{kind: nOper, class: cClose, text: ")", form: "postfix"},
	}}
}

// optionalArg czyta argument w nawiasach kwadratowych, jeśli stoi tuż za poleceniem.
func (p *parser) optionalArg(cmd token) *node {
	t := p.peek()
	if t.kind != tChar || t.r != '[' {
		return nil
	}
	p.next()
	p.enter(t.pos)
	n := row(p.parseList(true))
	c := p.next()
	if c.kind == tEOF {
		fail(ErrMissingArgument, t.pos, `\`+cmd.name, "no matching ]")
	}
	if c.kind != tChar {
		unexpected(c)
	}
	p.leave()
	return n
}

// rowGap czyta argument opcjonalny po \\ (dodatkowy odstęp między wierszami) i go pomija: MathML
// Core nie ma odpowiednika, a treść wzoru się nie zmienia (ADR 0004). Argument musi być długością.
func (p *parser) rowGap() {
	src, start := p.lx.src, p.lx.pos+1
	end := strings.IndexByte(src[start:], ']')
	if end < 0 {
		fail(ErrInvalidArgument, p.lx.pos, `\\`, "no matching ]")
	}
	arg := strings.TrimSpace(src[start : start+end])
	i := 0
	if i < len(arg) && (arg[i] == '-' || arg[i] == '+') {
		i++
	}
	digits := 0
	for i < len(arg) && (isDigit(arg[i]) || arg[i] == '.') {
		if arg[i] != '.' {
			digits++
		}
		i++
	}
	switch strings.TrimSpace(arg[i:]) {
	case "pt", "em", "ex", "mu", "mm", "cm", "in", "bp", "pc", "dd", "cc", "sp":
		if digits > 0 {
			p.lx.pos = start + end + 1
			return
		}
	}
	fail(ErrInvalidArgument, start, `\\`, "the optional argument must be a length")
}

func (p *parser) frac(cmd token, style string, binom bool) *node {
	n := &node{kind: nFrac, class: cOrd, style: style, noLine: binom}
	n.kids = []*node{p.parseArg(cmd), p.parseArg(cmd)}
	if !binom {
		return n
	}
	return parenthesized(n)
}

func (p *parser) sqrt(cmd token) *node {
	n := &node{kind: nSqrt, class: cOrd}
	index := p.optionalArg(cmd)
	n.kids = []*node{p.parseArg(cmd)}
	if index != nil {
		n.kids = append(n.kids, index)
	}
	return n
}

func (p *parser) begin(cmd token) *node {
	name, pos := p.rawGroup(cmd, false)
	env, ok := environments[name]
	if !ok {
		fail(ErrUnknownEnvironment, pos, name, "")
	}
	n := &node{kind: nTable, class: cOrd, env: env, cols: env.align}
	if env.open != "" || env.close != "" {
		n.class = cInner
	}
	if env.count {
		spec, at := p.rawGroup(cmd, false)
		if strings.Trim(spec, "0123456789 ") != "" || strings.TrimSpace(spec) == "" {
			fail(ErrInvalidArgument, at, `\begin{`+name+`}`, "the number of column pairs expected")
		}
	}
	if name == "array" {
		p.arraySpec(cmd, n)
	}
	p.enter(cmd.pos)
	var cells []*node
	for {
		if len(cells) == 0 && name == "array" {
			// \hline stoi na początku wiersza: kreska nad nim (po ostatnim \\: pod ostatnim wierszem)
			for t := p.peek(); t.kind == tCmd && t.name == "hline"; t = p.peek() {
				if n.hlines[len(n.rows)] {
					fail(ErrInvalidArgument, t.pos, `\hline`, "a double rule is not supported")
				}
				if n.hlines == nil {
					n.hlines = map[int]bool{}
				}
				n.hlines[len(n.rows)] = true
				p.next()
			}
		}
		cells = append(cells, row(p.parseList(false)))
		t := p.next()
		switch {
		case t.kind == tAlign:
			if n.env.maxCols > 0 && len(cells) >= n.env.maxCols {
				fail(ErrMisplacedAlignment, t.pos, "&", "too many columns for "+name)
			}
			continue
		case t.kind == tCmd && t.name == `\`:
			if p.lx.pos < len(p.lx.src) && p.lx.src[p.lx.pos] == '[' {
				p.rowGap()
			}
			n.rows = append(n.rows, cells)
			cells = nil
			continue
		case t.kind == tCmd && t.name == "end":
			got, at := p.rawGroup(t, false)
			if got != name {
				fail(ErrUnbalancedEnvironment, at, got, `\begin{`+name+`} ended by another \end`)
			}
		case t.kind == tEOF:
			fail(ErrUnbalancedEnvironment, cmd.pos, name, `no matching \end`)
		default:
			unexpected(t)
		}
		break
	}
	// pusty ostatni wiersz po końcowym \\ nie jest wierszem
	if len(cells) > 1 || len(cells[0].kids) > 0 || len(n.rows) == 0 {
		n.rows = append(n.rows, cells)
	}
	p.leave()
	return n
}

func (p *parser) withVariant(cmd token, v variant) *node {
	old := p.variant
	p.variant = v
	n := p.parseArg(cmd)
	p.variant = old
	return n
}

func (p *parser) atom(t token) *node {
	switch t.kind {
	case tOpen:
		return p.group(t)
	case tChar:
		return p.char(t)
	case tCmd:
		return p.command(t)
	}
	unexpected(t)
	return nil
}

func (p *parser) command(t token) *node {
	name := t.name
	if s, ok := p.lookup(name); ok {
		return p.symbol(s)
	}
	if !p.strict {
		if wikiFunctions[name] {
			return &node{kind: nFunc, class: cOp, text: name}
		}
		if v, ok := wikiVariants[name]; ok {
			return p.withVariant(t, v)
		}
	}
	if limits, ok := functions[name]; ok {
		text := name
		if s, ok := functionText[name]; ok {
			text = s
		}
		return &node{kind: nFunc, class: cOp, text: text, limits: limits}
	}
	if w, ok := spaces[name]; ok {
		return &node{kind: nSpace, text: w}
	}
	if v, ok := mathVariants[name]; ok {
		return p.withVariant(t, v)
	}
	if v, ok := textVariants[name]; ok {
		return p.rawText(t, v)
	}
	if a, ok := accents[name]; ok {
		return &node{kind: nAccent, class: cOrd, accent: a, kids: []*node{p.parseArg(t)}}
	}
	if size, side := bigCommand(name); size != "" {
		return p.big(t, size, side)
	}
	if cl, ok := classCommands[name]; ok {
		return &node{kind: nClass, class: cl, kids: []*node{p.parseArg(t)}}
	}
	if arrow, ok := extensibleArrows[name]; ok {
		below := p.optionalArg(t)
		return &node{kind: nArrow, class: cRel, text: arrow, kids: []*node{p.parseArg(t)}, sub: below}
	}
	if _, ok := fontSwitches[name]; ok {
		fail(ErrInvalidArgument, t.pos, `\`+name, "a font switch cannot be an argument; put it in a group")
	}
	if infixFractions[name] {
		fail(ErrInvalidArgument, t.pos, `\`+name, "cannot be an argument; put the fraction in a group")
	}
	switch name {
	case "frac":
		return p.frac(t, "", false)
	case "dfrac":
		return p.frac(t, "d", false)
	case "tfrac":
		return p.frac(t, "t", false)
	case "textcolor":
		p.enter(t.pos)
		n := &node{kind: nStyle, class: cOrd, color: p.colorName(t)}
		n.kids = []*node{p.parseArg(t)}
		p.leave()
		return n
	case "color":
		fail(ErrInvalidArgument, t.pos, `\color`, "a colour switch cannot be an argument; put it in a group")
	case "hline":
		fail(ErrMisplacedAlignment, t.pos, `\hline`, "only allowed at the start of a row of array")
	case "cfrac":
		if u := p.peek(); u.kind == tChar && u.r == '[' {
			fail(ErrInvalidArgument, u.pos, `\cfrac`, "the optional argument is not supported")
		}
		return p.frac(t, "d", false)
	case "not":
		return p.not(t)
	case "mod":
		return row([]*node{
			{kind: nSpace, text: "1em"},
			{kind: nIdent, class: cOrd, text: "mod"},
			{kind: nSpace, text: "0.3333em"},
		})
	case "binom":
		return p.frac(t, "", true)
	case "dbinom":
		return p.frac(t, "d", true)
	case "tbinom":
		return p.frac(t, "t", true)
	case "sqrt":
		return p.sqrt(t)
	case "left":
		return p.left(t)
	case "begin":
		return p.begin(t)
	case "operatorname":
		return p.operatorName(t)
	case "overset", "stackrel", "underset":
		script, base := p.parseArg(t), p.parseArg(t)
		return &node{kind: nStack, class: classOf(base), text: name, kids: []*node{base, script}}
	case "prescript":
		sup, sub, base := p.parseArg(t), p.parseArg(t), p.parseArg(t)
		return &node{kind: nMulti, class: cOrd, kids: []*node{base}, sub: sub, sup: sup}
	case "phantom", "hphantom", "vphantom":
		return &node{kind: nPhantom, class: cOrd, text: name[:1], kids: []*node{p.parseArg(t)}}
	case "boxed":
		return &node{kind: nBoxed, class: cOrd, kids: []*node{p.parseArg(t)}}
	case "cancel":
		return &node{kind: nCancel, class: cOrd, kids: []*node{p.parseArg(t)}}
	case "cancelto":
		// \cancelto{wartość}{wzór}: skreślony wzór z wartością w indeksie górnym; strzałki
		// pakietu cancel nie rysujemy (ADR 0008)
		value, base := p.parseArg(t), p.parseArg(t)
		struck := &node{kind: nCancel, class: cOrd, kids: []*node{base}}
		return &node{kind: nScript, class: cOrd, kids: []*node{struck}, sup: value}
	case "bmod":
		return &node{kind: nOper, class: cBin, text: "mod", lspace: "0.2222em", rspace: "0.2222em"}
	case "pmod":
		arg := p.parseArg(t)
		return row([]*node{
			{kind: nSpace, text: "1em"},
			{kind: nOper, class: cOpen, text: "(", stretchy: -1},
			{kind: nIdent, class: cOrd, text: "mod"},
			{kind: nSpace, text: "0.3333em"},
			arg,
			{kind: nOper, class: cClose, text: ")", stretchy: -1},
		})
	case "limits", "nolimits":
		fail(ErrMisplacedLimits, t.pos, `\`+name, "must directly follow an operator")
	}
	if isTerminator(t) || styles[name] {
		unexpected(t)
	}
	if isWiki(name) {
		fail(ErrUnknownCommand, t.pos, `\`+name, "a Wikipedia shortcut, not LaTeX; rejected in strict mode")
	}
	fail(ErrUnknownCommand, t.pos, `\`+name, "")
	return nil
}

// not: zaprzeczenie relacji. Znak z własną postacią zaprzeczoną w Unicode dostaje ją, pozostałe
// ukośnik łączący U+0338.
func (p *parser) not(cmd token) *node {
	t := p.next()
	var n *node
	switch t.kind {
	case tChar:
		if _, ok := asciiSymbols[t.r]; ok || t.r >= 0x80 {
			n = p.char(t)
		}
	case tCmd:
		if s, ok := p.lookup(t.name); ok {
			n = p.symbol(s)
		}
	}
	if n == nil || n.kind != nOper || utf8.RuneCountInString(n.text) != 1 {
		fail(ErrInvalidArgument, t.pos, `\not`, "must be followed by a relation symbol")
	}
	text, ok := negated[n.text]
	if !ok {
		text = n.text + "\u0338"
	}
	return &node{kind: nOper, class: cRel, text: text}
}

// bigCommand rozpoznaje \big, \Big, \bigg, \Bigg z opcjonalnym l, r albo m.
func bigCommand(name string) (size string, side byte) {
	if size, ok := bigSizes[name]; ok {
		return size, 0
	}
	if n := len(name); n > 3 {
		switch c := name[n-1]; c {
		case 'l', 'r', 'm':
			if size, ok := bigSizes[name[:n-1]]; ok {
				return size, c
			}
		}
	}
	return "", 0
}

// classOf: klasa atomu po zdjęciu grupy z jednym elementem (\overset{?}{=} zostaje relacją).
func classOf(n *node) class {
	for n.kind == nRow && !n.fenced && len(n.kids) == 1 {
		n = n.kids[0]
	}
	return n.class
}

func parse(src string, maxLength int, strict bool) (root *node, err *Error) {
	defer func() {
		if r := recover(); r != nil {
			f, ok := r.(*failure)
			if !ok {
				panic(r)
			}
			root, err = nil, f.toError(src)
		}
	}()
	if len(src) > maxLength {
		fail(ErrInputTooLong, 0, "", "")
	}
	p := &parser{lx: lexer{src: src}, strict: strict}
	kids := p.parseList(false)
	if t := p.next(); t.kind != tEOF {
		unexpected(t)
	}
	return row(kids), nil
}
