// Recover adalah function di Go untuk menangkap pesan dari panic sehingga program tidak berhenti total
// dan tetap bisa melanjutkan eksekusi setelahnya.
// Agar berfungsi menangkap panic di dalam sebuah function, recover harus dipanggil di dalam defer function

package main

import "fmt"

func endApp() {
	massageError := recover()
	if massageError != nil { // Recover harus dipanggil di dalam defer function agar sempat dijalankan saat panic naik ke atas; jika diletakkan langsung setelah panic, kodenya tidak akan tercapai
		fmt.Println("Pesan Error:", massageError)
	}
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
