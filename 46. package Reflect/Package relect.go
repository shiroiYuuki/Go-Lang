
package main

import (
	"fmt"
	"reflect"
)

// Sample adalah struct yang memiliki satu field bernama Name.
// Struct tag digunakan untuk menyimpan informasi tambahan pada field.
//
// required:"true" berarti field wajib diisi.
// max:"10" berarti panjang maksimal yang ditentukan adalah 10 karakter.
type Sample struct {
	Name string `required:"true" max:"10"`
}

// ContohLagi adalah struct dengan dua field yang wajib diisi.
type ContohLagi struct {
	Name        string `required:"true"`
	Description string `required:"true"`
}

// IsValid digunakan untuk memeriksa apakah semua field
// yang memiliki tag required:"true" sudah diisi.
//
// Parameter data menggunakan interface{} agar fungsi
// dapat menerima berbagai jenis data.
func IsValid(data interface{}) bool {
	// Mengambil informasi tipe data menggunakan reflection.
	t := reflect.TypeOf(data)

	// Melakukan perulangan untuk memeriksa setiap field pada struct.
	for i := 0; i < t.NumField(); i++ {
		// Mengambil informasi field berdasarkan indeks.
		field := t.Field(i)

		// Memeriksa apakah field memiliki tag required dengan nilai true.
		if field.Tag.Get("required") == "true" {

			// Mengambil nilai field dari data berdasarkan indeks,
			// kemudian mengubahnya menjadi interface{}.
			value := reflect.ValueOf(data).Field(i).Interface()

			// Jika nilai field berupa string kosong,
			// berarti field wajib tersebut belum diisi.
			if value == "" {
				// Mengembalikan false karena data tidak valid.
				return false
			}
		}
	}

	// Jika semua field wajib sudah diisi,
	// mengembalikan true karena data dianggap valid.
	return true
}

func main() {
	// Membuat variabel sample dengan nilai Name = "Mary".
	sample := Sample{Name: "Mary"}

	// Mengambil informasi tipe data dari variabel sample.
	var sampleType reflect.Type = reflect.TypeOf(sample)

	// Menampilkan jumlah field yang dimiliki struct Sample.
	fmt.Println(sampleType.NumField())

	// Menampilkan nama field pertama.
	fmt.Println(sampleType.Field(0).Name)

	// Menampilkan nilai struct tag required pada field pertama.
	fmt.Println(sampleType.Field(0).Tag.Get("required"))

	// Menampilkan nilai struct tag max pada field pertama.
	fmt.Println(sampleType.Field(0).Tag.Get("max"))

	// Mengubah nilai Name menjadi string kosong.
	sample.Name = ""

	// Memeriksa apakah data sample valid.
	// Hasilnya false karena Name wajib diisi tetapi kosong.
	fmt.Println(IsValid(sample))

	// Membuat variabel contoh dengan kedua field sudah diisi.
	contoh := ContohLagi{Name: "Mary", Description: "Oke"}

	// Memeriksa apakah data contoh valid.
	// Hasilnya true karena kedua field wajib sudah diisi.
	fmt.Println(IsValid(contoh))
}
