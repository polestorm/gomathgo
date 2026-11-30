package opentype

import "math"

// Zarysy glifów z tabeli CFF: programy Type 2 (Adobe Technical Note 5176 „The Compact Font Format
// Specification” i 5177 „The Type 2 Charstring Format”). Czytamy tylko to, czego potrzeba do
// narysowania glifu: wskazówki rastra (hinting) są pomijane.

// Point to punkt w jednostkach czcionki; oś y rośnie w górę.
type Point struct{ X, Y float64 }

// Segment to odcinek zarysu: 'M' zaczyna kontur w P[0], 'L' to odcinek do P[0], 'C' to krzywa
// Béziera trzeciego stopnia z punktami kontrolnymi P[0], P[1] i końcem w P[2]. Każdy kontur jest
// zamknięty.
type Segment struct {
	Op byte
	P  [3]Point
}

// Outline to zarys glifu.
type Outline struct {
	Segments []Segment
	// Prostokąt opisany na zarysie (dokładny, z ekstremami krzywych). Dla glifu bez zarysu
	// (np. spacji) wszystkie wartości są zerowe i Empty jest prawdą.
	XMin, YMin, XMax, YMax float64
	Empty                  bool
}

type cff struct {
	charStrings index
	globalSubrs index
	// Czcionka zwykła ma jeden słownik prywatny; czcionka z kluczem CID wybiera go dla glifu.
	local    []index // podprogramy lokalne słownika
	fdSelect reader  // nil dla czcionki zwykłej
	numFD    int
}

// index to tablica obiektów INDEX formatu CFF.
type index struct {
	data    reader
	offSize int
	count   int
	offsets reader
	base    int // położenie bajtu poprzedzającego dane obiektów
}

func readIndex(r reader, off int) (ix index, end int) {
	count := r.u16(off)
	if count == 0 {
		return index{}, off + 2
	}
	size := r.u8(off + 2)
	if size < 1 || size > 4 {
		panic(malformed{"CFF index offset size"})
	}
	ix = index{data: r, offSize: size, count: count, offsets: r.at(off + 3), base: off + 3 + (count+1)*size - 1}
	end = ix.base + ix.offset(count)
	if end > len(r) {
		panic(malformed{"CFF index outside the table"})
	}
	return ix, end
}

func (ix index) offset(i int) int {
	if i*ix.offSize+ix.offSize > len(ix.offsets) {
		panic(malformed{"CFF index offset"})
	}
	v := 0
	for _, b := range ix.offsets[i*ix.offSize : (i+1)*ix.offSize] {
		v = v<<8 | int(b)
	}
	return v
}

func (ix index) get(i int) reader {
	if i < 0 || i >= ix.count {
		panic(malformed{"CFF index entry"})
	}
	a, b := ix.base+ix.offset(i), ix.base+ix.offset(i+1)
	if a > b || b > len(ix.data) || a < 0 {
		panic(malformed{"CFF index entry bounds"})
	}
	return ix.data[a:b]
}

// dict czyta słownik DICT: operator → argumenty.
func readDict(d reader) map[int][]float64 {
	out := map[int][]float64{}
	var args []float64
	for i := 0; i < len(d); {
		b := int(d[i])
		switch {
		case b <= 21:
			op := b
			i++
			if b == 12 {
				if i >= len(d) {
					panic(malformed{"CFF dict operator"})
				}
				op = 1200 + int(d[i])
				i++
			}
			out[op] = args
			args = nil
		case b == 28:
			args = append(args, float64(d.s16(i+1)))
			i += 3
		case b == 29:
			args = append(args, float64(int32(d.u32(i+1))))
			i += 5
		case b == 30: // liczba rzeczywista zapisana półbajtami; kończy ją półbajt 0xf
			i++
			text := ""
			for done := false; !done; i++ {
				if i >= len(d) {
					panic(malformed{"CFF dict real"})
				}
				for _, n := range []byte{d[i] >> 4, d[i] & 15} {
					switch {
					case n <= 9:
						text += string('0' + n)
					case n == 0xa:
						text += "."
					case n == 0xb:
						text += "E"
					case n == 0xc:
						text += "E-"
					case n == 0xe:
						text += "-"
					case n == 0xf:
						done = true
					}
					if done {
						break
					}
				}
			}
			args = append(args, parseReal(text))
		case b >= 32 && b <= 246:
			args = append(args, float64(b-139))
			i++
		case b >= 247 && b <= 254:
			if i+1 >= len(d) {
				panic(malformed{"CFF dict number"})
			}
			v := (b-247)*256 + int(d[i+1]) + 108
			if b >= 251 {
				v = -(b-251)*256 - int(d[i+1]) - 108
			}
			args = append(args, float64(v))
			i += 2
		default:
			panic(malformed{"CFF dict byte"})
		}
		if len(args) > 64 {
			panic(malformed{"CFF dict operands"})
		}
	}
	return out
}

