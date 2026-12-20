package main

import (
	"errors" // Package errors digunakan untuk membuat nilai error.
	"fmt"
)

func pembagi(nilai int, pembagi int) (int, error) {
	if pembagi == 0 {
		return 0, errors.New("Pembagi tidak boleh 0") // errors.New membuat nilai error dari pesan teks yang diberikan.
	} else {
		hasil := nilai / pembagi
		return hasil, nil

	}
}

func main() {
	hasil, err := pembagi(0, 100)
	// hasil, err := pembagi(100, 0) // ini juga bisa btw
	if err == nil {
		fmt.Println("Hasil", hasil)
	} else {
		fmt.Println("Error", err.Error())
	}

}
