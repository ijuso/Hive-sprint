package sprint

import "fmt"

func Countdown(n int) string {
	var result string

	for i := n; i > 0; i-- {
		result += fmt.Sprintf("%d ", i)
	}

	result += "0!"
	return result
}

// func main() {
// 	fmt.Println(Countdown(7))
// }
