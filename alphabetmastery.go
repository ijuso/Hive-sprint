package main

// import "fmt"

func AlphabetMastery(n int) string {
	var result = ""
	var endLetter int = 97 + n
	if (n <= 26){
		for i:= 97; i < endLetter; i++{
			result += string(rune(i))
		}
	}
	return result

}

// func main() {
// 	fmt.Println(AlphabetMastery(6))
// }