// parseReal zamienia zapis dziesiętny ze słownika na liczbę; błędny zapis daje zero (wartości
// rzeczywiste nie wpływają na zarysy, które czytamy).
func parseReal(s string) float64 {
	var mant, scale float64 = 0, 1
	neg, seenDot, exp, expNeg, inExp := false, false, 0, false, false
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == '-' && !inExp && i == 0:
			neg = true
		case c == '-' && inExp:
			expNeg = true
		case c == '.':
			seenDot = true
		case c == 'E':
			inExp = true
		case c >= '0' && c <= '9' && inExp:
			if exp < 400 {
				exp = exp*10 + int(c-'0')
			}
		case c >= '0' && c <= '9':
			mant = mant*10 + float64(c-'0')
			if seenDot {
				scale *= 10
			}
		}
	}
	v := mant / scale
	if expNeg {
		exp = -exp
	}
	v *= math.Pow(10, float64(exp))
	if neg {
		v = -v
	}
	return v
}

func intArg(d map[int][]float64, op, n int) (int, bool) {
	a := d[op]
	if len(a) <= n {
		return 0, false
	}
	return int(a[n]), true
}

func readCFF(t reader, numGlyphs int) *cff {
	if t.u16(0)>>8 != 1 {
		panic(malformed{"CFF version"})
	}
	hdr := t.u8(2)
	_, off := readIndex(t, hdr) // nazwy
	top, off := readIndex(t, off)
	_, off = readIndex(t, off) // napisy
	c := &cff{}
	c.globalSubrs, _ = readIndex(t, off)
	if top.count < 1 {
		panic(malformed{"CFF has no top dict"})
	}
	td := readDict(top.get(0))
	if v, ok := intArg(td, 1206, 0); ok && v != 2 {
		panic(malformed{"CFF charstring type"})
	}
	cs, ok := intArg(td, 17, 0)
	if !ok {
		panic(malformed{"CFF has no charstrings"})
	}
	c.charStrings, _ = readIndex(t, cs)
	if c.charStrings.count != numGlyphs {
		panic(malformed{"CFF glyph count differs from maxp"})
	}
	private := func(d map[int][]float64) index {
		size, ok1 := intArg(d, 18, 0)
		at, ok2 := intArg(d, 18, 1)
		if !ok1 || !ok2 || size < 0 || at < 0 || at > len(t) || size > len(t)-at {
			return index{}
		}
		pd := readDict(t[at : at+size])
		if subrs, ok := intArg(pd, 19, 0); ok {
			ix, _ := readIndex(t, at+subrs)
			return ix
		}
		return index{}
	}
	if fdArray, ok := intArg(td, 1236, 0); ok { // czcionka z kluczem CID
		fds, _ := readIndex(t, fdArray)
		if fds.count > 256 {
			panic(malformed{"CFF font dict count"})
		}
		for i := 0; i < fds.count; i++ {
			c.local = append(c.local, private(readDict(fds.get(i))))
		}
		sel, ok := intArg(td, 1237, 0)
		if !ok {
			panic(malformed{"CFF has no FDSelect"})
		}
		c.fdSelect, c.numFD = t.at(sel), fds.count
	} else {
		c.local = []index{private(td)}
	}
	return c
}

