# ADR 0007: akcenty i dopiski dobrane doświadczalnie w dwóch silnikach

Data: 2026-11-29. Stan: **przyjęte** (właściciel, 2026-11-30), z uzasadnieniem w dokumentach dopisanym tego
dnia (sekcja „Podstawy w dokumentach”). Zmienia punkty ADR 0002 o akcentach.

## Kontekst

Porównanie składu (`tools/compare -layout`, `docs/comparison.md`) wskazało wzory, w których rozmiar naszego
wyniku odbiega od Temml i KaTeX. Obejrzenie ich obok siebie w Chrome i w WebKit pokazało dwa błędy, których
wcześniejsze sprawdzenia nie wychwyciły (oglądałem wtedy stronę w małej skali):

- akcenty (`\hat`, `\tilde`, `\bar`) w Chrome nachodziły na literę, a w WebKit odpływały w górę;
- dopisek `\overset` i `\stackrel` stał daleko nad strzałką.

Silniki kładą akcent różnie. Chrome zakłada, że znak akcentu jest narysowany wysoko w swoim polu (jak ˆ, ˜,
ˉ) i przysuwa pole do litery; znak ASCII (`^`, `~`) nachodzi wtedy na literę. WebKit kładzie całe pole znaku
nad literą, więc znak narysowany wysoko odpływa, chyba że operator jest rozciągany: wtedy silnik dopasowuje
go do podstawy.

## Decyzje

Zestaw wybrany z macierzy prób (każdy kandydat złożony w obu silnikach czcionką STIX Two Math):

