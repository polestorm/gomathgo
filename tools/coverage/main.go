// Polecenie coverage mierzy kryterium M6: odsetek wzorów publicznego korpusu, które pakiet formula
// zamienia bez błędu. Korpus to wzory Office Math z publicznych dokumentów DOCX (manifest
// testdata/public/sources.json), zamienione na LaTeX przez pandoc. Opis metody: docs/coverage.md.
//
// Kroki (każdy to osobne polecenie):
//
//	go run ./tools/coverage fetch     pobiera dokumenty z manifestu do testdata/fetched i sprawdza sumy
//	go run ./tools/coverage extract   wywołuje pandoc i zapisuje wzory do out/formulas.jsonl
//	go run ./tools/coverage measure   zamienia wzory i zapisuje wynik w docs/results/
package main

import (
	"archive/zip"
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/polestorm/gomathgo/formula"
)

type manifest struct {
	Note string `json:"note"`
	Sets []set  `json:"sets"`
}

type set struct {
	Name          string `json:"name"`
	Note          string `json:"note"`
	Archive       string `json:"archive,omitempty"`
	ArchiveSHA256 string `json:"archive_sha256,omitempty"`
	Files         []file `json:"files"`
}

type file struct {
	Path   string `json:"path"`
	URL    string `json:"url,omitempty"`
	SHA256 string `json:"sha256"`
}

// entry to jeden wzór korpusu w pliku out/formulas.jsonl.
type entry struct {
	Set     string `json:"set"`
	File    string `json:"file"`
	Index   int    `json:"index"`
	Display bool   `json:"display"`
	TeX     string `json:"tex"`
}

const (
	manifestPath = "testdata/public/sources.json"
	fetchedDir   = "testdata/fetched"
	resultsDir   = "docs/results"
)

// Wsad wybiera flaga -corpus; od niego zależą plik wzorów i nazwa wyniku.
var (
	corpusName   string
	strict       bool
	formulasPath = "out/formulas.jsonl"
	resultName   = "coverage"
)

// converterPath to plik obok listy wzorów z opisem, skąd wzięły się wzory.
func converterPath() string {
	return strings.TrimSuffix(formulasPath, ".jsonl") + ".converter"
}

func main() {
	root := flag.String("root", ".", "repository root")
	failures := flag.Bool("failures", false, "measure: print the failing formulas")
	flag.BoolVar(&strict, "strict", false, "measure: LaTeX and amsmath only (formula.Options.Strict); the result name gets the suffix -strict")
	flag.StringVar(&corpusName, "corpus", "docx", "corpus: docx (Office Math via pandoc), wikipedia (hand-written, mathematics), wikipedia-physical (hand-written, physical sciences), wikipedia-technology or wikipedia-level5 (hand-written, held out)")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: coverage [-root dir] [-corpus docx|wikipedia|wikipedia-physical|wikipedia-technology|wikipedia-level5] [-failures] fetch|extract|measure|pin")
		flag.PrintDefaults()
	}
	flag.Parse()
	if flag.NArg() != 1 {
		flag.Usage()
		os.Exit(2)
	}
	if err := os.Chdir(*root); err != nil {
		fatal(err)
	}
	wiki := useWiki(corpusName)
	switch {
	case corpusName == "docx":
	case wiki:
		formulasPath = "out/formulas-" + corpusName + ".jsonl"
		resultName = "coverage-" + corpusName
	default:
		flag.Usage()
		os.Exit(2)
	}
	if strict {
		resultName += "-strict"
	}
	var err error
	switch cmd := flag.Arg(0); {
	case cmd == "pin" && wiki:
		err = pinWikipedia()
	case cmd == "fetch" && wiki:
		err = fetchWikipedia()
	case cmd == "extract" && wiki:
		err = extractWikipedia()
	case cmd == "fetch":
		err = fetch()
	case cmd == "extract":
		err = extract()
	case cmd == "measure":
		err = measure(*failures)
	default:
		flag.Usage()
		os.Exit(2)
	}
	if err != nil {
		fatal(err)
	}
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "coverage:", err)
	os.Exit(1)
}

func readManifest() (manifest, error) {
	var m manifest
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		return m, err
	}
	if err := json.Unmarshal(data, &m); err != nil {
		return m, fmt.Errorf("%s: %w", manifestPath, err)
	}
	return m, nil
}

func sum(data []byte) string {
	h := sha256.Sum256(data)
	return hex.EncodeToString(h[:])
}

func localPath(s set, f file) string {
	return filepath.Join(fetchedDir, s.Name, filepath.FromSlash(f.Path))
}

// present mówi, czy plik już leży na dysku z właściwą sumą.
func present(path, want string) bool {
	data, err := os.ReadFile(path)
	return err == nil && sum(data) == want
}

