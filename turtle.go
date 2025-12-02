package main

import "math"

type Turtle struct {
	X, Y, Theta float64
}

func (t *Turtle) turn(theta float64) {
	t.Theta = math.Mod(t.Theta+theta, 2*math.Pi)
	if t.Theta < 0 {
		t.Theta += 2 * math.Pi
	}
}

func (t *Turtle) move(dist float64) {
	t.X += dist * math.Cos(t.Theta)
	t.Y += dist * math.Sin(t.Theta)
}
