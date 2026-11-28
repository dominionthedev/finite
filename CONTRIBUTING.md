# Contributing to Finite

## Principles

1. **Visuals first** — API should express composition, paint, and motion; SVG is the medium.
2. **Stdlib in core** — `doc`, `draw`, `geom`, `motion`, `widget`, `instance`, `decode`, `validate` stay dependency-free.
3. **Base before breadth** — strengthen what exists before adding parallel systems.
4. **Tests for exports** — every new exported type or function needs at least one test.

## Widget authoring

1. Implement `widget.Widget` (`Name`, `Render`).
2. Emit clean SVG fragments (no `<svg>` root).
3. Namespace internal ids with `widget.NewScope` / `NewScopeID`.
4. Inline defs inside the fragment.
5. Prefer `widget.Composite` when assembling larger pieces.
6. Wrap errors: `fmt.Errorf("pkg.Type: %w", err)`.

## API style

- Functional options for styling (`draw.Fill`, `draw.Animate`, …).
- Chainable builders where order matters (path, group transforms).
- Entry point for apps: `finite.New` → `*finite.Visual` (alias of `doc.Document`).
- Package docs should state purpose in the first sentence.

## Checks

```bash
go vet ./...
go test ./... -count=1
go build ./...
go build -o /tmp/finite-basic ./examples/basic
go build -o /tmp/finite-chart ./examples/chart
go build -o /tmp/finite-logo ./examples/logo
```

CI runs these on push/PR (Go 1.22 and 1.23).

## Docs

Update `docs/<package>.md` when you change exported behavior. Keep the README feature table honest (mark future work as planned, not done).
