# Testy i pomiary

Stan 2026-11-29: etapy 1–3 (parser i MathML Core). Układ wzorujemy na `../gomermaidgo/docs/testing.md`
i `../gomdgo/docs/testing.md`. Wszystkie testy uruchamia `go test ./...`.

## Testy

| Test | Kryterium | Co sprawdza |
|---|---|---|
| `TestCorpus` | M1 | pliki `testdata/corpus/*.tex` z oczekiwanym wynikiem `*.mathml`; `go test ./formula -update` przepisuje wzorce |
| `TestRequirementsCovered` | M1 | każde wymaganie z `requirements/` ma test albo plik korpusu i odwrotnie; każdy plik korpusu zaczyna się wierszem `% REQ:` |
| `TestCommandsCovered` | M1 | każde polecenie, środowisko i ogranicznik z zamkniętej listy występuje w korpusie |
| `TestCommandListDocumented` | M1 | lista poleceń w `requirements/commands.md` jest zgodna z tabelami w kodzie (`-update` ją przepisuje) |
| `TestSymbolTable` | M1 | każde polecenie symbolu daje jeden znak Unicode |
| `TestSafeOutput` | M2 | wynik całego korpusu i wejść wrogich: poprawny XML, tylko elementy, atrybuty i wartości ze stałej listy (`allowedOutput`), tekst tylko w elementach znakowych |
| `TestCheckOutputRejects` | M2 | sprawdzian wyniku odrzuca to, przed czym broni |
| `TestPathological` | M3 | 48 wzorców złośliwych: czas dla 800 kB najwyżej 12 razy dłuższy niż dla 200 kB (wzrost kwadratowy dałby 16), wynik najwyżej 150 razy dłuższy od wejścia |
| `TestLimits` | M3 | limit długości i głębokości; każda konstrukcja zagnieżdżająca liczy się do głębokości |
| `TestDeterministic` | M4 | 21 przebiegów korpusu daje ten sam wynik bajt w bajt |
| `TestErrors` | M5 | każdy z 16 kodów błędu ma przypadek z wierszem, kolumną i poleceniem; przy błędzie nie ma wyniku |
| `FuzzMathML` | M2, M3 | dowolne wejście: bez paniki; błąd ma znany kod i pozycję w wejściu; wynik przechodzi sprawdzian, mieści się w granicy rozmiaru i jest powtarzalny |
| `TestRun` (`cmd/gomathgo`) | — | polecenie: argumenty, wejście standardowe, kody wyjścia |

Fuzzing według reguły globalnej: kampanie na stacji M5 Pro przez `~/fuzz/queue.sh` (skrypt zadania:
`tools/fuzz/run.sh`), lokalnie tylko krótkie przebiegi (≤ 2 min, `-parallel 2`). Od 2026-12-01 każdy przebieg
fuzzingu i każdy przebieg korpusów dopisujemy do `docs/test-log.md` (po angielsku, reguła wspólna rodziny);
tabela niżej zostaje jako zapis sprzed tej daty.

## Korpus

- własny, w `testdata/corpus/`, po jednym wzorze na plik, z odwołaniem `REQ:` do wymagania;
- publiczny do pomiaru pokrycia (M6) i porównań (M7): wzory Office Math z 79 publicznych dokumentów DOCX
  (manifest `testdata/public/sources.json` z adresami i sumami SHA-256), zamienione na LaTeX przez pandoc;
  narzędzie `tools/coverage` (`fetch`, `extract`, `measure`), metoda w `docs/coverage.md`, decyzje w ADR 0003.
  Treści wzorów nie ma w repozytorium; wynik wskazuje wzór przez plik, numer i skrót;
- publiczny kontrolny: 12 990 wzorów z 434 artykułów Wikipedii o naukach fizycznych
  (`testdata/public/wikipedia-physical.json`, `-corpus wikipedia-physical`); **według tego korpusu niczego
  nie dopisujemy**, inaczej przestaje być kontrolny;
