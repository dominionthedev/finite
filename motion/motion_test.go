package motion_test

import (
	"strings"
	"testing"

	"github.com/dominionthedev/finite/motion"
)

func TestOpacityAnim(t *testing.T) {
	a := motion.Opacity("0", "1", "800ms", motion.WithFreeze())
	s := a.Render()
	if !strings.Contains(s, `attributeName="opacity"`) {
		t.Fatal(s)
	}
	if !strings.Contains(s, `from="0"`) || !strings.Contains(s, `to="1"`) {
		t.Fatal(s)
	}
	if !strings.Contains(s, `dur="800ms"`) {
		t.Fatal(s)
	}
}

func TestRotateLoop(t *testing.T) {
	a := motion.Rotate("0", "360", "50", "50", "2s", motion.WithRepeat(motion.RepeatForever))
	s := a.Render()
	if !strings.Contains(s, "animateTransform") {
		t.Fatal(s)
	}
	if !strings.Contains(s, `type="rotate"`) {
		t.Fatal(s)
	}
	if !strings.Contains(s, `repeatCount="indefinite"`) {
		t.Fatal(s)
	}
}

func TestAttr(t *testing.T) {
	a := motion.Attr("r", "0", "40", "1s")
	if !strings.Contains(a.Render(), `attributeName="r"`) {
		t.Fatal(a.Render())
	}
}
