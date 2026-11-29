// Command gomathgo turns a LaTeX formula into MathML.
//
//	gomathgo [-display] [-strict] 'x^2 + y^2'
//	echo '\frac{a}{b}' | gomathgo -display
//
// The formula is taken from the arguments or, without arguments, from standard input. The MathML
// goes to standard output. A formula outside the supported subset is reported on standard error
// with its code, line and column, and the exit status is 1.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/polestorm/gomathgo/formula"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("gomathgo", flag.ContinueOnError)
	flags.SetOutput(stderr)
	display := flags.Bool("display", false, "render a displayed formula (display=\"block\")")
	strict := flags.Bool("strict", false, "accept only LaTeX and amsmath commands, not the Wikipedia shortcuts (\\R, \\N, ...)")
	flags.Usage = func() {
		fmt.Fprintln(stderr, "usage: gomathgo [-display] [-strict] [formula]")
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		return 2
	}
	src := strings.Join(flags.Args(), " ")
	if flags.NArg() == 0 {
		// jeden bajt ponad limit wystarczy, żeby biblioteka zgłosiła input-too-long
		b, err := io.ReadAll(io.LimitReader(stdin, formula.MaxInputLength+1))
		if err != nil {
			fmt.Fprintln(stderr, "gomathgo:", err)
			return 1
		}
		src = string(b)
	}
	out, err := formula.MathML(src, formula.Options{Display: *display, Strict: *strict})
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	stdout.Write(append(out, '\n'))
	return 0
}
