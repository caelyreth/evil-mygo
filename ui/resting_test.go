package ui

import (
	"math"
	"testing"
	"time"
)

// Text an element translates rests once the translation stands a frame:
// on its opaque background, with the subpixel glyphs text at rest takes
// (ClearType on Windows), and on whole pixels, so a translation by a part
// of one does not resample it; while the translation changes, it paints
// as moving text does, gray, and a frame after it stops comes to rest it.
func TestATranslationThatStandsPaintsItsTextAtRest(t *testing.T) {
	dy := float32(-0.3)
	opaque := map[string]bool{}
	var painted []bool
	tt, now := clockTester(func(c *context) {
		coreBox(c).Size(200, 80).Background(RGB(255, 255, 255)).Children(func() {
			coreColumn(c).Key("lifted").Translate(0.4, dy).Children(func() {
				coreBox(c).Size(10, 10).Draw(func(p *Painter, r Rect) { opaque["text"] = p.opaque; painted = append(painted, p.opaque) })
				coreText(c, "Settle").FontSize(13).TextColor(RGB(0, 0, 0))
			})
		})
	}, 200, 80)
	tt.SetScale(2)
	step := func() {
		*now = now.Add(16 * time.Millisecond)
		tt.Frame()
	}
	resting := func(when string, want bool) {
		t.Helper()
		if opaque["text"] != want {
			t.Errorf("%s: opaque %v, want %v", when, opaque["text"], want)
		}
		ops := glyphOps(&tt.rt.scene)
		if len(ops) == 0 {
			t.Fatalf("%s: no glyphs painted", when)
		}
		if !want {
			return
		}
		for _, op := range ops {
			if op.Transform.Set {
				t.Errorf("%s: glyphs drawn under %+v, want on the frame's pixels", when, op.Transform)
			}
			for _, g := range tt.rt.scene.Glyphs[op.Start:op.End] {
				if g.X != float32(math.Round(float64(g.X))) || g.Y != float32(math.Round(float64(g.Y))) {
					t.Errorf("%s: a glyph at %v, %v, want whole pixels", when, g.X, g.Y)
				}
			}
		}
	}
	step()
	resting("standing", true)
	painted = nil
	dy = -0.6
	tt.Frame()
	resting("moved", false)
	if len(painted) < 2 {
		t.Fatal("moved and come to a stop, it should ask for the frame that paints it at rest")
	}
	step()
	resting("standing again", true)
	painted = nil
	step()
	if len(painted) > 1 {
		t.Fatalf("standing, it asked for %d frames", len(painted))
	}
}
