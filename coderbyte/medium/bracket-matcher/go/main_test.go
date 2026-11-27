package main

import "testing"

func TestBracketMatcher(t *testing.T) {
	tests := []struct {
		input  string
		output string
	}{
		{
			input:  "(coder)(byte))",
			output: "0",
		},
		{
			input:  "(c(oder)) b(yte)",
			output: "1",
		},
		{
			input:  "no branckets here",
			output: "1",
		},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			out := BracketMatcher(tt.input)
			if tt.output != out {
				t.Errorf("mismatched output: want %s got %s", tt.output, out)
			}
		})
	}
}
