package main

import "fmt"

type Filter func(string) string // ini allias

func sayHelloWithFilter(name string, filter Filter) {
	nameFiltered := filter(name)
	fmt.Println("Hello", nameFiltered)
}

func spamFilter(name string) string {
	if name == "Anjir" {
		return "..."
	} else {
		return name
	}
}

func main() {
	sayHelloWithFilter("Mary", spamFilter)
	sayHelloWithFilter("Anjir", spamFilter)
}
