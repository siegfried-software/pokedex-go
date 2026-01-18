package main

import (
	"fmt"
)

func commandHelp() error {
	fmt.Print("\nWelcome to the Pokedex!\nUsage:\n\n")
	for _, command := range commands {
		fmt.Println(command.name, ": ", command.description)
	}
	fmt.Println()
	return nil
}
