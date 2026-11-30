package decode_test

import (
	"strings"
	"testing"

	"github.com/dominionthedev/finite/decode"
)

func TestBytesMinimalSVG(t *testing.T) {
	src := `<?xml version="1.0"?>
<svg xmlns="http://www.w3.org/2000/svg" width="200" height="100" viewBox="0 0 200 100">
  <circle cx="50" cy="50" r="40" fill="#a78bfa"/>
  <rect x="120" y="20" width="60" height="60" fill="#34d399"/>
</svg>`
	d, err := decode.Bytes([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	if d.Width != 200 || d.Height != 100 {
		t.Fatalf("size %dx%d", d.Width, d.Height)
	}
	out, err := d.Render()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "<circle") {
		t.Fatalf("missing circle in %s", out)
	}
	if !strings.Contains(out, "<rect") {
		t.Fatalf("missing rect in %s", out)
	}
}

func TestBytesViewBoxOnly(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 80 60">
  <g id="layer"><line x1="0" y1="0" x2="80" y2="60" stroke="#fff" stroke-width="1"/></g>
</svg>`
	d, err := decode.Bytes([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	out, err := d.Render()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "line") && !strings.Contains(out, "<g") {
		t.Fatalf("unexpected output: %s", out)
	}
}

func TestBytesInvalid(t *testing.T) {
	_, err := decode.Bytes([]byte(`not svg at all`))
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestRoundTripGroupAndShapeIDs(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" width="100" height="100" viewBox="0 0 100 100">
  <g id="layer-a" transform="translate(10,10)">
    <circle id="dot" cx="5" cy="5" r="4" fill="#a78bfa"/>
  </g>
</svg>`
	d, err := decode.Bytes([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	out, err := d.Render()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, `id="layer-a"`) {
		t.Fatalf("missing group id: %s", out)
	}
	if !strings.Contains(out, `id="dot"`) {
		t.Fatalf("missing shape id: %s", out)
	}
}
