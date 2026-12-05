package main

import "testing"

// Paste the example from the puzzle description and its expected answers.
const example = ``

func TestPart1Example(t *testing.T) {
	if example == "" {
		t.Skip("example not filled in yet")
	}
	if got, want := part1(example), 0; got != want {
		t.Errorf("part1(example) = %d, want %d", got, want)
	}
}

func TestPart2Example(t *testing.T) {
	if example == "" {
		t.Skip("example not filled in yet")
	}
	if got, want := part2(example), 0; got != want {
		t.Errorf("part2(example) = %d, want %d", got, want)
	}
}
