package main

// import "fmt"

func ReverseAlphabet(step int) string {

	result := ""

	if step <= 0 {
		step = 1
	}
	for i := 'z'; i >= 'a'; i -= rune(step) {
		result += string(i)
	}


	return result
}

// func main() {
// 	fmt.Println(ReverseAlphabet(-2))
// }
