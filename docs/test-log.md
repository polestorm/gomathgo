# Test log

What each release went through before and after it was tagged: fuzzing campaigns and runs over the test
corpora. Entries are appended and never edited; a repeated run gets a new line. Method and tools of the corpus
runs are in [`methodology.md`](methodology.md), the tables in [`comparison.md`](comparison.md) and
[`coverage.md`](coverage.md); raw results are in [`results/`](results/). The format is the same in every go*go
repository.

Fuzzing time is given as **core-hours**: wall-clock time × fuzzing processes, one process per core. A campaign
marked **wall-clock** ran its full time on the clock. The job script of the campaigns on the fuzzing stations
is [`tools/fuzz/run.sh`](../tools/fuzz/run.sh); the test binaries are built with `-fuzz`, so they carry
coverage instrumentation.

## Unreleased (`main`)

Nothing has been tagged yet. v0.1.0 (MathML) and v0.2.0 (SVG) follow the campaign below.

### Fuzzing

Short runs on the development machine (Apple M4 laptop, darwin/arm64, mains power) checked single changes;
the campaign on the fuzzing station covers all six fuzzers.

| Fuzzer | Where | From – to | Wall-clock | Processes | Core-hours | Executions | New inputs | Failures |
|---|---|---|---|---|---|---|---|---|
| `formula.FuzzMathML` | Apple M4 laptop, `e6ec3fe` | 2026-11-29 | 20 min | 2 | 0.67 | 76 980 841 | 182 | none |
| `formula.FuzzMathML` | Apple M4 laptop, `104f8c9` | 2026-11-29 | 15 min | 2 | 0.50 | 72 519 039 | 68 | none |
| `formula.FuzzMathML` | Apple M4 laptop, `a41d9c5` | 2026-11-29 | 15 min | 2 | 0.50 | 43 787 676 | 64 | none |
| `formula.FuzzMathML` | Apple M4 laptop, `eaed3ab` | 2026-11-30 | 15 min | 4 | 1.00 | 106 496 434 | 65 | none |
| `formula.FuzzMathML` | Apple M4 laptop, four checks of 90 to 110 s (`e6ec3fe`, `08ea633`, `f1976e3`, `29620aa`) | 2026-11-29 – 2026-11-30 | 7 min | 2 | 0.22 | 27 638 657 | | none |
| `internal/opentype.FuzzParse` | Apple M4 laptop, stage B1 | 2026-11-30 | 40 s | 2 | 0.02 | 6 077 693 | | none |
| `internal/opentype.FuzzOutline` | Apple M4 laptop, stage B1 | 2026-11-30 | 40 s | 2 | 0.02 | not recorded | | none |
| `internal/mathml.FuzzParse` | Apple M4 laptop, stage B1b | 2026-11-30 | 45 s | 2 | 0.03 | 8 708 867 | | none |
| `mathsvg.FuzzFromLaTeX` | Apple M4 laptop, `cd2e70a` | 2026-11-30 | 60 s | 2 | 0.03 | 647 542 | | none; an earlier run found a negative width for `\!`, fixed, seed kept in `mathsvg/testdata/fuzz` |
| `mathsvg.FuzzFromMathML` | Apple M4 laptop, `cd2e70a` | 2026-11-30 | 50 s | 2 | 0.03 | 2 281 745 | | none |
| `mathsvg.FuzzFromMathML` | Apple M4 laptop, `4448b1d` | 2026-11-30 | 60 s | 2 | 0.03 | 3 506 754 | 5 | none |
| `formula.FuzzMathML` | Apple M4 laptop, `312c259` | 2026-11-30 | 5 min | 4 | 0.33 | 31 341 897 | 15 | none |
| `mathsvg.FuzzFromLaTeX` | Apple M4 laptop, `312c259` | 2026-11-30 | 5 min | 4 | 0.33 | 6 360 309 | 367 | none |
| `mathsvg.FuzzFromMathML` | Apple M4 laptop, `312c259` | 2026-11-30 | 5 min | 4 | 0.33 | 29 840 957 | 41 | none |
| all six fuzzers at once: `formula.FuzzMathML` (2 processes), `mathsvg.FuzzFromLaTeX` (3), `mathsvg.FuzzFromMathML` (2), `internal/mathml.FuzzParse` (1), `internal/opentype.FuzzParse` (1), `internal/opentype.FuzzOutline` (1) | M5 Pro (Apple M5 Pro, 15 cores), commit `ef86aa5` (job `gomathgo/bacd0c5`) | started 2026-12-01 10:50 | 24 h planned, **wall-clock** | 10 | 240 planned | | | |
| `internal/mathml.FuzzParse` | Apple M4 laptop, after the change of the annotation reader | 2026-12-01 | 60 s | 2 | 0.03 | 11 145 789 | 10 | none |
| `mathsvg.FuzzFromMathML` | Apple M4 laptop, after the change of the annotation reader | 2026-12-01 | 60 s | 2 | 0.03 | 3 653 321 | 0 | none |

