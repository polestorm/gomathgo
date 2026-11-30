package opentype

// Constant to numer stałej składu z tabeli MathConstants, w kolejności specyfikacji.
type Constant int

// Stałe tabeli MathConstants. Dwie pierwsze i ostatnia to procenty, pozostałe to długości
// w jednostkach czcionki.
const (
	ScriptPercentScaleDown Constant = iota
	ScriptScriptPercentScaleDown
	DelimitedSubFormulaMinHeight
	DisplayOperatorMinHeight
	MathLeading
	AxisHeight
	AccentBaseHeight
	FlattenedAccentBaseHeight
	SubscriptShiftDown
	SubscriptTopMax
	SubscriptBaselineDropMin
	SuperscriptShiftUp
	SuperscriptShiftUpCramped
	SuperscriptBottomMin
	SuperscriptBaselineDropMax
	SubSuperscriptGapMin
	SuperscriptBottomMaxWithSubscript
	SpaceAfterScript
	UpperLimitGapMin
	UpperLimitBaselineRiseMin
	LowerLimitGapMin
	LowerLimitBaselineDropMin
	StackTopShiftUp
	StackTopDisplayStyleShiftUp
	StackBottomShiftDown
	StackBottomDisplayStyleShiftDown
	StackGapMin
	StackDisplayStyleGapMin
	StretchStackTopShiftUp
	StretchStackBottomShiftDown
	StretchStackGapAboveMin
	StretchStackGapBelowMin
	FractionNumeratorShiftUp
	FractionNumeratorDisplayStyleShiftUp
	FractionDenominatorShiftDown
	FractionDenominatorDisplayStyleShiftDown
	FractionNumeratorGapMin
	FractionNumDisplayStyleGapMin
	FractionRuleThickness
	FractionDenominatorGapMin
	FractionDenomDisplayStyleGapMin
	SkewedFractionHorizontalGap
	SkewedFractionVerticalGap
	OverbarVerticalGap
	OverbarRuleThickness
	OverbarExtraAscender
	UnderbarVerticalGap
	UnderbarRuleThickness
	UnderbarExtraDescender
	RadicalVerticalGap
	RadicalDisplayStyleVerticalGap
	RadicalRuleThickness
	RadicalExtraAscender
	RadicalKernBeforeDegree
	RadicalKernAfterDegree
	RadicalDegreeBottomRaisePercent
	numConstants
)

// Math to zawartość tabeli MATH.
type Math struct {
	constants [numConstants]int

	italics   map[int]int // glif → poprawka kursywy
	topAccent map[int]int // glif → pozioma współrzędna punktu zaczepienia akcentu
	extended  map[int]bool

	// MinConnectorOverlap to najmniejsza zakładka sąsiednich części złożenia.
	MinConnectorOverlap int
	vertical            map[int]*Construction
	horizontal          map[int]*Construction
}

// Construction opisuje, jak glif rośnie w jednym kierunku: gotowe większe warianty, a gdy
// i one nie wystarczą, złożenie z części.
type Construction struct {
	Variants []Variant
	Assembly *Assembly // nil, gdy glifu nie da się składać z części
}

// Variant to większa wersja glifu i jej rozmiar w kierunku wzrostu.
type Variant struct {
	Glyph   int
	Advance int
}

// Assembly to złożenie glifu z części, od dołu do góry albo od lewej do prawej.
type Assembly struct {
	ItalicsCorrection int
	Parts             []Part
}

// Part to część złożenia. Extender wolno powtarzać dowolną liczbę razy (także zero); pozostałe
// części występują dokładnie raz. Sąsiednie części zachodzą na siebie najwyżej o mniejszą
// z długości łączników, a najmniej o MinConnectorOverlap.
type Part struct {
	Glyph          int
	StartConnector int
	EndConnector   int
	FullAdvance    int
	Extender       bool
}

// Granice chroniące przed plikiem, który podaje ogromne liczniki.
const (
	maxVariants = 64
	maxParts    = 64
)

// Constant zwraca wartość stałej.
func (m *Math) Constant(c Constant) int {
	if c < 0 || c >= numConstants {
		return 0
	}
	return m.constants[c]
}

// ItalicsCorrection zwraca poprawkę kursywy glifu (0, gdy czcionka jej nie podaje).
func (m *Math) ItalicsCorrection(gid int) int { return m.italics[gid] }

