package formula

import (
	"bytes"
	"flag"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "przepisz wzorce korpusu (testdata/corpus/*.mathml) i listę poleceń w requirements/commands.md oraz docs/commands.md")

type corpusCase struct {
	path    string
	src     string
	display bool
}

// Plik korpusu to jeden wzór. Wiersze komentarza na początku niosą odwołanie do wymagań
// („% REQ: …”) i opcjonalnie „% display” dla wzoru wystawionego.
func loadCorpus(t testing.TB) []corpusCase {
	t.Helper()
	paths, err := filepath.Glob("../testdata/corpus/*.tex")
	if err != nil || len(paths) == 0 {
		t.Fatalf("no corpus files (%v)", err)
	}
	sort.Strings(paths)
	var cases []corpusCase
	for _, path := range paths {
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		c := corpusCase{path: path, src: string(b)}
		for _, line := range strings.Split(c.src, "\n") {
			if !strings.HasPrefix(line, "%") {
				break
			}
			if strings.TrimSpace(strings.TrimPrefix(line, "%")) == "display" {
				c.display = true
			}
		}
		cases = append(cases, c)
	}
	return cases
}

func corpusSources(t testing.TB) []string {
	var out []string
	for _, c := range loadCorpus(t) {
		out = append(out, c.src)
	}
	return out
}

// REQ: API-001 API-002
func TestCorpus(t *testing.T) {
	for _, c := range loadCorpus(t) {
		got, err := MathML(c.src, Options{Display: c.display})
		if err != nil {
			t.Errorf("%s: %v", c.path, err)
			continue
		}
		got = append(got, '\n')
		golden := strings.TrimSuffix(c.path, ".tex") + ".mathml"
		if *update {
			if err := os.WriteFile(golden, got, 0o644); err != nil {
				t.Fatal(err)
			}
			continue
		}
		want, err := os.ReadFile(golden)
		if err != nil {
			t.Errorf("%s: %v (run go test -update)", c.path, err)
			continue
		}
		if !bytes.Equal(got, want) {
			t.Errorf("%s:\n got: %s want: %s", c.path, got, want)
		}
	}
	// wzorzec bez pliku źródłowego to pozostałość
	goldens, _ := filepath.Glob("../testdata/corpus/*.mathml")
	for _, g := range goldens {
		if _, err := os.Stat(strings.TrimSuffix(g, ".mathml") + ".tex"); err != nil {
			t.Errorf("%s has no .tex source", g)
		}
	}
}

