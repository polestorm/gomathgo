# Wymagania

Każde wymaganie ma identyfikator `PREFIKS-nnn`. Testy i pliki korpusu odwołują się do nich przez
`REQ: PREFIKS-nnn`; test `TestRequirementsCovered` sprawdza pokrycie w obie strony.

| Prefiks | Plik | Zakres |
|---|---|---|
| `API` | `api.md` | publiczne API, opcje, błędy i ich kody |
| `SYN` | `syntax.md` | składnia wejścia: grupy, polecenia, argumenty, środowiska, limity |
| `CMD` | `commands.md` | zamknięta lista poleceń i środowisk, ze znaczeniem i znakiem Unicode; z niej korzysta `godocxgo` |
| `MML` | `mathml.md` | postać wyniku MathML: dozwolone elementy i atrybuty, odwzorowanie konstrukcji |
| `FONT` | `font.md` | czytnik czcionki: metryki, mapa znaków, tabela MATH, odporność na błędny plik (etap B) |
| `MIN` | `mathml-input.md` | wejście MathML dla składu: słownik operatorów i czytnik zapisu (etap B) |
| `LAY` | `layout.md` | skład według MathML Core: tokeny, wiersz, indeksy… (etap B) |
| `SVG` | `svg.md` | postać wyniku SVG (etap B) |
| `SAFE` | `safety.md` | bezpieczeństwo wyniku (M2) |
| `DET` | `determinism.md` | powtarzalność, czas liniowy, odporność (M3, M4) |

Pliki powstają razem z etapami w `../docs/roadmap.md`.
