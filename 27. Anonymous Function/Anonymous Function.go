package main

import "fmt"

type Blacklist func(string) bool

func registerUser(name string, blacklist Blacklist) {
	if blacklist(name) { // jika returnnya true maka akan di blokir
		fmt.Println("Kamu Diblokir", name)
	} else {
		fmt.Println("Selamat Datang", name)
	}
}

//func blacklistAdmin(name string) bool {
//	return name == "admin"
//}
//
//func blacklistRoot(name string) bool {
//	return name == "root"
//}
// terlama jika seperti ini

func main() {
	blacklist := func(name string) bool { // ini namanya annonymous function tapi di variable
		return name == "user" || name == "yuuki" // jika ada "user" atau "yuuki" maka otomatis akan di block.
	}

	registerUser("admin", blacklist)
	registerUser("root", blacklist)
	registerUser("user", blacklist)
	registerUser("yuuki", blacklist)

	registerUser("asep", func(name string) bool {
		return name == "root" // ini juga annonymous function tapi langsung parameter
	})
	registerUser("yuuki", func(name string) bool {
		return name == "root"
	})

}
