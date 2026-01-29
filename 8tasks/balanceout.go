package sprint
// import "fmt"
//for testing

func BalanceOut(arr []bool) []bool {

	//creating ariables for counters
	counterTrue := 0
	counterFalse := 0

	//counting trues and falses
	for i := range arr {
		if arr[i] == true {
			counterTrue++
		} else {
			counterFalse++
		}

	}
	if counterTrue > counterFalse {
		diff := counterTrue - counterFalse
		for i := 0; i < diff; i++ {
			arr = append(arr, false)
		}
	}

		if counterTrue < counterFalse {
			diff := counterFalse - counterTrue
			for i := 0; i < diff; i++ {
				arr = append(arr, true)
			}


	}
	return arr
}








// for testing
// func main() {


// 	fmt.Println(BalanceOut([]bool{true, false, false, false}))


// }
