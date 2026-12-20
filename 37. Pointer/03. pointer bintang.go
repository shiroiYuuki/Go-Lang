package main

import "fmt"

type address struct {
	kota, provinsi, negara string
}

func main() {
	var address1 address = address{"Kyoto", "jawa barat", "indonesia"}

	var address2 *address = &address1 // Tanda * di depan tipe data menunjukkan bahwa variabel tersebut merupakan pointer.
	// Buat variabel pointer bernama address2 yang menyimpan alamat dari address1.

	var address3 *address = &address1 // Operator & digunakan untuk mendapatkan alamat dari sebuah variabel.

	address2.kota = "Tokyo"

	*address2 = address{"Kyoto", "sulawasi barat", "jepang"} // ini akan memaksa address 1 untuk ikut ke address 2
	// Akses struct yang ditunjuk address2, lalu ganti seluruh nilainya dengan struct baru yang diberikan.

	fmt.Println(address1) // maka ini juga akan ikut berubah
	fmt.Println(address2)
	fmt.Println(address3)
}

// - & digunakan untuk mengambil alamat suatu variabel.
// - * digunakan untuk mengakses nilai yang berada di alamat tersebut.
