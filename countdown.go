package sprint

func Countdown(n int) string {
	var result string

	for i := n; i > 0; i -= 2 {
		result += string('0'+ rune(i)) + ",  "
	}

	result += "0!"
	return result
}

// func main() {
//  	println(Countdown(7))
//  }
