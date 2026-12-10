# Rig test repository

CI knobs for the ci-gated-code-reviewer rig. Commit and push these files on a PR branch:

- `FAIL` present → the required `unit-tests` job fails.
- `ADVISORY_FAIL` present → the advisory job fails (GitHub: not a required check; GitLab: `allow_failure: true`).
- `SLEEP` contains seconds → how long `unit-tests` runs (default 45), to push while CI is pending.

## Usage

Within package `app`, call `Add` with two `int` arguments and use the returned sum:

```go
result := Add(2, 3)
fmt.Println(result) // 5
```
