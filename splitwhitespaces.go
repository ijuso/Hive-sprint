package sprint
// import "fmt"

func SplitWhitespaces(s string) []string {

	slice := []string{}
	newword := ""

	for _, r := range s {

		if r == ' ' || r == '\n' ||r == '\t' {
			slice = append(slice, newword)
			newword = ""
		}
		newword += string(r)
		// fmt.Println(newword)
	}
	slice = append(slice, newword)
	// fmt.Println("slice", slice)
	return slice
}

// func main() {
// 	fmt.Println(SplitWhitespaces("Hello! How have you been?"))

// }
