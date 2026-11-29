# Coverage of a public formula corpus

How many real formulas does `gomathgo` convert without an error? This page describes the corpus,
the tool and the commands, so that anyone can repeat the measurement. The current numbers are in
[`results/coverage.txt`](results/coverage.txt) (summary) and
[`results/coverage.tsv`](results/coverage.tsv) (one row per formula).

## Corpus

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
  corpus uses fewer than a hundred distinct commands), so a hand-written corpus will give a lower
  number. That measurement is not done yet.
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

## Result of 2026-11-29

1004 of 1014 formulas (99.0%) convert without an error; 365 of 372 distinct formulas (98.1%).
Per set and per error: [`results/coverage.txt`](results/coverage.txt).

The ten failures are characters outside the supported list (`½`, `²`, `〖`, `⟦`, a spacing dot
accent and a presentation-form brace). The first measurement, before the commands `\lnsim`,
`\gnsim`, `\precnsim`, `\succnsim`, `\precneqq` and `\succneqq` were added, gave 1003 of 1014
(98.9%).
