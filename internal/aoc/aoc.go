// Package aoc holds small helpers shared by every day's solution.
package aoc

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// ReadInput returns the file contents with trailing newlines removed.
func ReadInput(path string) (string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("read input: %w", err)
	}
	return strings.TrimRight(string(b), "\r\n"), nil
}

// Lines splits input into lines, handling both \n and \r\n endings.
// Empty input yields no lines.
func Lines(input string) []string {
	input = strings.ReplaceAll(input, "\r\n", "\n")
	if input == "" {
		return nil
	}
	return strings.Split(input, "\n")
}

// Run parses the -input flag (default: input.txt next to the calling day's
// source file, so `go run ./day01` works from the repo root), then prints
// the result of each part.
func Run(part1, part2 func(string) int) {
	_, caller, _, _ := runtime.Caller(1)
	path := flag.String("input", filepath.Join(filepath.Dir(caller), "input.txt"), "puzzle input file")
	flag.Parse()

	input, err := ReadInput(*path)
	if err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("Part 1:", part1(input))
	fmt.Println("Part 2:", part2(input))
}