| Polecenie | Znak | Zapis |
|---|---|---|
| `\hat`, `\tilde`, `\bar`, `\check`, `\breve` | ˆ ˜ ˉ ˇ ˘ (U+02C6, 02DC, 02C9, 02C7, 02D8) | `accent="true"`, `stretchy="true"` |
| `\widehat` | U+0302 | jw.; jedyny znak, który rozciąga się w obu silnikach |
| `\widetilde` | `~` | jw.; w Chrome nie rozciąga się nad kilkoma literami (znane ograniczenie) |
| `\dot`, `\ddot`, `\dddot` | jedna, dwie, trzy kropki `.` | `accent="true"`, `stretchy="false"` |
| `\vec` | → | zwykły dopisek (bez `accent`): mniejsza strzałka z odstępem |
| `\mathring` | ∘ | zwykły dopisek |
| `\acute`, `\grave` | ´ ` | bez zmian; w WebKit stoją nieco za wysoko |
| `\overline` | — | `<mrow style="border-top:0.05em solid;padding-top:0.1em">`: żaden znak nie rozciągał się poprawnie w obu silnikach |
| `\underline`, strzałki i klamry nad i pod | bez zmian | |

Uwaga (2026-11-30): `\overrightarrow` zmienia ADR 0008, punkt 6 (znak U+20D7).

Podstawa `\overset`, `\underset` i `\stackrel`, która jest operatorem, dostaje `stretchy="false"`: strzałka
jest w słowniku operatorów rozciągana i przeglądarka odsuwała od niej dopisek.

## Podstawy w dokumentach (2026-11-30)

Właściciel poprosił o dowód trwalszy niż próby. Przeczytane: MathML Core (Editor's Draft z 2026-10-01
i Candidate Recommendation Snapshot z 2025-06-24), MathML 3 (wyd. 2, rozdziały 3 i 7, dodatek C), MathML 4
(Working Draft z 2026-11-29), Unicode UTR #25 (wersja 15), specyfikacja tabeli OpenType MATH, strony MDN
`<mover>` i `<mo>` oraz zgłoszenia w repozytoriach W3C `mathml` i `mathml-core`. Do tego odczyt tabeli MATH
czcionki STIX Two Math narzędziem `tools/mathtable`.

**Czego dokumenty nie rozstrzygają.** Żadna specyfikacja nie wskazuje normatywnie, którym znakiem zapisać
akcent. MathML 4 mówił to wprost w zgłoszeniu 247 („The spec does not say what character to use for those
accents”); zamknął je rozdział 8.4.4, który odsyła do dodatku B.3 MathML Core, a ten jest nienormatywny
i podaje tylko pary znak odstępowy ↔ znak łączący. Wybór znaku pozostaje więc decyzją generatora; dokumenty
i dane czcionki tłumaczą natomiast, dlaczego próby wyszły tak, a nie inaczej.

| Nasz wybór | Co go uzasadnia |
|---|---|
| znaki odstępowe (ˆ ˜ ˉ ˇ ˘), nie łączące, dla `\hat` i pokrewnych | MathML 3 §7.7.3 o znakach łączących: „They should not be used in mathematical markup”; UTR #25 §3.2.7: zamiast znaku łączącego użyć odpowiednika odstępowego (przykład: U+02DC zamiast U+0303); grupa robocza W3C w zgłoszeniu `mathml` 247 (2024-08-22): zalecany znak niełączący, np. U+02C6. Pary w MathML Core B.3; U+02C9 w B.3 nie ma, jest w słowniku operatorów jako rozciągany przyrostek |
| znak ASCII (`^`, `~`) nachodzi na literę | MathML Core §3.4.2.4: przy `accent="true"` odstęp jest zerowy, a akcent staje na wysokości `AccentBaseHeight` albo wysokości podstawy; uwaga w tym punkcie zakłada, że dolna krawędź rysunku akcentu leży mniej więcej `AccentBaseHeight` nad jego linią bazową. Znak narysowany niżej wchodzi w literę. W STIX Two Math `accentBaseHeight` = 480 jednostek na 1000 |
| `\widehat` znakiem U+0302 | dane czcionki: z trzech daszków tylko U+0302 ma warianty poziome (6); `^` i U+02C6 nie mają żadnej konstrukcji, a MathML Core §5.3.2 kończy wtedy rozciąganie niepowodzeniem. Zgodnie z tym zgłoszenie 247 odnotowuje, że Chrome rozciąga tylko U+0302 |
| `\widetilde` znakiem `~`; w Chrome się nie rozciąga | dane czcionki: `~` i U+02DC nie mają konstrukcji poziomej, ma ją tylko U+0303 (6 wariantów). Chrome nie rozciąga jednak U+0303 mimo `stretchy="true"` i kładzie go obok środka (próba z 2026-11-30; ten sam objaw opisuje otwarte zgłoszenie `mathml-core` 311). WebKit i Firefox rozciągają `~` własnymi środkami. Do powtórzenia, gdy zgłoszenie 311 zostanie zamknięte: U+0303 jest wtedy właściwym znakiem |
| `stretchy="true"` przy akcentach nad jedną literą | otwarte zgłoszenie `mathml-core` 301 („Accent gap”) wymienia ten atrybut jako obejście błędu położenia akcentu w Safari; tylda, daszek, kreska i haczek są w słowniku operatorów rozciągane domyślnie |
| `accent="true"` zawsze jawnie na `<mover>` | MathML Core nie ma atrybutu `accent` na `<mo>` ani własności `accent` w słowniku operatorów (zgłoszenie `mathml-core` 52); MathML 4 §3.4.5.2 zaleca ustawiać go na `mover` |
| kropki `\dot`, `\ddot` znakiem `.` | MathML Core B.3 podaje U+002E i U+02D9 jako odpowiedniki U+0307; brak odstępu między podstawą a akcentem (zgłoszenie 301) tłumaczy, czemu U+02D9 i U+00A8 stały za nisko albo za wysoko. Sam wybór `.` jest doświadczalny |
| `\vec` strzałką → bez `accent` | B.3 zrównuje U+2192 z U+20D7; bez `accent` dopisek dostaje odstęp `OverbarVerticalGap` i mniejszy stopień pisma (MathML Core §3.4.2.4 i §3.4.4). Wygląd jest wyborem doświadczalnym |
| `\overrightarrow` znakiem U+20D7 (ADR 0008) | dane czcionki: U+20D7 ma 6 wariantów i złożenie z 2 części. U+2192 też ma złożenie z 2 części, tak jak U+2190, więc według §5.3.2 powinna się rozciągać; Chrome 158 rozciąga ←, a → nie. To usterka przeglądarki, której nie opisuje żaden znaleziony dokument ani zgłoszenie |
| `stretchy="false"` na operatorze będącym podstawą `\overset` | MathML Core §3.4.2.4: podstawa będąca operatorem rozciąganym w poziomie dostaje inną regułę odstępu (stałe `StretchStack…` zamiast `OverbarVerticalGap`); strzałki są w słowniku operatorów rozciągane |
| `\overline` obramowaniem | czcionka ma złożenia dla U+203E i U+0305, więc znak jest możliwy; obramowanie wybrano doświadczalnie, bo nie zależy od czcionki ani od silnika |

Odczyt czcionki (macOS 27.0.1, `/System/Library/Fonts/Supplemental/STIXTwoMath.otf`, wersja 2.13 b171,
SHA-256 `3a5f3f26…518e8c`), do powtórzenia poleceniem
`go run ./tools/mathtable /System/Library/Fonts/Supplemental/STIXTwoMath.otf`:

| Znak | Konstrukcja pozioma | Punkt zaczepienia akcentu |
|---|---|---|
| U+005E `^`, U+02C6, U+007E `~`, U+02DC, U+00AF, U+02C9, U+02C7, U+02D8, U+00B4, U+0060, U+02D9, U+00A8 | brak | brak |
| U+0302, U+0303, U+030C | 6 wariantów, bez złożenia | −230 |
| U+0304, U+0306 | brak | −230 |
| U+0305 | 6 wariantów, złożenie z 2 części | −200 |
| U+203E, U+005F | 1 wariant, złożenie z 2 części | brak |
| U+2190, U+2192 | 1 wariant, złożenie z 2 części | brak |
| U+2194 | 1 wariant, złożenie z 3 części | brak |
| U+20D6, U+20D7 | 6 wariantów, złożenie z 2 części | −230 |
| U+20E1 | 1 wariant, złożenie z 3 części | −230 |
| U+23DE, U+23DF | 6 wariantów, złożenie z 5 części | brak |
| U+27F6 | brak | brak |

**Poprawka z 2026-11-30 (etap B, ADR 0010).** Własny skład pokazał, dlaczego Chrome nie rozciąga strzałki
w prawo: w czcionce grot strzałki → ma w złożeniu łącznik początkowy długości 0 (końcowy 200), odwrotnie
niż grot ←, a specyfikacja MathML Core (5.3.1) każe takie złożenie odrzucić. Chrome stosuje specyfikację,
Firefox składa mimo to. Przyczyną jest więc wada danych czcionki STIX Two Math 2.13, nie przeglądarki;
wiersz tabeli o `\overrightarrow` należy czytać z tą poprawką.

**Co zostaje doświadczalne:** który z równoważnych znaków wygląda najlepiej (kropki, `\bar`, `\vec`,
`\mathring`, `\acute`, `\grave`), odstępstwa silników od specyfikacji (Chrome: → i U+0303; WebKit: położenie
akcentu bez `stretchy`) oraz zachowanie z inną czcionką. Testy web-platform-tests dla `mover` używają czcionek
testowych, nie sprawdzają żadnej czcionki rzeczywistej.

Adresy: <https://w3c.github.io/mathml-core/>, <https://www.w3.org/TR/MathML3/chapter7.html>,
<https://www.w3.org/TR/mathml4/>, <https://www.unicode.org/reports/tr25/>,
<https://learn.microsoft.com/en-us/typography/opentype/spec/math>,
<https://github.com/w3c/mathml/issues/247>, <https://github.com/w3c/mathml-core/issues/301>,
<https://github.com/w3c/mathml-core/issues/311>, <https://github.com/w3c/mathml-core/issues/52>.

## Skutki

- Nowa stała wartość `style` (kreska nad wzorem) w MML-009 i w `allowedOutput`.
- `\hat` i `\widehat` różnią się już tylko znakiem; nad jedną literą wyglądają podobnie.
- Wybór znaku spośród równoważnych jest doświadczalny i zależy od czcionki oraz wersji silników (Chrome 158,
  WebKit 22625; Firefox 161 sprawdzony w ADR 0008); przy zmianie silnika albo czcionki macierz prób trzeba
  powtórzyć, a dane czcionki odczytać `tools/mathtable`.
- Wniosek o metodzie: sprawdzenie „wygląda dobrze” na zrzucie w małej skali nie wystarcza; porównanie
  rozmiarów z odniesieniami znalazło to, czego oko nie znalazło.
