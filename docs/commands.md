# Supported commands

<!-- Generated from the tables in the code by `go test ./formula -update`; do not edit. -->

The complete, closed list of commands and environments that `gomathgo` accepts. Anything else is
rejected with an error (`unknown-command` or `unknown-environment`). A test keeps this page
identical to the tables in the code, and every entry appears in the test corpus
(`testdata/corpus/`).

## LaTeX and amsmath

Accepted always.

| Group | Commands |
|---|---|
| lowercase Greek letters | `\alpha` α `\beta` β `\gamma` γ `\delta` δ `\epsilon` ϵ `\varepsilon` ε `\zeta` ζ `\eta` η `\theta` θ `\vartheta` ϑ `\iota` ι `\kappa` κ `\varkappa` ϰ `\lambda` λ `\mu` μ `\nu` ν `\xi` ξ `\omicron` ο `\pi` π `\varpi` ϖ `\rho` ρ `\varrho` ϱ `\sigma` σ `\varsigma` ς `\tau` τ `\upsilon` υ `\phi` ϕ `\varphi` φ `\chi` χ `\psi` ψ `\omega` ω `\digamma` ϝ |
| uppercase Greek letters | `\Gamma` Γ `\Delta` Δ `\Theta` Θ `\Lambda` Λ `\Xi` Ξ `\Pi` Π `\Sigma` Σ `\Upsilon` Υ `\Phi` Φ `\Psi` Ψ `\Omega` Ω |
| italic uppercase Greek letters | `\varGamma` 𝛤 `\varDelta` 𝛥 `\varTheta` 𝛩 `\varLambda` 𝛬 `\varXi` 𝛯 `\varPi` 𝛱 `\varSigma` 𝛴 `\varUpsilon` 𝛶 `\varPhi` 𝛷 `\varPsi` 𝛹 `\varOmega` 𝛺 |
| ordinary symbols | `\infty` ∞ `\emptyset` ∅ `\varnothing` ∅ `\partial` ∂ `\hbar` ℏ `\hslash` ℏ `\ell` ℓ `\Re` ℜ `\Im` ℑ `\wp` ℘ `\aleph` ℵ `\beth` ℶ `\gimel` ℷ `\daleth` ℸ `\imath` ı `\jmath` ȷ `\angle` ∠ `\measuredangle` ∡ `\sphericalangle` ∢ `\triangle` △ `\square` □ `\Box` □ `\blacksquare` ■ `\blacktriangle` ▲ `\lozenge` ◊ `\blacklozenge` ⧫ `\diamondsuit` ♢ `\heartsuit` ♡ `\clubsuit` ♣ `\spadesuit` ♠ `\top` ⊤ `\bot` ⊥ `\flat` ♭ `\natural` ♮ `\sharp` ♯ `\degree` ° `\checkmark` ✓ `\maltese` ✠ `\S` § `\P` ¶ `\pounds` £ `\copyright` © `\complement` ∁ `\eth` ð `\mho` ℧ `\Bbbk` 𝕜 `\Finv` Ⅎ `\Game` ⅁ `\bigstar` ★ `\Diamond` ◇ `\%` % `\$` $ `\#` # `\&` & `\_` _ |
| upright ordinary symbols | `\nabla` ∇ |
| ordinary symbols written as operators | `\forall` ∀ `\exists` ∃ `\nexists` ∄ `\neg` ¬ `\lnot` ¬ `\prime` ′ `\backprime` ‵ `\surd` √ `\ldots` … `\cdots` ⋯ `\vdots` ⋮ `\ddots` ⋱ `\dots` … `\dotsc` … `\dotsb` ⋯ `\dotsm` ⋯ `\dotsi` ⋯ `\dotso` … |
| binary operations | `\times` × `\div` ÷ `\cdot` ⋅ `\centerdot` ⋅ `\pm` ± `\mp` ∓ `\ast` ∗ `\star` ⋆ `\circ` ∘ `\bullet` ∙ `\cap` ∩ `\cup` ∪ `\sqcap` ⊓ `\sqcup` ⊔ `\vee` ∨ `\lor` ∨ `\wedge` ∧ `\land` ∧ `\setminus` ∖ `\smallsetminus` ∖ `\wr` ≀ `\diamond` ⋄ `\oplus` ⊕ `\ominus` ⊖ `\otimes` ⊗ `\oslash` ⊘ `\odot` ⊙ `\uplus` ⊎ `\amalg` ⨿ `\bigtriangleup` △ `\bigtriangledown` ▽ `\triangleleft` ◃ `\triangleright` ▹ `\dagger` † `\ddagger` ‡ `\ltimes` ⋉ `\rtimes` ⋊ `\boxplus` ⊞ `\boxminus` ⊟ `\boxtimes` ⊠ `\boxdot` ⊡ `\barwedge` ⊼ `\veebar` ⊻ `\dotplus` ∔ `\divideontimes` ⋇ `\circledast` ⊛ `\circledcirc` ⊚ `\circleddash` ⊝ `\intercal` ⊺ `\bigcirc` ◯ `\Cap` ⋒ `\Cup` ⋓ `\curlyvee` ⋎ `\curlywedge` ⋏ `\leftthreetimes` ⋋ `\rightthreetimes` ⋌ |
| relations | `\leq` ≤ `\le` ≤ `\geq` ≥ `\ge` ≥ `\neq` ≠ `\ne` ≠ `\equiv` ≡ `\sim` ∼ `\simeq` ≃ `\approx` ≈ `\cong` ≅ `\propto` ∝ `\varpropto` ∝ `\ll` ≪ `\gg` ≫ `\lll` ⋘ `\ggg` ⋙ `\prec` ≺ `\succ` ≻ `\preceq` ⪯ `\succeq` ⪰ `\subset` ⊂ `\supset` ⊃ `\subseteq` ⊆ `\supseteq` ⊇ `\nsubseteq` ⊈ `\nsupseteq` ⊉ `\subsetneq` ⊊ `\supsetneq` ⊋ `\subseteqq` ⫅ `\supseteqq` ⫆ `\sqsubset` ⊏ `\sqsupset` ⊐ `\sqsubseteq` ⊑ `\sqsupseteq` ⊒ `\in` ∈ `\ni` ∋ `\owns` ∋ `\notin` ∉ `\mid` ∣ `\nmid` ∤ `\parallel` ∥ `\nparallel` ∦ `\perp` ⊥ `\vdash` ⊢ `\dashv` ⊣ `\models` ⊨ `\vDash` ⊨ `\Vdash` ⊩ `\Vvdash` ⊪ `\nvdash` ⊬ `\nvDash` ⊭ `\asymp` ≍ `\doteq` ≐ `\bowtie` ⋈ `\smile` ⌣ `\frown` ⌢ `\leqslant` ⩽ `\geqslant` ⩾ `\lesssim` ≲ `\gtrsim` ≳ `\lessapprox` ⪅ `\gtrapprox` ⪆ `\lessgtr` ≶ `\gtrless` ≷ `\lesseqgtr` ⋚ `\gtreqless` ⋛ `\approxeq` ≊ `\triangleq` ≜ `\coloneqq` ≔ `\eqqcolon` ≕ `\nless` ≮ `\ngtr` ≯ `\nleq` ≰ `\ngeq` ≱ `\nsim` ≁ `\ncong` ≇ `\nprec` ⊀ `\nsucc` ⊁ `\therefore` ∴ `\because` ∵ `\between` ≬ `\vartriangleleft` ⊲ `\vartriangleright` ⊳ `\trianglelefteq` ⊴ `\trianglerighteq` ⊵ `\multimap` ⊸ `\pitchfork` ⋔ `\backsim` ∽ `\eqcirc` ≖ `\circeq` ≗ `\bumpeq` ≏ `\Bumpeq` ≎ `\precsim` ≾ `\succsim` ≿ `\Subset` ⋐ `\Supset` ⋑ `\lessdot` ⋖ `\gtrdot` ⋗ `\doteqdot` ≑ `\fallingdotseq` ≒ `\risingdotseq` ≓ `\curlyeqprec` ⋞ `\curlyeqsucc` ⋟ `\preccurlyeq` ≼ `\succcurlyeq` ≽ `\leqq` ≦ `\geqq` ≧ `\lneqq` ≨ `\gneqq` ≩ `\backepsilon` ϶ `\lnsim` ⋦ `\gnsim` ⋧ `\subsetneqq` ⫋ `\supsetneqq` ⫌ `\thickapprox` ≈ `\thicksim` ∼ `\precnsim` ⋨ `\succnsim` ⋩ `\precneqq` ⪵ `\succneqq` ⪶ |
| arrows | `\to` → `\rightarrow` → `\gets` ← `\leftarrow` ← `\leftrightarrow` ↔ `\Rightarrow` ⇒ `\Leftarrow` ⇐ `\Leftrightarrow` ⇔ `\implies` ⟹ `\impliedby` ⟸ `\iff` ⟺ `\mapsto` ↦ `\longmapsto` ⟼ `\longrightarrow` ⟶ `\longleftarrow` ⟵ `\longleftrightarrow` ⟷ `\Longrightarrow` ⟹ `\Longleftarrow` ⟸ `\Longleftrightarrow` ⟺ `\uparrow` ↑ `\downarrow` ↓ `\updownarrow` ↕ `\Uparrow` ⇑ `\Downarrow` ⇓ `\Updownarrow` ⇕ `\nearrow` ↗ `\searrow` ↘ `\swarrow` ↙ `\nwarrow` ↖ `\hookrightarrow` ↪ `\hookleftarrow` ↩ `\rightharpoonup` ⇀ `\rightharpoondown` ⇁ `\leftharpoonup` ↼ `\leftharpoondown` ↽ `\rightleftharpoons` ⇌ `\leftrightharpoons` ⇋ `\rightrightarrows` ⇉ `\leftleftarrows` ⇇ `\rightleftarrows` ⇄ `\leftrightarrows` ⇆ `\twoheadrightarrow` ↠ `\twoheadleftarrow` ↞ `\rightarrowtail` ↣ `\leftarrowtail` ↢ `\leadsto` ⇝ `\rightsquigarrow` ⇝ `\leftrightsquigarrow` ↭ `\nrightarrow` ↛ `\nleftarrow` ↚ `\nRightarrow` ⇏ `\nLeftarrow` ⇍ `\nleftrightarrow` ↮ `\nLeftrightarrow` ⇎ `\circlearrowleft` ↺ `\circlearrowright` ↻ `\curvearrowleft` ↶ `\curvearrowright` ↷ `\upharpoonleft` ↿ `\upharpoonright` ↾ `\downharpoonleft` ⇃ `\downharpoonright` ⇂ `\Lleftarrow` ⇚ `\Rrightarrow` ⇛ `\dashrightarrow` ⇢ `\dashleftarrow` ⇠ `\looparrowleft` ↫ `\looparrowright` ↬ `\Lsh` ↰ `\Rsh` ↱ `\upuparrows` ⇈ `\downdownarrows` ⇊ |
| large operators with limits above and below | `\sum` ∑ `\prod` ∏ `\coprod` ∐ `\bigcup` ⋃ `\bigcap` ⋂ `\bigvee` ⋁ `\bigwedge` ⋀ `\bigoplus` ⨁ `\bigotimes` ⨂ `\bigodot` ⨀ `\biguplus` ⨄ `\bigsqcup` ⨆ |
| integrals (limits at the side by default) | `\int` ∫ `\iint` ∬ `\iiint` ∭ `\iiiint` ⨌ `\oint` ∮ `\oiint` ∯ `\oiiint` ∰ |
| punctuation | `\colon` : `\ldotp` . `\cdotp` ⋅ |
| opening delimiters | `\{` { `\lbrace` { `\lbrack` [ `\langle` ⟨ `\lfloor` ⌊ `\lceil` ⌈ `\lvert` \| `\lVert` ‖ `\ulcorner` ⌜ `\llcorner` ⌞ `\lgroup` ⟮ `\lmoustache` ⎰ |
| closing delimiters | `\}` } `\rbrace` } `\rbrack` ] `\rangle` ⟩ `\rfloor` ⌋ `\rceil` ⌉ `\rvert` \| `\rVert` ‖ `\urcorner` ⌝ `\lrcorner` ⌟ `\rgroup` ⟯ `\rmoustache` ⎱ |
| delimiters without a side | `\vert` \| `\Vert` ‖ `\\|` ‖ `\backslash` \ |
| function names | `\Pr` `\arccos` `\arcsin` `\arctan` `\arg` `\cos` `\cosh` `\cot` `\coth` `\csc` `\deg` `\det` `\dim` `\exp` `\gcd` `\hom` `\inf` `\ker` `\lg` `\lim` `\liminf` `\limsup` `\ln` `\log` `\max` `\min` `\sec` `\sin` `\sinh` `\sup` `\tan` `\tanh` |
| spaces | `\ ` `\!` `\,` `\:` `\;` `\>` `\enspace` `\medspace` `\negmedspace` `\negthickspace` `\negthinspace` `\qquad` `\quad` `\thickspace` `\thinspace` |
| math alphabets | `\bm` `\boldsymbol` `\mathbb` `\mathbf` `\mathcal` `\mathfrak` `\mathit` `\mathnormal` `\mathrm` `\mathscr` `\mathsf` `\mathtt` |
| text | `\hbox` `\mbox` `\text` `\textbf` `\textit` `\textnormal` `\textrm` `\textsf` `\texttt` |
| accents and covers | `\acute` `\bar` `\breve` `\check` `\dddot` `\ddot` `\dot` `\grave` `\hat` `\mathring` `\overbrace` `\overleftarrow` `\overleftrightarrow` `\overline` `\overrightarrow` `\tilde` `\underbrace` `\underleftarrow` `\underline` `\underrightarrow` `\vec` `\widehat` `\widetilde` |
| delimiters of fixed size | `\big` `\bigl` `\bigm` `\bigr` `\Big` `\Bigl` `\Bigm` `\Bigr` `\bigg` `\biggl` `\biggm` `\biggr` `\Bigg` `\Biggl` `\Biggm` `\Biggr` |
| style switches | `\displaystyle` `\scriptscriptstyle` `\scriptstyle` `\textstyle` |
| font switches | `\bf` `\cal` `\it` `\rm` `\sf` `\tt` |
| structure | `\frac` `\dfrac` `\tfrac` `\binom` `\dbinom` `\tbinom` `\sqrt` `\left` `\middle` `\right` `\begin` `\end` `\\` `\operatorname` `\overset` `\underset` `\stackrel` `\prescript` `\phantom` `\hphantom` `\vphantom` `\boxed` `\bmod` `\pmod` `\limits` `\nolimits` `\cfrac` `\over` `\atop` `\choose` `\not` `\mod` `\xrightarrow` `\xleftarrow` `\mathord` `\mathop` `\mathbin` `\mathrel` `\color` `\textcolor` `\hline` `\cancel` `\cancelto` |

