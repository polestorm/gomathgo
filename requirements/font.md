# Wymagania: czytnik czcionki (etap B)

Źródło: specyfikacja OpenType (układ pliku, `cmap`, `head`, `hhea`, `hmtx`, `maxp`, `MATH`). Plan: ADR 0010.

| Id | Wymaganie |
|---|---|
| FONT-001 | Czytnik czyta czcionkę OpenType z zarysami TrueType albo CFF: katalog tabel, jednostki na em, wysokość i głębokość pisma, liczbę glifów, szerokości glifów. |
| FONT-002 | Znak Unicode jest zamieniany na numer glifu według podtabeli `cmap` formatu 12, a gdy jej nie ma, formatu 4; znak, którego czcionka nie ma, daje glif 0. |
| FONT-003 | Z tabeli `MATH` czytane są wszystkie stałe składu (MathConstants, 56 wartości w kolejności specyfikacji). |
| FONT-004 | Z tabeli `MATH` czytane są dane glifów: poprawka kursywy, punkt zaczepienia akcentu i zbiór wysokich kształtów. |
| FONT-005 | Z tabeli `MATH` czytane są sposoby wzrostu glifu w pionie i w poziomie: warianty z rozmiarem oraz złożenie z części (łączniki, pełna długość, część powtarzalna) i najmniejsza zakładka części. |
| FONT-006 | Błędny albo obcięty plik daje błąd `ErrMalformed`, nigdy panikę ani odczyt poza danymi; liczniki z pliku są ograniczone. Czytnik ma własny fuzzing. |
| FONT-007 | Plik czcionki w repozytorium (`fonts/stixtwo`) jest niezmienioną kopią pliku wydawcy; pilnuje tego skrót SHA-256. Pakiet `formula` go nie importuje. |
