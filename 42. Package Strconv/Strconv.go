package main

import (
	"fmt"
	"strconv"
)

func main() {
	boolean, err := strconv.ParseBool("True") // hanya bisa true dan false
	if err == nil {
		fmt.Println(boolean)
	} else {
		fmt.Println(err.Error())
	}
	
	number, err := strconv.ParseInt("10000000", 10, 64) // hanya bisa true dan false
	if err == nil {
		fmt.Println(number)
	} else {
		fmt.Println(err.Error())
	}
	
	nilai := strconv.FormatInt(1000000, 10)
	fmt.Println(nilai)

	valueInt, _ := strconv.Atoi("20000000")
	fmt.Println(valueInt)

	
}
