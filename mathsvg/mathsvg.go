// Package mathsvg typesets mathematical formulas as SVG. It lays out MathML Core with its own
// engine, by the algorithms of the MathML Core specification and the constants of the OpenType
// MATH table of a mathematical font, and needs no browser and no other program.
//
//	font, err := mathsvg.ParseFont(stixtwo.Data())
//	img, err := mathsvg.FromMathML(mathml, font)   // any MathML Core, from any source
//	img, err = mathsvg.FromLaTeX(`\frac{a}{b}`, font, formula.Options{Display: true})
//
// The result is a self-contained <svg> element: glyphs are paths, rules are rectangles, and there
// is no text, no font reference, no script and no link in it. Its size is in em and its fill
// is currentColor, so it follows the font size and the colour of the surrounding text, and it carries the offset that puts the baseline of the
// formula on the baseline of the text.
//
// What the engine cannot lay out is an error with a code and a position, never an approximation.
//
// This package is under development: the API may change.
package mathsvg

import (
	"errors"

	"github.com/polestorm/gomathgo/formula"
	"github.com/polestorm/gomathgo/internal/hook"
	"github.com/polestorm/gomathgo/internal/layout"
	"github.com/polestorm/gomathgo/internal/mathml"
	"github.com/polestorm/gomathgo/internal/opentype"
)

// Font is a parsed mathematical font. It is not changed after parsing, so it can be used for any
// number of formulas and by several goroutines at once.
type Font struct {
	font *opentype.Font
}

// ParseFont reads an OpenType font with CFF outlines and a MATH table, for example the font of
// package fonts/stixtwo. The data must not be modified while the Font is in use.
func ParseFont(data []byte) (*Font, error) {
	f, err := opentype.Parse(data)
	if err != nil {
		return nil, &Error{Code: ErrInvalidFont, Detail: err.Error()}
	}
	if f.Math == nil {
		return nil, &Error{Code: ErrInvalidFont, Detail: "the font has no MATH table"}
	}
	if _, err := f.Outline(0); errors.Is(err, opentype.ErrNoOutlines) {
		return nil, &Error{Code: ErrInvalidFont, Detail: "the font has no CFF outlines"}
	}
	return &Font{font: f}, nil
}

// Image is a typeset formula.
type Image struct {
	// SVG is one <svg> element.
	SVG []byte
	// Width, Height and Depth are the size of the formula in em: the width, the part above the
	// baseline and the part below it. The SVG element is Height+Depth tall.
	Width, Height, Depth float64
	// Display reports a displayed formula (display="block"); placing it on a line of its own is
	// left to the caller.
	Display bool
}

// ErrorCode identifies the kind of an Error. The set of codes is fixed.
type ErrorCode string

// Error codes of this package. An error in the LaTeX source is a *formula.Error instead.
const (
	// ErrInvalidFont: the font is damaged, has no MATH table or has no CFF outlines.
	ErrInvalidFont ErrorCode = "invalid-font"
	// ErrInputTooLong: the MathML is longer than the limit.
	ErrInputTooLong ErrorCode = "input-too-long"
	// ErrNestingTooDeep: elements are nested deeper than the limit.
	ErrNestingTooDeep ErrorCode = "nesting-too-deep"
	// ErrInvalidCharacter: the input is not valid UTF-8 or contains a control character.
	ErrInvalidCharacter ErrorCode = "invalid-character"
	// ErrMalformedMarkup: the input is not well-formed markup.
	ErrMalformedMarkup ErrorCode = "malformed-markup"
	// ErrUnbalancedElement: an element is not closed, or closed by another name.
	ErrUnbalancedElement ErrorCode = "unbalanced-element"
	// ErrUnknownEntity: a named character reference outside the supported list.
	ErrUnknownEntity ErrorCode = "unknown-entity"
	// ErrMisplacedText: text outside a token element.
	ErrMisplacedText ErrorCode = "misplaced-text"
	// ErrNotMath: the input is not exactly one <math> element.
	ErrNotMath ErrorCode = "not-a-math-element"
	// ErrDuplicateAttribute: an attribute appears twice on one element.
	ErrDuplicateAttribute ErrorCode = "duplicate-attribute"
	// ErrUnsupportedElement: an element outside MathML Core, or a construct beyond a limit.
	ErrUnsupportedElement ErrorCode = "unsupported-element"
	// ErrUnsupportedAttribute: an attribute or a value the engine does not understand.
	ErrUnsupportedAttribute ErrorCode = "unsupported-attribute"
	// ErrInvalidStructure: an element with the wrong number or kind of children.
	ErrInvalidStructure ErrorCode = "invalid-structure"
	// ErrMissingGlyph: the font has no glyph for a character of the formula.
	ErrMissingGlyph ErrorCode = "missing-glyph"
)

