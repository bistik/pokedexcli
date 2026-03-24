package main

import (
	"testing"
)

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
			input:    "",
			expected: []string{},
		},
		{
			input:    "hello  ",
			expected: []string{"hello"},
		},
		{
			input:    "hello",
			expected: []string{"hello"},
		},
		{
			input:    " hello",
			expected: []string{"hello"},
		},
		{
			input:    " HELLO",
			expected: []string{"hello"},
		},
		{
			input:    " Hello",
			expected: []string{"hello"},
		},
	}

	for _, c := range cases {
		actual := cleanInput(c.input)
		if len(c.expected) != len(actual) {
			t.Errorf("Length of actual and expected do not match")
		}
		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			// Check each word in the slice
			if word != expectedWord {
				t.Errorf("actual %v expected %v", word, expectedWord)
			}
		}
	}
}
