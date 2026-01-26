package sprint

func Accumulate(n int) int {

	result := 0

	if n >= 0 {
		for i := n; i > 0; i-- {
			result = result + i

		}
	}
	return result
}
