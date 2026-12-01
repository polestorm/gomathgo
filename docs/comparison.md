# Comparison with other converters

All tables of the comparison of `gomathgo` with four other ways of turning LaTeX math into MathML:
treeblood, KaTeX, Temml and pandoc. How the numbers were made, and how to repeat them, is in
[methodology.md](methodology.md); the corpora are described in [coverage.md](coverage.md). The raw
result of the published run is [`results/compare.json`](results/compare.json) with a readable
summary in [`results/compare.txt`](results/compare.txt).

## Result

Run of 2026-11-30, commit `996971c`, Apple M4, macOS 27.0.1, Go 1.26.6, Node.js 26.11.1. Every
number below is taken from [`results/compare.txt`](results/compare.txt).

**Load.** The run was made on a quiet machine (load average about 2, no fuzzing or other
measurement in the background). A run on a busy machine gave times 30–50% higher for every
candidate with similar ratios; counts and sizes do not depend on load.

### Held-out hand-written formulas (Wikipedia, Level 5 lists, 107 241 formulas)

Nothing in `gomathgo` was changed because of this corpus, and it is the largest of the inputs, so
these are the numbers to quote.

| | Converted | Warm pass | Process | Peak memory | Output, 103 716 common formulas |
|---|---|---|---|---|---|
| gomathgo | 107 113 (99.88%) | 194.2 ms | 316.7 ms | 62.3 MB | 29 856 583 B |
| treeblood 0.1.16 | 107 086 (99.86%) | 569.3 ms | 700.9 ms | 61.6 MB | 73 048 534 B |
| KaTeX 0.19.1 | 106 165 (99.00%) | 920.2 ms | 1197.0 ms | 208.2 MB | 45 855 133 B |
| Temml 0.14.0 | 106 291 (99.11%) | 1098.2 ms | 1407.2 ms | 235.8 MB | 34 481 318 B |
| pandoc 3.14 | 104 316 (97.27%) | — | 6720.8 ms | 530.9 MB | 44 626 388 B |

Advantage of `gomathgo`:

| against | Converted formulas | Warm pass | Process | Peak memory | Output size |
|---|---|---|---|---|---|
| treeblood | +0.03 points | +65.9% | +54.8% | −1.1% | +59.1% |
| KaTeX | +0.88 points | +78.9% | +73.5% | +70.1% | +34.9% |
| Temml | +0.77 points | +82.3% | +77.5% | +73.6% | +13.4% |
| pandoc | +2.61 points | — | +95.3% | +88.3% | +33.1% |

Peak memory of the two Go libraries differs by less than the spread between runs: the runs of commits
`29620aa` and `b8c5bbc` (earlier versions of [`results/compare.txt`](results/compare.txt) in the history
of the repository) gave 62.3 MB and 60.8 MB for `gomathgo`, 60.5 MB and 62.7 MB for treeblood. The README
quotes the best value of each over the three runs, 60.8 MB and 60.5 MB.

With `Options.Strict` `gomathgo` converts 105 173 formulas (98.07%), which is below KaTeX and
Temml: the difference is the Wikipedia shortcuts described below. treeblood's number includes
formulas it accepts without understanding (see "Invalid formulas").

### Held-out hand-written formulas (Wikipedia, technology, 1498 formulas)

Nothing in `gomathgo` was changed because of this corpus. It is small: one formula is 0.07 points.

| | Converted | Warm pass | Process | Peak memory | Output, 1 462 common formulas |
|---|---|---|---|---|---|
| gomathgo | 1 498 (100%) | 2.44 ms | 7.0 ms | 11.7 MB | 353 861 B |
| treeblood 0.1.16 | 1 498 (100%) | 7.45 ms | 12.3 ms | 12.8 MB | 928 773 B |
| KaTeX 0.19.1 | 1 484 (99.07%) | 11.9 ms | 115.4 ms | 59.6 MB | 565 772 B |
| Temml 0.14.0 | 1 484 (99.07%) | 14.1 ms | 119.7 ms | 62.5 MB | 379 217 B |
| pandoc 3.14 | 1 476 (98.53%) | — | 114.3 ms | 114.9 MB | 562 957 B |

Advantage of `gomathgo`:

