// package main

// import "fmt"

func Doop(a int, op string, b int) int {


	var result int

	switch op {
	case "+":
		result = a + b
	case "-":
		result = a - b
	case "/":
		result = a / b
	case "*":
		result = a * b
	case "%":
		result = a % b


	}


	return result

}
// func main() {
// 	fmt.Println(Doop(5, "/", 3))
// }
