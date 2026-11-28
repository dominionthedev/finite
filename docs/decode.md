# Module: decode

Import existing SVG into Finite’s document model.

## API

```go
d, err := decode.File("icon.svg")
// or
d, err := decode.Bytes(svgBytes)
```

Supports common elements (shapes, groups, text, basic transforms) and re-injects
`<defs>` as raw fragments. Round-trip is best-effort: Finite is primarily an
authoring library; decode exists so you can start from existing markup.

Prefer `validate.Document` after decode when integrity matters.
