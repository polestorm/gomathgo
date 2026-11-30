# ADR 0002: postać wyniku MathML i zakres pierwszej wersji

Uwaga (2026-11-29): listę konstrukcji poza zakresem z punktu 7 zmienia ADR 0004.

Data: 2026-11-29. Stan: **przyjęte** (właściciel, 2026-11-30); powstało przy realizacji etapów 1–3.

## Kontekst

MathML Core (W3C, Candidate Recommendation Snapshot 2025-06-24) jest węższy niż MathML 3: nie ma `menclose`,
`mfenced`, atrybutów wyrównania tabel (`columnalign`), a `mathvariant` zna tylko wartość `normal` na `<mi>`.
Odstępy wokół operatorów przeglądarka bierze ze słownika operatorów (dodatek B specyfikacji) według postaci
(prefix, infix, postfix) wyznaczonej z położenia w `<mrow>`. TeX wyznacza odstępy inaczej: z klas atomów
(The TeXbook, rozdział 18). Tam, gdzie oba sposoby dają to samo, nie piszemy nic; gdzie się różnią, trzeba
było zdecydować.

## Decyzje

1. **Element główny.** Zawsze `<math xmlns="http://www.w3.org/1998/Math/MathML" display="block|inline">`.
   Przestrzeń nazw kosztuje 44 bajty na wzór, ale wynik jest wtedy poprawny i w HTML, i jako samodzielny XML
   (np. dla czytnika XML w `gopdfgo`).
2. **Odstępy operatorów: słownik przeglądarki plus poprawki.** Działania, relacje, znaki przestankowe
   i operatory n-arne zostawiamy słownikowi. Atrybuty `lspace`/`rspace` podajemy tylko tam, gdzie słownik
   rozchodzi się z TeX-em:
   - znak zwykły zapisany jako `<mo>` (`/`, `!`, `?`, `|`, `.`, prim, kwantyfikatory, wielokropki): odstępy
     zerowe. Powód: znak, którego słownik nie zna w danej postaci, dostaje domyślnie 5/18 em z obu stron;
     `|` w postaci infix słownik wprost kieruje do wartości domyślnych;
   - działanie dwuargumentowe bez argumentu (`-x`, `a = -b`, `x^+`): odstępy zerowe, według reguły TeX-a.
     Przeglądarka rozpoznaje tylko minus na początku `<mrow>`, a operator w indeksie uznaje za postfix
     i daje mu odstępy;
   - relacja `:` dostaje 5/18 em (słownik traktuje dwukropek jak znak przestankowy);
   - operator, który jest w grupie albo w argumencie sam (`a{=}b`, `3{,}14`), traci odstępy.
3. **Nazwy funkcji.** `<mi>sin</mi>`, potem `<mo>&#x2061;</mo>` (zastosowanie funkcji, dla czytników ekranu),
   a wąski odstęp TeX-a między nazwą a zwykłym atomem zapisujemy wprost jako `<mspace width="0.1667em"/>`,
   bo `<mi>` nie niesie odstępów. Nazwa z indeksem pod spodem (`\lim`) jest `<mo movablelimits="true">`
   z zerowymi odstępami.
