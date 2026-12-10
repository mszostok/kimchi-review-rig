# Rig test repository

CI knobs for the ci-gated-code-reviewer rig. Commit and push these files on a PR branch:

- `FAIL` present → the required `unit-tests` job fails.
- `ADVISORY_FAIL` present → the advisory job fails (GitHub: not a required check; GitLab: `allow_failure: true`).
- `SLEEP` contains seconds → how long `unit-tests` runs (default 45), to push while CI is pending.

## Usage

Run the calculator with `go run ./cmd/calc <op> <a> <b>`, where `<op>` is one of `add`, `sub`, `mul`, or `div`, and both operands are integers.

```console
$ go run ./cmd/calc add 2 3
5
$ go run ./cmd/calc sub 2 3
-1
$ go run ./cmd/calc mul 4 5
20
$ go run ./cmd/calc div 7 2
3
```

Bad input and division by zero print an error to stderr and exit with status 2.
