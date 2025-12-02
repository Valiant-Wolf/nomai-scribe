package main

import (
	"github.com/tdewolff/canvas"
	"github.com/tdewolff/canvas/renderers"
)

func main() {
	// Create new canvas of dimension 100x100 mm
	c := canvas.New(100, 100)

	// Create a canvas context used to keep drawing state
	ctx := canvas.NewContext(c)

	path := canvas.Path{}

	clust := cluster{
		poly{
			verts: 5,
			buds: map[int]poly{
				1: poly{verts: 4},
			},
			out: 3,
		},
	}

	clustTwo := cluster{
		poly{
			verts: 6,
			buds: map[int]poly{
				1: poly{verts: 5},
				3: poly{verts: 4, out: 2},
			},
		},
	}

	scr := &Scribe{waldo{}, 10}
	scr.drawCluster(clust, &path)
	scr.drawCluster(clustTwo, &path)

	//glyph := Glyph{
	//	prev:        nil,
	//	attached:    false,
	//	startVertex: 0,
	//	shape:       shape.Pentagon,
	//	missing:     0,
	//	branches:    nil,
	//}
	//
	//glyph.Draw(&path, 0)

	ctx.SetStrokeColor(canvas.White)
	ctx.SetFillColor(canvas.Transparent)
	ctx.SetStrokeJoiner(canvas.RoundJoin)
	ctx.SetStrokeCapper(canvas.RoundCap)
	ctx.DrawPath(0, 50, &path)

	// Rasterize the canvas and write to a PNG file with 3.2 dots-per-mm (320x320 px)
	if err := renderers.Write("getting-started.png", c, canvas.DPMM(3.2)); err != nil {
		panic(err)
	}
}