4. **Ograniczniki.** Nawias bez `\left` dostaje `stretchy="false"`: w MathML nawias domyślnie rośnie do
   wysokości wiersza, w TeX-u nie. `\left`/`\right` dają `form="prefix"`/`"postfix"` i resztę zostawiają
   słownikowi; dla znaków, których słownik nie zna jako ograniczników (`/`, `\`, strzałki), oraz dla `\middle`
   i `\big…` podajemy `stretchy`, `symmetric` i odstępy wprost. Wielkości `\big…`: 1,2, 1,8, 2,4 i 3 em
   (`minsize` = `maxsize`).
5. **Kroje znakami Unicode.** `\mathbf`, `\mathbb`, `\mathcal`… zamieniają litery i cyfry na znaki bloku
   Mathematical Alphanumeric Symbols. Tak każe MathML Core; skutek uboczny: wynik wygląda poprawnie także
   tam, gdzie nikt nie interpretuje `mathvariant`.
6. **Atrybut `style` ze stałej listy wartości.** Trzech rzeczy nie da się w MathML Core wyrazić atrybutami:
   wyrównania kolumn, ramki i odstępu ujemnego. Zapisujemy je atrybutem `style` o wartościach stałych
   (lista w `requirements/mathml.md`, MML-009, i w `allowedOutput` w testach). Wartość nigdy nie pochodzi
   z wejścia, więc kryterium M2 jest zachowane; `TestSafeOutput` sprawdza pełną wartość, nie tylko nazwę
   atrybutu. Obok `style` komórka niesie `columnalign` dla silników MathML 3.
   Sprawdzone 2026-11-29 w Chrome na macOS (pomiar położenia elementów skryptem na stronie z wynikami
   korpusu):
   - `text-align:right` na `<mtd>` **nie** wyrównuje do prawej (komórka wychodzi wyrównana do lewej);
     działa `justify-items:end`. Stąd para `text-align:right;justify-items:end`: druga właściwość dla
     Chrome, pierwsza dla silników, które układają komórkę jak tekst;
   - `padding-right:0`/`padding-left:0` znosi odstęp wewnątrz pary kolumn `aligned`; w `alignat` komórka ma
     oba (dopisane 2026-11-30: amsmath nie daje tam odstępu także między parami);
   - `<mspace style="margin-left:-0.1667em"/>` przesuwa następny element w lewo (specyfikacja nie mówi, co
     znaczy ujemny `width`);
   - ramka `<mrow style="border:0.06em solid;padding:0.2em">` jest rysowana.
   Firefox i WebKit nie były sprawdzane (pytanie otwarte 9).
7. **Błąd zamiast przybliżenia.** Poza zakresem pierwszej wersji, z błędem `unknown-command`,
   `unknown-environment` albo `invalid-argument`: `\not`, `\substack`, `\hline` i `|` w specyfikacji kolumn,
   `\\[…]`, `\hspace`, `\kern`, `\smash`, `\xrightarrow`, `\cfrac`, `\tag`, `\label`, `\color`, środowiska
   `align`, `equation`, `gather`, `smallmatrix`, `alignedat`. O rozszerzeniu zakresu decyduje pomiar M6
   (pytanie otwarte 10), nie przeczucie.
8. **Komentarze.** `%` do końca wiersza jest komentarzem, jak w LaTeX-u. To jedyne miejsce, w którym część
   wejścia nie trafia do wyniku, i jest to znaczenie zapisu, nie pominięcie.
9. **Limity.** 65 536 bajtów wejścia i 100 poziomów zagnieżdżenia, stałe (`MaxInputLength`,
   `MaxNestingDepth`). Parser jest rekurencyjny, więc limit głębokości chroni też stos. Do opcji przeniesiemy
   je, gdy pojawi się odbiorca, któremu stałe nie wystarczą.
10. **Błędy przez `panic` wewnątrz parsera.** Parser zgłasza błąd wartością własnego typu, którą łapie
    wyłącznie funkcja `parse`; inna panika przechodzi dalej (fuzzer ją zobaczy). Na zewnątrz wychodzi tylko
    `*Error`.

## Skutki

- Wynik jest dłuższy niż minimalny MathML (atrybuty odstępów), ale skład nie zależy od tego, jak przeglądarka
  odgadnie postać operatora.
- Odbiorca, który filtruje HTML i usuwa `style`, straci wyrównanie w `aligned`, `cases` i `array`, ramkę
  `\boxed` i odstępy ujemne; treść wzoru zostaje.
- Odstęp TeX-a wokół `\left…\right` (atom Inner) pomijamy, poza sąsiedztwem nazwy funkcji.
