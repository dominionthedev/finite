# Module: validate

Audit Finite documents and raw SVG for structural problems.

## Checks

| Severity | Finding |
|----------|---------|
| **error** | Malformed / empty SVG |
| **error** | Duplicate `id` (includes guidance when layer names collide with child ids) |
| **error** | `url(#…)` references to missing ids |
| **warning** | Missing `xmlns` / `viewBox`; `role="img"` without `<title>` |
| **warning** | Zero-sized geometry |
| **info** | Unused paint servers / empty groups / summary counts |
| **info** | Layer list and reserved ids (`validate.Document`) |
| **info** | Empty layers |

## API

```go
report, err := validate.Document(visual)
if err != nil { /* render failed */ }
if !report.Valid() {
    fmt.Fprintln(os.Stderr, report)
}
for _, i := range report.Infos() {
    fmt.Println(i)
}
```

Also: `validate.SVG(raw string)` for markup not built through Finite.
