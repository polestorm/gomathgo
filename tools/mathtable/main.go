// Command mathtable prints what the OpenType MATH table of a font says about the characters
// that gomathgo writes as accents and covers: whether the glyph has horizontal size variants
// or an assembly (without them a browser cannot stretch it) and its top accent attachment.
// The output is the evidence quoted in docs/adr/0007-accents.md.
//
//	go run ./tools/mathtable /System/Library/Fonts/Supplemental/STIXTwoMath.otf
package main

import (
	"encoding/binary"
	"fmt"
	"os"
)

// characters: kandydaci na akcenty i nakrycia (MathML Core, dodatek B.3) oraz znaki, których używamy.
var characters = []rune{
	0x5e, 0x2c6, 0x302, // daszek
	0x7e, 0x2dc, 0x303, // tylda
	0xaf, 0x2c9, 0x304, 0x305, 0x203e, 0x5f, // kreska
	0x2c7, 0x30c, 0x2d8, 0x306, // haczek, łuk
	0xb4, 0x60, 0x2d9, 0xa8, // akuty i kropki
	0x2190, 0x2192, 0x2194, 0x27f6, 0x20d6, 0x20d7, 0x20e1, // strzałki
	0x23de, 0x23df, // klamry
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: mathtable font.otf")
		os.Exit(2)
	}
	data, err := os.ReadFile(os.Args[1])
	if err == nil {
		err = report(data)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "mathtable:", err)
		os.Exit(1)
	}
}

type errTruncated struct{}

func (errTruncated) Error() string { return "font file is truncated or not an OpenType font" }

// reader czyta liczby big-endian; wyjście poza dane kończy program błędem zamiast paniki.
type reader []byte

func (r reader) u16(off int) int {
	if off < 0 || off+2 > len(r) {
		panic(errTruncated{})
	}
	return int(binary.BigEndian.Uint16(r[off:]))
}

func (r reader) u32(off int) int {
	if off < 0 || off+4 > len(r) {
		panic(errTruncated{})
	}
	return int(binary.BigEndian.Uint32(r[off:]))
}

func (r reader) at(off int) reader {
	if off < 0 || off > len(r) {
		panic(errTruncated{})
	}
	return r[off:]
}

func report(data []byte) (err error) {
	defer func() {
		if p := recover(); p != nil {
			e, ok := p.(errTruncated)
			if !ok {
				panic(p)
			}
			err = e
		}
	}()
	file := reader(data)
	tables := map[string]reader{}
	for i := 0; i < file.u16(4); i++ {
		rec := file.at(12 + 16*i)
		tables[string(rec[:4])] = file.at(rec.u32(8))
	}
	for _, name := range []string{"head", "cmap", "MATH"} {
		if tables[name] == nil {
			return fmt.Errorf("font has no %s table", name)
		}
	}
	glyphs := glyphIDs(tables["cmap"])
	math := tables["MATH"]
	constants := math.at(math.u16(4))
	// MathConstants: cztery liczby 16-bitowe, potem rekordy MathValue po 4 bajty:
	// mathLeading, axisHeight, accentBaseHeight, flattenedAccentBaseHeight.
	fmt.Printf("unitsPerEm %d, accentBaseHeight %d, flattenedAccentBaseHeight %d\n",
		tables["head"].u16(18), int16(constants.u16(16)), int16(constants.u16(20)))

	info := math.at(math.u16(6))
	attach := info.at(info.u16(2))
	attachIndex := coverage(attach.at(attach.u16(0)))
	variants := math.at(math.u16(8))
	horizIndex := coverage(variants.at(variants.u16(4)))
	vertCount := variants.u16(6)

	for _, c := range characters {
		g, ok := glyphs[c]
		if !ok {
			fmt.Printf("U+%04X  no glyph\n", c)
			continue
		}
		stretch := "no horizontal construction"
		if i, ok := horizIndex[g]; ok {
			con := variants.at(variants.u16(10 + 2*vertCount + 2*i))
			stretch = fmt.Sprintf("%d horizontal variants", con.u16(2))
			if off := con.u16(0); off != 0 {
				stretch += fmt.Sprintf(", assembly of %d parts", con.at(off).u16(4))
			} else {
				stretch += ", no assembly"
			}
		}
		top := "no top accent attachment"
		if i, ok := attachIndex[g]; ok {
			top = fmt.Sprintf("top accent attachment %d", int16(attach.u16(4+4*i)))
		}
		fmt.Printf("U+%04X  %s; %s\n", c, stretch, top)
	}
	return nil
}

// glyphIDs czyta podtabelę cmap formatu 12 albo 4.
func glyphIDs(cmap reader) map[rune]int {
	ids := map[rune]int{}
	var format4 reader
	for i := 0; i < cmap.u16(2); i++ {
		sub := cmap.at(cmap.u32(4 + 8*i + 4))
		switch sub.u16(0) {
		case 12:
			for j := 0; j < sub.u32(12); j++ {
				group := sub.at(16 + 12*j)
				first, last, start := group.u32(0), group.u32(4), group.u32(8)
				if last-first > 0x10ffff {
					panic(errTruncated{})
				}
				for c := first; c <= last; c++ {
					ids[rune(c)] = start + c - first
				}
			}
			return ids
		case 4:
			format4 = sub
		}
	}
	if format4 == nil {
		return ids
	}
	segs := format4.u16(6) / 2
	for s := 0; s < segs; s++ {
		end, start := format4.u16(14+2*s), format4.u16(16+2*segs+2*s)
		delta, rangeOff := format4.u16(16+4*segs+2*s), format4.u16(16+6*segs+2*s)
		for c := start; c <= end && c != 0xffff; c++ {
			g := c
			if rangeOff != 0 {
				g = format4.u16(16 + 6*segs + 2*s + rangeOff + 2*(c-start))
				if g == 0 {
					continue
				}
			}
			ids[rune(c)] = (g + delta) & 0xffff
		}
	}
	return ids
}

// coverage: tabela Coverage formatu 1 (lista glifów) albo 2 (zakresy) jako glif → indeks.
func coverage(table reader) map[int]int {
	index := map[int]int{}
	switch table.u16(0) {
	case 1:
		for i := 0; i < table.u16(2); i++ {
			index[table.u16(4+2*i)] = i
		}
	case 2:
		for i := 0; i < table.u16(2); i++ {
			first, last, start := table.u16(4+6*i), table.u16(6+6*i), table.u16(8+6*i)
			for g := first; g <= last; g++ {
				index[g] = start + g - first
			}
		}
	}
	return index
}
