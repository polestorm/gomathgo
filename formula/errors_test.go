package formula

import (
	"errors"
	"strings"
	"testing"
)

var allCodes = []ErrorCode{
	ErrInputTooLong, ErrNestingTooDeep, ErrInvalidCharacter, ErrUnsupportedCharacter,
	ErrUnknownCommand, ErrUnknownEnvironment, ErrUnbalancedBraces, ErrUnbalancedDelimiters,
	ErrUnbalancedEnvironment, ErrInvalidDelimiter, ErrMissingArgument, ErrInvalidArgument,
	ErrDoubleSuperscript, ErrDoubleSubscript, ErrMisplacedLimits, ErrMisplacedAlignment,
}

// REQ: API-003 API-004 API-005 SYN-010 SYN-012
// Każdy kod błędu ma przypadek z wierszem i kolumną (M5); konstrukcje spoza zakresu dają błąd,
// a nie wynik bez części wzoru.
func TestErrors(t *testing.T) {
	cases := []struct {
		src     string
		code    ErrorCode
		line    int
		column  int
		command string
	}{
		{strings.Repeat("x", MaxInputLength+1), ErrInputTooLong, 1, 1, ""},
		{strings.Repeat("{", MaxNestingDepth+1), ErrNestingTooDeep, 1, MaxNestingDepth + 1, ""},
		{"a\x00b", ErrInvalidCharacter, 1, 2, ""},
		{"a\n\xffb", ErrInvalidCharacter, 2, 1, ""},
		{"ab\u0085", ErrInvalidCharacter, 1, 3, ""},
		{`\text{a` + "\x1b}", ErrInvalidCharacter, 1, 8, ""},
		{"x # y", ErrUnsupportedCharacter, 1, 3, "#"},
		{"a $ b", ErrUnsupportedCharacter, 1, 3, "$"},
		{`a "b"`, ErrUnsupportedCharacter, 1, 3, `"`},
		{"π + ☃", ErrUnsupportedCharacter, 1, 5, "☃"},
		{`a + \foo`, ErrUnknownCommand, 1, 5, `\foo`},
		{"a\n  + \\newcommand{\\x}{y}", ErrUnknownCommand, 2, 5, `\newcommand`},
		{`\def\x{y}`, ErrUnknownCommand, 1, 1, `\def`},
		{`\let\a\b`, ErrUnknownCommand, 1, 1, `\let`},
		{`\csname x\endcsname`, ErrUnknownCommand, 1, 1, `\csname`},
		{`\tag{1}`, ErrUnknownCommand, 1, 1, `\tag`},
		{`\definecolor{a}{rgb}{1,0,0} x`, ErrUnknownCommand, 1, 1, `\definecolor`},
		{`\href{u}{x}`, ErrUnknownCommand, 1, 1, `\href`},
		{`x \`, ErrUnknownCommand, 1, 3, `\`},
		{`\text{a \emph{b}}`, ErrUnknownCommand, 1, 9, `\emph`},
		{`\begin{tikzcd} a \end{tikzcd}`, ErrUnknownEnvironment, 1, 8, "tikzcd"},
		{`\begin{equation} a \end{equation}`, ErrUnknownEnvironment, 1, 8, "equation"},
		{`a + {b`, ErrUnbalancedBraces, 1, 5, "{"},
		{`a } b`, ErrUnbalancedBraces, 1, 3, "}"},
		{`\text{abc`, ErrUnbalancedBraces, 1, 6, "{"},
		{`\left( a`, ErrUnbalancedDelimiters, 1, 1, `\left`},
		{`a \right)`, ErrUnbalancedDelimiters, 1, 3, `\right`},
		{`a \middle| b`, ErrUnbalancedDelimiters, 1, 3, `\middle`},
		{`\left( {a \right) }`, ErrUnbalancedDelimiters, 1, 11, `\right`},
		{`\begin{matrix} a`, ErrUnbalancedEnvironment, 1, 1, "matrix"},
		{`a \end{matrix}`, ErrUnbalancedEnvironment, 1, 3, `\end`},
		{`\begin{matrix} a \end{pmatrix}`, ErrUnbalancedEnvironment, 1, 23, "pmatrix"},
		{`\left x \right)`, ErrInvalidDelimiter, 1, 7, `\left`},
		{`\left( x \right`, ErrInvalidDelimiter, 1, 16, `\right`},
		{`\big x`, ErrInvalidDelimiter, 1, 6, `\big`},
		{`x^`, ErrMissingArgument, 1, 3, "^"},
		{`\frac{a}`, ErrMissingArgument, 1, 9, `\frac`},
		{`{x_}`, ErrMissingArgument, 1, 4, "_"},
		{`\sqrt[3`, ErrMissingArgument, 1, 6, `\sqrt`},
		{`\text x`, ErrMissingArgument, 1, 7, `\text`},
		{`\begin x`, ErrMissingArgument, 1, 8, `\begin`},
		{`\begin{array}{l||r} a \end{array}`, ErrInvalidArgument, 1, 17, `\begin{array}`},
		{`\begin{array}{lp} a \end{array}`, ErrInvalidArgument, 1, 16, `\begin{array}`},
		{`\begin{array}{l} \hline\hline a \end{array}`, ErrInvalidArgument, 1, 24, `\hline`},
		{`\begin{matrix} \hline a \end{matrix}`, ErrMisplacedAlignment, 1, 16, `\hline`},
		{`a \hline b`, ErrMisplacedAlignment, 1, 3, `\hline`},
		{`\color{nosuchcolour} x`, ErrInvalidArgument, 1, 8, `\color`},
		{`\color[rgb]{1,0,0} x`, ErrInvalidArgument, 1, 7, `\color`},
		{`\textcolor{#ff0000}{x}`, ErrInvalidArgument, 1, 12, `\textcolor`},
		{`x^\color{red}`, ErrInvalidArgument, 1, 3, `\color`},
		{`\begin{array}{} a \end{array}`, ErrInvalidArgument, 1, 15, `\begin{array}`},
		{`\operatorname{}`, ErrInvalidArgument, 1, 14, `\operatorname`},
		{`a \over b \over c`, ErrInvalidArgument, 1, 11, `\over`},
		{`x^\over`, ErrInvalidArgument, 1, 3, `\over`},
		{`x^\rm`, ErrInvalidArgument, 1, 3, `\rm`},
		{`\not a`, ErrInvalidArgument, 1, 6, `\not`},
		{`\not`, ErrInvalidArgument, 1, 5, `\not`},
		{`\cfrac[l]{a}{b}`, ErrInvalidArgument, 1, 7, `\cfrac`},
		{`\begin{alignat} a \end{alignat}`, ErrMissingArgument, 1, 17, `\begin`},
		{`\begin{alignat}{x} a \end{alignat}`, ErrInvalidArgument, 1, 17, `\begin{alignat}`},
		{`\xrightarrow[a{b}`, ErrMissingArgument, 1, 13, `\xrightarrow`},
		{`\text{a $x$}`, ErrInvalidArgument, 1, 9, `\text`},
		{`\begin{matrix} a \\[2] b \end{matrix}`, ErrInvalidArgument, 1, 21, `\\`},
		{`\begin{matrix} a \\[2pt b \end{matrix}`, ErrInvalidArgument, 1, 20, `\\`},
		{`\begin{ma\trix}`, ErrInvalidArgument, 1, 10, `\begin`},
		{`x^a^b`, ErrDoubleSuperscript, 1, 4, "^"},
		{`x'^a^b`, ErrDoubleSuperscript, 1, 5, "^"},
		{`x^a'`, ErrDoubleSuperscript, 1, 4, "'"},
		{`x_a_b`, ErrDoubleSubscript, 1, 4, "_"},
		{`x\limits_a`, ErrMisplacedLimits, 1, 2, `\limits`},
		{`\limits`, ErrMisplacedLimits, 1, 1, `\limits`},
		{`\sum_a\nolimits`, ErrMisplacedLimits, 1, 7, `\nolimits`},
		{`a & b`, ErrMisplacedAlignment, 1, 3, "&"},
		{`a \\ b`, ErrMisplacedAlignment, 1, 3, `\\`},
		{`\begin{cases} a & b & c \end{cases}`, ErrMisplacedAlignment, 1, 21, "&"},
		{`\begin{array}{lr} a & b & c \end{array}`, ErrMisplacedAlignment, 1, 25, "&"},
		{`\begin{matrix} {a & b} \end{matrix}`, ErrMisplacedAlignment, 1, 19, "&"},
	}
	covered := map[ErrorCode]bool{}
	for _, c := range cases {
		name := c.src
		if len(name) > 40 {
			name = name[:40] + "…"
		}
		out, err := MathML(c.src, Options{})
		if out != nil {
			t.Errorf("%q: output returned together with an error", name)
		}
		var e *Error
		if !errors.As(err, &e) {
			t.Errorf("%q: got %v, want *Error %s", name, err, c.code)
			continue
		}
		covered[e.Code] = true
		if e.Code != c.code || e.Line != c.line || e.Column != c.column || e.Command != c.command {
			t.Errorf("%q: got %s at %d:%d (%q), want %s at %d:%d (%q)", name,
				e.Code, e.Line, e.Column, e.Command, c.code, c.line, c.column, c.command)
		}
		if !strings.HasPrefix(e.Error(), "formula: ") || !strings.Contains(e.Error(), string(e.Code)) {
			t.Errorf("%q: message %q", name, e.Error())
		}
	}
	for _, code := range allCodes {
		if !covered[code] {
			t.Errorf("error code %s has no case", code)
		}
	}
}

// REQ: SYN-011
func TestLimits(t *testing.T) {
	if _, err := MathML(strings.Repeat("x", MaxInputLength), Options{}); err != nil {
		t.Errorf("input of MaxInputLength bytes: %v", err)
	}
	deep := strings.Repeat("{", MaxNestingDepth) + "x" + strings.Repeat("}", MaxNestingDepth)
	if _, err := MathML(deep, Options{}); err != nil {
		t.Errorf("nesting of MaxNestingDepth: %v", err)
	}
	// każda konstrukcja, która zagnieżdża drzewo, liczy się do limitu, także bez klamer
	for _, unit := range []string{`\sqrt`, `\frac1`, `\mathbf`, `\hat`, `\displaystyle`, `x^{`,
		`\left(`, `\begin{matrix}`, `\sqrt[`, `\boxed`, `\overset1`} {
		_, err := MathML(strings.Repeat(unit, MaxNestingDepth+1)+" x", Options{})
		var e *Error
		if !errors.As(err, &e) || e.Code != ErrNestingTooDeep {
			t.Errorf("%s repeated: got %v, want %s", unit, err, ErrNestingTooDeep)
		}
	}
}
