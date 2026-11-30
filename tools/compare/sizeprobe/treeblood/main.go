// Command treeblood is the size probe with treeblood: standard input to MathML.
package main

import (
	"fmt"
	"io"
	"os"

	"github.com/wyatt915/treeblood"
)

func main() {
	src, err := io.ReadAll(os.Stdin)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	out, err := treeblood.InlineStyle(string(src), nil)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Stdout.WriteString(out)
}