// TopAccentAttachment zwraca poziomą współrzędną punktu, w którym nad glifem zaczepia się akcent.
func (m *Math) TopAccentAttachment(gid int) (x int, ok bool) {
	x, ok = m.topAccent[gid]
	return x, ok
}

// ExtendedShape mówi, czy glif jest wysokim kształtem (np. duży nawias), przy którym indeksy
// ustawia się względem jego krawędzi, a nie linii bazowej.
func (m *Math) ExtendedShape(gid int) bool { return m.extended[gid] }

// Vertical zwraca opis wzrostu glifu w pionie; nil, gdy glif nie rośnie.
func (m *Math) Vertical(gid int) *Construction { return m.vertical[gid] }

// Horizontal zwraca opis wzrostu glifu w poziomie; nil, gdy glif nie rośnie.
func (m *Math) Horizontal(gid int) *Construction { return m.horizontal[gid] }

func readMath(t reader, numGlyphs int) *Math {
	if t.u16(0) != 1 {
		panic(malformed{"MATH table version"})
	}
	m := &Math{}

	// MathConstants: dwie liczby int16, dwie UFWORD, 51 rekordów MathValue (wartość i odsyłacz
	// do tabeli urządzenia, którego nie używamy) i końcowa liczba int16.
	c := t.at(t.u16(4))
	m.constants[ScriptPercentScaleDown] = c.s16(0)
	m.constants[ScriptScriptPercentScaleDown] = c.s16(2)
	m.constants[DelimitedSubFormulaMinHeight] = c.u16(4)
	m.constants[DisplayOperatorMinHeight] = c.u16(6)
	for i := MathLeading; i <= RadicalKernAfterDegree; i++ {
		m.constants[i] = c.s16(8 + 4*int(i-MathLeading))
	}
	m.constants[RadicalDegreeBottomRaisePercent] = c.s16(8 + 4*int(RadicalDegreeBottomRaisePercent-MathLeading))

	info := t.at(t.u16(6))
	m.italics = valueMap(info, info.u16(0), numGlyphs)
	m.topAccent = valueMap(info, info.u16(2), numGlyphs)
	m.extended = map[int]bool{}
	if off := info.u16(4); off != 0 {
		for g := range coverage(info.at(off), numGlyphs) {
			m.extended[g] = true
		}
	}

	v := t.at(t.u16(8))
	m.MinConnectorOverlap = v.u16(0)
	vertCount, horizCount := v.u16(6), v.u16(8)
	m.vertical = constructions(v, v.u16(2), vertCount, 10, numGlyphs)
	m.horizontal = constructions(v, v.u16(4), horizCount, 10+2*vertCount, numGlyphs)
	return m
}

// valueMap czyta tabelę „pokrycie, licznik, rekordy MathValue” (poprawki kursywy, punkty akcentów).
func valueMap(info reader, off, numGlyphs int) map[int]int {
	values := map[int]int{}
	if off == 0 {
		return values
	}
	table := info.at(off)
	count := table.u16(2)
	for g, i := range coverage(table.at(table.u16(0)), numGlyphs) {
		if i < count {
			values[g] = table.s16(4 + 4*i)
		}
	}
	return values
}

func constructions(v reader, coverageOff, count, offsets, numGlyphs int) map[int]*Construction {
	out := map[int]*Construction{}
	if coverageOff == 0 {
		return out
	}
	for g, i := range coverage(v.at(coverageOff), numGlyphs) {
		if i >= count {
			continue
		}
		con := v.at(v.u16(offsets + 2*i))
		n := con.u16(2)
		if n > maxVariants {
			panic(malformed{"too many glyph variants"})
		}
		c := &Construction{Variants: make([]Variant, n)}
		for k := range c.Variants {
			c.Variants[k] = Variant{Glyph: con.u16(4 + 4*k), Advance: con.u16(6 + 4*k)}
		}
		if off := con.u16(0); off != 0 {
			a := con.at(off)
			parts := a.u16(4)
			if parts > maxParts {
				panic(malformed{"too many assembly parts"})
			}
			c.Assembly = &Assembly{ItalicsCorrection: a.s16(0), Parts: make([]Part, parts)}
			for k := range c.Assembly.Parts {
				p := a.at(6 + 10*k)
				c.Assembly.Parts[k] = Part{
					Glyph:          p.u16(0),
					StartConnector: p.u16(2),
					EndConnector:   p.u16(4),
					FullAdvance:    p.u16(6),
					Extender:       p.u16(8)&1 != 0,
				}
			}
		}
		out[g] = c
	}
	return out
}
