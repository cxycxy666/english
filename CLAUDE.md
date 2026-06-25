# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project

Wordbook CLI (`wb`) — a quiet, plain-text local command-line tool for studying English vocabulary. No images, animation, ASCII art, sound, or popups. Built for Windows + PowerShell first, but `go build` is cross-platform. The CET-4 wordbook is bundled in-repo; see [wordbooks/cet4.json](wordbooks/cet4.json) (source: [cuttlin/Vocabulary-of-CET-4](https://github.com/cuttlin/Vocabulary-of-CET-4)).

## Commands

All commands are run from the project root. PowerShell snippets are shown — Bash equivalents (`./bin/wb`) work the same.

```powershell
# Build (CI uses -ldflags "-s -w")
go build -o bin/wb.exe ./cmd/wb

# Run all tests (CI runs this on windows-latest with Go 1.24.x)
go test ./...

# Vet
go vet ./...

# Initialize a fresh data dir (creates wordbooks/, progress/plans/mistakes files, index)
.\bin\wb.exe init

# Package a Windows release zip
.\scripts\package.ps1
```

The script `scripts/package.ps1` locates `go.exe` from a few candidate paths and then runs `go test`, `go build` with `-ldflags "-s -w"`, and produces `dist/wordbook-cli-windows-amd64.zip`.

The app must be run from the project root so it can find `wordbook.json` and the JSON state files. CI is defined in [.github/workflows/ci.yml](.github/workflows/ci.yml).

If PowerShell shows mojibake for Chinese output, run `chcp 65001` and set `$OutputEncoding = [Console]::OutputEncoding = [Text.UTF8Encoding]::UTF8` first.

## Architecture

Layered Go module — entry point, CLI dispatcher, business logic, terminal I/O, JSON storage. Internal packages are not importable from outside the module.

```
cmd/wb/main.go              # entry point: wires cli.New(".", os.Stdin, os.Stdout, os.Stderr)
internal/cli/cli.go         # flag parsing + one cmd* method per subcommand
internal/app/service.go     # pure functions: plan building, progress/mistake state transitions, word selection
internal/store/             # JSON file read/write (Store), model types (WordbookMeta, Word, ProgressEntry, DailyPlan, MistakeEntry)
internal/terminal/study.go  # raw-key study loop; falls back to line-buffered mode when stdin is not a TTY
internal/terminal/space_*.go # build-tagged: Windows polls GetAsyncKeyState for space hold/release; non-Windows is toggle
```

### Data flow

- `main.go` constructs `cli.CLI` rooted at `.` and dispatches `os.Args[1:]` to `Run`.
- The CLI parses per-command flags with the stdlib `flag` package and delegates to `internal/app` for all state transformations. The CLI never mutates state directly — it only loads JSON, calls pure `app` functions, and saves the result.
- `internal/store` reads/writes JSON via a tmp-file + rename pattern (`saveJSON`) and creates empty arrays when files are missing (`loadJSONArrayOrEmpty`). The store is the only place that touches the filesystem.
- `internal/terminal` is the only place that uses `golang.org/x/term`. Study sessions work both interactively (raw mode, byte-by-byte reads) and piped (line-buffered, accepts "space" or `q` as words).

### State files (created on `wb init`)

- `wordbooks.index.json` — list of `WordbookMeta`; `default` points to the legacy `wordbook.json` and is preserved as-is for backward compatibility.
- `wordbooks/popular.json`, `wordbooks/cet4.json`, `wordbooks/custom.json` — word arrays (`[]` until populated).
- `progress.json` — `[]ProgressEntry` keyed by `bookId + word`; status is one of `new | planned | learning | tested | mastered`.
- `daily-plans.json` — `[]DailyPlan`; the in-memory order is reshuffled on each `study --today` without rewriting the file.
- `mistakes.json` — `[]MistakeEntry`; `resolved: true` entries are skipped by `review`/`test --mistakes` and `stats`.

### Plan selection rule (`app.selectPlanWords`)

Primary pool: unlearned words (`LearnedAt == 0`). Fallback pool: learned but not yet mastered words. The plan fills from primary first, then fallback; the count of fallback words used is returned so the CLI can print `filled with N learned words` (see `cmdPlan`).

### Mastery rule

In `app.MarkTest`: status becomes `mastered` only when `TestCorrectCount >= 3 && TestWrongCount == 0`. Learning mode never auto-promotes to `mastered`.

### Adding words

`cmdAdd` rejects any `--book` value other than `custom` — this is a deliberate guard against mutating the bundled CET-4 or default wordbooks. New entries get `sourceLanguage: "en"`, `targetLanguage: "zh-CN"`, a fresh `id`, and `createdAt` from `time.Now().UnixMilli()`.

### Testing

Tests live next to the code (`*_test.go`) and use stdlib `testing` only. No external test deps. The CLI test file is `internal/cli/cli_test.go`. When adding CLI command tests, note that `Run` reads from the working directory — tests construct `cli.New(t.TempDir(), ...)` to keep state isolated.

## Code style (from CONTRIBUTING.md)

- Quiet, plain text UI. Never add images, ASCII art, animations, sound, or popups.
- Prefer stdlib; the only direct dep is `golang.org/x/term` (plus its indirect `golang.org/x/sys`).
- Keep JSON file formats backward compatible.
- PR checklist: `go test ./...` passes, `.\scripts\package.ps1` succeeds on Windows, README/USAGE updated for user-facing changes, error messages short and clear.
