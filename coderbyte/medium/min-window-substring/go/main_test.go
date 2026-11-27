package main

import (
	"fmt"
	"strings"
	"testing"
)

func TestMinWindowSubstring(t *testing.T) {
	tests := []struct {
		input  []string
		output string
	}{
		{
			input:  []string{"ahffaksfajeeubsne", "jefaa"},
			output: "aksfaje",
		},
		{
			input:  []string{"aaffhkksemckelloe", "fhea"},
			output: "affhkkse",
		},
		{
			input:  []string{"aabdccdbcacd", "aad"},
			output: "aabd",
		},
		{
			input:  []string{"aaabaaddae", "aed"},
			output: "dae",
		},
	}

	for _, tt := range tests {
		t.Run(strings.Join(tt.input, " - "), func(t *testing.T) {
			result := MinWindowSubstring(tt.input)
			if tt.output != result {
				t.Errorf("wanted %s, got %s", tt.output, result)
			}
		})
	}
}

func TestIsSubMap(t *testing.T) {
	tests := []struct {
		m1       map[rune]int
		m2       map[rune]int
		is_submp bool
	}{
		{
			m1: map[rune]int{
				'a': 3,
				'b': 1,
				'c': 2,
			},
			m2: map[rune]int{
				'a': 3,
				'b': 1,
				'c': 2,
			},
			is_submp: true,
		},

		{
			m1: map[rune]int{
				'a': 1,
				'b': 1,
				'c': 1,
			},
			m2: map[rune]int{
				'a': 1,
				'b': 1,
				'c': 1,
			},
			is_submp: true,
		},

		{
			m1: map[rune]int{
				'a': 1,
				'b': 1,
				'c': 2,
				'd': 4,
			},
			m2: map[rune]int{
				'a': 1,
				'b': 1,
				'c': 2,
			},
			is_submp: true,
		},

		{
			m1: map[rune]int{
				'a': 1,
				'b': 1,
				'c': 2,
				'd': 4,
			},
			m2: map[rune]int{
				'a': 1,
				'b': 1,
				'c': 2,
				'd': 1,
			},
			is_submp: true,
		},
		{
			m1: map[rune]int{
				'a': 1,
				'b': 1,
				'c': 2,
			},
			m2: map[rune]int{
				'a': 1,
				'b': 1,
				'c': 2,
				'd': 1,
			},
			is_submp: false,
		},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("%+v-%+v", tt.m1, tt.m2), func(t *testing.T) {
			result := is_submap(tt.m1, tt.m2)
			if result != tt.is_submp {
				t.Errorf("wrong result : %t (wanted %t) for maps %+v - %+v", result, tt.is_submp, tt.m1, tt.m2)
			}
		})
	}
}
