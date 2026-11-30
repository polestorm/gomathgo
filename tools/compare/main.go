// Polecenie compare mierzy kryterium M7: te same wzory zamieniają gomathgo, treeblood, KaTeX, Temml i pandoc,
// a narzędzie zapisuje pokrycie, czas, pamięć i rozmiar wyniku. Odniesienia są czarnymi skrzynkami:
// wywołujemy je przez udokumentowane wejścia, ich kodu nie czytamy. Metoda: docs/comparison.md.
//
//	go -C tools/coverage ... extract        (najpierw wzory: patrz docs/coverage.md)
//	npm ci --ignore-scripts                 (w tools/compare: KaTeX i Temml w wersjach z package-lock.json)
//	go run . -root ../..                    (w tools/compare)
package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"runtime/debug"
	"sort"
	"strings"
	"syscall"
	"time"

	"github.com/polestorm/gomathgo/formula"
	"github.com/wyatt915/treeblood"
)

// entry to jeden wzór wejścia; ten sam zapis czyta run.mjs.
type entry struct {
	Set     string `json:"set"`
	File    string `json:"file"`
	Index   int    `json:"index"`
	Display bool   `json:"display"`
	TeX     string `json:"tex"`
}

type result struct {
	OK    bool   `json:"ok"`
	Out   string `json:"out,omitempty"`
	Bytes int    `json:"bytes,omitempty"`
	Error string `json:"error,omitempty"`
}

// batch to wynik jednego procesu, który zamienił całą listę wzorów passes razy.
type batch struct {
	Name    string    `json:"name"`
	Version string    `json:"version"`
	Node    string    `json:"node,omitempty"`
	PassMs  []float64 `json:"passMs"`
	Results []result  `json:"results"`
}

type candidate struct {
	Name          string    `json:"name"`
	Version       string    `json:"version"`
	Runtime       string    `json:"runtime,omitempty"`
	Converted     int       `json:"converted"`
	WarmPassMs    []float64 `json:"warm_pass_ms,omitempty"`
	ProcessMs     []float64 `json:"process_ms"`
	StartupMs     []float64 `json:"startup_ms"`
	PeakRSSBytes  []int64   `json:"peak_rss_bytes"`
	BytesOnCommon int       `json:"bytes_on_common"`
	Results       []result  `json:"-"`
}

type corpus struct {
	Name       string      `json:"name"`
	Source     string      `json:"source"`
	Formulas   int         `json:"formulas"`
	Common     int         `json:"converted_by_all"`
	Candidates []candidate `json:"candidates"`
	Rows       []row       `json:"rows"`
	// Texts jest wypełnione tylko dla wsadu „probe”: to nasze własne wejścia, więc wolno je zapisać.
	Texts   []string `json:"texts,omitempty"`
	AllRows []row    `json:"probe_rows,omitempty"`
}

// row to wynik jednego wzoru, którego nie przyjęli wszyscy kandydaci; wzór wskazuje skrót, nie treść.
type row struct {
	Set     string            `json:"set"`
	File    string            `json:"file"`
	Index   int               `json:"index"`
	SHA256  string            `json:"sha256"`
	Results map[string]result `json:"results"`
}

type report struct {
	Date     string            `json:"date"`
	Commit   string            `json:"commit"`
	Machine  map[string]string `json:"machine"`
	Passes   int               `json:"passes"`
	Runs     int               `json:"process_runs"`
	Sizes    map[string]int64  `json:"sizes_bytes"`
	Corpora  []corpus          `json:"corpora"`
	Warnings []string          `json:"warnings,omitempty"`
}

var (
	passes = flag.Int("passes", 30, "passes over the corpus inside one process (warm time)")
	runs   = flag.Int("runs", 7, "process runs per candidate (cold time, peak memory)")
)

