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
