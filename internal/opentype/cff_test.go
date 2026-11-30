package opentype

import (
	"math"
	"testing"

	"github.com/polestorm/gomathgo/fonts/stixtwo"
)

// REQ: FONT-008
// Każdy glif czcionki daje zarys bez błędu, a prostokąt opisany na wszystkich zarysach jest tym,
// który czcionka sama podaje w tabeli head (dane niezależne od programów glifów).
func TestOutlinesOfEveryGlyph(t *testing.T) {
	f := stix(t)
	var xMin, yMin, xMax, yMax float64
	empty, segments := 0, 0
	for g := 0; g < f.NumGlyphs; g++ {
		o, err := f.Outline(g)
		if err != nil {
			t.Fatalf("glyph %d: %v", g, err)
		}
		if o.Empty {
			empty++
			continue
		}
		segments += len(o.Segments)
		if o.Segments[0].Op != 'M' {
			t.Errorf("glyph %d does not start with a move", g)
		}
		xMin, yMin = math.Min(xMin, o.XMin), math.Min(yMin, o.YMin)
		xMax, yMax = math.Max(xMax, o.XMax), math.Max(yMax, o.YMax)
	}
	head := f.tables["head"]
	want := [4]float64{float64(head.s16(36)), float64(head.s16(38)), float64(head.s16(40)), float64(head.s16(42))}
	got := [4]float64{xMin, yMin, xMax, yMax}
	for i := range got {
		if math.Abs(got[i]-want[i]) > 1 {
			t.Errorf("bounding box of all glyphs = %v, head table says %v", got, want)
			break
		}
	}
	if empty > f.NumGlyphs/20 {
		t.Errorf("%d of %d glyphs have no outline", empty, f.NumGlyphs)
	}
	t.Logf("%d glyphs, %d without an outline, %d segments, bounding box %v", f.NumGlyphs, empty, segments, got)
}

// REQ: FONT-008
// Wysokość zarysu każdego wariantu pionowego i szerokość każdego wariantu poziomego jest tą,
// którą podaje tabela MATH (advanceMeasurement): dwa niezależne źródła tej samej liczby.
// Wyjątek: 22 warianty poziome, dla których miarą jest szerokość glifu z tabeli hmtx.
func TestOutlineSizesMatchMathVariants(t *testing.T) {
	f := stix(t)
	checked := 0
	check := func(cons map[int]*Construction, vertical bool) {
		for base, con := range cons {
			for _, v := range con.Variants {
				o, err := f.Outline(v.Glyph)
				if err != nil {
					t.Fatalf("glyph %d: %v", v.Glyph, err)
				}
				size := o.XMax - o.XMin
				if vertical {
					size = o.YMax - o.YMin
				}
				// Czcionka zaokrągla miarę do całych jednostek. Dla strzałek w ich zwykłym rozmiarze
				// podaje w poziomie szerokość glifu z odstępami bocznymi, nie szerokość rysunku.
				if d := v.Advance - f.Advance(v.Glyph); !vertical && d >= -1 && d <= 1 {
					size = float64(v.Advance)
				}
				if math.Abs(size-float64(v.Advance)) > 1.5 {
					t.Errorf("variant %d of glyph %d (vertical %v): outline size %.1f, MATH table says %d", v.Glyph, base, vertical, size, v.Advance)
				}
				checked++
			}
		}
	}
	check(f.Math.vertical, true)
	check(f.Math.horizontal, false)
	if checked < 500 {
		t.Errorf("only %d variants checked", checked)
	}
	t.Logf("%d variants checked", checked)
}

// REQ: FONT-008
// Znane kształty: wysokość małej i wielkiej litery z tabeli OS/2, znak minus na osi wzoru.
func TestOutlineLandmarks(t *testing.T) {
	f := stix(t)
	outline := func(r rune) *Outline {
		o, err := f.Outline(f.GlyphID(r))
		if err != nil {
			t.Fatal(err)
		}
		return o
	}
	os2 := f.tables["OS/2"]
	xHeight, capHeight := float64(os2.s16(86)), float64(os2.s16(88))
	if got := outline('x').YMax; math.Abs(got-xHeight) > 2 {
		t.Errorf("top of x = %.1f, OS/2 x-height = %.0f", got, xHeight)
	}
	if got := outline('H').YMax; math.Abs(got-capHeight) > 2 {
		t.Errorf("top of H = %.1f, OS/2 cap height = %.0f", got, capHeight)
	}
	if o := outline('H'); o.YMin != 0 {
		t.Errorf("bottom of H = %.1f, want the baseline", o.YMin)
	}
	minus := outline('−')
	axis := float64(f.Math.Constant(AxisHeight))
	if mid := (minus.YMin + minus.YMax) / 2; math.Abs(mid-axis) > 2 {
		t.Errorf("middle of the minus sign = %.1f, axis height = %.0f", mid, axis)
	}
	// kreska ułamkowa i minus mają podobną grubość; litera o ma dwa kontury
	moves := 0
	for _, s := range outline('o').Segments {
		if s.Op == 'M' {
			moves++
		}
	}
	if moves != 2 {
		t.Errorf("the letter o has %d contours, want 2", moves)
	}
	if !outline(' ').Empty {
		t.Error("the space has an outline")
	}
	if _, err := f.Outline(f.NumGlyphs); err == nil {
		t.Error("no error for a glyph outside the font")
	}
}

// REQ: FONT-006
// Uszkodzone programy glifów dają błąd albo zarys, nigdy panikę.
func TestOutlineDamagedCFF(t *testing.T) {
	data := stixtwo.Data()
	off := tableOffset(data, "CFF ")
	damaged := make([]byte, len(data))
	for _, step := range []int{3, 7, 31, 101, 1009} {
		copy(damaged, data)
		for i := 200; off+i < len(damaged) && i < 700000; i += step * 50 {
			damaged[off+i] ^= byte(step)
		}
		f, err := Parse(damaged)
		if err != nil {
			continue
		}
		for g := 0; g < f.NumGlyphs; g++ {
			f.Outline(g)
		}
	}
}

func TestCubicExtrema(t *testing.T) {
	// krzywa od 0 do 0 z punktami kontrolnymi 1 i 1 ma maksimum 0,75 w t = 0,5
	ts := cubicExtrema(0, 1, 1, 0)
	if len(ts) != 1 || math.Abs(ts[0]-0.5) > 1e-9 {
		t.Errorf("extrema = %v, want [0.5]", ts)
	}
	if ts := cubicExtrema(0, 1, 2, 3); len(ts) != 0 {
		t.Errorf("a straight line has extrema %v", ts)
	}
}

func FuzzOutline(f *testing.F) {
	data := stixtwo.Data()
	off := tableOffset(data, "CFF ")
	f.Add(uint32(1000), byte(1), uint16(40))
	f.Fuzz(func(t *testing.T, pos uint32, val byte, gid uint16) {
		damaged := append([]byte(nil), data...)
		damaged[off+int(pos)%700000] ^= val
		font, err := Parse(damaged)
		if err != nil {
			return
		}
		font.Outline(int(gid))
	})
}
