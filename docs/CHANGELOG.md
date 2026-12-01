# Changelog

Versions follow semantic versioning. In 0.x the API may grow; an incompatible change needs a decision record in
`docs/adr/`. Release tags are signed from v0.1.0 on.

## Unreleased

Nothing has been released yet. The first version, v0.1.0, will be tagged after a 24-hour fuzzing campaign on the
release candidate (`docs/adr/0009-pre-publication-fixes-and-level5-corpus.md`, point 8).

What it will contain:

- `formula.MathML(src, Options) ([]byte, error)`: a formula in a closed subset of LaTeX and amsmath (658 commands
  and 16 environments, `docs/commands.md`) to a MathML Core `<math>` element. `Options.Display` selects a displayed
  formula, `Options.Strict` rejects the shortcuts of Wikipedia's formula syntax, which are accepted by default.
- Errors of type `*formula.Error` with a fixed code, line, column and the command concerned; no partial output.
- Limits: `MaxInputLength` (65,536 bytes) and `MaxNestingDepth` (100).
- The command `cmd/gomathgo`.
- Not included: macros, `\tag` and equation numbering.
- Fixed before the release, found by the layout comparisons: `alignat` has no space between its column pairs,
  and a binary operator that follows only text or an empty group keeps its spacing (`form="infix"`).

On the main branch, planned for v0.2.0 (`docs/adr/0010-stage-b-svg-plan.md`):

- Package `mathsvg`: `FromMathML` typesets any MathML Core as a self-contained SVG (glyphs as paths, size in
  em, the colour and the baseline of the surrounding text), `FromLaTeX` does the same for a LaTeX formula. The
  layout follows the algorithms of the MathML Core specification with the constants of the OpenType MATH
  table of the font. What cannot be laid out is an error with a code and a position.
- `FromMathML` reads MathML written by other converters: `semantics` with annotations (of any content, HTML included), `class` and other
  attributes without an effect on layout, `mathvariant` with the values of MathML 3, CSS colour names, relative
  `scriptlevel`, `lspace` and `voffset` on `mpadded`, the table attributes of MathML 3 (`rowspacing`,
  `columnspacing`, `columnalign`, `rowlines`, `columnlines`, `frame`). Measured on the held-out corpus, it typesets
  99.9% of the MathML of pandoc, 99.0% of KaTeX, 88.1% of Temml and 73.1% of treeblood (`docs/comparison.md`).
- Package `fonts/stixtwo`: the STIX Two Math typeface (OFL 1.1) for the SVG output. A program that produces
  only MathML does not contain it.
- The command `gomathgo` converts LaTeX to MathML, LaTeX to SVG and MathML to SVG (`-from`, `-to`, `-font`).
