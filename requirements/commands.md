# Wymagania: zamknięta lista poleceń

Źródło: dokumentacja LaTeX i amsmath (nazwy i znaczenie), tablice Unicode i raport UTR #25 (znaki).
Tabelę układamy sami (`docs/provenance.md`).

**Dla `godocxgo`:** pisarz Markdown może wydawać tylko polecenia i środowiska z listy na końcu tego
pliku, bez grup „skróty Wikipedii” (to nie LaTeX; wyłącza je `Options.Strict`). Lista jest wypisywana z tabel w kodzie (`go test ./formula -update`), a test
`TestCommandListDocumented` pilnuje, żeby dokument i biblioteka się nie rozeszły.

| Id | Wymaganie |
|---|---|
| CMD-001 | Lista poleceń i środowisk jest stała i zamknięta; każde z nich występuje w co najmniej jednym pliku korpusu. |
| CMD-002 | Lista w tym pliku jest wypisana z tabel w kodzie i zgodna z nimi. |
| CMD-003 | Każde polecenie symbolu daje dokładnie jeden znak Unicode. |
| CMD-010 | Litery greckie: małe są identyfikatorami pisanymi kursywą, wielkie pismem prostym (jak w LaTeX-u). `\epsilon` to ϵ (U+03F5), `\varepsilon` to ε; `\phi` to ϕ (U+03D5), `\varphi` to φ. Wielkie litery pisane kursywą: `\varGamma` … `\varOmega` (amsmath). |
| CMD-011 | Symbole zwykłe (klasa Ord): identyfikatory (`\infty`, `\partial`, `\nabla`, `\hbar`…) oraz znaki zapisywane jako operator bez odstępów (`\forall`, `\exists`, `\neg`, `\prime`). Znaki `\% \$ \# \& \_` dają swój znak. |
| CMD-012 | Działania dwuargumentowe (klasa Bin). |
| CMD-013 | Relacje (klasa Rel), także zaprzeczone, które mają własny znak Unicode (`\neq`, `\notin`, `\nmid`…). Zaprzeczenie dowolnej relacji: CMD-038. |
| CMD-014 | Strzałki (klasa Rel). |
| CMD-015 | Operatory n-arne (`\sum`, `\prod`, `\bigcup`…): we wzorze wystawionym indeksy stoją nad i pod znakiem, w wierszu z boku. Całki mają indeksy z boku. `\limits` wymusza położenie nad i pod (także w wierszu), `\nolimits` z boku. |
| CMD-016 | Znaki przestankowe (`\colon`, `\ldotp`, `\cdotp`) i wielokropki (`\ldots`, `\cdots`, `\vdots`, `\ddots`, `\dots` i odmiany `\dotsc`, `\dotsb`, `\dotsm`, `\dotsi`, `\dotso`). |
| CMD-017 | Ograniczniki bez `\left`: otwierające, zamykające i bez strony (`\vert`, `\Vert`, `\|`, `\backslash`); nie rozciągają się. |
| CMD-018 | Nazwy funkcji pisane prosto; `\lim`, `\max`, `\min`, `\sup`, `\inf`, `\det`, `\gcd`, `\Pr`, `\liminf`, `\limsup` mają we wzorze wystawionym indeksy pod nazwą. `\operatorname{nazwa}` tworzy nazwę z liter, cyfr, `-` i `\,` jako jeden `<mi>`; każdy inny argument (`\operatorname{\mathbb E}`, `\operatorname{p.v.}`, także bez klamer: `\operatorname E`) jest wzorem pisanym prosto i dostaje klasę operatora. `\operatorname*` daje indeksy pod nazwą. |
| CMD-019 | Odstępy: `\,` (3/18 em), `\:` i `\>` (4/18), `\;` (5/18), `\!` (−3/18), nazwy długie (`\thinspace`, `\medspace`, `\thickspace`, `\negthinspace`, `\negmedspace`, `\negthickspace`), `\enspace` (0,5 em), `\quad` (1 em), `\qquad` (2 em), `\ ` i `~` (spacja wyrazowa). |
| CMD-020 | Kroje: `\mathrm`, `\mathbf`, `\mathit`, `\mathbb`, `\mathcal`, `\mathscr`, `\mathfrak`, `\mathsf`, `\mathtt`, `\boldsymbol`, `\bm`, `\mathnormal`. Krój działa na litery łacińskie i cyfry w argumencie; `\mathbf` i `\mathit` także na wielkie litery greckie, `\boldsymbol` na wszystkie greckie. Pozostałe znaki zostają bez zmiany. |
| CMD-021 | Tekst: `\text`, `\textrm`, `\textnormal`, `\mbox`, `\hbox`, `\textbf`, `\textit`, `\textsf`, `\texttt`. Argument jest tekstem, nie wzorem: odstępy zwijają się do jednego, klamry grupują bez śladu, `\{ \} \$ \% \& \# \_` dają znak, `~` i `\ ` spację. Argument bez klamer to jedna litera albo cyfra ASCII, jak w TeX-u (`\textbf x`); inny znak bez klamer daje `missing-argument`. Wzór w tekście (`$`) daje `invalid-argument`, inne polecenie `unknown-command`. |
| CMD-022 | Akcenty (`\hat`, `\bar`, `\vec`, `\tilde`, `\dot`, `\ddot`, `\dddot`, `\check`, `\breve`, `\acute`, `\grave`, `\mathring`), akcenty szerokie (`\widehat`, `\widetilde`) i nakrycia (`\overline`, `\underline`, strzałki nad i pod, `\overbrace`, `\underbrace`). Indeks przy `\overbrace` i `\underbrace` staje nad albo pod klamrą. Znak i sposób zapisu każdego akcentu są dobrane tak, żeby nie nachodził na literę ani od niej nie odpływał w Chrome i w WebKit (ADR 0007): akcenty daszkowe są operatorami rozciąganymi, kropki to znaki `.`, `\vec` i `\mathring` to zwykłe dopiski, `\overline` to kreska rysowana obramowaniem. Podstawa `\overset`, `\underset` i `\stackrel` będąca operatorem nie jest rozciągana. |
| CMD-023 | Ograniczniki stałej wielkości: `\big`, `\Big`, `\bigg`, `\Bigg` (1,2, 1,8, 2,4 i 3 em) w odmianach bez strony, `l` (otwierający), `r` (zamykający) i `m` (relacja). |
| CMD-024 | Ułamki `\frac`, `\dfrac` (styl wystawiony), `\tfrac` (styl tekstowy) i symbole Newtona `\binom`, `\dbinom`, `\tbinom`. `\cfrac` (ułamek łańcuchowy) to ułamek w stylu wystawionym; jego argument opcjonalny daje `invalid-argument`. |
| CMD-025 | Pierwiastki: `\sqrt{x}` i `\sqrt[n]{x}`. |
| CMD-026 | `\left … \middle … \right` z ogranicznikami rozciąganymi do wysokości zawartości. |
| CMD-027 | Macierze: `matrix`, `pmatrix`, `bmatrix`, `Bmatrix`, `vmatrix`, `Vmatrix`; kolumny wyśrodkowane, dowolna liczba kolumn. `smallmatrix`: to samo w stylu indeksu, bez nawiasów. |
| CMD-028 | `cases`: klamra z lewej, najwyżej dwie kolumny wyrównane do lewej. |
| CMD-029 | `aligned` i `split`: kolumny parami (prawa, lewa), komórki w stylu wystawionym. `gathered`: jedna kolumna wyśrodkowana. Środowiska najwyższego poziomu `align`, `align*`, `alignat{n}` i `alignat*{n}` dają ten sam układ co `aligned`, z tym że `alignat` nie ma odstępu także między parami kolumn (jak w amsmath: odstępy wpisuje autor); numerów równań nie ma, liczba `n` jest sprawdzana (same cyfry) i poza tym nieużywana. |
| CMD-030 | `array` ze specyfikacją kolumn z liter `l`, `c`, `r`; liczba komórek w wierszu nie przekracza liczby kolumn. Znak `\|` w specyfikacji daje kreskę pionową w tym miejscu, a `\hline` na początku wiersza kreskę poziomą nad nim (po ostatnim `\\`: pod ostatnim wierszem). Kreska podwójna (`\|\|`, `\hline\hline`) daje `invalid-argument`; `\hline` poza początkiem wiersza `array` daje `misplaced-alignment`. |
| CMD-031 | `\overset{a}{b}`, `\underset{a}{b}`, `\stackrel{a}{b}`: dopisek nad albo pod; całość ma klasę podstawy. |
| CMD-032 | `\prescript{górny}{dolny}{podstawa}`: indeksy przed podstawą. |
| CMD-033 | `\phantom`, `\hphantom`, `\vphantom`: miejsce bez znaku. |
| CMD-034 | `\boxed`: ramka wokół wzoru. |
| CMD-035 | `\bmod` (działanie) i `\pmod{n}` (w nawiasie, po odstępie 1 em). |
| CMD-036 | Przełączniki stylu `\displaystyle`, `\textstyle`, `\scriptstyle`, `\scriptscriptstyle` działają do końca grupy. |
| CMD-037 | Ułamki pisane między licznikiem a mianownikiem (plain TeX): `\over`, `\atop` (bez kreski), `\choose` (bez kreski, w nawiasach). Licznikiem jest wszystko od początku grupy, mianownikiem wszystko do jej końca. Drugie takie polecenie w tej samej grupie daje `invalid-argument` (TeX uznaje to za dwuznaczne), tak samo użycie jako argumentu bez klamer. |
| CMD-038 | `\not` przed znakiem relacji albo ogranicznika daje jego zaprzeczenie jako relację: znak z własną postacią w Unicode (`\not=` → ≠, `\not\in` → ∉, `\not\|` → ∤ …) albo znak z ukośnikiem łączącym U+0338. Przed czymkolwiek innym daje `invalid-argument`. |
| CMD-039 | `\xrightarrow[pod]{nad}` i `\xleftarrow[pod]{nad}`: strzałka rozciągana do szerokości napisów, z odstępem 5/18 em po bokach napisu; całość jest relacją. |
| CMD-040 | `\mathrel`, `\mathbin`, `\mathop`, `\mathord` nadają argumentowi klasę atomu. Relacja dostaje odstęp 5/18 em z obu stron, działanie 4/18 em (chyba że stoi bez argumentu, jak każde działanie), operator zachowuje się jak nazwa funkcji, a `\mathord` zdejmuje odstępy z operatora. |
| CMD-041 | Przełączniki kroju z plain TeX `\rm`, `\bf`, `\it`, `\cal`, `\sf`, `\tt` działają do końca grupy; jako argument bez klamer dają `invalid-argument`. |
| CMD-042 | Skróty Wikipedii, czyli polecenia jej programu do wzorów, których LaTeX nie ma: zbiory liczbowe (`\R`, `\N`, `\Z`, `\C`, `\Q`, `\reals`…), symbole (`\empty`, `\infin`, `\part`, `\exist`…), wielkie litery greckie o kształcie łacińskich (`\Alpha`, `\Beta`…), działania (`\and`, `\or`, `\sdot`…), relacje i strzałki (`\isin`, `\sube`, `\rarr`, `\hArr`…), ograniczniki `\lang` i `\rang`, funkcje `\sgn`, `\arccot`, `\arcsec`, `\arccsc`, kroje `\bold` i `\Bbb`. Są przyjmowane domyślnie i odrzucane w trybie ścisłym (API-006). Żaden nie zasłania polecenia LaTeX-a z listy. |
| CMD-043 | Kolor: `\color{nazwa}` działa do końca grupy, `\textcolor{nazwa}{wzór}` na argument. Nazwa pochodzi ze stałej listy: 19 nazw podstawowych pakietu xcolor (`black`, `white`, `red`, `green`, `blue`, `cyan`, `magenta`, `yellow`, `darkgray`, `gray`, `lightgray`, `brown`, `lime`, `olive`, `orange`, `pink`, `purple`, `teal`, `violet`) i 16 nazw z zestawu dvipsnames (`Black`, `White`, `Red`, `Green`, `Blue`, `Cyan`, `Magenta`, `Yellow`, `Gray`, `Orange`, `Purple`, `Brown`, `Violet`, `RoyalBlue`, `RedOrange`, `OliveGreen`). Inna nazwa, model koloru w argumencie opcjonalnym i zapis szesnastkowy dają `invalid-argument`. |
| CMD-044 | `\cancel{wzór}`: kreska ukośna przez wzór, od lewego dolnego do prawego górnego rogu. `\cancelto{wartość}{wzór}`: skreślony wzór z wartością w indeksie górnym; strzałki pakietu cancel nie rysujemy (ADR 0008). |

