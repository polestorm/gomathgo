# gomathgo — instrukcje dla Claude Code

Projekt: wzory matematyczne w czystym Go. Wejście: wzór w podzbiorze LaTeX; wynik: MathML Core (etap A),
a potem SVG złożone własnym silnikiem (etap B). Cele: zero zależności poza biblioteką standardową, wynik
bezpieczny z konstrukcji, powtarzalny co do bajta, czas liniowy także dla danych złośliwych, brak makr,
jawny błąd zamiast cichego pominięcia części wzoru. Projekt jest agnostyczny wobec odbiorców:
**nie importuje `gomdgo`, `godocxgo` ani `gopdfgo`**.

Stan (2026-11-29): **etapy 1–3 i 5 zrobione** (parser, błędy, limity, wyjście MathML Core, korpus, wymagania,
porównanie z odniesieniami), z etapu 4 jest polecenie `cmd/gomathgo` i pomiar M6 na dwóch wsadach: wzory
z publicznych DOCX (99,01%) i wzory pisane ręcznie z Wikipedii (99,95%; 97,77% w trybie ścisłym; wynik
osiągnięty przez dopasowanie do tego korpusu) korpus nauk fizycznych (99,78% jako kontrolny, 99,91% po dopisaniu jego braków, ADR 0008) oraz
obecny korpus kontrolny „technika” (1498 z 1498; według niego niczego nie dopisujemy); zakres rozszerzony według pomiaru (ADR 0004), skróty
Wikipedii przyjmowane domyślnie i wyłączane przez `Options.Strict` (ADR 0005), kolor z listy nazw i kreski
w `array` (ADR 0006), akcenty dobrane doświadczalnie w Chrome i WebKit (ADR 0007). Repozytorium: `github.com/polestorm/gomathgo`, prywatne; commit i push na prośbę właściciela.
Zacznij od `README.md`, potem `docs/adr/0001-scope-and-acceptance.md`, `docs/adr/0002-mathml-mapping.md`,
`docs/adr/0003-public-corpus-and-comparison.md`, `docs/adr/0004-scope-from-measurement.md`, `docs/adr/0005-wikipedia-shortcuts-and-strict-mode.md`, `docs/adr/0006-colour-and-array-rules.md`, `docs/adr/0007-accents.md`, `docs/adr/0008-held-out-gaps-and-new-control-corpus.md`,
`docs/roadmap.md`, `docs/testing.md`, `docs/coverage.md`,
`docs/comparison.md`, `docs/provenance.md`, `docs/notes-from-gomdgo.md` i `docs/adr/open-questions.md`.

Pomiary: `go run ./tools/coverage [-corpus wikipedia|wikipedia-physical|wikipedia-technology] fetch|extract|measure` (M6; wsad domyślny wymaga pandoc) i `go run . -root ../..`
w `tools/compare` (M7; osobny moduł, wymaga Node.js, `npm ci --ignore-scripts` i pandoc); `go run ./tools/mathtable czcionka.otf`
wypisuje, co tabela MATH czcionki mówi o znakach akcentów (ADR 0007). Wsad, którego nie załączamy, ma odsyłacz
w repozytorium (ADR 0003, punkt 8; pilnuje `TestInputsLinked`). Wyniki lądują
w `docs/results/`; liczby w dokumentach bierzemy stamtąd, nie poprawiamy ręcznie. Pomiar czasu tylko na
wolnym komputerze (bez fuzzingu w tle). Po zmianie w `formula/mathml.go` powtórz porównanie składu
(`go run . -root ../.. -layout -show 40` w `tools/compare`, wymaga Chrome) i przeczytaj oznaczone wzory; sam
zrzut ekranu w małej skali nie wystarcza (tak przeoczono błędne akcenty).

Kod: `formula/lexer.go` (skaner), `parser.go` (drzewo, limity, błędy), `symbols.go` i `variant.go` (zamknięte
tabele), `mathml.go` (zapis). Nowe polecenie to wpis w tabeli, plik korpusu z `% REQ:`, wymaganie
i `go test ./formula -update` (przepisuje wzorce i listę w `requirements/commands.md`; wzorce po przepisaniu
trzeba przeczytać). Nowy element, atrybut albo wartość `style` w wyniku wymaga wpisu w `allowedOutput`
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

