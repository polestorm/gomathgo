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

## Result

Run of 2026-11-30, commit `29620aa`, Apple M4, macOS 27.0.1, Go 1.26.6, Node.js 26.11.1. Every
number below is taken from [`results/compare.txt`](results/compare.txt).

**Load.** The run was made on a quiet machine (load average about 2, no fuzzing or other
measurement in the background). A run on a busy machine gave times 30–50% higher for every
candidate with similar ratios; counts and sizes do not depend on load.

### Held-out hand-written formulas (Wikipedia, Level 5 lists, 107 241 formulas)

Nothing in `gomathgo` was changed because of this corpus, and it is the largest of the inputs, so
these are the numbers to quote.

| | Converted | Warm pass | Process | Peak memory | Output, 103 716 common formulas |
|---|---|---|---|---|---|
| gomathgo | 107 113 (99.88%) | 196.4 ms | 322.3 ms | 62.3 MB | 29 856 583 B |
| treeblood 0.1.16 | 107 086 (99.86%) | 581.8 ms | 714.9 ms | 60.5 MB | 73 048 534 B |
| KaTeX 0.19.1 | 106 165 (99.00%) | 924.7 ms | 1213.5 ms | 208.3 MB | 45 855 133 B |
| Temml 0.14.0 | 106 291 (99.11%) | 1142.4 ms | 1458.8 ms | 235.7 MB | 34 481 318 B |
| pandoc 3.14 | 104 316 (97.27%) | — | 8522.5 ms | 530.9 MB | 44 626 388 B |

Advantage of `gomathgo`:

| against | Converted formulas | Warm pass | Process | Peak memory | Output size |
|---|---|---|---|---|---|
| treeblood | +0.03 points | +66.2% | +54.9% | −3.0% | +59.1% |
| KaTeX | +0.88 points | +78.8% | +73.4% | +70.1% | +34.9% |
| Temml | +0.77 points | +82.8% | +77.9% | +73.6% | +13.4% |
| pandoc | +2.61 points | — | +96.2% | +88.3% | +33.1% |

With `Options.Strict` `gomathgo` converts 105 173 formulas (98.07%), which is below KaTeX and
Temml: the difference is the Wikipedia shortcuts described below. treeblood's number includes
formulas it accepts without understanding (see "Invalid formulas").

### Held-out hand-written formulas (Wikipedia, technology, 1498 formulas)

Nothing in `gomathgo` was changed because of this corpus. It is small: one formula is 0.07 points.

| | Converted | Warm pass | Process | Peak memory | Output, 1 462 common formulas |
|---|---|---|---|---|---|
| gomathgo | 1 498 (100%) | 2.49 ms | 7.5 ms | 11.7 MB | 353 861 B |
| treeblood 0.1.16 | 1 498 (100%) | 7.68 ms | 12.9 ms | 12.7 MB | 928 773 B |
| KaTeX 0.19.1 | 1 484 (99.07%) | 11.3 ms | 120.6 ms | 59.7 MB | 565 772 B |
| Temml 0.14.0 | 1 484 (99.07%) | 14.2 ms | 124.0 ms | 62.4 MB | 379 217 B |
| pandoc 3.14 | 1 476 (98.53%) | — | 115.0 ms | 114.9 MB | 562 957 B |

Advantage of `gomathgo`:

| against | Converted formulas | Warm pass | Process | Peak memory | Output size |
|---|---|---|---|---|---|
| treeblood | +0.00 points | +67.6% | +42.2% | +7.3% | +61.9% |
| KaTeX | +0.93 points | +77.9% | +93.8% | +80.3% | +37.5% |
| Temml | +0.93 points | +82.5% | +94.0% | +81.2% | +6.7% |
| pandoc | +1.47 points | — | +93.5% | +89.8% | +37.1% |

With `Options.Strict` `gomathgo` converts 1497 formulas (99.93%). treeblood's number includes
formulas it accepts without understanding (see "Invalid formulas").

### Hand-written formulas (Wikipedia, physical sciences, 12 990 formulas)

