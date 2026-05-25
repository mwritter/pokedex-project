package main

import "testing"

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    "  hello  world  ",
			expected: []string{"hello", "world"},
		},
		{
			input:    "Hello  world  ",
			expected: []string{"hello", "world"},
		},
		{
			input:    "Hello  World",
			expected: []string{"hello", "world"},
		},
	}

	for _, c := range cases {
		actual := cleanInput(c.input)

		if len(actual) != len(c.expected) {
			t.Errorf("input %q: expected %d words %v, got %d %v",
				c.input, len(c.expected), c.expected, len(actual), actual)
			continue
		}

		for i := range c.expected {
			if actual[i] != c.expected[i] {
				t.Errorf("input %q word %d: expected %q, got %q",
					c.input, i, c.expected[i], actual[i])
			}
		}
	}
}
