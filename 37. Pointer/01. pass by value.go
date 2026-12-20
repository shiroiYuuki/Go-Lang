package main

import "fmt"

type address struct {
	kota, provinsi, negara string
}

func main() {
	address1 := address{"Kyoto", "jawa barat", "indonesia"}
	address2 := address1

	address2.kota = "Tokyo"

	fmt.Println(address1)
	fmt.Println(address2) // ini berubah karena datanya di duplikat bukan di arahkan
}
