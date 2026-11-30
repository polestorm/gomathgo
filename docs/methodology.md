# Methodology

How the numbers in the [README](../README.md) and in [comparison.md](comparison.md) were measured,
and how to repeat them. Everything can be repeated from this repository: the inputs are public
(manifests with the address, pinned revision and SHA-256 of every file, described in
[coverage.md](coverage.md)), the tools are `tools/coverage` and `tools/compare`, and the raw results
are in [`results/`](results/).

## Candidates

| Candidate | Version | What it is | How it is called |
|---|---|---|---|
| gomathgo | this repository | Go library, no dependencies | `formula.MathML(tex, formula.Options{Display: …})`, default options (Wikipedia shortcuts accepted) |
| [treeblood](https://github.com/wyatt915/treeblood) | 0.1.16 | Go library, no dependencies | `treeblood.DisplayStyle(tex, nil)` or `treeblood.InlineStyle(tex, nil)` |
| [KaTeX](https://katex.org) | 0.19.1 | JavaScript library | `katex.renderToString(tex, {displayMode, output: "mathml", throwOnError: true, strict: "ignore"})` |
| [Temml](https://temml.org) | 0.14.0 | JavaScript library | `temml.renderToString(tex, {displayMode, throwOnError: true})` |
| [pandoc](https://pandoc.org) | 3.14 | program (texmath inside) | `pandoc -f json -t html --mathml --wrap=none`, one paragraph per formula |

The versions of KaTeX and Temml are pinned in `tools/compare/package-lock.json`, the version of
treeblood in `tools/compare/go.mod`. Pandoc and Node.js come from the system; the result file
records their versions. All four are used as black boxes through their documented entry points.

## Inputs

1. **`wikipedia`**: hand-written LaTeX, the second corpus described in
   [`coverage.md`](coverage.md): 28 736 formulas from the `<math>` tags of 276 Wikipedia articles
   at pinned revisions. Wikipedia formulas are written for its own converter, which defines a few
   shortcuts that are not LaTeX (`\R`, `\N`, `\Z` and others); candidates differ in whether they
   accept them.
2. **`wikipedia-physical`**: built the same way from 434 articles on physical sciences. It was
   held out until 2026-11-30; its first, held-out result is quoted next to today's.
3. **`wikipedia-technology`**: a held-out corpus, built the same way from 102 articles on
   technology (1498 formulas). Nothing in `gomathgo` was changed because of it; it is the smallest
   of the Wikipedia inputs.
4. **`wikipedia-level5`**: the large held-out corpus, built the same way from 2098 articles of
   seven Level 5 lists (107 241 formulas). Nothing in `gomathgo` was changed because of it, so it
   is the fairest of the inputs and the one to quote.
5. **`docx`**: the public formula corpus described in [`coverage.md`](coverage.md): formulas of 79
   public DOCX documents, converted to LaTeX by pandoc. Because pandoc wrote these formulas, pandoc
   reads all of them by construction, and the vocabulary is small. The corpus favours no one among
   the other candidates, but it is an easy corpus.
6. **`own`**: `testdata/corpus/*.tex`, the test corpus of `gomathgo`, one file per formula with the
   leading `%` lines removed. It was written for the command list of `gomathgo`, so **the 100% of
   `gomathgo` on it means nothing**. It is here for two reasons: to show which of these constructs
   the others reject, and to measure time and output size on richer formulas than the DOCX corpus
   has.
7. **`probe`**: eight invalid formulas (an unknown command, a missing argument, a double
   superscript, unbalanced delimiters and environments). It shows whether a candidate reports an
   error at all; see "Reading the coverage numbers" below.

## What is measured

- **Converted**: the number of formulas the candidate accepts. KaTeX and Temml: no exception with
  `throwOnError: true`. treeblood: no error returned and no panic. Pandoc: the paragraph of the
  formula contains a `<math>` element (a formula pandoc cannot convert is left in the output as TeX
  source). gomathgo: no error returned. The quality of the MathML is **not** judged.
- **Warm pass**: one process converts the whole list 30 times; the number is the median time of
  one pass. This is the cost of a formula inside a long-running program. Not available for pandoc,
  which is only a program.
- **Process**: wall time of a process that starts, converts the list once and exits; median of 7
  runs. **Startup** is the same with an empty list.
- **Peak memory**: maximum resident set size of that process (from `getrusage`), median of 7 runs.
- **Bytes (common)**: total size of the output for the formulas every candidate converted, as each
  candidate emits it with the options above.
- **Sizes**: what each candidate needs on disk. For the two Go libraries, the size they add to a Go
  program: a program that turns standard input into MathML with the library, minus the same program
  without one (`tools/compare/sizeprobe`, built with `-trimpath -ldflags="-s -w"`). For KaTeX and
  Temml, the minified script and the whole package, and separately the JavaScript runtime they were
  run with: the `node` executable plus every shared library it loads outside the system (read with
  `otool -L` on macOS, `ldd` on Linux). For pandoc, the executable counted the same way. Also the
  whole `gomathgo` command.

Advantage is `(reference − gomathgo) / reference × 100%`; a negative number means `gomathgo` is
worse.

## Fairness notes

- **The outputs are not the same thing.** KaTeX wraps the MathML in a `<span>` and adds an
  `<annotation>` with the LaTeX source; Temml adds `class` and `style` attributes; pandoc adds an
  annotation as well. `gomathgo` writes the `xmlns` attribute on every formula. Size differences
  partly reflect these choices, not only the encoding of the formula.
- **The JavaScript candidates pay for their runtime** in process time and memory (Node.js starts in
  about 0.1 s and uses tens of megabytes before any formula is read). In a browser, or in a
  program that already runs JavaScript, that cost is not theirs. The warm pass is the fairer
  number for them.
- **Pandoc does more work than the others**: it reads a JSON document and writes HTML. Its startup
  time is listed so that it can be subtracted.
- **One machine, one run of the tool.** Times on other hardware will differ; ratios between Go and
  JavaScript depend on the versions of both runtimes.
- The measurement ran on a machine that was otherwise idle; the tool does not pin processes to
  cores.

## Reading the coverage numbers

A converter that accepts anything converts everything. The `probe` input shows the difference:
`gomathgo`, KaTeX and Temml report an error for all eight invalid formulas; pandoc accepts two of
them; treeblood accepts five, including an unknown command. A "converted" share is comparable
only between candidates that reject what they do not understand.

## Commands

Requirements: Go 1.23 or newer for the tool (the library itself needs 1.22), Node.js with npm,
pandoc.

```sh
go run ./tools/coverage fetch
go run ./tools/coverage extract
go run ./tools/coverage -corpus wikipedia fetch
go run ./tools/coverage -corpus wikipedia extract
go run ./tools/coverage -corpus wikipedia-physical fetch
go run ./tools/coverage -corpus wikipedia-physical extract
go run ./tools/coverage -corpus wikipedia-technology fetch
go run ./tools/coverage -corpus wikipedia-technology extract
go run ./tools/coverage -corpus wikipedia-level5 fetch
go run ./tools/coverage -corpus wikipedia-level5 extract
cd tools/compare
npm ci --ignore-scripts
go run . -root ../..          # options: -passes 30 -runs 7
```

The tool writes `docs/results/compare.json` and `docs/results/compare.txt`. The JSON holds every
timing sample and, for every formula that at least one candidate rejected, the verdict of each
candidate (the other formulas were converted by all); formulas are identified by document,
position and a hash, as in `coverage.md`.

The coverage numbers of `gomathgo` alone (default and strict mode) are written by
`go run ./tools/coverage [-corpus name] [-strict] measure` into `results/coverage*.txt` and `.tsv`.

## Layout comparison

**Method.** Every distinct formula of a corpus that `gomathgo`, Temml and KaTeX all convert is
laid out by headless Chrome three times, once from each converter's MathML, on pages with the
same font (`STIX Two Math`, 20 px). The tool records the width and height of each formula. Two
sizes "agree" when both dimensions differ by at most 5% (dimensions below 8 px are compared as
8 px). Only formulas on which Temml and KaTeX agree with each other are judged; among those, a
formula is a *suspect* when the `gomathgo` size is more than 10% away from both.

```sh
cd tools/compare
go run . -root ../.. -layout            # needs Chrome; -chrome sets the path
go run . -root ../.. -layout -show 40   # also print the LaTeX of 40 suspects per corpus
```

**Limits of the method.** It compares sizes, not appearance: a misplaced accent of the right size
passes, and a correct formula of a different size is flagged. KaTeX's MathML is meant to accompany
its HTML output and is not tuned for display on its own, so the pair of references agrees on only
about 80% of the formulas. Pages are rendered without the references' own style sheets. One
engine, one font.

## SVG layout

The SVG output (package `mathsvg`) is laid out by `gomathgo` itself, so its quality has to be
measured, not assumed. `tools/svglayout` compares the size of every distinct formula of every
corpus in two forms:

- laid out by the engine of `gomathgo` with the bundled STIX Two Math font: width and height in
  em, multiplied by 20;
- the same MathML (the output of `formula.MathML`) laid out by headless Chrome at 20 px with the
  same font; the tool reads the bounding box of the `<math>` element.

The font and the MathML are the same on both sides, so a difference comes from the layout rules.
The difference of a formula is the larger relative difference of width and height (extents below
8 px count as 8 px). Results: [`results/svg-layout.txt`](results/svg-layout.txt); the formulas more
than 5% away, among those counted as comparable (see below), are listed in
[`results/svg-layout.tsv`](results/svg-layout.tsv) by document, position and hash.

```sh
go run ./tools/svglayout            # needs Chrome (-chrome sets the path) and the corpora in out/
go run ./tools/svglayout -show 40   # also print the LaTeX of the 40 formulas furthest away per corpus
```

The tool is in the main module, not in `tools/compare`, because it uses a comparison mode of the
engine that the public API does not have. The mode does what Chrome 158 does where the normal output
differs: no script forms of glyphs (the `ssty` feature of the font, which Firefox applies and Chrome
does not); no italic correction, neither at the end of the formula nor between a slanted letter and
what follows nor before a superscript (the specification asks for it; in Chrome the 2 of `V^2`
touches the V); script sizes that keep shrinking by 0.71 a level below the second level (CSS
`math-depth`; `gomathgo`, like TeX, stops at the second level); and no tolerance for a stretched
delimiter (`gomathgo` applies TeX's, see "SVG layout against MathJax"). The SVG that `mathsvg`
returns differs from the measured one in these points.

**Chrome is a reference, not the truth.** Reading the formulas furthest away showed constructs
that Chrome 158 lays out differently from the MathML Core specification. The report counts the
formulas without any of them separately ("comparable"), and that is the number to read:

| Construct | What Chrome does |
|---|---|
| a stretched delimiter, a radical sign, a large operator | the box is wider than the glyph that is drawn (the specification gives the width of the glyph) |
| the italic letter f | its height is taken from the upright f, which has no descender |
| an operator with a subscript or a superscript (`\sim_P`) | no operator spacing around it (the specification gives an embellished operator the spacing of its core) |
| stretched right arrows (`\xrightarrow`) | not stretched: the font gives the head of the right arrow a zero connector, which makes the assembly invalid by the specification; `gomathgo` uses the assembly anyway |

Differences that remain among the comparable formulas and are not defects of `gomathgo`, as far
as they were read: Chrome treats an operator after a leading space as infix where the specification
says prefix, gives a relation that stands alone in a table cell no spacing, and gives a formula that
starts with a subscript (`_i`) a smaller box.

**Limits of the method.** It compares sizes, not appearance, in one browser with one font. A
formula of the right size can still be laid out badly inside; that is what the comparison of pictures
below is for. Firefox
is not measured, because it cannot print the page geometry in headless mode.

## SVG images against Chrome

Sizes can agree while a glyph inside the formula stands in the wrong place, so the pictures are
compared too:

    go run ./tools/svglayout -images

For the test corpus of gomathgo and the two held-out corpora (technology, Level 5), every distinct
formula is converted to MathML; Chrome draws that MathML and, next to it on the same page, the SVG
gomathgo makes of it, both with the font file of `fonts/stixtwo` at 20 px. A script on the page moves
both so that their left edge and their baseline are at the same place of their cell (640 by 120 px;
formulas that do not fit are counted and left out). Headless Chrome takes a screenshot at 2 device
pixels per pixel, 60 formulas a page. In each picture a pixel darker than 160 of 255 is ink. The score
of a formula is the share of the ink pixels of one picture that have an ink pixel of the other within
2 device pixels (0.05 em), the smaller of the two directions; 1 means the pictures coincide within
that tolerance. The report ([`results/svg-images.txt`](results/svg-images.txt)) gives the share of
formulas with a score of at least 0.99, 0.95, 0.90 and 0.75, separately for the formulas with the
constructs Chrome lays out differently from the specification; formulas below 0.90 are listed by hash
in [`results/svg-images.tsv`](results/svg-images.tsv).

As in the size comparison, gomathgo lays the formula out in a comparison mode that mirrors what
Chrome 158 does and the normal output does not: no script forms of glyphs, no italic correction
(at the end of the formula, inside a row and before a superscript), and script sizes that keep
shrinking below the second level. The comparison therefore checks the engine, not these choices; the
normal output differs from Chrome in exactly these points, and they are listed in
`docs/adr/0010-stage-b-svg-plan.md`.

## SVG layout against MathJax

A second reference for the SVG output, for the formulas that cannot be compared with Chrome:

    cd tools/compare
    npm ci --ignore-scripts
    go run . -root ../.. -mathjax

For the test corpus of gomathgo, the mathematics corpus and the held-out Level 5 corpus, every
distinct formula is typeset by `mathsvg.FromLaTeX` (STIX Two Math) and by MathJax 4.1.3 (`input/tex`,
`output/svg`, its default font; inline line breaking off, so that a formula is one SVG; the
`noundefined` package off, so that an unknown command is an error and not red text). The size of the
MathJax SVG is read from its `viewBox`. For formulas both typeset, the report
([`results/svg-mathjax.txt`](results/svg-mathjax.txt)) gives the ratio gomathgo / MathJax of the width
and of the total height. The two use different fonts, so the ratio is not expected to be 1: the report
gives its median and the share of formulas whose ratio is within 5%, 10% and 20% of the median,
separately for the formulas that were compared with Chrome too and for those with the constructs Chrome
lays out differently. Formulas further than 20% away are listed, by hash, in
[`results/svg-mathjax.tsv`](results/svg-mathjax.tsv).

This is a coarse check: two engines with different fonts, different font constants (STIX Two Math
places inline fractions higher than the font of MathJax) and different rules where TeX and MathML Core
differ (MathML Core puts operator spacing around a relation that stands alone) agree on size only
roughly. Its use is to find formulas that are far off and read them.

## Foreign MathML

`mathsvg.FromMathML` is meant to typeset MathML from any source, so `tools/compare -foreign` measures
how much of the MathML written by the other converters it accepts:

    cd tools/compare
    go run . -root ../.. -foreign

For the mathematics corpus and the held-out Level 5 corpus, every distinct formula is converted to
MathML by gomathgo, Temml, KaTeX (`output: "mathml"`), treeblood and pandoc (`--mathml`), with the
versions and settings of the main comparison. Each `<math>` element a producer returned is given to
`mathsvg.FromMathML` with the bundled font. The report
([`results/foreign-mathml.txt`](results/foreign-mathml.txt)) gives, per producer, the number of formulas
converted, the number typeset and the reasons for the rest, by error code and detail; the full list of
reasons is [`results/foreign-mathml.tsv`](results/foreign-mathml.tsv). Details that would quote a formula
are replaced by a fixed text.

treeblood writes the attributes of an element in a varying order, so which of two unsupported
attributes is reported for a formula differs between runs; the totals do not.

This measures acceptance only. It does not say that the typeset formula looks like the producer meant:
gomathgo ignores `class`, so MathML that relies on the producer's own stylesheet (Temml) is laid out as
a browser without that stylesheet would lay it out. The gaps of gomathgo are closed by the mathematics
corpus only; the Level 5 corpus is the control.

## Statistics, noise and dates

- Times are medians: of 30 warm passes in one process, and of 7 process runs. Counts and output
  sizes do not depend on load; times do. The published run was made on a quiet machine (load
  average about 2, no fuzzing or other measurement in the background); a run on a busy machine gave
  times 30–50% higher for every candidate with similar ratios.
- One machine (Apple M4, macOS), one version of Go and of Node.js; the result file records them.
- A held-out corpus is pinned, measured once, and nothing is added to `gomathgo` because of what
  fails on it. A corpus that was used to extend the command list is marked as tuned on.
- Every result is dated and names the commit. When the code, a corpus or a candidate changes, the
  measurement is repeated with the same tools; numbers are not edited by hand.
- No private data: every input is public, and the measurement needs nothing outside this
  repository, Go, Node.js with npm, pandoc and, for the layout comparison, Chrome.
