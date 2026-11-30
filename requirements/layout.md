# Wymagania: skład (etap B)

Źródło: specyfikacja MathML Core, rozdział 3, i stałe tabeli OpenType MATH. Plan: ADR 0010.

| Id | Wymaganie |
|---|---|
| LAY-001 | Token (`mi`, `mn`, `mtext`, `mo`) jest składany jako ciąg glifów: szerokość to suma szerokości glifów, wysokość i głębokość to granice rysunku (MathML Core 3.2.1.1). Pojedyncza litera w `mi` jest zamieniana na kursywę matematyczną (dodatek C.1), chyba że element ma `mathvariant="normal"`. W indeksach używany jest kształt glifu z cechy `ssty`. |
| LAY-002 | Wiersz (`math`, `mrow`, `mstyle`) układa dzieci na linii bazowej według punktu 3.3.1.2: operator dostaje odstępy z atrybutów `lspace` i `rspace`, a gdy ich nie ma, ze słownika operatorów według postaci wynikającej z położenia; poprawka kursywy jest dodawana między glifem pochyłym a następnym niepochyłym. `mspace` daje odstęp o podanej szerokości, także ujemny. |
| LAY-003 | Indeksy (`msub`, `msup`, `msubsup`) są składane według punktu 3.4.1: pismo zmniejszone według stałych czcionki, przesunięcia według `SubscriptShiftDown`, `SuperscriptShiftUp` (w stylu ścieśnionym `SuperscriptShiftUpCramped`) i pozostałych stałych, odstęp między indeksami co najmniej `SubSuperscriptGapMin`, po indeksie `SpaceAfterScript`. |
| LAY-004 | Element, atrybut albo wartość, których skład nie rozumie albo jeszcze nie umie złożyć, dają błąd ze stałym kodem i położeniem elementu, nigdy wynik przybliżony; dotyczy to także operatora, który powinien zostać rozciągnięty, i znaku, którego czcionka nie ma. |
| LAY-005 | Ułamek (`mfrac`) jest składany według punktu 3.3.2: licznik i mianownik wyśrodkowane, w stylu wystawionym pismem bez zmian, w pozostałych mniejszym o stopień, mianownik w stylu ścieśnionym; kreska grubości `FractionRuleThickness` (albo z `linethickness`) na osi wzoru, odstępy od kreski co najmniej według stałych czcionki; z `linethickness="0"` bez kreski, jako stos ze stałymi `Stack…`. Po bokach ułamka jest odstęp 1/16 em (odpowiednik piksela z arkusza przeglądarki). |
