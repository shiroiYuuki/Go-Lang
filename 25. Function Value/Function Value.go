package main

import "fmt"

func GoodBye(name string) string {
	return "Good Bye " + name
}

func main() {

	sayGoodBye := GoodBye // contoh function value, karena functionnya bisa masukkan di variable

	hasil := sayGoodBye("Mary") // hasilnya di masukkan ke variable "Hasil"
	fmt.Println(hasil)
	fmt.Println(sayGoodBye("Tokino"))

}

// untungnya jika
