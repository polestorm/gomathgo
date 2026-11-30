package formula

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"strings"
	"testing"
)

// Stała lista elementów i atrybutów wyniku (M2). Dla każdego atrybutu podajemy pełną listę
// dozwolonych wartości: żadna wartość atrybutu nie pochodzi z wejścia.
var allowedOutput = map[string]map[string][]string{
	"math": {
		"xmlns":   {"http://www.w3.org/1998/Math/MathML"},
		"display": {"block", "inline"},
	},
	"mi":    {"mathvariant": {"normal"}},
	"mn":    {},
	"mtext": {},
	"mo": {
		"form":          {"prefix", "postfix", "infix"},
		"stretchy":      {"true", "false"},
		"symmetric":     {"true"},
		"minsize":       {"1.2em", "1.8em", "2.4em", "3em"},
		"maxsize":       {"1.2em", "1.8em", "2.4em", "3em"},
		"lspace":        {"0", "0.2222em", "0.2778em"},
		"rspace":        {"0", "0.2222em", "0.2778em"},
		"movablelimits": {"true", "false"},
	},
	"mspace": {
		"width": {"0.1667em", "0.2222em", "0.2778em", "0.3333em", "0.5em", "1em", "2em"},
		"style": {"margin-left:-0.1667em", "margin-left:-0.2222em", "margin-left:-0.2778em"},
	},
	"mrow": {"style": {"border:0.06em solid;padding:0.2em", "border-top:0.05em solid;padding-top:0.1em",
		"background:linear-gradient(to top left,transparent calc(50% - 0.03em),currentColor calc(50% - 0.03em),currentColor calc(50% + 0.03em),transparent calc(50% + 0.03em))"}},
	"mfrac":         {"linethickness": {"0"}, "displaystyle": {"true", "false"}, "scriptlevel": {"0"}},
	"mstyle":        {"displaystyle": {"true", "false"}, "scriptlevel": {"0", "1", "2"}, "mathcolor": colorValues},
	"msqrt":         {},
	"mroot":         {},
	"msub":          {},
	"msup":          {},
	"msubsup":       {},
	"munder":        {"accentunder": {"true"}},
	"mover":         {"accent": {"true"}},
	"munderover":    {},
	"mmultiscripts": {},
	"mprescripts":   {},
	"mphantom":      {},
	"mpadded":       {"width": {"0"}, "height": {"0"}, "depth": {"0"}},
	"mtable":        {"displaystyle": {"true"}},
	"mtr":           {},
	"mtd": {
		"columnalign": {"left", "right"},
		"style": append([]string{"text-align:left;justify-items:start", "text-align:right;justify-items:end", "text-align:right;justify-items:end;padding-right:0",
			"text-align:left;justify-items:start;padding-left:0",
			"text-align:right;justify-items:end;padding-left:0;padding-right:0", "text-align:left;justify-items:start;padding-left:0;padding-right:0"}, ruledCellStyles()...),
	},
}

// colorValues: wartości mathcolor, wypisane tu niezależnie od tabeli w kodzie.
var colorValues = []string{
	"#000000", "#ffffff", "#ff0000", "#00ff00", "#0000ff", "#00ffff", "#ff00ff", "#ffff00",
	"#404040", "#808080", "#bfbfbf", "#bf8040", "#bfff00", "#808000", "#ff8000", "#ffbfbf",
	"#bf0040", "#008080", "#800080", "#ff6321", "#8c24ff", "#660000", "#361fff", "#0080ff",
	"#ff3b21", "#009900",
}

// ruledCellStyles: wartości style komórki array z kreskami: wyrównanie (brak, lewe, prawe), po nim
// dowolny podzbiór kresek w kolejności lewa, prawa, górna, dolna. 3 × 16 − 3 wartości.
func ruledCellStyles() []string {
	aligns := []string{"", "text-align:left;justify-items:start", "text-align:right;justify-items:end"}
	rules := []string{"border-left:0.04em solid;padding-left:0.4em", "border-right:0.04em solid;padding-right:0.4em",
		"border-top:0.04em solid;padding-top:0.5ex", "border-bottom:0.04em solid;padding-bottom:0.5ex"}
	var out []string
	for _, a := range aligns {
		for mask := 1; mask < 16; mask++ {
			parts := []string{}
			if a != "" {
				parts = append(parts, a)
			}
			for k, rule := range rules {
				if mask&(1<<k) != 0 {
					parts = append(parts, rule)
				}
			}
			out = append(out, strings.Join(parts, ";"))
		}
	}
	return out
}

// Elementy o stałej liczbie dzieci (MathML Core, rozdział 3).
var arity = map[string]int{
	"mfrac": 2, "mroot": 2, "msub": 2, "msup": 2, "msubsup": 3, "munder": 2, "mover": 2,
	"munderover": 3, "mprescripts": 0, "mmultiscripts": 4, "msqrt": 1, "mphantom": 1, "mpadded": 1,
}

var tokenElements = map[string]bool{"mi": true, "mn": true, "mo": true, "mtext": true}

