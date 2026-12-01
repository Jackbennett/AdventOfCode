package frequency

import (
	"fmt"
	"sort"
)

// MostCommon returns n distinct values in descending frequency order.
// Ties within the result have unspecified order; a tie at the cutoff is an error.
func MostCommon[T comparable](values []T, n int) ([]T, error) {
	return common(values, n, false)
}

// LeastCommon returns n distinct observed values in ascending frequency order.
// Ties within the result have unspecified order; a tie at the cutoff is an error.
func LeastCommon[T comparable](values []T, n int) ([]T, error) {
	return common(values, n, true)
}

func common[T comparable](values []T, n int, least bool) ([]T, error) {
	order := "most"
	if least {
		order = "least"
	}
	if n < 1 {
		return nil, fmt.Errorf("number of %s common values must be positive", order)
	}
	counts := make(map[T]int)
	for _, value := range values {
		counts[value]++
	}
	if len(counts) < n {
		return nil, fmt.Errorf("need %d distinct values, got %d", n, len(counts))
	}
	distinct := make([]T, 0, len(counts))
	for value := range counts {
		distinct = append(distinct, value)
	}
	sort.Slice(distinct, func(i, j int) bool {
		if least {
			return counts[distinct[i]] < counts[distinct[j]]
		}
		return counts[distinct[i]] > counts[distinct[j]]
	})
	if n < len(distinct) && counts[distinct[n-1]] == counts[distinct[n]] {
		return nil, fmt.Errorf("frequency tie at cutoff for the %d %s common values", n, order)
	}
	return distinct[:n], nil
}
