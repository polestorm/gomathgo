# Wymagania: powtarzalność i odporność (M3, M4)

| Id | Wymaganie |
|---|---|
| DET-001 | To samo wejście i te same opcje dają ten sam wynik bajt w bajt, w każdym przebiegu i na każdej platformie. Wynik nie zależy od kolejności map, czasu ani środowiska. |
| DET-002 | Czas rośnie liniowo z długością wejścia, także dla danych złośliwych: jedno przejście po wejściu, bez cofania, bez makr. `TestPathological` porównuje czas dla wejścia 200 kB i 800 kB (poza limitem długości, żeby czas dał się zmierzyć). |
| DET-003 | Wynik jest najwyżej 150 razy dłuższy od wejścia (plus stały narzut 1024 bajtów). |
| DET-004 | Żadne wejście nie powoduje paniki ani zawieszenia: wynikiem jest `<math>` albo `*Error` ze znanym kodem i pozycją wewnątrz wejścia. |
