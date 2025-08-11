package main

import (
	"testing"
)

func TestCleanInput(t *testing.T) {

	cases := []struct {
		input    string
		expected []string
	}{{
		input:    " hello    WORLD",
		expected: []string{"hello", "world"},
	}, {
		input:    "poop butt",
		expected: []string{"poop", "butt"},
	}}

	for _, c := range cases {
		actual := cleanInput(c.input)
		if len(actual) != len(c.expected) {
			t.Errorf("Lengths are not the same")
		}

		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			if word != expectedWord {
				t.Errorf("Words don't match")
			}
		}

	}

}
