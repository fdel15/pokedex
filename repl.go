package main

import (
	"cmp"
	"fmt"
	"os"
	"slices"
	"strings"
)

func cleanInput(input string) []string {
	downcased := strings.ToLower(input)
	return strings.Fields(downcased)
}

type cliCommand struct {
	name string
	description string
	callback func() error
	sortOrder int
}

var commands = map[string]cliCommand{
	"help": {
		name: "help",
		description: "Displays a help message",
		sortOrder: -1, // ensures it appears first in help command
	},
	"exit": {
		name: "exit",
		description: "Exit the Pokedex",
		callback: commandExit,
	},
}

func runCommand(input string) error {
	command, ok := commands[input]

	if !ok {
		return fmt.Errorf("Unknown command")
	}

	// handled separately to prevent cycle of commandHelp referencing commands
	// and commands having a callback for commandHelp
	if command.name == "help" {
		return commandHelp()
	}

	err := command.callback()

	return err
} 

func sortedCommands() []cliCommand {
	cmds := make([]cliCommand, 0, len(commands))

	for _, cmd := range commands {
		cmds = append(cmds, cmd)
	}

	slices.SortFunc(cmds, func(a, b cliCommand) int {
		return cmp.Compare(a.sortOrder, b.sortOrder)
	})

	return cmds
}

func commandExit() error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp() error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Print("Usage:\n\n")

	for _, cmd := range sortedCommands() {
		fmt.Printf("%s: %s\n", cmd.name, cmd.description)
	}

	return nil
}