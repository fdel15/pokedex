package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"pokedex/internal/pokecache"
	"strings"
	"testing"
)

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{input: "  hello  world. ", expected: []string{"hello", "world."}},
		{input: " Hello, world!", expected: []string{"hello,", "world!"}},
		{input: "", expected: []string{}},
		{input: "The lazy Fox quickly jumps OVER the brown fence", expected: []string{"the", "lazy", "fox", "quickly", "jumps", "over", "the", "brown", "fence"}},
		{input: "Charmander Bulbasaur PIKACHU", expected: []string{"charmander", "bulbasaur", "pikachu"}},
	}

	for _, c := range cases {
		actual := cleanInput(c.input)

		if len(actual) != len(c.expected) {
			t.Errorf("expected %d words in output actual: %d", len(c.expected), len(actual))
		}

		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]

			if expectedWord != word {
				t.Errorf("failed: %s\n expected: %s actual: %s",
					c.input,
					expectedWord,
					word,
				)
				break
			}
		}
	}
}

type TestApiClient struct {
	LocationAreaResponse       LocationAreaResponse
	LocationAreasResponse      LocationAreasResponse
	LocationAreasResponseError bool
	PokemonResponse            PokemonResponse
}

var mockLocationAreaError = errors.New("mock api error for location area request")

func (ta *TestApiClient) GetLocationAreas(req LocationAreasRequest) (LocationAreasResponse, error) {
	if ta.LocationAreasResponseError {
		return LocationAreasResponse{}, mockLocationAreaError
	}
	return ta.LocationAreasResponse, nil
}

func (ta *TestApiClient) GetLocationArea(s string) (LocationAreaResponse, error) {
	return ta.LocationAreaResponse, nil
}

func (ta *TestApiClient) GetPokemon(s string) (PokemonResponse, error) {
	return ta.PokemonResponse, nil
}

func TestMapHelper(t *testing.T) {
	mockApiResponse := LocationAreasResponse{
		Next:     "next-url",
		Previous: "prev-url",
		Results: []LocationArea{
			{Name: "fake-result-1", Url: "fake url1"},
			{Name: "fake-result-2", Url: "fake url2"},
		},
	}

	mockCachedResponse := LocationAreasResponse{
		Next:     "cached-next-url",
		Previous: "cached-prev-url",
		Results: []LocationArea{
			{Name: "cached-result-1", Url: "cache url1"},
			{Name: "cached-result-2", Url: "cache url2"},
			{Name: "cached-result-3", Url: "cache url3"},
		},
	}
	mockUrl := "https://fake-api-call.com"
	mockApiClient := TestApiClient{LocationAreasResponse: mockApiResponse}

	cases := []struct {
		name             string
		url              string
		cfg              *commandConfig
		cache_hit        bool
		expectedResponse LocationAreasResponse
		expectedError    error
	}{
		{
			name:             "Successful API call",
			url:              mockUrl,
			cfg:              &commandConfig{ApiClient: &mockApiClient, Cache: pokecache.NewCache()},
			expectedResponse: mockApiResponse,
		},
		{
			name:          "Unsuccessful API call",
			url:           mockUrl,
			cfg:           &commandConfig{ApiClient: &TestApiClient{LocationAreasResponseError: true}, Cache: pokecache.NewCache()},
			expectedError: mockLocationAreaError,
		},
		{
			name:             "Successful Cache hit",
			url:              mockUrl,
			cfg:              &commandConfig{ApiClient: &mockApiClient, Cache: pokecache.NewCache()},
			cache_hit:        true,
			expectedResponse: mockCachedResponse,
		},
	}

	for _, c := range cases {
		// caputre stdout
		old := os.Stdout
		r, w, _ := os.Pipe()
		os.Stdout = w

		if c.cache_hit {
			val, err := json.Marshal(c.expectedResponse)

			if err != nil {
				t.Fatalf("failed: %s\nerror marshaling cache", c.name)
			}
			c.cfg.Cache.Add(c.url, val)
		}

		// call function
		actual, err := mapHelper(c.cfg, c.url)
		// Restore and Read
		w.Close()
		os.Stdout = old

		if err != c.expectedError {
			t.Fatalf("failed: %s\nunexpected error from mapHelper. expectted: %v, got: %v", c.name, c.expectedError, err)
		}

		// happy path, no error returned
		var buf bytes.Buffer
		io.Copy(&buf, r)
		got := buf.String()

		expectedResults := c.expectedResponse.Results

		if len(expectedResults) != len(actual.Results) {
			t.Fatalf("failed: %s\nexpected to return %d areas, got: %d", c.name, len(expectedResults), len(actual.Results))
		}

		for i, res := range actual.Results {
			locationArea := res.String()
			expectedArea := expectedResults[i].String()

			if locationArea != expectedArea {
				t.Errorf("failed: %s\nexpected: %s, got: %s", c.name, expectedArea, locationArea)
			}

			if !strings.Contains(got, locationArea) {
				t.Errorf("failed: %s\nexpected output to contain: %s, actual: %s", c.name, locationArea, got)
			}
		}

		if c.cfg.nextLocationAreaUrl != c.expectedResponse.Next {
			t.Errorf("failed: %s\nexpected next location area url to equal: %s, got: %s", c.name, mockApiClient.LocationAreasResponse.Next, c.cfg.nextLocationAreaUrl)
		}

		if c.cfg.prevLocationAreaUrl != c.expectedResponse.Previous {
			t.Errorf("failed: %s\nexpected previous location area url to equal: %s, got: %s", c.name, mockApiClient.LocationAreasResponse.Previous, c.cfg.prevLocationAreaUrl)
		}

		_, ok := c.cfg.Cache.Get(c.url)

		if !ok && c.expectedError == nil {
			t.Errorf("failed: %s\nexpected url to exist in cache", c.name)
		}
	}
}