- publiczny, pisany ręcznie: 28 736 wzorów ze znaczników `<math>` w 276 artykułach angielskiej Wikipedii
  (manifest `testdata/public/wikipedia.json` z numerami wersji i sumami), `tools/coverage -corpus wikipedia`,
  decyzje w ADR 0004.

Dokumenty prywatne (np. QMS) nie wchodzą do korpusu ani do porównań.

## Pomiary

| Data | Commit | M1 (konstrukcje z testem) | M6 (pokrycie korpusu) | Uwagi |
|---|---|---|---|---|
| 2026-11-29 | — | 0 | — | szkielet |
| 2026-11-29 | `e6ec3fe` | 68 wymagań, 66 plików korpusu, 539 poleceń i 11 środowisk, wszystkie z testem | — (czeka na wzory LaTeX z `godocxgo`) | etapy 1–3; pokrycie instrukcji pakietu `formula` 97,0% (`go test -cover`); Go 1.26.6, darwin/arm64 |
| 2026-11-29 | `eaf2287` | 68 wymagań, 66 plików korpusu, 545 poleceń i 11 środowisk, wszystkie z testem | 1004 z 1014 wzorów (99,0%); różnych: 365 z 372 (98,1%); wzory z 79 publicznych DOCX zamienione przez pandoc 3.14 (`docs/coverage.md`, `docs/results/coverage.*`) | etapy 4–5; pierwszy pomiar przed dodaniem sześciu relacji: 1003 z 1014 (98,9%); M7: `docs/comparison.md`, `docs/results/compare.*`; Go 1.22.12 sprawdzone lokalnie (`go vet`, `go test`) |
| 2026-11-29 | `08ea633` | 73 wymagania, 81 plików korpusu, 580 poleceń i 16 środowisk, wszystkie z testem | Word: 1004 z 1014 (99,0%); Wikipedia (pisane ręcznie): 28 025 z 28 736 (97,5%), różnych 17 588 z 18 110 (97,1%) (`docs/coverage.md`, `docs/results/coverage*.{txt,tsv}`) | rozszerzenie zakresu według pomiaru (ADR 0004); pierwszy pomiar Wikipedii przed rozszerzeniem: 94,1%; M7 na trzech wsadach: `docs/comparison.md`; pokrycie instrukcji pakietu `formula` 97,3% |
| 2026-11-29 | `fc58052` | 75 wymagań, 82 pliki korpusu, 651 poleceń (580 LaTeX i amsmath, 71 skrótów Wikipedii) i 16 środowisk, wszystkie z testem | Word: 1004 z 1014 (99,0%) w obu trybach; Wikipedia: 28 651 z 28 736 (99,7%) domyślnie, 28 025 (97,5%) w trybie ścisłym | skróty Wikipedii domyślnie, `Options.Strict` je wyłącza (ADR 0005, `TestStrict`); M7 powtórzone: `docs/comparison.md` |
| 2026-11-29 | `a41d9c5` | 77 wymagań, 84 pliki korpusu, 654 polecenia (583 LaTeX i amsmath, 71 skrótów Wikipedii) i 16 środowisk, wszystkie z testem | Word: 1004 z 1014 (99,01%) w obu trybach; Wikipedia: 28 722 z 28 736 (99,95%) domyślnie, 28 096 (97,77%) w trybie ścisłym | kolor z listy nazw i kreski w `array` (ADR 0006); granica rozmiaru wyniku 150 zamiast 100; wynik na Wikipedii osiągnięty przez dopasowanie do tego korpusu, nie jest prognozą dla innych źródeł; pokrycie instrukcji 97,3%; M7 powtórzone |
| 2026-11-29 | `0ef86fb` | 77 wymagań, 84 pliki korpusu, 654 polecenia i 16 środowisk | **korpus kontrolny** (Wikipedia, nauki fizyczne, 434 artykuły, nic według niego nie dopisano): 12 962 z 12 990 (99,78%), w trybie ścisłym 12 904 (99,34%); pozostałe korpusy bez zmian | akcenty i dopiski poprawione po porównaniu składu (ADR 0007); skład: `docs/comparison.md`, rozdział „Layout”, `docs/results/layout.*`; pliki `.tsv` wyników zawierają już tylko wzory z błędem |
| 2026-11-30 | `3eaaa9b` | 78 wymagań, 86 plików korpusu, 658 poleceń (587 LaTeX i amsmath, 71 skrótów Wikipedii) i 16 środowisk | **nowy korpus kontrolny** (Wikipedia, technika, 102 artykuły): 1498 z 1498 (100%), tryb ścisły 1497 (99,93%); nauki fizyczne po dopisaniu braków: 12 978 z 12 990 (99,91%); matematyka: 28 724 z 28 736 (99,96%); Word bez zmian | `\cancel`, `\cancelto`, `\lessapprox`, `\gtrapprox`, argument tekstowy bez klamer (ADR 0008); korpus nauk fizycznych przestał być kontrolny; nowy korpus jest mały (jeden wzór to 0,07 punktu); Firefox 161 sprawdzony; próg M6: 99% na korpusie kontrolnym (decyzja właściciela) |
| 2026-11-30 | `35ed19a` (pomiar), `29620aa` (porównania) | 78 wymagań, 87 plików korpusu, 658 poleceń i 16 środowisk | **korpus kontrolny poziomu 5** (Wikipedia, siedem list, 2098 artykułów): 107 113 z 107 241 (99,88%), tryb ścisły 105 173 (98,07%); technika 1498 z 1498; nauki fizyczne 12 978 z 12 990; matematyka 28 724 z 28 736; Word 1004 z 1014 (bez zmian) | sąsiednie relacje bez odstępu, odstęp przy kreskach `array` (Firefox), kolory `Brown` i `OliveGreen` według xcolor (ADR 0009); na korpusie poziomu 5: treeblood 99,86%, Temml 99,11%, KaTeX 99,00%, pandoc 97,27%; porównanie składu powtórzone, podejrzane wzory korpusu własnego i „techniki” przeczytane (te same co wcześniej, bez `:=`) |
| 2026-11-30 | `4448b1d` | bez zmian | bez zmian | obcy MathML w składzie SVG (`tools/compare -foreign`, korpus poziomu 5): pandoc 99,94%, KaTeX 93,86%, Temml 88,09%, treeblood 73,13% (ADR 0011); po dopisaniu atrybutów tabel MathML 3 (commit `5e4742b`) KaTeX 98,98%; `tools/compare` powtórzone na wolnej maszynie (commit `996971c`) |
| 2026-11-30 | `b1a01f8` | bez zmian | bez zmian | M8, drugie odniesienie (`tools/compare -mathjax`, MathJax 4.1.3, korpus poziomu 5, 63 631 wzorów): szerokość w granicach 20% mediany stosunku dla 98,04% wzorów porównywalnych z Chrome i 98,64% pozostałych, wysokość 90,56% i 85,47%; po dodaniu tolerancji ogranicznika TeX-a (`LAY-019`); `tools/svglayout` powtórzone, liczby wobec Chrome bez zmian |
| 2026-11-30 | `312c259` | bez zmian (wzorzec `alignat` zmieniony) | bez zmian | `alignat` bez odstępu między parami kolumn; powtórzone `tools/compare -layout`, `-mathjax` i `tools/svglayout`: liczby bez istotnej zmiany (pojedyncze wzory), `alignat` nie jest już wśród odstających od MathJax |
| 2026-11-30 | `330db0e` | 79 wymagań z testem dla MathML (doszło `MML-012`), 88 plików korpusu | bez zmian | M8, obrazy (`tools/svglayout -images`, korpus poziomu 5): 98,42% z 41 820 wzorów porównywalnych z wynikiem ≥ 0,99, 99,72% ≥ 0,90; wymiary wobec Chrome po poprawce trybu porównawczego: 90,70% w granicach 1%, 98,47% w 2%, 99,77% w 5%; poprawiona postać operatora po tekście i po pustej grupie |

