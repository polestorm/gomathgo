# Rodowód kodu

`gomathgo` powstaje od zera.

## Źródła, z których piszemy

- MathML Core (W3C): lista elementów i atrybutów, słownik operatorów, odwzorowanie krojów;
- specyfikacja OpenType, tabela MATH i tabele metryk (etap B);
- Donald E. Knuth, The TeXbook, zwłaszcza rozdziały 16–18 i dodatek G (reguły składu wzorów);
- dokumentacja użytkowa LaTeX i pakietu amsmath: nazwy poleceń i ich znaczenie;
- Unicode: bloki symboli matematycznych i raport UTR #25;
- ECMA-376 (Office Math) tylko po to, by wiedzieć, jakie konstrukcje przyjdą z `godocxgo`.

Tabelę „polecenie → znak Unicode” układamy sami z dokumentacji LaTeX i tablic Unicode, nie przepisujemy jej
z cudzego kodu.

## Czego nie robimy

Nie czytamy, nie kopiujemy i nie przenosimy kodu, tabel symboli ani tabel metryk z innych silników wzorów:
KaTeX, MathJax, Temml, texmath i pandoc, go-latex, matplotlib mathtext, Typst, latex2mathml, źródła TeX-a
i LuaTeX-a. Dotyczy to także ich plików testowych, jeśli licencja nie pozwala na włączenie do repozytorium
na Apache 2.0.

## Co wolno

- uruchamiać cudze narzędzie jako czarną skrzynkę i porównywać jego wynik, czas i rozmiar z naszym;
- czytać publiczną dokumentację użytkową cudzych narzędzi (lista obsługiwanych poleceń, opis opcji);
- używać czcionek na licencji OFL po decyzji właściciela, z wpisem w `NOTICE`.

## Odnotowane zetknięcia

Brak. W sesji `gomdgo` z 2026-11-29, w której powstał ten szkielet, nie otwierano kodu żadnego silnika wzorów;
lista konkurentów pochodzi z wiedzy ogólnej i wymaga sprawdzenia w etapie 5.

Etapy 1–3 (sesja z 2026-11-29): czytana była specyfikacja MathML Core (W3C, Candidate Recommendation Snapshot
2025-06-24; rozdziały o elementach, algorytm postaci operatora, słownik operatorów, arkusz stylów przeglądarki).
Tabele symboli, krojów i poleceń ułożono z pamięci dokumentacji LaTeX i amsmath oraz z układu bloków Unicode.
Wynik biblioteki oglądano w Chrome. Nie otwierano kodu, tabel ani testów żadnego silnika wzorów i nie
uruchamiano żadnego z nich.

Etapy 4–5 (ta sama sesja, 2026-11-29): jako czarne skrzynki uruchamiano pandoc 3.14 (zamiana DOCX na LaTeX
i LaTeX na MathML), KaTeX 0.19.1 i Temml 0.14.0 (pakiety npm w `tools/compare/node_modules`, poza
repozytorium) oraz bibliotekę Go `github.com/wyatt915/treeblood` 0.1.16 (zależność modułu `tools/compare`,
nie modułu głównego). Czytano: plik `README.md` pakietu Temml, wypis `go doc` pakietu treeblood (sygnatury
funkcji publicznych), komunikaty błędów tych narzędzi i wyniki wyszukiwania o bibliotekach Go. Kodu, tabel
ani testów żadnego z nich nie otwierano; wyniku MathML odniesień nie oglądano poza jednym wzorem `x^2`
z KaTeX i Temml przy uruchamianiu narzędzia pomiaru (liczymy tylko bajty). Sześć relacji dodanych po pomiarze
(`\lnsim` … `\succneqq`) wpisano z dokumentacji `amssymb` i tabel Unicode.

Rozszerzenie zakresu (ADR 0004, ta sama sesja): wzory z Wikipedii czytano jako wsad pomiaru (lista błędów
i krótkie przykłady wzorów, które je dały). Nowe konstrukcje opisano według The TeXbook (`\over`, `\atop`,
`\choose`, `\not`, klasy atomów, przełączniki kroju) i dokumentacji amsmath (`align`, `alignat`,
`smallmatrix`, `\cfrac`, `\xrightarrow`, `\mod`, `\varGamma`); tabelę znaków zaprzeczonych ułożono z tabel
Unicode. Z komunikatów błędów KaTeX i Temml w wyniku porównania widać, których poleceń te narzędzia nie
przyjmują; ich kodu i tabel nadal nie otwierano.

