package mathml

import (
	"strconv"
	"strings"
	"unicode/utf8"
)

// Node to element MathML. Elementy tokenów (mi, mn, mo, mtext, ms) mają Text i nie mają dzieci;
// pozostałe mają dzieci i nie mają tekstu.
type Node struct {
	Name     string
	Attrs    []Attr
	Children []*Node
	Text     string
	Line     int // położenie znacznika otwierającego w wejściu, od 1
	Column   int
}

// Attr to atrybut elementu, w kolejności z wejścia.
type Attr struct{ Name, Value string }

// Attr zwraca wartość atrybutu; ok jest fałszem, gdy element go nie ma.
func (n *Node) Attr(name string) (value string, ok bool) {
	for _, a := range n.Attrs {
		if a.Name == name {
			return a.Value, true
		}
	}
	return "", false
}

// ErrorCode to stały kod błędu czytnika.
type ErrorCode string

// Kody błędów czytnika MathML.
const (
	ErrInputTooLong   ErrorCode = "input-too-long"
	ErrNestingTooDeep ErrorCode = "nesting-too-deep"
	ErrInvalidInput   ErrorCode = "invalid-character"   // nie UTF-8 albo znak sterujący
	ErrSyntax         ErrorCode = "malformed-markup"    // zapis, który nie jest poprawnym znacznikiem
	ErrUnbalanced     ErrorCode = "unbalanced-element"  // znacznik bez pary albo zamknięty innym
	ErrUnknownEntity  ErrorCode = "unknown-entity"      // odwołanie znakowe spoza listy
	ErrMisplacedText  ErrorCode = "misplaced-text"      // tekst poza elementem tokenu
	ErrNotMath        ErrorCode = "not-a-math-element"  // wejście nie jest jednym elementem <math>
	ErrDuplicateAttr  ErrorCode = "duplicate-attribute" // ten sam atrybut dwa razy
)

// Error to błąd czytnika z kodem i położeniem (wiersz i kolumna od 1; kolumna liczy znaki).
type Error struct {
	Code   ErrorCode
	Line   int
	Column int
	Detail string
}

func (e *Error) Error() string {
	return "mathml: " + strconv.Itoa(e.Line) + ":" + strconv.Itoa(e.Column) + ": " + string(e.Code) + ": " + e.Detail
}

// Granice wejścia. Nasz własny zapis wzoru o 65 536 bajtach LaTeX-u ma najwyżej 150 razy tyle.
const (
	MaxInputLength  = 16 << 20
	MaxNestingDepth = 1000
)

// tokenElements: elementy, których treścią jest tekst.
var tokenElements = map[string]bool{"mi": true, "mn": true, "mo": true, "mtext": true, "ms": true}

// textElements: adnotacje. Ich zawartość nie jest częścią wzoru: wolno w niej zapisać tekst i dowolne
// elementy (także HTML w annotation-xml), a czytnik sprawdza tylko, czy znaczniki są poprawnie
// zbudowane i domknięte. Odwołań znakowych w adnotacji nie rozwija, więc nieznana nazwa nie jest tam błędem.
var textElements = map[string]bool{"annotation": true, "annotation-xml": true}

// entities: odwołania nazwane, które wolno zapisać bez deklaracji w XML, oraz kilka nazw HTML
// częstych w zapisie MathML. Inne nazwy dają błąd: nie zgadujemy znaku.
var entities = map[string]string{
	"amp": "&", "lt": "<", "gt": ">", "quot": `"`, "apos": "'", "nbsp": " ",
	"InvisibleTimes": "⁢", "ApplyFunction": "⁡", "InvisibleComma": "⁣",
	"it": "⁢", "af": "⁡", "ic": "⁣",
	"minus": "−", "times": "×", "plusmn": "±", "sum": "∑", "prod": "∏", "int": "∫", "infin": "∞",
	"le": "≤", "ge": "≥", "ne": "≠", "rarr": "→", "larr": "←", "middot": "·", "sdot": "⋅", "prime": "′",
	"alpha": "α", "beta": "β", "gamma": "γ", "delta": "δ", "pi": "π", "theta": "θ", "lambda": "λ", "mu": "μ",
	"sigma": "σ", "omega": "ω", "Delta": "Δ", "Sigma": "Σ", "Omega": "Ω", "part": "∂", "nabla": "∇",
	"isin": "∈", "PlusMinus": "±", "DifferentialD": "ⅆ", "ExponentialE": "ⅇ", "ImaginaryI": "ⅈ",
}

type parser struct {
	src  string
	pos  int
	line int
	col  int
	// annotation: liczba otwartych adnotacji, w których stoi czytnik
	annotation int
}

func (p *parser) fail(code ErrorCode, detail string) {
	panic(&Error{Code: code, Line: p.line, Column: p.col, Detail: detail})
}

