package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Wsad „wikipedia”: wzory pisane ręcznie, czyli zawartość znaczników <math> w artykułach angielskiej
// Wikipedii. Artykuły wyznacza lista „Vital articles, Level 4, Mathematics”; manifest przypina wersję
// listy i wersję każdego artykułu (oldid) razem z sumą SHA-256 jego tekstu źródłowego.

const (
	wikiSite  = "https://en.wikipedia.org"
	wikiAgent = "gomathgo-coverage/0.1 (formula corpus measurement)"
)

// Trzy wsady z Wikipedii, w kolejności powstania. Według „wikipedia” (matematyka) rozszerzano listę
// poleceń (ADR 0004–0006). „wikipedia-physical” (nauki fizyczne) był wsadem kontrolnym do chwili,
// gdy dopisano wskazane przez niego braki (ADR 0008). „wikipedia-technology” (technika) jest
// wsadem kontrolnym teraz: mierzymy na nim i niczego według niego nie dopisujemy. Wsad nie
// powtarza artykułów wsadów wcześniejszych.
var wikiCorpora = []struct {
	name  string
	lists []string
}{
	{"wikipedia", []string{"Wikipedia:Vital articles/Level 4/Mathematics"}},
	{"wikipedia-physical", []string{"Wikipedia:Vital articles/Level 4/Physical sciences"}},
	{"wikipedia-technology", []string{"Wikipedia:Vital articles/Level 4/Technology"}},
	// poziom 5 tych samych trzech działów; wsad kontrolny większy od „techniki” (pytanie otwarte 22)
	{"wikipedia-level5", []string{
		"Wikipedia:Vital articles/Level 5/Mathematics",
		"Wikipedia:Vital articles/Level 5/Physical sciences/Basics and measurement",
		"Wikipedia:Vital articles/Level 5/Physical sciences/Astronomy",
		"Wikipedia:Vital articles/Level 5/Physical sciences/Chemistry",
		"Wikipedia:Vital articles/Level 5/Physical sciences/Earth science",
		"Wikipedia:Vital articles/Level 5/Physical sciences/Physics",
		"Wikipedia:Vital articles/Level 5/Technology",
	}},
}

var (
	wikiManifestPath string
	wikiListTitles   []string
	wikiEarlier      []string // manifesty wsadów wcześniejszych
)

func wikiManifestOf(name string) string { return "testdata/public/" + name + ".json" }

// useWiki wybiera wsad; false, gdy takiego nie ma.
func useWiki(name string) bool {
	wikiEarlier = nil
	for _, c := range wikiCorpora {
		if c.name == name {
			wikiManifestPath, wikiListTitles = wikiManifestOf(c.name), c.lists
			return true
		}
		wikiEarlier = append(wikiEarlier, wikiManifestOf(c.name))
	}
	return false
}

type wikiManifest struct {
	Note  string     `json:"note"`
	Site  string     `json:"site"`
	List  *wikiPage  `json:"list,omitempty"`  // wsad z jednej listy
	Lists []wikiPage `json:"lists,omitempty"` // wsad z kilku list
	Pages []wikiPage `json:"pages"`
}

type wikiPage struct {
	Title  string `json:"title"`
	RevID  int64  `json:"oldid"`
	SHA256 string `json:"sha256"`
}

