package day08

import "testing"

func TestPart1(t *testing.T) {
	input := "Seed: abcde\nPassword start: 60\nPassword length: 8"
	got, err := Part1(input)
	if err != nil {
		t.Fatal(err)
	}
	if got != "dceacbed" {
		t.Fatalf("got %q, want %q", got, "dceacbed")
	}
}

func TestPart2(t *testing.T) {
	input := "Seed: abcde\nPassword start: 60\nPassword length: 8"
	got, err := Part2(input)
	if err != nil {
		t.Fatal(err)
	}
	if got != "edebcaac" {
		t.Fatalf("got %q, want %q", got, "edebcaac")
	}
}

func TestPart1ReadsSeedWithoutExtending(t *testing.T) {
	input := "Seed: abcde\nPassword start: 2\nPassword length: 3"
	got, err := Part1(input)
	if err != nil {
		t.Fatal(err)
	}
	if got != "bcd" {
		t.Fatalf("got %q, want %q", got, "bcd")
	}
}

func TestCharacterAtMatchesExtendedString(t *testing.T) {
	extended := []byte("abcde")
	for step := 1; step <= 20; step++ {
		for i := step*2 - 2; i >= step-1; i-- {
			extended = append(extended, extended[i])
		}
	}
	for position, want := range extended {
		got, err := characterAt("abcde", int64(position))
		if err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Fatalf("character at %d = %q, want %q", position, got, want)
		}
	}
}

func TestPart1AcceptsWindowsLineEndings(t *testing.T) {
	input := "Seed: abcde\r\nPassword start: 60\r\nPassword length: 8\r\n"
	got, err := Part1(input)
	if err != nil {
		t.Fatal(err)
	}
	if got != "dceacbed" {
		t.Fatalf("got %q, want %q", got, "dceacbed")
	}
}

func TestPart1RejectsInvalidInput(t *testing.T) {
	tests := []string{
		"",
		"Seed: abcde\nPassword length: 8",
		"Seed: abcde\nPassword start: 0\nPassword length: 8",
		"Seed: abcde\nPassword start: 1\nPassword length: 0",
		"Seed: abcde\nPassword start: 9223372036854775807\nPassword length: 2",
	}
	for _, input := range tests {
		t.Run(input, func(t *testing.T) {
			if _, err := Part1(input); err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}

func TestPart2RejectsStartOverflow(t *testing.T) {
	input := "Seed: abcde\nPassword start: 9223372036854775807\nPassword length: 1"
	if _, err := Part2(input); err == nil {
		t.Fatal("expected an error")
	}
}
