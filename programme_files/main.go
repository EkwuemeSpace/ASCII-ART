package main

import (
	"fmt"
	"os"
)

func main() {
	args := os.Args[1:]

	if !validateArgs(args) {
		fmt.Fprintln(os.Stderr, "usage: go run . [STRING] [BANNER]")
		os.Exit(1)
	}

	input, banner := setDefaultBanner(args)

	if !validateBannerChoice(banner) {
		fmt.Fprintf(os.Stderr, "invalid banner detected %q, banners[standard, shadow, thinkertoy]\n", banner)
		os.Exit(1)
	}
	if !validateInput(input) {
		fmt.Fprintln(os.Stderr, "invalid character detected. allows strings and integers ONLY")
		os.Exit(1)
	}

	art, err := loadBanner(banner)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	err = renderString(os.Stdout, input, art)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
