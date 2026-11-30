# gomathgo

Mathematical formulas in pure Go: a subset of LaTeX in, MathML Core out (SVG later).

Status: **early, not released**. The parser and the MathML output are implemented and tested
(stages 1–5 of `docs/roadmap.md`, with coverage measurements and a comparison with other
converters); the SVG output is not done yet. The API may still change.

## Goals

- **No dependencies** outside the Go standard library.
- **Safe by construction**: the output contains only elements and attributes from a fixed list, no
  attribute value comes from the input, and every piece of text from the input is escaped. No
  scripts, no links, no external references.
- **No macros**: `\def`, `\newcommand` and friends are not supported, so a formula cannot expand
  without bound. One pass over the input, linear time, also for hostile input; the output is at
  most 150 times longer than the input.
- **Honest about what it cannot do**: an unsupported command is an error with a code, a line and a
  column, never a silently dropped piece of a formula. The caller decides what to show instead.
- **Deterministic**: the same input gives the same output, byte for byte.
- **Independent of any Markdown parser.** The library does not import
  [gomdgo](https://github.com/polestorm/gomdgo); a caller connects the two in a few lines.

## Use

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

From the command line:

```sh
go run github.com/polestorm/gomathgo/cmd/gomathgo -display '\int_0^\infty e^{-x^2}\,dx'
```

## What is supported

Superscripts, subscripts and primes; fractions and binomials; roots; sums, products and integrals
with limits; `\left … \middle … \right` and `\big` delimiters; matrices, `cases`, `aligned`,
`split`, `gathered`, `align`, `alignat` and `array` with rules; `\over`, `\choose`, `\cfrac`, `\not`,
`\xrightarrow`; accents, braces and arrows over and under; function names and
`\operatorname`; Greek letters and several hundred symbols; math alphabets (`\mathbf`, `\mathbb`,
`\mathcal`, …); `\text`; spacing commands; `\phantom`, `\boxed`, `\overset`, `\underset`,
`\prescript`.

The complete, closed list of commands and environments is in
[`docs/commands.md`](docs/commands.md); it is generated from the tables in the
code and checked by a test. Every command on the list appears in the test corpus
(`testdata/corpus/`).

Colour by name (`\color{red}`, `\textcolor{blue}{…}`, 35 xcolor names) and rules in `array` (`|`
and `\hline`) are supported.

`\cancel` draws a diagonal stroke; `\cancelto{value}{formula}` writes the value as a superscript of
the struck formula, without the arrow.

Not supported, and reported as an error: macros, `\tag` and equation numbering, `\substack`,
colour models and hexadecimal colours, the `equation` and `gather` environments.

**Wikipedia shortcuts.** Commands that Wikipedia's formula syntax defines and LaTeX does not
(`\R`, `\N`, `\Z`, `\C`, `\Q`, `\and`, `\isin`, `\rarr`, `\bold`, `\sgn` and others) are accepted
by default, because many people write them. Set `formula.Options{Strict: true}` (or `-strict` on
the command line) to accept LaTeX and amsmath only; a formula without shortcuts gives the same
output in both modes.

## How much it covers, and how it compares

Measured on public corpora ([`docs/coverage.md`](docs/coverage.md) has the corpora, the method
and the commands). A held-out corpus is one that had no influence on the library: it is pinned,
measured once, and nothing is added because of what fails on it.

- **Held out**, 107 241 hand-written formulas from 2098 Wikipedia articles (the Level 5 lists
  of mathematics, physical sciences and technology): 99.88% converted without an error (98.07% in
  strict mode, which rejects Wikipedia-only shortcuts such as `\R`). This is the largest corpus
  and the number to quote.
- **Held out**, 12 990 hand-written formulas from 434 Wikipedia articles on physical sciences:
  99.78% (99.34% strict). The gaps this measurement showed were closed afterwards (99.91% today),
  so further held-out corpora followed.
- **Held out**, 1498 hand-written formulas from 102 Wikipedia articles on technology: 100%
  (99.93% strict). This corpus is small and simpler than the others.
- 28 736 hand-written formulas from 276 Wikipedia articles on mathematics: 99.96% (97.78% strict).
  The command list was extended according to what failed here, so this number describes a corpus
  the library was tuned on.
- 1014 formulas taken from Word documents and converted to LaTeX by pandoc: 99.01%.

On the same corpora `gomathgo` was compared with treeblood, KaTeX, Temml and pandoc. On the large
held-out corpus they convert 99.86%, 99.00%, 99.11% and 97.27%, and one pass over its 107 241
formulas takes `gomathgo` 196 ms against 582 ms (treeblood), 925 ms (KaTeX) and 1142 ms (Temml). The size of the laid-out formulas was compared with Temml and KaTeX in
headless Chrome as well. The full tables, the method, the caveats and the raw result are in
[`docs/comparison.md`](docs/comparison.md).

## Output

MathML Core: browsers lay it out themselves, so no fonts and no layout engine are needed. The
decisions behind the exact form of the output (operator spacing, the fixed list of `style` values
used for column alignment) are recorded in `docs/adr/0002-mathml-mapping.md`.

SVG output, for places without a MathML layout engine (PDF first of all), needs a typesetting
engine and the metrics of a mathematical font and is planned as a separate stage.

## Known limitations

- **Arrows that should stretch in Chrome.** Chrome (158, with the STIX Two Math font) does not
  stretch a right or a two-headed arrow, so `\xrightarrow{…}`, `\underrightarrow` and
  `\overleftrightarrow` have an arrow of fixed length there, and the label of `\xrightarrow` sits
  far from it. Firefox and Safari stretch them. `\overrightarrow` stretches in all three.
- **`\widetilde` does not stretch in Chrome**; it does in Firefox and Safari.
- **Accents were chosen for one font.** The characters behind `\hat`, `\tilde`, `\bar` and the
  others were checked with STIX Two Math in Chrome, Firefox and Safari; with another mathematical
  font their height may differ. `\acute` and `\grave` sit slightly high in Safari.
- **Rows of a ruled `array` are taller in Firefox** than in Chrome and Safari.
- **`\cancelto` has no arrow**: the value is a superscript of the struck formula.
- **A row break with a length, `\\[2pt]`, is accepted and the length is ignored.** This is the only
  place where something from the input does not reach the output.

## Use with gomdgo (planned)

`gomdgo` will hand formulas (`$…$`, `$$…$$`, a fenced `math` block) to a function supplied by the
caller, the same way it hands a `mermaid` block to `gomermaidgo`. The adapter lives in the
caller's module.

## Tests

```sh
go test ./...
```

What each test checks is described in `docs/testing.md` (in Polish, like the rest of the design
documents).

## License

Apache 2.0, see `LICENSE`.
