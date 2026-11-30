package draw_test

import (
	"strings"
	"testing"

	"github.com/dominionthedev/finite/draw"
)

func TestFillStrokeOpacityAndRule(t *testing.T) {
	r := draw.NewRect(0, 0, 10, 10,
		draw.Fill("#fff"),
		draw.FillOpacity(0.5),
		draw.FillRule("evenodd"),
		draw.Stroke("#000", 2),
		draw.StrokeOpacity(0.25),
	)
	svg, err := r.Render()
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`fill-opacity="0.5000"`,
		`fill-rule="evenodd"`,
		`stroke-opacity="0.2500"`,
	} {
		if !strings.Contains(svg, want) {
			t.Fatalf("missing %s in %s", want, svg)
		}
	}
}

func TestShapeID(t *testing.T) {
	c := draw.NewCircle(1, 2, 3, draw.ID("orb"), draw.Fill("#fff"))
	svg, err := c.Render()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(svg, `id="orb"`) {
		t.Fatal(svg)
	}
}
