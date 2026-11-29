# Coverage of a public formula corpus

How many real formulas does `gomathgo` convert without an error? This page describes two corpora,
the tool and the commands, so that anyone can repeat the measurement.

| Corpus | Formulas | Converted | Result files |
|---|---|---|---|
| Word documents, converted to LaTeX by pandoc | 1014 | 1004 (99.01%) | [`coverage.txt`](results/coverage.txt), [`coverage.tsv`](results/coverage.tsv) |
| Wikipedia, written by hand | 28 736 | 28 722 (99.95%) | [`coverage-wikipedia.txt`](results/coverage-wikipedia.txt), [`coverage-wikipedia.tsv`](results/coverage-wikipedia.tsv) |
| the same, strict mode (LaTeX and amsmath only) | 28 736 | 28 096 (97.77%) | [`coverage-wikipedia-strict.txt`](results/coverage-wikipedia-strict.txt), [`coverage-wikipedia-strict.tsv`](results/coverage-wikipedia-strict.tsv) |

Measured on 2026-11-29 at commit `a41d9c5`. The Word corpus gives the same number in both modes.
Add `-strict` to `measure` for the strict mode (`formula.Options.Strict`). The `.txt` file is the summary with the list of
errors, the `.tsv` file has one row per formula.

## Corpus 1: formulas from Word documents

The formulas come from public DOCX documents that contain Office Math. The documents are listed in
[`testdata/public/sources.json`](../testdata/public/sources.json): 79 files from six public
collections, each with its address and SHA-256 checksum.

| Set | Files | What it is |
|---|---|---|
| `open-xml-sdk` | 6 | test assets of the Open XML SDK (pinned commit) |
| `open-xml-powertools` | 22 | test files of Open-Xml-PowerTools (pinned commit) |
| `apache-tika` | 2 | test documents of Apache Tika (pinned commit) |
| `libreoffice` | 44 | test documents of LibreOffice Writer (pinned commit) |
| `sejm` | 3 | prints of the Polish Sejm, 10th term (official materials) |
| `ecma-376-1` | 2 | ECMA-376, 1st edition, the standard itself in DOCX |

The selection rule is mechanical: of the public document sets used by the sibling project
`godocxgo`, every file whose `word/*.xml` parts contain an `m:oMath` element.

The documents are not part of this repository; the tool downloads them and checks the checksums.
The formulas themselves are not stored in the repository either, because the documents have
different licenses; the result file identifies each formula by document, position and a hash of
its LaTeX text.

**How the formulas become LaTeX.** Office Math is not LaTeX, so a converter stands in between:
`pandoc -f docx -t json`, from which the tool takes every `Math` node in document order, with its
inline or display kind. The pandoc version is recorded in the result. Empty formulas are skipped,
and a document pandoc cannot read contributes no formulas; both are reported.

## What this corpus is and is not

- It is the input `gomathgo` was built for first: formulas that started in Word and were converted
  to LaTeX by a program.
- It is **not** a sample of hand-written LaTeX. A converter uses a small, regular vocabulary (the
  corpus uses fewer than a hundred distinct commands). Hand-written formulas are the second corpus
  below.
- Most formulas (about two thirds) come from one document, part 4 of ECMA-376; the result is given
  per set for that reason.
- The corpus was converted by pandoc, so pandoc reads all of it by construction. This matters for
  the comparison in [`comparison.md`](comparison.md).

## Commands

Requirements: Go 1.22 or newer, pandoc on the `PATH` (the result records the version; the published
numbers used pandoc 3.14).

```sh
go run ./tools/coverage fetch      # download the documents to testdata/fetched/, verify checksums
go run ./tools/coverage extract    # pandoc: documents -> out/formulas.jsonl
go run ./tools/coverage measure    # convert every formula, write docs/results/coverage.*
go run ./tools/coverage -failures measure   # also print the formulas that failed
```

A formula counts as converted when `formula.MathML` returns no error. Nothing else is judged here:
whether the MathML is laid out well is checked on the test corpus (`docs/testing.md`), not on
this one.

## Corpus 2: hand-written formulas from Wikipedia

The formulas are the content of the `<math>` tags in articles of the English Wikipedia. The
articles are chosen mechanically: the first link of every item on the list
[Wikipedia:Vital articles/Level 4/Mathematics](https://en.wikipedia.org/wiki/Wikipedia:Vital_articles/Level_4/Mathematics)
(300 articles), kept when the article source contains a `<math>` tag (276 articles).
[`testdata/public/wikipedia.json`](../testdata/public/wikipedia.json) pins the revision of the list
and, for every article, the revision number (`oldid`) and the SHA-256 of its source text. The text
is CC BY-SA 4.0 and is not stored in this repository.

Extraction rules: HTML comments are removed first; `<math chem>` is skipped (a different
notation); a formula is treated as a display formula when its tag has `display="block"` or when
it stands alone at the start of a line indented with `:`; everything else is inline. The text
between the tags is passed to `gomathgo` unchanged.

```sh
go run ./tools/coverage -corpus wikipedia fetch      # download the pinned revisions, verify checksums
go run ./tools/coverage -corpus wikipedia extract    # -> out/formulas-wikipedia.jsonl
go run ./tools/coverage -corpus wikipedia measure    # -> docs/results/coverage-wikipedia.*
go run ./tools/coverage -corpus wikipedia pin        # rebuild the manifest from the current revisions (changes the corpus)
```

What this corpus is and is not:

- It is written by many people over many years, in the style of mathematical prose: 18 110
  distinct formulas, from single letters to multi-line derivations.
- It is written for Wikipedia's own converter, which defines shortcuts that are **not LaTeX**:
  `\R`, `\N`, `\Z`, `\C`, `\Q`, `\Reals`, `\bold`, `\sgn`, `\and`, `\isin` and others. `gomathgo`
  accepts them by default and rejects them in strict mode; 626 formulas depend on them.
- Colour (`\color{red}`) is used in the LaTeX way here, as a switch to the end of the group;
  Wikipedia's own converter colours only the next group in some cases, so a few formulas may come
  out coloured further than their authors saw.
- It is one site and one subject area. Formulas in physics papers or in notebooks use other
  habits (more macros, more `\label` and `\tag`); that has not been measured.

### Result of 2026-11-29

28 722 of 28 736 formulas (99.95%) convert without an error; 18 096 of 18 110 distinct formulas
(99.92%). In strict mode: 28 096 (97.77%).

**This number was reached by tuning on this corpus.** The first measurement gave 94.1%. The
command list was then extended three times according to what failed here: LaTeX and amsmath
constructs (97.5%), the Wikipedia shortcuts (99.7%), colour names and rules in `array` (99.95%).
The decisions are recorded in ADR 0004, 0005 and 0006 under `docs/adr/` (in Polish). The result
therefore says that `gomathgo` now covers what these 276 articles use; it is not an estimate for
hand-written LaTeX from other sources, which has not been measured.

What still fails (14 formulas): `\varinjlim` and `\varprojlim` (9), `\cancel` (2), a row gap that
is not a length (2), `cases` with three columns (1).

## Result of 2026-11-29 (corpus 1)

1004 of 1014 formulas (99.0%) convert without an error; 365 of 372 distinct formulas (98.1%).
Per set and per error: [`results/coverage.txt`](results/coverage.txt).

The ten failures are characters outside the supported list (`½`, `²`, `〖`, `⟦`, a spacing dot
accent and a presentation-form brace). The first measurement, before the commands `\lnsim`,
`\gnsim`, `\precnsim`, `\succnsim`, `\precneqq` and `\succneqq` were added, gave 1003 of 1014
(98.9%).
