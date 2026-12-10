// function ini bisa mengembalikan data

package main

import "fmt"

func panggilNama(nama string) string { // tipe data yang akhir adalah untuk return val
	if nama == "" {
		return "Hallo Bro"
	} else {
		return "Hallo " + nama
	}
}

func main() {
	fmt.Println(panggilNama(""))

	hasil := panggilNama("asep") // funct bisa di masukkan ke variable btw
	fmt.Println(hasil)
}
