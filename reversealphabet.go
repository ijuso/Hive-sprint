// package main

// import "fmt"

func ReverseAlphabet(step int) string {

	result := ""

	if step <= 0 {
		step = 1
	}
	for i := 122; i >= 97; i -= step {
		result += string(i)
	}


	return result
}

// func main() {
// 	fmt.Println(ReverseAlphabet(5))
// }
