package main

import (
	"bufio"
	"fmt"
	"os"
)

func main(){
	scanner := bufio.NewScanner(os.Stdin)
	cfg := commandConfig{}

	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		userInput := cleanInput(scanner.Text())
		if len(userInput) > 0 {
			err := runCommand(userInput[0], &cfg)
	
			if err != nil {
				fmt.Println(err.Error())
			}
		}
	}
}