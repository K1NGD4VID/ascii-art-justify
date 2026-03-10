package main

import (
	"fmt"
	"os"
	"strings"
	"student/tree"
)

func main() {
	if len(os.Args) < 2 || len(os.Args) > 4 {
		fmt.Println("Usage: go run . [OPTION] [STRING] [BANNER]")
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

	fmt.Println(banner)

	standardBytes, err := os.ReadFile(banner)
	if err != nil {
		fmt.Println("Error reading banner file:", err)
		return
	}

	finalArt, err := tree.TestGenerateArt()GenerateArt(text, side, standardBytes)
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Print(finalArt)
}
