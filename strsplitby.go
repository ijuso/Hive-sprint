package main
import "fmt"

func StrSplitBy(s, sep string) []string {

	if s == "" {
		return []string{s}
	}

	slice := []string{}
	// del := []string{sep}
	// fmt.Println(slice, del)

	// for _, r := range s {
	// 	if
	word:=""


	// }



	for i:=0;i < len(s)-len(sep);i++{

		if len(s) - i - len(sep) >= 0 && s[i:i+len(sep)] == sep {
			slice = append(slice, word)
			word=""
			i=i+len(sep)-1


		}else{
			word= word + string(s[i])

		}
	}

	num := len(s)-len(sep)
	slice = append(slice, s[num-len(sep)+1:])


	return slice

}

func main() {
	s := "HowYOUhaveYOUyouYOUbeen?"
	fmt.Println(StrSplitBy(s, "YOU"))
}
