package instance_test

import (
	"strings"
	"testing"

	"github.com/dominionthedev/finite/geom"
	"github.com/dominionthedev/finite/instance"
	"github.com/dominionthedev/finite/widget"
)

type stub struct{}

func (stub) Name() string { return "stub" }
func (stub) Render() (string, error) {
	return `<circle cx="0" cy="0" r="5" fill="#fff"/>`, nil
}

func TestAtTranslate(t *testing.T) {
	inst := instance.At(stub{}, 100, 50)
	svg, err := inst.Render()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(svg, "translate") {
		t.Fatalf("expected translate in %s", svg)
	}
	if !strings.Contains(svg, "<circle") {
		t.Fatal(svg)
	}
}

func TestAtScaleRotation(t *testing.T) {
	inst := instance.At(stub{}, 10, 20,
		instance.WithScale(2),
		instance.WithRotation(90),
	)
	svg, err := inst.Render()
	if err != nil {
		t.Fatal(err)
	}
	// Local scale/rotate then translate into place
	if !strings.Contains(svg, "transform=") {
		t.Fatal(svg)
	}
	m := inst.Transform()
	if m == geom.Identity() {
		t.Fatal("expected non-identity transform")
	}
}

func TestWithTransform(t *testing.T) {
	inst := instance.At(stub{}, 0, 0, instance.WithTransform(geom.ScaleUniform(3)))
	if inst.Transform().A != 3 {
		t.Fatalf("scale not applied: %+v", inst.Transform())
	}
}

func TestWidgetFunc(t *testing.T) {
	w := widget.Static{N: "x", Content: `<rect width="1" height="1"/>`}
	inst := instance.At(w, 5, 5)
	svg, err := inst.Render()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(svg, "<rect") {
		t.Fatal(svg)
	}
}
