# ADR 0007: akcenty i dopiski dobrane doświadczalnie w dwóch silnikach

Data: 2026-11-29. Stan: **robocze**, do potwierdzenia. Zmienia punkty ADR 0002 o akcentach.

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

## Skutki

- Nowa stała wartość `style` (kreska nad wzorem) w MML-009 i w `allowedOutput`.
- `\hat` i `\widehat` różnią się już tylko znakiem; nad jedną literą wyglądają podobnie.
- Wybór jest doświadczalny i zależy od czcionki oraz wersji silników (Chrome 158, WebKit 22625). Firefox nie
  był sprawdzany; przy zmianie silnika albo czcionki macierz prób trzeba powtórzyć.
- Wniosek o metodzie: sprawdzenie „wygląda dobrze” na zrzucie w małej skali nie wystarcza; porównanie
  rozmiarów z odniesieniami znalazło to, czego oko nie znalazło.
