// Package finite is the entry point for building visuals programmatically.
//
// Finite is a Go library for beautiful, animated visuals. SVG is the medium
// and system underneath — not a higher-level host product.
//
//	visual := finite.New(800, 600).WithBackground("#0a0a14")
//	visual.Layer("content").Add(draw.NewCircle(400, 300, 80, draw.Fill("#a78bfa")))
//	_ = visual.Export("out.svg")
//
// Core packages: doc (visual/layers), draw (geometry/paint/effects), geom,
// motion (declarative animation), widget/instance, decode/validate.
//
// Roadmap capabilities (library, not random add-ons): 3D-adjacent helpers,
// extensive styling, a JS side that can drive the same visual tree (e.g. GSAP),
// and ambitious raster→SVG tracing. Finite Studio (TUI) will sit on this API.
package finite

import "github.com/dominionthedev/finite/doc"

// Visual is a canvas for programmatic graphics. It is the primary type you
// build against. Rendering materializes the visual as SVG.
type Visual = doc.Document

// Layer is a named, ordered group within a visual.
type Layer = doc.Layer

// Renderable is anything that can be placed in a visual or layer.
type Renderable = doc.Renderable

// New creates a visual with the given viewport size in user units.
func New(width, height int) *Visual {
	return doc.NewDocument(width, height)
}
