package draw_test

import (
	"strings"
	"testing"

	"github.com/dominionthedev/finite/draw"
	"github.com/dominionthedev/finite/motion"
)

func TestShapeAnimate(t *testing.T) {
	c := draw.NewCircle(50, 50, 20,
		draw.Fill("#a78bfa"),
		draw.Animate(
			motion.Opacity("0", "1", "500ms"),
			motion.Rotate("0", "360", "50", "50", "2s", motion.WithRepeat(motion.RepeatForever)),
		),
	)
	svg, err := c.Render()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(svg, `attributeName="opacity"`) {
		t.Fatal(svg)
	}
	if !strings.Contains(svg, "animateTransform") {
		t.Fatal(svg)
	}
	if !strings.Contains(svg, "</circle>") {
		t.Fatal("expected non-self-closing for anim children")
	}
}

func TestGroupAnimate(t *testing.T) {
	g := draw.NewGroup(
		draw.GroupID("spin"),
		draw.GroupAnimate(motion.Rotate("0", "360", "0", "0", "3s", motion.WithRepeat(motion.RepeatForever))),
	)
	g.Add(draw.NewRect(0, 0, 10, 10, draw.Fill("#fff")))
	svg, err := g.Render()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(svg, "animateTransform") {
		t.Fatal(svg)
	}
}