// fontDict zwraca numer słownika prywatnego glifu.
func (c *cff) fontDict(gid int) int {
	if c.fdSelect == nil {
		return 0
	}
	fd := 0
	switch s := c.fdSelect; s.u8(0) {
	case 0:
		fd = s.u8(1 + gid)
	case 3:
		n := s.u16(1)
		lo, hi := 0, n-1 // ostatni zakres, którego pierwszy glif nie przekracza gid
		for lo < hi {
			mid := (lo + hi + 1) / 2
			if s.u16(3+3*mid) <= gid {
				lo = mid
			} else {
				hi = mid - 1
			}
		}
		fd = s.u8(3 + 3*lo + 2)
	default:
		panic(malformed{"CFF FDSelect format"})
	}
	if fd >= c.numFD {
		panic(malformed{"CFF font dict number"})
	}
	return fd
}

// Granice interpretera: specyfikacja Type 2 dopuszcza 48 liczb na stosie i 10 poziomów wywołań.
// Liczba odcinków jest ograniczona, żeby błędny program nie zajął pamięci bez końca.
const (
	maxStack    = 48
	maxSubrCall = 10
	maxSegments = 20000
	maxOps      = 200000
)

type charstring struct {
	c        *cff
	local    index
	stack    []float64
	x, y     float64
	open     bool
	stems    int
	gotWidth bool
	out      *Outline
	ops      int
	done     bool
}

func subrBias(n int) int {
	switch {
	case n < 1240:
		return 107
	case n < 33900:
		return 1131
	}
	return 32768
}

func (s *charstring) add(seg Segment) {
	if len(s.out.Segments) >= maxSegments {
		panic(malformed{"glyph outline too long"})
	}
	s.out.Segments = append(s.out.Segments, seg)
}

func (s *charstring) move(dx, dy float64) {
	s.x, s.y = s.x+dx, s.y+dy
	s.add(Segment{Op: 'M', P: [3]Point{{s.x, s.y}}})
	s.open = true
}

func (s *charstring) line(dx, dy float64) {
	if !s.open {
		s.move(0, 0)
	}
	s.x, s.y = s.x+dx, s.y+dy
	s.add(Segment{Op: 'L', P: [3]Point{{s.x, s.y}}})
}

func (s *charstring) curve(dx1, dy1, dx2, dy2, dx3, dy3 float64) {
	if !s.open {
		s.move(0, 0)
	}
	a := Point{s.x + dx1, s.y + dy1}
	b := Point{a.X + dx2, a.Y + dy2}
	s.x, s.y = b.X+dx3, b.Y+dy3
	s.add(Segment{Op: 'C', P: [3]Point{a, b, {s.x, s.y}}})
}

// width zdejmuje ze stosu szerokość glifu, którą program może podać przed pierwszym operatorem
// czyszczącym stos: jest tam, gdy liczb jest o jedną więcej, niż operator potrzebuje.
func (s *charstring) width(extra bool) {
	if !s.gotWidth {
		s.gotWidth = true
		if extra && len(s.stack) > 0 {
			s.stack = s.stack[1:]
		}
	}
}

