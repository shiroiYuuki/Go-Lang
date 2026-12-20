package main

import "fmt"

func main() {
	angka := 100

	ptr := &angka

	fmt.Println(ptr)  // alamat angka
	fmt.Println(*ptr) // 100

	*ptr = 500

	fmt.Println(angka) // 500
}
