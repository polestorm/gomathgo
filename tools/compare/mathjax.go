package main

// Drugie odniesienie dla składu SVG: ten sam wzór LaTeX składa mathsvg.FromLaTeX (czcionka STIX Two
// Math) i MathJax (wyjście SVG, własna czcionka). Porównujemy szerokość i wysokość całkowitą. Czcionki
// są różne, więc stosunek wymiarów nie jest równy 1: liczymy jego medianę i to, jak daleko od niej
// leżą wzory. Osobno liczymy wzory z konstrukcjami, których nie dało się porównać z Chrome
// (tools/svglayout), bo dla nich to jedyna kontrola wymiarów.
// Metoda: docs/methodology.md, rozdział „SVG layout against MathJax”.

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/polestorm/gomathgo/fonts/stixtwo"
	"github.com/polestorm/gomathgo/formula"
	"github.com/polestorm/gomathgo/mathsvg"
)

// chromeQuirks: ta sama lista co w tools/svglayout (konstrukcje, przy których Chrome odbiega od
// specyfikacji); zmiana tam wymaga zmiany tutaj.
var chromeQuirks = []string{
	`stretchy="true"`, `form="prefix"`, `form="postfix"`, "<msqrt>", "<mroot>",
	"<mi>f</mi>",
	"<msub><mo", "<msup><mo", "<msubsup><mo",
	"<mo>∑", "<mo>∏", "<mo>∫", "<mo>∮", "<mo>⋃", "<mo>⋂", "<mo>⨁", "<mo>⨂",
}

// Wymiary poniżej 0,4 em porównujemy z 0,4 em (jak 8 px przy 20 px w porównaniu z Chrome).
const minEm = 0.4

type mjRow struct {
	e            entry
	quirk        bool
	w, h, mw, mh float64 // nasze i MathJax, w em; h to wysokość razem z głębokością
}

func ratio(a, b float64) float64 { return math.Max(a, minEm) / math.Max(b, minEm) }

