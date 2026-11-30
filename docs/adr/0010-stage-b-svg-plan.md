# ADR 0010: plan etapu B (wyjście SVG własnym silnikiem składu)

Data: 2026-11-30. Stan: **przyjęte w części** (decyzje właściciela z 2026-11-30: punkty 1, 2 i 4 listy,
punkt 3 bez udziału `gomermaidgo`, punkt 5 w wersji zmienionej, opisanej w sekcji „Zmiana po rozmowie”);
punkty 6–9 robocze. Rozwija punkt 5 ADR 0001 oraz etapy 7 i 8 planu.

## Kontekst

Etap A wydaje MathML Core, który składa przeglądarka. `gopdfgo` MathML nie składa, więc wzory w PDF nie
powstają; to ostatnie ogniwo łańcucha DOCX → Markdown → HTML → PDF. Rozpoznanie z 2026-11-30 (dokumentacja
i strony projektów, bez czytania kodu): z narzędzi, z którymi się porównujemy, SVG nie wydaje żadne (treeblood,
Temml, KaTeX, pandoc). SVG ze ścieżkami glifów wydają MathJax (Node.js), LaTeX z dvisvgm (dystrybucja TeX-a)
oraz dwie młode biblioteki Go: `d2lang/mathjax-go` (przeniesienie MathJax, dzieło pochodne) i `go-tex/math`
(wąski podzbiór). Biblioteki Go zamieniającej MathML na SVG nie znaleziono. Właściciel wybrał 2026-11-30 drogę
własną (etap B w `gomathgo`), bo tylko ona daje ten sam zakres poleceń i te same błędy w HTML i w PDF.

Stan wyjściowy, sprawdzony 2026-11-30:

- `gopdfgo` rysuje SVG osadzone w HTML: `path`, `rect`, `g`, `use`, `defs`, `transform`, `viewBox`;
- czcionka STIX Two Math (OFL 1.1, wersja 2.13 b171; ta sama, którą sprawdzaliśmy przeglądarki) ma zarysy
  w tabeli CFF (728 kB z 839 kB pliku) i tabelę MATH (27 kB);
- `gomermaidgo` ma własny czytnik sfnt i zarysów TrueType (`internal/font`, `internal/glyf`, ok. 870 wierszy),
  który wolno przenieść; zarysów CFF nie czyta.

## Zmiana po rozmowie z właścicielem (2026-11-30)

Właściciel zapytał, czy rysowanie nie powinno leżeć w `gopdfgo`, a jeśli zostaje tutaj, to czy `gomathgo` nie
powinien wydawać też funkcji MathML → SVG, którą `gopdfgo` dołącza przy kompilacji: wtedy PDF z wzorami
powstaje także z HTML, który nie przeszedł przez `gomdgo` ani przez nasz LaTeX. Ustalenia:

1. **Silnik składu zostaje w `gomathgo`.** Sprawdzenie `gopdfgo` (2026-11-30): ma pełny interpreter SVG
   (ok. 10 700 wierszy: `path`, `rect`, `use`, `defs`, `transform`, tekst, gradienty), więc narysuje nasz
   wynik bez zmian, i nie zna MathML. Jego zależność do czcionek (`go-text/typesetting`) czyta zarysy, także
   CFF, ale tabeli MATH nie czyta; przeniesienie silnika do `gopdfgo` oszczędziłoby więc tylko interpreter
   zarysów (2–3 dni), a związałoby skład wzorów z modułem, który ma zależności.
2. **Wejściem silnika składu jest MathML Core, nie drzewo LaTeX.** Skład idzie według algorytmów ze
   specyfikacji MathML Core (rozdział 3 i tabela OpenType MATH), a nie wprost według dodatku G The TeXbook.
   Droga LaTeX → SVG to LaTeX → MathML (jest, przetestowane) → skład → SVG. Skutki:
   - jedna funkcja publiczna zamienia MathML na SVG i z niej korzysta też zamiana z LaTeX-a; `gopdfgo` może
     ją podpiąć (import albo funkcja podana przez wywołującego: decyzja po stronie `gopdfgo`) i składać każdy
     `<math>` w HTML;
   - odniesienie do pomiaru M8 jest ścisłe: ten sam MathML i ta sama czcionka w Firefoksie i u nas;
   - reguły TeX-a, które już zapisujemy w MathML (odstępy klas atomów, działanie bez argumentu), nie są
     pisane drugi raz;
   - dochodzą: czytnik MathML (własny, dla podzbioru XML, bez zależności), słownik operatorów z dodatku B
     specyfikacji i obsługa stałej listy wartości `style`, które sami wydajemy. Obcy MathML spoza MathML Core
     (np. `menclose`, dowolny CSS) daje błąd z kodem, nie wynik przybliżony;
   - znaki dobrane pod usterki przeglądarek (ADR 0007: `~` dla `\widetilde`, obramowanie dla `\overline`)
     dostają dla własnego składu właściwe odpowiedniki (U+0303 ma warianty w czcionce); czytnik stosuje też
     pary znak odstępowy ↔ łączący z dodatku B.3.
