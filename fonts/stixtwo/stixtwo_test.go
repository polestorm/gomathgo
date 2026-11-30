package stixtwo

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"
)

// REQ: FONT-007
// Plik czcionki jest niezmienioną kopią pliku wydawcy (NOTICE): pilnuje tego skrót.
func TestFontFileUnchanged(t *testing.T) {
	const want = "3a5f3f26f40d5698b3c62dd085d48d6663696a3f80825aab8b553d5097518e8c"
	sum := sha256.Sum256(Data())
	if got := hex.EncodeToString(sum[:]); got != want {
		t.Errorf("sha256 of the font file is %s, want %s", got, want)
	}
}
