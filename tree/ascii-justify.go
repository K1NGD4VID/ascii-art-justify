package tree

import (
	"errors"
	"strings"
)

func CalculatePadding(currentLine string, side string, terLength int, spaces int) (string, string, error) {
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
	case "left", "":
	default:
		return "", "", errors.New("Not a Valid Side")
	}

	return padding, currentLine, nil
}
