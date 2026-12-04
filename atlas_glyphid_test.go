package glrender

import "testing"

func TestGlyphIDAtlasSharesRuneAtlas(t *testing.T) {
	face := EmbeddedRobotoFace("Regular")
	if face == nil {
		t.Fatal("no embedded face")
	}
	a := newGlyphAtlas(face, 16, false, false)
	byRune := a.getGlyph('A')
	if byRune == nil {
		t.Fatal("rune glyph missing")
	}
	idx := face.Index('A')
	byID := a.getGlyphID(uint16(idx))
	if byID != byRune {
		t.Fatalf("glyph-ID entry differs: %p vs %p", byID, byRune)
	}
}
