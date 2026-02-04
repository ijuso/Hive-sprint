package sprint
// import "fmt"

func GetLastRune(s string) rune {
	runeS := []rune(s)
	return runeS[(len(runeS) - 1)]

}

// func main() {
// 	fmt.Println(GetLastRune("kood"))
// }
