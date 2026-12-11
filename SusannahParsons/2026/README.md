# Advent of Code 2026

Go solutions using only the standard library. Install Go 1.21 or newer.
Run commands from this directory.

## Shared runner

```powershell
go test ./...
go run . -h
go run . -day 1 -part 1 -input .\inputs\day01.txt
go run . -day 1 -part 2 -input .\inputs\day01.txt
go run . -day 2 -part 1 -input .\inputs\day02.txt
go run . -day 2 -part 2 -input .\inputs\day02.txt
go run . -day 3 -part 1 -input .\inputs\day03.txt
go run . -day 3 -part 2 -input .\inputs\day03.txt
go run . -day 4 -part 1 -input .\inputs\day04.txt
go run . -day 4 -part 2 -input .\inputs\day04.txt
go run . -day 5 -part 1 -input .\inputs\day05.txt
go run . -day 5 -part 2 -input .\inputs\day05.txt
go run . -day 6 -part 1 -input .\inputs\day06.txt
go run . -day 6 -part 2 -input .\inputs\day06.txt
go run . -day 7 -part 1 -input .\inputs\day07.txt
go run . -day 7 -part 2 -input .\inputs\day07.txt
go run . -day 8 -part 1 -input .\inputs\day08.txt
go run . -day 8 -part 2 -input .\inputs\day08.txt
go run . -day 9 -part 1 -input .\inputs\day09.txt
go run . -day 9 -part 2 -input .\inputs\day09.txt
go run . -day 10 -part 1 -input .\inputs\day10.txt
go run . -day 11 -part 1 -input .\inputs\day11.txt
go run . -day 11 -part 2 -input .\inputs\day11.txt
```

Omit `-input` (or use `-input -`) to read standard input. Part 1 is the
default. Successful runs print only the answer; failures exit nonzero.
Both parts of Days 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, and 11 are registered.
Personal inputs belong in `inputs`, which is ignored by Git.

Day 2 computes forward distances around the repeating `roygbv` cycle using
modular arithmetic, including a full cycle for consecutive matching colors.
It accepts surrounding whitespace but rejects empty programs and invalid
instructions. Part 2 counts the remaining colors and greedily chooses the
furthest available color, consuming repeated copies together as full cycles.
Both parts run in linear time with constant extra space.
Run `go test ./day02` to check both parts' supplied examples and boundary cases.

Day 3 counts squares with four tree corners, including rotated squares in Part
2. It validates that the map is a nonempty rectangular grid containing only
`#` and `.`. Run `go test ./day03` to check the supplied examples and invalid maps.

Day 4 finds the shortest repeating instruction sequence compatible with each
barcode, treating `?` as any color. Part 2 removes line breaks first and treats
the document as one barcode. Run `go test ./day04` to check the examples and
invalid lists.

Day 5 counts distinct values reachable using each available microwave button
up to three times in Part 1, and finds all reachable values under the four-digit
screen limit in Part 2. Run `go test ./day05` to check the examples and button
operations.

Day 6 treats the light connections as an undirected graph, finding its center
in Part 1 and orienting its grid from three anchors in Part 2. Run
`go test ./day06` to check the examples and invalid graphs.

Day 7 resolves fixed, relative, and midpoint location constraints to find
`SHOVEL` in Part 1 and `X` in Part 2. Repeated location rules are checked for
consistency. Run `go test ./day07` to check the examples and constraint handling.

Day 8 extends a seed by appending the reverse of each step's selected slice,
then extracts the requested password range. Part 2 handles the large password
start without constructing the full string. Run `go test ./day08` to check the
examples and input validation.

Day 9 propagates possible pipe shapes and sums known trace print times in Part
1; Part 2 finds a single loop through all trace tiles. Run `go test ./day09` to
check the examples and invalid boards.

Day 10 finds shortest paths from robots to shelters and uses a minimum-cost
assignment to ensure each robot reaches a different shelter in Part 1. Part 2
searches broadcast instruction sequences over the joint robot positions. Both
parts multiply their minimum instruction counts for all regions. Run
`go test ./day10` to check the examples and assignment handling.

Day 11 interprets the accumulator's addition and subtraction instructions,
applying optional comparisons before each operation in Part 1. Part 2 works
backward from the target item number to count all possible location IDs. Both
parts use arbitrary precision integers. Run `go test ./day11` to check the
examples and instruction validation.

## Reusable helpers

- `internal/input.Integers` parses whitespace-separated signed 64-bit integers,
  including Windows line endings, and reports invalid values.
- `internal/frequency.MostCommon` and `LeastCommon` select any number of the
  most or least frequent distinct comparable values present in the input.
  They reject insufficient distinct values and ties at the selection cutoff
  rather than choosing an arbitrary answer.

Day 1 multiplies the three selected IDs using an arbitrary-precision integer.

## Adding a day: example first

1. Create a `day01` package in a `day01` directory.
2. Write `day01/day01_test.go` using the puzzle's example input and expected
   answer. Call `Part1(example)` directly and check both its error and answer.
   Store short examples as string constants in tests, or larger examples
   in `day01/testdata`.
3. Implement `Part1` in `day01/day01.go` with this signature:

   ```go
   func Part1(input string) (string, error)
   ```

   First get the example test passing:

   ```powershell
   go test ./day01
   ```

4. Import `"aoc2026/day01"` in `main.go`, and register the solver in `days`:

   ```go
   var days = map[int]runner.Puzzle{
       1: {Part1: day01.Part1},
   }
   ```

5. Run part 1 on the real input. When part 2 is available, repeat the
   example-test-first workflow for `Part2` and add `Part2: day01.Part2`
   to that day's registration.

Keep parsing and calculation in small functions independent of file access
and printing. The runner loads input once and passes its contents unchanged
to the chosen part, so each puzzle controls whitespace handling. Return
parsing errors rather than ignoring them. Convert numeric answers with
`strconv.Itoa` or `strconv.FormatInt`.

Reuse the existing helpers where appropriate. Keep new helpers focused on
the current puzzle, moving general-purpose operations into `internal`
packages when useful rather than building speculative utilities.
