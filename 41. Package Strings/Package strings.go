package main

import (
	"fmt"
	"strings"
)

func main() {
	fmt.Println(strings.Contains("Tokino Mary", "Mary"))                          // apakah di dalam ada Mary, True.
	fmt.Println(strings.Split("Tokino Mary", " "))                                // ngehapus enternya
	fmt.Println(strings.ToLower("Tokino Mary"))                                   // mengecilkan kaliamt
	fmt.Println(strings.ToUpper("Tokino Mary"))                                   // membesarkan kalimat
	fmt.Println(strings.Trim("           Tokino Mary         ", " "))             // Ngehapus kiri dan kanan
	fmt.Println(strings.ReplaceAll("Mary Mary Mary Mary Mary", "Mary", "Tokino")) // Ngeganti kalimat yang di inginkan
	fmt.Println(strings.Title("mary mary mary mary mary"))                        // Ngeganti kalimat yang di inginkan
}
