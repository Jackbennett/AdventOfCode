package input

import (
	"reflect"
	"strings"
	"testing"
)

func TestIntegers(t *testing.T) {
	got, err := Integers(" \r\n57\r\n-12\t0 76\n")
	if err != nil {
		t.Fatal(err)
	}
	if want := []int64{57, -12, 0, 76}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestIntegersRejectsInvalidValues(t *testing.T) {
	for _, value := range []string{"invalid", "9223372036854775808"} {
		_, err := Integers("57\n" + value)
		if err == nil || !strings.Contains(err.Error(), "integer 2") {
			t.Fatalf("got %v, want error identifying integer 2", err)
		}
	}
}