// structuralCommands: polecenia, które nie są wpisem żadnej tabeli, tylko gałęzią parsera.
var structuralCommands = []string{
	"frac", "dfrac", "tfrac", "binom", "dbinom", "tbinom", "sqrt", "left", "middle", "right",
	"begin", "end", `\`, "operatorname", "overset", "underset", "stackrel", "prescript",
	"phantom", "hphantom", "vphantom", "boxed", "bmod", "pmod", "limits", "nolimits",
	"cfrac", "over", "atop", "choose", "not", "mod", "xrightarrow", "xleftarrow",
	"mathord", "mathop", "mathbin", "mathrel", "color", "textcolor", "hline", "cancel", "cancelto",
}

type commandGroup struct {
	title string
	names []string
}

// commandGroups zwraca zamkniętą listę poleceń w kolejności dokumentu requirements/commands.md.
func commandGroups() []commandGroup {
	keys := func(m any) []string {
		var out []string
		switch m := m.(type) {
		case map[string]bool:
			for k := range m {
				out = append(out, k)
			}
		case map[string]string:
			for k := range m {
				out = append(out, k)
			}
		case map[string]variant:
			for k := range m {
				out = append(out, k)
			}
		case map[string]accent:
			for k := range m {
				out = append(out, k)
			}
		}
		sort.Strings(out)
		return out
	}
	var groups, wiki []commandGroup
	for _, g := range symbolGroups {
		groups = append(groups, commandGroup{g.title, g.names})
	}
	var big []string
	for _, size := range []string{"big", "Big", "bigg", "Bigg"} {
		for _, side := range []string{"", "l", "m", "r"} {
			big = append(big, size+side)
		}
	}
	for _, g := range wikiGroups {
		wiki = append(wiki, commandGroup{g.title, g.names})
	}
	wiki = append(wiki,
		commandGroup{"skróty Wikipedii: nazwy funkcji", keys(wikiFunctions)},
		commandGroup{"skróty Wikipedii: kroje", keys(wikiVariants)},
	)
	groups = append(groups,
		commandGroup{"nazwy funkcji", keys(functions)},
		commandGroup{"odstępy", keys(spaces)},
		commandGroup{"kroje we wzorze", keys(mathVariants)},
		commandGroup{"tekst", keys(textVariants)},
		commandGroup{"akcenty i nakrycia", keys(accents)},
		commandGroup{"ograniczniki stałej wielkości", big},
		commandGroup{"przełączniki stylu", keys(styles)},
		commandGroup{"przełączniki kroju", keys(fontSwitches)},
		commandGroup{"budowa wzoru", structuralCommands},
	)
	return append(groups, wiki...)
}

var commandInSource = regexp.MustCompile(`\\([A-Za-z]+|.)`)
var environmentInSource = regexp.MustCompile(`\\begin\{([A-Za-z]+\*?)\}`)

// REQ: CMD-001
// Każde polecenie i środowisko z zamkniętej listy występuje w korpusie (M1).
func TestCommandsCovered(t *testing.T) {
	used := map[string]bool{}
	envs := map[string]bool{}
	for _, src := range corpusSources(t) {
		for _, m := range commandInSource.FindAllStringSubmatch(src, -1) {
			used[m[1]] = true
		}
		for _, m := range environmentInSource.FindAllStringSubmatch(src, -1) {
			envs[m[1]] = true
		}
	}
	for _, g := range commandGroups() {
		for _, name := range g.names {
			if !used[name] {
				t.Errorf(`\%s (%s) is not used in any corpus file`, name, g.title)
			}
		}
	}
	for name := range environments {
		if !envs[name] {
			t.Errorf("environment %s is not used in any corpus file", name)
		}
	}
	for name := range commandDelimiters {
		if !used[name] {
			t.Errorf(`delimiter \%s is not used in any corpus file`, name)
		}
	}
}

const listStart = "<!-- lista: początek (go test -update) -->"
const listEnd = "<!-- lista: koniec -->"

func commandList() string {
	var b strings.Builder
	b.WriteString(listStart + "\n\n")
	b.WriteString("| Grupa | Polecenia |\n|---|---|\n")
	for _, g := range commandGroups() {
		b.WriteString("| " + g.title + " |")
		for _, name := range g.names {
			text := ""
			if s, ok := symbols[name]; ok {
				text = " " + s.text
			} else if s, ok := wikiSymbols[name]; ok {
				text = " " + s.text
			}
			if name == "|" {
				name = `\|`
				b.WriteString(" `\\" + name + "`" + text)
				continue
			}
			b.WriteString(" `\\" + name + "`" + strings.ReplaceAll(text, "|", `\|`))
		}
		b.WriteString(" |\n")
	}
	var envs []string
	for name := range environments {
		envs = append(envs, name)
	}
	sort.Strings(envs)
	b.WriteString("| środowiska |")
	for _, name := range envs {
		b.WriteString(" `" + name + "`")
	}
	b.WriteString(" |\n\n" + listEnd)
	return b.String()
}

// REQ: CMD-002
// Lista poleceń w requirements/commands.md jest wypisana z tabel w kodzie, więc dokument,
// z którego korzysta godocxgo, nie rozchodzi się z biblioteką.
func TestCommandListDocumented(t *testing.T) {
	const path = "../requirements/commands.md"
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	doc := string(b)
	i, j := strings.Index(doc, listStart), strings.Index(doc, listEnd)
	if i < 0 || j < i {
		t.Fatalf("%s has no list markers", path)
	}
	want := commandList()
	if got := doc[i : j+len(listEnd)]; got != want {
		if *update {
			if err := os.WriteFile(path, []byte(doc[:i]+want+doc[j+len(listEnd):]), 0o644); err != nil {
				t.Fatal(err)
			}
			return
		}
		t.Errorf("%s: the command list is out of date (run go test -update)", path)
	}
}

// englishTitles: tytuły grup w docs/commands.md, stronie dla użytkownika (po angielsku, bo
// odsyła do niej README).
var englishTitles = map[string]string{
	"małe litery greckie":                            "lowercase Greek letters",
	"wielkie litery greckie":                         "uppercase Greek letters",
	"wielkie litery greckie pisane kursywą":          "italic uppercase Greek letters",
	"symbole zwykłe":                                 "ordinary symbols",
	"symbole zwykłe pisane prosto":                   "upright ordinary symbols",
	"symbole zwykłe zapisywane jako operator":        "ordinary symbols written as operators",
	"działania dwuargumentowe":                       "binary operations",
	"relacje":                                        "relations",
	"strzałki":                                       "arrows",
	"operatory n-arne z granicami nad i pod znakiem": "large operators with limits above and below",
	"całki (granice domyślnie z boku)":               "integrals (limits at the side by default)",
	"znaki przestankowe":                             "punctuation",
	"ograniczniki otwierające":                       "opening delimiters",
	"ograniczniki zamykające":                        "closing delimiters",
	"ograniczniki bez strony":                        "delimiters without a side",
	"nazwy funkcji":                                  "function names",
	"odstępy":                                        "spaces",
	"kroje we wzorze":                                "math alphabets",
	"tekst":                                          "text",
	"akcenty i nakrycia":                             "accents and covers",
	"ograniczniki stałej wielkości":                  "delimiters of fixed size",
	"przełączniki stylu":                             "style switches",
	"przełączniki kroju":                             "font switches",
	"budowa wzoru":                                   "structure",
	"zbiory liczbowe":                                "number sets",
	"wielkie litery greckie o kształcie łacińskich":  "uppercase Greek letters shaped like Latin ones",
	"kwantyfikator":                                  "quantifier",
	"działania":                                      "operations",
	"relacje i strzałki":                             "relations and arrows",
	"ograniczniki":                                   "delimiters",
	"kroje":                                          "alphabets",
}

const wikiPrefix = "skróty Wikipedii: "

// commandPage: cała strona docs/commands.md, wypisana z tych samych tabel co lista w wymaganiach.
func commandPage(t *testing.T) string {
	var b strings.Builder
	b.WriteString("# Supported commands\n\n")
	b.WriteString("<!-- Generated from the tables in the code by `go test ./formula -update`; do not edit. -->\n\n")
	b.WriteString("The complete, closed list of commands and environments that `gomathgo` accepts. Anything else is\n")
	b.WriteString("rejected with an error (`unknown-command` or `unknown-environment`). A test keeps this page\n")
	b.WriteString("identical to the tables in the code, and every entry appears in the test corpus\n")
	b.WriteString("(`testdata/corpus/`).\n\n")
	row := func(title string, g commandGroup) {
		en, ok := englishTitles[title]
		if !ok {
			t.Errorf("command group %q has no English title", title)
		}
		b.WriteString("| " + en + " |")
		for _, name := range g.names {
			text := ""
			if s, ok := symbols[name]; ok {
				text = " " + s.text
			} else if s, ok := wikiSymbols[name]; ok {
				text = " " + s.text
			}
			if name == "|" {
				name = `\|`
			}
			b.WriteString(" `\\" + name + "`" + strings.ReplaceAll(text, "|", `\|`))
		}
		b.WriteString(" |\n")
	}
	section := func(heading, intro string, wiki bool) {
		b.WriteString("## " + heading + "\n\n" + intro + "\n\n| Group | Commands |\n|---|---|\n")
		for _, g := range commandGroups() {
			title, isWiki := strings.CutPrefix(g.title, wikiPrefix)
			if isWiki == wiki {
				row(title, g)
			}
		}
		b.WriteString("\n")
	}
	section("LaTeX and amsmath", "Accepted always.", false)
	section("Wikipedia shortcuts", "Commands of Wikipedia's formula syntax that are not LaTeX. Accepted by default, rejected with\n"+
		"`formula.Options{Strict: true}`.", true)
	var envs []string
	for name := range environments {
		envs = append(envs, name)
	}
	sort.Strings(envs)
	b.WriteString("## Environments\n\n")
	for i, name := range envs {
		if i > 0 {
			b.WriteString(", ")
		}
		b.WriteString("`" + name + "`")
	}
	b.WriteString("\n")
	return b.String()
}

// REQ: CMD-002
// Strona dla użytkownika (docs/commands.md) jest wypisana z tabel w kodzie i zgodna z nimi.
func TestCommandPage(t *testing.T) {
	const path = "../docs/commands.md"
	want := commandPage(t)
	got, _ := os.ReadFile(path)
	if string(got) != want {
		if *update {
			if err := os.WriteFile(path, []byte(want), 0o644); err != nil {
				t.Fatal(err)
			}
			return
		}
		t.Errorf("%s is out of date (run go test -update)", path)
	}
}

// REQ: CMD-003
func TestSymbolTable(t *testing.T) {
	all := map[string]symbol{}
	for name, s := range symbols {
		all[name] = s
	}
	for name, s := range wikiSymbols {
		all[name] = s
	}
	for name, s := range all {
		if s.text == "" || strings.ContainsAny(s.text, "<>\"") {
			t.Errorf(`\%s: bad text %q`, name, s.text)
		}
		if n := len([]rune(s.text)); n != 1 {
			t.Errorf(`\%s: %q is %d code points, want 1`, name, s.text, n)
		}
	}
}
