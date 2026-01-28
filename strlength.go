package sprint
// import "fmt"


func StrLength(s string) []int {
	runeS := []rune(s)
	p := []int{}
	p = append(p, len(runeS), len(s))

	return p

}

// func main() {
// 	fmt.Println(StrLength("Hello World!"))
// }
