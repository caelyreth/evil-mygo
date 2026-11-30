package ui

import (
	"math"
	"time"
)

const (
	// A wheel's notches ride an overdamped spring of two time constants.
	// wheelSlow is its slow one: a notch sets off on it alone, so the
	// content goes toward where the notches take it at a speed that is
	// that distance over wheelSlow, and slows as a glide does, by the
	// same part of itself in each moment, rather than braking into place.
	// wheelTake is its quick one, by which speed brought from elsewhere,
	// as a pull's return at an edge, joins the glide.
	wheelSlow = 100 * time.Millisecond
	wheelTake = 25 * time.Millisecond
	// The spring rests where the eye can no longer tell.
	wheelSettle = float32(0.25)
	wheelStill  = float32(8)
)

// WheelSpring carries one axis of a mouse wheel's notches to what they
// scroll, a frame at a time, so a notch does not jump its whole distance
// at once: each sets off at once and glides to rest, and a run of them
// reads as one motion. A notch turned the other way drops the travel still
// to come, so the wheel answers at once. Scroll containers glide their
// notches on it; a view that owns its offset can too, taking what Step
// hands over each frame.
type WheelSpring struct {
	// position is how far the spring has come, and to how far it goes,
	// velocity how fast, in DIPs a second, and updated when it was last
	// stepped.
	position, to, velocity float32
	updated                time.Time
	moving                 bool
	// lastTurn is when the wheel last turned.
	lastTurn time.Time
}

// Turn adds a notch of delta at now.
func (w *WheelSpring) Turn(delta float32, now time.Time) {
	if delta == 0 {
		return
	}
	if !w.moving {
		w.position, w.velocity, w.updated = w.to, 0, now
	}
	w.lastTurn = now
	if remaining := w.to - w.position; remaining*delta < 0 {
		// Turned back: the travel still to come the old way stops where
		// the content is, and the notch goes on from there.
		w.to, w.velocity = w.position+delta, 0
	} else {
		w.to += delta
	}
	// It sets off at once on the glide, or keeps the speed it has if
	// that is more.
	if glide := (w.to - w.position) / seconds32(wheelSlow); w.velocity*sign32(glide) < abs32(glide) {
		w.velocity = glide
	}
	w.limit()
	w.moving = w.to != w.position || w.velocity != 0
}

// Carry has the spring go on from since, at velocity where that is not 0,
// as a view taking over motion already under way, as a pull at its edge,
// has it.
func (w *WheelSpring) Carry(since time.Time, velocity float32) {
	w.updated = since
	if velocity != 0 {
		w.velocity = velocity
		w.limit()
	}
}

// Step is the travel the spring hands over by now, and whether it still
// moves; at rest it hands over nothing.
func (w *WheelSpring) Step(now time.Time) (float32, bool) {
	if !w.moving {
		return 0, false
	}
	if w.updated.IsZero() {
		w.updated = now
	}
	dt := now.Sub(w.updated)
	if dt <= 0 {
		return 0, true
	}
	w.updated = now
	// Overdamped, solved exactly over dt as its two decays: what goes at
	// the glide's speed stays on the slow one, the rest dies on the quick.
	t := float64(dt.Seconds())
	slow, quick := -1/wheelSlow.Seconds(), -1/wheelTake.Seconds()
	x, v := float64(w.position-w.to), float64(w.velocity)
	b := (v - slow*x) / (quick - slow)
	a := x - b
	es, eq := math.Exp(slow*t), math.Exp(quick*t)
	next := w.to + float32(a*es+b*eq)
	w.velocity = float32(slow*a*es + quick*b*eq)
	delta := next - w.position
	w.position = next
	if abs32(w.to-w.position) <= wheelSettle && abs32(w.velocity) <= wheelStill {
		delta += w.Finish()
	}
	return delta, w.moving
}

// Finish hands over at once the travel still to come, and rests.
func (w *WheelSpring) Finish() float32 {
	if !w.moving {
		return 0
	}
	rest := w.to - w.position
	w.position, w.velocity, w.moving = w.to, 0, false
	return rest
}

// Moving reports whether notches are still on their way.
func (w *WheelSpring) Moving() bool { return w.moving }

// Remaining is the travel still to come.
func (w *WheelSpring) Remaining() float32 {
	if !w.moving {
		return 0
	}
	return w.to - w.position
}

// Velocity is how fast the spring goes, in DIPs a second.
func (w *WheelSpring) Velocity() float32 { return w.velocity }

// Quiet is how long the wheel has been still at now.
func (w *WheelSpring) Quiet(now time.Time) time.Duration {
	if w.lastTurn.IsZero() {
		return 0
	}
	return now.Sub(w.lastTurn)
}

// Cancel stops the notches where they are, letting the rest of their
// travel go.
func (w *WheelSpring) Cancel() { *w = WheelSpring{} }

// limit keeps the spring no faster than reaching where it goes without
// passing it allows: the quick decay's speed over what is left.
func (w *WheelSpring) limit() {
	bound := abs32(w.to-w.position) / seconds32(wheelTake)
	w.velocity = max(-bound, min(w.velocity, bound))
}

func seconds32(d time.Duration) float32 { return float32(d.Seconds()) }

func sign32(v float32) float32 {
	switch {
	case v > 0:
		return 1
	case v < 0:
		return -1
	}
	return 0
}
