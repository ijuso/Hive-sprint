package sprint
// import "fmt"

func StrReverse(s string) string {

	runeS := []rune(s)

	for i, j := 0, len(runeS)-1; i <j; i, j = i+1, j-1 {
		runeS[i], runeS[j] = runeS[j], runeS[i]
	}

		return string(runeS)


}

// func main() {
// 	fmt.Println(StrReverse("Hello Coder!"))
// }