func mathjaxLayout(dir string) error {
	tmp, err := os.MkdirTemp("", "gomathgo-mathjax")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	font, err := mathsvg.ParseFont(stixtwo.Data())
	if err != nil {
		return err
	}
	var report, tsv strings.Builder
	tsv.WriteString("corpus\tset\tfile\tindex\tsha256\tgroup\tsvg_w\tsvg_h\tmathjax_w\tmathjax_h\twidth_off\theight_off\n")
	own, err := ownCorpus()
	if err != nil {
		return err
	}
	inputs := []struct {
		name string
		list []entry
	}{{"own", own}}
	for _, name := range []string{"wikipedia", "wikipedia-level5"} {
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
	header := false
	for _, in := range inputs {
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
		fmt.Fprintf(os.Stderr, "%s: MathJax\n", in.name)
		mj, version, err := emitted(dir, "mathjax", listPath)
		if err != nil {
			return err
		}
		if !header {
			header = true
			fmt.Fprintf(&report, "date %s, commit %s, MathJax %s (SVG output, its default font), gomathgo with STIX Two Math\n", output("date", "-u", "+%Y-%m-%d"), output("git", "rev-parse", "--short", "HEAD"), version)
			report.WriteString("for each distinct formula: width and total height (height plus depth) of the SVG of gomathgo divided by those of MathJax, in em;\n")
			report.WriteString("the fonts differ, so the ratios are compared with their median over the corpus (extents below 0.4 em count as 0.4 em)\n")
		}
		var rows []mjRow
		ownOnly, mjOnly := 0, 0
		for i, e := range list {
			img, err := mathsvg.FromLaTeX(e.TeX, font, formula.Options{Display: e.Display})
			switch {
			case err != nil && mj[i].OK:
				mjOnly++
				continue
			case err == nil && !mj[i].OK:
				ownOnly++
				continue
			case err != nil:
				continue
			}
			var mw, mh, md float64
			if _, err := fmt.Sscan(mj[i].Out, &mw, &mh, &md); err != nil {
				return fmt.Errorf("MathJax size %q: %w", mj[i].Out, err)
			}
			out, _ := formula.MathML(e.TeX, formula.Options{Display: e.Display})
			row := mjRow{e: e, w: img.Width, h: img.Height + img.Depth, mw: mw, mh: mh + md}
			for _, q := range chromeQuirks {
				if strings.Contains(string(out), q) {
					row.quirk = true
					break
				}
			}
			rows = append(rows, row)
		}
		fmt.Fprintf(&report, "\ncorpus %q: %d distinct formulas, %d typeset by both (%d only by gomathgo, %d only by MathJax)\n", in.name, len(list), len(rows), ownOnly, mjOnly)
		med := func(pick func(mjRow) float64) float64 {
			v := make([]float64, 0, len(rows))
			for _, r := range rows {
				v = append(v, pick(r))
			}
			return median(v)
		}
		rw := func(r mjRow) float64 { return ratio(r.w, r.mw) }
		rh := func(r mjRow) float64 { return ratio(r.h, r.mh) }
		mwid, mhei := med(rw), med(rh)
		fmt.Fprintf(&report, "  median ratio gomathgo / MathJax: width %.3f, height %.3f\n", mwid, mhei)
		off := func(r mjRow) (float64, float64) { return math.Abs(rw(r)/mwid - 1), math.Abs(rh(r)/mhei - 1) }
		for _, g := range []struct {
			name  string
			quirk bool
		}{{"formulas compared with Chrome too", false}, {"formulas with the constructs not comparable with Chrome", true}} {
			var n int
			limits := []float64{0.05, 0.10, 0.20}
			within := make([][2]int, len(limits))
			both := make([]int, len(limits))
			for _, r := range rows {
				if r.quirk != g.quirk {
					continue
				}
				n++
				ow, oh := off(r)
				for i, l := range limits {
					if ow <= l {
						within[i][0]++
					}
					if oh <= l {
						within[i][1]++
					}
					if ow <= l && oh <= l {
						both[i]++
					}
				}
			}
			fmt.Fprintf(&report, "  %s: %d\n", g.name, n)
			if n == 0 {
				continue
			}
			for i, l := range limits {
				p := func(k int) string { return fmt.Sprintf("%d (%.2f%%)", k, 100*float64(k)/float64(n)) }
				fmt.Fprintf(&report, "    within %2.0f%% of the median ratio: width %s, height %s, both %s\n", l*100, p(within[i][0]), p(within[i][1]), p(both[i]))
			}
		}
		sort.SliceStable(rows, func(i, j int) bool {
			a1, a2 := off(rows[i])
			b1, b2 := off(rows[j])
			return math.Max(a1, a2) > math.Max(b1, b2)
		})
		for i, r := range rows {
			ow, oh := off(r)
			if math.Max(ow, oh) <= 0.20 {
				break
			}
			group := "chrome"
			if r.quirk {
				group = "mathjax-only"
			}
			h := sha256.Sum256([]byte(r.e.TeX))
			fmt.Fprintf(&tsv, "%s\t%s\t%s\t%d\t%s\t%s\t%.3f\t%.3f\t%.3f\t%.3f\t%.3f\t%.3f\n", in.name, r.e.Set, r.e.File, r.e.Index, hex.EncodeToString(h[:8]), group, r.w, r.h, r.mw, r.mh, ow, oh)
			if i < *showWorst {
				fmt.Printf("%s\tours %.2fx%.2f\tmathjax %.2fx%.2f\t%s\n", in.name, r.w, r.h, r.mw, r.mh, strings.ReplaceAll(r.e.TeX, "\n", " "))
			}
		}
	}
	if err := os.WriteFile("docs/results/svg-mathjax.txt", []byte(report.String()), 0o644); err != nil {
		return err
	}
	if err := os.WriteFile("docs/results/svg-mathjax.tsv", []byte(tsv.String()), 0o644); err != nil {
		return err
	}
	fmt.Print(report.String())
	return nil
}
