package sprint


func StrConcat(s1, s2, delim string) string {
	var fullString string = s1 + delim + s2

	return fullString

}

func main() {
	println(StrConcat("r", "just", "joo"))
}

