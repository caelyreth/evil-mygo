package ui

import (
	"math"
	"time"
)

const (
	// A wheel's notches ride a unit mass on a critically damped spring,
	// in DIPs a second squared per DIP: a new run of notches begins on the
	// softer begin spring, notches in a run take the regular one, and a
	// wheel slowing down the slow one, so the motion lands softly.
	wheelSpringBegin    = float32(600)
	wheelSpringRegular  = float32(650)
	wheelSpringSlowdown = float32(250)
	// wheelNewGesture is the quiet that begins a new run, and
	// wheelSlowdownMin and wheelSlowdownRatio tell a wheel slowing down: a
	// gap of at least the minimum, and at least the ratio of the one
	// before it.
	wheelNewGesture    = 100 * time.Millisecond
	wheelSlowdownMin   = 25 * time.Millisecond
	wheelSlowdownRatio = 2
	// wheelStart is how fast a notch sets off, as a part of the speed at
	// which the spring would just reach where it goes without passing it:
	// at once, so the content answers the wheel, yet not so fast that a
	// run of notches pulses.
	wheelStart = float32(0.5)
	// The spring rests where the eye can no longer tell.
	wheelSettle = float32(0.25)
	wheelStill  = float32(8)
)

// WheelSpring carries one axis of a mouse wheel's notches to what they
// scroll, a frame at a time, so a notch does not jump its whole distance
// at once: each sets off at once and lands softly, and a run of them reads
// as one motion. A notch turned the other way drops the travel still to
// come, so the wheel answers at once. Scroll containers glide their
// notches on it; a view that owns its offset can too, taking what Step
// hands over each frame.
type WheelSpring struct {
	// position is how far the spring has come, and to how far it goes,
	// velocity how fast, in DIPs a second, spring how stiffly, and
	// updated when it was last stepped.
	position, to, velocity, spring float32
	updated                        time.Time
	moving                         bool
	// lastTurn and lastGap time the wheel's cadence, for its spring, and
	// turns counts its notches.
	lastTurn time.Time
	lastGap  time.Duration
	turns    int
}

// Turn adds a notch of delta at now.
func (w *WheelSpring) Turn(delta float32, now time.Time) {
	if delta == 0 {
		return
	}
	if !w.moving {
		w.position, w.velocity, w.updated = w.to, 0, now
	}
	w.spring = w.cadence(now)
	if remaining := w.to - w.position; remaining*delta < 0 {
		// Turned back: the travel still to come the old way stops where
		// the content is, and the notch goes on from there.
		w.to, w.velocity = w.position+delta, 0
	} else {
		w.to += delta
	}
	if start := wheelStart * w.omega() * (w.to - w.position); w.velocity*sign32(start) < abs32(start) {
		w.velocity = start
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
	seconds := float32(dt.Seconds())
	omega := w.omega()
	x := w.position - w.to
	v := w.velocity
	if x == 0 {
		v = 0
	} else if bound := omega * abs32(x); abs32(v) > bound {
		v = sign32(v) * bound
	}
	// Critically damped, solved exactly over dt: the spring comes to
	// where it goes without passing it.
	carry := v + omega*x
	decay := float32(math.Exp(float64(-omega * seconds)))
	next := w.to + (x+carry*seconds)*decay
	w.velocity = (v - omega*carry*seconds) * decay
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

// cadence picks the spring for a notch at now after the wheel's last
// turns.
func (w *WheelSpring) cadence(now time.Time) float32 {
	gap := w.Quiet(now)
	spring := wheelSpringRegular
	switch {
	case w.turns == 0 || gap >= wheelNewGesture:
		spring = wheelSpringBegin
	case w.lastGap > 0 && gap >= wheelSlowdownMin && gap >= w.lastGap*wheelSlowdownRatio:
		spring = wheelSpringSlowdown
	}
	w.lastTurn, w.lastGap, w.turns = now, gap, w.turns+1
	return spring
}

func (w *WheelSpring) omega() float32 { return float32(math.Sqrt(float64(w.spring))) }

// limit keeps the spring no faster than reaching where it goes without
// passing it allows.
func (w *WheelSpring) limit() {
	bound := w.omega() * abs32(w.to-w.position)
	w.velocity = max(-bound, min(w.velocity, bound))
}

func sign32(v float32) float32 {
	switch {
	case v > 0:
		return 1
	case v < 0:
		return -1
	}
	return 0
}
