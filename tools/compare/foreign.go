package main

// Obcy MathML: ten sam wzór zamieniają na MathML Temml, KaTeX, treeblood i pandoc, a ich wynik
// dostaje mathsvg.FromMathML. Mierzymy, jaką część cudzego MathML nasz skład przyjmuje i z jakim
// błędem odrzuca resztę. To pomiar przyjęcia, nie wyglądu.
// Metoda: docs/methodology.md, rozdział „Foreign MathML”.

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/polestorm/gomathgo/fonts/stixtwo"
	"github.com/polestorm/gomathgo/formula"
	"github.com/polestorm/gomathgo/mathsvg"
)

const foreignReasons = 25

var (
	glyphDetail = regexp.MustCompile(`U\+[0-9A-F]+`)
	entityName  = regexp.MustCompile(`^&[A-Za-z0-9]+;$`)
	countDetail = regexp.MustCompile(`has \d+ children, not \d+`)
)

// reason sprowadza błąd do klasy: kod i szczegół bez liczb, które różnią się między wzorami.
func reason(err error) string {
	var e *mathsvg.Error
	if !errors.As(err, &e) {
		return "other: " + err.Error()
	}
	d := e.Detail
	if e.Code == mathsvg.ErrMissingGlyph {
		d = glyphDetail.FindString(d)
	}
	d = countDetail.ReplaceAllString(d, "has a wrong number of children")
	if e.Code == mathsvg.ErrUnknownEntity && !entityName.MatchString(d) {
		// szczegół cytuje wejście; treści wzorów korpusu nie zapisujemy (ADR 0003)
		d = "(not a name)"
	}
	return string(e.Code) + " " + d
}

func foreign(dir string) error {
	tmp, err := os.MkdirTemp("", "gomathgo-foreign")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	font, err := mathsvg.ParseFont(stixtwo.Data())
	if err != nil {
		return err
	}
	r := &runner{dir: dir}
	if err := r.pandocProbe(); err != nil {
		return err
	}

	var report, tsv strings.Builder
	tsv.WriteString("corpus\tproducer\treason\tformulas\n")
	fmt.Fprintf(&report, "date %s, commit %s, font STIX Two Math\n", output("date", "-u", "+%Y-%m-%d"), output("git", "rev-parse", "--short", "HEAD"))
	fmt.Fprintf(&report, "each distinct formula is converted to MathML by the producer; mathsvg.FromMathML then reads that MathML\n")

	for _, name := range []string{"wikipedia", "wikipedia-level5"} {
		all, err := readList("out/formulas-" + name + ".jsonl")
		if err != nil {
			fmt.Fprintf(os.Stderr, "skipping %s: %v\n", name, err)
			continue
		}
		seen := map[string]bool{}
		var list []entry
		for _, e := range all {
			key := fmt.Sprint(e.Display) + e.TeX
			if !seen[key] {
				seen[key] = true
				list = append(list, e)
			}
		}
		listPath := filepath.Join(tmp, name+".jsonl")
		if err := writeList(listPath, list); err != nil {
			return err
		}
		fmt.Fprintf(&report, "\ncorpus %q: %d distinct formulas\n", name, len(list))

		type producer struct {
			name, version string
			results       []result
		}
		var producers []producer

		own := make([]result, len(list))
		for i, e := range list {
			if out, err := formula.MathML(e.TeX, formula.Options{Display: e.Display}); err == nil {
				own[i] = result{OK: true, Out: string(out)}
			}
		}
		producers = append(producers, producer{"gomathgo", "this commit", own})

		for _, n := range []string{"temml", "katex"} {
			fmt.Fprintf(os.Stderr, "%s: %s\n", name, n)
			res, version, err := emitted(dir, n, listPath)
			if err != nil {
				return err
			}
			for i := range res {
				// KaTeX owija MathML w <span>; bierzemy sam element math
				res[i].Out = mathElement.FindString(res[i].Out)
				res[i].OK = res[i].OK && res[i].Out != ""
			}
			producers = append(producers, producer{n, version, res})
		}

		tb := make([]result, len(list))
		for i, e := range list {
			if out, err := convertTreeblood(e); err == nil {
				tb[i] = result{OK: true, Out: out}
			}
		}
		producers = append(producers, producer{"treeblood", moduleVersion("github.com/wyatt915/treeblood"), tb})

		fmt.Fprintf(os.Stderr, "%s: pandoc\n", name)
		out, _, _, err := child(dir, pandocDoc(r.api, list), "pandoc", "-f", "json", "-t", "html", "--mathml", "--wrap=none")
		if err != nil {
			return err
		}
		parts := strings.Split(string(out), "<p>")[1:]
		if len(parts) != len(list) {
			return fmt.Errorf("pandoc: %d paragraphs for %d formulas", len(parts), len(list))
		}
		pd := make([]result, len(list))
		for i, p := range parts {
			if m := mathElement.FindString(p); m != "" {
				pd[i] = result{OK: true, Out: m}
			}
		}
		producers = append(producers, producer{"pandoc", r.pdver, pd})

		for _, p := range producers {
			converted, typeset := 0, 0
			reasons := map[string]int{}
			for _, res := range p.results {
				if !res.OK {
					continue
				}
				converted++
				if _, err := mathsvg.FromMathML([]byte(res.Out), font); err != nil {
					reasons[reason(err)]++
				} else {
					typeset++
				}
			}
			share := "—"
			if converted > 0 {
				share = fmt.Sprintf("%.2f%%", 100*float64(typeset)/float64(converted))
			}
			fmt.Fprintf(&report, "\n  %s %s: converted %d, typeset by mathsvg %d (%s)\n", p.name, p.version, converted, typeset, share)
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
			for i, k := range keys {
				fmt.Fprintf(&tsv, "%s\t%s\t%s\t%d\n", name, p.name, k, reasons[k])
				if i < foreignReasons {
					fmt.Fprintf(&report, "    %6d  %s\n", reasons[k], k)
				}
			}
			if len(keys) > foreignReasons {
				fmt.Fprintf(&report, "    … %d more reasons in foreign-mathml.tsv\n", len(keys)-foreignReasons)
			}
		}
	}
	if err := os.MkdirAll("docs/results", 0o755); err != nil {
		return err
	}
	if err := os.WriteFile("docs/results/foreign-mathml.txt", []byte(report.String()), 0o644); err != nil {
		return err
	}
	if err := os.WriteFile("docs/results/foreign-mathml.tsv", []byte(tsv.String()), 0o644); err != nil {
		return err
	}
	fmt.Print(report.String())
	return nil
}
