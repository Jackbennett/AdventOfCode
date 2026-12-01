package frequency

import (
	"reflect"
	"testing"
)

func TestMostCommon(t *testing.T) {
	got, err := MostCommon([]string{"b", "a", "c", "a", "b", "a"}, 2)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"a", "b"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestLeastCommon(t *testing.T) {
	got, err := LeastCommon([]string{"b", "a", "c", "a", "b", "a"}, 2)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"c", "b"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestLeastCommonAllowsTiesWithinSelection(t *testing.T) {
	got, err := LeastCommon([]int{1, 2, 3, 3}, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0]+got[1] != 3 {
		t.Fatalf("got %v, want 1 and 2 in either order", got)
	}
}

func TestLeastCommonRejectsInvalidSelections(t *testing.T) {
	tests := []struct {
		name   string
		values []int
		n      int
	}{
		{"empty", nil, 1},
		{"zero count", []int{1}, 0},
		{"negative count", []int{1}, -1},
		{"too few distinct", []int{1, 1, 2}, 3},
		{"cutoff tie", []int{1, 1, 2, 3}, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := LeastCommon(tt.values, tt.n); err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}

func TestMostCommonAllowsTiesWithinSelection(t *testing.T) {
	got, err := MostCommon([]int{1, 2, 1, 2, 3}, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0]+got[1] != 3 {
		t.Fatalf("got %v, want 1 and 2 in either order", got)
	}
}

func TestMostCommonRejectsInvalidSelections(t *testing.T) {
	tests := []struct {
		name   string
		values []int
		n      int
	}{
		{"empty", nil, 1},
		{"zero count", []int{1}, 0},
		{"negative count", []int{1}, -1},
		{"too few distinct", []int{1, 1, 2}, 3},
		{"cutoff tie", []int{1, 1, 2, 3}, 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := MostCommon(tt.values, tt.n); err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}
