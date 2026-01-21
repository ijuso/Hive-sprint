package sprint



func ShiftBy(r rune, step int) rune {
	for (step>=26) {
	step = step - 26
	}
	n:= int(r) + step
	if (n > 122) {
	n=(n-122)+96
	
	}
	
	return rune(n)
	

}


