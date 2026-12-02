# gomathgo — instrukcje dla Claude Code

Projekt: wzory matematyczne w czystym Go. Wejście: wzór w podzbiorze LaTeX; wynik: MathML Core (etap A),
a potem SVG złożone własnym silnikiem (etap B). Cele: zero zależności poza biblioteką standardową, wynik
bezpieczny z konstrukcji, powtarzalny co do bajta, czas liniowy także dla danych złośliwych, brak makr,
jawny błąd zamiast cichego pominięcia części wzoru. Projekt jest agnostyczny wobec odbiorców:
**nie importuje `gomdgo`, `godocxgo` ani `gopdfgo`**.

Stan (2026-11-30): **etap A (MathML) zrobiony**, repozytorium publiczne od 2026-11-30; zostają:
kampania fuzzingu 24 h i tag `v0.1.0` (ADR 0009, `docs/roadmap.md`). Pokrycie: korpusy
kontrolne poziomu 5 (107 113 z 107 241, 99,88%) i „technika” (1498 z 1498), według których niczego nie
dopisujemy; korpusy, do których dopasowano listę poleceń: matematyka 99,96%, nauki fizyczne 99,91% (99,78%,
gdy był kontrolny); wzory z publicznych DOCX 99,01%. Repozytorium: `github.com/polestorm/gomathgo`, publiczne;
commit i push na prośbę właściciela.

Zacznij od `README.md`, potem `docs/adr/` (0001 zakres i kryteria, 0002 postać MathML, 0003 korpus
i porównania, 0004 zakres według pomiaru, 0005 skróty Wikipedii i tryb ścisły, 0006 kolor i kreski, 0007
akcenty, 0008 i 0009 korpusy kontrolne i poprawki przed publikacją, 0010 plan etapu B: SVG, 0011 obcy MathML, 0012 najniższa wersja Go), `docs/roadmap.md`, `docs/testing.md`,
`docs/coverage.md`, `docs/comparison.md`, `docs/methodology.md`, `docs/test-log.md` (dziennik fuzzingu
i przebiegów korpusów; wpisy dopisujemy, nie poprawiamy), `docs/provenance.md`,
`docs/notes-from-gomdgo.md` i `docs/adr/open-questions.md`.

Pomiary: `go run ./tools/coverage [-corpus wikipedia|wikipedia-physical|wikipedia-technology|wikipedia-level5] fetch|extract|measure` (M6; wsad domyślny wymaga pandoc) i `go run . -root ../..`
w `tools/compare` (M7; osobny moduł, wymaga Node.js, `npm ci --ignore-scripts` i pandoc); `go run ./tools/mathtable czcionka.otf`
wypisuje, co tabela MATH czcionki mówi o znakach akcentów (ADR 0007). Wsad, którego nie załączamy, ma odsyłacz
w repozytorium (ADR 0003, punkt 8; pilnuje `TestInputsLinked`). Wyniki lądują
w `docs/results/`; liczby w dokumentach bierzemy stamtąd, nie poprawiamy ręcznie. Pomiar czasu tylko na
wolnym komputerze (bez fuzzingu w tle). Po zmianie w `formula/mathml.go` powtórz porównanie składu
(`go run . -root ../.. -layout -show 40` w `tools/compare`, wymaga Chrome) i przeczytaj oznaczone wzory; sam
zrzut ekranu w małej skali nie wystarcza (tak przeoczono błędne akcenty).