## Lista

<!-- lista: początek (go test -update) -->

| Grupa | Polecenia |
|---|---|
| małe litery greckie | `\alpha` α `\beta` β `\gamma` γ `\delta` δ `\epsilon` ϵ `\varepsilon` ε `\zeta` ζ `\eta` η `\theta` θ `\vartheta` ϑ `\iota` ι `\kappa` κ `\varkappa` ϰ `\lambda` λ `\mu` μ `\nu` ν `\xi` ξ `\omicron` ο `\pi` π `\varpi` ϖ `\rho` ρ `\varrho` ϱ `\sigma` σ `\varsigma` ς `\tau` τ `\upsilon` υ `\phi` ϕ `\varphi` φ `\chi` χ `\psi` ψ `\omega` ω `\digamma` ϝ |
| wielkie litery greckie | `\Gamma` Γ `\Delta` Δ `\Theta` Θ `\Lambda` Λ `\Xi` Ξ `\Pi` Π `\Sigma` Σ `\Upsilon` Υ `\Phi` Φ `\Psi` Ψ `\Omega` Ω |
| wielkie litery greckie pisane kursywą | `\varGamma` 𝛤 `\varDelta` 𝛥 `\varTheta` 𝛩 `\varLambda` 𝛬 `\varXi` 𝛯 `\varPi` 𝛱 `\varSigma` 𝛴 `\varUpsilon` 𝛶 `\varPhi` 𝛷 `\varPsi` 𝛹 `\varOmega` 𝛺 |
| symbole zwykłe | `\infty` ∞ `\emptyset` ∅ `\varnothing` ∅ `\partial` ∂ `\hbar` ℏ `\hslash` ℏ `\ell` ℓ `\Re` ℜ `\Im` ℑ `\wp` ℘ `\aleph` ℵ `\beth` ℶ `\gimel` ℷ `\daleth` ℸ `\imath` ı `\jmath` ȷ `\angle` ∠ `\measuredangle` ∡ `\sphericalangle` ∢ `\triangle` △ `\square` □ `\Box` □ `\blacksquare` ■ `\blacktriangle` ▲ `\lozenge` ◊ `\blacklozenge` ⧫ `\diamondsuit` ♢ `\heartsuit` ♡ `\clubsuit` ♣ `\spadesuit` ♠ `\top` ⊤ `\bot` ⊥ `\flat` ♭ `\natural` ♮ `\sharp` ♯ `\degree` ° `\checkmark` ✓ `\maltese` ✠ `\S` § `\P` ¶ `\pounds` £ `\copyright` © `\complement` ∁ `\eth` ð `\mho` ℧ `\Bbbk` 𝕜 `\Finv` Ⅎ `\Game` ⅁ `\bigstar` ★ `\Diamond` ◇ `\%` % `\$` $ `\#` # `\&` & `\_` _ |
| symbole zwykłe pisane prosto | `\nabla` ∇ |
| symbole zwykłe zapisywane jako operator | `\forall` ∀ `\exists` ∃ `\nexists` ∄ `\neg` ¬ `\lnot` ¬ `\prime` ′ `\backprime` ‵ `\surd` √ `\ldots` … `\cdots` ⋯ `\vdots` ⋮ `\ddots` ⋱ `\dots` … `\dotsc` … `\dotsb` ⋯ `\dotsm` ⋯ `\dotsi` ⋯ `\dotso` … |
| działania dwuargumentowe | `\times` × `\div` ÷ `\cdot` ⋅ `\centerdot` ⋅ `\pm` ± `\mp` ∓ `\ast` ∗ `\star` ⋆ `\circ` ∘ `\bullet` ∙ `\cap` ∩ `\cup` ∪ `\sqcap` ⊓ `\sqcup` ⊔ `\vee` ∨ `\lor` ∨ `\wedge` ∧ `\land` ∧ `\setminus` ∖ `\smallsetminus` ∖ `\wr` ≀ `\diamond` ⋄ `\oplus` ⊕ `\ominus` ⊖ `\otimes` ⊗ `\oslash` ⊘ `\odot` ⊙ `\uplus` ⊎ `\amalg` ⨿ `\bigtriangleup` △ `\bigtriangledown` ▽ `\triangleleft` ◃ `\triangleright` ▹ `\dagger` † `\ddagger` ‡ `\ltimes` ⋉ `\rtimes` ⋊ `\boxplus` ⊞ `\boxminus` ⊟ `\boxtimes` ⊠ `\boxdot` ⊡ `\barwedge` ⊼ `\veebar` ⊻ `\dotplus` ∔ `\divideontimes` ⋇ `\circledast` ⊛ `\circledcirc` ⊚ `\circleddash` ⊝ `\intercal` ⊺ `\bigcirc` ◯ `\Cap` ⋒ `\Cup` ⋓ `\curlyvee` ⋎ `\curlywedge` ⋏ `\leftthreetimes` ⋋ `\rightthreetimes` ⋌ |
| relacje | `\leq` ≤ `\le` ≤ `\geq` ≥ `\ge` ≥ `\neq` ≠ `\ne` ≠ `\equiv` ≡ `\sim` ∼ `\simeq` ≃ `\approx` ≈ `\cong` ≅ `\propto` ∝ `\varpropto` ∝ `\ll` ≪ `\gg` ≫ `\lll` ⋘ `\ggg` ⋙ `\prec` ≺ `\succ` ≻ `\preceq` ⪯ `\succeq` ⪰ `\subset` ⊂ `\supset` ⊃ `\subseteq` ⊆ `\supseteq` ⊇ `\nsubseteq` ⊈ `\nsupseteq` ⊉ `\subsetneq` ⊊ `\supsetneq` ⊋ `\subseteqq` ⫅ `\supseteqq` ⫆ `\sqsubset` ⊏ `\sqsupset` ⊐ `\sqsubseteq` ⊑ `\sqsupseteq` ⊒ `\in` ∈ `\ni` ∋ `\owns` ∋ `\notin` ∉ `\mid` ∣ `\nmid` ∤ `\parallel` ∥ `\nparallel` ∦ `\perp` ⊥ `\vdash` ⊢ `\dashv` ⊣ `\models` ⊨ `\vDash` ⊨ `\Vdash` ⊩ `\Vvdash` ⊪ `\nvdash` ⊬ `\nvDash` ⊭ `\asymp` ≍ `\doteq` ≐ `\bowtie` ⋈ `\smile` ⌣ `\frown` ⌢ `\leqslant` ⩽ `\geqslant` ⩾ `\lesssim` ≲ `\gtrsim` ≳ `\lessapprox` ⪅ `\gtrapprox` ⪆ `\lessgtr` ≶ `\gtrless` ≷ `\lesseqgtr` ⋚ `\gtreqless` ⋛ `\approxeq` ≊ `\triangleq` ≜ `\coloneqq` ≔ `\eqqcolon` ≕ `\nless` ≮ `\ngtr` ≯ `\nleq` ≰ `\ngeq` ≱ `\nsim` ≁ `\ncong` ≇ `\nprec` ⊀ `\nsucc` ⊁ `\therefore` ∴ `\because` ∵ `\between` ≬ `\vartriangleleft` ⊲ `\vartriangleright` ⊳ `\trianglelefteq` ⊴ `\trianglerighteq` ⊵ `\multimap` ⊸ `\pitchfork` ⋔ `\backsim` ∽ `\eqcirc` ≖ `\circeq` ≗ `\bumpeq` ≏ `\Bumpeq` ≎ `\precsim` ≾ `\succsim` ≿ `\Subset` ⋐ `\Supset` ⋑ `\lessdot` ⋖ `\gtrdot` ⋗ `\doteqdot` ≑ `\fallingdotseq` ≒ `\risingdotseq` ≓ `\curlyeqprec` ⋞ `\curlyeqsucc` ⋟ `\preccurlyeq` ≼ `\succcurlyeq` ≽ `\leqq` ≦ `\geqq` ≧ `\lneqq` ≨ `\gneqq` ≩ `\backepsilon` ϶ `\lnsim` ⋦ `\gnsim` ⋧ `\subsetneqq` ⫋ `\supsetneqq` ⫌ `\thickapprox` ≈ `\thicksim` ∼ `\precnsim` ⋨ `\succnsim` ⋩ `\precneqq` ⪵ `\succneqq` ⪶ |
| strzałki | `\to` → `\rightarrow` → `\gets` ← `\leftarrow` ← `\leftrightarrow` ↔ `\Rightarrow` ⇒ `\Leftarrow` ⇐ `\Leftrightarrow` ⇔ `\implies` ⟹ `\impliedby` ⟸ `\iff` ⟺ `\mapsto` ↦ `\longmapsto` ⟼ `\longrightarrow` ⟶ `\longleftarrow` ⟵ `\longleftrightarrow` ⟷ `\Longrightarrow` ⟹ `\Longleftarrow` ⟸ `\Longleftrightarrow` ⟺ `\uparrow` ↑ `\downarrow` ↓ `\updownarrow` ↕ `\Uparrow` ⇑ `\Downarrow` ⇓ `\Updownarrow` ⇕ `\nearrow` ↗ `\searrow` ↘ `\swarrow` ↙ `\nwarrow` ↖ `\hookrightarrow` ↪ `\hookleftarrow` ↩ `\rightharpoonup` ⇀ `\rightharpoondown` ⇁ `\leftharpoonup` ↼ `\leftharpoondown` ↽ `\rightleftharpoons` ⇌ `\leftrightharpoons` ⇋ `\rightrightarrows` ⇉ `\leftleftarrows` ⇇ `\rightleftarrows` ⇄ `\leftrightarrows` ⇆ `\twoheadrightarrow` ↠ `\twoheadleftarrow` ↞ `\rightarrowtail` ↣ `\leftarrowtail` ↢ `\leadsto` ⇝ `\rightsquigarrow` ⇝ `\leftrightsquigarrow` ↭ `\nrightarrow` ↛ `\nleftarrow` ↚ `\nRightarrow` ⇏ `\nLeftarrow` ⇍ `\nleftrightarrow` ↮ `\nLeftrightarrow` ⇎ `\circlearrowleft` ↺ `\circlearrowright` ↻ `\curvearrowleft` ↶ `\curvearrowright` ↷ `\upharpoonleft` ↿ `\upharpoonright` ↾ `\downharpoonleft` ⇃ `\downharpoonright` ⇂ `\Lleftarrow` ⇚ `\Rrightarrow` ⇛ `\dashrightarrow` ⇢ `\dashleftarrow` ⇠ `\looparrowleft` ↫ `\looparrowright` ↬ `\Lsh` ↰ `\Rsh` ↱ `\upuparrows` ⇈ `\downdownarrows` ⇊ |
| operatory n-arne z granicami nad i pod znakiem | `\sum` ∑ `\prod` ∏ `\coprod` ∐ `\bigcup` ⋃ `\bigcap` ⋂ `\bigvee` ⋁ `\bigwedge` ⋀ `\bigoplus` ⨁ `\bigotimes` ⨂ `\bigodot` ⨀ `\biguplus` ⨄ `\bigsqcup` ⨆ |
| całki (granice domyślnie z boku) | `\int` ∫ `\iint` ∬ `\iiint` ∭ `\iiiint` ⨌ `\oint` ∮ `\oiint` ∯ `\oiiint` ∰ |
| znaki przestankowe | `\colon` : `\ldotp` . `\cdotp` ⋅ |
| ograniczniki otwierające | `\{` { `\lbrace` { `\lbrack` [ `\langle` ⟨ `\lfloor` ⌊ `\lceil` ⌈ `\lvert` \| `\lVert` ‖ `\ulcorner` ⌜ `\llcorner` ⌞ `\lgroup` ⟮ `\lmoustache` ⎰ |
| ograniczniki zamykające | `\}` } `\rbrace` } `\rbrack` ] `\rangle` ⟩ `\rfloor` ⌋ `\rceil` ⌉ `\rvert` \| `\rVert` ‖ `\urcorner` ⌝ `\lrcorner` ⌟ `\rgroup` ⟯ `\rmoustache` ⎱ |
| ograniczniki bez strony | `\vert` \| `\Vert` ‖ `\\|` ‖ `\backslash` \ |
| nazwy funkcji | `\Pr` `\arccos` `\arcsin` `\arctan` `\arg` `\cos` `\cosh` `\cot` `\coth` `\csc` `\deg` `\det` `\dim` `\exp` `\gcd` `\hom` `\inf` `\ker` `\lg` `\lim` `\liminf` `\limsup` `\ln` `\log` `\max` `\min` `\sec` `\sin` `\sinh` `\sup` `\tan` `\tanh` |
| odstępy | `\ ` `\!` `\,` `\:` `\;` `\>` `\enspace` `\medspace` `\negmedspace` `\negthickspace` `\negthinspace` `\qquad` `\quad` `\thickspace` `\thinspace` |
| kroje we wzorze | `\bm` `\boldsymbol` `\mathbb` `\mathbf` `\mathcal` `\mathfrak` `\mathit` `\mathnormal` `\mathrm` `\mathscr` `\mathsf` `\mathtt` |
| tekst | `\hbox` `\mbox` `\text` `\textbf` `\textit` `\textnormal` `\textrm` `\textsf` `\texttt` |
| akcenty i nakrycia | `\acute` `\bar` `\breve` `\check` `\dddot` `\ddot` `\dot` `\grave` `\hat` `\mathring` `\overbrace` `\overleftarrow` `\overleftrightarrow` `\overline` `\overrightarrow` `\tilde` `\underbrace` `\underleftarrow` `\underline` `\underrightarrow` `\vec` `\widehat` `\widetilde` |
| ograniczniki stałej wielkości | `\big` `\bigl` `\bigm` `\bigr` `\Big` `\Bigl` `\Bigm` `\Bigr` `\bigg` `\biggl` `\biggm` `\biggr` `\Bigg` `\Biggl` `\Biggm` `\Biggr` |
| przełączniki stylu | `\displaystyle` `\scriptscriptstyle` `\scriptstyle` `\textstyle` |
| przełączniki kroju | `\bf` `\cal` `\it` `\rm` `\sf` `\tt` |
| budowa wzoru | `\frac` `\dfrac` `\tfrac` `\binom` `\dbinom` `\tbinom` `\sqrt` `\left` `\middle` `\right` `\begin` `\end` `\\` `\operatorname` `\overset` `\underset` `\stackrel` `\prescript` `\phantom` `\hphantom` `\vphantom` `\boxed` `\bmod` `\pmod` `\limits` `\nolimits` `\cfrac` `\over` `\atop` `\choose` `\not` `\mod` `\xrightarrow` `\xleftarrow` `\mathord` `\mathop` `\mathbin` `\mathrel` `\color` `\textcolor` `\hline` `\cancel` `\cancelto` |
| skróty Wikipedii: zbiory liczbowe | `\N` ℕ `\Z` ℤ `\Q` ℚ `\R` ℝ `\C` ℂ `\natnums` ℕ `\reals` ℝ `\Reals` ℝ `\cnums` ℂ `\Complex` ℂ |
| skróty Wikipedii: symbole zwykłe | `\empty` ∅ `\infin` ∞ `\part` ∂ `\alef` ℵ `\alefsym` ℵ `\weierp` ℘ `\thetasym` ϑ `\clubs` ♣ `\spades` ♠ `\hearts` ♡ `\diamonds` ♢ `\sect` § |
| skróty Wikipedii: wielkie litery greckie o kształcie łacińskich | `\Alpha` Α `\Beta` Β `\Epsilon` Ε `\Zeta` Ζ `\Eta` Η `\Iota` Ι `\Kappa` Κ `\Mu` Μ `\Nu` Ν `\Omicron` Ο `\Rho` Ρ `\Tau` Τ `\Chi` Χ |
| skróty Wikipedii: kwantyfikator | `\exist` ∃ |
| skróty Wikipedii: działania | `\and` ∧ `\or` ∨ `\sdot` ⋅ `\bull` ∙ `\plusmn` ± |
| skróty Wikipedii: relacje i strzałki | `\isin` ∈ `\sub` ⊂ `\sube` ⊆ `\supe` ⊇ `\rarr` → `\larr` ← `\harr` ↔ `\lrarr` ↔ `\rArr` ⇒ `\lArr` ⇐ `\hArr` ⇔ `\lrArr` ⇔ `\Rarr` ⇒ `\Larr` ⇐ `\Harr` ⇔ `\Lrarr` ⇔ `\uarr` ↑ `\darr` ↓ `\uArr` ⇑ `\dArr` ⇓ `\Uarr` ⇑ `\Darr` ⇓ |
| skróty Wikipedii: ograniczniki | `\lang` ⟨ |
| skróty Wikipedii: ograniczniki zamykające | `\rang` ⟩ |
| skróty Wikipedii: nazwy funkcji | `\arccot` `\arccsc` `\arcsec` `\sgn` |
| skróty Wikipedii: kroje | `\Bbb` `\bold` |
| środowiska | `Bmatrix` `Vmatrix` `align` `align*` `alignat` `alignat*` `aligned` `array` `bmatrix` `cases` `gathered` `matrix` `pmatrix` `smallmatrix` `split` `vmatrix` |

<!-- lista: koniec -->
