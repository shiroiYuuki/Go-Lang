
package main

import (
	"fmt"
	"regexp"
)

func main() {
	// Membuat pola regular expression (regex) menggunakan MustCompile.
	// Pola "M([a-z])y" memiliki arti:
	// M       = karakter pertama harus huruf M kapital.
	// ([a-z]) = karakter kedua harus berupa satu huruf kecil dari a sampai z.
	// y       = karakter terakhir harus berupa huruf y kecil.
	//
	// Perlu diingat, pola ini tidak mengharuskan seluruh teks
	// hanya terdiri dari tiga karakter.
	var regex *regexp.Regexp = regexp.MustCompile("M([a-z])y")

	// MatchString digunakan untuk memeriksa apakah teks
	// mengandung bagian yang cocok dengan pola regex.
	//
	// "Mary" menghasilkan true karena mengandung "Mar"? Tidak.
	// "Mary" justru cocok dengan pola "M([a-z])y" pada bagian "May"? Tidak.
	// Hasil sebenarnya adalah false karena tidak ada bagian yang cocok.
	fmt.Println(regex.MatchString("Mary"))

	// "May" cocok dengan pola:
	// M = karakter pertama
	// a = karakter kedua
	// y = karakter ketiga
	fmt.Println(regex.MatchString("May"))

	// "Mey" juga cocok karena huruf e berada dalam rentang a-z.
	fmt.Println(regex.MatchString("Mey"))

	// "Moy" juga cocok karena huruf o berada dalam rentang a-z.
	fmt.Println(regex.MatchString("Moy"))

	// FindAllString digunakan untuk mencari semua bagian teks
	// yang cocok dengan pola regex.
	//
	// Parameter -1 berarti mencari semua kecocokan,
	// tanpa membatasi jumlah hasil yang ditemukan.
	search := regex.FindAllString("Moy Mey May Mary Mcy Mmy", -1)

	// Menampilkan seluruh hasil pencarian yang cocok.
	fmt.Println(search)
}
