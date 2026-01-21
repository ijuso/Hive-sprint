package sprint



func ShiftBy(r rune, step int) rune {
	step=step%26
	n:= int(r) + step
	
	
	return rune(n)
	

}


