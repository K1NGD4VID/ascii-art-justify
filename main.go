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

	if len(os.Args) < 2 || len(os.Args) > 4 {
		fmt.Println("Usage: go run . [OPTION] [STRING] [BANNER]")
		return
	}

	text := ""
	var padding string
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
	spaces := strings.Count(text, " ")
	text = strings.ReplaceAll(text, "\\n", "\n")
	word := strings.Split(text, "\n")
	result := strings.Builder{}

	var lineOutput string

	for _, t := range word {
		if t == "" {
			result.WriteByte('\n')
			continue
		}
		for i := 0; i < 9; i++ {
			for _, index := range t {
				if index == ' ' && side == "justify" {
					result.WriteString("?")
				}
				ascii := int(index) - 32
				if int(index) < 32 || int(index) > 126 {
					continue
				}
				start := ascii * 9
				if start+i < len(arts) {
					result.WriteString(arts[start+i])
					lineOutput += arts[start+i]
				}
			}
			result.WriteByte('\n')
		}
	}
	terLength := 80
	switch side {
	case "left":
		fmt.Print(result.String())
	case "right":
		padding = strings.Repeat("_", terLength - len(lineOutput)/9)
		fmt.Print(padding + result.String())
	case "center":
		padding = strings.Repeat("_", (terLength - (len(lineOutput)/9))/2)
		fmt.Print(padding + result.String())
	case "justify":
		padding = strings.Repeat(" ", (terLength - ((len(lineOutput)/9)/spaces)))
		lines := strings.ReplaceAll(result.String(), "?", padding)
		fmt.Print(lines)
	default:
		fmt.Print("--align=<type> not supported, Defaulted to Left")
	}
}
