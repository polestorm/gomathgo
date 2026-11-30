package main

// Porównanie obrazów: ten sam MathML rysuje Chrome (ta sama czcionka, z pliku repozytorium) i nasz
// skład (SVG). Oba rysunki stoją na jednej stronie, lewą krawędzią i linią bazową w tym samym
// miejscu swojej komórki; zrzut strony porównujemy piksel po pikselu. Miara: jaka część zaczernionych
// pikseli jednego rysunku ma zaczerniony piksel drugiego w odległości najwyżej inkTolerance pikseli
// (liczone w obie strony, bierzemy mniejszą wartość). W odróżnieniu od pomiaru wymiarów wykrywa to
// glif postawiony w złym miejscu wewnątrz wzoru.
// Metoda: docs/methodology.md, rozdział „SVG images against Chrome”.

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"flag"
	"fmt"
	"image"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"github.com/polestorm/gomathgo/fonts/stixtwo"
	"github.com/polestorm/gomathgo/formula"
	"github.com/polestorm/gomathgo/internal/layout"
	"github.com/polestorm/gomathgo/internal/mathml"
	"github.com/polestorm/gomathgo/internal/opentype"
)

var (
	imagesMode = flag.Bool("images", false, "compare the picture of the SVG with the picture Chrome draws of the same MathML")
	worstPage  = flag.String("worstpage", "", "images: write an HTML page with the formulas that agree least (local inspection only)")
	workers    = flag.Int("workers", 4, "images: Chrome processes at a time")
)

const (
	imgScale     = 2   // pikseli urządzenia na piksel CSS
	cellW        = 640 // szerokość komórki w pikselach CSS
	cellH        = 120 // wysokość komórki; linia bazowa w połowie
	cellPad      = 8
	rowsPerPage  = 60
	inkTolerance = 2   // w pikselach urządzenia: 1 piksel CSS, 0,05 em przy piśmie 20 px
	inkLevel     = 160 // jasność poniżej tej wartości to piksel zaczerniony
)

const imagesHead = `<!doctype html><meta charset="utf-8"><style>
@font-face{font-family:T;src:url(STIX.otf)}
html,body{margin:0;background:#fff}
body{font:20px T;position:relative}
math{font-family:T}
.c{position:absolute;white-space:nowrap;line-height:1}
.b{display:inline-block;width:0;height:0}
</style>`

// Skrypt ustawia każdą komórkę tak, żeby lewa krawędź rysunku i linia bazowa (dół znacznika .b,
// który stoi w tym samym wierszu) wypadły w stałym miejscu komórki.
const imagesScript = `<script>
function place(){document.querySelectorAll(".c").forEach(function(c){
var b=c.querySelector(".b").getBoundingClientRect(),e=c.lastElementChild.getBoundingClientRect(),o=c.getBoundingClientRect();
c.style.left=(+c.dataset.x-(e.left-o.left))+"px";c.style.top=(+c.dataset.y-(b.bottom-o.top))+"px";});
document.body.dataset.done="1";}
document.fonts.load("20px T").then(place,place);
</script>`

type imageRow struct {
	e      entry
	quirk  bool
	mml    string
	svg    string
	score  float64
	fits   bool
	ink    int
	failed bool
}

func imagePage(dir string, id int, rows []*imageRow) (string, error) {
	var page bytes.Buffer
	page.WriteString(imagesHead)
	for i, r := range rows {
		y := i*cellH + cellH/2
		// display="block" zamieniamy na styl wystawiony w wierszu: ten sam skład, a element stoi w wierszu
		m := strings.Replace(r.mml, ` display="block"`, ` display="inline" displaystyle="true"`, 1)
		fmt.Fprintf(&page, `<div class="c" data-x="%d" data-y="%d"><span class="b"></span>%s</div>`, cellPad, y, m)
		fmt.Fprintf(&page, `<div class="c" data-x="%d" data-y="%d"><span class="b"></span>%s</div>`+"\n", cellW+cellPad, y, r.svg)
	}
	page.WriteString(imagesScript)
	path := filepath.Join(dir, fmt.Sprintf("page%d.html", id))
	return path, os.WriteFile(path, page.Bytes(), 0o644)
}

func screenshot(dir string, id int, page string, rows int) (image.Image, error) {
	shot := filepath.Join(dir, fmt.Sprintf("page%d.png", id))
	cmd := exec.Command(*chromePath, "--headless=new", "--disable-gpu", "--no-first-run", "--hide-scrollbars",
		"--user-data-dir="+filepath.Join(dir, fmt.Sprintf("profile%d", id%*workers)),
		fmt.Sprintf("--force-device-scale-factor=%d", imgScale), "--virtual-time-budget=5000",
		fmt.Sprintf("--window-size=%d,%d", 2*cellW, rows*cellH), "--screenshot="+shot, "file://"+page)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("chrome: %w: %s", err, stderr.String())
	}
	fh, err := os.Open(shot)
	if err != nil {
		return nil, err
	}
	defer fh.Close()
	defer os.Remove(shot)
	return png.Decode(fh)
}

