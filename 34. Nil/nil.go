// nil adalah nilai bawaan untuk tipe Go tertentu yang belum memiliki referensi atau nilai yang bisa digunakan.

package main

import "fmt"

func newMap(name string) map[string]string {
	if name == "" {
		return nil
	} else {
		return map[string]string{
			"name": name,
		}

	}
}

func main() {
	var orang map[string]string = newMap("Mary")

	if orang == nil {
		fmt.Println("data kosong")
	} else {
		fmt.Println(orang)
	}
}
