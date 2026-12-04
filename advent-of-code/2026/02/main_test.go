package main

import "testing"

func TestSolution(t *testing.T) {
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
			res := solutionA('r', tt.program)
			if res != tt.want {
				t.Errorf("wanted %d - got %d", tt.want, res)
			}
		})
	}
}
