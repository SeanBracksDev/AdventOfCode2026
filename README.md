# Advent of Code 2026

My solutions to [Advent of Code 2026](https://adventofcode.com/2026), written in Go.

## Layout

- `dayNN/` — one package per day: `solution.go` (parts 1 and 2), `solution_test.go`, and `main.go`.
- `internal/aoc/` — shared helpers for reading input and running both parts.

## Usage

Each day's puzzle input is committed as `dayNN/input.txt`. From the repo root:

```bash
go run ./day01                          # reads day01/input.txt
go run ./day01 -input path/to/file.txt  # use a different input file
go test ./...                           # run all tests
```
