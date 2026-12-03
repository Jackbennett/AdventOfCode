package day03

import "testing"

func TestPart1(t *testing.T) {
	tests := []struct {
		name string
		grid string
		want string
	}{
		{
			name: "single corners",
			grid: "#...#\n.....\n.....\n.....\n#...#",
			want: "1",
		},
		{
			name: "two small squares",
			grid: "#..#\n.##.\n.##.\n#..#",
			want: "2",
		},
		{
			name: "four small and one large",
			grid: "#.#.#\n.....\n#.#.#\n.....\n#.#.#",
			want: "5",
		},
		{
			name: "solid grid",
			grid: "#####\n#####\n#####\n#####\n#####",
			want: "30",
		},
		{
			name: "windows line endings",
			grid: "\r\n#.#\r\n...\r\n#.#\r\n",
			want: "1",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Part1(tt.grid)
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestPart1RejectsInvalidMaps(t *testing.T) {
	for _, grid := range []string{"", " \r\n", "#.\n#", "#x"} {
		t.Run(grid, func(t *testing.T) {
			if _, err := Part1(grid); err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}

func TestPart2(t *testing.T) {
	tests := []struct {
		name string
		grid string
		want string
	}{
		{
			name: "grid aligned square",
			grid: "#...#\n.....\n.....\n.....\n#...#",
			want: "1",
		},
		{
			name: "rotated square",
			grid: ".#...\n....#\n.....\n#....\n...#.",
			want: "1",
		},
		{
			name: "diamond",
			grid: "..#..\n.....\n#...#\n.....\n..#..",
			want: "1",
		},
		{
			name: "larger rotated square",
			grid: "....#..\n.......\n#......\n.......\n......#\n.......\n..#....",
			want: "1",
		},
		{
			name: "six squares on aligned grid",
			grid: "#..#..#\n.......\n.......\n#..#..#\n.......\n.......\n#..#..#",
			want: "6",
		},
		{
			name: "six rotated and aligned squares",
			grid: "..#....\n....#..\n.#....#\n...#...\n#....#.\n..#....\n....#..",
			want: "6",
		},
		{
			name: "irregular map",
			grid: "#.###\n.##.#\n##.##\n.#.#.\n.##.#",
			want: "5",
		},
		{
			name: "solid grid",
			grid: "#######\n#######\n#######\n#######\n#######\n#######\n#######",
			want: "196",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Part2(tt.grid)
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestPart2RejectsInvalidMaps(t *testing.T) {
	for _, grid := range []string{"", " \r\n", "#.\n#", "#x"} {
		t.Run(grid, func(t *testing.T) {
			if _, err := Part2(grid); err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}
