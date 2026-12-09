package day09

import "testing"

func TestPart1(t *testing.T) {
	tests := []struct {
		name string
		grid string
		want string
	}{
		{
			name: "small board",
			grid: "F-7\n|#|\nL-J",
			want: "50104",
		},
		{
			name: "partially repaired example",
			grid: `...#..
......
F...F.
L..7..
......
...#..`,
			want: "290521",
		},
		{
			name: "larger board",
			grid: `..........
.|.F..|...
..|....-..
...L.F-..J
L...#...-.
.....-...|
..7#L..|..
|.........
..||..-.-.
..........`,
			want: "1853455",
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

func TestPart2(t *testing.T) {
	tests := []struct {
		name string
		grid string
		want string
	}{
		{
			name: "small board",
			grid: `...#..
......
F...F.
L..7..
......
...#..`,
			want: "662985",
		},
		{
			name: "larger board",
			grid: `..........
.|.F..|...
..|....-..
...L.F-..J
L...#...-.
.....-...|
..7#L..|..
|.........
..||..-.-.
..........`,
			want: "2663193",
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

func TestPart1RejectsInvalidBoards(t *testing.T) {
	for _, grid := range []string{"", "F.\n.", "Fx"} {
		t.Run(grid, func(t *testing.T) {
			if _, err := Part1(grid); err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}
