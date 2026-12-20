package main

import "fmt"

func ngubahAngka(angkanya *int) {
	*angkanya = 100

}

func main() {
	angka := 76

	fmt.Println("Sebelumn ", angka)

	ngubahAngka(&angka)

	fmt.Println("Sesudah ", angka)

}
