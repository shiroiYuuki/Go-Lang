package main

import (
	"fmt"
)

func random() interface{} {
	return "Mary"
}

func main() {
	var hasil interface{} = random()
	// var hasilString string = hasil.(string)
	// fmt.Println(hasilString) // hasilnya jadi string

	switch value := hasil.(type) {
	case string:
		fmt.Println("Nilai", value, "adalah tipe data string")
	case int:
		fmt.Println("Nilai", value, "adalah tipe data integer")
	default:
		fmt.Println("Type tidak diketahui")
	}
}
