# ascii-art

A CLI tool written in Go that renders text as large ASCII art using banner font files.

## Usage

```bash
go run . [STRING] [BANNER]
```

| Argument | Required | Description |
|----------|----------|-------------|
| `STRING` | Yes | Text to render |
| `BANNER` | No | Banner font: `standard`, `shadow`, `thinkertoy` (default: `standard`) |

## Examples

```bash
go run . "Hello"
go run . "Hello" shadow
go run . "Hello" thinkertoy
go run . "Hello\nWorld"
```

**Rendering "Hello" with the standard banner:**

```
 _    _          _   _          
| |  | |        | | | |         
| |__| |   ___  | | | |   ___   
|  __  |  / _ \ | | | |  / _ \  
| |  | | |  __/ | | | | | (_) | 
|_|  |_|  \___| |_| |_|  \___/  
                                
                                
```

## Input Handling

- `\n` in the input string renders each segment as a separate ASCII art block
- Empty string `""` prints a single blank line
- Supports all printable ASCII characters (codes 32–126)

## Banner Files

Three banner fonts are included in the `banners/` directory:

- `standard.txt` — clean block letters
- `shadow.txt` — letters with drop shadows
- `thinkertoy.txt` — decorative style using symbols

Each banner file maps 95 printable ASCII characters, each rendered as 8 lines of art.

## Project Structure

```
ascii-art/
  main.go           — entry point, argument handling, validation
  banner.go         — reads and parses banner files into a character map
  render.go         — renders input strings as ASCII art
  utils.go          — shared validation helpers
  banner_test.go    — table-driven tests for the banner parser
  render_test.go    — table-driven tests for the renderer
  banners/
    standard.txt
    shadow.txt
    thinkertoy.txt
```

## Running Tests

```bash
go test ./... -v
```

## Error Handling

Invalid argument count:
```bash
go run .              # exits 1: usage: go run . [STRING] [BANNER]
go run . a b c        # exits 1: usage: go run . [STRING] [BANNER]
```

Invalid banner name:
```bash
go run . "Hello" bold # exits 1: invalid banner
```

Invalid characters (outside printable ASCII range):
```bash
go run . "héllo"      # exits 1: invalid character detected
```

## Requirements

- Go 1.18 or later
- Banner files must be present in a `banners/` subdirectory relative to the working directory

## Author

Innocent Ekwueme(GO_dev)