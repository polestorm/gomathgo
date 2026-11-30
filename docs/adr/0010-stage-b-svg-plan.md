# ADR 0010: plan etapu B (wyjście SVG własnym silnikiem składu)

Data: 2026-11-30. Stan: **robocze**; plan do potwierdzenia przez właściciela, punkty „Do decyzji” czekają na
odpowiedź. Rozwija punkt 5 ADR 0001 oraz etapy 7 i 8 planu.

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
