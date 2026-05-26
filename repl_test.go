package main

import (
	"testing"
)

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input string
		expected []string
	}{
		{ input: "  hello  world. ", expected: []string{"hello", "world."} },
		{ input: " Hello, world!", expected: []string{"hello,", "world!"} },
		{ input: "", expected: []string{} },
		{ input: "The lazy Fox quickly jumps OVER the brown fence", expected: []string{"the", "lazy", "fox", "quickly", "jumps", "over", "the", "brown", "fence"} },
		{ input: "Charmander Bulbasaur PIKACHU", expected: []string{"charmander", "bulbasaur", "pikachu"} },
	}

	for _, c := range cases {
		actual := cleanInput(c.input)

		if len(actual) != len(c.expected) {
			t.Errorf("expected %d words in output actual: %d", len(c.expected), len(actual))
		}
		
		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]

			if expectedWord != word {
				t.Errorf("failed: %s\n expected: %s actual: %s",
					c.input,
					expectedWord,
					word,
				)
				break
			}
		}
	}
}