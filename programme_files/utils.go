package main

import (
	"strings"
)

func validateArgs(args []string) bool {
	return len(args) >= 1 && len(args) <= 2
}

func setDefaultBanner(args []string) (string, string) {
	input := args[0]
	banner := "standard"

	if len(args) == 2 {
		banner = strings.ToLower(args[1])
	}
	return input, banner
}

func validateBannerChoice(banner string) bool {
	choice := banner + ".txt"

	banners := map[string]bool{
		"standard.txt":   true,
		"shadow.txt":     true,
		"thinkertoy.txt": true,
	}
	return banners[choice]
}

func validateInput(text string) bool {
	for _, ch := range text {
		if !(ch >= 32 && ch <= 126) {
			return false
		}
	}
	return true
}
