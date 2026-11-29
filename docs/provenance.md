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
