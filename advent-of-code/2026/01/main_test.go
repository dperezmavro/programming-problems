package main

import (
	"testing"
)

func TestMethods(t *testing.T) {
	numbers := []string{
		"43",
		"43",
		"43",
		"43",
		"43",
		"45",
		"45",
		"55",
		"57",
		"57",
		"57",
		"57",
		"57",
		"57",
		"76",
		"76",
		"76",
		"76",
		"78",
		"78",
		"78",
	}

	want := 186276
	got := mostCommonProduct(numbers)
	if want != got {
		t.Errorf("wanted %d got %d\n", want, got)
	}
}
