package main

import (
	"AdventOfCode2026/internal/aoc"
	"cmp"
	"maps"
	"slices"
	"strconv"
)

func part1(input string) int {
	lines := aoc.Lines(input)
	counts := make(map[string]int, len(lines))
	for _, line := range lines {
		counts[line]++
	}

	keys := slices.Collect(maps.Keys(counts))
	slices.SortFunc(keys, func(a, b string) int {
		return cmp.Compare(counts[b], counts[a])
	})
	top := keys[:min(3, len(keys))]
	first, _ := strconv.Atoi(top[0])
	second, _ := strconv.Atoi(top[1])
	third, _ := strconv.Atoi(top[2])
	return first * second * third
}

func part2(input string) int {
	lines := aoc.Lines(input)
	counts := make(map[string]int, len(lines))
	for _, line := range lines {
		counts[line]++
	}

	keys := slices.Collect(maps.Keys(counts))
	slices.SortFunc(keys, func(a, b string) int {
		return cmp.Compare(counts[a], counts[b])
	})
	top := keys[:min(3, len(keys))]
	first, _ := strconv.Atoi(top[0])
	second, _ := strconv.Atoi(top[1])
	third, _ := strconv.Atoi(top[2])
	return first * second * third
}
