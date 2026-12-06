package day06

import "testing"

const example = "7-8\n6-9,8\n1-4,6\n5-7,6,2\n9-2,4\n3-1\n8-3"

func TestPart1(t *testing.T) {
	got, err := Part1(example)
	if err != nil {
		t.Fatal(err)
	}
	if got != "6" {
		t.Fatalf("got %q, want %q", got, "6")
	}
}

func TestPlaceLights(t *testing.T) {
	graph, err := parseGraph(example)
	if err != nil {
		t.Fatal(err)
	}
	positions, err := placeLights(graph, []anchor{
		{id: 1, position: coordinate{x: 11, y: 20}},
		{id: 2, position: coordinate{x: 10, y: 22}},
		{id: 3, position: coordinate{x: 12, y: 20}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := positions[7], (coordinate{x: 12, y: 22}); got != want {
		t.Fatalf("light 7 is at %v, want %v", got, want)
	}
}

func TestPart1AcceptsWindowsLineEndings(t *testing.T) {
	input := "7-8\r\n6-9,8\r\n1-4,6\r\n5-7,6,2\r\n9-2,4\r\n3-1\r\n8-3\r\n"
	got, err := Part1(input)
	if err != nil {
		t.Fatal(err)
	}
	if got != "6" {
		t.Fatalf("got %q, want %q", got, "6")
	}
}

func TestPart1RejectsInvalidOrAmbiguousGraphs(t *testing.T) {
	tests := []string{
		"",
		"one-2",
		"1-2\n2-1",
		"1-2,3\n2-1,4\n3-1,4\n4-2,3",
	}
	for _, input := range tests {
		t.Run(input, func(t *testing.T) {
			if _, err := Part1(input); err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}
