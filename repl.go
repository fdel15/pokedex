package main

import (
	"cmp"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"math/big"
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
	Pokedex             *Pokedex
	prevLocationAreaUrl string
	nextLocationAreaUrl string
}

type Pokedex struct {
	Pokemon map[string]Pokemon
}

type Pokemon struct {
	Data  PokemonResponse
	Count int
}

func NewPokedex() *Pokedex {
	return &Pokedex{Pokemon: make(map[string]Pokemon)}
}

func (p *Pokedex) Add(name string, val PokemonResponse) {
	var count int = 1
	pokemon, ok := p.Get(name)

	if ok {
		count = pokemon.Count + 1
	}

	p.Pokemon[name] = Pokemon{Data: val, Count: count}
}

func (p *Pokedex) Get(key string) (Pokemon, bool) {
	val, ok := p.Pokemon[key]

	return val, ok
}

var commands = map[string]cliCommand{
	"help": {
		name:        "help",
		description: "Displays a help message",
		sortOrder:   -1, // ensures it appears first in help command
	},
	"catch": {
		name:        "catch",
		description: "Try to catch a pokemon",
		callback:    commandCatch,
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
	"inspect": {
		name:        "inspect",
		description: "View stats of pokemon you have caught",
		callback:    commandInspect,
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
	"pokedex": {
		name: "pokedex",
		description: "Displays the names of all the Pokemon in your Pokedex",
		callback: commandPokedex,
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

const (
	POKEMON_CATCH_STATUS_CAUGHT  = "caught"
	POKEMON_CATCH_STATUS_ESCAPED = "escaped"
)

// the higher the base experience the harder it should be to catch the pokemon
// looking at some test data, easiest pokemon to catch (magikarp) base_experience = 40
// hardest pokemon to catch (mewtwo) base_experience = 306
// by using 400 base we come up with the following percentages for catchability
// easiest = (400 - 40) / 400 ~= 90%
// hardest = (400 - 306) / 400 ~= 24%
func catchHelper(baseExperience int64) (string, error) {
	var maxExperienceBase int64 = 400
	randomVal, err := rand.Int(rand.Reader, big.NewInt(maxExperienceBase))

	if err != nil {
		return "", err
	}

	if randomVal.Int64() >= baseExperience {
		return POKEMON_CATCH_STATUS_CAUGHT, nil
	}

	return POKEMON_CATCH_STATUS_ESCAPED, nil
}

func commandCatch(cfg *commandConfig, args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("error: need to provide name of pokemon to catch")
	}

	name := args[0]

	var pokemonData PokemonResponse

	pokemon, ok := cfg.Pokedex.Get(name)

	if ok {
		fmt.Printf("%s already exists in Pokedex!\n", name)
		pokemonData = pokemon.Data
	}

	if !ok {
		resp, err := cfg.ApiClient.GetPokemon(name)

		if err != nil {
			return fmt.Errorf("error calling pokedex API: %w", err)
		}

		pokemonData = resp
	}

	fmt.Printf("Throwing a Pokeball at %s...\n", name)

	catchStatus, err := catchHelper(pokemonData.BaseExperience)

	if err != nil {
		return fmt.Errorf("error calling catchHelper: %w", err)
	}

	if catchStatus == POKEMON_CATCH_STATUS_ESCAPED {
		fmt.Printf("%s escaped!\n", name)
	}

	if catchStatus == POKEMON_CATCH_STATUS_CAUGHT {
		fmt.Printf("%s was caught!\n", name)
		cfg.Pokedex.Add(name, pokemonData)
	}

	return nil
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

	for _, encounter := range resp.PokemonEncounters {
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

func commandInspect(cfg *commandConfig, args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("need to specify pokemon name to inspect")
	}

	pokemonName := args[0]

	pokemon, ok := cfg.Pokedex.Get(pokemonName)

	if !ok {
		fmt.Println("you have not caught that pokemon")
		return nil
	}

	fmt.Println(pokemon.Data.String())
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

func commandPokedex(cfg *commandConfig, args []string) error {
	pokemon := cfg.Pokedex.Pokemon

	if len(pokemon) == 0 {
		fmt.Println("You have no Pokemon in your Pokedex")
		return nil
	}

	fmt.Println("Your Pokedex:")

	for _, p := range(pokemon) {
		fmt.Printf("  -%s\n", p.Data.Name)
	}
	return nil
}
