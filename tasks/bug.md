# Task: fix a bug

What happens: <exact command and its output>

What should happen: <expected output>

Steps:
1. Write a test that fails for this reason. Show the failure.
2. Find the cause and say it in one or two sentences.
3. Fix the cause with the smallest change. Show the test passing.

Files you may change: <list>

Out of scope: refactoring and other bugs. List other bugs in the report.

Check with: `go vet ./... && go test ./...`
