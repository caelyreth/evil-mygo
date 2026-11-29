package ui

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/internal/scene"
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

// A kept layer (Cache) under a translation that stands is drawn on whole
// pixels, as its text would be, not resampled between them; moving, it
// moves between them.
func TestAKeptLayerThatStandsIsDrawnOnWholePixels(t *testing.T) {
	dx := float32(10.4)
	tt, now := clockTester(func(c *context) {
		coreBox(c).Size(200, 80).Background(RGB(255, 255, 255)).Children(func() {
			coreBox(c).Key("card").Size(120, 40).Translate(dx, 7.3).Background(RGB(250, 250, 250)).Cache().Children(func() {
				coreText(c, "Card").FontSize(13).TextColor(RGB(0, 0, 0))
			})
		})
	}, 200, 80)
	tt.SetScale(2)
	step := func() {
		*now = now.Add(16 * time.Millisecond)
		tt.Frame()
	}
	layer := func(when string, onPixels bool) {
		t.Helper()
		for _, op := range tt.rt.scene.Ops {
			if op.Kind != scene.OpImage {
				continue
			}
			whole := !op.Transform.Set && op.Rect.X == float32(math.Round(float64(op.Rect.X))) && op.Rect.Y == float32(math.Round(float64(op.Rect.Y)))
			if whole != onPixels {
				t.Errorf("%s: layer drawn at %+v under %+v, on whole pixels %v, want %v", when, op.Rect, op.Transform, whole, onPixels)
			}
			return
		}
		t.Fatalf("%s: no layer drawn", when)
	}
	step()
	step()
	layer("standing", true)
	dx = 10.9
	tt.Frame()
	layer("moved", false)
	step()
	layer("standing again", true)
}
