// Pakiet opentype czyta z pliku czcionki OpenType to, czego potrzebuje skład wzorów: mapę znaków,
// metryki, zarysy glifów i tabelę MATH. Pisany ze specyfikacji OpenType (docs/provenance.md).
// Plik czcionki może pochodzić od wywołującego, więc każdy odczyt sprawdza granice: błędny plik
// daje błąd, nie panikę.
package opentype

import (
	"encoding/binary"
	"errors"
	"fmt"
)

// Font to odczytana czcionka. Wartości są w jednostkach czcionki (UnitsPerEm na 1 em).
type Font struct {
	UnitsPerEm int
	Ascent     int // hhea.ascender
	Descent    int // hhea.descender, zwykle ujemny
	LineGap    int // hhea.lineGap
	XHeight    int // OS/2.sxHeight; 0, gdy czcionka jej nie podaje
	NumGlyphs  int

	tables   map[string]reader
	cmap     map[rune]int
	advances []uint16 // hmtx; ostatnia wartość obowiązuje dla dalszych glifów
	cff      *cff
	scripts  map[int][]int // glif → kształty dla indeksów (cecha ssty)
	Math     *Math         // nil, gdy czcionka nie ma tabeli MATH
}

// ErrMalformed zgłasza plik, który nie jest poprawną czcionką OpenType.
var ErrMalformed = errors.New("opentype: malformed font")

type malformed struct{ what string }

// reader czyta liczby big-endian. Wyjście poza dane przerywa odczyt przez panic(malformed),
// który Parse zamienia na błąd.
type reader []byte

func (r reader) u16(off int) int {
	if off < 0 || off+2 > len(r) {
		panic(malformed{"read outside the table"})
	}
	return int(binary.BigEndian.Uint16(r[off:]))
}

func (r reader) u8(off int) int {
	if off < 0 || off >= len(r) {
		panic(malformed{"read outside the table"})
	}
	return int(r[off])
}

func (r reader) s16(off int) int { return int(int16(r.u16(off))) }

func (r reader) u32(off int) int {
	if off < 0 || off+4 > len(r) {
		panic(malformed{"read outside the table"})
	}
	return int(binary.BigEndian.Uint32(r[off:]))
}

func (r reader) at(off int) reader {
	if off < 0 || off > len(r) {
		panic(malformed{"offset outside the table"})
	}
	return r[off:]
}

// maxGlyphs ogranicza pamięć dla pliku, który kłamie o liczbie glifów (format ma 16 bitów).
const maxGlyphs = 0xffff

// Parse czyta czcionkę. Dane muszą pozostać niezmienione, dopóki Font jest używany.
func Parse(data []byte) (f *Font, err error) {
	defer func() {
		if p := recover(); p != nil {
			m, ok := p.(malformed)
			if !ok {
				panic(p)
			}
			f, err = nil, fmt.Errorf("%w: %s", ErrMalformed, m.what)
		}
	}()
	file := reader(data)
	switch file.u32(0) {
	case 0x00010000, 0x4f54544f, 0x74727565: // TrueType, "OTTO", "true"
	default:
		panic(malformed{"not an OpenType font"})
	}
	f = &Font{tables: map[string]reader{}}
	for i, n := 0, file.u16(4); i < n; i++ {
		rec := file.at(12 + 16*i)
		off, length := rec.u32(8), rec.u32(12)
		if off > len(data) || length > len(data)-off {
			panic(malformed{"table outside the file"})
		}
		f.tables[string(rec[:4])] = file[off : off+length]
	}
	for _, name := range []string{"head", "hhea", "hmtx", "maxp", "cmap"} {
		if f.tables[name] == nil {
			panic(malformed{"no " + name + " table"})
		}
	}
	f.UnitsPerEm = f.tables["head"].u16(18)
	if f.UnitsPerEm < 16 || f.UnitsPerEm > 16384 {
		panic(malformed{"unitsPerEm out of range"})
	}
	hhea := f.tables["hhea"]
	f.Ascent, f.Descent, f.LineGap = hhea.s16(4), hhea.s16(6), hhea.s16(8)
	if os2 := f.tables["OS/2"]; len(os2) >= 88 && os2.u16(0) >= 2 {
		f.XHeight = os2.s16(86)
	}
	f.NumGlyphs = f.tables["maxp"].u16(4)
	metrics := hhea.u16(34)
	if metrics == 0 || metrics > f.NumGlyphs {
		panic(malformed{"number of horizontal metrics"})
	}
	hmtx := f.tables["hmtx"]
	f.advances = make([]uint16, metrics)
	for i := range f.advances {
		f.advances[i] = uint16(hmtx.u16(4 * i))
	}
	f.cmap = readCmap(f.tables["cmap"], f.NumGlyphs)
	if t := f.tables["CFF "]; t != nil {
		f.cff = readCFF(t, f.NumGlyphs)
	}
	if t := f.tables["GSUB"]; t != nil {
		f.scripts = readScriptVariants(t, f.NumGlyphs)
	}
	if m := f.tables["MATH"]; m != nil {
		f.Math = readMath(m, f.NumGlyphs)
	}
	return f, nil
}

