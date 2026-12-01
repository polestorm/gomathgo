# Wymagania: wejście MathML dla składu (etap B)

Źródło: specyfikacja MathML Core (W3C). Plan: ADR 0010.

| Id | Wymaganie |
|---|---|
| MIN-001 | Słownik operatorów jest przepisany ze specyfikacji MathML Core (dodatek B.1) i daje dla treści i postaci operatora odstępy oraz własności `stretchy`, `symmetric`, `largeop`, `movablelimits` według algorytmu z tego dodatku, z kolejnością prób postaci z punktu 3.2.4.2; podaje też oś rozciągania. Liczby wpisów zgadzają się z podanymi w specyfikacji. |
| MIN-002 | Czytnik zamienia zapis jednego elementu `<math>` na drzewo elementów z atrybutami i tekstem tokenów: znaczniki z atrybutami w cudzysłowach albo apostrofach, elementy puste, komentarze, odwołania znakowe liczbowe i nazwane ze stałej listy. Odstępy między elementami są pomijane, w tokenach zwijane. Każdy wzorzec naszego korpusu czyta się w drzewo, którego zapis czyta się z powrotem w to samo drzewo. |
| MIN-003 | Zapis, którego czytnik nie rozumie, daje błąd ze stałym kodem, wierszem i kolumną, nigdy drzewo częściowe: błędny znacznik, element bez pary, tekst poza tokenem, nieznane odwołanie znakowe, deklaracje i sekcje CDATA, powtórzony atrybut, wejście, które nie jest jednym elementem `<math>`, błędne kodowanie, przekroczone limity długości i zagnieżdżenia. Wyjątek: zawartość adnotacji (`annotation`, `annotation-xml`) nie jest częścią wzoru, więc tekst, obce elementy (także HTML) i nieznane nazwy znaków są w niej pomijane; znaczniki muszą być poprawnie zbudowane i domknięte. Czytnik ma własny fuzzing. |
