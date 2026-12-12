package main

import "testing"

func TestSolutionA(t *testing.T) {
	tests := []struct {
		program string
		want    int
	}{
		{
			program: "obbvb",
			want:    16,
		},

		{
			program: "roygbv",
			want:    11,
		},

		{
			program: "vbgyor",
			want:    30,
		},

		{
			program: "vvvvvv",
			want:    35,
		},
	}

	for _, tt := range tests {
		t.Run(tt.program, func(t *testing.T) {
			res := solutionA(tt.program)
			if res != tt.want {
				t.Errorf("wanted %d - got %d", tt.want, res)
			}
		})
	}
}

func TestSolutionB(t *testing.T) {
	type result struct {
		distance int
		program  string
	}
	tests := []struct {
		program string
		want    result
	}{
		{
			program: "rybryb",
			want: result{
				distance: 32,
				program:  "rrbbyy",
			},
		},

		{
			program: "vrvbvg",
			want: result{
				distance: 33,
				program:  "rvvvbg",
			},
		},

		{
			program: "groovyyoyo",
			want: result{
				distance: 55,
				program:  "rvgyyyoooo",
			},
		},

		{
			program: "roygbvroygbvroygbv",
			want: result{
				distance: 103,
				program:  "rrrvvvbbbgggyyyooo",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.program, func(t *testing.T) {
			prog, dist := solutionB(tt.program)
			if dist != tt.want.distance {
				t.Errorf("wanted %d - got %d", tt.want.distance, dist)
			}

			if tt.want.program == "" {
				return
			}

			if tt.want.program != prog {
				t.Errorf("wanted %s - got %s", tt.want.program, prog)
			}
		})
	}
}
