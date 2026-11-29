package formula

import (
	"errors"
	"strings"
	"testing"
)

// REQ: API-006 CMD-042
// Tryb ścisły odrzuca każdy skrót Wikipedii z kodem unknown-command, a zwykły LaTeX daje w nim
// ten sam wynik co bez niego.
func TestStrict(t *testing.T) {
	names := []string{}
	for name := range wikiSymbols {
		names = append(names, name)
	}
	for name := range wikiFunctions {
		names = append(names, name)
	}
	for name := range wikiVariants {
		names = append(names, name)
	}
	for _, name := range names {
		src := `\` + name + `{x}`
		if _, err := MathML(src, Options{}); err != nil {
			t.Errorf("%s: %v", src, err)
		}
		out, err := MathML(src, Options{Strict: true})
		var e *Error
		if out != nil || !errors.As(err, &e) || e.Code != ErrUnknownCommand || e.Command != `\`+name {
			t.Errorf("%s in strict mode: got %q, %v; want unknown-command", src, out, err)
		} else if !strings.Contains(e.Detail, "Wikipedia") {
			t.Errorf("%s in strict mode: detail %q does not name the reason", src, e.Detail)
		}
	}
	for name := range wikiDelimiters {
		src := `\left\` + name + ` x \right.`
		if _, err := MathML(src, Options{}); err != nil {
			t.Errorf("%s: %v", src, err)
		}
		var e *Error
		if _, err := MathML(src, Options{Strict: true}); !errors.As(err, &e) || e.Code != ErrInvalidDelimiter {
			t.Errorf("%s in strict mode: got %v, want invalid-delimiter", src, err)
		}
	}
	// pliki korpusu bez skrótów dają w trybie ścisłym ten sam wynik
	for _, c := range loadCorpus(t) {
		if strings.Contains(c.path, "wikipedia-") {
			continue
		}
		want, err := MathML(c.src, Options{Display: c.display})
		if err != nil {
			continue
		}
		got, err := MathML(c.src, Options{Display: c.display, Strict: true})
		if err != nil || string(got) != string(want) {
			t.Errorf("%s: strict mode changes the result (%v)", c.path, err)
		}
	}
}