## Wikipedia shortcuts

Commands of Wikipedia's formula syntax that are not LaTeX. Accepted by default, rejected with
`formula.Options{Strict: true}`.

| Group | Commands |
|---|---|
| number sets | `\N` ℕ `\Z` ℤ `\Q` ℚ `\R` ℝ `\C` ℂ `\natnums` ℕ `\reals` ℝ `\Reals` ℝ `\cnums` ℂ `\Complex` ℂ |
| ordinary symbols | `\empty` ∅ `\infin` ∞ `\part` ∂ `\alef` ℵ `\alefsym` ℵ `\weierp` ℘ `\thetasym` ϑ `\clubs` ♣ `\spades` ♠ `\hearts` ♡ `\diamonds` ♢ `\sect` § |
| uppercase Greek letters shaped like Latin ones | `\Alpha` Α `\Beta` Β `\Epsilon` Ε `\Zeta` Ζ `\Eta` Η `\Iota` Ι `\Kappa` Κ `\Mu` Μ `\Nu` Ν `\Omicron` Ο `\Rho` Ρ `\Tau` Τ `\Chi` Χ |
| quantifier | `\exist` ∃ |
| operations | `\and` ∧ `\or` ∨ `\sdot` ⋅ `\bull` ∙ `\plusmn` ± |
| relations and arrows | `\isin` ∈ `\sub` ⊂ `\sube` ⊆ `\supe` ⊇ `\rarr` → `\larr` ← `\harr` ↔ `\lrarr` ↔ `\rArr` ⇒ `\lArr` ⇐ `\hArr` ⇔ `\lrArr` ⇔ `\Rarr` ⇒ `\Larr` ⇐ `\Harr` ⇔ `\Lrarr` ⇔ `\uarr` ↑ `\darr` ↓ `\uArr` ⇑ `\dArr` ⇓ `\Uarr` ⇑ `\Darr` ⇓ |
| delimiters | `\lang` ⟨ |
| closing delimiters | `\rang` ⟩ |
| function names | `\arccot` `\arccsc` `\arcsec` `\sgn` |
| alphabets | `\Bbb` `\bold` |

## Environments

`Bmatrix`, `Vmatrix`, `align`, `align*`, `alignat`, `alignat*`, `aligned`, `array`, `bmatrix`, `cases`, `gathered`, `matrix`, `pmatrix`, `smallmatrix`, `split`, `vmatrix`
