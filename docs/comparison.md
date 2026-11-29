# Comparison with other converters

`gomathgo` next to four other ways of turning LaTeX math into MathML. Everything here can be
repeated from this repository: the inputs are public, the tool is `tools/compare`, and the raw
result of the published run is [`results/compare.json`](results/compare.json) with a readable
summary in [`results/compare.txt`](results/compare.txt).

## Candidates

| Candidate | Version | What it is | How it is called |
|---|---|---|---|
| gomathgo | this repository | Go library, no dependencies | `formula.MathML(tex, formula.Options{Display: …})` |
| [treeblood](https://github.com/wyatt915/treeblood) | 0.1.16 | Go library, no dependencies | `treeblood.DisplayStyle(tex, nil)` or `treeblood.InlineStyle(tex, nil)` |
| [KaTeX](https://katex.org) | 0.19.1 | JavaScript library | `katex.renderToString(tex, {displayMode, output: "mathml", throwOnError: true, strict: "ignore"})` |
| [Temml](https://temml.org) | 0.14.0 | JavaScript library | `temml.renderToString(tex, {displayMode, throwOnError: true})` |
| [pandoc](https://pandoc.org) | 3.14 | program (texmath inside) | `pandoc -f json -t html --mathml --wrap=none`, one paragraph per formula |

The versions of KaTeX and Temml are pinned in `tools/compare/package-lock.json`, the version of
treeblood in `tools/compare/go.mod`. Pandoc and Node.js come from the system; the result file
records their versions. All four are used as black boxes through their documented entry points.

## Inputs

1. **`docx`**: the public formula corpus described in [`coverage.md`](coverage.md): formulas of 79
   public DOCX documents, converted to LaTeX by pandoc. Because pandoc wrote these formulas, pandoc
   reads all of them by construction, and the vocabulary is small. The corpus favours no one among
   the other candidates, but it is an easy corpus.
2. **`own`**: `testdata/corpus/*.tex`, the test corpus of `gomathgo`, one file per formula with the
   leading `%` lines removed. It was written for the command list of `gomathgo`, so **the 100% of
   `gomathgo` on it means nothing**. It is here for two reasons: to show which of these constructs
   the others reject, and to measure time and output size on richer formulas than the DOCX corpus
   has.
3. **`probe`**: eight invalid formulas (an unknown command, a missing argument, a double
   superscript, unbalanced delimiters and environments). It shows whether a candidate reports an
   error at all; see "Reading the coverage numbers" below.

There is no corpus of hand-written LaTeX yet. On such a corpus `gomathgo`, with its closed command
list and no macros, is expected to convert fewer formulas than KaTeX or Temml.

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
cd tools/compare
npm ci --ignore-scripts
go run . -root ../..          # options: -passes 30 -runs 7
```

The tool writes `docs/results/compare.json` and `docs/results/compare.txt`. The JSON holds every
timing sample and, per formula, the verdict of each candidate; formulas are identified by document,
position and a hash, as in `coverage.md`.

## Result

Run of 2026-11-29, commit `eaf2287`, Apple M4, macOS 27.0.1, Go 1.26.6, Node.js 26.11.1. Every
number below is taken from [`results/compare.txt`](results/compare.txt).

### Public DOCX corpus (1014 formulas)

| | Converted | Warm pass | Process | Startup | Peak memory | Output, 1002 common formulas |
|---|---|---|---|---|---|---|
| gomathgo | 1004 (99.0%) | 1.93 ms | 6.1 ms | 2.8 ms | 11.1 MB | 280 221 B |
| treeblood 0.1.16 | 1011 (99.7%) | 5.65 ms | 10.2 ms | 3.0 ms | 12.4 MB | 714 259 B |
| KaTeX 0.19.1 | 1014 (100%) | 9.71 ms | 115.5 ms | 92.4 ms | 60.2 MB | 444 061 B |
| Temml 0.14.0 | 1014 (100%) | 10.15 ms | 113.9 ms | 92.4 ms | 58.4 MB | 316 661 B |
| pandoc 3.14 | 1014 (100%) | — | 101.2 ms | 30.3 ms | 114.8 MB | 423 041 B |

Advantage of `gomathgo`:

| against | Converted formulas | Warm pass | Process | Peak memory | Output size |
|---|---|---|---|---|---|
| treeblood | −0.7 points | +65.9% | +39.8% | +10.6% | +60.8% |
| KaTeX | −1.0 points | +80.1% | +94.7% | +81.5% | +36.9% |
| Temml | −1.0 points | +81.0% | +94.6% | +81.0% | +11.5% |
| pandoc | −1.0 points | — | +93.9% | +90.3% | +33.8% |

`gomathgo` converts the fewest formulas of the five on this corpus: it rejects ten that contain
characters outside its list (`½`, `²`, `〖`, `⟦` and two others), where the others pass the
character through.

### Test corpus of gomathgo (66 formulas, written for its command list)

| | Converted | Warm pass | Process | Peak memory | Output, 55 common formulas |
|---|---|---|---|---|---|
| gomathgo | 66 (100%, by construction) | 0.22 ms | 3.2 ms | 7.0 MB | 31 851 B |
| treeblood 0.1.16 | 66 (100%) | 0.80 ms | 3.7 ms | 8.5 MB | 66 499 B |
| KaTeX 0.19.1 | 62 (93.9%) | 1.82 ms | 101.7 ms | 55.4 MB | 46 080 B |
| Temml 0.14.0 | 64 (97.0%) | 2.10 ms | 103.4 ms | 54.3 MB | 44 617 B |
| pandoc 3.14 | 56 (84.8%) | — | 41.3 ms | 64.1 MB | 44 063 B |

What the others reject here: KaTeX `\iiiint`, `\mbox`, `\prescript` and one delimiter form; Temml
`\mbox` and `\left\ulcorner`; pandoc ten files. treeblood accepts all files, but see the probe.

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
| `gomathgo` command, stripped | 1 861 026 |
| `katex.min.js` (whole package: 4 045 207) | 273 081 |
| `temml.min.js` (whole package: 2 165 141) | 167 881 |
| pandoc executable | 290 773 248 |

The JavaScript files need a JavaScript runtime; the size of a Go program that links treeblood was
not measured.

## What is not compared

- The quality of the layout. No candidate's MathML was rendered and judged here.
- Coverage of hand-written LaTeX (no such corpus yet).
- MathJax: it is the reference for the planned SVG output, not for MathML.
