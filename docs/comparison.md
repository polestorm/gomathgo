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
2. **`docx`**: the public formula corpus described in [`coverage.md`](coverage.md): formulas of 79
   public DOCX documents, converted to LaTeX by pandoc. Because pandoc wrote these formulas, pandoc
   reads all of them by construction, and the vocabulary is small. The corpus favours no one among
   the other candidates, but it is an easy corpus.
3. **`own`**: `testdata/corpus/*.tex`, the test corpus of `gomathgo`, one file per formula with the
   leading `%` lines removed. It was written for the command list of `gomathgo`, so **the 100% of
   `gomathgo` on it means nothing**. It is here for two reasons: to show which of these constructs
   the others reject, and to measure time and output size on richer formulas than the DOCX corpus
   has.
4. **`probe`**: eight invalid formulas (an unknown command, a missing argument, a double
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
cd tools/compare
npm ci --ignore-scripts
go run . -root ../..          # options: -passes 30 -runs 7
```

The tool writes `docs/results/compare.json` and `docs/results/compare.txt`. The JSON holds every
timing sample and, for every formula that at least one candidate rejected, the verdict of each
candidate (the other formulas were converted by all); formulas are identified by document,
position and a hash, as in `coverage.md`.

## Result

Run of 2026-11-29, commit `a41d9c5`, Apple M4, macOS 27.0.1, Go 1.26.6, Node.js 26.11.1. Every
number below is taken from [`results/compare.txt`](results/compare.txt).

### Hand-written formulas (Wikipedia, 28 736 formulas)

| | Converted | Warm pass | Process | Peak memory | Output, 27 846 common formulas |
|---|---|---|---|---|---|
| gomathgo | 28 722 (99.95%) | 47.9 ms | 81.1 ms | 22.6 MB | 7 533 626 B |
| treeblood 0.1.16 | 28 713 (99.92%) | 144.7 ms | 181.2 ms | 22.6 MB | 18 190 973 B |
| KaTeX 0.19.1 | 28 486 (99.13%) | 231.3 ms | 396.1 ms | 97.4 MB | 11 550 990 B |
| Temml 0.14.0 | 28 514 (99.23%) | 275.2 ms | 454.8 ms | 103.8 MB | 8 618 112 B |
| pandoc 3.14 | 27 989 (97.40%) | — | 1615.6 ms | 211.9 MB | 11 228 308 B |

Advantage of `gomathgo`:

| against | Converted formulas | Warm pass | Process | Peak memory | Output size |
|---|---|---|---|---|---|
| treeblood | +0.03 points | +66.9% | +55.3% | +0.3% | +58.6% |
| KaTeX | +0.82 points | +79.3% | +79.5% | +76.8% | +34.8% |
| Temml | +0.72 points | +82.6% | +82.2% | +78.2% | +12.6% |
| pandoc | +2.55 points | — | +95.0% | +89.3% | +32.9% |

Read these coverage numbers with three things in mind:

- **This corpus guided the development of `gomathgo`.** Its command list was extended according to
  what failed here (see `coverage.md`), so 99.95% is a result on a corpus the library was tuned
  on, not a prediction for other hand-written LaTeX. The other candidates were not tuned on it.
- **Wikipedia shortcuts.** `\R`, `\Z`, `\N`, `\C`, `\Q`, `\bold`, `\sgn` and similar commands are
  not LaTeX. `gomathgo` accepts them by default; with `Options.Strict` it rejects them and converts
  28 096 formulas (97.77%, [`results/coverage-wikipedia-strict.txt`](results/coverage-wikipedia-strict.txt)),
  which is below KaTeX and Temml. KaTeX and Temml accept some of the shortcuts (`\R`, `\N`, `\Z`)
  and reject others (`\C`, `\Q`).
- **Display mode.** KaTeX and Temml reject `align` in a formula that is not in display mode (68
  formulas); whether a Wikipedia formula is a display formula is decided here by a heuristic
  (see `coverage.md`).

What `gomathgo` still rejects (14 formulas): `\varinjlim` and `\varprojlim`, `\cancel`, a row gap
that is not a length, `cases` with three columns. The list of rejected formulas per candidate is
at the end of `results/compare.txt`.

### Public DOCX corpus (1014 formulas)

| | Converted | Warm pass | Process | Startup | Peak memory | Output, 1002 common formulas |
|---|---|---|---|---|---|---|
| gomathgo | 1004 (99.01%) | 2.24 ms | 6.3 ms | 2.9 ms | 11.3 MB | 280 221 B |
| treeblood 0.1.16 | 1011 (99.70%) | 5.45 ms | 10.1 ms | 3.0 ms | 12.3 MB | 714 259 B |
| KaTeX 0.19.1 | 1014 (100%) | 9.56 ms | 117.1 ms | 92.8 ms | 60.0 MB | 444 061 B |
| Temml 0.14.0 | 1014 (100%) | 9.52 ms | 114.5 ms | 92.5 ms | 58.3 MB | 316 661 B |
| pandoc 3.14 | 1014 (100%) | — | 102.9 ms | 29.1 ms | 114.8 MB | 423 041 B |

Advantage of `gomathgo`:

| against | Converted formulas | Warm pass | Process | Peak memory | Output size |
|---|---|---|---|---|---|
| treeblood | −0.69 points | +58.9% | +37.2% | +8.1% | +60.8% |
| KaTeX | −0.99 points | +76.6% | +94.6% | +81.2% | +36.9% |
| Temml | −0.99 points | +76.5% | +94.5% | +80.6% | +11.5% |
| pandoc | −0.99 points | — | +93.8% | +90.1% | +33.8% |

`gomathgo` converts the fewest formulas of the five on this corpus: it rejects ten that contain
characters outside its list (`½`, `²`, `〖`, `⟦` and two others), where the others pass the
character through.

### Test corpus of gomathgo (84 formulas, written for its command list)

| | Converted | Warm pass | Process | Peak memory | Output, 67 common formulas |
|---|---|---|---|---|---|
| gomathgo | 84 (100%, by construction) | 0.33 ms | 3.6 ms | 7.5 MB | 40 977 B |
| treeblood 0.1.16 | 84 (100%) | 1.01 ms | 4.4 ms | 10.3 MB | 82 122 B |
| KaTeX 0.19.1 | 78 (92.86%) | 2.15 ms | 103.0 ms | 55.8 MB | 58 444 B |
| Temml 0.14.0 | 80 (95.24%) | 2.70 ms | 104.4 ms | 54.6 MB | 56 309 B |
| pandoc 3.14 | 68 (80.95%) | — | 41.9 ms | 64.1 MB | 54 446 B |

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
| `gomathgo` command, stripped | 1 911 634 |
| `katex.min.js` (whole package: 4 045 207) | 273 081 |
| `temml.min.js` (whole package: 2 165 141) | 167 881 |
| pandoc executable | 290 773 248 |

The JavaScript files need a JavaScript runtime; the size of a Go program that links treeblood was
not measured.

## What is not compared

- The quality of the layout. No candidate's MathML was rendered and judged here.
- Hand-written LaTeX from other sources than Wikipedia (papers, notebooks, Markdown documents).
- MathJax: it is the reference for the planned SVG output, not for MathML.