| against | Converted formulas | Warm pass | Process | Peak memory | Output size |
|---|---|---|---|---|---|
| treeblood | +0.00 points | +67.2% | +42.9% | +8.9% | +61.9% |
| KaTeX | +0.93 points | +79.5% | +93.9% | +80.4% | +37.5% |
| Temml | +0.93 points | +82.7% | +94.1% | +81.3% | +6.7% |
| pandoc | +1.47 points | — | +93.9% | +89.8% | +37.1% |

With `Options.Strict` `gomathgo` converts 1497 formulas (99.93%). treeblood's number includes
formulas it accepts without understanding (see "Invalid formulas").

### Hand-written formulas (Wikipedia, physical sciences, 12 990 formulas)

This corpus was held out until 2026-11-30. Measured as a held-out corpus on 2026-11-29 (commit
`c2d7bf1`), `gomathgo` converted 12 962 formulas (99.78%; 12 904 or 99.34% in strict mode), against
the same numbers for the other candidates as below. Four gaps it showed were then closed
(`coverage.md`), so the row of `gomathgo` below is a result on a corpus it was tuned on.

| | Converted | Warm pass | Process | Peak memory | Output, 12 591 common formulas |
|---|---|---|---|---|---|
| gomathgo | 12 978 (99.91%) | 30.3 ms | 49.0 ms | 16.6 MB | 4 063 116 B |
| treeblood 0.1.16 | 12 879 (99.15%) | 89.5 ms | 110.4 ms | 17.4 MB | 10 289 057 B |
| KaTeX 0.19.1 | 12 792 (98.48%) | 130.3 ms | 269.6 ms | 83.4 MB | 6 315 988 B |
| Temml 0.14.0 | 12 801 (98.55%) | 157.9 ms | 307.0 ms | 89.6 MB | 4 877 226 B |
| pandoc 3.14 | 12 679 (97.61%) | — | 993.9 ms | 167.9 MB | 6 120 392 B |

Advantage of `gomathgo`:

| against | Converted formulas | Warm pass | Process | Peak memory | Output size |
|---|---|---|---|---|---|
| treeblood | +0.76 points | +66.1% | +55.6% | +4.6% | +60.5% |
| KaTeX | +1.43 points | +76.7% | +81.8% | +80.1% | +35.7% |
| Temml | +1.36 points | +80.8% | +84.0% | +81.5% | +16.7% |
| pandoc | +2.30 points | — | +95.1% | +90.1% | +33.6% |

Part of the lead comes from the Wikipedia shortcuts and from `align` outside display mode, as
described below.

### Hand-written formulas the library was tuned on (Wikipedia, mathematics, 28 736 formulas)

| | Converted | Warm pass | Process | Peak memory | Output, 27 847 common formulas |
|---|---|---|---|---|---|
| gomathgo | 28 724 (99.96%) | 44.9 ms | 77.1 ms | 24.0 MB | 7 532 542 B |
| treeblood 0.1.16 | 28 713 (99.92%) | 138.2 ms | 171.5 ms | 23.8 MB | 18 196 862 B |
| KaTeX 0.19.1 | 28 486 (99.13%) | 225.5 ms | 385.2 ms | 96.5 MB | 11 555 519 B |
| Temml 0.14.0 | 28 514 (99.23%) | 270.3 ms | 449.2 ms | 103.8 MB | 8 623 706 B |
| pandoc 3.14 | 27 989 (97.40%) | — | 1589.3 ms | 211.9 MB | 11 232 196 B |

Advantage of `gomathgo`:

| against | Converted formulas | Warm pass | Process | Peak memory | Output size |
|---|---|---|---|---|---|
| treeblood | +0.04 points | +67.5% | +55.0% | −0.8% | +58.6% |
| KaTeX | +0.83 points | +80.1% | +80.0% | +75.1% | +34.8% |
| Temml | +0.73 points | +83.4% | +82.8% | +76.9% | +12.7% |
| pandoc | +2.56 points | — | +95.1% | +88.7% | +32.9% |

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
| gomathgo | 1 004 (99.01%) | 2.26 ms | 6.2 ms | 2.7 ms | 11.5 MB | 280 609 B |
| treeblood 0.1.16 | 1 011 (99.70%) | 5.20 ms | 9.4 ms | 2.8 ms | 12.4 MB | 714 259 B |
| KaTeX 0.19.1 | 1 014 (100%) | 9.01 ms | 107.9 ms | 86.6 ms | 60.0 MB | 444 061 B |
| Temml 0.14.0 | 1 014 (100%) | 9.26 ms | 107.8 ms | 85.4 ms | 58.2 MB | 316 661 B |
| pandoc 3.14 | 1 014 (100%) | — | 90.8 ms | 27.9 ms | 114.8 MB | 423 041 B |