func main() {
	root := flag.String("root", "../..", "repository root")
	self := flag.String("self", "", "internal: convert the list with the named Go library and print the result")
	layoutMode := flag.Bool("layout", false, "compare the size of the laid-out formulas in headless Chrome instead of time and coverage")
	foreignMode := flag.Bool("foreign", false, "measure how much of the MathML written by the other converters mathsvg.FromMathML accepts")
	mathjaxMode := flag.Bool("mathjax", false, "compare the size of the SVG of gomathgo with the SVG of MathJax")
	flag.Parse()
	if *mathjaxMode {
		dir, err := os.Getwd()
		if err != nil {
			fatal(err)
		}
		if err := os.Chdir(*root); err != nil {
			fatal(err)
		}
		if err := mathjaxLayout(dir); err != nil {
			fatal(err)
		}
		return
	}
	if *foreignMode {
		dir, err := os.Getwd()
		if err != nil {
			fatal(err)
		}
		if err := os.Chdir(*root); err != nil {
			fatal(err)
		}
		if err := foreign(dir); err != nil {
			fatal(err)
		}
		return
	}
	if *layoutMode {
		dir, err := os.Getwd()
		if err != nil {
			fatal(err)
		}
		if err := os.Chdir(*root); err != nil {
			fatal(err)
		}
		if err := layout(dir); err != nil {
			fatal(err)
		}
		return
	}
	if *self != "" {
		if err := runSelf(*self, flag.Arg(0), *passes); err != nil {
			fatal(err)
		}
		return
	}
	dir, err := os.Getwd()
	if err != nil {
		fatal(err)
	}
	if err := os.Chdir(*root); err != nil {
		fatal(err)
	}
	if err := run(dir); err != nil {
		fatal(err)
	}
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "compare:", err)
	os.Exit(1)
}

func readList(path string) ([]entry, error) {
	fh, err := os.Open(path)
	if err != nil {
		return nil, err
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

func writeList(path string, list []entry) error {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	for _, e := range list {
		enc.Encode(e)
	}
	return os.WriteFile(path, buf.Bytes(), 0o644)
}

// convertTreeblood woła bibliotekę treeblood przez jej udokumentowane funkcje. Panika liczy się jako błąd.
func convertTreeblood(e entry) (out string, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = errors.New("panic")
		}
	}()
	if e.Display {
		return treeblood.DisplayStyle(e.TeX, nil)
	}
	return treeblood.InlineStyle(e.TeX, nil)
}

// runSelf to biblioteka Go w roli kandydata: osobny proces, żeby czas i pamięć mierzyć tak samo jak u innych.
func runSelf(name, path string, passes int) error {
	list, err := readList(path)
	if err != nil {
		return err
	}
	b := batch{Name: name, Version: runtime.Version()}
	// Kandydat może pisać na standardowe wyjście; wynik pomiaru idzie zachowanym deskryptorem.
	stdout := os.Stdout
	if null, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0); err == nil {
		os.Stdout = null
	}
	for pass := 0; pass < passes; pass++ {
		start := time.Now()
		for _, e := range list {
			if name == "treeblood" {
				out, err := convertTreeblood(e)
				if pass > 0 {
					continue
				}
				if err != nil {
					b.Results = append(b.Results, result{Error: "error: " + err.Error()})
				} else {
					b.Results = append(b.Results, result{OK: true, Bytes: len(out)})
				}
				continue
			}
			out, err := formula.MathML(e.TeX, formula.Options{Display: e.Display})
			if pass > 0 {
				continue
			}
			var fe *formula.Error
			switch {
			case err == nil:
				b.Results = append(b.Results, result{OK: true, Bytes: len(out)})
			case errors.As(err, &fe):
				b.Results = append(b.Results, result{Error: string(fe.Code) + " " + fe.Command})
			default:
				return err
			}
		}
		b.PassMs = append(b.PassMs, float64(time.Since(start).Nanoseconds())/1e6)
	}
	return json.NewEncoder(stdout).Encode(b)
}

