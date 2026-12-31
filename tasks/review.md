# Task: review a change (read only)

Review the diff: <branch, commit or file list>

Look for, in this order:
1. Wrong results: money, dates, limits, sort order.
2. Bad input that is accepted or skipped without an error.
3. Behaviour that has no test.
4. Rules in `AGENTS.md` that the change breaks.

For each finding give the file and line, an input that shows the problem, and the result you expect. Do not report style that `gofmt` accepts. If you find nothing, say so and list what you checked.

Do not change files.