func fetch() error {
	m, err := readManifest()
	if err != nil {
		return err
	}
	client := &http.Client{Timeout: 10 * time.Minute}
	fetched, kept := 0, 0
	for _, s := range m.Sets {
		var missing []file
		for _, f := range s.Files {
			if present(localPath(s, f), f.SHA256) {
				kept++
			} else {
				missing = append(missing, f)
			}
		}
		if len(missing) == 0 {
			continue
		}
		var archive []byte
		if s.Archive != "" {
			archive, err = download(client, s.Archive, s.ArchiveSHA256)
			if err != nil {
				return err
			}
		}
		for _, f := range missing {
			var data []byte
			if archive != nil {
				data = findInZip(archive, f.SHA256, 0)
				if data == nil {
					return fmt.Errorf("%s: %s not found in %s", s.Name, f.Path, s.Archive)
				}
			} else {
				data, err = download(client, f.URL, f.SHA256)
				if err != nil {
					return err
				}
			}
			path := localPath(s, f)
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				return err
			}
			if err := os.WriteFile(path, data, 0o644); err != nil {
				return err
			}
			fetched++
		}
	}
	fmt.Printf("fetched %d, already present %d\n", fetched, kept)
	return nil
}

func download(client *http.Client, url, want string) ([]byte, error) {
	resp, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: %s", url, resp.Status)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 1<<30))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", url, err)
	}
	if got := sum(data); got != want {
		return nil, fmt.Errorf("%s: sha256 %s, want %s", url, got, want)
	}
	return data, nil
}

// findInZip szuka w archiwum (także w archiwach zagnieżdżonych) pliku o podanej sumie.
func findInZip(archive []byte, want string, depth int) []byte {
	zr, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
	if err != nil || depth > 3 {
		return nil
	}
	for _, zf := range zr.File {
		lower := strings.ToLower(zf.Name)
		if !strings.HasSuffix(lower, ".docx") && !strings.HasSuffix(lower, ".zip") {
			continue
		}
		rc, err := zf.Open()
		if err != nil {
			continue
		}
		data, err := io.ReadAll(io.LimitReader(rc, 1<<30))
		rc.Close()
		if err != nil {
			continue
		}
		if sum(data) == want {
			return data
		}
		if strings.HasSuffix(lower, ".zip") {
			if found := findInZip(data, want, depth+1); found != nil {
				return found
			}
		}
	}
	return nil
}

func extract() error {
	m, err := readManifest()
	if err != nil {
		return err
	}
	version, err := exec.Command("pandoc", "--version").Output()
	if err != nil {
		return fmt.Errorf("pandoc: %w", err)
	}
	first, _, _ := strings.Cut(string(version), "\n")
	if err := os.MkdirAll(filepath.Dir(formulasPath), 0o755); err != nil {
		return err
	}
	var out bytes.Buffer
	enc := json.NewEncoder(&out)
	enc.SetEscapeHTML(false)
	total, empty := 0, 0
	var skipped []string
	for _, s := range m.Sets {
		for _, f := range s.Files {
			path := localPath(s, f)
			if !present(path, f.SHA256) {
				return fmt.Errorf("%s: missing or changed; run fetch", path)
			}
			cmd := exec.Command("pandoc", "-f", "docx", "-t", "json", path)
			var stderr bytes.Buffer
			cmd.Stderr = &stderr
			data, err := cmd.Output()
			if err != nil {
				// Dokument, którego pandoc nie czyta (np. celowo uszkodzony), nie daje wzorów.
				skipped = append(skipped, s.Name+"/"+f.Path)
				fmt.Fprintf(os.Stderr, "skipped %s: %s", path, stderr.String())
				continue
			}
			var doc struct {
				Blocks any `json:"blocks"`
			}
			if err := json.Unmarshal(data, &doc); err != nil {
				return fmt.Errorf("pandoc %s: %w", path, err)
			}
			index := 0
			walk(doc.Blocks, func(display bool, tex string) {
				// Pusty wzór (m:oMath bez treści) nie jest wzorem; pomijamy go i liczymy osobno.
				if strings.TrimSpace(tex) == "" {
					empty++
					return
				}
				index++
				total++
				enc.Encode(entry{Set: s.Name, File: f.Path, Index: index, Display: display, TeX: tex})
			})
		}
	}
	if err := os.WriteFile(formulasPath, out.Bytes(), 0o644); err != nil {
		return err
	}
	fmt.Printf("%s: %d formulas (%d empty skipped), converter: %s\n", formulasPath, total, empty, first)
	info := first + "\n"
	for _, name := range skipped {
		info += "unreadable: " + name + "\n"
	}
	return os.WriteFile(converterPath(), []byte(info), 0o644)
}