## Fuzzing

| Data | Commit | Host i sprzęt | Przebieg | Wynik |
|---|---|---|---|---|
| 2026-11-29 | przed `e6ec3fe` (ten sam kod) | Mac, Apple M4, darwin/arm64 | `go test ./formula -run '^$' -fuzz FuzzMathML -fuzztime 90s -parallel 2` (krótki przebieg kontrolny) | 6 566 746 wykonań, 446 nowych wejść, bez awarii |
| 2026-11-29 | `e6ec3fe` | Mac, Apple M4, darwin/arm64, zasilanie sieciowe | `go test ./formula -run '^$' -fuzz FuzzMathML -fuzztime 20m -parallel 2` (za zgodą właściciela) | 76 980 841 wykonań, 182 nowe wejścia (razem 727), bez awarii |
| 2026-11-29 | `08ea633` (kod parsera po rozszerzeniu) | Mac, Apple M4, darwin/arm64 | `go test ./formula -run '^$' -fuzz FuzzMathML -fuzztime 100s -parallel 2` (krótki przebieg kontrolny) | 6 588 026 wykonań, 48 nowych wejść (razem 790), bez awarii |
| 2026-11-29 | `104f8c9` | Mac, Apple M4, darwin/arm64, zasilanie sieciowe | `go test ./formula -run '^$' -fuzz FuzzMathML -fuzztime 15m -parallel 2` (za zgodą właściciela, po rozszerzeniu parsera) | 72 519 039 wykonań, 68 nowych wejść (razem 858), bez awarii |
| 2026-11-29 | `a41d9c5` | Mac, Apple M4, darwin/arm64, zasilanie sieciowe | `go test ./formula -run '^$' -fuzz FuzzMathML -fuzztime 15m -parallel 2` (za zgodą właściciela, po dodaniu skrótów Wikipedii, koloru i kresek w `array`; w tle biegły krótkie testy) | 43 787 676 wykonań, 64 nowe wejścia (razem 956), bez awarii |
| 2026-11-30 | `eaed3ab` | Mac, Apple M4, darwin/arm64, zasilanie sieciowe | `go test ./formula -run '^$' -fuzz FuzzMathML -fuzztime 15m -parallel 4` (za zgodą właściciela, po zmianie akcentów i `\overset`, ADR 0007) | 106 496 434 wykonania, 65 nowych wejść (razem 1021), bez awarii |
| 2026-11-30 | `f1976e3` | Mac, Apple M4, darwin/arm64, zasilanie sieciowe | `go test ./formula -run '^$' -fuzz FuzzMathML -fuzztime 110s -parallel 2` (krótki przebieg kontrolny po dodaniu `\cancel` i argumentu tekstowego bez klamer) | 7 328 732 wykonania, 15 nowych wejść (razem 1041), bez awarii |
| 2026-11-30 | `312c259` | Mac, Apple M4, darwin/arm64, zasilanie sieciowe | po 5 min, `-parallel 4` (za zgodą właściciela, po poprawce `alignat`, tolerancji ogranicznika i obcym MathML): `go test ./formula -run '^$' -fuzz FuzzMathML`, `go test ./mathsvg -run '^$' -fuzz FuzzFromLaTeX`, to samo dla `FuzzFromMathML` | 31 341 897, 6 360 309 i 29 840 957 wykonań; 15, 367 i 41 nowych wejść; bez awarii |
| 2026-11-30 | `4448b1d` | Mac, Apple M4, darwin/arm64, zasilanie sieciowe | `go test ./mathsvg -run '^$' -fuzz FuzzFromMathML -fuzztime 60s -parallel 2` (po dodaniu obcego MathML, ADR 0011) | 3 506 754 wykonania, 5 nowych wejść, bez awarii |
| 2026-11-30 | etap B (`cd2e70a`) | Mac, Apple M4, darwin/arm64, zasilanie sieciowe | `go test ./mathsvg -run '^$' -fuzz FuzzFromLaTeX -fuzztime 60s -parallel 2` i to samo dla `FuzzFromMathML` (50 s) | 647 542 i 2 281 745 wykonań, bez awarii; wcześniejszy przebieg `FuzzFromLaTeX` znalazł ujemną szerokość dla `\!` (poprawione, ziarno w `mathsvg/testdata/fuzz`) |
| 2026-11-30 | etap B1b | Mac, Apple M4, darwin/arm64, zasilanie sieciowe | `go test ./internal/mathml -run '^$' -fuzz FuzzParse -fuzztime 45s -parallel 2` (czytnik MathML, z odczytem zapisanego drzewa) | 8 708 867 wykonań, bez awarii |
| 2026-11-30 | etap B1 | Mac, Apple M4, darwin/arm64, zasilanie sieciowe | `go test ./internal/opentype -run '^$' -fuzz FuzzOutline -fuzztime 40s -parallel 2` (zarysy CFF z uszkodzonej czcionki) | bez awarii |
| 2026-11-30 | etap B1 | Mac, Apple M4, darwin/arm64, zasilanie sieciowe | `go test ./internal/opentype -run '^$' -fuzz FuzzParse -fuzztime 40s -parallel 2` (czytnik czcionki) | 6 077 693 wykonania, bez awarii |
| 2026-11-30 | `29620aa` | Mac, Apple M4, darwin/arm64, zasilanie sieciowe | `go test ./formula -run '^$' -fuzz FuzzMathML -fuzztime 100s -parallel 2` (krótki przebieg kontrolny po zmianie odstępów relacji i komórek `array`) | 7 155 153 wykonań, bez awarii |

