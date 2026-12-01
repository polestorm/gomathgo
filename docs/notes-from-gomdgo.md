# Uwagi z sesji gomdgo (2026-11-29)

Stan sąsiadów w dniu założenia szkieletu i to, co trzeba u nich zrobić. Te prace należą do sesji tamtych
projektów; tutaj są zapisane, żeby było widać całość.

## Co zastaliśmy

- **`gomdgo` v0.1.1:** wzory celowo poza zakresem (README, wiersz „Math: no”; „math … deliberately left
  out”). Punkty rozszerzeń: `Config.CodeBlocks` (funkcja na język bloku kodu) i `Config.References`
  (odwołania `[[cel]]`). Blok z językiem `math` da się więc obsłużyć już dziś, bez zmiany biblioteki.
  Wzoru w wierszu nie.
- **`godocxgo`:** `m:oMath` i `m:oMathPara` dają węzeł `Math` z samymi znakami (`Math.Text`, pole `Display`),
  w tekście akapitu znak U+FFFC i stratę `math-dropped` (wymaganie OBJ-018). Budowa wzoru nie jest
  przenoszona: ułamek `a/b` daje „ab”. Korpus ma 1020 wzorów. Pytanie otwarte 12 w
  `../godocxgo/docs/adr/open-questions.md` rekomenduje podzbiór LaTeX w `$…$` i `$$…$$`, drzewo wzoru
  w modelu i zamianę na LaTeX w pisarzu Markdown; kolejność: najpierw składnia w `gomdgo`.
- **`gopdfgo`:** w kodzie są ślady MathML (przestrzeń nazw, kursywa matematyczna), składu wzorów nie
  znaleziono. Sprawdzone pobieżnie, do potwierdzenia.
- **`gomermaidgo`:** wzorzec dołączania. Odbiorca rejestruje funkcję dla języka `mermaid` w
  `Config.CodeBlocks`; adapter leży w module odbiorcy (`gomdgo/cmd/gomdgo-mermaid`, ADR 0015 w `gomdgo`).

## Propozycja dla gomdgo

- Składnia, opcja wyłączona domyślnie (jak przypisy), bo `$` zmienia znaczenie istniejących tekstów:
  - `$…$` w wierszu: otwierający `$` nie stoi przed białym znakiem, zamykający nie stoi po białym znaku
    ani przed cyfrą, więc „$5 i $10” zostaje tekstem; `\$` to zawsze znak dolara;
  - `$$…$$` jako wzór wystawiony;
  - blok kodu z językiem `math` jako wzór wystawiony (zgodnie z GitHubem).
- Nowe pole `Config.Math`: funkcja dostaje treść wzoru bez ograniczników, znacznik „wystawiony czy
  w wierszu”, wiersz i kolumnę; zwraca gotowy HTML albo błąd (kod `math-renderer-failed`). `gomdgo` dalej
  nie wie nic o LaTeX-u. Bez funkcji wzór zostaje tekstem.
- Wynik funkcji trafia do HTML bez ucieczek, tak jak wynik `CodeBlocks`; za jego bezpieczeństwo odpowiada
  dostawca funkcji, stąd kryterium M2 tutaj.
- Potrzebny ADR odwracający wykluczenie wzorów (ADR 0007 w `gomdgo`), wymagania, przypadki w
  `TestPathological` (długie ciągi `$`), zmiana wiersza „Math” w tabeli README.
- Zmiana plików pakietu `markdown/` zeruje licznik K5. Przebieg 24 h i tak trzeba powtórzyć po ADR 0018,
  więc warto zebrać obie zmiany w jedną paczkę.

## Propozycja dla godocxgo

- Model niesie drzewo wzoru, pisarz Markdown zamienia je na LaTeX; czego nie umie zamienić wiernie,
  zgłasza jak dziś.
