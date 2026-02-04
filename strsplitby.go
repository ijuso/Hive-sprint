package sprint
// import "fmt"

func StrSplitBy(s, sep string) []string {

	if s == "" || sep == "" {
		return []string{}

	}

	slice := []string{}
	// del := []string{sep}
	// fmt.Println(slice, del)

	// for _, r := range s {
	// 	if
	word:=""


	// }



	for i:=0;i < len(s);i++{

		if len(s) - i - len(sep) >= 0 && s[i:i+len(sep)] == sep {
			slice = append(slice, word)
			word=""
			i=i+len(sep)-1


		}else{
			word= word + string(s[i])

		}
	}
	// fmt.Println(word, slice)

	if len(word) > 0 {
	slice = append(slice, word)
	}


	return slice

}

// func main() {
// 	s := "HowYOUhaveYOUyouYOUbeen?"
// 	fmt.Println(StrSplitBy(s, "YOU"))
// }
