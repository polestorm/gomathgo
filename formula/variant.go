package formula

// Kroje. MathML Core zna tylko mathvariant="normal" na <mi>, więc pozostałe kroje zapisujemy
// znakami z bloku Mathematical Alphanumeric Symbols (Unicode, U+1D400–U+1D7FF) i wyjątkami z bloku
// Letterlike Symbols.
type variant uint8

const (
	vNone variant = iota
	vRoman
	vBold
	vItalic
	vBoldItalic // \boldsymbol
	vDouble
	vScript
	vFraktur
	vSans
	vMono
)

var mathVariants = map[string]variant{
	"mathrm": vRoman, "mathnormal": vNone, "mathbf": vBold, "mathit": vItalic,
	"boldsymbol": vBoldItalic, "bm": vBoldItalic, "mathbb": vDouble, "mathcal": vScript,
	"mathscr": vScript, "mathfrak": vFraktur, "mathsf": vSans, "mathtt": vMono,
}

var textVariants = map[string]variant{
	"text": vNone, "textrm": vNone, "textnormal": vNone, "mbox": vNone, "hbox": vNone,
	"textbf": vBold, "textit": vItalic, "textsf": vSans, "texttt": vMono,
}

// wordLike: kroje tekstowe, w których sąsiednie litery tworzą jeden wyraz (jeden <mi>).
func (v variant) wordLike() bool {
	switch v {
	case vRoman, vBold, vItalic, vSans, vMono:
		return true
	}
	return false
}

var latinBase = [...]rune{vBold: 0x1D400, vItalic: 0x1D434, vBoldItalic: 0x1D468, vDouble: 0x1D538,
	vScript: 0x1D49C, vFraktur: 0x1D504, vSans: 0x1D5A0, vMono: 0x1D670}

var digitBase = [...]rune{vBold: 0x1D7CE, vBoldItalic: 0x1D7CE, vDouble: 0x1D7D8, vSans: 0x1D7E2,
	vMono: 0x1D7F6}

// Miejsca zarezerwowane w bloku U+1D400: znak istniał wcześniej w bloku Letterlike Symbols.
var latinHoles = map[rune]rune{
	0x1D455: 0x210E, // italic h
	0x1D49D: 0x212C, 0x1D4A0: 0x2130, 0x1D4A1: 0x2131, 0x1D4A3: 0x210B, 0x1D4A4: 0x2110,
	0x1D4A7: 0x2112, 0x1D4A8: 0x2133, 0x1D4AD: 0x211B, 0x1D4BA: 0x212F, 0x1D4BC: 0x210A,
	0x1D4C4: 0x2134, // script B E F H I L M R e g o
	0x1D506: 0x212D, 0x1D50B: 0x210C, 0x1D50C: 0x2111, 0x1D515: 0x211C,
	0x1D51D: 0x2128, // fraktur C H I R Z
	0x1D53A: 0x2102, 0x1D53F: 0x210D, 0x1D545: 0x2115, 0x1D547: 0x2119, 0x1D548: 0x211A,
	0x1D549: 0x211D, 0x1D551: 0x2124, // double-struck C H N P Q R Z
}

// mapRune zamienia literę łacińską albo cyfrę na znak kroju; inne znaki zostają.
func mapRune(v variant, r rune) rune {
	if int(v) >= len(latinBase) {
		return r
	}
	switch {
	case r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z':
		base := latinBase[v]
		if base == 0 {
			return r
		}
		m := base + (r - 'A')
		if r >= 'a' {
			m = base + 26 + (r - 'a')
		}
		if h, ok := latinHoles[m]; ok {
			return h
		}
		return m
	case r >= '0' && r <= '9':
		if int(v) < len(digitBase) && digitBase[v] != 0 {
			return digitBase[v] + (r - '0')
		}
	}
	return r
}

// mapGreek zamienia literę grecką na znak kroju. Zgodnie z LaTeX-em \mathbf pogrubia tylko wielkie
// litery greckie, a \boldsymbol wszystkie. Drugi wynik mówi, czy znak zamieniono.
func mapGreek(v variant, r rune) (rune, bool) {
	var upper, lower rune
	switch v {
	case vBold:
		upper = 0x1D6A8
	case vItalic:
		upper = 0x1D6E2
	case vBoldItalic:
		upper, lower = 0x1D6A8, 0x1D736
	default:
		return r, false
	}
	switch {
	case r >= 0x391 && r <= 0x3A9 && r != 0x3A2:
		return upper + (r - 0x391), true
	case r == 0x2207: // ∇
		return upper + 25, true
	case lower == 0:
		return r, false
	case r >= 0x3B1 && r <= 0x3C9:
		return lower + (r - 0x3B1), true
	}
	// warianty liter leżą w bloku za ω, w kolejności ∂ ϵ ϑ ϰ ϕ ϱ ϖ
	for i, x := range [...]rune{0x2202, 0x3F5, 0x3D1, 0x3F0, 0x3D5, 0x3F1, 0x3D6} {
		if r == x {
			return lower + 25 + rune(i), true
		}
	}
	return r, false
}
