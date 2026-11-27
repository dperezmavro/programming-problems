package main

import (
	"strings"
	"testing"
)

func TestTreeContructor(t *testing.T) {
	tests := []struct {
		input  []string
		output string
	}{
		{
			input:  []string{"(1,2)", "(2,4)", "(5,7)", "(7,2)", "(9,5)"},
			output: "true",
		},
		{
			input:  []string{"(1,2)", "(3,2)", "(2,12)", "(5,2)"},
			output: "false",
		},
	}

	for _, tt := range tests {
		t.Run(strings.Join(tt.input, " "), func(t *testing.T) {
			result := TreeConstructor(tt.input)
			if result != tt.output {
				t.Errorf("mismatched results for %+v: expected %s, got %s", tt.input, tt.output, result)
			}
		})
	}
}

func TestSplitPair(t *testing.T) {
	tests := []struct {
		input string
		want  [2]int
		err   bool
	}{
		{
			input: "(1,1)",
			want:  [2]int{1, 1},
			err:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			i1, i2, err := split_pair(tt.input)
			if tt.err != (err != nil) {
				t.Errorf("unexpected error : %+v", err)

			}
			if i1 != tt.want[0] || i2 != tt.want[1] {
				t.Errorf("incorrect result: want %+v , got %d: %d", tt.want, i1, i2)
			}
		})
	}
}
