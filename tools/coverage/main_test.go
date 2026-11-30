package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestWalk(t *testing.T) {
	const doc = `[
		{"t":"Para","c":[{"t":"Str","c":"a"},{"t":"Math","c":[{"t":"InlineMath"},"x^2"]}]},
		{"t":"Table","c":[["",[],[]],[{"t":"Plain","c":[{"t":"Math","c":[{"t":"DisplayMath"},"\\frac{a}{b}"]}]}]]},
		{"t":"Para","c":[{"t":"Math","c":[{"t":"InlineMath"},""]}]}
	]`
	var blocks any
	if err := json.Unmarshal([]byte(doc), &blocks); err != nil {
		t.Fatal(err)
	}
	type found struct {
		display bool
		tex     string
	}
	var got []found
	walk(blocks, func(display bool, tex string) { got = append(got, found{display, tex}) })
	want := []found{{false, "x^2"}, {true, `\frac{a}{b}`}, {false, ""}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("walk = %v, want %v", got, want)
	}
}

func zipOf(t *testing.T, files map[string][]byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, data := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		w.Write(data)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestFindInZip(t *testing.T) {
	doc := []byte("document")
	inner := zipOf(t, map[string][]byte{"part.docx": doc, "other.docx": []byte("other")})
	outer := zipOf(t, map[string][]byte{"inner.zip": inner, "readme.txt": doc})
	if got := findInZip(outer, sum(doc), 0); !bytes.Equal(got, doc) {
		t.Errorf("nested document not found: %q", got)
	}
	if got := findInZip(outer, sum([]byte("missing")), 0); got != nil {
		t.Errorf("found a document that is not there: %q", got)
	}
}

func TestListTitles(t *testing.T) {
	list := "==Algebra==\n# {{Icon|FA}} '''''[[Algebra]]''''' ([[Wikipedia:Vital articles/Level 2|Level 2]])\n" +
		"## [[Equation|Equations]]\n# [[Algebra]]\ntext [[Not an item]]\n# [[File:x.png]] [[Skipped]]\n# [[Group (mathematics)|groups]]\n"
	got := listTitles([]byte(list))
	want := []string{"Algebra", "Equation", "Group (mathematics)"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("listTitles = %q, want %q", got, want)
	}
}

func TestWikiFormulas(t *testing.T) {
	text := "Inline <math>x^2</math> and <math display=\"block\">y</math>\n" +
		": <math>z</math>\n<!-- <math>hidden</math> --><math chem>H2O</math>\n: see <math>w</math>"
	type found struct {
		display bool
		tex     string
	}
	var got []found
	wikiFormulas(text, func(display bool, tex string) { got = append(got, found{display, tex}) })
	want := []found{{false, "x^2"}, {true, "y"}, {true, "z"}, {false, "w"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("wikiFormulas = %v, want %v", got, want)
	}
}

// Wsad, którego nie załączamy, ma w repozytorium odsyłacz (ADR 0003, punkt 8): każdy manifest
// z testdata/public i każdy plik wyniku z docs/results jest podlinkowany ze strony metodologii,
// a README odsyła do obu stron.
func TestInputsLinked(t *testing.T) {
	root := filepath.Join("..", "..")
	read := func(name string) string {
		b, err := os.ReadFile(filepath.Join(root, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	pages := read("docs/coverage.md") + read("docs/comparison.md") + read("docs/methodology.md")
	for _, dir := range []struct{ path, link string }{
		{"testdata/public", "](../testdata/public/"},
		{"docs/results", "](results/"},
	} {
		entries, err := os.ReadDir(filepath.Join(root, dir.path))
		if err != nil {
			t.Fatal(err)
		}
		if len(entries) == 0 {
			t.Errorf("%s is empty", dir.path)
		}
		for _, e := range entries {
			if !strings.Contains(pages, dir.link+e.Name()+")") {
				t.Errorf("%s/%s is not linked from docs/coverage.md, docs/comparison.md or docs/methodology.md", dir.path, e.Name())
			}
		}
	}
	readme := read("README.md")
	for _, page := range []string{"](docs/coverage.md)", "](docs/comparison.md)", "](docs/methodology.md)"} {
		if !strings.Contains(readme, page) {
			t.Errorf("README.md has no link %s", page)
		}
	}
}
