# Result of the example task

Codex CLI ran [task.md](task.md) in this repository on 31 December 2026. It read `AGENTS.md`, changed the two files that the task allows, and stopped without a commit. Claude Code then checked the result with the commands below.

## What changed

- `cmd/overdue/main.go`: the `-min-days` flag, 9 lines added and 1 changed
- `cmd/overdue/main_test.go`: two new tests

## Checks after the agent finished

| Check | Result |
|---|---|
| `go vet ./... && go test ./...` | Pass |
| New tests with the old `main.go` | Both fail, so they do test the change |
| `-min-days 11` | INV-001 and INV-003, total 1550.00 |
| `-min-days 12` | INV-001 only, so the limit is exact |
| `-min-days 0` | Error: `-min-days must be at least 1` |
| Files outside the task | None changed |

## One problem on the way

The agent's first test run failed with `Access is denied`: its sandbox could not write to the default Go build cache. It set `GOCACHE` to a temporary folder and ran the checks again. If you see this on Windows, do the same.
