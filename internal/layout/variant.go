package layout

// Odwzorowanie mathvariant na znaki bloku Mathematical Alphanumeric Symbols. MathML Core zna tylko
// mathvariant="normal" na <mi>; pozostałe wartości pochodzą z MathML 3 (rozdział 3.2.2) i piszą je
// inne narzędzia (KaTeX, pandoc). Przeglądarka zgodna z MathML Core je pomija, co zmienia znaczenie
// wzoru (zbiór ℝ staje się zmienną R), więc składamy je według tabeli Unicode (ADR 0011).

// alphabet: początek wielkich i małych liter łacińskich, liter greckich i cyfr danego kroju
// w Unicode; zero oznacza brak (znak zostaje bez zmiany).
type alphabet struct {
	upper, lower, greek, digit rune
}

var alphabets = map[string]alphabet{
	"bold":                   {0x1d400, 0x1d41a, 0x1d6a8, 0x1d7ce},
	"italic":                 {0x1d434, 0x1d44e, 0x1d6e2, 0},
	"bold-italic":            {0x1d468, 0x1d482, 0x1d71c, 0},
	"script":                 {0x1d49c, 0x1d4b6, 0, 0},
	"bold-script":            {0x1d4d0, 0x1d4ea, 0, 0},
	"fraktur":                {0x1d504, 0x1d51e, 0, 0},
	"double-struck":          {0x1d538, 0x1d552, 0, 0x1d7d8},
	"bold-fraktur":           {0x1d56c, 0x1d586, 0, 0},
	"sans-serif":             {0x1d5a0, 0x1d5ba, 0, 0x1d7e2},
	"bold-sans-serif":        {0x1d5d4, 0x1d5ee, 0x1d756, 0x1d7ec},
	"sans-serif-italic":      {0x1d608, 0x1d622, 0, 0},
	"sans-serif-bold-italic": {0x1d63c, 0x1d656, 0x1d790, 0},
	"monospace":              {0x1d670, 0x1d68a, 0, 0x1d7f6},
}

// holes: znaki, które Unicode zakodował wcześniej w bloku Letterlike Symbols; ich miejsca w bloku
// matematycznym są puste.
var holes = map[rune]rune{
	0x1d455: 0x210e,                                                                     // kursywa h
	0x1d49d: 0x212c, 0x1d4a0: 0x2130, 0x1d4a1: 0x2131, 0x1d4a3: 0x210b, 0x1d4a4: 0x2110, // pisanka B E F H I
	0x1d4a7: 0x2112, 0x1d4a8: 0x2133, 0x1d4ad: 0x211b, // pisanka L M R
	0x1d4ba: 0x212f, 0x1d4bc: 0x210a, 0x1d4c4: 0x2134, // pisanka e g o
	0x1d506: 0x212d, 0x1d50b: 0x210c, 0x1d50c: 0x2111, 0x1d515: 0x211c, 0x1d51d: 0x2128, // fraktura C H I R Z
	0x1d53a: 0x2102, 0x1d53f: 0x210d, 0x1d545: 0x2115, 0x1d547: 0x2119, 0x1d548: 0x211a, // podwójne C H N P Q
	0x1d549: 0x211d, 0x1d551: 0x2124, // podwójne R Z
}

// knownVariant mówi, czy wartość mathvariant jest obsługiwana.
func knownVariant(v string) bool {
	_, ok := alphabets[v]
	return ok || v == "normal"
}

// variant zamienia znak na jego postać w danym kroju; znak bez takiej postaci zostaje.
func variant(r rune, v string) rune {
	a, ok := alphabets[v]
	if !ok {
		return r
	}
	out := r
	switch {
	case r >= 'A' && r <= 'Z' && a.upper != 0:
		out = r - 'A' + a.upper
	case r >= 'a' && r <= 'z' && a.lower != 0:
		out = r - 'a' + a.lower
	case r >= '0' && r <= '9' && a.digit != 0:
		out = r - '0' + a.digit
	case v == "italic" && r == 0x131:
		out = 0x1d6a4
	case v == "italic" && r == 0x237:
		out = 0x1d6a5
	case a.greek != 0:
		if i := greekIndex(r); i >= 0 {
			out = a.greek + rune(i)
		}
	}
	if h, ok := holes[out]; ok {
		return h
	}
	return out
}

// greekIndex: miejsce znaku w 58-znakowym układzie alfabetu greckiego bloku matematycznego
// (wielkie Α–Ρ, ϴ, Σ–Ω, ∇, małe α–ω, ∂, ϵ, ϑ, ϰ, ϕ, ϱ, ϖ) albo -1.
func greekIndex(r rune) int {
	switch {
	case r >= 0x391 && r <= 0x3a1:
		return int(r - 0x391)
	case r == 0x3f4:
		return 17
	case r >= 0x3a3 && r <= 0x3a9:
		return 18 + int(r-0x3a3)
	case r == 0x2207:
		return 25
	case r >= 0x3b1 && r <= 0x3c9:
		return 26 + int(r-0x3b1)
	case r == 0x2202:
		return 51
	case r == 0x3f5:
		return 52
	case r == 0x3d1:
		return 53
	case r == 0x3f0:
		return 54
	case r == 0x3d5:
		return 55
	case r == 0x3f1:
		return 56
	case r == 0x3d6:
		return 57
	}
	return -1
}

// italic to odwzorowanie liter na kursywę matematyczną z dodatku C.1 specyfikacji MathML Core.
func italic(r rune) rune { return variant(r, "italic") }
