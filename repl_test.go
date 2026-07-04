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
			input:    "   ",
			expected: []string{},
		},
		{
			input:    "  hello  world  ",
			expected: []string{"hello", "world"},
		},
		{
			input:    "  hello world   ",
			expected: []string{"hello", "world"},
		},
		{
			input:    "hey,  there",
			expected: []string{"hey,", "there"},
		},
		{
			input:    "oh, oh, oh, I love you more than I can say",
			expected: []string{"oh,", "oh,", "oh,", "i", "love", "you", "more", "than", "i", "can", "say"},
		},
	}
	for _, c := range cases {
		actual := cleanInput(c.input)
		if len(actual) != len(c.expected) {
			t.Errorf("lenght mismatch: got %d, want %d", len(actual), len(c.expected))
		}
		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			if word != expectedWord {
				t.Errorf("want %s got %s", word, expectedWord)
			}
		}
	}
}
