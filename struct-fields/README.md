# struct-fields

Expected failures for required non-nil fields.

```bash
gon check fields.gon
# fields.gon:10:6: error GN002: missing required non-nil field Config.Name
# fields.gon:11:19: error GN001: cannot assign nil to non-nil field Config.Name
```
