package geom

import "math"

// Depth helpers produce 2D affine transforms and projections that suggest
// three-dimensional form. They are not a 3D engine: everything remains SVG’s
// 2D affine model (rotate, scale, skew, translate).
//
// Use these for isometric diagrams, cabinet/cavalier oblique views, and simple
// depth cues. True projective perspective is outside affine SVG transforms;
// for vanishing-point work, position elements with Project* helpers instead.

// IsometricAngle returns an isometric-style projection with a configurable
// ground rotation (degrees). Isometric() is equivalent to IsometricAngle(30).
func IsometricAngle(degrees float64) Matrix {
	return Compose(
		Rotate(degrees),
		SkewX(-degrees),
		Scale(1, math.Sqrt(3)/2),
	)
}

// Dimetric returns a simple dimetric-style projection (unequal axis foreshortening).
// horizontalScale applies to X; verticalScale to Y (typical values ~0.5–1).
func Dimetric(horizontalScale, verticalScale float64) Matrix {
	if horizontalScale == 0 {
		horizontalScale = 1
	}
	if verticalScale == 0 {
		verticalScale = 0.5
	}
	return Compose(
		SkewX(-30),
		Scale(horizontalScale, verticalScale),
	)
}

// Cabinet returns a cabinet oblique projection: receding axis at degrees,
// depth scaled by 1/2 (common technical-illustration convention).
func Cabinet(degrees float64) Matrix {
	return Compose(SkewX(degrees), Scale(1, 0.5))
}

// Cavalier returns a cavalier oblique projection: receding axis at degrees,
// depth unscaled (full length).
func Cavalier(degrees float64) Matrix {
	return SkewX(degrees)
}

// IsoTile maps a unit grid step (i, j) on an isometric ground plane to 2D,
// using tile width/height in user units. k is vertical stack height (up).
//
//	x = (i - j) * tileW/2
//	y = (i + j) * tileH/2 - k * tileH
func IsoTile(i, j, k, tileW, tileH float64) (x, y float64) {
	x = (i - j) * tileW / 2
	y = (i+j)*tileH/2 - k*tileH
	return x, y
}

// IsoWorld projects a 3D point (x, y, z) into 2D isometric screen space.
// y is up. Uses a standard game-style isometric basis with scale s
// (pixels per world unit on the ground axes).
//
//	sx = (x - z) * s
//	sy = (x + z) * s/2 - y * s
func IsoWorld(x, y, z, s float64) (sx, sy float64) {
	sx = (x - z) * s
	sy = (x+z)*s/2 - y*s
	return sx, sy
}

// ObliqueWorld projects (x, y, z) with an oblique receding axis.
// y is up; z recedes at angle degrees with depthScale (0.5 = cabinet, 1 = cavalier).
func ObliqueWorld(x, y, z, degrees, depthScale float64) (sx, sy float64) {
	rad := degrees * math.Pi / 180
	sx = x + z*depthScale*math.Cos(rad)
	sy = y + z*depthScale*math.Sin(rad)
	return sx, sy
}

// DepthScale returns a uniform scale matrix useful as a faux-depth cue
// (e.g. farther layers scaled slightly down). factor 1 = no change.
func DepthScale(factor float64) Matrix {
	return ScaleUniform(factor)
}

// Elevation raises a layer in isometric space by k tile steps (negative y).
func Elevation(k, tileH float64) Matrix {
	return Translate(0, -k*tileH)
}
