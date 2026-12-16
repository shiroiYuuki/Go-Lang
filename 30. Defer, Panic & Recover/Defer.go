// defer adalah function di Go yang dijadwalkan untuk dieksekusi setelah sebuah function selesai berjalan,
// dan tetap dijalankan meskipun terjadi error atau panic
// Menurut spesifikasi Go, beberapa defer dieksekusi dengan urutan LIFO (Last In, First Out).

package main

import "fmt"

func logging() {
	fmt.Println("Selesai Memanggil Function Logging")
}

func menjalankanApk(nilai int) {
	defer logging() // defer harus di paling atas, jadi ketika error, tetap dijalankan

	fmt.Println("Aplikasi Sedang Berjalan")
	hasil := 10 / nilai

	fmt.Println("Hasil dari ", nilai, "dibagi 10 adalah: ", hasil)
}

func main() {
	menjalankanApk(0) // defer akan tetap di jalankan walaupun error karena 10 tidak bisa di bagi dengan 0

	defer fmt.Println("Ketiga") // defer menunda eksekusi sebuah function sampai function yang membungkusnya selesai.

	fmt.Println("Pertama")
	fmt.Println("Kedua")
}
