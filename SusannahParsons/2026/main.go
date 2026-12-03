package main

import (
	"errors"
	"flag"
	"fmt"
	"os"

	"aoc2026/day01"
	"aoc2026/day02"
	"aoc2026/day03"
	"aoc2026/internal/runner"
)

var days = map[int]runner.Puzzle{
	1: {Part1: day01.Part1, Part2: day01.Part2},
	2: {Part1: day02.Part1, Part2: day02.Part2},
	3: {Part1: day03.Part1, Part2: day03.Part2},
}

func main() {
	if err := runner.Run(os.Args[1:], os.Stdin, os.Stdout, days); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return
		}
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
