package day07

import "testing"

const example = `A is at 10606,13707
B is +17,-161 from A
C is -91,+60 from D
E is at 10379,13888
G is +0,-0 from H
SHOVEL is between F and C
F is at 9960,13817
D is between E and B`

func TestPart1(t *testing.T) {
	got, err := Part1(example)
	if err != nil {
		t.Fatal(err)
	}
	if got != "10185,13797" {
		t.Fatalf("got %q, want %q", got, "10185,13797")
	}
}

func TestPart2(t *testing.T) {
	input := "JH is between D and X\nJH is between TJ and D\nTJ is at 6,8"
	got, err := Part2(input)
	if err != nil {
		t.Fatal(err)
	}
	if got != "6,8" {
		t.Fatalf("got %q, want %q", got, "6,8")
	}
}

func TestPart1ResolvesRepeatedConstraints(t *testing.T) {
	input := "A is at 0,0\nB is at 4,0\nC is between A and B\nC is +2,+0 from A\nSHOVEL is between A and C"
	got, err := Part1(input)
	if err != nil {
		t.Fatal(err)
	}
	if got != "1,0" {
		t.Fatalf("got %q, want %q", got, "1,0")
	}
}

func TestPart1RejectsInvalidInstructions(t *testing.T) {
	for _, input := range []string{"", "A is at 1", "SHOVEL is between A and B"} {
		t.Run(input, func(t *testing.T) {
			if _, err := Part1(input); err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}

func TestPart1RejectsConflictingConstraints(t *testing.T) {
	input := "A is at 0,0\nA is at 1,0\nSHOVEL is at 2,0"
	if _, err := Part1(input); err == nil {
		t.Fatal("expected an error")
	}
}
