package opentype

import (
	"errors"
	"testing"

	"github.com/polestorm/gomathgo/fonts/stixtwo"
)

func stix(t testing.TB) *Font {
	t.Helper()
	f, err := Parse(stixtwo.Data())
	if err != nil {
		t.Fatal(err)
	}
	return f
}

// REQ: FONT-001 FONT-002
// Wartości odczytane z czcionki STIX Two Math 2.13 b171. Część z nich podaje ADR 0007 (wypis
// narzędzia tools/mathtable), pozostałe sprawdzono z tabelą metryk tej czcionki.
func TestParseSTIXTwoMath(t *testing.T) {
	f := stix(t)
	if f.UnitsPerEm != 1000 {
		t.Errorf("UnitsPerEm = %d, want 1000", f.UnitsPerEm)
	}
	if f.NumGlyphs < 3000 {
		t.Errorf("NumGlyphs = %d, want several thousand", f.NumGlyphs)
	}
	if f.Math == nil {
		t.Fatal("no MATH table")
	}
	for _, c := range []struct {
		r    rune
		name string
	}{{'x', "x"}, {'∑', "sum"}, {'→', "arrow"}, {0x1d44e, "italic a"}, {0x1d53b, "double-struck D"}, {0x20d7, "combining arrow"}} {
		if f.GlyphID(c.r) == 0 {
			t.Errorf("no glyph for %s (U+%04X)", c.name, c.r)
		}
	}
	if f.GlyphID(0x10fffd) != 0 {
		t.Error("a glyph for U+10FFFD")
	}
	if w := f.Advance(f.GlyphID('0')); w < 300 || w > 700 {
		t.Errorf("advance of the digit zero = %d", w)
	}
	if f.Advance(-1) != 0 || f.Advance(f.NumGlyphs) != 0 {
		t.Error("advance of a glyph outside the font is not zero")
	}
}

// REQ: FONT-003
func TestMathConstants(t *testing.T) {
	m := stix(t).Math
	for _, c := range []struct {
		name string
		c    Constant
		want int
	}{
		{"AccentBaseHeight", AccentBaseHeight, 480},
		{"FlattenedAccentBaseHeight", FlattenedAccentBaseHeight, 656},
	} {
		if got := m.Constant(c.c); got != c.want {
			t.Errorf("%s = %d, want %d", c.name, got, c.want)
		}
	}
	// zakresy, w których muszą leżeć stałe każdej sensownej czcionki o 1000 jednostek na em
	for _, c := range []struct {
		name     string
		c        Constant
		min, max int
	}{
		{"ScriptPercentScaleDown", ScriptPercentScaleDown, 60, 80},
		{"ScriptScriptPercentScaleDown", ScriptScriptPercentScaleDown, 45, 65},
		{"AxisHeight", AxisHeight, 200, 300},
		{"FractionRuleThickness", FractionRuleThickness, 30, 90},
		{"RadicalRuleThickness", RadicalRuleThickness, 30, 90},
		{"DisplayOperatorMinHeight", DisplayOperatorMinHeight, 1000, 2500},
		{"SuperscriptShiftUp", SuperscriptShiftUp, 250, 500},
		{"SubscriptShiftDown", SubscriptShiftDown, 100, 350},
		{"RadicalDegreeBottomRaisePercent", RadicalDegreeBottomRaisePercent, 40, 80},
	} {
		if got := m.Constant(c.c); got < c.min || got > c.max {
			t.Errorf("%s = %d, want between %d and %d", c.name, got, c.min, c.max)
		}
	}
	if m.Constant(-1) != 0 || m.Constant(numConstants) != 0 {
		t.Error("a constant outside the table is not zero")
	}
}

