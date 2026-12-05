package aoc

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestReadInputStripsTrailingNewlines(t *testing.T) {
	path := filepath.Join(t.TempDir(), "input.txt")
	if err := os.WriteFile(path, []byte("1 2\n3 4\r\n\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := ReadInput(path)
	if err != nil {
		t.Fatal(err)
	}
	if want := "1 2\n3 4"; got != want {
		t.Errorf("ReadInput = %q, want %q", got, want)
	}
}

func TestReadInputReturnsErrorForMissingFile(t *testing.T) {
	_, err := ReadInput(filepath.Join(t.TempDir(), "missing.txt"))
	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("ReadInput error = %v, want fs.ErrNotExist", err)
	}
}

func TestLines(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []string
	}{
		{"empty input has no lines", "", nil},
		{"single line", "abc", []string{"abc"}},
		{"unix endings", "a\nb\nc", []string{"a", "b", "c"}},
		{"windows endings", "a\r\nb", []string{"a", "b"}},
		{"keeps blank lines between blocks", "a\n\nb", []string{"a", "", "b"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Lines(tt.input); !slices.Equal(got, tt.want) {
				t.Errorf("Lines(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}
