package main

import (
	"time"
	"github.com/siegfried-software/pokedex-go/internal/pokeapi"
)

const pokeTimeout = 5 * time.Second
const cacheInterval = 5 * time.Second

func main() {
	pokeClient := pokeapi.NewClient(pokeTimeout, cacheInterval)
	cfg := &config{
		pokeapiClient: pokeClient,
	}
	startRepl(cfg)
}
