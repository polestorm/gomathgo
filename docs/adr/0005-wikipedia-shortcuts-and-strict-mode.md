# ADR 0005: skróty Wikipedii domyślnie, tryb ścisły na życzenie

Data: 2026-11-29. Stan: **przyjęte** (decyzja właściciela z 2026-11-29: skróty jako zachowanie domyślne
z możliwością wyłączenia). Zamyka pytanie otwarte 15 i zmienia punkt 2 ADR 0004.

## Kontekst

Po rozszerzeniu zakresu (ADR 0004) około 600 z 711 wzorów Wikipedii, które dawały błąd, używało poleceń
jej programu do wzorów: `\R`, `\N`, `\Z`, `\C`, `\Q`, `\bold`, `\sgn`, `\and`, `\isin` i podobnych. To nie
LaTeX, ale tak pisze wielu autorów, a KaTeX i Temml część z nich przyjmują. Odrzucanie ich dawało 97,5%
pokrycia tego korpusu.

## Decyzje

1. **Skróty Wikipedii są przyjmowane domyślnie.** Lista (wymaganie CMD-042): zbiory liczbowe, kilkanaście
   symboli, wielkie litery greckie o kształcie łacińskich, `\and`, `\or`, `\sdot`, `\bull`, `\plusmn`, relacje
   i strzałki (`\isin`, `\sub`, `\sube`, `\supe`, `\rarr`, `\hArr`…), ograniczniki `\lang` i `\rang`, funkcje
   `\sgn`, `\arccot`, `\arcsec`, `\arccsc`, kroje `\bold` i `\Bbb`. Razem 71 poleceń.
2. **`Options.Strict` je wyłącza.** W trybie ścisłym biblioteka zna dokładnie LaTeX i amsmath; skrót daje
   `unknown-command` z wyjaśnieniem, że to skrót Wikipedii. Polecenie `cmd/gomathgo` ma flagę `-strict`.
   Opcja jest zaprzeczeniem („wyłącz”), bo wartość zerowa `Options{}` ma dawać zachowanie domyślne.
3. **Skrót nigdy nie zasłania polecenia LaTeX-a.** Tabele są osobne, a rejestracja skrótu o nazwie zajętej
   przez LaTeX kończy się paniką przy starcie testów. Dlatego wzór bez skrótów daje w obu trybach ten sam
   wynik (pilnuje tego `TestStrict` na całym korpusie).
4. **Nie bierzemy skrótów, których znaczenia nie jesteśmy pewni albo które w LaTeX-u znaczą coś innego:**
   `\O` (w LaTeX-u litera Ø), `\H`, `\real`, `\image`, `\ang`, `\AA`. Lista powstała z pamięci strony pomocy
   Wikipedii „Displaying a formula” i z tego, co wystąpiło w korpusie; nie jest pełna.
5. **`godocxgo` wydaje tylko LaTeX.** Lista w `requirements/commands.md` oznacza grupy skrótów osobno;
   pisarz Markdown ich nie używa, więc jego wynik przechodzi także w trybie ścisłym.

## Skutki

- Korpus Wikipedii: 28 651 z 28 736 (99,7%) domyślnie, 28 025 (97,5%) w trybie ścisłym. Korpus z Worda bez
  zmian (99,0% w obu trybach).
- W porównaniu (`docs/comparison.md`) gomathgo biegnie z ustawieniami domyślnymi, tak jak pozostali
  kandydaci; wynik trybu ścisłego jest podany obok.
- Nazwa „podzbiór LaTeX” przestaje być ścisła dla ustawień domyślnych; README mówi o tym wprost.
- Kilka skrótów ma w TeX-u inne znaczenie poza trybem matematycznym (`\and`, `\or`, `\empty`, `\part`);
  we wzorze nie miały dotąd żadnego, więc nic nie tracimy.
