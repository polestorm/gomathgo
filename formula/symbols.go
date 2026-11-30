package formula

import "strings"

// Klasy atomów jak w TeX-u (The TeXbook, rozdział 17). cNone oznacza „nie atom” (odstęp, początek
// listy).
type class uint8

const (
	cNone class = iota
	cOrd
	cOp
	cBin
	cRel
	cOpen
	cClose
	cPunct
	cInner
)

const (
	fIdent   uint8 = 1 << iota // zapis jako <mi>, nie <mo>
	fUpright                   // <mi mathvariant="normal">: znak, który przeglądarka sama by pochyliła
	fLimits                    // operator n-arny: indeksy domyślnie nad i pod znakiem
)

type symbol struct {
	text  string
	class class
	flags uint8
}

// Tabela „polecenie → znak Unicode” ułożona z dokumentacji LaTeX i amsmath oraz tablic Unicode
// (docs/provenance.md). Zapis: pary „nazwa znak”.
var symbols = map[string]symbol{}

// symbolOf odwraca tabelę dla znaków spoza ASCII wpisanych wprost; przy powtórzeniu znaku wygrywa
// pierwsze polecenie z listy.
var symbolOf = map[rune]symbol{}

// symbolNames trzyma nazwy w kolejności definicji, pogrupowane; z nich powstaje lista
// w requirements/commands.md.
var symbolGroups []symbolGroup

type symbolGroup struct {
	title string
	names []string
}

func define(title string, cl class, flags uint8, spec string) {
	f := strings.Fields(spec)
	g := symbolGroup{title: title}
	for i := 0; i+1 < len(f); i += 2 {
		s := symbol{text: f[i+1], class: cl, flags: flags}
		if _, dup := symbols[f[i]]; dup {
			panic("formula: symbol defined twice: " + f[i])
		}
		symbols[f[i]] = s
		g.names = append(g.names, f[i])
		r := []rune(f[i+1])
		if len(r) == 1 && r[0] >= 0x80 {
			if _, ok := symbolOf[r[0]]; !ok {
				symbolOf[r[0]] = s
			}
		}
	}
	symbolGroups = append(symbolGroups, g)
}

// Skróty Wikipedii: polecenia, które definiuje jej program do wzorów, a których LaTeX nie ma
// (Help:Displaying a formula). Przyjmujemy je domyślnie, bo tak pisze wielu autorów; Options.Strict
// je wyłącza (ADR 0005). Tabele są osobne, żeby tryb ścisły znał dokładnie LaTeX i amsmath.
var (
	wikiSymbols = map[string]symbol{}
	wikiGroups  []symbolGroup
	// wikiFunctions: nazwy funkcji; indeksy zawsze z boku.
	wikiFunctions = map[string]bool{"sgn": true, "arccot": true, "arcsec": true, "arccsc": true}
	// wikiVariants: kroje.
	wikiVariants = map[string]variant{"bold": vBold, "Bbb": vDouble}
	// wikiDelimiters: ograniczniki po \left, \right i \big.
	wikiDelimiters = map[string]string{"lang": "⟨", "rang": "⟩"}
)

func defineWiki(title string, cl class, flags uint8, spec string) {
	f := strings.Fields(spec)
	g := symbolGroup{title: title}
	for i := 0; i+1 < len(f); i += 2 {
		if _, dup := symbols[f[i]]; dup {
			panic("formula: Wikipedia shortcut shadows a LaTeX command: " + f[i])
		}
		if _, dup := wikiSymbols[f[i]]; dup {
			panic("formula: symbol defined twice: " + f[i])
		}
		wikiSymbols[f[i]] = symbol{text: f[i+1], class: cl, flags: flags}
		g.names = append(g.names, f[i])
	}
	wikiGroups = append(wikiGroups, g)
}

