# Pytania otwarte

Wybory robocze z ADR 0001 czekają na potwierdzenie właściciela. ADR 0002–0004 i 0007 przyjęte 2026-11-30.

1. **Nazwa pakietu.** Rozstrzygnięte (właściciel, 2026-11-30): zostaje `formula`.
2. **Kolejność etapów.** Rekomendacja: najpierw MathML (etap A) i cały łańcuch DOCX → Markdown → HTML,
   SVG (etap B) jako osobny etap. Skutek: do czasu etapu B wzory w PDF nie są składane.
3. **Czcionka dla SVG.** Rozstrzygnięte (właściciel, 2026-11-30, ADR 0010): STIX Two Math w repozytorium
   (`fonts/stixtwo`), glify jako ścieżki, własny czytnik z interpreterem CFF. Poprzednia treść: Skład wymaga dokładnych metryk i tabeli OpenType MATH. Do rozstrzygnięcia:
   która czcionka na licencji OFL (kandydatki: STIX Two Math, Latin Modern Math, New Computer Modern Math),
   czy jej plik leży w repozytorium (rozmiar binarki u odbiorcy, wpis w `NOTICE`), czy podaje ją wywołujący,
   oraz czy glify idą do SVG jako ścieżki (większy plik, wszędzie ten sam wygląd, wynik samowystarczalny)
   czy jako tekst (mały plik, wygląd zależny od czcionek u czytelnika). Rekomendacja robocza: ścieżki,
   czcionka podawana przez wywołującego z jedną domyślną w osobnym pakiecie, żeby odbiorca MathML za nią
   nie płacił. Czytnik OpenType piszemy sami albo korzystamy z tego, co ma `gopdfgo`, bez importu modułu
   (do sprawdzenia: czy da się to wydzielić).
4. **Kto składa wzór do PDF.** Rozstrzygnięte (właściciel, 2026-11-30, ADR 0010): silnik składu w `gomathgo`,
   z publiczną funkcją MathML → SVG, którą `gopdfgo` może podpiąć. Poprzednia treść: Wariant a: `gomathgo` wydaje SVG, które `gopdfgo` już rysuje (rekomendacja).
   Wariant b: `gopdfgo` uczy się układu MathML. Wariant b to praca w dużym silniku i dwa miejsca z regułami
   składu.
5. **`\tag`, numeracja równań i wyrównanie wielu wierszy.** Office Math ma tablice równań (`m:eqArr`);
   numer równania w dokumentach Worda bywa zwykłym tekstem obok wzoru. Rozstrzygnięte (właściciel, 2026-11-30):
   pierwsze wydanie ich nie obejmuje; `\tag` wróci po pomiarze na wzorach z `godocxgo`.
6. **Próg M6.** Rozstrzygnięte (właściciel, 2026-11-30): 99% na korpusie kontrolnym. Spełnione (99,78% na
   naukach fizycznych jako kontrolnych, 100% na technice).
7. **Zachowanie zastępcze u odbiorcy.** Co adapter pokazuje, gdy wzór daje błąd: źródło w `<code>` z klasą
   (rekomendacja), czy błąd całego dokumentu. To decyzja po stronie odbiorcy, ale przykład w README powinien
   pokazywać jedną drogę.
8. **Dostępność.** Czy SVG niesie źródło LaTeX w `<title>` albo `aria-label`, a MathML element `<annotation>`
   ze źródłem. Rekomendacja: tak, opcjonalnie; ma to znaczenie dla PDF/UA w `gopdfgo`.
9. **Sprawdzenie wyniku w Firefoksie.** Zrobione 2026-11-30 (Firefox 161, ADR 0008, `docs/testing.md`).
   Odstęp treści od kreski w `array` poprawiony (ADR 0009, punkt 2); wiersze w Firefoksie pozostają wyższe
   niż w Chrome (znane ograniczenie w README).
10. **Rozszerzenie zakresu.** Zrobione według pomiaru (ADR 0004 i 0006). Zostają z błędem: `\substack`,
    `\varinjlim`, `\varprojlim`, `\cancel`, `\cline`, kreski podwójne, modele koloru, środowiska `equation`,
    `gather`, `multline`. Rekomendacja: dodawać dopiero po pomiarze na innym źródle niż Wikipedia.
11. **Atrybut `style` w wyniku.** Rozstrzygnięte (właściciel, 2026-11-30, ADR 0002): stała lista wartości
    `style` zostaje.
12. **Korpus wzorów pisanych ręcznie.** Zrobione: korpus, według którego rozszerzano zakres (matematyka,
    99,95%), i korpus kontrolny (nauki fizyczne, 99,78%, `docs/coverage.md`). Otwarte zostaje źródło spoza
    Wikipedii (artykuły naukowe, notatniki). Rekomendacja: nie przed pierwszym wydaniem.
13. **Treść wzorów korpusu publicznego w repozytorium.** ADR 0003 trzyma tylko manifest i skróty. Gdyby wzory
    z zestawów na licencjach MIT, Apache 2.0 i z materiałów urzędowych wolno było zapisać (bez normy Ecma),
    pokrycie mogłoby biec w `go test` bez pandoc. Rozstrzygnięte (właściciel, 2026-11-30, ADR 0003): zostaje
    manifest; każdy wsad, którego nie załączamy, ma w repozytorium odsyłacz (punkt 8 ADR 0003,
    `TestInputsLinked`).
