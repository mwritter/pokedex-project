package main

import (
	"bufio"
	"fmt"
	"os"
)

var PokedexMemory map[string]Pokemon

func main() {
	PokedexMemory = map[string]Pokemon{}
	scanner := bufio.NewScanner(os.Stdin)
	config := &config{}
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		input := scanner.Text()
		cleanedInput := cleanInput(input)

		command, ok := commands[cleanedInput[0]]

		config.Args = cleanedInput[1:]

		if !ok {
			fmt.Println("Unknown command")
			continue
		}

		err := command.callback(config)

		if err != nil {
			fmt.Printf("Error using command %s\nError %v\n", command.name, err)
		}

		if err := scanner.Err(); err != nil {
			fmt.Printf("Scanner Error: %s", err)
		}
	}
}
