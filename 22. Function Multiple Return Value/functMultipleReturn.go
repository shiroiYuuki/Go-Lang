package main

import "fmt"

func testing() (string, string, string) {
	return "Tokino", "Mary", "Testing"
}

func main() {
	firstName, middleName, lastName := testing()

	fmt.Println("first:", firstName)
	fmt.Println("middle:", middleName)
	fmt.Println("Last:", lastName)
	fmt.Println("Gabungan Ketiganya:", firstName, middleName, lastName)

	first, _, _ := testing() // kalo cuman mau ambil awalnya saja
	fmt.Println(first)
}
