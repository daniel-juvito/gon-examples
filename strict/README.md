# strict

Gon **v1.32**: `--strict` makes a run that has any warning exit 1. Without it,
warnings alone exit 0.

```bash
gon check warn.gon
# warn.gon:13:5: warning GW001: cfg is non-nil; comparison with nil is always false
# exit 0

gon check --strict warn.gon
# the same line
# exit 1
```

Shows:

- **Only the exit code changes.** The diagnostic is still a `warning`, in the
  human lines and in `--json`.
- It works for `gon check`, its alias `gon vet`, and `gon scan`. `transpile`,
  `build`, `convert` and `lsp` do not take it.

Use it in CI once a module has no warnings left, to keep it that way.

Requires Gon **v1.32.0+**.
