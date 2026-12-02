package day02

import "testing"

func TestPart1(t *testing.T) {
	tests := []struct {
		program string
		want    string
	}{
		{"obbvb", "16"},
		{"roygbv", "11"},
		{"vbgyor", "30"},
		{"vvvvvv", "35"},
		{"r", "6"},
		{"o", "1"},
		{"vr", "6"},
		{"\r\nobbvb\r\n", "16"},
	}
	for _, tt := range tests {
		t.Run(tt.program, func(t *testing.T) {
			got, err := Part1(tt.program)
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestPart1RejectsInvalidPrograms(t *testing.T) {
	for _, program := range []string{"", " \r\n", "rx", "R", "r o"} {
		t.Run(program, func(t *testing.T) {
			if _, err := Part1(program); err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}

func TestPart2(t *testing.T) {
	tests := []struct {
		program string
		want    string
	}{
		{"rybryb", "32"},
		{"vrvbvg", "33"},
		{"groovyyoyo", "55"},
		{"roygbvroygbvroygbv", "103"},
		{"r", "6"},
		{"o", "1"},
		{"vvvvvv", "35"},
		{"\r\nrybryb\r\n", "32"},
	}
	for _, tt := range tests {
		t.Run(tt.program, func(t *testing.T) {
			got, err := Part2(tt.program)
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestPart2RejectsInvalidPrograms(t *testing.T) {
	for _, program := range []string{"", " \r\n", "rx", "R", "r o"} {
		t.Run(program, func(t *testing.T) {
			if _, err := Part2(program); err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}
