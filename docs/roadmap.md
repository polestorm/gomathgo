# Plan etapów

| Etap | Zakres | Stan |
|---|---|---|
| 0 | szkielet: moduł, licencja, ADR 0001, rodowód, plan; potem repozytorium git i GitHub (prywatne) | zrobiony (2026-11-29): repozytorium `github.com/polestorm/gomathgo`, prywatne; GitHub Actions nie startuje (pytanie otwarte 14) |
| 1 | skaner i parser podzbioru LaTeX → drzewo wewnętrzne; błędy z kodem i pozycją; limity; testy M3–M5 | zrobiony (2026-11-29) |
| 2 | wyjście MathML Core dla trzonu: indeksy, ułamki, pierwiastki, symbole, litery greckie, funkcje, kroje, `\text`, odstępy; testy M1, M2 | zrobiony (2026-11-29) |
| 3 | reszta zakresu z ADR 0001: operatory n-arne z granicami, ograniczniki rozciągane, macierze i układy, akcenty, nakrycia, `\boxed`, `\phantom` | zrobiony (2026-11-29); postać wyniku w ADR 0002 |
| 4 | polecenie `cmd/gomathgo` (LaTeX → MathML), przykład adaptera do `gomdgo` w README, pomiar pokrycia M6 (`tools/coverage`) | częściowo (2026-11-29): polecenie jest; M6 zmierzone na dwóch wsadach: wzory z publicznych DOCX zamienione przez pandoc 1004 z 1014 (99,0%), wzory pisane ręcznie z Wikipedii 28 722 z 28 736 (99,95%; w trybie ścisłym 97,77%), korpus nauk fizycznych 12 962 z 12 990 (99,78%) jako kontrolny, po dopisaniu jego braków 99,91% (2026-11-30, ADR 0008), nowy korpus kontrolny (technika) 1498 z 1498; próg M6 99% na korpusie kontrolnym spełniony; `docs/coverage.md`, ADR 0003–0006; przykład adaptera czeka na `Config.Math` w `gomdgo`, trzeci pomiar na wzory LaTeX z `godocxgo` |
| 5 | `tools/compare` i `docs/comparison.md`: porównanie z KaTeX, Temml, pandoc (M7); korpus publiczny z manifestem | zrobiony (2026-11-29): porównanie z treeblood, KaTeX, Temml i pandoc na czterech wsadach, wynik w `docs/results/compare.*`; porównanie składu w Chrome (`-layout`, `docs/results/layout.*`), po którym poprawiono akcenty (ADR 0007) |
| 6 | fuzzing 24 h, pierwsze wydanie (MathML), publikacja | w toku (2026-11-30): Firefox sprawdzony (ADR 0008), nazwa pakietu `formula` potwierdzona; ADR 0002–0004, 0007 i 0009 przyjęte; poprawki składu, kolory i korpus kontrolny poziomu 5 (107 241 wzorów, 99,88%) zrobione; repozytorium publiczne od 2026-11-30 (temat `gogo`, CI); zostają: kampania 24 h na nowych Makach, potem tag `v0.1.0` |
| 7 | etap B, część pierwsza (plan w ADR 0010, etapy B0–B3): decyzje i szkielet, czytnik czcionki (metryki, zarysy, tabela MATH), pudełka i zapis SVG, wzory w wierszu, indeksy, ułamki, pierwiastki, operatory z granicami, ograniczniki rozciągane | w toku (2026-11-30): czcionka w repozytorium, czytnik czcionki gotowy (tabele, `cmap`, metryki, MATH, zarysy CFF, `ssty`); czytnik MathML i słownik operatorów gotowe (`internal/mathml`); pierwsza wersja składu i zapisu SVG (`internal/layout`: cały zakres MathML, który wydajemy; skład przyjmuje wszystkie wzory pięciu korpusów bez błędu i bez przybliżeń); publiczny pakiet `mathsvg` i trzy drogi polecenia (LaTeX → MathML, LaTeX → SVG, MathML → SVG); pierwszy pomiar M8 wobec Chrome: 98,97% porównywalnych wzorów korpusu poziomu 5 w granicach 5% (`docs/comparison.md`); wejściem składu będzie MathML Core (ADR 0010, „Zmiana po rozmowie”) |
| 8 | etap B, część druga (B4–B7): akcenty i nakrycia, tabele, pomiar M8 z odniesieniami (przeglądarka z tą samą czcionką, MathJax), próba w `gopdfgo`, wydanie `v0.2.0` z SVG | w toku (2026-11-30): B4 i B5 zrobione, M8 zmierzone wobec Chrome; próba w `gopdfgo` zrobiona; pomiar czasu i rozmiarów powtórzony; obcy MathML (ADR 0011): skład przyjmuje 99,94% wyniku pandoc, 98,98% KaTeX, 88,09% Temml, 73,13% treeblood na korpusie kontrolnym; MathJax jako drugie odniesienie zrobione (szerokości w granicach 20% mediany dla 98% wzorów; znaleziona i poprawiona tolerancja ogranicznika, `LAY-019`); porównanie obrazów z Chrome zrobione (98,42% wzorów porównywalnych korpusu poziomu 5 pokrywa się w granicach 0,05 em; wymiary: 98,47% w granicach 2%); znaleziona i poprawiona postać operatora po tekście (`MML-012`); zostają: kampania fuzzingu, wydanie |

## Prace u sąsiadów (poza tym repozytorium)

| Gdzie | Co | Zależność |
|---|---|---|
| `gomdgo` | składnia `$…$`, `$$…$$`, blok `math`; pole `Config.Math`; ADR odwracający wykluczenie wzorów; nowy przebieg K5 | niezależne od etapów tutaj; potrzebne przed etapem 4 |
| `godocxgo` | drzewo Office Math w modelu i jego zapis w LaTeX (pytanie otwarte 12 tamże); pomiar na 1020 wzorach | potrzebuje listy poleceń z etapów 2–3, żeby pisać tylko to, co `gomathgo` rozumie |
| `gopressgo`, QMS.Studio | adapter `gomdgo` → `gomathgo`, zachowanie zastępcze przy błędzie | po etapie 4 |
| `gopeekgo` | wzory w podglądzie (MathML wystarcza, WebKit go składa) | po etapie 4 |

## Szacunek nakładów

Szacunek z sesji `gomdgo` (2026-11-29, nie pomiar), w dniach pracy sesji:

| Zakres | Nakład |
|---|---|
| etapy 1–3 (parser i MathML) | 3–5 dni |
| etapy 4–5 (polecenie, pokrycie, porównania) | 2–3 dni |
| etap 6 | 1 dzień + 24 h fuzzingu |
| etapy 7–8 (SVG) | 5–7 tygodni według rozpisania w ADR 0010 (wcześniej 3–5); największe ryzyko |
| `gomdgo` (u sąsiada) | 1–2 dni + 24 h fuzzingu |
| `godocxgo` (u sąsiada) | 3–5 dni |

Etapy 1–6 razem z pracami u sąsiadów dają działający łańcuch DOCX → Markdown → HTML w około dwa tygodnie.
