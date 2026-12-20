package main

import (
	"container/ring" // package untuk struktur data ring (circular list / list melingkar)
	"fmt"
	"strconv" // package untuk konversi tipe data (angka <-> string)
)

func main() {
	// Membuat ring dengan 5 elemen.
	// Ring adalah list melingkar: elemen terakhir tersambung lagi ke elemen pertama.
	// Variabel "data" menunjuk ke salah satu elemen ring (posisi awal).
	// Semua elemen awalnya berisi nil.
	var data *ring.Ring = ring.New(5)

	// Perulangan sebanyak panjang ring (data.Len() = 5),
	// jadi i bernilai 0, 1, 2, 3, 4.
	for i := 0; i < data.Len(); i++ {

		// Mengisi nilai elemen ring yang sedang ditunjuk "data".
		// strconv.FormatInt(int64(i), 10) mengubah angka i menjadi string
		// (basis 10), lalu digabung dengan teks "Data ".
		// Hasil: "Data 0", "Data 1", dst.
		data.Value = "Data " + strconv.FormatInt(int64(i), 10)

		// Pindah ke elemen berikutnya di dalam ring.
		// Karena ring melingkar, setelah 5 kali pindah, "data"
		// kembali menunjuk ke elemen pertama.
		data = data.Next()
	}

	// Do() menjalankan fungsi untuk setiap elemen di ring,
	// dimulai dari elemen yang sedang ditunjuk "data" (yaitu elemen pertama,
	// karena sudah berputar penuh), lalu berlanjut searah ke elemen berikutnya.
	data.Do(func(value interface{}) {
		// value adalah isi (Value) dari tiap elemen ring.
		// Tipenya interface{} karena ring bisa menyimpan tipe data apa saja.
		fmt.Println(value) // cetak ke layar, diakhiri baris baru
	})
}
