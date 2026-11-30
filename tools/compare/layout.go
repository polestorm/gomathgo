package main

// Porównanie składu: ten sam wzór zamieniają gomathgo, Temml i KaTeX, a Chrome bez okna składa
// wszystkie trzy wyniki tą samą czcionką. Mierzymy szerokość i wysokość złożonego wzoru. Gdy Temml
// i KaTeX zgadzają się ze sobą, a gomathgo odbiega od obu, wzór trafia na listę do obejrzenia.
// To pomiar rozmiaru, nie wyglądu: dwa wzory tej samej wielkości mogą wyglądać różnie.
// Metoda: docs/comparison.md, rozdział „Layout”.

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"html"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"github.com/polestorm/gomathgo/formula"
)

var (
	chromePath = flag.String("chrome", "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome", "layout: the Chrome or Chromium executable")
	showWorst  = flag.Int("show", 0, "layout: print the LaTeX source of this many suspect formulas (local inspection only)")
)

const (
	layoutChunk = 1000
	// Próg zgodności dwóch odniesień i próg odchylenia gomathgo, jako ułamek większego wymiaru.
	agreeLimit   = 0.05
	suspectLimit = 0.10
	// Wymiary poniżej 8 px porównujemy z 8 px, żeby jeden piksel na małym znaku nie dawał 20%.
	minExtent = 8.0
)

type box struct{ W, H float64 }

// differ: największa względna różnica szerokości albo wysokości.
func differ(a, b box) float64 {
	d := func(x, y float64) float64 { return math.Abs(x-y) / math.Max(math.Max(x, y), minExtent) }
	return math.Max(d(a.W, b.W), d(a.H, b.H))
}

const layoutHead = `<!doctype html><meta charset="utf-8"><style>
body{font-size:20px;width:4000px;margin:0}
math{font-family:"STIX Two Math"}
.f{display:inline-block}
</style>`

const layoutScript = `<script>
var out=[];document.querySelectorAll(".f").forEach(function(e){var r=e.getBoundingClientRect();
out.push([Math.round(r.width*100)/100,Math.round(r.height*100)/100]);});
document.documentElement.innerHTML="<body><pre id=r>"+JSON.stringify(out)+"</pre></body>";
</script>`

// measurePage składa wzory w Chrome i zwraca ich wymiary w kolejności wejścia.
func measurePage(dir, name string, formulas []string) ([]box, error) {
	var page bytes.Buffer
	page.WriteString(layoutHead)
	for _, f := range formulas {
		page.WriteString(`<div><span class="f">`)
		page.WriteString(f)
		page.WriteString("</span></div>\n")
	}
	page.WriteString(layoutScript)
	path := filepath.Join(dir, name+".html")
	if err := os.WriteFile(path, page.Bytes(), 0o644); err != nil {
		return nil, err
	}
	cmd := exec.Command(*chromePath, "--headless=new", "--disable-gpu", "--no-first-run", "--user-data-dir="+filepath.Join(dir, "profile"), "--dump-dom", "file://"+path)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	dom, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("chrome: %w: %s", err, stderr.String())
	}
	_, rest, ok := bytes.Cut(dom, []byte(`<pre id="r">`))
	if !ok {
		return nil, fmt.Errorf("chrome: no result in the page %s", path)
	}
	data, _, _ := bytes.Cut(rest, []byte("</pre>"))
	var raw [][2]float64
	if err := json.Unmarshal([]byte(html.UnescapeString(string(data))), &raw); err != nil {
		return nil, err
	}
	if len(raw) != len(formulas) {
		return nil, fmt.Errorf("chrome: %d boxes for %d formulas", len(raw), len(formulas))
	}
	boxes := make([]box, len(raw))
	for i, r := range raw {
		boxes[i] = box{r[0], r[1]}
	}
	return boxes, nil
}

func emitted(dir, name, list string) ([]result, string, error) {
	out, _, _, err := child(dir, nil, "node", "run.mjs", name, list, "1", "emit")
	if err != nil {
		return nil, "", err
	}
	var b batch
	if err := json.Unmarshal(out, &b); err != nil {
		return nil, "", err
	}
	return b.Results, b.Version, nil
}

type layoutRow struct {
	e       entry
	g, t, k box
}

