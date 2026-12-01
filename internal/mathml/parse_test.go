package mathml

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// coreElements: elementy MathML Core (specyfikacja, rozdział 3) i te, które sami wydajemy.
var coreElements = map[string]bool{
	"math": true, "mi": true, "mn": true, "mo": true, "mtext": true, "ms": true, "mspace": true,
	"mrow": true, "mfrac": true, "msqrt": true, "mroot": true, "mstyle": true, "merror": true,
	"mpadded": true, "mphantom": true, "msub": true, "msup": true, "msubsup": true, "munder": true,
	"mover": true, "munderover": true, "mmultiscripts": true, "mprescripts": true, "mtable": true,
	"mtr": true, "mtd": true, "maction": true, "semantics": true, "annotation": true, "annotation-xml": true,
}

func count(n *Node, visit func(*Node)) {
	visit(n)
	for _, c := range n.Children {
		count(c, visit)
	}
}

// strip usuwa położenia, żeby porównać drzewa z różnych zapisów.
func strip(n *Node) {
	count(n, func(n *Node) { n.Line, n.Column = 0, 0 })
}

// REQ: MIN-002
// Czytnik czyta każdy wzorzec MathML naszego korpusu: liczba elementów zgadza się z liczbą
// znaczników, wszystkie elementy należą do MathML Core, a zapis drzewa czyta się z powrotem
// w to samo drzewo.
func TestParseOwnCorpus(t *testing.T) {
	files, _ := filepath.Glob("../../testdata/corpus/*.mathml")
	if len(files) < 80 {
		t.Fatalf("%d corpus files", len(files))
	}
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		src := string(data)
		root, err := Parse(src)
		if err != nil {
			t.Errorf("%s: %v", f, err)
			continue
		}
		nodes := 0
		count(root, func(n *Node) {
			nodes++
			if !coreElements[n.Name] {
				t.Errorf("%s: element <%s> is not in MathML Core", f, n.Name)
			}
			if tokenElements[n.Name] && len(n.Children) > 0 {
				t.Errorf("%s: token element <%s> has children", f, n.Name)
			}
		})
		if want := strings.Count(src, "<") - strings.Count(src, "</"); nodes != want {
			t.Errorf("%s: %d elements read, %d tags in the file", f, nodes, want)
		}
		again, err := Parse(root.String())
		if err != nil {
			t.Errorf("%s: written tree: %v", f, err)
			continue
		}
		strip(root)
		strip(again)
		if !reflect.DeepEqual(root, again) {
			t.Errorf("%s: the written tree reads back differently", f)
		}
	}
}

// REQ: MIN-002
func TestParseForms(t *testing.T) {
	root, err := Parse("\n <!-- c --> <math display='block' xmlns=\"http://www.w3.org/1998/Math/MathML\">\n" +
		" <mrow> <mi> x </mi><!-- inside --><mo>&lt;</mo><mn>1</mn><mo>&#x2212;</mo><mi>&#945;</mi><mo>&InvisibleTimes;</mo>" +
		"<mtext> a  b\n c&#xA0; </mtext><mspace width=\"1em\"/><mspace width = '2em' /></mrow>" +
		"<semantics><mi>y</mi><annotation encoding=\"application/x-tex\">x &lt; y</annotation></semantics></math >\n")
	if err != nil {
		t.Fatal(err)
	}
	if v, _ := root.Attr("display"); v != "block" {
		t.Errorf("display = %q", v)
	}
	if _, ok := root.Attr("missing"); ok {
		t.Error("an attribute that is not there")
	}
	row := root.Children[0]
	var texts []string
	for _, c := range row.Children {
		texts = append(texts, c.Name+":"+c.Text)
	}
	want := []string{"mi:x", "mo:<", "mn:1", "mo:−", "mi:α", "mo:⁢", "mtext:a b c\u00a0", "mspace:", "mspace:"}
	if !reflect.DeepEqual(texts, want) {
		t.Errorf("got %q, want %q", texts, want)
	}
	if w, _ := row.Children[8].Attr("width"); w != "2em" {
		t.Errorf("width = %q", w)
	}
	if row.Line != 3 || row.Column != 2 {
		t.Errorf("mrow at %d:%d, want 3:2", row.Line, row.Column)
	}
	if a := root.Children[1].Children[1]; a.Name != "annotation" || a.Text != "" {
		t.Errorf("annotation: %+v", a)
	}
}

