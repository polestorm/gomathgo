package formula

import (
	"strconv"
	"strings"
	"unicode/utf8"
)

// ErrorCode identifies the kind of an [Error]. The set of codes is fixed; a code never changes its
// meaning between releases.
type ErrorCode string

// Error codes returned by [MathML].
const (
	// ErrInputTooLong: the formula is longer than [MaxInputLength] bytes.
	ErrInputTooLong ErrorCode = "input-too-long"
	// ErrNestingTooDeep: groups, arguments and environments are nested deeper than [MaxNestingDepth].
	ErrNestingTooDeep ErrorCode = "nesting-too-deep"
	// ErrInvalidCharacter: the input is not valid UTF-8 or contains a control character.
	ErrInvalidCharacter ErrorCode = "invalid-character"
	// ErrUnsupportedCharacter: a character that has no meaning in the supported subset.
	ErrUnsupportedCharacter ErrorCode = "unsupported-character"
	// ErrUnknownCommand: a command outside the closed list of supported commands.
	ErrUnknownCommand ErrorCode = "unknown-command"
	// ErrUnknownEnvironment: \begin with an environment outside the closed list.
	ErrUnknownEnvironment ErrorCode = "unknown-environment"
	// ErrUnbalancedBraces: a "{" without its "}" or the other way round.
	ErrUnbalancedBraces ErrorCode = "unbalanced-braces"
	// ErrUnbalancedDelimiters: \left, \middle and \right do not pair up.
	ErrUnbalancedDelimiters ErrorCode = "unbalanced-delimiters"
	// ErrUnbalancedEnvironment: \begin and \end do not pair up or name different environments.
	ErrUnbalancedEnvironment ErrorCode = "unbalanced-environment"
	// ErrInvalidDelimiter: \left, \middle, \right or a \big command is not followed by a delimiter.
	ErrInvalidDelimiter ErrorCode = "invalid-delimiter"
	// ErrMissingArgument: a command, "^" or "_" is not followed by its argument.
	ErrMissingArgument ErrorCode = "missing-argument"
	// ErrInvalidArgument: an argument that must have a fixed form (environment name, column
	// specification, operator name, text) does not have it.
	ErrInvalidArgument ErrorCode = "invalid-argument"
	// ErrDoubleSuperscript: two superscripts on one base.
	ErrDoubleSuperscript ErrorCode = "double-superscript"
	// ErrDoubleSubscript: two subscripts on one base.
	ErrDoubleSubscript ErrorCode = "double-subscript"
	// ErrMisplacedLimits: \limits or \nolimits does not directly follow an operator.
	ErrMisplacedLimits ErrorCode = "misplaced-limits"
	// ErrMisplacedAlignment: "&" or "\\" outside an environment, or more columns than the
	// environment allows.
	ErrMisplacedAlignment ErrorCode = "misplaced-alignment"
)

// Error is the error type returned by [MathML]. Line and Column are counted from 1; Column counts
// Unicode code points, not bytes.
type Error struct {
	Code    ErrorCode
	Line    int
	Column  int
	Command string // the command, environment or character concerned, if any
	Detail  string // a short English explanation
}

func (e *Error) Error() string {
	var b strings.Builder
	b.WriteString("formula: ")
	b.WriteString(strconv.Itoa(e.Line))
	b.WriteByte(':')
	b.WriteString(strconv.Itoa(e.Column))
	b.WriteString(": ")
	b.WriteString(string(e.Code))
	if e.Command != "" {
		b.WriteString(": ")
		b.WriteString(e.Command)
	}
	if e.Detail != "" {
		b.WriteString(": ")
		b.WriteString(e.Detail)
	}
	return b.String()
}

// failure niesie błąd przez stos parsera; pozycję (bajt) zamieniamy na wiersz i kolumnę dopiero
// na wyjściu, raz, więc nie psuje to czasu liniowego.
type failure struct {
	code   ErrorCode
	pos    int
	cmd    string
	detail string
}

func (f *failure) toError(src string) *Error {
	pos := f.pos
	if pos > len(src) {
		pos = len(src)
	}
	line, start := 1, 0
	for i := 0; i < pos; i++ {
		if src[i] == '\n' {
			line++
			start = i + 1
		}
	}
	return &Error{
		Code:    f.code,
		Line:    line,
		Column:  utf8.RuneCountInString(src[start:pos]) + 1,
		Command: f.cmd,
		Detail:  f.detail,
	}
}

func fail(code ErrorCode, pos int, cmd, detail string) {
	panic(&failure{code: code, pos: pos, cmd: cmd, detail: detail})
}