This corpus was held out until 2026-11-30. Measured as a held-out corpus on 2026-11-29 (commit
`c2d7bf1`), `gomathgo` converted 12 962 formulas (99.78%; 12 904 or 99.34% in strict mode), against
the same numbers for the other candidates as below. Four gaps it showed were then closed
(`coverage.md`), so the row of `gomathgo` below is a result on a corpus it was tuned on.

| | Converted | Warm pass | Process | Peak memory | Output, 12 591 common formulas |
|---|---|---|---|---|---|
| gomathgo | 12 978 (99.91%) | 30.9 ms | 52.5 ms | 16.9 MB | 4 063 116 B |
| treeblood 0.1.16 | 12 879 (99.15%) | 90.9 ms | 112.5 ms | 17.5 MB | 10 289 057 B |
| KaTeX 0.19.1 | 12 792 (98.48%) | 129.7 ms | 274.0 ms | 83.5 MB | 6 315 988 B |
| Temml 0.14.0 | 12 801 (98.55%) | 159.5 ms | 314.0 ms | 89.2 MB | 4 877 226 B |
| pandoc 3.14 | 12 679 (97.61%) | — | 1017.2 ms | 167.9 MB | 6 120 392 B |

Advantage of `gomathgo`:

| against | Converted formulas | Warm pass | Process | Peak memory | Output size |
|---|---|---|---|---|---|
| treeblood | +0.76 points | +66.0% | +53.3% | +3.7% | +60.5% |
| KaTeX | +1.43 points | +76.2% | +80.8% | +79.8% | +35.7% |
| Temml | +1.36 points | +80.6% | +83.3% | +81.1% | +16.7% |
| pandoc | +2.30 points | — | +94.8% | +89.9% | +33.6% |

Part of the lead comes from the Wikipedia shortcuts and from `align` outside display mode, as
described below.

### Hand-written formulas the library was tuned on (Wikipedia, mathematics, 28 736 formulas)

| | Converted | Warm pass | Process | Peak memory | Output, 27 847 common formulas |
|---|---|---|---|---|---|
| gomathgo | 28 724 (99.96%) | 46.0 ms | 79.7 ms | 23.3 MB | 7 532 542 B |
| treeblood 0.1.16 | 28 713 (99.92%) | 141.7 ms | 176.9 ms | 24.2 MB | 18 196 862 B |
| KaTeX 0.19.1 | 28 486 (99.13%) | 226.7 ms | 394.3 ms | 96.7 MB | 11 555 519 B |
| Temml 0.14.0 | 28 514 (99.23%) | 276.6 ms | 454.8 ms | 103.4 MB | 8 623 706 B |
| pandoc 3.14 | 27 989 (97.40%) | — | 1592.5 ms | 211.9 MB | 11 232 196 B |

Advantage of `gomathgo`:

| against | Converted formulas | Warm pass | Process | Peak memory | Output size |
|---|---|---|---|---|---|
| treeblood | +0.04 points | +67.5% | +54.9% | +3.8% | +58.6% |
| KaTeX | +0.83 points | +79.7% | +79.8% | +75.9% | +34.8% |
| Temml | +0.73 points | +83.4% | +82.5% | +77.4% | +12.7% |
| pandoc | +2.56 points | — | +95.0% | +89.0% | +32.9% |

Read the coverage numbers of the Wikipedia corpora with three things in mind:

- **The mathematics corpus guided the development of `gomathgo`**, and since 2026-11-30 so did
  the physical-sciences corpus. Their command gaps were closed (see `coverage.md`), so 99.96% and
  99.91% are results on corpora the library was tuned on. The held-out results are the ones to
  quote.
- **Wikipedia shortcuts.** `\R`, `\Z`, `\N`, `\C`, `\Q`, `\bold`, `\sgn` and similar commands are
  not LaTeX. `gomathgo` accepts them by default; with `Options.Strict` it rejects them and converts
  28 098 formulas of the mathematics corpus (97.78%), which is below KaTeX and Temml, and 12 920 of
  the physical-sciences corpus (99.46%), which is above them. KaTeX and Temml accept some of the
  shortcuts (`\R`, `\N`, `\Z`) and reject others (`\C`, `\Q`).