3. **`gomermaidgo` nie bierze w tym udziału** (punkt 3 listy): czytnik czcionki jest w całości nasz
   (`internal/opentype`), z własnym interpreterem zarysów CFF.

Etapy zmieniają się tak: po B1 dochodzi **B1b** (czytnik MathML i słownik operatorów, 2–3 dni), a etapy
B2–B5 realizują kolejne rozdziały specyfikacji MathML Core (tokeny i `mrow`; ułamki, pierwiastki, operatory
rozciągane; indeksy i dopiski; tabele). Łączny nakład bez zmian w granicach szacunku.

4. **Polecenie i widoczność funkcji MathML → SVG** (uwaga właściciela do punktu 9, 2026-11-30). Zamiana
   MathML → SVG jest wartością samą w sobie, bo MathML powstaje z wielu źródeł (HTML, inne konwertery), nie
   tylko z naszego LaTeX-a; ma być widoczna jako osobna, publiczna funkcja i jako tryb polecenia. Polecenie
   `gomathgo` dostaje trzy drogi: LaTeX → MathML (jest), LaTeX → SVG, MathML → SVG; wejście i wyjście
   wybierają opcje (robocza postać: `-from latex|mathml`, `-to mathml|svg`). README opisze funkcję
   MathML → SVG osobno, z własnym wierszem w tabeli porównania, gdy powstanie.
5. **Punkt 8 listy przyjęty** (2026-11-30): `v0.1.0` z MathML wychodzi po kampanii fuzzingu niezależnie od
   etapu B, SVG jako `v0.2.0`.

**Stan 2026-11-30:** B0 zrobione (czcionka w `fonts/stixtwo`, zgodna co do bajta z plikiem wydawcy, wpis
w `NOTICE`); z B1 jest odczyt tabel, mapy znaków, metryk i całej tabeli MATH (`internal/opentype`, wymagania
`FONT-001`…`FONT-008`, fuzzing 40 s bez awarii) oraz zarysy glifów z tabeli CFF (własny interpreter programów
Type 2). Zarysy sprawdzone trzema niezależnymi danymi czcionki: prostokąt opisany na wszystkich 6760 glifach
równy temu z tabeli `head`; wysokość każdego z 633 wariantów równa mierze z tabeli MATH; wysokości liter
x i H równe wartościom z tabeli `OS/2`, znak minus na osi wzoru. Do tego zrzut: 20 glifów narysowanych
naszymi ścieżkami pod tekstem złożonym tą czcionką w Chrome, bez widocznej różnicy. Jest też podstawienie
`ssty` (kształty dla indeksów, `FONT-009`). **B1 zrobione.**

**B1b zrobione** (`internal/mathml`, wymagania `MIN-001`…`MIN-003`): słownik operatorów przepisany ze
specyfikacji MathML Core (725 wpisów w 13 kategoriach i 246 znaków o osi poziomej; liczby wpisów zgodne
z podanymi w specyfikacji) oraz czytnik zapisu MathML z błędami o stałym kodzie i położeniu. Czytnik
przeczytał wynik dla wszystkich 107 113 wzorów korpusu poziomu 5 (1 549 593 elementy, najgłębsze
zagnieżdżenie 18); fuzzing 45 s, 8,7 mln wykonań, bez awarii. Częstość elementów w tym korpusie wyznacza
kolejność składu: `mi` 483 646, `mo` 436 891, `mn` 142 390, `mrow` 82 880, `msub` 80 748, `msup` 47 059,
`mspace` 35 496, `mfrac` 34 981, `mtd` 30 072, `mtext` 19 827, `msubsup` 8929, `mover` 7783, `mtable` 4887,
`msqrt` 4593, `munder` 3858, `munderover` 3448, `mstyle` 1328, `mroot` 224, `mphantom` 154, `mpadded` 117.

