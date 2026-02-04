package main
// import "fmt"

func ToUpperCase(s string) string {

	runeS := []rune(s)

	for i, r := range runeS {
		if r >= 'a' && r <= 'z' {
			runeS[i] = r - 32

		}
	}
	return string(runeS)
}

// func main() {
// 	fmt.Println(ToUpperCase("Hello! How's your day going?"))
// }
