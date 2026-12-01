# gomathgo

Turns mathematical formulas written in a subset of LaTeX into MathML Core, and typesets MathML as SVG with
its own layout engine, in pure Go, written from the specifications. No cgo, no dependencies outside the Go
standard library, no JavaScript runtime, no browser. The output is safe to place in an HTML page as it is, the
same input always gives the same bytes, and a formula the library does not understand is an error with a code
and a position, never a silently damaged formula.

Compared with four other ways of turning LaTeX math into MathML: [treeblood](https://github.com/wyatt915/treeblood)
(a Go library), [KaTeX](https://katex.org) and [Temml](https://temml.org) (JavaScript libraries) and
[pandoc](https://pandoc.org) (a program)[^ref]; corpus and method are linked under the table:

| | gomathgo | treeblood 0.1.16 | KaTeX 0.19.1 | Temml 0.14.0 | pandoc 3.14 |
|---|:---:|:---:|:---:|:---:|:---:|
| Held-out formulas from Wikipedia converted, of 107,241[^held] | 107,113 (99.88%) 🥇 | 107,086 (99.86%) | 106,165 (99.00%) | 106,291 (99.11%) | 104,316 (97.27%) |
| The same with LaTeX and amsmath only[^strict] | 105,173 (98.07%) | — | — | — | — |
| Formulas from Word documents converted, of 1,014[^docx] | 1,004 | 1,011 | 1,014 🥇 | 1,014 🥇 | 1,014 🥇 |
| Invalid formulas reported as an error, of 8[^probe] | 8 🥇 | 3 | 8 🥇 | 8 🥇 | 6 |
| Time, one pass over the 107,241 formulas[^time] | 194 ms 🥇 | 569 ms | 920 ms | 1,098 ms | — |
| Time of a whole process for the same | 317 ms 🥇 | 701 ms | 1,197 ms | 1,407 ms | 6,721 ms |
| Peak memory of that process | 60.8 MB | 60.5 MB 🥇 | 208.2 MB | 235.8 MB | 530.9 MB |
| Size of the output, 103,716 formulas all convert[^bytes] | 29.9 MB 🥇 | 73.0 MB | 45.9 MB | 34.5 MB | 44.6 MB |
| Runs inside a Go program | yes | yes | no, needs a JavaScript runtime | no, needs a JavaScript runtime | no, a separate program |
| Added to a Go program[^size] | 169 kB 🥇 | 612 kB | — | — | — |
| Needed on disk outside a Go program[^disk] | 3.1 MB, the whole command with its font 🥇 | — | 273 kB and Node.js, 114.7 MB | 168 kB and Node.js, 114.7 MB | 291 MB |
| Output | MathML Core; SVG, typeset by its own engine[^svg] | MathML | MathML here; HTML is its main output | MathML | MathML here; many formats |
| License | Apache 2.0 | MIT | MIT | MIT | GPL 2.0 or later |
| GitHub popularity[^pop] | new | 17 stars | 20,559 stars | 364 stars | 47,139 stars |

Where the formulas come from: [The test corpus](#the-test-corpus). How each number was measured and how to
repeat it: [How the comparison was measured](#how-the-comparison-was-measured), in full in
[docs/methodology.md](docs/methodology.md); all tables: [docs/comparison.md](docs/comparison.md); raw results:
[docs/results](docs/results/).

[^ref]: All four are only run, through their documented entry points; gomathgo is written from the
    specifications, not from the source code of other formula engines ([docs/provenance.md](docs/provenance.md)).
[^held]: Formulas of the `<math>` tags of 2,098 articles of the English Wikipedia (the Level 5 lists of vital
    articles on mathematics, physical sciences and technology), as their authors wrote them. Held out: the corpus
    was pinned and measured once, and nothing was added to gomathgo because of what fails on it. "Converted" means
    the candidate returned a result without an error; the quality of the result is not judged. The number of
    treeblood includes formulas it accepts without understanding them (see the row on invalid formulas).
[^strict]: Wikipedia's formula syntax defines shortcuts that are not LaTeX (`\R`, `\N`, `\C`, `\and`, `\sgn` and
    others). gomathgo accepts them by default and rejects them with `Options.Strict`; then it converts fewer
    formulas than KaTeX and Temml, which accept some of the shortcuts. The other candidates have no such switch.
[^docx]: Formulas of 79 public Word documents, converted to LaTeX by pandoc, so pandoc reads all of them by
    construction. gomathgo rejects ten that contain characters outside its list (`½`, `²`, `〖` and others), where
    the others pass the character through.
[^probe]: Eight formulas that are not valid: an unknown command, a missing argument, a double superscript,
    unbalanced delimiters, braces and environments. treeblood accepts five of them, pandoc two.
[^time]: Median of 30 passes in one running process, on one Apple M4 laptop, Go 1.26.6, Node.js 26.11.1; KaTeX
    with `output: "mathml"`. The process row is the median of 7 runs of a process that starts, converts the list
    once and exits, so the JavaScript candidates pay for starting Node.js (about 0.1 s) and pandoc for reading
    and writing a document. Not available as a pass for pandoc, which is only a program. 🥇 marks the best value
    in a row.
[^bytes]: The outputs are not the same thing: KaTeX and pandoc add an annotation with the LaTeX source, Temml
    adds `class` and `style` attributes, gomathgo writes the `xmlns` attribute on every formula.
[^size]: Size of a program that turns standard input into MathML with the library, minus the same program
    without a formula library; `go build -trimpath -ldflags="-s -w"`, macOS arm64.
[^disk]: The `gomathgo` command built the same way; 0.8 MB of it is the font for the SVG output, which a
    program that only writes MathML does not carry (see the row above); `katex.min.js` and `temml.min.js` (the whole packages have
    4.0 MB and 2.2 MB) together with the runtime they were measured with, the `node` executable and the 96
    shared libraries it loads, as installed by Homebrew; the pandoc executable. In a browser, or in a program
    that already runs JavaScript, the runtime is already there and only the script counts.
[^svg]: Package `mathsvg`, on the main branch and not released yet: glyphs as paths, no font needed where the
    SVG is shown. None of the other four produces SVG from a formula by itself (their documentation, checked on
    2026-11-30); the usual way to get it is MathJax under Node.js, which is not measured here. The size of the
    SVG was compared with Chrome's layout of the same MathML: [docs/comparison.md](docs/comparison.md#svg-layout-against-chrome).
[^pop]: Stars on 2026-11-30.

## Why gomathgo

- **Safe by construction**: the output contains only elements and attributes from a fixed list, no attribute
  value comes from the input, and every piece of text from the input is escaped. No scripts, no links, no
  external references; a test checks every output of the corpus against the list, and the library is fuzzed.
- **Honest about what it cannot do**: an unsupported command is an error with a stable code, a line and
  a column. All eight invalid formulas of the probe are reported; nothing is dropped or passed through as text.
- **No macros**: `\def`, `\newcommand` and friends are not supported, so a formula cannot expand without bound.
  One pass over the input, linear time also for hostile input, bounded nesting and input length; the output is
  at most 150 times longer than the input.
- **Deterministic**: the same input gives the same output, byte for byte.
- **Fast and small**: about three to six times faster than the other candidates on the held-out corpus, with the
  smallest output; 169 kB added to a program, no runtime to start.
- **A closed, documented command list**: 658 commands and 16 environments
  ([docs/commands.md](docs/commands.md)), generated from the tables in the code and checked by a test; each has
  a numbered requirement and a file in the test corpus.
- **SVG without a browser**: package `mathsvg` typesets any MathML Core, its own or from another source, by
  the layout algorithms of the MathML Core specification and the OpenType MATH table of the font. The result
  is a self-contained picture that a PDF renderer or any SVG viewer can draw, with the baseline offset for
  placing it in a line of text. Every formula of the five corpora that converts to MathML is typeset.
- **Independent of any Markdown parser.** The library does not import
  [gomdgo](https://github.com/polestorm/gomdgo); a caller connects the two in a few lines.

Where it is weaker: with LaTeX and amsmath only (strict mode) it converts fewer Wikipedia formulas than KaTeX
and Temml, 98.07% against 99.00% and 99.11%, and on formulas taken from Word documents it converts the fewest
of the five. There are no macros, no `\tag` or equation numbering, no `\substack`, no colour models and no
`equation` or `gather` environment. treeblood needs slightly less memory on the large corpus. The MathML
was checked in three browsers with one font, and some constructs render worse in Chrome (see
[Known limitations](#known-limitations)). The SVG output is new: for the two thirds of
the formulas that can be compared with Chrome's layout, its picture coincides with Chrome's for 98.4%; the
other third (stretched delimiters, radicals, large operators) has only a size comparison with MathJax and
reading, and everything was done with one font. Against MathJax, which uses another font, widths agree within 20% of the
typical ratio for 98% of the formulas and heights for 86% to 91%. Of the MathML written by other converters it
typesets 99.9% (pandoc), 99.0% (KaTeX), 88.1% (Temml) and 73.1% (treeblood) of the held-out formulas
([docs/comparison.md](docs/comparison.md#mathml-from-other-converters-typeset-as-svg)); the rest is an error:
`menclose`, arbitrary CSS, lengths in `px` or `pt`, elements inside token elements. gomathgo is new, not released, and
has no users yet.

## Contents

- [Why gomathgo](#why-gomathgo) · [Usage](#usage) · [What is supported](#what-is-supported) ·
  [Known limitations](#known-limitations) · [Status](#status) · [The test corpus](#the-test-corpus) ·
  [How the comparison was measured](#how-the-comparison-was-measured) · [Documentation](#documentation) ·
  [License](#license)
- [All tables](docs/comparison.md): every corpus, time, memory, sizes, layout
- [Supported commands](docs/commands.md)

## Usage

```go
import "github.com/polestorm/gomathgo/formula"

out, err := formula.MathML(`e^{i\pi} + 1 = 0`, formula.Options{})
// <math xmlns="http://www.w3.org/1998/Math/MathML" display="inline"><msup><mi>e</mi>…

out, err = formula.MathML(`\frac{a}{b} + \foo`, formula.Options{Display: true})
var e *formula.Error
if errors.As(err, &e) {
	// e.Code == formula.ErrUnknownCommand, e.Line == 1, e.Column == 15, e.Command == `\foo`
}
```

`Options.Display` selects a displayed formula instead of an inline one. `Options.Strict` accepts LaTeX and
amsmath only; by default the shortcuts of Wikipedia's formula syntax (`\R`, `\N`, `\Z`, `\C`, `\Q`, `\and`,
`\isin`, `\rarr`, `\bold`, `\sgn` and others) are accepted as well, because many people write them. A formula
without shortcuts gives the same output in both modes. No partial output is returned with an error; the caller
decides what to show instead, for example the source of the formula.

SVG, from LaTeX or from MathML of any source:

```go
import (
	"github.com/polestorm/gomathgo/fonts/stixtwo" // STIX Two Math, 839 kB; only programs that import it carry it
	"github.com/polestorm/gomathgo/mathsvg"
)

font, err := mathsvg.ParseFont(stixtwo.Data())
img, err := mathsvg.FromLaTeX(`\sum_{i=1}^n \frac{1}{i^2}`, font, formula.Options{Display: true})
img, err = mathsvg.FromMathML(mathml, font) // one <math> element of MathML Core
// img.SVG is one <svg> element; img.Width, img.Height and img.Depth are in em
```

The SVG contains only paths and rectangles; its size is in em, so it follows the font size of the text
around it, and it carries the offset that puts its baseline on the baseline of the text. What the engine
cannot lay out is a `*mathsvg.Error` with a code and the position of the element.

From the command line:

```sh
go run github.com/polestorm/gomathgo/cmd/gomathgo -display '\int_0^\infty e^{-x^2}\,dx'       # LaTeX to MathML
go run github.com/polestorm/gomathgo/cmd/gomathgo -to svg -display '\frac{a}{b}'              # LaTeX to SVG
go run github.com/polestorm/gomathgo/cmd/gomathgo -from mathml -to svg < formula.mml          # MathML to SVG
```

**With gomdgo (planned).** `gomdgo` hands formulas (`$…$`, `$$…$$`, a fenced `math` block) to a function
supplied by the caller, the same way it hands a `mermaid` block to `gomermaidgo`. The adapter lives in the
caller's module.

## What is supported

Superscripts, subscripts and primes; fractions and binomials; roots; sums, products and integrals with limits;
`\left … \middle … \right` and `\big` delimiters; matrices, `cases`, `aligned`, `split`, `gathered`, `align`,
`alignat` and `array` with rules (`|` and `\hline`); `\over`, `\choose`, `\cfrac`, `\not`, `\xrightarrow`;
accents, braces and arrows over and under; function names and `\operatorname`; Greek letters and several
hundred symbols; math alphabets (`\mathbf`, `\mathbb`, `\mathcal`, …); `\text`; spacing commands; `\phantom`,
`\boxed`, `\overset`, `\underset`, `\prescript`; colour by name (`\color{red}`, `\textcolor{blue}{…}`, 35 xcolor
names); `\cancel`.

The complete, closed list is in [docs/commands.md](docs/commands.md).

The MathML output is MathML Core: browsers lay it out themselves, so no fonts and no layout engine are
needed. The SVG output is for places without a MathML layout engine, PDF first of all: `mathsvg` lays the
formula out itself with a mathematical font (STIX Two Math is bundled in a separate package; any OpenType font
with a MATH table and CFF outlines can be passed).

## Known limitations

- **Arrows that should stretch in Chrome.** Chrome (158, with the STIX Two Math font) does not stretch a right
  or a two-headed arrow, so `\xrightarrow{…}`, `\underrightarrow` and `\overleftrightarrow` have an arrow of
  fixed length there, and the label of `\xrightarrow` sits far from it. Firefox and Safari stretch them.
  `\overrightarrow` stretches in all three.
- **`\widetilde` does not stretch in Chrome**; it does in Firefox and Safari.
- **Accents were chosen for one font.** The characters behind `\hat`, `\tilde`, `\bar` and the others were
  checked with STIX Two Math in Chrome, Firefox and Safari; with another mathematical font their height may
  differ. `\acute` and `\grave` sit slightly high in Safari.
- **Rows of a ruled `array` are taller in Firefox** than in Chrome and Safari.
- **In SVG, `\widetilde` and the right arrows stretch**; the limitations of Chrome above concern the MathML
  output shown by Chrome.
- **`\cancelto` has no arrow**: the value is a superscript of the struck formula.
- **A row break with a length, `\\[2pt]`, is accepted and the length is ignored.** This is the only place where
  something from the input does not reach the output.

## Status

Not released yet: the parser and the MathML output are complete and tested, and the first tagged version
(MathML) will follow a 24-hour fuzzing campaign. The SVG output is on the main branch, typesets the whole
supported subset and is planned for the version after. The API may still change before 1.0. Requires Go 1.22
or newer.

- Requirements: 78 of 78 have a test; every command and environment of the closed list appears in the test
  corpus (87 formulas with expected output).
- Held-out corpora: 99.88% of 107,241 formulas and 100% of 1,498; while it was held out, a third corpus of
  12,990 formulas gave 99.78%. On the corpus the command list was tuned on: 99.96% of 28,736.
- Layout: the size of every formula was compared with Temml and KaTeX in headless Chrome; on the held-out
  corpus gomathgo is within 5% of them for 98.38% of the formulas they agree on, and the flagged formulas of the
  smaller corpora were read ([docs/comparison.md](docs/comparison.md#layout-are-the-formulas-the-same-size)).
- SVG: every formula of the five corpora that converts to MathML is typeset (151,317 formulas). Of the
  distinct formulas of the held-out corpus that can be compared with Chrome's layout of the same MathML,
  99.77% are within 5% of its size and 98.47% within 2%, and the picture coincides with Chrome's within
  0.05 em for 98.42% ([docs/comparison.md](docs/comparison.md#svg-layout-against-chrome)).
- Fuzzing so far: short runs only (4.1 core-hours in all; the longest 15 minutes, 106 million executions, for
  MathML), without a failure left open. A 24-hour wall-clock campaign of all six fuzzers on ten cores started
  on 2026-12-01; every run is listed in [docs/test-log.md](docs/test-log.md).
- A page with the SVG of inline and displayed formulas was turned into PDF by
  [gopdfgo](https://github.com/polestorm/gopdfgo) without a change to it: the formulas sit on the baseline of
  the text and follow its font size. gopdfgo now typesets the `<math>` elements of an HTML page through
  `mathsvg.FromMathML` (on its main branch).
- Not yet done: the end of the 24-hour fuzzing campaign.

## The test corpus

Every formula used in a table can be obtained by anyone ([docs/coverage.md](docs/coverage.md) describes each
corpus, its result and its failures):

- **The library's own corpus** (87 files): [`testdata/corpus`](testdata/corpus/), one formula per file with the
  expected MathML next to it and the requirements it covers. Written for the command list of gomathgo, so its
  100% means nothing in a comparison.
- **Hand-written formulas from Wikipedia** (four corpora, 150,465 formulas): not stored, because the text of
  Wikipedia is under CC BY-SA. The repository keeps a manifest for each corpus with the list page, the revision
  and the SHA-256 of every article ([`testdata/public`](testdata/public/)); `tools/coverage` fetches the pinned
  revisions, checks them and cuts out the formulas. Two corpora are held out (Level 5 lists, 107,241 formulas;
  technology, 1,498); the command list was extended according to the other two (mathematics, 28,736; physical
  sciences, 12,990, held out until its gaps were closed).
- **Formulas from Word documents** (1,014): 79 public DOCX files from six collections, listed with address and
  SHA-256 in [`testdata/public/sources.json`](testdata/public/sources.json), fetched by the same tool and
  converted to LaTeX by pandoc.
- **Invalid formulas** (8): written in `tools/compare`.

## How the comparison was measured

Two tools of the repository; the comparison is a separate module, so that the library itself has no
dependencies:

```sh
go run ./tools/coverage -corpus wikipedia-level5 fetch     # the pinned articles, checked against the manifest
go run ./tools/coverage -corpus wikipedia-level5 extract   # the formulas
go run ./tools/coverage -corpus wikipedia-level5 measure   # coverage of gomathgo
cd tools/compare && npm ci --ignore-scripts
go run . -root ../..                                       # all candidates on all corpora
go run . -root ../.. -layout                               # sizes of the laid-out formulas, needs Chrome
cd ../.. && go run ./tools/svglayout                       # size of the SVG output against Chrome
```

They write the raw results in [docs/results](docs/results/), from which the tables of
[docs/comparison.md](docs/comparison.md) and of this file are taken. Versions, settings, commands, statistics
and known sources of noise are in [docs/methodology.md](docs/methodology.md). In short:

- A formula counts as converted when the candidate returns a result without an error (KaTeX and Temml with
  `throwOnError`, pandoc when its output contains a `<math>` element). The quality of the result is not judged.
- Time of a pass: one process converts the whole list 30 times, median. Time of a process and peak memory: a
  process starts, converts the list once and exits, median of 7 runs. One machine, quiet during the run.
- Output size is counted on the formulas every candidate converts.
- A held-out corpus is pinned and measured once; nothing is added to the library because of it.
- The measurements are dated and name the commit (2026-11-30, `996971c`); they are repeated with the same
  tools when the code, a corpus or a candidate changes, never edited by hand.

What the numbers do not show: whether the MathML is laid out well (only its size was compared, in one browser
with one font), formulas from other sources than Wikipedia and Word, and the cost of the JavaScript candidates
inside a browser, where their runtime is already there.

## Documentation

- [docs/commands.md](docs/commands.md): the closed list of commands and environments.
- [docs/comparison.md](docs/comparison.md), [docs/coverage.md](docs/coverage.md) and
  [docs/methodology.md](docs/methodology.md): all tables, the corpora and how the numbers were made.
- [docs/provenance.md](docs/provenance.md) (in Polish): the specifications the code is written from and the
  clean-room rules.
- [docs/CHANGELOG.md](docs/CHANGELOG.md): releases; tags are signed.
- [docs/test-log.md](docs/test-log.md): every fuzzing run and every corpus run, by release.
- In Polish: [docs/testing.md](docs/testing.md) (tests and dated measurements), [requirements/](requirements/)
  (numbered requirements), [docs/adr/](docs/adr/) (decisions), [docs/roadmap.md](docs/roadmap.md).

## License

Apache 2.0.
