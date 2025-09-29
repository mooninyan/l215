package main

import (
	"slices"
	"testing"
)

func TestParser(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		delimiter string
		expected  []string
	}{
		{"true && echo success", "true && echo success", "&&", []string{"true", "&& echo success"}},
		{"false && echo fail", "false && echo fail", "&&", []string{"false", "&& echo fail"}},
		{"true || echo fail", "true || echo fail", "||", []string{"true", "|| echo fail"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := splitKeepDelimiters(tt.input, tt.delimiter)

			if !slices.Equal(res, tt.expected) {
				t.Errorf("For input '%s', expected '%s', got '%s'", tt.input, tt.expected, res)
			}
		})
	}
}
