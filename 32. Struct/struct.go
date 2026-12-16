package main

import "fmt"

type Identitas struct {
	Nama, Asal string
	nomorTlp   int
}

func main() {

	Mary := Identitas{
		Nama:     "Mary",
		Asal:     "Korea",
		nomorTlp: 35235,
	}
	fmt.Println(Mary)

	cecep := Identitas{"Cecep", "Jakarta", 35} // kekurangan yang ini jika strukture struct-nya berubah maka akan error
	fmt.Println(cecep)
}
