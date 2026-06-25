package main

import (
	"fmt"
	"os"
	"strings"
)

func loadBanner(banner string) (map[rune][]string, error) {
	path := "banners/" + banner + ".txt"

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("error loading banner %q, %w", banner, err)
	}

	content := strings.ReplaceAll(string(data), "\r\n", "\n")
	lines := strings.Split(content, "\n")

	for len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	if len(lines)%9 != 0 {
		return nil, fmt.Errorf("error, loaded banner file is corrupt %q", banner)
	}

	charMap := make(map[rune][]string)
	for i := 0; i < len(lines)/9; i++ {
		start := i * 9
		char := rune(32 + i)
		// skips blank lines in the loaded banner file
		charMap[char] = lines[start+1 : start+9]
	}
	return charMap, nil
}
