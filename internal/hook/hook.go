// Pakiet hook łączy pakiet formula z pakietem mathsvg bez poszerzania publicznego API: formula
// wpisuje tu zamianę LaTeX-u na MathML przeznaczony dla własnego składu.
package hook

// LayoutMathML zamienia wzór LaTeX na MathML dla własnego silnika składu. Różni się od wyniku
// formula.MathML tylko tam, gdzie ten jest dobrany pod usterki przeglądarek (docs/adr/0007-accents.md):
// \widetilde jest zapisane znakiem U+0303, który czcionka umie rozciągać.
var LayoutMathML func(src string, display, strict bool) ([]byte, error)
