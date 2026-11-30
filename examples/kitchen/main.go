// Kitchen sink — touches every Finite package in one program.
//
// Run: go run ./examples/kitchen
package main

import (
	"fmt"
	"os"

	"github.com/dominionthedev/finite"
	"github.com/dominionthedev/finite/decode"
	"github.com/dominionthedev/finite/draw"
	"github.com/dominionthedev/finite/geom"
	"github.com/dominionthedev/finite/instance"
	"github.com/dominionthedev/finite/motion"
	"github.com/dominionthedev/finite/validate"
	"github.com/dominionthedev/finite/widget"
)

type mark struct{}

func (mark) Name() string { return "mark" }
func (mark) Render() (string, error) {
	return draw.NewCircle(0, 0, 12, draw.Fill("#f472b6")).Render()
}

func main() {
	v := finite.New(640, 400).
		WithBackground("#181825").
		WithTitle("Kitchen sink").
		WithDescription("Every core package exercised once.").
		WithRole("img")

	v.Layer("geom").Add(
		draw.NewGroup(draw.GroupTransform(geom.Compose(
			geom.Translate(120, 200),
			geom.IsometricAngle(30),
		))).Add(draw.NewRect(0, 0, 40, 40, draw.Fill("#89b4fa"))),
	)

	v.Layer("draw").Add(
		draw.NewEllipse(320, 120, 50, 30,
			draw.FillGradient(draw.Linear("k-lg", "0%", "0%", "100%", "0%",
				draw.S("0%", "#f38ba8", 1), draw.S("100%", "#cba6f7", 1),
			)),
			draw.WithFilter(draw.Blur("k-b", 1.5)),
			draw.Animate(motion.Opacity("0.7", "1", "2s", motion.WithRepeat(motion.RepeatForever))),
		),
		draw.NewPolyline([]draw.Point{draw.Pt(40, 360), draw.Pt(320, 320), draw.Pt(600, 360)},
			draw.Stroke("#a6e3a1", 2), draw.StrokeDash("4 3")),
	)

	v.Layer("widget").Add(instance.At(mark{}, 520, 120, instance.WithScale(1.5)))
	v.Layer("widget").Add(instance.At(
		widget.NewComposite("pair2", []widget.Widget{
			widget.Static{N: "a", Content: `<rect width="20" height="20" rx="4" fill="#fab387"/>`},
		}),
		480, 280,
	))

	report, err := validate.Document(v)
	if err != nil || !report.Valid() {
		fmt.Fprintln(os.Stderr, "validate:", err, report)
		os.Exit(1)
	}

	svg, err := v.Bytes()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	again, err := decode.Bytes(svg)
	if err != nil {
		fmt.Fprintln(os.Stderr, "decode:", err)
		os.Exit(1)
	}
	if _, err := again.Render(); err != nil {
		fmt.Fprintln(os.Stderr, "decode render:", err)
		os.Exit(1)
	}

	if err := v.Export("kitchen.svg"); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("✦ exported kitchen.svg (decode round-trip ok)")
}
