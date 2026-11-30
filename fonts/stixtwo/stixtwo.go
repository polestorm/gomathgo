// Package stixtwo holds the STIX Two Math typeface (version 2.13 b171) for the SVG output of
// gomathgo. A program that produces only MathML does not import this package and does not carry
// the font.
//
// The font is the unmodified file fonts/static_otf/STIXTwoMath-Regular.otf of
// https://github.com/stipub/stixfonts at tag v2.13b171, copyright The STIX Fonts Project Authors,
// distributed under the SIL Open Font License 1.1 (OFL.txt in this directory).
package stixtwo

import _ "embed"

//go:embed STIXTwoMath-Regular.otf
var data []byte

// Data returns the font file. The slice must not be modified.
func Data() []byte { return data }
