package main

import (
	_ "image/png"
	"log"

	"github.com/matheusrb95/gopher-survival/game"
)

func main() {
	if err := game.Run(); err != nil {
		log.Fatal(err)
	}
}
