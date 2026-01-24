package sprint

// import "fmt"

func Doop(a int, op string, b int) int {


	var result int

	switch op {
	case "+":
		result = a + b
	case "-":
		result = a - b
	case "/":
		if b != 0 {
			result = a / b
		}
	case "*":
		result = a * b
	case "%":
		if b != 0 {
			result = a % b
		}
	default:
		result = 0


	}


	return result

}
// func main() {
// 	fmt.Println(Doop(5, "/", 3))
// }
