package formula

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

// REQ: DET-001
func TestDeterministic(t *testing.T) {
	for _, c := range loadCorpus(t) {
		first, err := MathML(c.src, Options{Display: c.display})
		if err != nil {
			t.Fatalf("%s: %v", c.path, err)
		}
		for i := 0; i < 20; i++ {
			again, _ := MathML(c.src, Options{Display: c.display})
			if !bytes.Equal(first, again) {
				t.Fatalf("%s: run %d differs", c.path, i)
			}
		}
	}
}

// Wzorce złośliwe: jednostka powtarzana n razy, z opcjonalnym początkiem i końcem.
var pathological = []struct{ name, head, unit, tail string }{
	{"open braces", "", "{", ""},
	{"close braces", "", "}", ""},
	{"empty groups", "", "{}", ""},
	{"superscripts", "", "x^", ""},
	{"scripted", "", "x^a_b ", ""},
	{"primes", "x", "'", ""},
	{"left", "", `\left(`, ""},
	{"left right", "", `\left(x\right)`, ""},
	{"middle", `\left(`, `x\middle|`, `\right)`},
	{"alignment", `\begin{matrix}`, "&", `\end{matrix}`},
	{"rows", `\begin{matrix}`, `\\`, `\end{matrix}`},
	{"begin", "", `\begin{matrix}`, ""},
	{"frac chain", "", `\frac`, ""},
	{"sqrt optional", "", `\sqrt[`, ""},
	{"style switches", "", `\displaystyle `, ""},
	{"digits", "", "7", ""},
	{"decimal points", "", "1.", ""},
	{"roman letters", `\mathrm{`, "a", "}"},
	{"binary operators", "", "+", ""},
	{"spaces between operators", "a+", `\,`, "+b"},
	{"negative spaces", "", `\!`, ""},
	{"functions", "", `\sin `, ""},
	{"text", `\text{`, "a {b} ", "}"},
	{"text backslashes", `\text{`, `\\`, "}"},
	{"comments", "", "%\n", "x"},
	{"backslashes", "", `\`, ""},
	{"big delimiters", "", `\Biggl(`, ""},
	{"accents", "", `\hat`, ""},
	{"unknown commands", "", `\zzz`, ""},
	{"non-ASCII", "", "∑α≤", ""},
	{"invalid UTF-8", "x", "\xff", ""},
	{"operator names", "", `\operatorname{a}`, ""},
	{"limits", "", `\sum\limits_a^b`, ""},
	{"infix fractions", "", `a \over `, ""},
	{"infix fractions in groups", "", `{a \over b}`, ""},
	{"font switches", "", `\rm a\bf b`, ""},
	{"negations", "", `\not=`, ""},
	{"colour switches", "", `\color{red}`, ""},
	{"coloured groups", "", `{\color{red}x}`, ""},
	{"text colours", "", `\textcolor{blue}`, ""},
	{"ruled cells", `\begin{array}{|r|r|r|r|}`, `\\\hline&&&`, `\end{array}`},
	{"ruled rows", `\begin{array}{|l|}`, `\\\hline`, `\end{array}`},
	{"rules", `\begin{array}{`, "|c", `}\end{array}`},
	{"class commands", "", `\mathrel{R}`, ""},
	{"operator formulas", "", `\operatorname{a+b}`, ""},
	{"extensible arrows", "", `\xrightarrow[a]{b}`, ""},
	{"row gaps", `\begin{matrix}`, `\\[2pt]`, `\end{matrix}`},
	{"Wikipedia shortcuts", "", `\R\and`, ""},
	{"cancels", "", `\cancel`, ""},
	{"cancelled groups", "", `\cancel{x}`, ""},
	{"single-character texts", "", `\textbf x`, ""},
}

func measure(src string) (time.Duration, int) {
	best := time.Duration(1 << 62)
	size := 0
	for i := 0; i < 3; i++ {
		start := time.Now()
		root, err := parse(src, len(src), false)
		if err == nil {
			size = len(render(root, false, false))
		}
		if d := time.Since(start); d < best {
			best = d
		}
	}
	return best, size
}

// REQ: DET-002 DET-003
// Czas rośnie liniowo: czterokrotnie dłuższe wejście nie może kosztować ponad 12 razy więcej
// (wzrost kwadratowy dałby 16). Mierzymy poza limitem długości, żeby czasy były mierzalne.
// Wynik jest najwyżej stałą liczbę razy dłuższy od wejścia.
func TestPathological(t *testing.T) {
	const small, large = 200_000, 800_000
	for _, p := range pathological {
		build := func(n int) string {
			return p.head + strings.Repeat(p.unit, n/len(p.unit)) + p.tail
		}
		a, b := build(small), build(large)
		ta, sa := measure(a)
		tb, sb := measure(b)
		if ta > 2*time.Millisecond && tb > 12*ta {
			t.Errorf("%s: %v for %d bytes, %v for %d bytes", p.name, ta, len(a), tb, len(b))
		}
		if tb > 2*time.Second {
			t.Errorf("%s: %v for %d bytes", p.name, tb, len(b))
		}
		for _, s := range [][2]int{{sa, len(a)}, {sb, len(b)}} {
			if s[0] > maxExpansion*s[1]+1024 {
				t.Errorf("%s: output of %d bytes for input of %d bytes", p.name, s[0], s[1])
			}
		}
		// to samo w granicach limitów: bez paniki, wynik albo błąd
		short := build(MaxInputLength / 2)
		out, err := MathML(short, Options{})
		if (out == nil) == (err == nil) {
			t.Errorf("%s: output and error disagree", p.name)
		}
	}
}

// maxExpansion: ile bajtów wyniku może przypaść na bajt wejścia. Najdroższy jest znak „&”
// w środowisku array z kreskami: jeden bajt daje pustą komórkę z wyrównaniem i dwiema kreskami
// (122 bajty). Przed dodaniem kresek granicą było 100 (komórka aligned: 88 bajtów).
const maxExpansion = 150

// REQ: DET-004 SAFE-006
func FuzzMathML(f *testing.F) {
	for _, c := range loadCorpus(f) {
		f.Add(c.src, c.display)
	}
	for _, p := range pathological {
		f.Add(p.head+strings.Repeat(p.unit, 40)+p.tail, false)
	}
	f.Fuzz(func(t *testing.T, src string, display bool) {
		out, err := MathML(src, Options{Display: display})
		if err != nil {
			e, ok := err.(*Error)
			if !ok || out != nil {
				t.Fatalf("error %v (%T) with output %q", err, err, out)
			}
			known := false
			for _, code := range allCodes {
				known = known || code == e.Code
			}
			if !known || e.Line < 1 || e.Column < 1 || e.Line > strings.Count(src, "\n")+1 {
				t.Fatalf("bad error %+v", e)
			}
			return
		}
		if err := checkOutput(out); err != nil {
			t.Fatalf("%v\ninput: %q\noutput: %s", err, src, out)
		}
		if len(out) > maxExpansion*len(src)+1024 {
			t.Fatalf("output of %d bytes for input of %d bytes", len(out), len(src))
		}
		again, _ := MathML(src, Options{Display: display})
		if !bytes.Equal(out, again) {
			t.Fatalf("not deterministic: %q", src)
		}
	})
}
