package day04

import "testing"

func TestPart1(t *testing.T) {
	input := "rgbrgbrgbr\n?rv\no??v???y\n??bg?v??\n??b?????\n???"
	got, err := Part1(input)
	if err != nil {
		t.Fatal(err)
	}
	if got != "16" {
		t.Fatalf("got %q, want %q", got, "16")
	}
}

func TestPart1HandlesPeriodsAndWildcards(t *testing.T) {
	tests := []struct {
		barcode string
		want    string
	}{
		{"r", "1"},
		{"???", "1"},
		{"?rv", "2"},
		{"r?b?r?b?", "4"},
		{"?rb?yb", "5"},
		{"\r\nrgbrgbrgbr\r\n", "3"},
	}
	for _, tt := range tests {
		t.Run(tt.barcode, func(t *testing.T) {
			got, err := Part1(tt.barcode)
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestPart1RejectsInvalidLists(t *testing.T) {
	for _, input := range []string{"", " \r\n", "r\n\no", "rx"} {
		t.Run(input, func(t *testing.T) {
			if _, err := Part1(input); err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}

func TestPart2(t *testing.T) {
	input := "rro??\n?g\n?g???\n??r?????\n??g?\n??\nyy?v?o\n???v\nb?g??\n?y??v?or\n????r?o\n??\n?????\n?r??v?r"
	got, err := Part2(input)
	if err != nil {
		t.Fatal(err)
	}
	if got != "16" {
		t.Fatalf("got %q, want %q", got, "16")
	}
}

func TestPart2RemovesLineBreaksBeforeCounting(t *testing.T) {
	got, err := Part2("r\r\nr")
	if err != nil {
		t.Fatal(err)
	}
	if got != "1" {
		t.Fatalf("got %q, want %q", got, "1")
	}
}

func TestPart2RejectsInvalidBarcodes(t *testing.T) {
	for _, input := range []string{"", "\r\n", "r\nx"} {
		t.Run(input, func(t *testing.T) {
			if _, err := Part2(input); err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}