// Error is the error type of this package. Line and Column locate the element concerned in the
// MathML input, counted from 1; they are 0 for an error of the font.
type Error struct {
	Code   ErrorCode
	Line   int
	Column int
	Detail string // a short English explanation
}

func (e *Error) Error() string {
	if e.Line == 0 {
		return "mathsvg: " + string(e.Code) + ": " + e.Detail
	}
	return "mathsvg: " + itoa(e.Line) + ":" + itoa(e.Column) + ": " + string(e.Code) + ": " + e.Detail
}

func itoa(v int) string {
	if v == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for ; v > 0; v /= 10 {
		i--
		b[i] = byte('0' + v%10)
	}
	return string(b[i:])
}

// FromMathML typesets one <math> element of MathML Core. The input may come from any source: it
// is read by a strict reader of its own and nothing of it reaches the output except glyph shapes
// and a colour of the form #rrggbb.
//
// Beyond what gomathgo writes itself, it accepts what other converters commonly write: a
// semantics element (the annotations are not drawn and their content, HTML included, is only
// checked for well-formed tags), the attributes class, id, nonce, tabindex
// and data-* (ignored, as in a browser without the author's stylesheet), mathvariant with the
// values of MathML 3 (characters are replaced by their mathematical alphanumeric forms), CSS
// colour names, an accent attribute on the operator of an mover, and the table attributes of
// MathML 3 (rowspacing, columnspacing, columnalign, rowlines, columnlines, frame). Anything else it cannot lay
// out exactly (menclose, arbitrary CSS, lengths in px or pt) is an error.
func FromMathML(src []byte, font *Font) (*Image, error) {
	if font == nil {
		return nil, &Error{Code: ErrInvalidFont, Detail: "no font"}
	}
	root, err := mathml.Parse(string(src))
	if err != nil {
		var pe *mathml.Error
		if errors.As(err, &pe) {
			return nil, &Error{Code: ErrorCode(pe.Code), Line: pe.Line, Column: pe.Column, Detail: pe.Detail}
		}
		return nil, err
	}
	res, err := layout.Layout(root, font.font)
	if err != nil {
		var le *layout.Error
		if errors.As(err, &le) {
			return nil, &Error{Code: ErrorCode(le.Code), Line: le.Line, Column: le.Column, Detail: le.Detail}
		}
		return nil, err
	}
	svg, err := layout.SVG(res, font.font)
	if err != nil {
		return nil, &Error{Code: ErrInvalidFont, Detail: err.Error()}
	}
	return &Image{SVG: svg, Width: res.Width, Height: res.Height, Depth: res.Depth, Display: res.Display}, nil
}

// FromLaTeX typesets a formula written in the subset of LaTeX that package formula accepts. An
// error in the formula is a *formula.Error with a code, a line and a column in the LaTeX source.
func FromLaTeX(src string, font *Font, opt formula.Options) (*Image, error) {
	mml, err := hook.LayoutMathML(src, opt.Display, opt.Strict)
	if err != nil {
		return nil, err
	}
	return FromMathML(mml, font)
}
