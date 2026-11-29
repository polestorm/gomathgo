# Comparison with other converters

`gomathgo` next to four other ways of turning LaTeX math into MathML. Everything here can be
repeated from this repository: the inputs are public, the tool is `tools/compare`, and the raw
result of the published run is [`results/compare.json`](results/compare.json) with a readable
summary in [`results/compare.txt`](results/compare.txt).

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
2. **`wikipedia-physical`**: a held-out corpus built the same way from 434 articles on physical
   sciences. Nothing in `gomathgo` was changed because of it, so it is the fairest of the inputs.
3. **`docx`**: the public formula corpus described in [`coverage.md`](coverage.md): formulas of 79
   public DOCX documents, converted to LaTeX by pandoc. Because pandoc wrote these formulas, pandoc
   reads all of them by construction, and the vocabulary is small. The corpus favours no one among
   the other candidates, but it is an easy corpus.
4. **`own`**: `testdata/corpus/*.tex`, the test corpus of `gomathgo`, one file per formula with the
   leading `%` lines removed. It was written for the command list of `gomathgo`, so **the 100% of
   `gomathgo` on it means nothing**. It is here for two reasons: to show which of these constructs
   the others reject, and to measure time and output size on richer formulas than the DOCX corpus
   has.
5. **`probe`**: eight invalid formulas (an unknown command, a missing argument, a double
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
- **Sizes**: the `gomathgo` command built with `-trimpath -ldflags="-s -w"`, the pandoc executable,
  and the KaTeX and Temml packages (which also need a JavaScript runtime, not counted).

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
cd tools/compare
npm ci --ignore-scripts
go run . -root ../..          # options: -passes 30 -runs 7
```

The tool writes `docs/results/compare.json` and `docs/results/compare.txt`. The JSON holds every
timing sample and, for every formula that at least one candidate rejected, the verdict of each
candidate (the other formulas were converted by all); formulas are identified by document,
position and a hash, as in `coverage.md`.

## Result

Run of 2026-11-29, commit `c2d7bf1`, Apple M4, macOS 27.0.1, Go 1.26.6, Node.js 26.11.1. Every
number below is taken from [`results/compare.txt`](results/compare.txt).

**Noise in this run.** The machine was not idle (load average about 2.4 from other work), and all
candidates were slower than in an earlier, quiet run at commit `a41d9c5`: one pass over the
mathematics corpus took `gomathgo` 48 ms then and 75 ms now, KaTeX 231 ms then and 293 ms now. The
counts and sizes do not depend on load; the times should be read as rough, and the measurement is
to be repeated on an idle machine.

### Held-out hand-written formulas (Wikipedia, physical sciences, 12 990 formulas)

Nothing in `gomathgo` was changed because of this corpus.

| | Converted | Warm pass | Process | Peak memory | Output, 12 576 common formulas |
|---|---|---|---|---|---|
| gomathgo | 12 962 (99.78%) | 41.4 ms | 67.8 ms | 16.7 MB | 4 051 579 B |
| treeblood 0.1.16 | 12 879 (99.15%) | 128.2 ms | 151.5 ms | 17.2 MB | 10 259 216 B |
| KaTeX 0.19.1 | 12 792 (98.48%) | 167.0 ms | 363.8 ms | 83.6 MB | 6 300 480 B |
| Temml 0.14.0 | 12 801 (98.55%) | 224.8 ms | 433.1 ms | 89.9 MB | 4 861 935 B |
| pandoc 3.14 | 12 679 (97.61%) | — | 1203.6 ms | 167.9 MB | 6 105 774 B |

Advantage of `gomathgo`:

| against | Converted formulas | Warm pass | Process | Peak memory | Output size |
|---|---|---|---|---|---|
| treeblood | +0.63 points | +67.7% | +55.3% | +3.2% | +60.5% |
| KaTeX | +1.30 points | +75.2% | +81.4% | +80.0% | +35.7% |
| Temml | +1.23 points | +81.6% | +84.4% | +81.5% | +16.7% |
| pandoc | +2.17 points | — | +94.4% | +90.1% | +33.6% |

With `Options.Strict` `gomathgo` converts 12 904 formulas (99.34%), still above the others. Part
of the lead comes from the Wikipedia shortcuts and from `align` outside display mode, as described
below; treeblood's number includes formulas it accepts without understanding (see "Invalid
formulas").

### Hand-written formulas the library was tuned on (Wikipedia, mathematics, 28 736 formulas)

| | Converted | Warm pass | Process | Peak memory | Output, 27 846 common formulas |
|---|---|---|---|---|---|
| gomathgo | 28 722 (99.95%) | 75.0 ms | 120.3 ms | 24.0 MB | 7 522 275 B |
| treeblood 0.1.16 | 28 713 (99.92%) | 192.8 ms | 241.1 ms | 24.1 MB | 18 190 973 B |
| KaTeX 0.19.1 | 28 486 (99.13%) | 293.4 ms | 544.3 ms | 97.1 MB | 11 550 990 B |
| Temml 0.14.0 | 28 514 (99.23%) | 392.7 ms | 656.2 ms | 104.0 MB | 8 618 112 B |
| pandoc 3.14 | 27 989 (97.40%) | — | 1925.0 ms | 211.9 MB | 11 228 308 B |

Advantage of `gomathgo`:

| against | Converted formulas | Warm pass | Process | Peak memory | Output size |
|---|---|---|---|---|---|
| treeblood | +0.03 points | +61.1% | +50.1% | +0.2% | +58.6% |
| KaTeX | +0.82 points | +74.4% | +77.9% | +75.3% | +34.9% |
| Temml | +0.72 points | +80.9% | +81.7% | +76.9% | +12.7% |
| pandoc | +2.55 points | — | +93.7% | +88.7% | +33.0% |

Read the coverage numbers of both Wikipedia corpora with three things in mind:

- **The mathematics corpus guided the development of `gomathgo`.** Its command list was extended
  according to what failed there (see `coverage.md`), so 99.95% is a result on a corpus the library
  was tuned on. The held-out corpus above is the one to quote.
- **Wikipedia shortcuts.** `\R`, `\Z`, `\N`, `\C`, `\Q`, `\bold`, `\sgn` and similar commands are
  not LaTeX. `gomathgo` accepts them by default; with `Options.Strict` it rejects them and converts
  28 096 formulas of the mathematics corpus (97.77%), which is below KaTeX and Temml, and 12 904 of
  the held-out corpus (99.34%), which is above them. KaTeX and Temml accept some of the shortcuts
  (`\R`, `\N`, `\Z`) and reject others (`\C`, `\Q`).
- **Display mode.** KaTeX and Temml reject `align` in a formula that is not in display mode;
  whether a Wikipedia formula is a display formula is decided here by a heuristic (see
  `coverage.md`).

The list of rejected formulas per candidate is at the end of `results/compare.txt`.

### Public DOCX corpus (1014 formulas)

| | Converted | Warm pass | Process | Startup | Peak memory | Output, 1002 common formulas |
|---|---|---|---|---|---|---|
| gomathgo | 1004 (99.01%) | 2.36 ms | 6.0 ms | 2.7 ms | 11.4 MB | 280 239 B |
| treeblood 0.1.16 | 1011 (99.70%) | 5.14 ms | 9.3 ms | 2.6 ms | 12.6 MB | 714 259 B |
| KaTeX 0.19.1 | 1014 (100%) | 8.95 ms | 111.9 ms | 91.2 ms | 60.1 MB | 444 061 B |
| Temml 0.14.0 | 1014 (100%) | 10.57 ms | 146.6 ms | 123.8 ms | 58.3 MB | 316 661 B |
| pandoc 3.14 | 1014 (100%) | — | 141.9 ms | 36.2 ms | 114.8 MB | 423 041 B |

Advantage of `gomathgo`:

| against | Converted formulas | Warm pass | Process | Peak memory | Output size |
|---|---|---|---|---|---|
| treeblood | −0.69 points | +54.0% | +35.0% | +9.0% | +60.8% |
| KaTeX | −0.99 points | +73.6% | +94.6% | +81.0% | +36.9% |
| Temml | −0.99 points | +77.7% | +95.9% | +80.4% | +11.5% |
| pandoc | −0.99 points | — | +95.8% | +90.0% | +33.8% |

`gomathgo` converts the fewest formulas of the five on this corpus: it rejects ten that contain
characters outside its list (`½`, `²`, `〖`, `⟦` and two others), where the others pass the
character through.

### Test corpus of gomathgo (84 formulas, written for its command list)

| | Converted | Warm pass | Process | Peak memory | Output, 67 common formulas |
|---|---|---|---|---|---|
| gomathgo | 84 (100%, by construction) | 0.37 ms | 3.7 ms | 7.5 MB | 40 954 B |
| treeblood 0.1.16 | 84 (100%) | 1.16 ms | 5.2 ms | 10.4 MB | 82 122 B |
| KaTeX 0.19.1 | 78 (92.86%) | 2.53 ms | 120.0 ms | 55.8 MB | 58 444 B |
| Temml 0.14.0 | 80 (95.24%) | 3.16 ms | 122.6 ms | 54.5 MB | 56 309 B |
| pandoc 3.14 | 68 (80.95%) | — | 47.5 ms | 64.1 MB | 54 446 B |

On an input this small the process time is mostly process start, and differences of a few
milliseconds are within the noise.

### Invalid formulas

| Formula | gomathgo | treeblood | KaTeX | Temml | pandoc |
|---|---|---|---|---|---|
| `\notacommandxyz` | error | accepted | error | error | error |
| `a + \notacommandxyz{b}` | error | accepted | error | error | error |
| `\frac{a}` | error | accepted | error | error | error |
| `x^2^3` | error | accepted | error | error | accepted |
| `\left( x` | error | accepted | error | error | accepted |
| `{x` | error | error | error | error | error |
| `\begin{matrix} a` | error | error | error | error | error |
| `\end{matrix}` | error | error | error | error | error |

### Sizes

| | Bytes |
|---|---|
| `gomathgo` command, stripped | 1 911 650 |
| `katex.min.js` (whole package: 4 045 207) | 273 081 |
| `temml.min.js` (whole package: 2 165 141) | 167 881 |
| pandoc executable | 290 773 248 |

The JavaScript files need a JavaScript runtime; the size of a Go program that links treeblood was
not measured.

## Layout: are the formulas the same size?

Accepting a formula is not the same as laying it out well. `tools/compare -layout` checks one
measurable part of that: the size of the laid-out formula.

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

**Result of 2026-11-29**, commit `0ef86fb`, Chrome 158 ([`results/layout.txt`](results/layout.txt),
flagged formulas in [`results/layout.tsv`](results/layout.tsv)):

| Corpus | Formulas judged | gomathgo within 5% | within 10% | suspects |
|---|---|---|---|---|
| Wikipedia, mathematics | 14 188 | 98.32% | 99.41% | 84 (0.59%) |
| Wikipedia, physical sciences (held out) | 7 615 | 97.90% | 98.38% | 123 (1.62%) |
| test corpus of gomathgo | 39 | 92.31% | 94.87% | 2 |

**What the suspects are.** About a hundred of them were read, with the three results rendered
side by side for a sample. They fall into these groups:

| Group | Who is closer to TeX |
|---|---|
| A formula with `\hat` is lower in `gomathgo` (most suspects): its accent sits closer to the letter | a matter of accent placement; checked by eye in Chrome and WebKit |
| A binary operator without an operand (`a +`, `(\R,+,\cdot)`, `\lvert z+\rangle`) has no space around it in `gomathgo` | `gomathgo` (TeXbook, rule for Bin atoms) |
| `\bigl|`, `\bigr|`, `\big|` have no space around them in `gomathgo` | `gomathgo` (they are Open, Close and Ord atoms) |
| `\underset{…}{\operatorname{argmin}}` in an inline formula: the script is under the name in `gomathgo`, beside it in the references | `gomathgo` (`\underset` always stacks) |
| `\mathop{dt}`: the references stack the two letters | `gomathgo` |

**What it found in gomathgo.** Before the fixes of commit `98233dc` the same comparison, and the
side-by-side pictures made for it, exposed two real defects: accents overlapped the letter in
Chrome or floated above it in WebKit, and the script of `\overset` and `\stackrel` sat far above
an arrow. Both are fixed (ADR 0007, in Polish). The share of suspects went *up* after the fix,
because a well-placed accent makes the formula lower than in the references; this is the kind of
error the size metric cannot tell from a defect, and the reason the suspects were read.

## What is not compared

- The appearance of the layout beyond its size (see "Layout" above).
- Hand-written LaTeX from other sources than Wikipedia (papers, notebooks, Markdown documents).
- MathJax: it is the reference for the planned SVG output, not for MathML.