// GlyphID zwraca numer glifu znaku; 0 (glif „brak”), gdy czcionka go nie ma.
func (f *Font) GlyphID(r rune) int { return f.cmap[r] }

// Advance zwraca szerokość glifu.
func (f *Font) Advance(gid int) int {
	if gid < 0 || gid >= f.NumGlyphs {
		return 0
	}
	if gid >= len(f.advances) {
		gid = len(f.advances) - 1
	}
	return int(f.advances[gid])
}

// ErrNoOutlines zgłasza czcionkę bez zarysów w formacie CFF (zarysów TrueType czytnik nie zna).
var ErrNoOutlines = errors.New("opentype: font has no CFF outlines")

// Outline zwraca zarys glifu.
func (f *Font) Outline(gid int) (o *Outline, err error) {
	if f.cff == nil {
		return nil, ErrNoOutlines
	}
	if gid < 0 || gid >= f.NumGlyphs {
		return nil, fmt.Errorf("%w: glyph %d outside the font", ErrMalformed, gid)
	}
	defer func() {
		if p := recover(); p != nil {
			m, ok := p.(malformed)
			if !ok {
				panic(p)
			}
			o, err = nil, fmt.Errorf("%w: glyph %d: %s", ErrMalformed, gid, m.what)
		}
	}()
	return f.cff.outline(gid), nil
}

// readCmap czyta mapę znaków Unicode: podtabelę formatu 12 (pełny zakres), a gdy jej nie ma,
// formatu 4 (płaszczyzna podstawowa). Numery glifów spoza czcionki są pomijane.
func readCmap(cmap reader, numGlyphs int) map[rune]int {
	var format4, format12 reader
	for i, n := 0, cmap.u16(2); i < n; i++ {
		rec := cmap.at(4 + 8*i)
		platform, encoding := rec.u16(0), rec.u16(2)
		unicode := platform == 0 || platform == 3 && (encoding == 1 || encoding == 10)
		if !unicode {
			continue
		}
		sub := cmap.at(rec.u32(4))
		switch sub.u16(0) {
		case 4:
			if format4 == nil {
				format4 = sub
			}
		case 12:
			if format12 == nil {
				format12 = sub
			}
		}
	}
	ids := map[rune]int{}
	switch {
	case format12 != nil:
		for i, n := 0, format12.u32(12); i < n; i++ {
			group := format12.at(16 + 12*i)
			first, last, start := group.u32(0), group.u32(4), group.u32(8)
			if last < first || last > 0x10ffff || last-first >= numGlyphs {
				panic(malformed{"cmap group"})
			}
			for c := first; c <= last; c++ {
				if g := start + c - first; g < numGlyphs {
					ids[rune(c)] = g
				}
			}
		}
	case format4 != nil:
		segs := format4.u16(6) / 2
		for s := 0; s < segs; s++ {
			end, start := format4.u16(14+2*s), format4.u16(16+2*segs+2*s)
			delta, rangeOff := format4.u16(16+4*segs+2*s), format4.u16(16+6*segs+2*s)
			if end < start {
				panic(malformed{"cmap segment"})
			}
			for c := start; c <= end && c != 0xffff; c++ {
				g := c
				if rangeOff != 0 {
					if g = format4.u16(16 + 6*segs + 2*s + rangeOff + 2*(c-start)); g == 0 {
						continue
					}
				}
				if g = (g + delta) & 0xffff; g != 0 && g < numGlyphs {
					ids[rune(c)] = g
				}
			}
		}
	default:
		panic(malformed{"no Unicode cmap subtable of format 4 or 12"})
	}
	return ids
}

// coverage czyta tabelę Coverage (format 1: lista glifów, format 2: zakresy) jako glif → indeks.
func coverage(table reader, numGlyphs int) map[int]int {
	index := map[int]int{}
	switch table.u16(0) {
	case 1:
		for i, n := 0, table.u16(2); i < n; i++ {
			index[table.u16(4+2*i)] = i
		}
	case 2:
		for i, n := 0, table.u16(2); i < n; i++ {
			first, last, start := table.u16(4+6*i), table.u16(6+6*i), table.u16(8+6*i)
			if last < first || last >= maxGlyphs || last-first >= numGlyphs {
				panic(malformed{"coverage range"})
			}
			for g := first; g <= last; g++ {
				index[g] = start + g - first
			}
		}
	default:
		panic(malformed{"coverage format"})
	}
	return index
}
