# Module: draw

The `draw` module contains the primitive SVG shapes, text, and styling options.

## Shapes

- `Circle`: `<circle>` element.
- `Ellipse`: `<ellipse>` element.
- `Rect`: `<rect>` element (supports rounded corners).
- `Line`: `<line>` element.
- `Path`: `<path>` element with a fluent builder API (`M`, `L`, `H`, `V`, `C`, `Q`, `A`, `Z`).
- `Polygon` / `Polyline`: point-list shapes (`draw.Pt`, `draw.Point`).

## Text

- `Text`: Styled `<text>` element with support for alignment, font properties, and filters.

## Styling (Options)

Finite uses a functional options pattern for styling:
- `Fill(color string)`
- `FillGradient(g fillProvider)`
- `Stroke(color string, width float64)` / `NoFill()`
- `StrokeDash` / `StrokeLinecap` / `StrokeLinejoin`
- `Opacity(v float64)` / `FillOpacity` / `StrokeOpacity` / `FillRule`
- `WithFilter(f *Filter)`
- `WithClip(c *ClipPath)`
- `WithMask(m *Mask)`
- `FillPattern(p *Pattern)`
- `Transform(m geom.Matrix)` / `TransformString(t string)`
- `Title` / `Desc` / `AriaLabel` / `Role` (accessibility)
- `Animate(anims ...*motion.Anim)` — declarative motion (see motion package)

## Gradients

- `Linear(id, x1, y1, x2, y2 string, stops ...Stop)`
- `Radial(id, cx, cy, r string, stops ...Stop)`

## Filters

- `Blur(id string, stdDev float64)`
- `Glow(id string, radius float64)`
- `Noise(id string, frequency float64, octaves int, blendMode string)`
- `Shadow(id string, dx, dy, blur float64, color string, opacity float64)`


## Groups

`Group` is the primary composition primitive inside a document or layer.

```go
g := draw.NewGroup(draw.GroupID("cluster"), draw.GroupOpacity(0.9))
g.Translate(100, 80).Rotate(15)
g.Add(
    draw.NewCircle(0, 0, 20, draw.Fill("#a78bfa")),
    draw.NewCircle(30, 0, 12, draw.Fill("#c4b5fd")),
)
canvas.Add(g)
```

Options: `GroupID`, `GroupTransform`, `GroupTransformString`, `GroupOpacity`, `GroupFilter`, `GroupClip`, `GroupMask`, `GroupAnimate`.
Chainable methods: `Add`, `Translate`, `Rotate`, `RotateAround`, `Scale`, `ScaleUniform`, `SetTransform`.


## Clip paths

Restrict painting to a region:

```go
draw.NewRect(0, 0, 200, 200,
    draw.Fill("#a78bfa"),
    draw.WithClip(draw.ClipCircle("c1", 100, 100, 80)),
)
```

Helpers: `ClipCircle`, `ClipRect`, `ClipPathData`, `NewClipPath`.  
`.ObjectBoundingBox()` switches units.

## Masks

Luminance-based visibility (white = show, black = hide):

```go
draw.NewCircle(50, 50, 40,
    draw.Fill("#34d399"),
    draw.WithMask(draw.MaskRect("m1", 0, 0, 100, 50, "#fff")),
)
```

`MaskGradient` inlines a gradient for soft falloff / vignette.

## Patterns

Tiled fills via `FillPattern`:

```go
draw.NewRect(0, 0, 200, 200,
    draw.FillPattern(draw.PatternDots("dots", 12, 2, "#6366f1")),
)
```

Helpers: `PatternDots`, `PatternStripes`, `NewPattern`.
