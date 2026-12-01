package input

import (
	"fmt"
	"strconv"
	"strings"
)

func Integers(text string) ([]int64, error) {
	fields := strings.Fields(text)
	values := make([]int64, len(fields))
	for i, field := range fields {
		value, err := strconv.ParseInt(field, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("integer %d (%q): %w", i+1, field, err)
		}
		values[i] = value
	}
	return values, nil
}
