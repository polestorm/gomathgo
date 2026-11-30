// Command base is the program without a formula library: it copies standard input to standard
// output. The size of the other two probes minus the size of this one is what a library adds to
// a Go program (tools/compare, "added to a Go program").
package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	src, err := io.ReadAll(os.Stdin)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Stdout.Write(src)
}