// mask: zaczernione piksele komórki; ok mówi, czy rysunek nie dotyka brzegu komórki.
func mask(img image.Image, x0, y0 int) (m []bool, ink int, ok bool) {
	w, h := cellW*imgScale, cellH*imgScale
	m = make([]bool, w*h)
	ok = true
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			r, g, b, _ := img.At(x0+x, y0+y).RGBA()
			if (299*r+587*g+114*b)/1000>>8 < inkLevel {
				m[y*w+x] = true
				ink++
				if x == 0 || y == 0 || x == w-1 || y == h-1 {
					ok = false
				}
			}
		}
	}
	return m, ink, ok
}

// covered: jaka część pikseli a ma piksel b w odległości najwyżej inkTolerance.
func covered(a, b []bool, ink int) float64 {
	if ink == 0 {
		return 1
	}
	w, h := cellW*imgScale, cellH*imgScale
	hit := 0
	for y := 0; y < h; y++ {
	next:
		for x := 0; x < w; x++ {
			if !a[y*w+x] {
				continue
			}
			for dy := -inkTolerance; dy <= inkTolerance; dy++ {
				for dx := -inkTolerance; dx <= inkTolerance; dx++ {
					if yy, xx := y+dy, x+dx; yy >= 0 && yy < h && xx >= 0 && xx < w && b[yy*w+xx] {
						hit++
						continue next
					}
				}
			}
		}
	}
	return float64(hit) / float64(ink)
}

