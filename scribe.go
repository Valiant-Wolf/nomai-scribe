package main

import (
	"fmt"
	"github.com/tdewolff/canvas"
	"math"
	"slices"
)

const tau = 2 * math.Pi
const hiBound = math.Pi / 8
const loBound = -hiBound
const loNudge = math.Pi / 8
const hiNudge = -loNudge

type Scribe struct {
	waldo waldo
	u     float64
}

type poly struct {
	verts   int
	gaps    []int
	buds    map[int]poly
	flowers []*poly
	out     int
}

type cluster struct {
	poly poly
}

func (s *Scribe) write(string []cluster) {

}

func (s *Scribe) drawCluster(cluster cluster, path *canvas.Path) {
	// draw an entry tab
	s.waldo = s.waldo.move(u)
	path.LineTo(s.waldo.x, s.waldo.y)

	fmt.Println("one", s.waldo.theta/math.Pi, (s.waldo.theta-tau)/math.Pi)

	if s.waldo.theta < math.Pi && s.waldo.theta > hiBound {
		fmt.Println("high")
		s.waldo = s.waldo.turn(hiNudge)
	} else if s.waldo.theta > math.Pi && s.waldo.theta-tau < loBound {
		fmt.Println("low")
		s.waldo = s.waldo.turn(loNudge)
	}

	fmt.Println("two", s.waldo.theta/math.Pi, (s.waldo.theta-tau)/math.Pi)

	// start by turning to look down edge 0 of the initial poly
	waldo := s.waldo.turn(normalAngle(cluster.poly.verts))

	// recursively draw the poly and move the scribe to the out position
	_, s.waldo = drawPoly(waldo, cluster.poly, path)
	path.MoveTo(s.waldo.x, s.waldo.y)

	// draw an exit tab

	fmt.Println("three", s.waldo.theta/math.Pi, (s.waldo.theta-tau)/math.Pi)

	if s.waldo.theta < math.Pi && s.waldo.theta > hiBound {
		fmt.Println("high")
		s.waldo = s.waldo.turn(hiNudge)
	} else if s.waldo.theta > math.Pi && s.waldo.theta-tau < loBound {
		fmt.Println("low")
		s.waldo = s.waldo.turn(loNudge)
	}

	fmt.Println("four", s.waldo.theta/math.Pi, (s.waldo.theta-tau)/math.Pi)

	s.waldo = s.waldo.move(u)
	path.LineTo(s.waldo.x, s.waldo.y)
}

func drawPoly(waldo waldo, poly poly, path *canvas.Path) (hasOut bool, out waldo) {
	turn := turnAngle(poly.verts)
	normal := normalAngle(poly.verts)

	for v := range poly.verts {
		if bud, ok := poly.buds[v]; ok {
			odlaw := waldo.turn(math.Pi + turnAngle(bud.verts))

			budHasOut, budOut := drawPoly(odlaw, bud, path)
			if budHasOut {
				hasOut, out = true, budOut
			}
		}

		if poly.out == v {
			out = waldo.turn(math.Pi - normal)
			hasOut = true
		}

		waldo = waldo.move(u)

		if slices.Contains(poly.gaps, v) {
			path.MoveTo(waldo.x, waldo.y)
		} else {
			path.LineTo(waldo.x, waldo.y)
		}

		waldo = waldo.turn(turn)
	}

	return
}

func turnAngle(verts int) float64 {
	if verts == 1 {
		return turnAngle(6)
	}

	return -tau / float64(verts)
}

func normalAngle(verts int) float64 {
	return (math.Pi + turnAngle(verts)) / 2
}