Etap B (SVG, ADR 0010) w toku: `fonts/stixtwo` (czcionka STIX Two Math, OFL, tylko dla SVG),
`internal/opentype` (czytnik czcionki: metryki, zarysy CFF, tabela MATH, `ssty`), `internal/mathml` (słownik
operatorów i czytnik zapisu MathML); `internal/layout` (skład i zapis SVG: cały zakres MathML, który wydajemy); wejściem silnika składu jest
MathML Core. Publiczny pakiet: `mathsvg` (`FromMathML`, `FromLaTeX`); polecenie ma `-from` i `-to`.
Po zmianie składu: `go test ./mathsvg -update` (wzorzec skrótów SVG; zmienione wzory obejrzeć obok MathML
w Chrome i Firefoksie przez `LAYOUT_DUMP`/`LAYOUT_FORMULAS` w `internal/layout`) i `go run ./tools/svglayout`
(M8: wymiary wobec Chrome). Obcy MathML (ADR 0011): po zmianie czytnika albo składu powtórz `go run . -root ../.. -foreign`
w `tools/compare`; braki zamykamy według korpusu matematyki, korpus poziomu 5 jest kontrolny. Drugie odniesienie wymiarów: `go run . -root ../.. -mathjax -show 40` w `tools/compare` (MathJax, inna czcionka; czytać wzory najdalsze od mediany). Porównanie obrazów z Chrome: `go run ./tools/svglayout -images -show 40 -worstpage plik.html` (ok. kwadrans na korpusie poziomu 5). Zostaje: kampania fuzzingu. Każdy nowy element składu oglądamy obok MathML w Firefoksie i Chrome (`LAYOUT_DUMP` i
`LAYOUT_FORMULAS` w `TestDumpPage`) i mierzymy na korpusie poziomu 5.

Kod: `formula/lexer.go` (skaner), `parser.go` (drzewo, limity, błędy), `symbols.go` i `variant.go` (zamknięte
tabele), `mathml.go` (zapis). Nowe polecenie to wpis w tabeli, plik korpusu z `% REQ:`, wymaganie
i `go test ./formula -update` (przepisuje wzorce, listę w `requirements/commands.md` i stronę dla użytkownika
`docs/commands.md`, po angielsku, bo odsyła do niej README; wzorce po przepisaniu trzeba przeczytać). Nowy element, atrybut albo wartość `style` w wyniku wymaga wpisu w `allowedOutput`
(`formula/safety_test.go`) i w `requirements/safety.md`.

## Po co i w jakim układzie

- Rodzina: `../gomdgo` (Markdown → HTML), `../gomermaidgo` (Mermaid → SVG), `../gohighlightgo` (kolorowanie
  kodu), `../gopdfgo` (HTML → PDF), `../godocxgo` (DOCX → model → Markdown), `../gopressgo` (potok do PDF),
  `../gopeekgo` (podgląd Quick Look). Wszystkie powstają tak samo: od zera, czarna skrzynka jako odniesienie,
  korpus, wymagania, datowane pomiary. Wzoruj układ testów i dokumentów na `../gomermaidgo/docs/testing.md`,
  `../gomdgo/docs/testing.md` i `../gomdgo/requirements/`.
- Łańcuch, dla którego to powstaje: DOCX z równaniami → `godocxgo` (Office Math → LaTeX w `$…$`) → Markdown
  → `gomdgo` (oddaje wzór funkcji wywołującego) → `gomathgo` → MathML w HTML albo SVG → `gopdfgo` → PDF.
  Pierwszy odbiorca całego łańcucha: QMS.Studio (przenosi procedury i instrukcje z DOCX do Markdown).
- Prace u sąsiadów należą do ich sesji, nie do tej: składnia wzorów i pole `Config.Math` w `gomdgo`,
  zamiana drzewa Office Math na LaTeX w `godocxgo` (jego pytanie otwarte 12). Co im przekazujemy, opisuje
  `docs/notes-from-gomdgo.md`; adapter łączący `gomdgo` z `gomathgo` leży w module odbiorcy.
- Odniesienia do porównań (tylko jako czarna skrzynka): KaTeX, MathJax, Temml, pandoc (texmath);
  lista i role w ADR 0001.

## Kryteria (skrót ADR 0001)