func (p *parser) failAt(line, col int, code ErrorCode, detail string) {
	panic(&Error{Code: code, Line: line, Column: col, Detail: detail})
}

// advance przesuwa się o n bajtów, licząc wiersze i kolumny.
func (p *parser) advance(n int) {
	for end := p.pos + n; p.pos < end; {
		r, size := utf8.DecodeRuneInString(p.src[p.pos:])
		if r == '\n' {
			p.line, p.col = p.line+1, 1
		} else {
			p.col++
		}
		p.pos += size
	}
}

func (p *parser) hasPrefix(s string) bool { return strings.HasPrefix(p.src[p.pos:], s) }

func isSpace(c byte) bool { return c == ' ' || c == '\t' || c == '\n' || c == '\r' }

func isNameStart(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c == '_'
}

func isNameChar(c byte) bool {
	return isNameStart(c) || c >= '0' && c <= '9' || c == '-' || c == '.' || c == ':'
}

func (p *parser) skipSpace() {
	n := 0
	for p.pos+n < len(p.src) && isSpace(p.src[p.pos+n]) {
		n++
	}
	p.advance(n)
}

func (p *parser) name() string {
	n := 0
	if p.pos < len(p.src) && isNameStart(p.src[p.pos]) {
		for n = 1; p.pos+n < len(p.src) && isNameChar(p.src[p.pos+n]); n++ {
		}
	}
	if n == 0 {
		p.fail(ErrSyntax, "a name is expected")
	}
	s := p.src[p.pos : p.pos+n]
	p.advance(n)
	return s
}

// Parse czyta jeden element <math> z jego zawartością. Odstępy wokół elementów są pomijane,
// komentarze też; instrukcje przetwarzania, deklaracje i sekcje CDATA są błędem.
func Parse(src string) (root *Node, err error) {
	p := &parser{src: src, line: 1, col: 1}
	defer func() {
		if r := recover(); r != nil {
			e, ok := r.(*Error)
			if !ok {
				panic(r)
			}
			root, err = nil, e
		}
	}()
	if len(src) > MaxInputLength {
		p.fail(ErrInputTooLong, "the input is longer than "+strconv.Itoa(MaxInputLength)+" bytes")
	}
	// jedno przejście sprawdzające kodowanie i znaki sterujące
	for i := 0; i < len(src); {
		r, size := utf8.DecodeRuneInString(src[i:])
		if r == utf8.RuneError && size == 1 || r < 0x20 && r != '\n' && r != '\r' && r != '\t' || r == 0x7f {
			p.advance(i)
			p.fail(ErrInvalidInput, "invalid UTF-8 or a control character")
		}
		i += size
	}
	p.skipMisc()
	if !p.hasPrefix("<") {
		p.fail(ErrNotMath, "the input does not start with a <math> element")
	}
	if p.hasPrefix("<!") || p.hasPrefix("<?") {
		p.fail(ErrSyntax, "declarations, CDATA sections and processing instructions are not accepted")
	}
	root = p.element(0)
	if root.Name != "math" {
		p.failAt(root.Line, root.Column, ErrNotMath, "the outermost element is <"+root.Name+">, not <math>")
	}
	p.skipMisc()
	if p.pos != len(src) {
		p.fail(ErrNotMath, "content after the <math> element")
	}
	return root, nil
}

// skipMisc pomija odstępy i komentarze.
func (p *parser) skipMisc() {
	for {
		p.skipSpace()
		if !p.hasPrefix("<!--") {
			return
		}
		end := strings.Index(p.src[p.pos+4:], "-->")
		if end < 0 {
			p.fail(ErrSyntax, "a comment is not closed")
		}
		p.advance(end + 7)
	}
}

