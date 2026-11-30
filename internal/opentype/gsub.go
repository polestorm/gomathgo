package opentype

// Z tabeli GSUB czytamy tylko cechę „ssty”: kształty glifów przeznaczone do indeksów (specyfikacja
// OpenType, opis tabeli MATH: silnik składu sam zmniejsza glif, a czcionka podaje kształt, który
// po zmniejszeniu dobrze wygląda). Cecha używa podstawienia pojedynczego (typ 1) albo listy
// zamienników (typ 3: pierwszy dla indeksu, drugi dla indeksu drugiego stopnia), także
// opakowanych w typ 7.

const maxLookups = 4096

// readScriptVariants zwraca dla glifu listę kształtów indeksowych: [poziom 1, poziom 2…].
func readScriptVariants(t reader, numGlyphs int) map[int][]int {
	out := map[int][]int{}
	if t.u16(0) != 1 {
		panic(malformed{"GSUB version"})
	}
	features, lookups := t.at(t.u16(6)), t.at(t.u16(8))
	lookupCount := lookups.u16(0)
	seen := map[int]bool{}
	for i, n := 0, features.u16(0); i < n; i++ {
		rec := features.at(2 + 6*i)
		if string(rec[:4]) != "ssty" {
			continue
		}
		feature := features.at(rec.u16(4))
		count := feature.u16(2)
		if count > maxLookups {
			panic(malformed{"GSUB feature lookups"})
		}
		for k := 0; k < count; k++ {
			idx := feature.u16(4 + 2*k)
			if idx >= lookupCount || seen[idx] {
				continue
			}
			seen[idx] = true
			lookup := lookups.at(lookups.u16(2 + 2*idx))
			kind, subtables := lookup.u16(0), lookup.u16(4)
			if subtables > maxLookups {
				panic(malformed{"GSUB subtables"})
			}
			for s := 0; s < subtables; s++ {
				sub, k := lookup.at(lookup.u16(6+2*s)), kind
				if k == 7 { // rozszerzenie: właściwa podtabela leży pod 32-bitowym odsyłaczem
					k = sub.u16(2)
					sub = sub.at(sub.u32(4))
				}
				readSubstitution(sub, k, numGlyphs, out)
			}
		}
	}
	return out
}

func readSubstitution(sub reader, kind, numGlyphs int, out map[int][]int) {
	set := func(g int, alternates []int) {
		if _, ok := out[g]; !ok && g < numGlyphs {
			out[g] = alternates
		}
	}
	switch {
	case kind == 1 && sub.u16(0) == 1: // każdy glif pokrycia przesunięty o stałą
		delta := sub.u16(4)
		for g := range coverage(sub.at(sub.u16(2)), numGlyphs) {
			if v := (g + delta) & 0xffff; v < numGlyphs {
				set(g, []int{v})
			}
		}
	case kind == 1 && sub.u16(0) == 2: // tablica zamienników
		count := sub.u16(4)
		for g, i := range coverage(sub.at(sub.u16(2)), numGlyphs) {
			if i < count {
				if v := sub.u16(6 + 2*i); v < numGlyphs {
					set(g, []int{v})
				}
			}
		}
	case kind == 3 && sub.u16(0) == 1:
		count := sub.u16(4)
		for g, i := range coverage(sub.at(sub.u16(2)), numGlyphs) {
			if i >= count {
				continue
			}
			alt := sub.at(sub.u16(6 + 2*i))
			n := alt.u16(0)
			if n > 16 {
				panic(malformed{"GSUB alternates"})
			}
			var list []int
			for k := 0; k < n; k++ {
				if v := alt.u16(2 + 2*k); v < numGlyphs {
					list = append(list, v)
				}
			}
			if len(list) > 0 {
				set(g, list)
			}
		}
	}
}

// ScriptVariant zwraca kształt glifu dla indeksu stopnia level (1: indeks, 2 i więcej: indeks
// indeksu). Gdy czcionka nie podaje osobnego kształtu, zwraca ten sam glif.
func (f *Font) ScriptVariant(gid, level int) int {
	alt := f.scripts[gid]
	if level < 1 || len(alt) == 0 {
		return gid
	}
	if level > len(alt) {
		level = len(alt)
	}
	return alt[level-1]
}