### Test corpora

| Date | Commit | Corpus | Result | Raw result |
|---|---|---|---|---|
| 2026-11-30 | `35ed19a` | coverage, Wikipedia level 5 (held out), 107 241 formulas | 99.88% converted; strict mode 98.07% | [`coverage-wikipedia-level5.txt`](results/coverage-wikipedia-level5.txt), [strict](results/coverage-wikipedia-level5-strict.txt) |
| 2026-11-30 | `35ed19a` | coverage, Wikipedia technology (held out), 1 498 formulas | 100.00%; strict 99.93% | [`coverage-wikipedia-technology.txt`](results/coverage-wikipedia-technology.txt), [strict](results/coverage-wikipedia-technology-strict.txt) |
| 2026-11-30 | `35ed19a` | coverage, Wikipedia mathematics (the command list was tuned on it), 28 736 formulas | 99.96%; strict 97.78% | [`coverage-wikipedia.txt`](results/coverage-wikipedia.txt), [strict](results/coverage-wikipedia-strict.txt) |
| 2026-11-30 | `35ed19a` | coverage, Wikipedia physical sciences, 12 990 formulas | 99.91%; strict 99.46% (99.78% while it was held out, `0ef86fb`) | [`coverage-wikipedia-physical.txt`](results/coverage-wikipedia-physical.txt), [strict](results/coverage-wikipedia-physical-strict.txt) |
| 2026-11-30 | `35ed19a` | coverage, formulas of public DOCX documents, 1 014 formulas | 99.01% in both modes | [`coverage.txt`](results/coverage.txt), [strict](results/coverage-strict.txt) |
| 2026-11-30 | `996971c` | comparison with KaTeX, Temml, pandoc and treeblood: coverage, time, memory, size | tables in [`comparison.md`](comparison.md) | [`compare.txt`](results/compare.txt), [`compare.json`](results/compare.json) |
| 2026-11-30 | `4a21a81` | MathML layout in Chrome 158 against Temml and KaTeX, level 5 | within 5% of them for 98.38% of the formulas they agree on | [`layout.txt`](results/layout.txt) |
| 2026-11-30 | `5e4742b` | MathML of other converters typeset as SVG, level 5 | pandoc 99.94%, KaTeX 98.98%, Temml 88.09%, treeblood 73.13% | [`foreign-mathml.txt`](results/foreign-mathml.txt) |
| 2026-11-30 | `4a21a81` | SVG size against MathJax 4.1.3, level 5, 63 631 formulas | width within 20% of the median ratio for 98.07% (formulas comparable with Chrome) and 98.66% (the others); height 90.56% and 85.47% | [`svg-mathjax.txt`](results/svg-mathjax.txt) |
| 2026-11-30 | `330db0e` | SVG size against Chrome 158, level 5, 66 510 formulas typeset | of the comparable formulas 98.47% within 2%, 99.77% within 5% | [`svg-layout.txt`](results/svg-layout.txt) |
| 2026-11-30 | `330db0e` | SVG picture against Chrome 158, level 5 | of the comparable formulas 98.42% coincide within 0.05 em | [`svg-images.txt`](results/svg-images.txt) |
| 2026-12-01 | `8d29ba9` | MathML of other converters typeset as SVG, level 5, after the annotation content is skipped | pandoc 99.94%, KaTeX 98.98%, Temml 88.09%, treeblood 73.19% | [`foreign-mathml.txt`](results/foreign-mathml.txt) (replaces the file of `5e4742b`) |