**B2 zrobione w pierwszej wersji** (`internal/layout`, wymagania `LAY-001`…`LAY-004`, `SVG-001`, `SVG-002`):
pudełka, skład tokenów, wiersza, odstępów i indeksów według punktów 3.2.1.1, 3.3.1.2 i 3.4.1 specyfikacji,
zapis SVG. Dwanaście wzorów obejrzanych obok MathML w Firefoksie 161 i Chrome 158 (ta sama czcionka): układ
zgodny; primy jak w Firefoksie (kształt `ssty`), w Chrome są mniejsze. Bez przybliżeń (operator, który
powinien urosnąć, daje błąd) składa się **78 947 z 107 113 wzorów korpusu poziomu 5 (73,7%)**. Czego brakuje,
według liczby wzorów: `mfrac` 12 568, `mtable` 3672, `mover` 3293, `munder` 1817, duży operator we wzorze
wystawionym 1527, `munderover` 1507, `msqrt` 1470, operator rozciągany 1397, operator stałej wielkości 414,
`style` na `mrow` (kreska, skreślenie) 409, `mroot` 84, `mphantom` 6, `mpadded` 2. Publicznego API jeszcze nie
ma; powstanie z B3, razem z trybami polecenia.

**B3 rozpoczęte:** ułamki (`mfrac`, punkt 3.3.2 specyfikacji, wymaganie `LAY-005`), obejrzane obok MathML
w Firefoksie i Chrome (zgodne, także ułamki zagnieżdżone i w indeksach). Po bokach ułamka przyjęto odstęp
1/16 em w miejsce piksela z arkusza przeglądarki. Stan pomiaru: **86 168 z 107 113 wzorów korpusu poziomu 5
(80,4%)** bez przybliżeń. 
**B3 zrobione** (wymagania `LAY-006`…`LAY-008`): operatory rozciągane w pionie (warianty z czcionki
i złożenia z części), stałej wielkości (`minsize`, `maxsize`), duże operatory we wzorze wystawionym,
pierwiastki ze stopniem. Obejrzane obok Chrome i Firefoksa: wynik jak w Chrome, także dla nawiasów
i pierwiastka składanych z części; Firefox dobiera nieco mniejsze nawiasy (własna tolerancja), a Chrome
zostawia przy nawiasach rozciąganych szerszy odstęp niż szerokość glifu, którą podaje specyfikacja.
Jedno odstępstwo od litery specyfikacji: w punkcie 5.3.1 wyjątki od sprawdzania łączników są opisane
odwrotnie do geometrii złożenia (dla prawdziwej czcionki dawałyby zakładkę zerową); przyjęto, że
w złączeniu liczy się koniec każdej części poza ostatnią i początek każdej poza pierwszą.
Stan pomiaru po B3: 94 750 z 107 113 wzorów korpusu poziomu 5 (88,5%) bez przybliżeń.

**B4 zrobione** (wymagania `LAY-009`…`LAY-011`): dopiski nad i pod, akcenty, granice dużych operatorów
(we wzorze w wierszu jako indeksy), rozciąganie w poziomie (strzałki, klamry, daszek szeroki), kreska nad
wzorem, ramka, skreślenie, `mphantom`, `mpadded`. Obejrzane obok Chrome i Firefoksa we wzorach w wierszu
i wystawionych: układ jak w Chrome. Dwa ustalenia:

- **Odstęp dopisku.** Punkty 3.4.2.3 i 3.4.2.4 specyfikacji przesuwają linię bazową dopisku o odstęp
  liczony od krawędzi podstawy; czytane dosłownie dla dopisku, który nie stoi przy dużym operatorze,
  nakładałyby go na podstawę. Przyjęto, że odstęp `OverbarVerticalGap` i `UnderbarVerticalGap` (a dla
  akcentu zero) liczy się do krawędzi dopisku; wynik zgadza się z Chrome.
- **Strzałka w prawo to wada czcionki, nie Chrome.** W STIX Two Math 2.13 grot strzałki → (ostatnia część
  złożenia U+2192 i U+2194) ma łącznik początkowy długości 0 i końcowy 200, czyli odwrotnie niż grot
  strzałki ←. Według punktu 5.3.1 takie złożenie jest nieważne, więc Chrome go nie używa i strzałka się nie
  rozciąga; Firefox je składa. To poprawia wniosek z ADR 0007 („usterka przeglądarki”). Nasz skład przyjmuje
  takie złożenie z zakładką, na jaką pozwalają łączniki (tu zerową), więc `\xrightarrow`,
  `\underrightarrow` i `\overleftrightarrow` rozciągają się w SVG poprawnie (`LAY-010`).

