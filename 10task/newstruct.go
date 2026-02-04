package sprint
// import "fmt"

type Point struct {
	X float32
	Y float32
	Text string
}

func MakePoint(x, y float32, text string) Point {

	return Point {
		x, y, text,
	}
}
// func main() {
// 	fmt.Println(MakePoint(5, 6, "hello"))
// }
