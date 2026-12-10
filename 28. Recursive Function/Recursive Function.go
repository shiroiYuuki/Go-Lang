package main

import "fmt"

func factorialLoop(value int) int {
	result := 1
	for i := value; i > 0; i-- {
		result *= i // result = result * i // jika tidak ada batasannya maka akan terjadi stack overflow
	}
	return result
}

func factorialRecursive(value int) int {
	if value == 1 { // saat membuat recursive function maka harus ada yg menghentikannya
		return 1 // ini yang membuatnya berhenti
	} else {
		return value * factorialRecursive(value-1) // ini recursive function
	}
}

func main() {
	loop := factorialLoop(10)
	fmt.Println(loop)
	// fmt.Println(5 * 4 * 3 * 2 * 1)

	recursive := factorialRecursive(10)
	fmt.Println(recursive)

	fmt.Println(factorialRecursive(10))
}