| # | Kryterium | Gdzie mierzone |
|---|---|---|
| M1 | każda obsługiwana konstrukcja ma wymaganie i plik korpusu; testy przechodzą | `TestCorpus`, `TestRequirementsCovered` |
| M2 | wynik zawiera tylko elementy i atrybuty ze stałej listy; tekst z wejścia jest zapisany bezpiecznie | `TestSafeOutput`, `FuzzMathML` |
| M3 | czas liniowy dla danych złośliwych, ograniczona głębokość zagnieżdżenia; fuzzing bez paniki | `TestPathological`, `FuzzMathML` |
| M4 | wynik powtarzalny co do bajta | `TestDeterministic` |
| M5 | konstrukcja nieobsługiwana daje błąd z kodem, wierszem i kolumną; nic nie znika po cichu | `TestErrors` |
| M6 | pokrycie korpusu publicznego: odsetek wzorów bez błędu, zmierzony i zapisany | `tools/coverage`, `docs/testing.md` |
| M7 | porównanie z odniesieniami: pokrycie, czas, pamięć, rozmiar wyniku i binarki; powtarzalne z zewnątrz | `tools/compare` (osobny moduł), `docs/comparison.md` |
| M8 | (etap B) skład SVG zgodny z odniesieniem w granicach progu | `tools/compare`, `docs/testing.md` |

Po każdym etapie dopisz wiersz do tabeli pomiarów w `docs/testing.md` (data, commit, liczby) i zaktualizuj
kolumnę „Stan” w `docs/roadmap.md`.

## Jak pracujemy

- etapy w kolejności z `docs/roadmap.md`; SVG (etap B) dopiero po zamknięciu MathML (etap A);
- najpierw test (plik korpusu z oczekiwanym wynikiem), potem kod;
- wymagania piszemy razem z etapem, w plikach według prefiksów z `requirements/README.md`;
- układ repozytorium jak w `gomdgo` (jego ADR 0016): w katalogu głównym tylko `README.md`, `LICENSE`, `NOTICE`,
  `go.mod`; biblioteka to pakiet `formula` w `formula/` (import `github.com/polestorm/gomathgo/formula`;
  nazwa robocza, pytanie otwarte 1: `math` odpada, bo zderza się z biblioteką standardową); ten plik leży
  w `.claude/`;
- `go.mod` wymaga Go 1.22 i nie ma sekcji `require`; narzędzia z zależnościami żyją w osobnych modułach
  w `tools/`;
- repozytorium docelowe: `github.com/polestorm/gomathgo`, najpierw prywatne, po realizacji publiczne na
  Apache 2.0; założenie repozytorium, commit i push tylko na prośbę właściciela;
- fuzzing według reguły globalnej: Synology przez `~/fuzz/queue.sh`, na Macu tylko krótkie przebiegi
  (≤ 2 min, `-parallel 2`).

Zasady:
- **czysty rodowód** (`docs/provenance.md`): piszemy ze specyfikacji (MathML Core, OpenType MATH, The TeXbook,
  dokumentacja LaTeX i amsmath). Nie czytaj, nie kopiuj i nie przenoś kodu ani tabel symboli z KaTeX, MathJax,
  Temml, texmath/pandoc, go-latex, matplotlib mathtext, Typst ani innych silników wzorów;
- **zero zależności** w module głównym; dotyczy to też czcionek: plik czcionki w repozytorium wymaga decyzji
  (pytanie otwarte 3) i wpisu w `NOTICE`;
- **agnostyczność**: żadnego importu `gomdgo`, `godocxgo`, `gopdfgo`;
- **brak makr**: żadnego `\def`, `\newcommand`, `\let`, `\csname`; lista poleceń jest stała i zamknięta;
- **porównania powtarzalne** (reguła globalna z 2026-11-26): wsad publiczny w repozytorium albo pobierany
  z manifestu z sumą kontrolną, narzędzie pomiaru w repozytorium, metodologia w `docs/comparison.md`
  po angielsku, surowy wynik przebiegu zapisany w repozytorium, liczba bez odsyłacza nie trafia do README;
  wyników na danych prywatnych (np. dokumenty QMS) nie używamy w porównaniach;
- nazwy plików, pakietów i identyfikatorów po angielsku; komentarze wewnętrzne i dokumentacja po polsku;
  `README.md`, strony, do których odsyła, i komentarze dokumentacyjne publicznego API po angielsku;
  komunikaty błędów po angielsku, ze stałym kodem;
- każda decyzja = plik w `docs/adr/`; pytania bez decyzji w `docs/adr/open-questions.md`;
- liczby są datowane i podpisane commitem oraz sposobem pomiaru; porównania podajemy jako przewagę
  `gomathgo` w procentach, `(odniesienie − gomathgo) / odniesienie × 100%`; wartość ujemną też zapisujemy;
- licencja: Apache 2.0; tagi wydań podpisane (`git tag -s`);
- opisy commitów po angielsku; przed commitem muszą przechodzić `go vet ./...` i `go test ./...`;
- opis commita kończy się jedną linią `Made with the help of Claude Code` (po pustym wierszu); nie dopisuj
  `Co-Authored-By` ani `Claude-Session`.
