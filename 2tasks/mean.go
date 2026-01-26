package sprint

func Mean(a, b, c float32) float32 {
	var totalsum = (a + b + c) / 3
	return totalsum

}

func main() {
	print(Mean(8, 3, 6))

}
