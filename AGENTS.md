# Project rules for AI coding agents

`overdue` is a small Go command. It reads invoices from a CSV file and prints the unpaid ones that are past their due date.

## Commands

| Purpose | Command |
|---|---|
| All checks, run before you finish | `go vet ./... && go test ./...` |
| Format | `gofmt -w .` |
| Run with the sample data | `go run ./cmd/overdue -today 2026-12-31` |

## Layout

- `internal/invoice`: parsing and rules. No printing, no flags, no clock. The date comes in as an argument.
- `cmd/overdue`: flags, files and output only.
- `testdata/invoices.csv`: invented data. Tests depend on it, so do not change existing rows.

## Rules

- Money is `int64` cents. Never use floating point for an amount.
- An invoice that is due today is not overdue.
- A bad input row is an error that names the line. Never skip it.
- Use the standard library only. Ask before you add a dependency.
- A behaviour change needs a test that fails without the change.
- Change only the files that the task lists. If you need another file, stop and say why.
- Do not run `git commit` or `git push`. A person reviews the diff first.

## When you finish

Report the files you changed, each command you ran with its result, and anything you did not check.
