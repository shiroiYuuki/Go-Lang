<div align="center">

<img src="https://go.dev/blog/go-brand/Go-Logo/PNG/Go-Logo_Blue.png" alt="Go Logo" width="160" />

# 🐹 Belajar Go-Lang untuk Pemula

**Catatan, latihan, dan kode dari perjalanan belajarku menaklukkan bahasa Go, beberapa video demi beberapa video, satu commit demi satu commit.**

[![Go](https://img.shields.io/badge/Go-00ADD8?style=for-the-badge&logo=go&logoColor=white)](https://go.dev)
[![YouTube](https://img.shields.io/badge/Playlist-FF0000?style=for-the-badge&logo=youtube&logoColor=white)](https://www.youtube.com/playlist?list=PL-CtdCApEFH_t5_dtCQZgWJqWF45WRgZw)
[![Status](https://img.shields.io/badge/Status-Sedang_Belajar-brightgreen?style=for-the-badge)](#-progres-belajar)
[![Progres](https://img.shields.io/badge/Progres-31%2F58_video-00ADD8?style=for-the-badge)](#-progres-belajar)
[![Mulai](https://img.shields.io/badge/Mulai-15_Okt_2026-blueviolet?style=for-the-badge)](#-tentang-repo-ini)

<sub>📺 Sumber belajar: <a href="https://www.youtube.com/playlist?list=PL-CtdCApEFH_t5_dtCQZgWJqWF45WRgZw"><b>Belajar Go-Lang untuk Pemula</b></a> oleh <b>Programmer Zaman Now</b> · 58 video</sub>

</div>

---

## 📖 Tentang Repo Ini

Repo ini adalah **jurnal belajar** sekaligus **kumpulan kode latihan** selama aku mengikuti playlist *Belajar Go-Lang untuk Pemula* dari channel **Programmer Zaman Now**. Setiap materi punya folder sendiri berisi kode yang kuketik ulang dan kumodifikasi.

|  |  |
|---|---|
| 🗓️ **Mulai belajar** | 15 Oktober 2026 |
| 🎬 **Total video** | 58 video |
| 🎯 **Tujuan** | Paham dasar Go dan terbiasa menulis kode idiomatik |
| 🧰 **Pendekatan** | Tonton → ketik ulang kode sendiri → modifikasi |

> 💡 *"Jangan cuma nonton. Ketik, error, perbaiki, ulangi."*

---

## 🗺️ Peta Perjalanan

```mermaid
flowchart LR
    A([🚀 Mulai<br/>15 Okt 2026]) --> B[📦 Dasar<br/>Tipe data, variabel,<br/>konstanta, konversi]
    B --> C[➕ Operasi<br/>Matematika, perbandingan,<br/>boolean]
    C --> D[🗃️ Koleksi<br/>Array & Slice]
    D --> E[🔀 Alur Kontrol<br/>if, switch, for]
    E --> F[🧩 Fungsi<br/>Return, variadic,<br/>closure, recursive]
    F --> G([🏁 Berikutnya<br/>Struct, Interface,<br/>Error, Goroutine])

    style A fill:#00ADD8,stroke:#007d9c,color:#fff
    style G fill:#00ADD8,stroke:#007d9c,color:#fff
```

---

## 📊 Progres Belajar

```text
Video selesai:  [███████████░░░░░░░░░]  31 / 58   (53%)
```

### 🧱 Materi yang Sudah Dikerjakan

| No | Materi | Folder |
|:-:|--------|--------|
| 01 | Hello World | [📂](./01.%20Hello%20world) |
| 02 | Tipe Data Number | [📂](./02.%20Tipe%20Data%20Number) |
| 03 | Tipe Data Boolean | [📂](./03.%20Tipe%20Data%20Boolean) |
| 04 | String | [📂](./04.%20String) |
| 05 | Variable | [📂](./05.%20Variable) |
| 06 | Constant | [📂](./06,%20Consta) |
| 07 | Konversi Tipe Data | [📂](./07.%20Konversi%20Tipe%20Data) |
| 08 | Type Declarations | [📂](./08.%20Type%20Declarations) |
| 09 | Operasi Matematika | [📂](./09.%20Operasi%20Matematika) |
| 10 | Operasi Perbandingan | [📂](./10.%20Operasi%20Perbandingan) |
| 11 | Operasi Boolean | [📂](./11.%20Operasi%20Boolean) |
| 12 | Tipe Data Array | [📂](./12.%20Tipe%20Data%20Array) |
| 13 | Slice | [📂](./13.%20Slice) |
| 15 | If Expression | [📂](./15.%20If%20Expression) |
| 16 | Switch Expression | [📂](./16.%20Switch%20Expression) |
| 17 | For Loops | [📂](./17.%20For%20Loops) |
| 18 | Break and Continue | [📂](./18.%20Break%20And%20Continue) |
| 19 | Function | [📂](./19.%20Function) |
| 20 | Function Parameter | [📂](./20.%20Function%20Parameter) |
| 21 | Function Return Value | [📂](./21.%20Function%20Return%20Value) |
| 22 | Function Multiple Return Value | [📂](./22.%20Function%20Multiple%20Return%20Value) |
| 23 | Named Return Values | [📂](./23.%20Named%20Return%20Values) |
| 24 | Variadic Function | [📂](./24.%20Variadic%20Function) |
| 25 | Function Value | [📂](./25.%20Function%20Value) |
| 26 | Function as Parameter | [📂](./26.%20Function%20as%20Parameter) |
| 27 | Anonymous Function | [📂](./27.%20Anonymous%20Function) |
| 28 | Recursive Function | [📂](./28.%20Recursive%20Function) |
| 29 | Closure | [📂](./29.%20Closure) |

### 🕰️ Riwayat Belajar

| Tanggal | Materi | Keterangan |
|:-------:|:------:|------------|
| 15 Okt 2026 | 01 – 04 | Awal perjalanan: Hello World sampai String |
| 18 Okt 2026 | 05 – 11 | Variabel, konstanta, konversi, operasi dasar |
| 27 Okt 2026 | 12 – 17 | Array, slice, if, switch, for |
| 11 Des 2026 | 18 – 29 | Break/continue dan seluruh materi function |

---

## 📁 Struktur Repo

```text
Go-Lang/
├── 📄 README.md
├── 📂 01. Hello world/
├── 📂 02. Tipe Data Number/
├── 📂 03. Tipe Data Boolean/
├── 📂 04. String/
├── 📂 05. Variable/
│   ...
├── 📂 17. For Loops/
├── 📂 18. Break And Continue/
├── 📂 19. Function/
│   ...
└── 📂 29. Closure/
```

Setiap folder berisi file `.go` latihan dan (umumnya) `go.mod` sendiri, jadi bisa dijalankan terpisah.

---

## 🚀 Cara Menjalankan

### 1. Pasang Go
Unduh dari [go.dev/dl](https://go.dev/dl/), lalu cek instalasi:

```bash
go version
```

### 2. Clone repo

```bash
git clone https://github.com/shiroiYuuki/Go-Lang.git
cd Go-Lang
```

### 3. Jalankan salah satu latihan

```bash
cd "01. Hello world"
go run helloWorld.go
```

---

## 🧠 Cheatsheet Cepat Go

<details>
<summary><b>Klik untuk membuka</b></summary>

```go
package main

import "fmt"

func main() {
    // Variabel
    var nama string = "Gopher"
    umur := 3 // short declaration

    // Konstanta
    const pi = 3.14

    // Percabangan
    if umur > 2 {
        fmt.Println("Halo,", nama)
    }

    // Perulangan (Go hanya punya `for`)
    for i := 0; i < 3; i++ {
        fmt.Println(i)
    }
}
```

| Konsep | Sintaks |
|--------|---------|
| Deklarasi variabel | `var x int` · `x := 10` |
| Fungsi | `func tambah(a, b int) int { return a + b }` |
| Banyak return | `func bagi(a, b int) (int, error)` |
| Named return | `func hitung() (hasil int) { return }` |
| Variadic | `func jumlah(n ...int) int` |
| Fungsi anonim | `func() { fmt.Println("hai") }()` |
| Slice | `s := []int{1, 2, 3}` |
| Map | `m := map[string]int{"a": 1}` |
| Struct | `type User struct { Nama string }` |
| Pointer | `p := &x` · `*p` |
| Goroutine | `go fungsi()` |

</details>

---

## 🎯 Target Pribadi

- [x] Menguasai dasar: tipe data, variabel, konstanta, operasi
- [x] Memahami array, slice, dan alur kontrol
- [x] Memahami function sampai closure dan recursive
- [ ] Menyelesaikan seluruh 58 video
- [ ] Mengetik ulang semua contoh kode (tanpa copy-paste)
- [ ] Membuat minimal 1 mini project dari ilmu yang didapat
- [ ] Lanjut ke materi berikutnya (Struct, Interface, Error Handling, Goroutine)

---

## 🔗 Referensi

- 📺 [Playlist: Belajar Go-Lang untuk Pemula, Programmer Zaman Now](https://www.youtube.com/playlist?list=PL-CtdCApEFH_t5_dtCQZgWJqWF45WRgZw)
- 📘 [Dokumentasi resmi Go](https://go.dev/doc/)
- 🧪 [A Tour of Go](https://go.dev/tour/)
- 📚 [Go by Example](https://gobyexample.com/)

---

<div align="center">

### 🙏 Terima kasih

Kepada **Programmer Zaman Now** atas materi yang terstruktur dan mudah diikuti.

Dibuat dengan ☕ dan banyak `err != nil`.

⭐ Kalau repo ini bermanfaat, boleh kasih bintang ya!

</div>
