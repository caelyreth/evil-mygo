package text

import (
	"math"
	"runtime"
	"testing"
)

func TestGlyphPathReturnsYUpOutlines(t *testing.T) {
	if runtime.GOOS != "darwin" && runtime.GOOS != "linux" && runtime.GOOS != "windows" {
		t.Skip("native glyph outlines only implemented on darwin, linux, and windows")
	}
	if GlyphPath(nil, 0) != nil {
		t.Fatal("GlyphPath(nil, 0) should be nil")
	}
	lay := Shared().Layout(Params{Text: "H i", Style: Style{Family: "sans-serif", Size: 20}})
	if len(lay.Lines) == 0 || len(lay.Lines[0].Glyphs) < 2 {
		t.Fatalf("unexpected layout: %d lines", len(lay.Lines))
	}
	var hFont, spaceFont *Font
	var hID, spaceID uint32
	for _, g := range lay.Lines[0].Glyphs {
		switch g.Cluster {
		case 0:
			hFont, hID = g.Font, g.ID
		case 1:
			spaceFont, spaceID = g.Font, g.ID
		}
	}
	if hFont == nil {
		t.Fatal("missing glyph for 'H'")
	}
	segs := GlyphPath(hFont, hID)
	if len(segs) == 0 {
		t.Fatalf("GlyphPath('H', id=%d) returned empty outline", hID)
	}
	var hasMove, hasDraw, hasClose bool
	minX, minY := float32(math.Inf(1)), float32(math.Inf(1))
	maxX, maxY := float32(math.Inf(-1)), float32(math.Inf(-1))
	visit := func(pt [2]float32) {
		minX, minY = min(minX, pt[0]), min(minY, pt[1])
		maxX, maxY = max(maxX, pt[0]), max(maxY, pt[1])
	}
	for _, s := range segs {
		switch s.Op {
		case PathMove:
			hasMove = true
			visit(s.Pts[0])
		case PathLine:
			hasDraw = true
			visit(s.Pts[0])
		case PathQuad:
			hasDraw = true
			visit(s.Pts[0])
			visit(s.Pts[1])
		case PathCubic:
			hasDraw = true
			visit(s.Pts[0])
			visit(s.Pts[1])
			visit(s.Pts[2])
		case PathClose:
			hasClose = true
		}
	}
	if !hasMove || !hasDraw || !hasClose {
		t.Fatalf("incomplete outline ops for 'H': move=%v draw=%v close=%v segs=%d", hasMove, hasDraw, hasClose, len(segs))
	}
	// Coordinate system must be DIPs from baseline, y up: 'H' rises well above
	// the baseline (positive maxY) and has positive width.
	if maxX <= minX || maxY <= hFont.Size*0.4 || minY < -hFont.Size*0.2 {
		t.Fatalf("unexpected y-up bounds for 'H' at size %v: x=[%v,%v] y=[%v,%v]", hFont.Size, minX, maxX, minY, maxY)
	}
	if spaceFont != nil {
		if got := GlyphPath(spaceFont, spaceID); len(got) != 0 {
			t.Fatalf("space glyph should have no outline, got %d segs", len(got))
		}
	}
}