| # | Kryterium | Gdzie mierzone | ROADIE |
|---|---|---|---|
| M1 | każda obsługiwana konstrukcja ma wymaganie i plik korpusu; testy przechodzą | `TestCorpus`, `TestRequirementsCovered` | R |
| M2 | wynik zawiera tylko elementy i atrybuty ze stałej listy; tekst z wejścia jest zapisany bezpiecznie | `TestSafeOutput`, `FuzzMathML` | I |
| M3 | czas liniowy dla danych złośliwych, ograniczona głębokość zagnieżdżenia; fuzzing bez paniki | `TestPathological`, `FuzzMathML` | I |
| M4 | wynik powtarzalny co do bajta | `TestDeterministic` | D |
| M5 | konstrukcja nieobsługiwana daje błąd z kodem, wierszem i kolumną; nic nie znika po cichu | `TestErrors` | I |
| M6 | pokrycie korpusu publicznego: odsetek wzorów bez błędu, zmierzony i zapisany | `tools/coverage`, `docs/coverage.md` | R |
| M7 | porównanie z odniesieniami: pokrycie, czas, pamięć, rozmiar wyniku i binarki; powtarzalne z zewnątrz | `tools/compare` (osobny moduł), `docs/comparison.md`, `docs/methodology.md` | R, E |
| M8 | (etap B) skład SVG zgodny z odniesieniem w granicach progu | `tools/compare`, `docs/testing.md` | R |

Po każdym etapie dopisz wiersz do tabeli pomiarów w `docs/testing.md` (data, commit, liczby) i zaktualizuj
kolumnę „Stan” w `docs/roadmap.md`.

## Jak pracujemy

- etapy w kolejności z `docs/roadmap.md`; SVG (etap B) dopiero po zamknięciu MathML (etap A);
- najpierw test (plik korpusu z oczekiwanym wynikiem), potem kod;
- wymagania piszemy razem z etapem, w plikach według prefiksów z `requirements/README.md`;
- biblioteka to pakiet `formula` w `formula/` (import `github.com/polestorm/gomathgo/formula`; nazwa
  potwierdzona przez właściciela 2026-11-30);
- `go.mod` wymaga Go 1.26 (ADR 0012; tak samo `tools/compare`) i nie ma sekcji `require`.

Odstępstwa od reguł wspólnych:
- **`tools/coverage` i `tools/mathtable` leżą w module głównym**, nie w osobnych: korzystają tylko z biblioteki
  standardowej, więc moduł nadal nie ma zależności (ADR 0003, punkt 3). Osobnym modułem jest `tools/compare`;
- **kampania fuzzingu 24 h przed `v0.1.0` biegnie na stacji M5 Pro** przez wspólną kolejkę (ADR 0009, punkt 8;
  skrypt zadania `tools/fuzz/run.sh`); zleca ją sesja po zgodzie właściciela (zgoda z 2026-11-30, zadanie dla `ef86aa5`,
  stan w `docs/testing.md`);
- **metodologia jest w trzech stronach**: `docs/methodology.md` (jak mierzono), `docs/coverage.md` (korpusy
  i pokrycie), `docs/comparison.md` (wszystkie tabele).

Zasady:
- **reguły wspólne rodziny go*go** są w globalnym `~/.claude/CLAUDE.md` (sekcja „Układ repozytoriów go*go”
  oraz sekcje o atrybucji commitów, tagach, języku kodu, porównaniach i fuzzingu) i nie są tu powtarzane; ten
  plik podaje tylko to, co własne dla projektu, oraz odstępstwa, które mają pierwszeństwo;
- **czysty rodowód** (`docs/provenance.md`): piszemy ze specyfikacji (MathML Core, OpenType MATH, The TeXbook,
  dokumentacja LaTeX i amsmath). Nie czytaj, nie kopiuj i nie przenoś kodu ani tabel symboli z KaTeX, MathJax,
  Temml, texmath/pandoc, go-latex, matplotlib mathtext, Typst ani innych silników wzorów;
- **zero zależności** w module głównym; dotyczy to też czcionek: plik czcionki w repozytorium wymaga decyzji
  (pytanie otwarte 3) i wpisu w `NOTICE`;
- **agnostyczność**: żadnego importu `gomdgo`, `godocxgo`, `gopdfgo`;
- **brak makr**: żadnego `\def`, `\newcommand`, `\let`, `\csname`; lista poleceń jest stała i zamknięta;
- porównania podajemy jako przewagę `gomathgo` w procentach,
  `(odniesienie − gomathgo) / odniesienie × 100%`; wartość ujemną też zapisujemy.
