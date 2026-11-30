package layout

import (
	"strconv"
	"strings"

	"github.com/polestorm/gomathgo/internal/opentype"
)

// SVG zapisuje złożony wzór jako samodzielny element <svg>: glify jako ścieżki, kreski jako
// prostokąty. Układ współrzędnych rysunku to jednostki czcionki, a wymiary elementu są w em, więc
// rozmiar ustala pismo otoczenia. Atrybut style przesuwa wzór w wierszu tak, żeby jego linia
// bazowa leżała na linii bazowej tekstu, a fill="currentColor" daje wzorowi kolor tego tekstu (kolor
// nadany we wzorze stoi na ścieżkach). Zapis jest powtarzalny co do bajta.
func SVG(r *Result, font *opentype.Font) ([]byte, error) {
	upm := float64(font.UnitsPerEm)
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="`)
	b.WriteString(num(r.Width, 4))
	b.WriteString(`em" height="`)
	b.WriteString(num(r.Height+r.Depth, 4))
	b.WriteString(`em" viewBox="0 `)
	b.WriteString(num(-r.Height*upm, 1))
	b.WriteString(" ")
	b.WriteString(num(r.Width*upm, 1))
	b.WriteString(" ")
	b.WriteString(num((r.Height+r.Depth)*upm, 1))
	b.WriteString(`" fill="currentColor" overflow="visible" style="vertical-align:`)
	b.WriteString(num(-r.Depth, 4))
	b.WriteString(`em">`)
	for _, it := range r.Items {
		if it.Rect {
			b.WriteString(`<rect x="` + num(it.X*upm, 1) + `" y="` + num(-(it.Y+it.H)*upm, 1) +
				`" width="` + num(it.W*upm, 1) + `" height="` + num(it.H*upm, 1) + `"`)
			if it.Color != "" {
				b.WriteString(` fill="` + it.Color + `"`)
			}
			b.WriteString("/>")
			continue
		}
		if it.Poly != nil {
			b.WriteString("<path")
			if it.Color != "" {
				b.WriteString(` fill="` + it.Color + `"`)
			}
			b.WriteString(` d="`)
			for i, p := range it.Poly {
				op := "L"
				if i == 0 {
					op = "M"
				}
				b.WriteString(op + num((it.X+p[0])*upm, 1) + " " + num(-(it.Y+p[1])*upm, 1))
			}
			b.WriteString(`Z"/>`)
			continue
		}
		o, err := font.Outline(it.Glyph)
		if err != nil {
			return nil, err
		}
		if o.Empty {
			continue
		}
		b.WriteString(`<path transform="translate(` + num(it.X*upm, 1) + " " + num(-it.Y*upm, 1) + ")")
		b.WriteString(" scale(" + num(it.Scale, 4) + " " + num(-it.Scale, 4) + `)"`)
		if it.Color != "" {
			b.WriteString(` fill="` + it.Color + `"`)
		}
		b.WriteString(` d="`)
		for _, s := range o.Segments {
			switch s.Op {
			case 'M':
				b.WriteString("M" + num(s.P[0].X, 1) + " " + num(s.P[0].Y, 1))
			case 'L':
				b.WriteString("L" + num(s.P[0].X, 1) + " " + num(s.P[0].Y, 1))
			case 'C':
				b.WriteString("C" + num(s.P[0].X, 1) + " " + num(s.P[0].Y, 1) + " " + num(s.P[1].X, 1) + " " + num(s.P[1].Y, 1) +
					" " + num(s.P[2].X, 1) + " " + num(s.P[2].Y, 1))
			}
		}
		b.WriteString(`Z"/>`)
	}
	b.WriteString("</svg>")
	return []byte(b.String()), nil
}

// num zapisuje liczbę z najwyżej prec cyframi po przecinku, bez zbędnych zer i bez „-0”.
func num(v float64, prec int) string {
	s := strconv.FormatFloat(v, 'f', prec, 64)
	if strings.Contains(s, ".") {
		s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	}
	if s == "-0" {
		s = "0"
	}
	return s
}