Skróty Wikipedii (ADR 0005) wpisano z pamięci strony pomocy Wikipedii „Displaying a formula” i z listy błędów
pomiaru. Nazwy i wartości kolorów (ADR 0006) pochodzą z dokumentacji pakietu xcolor: zestaw podstawowy jako
rgb, siedem nazw dvipsnames z pamięci definicji cmyk (do sprawdzenia: pytanie otwarte 17).

Porównanie składu (ADR 0007, ta sama sesja): wynik MathML z Temml i KaTeX składano w Chrome obok naszego
i oglądano zrzuty; dla dwóch wzorów wypisano wynik Temml na ekran (widać w nim m.in. `stretchy="false"` na
strzałce w `\stackrel`). Znaki i atrybuty akcentów wybrano z własnej macierzy prób w Chrome i WebKit, nie
z wyniku odniesień; ich kodu i tabel nadal nie otwierano.

Etap B, czytnik czcionki i wejście MathML (2026-11-30): czcionka STIX Two Math 2.13 b171 (OFL 1.1) skopiowana
bez zmian z wydania wydawcy (`stipub/stixfonts`, tag `v2.13b171`; zgodność sprawdzona skrótem obiektu git).
Czytnik OpenType pisany ze specyfikacji OpenType (tabele `cmap`, `head`, `hhea`, `hmtx`, `maxp`, `MATH`, `GSUB`)
oraz z not technicznych Adobe 5176 (CFF) i 5177 (programy Type 2). Słownik operatorów przepisany z dodatku
B.1 specyfikacji MathML Core (Editor's Draft 2026-10-01). Sprawdzono (dokumentacja i opisy projektów, bez
kodu), co wydają inne narzędzia: MathJax, KaTeX, Temml, pandoc, treeblood, `d2lang/mathjax-go`,
`go-tex/math`, `go-latex/latex`. W `gopdfgo` (nasz moduł) obejrzano listę elementów SVG, które rysuje,
i interfejs jego zależności do czcionek (`go-text/typesetting`: czy czyta tabelę MATH; nie czyta).

Próba w `gopdfgo` (2026-11-30): uruchomiono jego polecenie na stronie HTML z naszym SVG; kodu nie zmieniano.

Podstawy akcentów (ADR 0007, 2026-11-30): czytano MathML Core (Editor's Draft 2026-10-01), MathML 3 (rozdziały
3 i 7, dodatek C), MathML 4 (Working Draft 2026-11-29), Unicode UTR #25, specyfikację tabeli OpenType MATH,
strony MDN `<mover>` i `<mo>`, zgłoszenia W3C `mathml` 247 oraz `mathml-core` 52, 137, 254, 301, 309, 311,
tytuły kilku zgłoszeń WebKit i Mozilli oraz nagłówki testów web-platform-tests dla `mover`. Tabelę MATH
czcionki STIX Two Math (plik systemowy macOS) odczytano własnym narzędziem `tools/mathtable`, napisanym ze
specyfikacji OpenType. Kodu ani tabel żadnego silnika wzorów nie otwierano.

Kolory (2026-11-30): definicje cmyk nazw dvipsnames porównano z plikiem `drivers.dtx` pakietu LaTeX graphics
(CTAN i repozytorium `latex3/latex2e`), a wzór przeliczenia cmyk na rgb z plikiem `xcolor.dtx` 3.02 (CTAN).
To źródła pakietów LaTeX, nie silników wzorów.

Obcy MathML (2026-11-30, ADR 0011): KaTeX, Temml, treeblood i pandoc uruchomiono jako czarne skrzynki
i przeczytano ich wynik (zapis MathML kilku wzorów oraz klasy błędów naszego czytnika), nie kod. Tabelę
`mathvariant` napisano z układu bloku Mathematical Alphanumeric Symbols standardu Unicode i z opisu atrybutu
w MathML 3 (3.2.2); nazwy kolorów z CSS Color Module Level 4 (6.1); domyślny akcent `mover` z MathML 3 (3.4.4).

MathJax (2026-11-30): pakiet `mathjax` 4.1.3 uruchomiono pod Node.js jako czarną skrzynkę (wejście TeX, wyjście
SVG) i odczytano wymiary z atrybutu `viewBox`; kodu nie czytano. Tolerancję ogranicznika napisano z The TeXbook
(dodatek G, reguła 19; `\delimiterfactor`, `\delimitershortfall`).
