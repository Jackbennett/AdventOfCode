package main

import (
	"errors"
	"flag"
	"fmt"
	"os"

	"aoc2026/day01"
	"aoc2026/day02"
	"aoc2026/day03"
	"aoc2026/day04"
	"aoc2026/day05"
	"aoc2026/day06"
	"aoc2026/day07"
	"aoc2026/day08"
	"aoc2026/day09"
	"aoc2026/day10"
	"aoc2026/day11"
	"aoc2026/internal/runner"
)

var days = map[int]runner.Puzzle{
	1:  {Part1: day01.Part1, Part2: day01.Part2},
	2:  {Part1: day02.Part1, Part2: day02.Part2},
	3:  {Part1: day03.Part1, Part2: day03.Part2},
	4:  {Part1: day04.Part1, Part2: day04.Part2},
	5:  {Part1: day05.Part1, Part2: day05.Part2},
	6:  {Part1: day06.Part1, Part2: day06.Part2},
	7:  {Part1: day07.Part1, Part2: day07.Part2},
	8:  {Part1: day08.Part1, Part2: day08.Part2},
	9:  {Part1: day09.Part1, Part2: day09.Part2},
	10: {Part1: day10.Part1, Part2: day10.Part2},
	11: {Part1: day11.Part1, Part2: day11.Part2},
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
