// Depth — isometric grid and oblique projection helpers.
//
// Run: go run ./examples/depth
package main

import (
	"fmt"
	"os"

	"github.com/dominionthedev/finite"
	"github.com/dominionthedev/finite/draw"
	"github.com/dominionthedev/finite/geom"
)

func main() {
	visual := finite.New(800, 500).
		WithBackground("#11111b").
		WithTitle("Finite depth helpers").
		WithRole("img")

	// Isometric block stack via IsoTile
	board := draw.NewGroup(draw.GroupID("iso-board"))
	for i := 0; i < 4; i++ {
		for j := 0; j < 4; j++ {
			x, y := geom.IsoTile(float64(i), float64(j), 0, 56, 28)
			g := draw.NewGroup(draw.GroupTransform(geom.Compose(
				geom.Translate(x, y),
				geom.Isometric(),
			)))
			shade := 0.45 + 0.1*float64((i+j)%4)
			g.Add(draw.NewRect(0, 0, 32, 32,
				draw.Fill("#89b4fa"),
				draw.FillOpacity(shade),
			))
			board.Add(g)
		}
	}
	// Elevated tile
	ex, ey := geom.IsoTile(1, 1, 1, 56, 28)
	up := draw.NewGroup(draw.GroupTransform(geom.Compose(
		geom.Translate(ex, ey),
		geom.Isometric(),
	)))
	up.Add(draw.NewRect(0, 0, 32, 32, draw.Fill("#f5c2e7")))
	board.Add(up)
	board.Translate(280, 280)
	visual.Layer("iso").Add(board)

	// Cabinet oblique sample
	cab := draw.NewGroup(
		draw.GroupID("cabinet-block"),
		draw.GroupTransform(geom.Compose(geom.Translate(80, 120), geom.Cabinet(30))),
	)
	cab.Add(
		draw.NewRect(0, 0, 80, 80, draw.Fill("#a6e3a1"), draw.Stroke("#94e2d5", 1)),
	)
	visual.Layer("oblique").Add(cab)

	visual.Layer("labels").Add(
		draw.NewText("isometric grid + elevation", 400, 60,
			draw.FontSize(16), draw.TextFill("#cdd6f4"), draw.Centered()),
		draw.NewText("cabinet oblique", 120, 230,
			draw.FontSize(12), draw.TextFill("#a6adc8"), draw.Centered()),
	)

	if err := visual.Export("depth.svg"); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("✦ exported depth.svg")
}
