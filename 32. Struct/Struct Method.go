package main

import "fmt"

type KTP struct {
	Nama, Asal string
	nomorTlp   int
}

func (KTP KTP) sayHello(name string) {
	fmt.Println("Hallo", name, "nama ku adalah", KTP.Nama)
}

func (a KTP) sayHuuu() {
	println("Huuuu dari ", a.Nama)
}

func main() {
	var mary Identitas
	mary.Nama = "Mary"
	mary.Asal = "Korea"
	mary.nomorTlp = 43563472

	mary.sayHello("Tokino")
	mary.sayHuuu()

	fmt.Println(mary.Nama)
	fmt.Println(mary.Asal)
	fmt.Println(mary.nomorTlp)
}
