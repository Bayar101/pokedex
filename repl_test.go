package main

import (
	"testing"
)

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input  string
		expected []string
	}{
		{input: "  hello  world  ", expected: []string{"hello", "world"}},
	}

	for _, c := range cases {
		actual := CleanInput(c.input)

		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]

			if word != expectedWord {
				t.Errorf("Expected %q, got %q", expectedWord, word)
			}
		}
	}
}
