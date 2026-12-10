package main

import "fmt"

func testing() (firstName, middleName, lastName string) { // karena banyak dan sama bisa di letakkan di belakang saja
	firstName = "Tokino"
	middleName = "Mary"
	lastName = "Testing"

	return // firstName, middleName, lastName // ini gk wajib
}

func main() {
	a, b, c := testing()

	fmt.Println(a)
	fmt.Println(b)
	fmt.Println(c)
}
