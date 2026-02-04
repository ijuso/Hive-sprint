package main
import "fmt"

func GetFirstRune(s string) string {
	runeS :=[]rune(s)
	return string(runeS[0])

}

func main() {
	fmt.Println(GetFirstRune("kood"))
}
