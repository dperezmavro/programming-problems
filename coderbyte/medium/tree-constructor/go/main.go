package main

import (
	"fmt"
	"log"
	"strconv"
	"strings"
)

type Node struct {
	l *Node
	r *Node
	v int
}

func TreeConstructor(strArr []string) string {
	if len(strArr) == 0 {
		return "false"
	}

	var root *Node = nil
	nodes := map[int]*Node{}
	incomplete_nodes := false
	for _, n_s := range strArr {
		child_i, parrent_i, err := split_pair(n_s)
		if err != nil {
			log.Printf("unable to parse pair: %s: %+v", n_s, err)
			return "false"
		}

		parrent_n := get_or_create_node(parrent_i, nodes)
		if root == nil {
			log.Printf("creating first root with %d\n", parrent_n.v)
			root = parrent_n
		}

		child_n := get_or_create_node(child_i, nodes)

		if parrent_n.l != nil && parrent_n.r != nil {
			log.Printf("returning false for parent %+v when adding child %+v", parrent_n, child_n)
			return "false"
		}

		if parrent_n.v > child_n.v {
			parrent_n.l = child_n
		} else {
			parrent_n.r = child_n
		}
	}

	log.Printf("final root is: %d\n", root.v)

	if incomplete_nodes {
		return "false"
	}

	return "true"
}

func get_or_create_node(i int, nodes map[int]*Node) *Node {
	if n, ok := nodes[i]; ok {
		return n
	}

	n := &Node{v: i}
	nodes[i] = n
	return n
}

func split_pair(in string) (int, int, error) {
	in = strings.TrimLeft(in, "(")
	in = strings.TrimRight(in, ")")
	pairs := strings.Split(in, ",")
	if len(pairs) != 2 {
		return 0, 0, fmt.Errorf("unparseable input: %s", in)
	}

	i1, err := strconv.Atoi(pairs[0])
	if err != nil {
		return 0, 0, fmt.Errorf("error parsing i1: %s: %+v", pairs[0], err)
	}

	i2, err := strconv.Atoi(pairs[1])
	if err != nil {
		return 0, 0, fmt.Errorf("error parsing i2: %s: %+v", pairs[1], err)
	}

	return i1, i2, nil
}

// do not modify below here, readline is our function
// that properly reads in the input for you
func main() {

}
