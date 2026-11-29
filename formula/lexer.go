package formula

import "unicode/utf8"

type tokenKind uint8

const (
	tEOF   tokenKind = iota
	tChar            // pojedynczy znak
	tCmd             // polecenie: \nazwa albo \znak
	tOpen            // {
	tClose           // }
	tSup             // ^
	tSub             // _
	tAlign           // &
	tPrime           // '
)

type token struct {
	kind tokenKind
	pos  int    // bajt początku w źródle
	r    rune   // tChar
	name string // tCmd, bez odwrotnego ukośnika
}

// lexer czyta źródło w jednym przejściu, bez cofania; białe znaki i komentarze (% do końca wiersza)
// pomija jak TeX w trybie matematycznym.
type lexer struct {
	src string
	pos int
}

func isLetter(c byte) bool { return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' }
func isDigit(c byte) bool  { return c >= '0' && c <= '9' }

func (l *lexer) skipSpace() {
	for l.pos < len(l.src) {
		switch l.src[l.pos] {
		case ' ', '\t', '\n', '\r':
			l.pos++
		case '%':
			l.skipComment()
		default:
			return
		}
	}
}

func (l *lexer) skipComment() {
	for l.pos < len(l.src) && l.src[l.pos] != '\n' {
		_, size := l.runeAt(l.pos) // komentarz też musi być poprawnym tekstem
		l.pos += size
	}
}

// runeAt dekoduje znak i odrzuca niepoprawne UTF-8 oraz znaki sterujące.
func (l *lexer) runeAt(pos int) (rune, int) {
	r, size := utf8.DecodeRuneInString(l.src[pos:])
	if r == utf8.RuneError && size <= 1 {
		fail(ErrInvalidCharacter, pos, "", "invalid UTF-8")
	}
	if r < 0x20 && r != '\t' && r != '\n' && r != '\r' || r >= 0x7f && r < 0xa0 {
		fail(ErrInvalidCharacter, pos, "", "control character")
	}
	return r, size
}

func (l *lexer) next() token {
	l.skipSpace()
	pos := l.pos
	if pos >= len(l.src) {
		return token{kind: tEOF, pos: pos}
	}
	switch c := l.src[pos]; c {
	case '{':
		l.pos++
		return token{kind: tOpen, pos: pos}
	case '}':
		l.pos++
		return token{kind: tClose, pos: pos}
	case '^':
		l.pos++
		return token{kind: tSup, pos: pos}
	case '_':
		l.pos++
		return token{kind: tSub, pos: pos}
	case '&':
		l.pos++
		return token{kind: tAlign, pos: pos}
	case '\'':
		l.pos++
		return token{kind: tPrime, pos: pos}
	case '\\':
		i := pos + 1
		if i >= len(l.src) {
			fail(ErrUnknownCommand, pos, `\`, "a backslash at the end of the formula")
		}
		if isLetter(l.src[i]) {
			for i < len(l.src) && isLetter(l.src[i]) {
				i++
			}
			l.pos = i
			return token{kind: tCmd, pos: pos, name: l.src[pos+1 : i]}
		}
		r, size := l.runeAt(i)
		l.pos = i + size
		if r == '\n' || r == '\t' || r == '\r' {
			r = ' '
		}
		return token{kind: tCmd, pos: pos, name: string(r)}
	}
	r, size := l.runeAt(pos)
	l.pos = pos + size
	return token{kind: tChar, pos: pos, r: r}
}
