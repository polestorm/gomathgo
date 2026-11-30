package mathml

import "testing"

// REQ: MIN-001
// Tabele przepisane ze specyfikacji mają tyle wpisów, ile specyfikacja podaje: w każdej kategorii,
// razem 725, oraz 246 znaków o osi poziomej.
func TestDictionaryTranscription(t *testing.T) {
	total := 0
	for _, c := range categoryTable {
		n := 0
		for _, s := range parseRanges(c.ranges) {
			if s.last < s.first {
				t.Errorf("category %c: range %X-%X", c.name, s.first, s.last)
			}
			n += int(s.last-s.first) + 1
		}
		if n != c.entries {
			t.Errorf("category %c has %d entries, the specification says %d", c.name, n, c.entries)
		}
		total += n
	}
	if total != 725 {
		t.Errorf("%d entries in all, the specification says 725", total)
	}
	if len(inline) != 246 {
		t.Errorf("%d characters with an inline stretch axis, the specification says 246", len(inline))
	}
	if len(asciiPairs) != 18 {
		t.Errorf("%d two-character operators, the specification says 18", len(asciiPairs))
	}
}

// REQ: MIN-001
// Własności znanych operatorów według tabeli czytelnej dla ludzi (dodatek B.2).
func TestLookup(t *testing.T) {
	for _, c := range []struct {
		content  string
		form     Form
		explicit bool
		want     Operator
	}{
		{"+", Infix, false, Operator{LSpace: 4, RSpace: 4}},
		{"+", Prefix, false, Operator{}},
		{"−", Infix, false, Operator{LSpace: 4, RSpace: 4}},
		{"=", Infix, false, Operator{LSpace: 5, RSpace: 5}},
		{"→", Infix, false, Operator{LSpace: 5, RSpace: 5, Stretchy: true}},
		{"×", Infix, false, Operator{LSpace: 3, RSpace: 3}},
		{"(", Prefix, false, Operator{Stretchy: true, Symmetric: true}},
		{")", Postfix, false, Operator{Stretchy: true, Symmetric: true}},
		{"∑", Prefix, false, Operator{LSpace: 3, RSpace: 3, Symmetric: true, LargeOp: true, MovableLimits: true}},
		{"∫", Prefix, false, Operator{LSpace: 3, RSpace: 3, Symmetric: true, LargeOp: true}},
		{",", Infix, false, Operator{RSpace: 3}},
		{":", Infix, false, Operator{RSpace: 3}},
		{"!", Postfix, false, Operator{}},
		{"|", Infix, false, Operator{LSpace: 5, RSpace: 5}}, // ForceDefault
		{"|", Prefix, false, Operator{Stretchy: true, Symmetric: true}},
		{"√", Prefix, false, Operator{LSpace: 3}},
		{"ˆ", Postfix, false, Operator{Stretchy: true}},
		{"̂", Postfix, false, Operator{Stretchy: true}},
		{"⁡", Infix, false, Operator{}},
		{"<=", Infix, false, Operator{LSpace: 5, RSpace: 5}},
		{"≠", Infix, false, Operator{LSpace: 5, RSpace: 5}},
		// strzałka jest w słowniku tylko jako wrostek; jako dopisek (przyrostek z położenia)
		// dostaje własności wrostka, chyba że postać podano wprost
		{"→", Postfix, false, Operator{LSpace: 5, RSpace: 5, Stretchy: true}},
		{"→", Postfix, true, Operator{LSpace: 5, RSpace: 5}},
		// spoza słownika
		{"x", Infix, false, Operator{LSpace: 5, RSpace: 5}},
		{"abc", Infix, false, Operator{LSpace: 5, RSpace: 5}},
		{"", Infix, false, Operator{LSpace: 5, RSpace: 5}},
		{"⃗", Postfix, false, Operator{LSpace: 5, RSpace: 5}},
	} {
		if got := Lookup(c.content, c.form, c.explicit); got != c.want {
			t.Errorf("Lookup(%q, %d, %v) = %+v, want %+v", c.content, c.form, c.explicit, got, c.want)
		}
	}
	for content, want := range map[string]bool{"→": true, "⏞": true, "_": true, "=": true, "⃗": true, "(": false, "∑": false, "ab": false} {
		if got := InlineAxis(content); got != want {
			t.Errorf("InlineAxis(%q) = %v, want %v", content, got, want)
		}
	}
}
