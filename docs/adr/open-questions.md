# Pytania otwarte

Wybory robocze z ADR 0001 czekają na potwierdzenie właściciela.

1. **Nazwa pakietu.** Roboczo `formula` (`github.com/polestorm/gomathgo/formula`). `math` odpada, bo zderza
   się z pakietem biblioteki standardowej u każdego odbiorcy. Inne kandydatury: `latexmath`, `mathtex`.
2. **Kolejność etapów.** Rekomendacja: najpierw MathML (etap A) i cały łańcuch DOCX → Markdown → HTML,
   SVG (etap B) jako osobny etap. Skutek: do czasu etapu B wzory w PDF nie są składane.
3. **Czcionka dla SVG.** Skład wymaga dokładnych metryk i tabeli OpenType MATH. Do rozstrzygnięcia:
   która czcionka na licencji OFL (kandydatki: STIX Two Math, Latin Modern Math, New Computer Modern Math),
   czy jej plik leży w repozytorium (rozmiar binarki u odbiorcy, wpis w `NOTICE`), czy podaje ją wywołujący,
   oraz czy glify idą do SVG jako ścieżki (większy plik, wszędzie ten sam wygląd, wynik samowystarczalny)
   czy jako tekst (mały plik, wygląd zależny od czcionek u czytelnika). Rekomendacja robocza: ścieżki,
   czcionka podawana przez wywołującego z jedną domyślną w osobnym pakiecie, żeby odbiorca MathML za nią
   nie płacił. Czytnik OpenType piszemy sami albo korzystamy z tego, co ma `gopdfgo`, bez importu modułu
   (do sprawdzenia: czy da się to wydzielić).
4. **Kto składa wzór do PDF.** Wariant a: `gomathgo` wydaje SVG, które `gopdfgo` już rysuje (rekomendacja).
   Wariant b: `gopdfgo` uczy się układu MathML. Wariant b to praca w dużym silniku i dwa miejsca z regułami
   składu.
5. **`\tag`, numeracja równań i wyrównanie wielu wierszy.** Office Math ma tablice równań (`m:eqArr`);
   numer równania w dokumentach Worda bywa zwykłym tekstem obok wzoru. Czy pierwszy zakres obejmuje `\tag`?
6. **Próg M6.** Jaki odsetek wzorów korpusu ma przechodzić bez błędu przed pierwszym wydaniem. Ustalimy po
   pierwszym pomiarze, gdy `godocxgo` zacznie wydawać LaTeX.
7. **Zachowanie zastępcze u odbiorcy.** Co adapter pokazuje, gdy wzór daje błąd: źródło w `<code>` z klasą
   (rekomendacja), czy błąd całego dokumentu. To decyzja po stronie odbiorcy, ale przykład w README powinien
   pokazywać jedną drogę.
8. **Dostępność.** Czy SVG niesie źródło LaTeX w `<title>` albo `aria-label`, a MathML element `<annotation>`
   ze źródłem. Rekomendacja: tak, opcjonalnie; ma to znaczenie dla PDF/UA w `gopdfgo`.
9. **Sprawdzenie wyniku w Firefoksie.** Chrome i WebKit sprawdzone (2026-11-29, `docs/testing.md`, „Skład
   w przeglądarce”): w obu wyrównanie, odstęp ujemny, ramka i rozmiary `\big…` działają. Został Firefox. Do sprawdzenia: wyrównanie komórek (`justify-items`, `text-align`,
   `columnalign`), odstęp ujemny przez `margin-left`, ramka `\boxed`, `minsize`/`maxsize` w `\big…`.
   Rekomendacja: zrobić to przed etapem 6 i zapisać wynik w `docs/testing.md`; ewentualne różnice rozstrzygać
   dopisaniem wartości do stałej listy `style`, nie warunkami na przeglądarkę.
10. **Rozszerzenie zakresu.** Rozstrzygnięte roboczo w ADR 0004 (do potwierdzenia): dodane to, co wskazał
    pomiar na Wikipedii i co jest LaTeX-em albo amsmath. Zostają do decyzji: `\color` (56 wzorów na 28 736;
    wymaga stałej listy nazw kolorów w wyniku), `|` i `\hline` w `array` (16; nowe stałe wartości `style`),
    `\substack`, `\varinjlim`, `\varprojlim`, `\cancel`, środowiska `equation`, `gather`, `multline`
    (w Wikipedii nie wystąpiły). Rekomendacja: `|` w `array` dodać (macierze rozszerzone są częste poza
    Wikipedią), resztę zostawić do następnego pomiaru.
11. **Atrybut `style` w wyniku.** ADR 0002 przyjmuje stałą listę wartości `style` (wyrównanie, ramka, odstęp
    ujemny). Jeśli właściciel woli wynik bez `style`, tracimy wyrównanie w Chrome albo trzeba dostarczać
    arkusz CSS obok wyniku. Rekomendacja: zostawić `style`.
12. **Korpus wzorów pisanych ręcznie.** Zrobiony na Wikipedii (ADR 0004, `docs/coverage.md`): 97,5%.
    Otwarte zostaje, czy mierzyć też inne źródło (artykuły fizyczne, notatniki, dokumenty Markdown), bo
    Wikipedia to jedna witryna i jeden styl. Rekomendacja: nie przed pierwszym wydaniem.
13. **Treść wzorów korpusu publicznego w repozytorium.** ADR 0003 trzyma tylko manifest i skróty. Gdyby wzory
    z zestawów na licencjach MIT, Apache 2.0 i z materiałów urzędowych wolno było zapisać (bez normy Ecma),
    pokrycie mogłoby biec w `go test` bez pandoc. Rekomendacja: zostawić, jak jest, do decyzji właściciela.
14. **GitHub Actions nie startuje.** Po pierwszym wypchnięciu (2026-11-29) zadania nie ruszyły: konto zgłasza
    nieudaną płatność albo wyczerpany limit wydatków. Go 1.22 sprawdzone lokalnie (`GOTOOLCHAIN=go1.22.12`).
15. **Skróty Wikipedii (`\R`, `\N`, `\Z`, `\C`, `\Q` i pokrewne).** Nie są LaTeX-em, ale to około 600 z 711
    wzorów Wikipedii, które dają u nas błąd; KaTeX i Temml przyjmują `\R`, `\N`, `\Z`. Warianty: (a) zostawić
    błąd (stan obecny; „podzbiór LaTeX” znaczy LaTeX), (b) dodać pięć liter `\R \N \Z \C \Q` jako pismo
    podwójne, bo tak definiuje je większość autorów, (c) dodać całą listę Wikipedii. Rekomendacja: (a) dla
    biblioteki; odbiorca, który chce (b), może te pięć poleceń zamienić przed wywołaniem. Skutek (a): w
    porównaniu na Wikipedii zostajemy 1,6 punktu za KaTeX.
16. **`\\[długość]` przyjmowane i pomijane** (ADR 0004, punkt 3). Jedyny wyjątek od zasady, że nic z wejścia
    nie znika. Rekomendacja: zostawić.
