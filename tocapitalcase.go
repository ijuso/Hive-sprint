// package main
// import "fmt"
package sprint


func ToCapitalCase(s string) string {

	// runeS := []rune(s)
	// "H oo"
	slice := []rune{}
	var inword bool = false

	for _, r := range s {
		if !inword {
			//
			if r >= 'a' && r <= 'z' {
				r -= 32
				inword = true

			} else if r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' {
				inword = true
			}
		}else { // inword == true
			//
			if r >= 'A' && r <= 'Z' {
				r += 32
			} else if !(r >= 'a' && r <= 'z') && !(r >= '0' && r <= '9') {
				inword = false
			}

		}
		slice = append(slice, r)
	}
	return string(slice)
}


	// runeS := []rune(s)


	// for i, r:= range runeS {
	// 	if r >= 'a' && r <= 'z' && i != 0 && runeS[i-1] == ' ' {

	// 	}
	// 	}
	// 	return string(runeS)

// func main() {
// 	fmt.Println(ToCapitalCase("Hello! Great to see you! How-are-you-doing-2day?"))
// }
