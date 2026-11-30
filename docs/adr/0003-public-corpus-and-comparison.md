# ADR 0003: korpus publiczny, pomiar pokrycia (M6) i porównania (M7)

Data: 2026-11-29. Stan: **przyjęte** (właściciel, 2026-11-30), z zasadą dopisaną
w punkcie „Odsyłacze do wsadów”; powstało przy realizacji etapów 4–5.

## Kontekst

ADR 0001 zakładał, że korpus publiczny to wzory z publicznej części korpusu `godocxgo` po zamianie na LaTeX.
`godocxgo` jeszcze wzorów nie zamienia (jego pytanie otwarte 12), a bez korpusu nie da się zmierzyć M6 ani
porównać się z odniesieniami (M7). Reguła globalna o porównaniach wymaga publicznego wsadu, narzędzia
w repozytorium, opisanej metody i zapisanego surowego wyniku.

## Decyzje

1. **Korpus publiczny już teraz, z pandoc jako zamiennikiem `godocxgo`.** Dokumenty to te pliki z publicznych
   zestawów `godocxgo` (`testdata/sources.json` tamże), które zawierają element `m:oMath`: 79 plików z sześciu
   zestawów. Manifest z adresami i sumami SHA-256 leży u nas (`testdata/public/sources.json`), więc pomiar nie
   wymaga prywatnego repozytorium `godocxgo`. Wzory zamienia na LaTeX `pandoc -f docx -t json`. Gdy `godocxgo`
   zacznie wydawać LaTeX, dochodzi drugi korpus z tych samych dokumentów; wyniku z pandoc nie zastępujemy,
   bo różnica między nimi mówi coś o obu zamianach.
2. **Treści wzorów nie trzymamy w repozytorium.** Dokumenty mają różne licencje (MIT, Apache 2.0, MPL 2.0,
   materiały urzędowe, prawa Ecma „bez zmian, z notą”), a wypis wzorów z normy Ecma jest jej przetworzeniem.
   Surowy wynik wskazuje wzór przez zestaw, plik, numer kolejny i skrót SHA-256 zapisu LaTeX; każdy, kto ma
   pandoc w tej samej wersji, odtworzy wzory poleceniem `extract`. Koszt: test regresji pokrycia nie biegnie
   w `go test`, tylko jako pomiar etapu.
3. **Narzędzia.** `tools/coverage` leży w module głównym (korzysta tylko z biblioteki standardowej): polecenia
   `fetch`, `extract`, `measure`. `tools/compare` to osobny moduł Go z plikami `package.json`
   i `package-lock.json`, które przypinają KaTeX i Temml; katalog `node_modules` nie trafia do repozytorium.
4. **Co liczy się jako zamiana u odniesień.** KaTeX i Temml: wywołanie `renderToString` z `throwOnError: true`
   nie zgłosiło wyjątku. Pandoc: w wyniku `--mathml` akapit zawiera element `<math>` (wzór, którego pandoc
   nie umie zamienić, zostawia jako źródło TeX). Jakości wyniku nie oceniamy: liczba mówi, ile wzorów
   narzędzie przyjmuje, nie ile składa dobrze.
5. **Czas i pamięć.** Każdy kandydat zamienia całą listę w osobnym procesie. Podajemy medianę czasu jednego
   przejścia w rozgrzanym procesie (biblioteki; pandoc jest tylko programem, więc tej liczby nie ma), medianę
   czasu całego procesu, czas pustego procesu i szczyt pamięci procesu. Uwagi o uczciwości pomiaru są
   w `docs/comparison.md`: środowisko uruchomieniowe JavaScript rozgrzewa się w trakcie, pandoc płaci za
   czytanie drzewa JSON i pisanie HTML, a korpus powstał z pandoc, więc pandoc czyta go w całości z założenia.
6. **Drugi wsad: własny korpus testów.** `testdata/corpus/*.tex` też przechodzi przez wszystkich kandydatów.
   Jest pisany pod naszą listę poleceń, więc nasze 100% nic nie znaczy; liczy się to, które z naszych konstrukcji
   odrzucają inni, oraz czas i rozmiar na wzorach bogatszych niż w korpusie z DOCX. W README podajemy ten
   wynik tylko z tym zastrzeżeniem.
7. **Zakres rozszerzamy według pomiaru.** Pierwszy pomiar (1003 z 1014) wskazał jedno brakujące polecenie,
   `\succnsim`. Dodane razem z rodziną z `amssymb`: `\lnsim`, `\gnsim`, `\precnsim`, `\succnsim`,
   `\precneqq`, `\succneqq`. Pozostałe dziesięć błędów to znaki spoza listy (`½`, `²`, `〖`, `⟦`, akcent
   kropki jako znak odstępowy, klamra w postaci prezentacyjnej): to ślady zapisu liniowego Worda, które
   powinna rozwiązać zamiana po stronie `godocxgo`, a nie lista znaków tutaj. Zostają błędem.
8. **Odsyłacze do wsadów** (decyzja właściciela z 2026-11-30). Wsad, którego nie załączamy, ma w repozytorium
   odsyłacz: manifest w `testdata/public/` z adresem, przypiętą wersją i skrótem SHA-256 każdego pliku albo
   artykułu, a w dokumentacji po angielsku link do manifestu, do strony źródłowej i polecenia, które wsad
   pobierają. Odbiorca ma móc sam powtórzyć porównywalny pomiar bez pytania nas o dane. Pilnuje tego
   `TestInputsLinked` w `tools/coverage`: każdy manifest i każdy plik wyniku z `docs/results/` jest
   podlinkowany z `docs/coverage.md`, `docs/comparison.md` albo `docs/methodology.md`, a README odsyła do
   wszystkich trzech (metodologię wydzielono z `docs/comparison.md` 2026-11-30, ADR 0009).

## Skutki

- M6 ma pierwszą liczbę, ale na wzorach z zamiany programowej. Słownik takiego korpusu jest mały (poniżej
  stu różnych poleceń), więc liczba nie mówi nic o wzorach pisanych ręcznie; próg M6 (pytanie otwarte 6)
  nadal czeka na wzory z `godocxgo` i na decyzję, czy mierzymy też korpus pisany ręcznie (pytanie otwarte 12).
- Dwie trzecie wzorów pochodzi z jednego dokumentu (część 4 normy ECMA-376); wynik podajemy też osobno
  dla każdego zestawu.
- Porównanie wymaga Node.js i pandoc u tego, kto je powtarza; sam moduł główny nadal nie ma zależności.