Advantage of `gomathgo`:

| against | Converted formulas | Warm pass | Process | Peak memory | Output size |
|---|---|---|---|---|---|
| treeblood | −0.69 points | +56.5% | +34.5% | +7.2% | +60.7% |
| KaTeX | −0.99 points | +74.9% | +94.3% | +80.8% | +36.8% |
| Temml | −0.99 points | +75.6% | +94.3% | +80.2% | +11.4% |
| pandoc | −0.99 points | — | +93.2% | +90.0% | +33.7% |

`gomathgo` converts the fewest formulas of the five on this corpus: it rejects ten that contain
characters outside its list (`½`, `²`, `〖`, `⟦` and two others), where the others pass the
character through.

### Test corpus of gomathgo (87 formulas, written for its command list)

| | Converted | Warm pass | Process | Peak memory | Output, 69 common formulas |
|---|---|---|---|---|---|
| gomathgo | 87 (100%, by construction) | 0.37 ms | 3.7 ms | 7.6 MB | 46 089 B |
| treeblood 0.1.16 | 87 (100%) | 1.05 ms | 4.5 ms | 10.3 MB | 83 165 B |
| KaTeX 0.19.1 | 80 (91.95%) | 2.09 ms | 102.3 ms | 55.6 MB | 59 131 B |
| Temml 0.14.0 | 83 (95.40%) | 2.79 ms | 102.7 ms | 54.7 MB | 56 969 B |
| pandoc 3.14 | 70 (80.46%) | — | 41.6 ms | 64.1 MB | 55 149 B |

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

What each candidate needs on disk to convert a formula.

| | Bytes |
|---|---|
| added to a Go program by gomathgo | 169 136 |
| added to a Go program by treeblood | 611 792 |
| `gomathgo` command, stripped, with the font for the SVG output (839 kB) | 3 073 298 |
| `katex.min.js` (whole package: 4 045 207) | 273 081 |
| `temml.min.js` (whole package: 2 165 141) | 167 881 |
| Node.js: the `node` executable with the 96 shared libraries it loads | 114 715 728 |
| pandoc executable (with the one shared library it loads: 291 226 080) | 290 773 248 |

"Added to a Go program" is the size of a program that turns standard input into MathML with the
library, minus the same program without a formula library (`tools/compare/sizeprobe`, built with
`-trimpath -ldflags="-s -w"`, macOS arm64; the program without a library has 1 657 922 bytes). The
JavaScript files need a JavaScript runtime: for Node.js the tool sums the executable and the shared
libraries it loads outside the system, as installed by Homebrew (version 26.11.1); a browser or
another runtime has a different size, and a program that already runs JavaScript pays nothing.

## Layout: are the formulas the same size?

Accepting a formula is not the same as laying it out well. `tools/compare -layout` checks one
measurable part of that: the size of the laid-out formula.

