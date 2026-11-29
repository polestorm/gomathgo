# Wymagania: bezpieczeństwo wyniku (M2)

| Id | Wymaganie |
|---|---|
| SAFE-001 | Wynik zawiera tylko elementy ze stałej listy: `math`, `mi`, `mn`, `mo`, `mtext`, `mspace`, `mrow`, `mstyle`, `mfrac`, `msqrt`, `mroot`, `msub`, `msup`, `msubsup`, `munder`, `mover`, `munderover`, `mmultiscripts`, `mprescripts`, `mphantom`, `mpadded`, `mtable`, `mtr`, `mtd`. Nie ma w nim `annotation-xml`, `maction`, `semantics`, skryptów, odsyłaczy ani elementów spoza MathML. |
| SAFE-002 | Każdy atrybut pochodzi ze stałej listy (element → atrybut → dozwolone wartości) zapisanej w `allowedOutput` w `formula/safety_test.go`. Atrybut `style` ma tylko wartości z MML-009. |
| SAFE-003 | Tekst z wejścia trafia tylko do treści elementów `mi`, `mn`, `mo`, `mtext`, ze znakami `& < > " '` zapisanymi jako odwołania. Tekst z wejścia nie może utworzyć znacznika, atrybutu, komentarza ani instrukcji przetwarzania. |
| SAFE-004 | Żadna wartość atrybutu nie pochodzi z wejścia: wejście może najwyżej wybrać wartość ze stałej listy (wyrównanie kolumny, kreska komórki, nazwa koloru zamieniana na stałą wartość `mathcolor`). |
| SAFE-005 | Sprawdzian wyniku używany w testach i w fuzzerze odrzuca wynik z niedozwolonym elementem, atrybutem albo wartością, wynik niepoprawny składniowo i tekst poza elementem znakowym. |
| SAFE-006 | Dla dowolnego wejścia wynik (jeśli jest) przechodzi sprawdzian: jest poprawnym XML z jednym `<math>` i elementami o właściwej liczbie dzieci. |
