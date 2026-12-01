package runner

import (
	"bytes"
	"errors"
	"flag"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunSelectsPuzzleAndPart(t *testing.T) {
	for _, part := range []string{"1", "2"} {
		t.Run("part"+part, func(t *testing.T) {
			solver := func(label string) Solver {
				return func(input string) (string, error) {
					return label + ":" + input, nil
				}
			}
			days := map[int]Puzzle{
				1: {Part1: solver("wrong day")},
				2: {Part1: solver("1"), Part2: solver("2")},
			}
			var output bytes.Buffer
			err := Run([]string{"-day", "2", "-part", part}, strings.NewReader("example\r\n"), &output, days)
			if err != nil {
				t.Fatal(err)
			}
			if want := part + ":example\r\n\n"; output.String() != want {
				t.Fatalf("got %q, want %q", output.String(), want)
			}
		})
	}
}

func TestRunReadsFileAndDefaultsToPart1(t *testing.T) {
	path := filepath.Join(t.TempDir(), "input.txt")
	if err := os.WriteFile(path, []byte("file input\n"), 0600); err != nil {
		t.Fatal(err)
	}
	days := map[int]Puzzle{1: {Part1: func(input string) (string, error) {
		return strings.TrimSpace(input), nil
	}}}
	var output bytes.Buffer
	if err := Run([]string{"-day", "1", "-input", path}, strings.NewReader("wrong input"), &output, days); err != nil {
		t.Fatal(err)
	}
	if output.String() != "file input\n" {
		t.Fatalf("unexpected output: %q", output.String())
	}
}

func TestRunRejectsInvalidRequests(t *testing.T) {
	days := map[int]Puzzle{1: {}}
	tests := []struct {
		name string
		args []string
		want string
	}{
		{"missing day", nil, "-day must be a positive number"},
		{"invalid day", []string{"-day", "-1"}, "-day must be a positive number"},
		{"invalid part", []string{"-day", "1", "-part", "3"}, "-part must be 1 or 2"},
		{"unknown day", []string{"-day", "2"}, "day 2 is not registered"},
		{"missing part", []string{"-day", "1"}, "day 1 part 1 is not implemented"},
		{"extra argument", []string{"-day", "1", "extra"}, "unexpected positional arguments"},
		{"unknown flag", []string{"-unknown"}, "flag provided but not defined"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Run(tt.args, strings.NewReader(""), io.Discard, days)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("got %v, want error containing %q", err, tt.want)
			}
		})
	}
}

type failingIO struct {
	err error
}

func (f failingIO) Read([]byte) (int, error)  { return 0, f.err }
func (f failingIO) Write([]byte) (int, error) { return 0, f.err }

func TestRunPropagatesFailures(t *testing.T) {
	failure := errors.New("test failure")
	solve := func(string) (string, error) { return "42", nil }
	t.Run("read", func(t *testing.T) {
		err := Run([]string{"-day", "1"}, failingIO{failure}, io.Discard, map[int]Puzzle{1: {Part1: solve}})
		if !errors.Is(err, failure) {
			t.Fatalf("got %v, want read failure", err)
		}
	})
	t.Run("solve", func(t *testing.T) {
		var output bytes.Buffer
		days := map[int]Puzzle{1: {Part1: func(string) (string, error) { return "", failure }}}
		err := Run([]string{"-day", "1"}, strings.NewReader(""), &output, days)
		if !errors.Is(err, failure) || output.Len() != 0 {
			t.Fatalf("got error %v and output %q, want solver failure without answer", err, output.String())
		}
	})
	t.Run("write", func(t *testing.T) {
		err := Run([]string{"-day", "1"}, strings.NewReader(""), failingIO{failure}, map[int]Puzzle{1: {Part1: solve}})
		if !errors.Is(err, failure) {
			t.Fatalf("got %v, want write failure", err)
		}
	})
	t.Run("missing file", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "missing.txt")
		err := Run([]string{"-day", "1", "-input", path}, strings.NewReader(""), io.Discard, map[int]Puzzle{1: {Part1: solve}})
		if !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("got %v, want missing file error", err)
		}
	})
}

func TestRunHelp(t *testing.T) {
	var output bytes.Buffer
	err := Run([]string{"-h"}, strings.NewReader(""), &output, nil)
	if !errors.Is(err, flag.ErrHelp) || !strings.Contains(output.String(), "-day") {
		t.Fatalf("got error %v and output %q, want usage", err, output.String())
	}
}