14. **GitHub Actions nie startuje** w repozytorium prywatnym (płatność albo limit wydatków). Decyzja
    właściciela z 2026-11-30: CI ruszy po upublicznieniu repozytorium (dla publicznych jest bezpłatne).
    Repozytorium upublicznione 2026-11-30.
15. **Skróty Wikipedii.** Rozstrzygnięte (decyzja właściciela z 2026-11-29, ADR 0005): przyjmowane domyślnie,
    `Options.Strict` je wyłącza.
16. **`\\[długość]` przyjmowane i pomijane.** Rozstrzygnięte (właściciel, 2026-11-30, ADR 0004, punkt 3):
    zostaje; jedyny wyjątek od zasady, że nic z wejścia nie znika.
17. **Wartości kolorów dvipsnames.** Zrobione 2026-11-30 (ADR 0006, punkt 2): definicje cmyk zgodne ze
    źródłem pakietu graphics; wzór przeliczenia poprawiony na ten z xcolor, co zmieniło `Brown` i `OliveGreen`.
18. **Odstęp między parami kolumn w `align`.** W WebKit wynosi ok. 0,8 em, w amsmath jest wyraźnie szerszy.
    Poprawka wymaga kolejnej stałej wartości `style` (odstęp przed trzecią, piątą… kolumną).
    Porównanie z MathJax (2026-11-30) pokazało sprawę odwrotną dla `alignat`: amsmath nie daje tam odstępu
    między parami, a my składamy `alignat` jak `align`, więc wychodzi o ok. 0,8 em na parę za szeroko.
    Rekomendacja: w `alignat` zerować odstęp między parami (zmiana w `formula/mathml.go`, wzorce i ponowne
    porównanie składu).
19. **Braki wskazane przez korpus kontrolny.** Zrobione 2026-11-30 (ADR 0008): dopisane `\textbf x` bez
    klamer, `\cancel`, `\cancelto`, `\lessapprox`; `\definecolor` zostaje błędem. Nowy korpus kontrolny:
    technika.
20. **Strzałki rozciągane w Chrome, akcenty z inną czcionką.** Rozstrzygnięte (właściciel, 2026-11-30,
    ADR 0009, punkt 4): zostaje, jak jest, z opisem w README. Chrome 158 z czcionką STIX Two Math nie
    rozciąga → ani ↔: `\xrightarrow`, `\underrightarrow` i `\overleftrightarrow` mają tam strzałkę stałej
    długości, a napisy `\xrightarrow` stoją daleko od niej (`\overrightarrow` poprawione znakiem U+20D7,
    ADR 0008). `\widetilde` nie rozciąga się w Chrome, `\acute` i `\grave` stoją w WebKit nieco za wysoko.
    Zestaw dobrano jedną czcionką; inne (Latin Modern Math, Cambria Math) nie były sprawdzane.
    Uzasadnienie w dokumentach i danych czcionki: ADR 0007, sekcja „Podstawy w dokumentach”. Czcionka ma
    złożenie dla →, więc brak rozciągania to usterka Chrome; U+0303 dla `\widetilde` czeka na zgłoszenie
    `mathml-core` 311.
24. **Powtórzenie pomiaru `tools/compare` po dodaniu SVG.** Zrobione 2026-11-30 (commit `996971c`, obciążenie
    ok. 2, bez fuzzingu w tle): polecenie z czcionką ma 3 073 298 B; czasy i pamięć w granicach rozrzutu
    poprzedniego cichego przebiegu. README i `docs/comparison.md` podają liczby z tego przebiegu.
21. **Pomiar czasu na wolnej maszynie.** Zrobione 2026-11-30 (commit `eaed3ab`, obciążenie ok. 1,7): tabele
    czasu w `docs/comparison.md` pochodzą z cichego przebiegu. Na nowym Macu pomiar można powtórzyć, ale da
    inne liczby bezwzględne (inny sprzęt); nie jest to konieczne.
22. **Większy korpus kontrolny.** Zrobione 2026-11-30 (ADR 0009, punkt 5): korpus poziomu 5, 107 241 wzorów,
    99,88%. Poprzednia treść: korpus „technika” ma 1498 wzorów i jest prosty; wynik 100% słabo rozróżnia.
    Kandydaci: listy „Vital articles” poziomu 5 (matematyka, fizyka, technika; po kilka tysięcy artykułów,
    podzielone na podstrony, więc `pin` musiałby czytać kilka list). Rekomendacja: dodać przed wydaniem
    publicznym jako czwarty korpus Wikipedii, nie zastępując obecnego.
23. **Odstęp między sąsiednimi relacjami.** Zrobione 2026-11-30 (ADR 0009, punkt 1). Poprzednia treść: TeX nie daje odstępu między dwiema relacjami (`:=`, `\leq =`);
    nasz wynik zostawia każdej jej odstępy, więc `:=` jest za szerokie (wykryte porównaniem składu na
    korpusie „technika”). Poprawka: zerowy `rspace` pierwszej i `lspace` drugiej relacji; zmieni wzorce.
    Rekomendacja: zrobić przed wydaniem.
