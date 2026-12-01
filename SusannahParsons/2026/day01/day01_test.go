package day01

import "testing"

const example = `57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76
`

func TestPart1Example(t *testing.T) {
	got, err := Part1(example)
	if err != nil {
		t.Fatal(err)
	}
	if got != "186276" {
		t.Fatalf("got %q, want 186276", got)
	}
}

func TestPart2Example(t *testing.T) {
	got, err := Part2(example)
	if err != nil {
		t.Fatal(err)
	}
	if got != "193050" {
		t.Fatalf("got %q, want 193050", got)
	}
}

func TestPart2RejectsInvalidInput(t *testing.T) {
	for _, input := range []string{"", "1\n2\n", "1\ninvalid\n3\n", "1\n2\n3\n4\n"} {
		t.Run(input, func(t *testing.T) {
			if _, err := Part2(input); err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}

func TestPart1RejectsInvalidInput(t *testing.T) {
	for _, input := range []string{"", "1\n2\n", "1\ninvalid\n3\n", "1\n2\n3\n4\n"} {
		t.Run(input, func(t *testing.T) {
			if _, err := Part1(input); err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}
