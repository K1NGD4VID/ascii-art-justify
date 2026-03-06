package main

import (
	"fmt"
	"os"
	"strings"
)

var banners = map[string]string{
	"standard":   "banners/standard.txt",
	"shadow":     "banners/shadow.txt",
	"thinkertoy": "banners/thinkertoy.txt",
}

var sides = map[string]string{
	"left":    "left",
	"center":  "center",
	"right":   "right",
	"justify": "justify",
}

func main() {
	if len(os.Args) < 2 || len(os.Args) > 4 {
		fmt.Println("Usage: go run . [OPTION] [STRING] [BANNER]")
		return
	}

	text := ""
	banner := banners["standard"]
	side := sides["left"]

	if len(os.Args) == 2 {
		text = os.Args[1]
	} else if len(os.Args) == 3 {
		if title, exists := banners[os.Args[2]]; exists {
			banner = title
		} else {
			fmt.Println("Banner not supported. Defaulting to standard.")
		}
		text = os.Args[1]
	} else if len(os.Args) == 4 {
		if strings.HasPrefix(os.Args[1], "--align=") {
			alignSide := strings.TrimPrefix(os.Args[1], "--align=")
			if code, exists := sides[alignSide]; exists {
				side = code
			} else {
				fmt.Println("Side not Recognised")
				return
			}
			text = os.Args[2]
			if title, exists := banners[os.Args[3]]; exists {
				banner = title
			}
		} else {
			fmt.Println("Usage: go run . [OPTION] [STRING] [BANNER]")
			return
		}
	}

	if text == "" {
		return
	}
	if text == "\\n" {
		fmt.Println()
		return
	}

	standardBytes, err := os.ReadFile(banner)
	if err != nil {
		fmt.Println("Error reading banner file:", err)
		return
	}

	standardStr := strings.ReplaceAll(string(standardBytes), "\r\n", "\n")
	arts := strings.Split(standardStr, "\n")
	text = strings.ReplaceAll(text, "\\n", "\n")
	word := strings.Split(text, "\n")

	result := strings.Builder{}
	terLength := 80

	for _, t := range word {
		if t == "" {
			result.WriteByte('\n')
			continue
		}

		spaces := strings.Count(t, " ")
		if side == "justify" && spaces == 0 {
			fmt.Println("Input Error: input has to have at least two word")
			return
		}

		for i := 0; i < 9; i++ {
			var currentLine string

			for _, index := range t {
				if side == "justify" && index == ' ' {
					currentLine += "?"
					continue
				}

				ascii := int(index) - 32

				if ascii < 0 || ascii > 94 {
					continue
				}

				start := ascii * 9
				if start+i < len(arts) {
					currentLine += arts[start+i]
				}
			}

			if currentLine == "" {
				result.WriteByte('\n')
				continue
			}

			var padding string
			switch side {
			case "right":
				padLen := terLength - len(currentLine)
				if padLen > 0 {
					padding = strings.Repeat(" ", padLen)
				}
			case "center":
				padLen := (terLength - len(currentLine)) / 2
				if padLen > 0 {
					padding = strings.Repeat(" ", padLen)
				}
			case "justify":
				charLen := len(currentLine) - spaces
				padLen := terLength - charLen
				if padLen > 0 && spaces > 0 {
					paddingSpace := padLen / spaces
					spaceStr := strings.Repeat(" ", paddingSpace)
					currentLine = strings.ReplaceAll(currentLine, "?", spaceStr)
				} else {
					currentLine = strings.ReplaceAll(currentLine, "?", "")
				}
			case "left":
			default:
			}

			result.WriteString(padding + currentLine + "\n")
		}
	}

	fmt.Print(result.String())
}