func svgImages() error {
	tmp, err := os.MkdirTemp("", "gomathgo-images")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	if err := os.WriteFile(filepath.Join(tmp, "STIX.otf"), stixtwo.Data(), 0o644); err != nil {
		return err
	}
	chromeVersion := output(*chromePath, "--version")
	if chromeVersion == "" {
		return fmt.Errorf("no Chrome at %s; pass -chrome", *chromePath)
	}
	font, err := opentype.Parse(stixtwo.Data())
	if err != nil {
		return err
	}
	var report, tsv strings.Builder
	tsv.WriteString("corpus\tset\tfile\tindex\tsha256\tgroup\tscore\n")
	fmt.Fprintf(&report, "date %s, commit %s, %s, font STIX Two Math from fonts/stixtwo, %dpx at %d device pixels per pixel\n", output("date", "-u", "+%Y-%m-%d"), output("git", "rev-parse", "--short", "HEAD"), chromeVersion, int(svgPixels), imgScale)
	fmt.Fprintf(&report, "score of a formula: the share of the inked pixels of one picture that have an inked pixel of the other within %d device pixels, the smaller of the two directions;\n", inkTolerance)
	report.WriteString("gomathgo lays the formula out in its comparison mode (as Chrome does: no script forms of glyphs, no italic correction, script sizes shrinking below the second level)\n")

	own, err := ownCorpus()
	if err != nil {
		return err
	}
	inputs := []struct {
		name string
		list []entry
	}{{"own", own}}
	for _, name := range []string{"wikipedia-technology", "wikipedia-level5"} {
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
	var worst []*imageRow
	for _, in := range inputs {
		seen := map[string]bool{}
		var rows []*imageRow
		large := 0
		for _, e := range in.list {
			key := fmt.Sprint(e.Display) + e.TeX
			if seen[key] {
				continue
			}
			seen[key] = true
			out, err := formula.MathML(e.TeX, formula.Options{Display: e.Display})
			if err != nil {
				continue
			}
			tree, err := mathml.Parse(string(out))
			if err != nil {
				continue
			}
			res, err := layout.LayoutWith(tree, font, layout.Options{LikeChrome: true})
			if err != nil {
				continue
			}
			// rysunek musi zmieścić się w komórce z zapasem
			if res.Width*svgPixels > cellW-4*cellPad || res.Height*svgPixels > cellH/2-2*cellPad || res.Depth*svgPixels > cellH/2-2*cellPad {
				large++
				continue
			}
			svg, err := layout.SVG(res, font)
			if err != nil {
				return err
			}
			row := &imageRow{e: e, mml: string(out), svg: string(svg)}
			for _, q := range chromeQuirks {
				if strings.Contains(row.mml, q) {
					row.quirk = true
					break
				}
			}
			rows = append(rows, row)
		}
		pages := (len(rows) + rowsPerPage - 1) / rowsPerPage
		errs := make([]error, pages)
		var wg sync.WaitGroup
		sem := make(chan int, *workers)
		for i := 0; i < *workers; i++ {
			sem <- i
		}
		for p := 0; p < pages; p++ {
			if p%50 == 0 {
				fmt.Fprintf(os.Stderr, "%s: page %d of %d\n", in.name, p, pages)
			}
			slot := <-sem
			wg.Add(1)
			go func(p, slot int) {
				defer wg.Done()
				defer func() { sem <- slot }()
				chunk := rows[p*rowsPerPage : min((p+1)*rowsPerPage, len(rows))]
				dir := filepath.Join(tmp, fmt.Sprint("w", slot))
				if err := os.MkdirAll(dir, 0o755); err != nil {
					errs[p] = err
					return
				}
				os.Link(filepath.Join(tmp, "STIX.otf"), filepath.Join(dir, "STIX.otf"))
				page, err := imagePage(dir, slot, chunk)
				if err != nil {
					errs[p] = err
					return
				}
				img, err := screenshot(dir, slot, page, len(chunk))
				if err != nil {
					errs[p] = err
					return
				}
				if b := img.Bounds(); b.Dx() < 2*cellW*imgScale || b.Dy() < len(chunk)*cellH*imgScale {
					errs[p] = fmt.Errorf("screenshot is %dx%d, expected %dx%d", b.Dx(), b.Dy(), 2*cellW*imgScale, len(chunk)*cellH*imgScale)
					return
				}
				for i, r := range chunk {
					y := i * cellH * imgScale
					a, inkA, okA := mask(img, 0, y)
					b, inkB, okB := mask(img, cellW*imgScale, y)
					r.fits, r.ink = okA && okB, inkA
					if inkA == 0 != (inkB == 0) {
						r.score = 0
						continue
					}
					r.score = min(covered(a, b, inkA), covered(b, a, inkB))
				}
			}(p, slot)
		}
		wg.Wait()
		for _, err := range errs {
			if err != nil {
				return err
			}
		}
		fmt.Fprintf(&report, "\ncorpus %q: %d distinct formulas typeset, %d too large for the cell of %d by %d pixels, %d drawn\n", in.name, len(rows)+large, large, cellW, cellH, len(rows))
		limits := []float64{0.99, 0.95, 0.90, 0.75}
		for _, g := range []struct {
			name  string
			quirk bool
		}{{"formulas without the constructs Chrome lays out differently from the specification", false}, {"formulas with those constructs", true}} {
			n, cut := 0, 0
			at := make([]int, len(limits))
			for _, r := range rows {
				if r.quirk != g.quirk {
					continue
				}
				if !r.fits {
					cut++
					continue
				}
				n++
				for i, l := range limits {
					if r.score >= l {
						at[i]++
					}
				}
			}
			fmt.Fprintf(&report, "  %s: %d compared (%d more touch the edge of the cell in one of the pictures)\n", g.name, n, cut)
			for i, l := range limits {
				fmt.Fprintf(&report, "    score at least %.2f: %s\n", l, pct(at[i], n))
			}
		}
		sort.SliceStable(rows, func(i, j int) bool { return rows[i].score < rows[j].score })
		shown := 0
		for _, r := range rows {
			if !r.fits || r.score >= 0.90 {
				continue
			}
			group := "plain"
			if r.quirk {
				group = "chrome-differs"
			}
			h := sha256.Sum256([]byte(r.e.TeX))
			fmt.Fprintf(&tsv, "%s\t%s\t%s\t%d\t%s\t%s\t%.3f\n", in.name, r.e.Set, r.e.File, r.e.Index, hex.EncodeToString(h[:8]), group, r.score)
			if !r.quirk {
				if shown++; shown <= *showWorst {
					fmt.Printf("%s %.3f  %s\n", in.name, r.score, strings.ReplaceAll(r.e.TeX, "\n", " "))
					worst = append(worst, r)
				}
			}
		}
	}
	if *worstPage != "" {
		var page bytes.Buffer
		page.WriteString(`<!doctype html><meta charset="utf-8"><style>@font-face{font-family:T;src:url(STIX.otf)} body{margin:16px;font:28px T} math{font-family:T} td{padding:6px 24px 6px 0;border-bottom:1px solid #ddd} .n{font:12px monospace;color:#666}</style><table>`)
		for _, r := range worst {
			fmt.Fprintf(&page, "<tr><td>%s</td><td>%s</td><td class=n>%.3f %s</td></tr>\n", r.mml, r.svg, r.score, strings.ReplaceAll(r.e.TeX, "<", "&lt;"))
		}
		if err := os.WriteFile(*worstPage, page.Bytes(), 0o644); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(filepath.Dir(*worstPage), "STIX.otf"), stixtwo.Data(), 0o644); err != nil {
			return err
		}
	}
	fmt.Print(report.String())
	if err := os.WriteFile("docs/results/svg-images.txt", []byte(report.String()), 0o644); err != nil {
		return err
	}
	return os.WriteFile("docs/results/svg-images.tsv", []byte(tsv.String()), 0o644)
}