// checkOutput sprawdza, że wynik jest poprawnym XML z jednym elementem <math>, zbudowanym tylko
// z dozwolonych elementów, atrybutów i wartości, a tekst stoi tylko w elementach znakowych.
func checkOutput(out []byte) error {
	if bytes.ContainsAny(out, "'\x00") || bytes.Contains(out, []byte("<!")) || bytes.Contains(out, []byte("<?")) {
		return fmt.Errorf("forbidden markup in output")
	}
	d := xml.NewDecoder(bytes.NewReader(out))
	d.Strict = true
	d.Entity = map[string]string{}
	type frame struct {
		name     string
		children int
	}
	var stack []frame
	roots := 0
	for {
		tok, err := d.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("not well-formed: %v", err)
		}
		switch t := tok.(type) {
		case xml.StartElement:
			name := t.Name.Local
			attrs, ok := allowedOutput[name]
			if !ok {
				return fmt.Errorf("element <%s> is not allowed", name)
			}
			if len(stack) == 0 {
				roots++
				if name != "math" || roots > 1 {
					return fmt.Errorf("the root must be a single <math>")
				}
			} else {
				if name == "math" {
					return fmt.Errorf("nested <math>")
				}
				parent := &stack[len(stack)-1]
				if tokenElements[parent.name] {
					return fmt.Errorf("element <%s> inside <%s>", name, parent.name)
				}
				parent.children++
			}
			seen := map[string]bool{}
			for _, a := range t.Attr {
				key := a.Name.Local
				if a.Name.Space != "" && !(a.Name.Space == "xmlns" || key == "xmlns") {
					return fmt.Errorf("namespaced attribute %s:%s", a.Name.Space, key)
				}
				values, ok := attrs[key]
				if !ok || seen[key] {
					return fmt.Errorf("attribute %s on <%s> is not allowed", key, name)
				}
				seen[key] = true
				found := false
				for _, v := range values {
					found = found || v == a.Value
				}
				if !found {
					return fmt.Errorf("value %q of %s on <%s> is not allowed", a.Value, key, name)
				}
			}
			stack = append(stack, frame{name: name})
		case xml.EndElement:
			top := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			if want, ok := arity[top.name]; ok && top.children != want {
				return fmt.Errorf("<%s> has %d children, want %d", top.name, top.children, want)
			}
		case xml.CharData:
			if len(stack) == 0 || !tokenElements[stack[len(stack)-1].name] {
				if strings.TrimSpace(string(t)) != "" || len(t) > 0 {
					return fmt.Errorf("text %q outside a token element", string(t))
				}
			}
		default:
			return fmt.Errorf("unexpected XML token %T", tok)
		}
	}
	if roots != 1 {
		return fmt.Errorf("no <math> element")
	}
	return nil
}

// REQ: SAFE-001 SAFE-002 SAFE-003 SAFE-004
func TestSafeOutput(t *testing.T) {
	hostile := []string{
		`\text{<script>alert(1)</script>}`,
		`\text{"onload="x' & <b>}`,
		`\text{]]> <!-- --> <?xml ?> &amp; &#x41;}`,
		`\operatorname{script}`,
		`a < b > c`,
		`\mathrm{<} \& \# \% \$ \_`,
		`\text{javascript:alert(1)}`,
		`\textbf{</math><img src=x onerror=alert(1)>}`,
		`\text{` + "\u202e\u2066" + `}`,
		"«»‹›＜＞",
	}
	for _, src := range append(hostile, corpusSources(t)...) {
		for _, display := range []bool{false, true} {
			out, err := MathML(src, Options{Display: display})
			if err != nil {
				continue
			}
			if err := checkOutput(out); err != nil {
				t.Errorf("%q: %v\n%s", src, err, out)
			}
		}
	}
	// tekst z wejścia nie może utworzyć znacznika
	out, err := MathML(`\text{<script>&"}`, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if want := `<mtext>&lt;script&gt;&amp;&quot;</mtext>`; !strings.Contains(string(out), want) {
		t.Errorf("got %s, want it to contain %s", out, want)
	}
}

// REQ: SAFE-005
func TestCheckOutputRejects(t *testing.T) {
	// sprawdzian sam musi odrzucać to, przed czym broni
	bad := []string{
		`<math xmlns="http://www.w3.org/1998/Math/MathML" display="inline"><script>x</script></math>`,
		`<math xmlns="http://www.w3.org/1998/Math/MathML" display="inline"><mi onclick="x">a</mi></math>`,
		`<math xmlns="http://www.w3.org/1998/Math/MathML" display="inline"><mi href="x">a</mi></math>`,
		`<math xmlns="http://www.w3.org/1998/Math/MathML" display="inline"><mrow style="color:red"><mi>a</mi></mrow></math>`,
		`<math xmlns="http://www.w3.org/1998/Math/MathML" display="inline"><mi>a</mi>`,
		`<math xmlns="http://www.w3.org/1998/Math/MathML" display="inline">text</math>`,
		`<math xmlns="http://www.w3.org/1998/Math/MathML" display="inline"><mfrac><mi>a</mi></mfrac></math>`,
		`<math xmlns="http://www.w3.org/1998/Math/MathML" display="inline"><annotation-xml><mi>a</mi></annotation-xml></math>`,
		`<mi>a</mi>`,
		``,
	}
	for _, s := range bad {
		if checkOutput([]byte(s)) == nil {
			t.Errorf("checkOutput accepted %s", s)
		}
	}
}
