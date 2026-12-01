package day01

import (
	"math/big"

	"aoc2026/internal/frequency"
	"aoc2026/internal/input"
)

func Part1(text string) (string, error) {
	return solve(text, frequency.MostCommon[int64])
}

func Part2(text string) (string, error) {
	return solve(text, frequency.LeastCommon[int64])
}

func solve(text string, selectIDs func([]int64, int) ([]int64, error)) (string, error) {
	ids, err := input.Integers(text)
	if err != nil {
		return "", err
	}
	selected, err := selectIDs(ids, 3)
	if err != nil {
		return "", err
	}
	product := big.NewInt(1)
	for _, id := range selected {
		product.Mul(product, big.NewInt(id))
	}
	return product.String(), nil
}
