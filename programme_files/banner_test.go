package main

import (
	"testing"
)

func TestLoadBanner(t *testing.T) {
	tests := []struct {
		name      string
		banner    string
		wantChars int
		wantErr   bool
	}{
		{
			name:      "standard banner loads 95 characters",
			banner:    "standard",
			wantChars: 95,
			wantErr:   false,
		},
		{
			name:      "shadow banner loads 95 characters",
			banner:    "shadow",
			wantChars: 95,
			wantErr:   false,
		},
		{
			name:      "thinkertoy banner loads 95 characters",
			banner:    "thinkertoy",
			wantChars: 95,
			wantErr:   false,
		},
		{
			name:    "invalid banner returns error",
			banner:  "nonexistent",
			wantErr: true,
		},
		{
			name:    "empty banner name returns error",
			banner:  "",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			charMap, err := loadBanner(tt.banner)

			if tt.wantErr {
				if err == nil {
					t.Errorf("expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if len(charMap) != tt.wantChars {
				t.Errorf("got %d characters, want %d", len(charMap), tt.wantChars)
			}

			// Verify space character is mapped correctly
			if _, ok := charMap[' ']; !ok {
				t.Errorf("space character not found in charMap")
			}

			// Verify each character has exactly 8 art lines
			for ch, lines := range charMap {
				if len(lines) != 8 {
					t.Errorf("character %q has %d lines, want 8", ch, len(lines))
				}
			}
		})
	}
}
