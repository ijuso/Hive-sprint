package sprint
// import "fmt"

func IsNumeric(s string) bool {

	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// func main() {
// 	fmt.Println(IsNumeric("012345"))
// 	fmt.Println(IsNumeric("01+23-45"))
// }
