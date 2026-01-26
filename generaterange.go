package sprint

// import "fmt" //testing

func GenerateRange(min, max int) []int {

	if min > max {
		return []int{}
	}
	var slice = []int{}
	for i := min; i < max; i++ {
		slice = append(slice, i)
	}
	return slice


}
// testing
// func main() {
// 	result := GenerateRange(-1, 4)
// 	fmt.Println(result)
// }
