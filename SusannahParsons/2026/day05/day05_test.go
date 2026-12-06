package day05

import "testing"

func TestPart1(t *testing.T) {
	input := "[9] [*9] [/2] [1->9] [oct] [bksp]"
	got, err := Part1(input)
	if err != nil {
		t.Fatal(err)
	}
	if got != "4268" {
		t.Fatalf("got %q, want %q", got, "4268")
	}
}

func TestPart2(t *testing.T) {
	input := "[9] [*9] [/2] [1->9] [oct] [bksp]"
	got, err := Part2(input)
	if err != nil {
		t.Fatal(err)
	}
	if got != "35332647" {
		t.Fatalf("got %q, want %q", got, "35332647")
	}
}

func TestPart2LeavesOverLimitResultsUnchanged(t *testing.T) {
	tests := []struct {
		buttons string
		want    string
	}{
		{"[10000]", "0"},
		{"[9999] [*2]", "9999"},
	}
	for _, tt := range tests {
		t.Run(tt.buttons, func(t *testing.T) {
			got, err := Part2(tt.buttons)
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestPart1HandlesButtonOperations(t *testing.T) {
	tests := []struct {
		buttons string
		want    string
	}{
		{"[0]", "0"},
		{"[1]", "123"},
		{"[0->8]", "8"},
		{"[1] [bksp]", "123"},
		{"[1] [oct]", "136"},
	}
	for _, tt := range tests {
		t.Run(tt.buttons, func(t *testing.T) {
			got, err := Part1(tt.buttons)
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestPart1RejectsInvalidButtons(t *testing.T) {
	for _, input := range []string{"", "[/0]", "[x]", "[1->10]", "[*]"} {
		t.Run(input, func(t *testing.T) {
			if _, err := Part1(input); err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}
