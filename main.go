package main

import (
	"fmt"
	"os"
	"strings"
	"student/tree"
)

func main() {
	if len(os.Args) < 2 || len(os.Args) > 4 {
		fmt.Println("Usage: go run . [OPTION] [STRING] [BANNER]\n\nExample: go run . --align=right something standard")
		return
	}

	text := ""
	banner := ""
	side := ""

	if len(os.Args) == 2 {
		text = os.Args[1]
		banner = "banners/standard.txt"
	} else if len(os.Args) == 3 {
		banner = "banners/" + os.Args[2] + ".txt"
		text = os.Args[1]
	} else if len(os.Args) == 4 {
		if strings.HasPrefix(os.Args[1], "--align=") {
			side = strings.TrimPrefix(os.Args[1], "--align=")
			text = os.Args[2]
			banner = "banners/" + os.Args[3] + ".txt"
		} else {
			fmt.Println("Usage: go run . [OPTION] [STRING] [BANNER]\n\nExample: go run . --align=right something standard")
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
		fmt.Println("Usage: go run . [OPTION] [STRING] [BANNER]\n\nExample: go run . --align=right something standard")
		return
	}

	finalArt, err := tree.GenerateArt(text, side, standardBytes)
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Print(finalArt)
}
