# ADR 0011: obcy MathML w składzie SVG

Stan: przyjęty (właściciel, 2026-11-30). Dotyczy `mathsvg.FromMathML` i trybu
`-from mathml` polecenia.

## Kontekst

Publiczna funkcja MathML → SVG ma służyć także wzorom, których nie pisał `gomathgo` (ADR 0010, „Zmiana po
rozmowie”): HTML z innych źródeł trafia do `gopdfgo` z MathML zapisanym przez KaTeX, pandoc, Temml albo
treeblood. Pierwszy pomiar (`tools/compare -foreign`, 2026-11-30, commit `996971c`) pokazał, że skład
przyjmował 0% wyniku KaTeX, pandoc i treeblood (każdy wzór jest tam w `<semantics>`) i 67% wyniku Temml
(atrybut `class`).

## Decyzje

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
7. **Atrybuty tabel MathML 3** (3.5.1; tak pisze tabele KaTeX): `rowspacing`, `columnspacing`, `columnalign`
   (tabela, wiersz, komórka), `rowlines`, `columnlines`, `frame`. Odstęp z atrybutu dzielimy po połowie między
   sąsiednie komórki, kreska stoi w jego środku; odstęp na brzegach tabeli zostaje taki jak w arkuszu MathML
   Core (tak widzi tabelę przeglądarka, która atrybutów nie zna). Grubość kresek (specyfikacja jej nie podaje)
   to 0,04 em, jak w naszych kreskach `array`. `rowalign` inne niż `baseline`, kreski `dashed`, `width`,
   `equalrows` i reszta pozostają błędem.
8. **Zostaje błędem** (zasada „błąd zamiast przybliżenia”): `menclose`, `merror`, `none`, dowolne
   deklaracje `style`, niezerowe długości bezwzględne (`px`, `pt`: rysunek w em nie zna rozmiaru pisma),
   `mathsize`, `mathbackground`, elementy wewnątrz tokenów, zapis niebędący poprawnym XML (treeblood pisze
   w adnotacji znak `&` bez odwołania).

## Wynik (2026-11-30, różne wzory, które dany program zamienił na MathML)

| Źródło MathML | Matematyka (dopasowany) | Poziom 5 (kontrolny) | Przed zmianą (poziom 5) |
|---|---|---|---|
| gomathgo | 18 130 z 18 130 (100%) | 66 510 z 66 510 (100%) | 100% |
| pandoc 3.14 | 17 579 z 17 588 (99,95%) | 64 320 z 64 360 (99,94%) | 0% |
| KaTeX 0.19.1 | 17 716 z 17 925 (98,83%) | 65 048 z 65 719 (98,98%) | 0% |
| Temml 0.14.0 | 15 947 z 17 952 (88,83%) | 57 993 z 65 833 (88,09%) | 66,59% |
| treeblood 0.1.16 | 13 203 z 18 120 (72,86%) | 48 633 z 66 504 (73,13%) | 0% |

To pomiar przyjęcia, nie wyglądu: cudzego MathML nie porównano jeszcze wymiarami z przeglądarką; obejrzano
kilka wzorów KaTeX i pandoc obok Chrome (kroje, akcenty, kolor, suma z ułamkiem) oraz tabele KaTeX obok
naszego składu tych samych wzorów z LaTeX-u.

## Rozstrzygnięcia właściciela (2026-11-30)

- `mathvariant` według MathML 3 zostaje (punkt 4).
- Atrybuty tabel MathML 3 dopisane (punkt 7); przyjęcie wyniku KaTeX na korpusie kontrolnym wzrosło z 93,86%
  do 98,98%.
- `menclose` czeka na pomiar u odbiorcy.
- Niezerowe długości bezwzględne (`px`, `pt`) dopiero, gdy poprosi o to `gopdfgo` (wymagają opcji z rozmiarem
  pisma).

## Zgłoszenia pierwszego odbiorcy (`gopdfgo`, jego ADR 0057, 2026-12-01)

`gopdfgo` zamienia `<math>` z HTML przez `mathsvg.FromMathML` (funkcja w `htmlpdf.Options.Math`, adapter
w poleceniu). Zgłosił cztery rzeczy:

1. **`annotation-xml` z treścią HTML dawał `misplaced-text`.** Poprawione: zawartość adnotacji nie jest częścią
   wzoru, więc czytnik pomija w niej tekst, obce elementy, element w tokenie i nieznane nazwy znaków;
   sprawdza tylko budowę i domknięcie znaczników (MIN-003, `TestAnnotationContent`). Nie jest to przybliżenie:
   adnotacji nie rysujemy (punkt 2).
2. **Odstęp za `∛x` w Chrome.** Bez zmiany. Pomiar z tą samą czcionką przy 100 px: pudełko `msqrt` z `x` ma
   w Chrome 1,771 em, a znak pierwiastka i podstawa kończą się na 1,353 em, czyli na naszej szerokości; dla
   `mroot` 1,836 em wobec naszych 1,418 em. Chrome dodaje więc za pierwiastkiem 0,418 em, tak samo ze stopniem
   i bez. Specyfikacja (MathML Core 3.3.3) daje szerokość znaku i podstawy. To znane odstępstwo Chrome
   („pudełko szersze niż rysowany glif”, `docs/methodology.md`), odtwarzane tylko w trybie porównawczym.
3. **`xlink:href` na tokenie** zostaje błędem `unsupported-attribute`: wynik nie niesie odsyłaczy (SVG-001),
   a pominięcie odsyłacza po cichu byłoby utratą treści. Do ponownej oceny, gdy pojawi się w dokumentach.
4. **`menclose` i długości w `px`/`pt`:** korpus `gopdfgo` nie ma ani jednego `<math>`, więc pomiaru nie ma;
   obie decyzje czekają na dokumenty odbiorcy (`gopressgo`).

Pola `Image` (`SVG`, `Width`, `Height`, `Depth`, `Display`) odbiorcy wystarczają.
