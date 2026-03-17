# ASCII Art Justify

A Go CLI application that generates ASCII art from text input with support for multiple banner styles and text alignment options (left, right, center, justify).

## Features

- **Multiple Banner Styles**: Choose from `standard`, `shadow`, or `thinkertoy` ASCII art fonts
- **Text Alignment**: Align output to the `left` (default), `right`, `center`, or `justify`
- **Terminal-Aware**: Automatically detects terminal width for proper alignment
- **Newline Support**: Use `\\n` in your text to create multi-line ASCII art
- **Clean Architecture**: Modular design with separate packages for art generation and alignment logic

## Installation

```bash
# Clone the repository
git clone <repository-url>
cd ascii-art-justify

# Run with Go (requires Go 1.22.2 or later)
go run . [OPTION] [STRING] [BANNER]
```

## Usage

### Basic Usage

```bash
# Generate ASCII art with default (standard) banner
go run . "Hello"

# Use a specific banner style
go run . "Hello" shadow
go run . "Hello" thinkertoy

# Align text (requires 4 arguments)
go run . --align=center "Hello World" standard
go run . --align=right "Hello" shadow
go run . --align=justify "Hello World" thinkertoy
```

### Command Syntax

```
go run . [OPTION] [STRING] [BANNER]
```

| Argument | Description                                                                          | Required                  |
| -------- | ------------------------------------------------------------------------------------ | ------------------------- |
| `OPTION` | Alignment flag: `--align=left`, `--align=right`, `--align=center`, `--align=justify` | No (defaults to left)     |
| `STRING` | The text to convert to ASCII art                                                     | Yes                       |
| `BANNER` | Banner style: `standard`, `shadow`, `thinkertoy`                                     | No (defaults to standard) |

### Multi-line Text

Use `\\n` to create line breaks in your ASCII art:

```bash
go run . "Hello\\nWorld" standard
go run . --align=center "Line 1\\nLine 2" shadow
```

## Alignment Options

- **left** (default): Aligns text to the left edge of the terminal
- **right**: Aligns text to the right edge of the terminal
- **center**: Centers text in the terminal
- **justify**: Distributes text evenly across the terminal width (requires at least 2 words)

## Project Structure

```
ascii-art-justify/
├── main.go                    # Entry point - CLI argument parsing
├── go.mod                     # Go module definition
├── README.md                  # This file
├── banners/                   # ASCII art font files
│   ├── standard.txt          # Standard ASCII font
│   ├── shadow.txt            # Shadow ASCII font
│   └── thinkertoy.txt        # Thinkertoy ASCII font
└── tree/                      # Core logic package
    ├── art-generator.go       # ASCII art generation logic
    ├── ascii-justify.go       # Text alignment calculations
    └── ascii-justify_test.go  # Unit tests
```

## Architecture

### Packages

- **`main`**: Handles CLI arguments, file I/O, and orchestrates the art generation
- **`tree`**: Contains the core logic:
  - `GenerateArt()`: Converts text to ASCII art using banner files
  - `CalculatePadding()`: Computes padding for different alignment options
  - `terLength()`: Detects terminal width for alignment calculations

### How It Works

1. **Banner Parsing**: Banner files contain ASCII art for characters 32-126 (printable ASCII). Each character is represented by 9 lines of text.
2. **Character Mapping**: Characters are mapped by subtracting 32 from their ASCII code and multiplying by 9 to get the starting line in the banner file.
3. **Alignment Calculation**: Based on terminal width and chosen alignment, padding is calculated:
   - **Right**: Pads left side with spaces
   - **Center**: Pads left side with half the remaining width
   - **Justify**: Distributes spaces between words evenly

## Testing

Run the unit tests:

```bash
go test ./tree/...
```

The test suite covers:

- Standard left alignment
- Justify validation (requires multiple words)
- Invalid alignment side handling

## Requirements

- Go 1.22.2 or later
- Terminal that supports `stty` command (for width detection)

## Examples

```bash
# Simple output
go run . "Go"

# Shadow style
go run . "Go" shadow

# Centered output
go run . --align=center "Go"

# Justified multi-line
go run . --align=justify "Hello World" standard
```

## Error Handling

The application handles various error cases:

- Invalid alignment options return "Not a Valid Side"
- Justify alignment requires at least 2 words (returns "Input Error: input has to have at least two word")
- Missing banner files are reported with file read errors
- Invalid character inputs are silently skipped
