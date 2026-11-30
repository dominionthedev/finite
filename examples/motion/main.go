// Motion — declarative SMIL on shapes and groups.
//
// Run: go run ./examples/motion
package main

import (
	"fmt"
	"os"

	"github.com/dominionthedev/finite"
	"github.com/dominionthedev/finite/draw"
	"github.com/dominionthedev/finite/motion"
)

func main() {
	v := finite.New(600, 360).
		WithBackground("#020617").
		WithTitle("Finite motion").
		WithRole("img")

	v.Layer("pulse").Add(
		draw.NewCircle(150, 180, 40,
			draw.Fill("#38bdf8"),
			draw.Animate(
				motion.Opacity("0.35", "1", "1s", motion.WithRepeat(motion.RepeatForever)),
				motion.Attr("r", "28", "48", "1s", motion.WithRepeat(motion.RepeatForever)),
			),
		),
	)

	spin := draw.NewGroup(
		draw.GroupID("spin-root"),
		draw.GroupAnimate(motion.Rotate("0", "360", "0", "0", "3s", motion.WithRepeat(motion.RepeatForever))),
	)
	spin.Translate(400, 180)
	spin.Add(
		draw.NewRect(-30, -30, 60, 60, draw.Fill("#a78bfa")),
		draw.NewCircle(0, 0, 8, draw.Fill("#fef3c7")),
	)
	v.Layer("spin").Add(spin)

	v.Layer("labels").Add(
		draw.NewText("opacity + radius", 150, 260, draw.FontSize(12), draw.TextFill("#94a3b8"), draw.Centered()),
		draw.NewText("group rotate", 400, 260, draw.FontSize(12), draw.TextFill("#94a3b8"), draw.Centered()),
	)

	if err := v.Export("motion.svg"); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("✦ exported motion.svg")
}
