package main

import (
	"bufio"
	"fmt"
	"os"
	"pokedex/internal/pokecache"
	"time"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	cfg := commandConfig{
		ApiClient: NewApiClient(),
		Cache:     pokecache.NewCache(5000 * time.Millisecond),
		Pokedex: NewPokedex(),
	}

	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		userInput := cleanInput(scanner.Text())
		if len(userInput) > 0 {
			err := runCommand(userInput[0], userInput[1:], &cfg)

			if err != nil {
				fmt.Println(err.Error())
			}
		}
	}
}
