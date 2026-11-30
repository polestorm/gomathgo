# Wymagania: postać wyniku MathML

Źródło: MathML Core (W3C, Candidate Recommendation Snapshot 2025-06-24), zwłaszcza rozdziały 3.2
(elementy znakowe, algorytm postaci operatora), 3.4 (indeksy), 3.5 (tabele) i dodatek B (słownik
operatorów); The TeXbook, rozdział 18 i dodatek G (klasy atomów i odstępy). Uzasadnienia w ADR 0002.

| Id | Wymaganie |
|---|---|
| MML-001 | Identyfikator to `<mi>`. Przeglądarka sama pochyla `<mi>` z jednym znakiem; znak, który ma zostać prosty (wielka litera grecka, `\nabla`, litera w `\mathrm`), dostaje `mathvariant="normal"`. |
| MML-002 | Liczba to jeden `<mn>`. |
| MML-003 | Działania, relacje, znaki przestankowe i ograniczniki to `<mo>`. Odstępy zostawiamy słownikowi operatorów przeglądarki tam, gdzie zgadza się z TeX-em; gdzie się różni, podajemy `lspace` i `rspace` wprost: znak zwykły zapisany jako `<mo>` (`/`, `!`, `\|`, prim) ma odstępy zerowe, relacja `:` ma 5/18 em. |
| MML-004 | Działanie dwuargumentowe bez lewego albo prawego argumentu jest zwykłym znakiem (TeX, dodatek G, reguła 5): na początku listy, po działaniu, operatorze, relacji, otwarciu i znaku przestankowym oraz przed relacją, zamknięciem, znakiem przestankowym i końcem listy dostaje `lspace="0" rspace="0"`. |
| MML-005 | Nazwa funkcji to `<mi>` (z indeksami nad i pod: `<mo movablelimits>` bez odstępów). Po nazwie, za którą stoi argument, idzie `<mo>&#x2061;</mo>` (zastosowanie funkcji), a między nazwą a sąsiednim zwykłym atomem wąski odstęp `<mspace width="0.1667em"/>`, jak w TeX-u między Op i Ord. |
| MML-006 | Indeksy z boku to `<msub>`, `<msup>`, `<msubsup>`; nad i pod to `<munder>`, `<mover>`, `<munderover>`. Operator n-arny zostawia przeglądarce przeniesienie indeksów na bok we wzorze w wierszu (`movablelimits` ze słownika); `\limits` daje `movablelimits="false"`. |
| MML-007 | Grupa z jednym elementem nie dostaje `<mrow>`; z wieloma albo pusta dostaje. Operator, który jest w grupie albo w argumencie sam, traci odstępy (`a{=}b`, `3{,}14`, `x^{+}`); nie dotyczy to podstawy indeksów i dopisków. |
| MML-008 | Kroje poza prostym zapisujemy znakami bloku Mathematical Alphanumeric Symbols (U+1D400–U+1D7FF) z wyjątkami z bloku Letterlike Symbols (ℎ, ℬ, ℂ, ℝ…), bo MathML Core zna tylko `mathvariant="normal"`. Litery kroju tekstowego (`\mathrm`, `\mathbf`, `\mathit`, `\mathsf`, `\mathtt`) stojące obok siebie tworzą jeden `<mi>`. |
| MML-009 | Atrybut `style` ma wartości tylko ze stałej listy: wyrównanie komórki (`text-align`, w `aligned` także zerowy odstęp wewnątrz pary kolumn; obok niego `columnalign` dla silników MathML 3), ramka `\boxed`, skreślenie `\cancel` (`background:linear-gradient(…)` o stałej treści: kreska `currentColor` grubości 0,06 em po przekątnej) i kreska `\overline` (`border-top:0.05em solid;padding-top:0.1em`) na `<mrow>`, odstęp ujemny na `<mspace>` (`margin-left`) i kreski komórki `array` (`border-left`, `border-right`, `border-top`, `border-bottom`, każda `0.04em solid`, po wyrównaniu, w tej kolejności). |
| MML-010 | Ogranicznik bez `\left` dostaje `stretchy="false"`. Ogranicznik `\left`/`\right` dostaje `form="prefix"`/`form="postfix"`; jeśli słownik nie zna go jako rozciąganego (`/`, `\`, strzałki), a także dla `\middle` i `\big…`, podajemy `stretchy="true" symmetric="true"` i odstępy wprost. Ogranicznik `.` nie daje elementu. |
| MML-011 | Kolor zapisujemy jako `<mstyle mathcolor="#rrggbb">` wokół zawartości; wartość pochodzi ze stałej tabeli nazw (CMD-043), nigdy z wejścia. |
