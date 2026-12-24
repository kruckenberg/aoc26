package common

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func ReadInput(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("read input %s: %w", path, err)
	}
	normalized := strings.ReplaceAll(string(data), "\r\n", "\n")
	return strings.TrimRight(normalized, "\n"), nil
}

func DefaultInputPath(day int) string {
	name := fmt.Sprintf("day%02d.txt", day)
	candidates := []string{
		filepath.Join("..", "input", name),
		filepath.Join("inputs", name),
	}
	for _, p := range candidates {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return candidates[0]
}
