# ADR 0011: obcy MathML w składzie SVG

Stan: roboczy (2026-11-30); do potwierdzenia przez właściciela. Dotyczy `mathsvg.FromMathML` i trybu
`-from mathml` polecenia.

## Kontekst

Publiczna funkcja MathML → SVG ma służyć także wzorom, których nie pisał `gomathgo` (ADR 0010, „Zmiana po
rozmowie”): HTML z innych źródeł trafia do `gopdfgo` z MathML zapisanym przez KaTeX, pandoc, Temml albo
treeblood. Pierwszy pomiar (`tools/compare -foreign`, 2026-11-30, commit `996971c`) pokazał, że skład
przyjmował 0% wyniku KaTeX, pandoc i treeblood (każdy wzór jest tam w `<semantics>`) i 67% wyniku Temml
(atrybut `class`).

## Decyzje robocze

1. **Miarą jest przyjęcie cudzego MathML**, mierzone `tools/compare -foreign` na różnych wzorach korpusu
   matematyki (do niego dopasowujemy) i korpusu poziomu 5 (kontrolny: niczego nie dopisujemy z jego powodu).
   Wynik: `docs/results/foreign-mathml.txt` i `.tsv` (klasy błędów bez treści wzorów).
2. **`<semantics>`** składamy jak wiersz z pierwszym dzieckiem; adnotacji nie rysujemy. Tak każe MathML Core
   (3.6 i arkusz z dodatku A).
3. **Atrybuty bez wpływu na skład** (`class`, `id`, `nonce`, `tabindex`, `data-*`) pomijamy. Nie jest to
   przybliżenie: składamy wzór tak, jak przeglądarka bez arkusza stylów autora. Skutek: wynik Temml, który
   liczy na własny arkusz (klasy `tml-…`), wygląda jak w przeglądarce bez tego arkusza.
4. **`mathvariant` według MathML 3**, choć MathML Core zna tylko `normal` na `mi`, a przeglądarki zgodne
   z Core pozostałe wartości pomijają. Pominięcie zmienia znaczenie wzoru (`<mi mathvariant="double-struck">R</mi>`
   z KaTeX staje się kursywnym R zamiast ℝ), a błąd odrzucał kilkanaście procent wzorów KaTeX i pandoc.
   Zamiana na znak Unicode jest jednoznaczna i nie wymaga drugiej czcionki. Ograniczenie: znak, który nie ma
   takiej postaci w Unicode (np. pogrubiony operator `+`), zostaje bez zmiany; `mathvariant` na `mstyle`
   i wartości arabskie (`initial`, `tailed`, `looped`, `stretched`) pozostają błędem.
5. **Akcent według operatora** (MathML 3): `mover` bez `accent` bierze wartość z `accent` operatora
   w dopisku. Tak zapisuje akcenty pandoc; bez tego akcent byłby składany jak zwykły dopisek.
6. **Wartości MathML Core, których sami nie piszemy**: kolory nazwane CSS i `#rgb`, `scriptlevel` ze znakiem,
   `lspace` i `voffset` na `mpadded`, długości w `ex`, zero w dowolnej jednostce.
7. **Zostaje błędem** (zasada „błąd zamiast przybliżenia”): `menclose`, `merror`, `none`, atrybuty tabel
   MathML 3 (`rowspacing`, `columnspacing`, `columnalign` na `mtable`: tak pisze tabele KaTeX), dowolne
   deklaracje `style`, niezerowe długości bezwzględne (`px`, `pt`: rysunek w em nie zna rozmiaru pisma),
   `mathsize`, `mathbackground`, elementy wewnątrz tokenów, zapis niebędący poprawnym XML (treeblood pisze
   w adnotacji znak `&` bez odwołania).

## Wynik (2026-11-30, różne wzory, które dany program zamienił na MathML)

| Źródło MathML | Matematyka (dopasowany) | Poziom 5 (kontrolny) | Przed zmianą (poziom 5) |
|---|---|---|---|
| gomathgo | 18 130 z 18 130 (100%) | 66 510 z 66 510 (100%) | 100% |
| pandoc 3.14 | 17 579 z 17 588 (99,95%) | 64 320 z 64 360 (99,94%) | 0% |
| KaTeX 0.19.1 | 16 845 z 17 925 (93,97%) | 61 684 z 65 719 (93,86%) | 0% |
| Temml 0.14.0 | 15 947 z 17 952 (88,83%) | 57 993 z 65 833 (88,09%) | 66,59% |
| treeblood 0.1.16 | 13 203 z 18 120 (72,86%) | 48 633 z 66 504 (73,13%) | 0% |

To pomiar przyjęcia, nie wyglądu: cudzego MathML nie porównano jeszcze wymiarami z przeglądarką; obejrzano
kilka wzorów KaTeX i pandoc obok Chrome (kroje, akcenty, kolor, suma z ułamkiem).

## Pytania do właściciela

- Czy `mathvariant` według MathML 3 (punkt 4) zostaje, mimo że odbiega od tego, co pokazuje przeglądarka
  zgodna z MathML Core? Rekomendacja: tak.
- Czy dopisać atrybuty tabel MathML 3 (główny brak dla KaTeX, ok. 5% jego wzorów) i `menclose`
  (Temml: `\overline`, `\cancel`, `\boxed`)? Rekomendacja: tabele tak, `menclose` po pomiarze u odbiorcy.
- Niezerowe długości bezwzględne wymagałyby opcji z rozmiarem pisma. Rekomendacja: dopiero gdy poprosi o to
  `gopdfgo`.
