# Rig test repository

CI knobs for the ci-gated-code-reviewer rig. Commit and push these files on a PR branch:

- `FAIL` present → the required `unit-tests` job fails.
- `ADVISORY_FAIL` present → the advisory job fails (GitHub: not a required check; GitLab: `allow_failure: true`).
- `SLEEP` contains seconds → how long `unit-tests` runs (default 45), to push while CI is pending.

## FAQ

### How do I make the required and advisory CI jobs fail?

Add a `FAIL` file to fail the required `unit-tests` job. Add an `ADVISORY_FAIL` file to fail the advisory `lint` job without blocking the PR.

### How do I keep CI running while I push more changes?

Add a `SLEEP` file containing the number of seconds that `unit-tests` should wait before checking for `FAIL`. If `SLEEP` is absent, the job waits 45 seconds.
