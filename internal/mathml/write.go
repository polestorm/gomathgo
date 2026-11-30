package mathml

import "strings"

// String zapisuje drzewo jako MathML. Tekst i wartości atrybutów są zapisane bezpiecznie; wynik
// przeczytany przez Parse daje to samo drzewo.
func (n *Node) String() string {
	var b strings.Builder
	n.write(&b)
	return b.String()
}

var escaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")

func (n *Node) write(b *strings.Builder) {
	b.WriteString("<" + n.Name)
	for _, a := range n.Attrs {
		b.WriteString(" " + a.Name + `="` + escaper.Replace(a.Value) + `"`)
	}
	b.WriteString(">")
	b.WriteString(escaper.Replace(n.Text))
	for _, c := range n.Children {
		c.write(b)
	}
	b.WriteString("</" + n.Name + ">")
}