// ownCorpus zamienia pliki testdata/corpus/*.tex na listę wzorów. Wiersze zaczynające się od „%”
// na początku pliku to metadane testu, nie wzór.
func ownCorpus() ([]entry, error) {
	paths, err := filepath.Glob("testdata/corpus/*.tex")
	if err != nil {
		return nil, err
	}
	sort.Strings(paths)
	var list []entry
	for _, p := range paths {
		data, err := os.ReadFile(p)
		if err != nil {
			return nil, err
		}
		lines := strings.Split(string(data), "\n")
		display := false
		for len(lines) > 0 && strings.HasPrefix(lines[0], "%") {
			if strings.TrimSpace(lines[0]) == "% display" {
				display = true
			}
			lines = lines[1:]
		}
		list = append(list, entry{Set: "gomathgo", File: filepath.Base(p), Index: 1, Display: display, TeX: strings.Join(lines, "\n")})
	}
	return list, nil
}

// child uruchamia proces i zwraca jego wyjście, czas zegarowy i szczyt pamięci.
func child(dir string, stdin []byte, name string, args ...string) ([]byte, float64, int64, error) {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	if stdin != nil {
		cmd.Stdin = bytes.NewReader(stdin)
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	start := time.Now()
	out, err := cmd.Output()
	ms := float64(time.Since(start).Nanoseconds()) / 1e6
	if err != nil {
		return nil, 0, 0, fmt.Errorf("%s %s: %w: %s", name, strings.Join(args, " "), err, stderr.String())
	}
	rss := int64(0)
	if ru, ok := cmd.ProcessState.SysUsage().(*syscall.Rusage); ok {
		rss = int64(ru.Maxrss)
		if runtime.GOOS != "darwin" {
			rss *= 1024 // Linux podaje kilobajty, macOS bajty
		}
	}
	return out, ms, rss, nil
}

// shortError obcina komunikat odniesienia do części bez fragmentu wzoru.
func shortError(s string) string {
	s, _, _ = strings.Cut(strings.TrimSpace(s), "\n")
	s = strings.TrimPrefix(s, "KaTeX parse error: ")
	if i := strings.Index(s, " at position "); i >= 0 {
		return s[:i]
	}
	return s
}

type runner struct {
	dir   string // katalog tools/compare
	self  string // ścieżka zbudowanego programu compare
	api   string // wersja API drzewa pandoc
	pdver string
}

func (r *runner) batchCandidate(name, list string, empty string) (candidate, error) {
	invoke := func(path string, passes int) (batch, float64, int64, error) {
		var out []byte
		var ms float64
		var rss int64
		var err error
		if name == "gomathgo" || name == "treeblood" {
			out, ms, rss, err = child(r.dir, nil, r.self, "-self", name, "-passes", fmt.Sprint(passes), path)
		} else {
			out, ms, rss, err = child(r.dir, nil, "node", "run.mjs", name, path, fmt.Sprint(passes))
		}
		var b batch
		if err == nil {
			err = json.Unmarshal(out, &b)
		}
		return b, ms, rss, err
	}
	warm, _, _, err := invoke(list, *passes)
	if err != nil {
		return candidate{}, err
	}
	c := candidate{Name: name, Version: warm.Version, Runtime: warm.Node, WarmPassMs: warm.PassMs, Results: warm.Results}
	switch name {
	case "gomathgo":
		c.Version, c.Runtime = "", warm.Version
	case "treeblood":
		c.Version, c.Runtime = moduleVersion("github.com/wyatt915/treeblood"), warm.Version
	}
	for i := 0; i < *runs; i++ {
		_, ms, rss, err := invoke(list, 1)
		if err != nil {
			return c, err
		}
		c.ProcessMs = append(c.ProcessMs, ms)
		c.PeakRSSBytes = append(c.PeakRSSBytes, rss)
		_, ms, _, err = invoke(empty, 1)
		if err != nil {
			return c, err
		}
		c.StartupMs = append(c.StartupMs, ms)
	}
	for i := range c.Results {
		c.Results[i].Error = shortError(c.Results[i].Error)
	}
	return c, nil
}

// moduleVersion podaje wersję modułu wbudowanego w ten program.
func moduleVersion(path string) string {
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, dep := range info.Deps {
			if dep.Path == path {
				return strings.TrimPrefix(dep.Version, "v")
			}
		}
	}
	return ""
}

