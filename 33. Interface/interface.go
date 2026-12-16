package main

import "fmt"

// 1. Interface mendefinisikan kemampuan yang dibutuhkan.
//    Tipe apa pun yang memiliki method Speak() bisa memenuhi interface ini.
type Suara interface {
	suara()
}

// membuat tipe kucing
type Kucing struct{}

func (bobol Kucing) suara() {
	fmt.Println("Meow?")
}

// membuat tipe cow
type Cow struct{}

func (icha Cow) suara() {
	fmt.Println("WOOF!!")
}

func buatSuara(X Suara) {
	X.suara()
}

func main() {
	kucing := Kucing{}
	sapi := Cow{}

	// Cat diberikan ke function MakeSound()
	buatSuara(kucing)

	// Dog diberikan ke function MakeSound()
	buatSuara(sapi)
}
