package sprint
// import "fmt"


func StrConcatWith(strs []string, sep string) string {

	x := ""

	for _, r := range strs {
		x += r + sep
	}


	return string(x[:len(x)-len(sep)])

}

// func main() {
// 	toConcat := []string{"Three", " Two", " One", " Go!"}
// 	fmt.Println(StrConcatWith(toConcat, "."))
// }
