# pixkit

Pixkit is a terminal image editor written in Go. It uses the Kitty graphics
protocol to display images inside a compatible terminal.

## Requirements

- Go 1.24 or newer
- Kitty, WezTerm, or another Kitty graphics protocol compatible terminal

## Run

```bash
go run . path/to/image.png
```

Use an optional second path to save edits somewhere else:

```bash
go run . path/to/image.png path/to/edited.png
```

Press `Ctrl+S` to save, `Ctrl+Z` to undo, `Ctrl+Y` to redo, and `Esc` or
`Ctrl+C` to exit.

## Development

```bash
go test ./...
go vet ./...
go build ./...
```

See [CONTRIBUTING.md](CONTRIBUTING.md) before opening a pull request.
