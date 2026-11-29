package geom_test

import (
	"math"
	"testing"

	"github.com/dominionthedev/finite/geom"
)

func TestIsometricAngleMatchesDefault(t *testing.T) {
	a := geom.Isometric()
	b := geom.IsometricAngle(30)
	pts := [][2]float64{{0, 0}, {10, 0}, {0, 10}, {7, 3}}
	for _, p := range pts {
		x1, y1 := a.TransformPoint(p[0], p[1])
		x2, y2 := b.TransformPoint(p[0], p[1])
		if math.Abs(x1-x2) > 1e-9 || math.Abs(y1-y2) > 1e-9 {
			t.Fatalf("point %v: %v,%v vs %v,%v", p, x1, y1, x2, y2)
		}
	}
}

func TestIsoTileOrigin(t *testing.T) {
	x, y := geom.IsoTile(0, 0, 0, 64, 32)
	if x != 0 || y != 0 {
		t.Fatalf("got %v,%v", x, y)
	}
	x, y = geom.IsoTile(1, 0, 0, 64, 32)
	if x != 32 || y != 16 {
		t.Fatalf("i=1: got %v,%v", x, y)
	}
	x, y = geom.IsoTile(0, 0, 1, 64, 32)
	if x != 0 || y != -32 {
		t.Fatalf("k=1: got %v,%v", x, y)
	}
}

func TestIsoWorld(t *testing.T) {
	sx, sy := geom.IsoWorld(0, 0, 0, 10)
	if sx != 0 || sy != 0 {
		t.Fatalf("origin %v,%v", sx, sy)
	}
	sx, sy = geom.IsoWorld(1, 0, 0, 10)
	if sx != 10 || sy != 5 {
		t.Fatalf("x unit %v,%v", sx, sy)
	}
}

func TestObliqueWorldCabinet(t *testing.T) {
	// z should pull both x and y when angle is 45 and depth 0.5
	sx, sy := geom.ObliqueWorld(0, 0, 10, 45, 0.5)
	if sx <= 0 || sy <= 0 {
		t.Fatalf("expected positive recession, got %v,%v", sx, sy)
	}
}

func TestCabinetNotIdentity(t *testing.T) {
	m := geom.Cabinet(45)
	if m.IsIdentity() {
		t.Fatal("cabinet should not be identity")
	}
}

func TestElevation(t *testing.T) {
	m := geom.Elevation(2, 16)
	_, y := m.TransformPoint(0, 0)
	if y != -32 {
		t.Fatalf("y=%v", y)
	}
}

func TestDepthScale(t *testing.T) {
	m := geom.DepthScale(0.8)
	x, y := m.TransformPoint(10, 10)
	if math.Abs(x-8) > 1e-9 || math.Abs(y-8) > 1e-9 {
		t.Fatalf("got %v,%v", x, y)
	}
}