func pandocDoc(api string, list []entry) []byte {
	var b strings.Builder
	b.WriteString(`{"pandoc-api-version":` + api + `,"meta":{},"blocks":[`)
	for i, e := range list {
		if i > 0 {
			b.WriteByte(',')
		}
		kind := "InlineMath"
		if e.Display {
			kind = "DisplayMath"
		}
		tex, _ := json.Marshal(e.TeX)
		b.WriteString(`{"t":"Para","c":[{"t":"Math","c":[{"t":"` + kind + `"},` + string(tex) + `]}]}`)
	}
	b.WriteString(`]}`)
	return []byte(b.String())
}

var mathElement = regexp.MustCompile(`(?s)<math.*</math>`)

func (r *runner) pandocCandidate(list []entry) (candidate, error) {
	c := candidate{Name: "pandoc", Version: r.pdver}
	args := []string{"-f", "json", "-t", "html", "--mathml", "--wrap=none"}
	doc := pandocDoc(r.api, list)
	none := pandocDoc(r.api, nil)
	for i := 0; i < *runs; i++ {
		out, ms, rss, err := child(r.dir, doc, "pandoc", args...)
		if err != nil {
			return c, err
		}
		c.ProcessMs = append(c.ProcessMs, ms)
		c.PeakRSSBytes = append(c.PeakRSSBytes, rss)
		if i == 0 {
			// Każdy wzór to jeden akapit; wzór, którego pandoc nie zamienił, zostaje w nim jako źródło TeX.
			parts := strings.Split(string(out), "<p>")[1:]
			if len(parts) != len(list) {
				return c, fmt.Errorf("pandoc: %d paragraphs for %d formulas", len(parts), len(list))
			}
			for _, p := range parts {
				if m := mathElement.FindString(p); m != "" {
					c.Results = append(c.Results, result{OK: true, Bytes: len(m)})
				} else {
					c.Results = append(c.Results, result{Error: "not converted (TeX left in the output)"})
				}
			}
		}
		_, ms, _, err = child(r.dir, none, "pandoc", args...)
		if err != nil {
			return c, err
		}
		c.StartupMs = append(c.StartupMs, ms)
	}
	return c, nil
}

func (r *runner) measure(name, source string, list []entry) (corpus, error) {
	co := corpus{Name: name, Source: source, Formulas: len(list)}
	listPath, err := filepath.Abs(filepath.Join("out", "compare-"+name+".jsonl"))
	if err != nil {
		return co, err
	}
	emptyPath := filepath.Join(filepath.Dir(listPath), "compare-empty.jsonl")
	if err := os.MkdirAll(filepath.Dir(listPath), 0o755); err != nil {
		return co, err
	}
	if err := writeList(listPath, list); err != nil {
		return co, err
	}
	if err := writeList(emptyPath, nil); err != nil {
		return co, err
	}
	for _, n := range []string{"gomathgo", "treeblood", "katex", "temml"} {
		fmt.Fprintf(os.Stderr, "%s: %s\n", name, n)
		c, err := r.batchCandidate(n, listPath, emptyPath)
		if err != nil {
			return co, err
		}
		co.Candidates = append(co.Candidates, c)
	}
	fmt.Fprintf(os.Stderr, "%s: pandoc\n", name)
	c, err := r.pandocCandidate(list)
	if err != nil {
		return co, err
	}
	co.Candidates = append(co.Candidates, c)

	for i, e := range list {
		h := sha256.Sum256([]byte(e.TeX))
		rw := row{Set: e.Set, File: e.File, Index: e.Index, SHA256: hex.EncodeToString(h[:8]), Results: map[string]result{}}
		all := true
		for _, c := range co.Candidates {
			if len(c.Results) != len(list) {
				return co, fmt.Errorf("%s: %d results for %d formulas", c.Name, len(c.Results), len(list))
			}
			rw.Results[c.Name] = c.Results[i]
			all = all && c.Results[i].OK
		}
		// Wiersz zapisujemy tylko wtedy, gdy któryś kandydat wzoru nie przyjął; pozostałe wzory
		// przyjęli wszyscy i ich liczbę podaje pole converted_by_all.
		if all {
			co.Common++
		} else {
			co.Rows = append(co.Rows, rw)
		}
		for j := range co.Candidates {
			c := &co.Candidates[j]
			if c.Results[i].OK {
				c.Converted++
				if all {
					c.BytesOnCommon += c.Results[i].Bytes
				}
			}
		}
	}
	return co, nil
}

