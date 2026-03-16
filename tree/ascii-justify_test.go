package tree

import (
	"strings"
	"testing"
)

func TestGenerateArt(t *testing.T) {
	mockBannerLines := []string{
		" ", " ", " ", " ", " ", " ", " ", " ", " ",
		" | ", " | ", " | ", " | ", " | ", "   ", " . ", "   ", "   ",
	}
	mockFileBytes := []byte(strings.Join(mockBannerLines, "\n"))

	tests := []struct {
		name     string
		text     string
		side     string
		expected string
		wantErr  bool
	}{
		{
			name:     "Standard Left Align",
			text:     "!",
			side:     "left",
			expected: " | \n | \n | \n | \n | \n   \n . \n   \n   \n",
			wantErr:  false,
		},
		{
			name:     "Justify Error",
			text:     "!",
			side:     "justify",
			expected: "",
			wantErr:  true,
		},
		{
			name:     "Invalid Alignment Side",
			text:     "!",
			side:     "diagonal",
			expected: "",
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := GenerateArt(tt.text, tt.side, mockFileBytes)

			if (err != nil) != tt.wantErr {
				t.Errorf("GenerateArt() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if got != tt.expected {
				t.Errorf("GenerateArt() = %q, want %q", got, tt.expected)
			}
		})
	}
}
