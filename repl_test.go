package main

import (
	"slices"
	"testing"
)

func TestCleanInput(t *testing.T) {
	cases := []struct {
		name     string
		input    string
		expected []string
	}{
		{
			name:     "empty string",
			input:    "",
			expected: []string{},
		},
		{
			name:     "only whitespace",
			input:    "   \t\n  ",
			expected: []string{},
		},
		{
			name:     "single word",
			input:    "piranesi",
			expected: []string{"piranesi"},
		},
		{
			name:     "two words",
			input:    "dark matter",
			expected: []string{"dark", "matter"},
		},
		{
			name:     "mixed case is lowercased",
			input:    "Cant Hurt ME",
			expected: []string{"cant", "hurt", "me"},
		},
		{
			name:     "leading and trailing whitespace is trimmed",
			input:    "   the martian   ",
			expected: []string{"the", "martian"},
		},
		{
			name:     "multiple spaces between words",
			input:    "Theo    Golden",
			expected: []string{"theo", "golden"},
		},
		{
			name:     "mixed whitespace separators",
			input:    "\tPride \n And\tPrejudice ",
			expected: []string{"pride", "and", "prejudice"},
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			actual := cleanInput(c.input)
			if !slices.Equal(actual, c.expected) {
				t.Errorf("cleanInput(%q) = %v, want %v", c.input, actual, c.expected)
			}
		})
	}
}
