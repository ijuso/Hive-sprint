package sprint

func ReverseAlphabetValue(ch rune) rune {
	n:=(122 - ch) + 97
	
	return (n)
}

func main() {
  println(string(ReverseAlphabetValue('a')))
}
