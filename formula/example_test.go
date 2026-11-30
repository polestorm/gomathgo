package formula_test

import (
	"errors"
	"fmt"

	"github.com/polestorm/gomathgo/formula"
)

func ExampleMathML() {
	out, err := formula.MathML(`x^2 + \frac{1}{2}`, formula.Options{})
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Printf("%s\n", out)
	// Output:
	// <math xmlns="http://www.w3.org/1998/Math/MathML" display="inline"><msup><mi>x</mi><mn>2</mn></msup><mo>+</mo><mfrac><mn>1</mn><mn>2</mn></mfrac></math>
}

// A displayed formula is laid out on its own line, with limits above and below the operator.
func ExampleMathML_display() {
	out, _ := formula.MathML(`\sum_{k=1}^n k`, formula.Options{Display: true})
	fmt.Printf("%s\n", out)
	// Output:
	// <math xmlns="http://www.w3.org/1998/Math/MathML" display="block"><munderover><mo>∑</mo><mrow><mi>k</mi><mo>=</mo><mn>1</mn></mrow><mi>n</mi></munderover><mi>k</mi></math>
}

// An unsupported command is an error with a code and a position; no partial output is returned.
// The caller decides what to show instead, for example the source of the formula.
func ExampleMathML_error() {
	_, err := formula.MathML(`\frac{a}{b} + \foo`, formula.Options{})
	var e *formula.Error
	if errors.As(err, &e) {
		fmt.Println(e.Code, e.Line, e.Column, e.Command)
	}
	// Output:
	// unknown-command 1 15 \foo
}

// Strict mode rejects the shortcuts of Wikipedia's formula syntax, which are not LaTeX.
func ExampleMathML_strict() {
	_, err := formula.MathML(`x \in \R`, formula.Options{})
	fmt.Println(err)
	_, err = formula.MathML(`x \in \R`, formula.Options{Strict: true})
	fmt.Println(err)
	// Output:
	// <nil>
	// formula: 1:7: unknown-command: \R: a Wikipedia shortcut, not LaTeX; rejected in strict mode
}