- **Display mode.** KaTeX and Temml reject `align` in a formula that is not in display mode;
  whether a Wikipedia formula is a display formula is decided here by a heuristic (see
  `coverage.md`).

The list of rejected formulas per candidate is at the end of `results/compare.txt`.

### Public DOCX corpus (1014 formulas)

| | Converted | Warm pass | Process | Startup | Peak memory | Output, 1 002 common formulas |
|---|---|---|---|---|---|---|
| gomathgo | 1 004 (99.01%) | 2.28 ms | 6.2 ms | 2.7 ms | 11.5 MB | 280 609 B |
| treeblood 0.1.16 | 1 011 (99.70%) | 5.15 ms | 9.3 ms | 2.7 ms | 12.4 MB | 714 259 B |
| KaTeX 0.19.1 | 1 014 (100%) | 8.99 ms | 113.6 ms | 89.7 ms | 59.8 MB | 444 061 B |
| Temml 0.14.0 | 1 014 (100%) | 9.35 ms | 112.2 ms | 88.1 ms | 58.3 MB | 316 661 B |
| pandoc 3.14 | 1 014 (100%) | — | 99.4 ms | 27.9 ms | 114.8 MB | 423 041 B |

Advantage of `gomathgo`:

| against | Converted formulas | Warm pass | Process | Peak memory | Output size |
|---|---|---|---|---|---|
| treeblood | −0.69 points | +55.7% | +33.6% | +6.7% | +60.7% |
| KaTeX | −0.99 points | +74.6% | +94.6% | +80.7% | +36.8% |
| Temml | −0.99 points | +75.6% | +94.5% | +80.2% | +11.4% |
| pandoc | −0.99 points | — | +93.8% | +89.9% | +33.7% |

`gomathgo` converts the fewest formulas of the five on this corpus: it rejects ten that contain
characters outside its list (`½`, `²`, `〖`, `⟦` and two others), where the others pass the
character through.

### Test corpus of gomathgo (87 formulas, written for its command list)

| | Converted | Warm pass | Process | Peak memory | Output, 69 common formulas |
|---|---|---|---|---|---|
| gomathgo | 87 (100%, by construction) | 0.41 ms | 3.8 ms | 7.6 MB | 46 089 B |
| treeblood 0.1.16 | 87 (100%) | 1.17 ms | 4.8 ms | 10.4 MB | 83 165 B |
| KaTeX 0.19.1 | 80 (91.95%) | 2.77 ms | 111.9 ms | 55.6 MB | 59 131 B |
| Temml 0.14.0 | 83 (95.40%) | 3.17 ms | 112.5 ms | 54.8 MB | 56 969 B |
| pandoc 3.14 | 70 (80.46%) | — | 40.5 ms | 64.1 MB | 55 149 B |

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

**Result of 2026-11-30**, commit `29620aa`, Chrome 158 ([`results/layout.txt`](results/layout.txt),
flagged formulas in [`results/layout.tsv`](results/layout.tsv)):

| Corpus | Formulas judged | gomathgo within 5% | within 10% | suspects |
|---|---|---|---|---|
| Wikipedia, Level 5 lists (held out) | 52 551 | 98.38% | 99.11% | 466 (0.89%) |
| Wikipedia, technology (held out) | 1057 | 99.72% | 99.72% | 3 (0.28%) |
| Wikipedia, physical sciences | 7626 | 97.93% | 98.40% | 122 (1.60%) |
| Wikipedia, mathematics | 14 189 | 98.49% | 99.41% | 84 (0.59%) |
| test corpus of gomathgo | 40 | 92.50% | 95.00% | 2 |

**What the suspects are.** About a hundred of them (from the first four corpora; the suspects of
the Level 5 corpus were not read one by one) were read, with the three results rendered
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
