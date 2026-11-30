# ADR 0008: braki z korpusu kontrolnego, nowy korpus kontrolny, sprawdzenie w Firefoksie

Data: 2026-11-30. Stan: **przyjęte** w całości (decyzje właściciela z 2026-11-30; punkt 4,
`\definecolor`, potwierdzony tego samego dnia: zostaje błędem, bez opcji włączającej).

## Kontekst

Korpus kontrolny (Wikipedia, nauki fizyczne) dał przy pierwszym pomiarze 12 962 z 12 990 wzorów (99,78%,
commit `0ef86fb`). Z 28 błędów 17 to cztery braki listy poleceń: `\textbf x` i `\textrm x` bez klamer (13),
`\cancel` i `\cancelto` (2), `\lessapprox` (1) oraz `\definecolor` (2). Właściciel zdecydował, że trzy
pierwsze dopisujemy przed wydaniem, próg M6 wynosi 99% na korpusie kontrolnym, pakiet zostaje pod nazwą
`formula`, a Firefox ma być sprawdzony.

## Decyzje

1. **Argument polecenia tekstowego bez klamer** (`\text`, `\textrm`, `\textbf`, `\textit`, `\textsf`,
   `\texttt`, `\mbox`, `\hbox`, `\textnormal`): jedna litera albo cyfra ASCII, jak w TeX-u. Inny znak bez
   klamer nadal daje `missing-argument`; nie zgadujemy, co autor miał na myśli przy `\text +`.
2. **`\lessapprox` (⪅) i `\gtrapprox` (⪆)**: relacje z `amssymb`, dodane parą.
3. **`\cancel{wzór}`**: `<mrow>` ze stałą wartością `style`, która rysuje kreskę po przekątnej tłem
   (`background:linear-gradient(to top left, …)`, kolor `currentColor`, grubość 0,06 em). MathML Core nie ma
   `menclose`, więc innej drogi bez własnego rysunku nie ma. Wartość jest stała (MML-009, `allowedOutput`).
   Sprawdzone w Chrome 158, Firefox 161 i WebKit: kreska jest rysowana we wszystkich trzech.
   **`\cancelto{wartość}{wzór}`**: skreślony wzór z wartością w indeksie górnym. Strzałki pakietu `cancel`
   nie rysujemy; to świadome uproszczenie, zapisane w CMD-044. `\bcancel` i `\xcancel` zostają błędem
   (nie wystąpiły w żadnym korpusie).
4. **`\definecolor` zostaje błędem.** Definiuje nazwę, czyli jest makrem; wartość koloru pochodziłaby
   z wejścia, co łamie zasadę SAFE-004.
5. **Korpus nauk fizycznych przestaje być kontrolny; nowym jest `wikipedia-technology`.** Lista
   „Vital articles, Level 4, Technology”: 726 artykułów, 102 ze wzorami, żaden z dwóch wcześniejszych
   korpusów; 1498 wzorów. Przypięty i zmierzony pierwszy raz 2026-11-30 po dopisaniu poleceń z punktów 1–3;
   pierwszy wynik jest tym, który publikujemy. Wynik z nauk fizycznych z 2026-11-29 (99,78%) zostaje
   w dokumentach jako pomiar kontrolny z tamtego dnia; bieżący wynik tego korpusu (99,91%) jest wynikiem
   na korpusie, do którego dopasowano listę.
   Ograniczenie: korpus jest mały (jeden wzór to 0,07 punktu) i prostszy od poprzednich; wynik 100% mówi,
   że nic często używanego nie brakuje, a nie że błędów nie będzie. Większy korpus kontrolny (np. listy
   poziomu 5) to pytanie otwarte 22.
6. **`\overrightarrow` znakiem U+20D7.** Sprawdzenie w trzech silnikach pokazało, że Chrome 158 z czcionką
   STIX Two Math nie rozciąga strzałki → (U+2192) ani ↔, choć rozciąga ← i znaki łączące. U+20D7 rozciąga
   się w Chrome, Firefoksie i WebKit. `\overleftrightarrow`, `\underrightarrow` i `\xrightarrow` zostają
   przy → i ↔: w Chrome się nie rozciągają (znane ograniczenie; zamienniki łączące stały w WebKit za wysoko
   albo nie nadają się na podstawę z napisami).

## Wynik sprawdzenia w Firefoksie 161 (2026-11-30)

Strona z wynikiem `cmd/gomathgo -display`, czcionka STIX Two Math, zrzuty z Chrome 158, Firefoksa 161
i WebKit obok siebie.

| Co | Firefox |
|---|---|
| akcenty z ADR 0007 | położone poprawnie; `\widehat` i `\widetilde` rozciągają się (w Chrome `\widetilde` nie) |
| `\overline` (obramowanie), `\underline`, klamry nad i pod | poprawne |
| `\overset`, `\stackrel`, `\underset` | dopisek blisko podstawy |
| `\xrightarrow`, `\xleftarrow` | strzałka rozciągnięta, napisy blisko |
| `aligned`, `align`, `cases`, macierze | wyrównanie zgodne z Chrome i WebKit |
| `array` z kreskami | kreski ciągłe; wiersze wyższe niż w Chrome, a treść komórki wyrównanej do prawej dotyka kreski |
| kolor, `\boxed`, `\!`, `\big…`, `\left…\middle…\right`, pierwiastek, granice | poprawne |
| `\cancel` | kreska po przekątnej |

## Skutki

- 78 wymagań (nowe CMD-044), 86 plików korpusu, 658 poleceń.
- Nowa stała wartość `style` w MML-009 i `allowedOutput`.
- Pokrycie po zmianie: matematyka 28 724 z 28 736 (99,96%), nauki fizyczne 12 978 z 12 990 (99,91%),
  technika (kontrolny) 1498 z 1498 (100%; tryb ścisły 1497).
- Do zrobienia przed wydaniem: odstęp treści od kreski w `array` w Firefoksie, strzałki w Chrome
  (pytania otwarte 9 i 20).
