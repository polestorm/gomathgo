# Wymagania: wynik SVG (etap B)

Plan: ADR 0010.

| Id | Wymaganie |
|---|---|
| SVG-001 | Wynik to jeden element `<svg>` z atrybutami `xmlns`, `width`, `height`, `viewBox`, `fill` (zawsze `currentColor`: wzór bierze kolor otaczającego tekstu), `overflow` i `style` (tylko `vertical-align`), zawierający wyłącznie elementy `<path>` (atrybuty `transform`, `fill`, `d`) i `<rect>` (`x`, `y`, `width`, `height`, `fill`). Nie ma w nim tekstu, czcionek, CSS poza `vertical-align`, skryptów ani odsyłaczy; żaden bajt wejścia nie trafia do wyniku poza kolorem w postaci `#rrggbb`. |
| SVG-002 | Wymiary elementu są w em, układ współrzędnych rysunku w jednostkach czcionki; `vertical-align` ustawia linię bazową wzoru na linii bazowej tekstu. Liczby mają stały format, więc ten sam wzór daje ten sam wynik co do bajta. |
| SVG-003 | Każdy plik korpusu biblioteki daje SVG; skrót wyniku i wymiary są zapisane we wzorcu `mathsvg/testdata/corpus.tsv`, więc zmiana składu albo zapisu jest widoczna w teście. |
| SVG-004 | Pakiet `mathsvg` zamienia MathML Core na SVG (`FromMathML`) i LaTeX na SVG (`FromLaTeX`, przez ten sam skład), z czcionką podaną przez wywołującego (`ParseFont`). Wynik niesie szerokość, wysokość i głębokość w em. Błąd w LaTeX-u jest typu `*formula.Error`, pozostałe typu `*mathsvg.Error` ze stałym kodem i położeniem w MathML; z błędem nie ma wyniku częściowego. Polecenie `gomathgo` udostępnia trzy drogi: LaTeX → MathML, LaTeX → SVG, MathML → SVG. |
| SVG-005 | Zamiana z LaTeX-u na SVG używa MathML przeznaczonego dla własnego składu: tam, gdzie zapis dla przeglądarek jest dobrany pod ich usterki, skład dostaje znak, który czcionka umie rozciągać (`\widetilde`: U+0303). Wynik `formula.MathML` się przez to nie zmienia. |
