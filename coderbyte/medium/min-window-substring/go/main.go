package main

func MinWindowSubstring(strArr []string) string {
	left := 0

	haystack := strArr[0]
	needle_str := strArr[1]
	needle_map := map[rune]int{}
	min_string := ""

	// initialise the map
	for _, r := range needle_str {
		needle_map[r]++
	}
	curr_map := map[rune]int{}
	for right, r := range haystack {
		curr_map[r]++
		for is_submap(curr_map, needle_map) {
			if min_string == "" {
				min_string = haystack[:right+1]
			} else {
				tmp := haystack[left : right+1]
				if len(tmp) < len(min_string) {
					min_string = tmp
				}
			}

			rr := rune(haystack[left])
			curr_map[rr]--
			if curr_map[rr] == 0 {
				delete(curr_map, rr)
			}
			left++
		}
	}

	return min_string

}

func is_submap(curr, needle map[rune]int) bool {
	for k, v := range needle {
		if vv, ok := curr[k]; !ok || v > vv {
			return false
		}
	}
	return true
}

// do not modify below here, readline is our function
// that properly reads in the input for you
func main() {
	// fmt.Println(MinWindowSubstring(readline()))
}