// REQ: FONT-004 FONT-005
// Dane z ADR 0007 (sekcja „Podstawy w dokumentach”): które znaki rosną w poziomie i gdzie
// zaczepia się akcent.
func TestMathGlyphData(t *testing.T) {
	f := stix(t)
	m := f.Math
	for _, c := range []struct {
		r        rune
		variants int // -1: brak konstrukcji poziomej
		parts    int
	}{
		{'^', -1, 0}, {0x2c6, -1, 0}, {'~', -1, 0}, {0x27f6, -1, 0},
		{0x302, 6, 0}, {0x303, 6, 0}, {0x30c, 6, 0},
		{0x305, 6, 2}, {0x203e, 1, 2}, {0x2190, 1, 2}, {0x2192, 1, 2}, {0x2194, 1, 3},
		{0x20d7, 6, 2}, {0x20e1, 1, 3}, {0x23de, 6, 5}, {0x23df, 6, 5},
	} {
		con := m.Horizontal(f.GlyphID(c.r))
		switch {
		case c.variants < 0:
			if con != nil {
				t.Errorf("U+%04X has a horizontal construction", c.r)
			}
		case con == nil:
			t.Errorf("U+%04X has no horizontal construction", c.r)
		default:
			parts := 0
			if con.Assembly != nil {
				parts = len(con.Assembly.Parts)
			}
			if len(con.Variants) != c.variants || parts != c.parts {
				t.Errorf("U+%04X: %d variants and %d parts, want %d and %d", c.r, len(con.Variants), parts, c.variants, c.parts)
			}
		}
	}
	for _, c := range []struct {
		r    rune
		want int
	}{{0x302, -230}, {0x303, -230}, {0x305, -200}, {0x20d7, -230}} {
		if x, ok := m.TopAccentAttachment(f.GlyphID(c.r)); !ok || x != c.want {
			t.Errorf("top accent attachment of U+%04X = %d, %v, want %d", c.r, x, ok, c.want)
		}
	}
	if _, ok := m.TopAccentAttachment(f.GlyphID('^')); ok {
		t.Error("U+005E has a top accent attachment")
	}

	// nawias rośnie w pionie: kolejne warianty są coraz wyższe, a złożenie ma część powtarzalną
	paren := m.Vertical(f.GlyphID('('))
	if paren == nil || len(paren.Variants) < 3 || paren.Assembly == nil {
		t.Fatalf("no vertical construction for the parenthesis: %+v", paren)
	}
	for i := 1; i < len(paren.Variants); i++ {
		if paren.Variants[i].Advance <= paren.Variants[i-1].Advance {
			t.Errorf("parenthesis variant %d is not taller than variant %d", i, i-1)
		}
	}
	extenders := 0
	for _, p := range paren.Assembly.Parts {
		if p.Glyph <= 0 || p.Glyph >= f.NumGlyphs || p.FullAdvance <= 0 {
			t.Errorf("bad assembly part %+v", p)
		}
		if p.Extender {
			extenders++
		}
	}
	if extenders == 0 {
		t.Error("the assembly of the parenthesis has no extender")
	}
	if m.MinConnectorOverlap <= 0 {
		t.Errorf("MinConnectorOverlap = %d", m.MinConnectorOverlap)
	}
	if m.Vertical(f.GlyphID('x')) != nil {
		t.Error("the letter x has a vertical construction")
	}
	// litera kursywna ma poprawkę kursywy, całka jest wysokim kształtem po powiększeniu
	if m.ItalicsCorrection(f.GlyphID(0x1d453)) <= 0 { // 𝑓
		t.Error("italic f has no italics correction")
	}
}

// REQ: FONT-006
// Błędny plik daje błąd, nie panikę: obcięcia w każdym miejscu i uszkodzone bajty.
func TestParseMalformed(t *testing.T) {
	data := stixtwo.Data()
	for _, n := range []int{0, 1, 4, 11, 12, 100, 300, 1000, len(data) / 2, len(data) - 1} {
		if _, err := Parse(data[:n]); !errors.Is(err, ErrMalformed) {
			t.Errorf("font cut to %d bytes: %v", n, err)
		}
	}
	if _, err := Parse([]byte("not a font at all")); !errors.Is(err, ErrMalformed) {
		t.Errorf("text instead of a font: %v", err)
	}
	// uszkodzenie tabel, które czytamy: wynik to błąd albo czcionka, nigdy panika
	damaged := make([]byte, len(data))
	for _, name := range []string{"MATH", "cmap", "hhea", "maxp", "GSUB"} {
		copy(damaged, data)
		off := tableOffset(data, name)
		for i := 0; i < 4000 && off+i < len(damaged); i += 7 {
			damaged[off+i] ^= 0xff
		}
		Parse(damaged)
	}
}

func tableOffset(data []byte, name string) int {
	r := reader(data)
	for i, n := 0, r.u16(4); i < n; i++ {
		rec := r.at(12 + 16*i)
		if string(rec[:4]) == name {
			return rec.u32(8)
		}
	}
	return 0
}

func FuzzParse(f *testing.F) {
	data := stixtwo.Data()
	f.Add(data[:2000])
	f.Add([]byte("OTTO\x00\x01"))
	f.Fuzz(func(t *testing.T, b []byte) {
		if font, err := Parse(b); err == nil {
			font.GlyphID('x')
			font.Advance(1)
		}
	})
}

// REQ: FONT-009
// Kształty dla indeksów (cecha ssty): prim ma dwa, coraz większe przed zmniejszeniem; glif bez
// osobnego kształtu zostaje sobą.
func TestScriptVariants(t *testing.T) {
	f := stix(t)
	if len(f.scripts) < 100 {
		t.Fatalf("%d glyphs with script variants, want hundreds", len(f.scripts))
	}
	prime := f.GlyphID(0x2032)
	first, second := f.ScriptVariant(prime, 1), f.ScriptVariant(prime, 2)
	if first == prime || first == 0 {
		t.Errorf("the prime has no script variant")
	}
	if f.ScriptVariant(prime, 0) != prime {
		t.Error("level 0 changes the glyph")
	}
	if f.ScriptVariant(prime, 9) != second {
		t.Error("levels above the last variant do not give the last variant")
	}
	a := f.GlyphID(0x1d44e) // 𝑎
	sa := f.ScriptVariant(a, 1)
	if sa == a {
		t.Skip("italic a has no script variant in this font")
	}
	// kształt indeksowy jest po to, żeby po zmniejszeniu nie był za chudy: przed zmniejszeniem
	// jest szerszy od zwykłego
	if f.Advance(sa) <= f.Advance(a) {
		t.Errorf("script variant of italic a is not wider: %d and %d", f.Advance(sa), f.Advance(a))
	}
	for g, alts := range f.scripts {
		for _, v := range alts {
			if v <= 0 || v >= f.NumGlyphs {
				t.Fatalf("glyph %d has script variant %d outside the font", g, v)
			}
		}
	}
}