func TestCatch(t *testing.T) {

	caughtPokemon := PokemonResponse{BaseExperience: 0}
	escapedPokemon := PokemonResponse{BaseExperience: 500}

	cases := []struct {
		name      string
		cfg       *commandConfig
		input     []string
		caught    bool
		escaped   bool
		inPokedex bool
	}{
		{
			name:   "Catch pokemon",
			cfg:    &commandConfig{ApiClient: &TestApiClient{PokemonResponse: caughtPokemon}, Pokedex: NewPokedex()},
			input:  []string{"pikachu"},
			caught: true,
		},
		{
			name:    "Pokemon escapes",
			cfg:     &commandConfig{ApiClient: &TestApiClient{PokemonResponse: escapedPokemon}, Pokedex: NewPokedex()},
			input:   []string{"pikachu"},
			escaped: true,
		},
		{
			name:      "Pokemon exists in the cache",
			cfg:       &commandConfig{Pokedex: NewPokedex()},
			input:     []string{"pikachu"},
			inPokedex: true,
		},
	}

	for _, c := range cases {
		cfg := c.cfg

		pokemonName := c.input[0]

		if c.inPokedex {
			cfg.Pokedex.Add(pokemonName, caughtPokemon)
		}

		old := os.Stdout
		r, w, _ := os.Pipe()
		os.Stdout = w

		err := commandCatch(cfg, c.input)

		w.Close()
		os.Stdout = old

		if err != nil {
			t.Errorf("failed %s: unexpected error running catch: %v", c.name, err)
		}

		var buf bytes.Buffer
		io.Copy(&buf, r)
		got := buf.String()

		if !strings.Contains(got, pokemonName) {
			t.Errorf("failed %s: expected stdout to contain %s, got: %s", c.name, pokemonName, got)
		}

		if c.caught || c.inPokedex {
			if !strings.Contains(got, "caught") {
				t.Errorf("failed %s: expected stdout to contain 'caught', got: %s", c.name, got)
			}

			if _, ok := cfg.Pokedex.Get(pokemonName); !ok {
				t.Errorf("failed %s: expected cfg.Pokedex to containt %s", c.name, pokemonName)
			}
		}

		if c.escaped && !strings.Contains(got, "escaped") {
			t.Errorf("failed %s: expected stdout to contain 'escaped', got: %s", c.name, got)
		}
	}
}

