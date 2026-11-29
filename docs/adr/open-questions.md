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
   w przeglądarce”): w obu wyrównanie, odstęp ujemny, ramka i rozmiary `\big…` działają. Został Firefox oraz Chrome dla koloru i kresek w `array` (ADR 0006). Do sprawdzenia: wyrównanie komórek (`justify-items`, `text-align`,
   `columnalign`), odstęp ujemny przez `margin-left`, ramka `\boxed`, `minsize`/`maxsize` w `\big…`.
   Rekomendacja: zrobić to przed etapem 6 i zapisać wynik w `docs/testing.md`; ewentualne różnice rozstrzygać
   dopisaniem wartości do stałej listy `style`, nie warunkami na przeglądarkę.
10. **Rozszerzenie zakresu.** Zrobione według pomiaru (ADR 0004 i 0006). Zostają z błędem: `\substack`,
    `\varinjlim`, `\varprojlim`, `\cancel`, `\cline`, kreski podwójne, modele koloru, środowiska `equation`,
    `gather`, `multline`. Rekomendacja: dodawać dopiero po pomiarze na innym źródle niż Wikipedia.
11. **Atrybut `style` w wyniku.** ADR 0002 przyjmuje stałą listę wartości `style` (wyrównanie, ramka, odstęp
    ujemny). Jeśli właściciel woli wynik bez `style`, tracimy wyrównanie w Chrome albo trzeba dostarczać
    arkusz CSS obok wyniku. Rekomendacja: zostawić `style`.
12. **Korpus wzorów pisanych ręcznie.** Zrobione: korpus, według którego rozszerzano zakres (matematyka,
    99,95%), i korpus kontrolny (nauki fizyczne, 99,78%, `docs/coverage.md`). Otwarte zostaje źródło spoza
    Wikipedii (artykuły naukowe, notatniki). Rekomendacja: nie przed pierwszym wydaniem.
13. **Treść wzorów korpusu publicznego w repozytorium.** ADR 0003 trzyma tylko manifest i skróty. Gdyby wzory
    z zestawów na licencjach MIT, Apache 2.0 i z materiałów urzędowych wolno było zapisać (bez normy Ecma),
    pokrycie mogłoby biec w `go test` bez pandoc. Rekomendacja: zostawić, jak jest, do decyzji właściciela.
14. **GitHub Actions nie startuje.** Po pierwszym wypchnięciu (2026-11-29) zadania nie ruszyły: konto zgłasza
    nieudaną płatność albo wyczerpany limit wydatków. Go 1.22 sprawdzone lokalnie (`GOTOOLCHAIN=go1.22.12`).
15. **Skróty Wikipedii.** Rozstrzygnięte (decyzja właściciela z 2026-11-29, ADR 0005): przyjmowane domyślnie,
    `Options.Strict` je wyłącza.
16. **`\\[długość]` przyjmowane i pomijane** (ADR 0004, punkt 3). Jedyny wyjątek od zasady, że nic z wejścia
    nie znika. Rekomendacja: zostawić.
17. **Wartości kolorów dvipsnames.** Siedem wartości (`Orange`, `Purple`, `Brown`, `Violet`, `RoyalBlue`,
    `RedOrange`, `OliveGreen`) wpisano z pamięci definicji cmyk (ADR 0006, punkt 2). Do sprawdzenia z tabelą
    w dokumentacji xcolor przed wydaniem.
18. **Odstęp między parami kolumn w `align`.** W WebKit wynosi ok. 0,8 em, w amsmath jest wyraźnie szerszy.
    Poprawka wymaga kolejnej stałej wartości `style` (odstęp przed trzecią, piątą… kolumną).
19. **Braki wskazane przez korpus kontrolny.** `\textbf x` i `\textrm x` bez klamer (13 wzorów), `\cancel`,
    `\cancelto`, `\lessapprox`, `\definecolor`. Nie dopisano ich celowo: korpus kontrolny ma zostać
    kontrolnym. Do decyzji, czy i kiedy je dodać; po dodaniu potrzebny jest nowy korpus kontrolny.
20. **Akcenty w Firefoksie i z inną czcionką.** Zestaw z ADR 0007 dobrano w Chrome 158 i WebKit z czcionką
    STIX Two Math. `\widetilde` nie rozciąga się w Chrome nad kilkoma literami, `\acute` i `\grave` stoją
    w WebKit nieco za wysoko.
21. **Pomiar czasu do powtórzenia na wolnej maszynie.** Przebieg M7 z commita `c2d7bf1` biegł przy obciążeniu
    ok. 2,4 (inne sesje, indeksowanie Spotlight); czasy bezwzględne są o 30–50% wyższe niż w cichym przebiegu
    z `a41d9c5`, proporcje podobne. Rekomendacja: powtórzyć `tools/compare` na nowym Macu razem z kampanią
    fuzzingu i podmienić tabele czasu.
