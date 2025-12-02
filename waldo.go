package main

import "math"

type waldo struct {
	x, y, theta float64
}

func (w waldo) turn(theta float64) (v waldo) {
	v.x, v.y = w.x, w.y
	v.theta = math.Mod(w.theta+theta, 2*math.Pi)
	if v.theta < 0 {
		v.theta += 2 * math.Pi
	}
	return
}

func (w waldo) move(dist float64) (v waldo) {
	v.theta = w.theta
	v.x += w.x + (dist * math.Cos(w.theta))
	v.y += w.y + (dist * math.Sin(w.theta))
	return
}
