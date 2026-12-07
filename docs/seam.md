# Seams

The TUI talks to git only through the contracts below. Each one is domain-neutral: nothing in
`internal/{ui,model1,model,view}` imports a resource API, and no seam names a resource type.

| Seam | Anchor | Git engine's job |
|------|--------|------------------|
| `resource.GVR` | `internal/resource/resource.go` | Resource address: `git/commits`, `git/branches`, `git/tags`, `git/refs`, `dir`, `aliases` |
| `Factory` | `internal/dao/types.go` | Read rows for a resource address |
| `Accessor` | `internal/dao/types.go`, registry `internal/dao/accessor.go`, generic `internal/dao/generic.go` | Per-resource reader, built from a `Factory` |
| `Renderer` | `internal/model1/types.go`, fan-out `internal/model1/helpers.go`, implementations `internal/render/` | Turn one git row object into a tabular row |
| `resource.Object` | `internal/resource/resource.go` | The row payload a renderer receives |
| `model.Matcher` | `internal/model/matcher.go` | Decide which rows a filter selects |
| `dao.Repo` | `internal/dao/repo.go` | Look up the rendered fields of one row |

## Namespace argument

Every seam that takes a namespace takes the **worktree path** instead. v1 serves the main worktree
only, so that argument is the repo root for all views; a linked worktree becomes another value of
the same argument, never another seam.

## `resource.GVR`

A string-backed type: group/version/resource, or a bare resource for the built-ins. It is the only
resource identity in the tree, and it is a value, so it is comparable, map-keyable and loggable
without conversion.

## `Factory`

```go
Get(gvr resource.GVR, path string, wait bool, sel any) (any, error)
List(gvr resource.GVR, ns string, wait bool, sel any) ([]any, error)
```

`wait` asks the store to block until it has a fresh answer. `sel` is untyped for now: the accessors
pass `nil`, and threading a matcher through it moves the matcher interface below `internal/model`,
which is deferred until the git engine implements `Factory`.

## `Accessor`

`Init(Factory, resource.GVR)` binds a reader to a factory; `List(ctx, ns)` and `Get(ctx, path)`
return `resource.Object` values, `GVR()` reports the address it serves. The registry
(`AccessorFor`) is empty by design: an unregistered resource falls back to the generic reader
(`dao.Resource`). Registration is the git engine's decision, one entry per resource that needs
bespoke behavior.

## `Renderer` and the row type

```go
Render(o resource.Object, ns string, row *Row) error
Header(ns string) Header
```

A renderer type-asserts the concrete payload it expects (`render.DirRes`, `render.AliasRes`, the
git rows to come) and returns `expected X, but got %T` on a mismatch. `resource.Object` is `any`:
the seam promises a payload, not a shape. It fills `Row.ID` (the store's stable row id — the view
selects and re-reads by it), `Row.Fields` (one string per header column) and optionally `Row.Age`.

## `model.Matcher`

```go
Matches(id string) bool
```

A view carries a matcher, the store resolves it. `model.LabelQuery` is the label expression behind
a `-l` filter (`ui.ExtractLabelSelector` wraps the raw query); label data lives in the store, so a
set label query selects no row outside one, and the empty query filters nothing.

## `dao.Repo`

```go
Get(ctx context.Context, path string) (map[string]any, error)
```

One method: the fields of a single row, by path. Views use it through `view.App.Repo()`; listing
goes through `Factory`/`Accessor`, never through this handle. `dao.NullRepo` is the not-yet-wired
implementation.