func wikiGet(client *http.Client, address string) ([]byte, error) {
	// Uprzejmość wobec serwera: jedno żądanie naraz, z przerwą; po odmowie (429, 503) czekamy
	// tyle, ile serwer każe, najwyżej pięć razy.
	for attempt := 0; ; attempt++ {
		req, err := http.NewRequest(http.MethodGet, address, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("User-Agent", wikiAgent)
		resp, err := client.Do(req)
		if err != nil {
			return nil, err
		}
		data, err := io.ReadAll(io.LimitReader(resp.Body, 1<<26))
		resp.Body.Close()
		if resp.StatusCode == http.StatusOK {
			time.Sleep(300 * time.Millisecond)
			return data, err
		}
		busy := resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode == http.StatusServiceUnavailable
		if !busy || attempt == 5 {
			return nil, fmt.Errorf("%s: %s", address, resp.Status)
		}
		wait := 30 * time.Second
		if n, err := strconv.Atoi(resp.Header.Get("Retry-After")); err == nil && n > 0 && n <= 600 {
			wait = time.Duration(n) * time.Second
		}
		fmt.Fprintf(os.Stderr, "%s, waiting %s\n", resp.Status, wait)
		time.Sleep(wait)
	}
}

func wikiRaw(client *http.Client, rev int64) ([]byte, error) {
	return wikiGet(client, fmt.Sprintf("%s/w/index.php?oldid=%d&action=raw", wikiSite, rev))
}

// wikiCurrent pobiera bieżącą wersję każdego tytułu razem z tekstem źródłowym, po 20 tytułów
// w jednym żądaniu (mniej żądań niż po jednym na artykuł); przekierowania są rozwiązywane. Serwer
// oddaje ograniczoną ilość tekstu naraz, więc resztę dosyłamy według pola continue.
func wikiCurrent(client *http.Client, titles []string) (map[string]wikiText, error) {
	pages := map[string]wikiText{}
	for len(titles) > 0 {
		n := min(len(titles), 20)
		chunk := titles[:n]
		titles = titles[n:]
		cont := map[string]string{}
		for {
			q := url.Values{
				"action": {"query"}, "format": {"json"}, "formatversion": {"2"}, "prop": {"revisions"},
				"rvprop": {"ids|content"}, "rvslots": {"main"}, "redirects": {"1"}, "titles": {strings.Join(chunk, "|")},
			}
			for k, v := range cont {
				q.Set(k, v)
			}
			data, err := wikiGet(client, wikiSite+"/w/api.php?"+q.Encode())
			if err != nil {
				return nil, err
			}
			var reply struct {
				Continue map[string]string `json:"continue"`
				Query    struct {
					Pages []struct {
						NS        int    `json:"ns"`
						Title     string `json:"title"`
						Revisions []struct {
							RevID int64 `json:"revid"`
							Slots struct {
								Main struct {
									Content *string `json:"content"`
								} `json:"main"`
							} `json:"slots"`
						} `json:"revisions"`
					} `json:"pages"`
				} `json:"query"`
			}
			if err := json.Unmarshal(data, &reply); err != nil {
				return nil, err
			}
			for _, p := range reply.Query.Pages {
				if p.NS == 0 && len(p.Revisions) == 1 && p.Revisions[0].Slots.Main.Content != nil {
					pages[p.Title] = wikiText{rev: p.Revisions[0].RevID, text: []byte(*p.Revisions[0].Slots.Main.Content)}
				}
			}
			if len(reply.Continue) == 0 {
				break
			}
			cont = reply.Continue
		}
	}
	return pages, nil
}

type wikiText struct {
	rev  int64
	text []byte
}

var (
	listItem    = regexp.MustCompile(`(?m)^[#*]+[^\n\[]*(?:'+)?\[\[([^\]|#:]+)[\]|]`)
	htmlComment = regexp.MustCompile(`(?s)<!--.*?-->`)
	mathTag     = regexp.MustCompile(`(?s)<math((?:\s[^>]*)?)>(.*?)</math>`)
)

// listTitles wybiera z listy pierwszy odsyłacz każdego punktu (odsyłacze do innych przestrzeni nazw odpadają).
func listTitles(list []byte) []string {
	seen := map[string]bool{}
	var titles []string
	for _, m := range listItem.FindAllSubmatch(list, -1) {
		t := strings.TrimSpace(string(m[1]))
		if t != "" && !seen[t] {
			seen[t] = true
			titles = append(titles, t)
		}
	}
	return titles
}

func wikiLocal(p wikiPage) string {
	return filepath.Join(fetchedDir, "wikipedia", fmt.Sprintf("%d.wiki", p.RevID))
}

func readWikiManifest() (wikiManifest, error) {
	var m wikiManifest
	data, err := os.ReadFile(wikiManifestPath)
	if err != nil {
		return m, fmt.Errorf("%w; run pin", err)
	}
	return m, json.Unmarshal(data, &m)
}

func saveWiki(p wikiPage, data []byte) error {
	path := wikiLocal(p)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

// pinWikipedia buduje manifest od nowa: bieżąca wersja listy i bieżące wersje artykułów z listy,
// które zawierają znacznik <math>. To zmienia korpus, więc po nim pomiar trzeba powtórzyć.
func pinWikipedia() error {
	client := &http.Client{Timeout: 2 * time.Minute}
	var lists []wikiPage
	var titles []string
	seen := map[string]bool{}
	for _, title := range wikiListTitles {
		rev, err := wikiRevisionOf(client, title)
		if err != nil {
			return err
		}
		list, err := wikiRaw(client, rev)
		if err != nil {
			return err
		}
		lists = append(lists, wikiPage{Title: title, RevID: rev, SHA256: sum(list)})
		for _, t := range listTitles(list) {
			if !seen[t] {
				seen[t] = true
				titles = append(titles, t)
			}
		}
	}
	current, err := wikiCurrent(client, titles)
	if err != nil {
		return err
	}
	m := wikiManifest{
		Note: "Articles of the English Wikipedia named by the list or lists (first link of every list item), at the pinned revisions, kept when their source contains a <math> tag. Text: CC BY-SA 4.0, not stored in this repository. See docs/coverage.md.",
		Site: wikiSite,
	}
	if len(lists) == 1 {
		m.List = &lists[0]
	} else {
		m.Lists = lists
	}
	// wsad nie powtarza artykułów wsadów wcześniejszych
	skip := map[string]bool{}
	for _, path := range wikiEarlier {
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		var earlier wikiManifest
		if err := json.Unmarshal(data, &earlier); err != nil {
			return err
		}
		for _, p := range earlier.Pages {
			skip[p.Title] = true
		}
	}
	names := make([]string, 0, len(current))
	for t := range current {
		if !skip[t] {
			names = append(names, t)
		}
	}
	sort.Strings(names)
	for _, t := range names {
		data := current[t].text
		if !bytes.Contains(data, []byte("<math")) {
			continue
		}
		p := wikiPage{Title: t, RevID: current[t].rev, SHA256: sum(data)}
		if err := saveWiki(p, data); err != nil {
			return err
		}
		m.Pages = append(m.Pages, p)
	}
	out, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	fmt.Printf("%s: %s, %d titles, %d articles, %d with formulas\n", wikiManifestPath, m.revisions(), len(titles), len(names), len(m.Pages))
	return os.WriteFile(wikiManifestPath, append(out, '\n'), 0o644)
}

// revisions opisuje przypięte wersje list do nagłówka wyniku.
func (m wikiManifest) revisions() string {
	if m.List != nil {
		return fmt.Sprintf("list revision %d", m.List.RevID)
	}
	revs := make([]string, len(m.Lists))
	for i, l := range m.Lists {
		revs[i] = strconv.FormatInt(l.RevID, 10)
	}
	return "list revisions " + strings.Join(revs, ", ")
}

func wikiRevisionOf(client *http.Client, title string) (int64, error) {
	q := url.Values{"action": {"query"}, "format": {"json"}, "prop": {"revisions"}, "rvprop": {"ids"}, "titles": {title}}
	data, err := wikiGet(client, wikiSite+"/w/api.php?"+q.Encode())
	if err != nil {
		return 0, err
	}
	var reply struct {
		Query struct {
			Pages map[string]struct {
				Revisions []struct {
					RevID int64 `json:"revid"`
				} `json:"revisions"`
			} `json:"pages"`
		} `json:"query"`
	}
	if err := json.Unmarshal(data, &reply); err != nil {
		return 0, err
	}
	for _, p := range reply.Query.Pages {
		if len(p.Revisions) == 1 {
			return p.Revisions[0].RevID, nil
		}
	}
	return 0, fmt.Errorf("%s: no revision", title)
}

func fetchWikipedia() error {
	m, err := readWikiManifest()
	if err != nil {
		return err
	}
	client := &http.Client{Timeout: 2 * time.Minute}
	fetched, kept := 0, 0
	for _, p := range m.Pages {
		if present(wikiLocal(p), p.SHA256) {
			kept++
			continue
		}
		data, err := wikiRaw(client, p.RevID)
		if err != nil {
			return err
		}
		if got := sum(data); got != p.SHA256 {
			return fmt.Errorf("%s (oldid %d): sha256 %s, want %s", p.Title, p.RevID, got, p.SHA256)
		}
		if err := saveWiki(p, data); err != nil {
			return err
		}
		fetched++
	}
	fmt.Printf("fetched %d, already present %d\n", fetched, kept)
	return nil
}

// wikiFormulas wycina wzory z tekstu źródłowego artykułu. Wzór chemiczny (<math chem>) to inny zapis
// i odpada, komentarze HTML są usuwane przed szukaniem wzorów. Wzór jest wystawiony, gdy ma display="block" albo stoi sam w wierszu wciętym dwukropkiem.
func wikiFormulas(text string, fn func(display bool, tex string)) {
	// Komentarz HTML nie jest treścią artykułu; bywa w nim sam napis „<math>”.
	text = htmlComment.ReplaceAllString(text, "")
	for _, loc := range mathTag.FindAllStringSubmatchIndex(text, -1) {
		attrs := text[loc[2]:loc[3]]
		tex := text[loc[4]:loc[5]]
		if strings.Contains(attrs, "chem") {
			continue
		}
		display := strings.Contains(attrs, "block")
		if !display {
			line := text[strings.LastIndexByte(text[:loc[0]], '\n')+1 : loc[0]]
			display = strings.HasPrefix(line, ":") && strings.Trim(line, ": \t") == ""
		}
		fn(display, tex)
	}
}

func extractWikipedia() error {
	m, err := readWikiManifest()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(formulasPath), 0o755); err != nil {
		return err
	}
	var out bytes.Buffer
	enc := json.NewEncoder(&out)
	enc.SetEscapeHTML(false)
	total, empty := 0, 0
	for _, p := range m.Pages {
		path := wikiLocal(p)
		if !present(path, p.SHA256) {
			return fmt.Errorf("%s: missing or changed; run fetch", path)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		index := 0
		wikiFormulas(string(data), func(display bool, tex string) {
			if strings.TrimSpace(tex) == "" {
				empty++
				return
			}
			index++
			total++
			enc.Encode(entry{Set: corpusName, File: p.Title, Index: index, Display: display, TeX: tex})
		})
	}
	if err := os.WriteFile(formulasPath, out.Bytes(), 0o644); err != nil {
		return err
	}
	fmt.Printf("%s: %d formulas (%d empty skipped) from %d articles\n", formulasPath, total, empty, len(m.Pages))
	info := fmt.Sprintf("none: the content of <math> tags as written (%s, %d articles)\n", m.revisions(), len(m.Pages))
	return os.WriteFile(converterPath(), []byte(info), 0o644)
}
