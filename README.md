# tagfix

Keyboard-only TUI utility for browsing directories and repairing corrupted ID3 tag encodings (Mojibake) in MP3 files.

Fixes tags where Cyrillic text was double-encoded (UTF-8 → Latin-1 → Windows-1251 mismatch), restoring readable artist, album, and title metadata.

## Features

- **Directory browser** — navigate your music library with familiar keyboard controls
- **Individual fix** — preview and apply encoding repair to a single MP3
- **Bulk fix** — select multiple files and fix them all at once
- **Selective fix** — choose which tags to repair (artist, album, title) independently
- **Parent nav memory** — pressing `..` places the cursor on the directory you came from
- **Raw ID3v2.3 writing** — preserves non-tag frames and rewrites only TPE1/TALB/TIT2

## Installation

```bash
go install github.com/comfyprog/tagfix@latest
```

Or clone and build:

```bash
git clone https://github.com/comfyprog/tagfix.git
cd tagfix
make build
./bin/tagfix
```

## Usage

Run from any directory to start browsing:

```bash
tagfix
```

### Key Bindings

| Key | Action |
|---|---|
| `↑` / `k` | Move cursor up |
| `↓` / `j` | Move cursor down |
| `Home` | Jump to first entry |
| `End` | Jump to last entry |
| `PgUp` | Scroll up one page |
| `PgDn` | Scroll down one page |
| `Space` | Toggle MP3 selection (bulk mode) |
| `Enter` (dir) | Enter directory / go to parent via `..` |
| `Enter` (MP3, no selection) | Open fix modal |
| `Enter` (MP3, with selections) | Open bulk fix modal |
| `Tab` / `Shift+Tab` | Switch focus between fix checkboxes |
| `Space` (in modal) | Toggle fix checkbox |
| `Enter` (in modal) | Apply fixes and save |
| `Esc` | Cancel / close modal |
| `q` / `Ctrl+C` | Quit |

## How It Works

### Encoding Fix

Mojibake occurs when Cyrillic text encoded as Windows-1251 is interpreted as Latin-1, then re-encoded to UTF-8. The resulting garbled text (e.g. `Ãåðîè÷åñêàÿ`) is repaired by reversing the process:

1. Interpret each UTF-8 rune as a Latin-1 byte
2. Decode those bytes as Windows-1251

Transformation: `"Ãåðîè÷åñêàÿ"` → `"Героическая"`

### Tag Writing

tagfix writes ID3v2.3 tags by:
1. Reading the original file to discover existing ID3 frames
2. Replacing TPE1 (artist), TALB (album), and TIT2 (title) frames with fixed UTF-8 values
3. Preserving all other frames (COMM, APIC, etc.)
4. Writing to a temp file and atomically renaming to avoid data loss

## Development

```bash
make build   # go build -o bin/tagfix .
make test    # go test ./...
make clean   # rm -rf bin/
```

## Dependencies

- [bubbletea](https://github.com/charmbracelet/bubbletea) — TUI framework
- [lipgloss](https://github.com/charmbracelet/lipgloss) — terminal styling
- [dhowden/tag](https://github.com/dhowden/tag) — ID3 tag reading (read-only)
- [golang.org/x/text](https://pkg.go.dev/golang.org/x/text) — Windows-1251 decoder

## License

MIT
