package main
import "fmt"


func CombN(n int) []string {
	var result []string

	var backtrack func(start int, comb string)
	backtrack = func(start int, comb string) {
		if len(comb) == n {
			result = append(result, comb)
			return
		}
		for i := start; i <= 9; i++ {
			backtrack(i+1, comb+string('0'+i)) // convert digit to string manually
		}
	}

	backtrack(0, "")
	return result
}



func main() {

	fmt.Println(CombN(3))
}
