# ADR 0001: zakres i kryteria przyjęcia

Data: 2026-11-29. Stan: **robocze** w części dotyczącej etapu B (pytania otwarte 3 i 4); zakres i postać
etapu A potwierdzają przyjęte ADR 0002–0009.

Uwagi (2026-11-30): kolory z punktu 3 („poza zakresem”) dodał ADR 0006 (nazwy ze stałej listy). `\tag`,
`\label` i `\ref` zostają poza zakresem pierwszego wydania (decyzja właściciela): `\label` i `\ref`
wymagają wiedzy o całym dokumencie, a `\tag` wróci, gdy `godocxgo` pokaże, że numery równań przychodzą jako
część wzoru.

## Kontekst

`gomdgo` celowo nie obsługuje wzorów, `godocxgo` rozpoznaje równania Office Math, ale nie przenosi ich budowy
(strata `math-dropped`, 1020 wzorów w jego korpusie), a `gopdfgo` nie składa MathML. Pierwszy odbiorca
łańcucha, QMS.Studio, przenosi dokumenty DOCX do Markdown i potrzebuje pokazać choć część równań.
Właściciel wskazał kierunek 2026-11-29: osobna biblioteka, podpinana do `gomdgo` tak jak `gomermaidgo`.

## Decyzja

1. **Wejście: podzbiór LaTeX w trybie matematycznym.** To zapis zastany: rozumieją go GitHub i pandoc,
   a pandoc wydaje go z DOCX, więc porównanie staje się możliwe. Nie wymyślamy własnego zapisu.
2. **Pierwszy zakres podzbioru** wyznaczają konstrukcje, które umie Office Math, bo stamtąd przyjdą pierwsze
   wzory:
   - indeksy górne i dolne, także jednocześnie i przed podstawą;
   - ułamki (`\frac`, `\dfrac`, `\tfrac`, `\binom`), pierwiastki (`\sqrt` ze stopniem);
   - operatory n-arne z granicami (`\sum`, `\prod`, `\int`, `\oint`, `\bigcup`…), `\limits` i `\nolimits`;
   - ograniczniki rozciągane (`\left … \middle … \right`) i stałej wielkości (`\big`…);
   - macierze i układy (`matrix`, `pmatrix`, `bmatrix`, `vmatrix`, `cases`, `aligned`, `array`);
   - akcenty i nakrycia (`\hat`, `\bar`, `\vec`, `\tilde`, `\dot`, `\overline`, `\underline`, `\overbrace`,
     `\underbrace`);
   - nazwy funkcji (`\sin`, `\lim`, `\operatorname`), litery greckie, symbole relacji, działań i strzałek;
   - kroje (`\mathrm`, `\mathbf`, `\mathit`, `\mathbb`, `\mathcal`, `\mathfrak`, `\mathsf`, `\mathtt`),
     tekst (`\text`), odstępy (`\,`, `\;`, `\quad`…), `\phantom`, ramka (`\boxed`).
   Pełna lista powstaje w `requirements/` razem z etapami; każda pozycja ma wymaganie i plik korpusu.
3. **Poza zakresem:** makra i definicje (`\def`, `\newcommand`, `\let`), tryb tekstowy LaTeX poza `\text`,
   pakiety, numeracja i odsyłacze do równań (`\label`, `\ref`, `\tag` do rozstrzygnięcia: pytanie 5), kolory
   i dowolne atrybuty HTML, diagramy przemienne, chemia (`mhchem`), wejście MathML i AsciiMath.
4. **Wynik, etap A: MathML Core.** Element `<math>` z atrybutem `display`, tylko elementy i atrybuty ze stałej
   listy. Przeglądarki składają go same, więc etap A nie potrzebuje czcionek ani silnika układu.
5. **Wynik, etap B: SVG.** Własny silnik składu według reguł TeX-a (The TeXbook, dodatek G) i stałych z tabeli
   OpenType MATH wybranej czcionki. SVG proste, jak w `gomermaidgo`: bez CSS, skryptów i `foreignObject`.
   Etap B zaczynamy dopiero po zamknięciu etapu A; czcionka i postać glifów to pytanie otwarte 3.
