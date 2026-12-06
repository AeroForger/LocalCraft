package main

import (
	"log"

	fetcher "github.com/AeroForger/LocalCraft/Backend/Fetcher"
)

func main() {
	if err := fetcher.Run(); err != nil {
		log.Fatal(err)
	}
}
