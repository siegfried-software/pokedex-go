package main

func main() {
	cfg := &config{
		Next: "https://pokeapi.co/api/v2/location-area/",
		Previous: "",
	}
	startRepl(cfg)
}
