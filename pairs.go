package sprint
import "fmt"

func Pairs() string {
	var result string


	for i:=0; i < 100; i++ {
		for j:=0; j < 100; j++ {
			if i < 100 {
					result += fmt.Sprintf("%02d %02d, ", i, j)
					}
		}
	}

return result

}

// func main() {
// 	fmt.Println(Pairs())
// }
