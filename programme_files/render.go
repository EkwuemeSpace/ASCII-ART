package main

import (
	"fmt"
	"io"
	"strings"
)

func renderString(w io.Writer, text string, banner map[rune][]string) error {
	var result strings.Builder

	segements := strings.Split(text, `\n`)

	if len(segements) > 1 && segements[len(segements)-1] == "" {
		segements = segements[:len(segements)-1]
	}

	for _, word := range segements {
		// word = strings.TrimSpace(word)
		if word == "" {
			fmt.Fprintln(w)
			continue
		}
		for row := 0; row < 8; row++ {
			for _, ch := range word {
				art, ok := banner[ch]
				if !ok {
					return fmt.Errorf("error maping key content")
				}
				result.WriteString(art[row])
			}
			fmt.Fprintln(w, result.String())
			result.Reset()
		}
	}
	return nil
}