The method and its limits are described in [methodology.md](methodology.md#layout-comparison).

**Result of 2026-11-30**, commit `4a21a81`, Chrome 158 ([`results/layout.txt`](results/layout.txt),
flagged formulas in [`results/layout.tsv`](results/layout.tsv)):

| Corpus | Formulas judged | gomathgo within 5% | within 10% | suspects |
|---|---|---|---|---|
| Wikipedia, Level 5 lists (held out) | 52 551 | 98.38% | 99.11% | 466 (0.89%) |
| Wikipedia, technology (held out) | 1057 | 99.72% | 99.72% | 3 (0.28%) |
| Wikipedia, physical sciences | 7626 | 97.93% | 98.40% | 122 (1.60%) |
| Wikipedia, mathematics | 14 189 | 98.49% | 99.41% | 84 (0.59%) |
| test corpus of gomathgo | 41 | 92.68% | 95.12% | 2 |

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

## SVG layout against Chrome

The SVG output is typeset by `gomathgo` itself. Its size was compared with the size Chrome gives
the same MathML with the same font; method, commands and caveats are in
[methodology.md](methodology.md#svg-layout). None of the other four candidates produces SVG, so
this is not a comparison with them.

**Result of 2026-11-30**, commit `330db0e`, Chrome 158 ([`results/svg-layout.txt`](results/svg-layout.txt),
[`results/svg-layout.tsv`](results/svg-layout.tsv)). Every formula that converts to MathML is also
typeset as SVG, in all six inputs. "Comparable" are the distinct formulas without a construct that
Chrome lays out differently from the specification:

| Corpus | Distinct formulas | Comparable | of those within 1% | within 2% | within 5% | within 10% |
|---|---|---|---|---|---|---|
| Wikipedia, Level 5 lists (held out) | 66 510 | 42 478 | 90.70% | 98.47% | 99.77% | 99.94% |
| Wikipedia, technology (held out) | 1174 | 884 | 92.65% | 98.30% | 100% | 100% |
| Wikipedia, physical sciences | 9424 | 6248 | 92.59% | 98.53% | 99.87% | 99.90% |
| Wikipedia, mathematics | 18 130 | 11 783 | 86.33% | 98.09% | 99.59% | 99.91% |
| Word documents | 375 | 253 | 84.19% | 95.26% | 100% | 100% |
| test corpus of gomathgo | 88 | 41 | 85.37% | 95.12% | 97.56% | 100% |

Over all distinct formulas of the Level 5 corpus, with the constructs where Chrome deviates
included, 91.26% are within 5% and 96.52% within 10%.

The first run (commit `fd327b2`) gave 71.27% within 1% and 98.97% within 5% on the Level 5 corpus.
The difference is the comparison mode, not the engine: the comparison of pictures below showed that
Chrome adds no italic correction inside a row or before a superscript, and the mode now mirrors
that.

## SVG images against Chrome

Size is one measurable part of layout; a glyph can stand in the wrong place inside a formula of the
right size. `tools/svglayout -images` therefore compares pictures: Chrome draws the MathML and the
SVG of `gomathgo` side by side with the same font, origin and baseline, and the screenshot is
compared pixel by pixel. Method: [methodology.md](methodology.md#svg-images-against-chrome). The score
of a formula is the share of its ink that has ink of the other picture within 0.05 em; the table
gives the share of formulas at or above a score. Result of 2026-11-30, commit `330db0e`
([`results/svg-images.txt`](results/svg-images.txt), formulas below 0.90 in
[`results/svg-images.tsv`](results/svg-images.tsv)):

| Corpus | Formulas | Compared | score ≥ 0.99 | ≥ 0.95 | ≥ 0.90 | ≥ 0.75 |
|---|---|---|---|---|---|---|
| Level 5 (held out), comparable formulas | 42 478 | 41 820 | 98.42% | 99.38% | 99.72% | 99.95% |
| Level 5, formulas with the constructs Chrome lays out differently | 24 032 | 21 250 | 47.69% | 53.07% | 56.64% | 67.89% |
| technology (held out), comparable formulas | 884 | 874 | 97.60% | 99.43% | 99.77% | 99.89% |
| technology, formulas with those constructs | 290 | 269 | 46.47% | 53.53% | 60.97% | 75.46% |
| test corpus of gomathgo, comparable formulas | 41 | 34 | 94.12% | 94.12% | 97.06% | 97.06% |

"Compared" leaves out the formulas that do not fit the cell of 640 by 120 px (5% of the Level 5
corpus). For the comparable formulas the pictures coincide: 98.4% within the tolerance, 99.7% nearly
so. For the formulas with stretched delimiters, radicals and large operators they do not, and are not
expected to: Chrome draws those in a wider box, which moves everything after them. For that third of
the corpus the references are the size comparison with MathJax below and reading.

Reading the comparable formulas with the lowest scores found a defect of the MathML output, now fixed:
a binary operator that follows only text or an empty group in its row (`\text{A} + \text{B}`,
`{} + x`) had no spacing in the SVG. MathML Core ignores `mtext` and an empty `mrow` when it decides
the form of an operator, so the plus was a prefix operator; Chrome does not apply that rule, which is
why the defect did not show in a browser. The MathML now carries `form="infix"` there.

What this does not say: that the formulas look like TeX. It says the engine places glyphs where
Chrome does when both follow the same rules.

## SVG layout against MathJax

A second, coarser reference: the size of the SVG of `gomathgo` against the SVG of MathJax 4.1.3 for
the same LaTeX formulas. Method and caveats: [methodology.md](methodology.md#svg-layout-against-mathjax).
The fonts differ, so the table gives the share of formulas whose ratio of sizes is close to the median
ratio of the corpus. Result of 2026-11-30, commit `312c259`
([`results/svg-mathjax.txt`](results/svg-mathjax.txt), formulas further than 20% away in
[`results/svg-mathjax.tsv`](results/svg-mathjax.tsv)), held-out Level 5 corpus, 63 631 distinct formulas
typeset by both; median ratio gomathgo / MathJax: width 0.956, height 1.000:

| Formulas | Count | Width within 10% of the median | within 20% | Height within 10% | within 20% |
|---|---|---|---|---|---|
| compared with Chrome too | 41 380 | 88.86% | 98.06% | 78.84% | 90.56% |
| with the constructs not comparable with Chrome | 22 251 | 87.94% | 98.66% | 62.19% | 85.47% |

Widths agree as well for the formulas that could not be compared with Chrome as for the others.
Heights agree less, in both groups: STIX Two Math places the numerator and denominator of an inline
fraction further from the axis than the font of MathJax does (1.5 em against 1.1 em for a simple
fraction), and formulas with delimiters around fractions inherit that.

Reading the formulas furthest from the median found one defect, now fixed: a delimiter of `\left` and
`\right` grew by one size as soon as its content had a subscript, because MathML Core has no
counterpart of TeX's tolerance (`\delimiterfactor`, `\delimitershortfall`). The SVG layout now applies
TeX's rule. A second one was in the MathML itself: `alignat` was laid out like `align`, with a gap between the
column pairs that amsmath does not put there; its cells now have no padding at the sides. One difference
remains and is known: `\|` grows in one large step (the font has no intermediate sizes for it).

## MathML from other converters, typeset as SVG

Does `mathsvg.FromMathML` accept MathML it did not write? Method:
[methodology.md](methodology.md#foreign-mathml). Result of 2026-12-01, commit `8d29ba9`
([`results/foreign-mathml.txt`](results/foreign-mathml.txt), reasons in
[`results/foreign-mathml.tsv`](results/foreign-mathml.tsv)); distinct formulas the producer converted:

| MathML written by | Mathematics corpus (tuned on) | Level 5 corpus (held out) |
|---|---|---|
| gomathgo | 18 130 of 18 130 (100%) | 66 510 of 66 510 (100%) |
| pandoc 3.14 | 17 579 of 17 588 (99.95%) | 64 320 of 64 360 (99.94%) |
| KaTeX 0.19.1 | 17 716 of 17 925 (98.83%) | 65 048 of 65 719 (98.98%) |
| Temml 0.14.0 | 15 947 of 17 952 (88.83%) | 57 993 of 65 833 (88.09%) |
| treeblood 0.1.16 | 13 238 of 18 120 (73.06%) | 48 672 of 66 504 (73.19%) |

The rest is an error with a code, not an approximation. The main reasons: for KaTeX elements inside `mo` and `mi` and `mathbackground`; for Temml arbitrary
`style` declarations, elements inside `mtext` and `menclose`; for treeblood `lspace` and `style` on `mi`,
text directly inside `merror` and annotations that are not well-formed (a bare `&`). Before the reader
learned `semantics`, the attributes without an effect on layout, `mathvariant` and the table attributes
of MathML 3, it accepted none of
the formulas of KaTeX, pandoc and treeblood and 66.59% of Temml's on the Level 5 corpus.

This is acceptance, not appearance: the sizes of foreign MathML were not compared with a browser.

## What is not compared

- The appearance of the layout beyond its size (see "Layout" above).
- Hand-written LaTeX from other sources than Wikipedia (papers, notebooks, Markdown documents).
- MathJax, the usual way to get SVG from LaTeX: not measured yet. The SVG output was compared with
  Chrome's layout of the same MathML only (see above).