// isWiki mówi, czy polecenie jest skrótem Wikipedii (w dowolnej z tabel).
func isWiki(name string) bool {
	_, s := wikiSymbols[name]
	_, v := wikiVariants[name]
	_, d := wikiDelimiters[name]
	return s || v || d || wikiFunctions[name]
}

func init() {
	defineWiki("skróty Wikipedii: zbiory liczbowe", cOrd, fIdent, `
		N ℕ Z ℤ Q ℚ R ℝ C ℂ natnums ℕ reals ℝ Reals ℝ cnums ℂ Complex ℂ`)
	defineWiki("skróty Wikipedii: symbole zwykłe", cOrd, fIdent, `
		empty ∅ infin ∞ part ∂ alef ℵ alefsym ℵ weierp ℘ thetasym ϑ clubs ♣ spades ♠
		hearts ♡ diamonds ♢ sect §`)
	defineWiki("skróty Wikipedii: wielkie litery greckie o kształcie łacińskich", cOrd, fIdent|fUpright, `
		Alpha Α Beta Β Epsilon Ε Zeta Ζ Eta Η Iota Ι Kappa Κ Mu Μ Nu Ν Omicron Ο Rho Ρ
		Tau Τ Chi Χ`)
	defineWiki("skróty Wikipedii: kwantyfikator", cOrd, 0, `
		exist ∃`)
	defineWiki("skróty Wikipedii: działania", cBin, 0, `
		and ∧ or ∨ sdot ⋅ bull ∙ plusmn ±`)
	defineWiki("skróty Wikipedii: relacje i strzałki", cRel, 0, `
		isin ∈ sub ⊂ sube ⊆ supe ⊇ rarr → larr ← harr ↔ lrarr ↔ rArr ⇒ lArr ⇐ hArr ⇔ lrArr ⇔
		Rarr ⇒ Larr ⇐ Harr ⇔ Lrarr ⇔ uarr ↑ darr ↓ uArr ⇑ dArr ⇓ Uarr ⇑ Darr ⇓`)
	defineWiki("skróty Wikipedii: ograniczniki", cOpen, 0, `
		lang ⟨`)
	defineWiki("skróty Wikipedii: ograniczniki zamykające", cClose, 0, `
		rang ⟩`)

	define("małe litery greckie", cOrd, fIdent, `
		alpha α beta β gamma γ delta δ epsilon ϵ varepsilon ε zeta ζ eta η theta θ vartheta ϑ
		iota ι kappa κ varkappa ϰ lambda λ mu μ nu ν xi ξ omicron ο pi π varpi ϖ rho ρ varrho ϱ
		sigma σ varsigma ς tau τ upsilon υ phi ϕ varphi φ chi χ psi ψ omega ω digamma ϝ`)
	define("wielkie litery greckie", cOrd, fIdent|fUpright, `
		Gamma Γ Delta Δ Theta Θ Lambda Λ Xi Ξ Pi Π Sigma Σ Upsilon Υ Phi Φ Psi Ψ Omega Ω`)
	define("wielkie litery greckie pisane kursywą", cOrd, fIdent, `
		varGamma 𝛤 varDelta 𝛥 varTheta 𝛩 varLambda 𝛬 varXi 𝛯 varPi 𝛱 varSigma 𝛴
		varUpsilon 𝛶 varPhi 𝛷 varPsi 𝛹 varOmega 𝛺`)
	define("symbole zwykłe", cOrd, fIdent, `
		infty ∞ emptyset ∅ varnothing ∅ partial ∂ hbar ℏ hslash ℏ ell ℓ Re ℜ Im ℑ wp ℘
		aleph ℵ beth ℶ gimel ℷ daleth ℸ imath ı jmath ȷ angle ∠ measuredangle ∡ sphericalangle ∢
		triangle △ square □ Box □ blacksquare ■ blacktriangle ▲ lozenge ◊ blacklozenge ⧫
		diamondsuit ♢ heartsuit ♡ clubsuit ♣ spadesuit ♠ top ⊤ bot ⊥ flat ♭ natural ♮ sharp ♯
		degree ° checkmark ✓ maltese ✠ S § P ¶ pounds £ copyright © complement ∁ eth ð mho ℧
		Bbbk 𝕜 Finv Ⅎ Game ⅁ bigstar ★ Diamond ◇ % % $ $ # # & & _ _`)
	define("symbole zwykłe pisane prosto", cOrd, fIdent|fUpright, `
		nabla ∇`)
	define("symbole zwykłe zapisywane jako operator", cOrd, 0, `
		forall ∀ exists ∃ nexists ∄ neg ¬ lnot ¬ prime ′ backprime ‵ surd √
		ldots … cdots ⋯ vdots ⋮ ddots ⋱ dots … dotsc … dotsb ⋯ dotsm ⋯ dotsi ⋯ dotso …`)
	define("działania dwuargumentowe", cBin, 0, `
		times × div ÷ cdot ⋅ centerdot ⋅ pm ± mp ∓ ast ∗ star ⋆ circ ∘ bullet ∙ cap ∩ cup ∪
		sqcap ⊓ sqcup ⊔ vee ∨ lor ∨ wedge ∧ land ∧ setminus ∖ smallsetminus ∖ wr ≀ diamond ⋄
		oplus ⊕ ominus ⊖ otimes ⊗ oslash ⊘ odot ⊙ uplus ⊎ amalg ⨿ bigtriangleup △
		bigtriangledown ▽ triangleleft ◃ triangleright ▹ dagger † ddagger ‡ ltimes ⋉ rtimes ⋊
		boxplus ⊞ boxminus ⊟ boxtimes ⊠ boxdot ⊡ barwedge ⊼ veebar ⊻ dotplus ∔
		divideontimes ⋇ circledast ⊛ circledcirc ⊚ circleddash ⊝ intercal ⊺ bigcirc ◯
		Cap ⋒ Cup ⋓ curlyvee ⋎ curlywedge ⋏ leftthreetimes ⋋ rightthreetimes ⋌`)
	define("relacje", cRel, 0, `
		leq ≤ le ≤ geq ≥ ge ≥ neq ≠ ne ≠ equiv ≡ sim ∼ simeq ≃ approx ≈ cong ≅ propto ∝
		varpropto ∝ ll ≪ gg ≫ lll ⋘ ggg ⋙ prec ≺ succ ≻ preceq ⪯ succeq ⪰ subset ⊂ supset ⊃
		subseteq ⊆ supseteq ⊇ nsubseteq ⊈ nsupseteq ⊉ subsetneq ⊊ supsetneq ⊋ subseteqq ⫅
		supseteqq ⫆ sqsubset ⊏ sqsupset ⊐ sqsubseteq ⊑ sqsupseteq ⊒ in ∈ ni ∋ owns ∋ notin ∉
		mid ∣ nmid ∤ parallel ∥ nparallel ∦ perp ⊥ vdash ⊢ dashv ⊣ models ⊨ vDash ⊨ Vdash ⊩
		Vvdash ⊪ nvdash ⊬ nvDash ⊭ asymp ≍ doteq ≐ bowtie ⋈ smile ⌣ frown ⌢ leqslant ⩽
		geqslant ⩾ lesssim ≲ gtrsim ≳ lessapprox ⪅ gtrapprox ⪆ lessgtr ≶ gtrless ≷ lesseqgtr ⋚ gtreqless ⋛ approxeq ≊
		triangleq ≜ coloneqq ≔ eqqcolon ≕ nless ≮ ngtr ≯ nleq ≰ ngeq ≱ nsim ≁ ncong ≇
		nprec ⊀ nsucc ⊁ therefore ∴ because ∵ between ≬ vartriangleleft ⊲ vartriangleright ⊳
		trianglelefteq ⊴ trianglerighteq ⊵ multimap ⊸ pitchfork ⋔ backsim ∽ eqcirc ≖
		circeq ≗ bumpeq ≏ Bumpeq ≎ precsim ≾ succsim ≿ Subset ⋐ Supset ⋑ lessdot ⋖ gtrdot ⋗
		doteqdot ≑ fallingdotseq ≒ risingdotseq ≓ curlyeqprec ⋞ curlyeqsucc ⋟ preccurlyeq ≼
		succcurlyeq ≽ leqq ≦ geqq ≧ lneqq ≨ gneqq ≩ backepsilon ϶ lnsim ⋦ gnsim ⋧
		subsetneqq ⫋ supsetneqq ⫌ thickapprox ≈ thicksim ∼
		precnsim ⋨ succnsim ⋩ precneqq ⪵ succneqq ⪶`)
	define("strzałki", cRel, 0, `
		to → rightarrow → gets ← leftarrow ← leftrightarrow ↔ Rightarrow ⇒ Leftarrow ⇐
		Leftrightarrow ⇔ implies ⟹ impliedby ⟸ iff ⟺ mapsto ↦ longmapsto ⟼ longrightarrow ⟶
		longleftarrow ⟵ longleftrightarrow ⟷ Longrightarrow ⟹ Longleftarrow ⟸
		Longleftrightarrow ⟺ uparrow ↑ downarrow ↓ updownarrow ↕ Uparrow ⇑ Downarrow ⇓
		Updownarrow ⇕ nearrow ↗ searrow ↘ swarrow ↙ nwarrow ↖ hookrightarrow ↪
		hookleftarrow ↩ rightharpoonup ⇀ rightharpoondown ⇁ leftharpoonup ↼ leftharpoondown ↽
		rightleftharpoons ⇌ leftrightharpoons ⇋ rightrightarrows ⇉ leftleftarrows ⇇
		rightleftarrows ⇄ leftrightarrows ⇆ twoheadrightarrow ↠ twoheadleftarrow ↞
		rightarrowtail ↣ leftarrowtail ↢ leadsto ⇝ rightsquigarrow ⇝ leftrightsquigarrow ↭
		nrightarrow ↛ nleftarrow ↚ nRightarrow ⇏ nLeftarrow ⇍ nleftrightarrow ↮
		nLeftrightarrow ⇎ circlearrowleft ↺ circlearrowright ↻ curvearrowleft ↶
		curvearrowright ↷ upharpoonleft ↿ upharpoonright ↾ downharpoonleft ⇃
		downharpoonright ⇂ Lleftarrow ⇚ Rrightarrow ⇛ dashrightarrow ⇢ dashleftarrow ⇠
		looparrowleft ↫ looparrowright ↬ Lsh ↰ Rsh ↱ upuparrows ⇈ downdownarrows ⇊`)
	define("operatory n-arne z granicami nad i pod znakiem", cOp, fLimits, `
		sum ∑ prod ∏ coprod ∐ bigcup ⋃ bigcap ⋂ bigvee ⋁ bigwedge ⋀ bigoplus ⨁ bigotimes ⨂
		bigodot ⨀ biguplus ⨄ bigsqcup ⨆`)
	define("całki (granice domyślnie z boku)", cOp, 0, `
		int ∫ iint ∬ iiint ∭ iiiint ⨌ oint ∮ oiint ∯ oiiint ∰`)
	define("znaki przestankowe", cPunct, 0, `
		colon : ldotp . cdotp ⋅`)
	define("ograniczniki otwierające", cOpen, 0, `
		{ { lbrace { lbrack [ langle ⟨ lfloor ⌊ lceil ⌈ lvert | lVert ‖ ulcorner ⌜ llcorner ⌞
		lgroup ⟮ lmoustache ⎰`)
	define("ograniczniki zamykające", cClose, 0, `
		} } rbrace } rbrack ] rangle ⟩ rfloor ⌋ rceil ⌉ rvert | rVert ‖ urcorner ⌝ lrcorner ⌟
		rgroup ⟯ rmoustache ⎱`)
	define("ograniczniki bez strony", cOrd, 0, `
		vert | Vert ‖ | ‖ backslash \`)
}

// asciiSymbols: znaki ASCII o stałym znaczeniu. Litery i cyfry obsługuje parser.
var asciiSymbols = map[rune]symbol{
	'+': {"+", cBin, 0},
	'-': {"−", cBin, 0},
	'*': {"∗", cBin, 0},
	'/': {"/", cOrd, 0},
	'=': {"=", cRel, 0},
	'<': {"<", cRel, 0},
	'>': {">", cRel, 0},
	':': {":", cRel, 0},
	',': {",", cPunct, 0},
	';': {";", cPunct, 0},
	'.': {".", cOrd, 0},
	'!': {"!", cOrd, 0},
	'?': {"?", cOrd, 0},
	'(': {"(", cOpen, 0},
	'[': {"[", cOpen, 0},
	')': {")", cClose, 0},
	']': {"]", cClose, 0},
	'|': {"|", cOrd, 0},
	'@': {"@", cOrd, fIdent},
}

// delimiters: co może stać po \left, \middle, \right i poleceniach \big. Pusty napis to „.”.
var charDelimiters = map[rune]string{
	'(': "(", ')': ")", '[': "[", ']': "]", '|': "|", '/': "/", '.': "", '<': "⟨", '>': "⟩",
}

var commandDelimiters = map[string]string{
	"{": "{", "}": "}", "lbrace": "{", "rbrace": "}", "lbrack": "[", "rbrack": "]",
	"vert": "|", "Vert": "‖", "|": "‖", "lvert": "|", "rvert": "|", "lVert": "‖", "rVert": "‖",
	"langle": "⟨", "rangle": "⟩", "lfloor": "⌊", "rfloor": "⌋", "lceil": "⌈", "rceil": "⌉",
	"lgroup": "⟮", "rgroup": "⟯", "lmoustache": "⎰", "rmoustache": "⎱",
	"ulcorner": "⌜", "urcorner": "⌝", "llcorner": "⌞", "lrcorner": "⌟",
	"backslash": `\`, "uparrow": "↑", "downarrow": "↓", "updownarrow": "↕",
	"Uparrow": "⇑", "Downarrow": "⇓", "Updownarrow": "⇕",
}

// fences: ograniczniki, które słownik operatorów MathML Core zna w postaci prefix i postfix jako
// rozciągane, symetryczne i bez odstępów; pozostałym wszystko to podajemy atrybutami.
func isFence(s string) bool {
	switch s {
	case "(", ")", "[", "]", "{", "}", "|", "‖", "⟨", "⟩", "⌊", "⌋", "⌈", "⌉":
		return true
	}
	return false
}

// functions: nazwy funkcji; true oznacza indeksy nad i pod nazwą we wzorze wystawionym.
var functions = map[string]bool{
	"arccos": false, "arcsin": false, "arctan": false, "arg": false, "cos": false, "cosh": false,
	"cot": false, "coth": false, "csc": false, "deg": false, "dim": false, "exp": false,
	"hom": false, "ker": false, "lg": false, "ln": false, "log": false, "sec": false,
	"sin": false, "sinh": false, "tan": false, "tanh": false,
	"det": true, "gcd": true, "inf": true, "lim": true, "liminf": true, "limsup": true,
	"max": true, "min": true, "Pr": true, "sup": true,
}

var functionText = map[string]string{"liminf": "lim inf", "limsup": "lim sup"}

type accent struct {
	mark     string
	under    bool
	stretchy bool
	brace    bool // indeksy przy całości idą nad i pod, jak przy \overbrace
	plain    bool // zwykły dopisek (bez accent="true"): znak mniejszy, z odstępem od podstawy
	rule     bool // kreska nad wzorem rysowana obramowaniem, nie znakiem
}

// accents: znak i sposób zapisu każdego akcentu dobrane doświadczalnie tak, żeby wyglądał poprawnie
// w Chrome i w WebKit (docs/adr/0007-accents.md; tam też uzasadnienie ze specyfikacji i z tabeli MATH
// czcionki). Oba silniki kładą akcent inaczej: Chrome zakłada,
// że znak jest narysowany wysoko w swoim polu (jak ˆ, ˜, ˉ), a WebKit kładzie pole znaku nad literą,
// chyba że znak jest rozciągany. Dlatego akcenty daszkowe są rozciągane, kropki to zwykłe kropki,
// a strzałka i kółko są zwykłym dopiskiem.
var accents = map[string]accent{
	"hat": {mark: "ˆ", stretchy: true}, "widehat": {mark: "\u0302", stretchy: true},
	"tilde": {mark: "˜", stretchy: true}, "widetilde": {mark: "~", stretchy: true},
	"bar": {mark: "ˉ", stretchy: true}, "overline": {rule: true},
	"underline": {mark: "_", under: true, stretchy: true},
	"vec":       {mark: "→", plain: true}, "dot": {mark: "."}, "ddot": {mark: ".."}, "dddot": {mark: "..."},
	"check": {mark: "ˇ", stretchy: true}, "breve": {mark: "˘", stretchy: true}, "acute": {mark: "´"}, "grave": {mark: "`"},
	"mathring": {mark: "∘", plain: true},
	// U+20D7: jedyna strzałka w prawo, którą Chrome rozciąga czcionką STIX Two Math (ADR 0008)
	"overrightarrow":     {mark: "\u20d7", stretchy: true},
	"overleftarrow":      {mark: "←", stretchy: true},
	"overleftrightarrow": {mark: "↔", stretchy: true},
	"underrightarrow":    {mark: "→", under: true, stretchy: true},
	"underleftarrow":     {mark: "←", under: true, stretchy: true},
	"overbrace":          {mark: "⏞", stretchy: true, brace: true},
	"underbrace":         {mark: "⏟", under: true, stretchy: true, brace: true},
}

// spaces: polecenia odstępów i ich szerokość; "nbsp" to spacja wyrazowa.
var spaces = map[string]string{
	",": "0.1667em", "thinspace": "0.1667em",
	":": "0.2222em", ">": "0.2222em", "medspace": "0.2222em",
	";": "0.2778em", "thickspace": "0.2778em",
	"!": "-0.1667em", "negthinspace": "-0.1667em",
	"negmedspace": "-0.2222em", "negthickspace": "-0.2778em",
	"enspace": "0.5em", "quad": "1em", "qquad": "2em",
	" ": "nbsp",
}

// bigSizes: wysokość ogranicznika stałej wielkości. Wartości z plain TeX (8,5, 11,5, 14,5
// i 17,5 pt połowy wysokości przy 10 pt).
var bigSizes = map[string]string{"big": "1.2em", "Big": "1.8em", "bigg": "2.4em", "Bigg": "3em"}

type environment struct {
	open, close string
	align       string // wyrównanie kolumn, powtarzane cyklicznie
	maxCols     int    // 0: bez ograniczenia
	display     bool   // komórki w stylu wystawionym
	pairs       bool   // kolumny parami (prawa, lewa) bez odstępu w parze
	small       bool   // całość w stylu indeksu (smallmatrix)
	count       bool   // po nazwie stoi argument z liczbą par kolumn (alignat)
}

var environments = map[string]environment{
	"matrix":   {align: "c"},
	"pmatrix":  {open: "(", close: ")", align: "c"},
	"bmatrix":  {open: "[", close: "]", align: "c"},
	"Bmatrix":  {open: "{", close: "}", align: "c"},
	"vmatrix":  {open: "|", close: "|", align: "c"},
	"Vmatrix":  {open: "‖", close: "‖", align: "c"},
	"cases":    {open: "{", align: "l", maxCols: 2},
	"aligned":  {align: "rl", display: true, pairs: true},
	"split":    {align: "rl", display: true, pairs: true},
	"gathered": {align: "c", maxCols: 1, display: true},
	"array":    {},
	// Środowiska amsmath najwyższego poziomu. Numeracji równań nie ma, więc odmiana z gwiazdką
	// daje to samo.
	"align":       {align: "rl", display: true, pairs: true},
	"align*":      {align: "rl", display: true, pairs: true},
	"alignat":     {align: "rl", display: true, pairs: true, count: true},
	"alignat*":    {align: "rl", display: true, pairs: true, count: true},
	"smallmatrix": {align: "c", small: true},
}

// colors: nazwy kolorów pakietu xcolor (zestaw podstawowy, małymi literami) i te z zestawu
// dvipsnames (wielką literą), które mają odpowiednik w zestawie podstawowym albo wystąpiły w korpusie
// publicznym. Wartość trafia do atrybutu mathcolor; lista jest zamknięta, więc żadna wartość atrybutu
// nie pochodzi z wejścia. Zestaw podstawowy: definicje rgb z dokumentacji xcolor; dvipsnames:
// definicje cmyk z pliku dvipsnam.def (pakiet graphics) przeliczone tak, jak robi to xcolor:
// r = 1 − min(1, c + k), tak samo g i b (sprawdzone ze źródłami 2026-11-30, ADR 0006).
var colors = map[string]string{
	"black": "#000000", "white": "#ffffff", "red": "#ff0000", "green": "#00ff00", "blue": "#0000ff",
	"cyan": "#00ffff", "magenta": "#ff00ff", "yellow": "#ffff00", "darkgray": "#404040",
	"gray": "#808080", "lightgray": "#bfbfbf", "brown": "#bf8040", "lime": "#bfff00",
	"olive": "#808000", "orange": "#ff8000", "pink": "#ffbfbf", "purple": "#bf0040",
	"teal": "#008080", "violet": "#800080",
	"Black": "#000000", "White": "#ffffff", "Red": "#ff0000", "Green": "#00ff00", "Blue": "#0000ff",
	"Cyan": "#00ffff", "Magenta": "#ff00ff", "Yellow": "#ffff00", "Gray": "#808080",
	"Orange": "#ff6321", "Purple": "#8c24ff", "Brown": "#660000", "Violet": "#361fff",
	"RoyalBlue": "#0080ff", "RedOrange": "#ff3b21", "OliveGreen": "#009900",
}

// negated: relacje, których zaprzeczenie ma własny znak Unicode; pozostałym \not dopisuje
// U+0338 (ukośnik łączący).
var negated = map[string]string{
	"=": "≠", "<": "≮", ">": "≯", "∈": "∉", "∋": "∌", "≡": "≢", "∼": "≁", "≃": "≄", "≈": "≉",
	"≅": "≇", "⊂": "⊄", "⊃": "⊅", "⊆": "⊈", "⊇": "⊉", "≤": "≰", "≥": "≱", "∣": "∤", "|": "∤",
	"∥": "∦", "‖": "∦", "∃": "∄", "≺": "⊀", "≻": "⊁", "⊢": "⊬", "⊨": "⊭", "→": "↛", "←": "↚",
	"⇒": "⇏", "⇐": "⇍", "⇔": "⇎", "↔": "↮",
}

// fontSwitches: przełączniki kroju z plain TeX; działają do końca grupy.
var fontSwitches = map[string]variant{
	"rm": vRoman, "bf": vBold, "it": vItalic, "cal": vScript, "sf": vSans, "tt": vMono,
}

// classCommands: polecenia, które nadają argumentowi klasę atomu.
var classCommands = map[string]class{
	"mathord": cOrd, "mathop": cOp, "mathbin": cBin, "mathrel": cRel,
}

// extensibleArrows: strzałki rozciągane nad napisem (amsmath).
var extensibleArrows = map[string]string{"xrightarrow": "→", "xleftarrow": "←"}
