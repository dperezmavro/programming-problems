package main

import (
	"fmt"
	"log"
	"strings"
)

type Tree struct {
	Val int
	L   *Tree
	R   *Tree
}

func new(arr []int) *Tree {
	if len(arr) < 1 {
		return nil
	}

	return fromSlice(arr)
	// return fromSlice(arr, 0, len(arr)-1)
}

func fromSlice(arr []int) *Tree {
	if len(arr) == 0 {
		return nil
	}

	if len(arr) == 1 {
		return &Tree{Val: arr[0]}
	}

	idx := len(arr) / 2
	n := &Tree{
		Val: arr[idx],
		L:   fromSlice(arr[:len(arr)/2]),
		R:   fromSlice(arr[(len(arr)/2)+1:]),
	}

	return n
}

func (t Tree) String() string {
	b := strings.Builder{}

	if t.R != nil {
		b.WriteString(t.R.String())
		b.WriteRune(' ')
	}

	b.WriteString(fmt.Sprintf("%d", t.Val))

	if t.L != nil {
		b.WriteRune(' ')
		b.WriteString(t.L.String())
	}

	return b.String()
}

func main() {
	arrays := [][]int{
		{0, 1, 2},
		{0, 1, 2, 3},
		{0, 1, 2, 3, 4},
		{0, 1, 2, 3, 4, 5, 9, 10, 100},
		{-120, -40, -2, 0, 1, 2, 3, 4, 5, 9, 10, 100},
	}

	for _, arr := range arrays {
		t := new(arr)
		log.Println(t)
	}
}