Stan pomiaru po B4: 103 229 z 107 113 wzorów korpusu poziomu 5 (96,4%); pozostałe 3884 to tabele.

**B5 zrobione** (wymaganie `LAY-012`): tabele jak tabela CSS bez scalania komórek, ze stałą listą
deklaracji `style` (wyrównanie, odstępy, kreski). Obejrzane obok Chrome i Firefoksa (macierze z nawiasami,
`cases`, `aligned`, `array` z kreskami, `smallmatrix`, `gathered`): wysokości wierszy i wyrównanie jak
w Chrome. Przy okazji poprawka czytnika MathML: spacja niełamliwa w tokenie nie jest odstępem do zwinięcia.

**Stan pomiaru: skład przyjmuje każdy wzór, który przyjmuje zamiana na MathML**, bez błędu i bez
przybliżeń: 107 113 z 107 113 (poziom 5), 28 724 z 28 724 (matematyka), 12 978 z 12 978 (nauki fizyczne),
1498 z 1498 (technika), 1004 z 1004 (Word). To liczba wzorów złożonych, nie ocena jakości składu: tę da
dopiero pomiar M8 (B6).

**Publiczne API i polecenie zrobione** (wymagania `SVG-003`…`SVG-005`, `LAY-013`): pakiet `mathsvg`
(`ParseFont`, `FromMathML`, `FromLaTeX`, `Image` z wymiarami w em, `*Error` z kodem i położeniem), polecenie
z trzema drogami (`-from latex|mathml`, `-to mathml|svg`, `-font`), wzorzec skrótów i wymiarów SVG dla
każdego pliku korpusu (`mathsvg/testdata/corpus.tsv`), fuzzing obu wejść (po minucie, bez awarii; znalazł
ujemną szerokość wzoru złożonego z samego `\!`, poprawione). Doszły indeksy przed podstawą
(`mmultiscripts`) i reguła osi rozciągania dla znaków, które mają w czcionce tylko konstrukcję poziomą
(dzięki niej `\widetilde`, zapisane dla własnego składu znakiem U+0303, się rozciąga). Program używający
tylko MathML nie urósł (sonda rozmiaru: 1 827 058 bajtów wobec 1 827 042); polecenie ma teraz czcionkę
i 3,1 MB.

**B6, pierwszy pomiar M8** (`tools/svglayout`, `docs/results/svg-layout.*`, metoda w `docs/methodology.md`):
wymiary naszego składu wobec wymiarów, jakie temu samemu MathML nadaje Chrome 158 tą samą czcionką.
Narzędzie wyłącza w silniku dwie rzeczy, których Chrome nie robi (kształty `ssty` w indeksach, poprawka
kursywy na końcu wzoru), i liczy osobno wzory bez konstrukcji, które Chrome składa inaczej niż
specyfikacja (szerokość znaków rozciąganych, pierwiastków i dużych operatorów; wysokość kursywnego f;
brak odstępów przy operatorze z indeksem). Wśród takich wzorów korpusu poziomu 5 (42 478 z 66 510
różnych): w granicach 1% jest 71,27%, 2% 90,02%, 5% 98,97%, 10% 99,92%. Wśród wszystkich: 5% 91,25%, 10%
96,60%.

Czytanie wzorów odstających dało jedną poprawkę u nas: poprawka kursywy ostatniego glifu była doliczana
w każdym zagnieżdżonym wierszu (tak, jak dosłownie mówi punkt 3.3.1.2 specyfikacji, który zarazem przekazuje
ją wyżej); teraz jest przekazywana wyżej i doliczana raz, na końcu wzoru. Pozostałe różnice wśród wzorów
porównywalnych to, w przeczytanej części, zachowania Chrome (brak poprawki kursywy między literą pochyłą
a następnym znakiem, postać operatora po odstępie, pudełko wzoru zaczynającego się od indeksu).

Zostaje z B6: porównanie z MathJax, porównanie obrazów (nie tylko wymiarów), przeczytanie większej próbki
wzorów z konstrukcjami wyłączonymi z porównania.

