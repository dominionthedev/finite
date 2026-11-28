# Module: motion

Declarative animation for Finite visuals. Animations attach to shapes and groups
and emit SVG SMIL.

## Why SMIL in Go

Finite’s Go API builds an animatable visual tree. SMIL travels with the SVG.
A future JS side can also target the same stable ids (e.g. with GSAP); motion
in Finite does not block that — it defines structure the browser can drive.

## API

```go
draw.NewCircle(50, 50, 20,
    draw.Fill("#a78bfa"),
    draw.Animate(
        motion.Opacity("0", "1", "500ms"),
        motion.Rotate("0", "360", "50", "50", "2s", motion.WithRepeat(motion.RepeatForever)),
    ),
)
```

Helpers: `Opacity`, `Rotate`, `Translate`, `Scale`, `Attr`.  
Options: `WithBegin`, `WithRepeat`, `WithFreeze`, `WithValues`, `WithEasing`.

Groups: `draw.GroupAnimate(...)`.
