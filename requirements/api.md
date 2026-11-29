# Wymagania: publiczne API i błędy

Źródło: ADR 0001 (punkty 6 i 7), ADR 0002.

| Id | Wymaganie |
|---|---|
| API-001 | `formula.MathML(src, opt)` zwraca jeden element `<math>` z atrybutami `xmlns="http://www.w3.org/1998/Math/MathML"` oraz `display="block"` (gdy `Options.Display`) albo `display="inline"`. Wynik nie ma deklaracji XML, komentarzy ani białych znaków między elementami. |
| API-002 | Wzór jest przyjmowany w całości albo odrzucany w całości: przy błędzie wynik jest pusty (`nil`), nigdy częściowy. |
| API-003 | Błąd ma typ `*formula.Error` z polami `Code`, `Line`, `Column`, `Command`, `Detail`. Lista kodów jest stała: `input-too-long`, `nesting-too-deep`, `invalid-character`, `unsupported-character`, `unknown-command`, `unknown-environment`, `unbalanced-braces`, `unbalanced-delimiters`, `unbalanced-environment`, `invalid-delimiter`, `missing-argument`, `invalid-argument`, `double-superscript`, `double-subscript`, `misplaced-limits`, `misplaced-alignment`. |
| API-004 | `Line` i `Column` liczymy od 1; kolumna liczy znaki Unicode (punkty kodowe), nie bajty. Pozycja wskazuje element, który jest przyczyną błędu; dla konstrukcji niezamkniętej (`{`, `\left`, `\begin`) wskazuje jej otwarcie. |
| API-005 | Komunikat błędu jest po angielsku i ma postać `formula: wiersz:kolumna: kod[: polecenie][: wyjaśnienie]`. |
| API-006 | `Options.Strict` ogranicza wejście do LaTeX-a i amsmath: skróty Wikipedii (CMD-042) dają wtedy `unknown-command` z wyjaśnieniem, a jako ogranicznik `invalid-delimiter`. Bez `Strict` są przyjmowane. Dla wzoru bez skrótów wynik w obu trybach jest ten sam. |
