# tagfix

Keyboard-only TUI utility for browsing directories and repairing corrupted ID3 tag encodings (Mojibake).

## Build & Test

```bash
make build   # go build -o bin/tagfix .
make test    # go test ./...
make clean   # rm -rf bin/
```

## Project Structure

```
main.go              # Entry point, CLI arg parsing, Bubble Tea program init
model.go             # State: cwd, entries, cursor, offset, modal, selected, error, prevDir
view.go              # lipgloss rendering: title bar, file list, status bar, modal dialog
update.go            # MVU update: keyboard nav, dir loading, tag writing, error handling
pkg/encoding/        # FixEncoding: UTF-8 mojibake → Latin-1 bytes → Windows-1251 decode
  encoding.go
  encoding_test.go
pkg/tags/            # MP3 tag read/write
  tags.go
```

## Dependencies

- `github.com/charmbracelet/bubbletea` — TUI framework (MVU pattern)
- `github.com/charmbracelet/lipgloss` — terminal styling
- `github.com/dhowden/tag` — tag reading (ID3v1, ID3v2.2/2.3/2.4, MP4, FLAC, OGG)
- `golang.org/x/text` — charmap encoding (Windows-1251 decoder)

## Architecture (MVU)

- **Model** (`model.go`): Cursor position, file entries, modal state, errors, previous directory name for parent-nav positioning
- **Update** (`update.go`): Key events dispatched via `tea.KeyMsg`; async dir loading and tag saving via `tea.Cmd`
- **View** (`view.go`): Three blocks (title, scrollable content, status bar) plus optional centered modal overlay

## Key Behaviors

- **Keyboard-only**: `↑↓/jk` navigate, `Home`/`End` jump to list extremities, `PgUp`/`PgDn` scroll by page, `Space` toggle MP3 selection, `Enter` on dir to cd, `Enter` on MP3 (no selection) to open fix modal, `Enter` on MP3 (with selections) to open bulk fix modal, `Enter` in modal to save, `Esc` to cancel, `q/Ctrl+C` to quit
- **Mouse ignored**: `tea.MouseMsg` returns no-op
- **Directory listing**: Shows `..`, then sorted dirs with `/` prefix, then sorted MP3 files as `Artist - Album - Title`
- **MP3 with empty tags**: Shows raw filename instead of `-  -`
- **Status bar**: Shows raw filename when MP3 is selected, selection count in bulk mode, blank for directories
- **Modal**: Vertically centered box showing current tags and FixEncoding-applied tags; bulk modal shows sorted `filename: Artist - Album - Title` for all selected files

## Encoding Fix

`FixEncoding(s)` solves Cyrillic mojibake: treats the UTF-8 string's runes as
Latin-1 bytes, then decodes those bytes as Windows-1251 via
`charmap.Windows1251.NewDecoder()`. Tested transformation: `"Ãåðîè÷åñêàÿ"` → `"Героическая"`.

## Tag Writing

`tags.Write` constructs a raw ID3v2.3 tag manually (no library dependency for
writing):
1. Opens original file read-only
2. Builds ID3v2.3 header + TPE1/TALB/TIT2 frames (UTF-8 encoded)
3. Writes tag to temp file, copies audio data after it
4. Preserves original permissions, atomically renames temp over original
