package main

import (
	"fmt"
	"greeting" // lokasi ini ada di C:\Program Files (x86)\Go\src
)

func main() {
	greeting.SayHello("Yuuki")
	fmt.Println(greeting.ContohWork) // ini namanya Access Modifier
}
