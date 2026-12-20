package main

import "fmt"

type address struct {
	kota, provinsi, negara string
}

func main() {
	address1 := address{"Kyoto", "jawa barat", "indonesia"}
	address2 := &address1 // ini adalah pointer, dia akan menggunakan data yang sama dengan yang diatas
	// &address1 mengambil alamat variabel address2.

	address2.kota = "Tokyo"

	fmt.Println(address1)

	fmt.Println(address2) // dia menggunakan data yang sama jadi berubah juga 4
	// pointer tetap menyimpan alamat memori, tetapi fmt.Println() punya aturan khusus dalam menampilkan pointer ke struct.

	fmt.Printf("Address1: %p\n", &address1) // ini untuk akses alamat dari pointer
	fmt.Printf("Address2: %p\n", address2)

	fmt.Println("ini namanya deferencing", *address2)
}

// - %p = menampilkan alamat pointer dalam format hexadecimal.
// - \n = membuat baris baru (newline).