Kampania 24 h (kryterium M3, etap 6) została zlecona 2026-11-30 na stacji M5 Pro (Mac mini, Apple M5 Pro,
15 rdzeni, darwin/arm64) dla commita `ef86aa5` (w kolejce pod nazwą zadania `bacd0c5`, przestawione po poprawce koloru SVG): sześć fuzzerów jednocześnie przez 1440 minut, razem 10
workerów (`FuzzMathML` 2, `FuzzFromLaTeX` 3, `FuzzFromMathML` 2, `FuzzParse` w `internal/mathml` 1, `FuzzParse`
i `FuzzOutline` w `internal/opentype` po 1), binarki zbudowane z `-fuzz`. Zadanie czeka w kolejce za kampaniami
`gozipgo` i `gobarcodego`; wynik dopiszemy do tabeli wyżej po zakończeniu.

## Skład w przeglądarce

Wynik korpusu obejrzany 2026-11-29 w Chrome na macOS (strona z plikami `*.mathml`, pomiar położenia
elementów skryptem). Ustalenia zapisane w ADR 0002, punkt 6.

WebKit sprawdzony 2026-11-29 (macOS 27.0.1, WebKit 22625.1.29, `WKWebView` poza ekranem, czcionka systemowa;
położenia elementów odczytane skryptem `getBoundingClientRect` i obejrzany zrzut strony). Dwanaście wzorów
z wyniku `cmd/gomathgo -display`:

