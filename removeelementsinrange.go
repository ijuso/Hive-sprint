package sprint
// import "fmt"

func RemoveElementsInRange(arr []float64, from, to int) []float64 {

	if from > to {
		from, to = to, from
	}
	//ensuring the bounds
	if from < 0 {
		from = 0
	}
	if to > len(arr) {
		to = len(arr)
	}

	var start = arr[0:from]
	var end = arr[to:]

	var result = append(start, end...)

return result


}

// func main() {
// 	// var result = []float64{10., .8, -4., 7.7, 3}
// 	// result = []
// 	// fmt.Println(result)
// 	fmt.Println(RemoveElementsInRange([]float64{10., .8, -4., 20., 7.7, 3}, 4, 1))
// }
