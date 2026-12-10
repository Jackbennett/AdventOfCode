package day10

import "testing"

const example = `###################
#@#...#@....#@....#
#.#.#.#.###.#.#####
#...#.#.#.#.#.#...#
#.#####.#.#.#.#.#.#
#....S#...#S#...#S#
###################

#########################
#@..#.#@....#@..#.#@....#
#.###.#.#####.#.#.#####.#
#.....#.#...#.#.#.#.#...#
#####.#.#.###.###.#.#.###
#....S#....S#....S#....S#
#########################

#########################
#@..#...#@....#.#@......#
#.#.#.#.#.#####.#.#.#####
#.#...#.#.#.....#.#.....#
#.#######.#.###.#.#####.#
#...#...#.#...#.#.#...#.#
#.#.#.###.###.#.#.###.#.#
#.#....S#.....#S#...#..S#
#########################`

func TestPart1(t *testing.T) {
	got, err := Part1(example)
	if err != nil {
		t.Fatal(err)
	}
	if got != "48384" {
		t.Fatalf("got %q, want %q", got, "48384")
	}
}

func TestPart2(t *testing.T) {
	got, err := Part2(example)
	if err != nil {
		t.Fatal(err)
	}
	if got != "11424" {
		t.Fatalf("got %q, want %q", got, "11424")
	}
}

func TestPart1SingleRobot(t *testing.T) {
	got, err := Part1("#####\n#@S.#\n#####")
	if err != nil {
		t.Fatal(err)
	}
	if got != "1" {
		t.Fatalf("got %q, want %q", got, "1")
	}
}

func TestPart2SingleRobot(t *testing.T) {
	got, err := Part2("#####\n#@S.#\n#####")
	if err != nil {
		t.Fatal(err)
	}
	if got != "1" {
		t.Fatalf("got %q, want %q", got, "1")
	}
}

func TestMinimumAssignmentFindsGlobalMinimum(t *testing.T) {
	got, err := minimumAssignment([][]int{{1, 2}, {1, 100}})
	if err != nil {
		t.Fatal(err)
	}
	if got != 3 {
		t.Fatalf("got %d, want %d", got, 3)
	}
}

func TestBroadcastMovementDoesNotCollide(t *testing.T) {
	got := moveBroadcast([]byte("..##"), 4, []int{0, 1}, 1)
	want := []int{0, 1}
	for index := range want {
		if got[index] != want[index] {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
}

func TestPart1RejectsInvalidRegions(t *testing.T) {
	for _, input := range []string{
		"",
		"#####\n#@S#",
		"#####\n#@XS#\n#####",
		"#####\n#@###\n###S#",
	} {
		t.Run(input, func(t *testing.T) {
			if _, err := Part1(input); err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}
