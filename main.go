package main

import (
	"bufio"
	"fmt"
	"os"
)

func main(){
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		userInput := cleanInput(scanner.Text())
		if len(userInput) > 0 {
			err := runCommand(userInput[0])
	
			if err != nil {
				fmt.Println(err.Error())
			}
		}
	}
}