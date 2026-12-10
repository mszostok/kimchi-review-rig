# Rig test repository

CI knobs for the ci-gated-code-reviewer rig. Commit and push these files on a PR branch:

- `FAIL` present → the required `unit-tests` job fails.
- `ADVISORY_FAIL` present → the advisory job fails (GitHub: not a required check; GitLab: `allow_failure: true`).
- `SLEEP` contains seconds → how long `unit-tests` runs (default 45), to push while CI is pending.

## Sign

`Sign(a int) int` returns the sign of an integer:

| Input | Return value |
| --- | --- |
| `a < 0` | `-1` |
| `a == 0` | `0` |
| `a > 0` | `1` |

```go
app.Sign(-42) // -1
app.Sign(0)   // 0
app.Sign(42)  // 1
```
