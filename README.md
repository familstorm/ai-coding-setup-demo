# AI coding setup demo

[![ci](https://github.com/familstorm/ai-coding-setup-demo/actions/workflows/ci.yml/badge.svg)](https://github.com/familstorm/ai-coding-setup-demo/actions/workflows/ci.yml)

A small Go project set up so that Claude Code or Codex can work in it: project rules, task templates, and one task that an agent ran from start to finish.

It shows what I deliver when I set up an AI coding tool in a repository. The app is only there to have something real to work on, and all the data is invented.

## What is in the setup

| File | Purpose |
|---|---|
| [AGENTS.md](AGENTS.md) | Commands, layout and rules. Codex reads it by itself |
| [CLAUDE.md](CLAUDE.md) | Points Claude Code to the same rules, so there is one copy |
| [tasks/](tasks) | Templates for a feature, a bug and a review |
| [docs/example/](docs/example) | A filled-in task and its checked result |

## Run the app

You need Go 1.26 or later.

```sh
git clone https://github.com/familstorm/ai-coding-setup-demo.git
cd ai-coding-setup-demo
go test ./...
go run ./cmd/overdue -today 2026-12-31
```

```text
NUMBER   CUSTOMER        DAYS  AMOUNT
INV-001  Example Bakery  46    1250.00
INV-003  Example Bakery  11    300.00
INV-005  Test Florist    3     75.25
TOTAL    3 overdue             1625.25
```

## Give an agent a task

You need your own Claude Code or Codex account.

1. Copy a template from `tasks/` and fill it in. [docs/example/task.md](docs/example/task.md) shows how much detail is enough.
2. Start the tool in this folder and give it the file:

   ```sh
   claude "Do the task in docs/example/task.md"
   codex "Do the task in docs/example/task.md"
   ```

3. Read `git diff`, run `go vet ./... && go test ./...`, and commit it yourself.

The example task is already done on `main`. To run it again, start from the commit before it:

```sh
git switch -c try-it 0b96d2f
```

## Use it in your own project

Copy `AGENTS.md`, `CLAUDE.md` and `tasks/`. Then replace the commands, the layout and the rules with yours. Keep a rule only if breaking it has cost you time.

## Contact

Hoa Pham, [familstorm.com](https://familstorm.com)

[MIT license](LICENSE)
