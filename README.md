# Finite

**Programmable visuals in Go. SVG is the medium.**

Finite is a library for building **beautiful, animated visuals** from code.
You compose structure, paint, and motion; Finite materializes clean SVG.

A later **Finite Studio** TUI will use this same API. Planned library
capabilities (not separate products): deeper 3D-adjacent helpers, richer
styling, a JS companion that can drive the visual tree (e.g. GSAP), and
raster→SVG tracing.

[![CI](https://github.com/dominionthedev/finite/actions/workflows/ci.yml/badge.svg)](https://github.com/dominionthedev/finite/actions/workflows/ci.yml)

## Install

```bash
go get github.com/dominionthedev/finite@latest
```

Requires Go 1.22+.

## Quick start

```go
package main

import (
	"github.com/dominionthedev/finite"
	"github.com/dominionthedev/finite/draw"
	"github.com/dominionthedev/finite/motion"
)

func main() {
	visual := finite.New(800, 600).
		WithBackground("#0a0a14").
		WithTitle("Pulse").
		WithRole("img")

	visual.Layer("content").Add(
		draw.NewCircle(400, 300, 72,
			draw.Fill("#a78bfa"),
			draw.Animate(
				motion.Opacity("0.4", "1", "1.2s", motion.WithRepeat(motion.RepeatForever)),
			),
		),
	)

	_ = visual.Export("output.svg")
}
```

```bash
go run ./examples/basic
```

## What you get

| Area | Capabilities |
|------|----------------|
| **Visual** | Canvas, layers, groups, viewBox, export / `Bytes` |
| **Geometry** | Affine matrices; isometric / dimetric / cabinet / cavalier; grid & world projection |
| **Drawing** | Circle, ellipse, rect, line, path (incl. arcs), polygon, polyline, text |
| **Paint** | Fill / stroke (dash, cap, join, opacity), fill-rule, gradients, patterns |
| **Effects** | Filters (blur, glow, shadow, noise), clip paths, masks |
| **Motion** | Declarative SMIL via `motion` + `draw.Animate` |
| **Components** | Widgets, ID `Scope`, `Composite`, `instance` placement |
| **Quality** | Validate (ids, layers, refs), decode with id round-trip, document outline |
| **A11y** | Title, desc, role, aria on document and elements |

Core packages use the **standard library only**.

## Packages

| Package | Role |
|---------|------|
| [`finite`](./finite.go) | Entry: `New` → `Visual` |
| [`doc`](./docs/doc.md) | Visual/document, layers, viewBox, a11y |
| [`draw`](./docs/draw.md) | Shapes, text, paint, effects, groups |
| [`geom`](./docs/geom.md) | Affine transforms |
| [`motion`](./docs/motion.md) | Declarative animation |
| [`widget`](./docs/widget.md) | Reusable components |
| [`instance`](./docs/instance.md) | Place widgets with transforms |
| [`decode`](./docs/decode.md) | Import SVG |
| [`validate`](./docs/validate.md) | Audit output |

## Examples

```bash
go run ./examples/showcase  # full claim demo
go run ./examples/depth     # isometric + cabinet
go run ./examples/paint     # gradients, filters, clip, mask, pattern
go run ./examples/motion    # SMIL animation
go run ./examples/kitchen   # every package + decode round-trip
go run ./examples/basic
go run ./examples/logo
go run ./examples/chart
```

## Design notes

- **Visuals first** — think composition and motion; SVG is the representation.
- **Stable structure** — ids and a clear tree support tooling and a future JS side.
- **No dependency creep** — core stays stdlib-only so Studio and embedders stay light.

## Contributing

See [CONTRIBUTING.md](./CONTRIBUTING.md). Run `go test ./...` and keep examples building.

## License

[MIT](./LICENSE)
