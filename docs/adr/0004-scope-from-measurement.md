# ADR 0004: rozszerzenie zakresu według pomiaru na wzorach pisanych ręcznie

Data: 2026-11-29. Stan: **przyjęte** (właściciel, 2026-11-30), razem z punktem 3 (`\\[długość]`). Rozstrzyga pytania otwarte
10 i 12; zmienia punkt 7 ADR 0002 (lista konstrukcji poza zakresem).

## Kontekst

Pomiar M6 na wzorach z dokumentów Worda (ADR 0003) dał 99,0%, ale na słowniku z niespełna stu poleceń.
Żeby wiedzieć, czego brakuje ludziom piszącym LaTeX ręcznie, doszedł drugi korpus: 28 736 wzorów ze znaczników
`<math>` w 276 artykułach angielskiej Wikipedii (lista „Vital articles, Level 4, Mathematics”, wersje
przypięte w `testdata/public/wikipedia.json`; opis w `docs/coverage.md`). Pierwszy pomiar: 94,1%.

## Decyzje

1. **Dodajemy to, co jest LaTeX-em albo amsmath i ma odpowiednik w MathML Core.** W kolejności liczby wzorów,
   które przestały dawać błąd w pierwszym pomiarze:

   | Konstrukcja | Wzorów | Zapis w wyniku |
   |---|---|---|
   | środowiska `align`, `align*`, `alignat`, `alignat*` | 648 | jak `aligned`; numerów równań nie ma |
   | `\over`, `\atop`, `\choose` | 108 | `<mfrac>`, bez kreski dla `\atop` i `\choose` |
   | `\operatorname` z dowolnym argumentem, także bez klamer | 67 | argument pisany prosto, klasa operatora |
   | `\cfrac` | 31 | `<mfrac displaystyle="true">` |
   | `\xrightarrow`, `\xleftarrow` | 26 | `<mover>` albo `<munderover>` ze strzałką rozciąganą |
   | `\\[długość]` | 23 | argument pomijany (punkt 3) |
   | `\not` | 18 | znak zaprzeczony z Unicode albo U+0338 |
   | `\mathrel`, `\mathbin`, `\mathop`, `\mathord` | 31 | odstępy klasy atrybutami albo `<mspace>` |
   | `\rm`, `\bf`, `\it`, `\cal`, `\sf`, `\tt` | 15 | krój do końca grupy |
   | `smallmatrix` | 13 | `<mstyle scriptlevel="1">` wokół `<mtable>` |
   | `\hbox`, `\mod`, `\varGamma`…`\varOmega`, `\Diamond`, `\subsetneqq`, `\supsetneqq`, `\thickapprox`, `\thicksim` | 15 | wpisy w tabelach |

   Po zmianach: 28 025 z 28 736 (97,5%). Każda konstrukcja ma wymaganie (CMD-037–041 i zmienione CMD-010,
   013, 018, 021, 024, 027, 029, SYN-009) i plik korpusu.
2. **Nie dodajemy skrótów Wikipedii.** (Zmienione tego samego dnia przez ADR 0005: skróty są przyjmowane
   domyślnie, a tryb ścisły je odrzuca.) `\R`, `\N`, `\Z`, `\C`, `\Q`, `\Reals`, `\Complex`, `\bold`, `\sgn`,
   `\and`, `\or`, `\isin`, `\lang`, `\rarr`, `\Beta` i podobne definiuje program Wikipedii, nie LaTeX; w LaTeX-u
   bez własnych makr dają błąd, a `\C` i `\O` znaczą tam coś innego. To około 600 z 711 pozostałych błędów.
   KaTeX i Temml część z nich przyjmują, stąd ich wyższy wynik w porównaniu. Decyzja należy do właściciela
   (pytanie otwarte 15): to pierwszy przypadek, w którym „podzbiór LaTeX” i „to, co ludzie piszą” się rozchodzą.
3. **`\\[długość]` przyjmujemy i pomijamy.** To jedyne miejsce, w którym coś z wejścia nie trafia do wyniku.
   Uzasadnienie: argument jest wskazówką składu (odstęp między wierszami), MathML Core nie ma dla niego
   atrybutu, a wartości z wejścia nie wolno nam wpisać do `style`. Treść wzoru zostaje cała. Argument, który
   nie jest długością, nadal daje błąd. Jeśli właściciel uzna to za złamanie zasady „nic nie znika po cichu”,
   wracamy do błędu (koszt: 23 wzory na 28 736).
4. **Zostają błędem, do decyzji** (kolor i kreski w `array` dodane tego samego dnia, ADR 0006)**:** `\color` (56 wzorów; wymaga atrybutu z wartością zależną od wejścia, więc
   stałej listy nazw kolorów), `|` i `\hline` w `array` (16; wymaga kolejnych stałych wartości `style` dla
   obramowań komórek), `\varinjlim` i `\varprojlim` (9), `\cancel` (1), `cases` z trzema kolumnami (1).

## Skutki

- Lista ma 580 poleceń i 16 środowisk (było 545 i 11), 73 wymagania i 81 plików korpusu.
- `\operatorname{a+b}` nie jest już błędem: argument, który nie jest prostą nazwą, jest wzorem.
- Parser ma dwie nowe reguły zależne od grupy: `\over` dzieli całą grupę (drugie `\over` w tej samej grupie
  to błąd, jak w TeX-u), a przełącznik kroju działa do jej końca. Obie zachowują jedno przejście i czas
  liniowy; krótki fuzzing nowego kodu (100 s, 6,6 mln wykonań) bez awarii.
- Wynik na Wikipedii jest niższy niż u KaTeX (99,1%) i Temml (99,2%), zbliżony do pandoc (97,4%);
  `docs/comparison.md` podaje to wprost.
