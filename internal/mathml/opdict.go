// Pakiet mathml zawiera to, czego skład potrzebuje z MathML Core: słownik operatorów, drzewo
// elementów i czytnik zapisu tekstowego. Pisany ze specyfikacji MathML Core (docs/provenance.md).
package mathml

import (
	"strconv"
	"strings"
	"unicode/utf16"
)

// Form to postać operatora: przedrostek, wrostek albo przyrostek.
type Form uint8

// Postaci operatora.
const (
	Infix Form = iota
	Prefix
	Postfix
)

// Operator to własności operatora ze słownika (MathML Core 3.2.4.2). Odstępy są w osiemnastych
// częściach em.
type Operator struct {
	LSpace, RSpace int
	Stretchy       bool
	Symmetric      bool
	LargeOp        bool
	MovableLimits  bool
}

// properties: własności kategorii (specyfikacja, Figure 26).
var properties = map[byte]Operator{
	0:   {LSpace: 5, RSpace: 5}, // Default i ForceDefault
	'A': {LSpace: 5, RSpace: 5, Stretchy: true},
	'B': {LSpace: 4, RSpace: 4},
	'C': {LSpace: 3, RSpace: 3},
	'D': {},
	'E': {},
	'F': {Stretchy: true, Symmetric: true},
	'G': {Stretchy: true, Symmetric: true},
	'H': {LSpace: 3, RSpace: 3, Symmetric: true, LargeOp: true},
	'I': {Stretchy: true},
	'J': {LSpace: 3, RSpace: 3, Symmetric: true, LargeOp: true, MovableLimits: true},
	'K': {},
	'L': {LSpace: 3},
	'M': {RSpace: 3},
}

type span struct{ first, last rune }

var (
	categories [3]map[byte][]span // postać → kategoria → zakresy
	inline     map[rune]bool
)

func init() {
	for i := range categories {
		categories[i] = map[byte][]span{}
	}
	for _, c := range categoryTable {
		categories[c.form][c.name] = parseRanges(c.ranges)
	}
	inline = map[rune]bool{}
	for _, s := range parseRanges(inlineAxis) {
		inline[s.first] = true
	}
}

func parseRanges(text string) []span {
	var out []span
	for _, f := range strings.Fields(text) {
		a, b, isRange := strings.Cut(f, "-")
		first, _ := strconv.ParseInt(a, 16, 32)
		last := first
		if isRange {
			last, _ = strconv.ParseInt(b, 16, 32)
		}
		out = append(out, span{rune(first), rune(last)})
	}
	return out
}

// category wykonuje algorytm z dodatku B.1: kategoria operatora o danej treści i postaci.
// Zwraca 0 dla kategorii Default i ForceDefault; forced mówi, że to ForceDefault.
func category(content string, form Form) (cat byte, forced bool) {
	units := utf16.Encode([]rune(content))
	if len(units) != 1 && len(units) != 2 {
		return 0, false
	}
	runes := []rune(content)
	c := runes[0]
	if len(units) == 1 {
		if c >= 0x320 && c <= 0x3ff {
			return 0, false
		}
	} else {
		switch {
		case len(runes) == 1: // para zastępcza: jeden znak spoza płaszczyzny podstawowej
			if (c == 0x1eef0 || c == 0x1eef1) && form == Postfix {
				return 'I', false
			}
			return 0, false
		case runes[1] == 0x338 || runes[1] == 0x20d2:
			// znak z przekreśleniem liczy się jak znak bez niego
		default:
			i := -1
			for k, p := range asciiPairs {
				if p == content {
					i = k
				}
			}
			if i < 0 {
				return 0, false
			}
			c = 0x320 + rune(i)
		}
	}
	if form == Infix && (c == 0x7c || c == 0x223c) {
		return 0, true
	}
	for name, spans := range categories[form] {
		for _, s := range spans {
			if c >= s.first && c <= s.last {
				return name, false
			}
		}
	}
	return 0, false
}

// Lookup zwraca własności operatora. Gdy postać nie była podana wprost (explicit jest fałszem)
// i słownik nie zna operatora w postaci wynikającej z położenia, próbowane są kolejno wrostek,
// przyrostek i przedrostek (MathML Core 3.2.4.2).
func Lookup(content string, form Form, explicit bool) Operator {
	cat, forced := category(content, form)
	if cat == 0 && !forced && !explicit {
		for _, f := range []Form{Infix, Postfix, Prefix} {
			if cat, forced = category(content, f); cat != 0 || forced {
				break
			}
		}
	}
	return properties[cat]
}

// InlineAxis mówi, czy operator rozciąga się w poziomie (strzałki, kreski, klamry nad wzorem);
// pozostałe rozciągają się w pionie. Dotyczy operatora z jednego znaku.
func InlineAxis(content string) bool {
	r := []rune(content)
	return len(r) == 1 && inline[r[0]]
}