// REQ: MIN-003
// Każdy kod błędu ma przypadek z położeniem; nic nie jest zgadywane.
func TestParseErrors(t *testing.T) {
	cases := []struct {
		src    string
		code   ErrorCode
		line   int
		column int
	}{
		{"", ErrNotMath, 1, 1},
		{"x", ErrNotMath, 1, 1},
		{"<mi>x</mi>", ErrNotMath, 1, 1},
		{"<math></math><math></math>", ErrNotMath, 1, 14},
		{"<math></math> x", ErrNotMath, 1, 15},
		{"<math>", ErrUnbalanced, 1, 1},
		{"<math><mi>x</math>", ErrUnbalanced, 1, 12},
		{"<math>\n<mrow></mi></math>", ErrUnbalanced, 2, 7},
		{"<math>x</math>", ErrMisplacedText, 1, 7},
		{"<math><mrow> a </mrow></math>", ErrMisplacedText, 1, 13},
		{"<math><mi>&foo;</mi></math>", ErrUnknownEntity, 1, 11},
		{"<math><mi>&#0;</mi></math>", ErrUnknownEntity, 1, 11},
		{"<math><mi>&#xD800;</mi></math>", ErrUnknownEntity, 1, 11},
		{"<math><mi>&#x110000;</mi></math>", ErrUnknownEntity, 1, 11},
		{"<math><mi>a & b</mi></math>", ErrSyntax, 1, 13},
		{"<math a></math>", ErrSyntax, 1, 8},
		{"<math a=b></math>", ErrSyntax, 1, 9},
		{"<math a=\"b></math>", ErrSyntax, 1, 10},
		{"<math a=\"1\"b=\"2\"></math>", ErrSyntax, 1, 12},
		{"<math a=\"<\"></math>", ErrSyntax, 1, 10},
		{"<math a=\"1\" a=\"2\"></math>", ErrDuplicateAttr, 1, 13},
		{"<math><1></math>", ErrSyntax, 1, 8},
		{"<math><mi><b>x</b></mi></math>", ErrSyntax, 1, 11},
		{"<math><![CDATA[x]]></math>", ErrSyntax, 1, 7},
		{"<?xml version=\"1.0\"?><math></math>", ErrSyntax, 1, 1},
		{"<!DOCTYPE math><math></math>", ErrSyntax, 1, 1},
		{"<math><?pi?></math>", ErrSyntax, 1, 7},
		{"<math><!-- open</math>", ErrSyntax, 1, 7},
		{"<math></math", ErrSyntax, 1, 13},
		{"<math>\x00</math>", ErrInvalidInput, 1, 7},
		{"<math>\n\xff</math>", ErrInvalidInput, 2, 1},
		{strings.Repeat("<mrow>", MaxNestingDepth+2), ErrNestingTooDeep, 1, 6*(MaxNestingDepth+1) + 1},
	}
	covered := map[ErrorCode]bool{}
	for _, c := range cases {
		name := c.src
		if len(name) > 40 {
			name = name[:40] + "…"
		}
		root, err := Parse(c.src)
		var e *Error
		if !errors.As(err, &e) {
			t.Errorf("%q: got %v, want %s", name, err, c.code)
			continue
		}
		covered[e.Code] = true
		if root != nil {
			t.Errorf("%q: a tree returned with an error", name)
		}
		if e.Code != c.code || e.Line != c.line || e.Column != c.column {
			t.Errorf("%q: got %s at %d:%d (%s), want %s at %d:%d", name, e.Code, e.Line, e.Column, e.Detail, c.code, c.line, c.column)
		}
		if !strings.HasPrefix(e.Error(), "mathml: ") {
			t.Errorf("%q: message %q", name, e.Error())
		}
	}
	if _, err := Parse(strings.Repeat(" ", MaxInputLength+1)); err == nil || err.(*Error).Code != ErrInputTooLong {
		t.Errorf("input over the limit: %v", err)
	}
	covered[ErrInputTooLong] = true
	for _, code := range []ErrorCode{ErrInputTooLong, ErrNestingTooDeep, ErrInvalidInput, ErrSyntax, ErrUnbalanced,
		ErrUnknownEntity, ErrMisplacedText, ErrNotMath, ErrDuplicateAttr} {
		if !covered[code] {
			t.Errorf("error code %s has no case", code)
		}
	}
}

