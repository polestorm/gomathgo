// Command gomathgo is the size probe with gomathgo: standard input to MathML.
package main

import (
	"fmt"
	"io"
	"os"

	"github.com/polestorm/gomathgo/formula"
)

func main() {
	src, err := io.ReadAll(os.Stdin)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	out, err := formula.MathML(string(src), formula.Options{})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Stdout.Write(out)
}