func (p *parser) element(depth int) *Node {
	if depth > MaxNestingDepth {
		p.fail(ErrNestingTooDeep, "elements are nested deeper than "+strconv.Itoa(MaxNestingDepth))
	}
	n := &Node{Line: p.line, Column: p.col}
	p.advance(1) // <
	n.Name = p.name()
	if textElements[n.Name] {
		p.annotation++
		defer func() { p.annotation-- }()
	}
	for {
		before := p.pos
		p.skipSpace()
		if p.hasPrefix("/>") {
			p.advance(2)
			return n
		}
		if p.hasPrefix(">") {
			p.advance(1)
			break
		}
		if p.pos == before {
			p.fail(ErrSyntax, "a space is expected before an attribute")
		}
		line, col := p.line, p.col
		a := Attr{Name: p.name()}
		p.skipSpace()
		if !p.hasPrefix("=") {
			p.fail(ErrSyntax, "attribute "+a.Name+" has no value")
		}
		p.advance(1)
		p.skipSpace()
		if p.pos >= len(p.src) || p.src[p.pos] != '"' && p.src[p.pos] != '\'' {
			p.fail(ErrSyntax, "the value of attribute "+a.Name+" is not quoted")
		}
		quote := p.src[p.pos]
		p.advance(1)
		end := strings.IndexByte(p.src[p.pos:], quote)
		if end < 0 {
			p.fail(ErrSyntax, "the value of attribute "+a.Name+" is not closed")
		}
		if p.annotation > 0 {
			a.Value = p.src[p.pos : p.pos+end]
			p.advance(end)
		} else {
			a.Value = p.text(end, true)
		}
		p.advance(1)
		if _, dup := n.Attr(a.Name); dup {
			p.failAt(line, col, ErrDuplicateAttr, "attribute "+a.Name+" appears twice")
		}
		n.Attrs = append(n.Attrs, a)
	}
	// zawartość
	var text strings.Builder
	for {
		if p.pos >= len(p.src) {
			p.failAt(n.Line, n.Column, ErrUnbalanced, "<"+n.Name+"> is not closed")
		}
		if p.hasPrefix("<!--") {
			p.skipMisc()
			continue
		}
		if p.hasPrefix("</") {
			line, col := p.line, p.col
			p.advance(2)
			if name := p.name(); name != n.Name {
				p.failAt(line, col, ErrUnbalanced, "</"+name+"> closes <"+n.Name+">")
			}
			p.skipSpace()
			if !p.hasPrefix(">") {
				p.fail(ErrSyntax, "the closing tag is not ended")
			}
			p.advance(1)
			break
		}
		if p.hasPrefix("<") {
			if p.hasPrefix("<!") || p.hasPrefix("<?") {
				p.fail(ErrSyntax, "declarations, CDATA sections and processing instructions are not accepted")
			}
			if tokenElements[n.Name] && p.annotation == 0 {
				p.fail(ErrSyntax, "an element inside <"+n.Name+">")
			}
			n.Children = append(n.Children, p.element(depth+1))
			continue
		}
		end := strings.IndexByte(p.src[p.pos:], '<')
		if end < 0 {
			end = len(p.src) - p.pos
		}
		if p.annotation > 0 {
			p.advance(end)
			continue
		}
		line, col := p.line, p.col
		s := p.text(end, false)
		switch {
		case tokenElements[n.Name]:
			text.WriteString(s)
		case strings.TrimLeft(s, " \t\r\n") != "":
			p.failAt(line, col, ErrMisplacedText, "text directly inside <"+n.Name+">")
		}
	}
	if tokenElements[n.Name] {
		// MathML Core 2.1.7: odstępy na brzegach są usuwane, ciągi odstępów w środku zwijane
		// (odstępem jest spacja, tabulator i koniec wiersza; spacja niełamliwa jest zwykłym znakiem)
		n.Text = strings.Join(strings.FieldsFunc(text.String(), func(r rune) bool {
			return r == ' ' || r == '\t' || r == '\n' || r == '\r'
		}), " ")
	}
	return n
}

// text czyta n bajtów tekstu albo wartości atrybutu, zamieniając odwołania znakowe.
func (p *parser) text(n int, attr bool) string {
	raw := p.src[p.pos : p.pos+n]
	if !strings.ContainsAny(raw, "&<") {
		p.advance(n)
		return raw
	}
	var b strings.Builder
	for end := p.pos + n; p.pos < end; {
		c := p.src[p.pos]
		if c == '<' {
			p.fail(ErrSyntax, "a < inside an attribute value")
		}
		if c != '&' {
			_, size := utf8.DecodeRuneInString(p.src[p.pos:])
			b.WriteString(p.src[p.pos : p.pos+size])
			p.advance(size)
			continue
		}
		semi := strings.IndexByte(p.src[p.pos:end], ';')
		if semi < 0 || semi > 40 {
			p.fail(ErrSyntax, "a & that does not start a character reference")
		}
		ref := p.src[p.pos+1 : p.pos+semi]
		var s string
		switch {
		case strings.HasPrefix(ref, "#x") || strings.HasPrefix(ref, "#X"):
			s = p.numeric(ref[2:], 16)
		case strings.HasPrefix(ref, "#"):
			s = p.numeric(ref[1:], 10)
		default:
			var ok bool
			if s, ok = entities[ref]; !ok {
				p.fail(ErrUnknownEntity, "&"+ref+";")
			}
		}
		b.WriteString(s)
		p.advance(semi + 1)
	}
	return b.String()
}

func (p *parser) numeric(digits string, base int) string {
	v, err := strconv.ParseUint(digits, base, 32)
	if err != nil || v == 0 || v > 0x10ffff || v >= 0xd800 && v <= 0xdfff || v < 0x20 && v != 9 && v != 10 && v != 13 || v == 0x7f {
		p.fail(ErrUnknownEntity, "a character reference to a code point that is not allowed")
	}
	return string(rune(v))
}
