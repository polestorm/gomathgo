package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	cases := []struct {
		args   []string
		stdin  string
		status int
		stdout string
		stderr string
	}{
		{[]string{"x^2"}, "", 0, `display="inline"><msup><mi>x</mi><mn>2</mn></msup></math>`, ""},
		{[]string{"-display"}, "a+b\n", 0, `display="block"><mi>a</mi><mo>+</mo><mi>b</mi></math>`, ""},
		{[]string{`\foo`}, "", 1, "", `formula: 1:1: unknown-command: \foo`},
		{nil, "a\n\\right)", 1, "", "formula: 2:1: unbalanced-delimiters"},
		{[]string{"-nope"}, "", 2, "", "usage: gomathgo"},
		{[]string{"-to", "svg", "x^2"}, "", 0, `<svg xmlns="http://www.w3.org/2000/svg" width="0.9758em"`, ""},
		{[]string{"-from", "mathml", "-to", "svg"}, "<math><mfrac><mi>a</mi><mn>2</mn></mfrac></math>", 0, "<rect ", ""},
		{[]string{"-from", "mathml", "-to", "svg"}, "<math><mfoo/></math>", 1, "", "mathsvg: 1:7: unsupported-element"},
		{[]string{"-to", "svg", `\foo`}, "", 1, "", `formula: 1:1: unknown-command: \foo`},
		{[]string{"-from", "mathml", "x"}, "", 2, "", "they must differ"},
		{[]string{"-to", "png", "x"}, "", 2, "", "-to is mathml or svg"},
		{[]string{"-to", "svg", "-font", "/nonexistent.otf", "x"}, "", 1, "", "gomathgo:"},
	}
	for _, c := range cases {
		var stdout, stderr bytes.Buffer
		status := run(c.args, strings.NewReader(c.stdin), &stdout, &stderr)
		if status != c.status || !strings.Contains(stdout.String(), c.stdout) ||
			!strings.Contains(stderr.String(), c.stderr) || (c.stdout == "") != (stdout.Len() == 0) {
			t.Errorf("%q: status %d, stdout %q, stderr %q", c.args, status, stdout.String(), stderr.String())
		}
	}
}
