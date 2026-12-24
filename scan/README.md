# scan

Gon **v1.31**: `gon scan` checks existing `.go` files as `gon check` would check
the same files renamed to `.gon`. It needs no conversion and never writes a file.

```
scan/
├── go.mod
├── cache/cache.go                               # plain Go library
├── annotations/gonexample.local/scan/cache.gna  # its contracts
└── app/
    ├── main.go                                  # plain Go: the findings are here
    ├── main_test.go                             # skipped
    └── names_gen.go                             # skipped (generated)
```

```bash
cd scan
gon scan ./...
# app/main.go:11:5: warning GW001: c is non-nil; comparison with nil is always false
# app/main.go:14:8: error   GN001: cannot pass nil as non-nil argument 1 to gonexample.local/scan/cache.Cache.Put
# app/main.go:17:5: warning GW001: seen is non-nil; comparison with nil is always false
# app/main.go:21:8: warning GW002: no .gna annotation for gonexample.local/scan/cache.Cache.Get; treating as ordinary
# exit 1

gon scan ./cache   # ok
gon check ./...    # exit 2: there are no .gon files here
```

Shows:

- **Contracts come from `.gna`** (or from an imported package's `.gon`), since
  plain Go cannot carry a `!`. `New`'s result and `Put`'s parameter are declared
  in `cache.gna`.
- **Some findings need no contract.** `seen` is bound non-nil by `make`, so its
  nil check is dead code.
- **GW002** says that the package has a `.gna` but `Get` is not in it. `Get` may
  return nil, so its result stays ordinary.
- **Test files and generated files are skipped.** `main_test.go` and
  `names_gen.go` both pass nil to `Put` and are not reported. Naming one of them
  (`gon scan app/names_gen.go`) is a usage error, exit 2.

To add `!` to code like this, see [`annotate/`](../annotate/).

Requires Gon **v1.31.0+**.
