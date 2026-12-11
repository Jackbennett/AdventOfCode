package day11

import "testing"

const example = `acc = acc + 48 if acc < 460
acc = 1538 - acc
acc = 2109 - acc if acc > 1055
acc = acc + 513
acc = acc + -8 if acc > 1554
acc = 3937 - acc
acc = 4773 - acc if acc > 2385
acc = acc + 1 if acc > 2380
acc = 4765 - acc if acc < 2382
acc = acc + -1 if acc < 2384
acc = 4769 - acc if acc < 2385
acc = acc + -359`

func TestPart1(t *testing.T) {
	got, err := Part1(example)
	if err != nil {
		t.Fatal(err)
	}
	if got != "3545" {
		t.Fatalf("got %q, want %q", got, "3545")
	}
}

func TestPart2(t *testing.T) {
	got, err := Part2(example)
	if err != nil {
		t.Fatal(err)
	}
	if got != "40" {
		t.Fatalf("got %q, want %q", got, "40")
	}
}

func TestPart1UsesArbitraryPrecision(t *testing.T) {
	got, err := Part1("acc = acc + 999999999999999999999999")
	if err != nil {
		t.Fatal(err)
	}
	if got != "1000000000000000000002025" {
		t.Fatalf("got %q", got)
	}
}

func TestPart2CountsConditionalIdentityAndInverseBranches(t *testing.T) {
	got, err := Part2("acc = acc + 1 if acc < 2027")
	if err != nil {
		t.Fatal(err)
	}
	if got != "1" {
		t.Fatalf("got %q, want %q", got, "1")
	}

	got, err = Part2("acc = acc + 1 if acc < 2026")
	if err != nil {
		t.Fatal(err)
	}
	if got != "2" {
		t.Fatalf("got %q, want %q", got, "2")
	}
}

func TestPart1RejectsInvalidPrograms(t *testing.T) {
	for _, input := range []string{
		"",
		"acc = nope + 1",
		"acc = acc + 1 if acc = 2",
		"acc = 1 - acc if acc < nope",
	} {
		t.Run(input, func(t *testing.T) {
			if _, err := Part1(input); err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}
