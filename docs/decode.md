# Module: decode

Import existing SVG into Finite’s document model.

## API

```go
d, err := decode.File("icon.svg")
// or
d, err := decode.Bytes(svgBytes)
```

Preserves common shapes, groups (including `id` / transform / opacity), text,
and re-injects `<defs>` as raw fragments. Shape and group **ids** round-trip so
tooling and a JS side can keep stable targets.

Layers are an authoring concept: decoded markup lands on the document root
(and nested groups), not as Finite layers. Round-trip is best-effort.

Prefer `validate.Document` after decode when integrity matters.