**B7, próba w `gopdfgo` (2026-11-30).** Strona HTML z pięcioma wzorami w wierszu tekstu, pięcioma wzorami
wystawionymi (suma z granicami, całka, macierz, `cases`, pochodna w nawiasach ze strzałką, klamrą i kolorową
ramką) oraz tymi samymi wzorami przy piśmie 8 pt i 20 pt, z SVG wstawionym wprost w HTML, zamieniona na PDF
poleceniem `gopdfgo` (wersja 0.1.1, bez żadnej zmiany w tamtym repozytorium). Wynik: wszystkie wzory
narysowane, wzory w wierszu stoją na linii bazowej tekstu, rozmiar idzie za rozmiarem pisma, kolor
zachowany; układ strony taki sam jak tego samego HTML w Chrome 158 (porównanie obrazów na oko). Łańcuch
LaTeX → SVG → HTML → PDF działa więc bez przeglądarki i bez środowiska JavaScript. Po stronie `gopdfgo`
zostaje decyzja, czy sam zamienia `<math>` z HTML przez `mathsvg.FromMathML`; po naszej: kampania fuzzingu
i wydanie.

## Postać wzoru w HTML i w PDF (decyzja właściciela, 2026-11-30)

1. **W HTML domyślnie MathML.** Adapter odbiorcy (`Config.Math` w `gomdgo`, jego ADR 0019) woła
   `formula.MathML`. Powody: wzór zostaje treścią (zaznaczanie, kopiowanie, czytnik ekranu), rozmiar i kolor
   bierze z otaczającego tekstu, zapis jest wielokrotnie mniejszy niż SVG, a ten sam HTML służy do oglądania
   i do druku. Cena: wygląd w przeglądarce zależy od przeglądarki i od czcionki matematycznej w systemie.
2. **SVG powstaje przy druku do PDF.** Odbiorca składający HTML bez silnika MathML zamienia napotkany `<math>`
   przez `mathsvg.FromMathML`; po to wejściem silnika składu jest MathML Core (punkt 2 wyżej). Zalecany układ
   po stronie `gopdfgo`: punkt rozszerzenia jak `Config.Math`, czyli funkcja „`<math>` → SVG” podana przez
   wywołującego, bez importu `gomathgo` w `gopdfgo` (wiersz 5 tabeli decyzji: `gopdfgo` nie uczy się MathML).
   Funkcję podłącza odbiorca, który spina potok (`gopressgo`). Decyzja i ADR należą do sesji `gopdfgo`.
3. **SVG już w HTML jest opcją odbiorcy**, nie ustawieniem domyślnym: adapter woła wtedy `mathsvg.FromLaTeX`.
   Do poczty, przeglądarek osadzonych bez MathML i archiwum, gdzie wygląd ma być wszędzie ten sam.
4. **Po naszej stronie API się nie zmienia.** Obie drogi istnieją (`formula.MathML`, `mathsvg.FromLaTeX`,
   `mathsvg.FromMathML`); wybór zapada w module odbiorcy. Przekaz dla sąsiadów: `docs/notes-from-gomdgo.md`.

Kolor (2026-11-30): element `<svg>` ma `fill="currentColor"`, więc wzór bierze kolor otaczającego tekstu;
kolor nadany we wzorze stoi na ścieżkach i ma pierwszeństwo. Wcześniej wzór w kolorowym akapicie był czarny.
Sprawdzone na stronie z akapitem czarnym, niebieskim i z zagnieżdżonym zielonym, w `gopdfgo` 0.1.1 i w Chrome 158.

Do sprawdzenia przed pierwszym użyciem: wzory z korpusu `godocxgo` przechodzą dziś przez `formula.MathML`
w trybie ścisłym (jego `tools/check`), a nie przez `mathsvg`; skład może zwrócić błąd tam, gdzie zapis MathML
się udaje.

## Budowa

```
wzór (LaTeX) ──► lexer, parser (są) ──► drzewo ──┬─► MathML (jest)
                                                 └─► skład: pudełka ──► SVG
czcionka (plik) ──► czytnik OpenType: cmap, metryki, zarysy, MATH ──┘
```

1. **Wspólny przód.** SVG korzysta z tego samego skanera, parsera, tabel poleceń, limitów i błędów co MathML.
   Zakres poleceń i kody błędów są te same; nowy jest tylko błąd braku glifu w czcionce.
