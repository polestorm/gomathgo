// Package formula turns a mathematical formula written in a subset of LaTeX into MathML Core.
//
//	out, err := formula.MathML(`x = \frac{-b \pm \sqrt{b^2 - 4ac}}{2a}`, formula.Options{Display: true})
//
// The subset is closed: there are no macros (\def, \newcommand), and the list of commands and
// environments is fixed. A formula that uses anything outside the list is rejected with an [*Error]
// that carries a code, a line and a column; no part of a formula is ever dropped silently.
//
// Besides LaTeX and amsmath, the shortcuts of Wikipedia's formula syntax (\R, \N, \and, \isin, …)
// are accepted by default; [Options.Strict] turns them off.
//
// The output is safe to place in an HTML page as it is: it contains only elements and attributes
// from a fixed list, no attribute value comes from the input, and all text from the input is
// escaped. The same input always gives the same bytes. Parsing is a single pass with bounded
// nesting ([MaxNestingDepth]) and bounded input ([MaxInputLength]), so the cost is linear in the
// length of the formula, also for hostile input.
//
// SVG output is planned as a later stage.
package formula
