package main

import (
	"fmt"
	"math"
)

func main() {
	fmt.Println(math.Round(1.9))  // membulatkan ke atas atau ke bawah tergantung lebih dekat mana
	fmt.Println(math.Floor(1.8))  // membulatkan ke float 64 (paksa) Kebawah
	fmt.Println(math.Ceil(1.2))   // Membulatkan ke float64 (paksa) Keatas
	fmt.Println(math.Max(80, 20)) // Mengembalikan yang paling Besar
	fmt.Println(math.Min(80, 20)) // Mengembalikan yang paling kecil
}