// probes to wzory błędne. Kandydat, który przyjmuje je bez błędu, ma zawyżone pokrycie: liczymy
// tylko to, czy zgłosił błąd, a nie co zapisał.
func probes() []entry {
	var list []entry
	for i, tex := range []string{`\notacommandxyz`, `a + \notacommandxyz{b}`, `\frac{a}`, `x^2^3`, `\left( x`, `{x`, `\begin{matrix} a`, `\end{matrix}`} {
		list = append(list, entry{Set: "probe", File: "probe", Index: i + 1, TeX: tex})
	}
	return list
}

func output(name string, args ...string) string {
	out, err := exec.Command(name, args...).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func fileSize(path string) int64 {
	if p, err := filepath.EvalSymlinks(path); err == nil {
		path = p
	}
	st, err := os.Stat(path)
	if err != nil {
		return 0
	}
	return st.Size()
}

// runtimeSize liczy rozmiar programu razem z bibliotekami współdzielonymi, które ładuje (także
// pośrednio), bez bibliotek systemu: to, co trzeba mieć na dysku, żeby program działał. Zwraca też
// liczbę plików. Na macOS czyta `otool -L`, na Linuksie `ldd`.
func runtimeSize(exe string) (int64, int) {
	exe, err := filepath.EvalSymlinks(exe)
	if err != nil {
		return 0, 0
	}
	seen := map[string]bool{}
	var total int64
	var visit func(path string)
	visit = func(path string) {
		if p, err := filepath.EvalSymlinks(path); err == nil {
			path = p
		}
		if seen[path] {
			return
		}
		st, err := os.Stat(path)
		if err != nil || !st.Mode().IsRegular() {
			return
		}
		seen[path] = true
		total += st.Size()
		for _, dep := range sharedLibraries(path, exe) {
			visit(dep)
		}
	}
	visit(exe)
	return total, len(seen)
}

// sharedLibraries zwraca biblioteki, od których zależy plik, poza bibliotekami systemu.
func sharedLibraries(path, exe string) []string {
	var libs []string
	switch runtime.GOOS {
	case "darwin":
		for i, line := range strings.Split(output("otool", "-L", path), "\n") {
			name, _, ok := strings.Cut(strings.TrimSpace(line), " (")
			if i == 0 || !ok || strings.HasPrefix(name, "/usr/lib/") || strings.HasPrefix(name, "/System/") {
				continue
			}
			for _, prefix := range []string{"@rpath/", "@loader_path/", "@executable_path/"} {
				if rest, found := strings.CutPrefix(name, prefix); found {
					// biblioteka obok pliku albo w katalogu lib instalacji programu
					for _, base := range []string{filepath.Dir(path), filepath.Join(filepath.Dir(exe), "..", "lib"), filepath.Dir(exe)} {
						if _, err := os.Stat(filepath.Join(base, rest)); err == nil {
							name = filepath.Join(base, rest)
							break
						}
					}
				}
			}
			libs = append(libs, name)
		}
	case "linux":
		for _, line := range strings.Split(output("ldd", path), "\n") {
			if _, target, ok := strings.Cut(line, " => "); ok {
				name, _, _ := strings.Cut(target, " (")
				if name = strings.TrimSpace(name); strings.HasPrefix(name, "/") {
					libs = append(libs, name)
				}
			}
		}
	}
	return libs
}

func dirSize(dir string) int64 {
	var n int64
	filepath.Walk(dir, func(_ string, info os.FileInfo, err error) error {
		if err == nil && info.Mode().IsRegular() {
			n += info.Size()
		}
		return nil
	})
	return n
}

func median(v []float64) float64 {
	if len(v) == 0 {
		return 0
	}
	s := append([]float64(nil), v...)
	sort.Float64s(s)
	if len(s)%2 == 1 {
		return s[len(s)/2]
	}
	return (s[len(s)/2-1] + s[len(s)/2]) / 2
}

func medianInt(v []int64) float64 {
	f := make([]float64, len(v))
	for i, x := range v {
		f[i] = float64(x)
	}
	return median(f)
}

// advantage to przewaga gomathgo w procentach: (odniesienie − gomathgo) / odniesienie × 100.
func advantage(ref, own float64) string {
	if ref == 0 {
		return "—"
	}
	return fmt.Sprintf("%+.1f%%", (ref-own)/ref*100)
}

// pandocProbe pyta pandoc o wersję API drzewa dokumentu i o wersję programu.
func (r *runner) pandocProbe() error {
	var probe struct {
		API json.RawMessage `json:"pandoc-api-version"`
	}
	out, _, _, err := child(r.dir, []byte("\n"), "pandoc", "-f", "markdown", "-t", "json")
	if err != nil {
		return err
	}
	if err := json.Unmarshal(out, &probe); err != nil {
		return err
	}
	r.api = string(probe.API)
	r.pdver, _, _ = strings.Cut(output("pandoc", "--version"), "\n")
	r.pdver = strings.TrimPrefix(r.pdver, "pandoc ")
	return nil
}

func run(dir string) error {
	r := &runner{dir: dir}
	tmp, err := os.MkdirTemp("", "gomathgo-compare")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	r.self = filepath.Join(tmp, "compare")
	build := func(out, pkgDir string) error {
		cmd := exec.Command("go", "build", "-trimpath", "-ldflags=-s -w", "-o", out, ".")
		cmd.Dir = pkgDir
		if msg, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("go build %s: %w: %s", pkgDir, err, msg)
		}
		return nil
	}
	if err := build(r.self, dir); err != nil {
		return err
	}
	cli := filepath.Join(tmp, "gomathgo")
	if err := build(cli, "cmd/gomathgo"); err != nil {
		return err
	}

	// Ile biblioteka dodaje do programu Go: program z biblioteką minus ten sam program bez niej.
	added := map[string]int64{}
	for _, name := range []string{"base", "gomathgo", "treeblood"} {
		bin := filepath.Join(tmp, "sizeprobe-"+name)
		if err := build(bin, filepath.Join(dir, "sizeprobe", name)); err != nil {
			return err
		}
		added[name] = fileSize(bin)
	}
	nodeSize, nodeFiles := runtimeSize(output("which", "node"))
	pandocSize, pandocFiles := runtimeSize(output("which", "pandoc"))

	if err := r.pandocProbe(); err != nil {
		return err
	}

	rep := report{
		Date:   time.Now().UTC().Format("2006-01-02"),
		Commit: output("git", "rev-parse", "--short", "HEAD"),
		Passes: *passes,
		Runs:   *runs,
		Machine: map[string]string{
			"os":   runtime.GOOS + "/" + runtime.GOARCH,
			"go":   runtime.Version(),
			"cpus": fmt.Sprint(runtime.NumCPU()),
		},
		Sizes: map[string]int64{
			"gomathgo command (go build -trimpath -ldflags=\"-s -w\")": fileSize(cli),
			"pandoc executable": fileSize(output("which", "pandoc")),
			fmt.Sprintf("pandoc with the %d shared libraries it loads (outside the system)", pandocFiles-1):                     pandocSize,
			fmt.Sprintf("Node.js: the node executable with the %d shared libraries it loads (outside the system)", nodeFiles-1): nodeSize,
			"added to a Go program by gomathgo (sizeprobe/gomathgo minus sizeprobe/base)":                                       added["gomathgo"] - added["base"],
			"added to a Go program by treeblood (sizeprobe/treeblood minus sizeprobe/base)":                                     added["treeblood"] - added["base"],
			"sizeprobe/base, a Go program without a formula library":                                                            added["base"],
			"node_modules/katex (whole package)":                                                                                dirSize(filepath.Join(dir, "node_modules", "katex")),
			"node_modules/katex/dist/katex.min.js":                                                                              fileSize(filepath.Join(dir, "node_modules", "katex", "dist", "katex.min.js")),
			"node_modules/temml (whole package)":                                                                                dirSize(filepath.Join(dir, "node_modules", "temml")),
			"node_modules/temml/dist/temml.min.js":                                                                              fileSize(filepath.Join(dir, "node_modules", "temml", "dist", "temml.min.js")),
		},
	}
	if output("git", "status", "--porcelain", "--", "formula", "cmd", "tools") != "" {
		rep.Commit += "+changes"
		rep.Warnings = append(rep.Warnings, "the working tree had uncommitted changes in formula, cmd or tools")
	}
	switch runtime.GOOS {
	case "darwin":
		rep.Machine["cpu"] = output("sysctl", "-n", "machdep.cpu.brand_string")
		rep.Machine["system"] = "macOS " + output("sw_vers", "-productVersion")
	case "linux":
		rep.Machine["system"] = output("uname", "-sr")
	}

	docx, err := readList("out/formulas.jsonl")
	if err != nil {
		return fmt.Errorf("%w; run tools/coverage extract first", err)
	}
	wiki, err := readList("out/formulas-wikipedia.jsonl")
	if err != nil {
		return fmt.Errorf("%w; run tools/coverage -corpus wikipedia extract first", err)
	}
	held, err := readList("out/formulas-wikipedia-physical.jsonl")
	if err != nil {
		return fmt.Errorf("%w; run tools/coverage -corpus wikipedia-physical extract first", err)
	}
	tech, err := readList("out/formulas-wikipedia-technology.jsonl")
	if err != nil {
		return fmt.Errorf("%w; run tools/coverage -corpus wikipedia-technology extract first", err)
	}
	level5, err := readList("out/formulas-wikipedia-level5.jsonl")
	if err != nil {
		return fmt.Errorf("%w; run tools/coverage -corpus wikipedia-level5 extract first", err)
	}
	own, err := ownCorpus()
	if err != nil {
		return err
	}
	converter, _ := os.ReadFile("out/formulas.converter")
	first, _, _ := strings.Cut(string(converter), "\n")
	for _, in := range []struct {
		name, source string
		list         []entry
	}{
		{"docx", "formulas of the public DOCX documents in testdata/public/sources.json, converted to LaTeX by " + first, docx},
		{"wikipedia", "hand-written formulas: <math> tags of the Wikipedia articles pinned in testdata/public/wikipedia.json", wiki},
		{"wikipedia-physical", "hand-written formulas: <math> tags of the Wikipedia articles pinned in testdata/public/wikipedia-physical.json (held out until 2026-11-30)", held},
		{"wikipedia-technology", "held-out hand-written formulas: <math> tags of the Wikipedia articles pinned in testdata/public/wikipedia-technology.json", tech},
		{"wikipedia-level5", "held-out hand-written formulas: <math> tags of the Wikipedia articles pinned in testdata/public/wikipedia-level5.json", level5},
		{"own", "testdata/corpus/*.tex, the test corpus of gomathgo (written for its own command list)", own},
		{"probe", "invalid formulas: does the candidate report an error?", probes()},
	} {
		co, err := r.measure(in.name, in.source, in.list)
		if err != nil {
			return err
		}
		if in.name == "probe" {
			for i, e := range in.list {
				co.Texts = append(co.Texts, e.TeX)
				rw := row{Set: e.Set, File: e.File, Index: e.Index, Results: map[string]result{}}
				for _, c := range co.Candidates {
					rw.Results[c.Name] = c.Results[i]
				}
				co.AllRows = append(co.AllRows, rw)
			}
			co.Rows = nil
		}
		rep.Corpora = append(rep.Corpora, co)
	}

	data, err := json.MarshalIndent(rep, "", " ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll("docs/results", 0o755); err != nil {
		return err
	}
	if err := os.WriteFile("docs/results/compare.json", append(data, '\n'), 0o644); err != nil {
		return err
	}
	text := summary(rep)
	if err := os.WriteFile("docs/results/compare.txt", []byte(text), 0o644); err != nil {
		return err
	}
	fmt.Print(text)
	return nil
}