- Pisarz używa tylko poleceń z zamkniętej listy `gomathgo` (`../requirements/`), inaczej wzór przejdzie przez
  `godocxgo`, a wyłoży się dwa kroki dalej. Warto mieć test, który każdą konstrukcję wydawaną przez
  `godocxgo` przepuszcza przez `gomathgo`; taki test żyje w osobnym module, żeby żadna z bibliotek nie
  importowała drugiej.
- Miara: odsetek z 1020 wzorów korpusu zamienionych bez zgłoszenia, a po stronie `gomathgo` odsetek tych,
  które składają się bez błędu (M6).

## Odbiorcy

- **QMS.Studio:** pierwszy odbiorca łańcucha; przenosi procedury i instrukcje z DOCX do Markdown.
  Jego dokumenty są prywatne i nie trafiają do korpusu ani do porównań.
- **`gopeekgo`:** podgląd Quick Look działa w WebKit, który składa MathML Core, więc wystarczy etap A.
- **`gopressgo`:** potok do PDF korzysta z etapu B według decyzji niżej.

## Postać wzoru: MathML w HTML, SVG przy druku (decyzja właściciela, 2026-11-30)

Pełny zapis: ADR 0010, sekcja „Postać wzoru w HTML i w PDF”. Stan sąsiadów sprawdzony 2026-11-30.

- **Zasada:** HTML niesie domyślnie MathML (`formula.MathML`); SVG powstaje dopiero tam, gdzie HTML jest
  składany bez silnika MathML, czyli przy druku do PDF (`mathsvg.FromMathML` na elemencie `<math>`). SVG już
  w HTML (`mathsvg.FromLaTeX`) jest opcją odbiorcy.
- **`gomdgo`:** nic do zmiany; `Config.Math` (ADR 0019, commit `bc9ca36`, jeszcze bez wydania) wystarcza.
  Przykład w `docs/usage.md` z `formula.MathML` zgadza się z ustawieniem domyślnym.
- **`gopdfgo` (uzupełnienie 2026-12-01):** zrobione po jego stronie (ADR 0057: `htmlpdf.Options.Math`, adapter
  w poleceniu ze znacznikiem `nomath`, błąd wzoru daje ostrzeżenie i tekst). Odpowiedzi na jego zgłoszenia są
  w naszym ADR 0011, sekcja „Zgłoszenia pierwszego odbiorcy”. Stan sprzed tej daty:
- **`gopdfgo`:** nie składał `<math>`. Propozycja: punkt rozszerzenia w układzie `Config.Math`, funkcja
  „`<math>` → SVG” podana przez wywołującego, bez importu `gomathgo`. Wstawiony `<svg>` rysuje już teraz:
  próba z 2026-11-30 (wersja 0.1.1, bez zmian u niego) pokazała wzory w wierszu na linii bazowej, rozmiar za
  rozmiarem pisma i zachowany kolor (ADR 0010). Kolor otaczającego tekstu wzór bierze sam
  (`fill="currentColor"` na `<svg>`, sprawdzone w `gopdfgo` 0.1.1); po stronie `gopdfgo` nic nie trzeba ustawiać.
- **`gopressgo` i `gopeekgo`:** adapter jeszcze nie istnieje (ADR 0019 w `gomdgo`, punkt 7: domyślnie
  wkompilowany, znacznik `nomath` go usuwa). Domyślnie MathML w HTML, opcja SVG; `gopressgo` podłącza też
  funkcję do `gopdfgo`. Adapter przypina wersję, więc czeka na tagi `v0.1.0` i `v0.2.0`.
- **`godocxgo`:** zapisuje wzory jako LaTeX w `$…$`, `$$…$$` i bloku `math`; `tools/check` sprawdza je przez
  `formula.MathML` w trybie ścisłym, przypięte do commita `35ed19a`. Warto dodać tam przejście przez
  `mathsvg.FromLaTeX`, bo skład może zwrócić błąd tam, gdzie zapis MathML się udaje.
