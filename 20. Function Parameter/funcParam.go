package main

import "fmt"

func panggilNamaOrang(namaDepan string, namaBelakang string) { // jangan lupakan deklarasi variablenya
	fmt.Println("hallo", namaDepan, namaBelakang)
}

func main() {
	nama := "Asep"
	panggilNamaOrang(nama, "Cecep")
	panggilNamaOrang("Budi", "Cecep")
}
