# Module: doc

Visual canvas (`doc.Document`, aliased as `finite.Visual`), layers, and rendering.

## Core types

### `Renderable`

```go
type Renderable interface {
    Render() (string, error)
}
```

### `Document`

- Viewport, viewBox, background, a11y (`WithTitle`, `WithRole`, …)
- Root content via `Add`
- Named layers via `Layer` / `Layers` / `LayerNames`
- Shared defs via `AddDef`
- Structure for tooling: `Outline()`, `ReservedIDs()`
- Output: `Render`, `Bytes`, `Export`

```go
visual := finite.New(800, 600).WithBackground("#0a0a14")
visual.Layer("content").Add(draw.NewCircle(400, 300, 80, draw.ID("orb"), draw.Fill("#a78bfa")))
```

**Layer names become SVG `id`s.** Do not reuse them as `GroupID` or `draw.ID` values.

### `Outline` / `ReservedIDs`

```go
for _, n := range visual.Outline() {
    // n.Kind: "root" | "layer"
    // n.Name, n.Count
}
ids := visual.ReservedIDs() // layer names reserved in the SVG
```

### `Layer`

Named group of renderables. Prefer layers for z-order and structure.
