# annotate

Gon **v1.33**: `gon annotate` finds the `!` that Gon can prove in existing code.
By default it prints a diff and a report and writes nothing.

```
annotate/
├── go.mod
├── internal/store/store.go   # plain Go, no ! anywhere
├── cmd/app/main.go           # its only caller
└── suggestions.json          # positions proposed by a person or a model
```

## Preview

```bash
cd annotate
gon annotate ./...
# -	items map[string]*Item
# +	items !map[string]*Item
# -func New() *Store {
# +func New() !*Store {
# -func Default() *Store {
# +func Default() !*Store {
# -func First(s *Store) *Item {
# +func First(s !*Store) *Item {
# …: claim, not written: parameter it of Store.Put !*Item: an exported method (callable through an interface)
# …: contradicted: parameter it of Label !*Item: the code compares it with nil: …
# gon annotate: proven 4 (2 results, 1 parameters, 1 fields); claims 1 …; rejected 0 …; contradicted 1 …
# exit 0
```

- `New` returns a composite literal, so its result is proven. `Default` returns
  `New()`, so it is proven next, and then the parameter of `First`.
- `Get` and the result of `First` may be nil and stay as they are.

## Write

```bash
gon annotate --write ./...    # writes internal/store/store.gon, leaves store.go alone
gon check --strict ./...      # ok
gon transpile ./...           # store.go comes back byte for byte the same
```

Only a `!` is ever added, so the program does not change. The `.gon` is ignored by
git here; delete it to start again.

## Suggestions

Gon never runs a model. `gon annotate --facts ./...` prints every position and the
evidence for it as JSON, for a model or a person to read. Their answer goes through
the same gate:

```bash
gon annotate --suggestions suggestions.json ./...
```

| Suggestion | Outcome | Why |
|------------|---------|-----|
| `result 1 of New` | **proven** | Gon derives it itself; `--write` writes it |
| `parameter it of Store.Put` | **claim** | nothing breaks, but callers that Gon does not check may exist; listed, never written |
| `result 1 of First` | **rejected** | it adds a GN001: `Get` may return nil |
| `parameter it of Label` | **contradicted** | `Label` checks `it` for nil itself |

`scripts/check-annotate.sh` runs all of this on a temporary copy.

Spec: [rfc-ai-annotate.md](https://github.com/daniel-juvito/gon/blob/v1.33.0/docs/rfc-ai-annotate.md)

Requires Gon **v1.33.0+**.
