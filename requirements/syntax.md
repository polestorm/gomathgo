# Wymagania: składnia wejścia

Źródło: The TeXbook (rozdziały 7, 16–18), dokumentacja LaTeX i amsmath. Wejście to treść wzoru bez
ograniczników `$…$`; tryb jest zawsze matematyczny.

| Id | Wymaganie |
|---|---|
| SYN-001 | Spacje, tabulatory i znaki końca wiersza między elementami nie mają znaczenia. Znak `%` zaczyna komentarz do końca wiersza. |
| SYN-002 | Grupa `{…}` jest jednym zwykłym atomem; grupa pusta jest dozwolona i daje pusty `<mrow>`. |
| SYN-003 | Litera ASCII jest identyfikatorem. Litera spoza ASCII też. Znak spoza ASCII, który jest wynikiem polecenia z listy (np. `α`, `≤`, `∑`), znaczy to samo co to polecenie. Inne znaki spoza ASCII dają błąd `unsupported-character`. |
| SYN-004 | Sąsiednie cyfry tworzą jedną liczbę; kropka, po której bezpośrednio stoi cyfra, należy do liczby. Indeks dotyczy tylko ostatniej cyfry (`12^3` to 1 i 2³), jak w TeX-u. |
| SYN-005 | Znaki ASCII o stałym znaczeniu: `+ - *` (działania; `-` to U+2212, `*` to U+2217), `= < > :` (relacje), `, ;` (znaki przestankowe), `. / ! ? \|` (znaki zwykłe), `( [` i `) ]` (ograniczniki), `@`, `~` (spacja nierozdzielająca). Znaki `# $ "` i `` ` `` dają błąd `unsupported-character`. |
| SYN-006 | Polecenie to `\` i litery ASCII albo `\` i jeden inny znak. Argumentem polecenia jest grupa albo jeden element bez indeksów (znak albo polecenie z własnymi argumentami). Brak argumentu daje `missing-argument`. |
| SYN-007 | `^` i `_` dodają indeks górny i dolny, w dowolnej kolejności, najwyżej po jednym (`double-superscript`, `double-subscript`). Apostrofy to znak prim w indeksie górnym i łączą się z następującym `^`. Indeks bez podstawy dostaje podstawę pustą. |
| SYN-008 | `\sqrt` przyjmuje argument opcjonalny `[…]` (stopień pierwiastka); kończy go pierwszy `]` poza grupą. |
| SYN-009 | Środowisko to `\begin{nazwa} … \end{nazwa}`; `&` rozdziela komórki, `\\` wiersze. Pusty ostatni wiersz po końcowym `\\` jest pomijany. Wiersze mogą mieć różną liczbę komórek. `\\[długość]` (dodatkowy odstęp między wierszami, argument tuż za `\\`) jest przyjmowane i pomijane: MathML Core nie ma odpowiednika, a treść wzoru się nie zmienia; argument, który nie jest długością TeX-a, daje `invalid-argument`. Poza środowiskiem `&` i `\\` dają `misplaced-alignment`. |
| SYN-010 | Makr nie ma: `\def`, `\newcommand`, `\let`, `\csname` i każde inne polecenie spoza zamkniętej listy daje `unknown-command`. Wzór nie może zdefiniować niczego, co by się rozwijało. |
| SYN-011 | Limity: wejście najwyżej `MaxInputLength` (65 536) bajtów, zagnieżdżenie najwyżej `MaxNestingDepth` (100). Do głębokości liczy się każda konstrukcja, która zagnieżdża drzewo: grupa, argument bez klamer, `\left`, środowisko, argument opcjonalny i przełącznik stylu. |
| SYN-012 | Konstrukcja spoza zakresu daje błąd; żadna część wzoru nie znika po cichu. Dotyczy to też `\tag`, `\label`, `\color`, `\href`, środowisk `equation`, `gather`, `multline` i specyfikacji kolumn innych niż `l`, `c`, `r`. |
| SYN-013 | Po `\left`, `\middle`, `\right` i poleceniach `\big…` stoi ogranicznik: `( ) [ ] \| / . < >` albo polecenie ogranicznika z listy; `.` oznacza brak znaku. Inny element daje `invalid-delimiter`. `\left` bez `\right` (i odwrotnie) daje `unbalanced-delimiters`. |
