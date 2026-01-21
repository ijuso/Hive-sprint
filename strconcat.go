package sprint

import "fmt"

func StrConcat(s1, s2, delim string) string {
	var fullString string = s1 + delim + s2

	return fullString

}

func main() {
	fmt.Println(StrConcat("r", "just", "joo"))
}