// REQ: MIN-001
// Znak należy w danej postaci do najwyżej jednej kategorii, więc wynik nie zależy od kolejności.
func TestCategoriesDisjoint(t *testing.T) {
	for form, cats := range categories {
		seen := map[rune]byte{}
		for name, spans := range cats {
			for _, s := range spans {
				for r := s.first; r <= s.last; r++ {
					if other, ok := seen[r]; ok {
						t.Errorf("U+%04X is in categories %c and %c in form %d", r, other, name, form)
					}
					seen[r] = name
				}
			}
		}
	}
}

// REQ: MIN-003
func FuzzParse(f *testing.F) {
	f.Add(`<math display="block"><mrow><mi>x</mi><mo>&lt;</mo><mn>1</mn></mrow></math>`)
	f.Add(`<math><mfrac linethickness='0'><mi>a</mi><mspace width="1em"/></mfrac><!-- c --></math>`)
	f.Fuzz(func(t *testing.T, src string) {
		root, err := Parse(src)
		if err != nil {
			if _, ok := err.(*Error); !ok {
				t.Fatalf("error of type %T", err)
			}
			return
		}
		again, err := Parse(root.String())
		if err != nil {
			t.Fatalf("the written tree does not parse: %v\n%s", err, root.String())
		}
		strip(root)
		strip(again)
		if !reflect.DeepEqual(root, again) {
			t.Fatalf("the written tree reads back differently:\n%s", root.String())
		}
	})
}

// REQ: MIN-003
// Zawartość adnotacji nie jest częścią wzoru: tekst, obce elementy i nieznane nazwy znaków są w niej
// pomijane, ale znaczniki muszą być poprawnie zbudowane i domknięte.
func TestAnnotationContent(t *testing.T) {
	root, err := Parse(`<math><semantics><mi>x</mi><annotation-xml encoding="text/html"><p title="&copy;">a <b>b</b>&hellip;<br/></p><mi><i>x</i></mi></annotation-xml></semantics></math>`)
	if err != nil {
		t.Fatal(err)
	}
	if a := root.Children[0].Children[1]; a.Name != "annotation-xml" || len(a.Children) != 2 || a.Children[0].Name != "p" {
		t.Errorf("annotation: %+v", a)
	}
	for src, code := range map[string]ErrorCode{
		`<math><semantics><mi>x</mi><annotation-xml><p>a</annotation-xml></semantics></math>`:       ErrUnbalanced,
		`<math><semantics><mi>x</mi><annotation>a</annotation><b>t</b></semantics></math>`:          ErrMisplacedText,
		`<math><semantics><mi>x</mi><annotation>a</annotation></semantics><mi>&hellip;</mi></math>`: ErrUnknownEntity,
	} {
		var e *Error
		if _, err := Parse(src); !errors.As(err, &e) || e.Code != code {
			t.Errorf("%s: %v, want %s", src, err, code)
		}
	}
}
