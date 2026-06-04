package main

import (
	"cmp"
	"encoding/json"
	"fmt"
	"os"
	"pokedex/internal/pokecache"
	"slices"
	"strings"
)

func cleanInput(input string) []string {
	downcased := strings.ToLower(input)
	return strings.Fields(downcased)
}

type cliCommand struct {
	name        string
	description string
	callback    func(*commandConfig, []string) error
	sortOrder   int
}

type commandConfig struct {
	ApiClient           PokedexApi
	Cache               *pokecache.Cache
	prevLocationAreaUrl string
	nextLocationAreaUrl string
}

var commands = map[string]cliCommand{
	"help": {
		name:        "help",
		description: "Displays a help message",
		sortOrder:   -1, // ensures it appears first in help command
	},
	"exit": {
		name:        "exit",
		description: "Exit the Pokedex",
		callback:    commandExit,
	},
	"explore": {
		name:        "explore",
		description: "List all Pokemon in an area",
		callback:    commandExplore,
	},
	"map": {
		name:        "map",
		description: "Displays the names and locations of the next 20 location areas in the Pokemon world.",
		callback:    commandMap,
	},
	"mapb": {
		name:        "mapb",
		description: "Displays the names and locations of the previous 20 location areas in the Pokemon world.",
		callback:    commandMapb,
	},
}

func runCommand(input string, args []string, cfg *commandConfig) error {
	command, ok := commands[input]

	if !ok {
		return fmt.Errorf("Unknown command")
	}

	// handled separately to prevent cycle of commandHelp referencing commands
	// and commands having a callback for commandHelp
	if command.name == "help" {
		return commandHelp(cfg, args)
	}

	err := command.callback(cfg, args)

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

func commandExit(cfg *commandConfig, args []string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandExplore(cfg *commandConfig, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("need to provide a location to explore")
	}
	
	location := args[0]

	resp, err := cfg.ApiClient.GetLocationArea(location)

	if err != nil {
		return fmt.Errorf("error getting location data: %w", err)
	}

	for _, encounter := range(resp.PokemonEncounters) {
		fmt.Println(encounter.Pokemon.Name)
	}

	return nil
}

func commandHelp(cfg *commandConfig, args []string) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Print("Usage:\n\n")

	for _, cmd := range sortedCommands() {
		fmt.Printf("%s: %s\n", cmd.name, cmd.description)
	}

	return nil
}

func mapHelper(cfg *commandConfig, url string) (LocationAreasResponse, error) {
	var locationAreas LocationAreasResponse
	var err error

	// check if url exists in cache
	cached, ok := cfg.Cache.Get(url)

	if ok {
		err = json.Unmarshal(cached.Val, &locationAreas)
	} else {
		req := LocationAreasRequest{Url: url}
		locationAreas, err = cfg.ApiClient.GetLocationAreas(req)
	}

	if err != nil {
		return LocationAreasResponse{}, err
	}

	cacheValue, err := json.Marshal(locationAreas)

	if err == nil {
		cfg.Cache.Add(url, cacheValue)
	}

	cfg.nextLocationAreaUrl = locationAreas.Next
	cfg.prevLocationAreaUrl = locationAreas.Previous

	for _, area := range locationAreas.Results {
		fmt.Println(area)
	}

	return locationAreas, nil
}

func commandMap(cfg *commandConfig, args []string) error {
	_, err := mapHelper(cfg, cfg.nextLocationAreaUrl)

	return err
}

func commandMapb(cfg *commandConfig, args []string) error {
	if cfg.prevLocationAreaUrl == "" {
		fmt.Println("you're on the first page")
		return nil
	}

	_, err := mapHelper(cfg, cfg.prevLocationAreaUrl)

	return err
}
