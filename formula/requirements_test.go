package formula

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var reqRef = regexp.MustCompile(`\b[A-Z]{3,4}-\d{3}\b`)

// TestRequirementsCovered: każde wymaganie z requirements/ ma test albo plik korpusu, a każde
// odwołanie „REQ:” wskazuje istniejące wymaganie (M1).
func TestRequirementsCovered(t *testing.T) {
	read := func(path string) string {
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	defined := map[string]bool{}
	docs, _ := filepath.Glob("../requirements/*.md")
	for _, doc := range docs {
		for _, line := range strings.Split(read(doc), "\n") {
			if id := reqRef.FindString(line); id != "" && strings.HasPrefix(line, "| "+id) {
				if defined[id] {
					t.Errorf("requirement %s is defined twice", id)
				}
				defined[id] = true
			}
		}
	}
	if len(defined) == 0 {
		t.Fatal("no requirements found")
	}
	corpus, _ := filepath.Glob("../testdata/corpus/*.tex")
	tests, _ := filepath.Glob("*_test.go")
	for _, pattern := range []string{"../internal/*/*_test.go", "../fonts/*/*_test.go", "../mathsvg/*_test.go"} {
		more, _ := filepath.Glob(pattern)
		tests = append(tests, more...)
	}
	used := map[string]bool{}
	for _, f := range append(append([]string{}, corpus...), tests...) {
		for _, line := range strings.Split(read(f), "\n") {
			if !strings.Contains(line, "REQ:") {
				continue
			}
			for _, id := range reqRef.FindAllString(line, -1) {
				used[id] = true
				if !defined[id] {
					t.Errorf("%s refers to unknown requirement %s", f, id)
				}
			}
		}
	}
	for id := range defined {
		if !used[id] {
			t.Errorf("requirement %s has no corpus file or test", id)
		}
	}
	for _, f := range corpus {
		if !strings.HasPrefix(read(f), "% REQ:") {
			t.Errorf("%s does not start with a REQ line", f)
		}
	}
}
