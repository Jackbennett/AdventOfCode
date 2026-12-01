package runner

import (
	"flag"
	"fmt"
	"io"
	"os"
)

type Solver func(input string) (string, error)

type Puzzle struct {
	Part1 Solver
	Part2 Solver
}

func Run(args []string, stdin io.Reader, stdout io.Writer, days map[int]Puzzle) error {
	flags := flag.NewFlagSet("aoc2026", flag.ContinueOnError)
	flags.SetOutput(stdout)
	day := flags.Int("day", 0, "Puzzle day (required)")
	part := flags.Int("part", 1, "Puzzle part (1 or 2)")
	inputPath := flags.String("input", "-", "Input file, or - for standard input")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return fmt.Errorf("unexpected positional arguments: %v", flags.Args())
	}
	if *day < 1 {
		return fmt.Errorf("-day must be a positive number")
	}
	if *part != 1 && *part != 2 {
		return fmt.Errorf("-part must be 1 or 2")
	}

	puzzle, ok := days[*day]
	if !ok {
		return fmt.Errorf("day %d is not registered", *day)
	}
	solve := puzzle.Part1
	if *part == 2 {
		solve = puzzle.Part2
	}
	if solve == nil {
		return fmt.Errorf("day %d part %d is not implemented", *day, *part)
	}

	input := stdin
	if *inputPath != "-" {
		file, err := os.Open(*inputPath)
		if err != nil {
			return fmt.Errorf("open input: %w", err)
		}
		defer file.Close()
		input = file
	}
	data, err := io.ReadAll(input)
	if err != nil {
		return fmt.Errorf("read input: %w", err)
	}
	answer, err := solve(string(data))
	if err != nil {
		return fmt.Errorf("day %d part %d: %w", *day, *part, err)
	}
	if _, err := fmt.Fprintln(stdout, answer); err != nil {
		return fmt.Errorf("write answer: %w", err)
	}
	return nil
}