func (s *charstring) run(code reader, depth int) {
	if depth > maxSubrCall {
		panic(malformed{"charstring subroutines nested too deep"})
	}
	for i := 0; i < len(code) && !s.done; {
		if s.ops++; s.ops > maxOps {
			panic(malformed{"charstring too long"})
		}
		b := int(code[i])
		// liczby
		switch {
		case b >= 32 && b <= 246:
			s.push(float64(b - 139))
			i++
			continue
		case b >= 247 && b <= 254:
			if i+1 >= len(code) {
				panic(malformed{"charstring number"})
			}
			v := (b-247)*256 + int(code[i+1]) + 108
			if b >= 251 {
				v = -(b-251)*256 - int(code[i+1]) - 108
			}
			s.push(float64(v))
			i += 2
			continue
		case b == 28:
			s.push(float64(code.s16(i + 1)))
			i += 3
			continue
		case b == 255:
			s.push(float64(int32(code.u32(i+1))) / 65536)
			i += 5
			continue
		}
		i++
		st := s.stack
		n := len(st)
		switch b {
		case 1, 3, 18, 23: // hstem, vstem, hstemhm, vstemhm
			s.width(n%2 == 1)
			s.stems += len(s.stack) / 2
		case 19, 20: // hintmask, cntrmask: liczby na stosie to niejawne vstem
			s.width(n%2 == 1)
			s.stems += len(s.stack) / 2
			i += (s.stems + 7) / 8
			if i > len(code) {
				panic(malformed{"charstring hint mask"})
			}
		case 21: // rmoveto
			s.width(n > 2)
			s.need(2)
			s.move(s.stack[0], s.stack[1])
		case 22: // hmoveto
			s.width(n > 1)
			s.need(1)
			s.move(s.stack[0], 0)
		case 4: // vmoveto
			s.width(n > 1)
			s.need(1)
			s.move(0, s.stack[0])
		case 5: // rlineto
			for k := 0; k+1 < n; k += 2 {
				s.line(st[k], st[k+1])
			}
		case 6, 7: // hlineto, vlineto: odcinki na przemian poziome i pionowe
			horizontal := b == 6
			for k := 0; k < n; k++ {
				if horizontal {
					s.line(st[k], 0)
				} else {
					s.line(0, st[k])
				}
				horizontal = !horizontal
			}
		case 8: // rrcurveto
			for k := 0; k+5 < n; k += 6 {
				s.curve(st[k], st[k+1], st[k+2], st[k+3], st[k+4], st[k+5])
			}
		case 24: // rcurveline
			k := 0
			for ; k+7 < n; k += 6 {
				s.curve(st[k], st[k+1], st[k+2], st[k+3], st[k+4], st[k+5])
			}
			if k+1 < n {
				s.line(st[k], st[k+1])
			}
		case 25: // rlinecurve
			k := 0
			for ; k+7 < n; k += 2 {
				s.line(st[k], st[k+1])
			}
			if k+5 < n {
				s.curve(st[k], st[k+1], st[k+2], st[k+3], st[k+4], st[k+5])
			}
		case 27: // hhcurveto
			k, dy := 0, 0.0
			if n%2 == 1 {
				dy, k = st[0], 1
			}
			for ; k+3 < n; k += 4 {
				s.curve(st[k], dy, st[k+1], st[k+2], st[k+3], 0)
				dy = 0
			}
		case 26: // vvcurveto
			k, dx := 0, 0.0
			if n%2 == 1 {
				dx, k = st[0], 1
			}
			for ; k+3 < n; k += 4 {
				s.curve(dx, st[k], st[k+1], st[k+2], 0, st[k+3])
				dx = 0
			}
		case 30, 31: // vhcurveto, hvcurveto: krzywe na przemian zaczynane pionowo i poziomo
			horizontal := b == 31
			for k := 0; k+3 < n; k += 4 {
				last := 0.0
				if n-k == 5 { // ostatnia krzywa może podać współrzędną, która zwykle jest zerem
					last = st[k+4]
				}
				if horizontal {
					s.curve(st[k], 0, st[k+1], st[k+2], last, st[k+3])
				} else {
					s.curve(0, st[k], st[k+1], st[k+2], st[k+3], last)
				}
				horizontal = !horizontal
			}
		case 10, 29: // callsubr, callgsubr
			s.need(1)
			ix := s.local
			if b == 29 {
				ix = s.c.globalSubrs
			}
			num := int(st[n-1]) + subrBias(ix.count)
			s.stack = st[:n-1]
			s.run(ix.get(num), depth+1)
			continue
		case 11: // return
			return
		case 14: // endchar
			s.width(n == 1 || n == 5)
			s.done = true
		case 12:
			if i >= len(code) {
				panic(malformed{"charstring escape"})
			}
			op := int(code[i])
			i++
			switch op {
			case 34: // hflex
				s.need(7)
				s.curve(st[0], 0, st[1], st[2], st[3], 0)
				s.curve(st[4], 0, st[5], -st[2], st[6], 0)
			case 35: // flex
				s.need(13)
				s.curve(st[0], st[1], st[2], st[3], st[4], st[5])
				s.curve(st[6], st[7], st[8], st[9], st[10], st[11])
			case 36: // hflex1
				s.need(9)
				s.curve(st[0], st[1], st[2], st[3], st[4], 0)
				s.curve(st[5], 0, st[6], st[7], st[8], -(st[1] + st[3] + st[7]))
			case 37: // flex1
				s.need(11)
				dx := st[0] + st[2] + st[4] + st[6] + st[8]
				dy := st[1] + st[3] + st[5] + st[7] + st[9]
				s.curve(st[0], st[1], st[2], st[3], st[4], st[5])
				if math.Abs(dx) > math.Abs(dy) {
					s.curve(st[6], st[7], st[8], st[9], st[10], -dy)
				} else {
					s.curve(st[6], st[7], st[8], st[9], -dx, st[10])
				}
			default:
				panic(malformed{"unsupported charstring operator"})
			}
		default:
			panic(malformed{"unsupported charstring operator"})
		}
		s.stack = s.stack[:0]
	}
}