func summary(rep report) string {
	var b strings.Builder
	fmt.Fprintf(&b, "date %s, commit %s, %s, %s, %s, %s\n", rep.Date, rep.Commit, rep.Machine["cpu"], rep.Machine["system"], rep.Machine["os"], rep.Machine["go"])
	fmt.Fprintf(&b, "medians: warm pass of %d passes in one process, process time and peak memory of %d runs\n", rep.Passes, rep.Runs)
	for _, co := range rep.Corpora {
		if co.Name == "probe" {
			fmt.Fprintf(&b, "\ncorpus %q: %s\n\n", co.Name, co.Source)
			fmt.Fprintf(&b, "%-26s", "")
			for _, c := range co.Candidates {
				fmt.Fprintf(&b, " %-10s", c.Name)
			}
			b.WriteString("\n")
			for i, rw := range co.AllRows {
				fmt.Fprintf(&b, "%-26s", co.Texts[i])
				for _, c := range co.Candidates {
					verdict := "error"
					if rw.Results[c.Name].OK {
						verdict = "accepted"
					}
					fmt.Fprintf(&b, " %-10s", verdict)
				}
				b.WriteString("\n")
			}
			continue
		}
		fmt.Fprintf(&b, "\ncorpus %q: %d formulas; %s\nconverted by all: %d\n\n", co.Name, co.Formulas, co.Source, co.Common)
		fmt.Fprintf(&b, "%-10s %-8s %10s %8s %13s %13s %12s %10s %14s\n", "", "version", "converted", "share", "warm pass ms", "process ms", "startup ms", "peak MB", "bytes (common)")
		own := co.Candidates[0]
		for _, c := range co.Candidates {
			warm := "—"
			if len(c.WarmPassMs) > 0 {
				warm = fmt.Sprintf("%.2f", median(c.WarmPassMs))
			}
			fmt.Fprintf(&b, "%-10s %-8s %10d %7.2f%% %13s %13.1f %12.1f %10.1f %14d\n", c.Name, c.Version, c.Converted,
				100*float64(c.Converted)/float64(co.Formulas), warm, median(c.ProcessMs), median(c.StartupMs),
				medianInt(c.PeakRSSBytes)/(1<<20), c.BytesOnCommon)
		}
		b.WriteString("\nadvantage of gomathgo, (reference − gomathgo) / reference × 100%:\n")
		fmt.Fprintf(&b, "%-10s %13s %13s %10s %14s\n", "", "warm pass", "process", "peak mem", "bytes (common)")
		for _, c := range co.Candidates[1:] {
			warm := "—"
			if len(c.WarmPassMs) > 0 {
				warm = advantage(median(c.WarmPassMs), median(own.WarmPassMs))
			}
			fmt.Fprintf(&b, "%-10s %13s %13s %10s %14s\n", c.Name, warm, advantage(median(c.ProcessMs), median(own.ProcessMs)),
				advantage(medianInt(c.PeakRSSBytes), medianInt(own.PeakRSSBytes)), advantage(float64(c.BytesOnCommon), float64(own.BytesOnCommon)))
		}
		reasons := map[string]int{}
		for _, rw := range co.Rows {
			for name, res := range rw.Results {
				if !res.OK {
					reasons[name+": "+res.Error]++
				}
			}
		}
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
		if len(keys) > 0 {
			b.WriteString("\nformulas not converted, by candidate and message:\n")
		}
		for _, k := range keys {
			fmt.Fprintf(&b, "%5d  %s\n", reasons[k], k)
		}
	}
	b.WriteString("\nsizes in bytes:\n")
	keys := make([]string, 0, len(rep.Sizes))
	for k := range rep.Sizes {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Fprintf(&b, "%12d  %s\n", rep.Sizes[k], k)
	}
	return b.String()
}
