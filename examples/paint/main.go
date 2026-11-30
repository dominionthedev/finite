// Paint — gradients, filters, clip, mask, pattern, stroke polish.
//
// Run: go run ./examples/paint
package main

import (
	"fmt"
	"os"

	"github.com/dominionthedev/finite"
	"github.com/dominionthedev/finite/draw"
)

func main() {
	v := finite.New(720, 400).
		WithBackground("#0f0f14").
		WithTitle("Finite paint stack").
		WithRole("img")

	v.Layer("grad").Add(
		draw.NewRect(40, 40, 140, 140,
			draw.FillGradient(draw.Linear("lg", "0%", "0%", "100%", "100%",
				draw.S("0%", "#f472b6", 1), draw.S("100%", "#818cf8", 1),
			)),
			draw.WithFilter(draw.Shadow("sh", 4, 6, 8, "#000", 0.45)),
		),
		draw.NewCircle(280, 110, 55,
			draw.FillGradient(draw.Radial("rg", "40%", "35%", "60%",
				draw.S("0%", "#fff", 0.9), draw.S("100%", "#22d3ee", 0.2),
			)),
			draw.WithFilter(draw.Blur("b", 2)),
		),
	)

	v.Layer("pattern-clip").Add(
		draw.NewRect(360, 40, 140, 140,
			draw.FillPattern(draw.PatternStripes("stripes", 10, 4, "#c084fc")),
			draw.WithClip(draw.ClipRect("cr", 370, 50, 120, 120)),
			draw.Stroke("#e9d5ff", 1),
		),
	)

	v.Layer("mask").Add(
		draw.NewCircle(580, 110, 60,
			draw.Fill("#34d399"),
			draw.WithMask(draw.MaskRect("mr", 520, 80, 120, 60, "#fff")),
		),
	)

	v.Layer("stroke").Add(
		draw.NewPath(draw.NoFill(), draw.Stroke("#fbbf24", 3),
			draw.StrokeDash("12 6 2 6"), draw.StrokeLinecap("round"),
			draw.StrokeLinejoin("round"), draw.StrokeOpacity(0.85),
		).M(40, 280).L(200, 340).L(360, 260).L(520, 340).L(680, 300),
		draw.NewPolygon([]draw.Point{
			draw.Pt(600, 280), draw.Pt(680, 280), draw.Pt(640, 360),
		}, draw.Fill("#fb7185"), draw.FillOpacity(0.8), draw.FillRule("evenodd")),
	)

	if err := v.Export("paint.svg"); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("✦ exported paint.svg")
}
