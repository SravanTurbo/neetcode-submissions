/*
start: 12:15am
idea: stack
t: O(n) s: O(n)
end: 12:20am
*/

func evalRPN(tokens []string) int {
	stack := []int{}

	for _, token := range tokens {
		switch token {
			case "+":
				a := stack[len(stack)-1]
				b := stack[len(stack)-2]
				stack = stack[:len(stack)-2]
				stack = append(stack, a+b)
			case "*":
				a := stack[len(stack)-1]
				b := stack[len(stack)-2]
				stack = stack[:len(stack)-2]
				stack = append(stack, a*b)
			case "-":
				a := stack[len(stack)-1]
				b := stack[len(stack)-2]
				stack = stack[:len(stack)-2]
				stack = append(stack, b-a)
			case "/":
				a := stack[len(stack)-1]
				b := stack[len(stack)-2]
				stack = stack[:len(stack)-2]
				stack = append(stack, b/a)
			default:
				num, _ := strconv.Atoi(token)
				stack = append(stack, num) 
		}
	}

	return stack[0]
}
