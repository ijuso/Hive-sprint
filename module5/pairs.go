package main
import "fmt"

func Pairs() string {
	var result string


	for i:=0; i < 100; i++ {
		for j:=i + 1; j < 100; j++ {
					result += fmt.Sprintf("%02d %02d, ", i, j)

		}
	}

	result = result[:len(result)-2]
return result

}

func main() {
	fmt.Println(Pairs())
}
