package sprint

func BetweenLimits(from, to rune) string {

	//if statement to make it so input values dont matter in what order they are inputted
	if from > to {
		from, to = to, from
	}

	var result string

	// crreating for loop, where we create variable r that takes from and increases it by one to get letters between the the inputted values

	for r := from + 1; r < to; r++ {
		result += string(r)
	}
	return result

}