// walk przechodzi drzewo pandoc (JSON) w kolejności dokumentu i woła fn dla każdego węzła Math.
func walk(v any, fn func(display bool, tex string)) {
	switch x := v.(type) {
	case []any:
		for _, e := range x {
			walk(e, fn)
		}
	case map[string]any:
		if x["t"] == "Math" {
			if c, ok := x["c"].([]any); ok && len(c) == 2 {
				kind, _ := c[0].(map[string]any)
				tex, _ := c[1].(string)
				fn(kind["t"] == "DisplayMath", tex)
			}
			return
		}
		walk(x["c"], fn)
	}
}

func readFormulas() ([]entry, error) {
	fh, err := os.Open(formulasPath)
	if err != nil {
		return nil, fmt.Errorf("%w; run extract", err)
	}
	defer fh.Close()
	var list []entry
	sc := bufio.NewScanner(fh)
	sc.Buffer(nil, 1<<24)
	for sc.Scan() {
		var e entry
		if err := json.Unmarshal(sc.Bytes(), &e); err != nil {
			return nil, err
		}
		list = append(list, e)
	}
	return list, sc.Err()
}

type tally struct{ ok, all int }

func (t tally) String() string {
	if t.all == 0 {
		return "0 of 0"
	}
	return fmt.Sprintf("%d of %d (%.2f%%)", t.ok, t.all, 100*float64(t.ok)/float64(t.all))
}

func measure(failures bool) error {
	list, err := readFormulas()
	if err != nil {
		return err
	}
	converter, _ := os.ReadFile(converterPath())

	var rows bytes.Buffer
	rows.WriteString("set\tfile\tindex\tkind\tsha256\tresult\tcommand\n")
	var total, unique tally
	bySet := map[string]*tally{}
	var setOrder []string
	seen := map[string]bool{}
	reasons := map[string]int{}
	for _, e := range list {
		_, err := formula.MathML(e.TeX, formula.Options{Display: e.Display, Strict: strict})
		result, command := "ok", ""
		var fe *formula.Error
		if errors.As(err, &fe) {
			result, command = string(fe.Code), fe.Command
		} else if err != nil {
			return fmt.Errorf("unexpected error type: %w", err)
		}
		t := bySet[e.Set]
		if t == nil {
			t = &tally{}
			bySet[e.Set] = t
			setOrder = append(setOrder, e.Set)
		}
		first := !seen[e.TeX]
		seen[e.TeX] = true
		for _, c := range []*tally{&total, t} {
			c.all++
			if err == nil {
				c.ok++
			}
		}
		if first {
			unique.all++
			if err == nil {
				unique.ok++
			}
		}
		if err != nil {
			key := result
			if command != "" {
				key += " " + command
			}
			reasons[key]++
			if failures {
				fmt.Printf("%s\t%s\n", key, e.TeX)
			}
		}
		kind := "inline"
		if e.Display {
			kind = "display"
		}
		// Wiersz dostaje tylko wzór z błędem; liczbę wzorów bez błędu podaje podsumowanie.
		if err != nil {
			fmt.Fprintf(&rows, "%s\t%s\t%d\t%s\t%s\t%s\t%s\n", e.Set, e.File, e.Index, kind, sum([]byte(e.TeX))[:16], result, command)
		}
	}

	var sm bytes.Buffer
	fmt.Fprintf(&sm, "formulas converted without error: %s\n", total)
	fmt.Fprintf(&sm, "distinct formulas:                %s\n", unique)
	if strict {
		sm.WriteString("mode:                             strict (LaTeX and amsmath only)\n")
	} else {
		sm.WriteString("mode:                             default (Wikipedia shortcuts accepted)\n")
	}
	for i, line := range strings.Split(strings.TrimSpace(string(converter)), "\n") {
		if i == 0 {
			fmt.Fprintf(&sm, "source of the LaTeX text:         %s\n", line)
		} else {
			fmt.Fprintf(&sm, "document the converter rejected:  %s\n", strings.TrimPrefix(line, "unreadable: "))
		}
	}
	sm.WriteString("\nby set:\n")
	for _, name := range setOrder {
		fmt.Fprintf(&sm, "  %-22s %s\n", name, *bySet[name])
	}
	sm.WriteString("\nerrors (formulas, all occurrences):\n")
	keys := make([]string, 0, len(reasons))
	for k := range reasons {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if reasons[keys[i]] != reasons[keys[j]] {
			return reasons[keys[i]] > reasons[keys[j]]
		}
		return keys[i] < keys[j]
	})
	for _, k := range keys {
		fmt.Fprintf(&sm, "  %5d  %s\n", reasons[k], k)
	}

	if err := os.MkdirAll(resultsDir, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(resultsDir, resultName+".tsv"), rows.Bytes(), 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(resultsDir, resultName+".txt"), sm.Bytes(), 0o644); err != nil {
		return err
	}
	os.Stdout.Write(sm.Bytes())
	return nil
}