func layout(dir string) error {
	tmp, err := os.MkdirTemp("", "gomathgo-layout")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	chromeVersion := output(*chromePath, "--version")
	if chromeVersion == "" {
		return fmt.Errorf("no Chrome at %s; pass -chrome", *chromePath)
	}

	var report strings.Builder
	var tsv strings.Builder
	tsv.WriteString("corpus\tset\tfile\tindex\tsha256\tgomathgo_w\tgomathgo_h\ttemml_w\ttemml_h\tkatex_w\tkatex_h\tverdict\n")
	fmt.Fprintf(&report, "date %s, commit %s, %s, font STIX Two Math, 20px\n", output("date", "-u", "+%Y-%m-%d"), output("git", "rev-parse", "--short", "HEAD"), chromeVersion)
	fmt.Fprintf(&report, "reference agreement: Temml and KaTeX within %.0f%%; suspect: gomathgo more than %.0f%% away from both\n", agreeLimit*100, suspectLimit*100)

	own, err := ownCorpus()
	if err != nil {
		return err
	}
	inputs := []struct {
		name string
		list []entry
	}{{"own", own}}
	for _, name := range []string{"wikipedia", "wikipedia-physical", "wikipedia-technology", "wikipedia-level5"} {
		list, err := readList("out/formulas-" + name + ".jsonl")
		if err != nil {
			fmt.Fprintf(os.Stderr, "skipping %s: %v\n", name, err)
			continue
		}
		inputs = append(inputs, struct {
			name string
			list []entry
		}{name, list})
	}

	for _, in := range inputs {
		// każdy różny wzór raz
		seen := map[string]bool{}
		var list []entry
		for _, e := range in.list {
			key := fmt.Sprint(e.Display) + e.TeX
			if !seen[key] {
				seen[key] = true
				list = append(list, e)
			}
		}
		listPath := filepath.Join(tmp, in.name+".jsonl")
		if err := writeList(listPath, list); err != nil {
			return err
		}
		temml, temmlVersion, err := emitted(dir, "temml", listPath)
		if err != nil {
			return err
		}
		katex, katexVersion, err := emitted(dir, "katex", listPath)
		if err != nil {
			return err
		}
		var rows []layoutRow
		var g, t, k []string
		for i, e := range list {
			out, err := formula.MathML(e.TeX, formula.Options{Display: e.Display})
			if err != nil || !temml[i].OK || !katex[i].OK {
				continue
			}
			rows = append(rows, layoutRow{e: e})
			g = append(g, string(out))
			t = append(t, temml[i].Out)
			k = append(k, katex[i].Out)
		}
		for start := 0; start < len(rows); start += layoutChunk {
			end := min(start+layoutChunk, len(rows))
			fmt.Fprintf(os.Stderr, "%s: %d of %d\n", in.name, start, len(rows))
			for _, engine := range []struct {
				name string
				src  []string
				set  func(r *layoutRow, b box)
			}{
				{"gomathgo", g, func(r *layoutRow, b box) { r.g = b }},
				{"temml", t, func(r *layoutRow, b box) { r.t = b }},
				{"katex", k, func(r *layoutRow, b box) { r.k = b }},
			} {
				boxes, err := measurePage(tmp, engine.name, engine.src[start:end])
				if err != nil {
					return err
				}
				for i, b := range boxes {
					engine.set(&rows[start+i], b)
				}
			}
		}

		var agree, close5, close10, suspects int
		var worst []layoutRow
		for _, r := range rows {
			refs := differ(r.t, r.k) <= agreeLimit
			dt, dk := differ(r.g, r.t), differ(r.g, r.k)
			verdict := "references differ"
			if refs {
				agree++
				switch far := math.Min(dt, dk); {
				case far <= agreeLimit:
					close5++
					close10++
					verdict = "same"
				case far <= suspectLimit:
					close10++
					verdict = "close"
				default:
					suspects++
					verdict = "suspect"
					worst = append(worst, r)
				}
			}
			if verdict == "suspect" || verdict == "close" {
				h := sha256.Sum256([]byte(r.e.TeX))
				fmt.Fprintf(&tsv, "%s\t%s\t%s\t%d\t%s\t%.2f\t%.2f\t%.2f\t%.2f\t%.2f\t%.2f\t%s\n", in.name, r.e.Set, r.e.File, r.e.Index,
					hex.EncodeToString(h[:8]), r.g.W, r.g.H, r.t.W, r.t.H, r.k.W, r.k.H, verdict)
			}
		}
		pct := func(n, of int) string {
			if of == 0 {
				return "—"
			}
			return fmt.Sprintf("%d (%.2f%%)", n, 100*float64(n)/float64(of))
		}
		fmt.Fprintf(&report, "\ncorpus %q: %d distinct formulas, %d converted by gomathgo, Temml %s and KaTeX %s\n", in.name, len(list), len(rows), temmlVersion, katexVersion)
		fmt.Fprintf(&report, "  Temml and KaTeX agree on the size:        %s\n", pct(agree, len(rows)))
		fmt.Fprintf(&report, "  of those, gomathgo within %2.0f%% of them:    %s\n", agreeLimit*100, pct(close5, agree))
		fmt.Fprintf(&report, "  of those, gomathgo within %2.0f%% of them:    %s\n", suspectLimit*100, pct(close10, agree))
		fmt.Fprintf(&report, "  of those, gomathgo further away (suspect): %s\n", pct(suspects, agree))
		sort.SliceStable(worst, func(i, j int) bool {
			return math.Min(differ(worst[i].g, worst[i].t), differ(worst[i].g, worst[i].k)) > math.Min(differ(worst[j].g, worst[j].t), differ(worst[j].g, worst[j].k))
		})
		for i := 0; i < len(worst) && i < *showWorst; i++ {
			r := worst[i]
			fmt.Printf("%s\tg %.0fx%.0f\tt %.0fx%.0f\tk %.0fx%.0f\t%s\n", in.name, r.g.W, r.g.H, r.t.W, r.t.H, r.k.W, r.k.H, strings.ReplaceAll(r.e.TeX, "\n", " "))
		}
	}
	if err := os.MkdirAll("docs/results", 0o755); err != nil {
		return err
	}
	if err := os.WriteFile("docs/results/layout.txt", []byte(report.String()), 0o644); err != nil {
		return err
	}
	if err := os.WriteFile("docs/results/layout.tsv", []byte(tsv.String()), 0o644); err != nil {
		return err
	}
	fmt.Print(report.String())
	return nil
}
