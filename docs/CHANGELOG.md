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
- Not included: SVG output, macros, `\tag` and equation numbering.
