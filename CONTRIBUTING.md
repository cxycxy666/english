# Contributing

Thanks for helping improve Wordbook CLI.

## Development

```powershell
go test ./...
go build -o bin/wb.exe ./cmd/wb
```

Run the app from the project root so it can find `wordbook.json` and the JSON state files.

## Code Style

- Keep the terminal UI quiet and plain text.
- Do not add images, ASCII Art, sound, animation, or popup windows.
- Prefer standard library packages unless a dependency clearly simplifies terminal or platform behavior.
- Keep JSON file formats backward compatible where possible.

## Pull Request Checklist

- `go test ./...` passes.
- `.\scripts\package.ps1` succeeds on Windows.
- README or `docs/USAGE.md` is updated for user-facing changes.
- New commands keep error messages short and clear.
