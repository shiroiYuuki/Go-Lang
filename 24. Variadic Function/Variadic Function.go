package main

import "fmt"

func sumAll(angka ...int) int { // angka ...int, ini harus di paling belakang jika parameter lebih dari satu
	total := 0
	for _, nilai := range angka {
		total += nilai
	}
	return total
}

func main() {
	total := sumAll(10, 90, 30, 50, 40)
	fmt.Println(total)

	slice := []int{10, 20, 30, 40, 50} // jika sudah punya slice bisa langsung di oper ke sumAll
	total = sumAll(slice...)
	fmt.Println(total)
}
