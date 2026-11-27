package main

func BracketMatcher(str string) string {
	unbalanced := "0"
	balanced := "1"

	// used using a stack
	// stack := make([]rune, 0, len(str))

	// for _, c := range str {
	// 	switch c {
	// 	case '(':
	// 		stack = append(stack, '(')
	// 	case ')':
	// 		if len(stack) == 0 {
	// 			return unbalanced
	// 		} else {
	// 			stack = stack[:len(stack)-1]
	// 		}
	// 	default:
	// 		continue
	// 	}
	// }

	// used using a counter
	openCount := 0
	for _, c := range str {
		switch c {
		case '(':
			openCount++
		case ')':
			if openCount == 0 {
				return unbalanced
			}
			openCount--
		default:
			continue
		}
	}

	// code goes here
	return balanced

}

func main() {}