| Co | Wynik w WebKit |
|---|---|
| `aligned`: kolumna prawa do prawej, lewa do lewej, bez odstępu między nimi | zgodne: prawe krawędzie treści równe krawędzi komórki, znak `=` zaczyna się na styku |
| `cases`: obie kolumny do lewej | zgodne |
| `array` z `{lcr}` | zgodne: lewa, środek, prawa |
| `matrix` | kolumny wyśrodkowane |
| `\!` (odstęp ujemny przez `margin-left`) | działa: następny znak przesunięty w lewo o 0,1667 em |
| `\,` | 0,1667 em |
| `\boxed` | ramka i odstęp wewnętrzny są |
| `\big`, `\Big`, `\bigg`, `\Bigg` | wysokości rosną kolejno |
| `\left( \frac{a}{b} \right)` | nawiasy rozciągnięte na wysokość ułamka |
| `x = -y + \sin x` | minus bez odstępów, `=` i `+` z odstępami, odstęp po nazwie funkcji |
| `\sum` i `\int` w trybie wystawionym | granice sumy nad i pod znakiem, granice całki z boku |

Konstrukcje z ADR 0004 obejrzane w WebKit tego samego dnia (zrzut strony, siedem wzorów): strzałki
`\xrightarrow` i `\xleftarrow` rozciągają się do szerokości napisów nad i pod nimi; `\over`, `\choose`,
`\atop` i `\cfrac` składają się jak `\frac`; znaki `\not` z własną postacią i z ukośnikiem łączącym są
czytelne; `smallmatrix` jest mniejsza od `pmatrix`; `\mathrel`, `\mathbin` i `\mathop` mają odstępy;
przełączniki kroju i `\operatorname` z dowolnym argumentem działają. Do poprawienia: w `align` z dwiema
parami kolumn odstęp między parami wynosi ok. 0,8 em (suma domyślnych odstępów komórek), w amsmath jest
wyraźnie szerszy.

