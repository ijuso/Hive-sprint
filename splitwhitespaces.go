package sprint
// import "fmt"

func SplitWhitespaces(s string) []string {

	slice := []string{}
	newword := ""

	for _, r := range s {

		if r == ' ' || r == '\n' ||r == '\t' {
			if newword != "" {
				slice = append(slice, newword)
				newword = ""
			}
			continue
		}
		newword += string(r)
		// fmt.Println(newword)
	}
	if newword != "" {
		slice = append(slice, newword)
	}
	return slice
}

// func main() {
// 	fmt.Println(SplitWhitespaces("Hello! How have you been?"))

// }