2. **Czytnik czcionki** (`internal/opentype`): katalog tabel, `cmap`, `head`, `hhea`, `hmtx`, `maxp`, zarysy
   glifów, tabela `MATH` (stałe, poprawki kursywy, punkty zaczepienia akcentów, warianty i złożenia pionowe
   oraz poziome), z `GSUB` tylko pojedyncze podstawienie cechy `ssty` (kształty dla indeksów). Pisany ze
   specyfikacji OpenType; `tools/mathtable` jest jego zalążkiem. Czytnik jest odporny na błędny plik (błąd,
   nie panika) i ma własny fuzzing.
3. **Skład** (`internal/layout`): pudełka z szerokością, wysokością i głębokością; reguły z dodatku G The
   TeXbook, ze stałymi z tabeli MATH w miejsce parametrów czcionek TeX-a (odpowiedniość opisuje specyfikacja
   OpenType MATH). Style D, T, S, SS i ich odmiany ścieśnione; odstępy między klasami atomów z tabeli
   z rozdziału 18. Skład nie zależy od zapisu wyniku: wydaje listę „glif w miejscu” i „prostokąt w miejscu”.
4. **Zapis SVG.** Jeden element `<svg>` z `viewBox`, szerokością i wysokością w em; glify jako `<path>`,
   kreski jako `<rect>`, kolor przez `fill`. Bez tekstu, czcionek, CSS, skryptów, odsyłaczy i `foreignObject`.
   Stała lista elementów i atrybutów z testem jak `TestSafeOutput`; liczby w stałym formacie, żeby wynik był
   powtarzalny co do bajta.
5. **Miary dla wywołującego.** Wzór w wierszu trzeba osadzić na linii bazowej tekstu, więc wynik niesie
   szerokość, wysokość i głębokość (część pod linią bazową) w em.

## Etapy

Nakłady w dniach pracy sesji; to szacunek, nie pomiar.

| Etap | Zakres | Miara zakończenia | Nakład |
|---|---|---|---|
| B0 | decyzje z listy niżej, szkielet pakietów, plik czcionki z wpisem w `NOTICE`, wymagania `FONT-`, `LAY-`, `SVG-` | ADR przyjęte, testy szkieletu | 0,5–1 |
| B1 | czytnik czcionki: tabele, `cmap`, metryki, zarysy, `MATH`, `ssty` | wartości zgodne z `tools/mathtable` i z wypisem drugiego, niezależnego narzędzia (czarna skrzynka); zarys każdego glifu czcionki daje się zapisać; fuzzing czytnika | 4–6 |
| B2 | pudełka, zapis SVG, wzory w jednym wierszu: identyfikatory, liczby, operatory z odstępami klas, kroje, tekst, odstępy, indeksy górne i dolne, style | wzorce SVG dla plików korpusu z tej grupy; lista dozwolonych elementów; powtarzalność | 3–4 |
| B3 | ułamki, symbole Newtona, pierwiastki, operatory n-arne z granicami, ograniczniki rozciągane (warianty i złożenia), `\big…` | jw. dla tej grupy | 4–5 |
| B4 | akcenty i akcenty szerokie, nakrycia (kreski, klamry, strzałki), `\overset`, `\xrightarrow`, `\boxed`, `\cancel`, `\phantom`, kolor | jw. | 3–4 |
| B5 | tabele: macierze, `cases`, `aligned`, `align`, `alignat`, `array` z kreskami | jw.; cały korpus własny ma wzorzec SVG | 3–4 |
| B6 | pomiar M8 i poprawki: porównanie z odniesieniami na korpusach publicznych, przeczytanie odstających wzorów | M8 zmierzone i zapisane; próg ustalony po pierwszym pomiarze, jak przy M6 | 4–6 |
| B7 | odbiór: próba w `gopdfgo` (wzór w wierszu na linii bazowej, wzór wystawiony), opcja `-svg` w poleceniu, wiersze w README, kampania fuzzingu, wydanie | PDF z wzorami z korpusu; `v0.2.0` | 2–3 |

Razem 24–33 dni, czyli 5–7 tygodni; to więcej niż wcześniejszy szacunek 3–5 tygodni, bo doszedł czytnik
zarysów CFF i pomiar M8 z dwoma odniesieniami. Największe ryzyko: B3 i B4 (rozciąganie i akcenty), bo tam
reguły TeX-a i dane czcionki OpenType rozchodzą się najbardziej.

## Jak sprawdzamy (M8)