func TestInspect(t *testing.T) {
	stubbed_pokemon_data := PokemonResponse{
		Name:           "Pikachu",
		BaseExperience: 100,
		Height:         15,
		Weight:         25,
		Stats: []PokemonStat{
			{BaseStat: 1, Effort: 1, Stat: NamedApiResource{Name: "stat-1"}},
			{BaseStat: 2, Effort: 2, Stat: NamedApiResource{Name: "stat-2"}},
			{BaseStat: 3, Effort: 3, Stat: NamedApiResource{Name: "stat-3"}},
		},
		Types: []PokemonType{
			{Slot: 1, Type: NamedApiResource{Name: "type-1"}},
			{Slot: 2, Type: NamedApiResource{Name: "type-2"}},
			{Slot: 3, Type: NamedApiResource{Name: "type-3"}},
		},
	}
	cases := []struct {
		name      string
		input     []string
		cfg       *commandConfig
		inPokedex bool
		expected  Pokemon
	}{
		{
			name:      "Pokemon exists in pokedex",
			input:     []string{"pikachu"},
			cfg:       &commandConfig{Pokedex: NewPokedex()},
			inPokedex: true,
			expected:  Pokemon{Data: stubbed_pokemon_data},
		},
		{
			name:     "Pokemon does not exist in pokedex",
			input:    []string{"pikachu"},
			cfg:      &commandConfig{Pokedex: NewPokedex()},
			expected: Pokemon{},
		},
	}

	for _, c := range cases {
		cfg := c.cfg

		if c.inPokedex {
			name := c.input[0]
			cfg.Pokedex.Add(name, c.expected.Data)
		}

		old := os.Stdout
		r, w, _ := os.Pipe()
		os.Stdout = w

		err := commandInspect(cfg, c.input)

		if err != nil {
			t.Fatalf("failed %s:\n unexpected error calling inspect command: %v", c.name, err)
		}

		w.Close()
		os.Stdout = old

		var buf bytes.Buffer
		io.Copy(&buf, r)
		output := buf.String()

		if !c.inPokedex {
			if !strings.Contains(output, "you have not caught that pokemon") {
				t.Errorf("failed %s:\n expected message that pokemon has not been caught, got: %s", c.name, output)
			}
		}

		if c.inPokedex {
			height := fmt.Sprintf("Height: %d", c.expected.Data.Height)
			if !strings.Contains(output, height) {
				t.Errorf("failed %s:\n expected output to contain %s, got: %s", c.name, height, output)
			}

			weight := fmt.Sprintf("Weight: %d", c.expected.Data.Weight)
			if !strings.Contains(output, weight) {
				t.Errorf("failed %s:\n expected output to contain %s, got: %s", c.name, weight, output)
			}

			for _, stat := range c.expected.Data.Stats {
				substr := fmt.Sprintf("-%s: %d", stat.Stat.Name, stat.BaseStat)
				if !strings.Contains(output, substr) {
					t.Errorf("failed %s:\n expected output to contain %s, got: %s", c.name, substr, output)
				}
			}

			for _, typ := range c.expected.Data.Types {
				substr := fmt.Sprintf("- %s", typ.Type.Name)
				if !strings.Contains(output, substr) {
					t.Errorf("failed %s:\n expected output to contain %s, got: %s", c.name, substr, output)
				}
			}
		}
	}
}

func TestPokedex(t *testing.T) {
	stubbedNames := []string{"pikachu", "snortle", "charizard"}
	stubbedPokedex := NewPokedex()

	for _, n := range(stubbedNames) {
		stubbedPokedex.Add(n, PokemonResponse{Name: n})
	}

	cases := []struct {
		name string
		cfg *commandConfig
		expected []string
	}{
		{
			name: "Pokedex with Pokemon",
			cfg: &commandConfig{Pokedex: stubbedPokedex},
			expected: stubbedNames,
		},
		{
			name: "Empty Pokedex",
			cfg: &commandConfig{Pokedex: NewPokedex()},
			expected: []string{"You have no Pokemon in your Pokedex"},
		},
	}

	for _, c := range(cases) {
		cfg := c.cfg

		old := os.Stdout
		r, w, _ := os.Pipe()
		os.Stdout = w
		

		err := commandPokedex(cfg, []string{})

		w.Close()
		os.Stdout = old

		if err != nil {
			t.Fatalf("failed %s:\nunexpected error calling pokedex command: %v", c.name, err)
		}

		var buf bytes.Buffer
		io.Copy(&buf, r)
		got := buf.String()
		fmt.Println(got)

		for _, name := range(c.expected) {
			if !strings.Contains(got, name) {
				t.Errorf("failed %s:\n expected stdout to have %s, got: %s", c.name, name, got)
			}
		}
	}
}