6. **API (robocze):** `formula.MathML(src string, opt Options) ([]byte, error)` i później `formula.SVG`.
   `Options.Display` rozróżnia wzór w wierszu i wystawiony. Drzewo wzoru zostaje wewnętrzne, dopóki nie
   pojawi się odbiorca, który go potrzebuje.
7. **Błędy:** typ `*Error` ze stałym kodem (`unknown-command`, `unbalanced-braces`, `nesting-too-deep`,
   `input-too-long`…), wierszem, kolumną i nazwą polecenia. Biblioteka nie wydaje wyniku częściowego.
   Co pokazać zamiast wzoru (np. źródło w `<code>`), rozstrzyga wywołujący.
8. **Bezpieczeństwo i odporność:** brak makr, więc wzór nie rozwija się bez ograniczeń; jedno przejście po
   wejściu; limit głębokości zagnieżdżenia i długości wejścia; żadnego dostępu do plików ani sieci.
9. **Dołączanie:** biblioteka nie importuje `gomdgo`. Adapter (kilka wierszy) leży w module odbiorcy, tak jak
   adaptery `gomermaidgo` i `gohighlightgo`. Wymaga to nowego punktu rozszerzenia w `gomdgo`
   (`notes-from-gomdgo.md`).
10. **Licencja:** Apache 2.0; repozytorium najpierw prywatne, po realizacji publiczne.

## Kryteria przyjęcia

| # | Kryterium | Miara | ROADIE |
|---|---|---| --- |
| M1 | każda obsługiwana konstrukcja ma wymaganie i plik korpusu | `TestCorpus`, `TestRequirementsCovered` | R |
| M2 | wynik tylko z elementów i atrybutów ze stałej listy; tekst z wejścia zapisany bezpiecznie | `TestSafeOutput`, `FuzzMathML` | I |
| M3 | czas liniowy dla danych złośliwych; fuzzing ≥ 24 h bez paniki na kandydacie do wydania | `TestPathological`, `FuzzMathML` | I |
| M4 | wynik powtarzalny co do bajta | `TestDeterministic` | D |
| M5 | konstrukcja nieobsługiwana daje błąd z kodem i pozycją | `TestErrors` | I |
| M6 | pokrycie korpusu publicznego (odsetek wzorów bez błędu) zmierzone; próg ustalamy po pierwszym pomiarze | `tools/coverage` | R |
| M7 | porównanie z odniesieniami powtarzalne z zewnątrz | `tools/compare`, `docs/comparison.md` | R, E |
| M8 | (etap B) skład SVG zgodny z odniesieniem w granicach progu | `tools/compare` | R |

## Odniesienia do porównań

Wszystkie wyłącznie jako czarna skrzynka (`../provenance.md`); wersje przypinamy w `docs/comparison.md`.

| Narzędzie | Rola w porównaniu |
|---|---|
| KaTeX | szybkość, pokrycie poleceń, jakość składu (HTML i MathML) |
| MathJax | wyjście SVG: odniesienie dla etapu B |
| Temml | LaTeX → MathML: najbliższy odpowiednik etapu A |
| pandoc (texmath) | LaTeX → MathML oraz DOCX → LaTeX; odniesienie dla całego łańcucha z `godocxgo` |
| biblioteki Go (do sprawdzenia w etapie 5: `go-latex/latex`, opakowania KaTeX i MathJax dla goldmark) | co istnieje w Go i ile kosztuje (zależności, cgo, rozmiar) |

Wsad do porównań musi być publiczny: korpus własny w repozytorium oraz wzory z publicznej części korpusu
`godocxgo` po zamianie na LaTeX, pobierane z manifestu. Dokumentów QMS w porównaniach nie używamy.

## Skutki

- Etap A daje działający łańcuch DOCX → Markdown → HTML bez czcionek i bez silnika składu.
- Wzory w PDF czekają na etap B albo na inną decyzję w `gopdfgo` (pytanie otwarte 4).
- Zamknięta lista poleceń oznacza, że część wzorów pisanych ręcznie da błąd; miarą jest M6, a nie obietnica
  pełnego LaTeX-a.
