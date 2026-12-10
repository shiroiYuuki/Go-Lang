package main

import "fmt"

func main() {
	name := "Yuuki"
	counter := 0

	increment := func() {
		name := "Mary" // ini membuat variable baru
		// name = "Tokino" // ini marubah data variable di atas
		fmt.Println("Increment")
		counter++ // untuk menambah variable diatas
		fmt.Println(name)
	}

	increment() // menambahkan variable diatas
	increment()

	fmt.Println(counter)
	fmt.Println(name)
}
