package main

import (
	"github.com/tdewolff/canvas"
	"hal/shape"
	"math"
)

type Glyph struct {
	prev        *Glyph
	attached    bool
	startVertex byte
	shape       shape.Shape
	missing     byte
	branches    []*Glyph
}

const u = 10

func (g *Glyph) Draw(path *canvas.Path, theta float64) {
	turtle := &Turtle{path.Pos().X, path.Pos().Y, theta}

	switch g.shape {
	case shape.Line:
	case shape.Square:
		g.drawSquare(turtle, path)
	case shape.Pentagon:
		g.drawPentagon(turtle, path)
	case shape.Hexagon:
	case shape.Octagon:
	}
}

func (g *Glyph) drawSquare(t *Turtle, p *canvas.Path) {
	t.move(2 * u)
	p.LineTo(t.X, t.Y)

	ang := -math.Pi / 2
	t.turn(math.Pi / 4)
	t.move(u)
	p.LineTo(t.X, t.Y)
	t.turn(ang)
	t.move(u)
	p.LineTo(t.X, t.Y)
	t.turn(ang)
	t.move(u)
	p.LineTo(t.X, t.Y)
	t.turn(ang)
	t.move(u)
	p.LineTo(t.X, t.Y)
}

func (g *Glyph) drawPentagon(t *Turtle, p *canvas.Path) {
	t.move(2 * u)
	p.LineTo(t.X, t.Y)

	ang := -2 * math.Pi / 5
	t.turn(1.5 * math.Pi / 5)
	t.move(u)
	p.LineTo(t.X, t.Y)
	t.turn(ang)
	t.move(u)
	p.LineTo(t.X, t.Y)
	t.turn(ang)
	t.move(u)
	p.LineTo(t.X, t.Y)
	t.turn(ang)
	t.move(u)
	p.LineTo(t.X, t.Y)
}
