// Command gomathgo converts mathematical formulas.
//
//	gomathgo [-display] [-strict] 'x^2 + y^2'             LaTeX to MathML
//	gomathgo -to svg -display '\frac{a}{b}'               LaTeX to SVG
//	gomathgo -from mathml -to svg < formula.mml           MathML to SVG
//
// The formula is taken from the arguments or, without arguments, from standard input; the result
// goes to standard output. SVG is typeset with the bundled STIX Two Math font, or with the font
// given by -font. A formula outside the supported subset is reported on standard error with its
// code, line and column, and the exit status is 1.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/polestorm/gomathgo/fonts/stixtwo"
	"github.com/polestorm/gomathgo/formula"
	"github.com/polestorm/gomathgo/mathsvg"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

// maxMathML ogranicza wejście MathML czytane ze standardowego wejścia (limit biblioteki jest taki sam).
const maxMathML = 16 << 20

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("gomathgo", flag.ContinueOnError)
	flags.SetOutput(stderr)
	display := flags.Bool("display", false, "render a displayed formula (display=\"block\"); for LaTeX input")
	strict := flags.Bool("strict", false, "accept only LaTeX and amsmath commands, not the Wikipedia shortcuts (\\R, \\N, ...)")
	from := flags.String("from", "latex", "input: latex or mathml")
	to := flags.String("to", "mathml", "output: mathml or svg")
	fontPath := flags.String("font", "", "OpenType font with a MATH table and CFF outlines for SVG (default: the bundled STIX Two Math)")
	flags.Usage = func() {
		fmt.Fprintln(stderr, "usage: gomathgo [-from latex|mathml] [-to mathml|svg] [-display] [-strict] [-font file] [formula]")
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		return 2
	}
	if *from != "latex" && *from != "mathml" || *to != "mathml" && *to != "svg" || *from == "mathml" && *to == "mathml" {
		fmt.Fprintln(stderr, "gomathgo: -from is latex or mathml, -to is mathml or svg, and they must differ")
		return 2
	}
	limit := int64(formula.MaxInputLength)
	if *from == "mathml" {
		limit = maxMathML
	}
	src := strings.Join(flags.Args(), " ")
	if flags.NArg() == 0 {
		// jeden bajt ponad limit wystarczy, żeby biblioteka zgłosiła input-too-long
		b, err := io.ReadAll(io.LimitReader(stdin, limit+1))
		if err != nil {
			fmt.Fprintln(stderr, "gomathgo:", err)
			return 1
		}
		src = string(b)
	}
	var out []byte
	var err error
	if *to == "mathml" {
		out, err = formula.MathML(src, formula.Options{Display: *display, Strict: *strict})
	} else {
		data := stixtwo.Data()
		if *fontPath != "" {
			if data, err = os.ReadFile(*fontPath); err != nil {
				fmt.Fprintln(stderr, "gomathgo:", err)
				return 1
			}
		}
		var font *mathsvg.Font
		if font, err = mathsvg.ParseFont(data); err == nil {
			var img *mathsvg.Image
			if *from == "mathml" {
				img, err = mathsvg.FromMathML([]byte(src), font)
			} else {
				img, err = mathsvg.FromLaTeX(src, font, formula.Options{Display: *display, Strict: *strict})
			}
			if err == nil {
				out = img.SVG
			}
		}
	}
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	stdout.Write(append(out, '\n'))
	return 0
}
