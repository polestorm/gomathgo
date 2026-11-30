// Command mathtable prints what the OpenType MATH table of a font says about the characters
// that gomathgo writes as accents and covers: whether the glyph has horizontal size variants
// or an assembly (without them a layout engine cannot stretch it) and its top accent attachment.
// The output is the evidence quoted in docs/adr/0007-accents.md.
//
//	go run ./tools/mathtable fonts/stixtwo/STIXTwoMath-Regular.otf
package main

import (
	"fmt"
	"os"

	"github.com/polestorm/gomathgo/internal/opentype"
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

func report(data []byte) error {
	font, err := opentype.Parse(data)
	if err != nil {
		return err
	}
	if font.Math == nil {
		return fmt.Errorf("font has no MATH table")
	}
	m := font.Math
	fmt.Printf("unitsPerEm %d, accentBaseHeight %d, flattenedAccentBaseHeight %d\n",
		font.UnitsPerEm, m.Constant(opentype.AccentBaseHeight), m.Constant(opentype.FlattenedAccentBaseHeight))
	for _, c := range characters {
		g := font.GlyphID(c)
		if g == 0 {
			fmt.Printf("U+%04X  no glyph\n", c)
			continue
		}
		stretch := "no horizontal construction"
		if con := m.Horizontal(g); con != nil {
			stretch = fmt.Sprintf("%d horizontal variants", len(con.Variants))
			if con.Assembly != nil {
				stretch += fmt.Sprintf(", assembly of %d parts", len(con.Assembly.Parts))
			} else {
				stretch += ", no assembly"
			}
		}
		top := "no top accent attachment"
		if x, ok := m.TopAccentAttachment(g); ok {
			top = fmt.Sprintf("top accent attachment %d", x)
		}
		fmt.Printf("U+%04X  %s; %s\n", c, stretch, top)
	}
	return nil
}
