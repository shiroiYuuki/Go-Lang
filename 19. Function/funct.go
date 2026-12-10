package main

import "fmt"

func helloWorld() { // ini namanya funct di GO
	fmt.Println("Halo World!!!!")
}

func main() {
	for i := 0; i < 10; i++ {
		helloWorld()
	}
}
