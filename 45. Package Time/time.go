package main

import (
	"fmt"
	"time" // fungsi tanggal dan waktu
)

func main() {
	sekarang := time.Now() // Ambil waktu saat ini

	fmt.Println(sekarang) // waktu lengkap
	fmt.Println(sekarang.Year())
	fmt.Println(sekarang.Month())
	fmt.Println(sekarang.Day())
	fmt.Println(sekarang.Hour())
	fmt.Println(sekarang.Minute())
	fmt.Println(sekarang.Second())
	fmt.Println(sekarang.Nanosecond())

	utc := time.Date(2026, 10, 10, 10, 10, 10, 10, time.UTC) // Buat waktu sendiri: tahun, bulan, tanggal, jam, menit, detik, nanodetik, zona
	fmt.Println(utc)

	layout := "2006-01-02" // Layout format tanggal (harus pakai angka acuan Go: 2006-01-02)

	parse, _ := time.Parse(layout, "1990-03-20") // ubah string jadi time.Time sesuai layout (error diabaikan dengan _)
	fmt.Println(parse)
}
