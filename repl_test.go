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
			input:    "    hello     world      ",
			expected: []string{"hello", "world"},
		},
		{
			input:    "hello, world!",
			expected: []string{"hello,", "world!"},
		},
		{
			input:    "xerequinha do mal",
			expected: []string{"xerequinha", "do", "mal"},
		},
		{
			input:    "Charmander Bulbasaur PIKACHU",
			expected: []string{"charmander", "bulbasaur", "pikachu"},
		},
	}

	for _, c := range cases {
		actual := cleanInput(c.input)
		if len(actual) != len(c.expected) {
			t.Errorf("Input length does not match!")
			t.Fail()
		}
		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]

			if word != expectedWord {
				t.Errorf("Words do not match!\nReceived: %v\nExpected: %v", word, expectedWord)
				t.Fail()
			}
		}
	}
}
