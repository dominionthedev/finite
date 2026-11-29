# Module: geom

Foundation for positioning and transformation in Finite.

Provides a 2D affine matrix type and helpers so transforms are composed in code
instead of by concatenating SVG transform strings.

## Core types

### `Matrix`

SVG/CSS affine matrix:

```
| a  c  e |
| b  d  f |
| 0  0  1 |
```

- `Identity`, `Translate`, `Scale`, `ScaleUniform`, `Rotate`, `RotateAround`, `SkewX`, `SkewY`
- `Mul`, `TransformPoint`, `String`

### `Transform` builder

```go
tf := geom.NewTransform().
    Translate(100, 80).
    Rotate(30).
    ScaleUniform(1.2)
m := tf.Matrix()
```

### 3D-adjacent (depth) helpers

Affine-only cues for depth — not a 3D engine.

| API | Purpose |
|-----|---------|
| `Isometric()` / `IsometricAngle(deg)` | Isometric-style matrix |
| `Dimetric(hx, vy)` | Unequal axis foreshortening |
| `Cabinet(deg)` / `Cavalier(deg)` | Oblique projections |
| `Oblique(deg)` | Simple horizontal skew |
| `IsoTile(i,j,k,tw,th)` | Grid index → 2D isometric point |
| `IsoWorld(x,y,z,s)` | 3D point → isometric 2D |
| `ObliqueWorld(x,y,z,deg,depthScale)` | 3D point → oblique 2D |
| `DepthScale(factor)` | Uniform scale as distance cue |
| `Elevation(k, tileH)` | Raise a layer in iso space |

```go
// Place a tile on an isometric grid
x, y := geom.IsoTile(2, 1, 0, 64, 32)
g := draw.NewGroup(draw.GroupTransform(geom.Compose(
    geom.Translate(x, y),
    geom.Isometric(),
)))
```

## Integration

- `draw.Group`: `GroupTransform`, chainable `Translate` / `Rotate` / `Scale`
- `draw.Transform(m)` on shapes
- `instance` placement uses `geom.Matrix`
