# ADR 0006: kolor z listy nazw i kreski w `array`

Data: 2026-11-29. Stan: **przyjęte** (polecenie właściciela z 2026-11-29: dodać `\color` i `|` w `array`).
Zamyka punkt 4 ADR 0004 w tej części i rozszerza stałą listę wartości z ADR 0002.

## Decyzje

1. **Kolor tylko z nazwy.** `\color{nazwa}` działa do końca grupy (jak w LaTeX-u), `\textcolor{nazwa}{wzór}`
   na argument. Zapis: `<mstyle mathcolor="#rrggbb">`. Wartość pochodzi ze stałej tabeli 35 nazw: 19 nazw
   podstawowych pakietu xcolor i 16 nazw z zestawu dvipsnames (te, które mają odpowiednik w zestawie
   podstawowym, oraz `RoyalBlue`, `RedOrange`, `OliveGreen`, które wystąpiły w korpusie). Dzięki temu nadal
   żadna wartość atrybutu nie pochodzi z wejścia (SAFE-004). Model koloru (`\color[rgb]{…}`), zapis
   szesnastkowy, `\definecolor`, `\colorbox` i `\pagecolor` dają błąd.
2. **Wartości kolorów.** Zestaw podstawowy: definicje rgb z dokumentacji xcolor. Dvipsnames: definicje cmyk
   z pamięci dokumentacji, przeliczone wzorem r = (1 − c)(1 − k); `Orange`, `Purple`, `Brown`, `Violet`,
   `RoyalBlue`, `RedOrange` i `OliveGreen` warto przy okazji porównać z tabelą xcolor (różnica dałaby inny
   odcień, nie błąd).
   Sprawdzone 2026-11-30: wszystkie definicje cmyk zgadzają się z `dvipsnam.def` (część `dvipsnames` pliku
   `drivers.dtx` pakietu graphics, CTAN). Wzór przeliczenia był inny niż w xcolor: xcolor liczy
   r = 1 − min(1, c + k) (`xcolor.dtx` 3.02, „Conversion cmyk to cmy” i „Conversion cmy to rgb”). Różnica
   dotyczy tylko kolorów z czernią: `Brown` zmieniony z `#661300` na `#660000`, `OliveGreen` z `#379908`
   na `#009900`. Pozostałe wartości wychodzą tak samo.
3. **`\color{red}{x}` barwi wszystko do końca grupy**, nie tylko `{x}`. Tak działa LaTeX; program Wikipedii
   i MathJax w starszych wersjach barwiły tylko następną grupę. W korpusie Wikipedii 99 ze 193 użyć ma tę
   postać, zwykle wewnątrz własnej grupy (`\mathbf{\color{red}{i}}`), gdzie oba odczytania dają to samo.
4. **Kreski w `array`.** `|` w specyfikacji kolumn daje kreskę pionową, `\hline` na początku wiersza kreskę
   poziomą nad nim (po ostatnim `\\` pod ostatnim wierszem). Zapis: `border-left`, `border-right`,
   `border-top`, `border-bottom` o wartości `0.04em solid` (grubość linii TeX-a, 0,4 pt przy 10 pt) w `style`
   komórki, po wyrównaniu, w stałej kolejności: 45 nowych stałych wartości. Kreska podwójna (`||`,
   `\hline\hline`), `\cline` i `\hline` poza `array` dają błąd.
5. **Granica rozmiaru wyniku rośnie ze 100 do 150 bajtów na bajt wejścia** (DET-003). Pusta komórka
   z wyrównaniem i dwiema kreskami ma 122 bajty, a kosztuje jeden znak `&`. Skrócenie zapisu (np. bez
   `columnalign` albo z `border-width`) dałoby najwyżej kilkanaście bajtów i gorszą czytelność wyniku.

## Skutki

- Wikipedia: 28 722 z 28 736 (99,95%) domyślnie, 28 096 (97,77%) w trybie ścisłym. Zostaje 14 wzorów:
  `\varinjlim`, `\varprojlim` (9), `\cancel` (2), `\\[…]` z czymś innym niż długość (2), `cases` z trzema
  kolumnami (1).
- Lista ma 654 polecenia (583 LaTeX i amsmath, 71 skrótów Wikipedii) i 16 środowisk, 77 wymagań, 84 pliki
  korpusu.
- Skład sprawdzony w WebKit (kreski ciągłe między wierszami, kolory zgodne); w Chrome i Firefoksie nie.
- `README` i `requirements` podają nową granicę rozmiaru; kto polegał na 100, musi przyjąć 150.
