package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRenderString(t *testing.T) {
	charMap, err := loadBanner("standard")
	if err != nil {
		t.Fatalf("failed to load banner: %v", err)
	}

	tests := []struct {
		name      string
		input     string
		wantLines int  // expected number of lines in output
		wantEmpty bool // true if output should be a single blank line
	}{
		{
			name:      "empty string produces one blank line",
			input:     "",
			wantLines: 1,
			wantEmpty: true,
		},
		{
			name:      "single newline produces one blank line",
			input:     `\n`,
			wantLines: 1,
			wantEmpty: true,
		},
		{
			name:      "Hello produces 8 lines of art",
			input:     "Hello",
			wantLines: 8,
			wantEmpty: false,
		},
		{
			name:      "Hello newline produces 8 lines no trailing blank",
			input:     `Hello\n`,
			wantLines: 8,
			wantEmpty: false,
		},
		{
			name:      "Hello newline World produces 16 lines",
			input:     `Hello\nWorld`,
			wantLines: 16,
			wantEmpty: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			err := renderString(&buf, tt.input, charMap)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			got := buf.String()

			if tt.wantEmpty {
				if got != "\n" {
					t.Errorf("got %q, want single blank line", got)
				}
				return
			}

			// Count lines by splitting on newline
			lines := strings.Split(strings.TrimRight(got, "\n"), "\n")
			if len(lines) != tt.wantLines {
				t.Errorf("got %d lines, want %d\noutput:\n%s", len(lines), tt.wantLines, got)
			}
		})
	}
}
