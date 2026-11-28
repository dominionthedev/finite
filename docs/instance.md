# Module: instance

Place `widget.Widget` values on a visual with geometric transforms.

## API

```go
inst := instance.At(w, x, y,
    instance.WithScale(1.2),
    instance.WithRotation(15),
)
visual.Layer("ui").Add(inst)
```

### Options

| Option | Effect |
|--------|--------|
| `WithScale(s)` | Uniform local scale |
| `WithScaleXY(sx, sy)` | Non-uniform local scale |
| `WithRotation(deg)` | Local rotation (degrees) |
| `WithRotationAround(deg, cx, cy)` | Local rotation about a point |
| `WithTransform(m)` | Replace local matrix |

Local transforms run first; then the instance is translated to `(x, y)`.

`Instance` implements `doc.Renderable`.