- **Wzorce.** Każdy plik korpusu dostaje wzorzec `.svg`; zmiana wzorca wymaga obejrzenia rysunku.
- **Odniesienie 1: przeglądarka z tą samą czcionką.** Nasz MathML złożony przez Firefoksa i Chrome czcionką
  STIX Two Math; porównujemy szerokość, wysokość i głębokość wzoru z naszym SVG (rozszerzenie
  `tools/compare -layout`). Ta sama czcionka po obu stronach, więc różnica mierzy reguły składu.
- **Odniesienie 2: MathJax** (SVG, czarna skrzynka pod Node.js): rozmiar wzoru i porównanie obrazów po
  rasteryzacji. Inna czcionka, więc próg luźniejszy.
- **Obraz.** Dla odstających wzorów zrzuty obok siebie w dużej skali i przeczytanie każdego (wniosek z ADR
  0007: mała skala nie wystarcza).
- **Bezpieczeństwo i odporność:** lista dozwolonych elementów i atrybutów, `FuzzSVG`, czas liniowy, limit
  rozmiaru wyniku.
- **U odbiorcy:** `gopdfgo` rysuje nasz SVG; raster strony porównany z rastrem tego samego SVG w Chrome.

## Do decyzji właściciela

| # | Sprawa | Rekomendacja |
|---|---|---|
| 1 | Czcionka (pytanie otwarte 3) | STIX Two Math 2.13 (OFL 1.1): tę sprawdzaliśmy w trzech przeglądarkach, ma pełną tabelę MATH i szeroki zestaw znaków |
| 2 | Gdzie leży plik czcionki | w repozytorium, w osobnym pakiecie (np. `mathfont/stixtwo`), z wpisem w `NOTICE` i tekstem OFL; program, który używa tylko MathML, nie płaci za 839 kB. Wywołujący może podać inną czcionkę z tabelą MATH |
| 3 | Zarysy CFF czy TrueType | własny interpreter zarysów CFF (Type 2), pisany ze specyfikacji Adobe; alternatywa to wydanie TrueType tej czcionki i przeniesienie czytnika z `gomermaidgo`, ale wtedy nie przeczytamy innych czcionek matematycznych, które są prawie zawsze w CFF. Rozstrzygamy w B0 po sprawdzeniu, co wydawca udostępnia |
| 4 | Glify jako ścieżki czy tekst | ścieżki: wynik samowystarczalny, ten sam w każdym odbiorniku, rysowany przez `gopdfgo` bez czcionki. Koszt: większy plik (do zmierzenia; `<use>` dla powtórzonych glifów jako opcja późniejsza) i brak zaznaczania tekstu |
| 5 | Kto składa wzór do PDF (pytanie otwarte 4) | `gomathgo` wydaje SVG, `gopdfgo` go rysuje; `gopdfgo` nie uczy się MathML |
| 6 | Postać API | `formula.SVG(src, formula.SVGOptions{Font, Display, Strict}) (formula.Image, error)`, gdzie `Image` ma `SVG []byte` oraz `Width`, `Height`, `Depth` w em; rozmiar pisma ustala odbiorca przez `font-size`, bo wymiary są w em |
| 7 | Dostępność (pytanie otwarte 8) | opcjonalny `<title>` ze źródłem LaTeX; domyślnie wyłączony, bo to tekst z wejścia w wyniku (zapisany bezpiecznie) |
| 8 | Kolejność wydań | `v0.1.0` (MathML) po kampanii fuzzingu, niezależnie od etapu B; SVG wychodzi jako `v0.2.0` |
| 9 | Zakres pierwszego SVG | cały zakres MathML (658 poleceń); polecenie, którego skład nie jest gotowy, daje do czasu ukończenia błąd `unsupported-in-svg`, nigdy wynik przybliżony |

## Skutki

- Moduł główny nadal bez zależności; dochodzi pierwszy cudzy materiał w repozytorium (czcionka, OFL 1.1).
- Rodowód: piszemy ze specyfikacji OpenType (w tym MATH i CFF), The TeXbook i dokumentacji MathML Core.
  `d2lang/mathjax-go`, `go-tex/math`, MathJax i pozostałe silniki wolno tylko uruchamiać; ich kodu nie czytamy.
- Poprawki składu znalezione w etapie B mogą wskazać usterki w MathML (te same reguły odstępów); naprawiamy
  je w obu wyjściach.
- Wspólny czytnik czcionek dla rodziny (`gomermaidgo`, `gomathgo`) rozważamy dopiero po B1, gdy będzie
  wiadomo, ile kodu jest naprawdę wspólne (rozmowa z 2026-11-30 o `gosvggo`).

