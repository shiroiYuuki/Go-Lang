package main

import "fmt"

func ubahAngka(angkanya *int) {
	*angkanya = *angkanya * 2

}

func main() {
	var angka int

	fmt.Println("Masukkan Angka: ")
	fmt.Scan(&angka) // untuk input dari user

	ubahAngka(&angka) // function yang melakukan kalkulasinya

	fmt.Println("Setelah di ubah: ", angka)

}