Kolor i kreski w `array` (ADR 0006) obejrzane w WebKit tego samego dnia: kreski pionowe i poziome są ciągłe
między komórkami, kolory `red`, `blue`, `RoyalBlue`, `RedOrange`, `OliveGreen` zgodne z nazwami, kolor obejmuje
pierwiastek, kreskę ułamka i operator z granicami. W Chrome tych dwóch konstrukcji nie sprawdzono.

Firefox 161 sprawdzony 2026-11-30 (zrzuty tej samej strony z Chrome 158, Firefoksa 161 i WebKit, czcionka
STIX Two Math; tabela w ADR 0008): akcenty, nakrycia, dopiski, wyrównanie, kolor, ramka, odstęp ujemny,
`\big…` i `\cancel` są poprawne. Różnice: w `array` z kreskami wiersze są wyższe niż w Chrome, a treść
komórki wyrównanej do prawej dotyka kreski. Przy okazji wyszło, że Chrome nie rozciąga strzałki → (U+2192)
czcionką STIX Two Math: `\overrightarrow` przeszło na U+20D7 (rozciąga się w trzech silnikach),
`\xrightarrow`, `\underrightarrow` i `\overleftrightarrow` w Chrome się nie rozciągają (znane ograniczenie).
Kolor i kreski w `array` obejrzane tego dnia także w Chrome: poprawne.

Porównanie składu z odniesieniami (2026-11-29, `tools/compare -layout`, Chrome 158 bez okna): rozmiar wzoru
z gomathgo, Temml i KaTeX tą samą czcionką. Na wzorach, co do których oba odniesienia się zgadzają, gomathgo
mieści się w 5% dla 98,32% (matematyka) i 97,90% (korpus kontrolny). Około stu oznaczonych wzorów przeczytano,
próbkę złożono obok siebie w Chrome i WebKit. Znalezione i poprawione błędy: akcenty nachodzące na literę
(Chrome) albo odpływające (WebKit), dopisek `\overset` daleko nad strzałką (ADR 0007). Pozostałe różnice to
miejsca, gdzie trzymamy się reguł TeX-a (odstępy wokół operatora bez argumentu, `\bigl|`, `\underset`).
Wniosek: wcześniejsze „obejrzenie” zrzutów w małej skali tych błędów nie wychwyciło; od teraz zmiana
w `mathml.go` wymaga powtórzenia `-layout` i obejrzenia oznaczonych wzorów.