**Pomiar czasu powtórzony i obcy MathML** (2026-11-30): `tools/compare` na wolnej maszynie (polecenie z czcionką
3 073 298 B, pytanie otwarte 24 zamknięte). Czytnik i skład przyjmują MathML innych narzędzi (`semantics`,
`class`, `mathvariant`, kolory nazwane; wymagania `LAY-014`…`LAY-017`, decyzje i wynik w ADR 0011).

**MathJax jako drugie odniesienie** (2026-11-30, `tools/compare -mathjax`, `docs/results/svg-mathjax.txt`):
wymiary naszego SVG wobec SVG z MathJax 4.1.3 dla tych samych wzorów LaTeX. Czcionki są różne, więc miarą jest
odległość stosunku wymiarów od jego mediany; osobno liczone są wzory, których nie dało się porównać z Chrome.
Czytanie wzorów najdalszych od mediany dało trzy ustalenia:

- **Odstępstwo od litery specyfikacji: tolerancja ogranicznika** (wymaganie `LAY-019`). MathML Core każe
  rozciągnąć ogranicznik co najmniej do wysokości treści, więc `\left( x_i \right)` dostawał nawias o stopień
  większy, a `\left\| e_i \right\|` kreski wysokości 1,76 em. TeX (reguła 19 dodatku G) zadowala się 0,901
  potrzebnej wysokości i najwyżej 5 pt mniej. Skład SVG stosuje regułę TeX-a; przeglądarka składająca nasz
  MathML nadal rośnie według MathML Core.
- **Czcionka: `‖` rośnie skokiem.** STIX Two Math ma dla `|` i `‖` jeden wariant i złożenie z dwóch części;
  łącznik końcowej części `‖` ma 100 jednostek (u `|` 800), więc pierwsze złożenie ma 1,75 em. Norma z treścią
  wyższą niż ok. 1,03 em dostaje od razu takie kreski. Zostaje, jak jest (dane czcionki).
- **`alignat` jest szersze niż w LaTeX-u**: składamy je jak `align`, z odstępem między parami kolumn (CMD-029),
  a amsmath odstępu w `alignat` nie daje. To własność naszego MathML, nie składu (pytanie otwarte 18).
  Poprawione tego samego dnia: komórki `alignat` mają zerowy odstęp z obu stron.

Wysokość ułamka w wierszu (u nas ok. 1,5 em, w MathJax ok. 1,1 em) wynika ze stałych czcionki STIX
(`FractionNumeratorShiftUp` 585) i zgadza się z Chrome.

**Porównanie obrazów** (2026-11-30, `tools/svglayout -images`, `docs/results/svg-images.txt`): ten sam MathML
rysuje Chrome i nasz skład, obok siebie, z tą samą linią bazową; zrzut strony porównujemy piksel po pikselu
(miara: udział zaczernionych pikseli, które mają odpowiednik w odległości 2 pikseli urządzenia). Ustalenia:

- **Wada w naszym MathML, poprawiona** (wymaganie `MML-012`): działanie stojące po samym tekście
  (`\text{A} + \text{B}`) traciło odstępy, bo MathML Core pomija `mtext` przy ustalaniu postaci operatora i plus
  stawał się przedrostkowy. Chrome tej reguły nie stosuje, więc w przeglądarce wada była niewidoczna; w naszym
  SVG była. Zapisujemy teraz `form="infix"`.
- **Chrome nie dolicza poprawki kursywy** także wewnątrz wiersza (kursywne V przed nawiasem) ani przed indeksem
  górnym (`V^2`: dwójka nachodzi na literę). Nasz zwykły skład ją dolicza, jak każe specyfikacja; tryb
  porównawczy (`LikeChrome`) jej nie dolicza.
- **Odstępstwo od specyfikacji: rozmiar indeksów trzeciego i dalszych poziomów.** CSS (`math-depth`) zmniejsza
  pismo o 0,71 na każdy poziom ponad drugi; my, jak TeX, zatrzymujemy się na rozmiarze drugiego poziomu
  (`ScriptScriptPercentScaleDown`), żeby wieże wykładników pozostały czytelne. Tryb porównawczy zmniejsza jak
  Chrome.
- Znana różnica bez zmiany: samotna relacja w komórce (`&\,=\,&` w `alignat`) dostaje u nas odstępy relacji,
  a w Chrome nie.

