# ADR 0009: poprawki przed upublicznieniem i korpus kontrolny poziomu 5

Data: 2026-11-30. Stan: **przyjęte** (decyzje właściciela z 2026-11-30).

## Kontekst

Po przyjęciu ADR 0002–0004 i 0007 właściciel rozstrzygnął listę spraw przed upublicznieniem: usterki składu
z pytań otwartych 9, 20 i 23, wartości kolorów (17), większy korpus kontrolny (22) i kolejność: publikacja,
kampania fuzzingu, tag.

## Decyzje

1. **Dwie sąsiednie relacje bez odstępu między sobą** (`:=`, `\leq =`, `=:`), jak w TeX-u (The TeXbook,
   rozdział 18). Pierwsza dostaje `rspace="0"`, druga `lspace="0"`; strony zewnętrzne zachowują 5/18 em.
   Dotyczy relacji zapisanej samym `<mo>`; relacja z indeksem, dopiskiem albo z `\mathrel` zachowuje swoje
   odstępy (wtedy między nimi zostaje jeden odstęp zamiast dwóch). Wymaganie MML-003, plik korpusu
   `relations-adjacent.tex`.
2. **Odstęp przy kresce w `array` podany wprost.** Komórka z kreską dostaje po tej samej stronie
   `padding` równy domyślnemu z arkusza MathML Core (`0.4em` w poziomie, `0.5ex` w pionie). Firefox zeruje
   odstęp na zewnętrznych krawędziach tabeli i treść dotykała tam kreski. W Chrome i WebKit wynik wygląda
   jak przedtem (sprawdzone na zrzutach z trzech silników). Wiersze w Firefoksie pozostają wyższe: znane
   ograniczenie, zapisane w README.
3. **Kolory `Brown` i `OliveGreen`** przeliczone wzorem xcolor, r = 1 − min(1, c + k) (szczegóły w ADR 0006,
   punkt 2). Definicje cmyk wszystkich nazw dvipsnames zgodne ze źródłem pakietu graphics.
4. **Strzałki w Chrome zostają, jak są** (wariant a): `\xrightarrow`, `\underrightarrow`
   i `\overleftrightarrow` mają tam strzałkę stałej długości. To usterka przeglądarki (ADR 0007, „Podstawy
   w dokumentach”); opisujemy ją w README jako znane ograniczenie i nie rysujemy strzałki obramowaniem.
   `\overrightarrow` znakiem U+20D7 (ADR 0008, punkt 6) przyjęte.
5. **Korpus kontrolny poziomu 5** (`wikipedia-level5`): siedem list „Vital articles, Level 5” (matematyka,
   pięć działów nauk fizycznych, technika), 7032 tytuły, 6282 artykuły spoza wcześniejszych korpusów, 2098
   ze wzorami, 107 241 wzorów. Listy wybrano przed pomiarem; pomiar jednorazowy, wynik publikujemy taki, jaki
   wyszedł: **107 113 z 107 241 (99,88%)**, tryb ścisły 105 173 (98,07%), commit `35ed19a`. Według tego
   korpusu niczego nie dopisujemy; korpus „technika” zostaje drugim kontrolnym. Manifest może teraz
   wymieniać kilka list (`lists` zamiast `list`).
6. **Dokumentacja dla użytkownika po angielsku** (reguła globalna): lista poleceń jako `docs/commands.md`,
   wypisywana z tabel w kodzie i pilnowana testem `TestCommandPage`; przykłady `ExampleMathML…` dla
   pkg.go.dev; sekcja „Known limitations” w README.
7. **Układ repozytorium według reguł wspólnych rodziny go\*go** (globalny `CLAUDE.md`, sekcja z 2026-11-30):
   README w stałym układzie z tabelą porównania i medalami zaraz pod opisem oraz z akapitem „Where it is
   weaker”; metodologia wydzielona do `docs/methodology.md` (tabele zostają w `docs/comparison.md`, korpusy
   w `docs/coverage.md`); `docs/CHANGELOG.md`; kolumna ROADIE w tabelach kryteriów. Odstępstwa zapisuje
   `CLAUDE.md` projektu: `tools/coverage` i `tools/mathtable` w module głównym.
8. **Kolejność wydania:** repozytorium staje się publiczne bez tagu (wtedy rusza CI); kampania fuzzingu 24 h
   biegnie na nowych komputerach właściciela (Mac Mini M6 i M5 Pro) na ostatecznym kodzie; tag `v0.1.0`,
   podpisany, powstaje po niej. Uzupełnienie z 2026-11-30: kampanię zleca sesja po zgodzie właściciela, na
   stacji M5 Pro przez wspólną kolejkę (`tools/fuzz/run.sh`); Mac Mini M6 nie jest jeszcze podłączony.

## Skutki

- 78 wymagań, 87 plików korpusu, 658 poleceń; zmienione wzorce: listy relacji i strzałek, `array` z kreskami,
  kolor.
- Wyniki porównań i porównania składu powtórzone po zmianie zapisu (`docs/results/`, `docs/comparison.md`).
- Braki widoczne w korpusie poziomu 5 (m.in. `\Dagger`, `\diagdown`, `\shortparallel`, `\sideset`, `\eqsim`,
  `\not` przed znakiem, który nie jest relacją) zostają do czasu, aż korpus przestanie być kontrolny albo
  wskaże je inne źródło.
- Rozstrzygnięte tego samego dnia: `\tag`, `\label` i `\ref` poza pierwszym wydaniem (ADR 0001, uwagi);
  `\definecolor` zostaje błędem bez opcji włączającej (ADR 0008, punkt 4). Gdyby kolory spoza listy okazały
  się potrzebne, pierwszym kandydatem na opcję jest `\color[rgb]{…}` i zapis szesnastkowy.
