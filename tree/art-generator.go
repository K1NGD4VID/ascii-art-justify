package tree

import (
	"errors"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

func terLength() int {
	cmd := exec.Command("stty", "size")
	cmd.Stdin = os.Stdin

	output, err := cmd.Output()
	if err != nil {
		return 80
	}
	parts := strings.Fields(string(output))
	if len(parts) != 2 {
		return 80
	}
	width, err := strconv.Atoi(parts[1])
	if err != nil {
		return 80
	}
	return width
}

func GenerateArt(text, side string, fileBytes []byte) (string, error) {
	standardStr := strings.ReplaceAll(string(fileBytes), "\r\n", "\n")
	arts := strings.Split(standardStr, "\n")

	text = strings.ReplaceAll(text, "\\n", "\n")
	word := strings.Split(text, "\n")

	var result strings.Builder
	terLength := terLength()

	if side == "" {
		side = "left"
	}

	for _, t := range word {
		if t == "" {
			result.WriteByte('\n')
			continue
		}

		spaces := strings.Count(t, " ")
		if side == "justify" && spaces == 0 {
			return "", errors.New("Input Error: input has to have at least two word")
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

			padding, modifiedLine, err := CalculatePadding(currentLine, side, terLength, spaces)
			if err != nil {
				return "", err
			}
			currentLine = modifiedLine

			result.WriteString(padding + currentLine + "\n")
		}
	}

	return strings.TrimPrefix(result.String(), "\n"), nil
}
