package formula

import "github.com/polestorm/gomathgo/internal/hook"

// Limits that keep the cost of one formula bounded. A formula over a limit is rejected with
// [ErrInputTooLong] or [ErrNestingTooDeep].
const (
	// MaxInputLength is the largest accepted formula, in bytes.
	MaxInputLength = 1 << 16
	// MaxNestingDepth is the deepest accepted nesting of groups, arguments, \left…\right pairs,
	// environments and style switches.
	MaxNestingDepth = 100
)

// Options controls how a formula is rendered.
type Options struct {
	// Display selects a displayed formula (display="block") instead of an inline one.
	Display bool
	// Strict accepts only LaTeX and amsmath commands. By default the shortcuts of Wikipedia's
	// formula syntax are accepted as well: \R, \N, \Z, \C and \Q for the number sets, \and, \or,
	// \isin, \rarr, \bold and the others listed in docs/commands.md. They are not LaTeX,
	// and with Strict set they are rejected with [ErrUnknownCommand] like any other unknown command.
	Strict bool
}

// MathML turns a formula written in the supported subset of LaTeX math into a MathML Core <math>
// element.
//
// The output contains only elements and attributes from a fixed list, and every piece of text taken
// from src is escaped, so it can be placed in an HTML page as it is. The same input always gives
// the same output, byte for byte.
//
// A formula that uses anything outside the supported subset is rejected as a whole: the error is
// an [*Error] with a code, a line and a column, and no partial output is returned.
func MathML(src string, opt Options) ([]byte, error) {
	root, err := parse(src, MaxInputLength, opt.Strict)
	if err != nil {
		return nil, err
	}
	return render(root, opt.Display, false), nil
}

func init() {
	hook.LayoutMathML = func(src string, display, strict bool) ([]byte, error) {
		root, err := parse(src, MaxInputLength, strict)
		if err != nil {
			return nil, err
		}
		return render(root, display, true), nil
	}
}
