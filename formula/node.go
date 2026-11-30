package formula

type nodeKind uint8

const (
	nIdent   nodeKind = iota // <mi>
	nNumber                  // <mn>
	nOper                    // <mo>
	nText                    // <mtext>
	nSpace                   // odstęp; text to szerokość albo "nbsp"
	nRow                     // lista; grupa {…} albo \left…\right (fenced)
	nFrac                    // kids: licznik, mianownik
	nSqrt                    // kids: podstawa, opcjonalnie stopień
	nScript                  // kids[0]: podstawa; sub, sup
	nMulti                   // \prescript: kids[0] podstawa; sub, sup przed nią
	nFunc                    // nazwa funkcji
	nAccent                  // kids[0]: podstawa; text: znak akcentu
	nStack                   // \overset, \underset: kids: podstawa, dopisek
	nStyle                   // \displaystyle i pokrewne: kids to reszta listy
	nTable                   // środowisko; rows
	nPhantom                 // text: "", "h" albo "v"
	nBoxed
	nCancel // \cancel: kreska ukośna przez wzór
	nClass  // \mathrel, \mathbin, \mathop, \mathord i złożona nazwa operatora: kids[0] z klasą wymuszoną
	nArrow  // \xrightarrow, \xleftarrow: text to strzałka, kids[0] napis nad nią, sub napis pod nią
)

// node to węzeł wewnętrznego drzewa wzoru. Jedna struktura dla wszystkich rodzajów: pola poza
// kind, class i kids mają znaczenie tylko dla wskazanych rodzajów.
type node struct {
	kind  nodeKind
	class class
	text  string
	kids  []*node
	sub   *node
	sup   *node

	// nIdent, nNumber
	v       variant
	upright bool
	word    bool // litera kroju tekstowego: skleja się z sąsiednimi w jeden wyraz

	// nOper
	form     string // "", "prefix", "infix", "postfix"
	stretchy int8   // 0: jak w słowniku, 1: true, -1: false
	explicit bool   // stretchy="true" symmetric="true" i zerowe odstępy podane wprost
	size     string // minsize = maxsize
	lspace   string
	rspace   string
	tight    bool // lspace="0" rspace="0"
	limits   bool // nOper, nFunc: indeksy domyślnie nad i pod

	// nScript
	under bool // indeksy nad i pod podstawą (munder, mover, munderover)
	fixed bool // \limits: indeksy nie przenoszą się na bok we wzorze w wierszu
	// nRow
	fenced bool
	// nFrac
	noLine bool
	style  string // "", "d" (\dfrac), "t" (\tfrac)
	// nAccent
	accent accent
	// nTable
	rows   [][]*node // komórka to nRow
	env    environment
	cols   string       // wyrównanie kolumn
	vlines []bool       // array: kreska pionowa przed kolumną i (ostatni wpis: za ostatnią kolumną)
	hlines map[int]bool // array: kreska pozioma nad wierszem i (liczba wierszy: pod ostatnim)
	// nStyle
	color string // \color, \textcolor: wartość mathcolor ze stałej tabeli
}

func row(kids []*node) *node { return &node{kind: nRow, class: cOrd, kids: kids} }
