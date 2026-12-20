package main

import (
	"fmt"
)

type Player struct {
	nama string
	hp   int
}

func (player *Player) damage() {
	player.hp -= 10
}

func main() {
	yuuki := Player{
		nama: "Yuuki",
		hp:   100,
	}
	fmt.Println("Hp sebelum di kurang: ", yuuki.hp)

	yuuki.damage()

	fmt.Println("Hp sebelum di kurang: ", yuuki.hp)
}
