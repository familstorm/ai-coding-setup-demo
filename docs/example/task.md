# Task: add a behaviour

Goal: `overdue` can hide invoices that are only a few days late, with a new flag `-min-days N`.

Files you may change: `cmd/overdue/main.go`, `cmd/overdue/main_test.go`

Accept when:
- `-today 2026-12-31 -min-days 11` with the sample data lists INV-001 and INV-003, and the total is 1550.00
- the limit is included: an invoice that is exactly N days late is listed
- without the flag the output is the same as before
- `-min-days 0` and negative values are rejected with an error that names the flag; the default is 1
- existing tests pass without edits to what they expect

Out of scope: other flags, output formats, changes in `internal/invoice`

Check with: `go vet ./... && go test ./...`
