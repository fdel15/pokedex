package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

// Errors
var (
	PokeDexServerError = errors.New("Internal server error from PokeDexApi")
)

// Interface to make it easier to test
type PokedexApi interface {
	GetLocationAreas(LocationAreasRequest) (LocationAreasResponse, error)
	GetLocationArea(string) (LocationAreaResponse, error)
	GetPokemon(string) (PokemonResponse, error)
}

// Api Client
type ApiClient struct {
	BaseUrl string
}

func NewApiClient() *ApiClient {
	return &ApiClient{
		BaseUrl: "https://pokeapi.co/api/v2/",
	}
}

// Location Areas

type LocationAreasResponse struct {
	Count    int            `json:"count"`
	Next     string         `json:"next"`
	Previous string         `json:"previous"`
	Results  []LocationArea `json:"results"`
}

func (lar LocationAreasResponse) String() string {
	results, _ := json.MarshalIndent(lar.Results, "", " ")

	return fmt.Sprintf("Count: %v, Next: %s, Previous: %s, Results: %v",
		lar.Count,
		lar.Next,
		lar.Previous,
		string(results),
	)
}

type LocationAreasRequest struct {
	Limit  int
	Offset int
	Url    string
}

type LocationArea struct {
	Name string
	Url  string
}

func (la LocationArea) String() string {
	return fmt.Sprintf("Name: %s, Url: %s", la.Name, la.Url)
}

type NamedApiResource struct {
	Name string
	Url  string
}

type LocationAreaResponse struct {
	Id                int                `json:"id"`
	Name              string             `json:"name"`
	GameIndex         int                `json:"game_index"`
	Location          NamedApiResource   `json:"location"`
	PokemonEncounters []PokemonEncounter `json:"pokemon_encounters"`
}

type PokemonEncounter struct {
	Pokemon        NamedApiResource
	VersionDetails []VersionEncounterDetail
}

type VersionEncounterDetail struct {
	Version          NamedApiResource
	MaxChance        int
	EncounterDetails []Encounter
}

type Encounter struct {
	MinLevel        int
	MaxLevel        int
	ConditionValues []NamedApiResource
	Chance          int
	Method          NamedApiResource
}

func (a *ApiClient) GetLocationAreas(req LocationAreasRequest) (LocationAreasResponse, error) {
	client := &http.Client{}
	url := req.Url

	if url == "" {
		path := a.BaseUrl + "location-area"
		url = fmt.Sprintf("%s?offset=%d&limit=%d", path, req.Offset, req.Limit)
	}

	resp, err := client.Get(url)

	if err != nil {
		return LocationAreasResponse{}, fmt.Errorf("error getting location area: %w", err)
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return LocationAreasResponse{}, PokeDexServerError
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return LocationAreasResponse{}, fmt.Errorf("error unmarshalling location area: %w", err)
	}

	var locationAreas LocationAreasResponse

	err = json.Unmarshal(data, &locationAreas)

	if err != nil {
		return LocationAreasResponse{}, fmt.Errorf("error unmarshalling location area: %w", err)
	}

	return locationAreas, nil
}

func (a *ApiClient) GetLocationArea(location string) (LocationAreaResponse, error) {
	client := &http.Client{}
	url := a.BaseUrl + "location-area/" + location

	resp, err := client.Get(url)

	if err != nil {
		return LocationAreaResponse{}, fmt.Errorf("error getting location area %s: %w", location, err)
	}

	if resp.StatusCode != http.StatusOK {
		return LocationAreaResponse{}, PokeDexServerError
	}

	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)

	if err != nil {
		return LocationAreaResponse{}, fmt.Errorf("error reading data: %w", err)
	}

	var result LocationAreaResponse

	err = json.Unmarshal(data, &result)

	if err != nil {
		return LocationAreaResponse{}, fmt.Errorf("error unmarshalling data: %w", err)
	}

	return result, nil
}

type PokemonResponse struct {
	Name           string `json:"name"`
	BaseExperience int64  `json:"base_experience"`
}

func (a *ApiClient) GetPokemon(name string) (PokemonResponse, error) {
	client := &http.Client{}
	url := a.BaseUrl + "pokemon/" + name

	resp, err := client.Get(url)

	if err != nil {
		return PokemonResponse{}, fmt.Errorf("error getting pokemon %s: %w", name, err)
	}

	if resp.StatusCode != http.StatusOK {
		return PokemonResponse{}, PokeDexServerError
	}

	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)

	if err != nil {
		return PokemonResponse{}, fmt.Errorf("error reading data: %w", err)
	}

	var result PokemonResponse

	err = json.Unmarshal(data, &result)

	if err != nil {
		return PokemonResponse{}, fmt.Errorf("error unmarshaling data: %w", err)
	}

	return result, nil
}