func (s *charstring) push(v float64) {
	if len(s.stack) >= maxStack {
		panic(malformed{"charstring stack overflow"})
	}
	s.stack = append(s.stack, v)
}

func (s *charstring) need(n int) {
	if len(s.stack) < n {
		panic(malformed{"charstring stack underflow"})
	}
}

func (c *cff) outline(gid int) *Outline {
	out := &Outline{}
	s := &charstring{c: c, local: c.local[c.fontDict(gid)], out: out, stack: make([]float64, 0, maxStack)}
	s.run(c.charStrings.get(gid), 0)
	out.bounds()
	return out
}

// bounds liczy prostokąt opisany na zarysie; dla krzywych bierze ekstrema, nie punkty kontrolne.
func (o *Outline) bounds() {
	if len(o.Segments) == 0 {
		o.Empty = true
		return
	}
	first := true
	add := func(p Point) {
		if first {
			o.XMin, o.XMax, o.YMin, o.YMax = p.X, p.X, p.Y, p.Y
			first = false
			return
		}
		o.XMin, o.XMax = math.Min(o.XMin, p.X), math.Max(o.XMax, p.X)
		o.YMin, o.YMax = math.Min(o.YMin, p.Y), math.Max(o.YMax, p.Y)
	}
	var cur Point
	for _, seg := range o.Segments {
		switch seg.Op {
		case 'M', 'L':
			cur = seg.P[0]
			add(cur)
		case 'C':
			p0, p1, p2, p3 := cur, seg.P[0], seg.P[1], seg.P[2]
			add(p3)
			for _, t := range append(cubicExtrema(p0.X, p1.X, p2.X, p3.X), cubicExtrema(p0.Y, p1.Y, p2.Y, p3.Y)...) {
				u := 1 - t
				add(Point{
					u*u*u*p0.X + 3*u*u*t*p1.X + 3*u*t*t*p2.X + t*t*t*p3.X,
					u*u*u*p0.Y + 3*u*u*t*p1.Y + 3*u*t*t*p2.Y + t*t*t*p3.Y,
				})
			}
			cur = p3
		}
	}
}

// cubicExtrema zwraca parametry z przedziału (0, 1), w których współrzędna krzywej ma ekstremum.
func cubicExtrema(p0, p1, p2, p3 float64) []float64 {
	// pochodna: 3[(p1−p0)(1−t)² + 2(p2−p1)(1−t)t + (p3−p2)t²] = a t² + b t + c
	a := (p3 - p2) - 2*(p2-p1) + (p1 - p0)
	b := 2 * ((p2 - p1) - (p1 - p0))
	c := p1 - p0
	var ts []float64
	keep := func(t float64) {
		if t > 0 && t < 1 {
			ts = append(ts, t)
		}
	}
	if math.Abs(a) < 1e-12 {
		if math.Abs(b) > 1e-12 {
			keep(-c / b)
		}
		return ts
	}
	d := b*b - 4*a*c
	if d < 0 {
		return nil
	}
	r := math.Sqrt(d)
	keep((-b + r) / (2 * a))
	keep((-b - r) / (2 * a))
	return ts
}
