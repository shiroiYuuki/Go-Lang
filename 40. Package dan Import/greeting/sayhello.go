// folder file ini harus di letakkan di src yang ada di folder "Program Files (x86)\Go\src"
// jika tidak, tidak akan work.

package greeting

import "fmt"

var koneksi string

func init() {
	fmt.Println("function ini akan di panggil ketika package di panggil")
	koneksi = "MariaDBL"
}

func SayHello(nama string) { // harus kapital kalo mau di import ke file lain
	fmt.Println("Hallo", nama)
}

var ContohWork = "Contoh yang work" // harus di awali dengan kapital
var contohGkWork = "Gk Work"        // Ini namanya Access Modifier

