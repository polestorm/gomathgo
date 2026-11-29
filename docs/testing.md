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
| `TestPathological` | M3 | 33 wzorce złośliwe: czas dla 800 kB najwyżej 12 razy dłuższy niż dla 200 kB (wzrost kwadratowy dałby 16), wynik najwyżej 100 razy dłuższy od wejścia |
| `TestLimits` | M3 | limit długości i głębokości; każda konstrukcja zagnieżdżająca liczy się do głębokości |
| `TestDeterministic` | M4 | 21 przebiegów korpusu daje ten sam wynik bajt w bajt |
| `TestErrors` | M5 | każdy z 16 kodów błędu ma przypadek z wierszem, kolumną i poleceniem; przy błędzie nie ma wyniku |
| `FuzzMathML` | M2, M3 | dowolne wejście: bez paniki; błąd ma znany kod i pozycję w wejściu; wynik przechodzi sprawdzian, mieści się w granicy rozmiaru i jest powtarzalny |
| `TestRun` (`cmd/gomathgo`) | — | polecenie: argumenty, wejście standardowe, kody wyjścia |

Fuzzing według reguły globalnej: kampanie na Synology przez `~/fuzz/queue.sh`, lokalnie tylko krótkie
przebiegi (≤ 2 min, `-parallel 2`). Wyniki zapisujemy tutaj z hostem i sprzętem.

## Korpus

- własny, w `testdata/corpus/`, po jednym wzorze na plik, z odwołaniem `REQ:` do wymagania;
- publiczny do pomiaru pokrycia (M6) i porównań (M7): wzory z publicznej części korpusu `godocxgo`
  po zamianie na LaTeX, pobierane z manifestu z przypiętym commitem i sumą kontrolną.

Dokumenty prywatne (np. QMS) nie wchodzą do korpusu ani do porównań.

## Pomiary

| Data | Commit | M1 (konstrukcje z testem) | M6 (pokrycie korpusu) | Uwagi |
|---|---|---|---|---|
| 2026-11-29 | — | 0 | — | szkielet |
| 2026-11-29 | — (katalog nie jest jeszcze repozytorium) | 68 wymagań, 66 plików korpusu, 539 poleceń i 11 środowisk, wszystkie z testem | — (czeka na wzory LaTeX z `godocxgo`) | etapy 1–3; pokrycie instrukcji pakietu `formula` 97,0% (`go test -cover`); Go 1.26.6, darwin/arm64 |

## Fuzzing

| Data | Commit | Host i sprzęt | Przebieg | Wynik |
|---|---|---|---|---|
| 2026-11-29 | — | Mac, Apple M4, darwin/arm64 | `go test ./formula -run '^$' -fuzz FuzzMathML -fuzztime 90s -parallel 2` (krótki przebieg kontrolny) | 6 566 746 wykonań, 446 nowych wejść, bez awarii |

Kampania 24 h na Synology (kryterium M3) należy do etapu 6.

## Skład w przeglądarce

Wynik korpusu obejrzany 2026-11-29 w Chrome na macOS (strona z plikami `*.mathml`, pomiar położenia
elementów skryptem). Ustalenia zapisane w ADR 0002, punkt 6. Firefox i WebKit: pytanie otwarte 9.
