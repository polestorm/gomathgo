# Wymagania: wynik SVG (etap B)

Plan: ADR 0010.

| Id | Wymaganie |
|---|---|
| SVG-001 | Wynik to jeden element `<svg>` z atrybutami `xmlns`, `width`, `height`, `viewBox`, `overflow` i `style` (tylko `vertical-align`), zawierający wyłącznie elementy `<path>` (atrybuty `transform`, `fill`, `d`) i `<rect>` (`x`, `y`, `width`, `height`, `fill`). Nie ma w nim tekstu, czcionek, CSS poza `vertical-align`, skryptów ani odsyłaczy; żaden bajt wejścia nie trafia do wyniku poza kolorem w postaci `#rrggbb`. |
| SVG-002 | Wymiary elementu są w em, układ współrzędnych rysunku w jednostkach czcionki; `vertical-align` ustawia linię bazową wzoru na linii bazowej tekstu. Liczby mają stały format, więc ten sam wzór daje ten sam wynik co do bajta. |
