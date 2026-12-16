// Panic adalah function di Go yang menghentikan eksekusi program saat terjadi error atau kondisi darurat.
// Meski program terhenti dan kode setelahnya tidak dijalankan,
// function yang di-defer tetap akan dieksekusi sebelum program berhenti

package main

import "fmt"

func endApp() {
	fmt.Println("End App")
}

func runApp(error bool) {
	defer endApp()
	if error { // jika error True
		panic("WAAAAA APLIKASI BERHENTII!!!!! KARENA ERROR") // jika ini jalan maka function ini berhenti
	}
	fmt.Println("Aplikasi berjalan dengan normal :)")
}

func main() {

	fmt.Println("ini versi True nya")
	runApp(false)
	fmt.Println("ini versi True nya")
	runApp(true)
}
