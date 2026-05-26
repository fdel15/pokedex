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

// Location Areas
const API_LOCATION_AREA = "https://pokeapi.co/api/v2/location-area"

type LocationAreaResponse struct {
	Count    int            `json:count`
	Next     string         `json:next`
	Previous string         `json:previous`
	Results  []LocationArea `json:results`
}

func (lar LocationAreaResponse) String() string {
	results, _ := json.MarshalIndent(lar.Results, "", " ")

	return fmt.Sprintf("Count: %v, Next: %s, Previous: %s, Results: %v",
		lar.Count,
		lar.Next,
		lar.Previous,
		string(results),
	)
}

type LocationAreaRequest struct {
	Limit int
	Offset int
	Url string
}

type LocationArea struct {
	Name string
	Url  string
}

func (la LocationArea) String() string {
	return fmt.Sprintf("Name: %s, Url: %s", la.Name, la.Url)
}

func GetLocationAreas(req LocationAreaRequest) (LocationAreaResponse, error) {
	client := &http.Client{}
	url := req.Url

	if url == "" {
		url = fmt.Sprintf("%s?offset=%d&limit=%d", API_LOCATION_AREA, req.Offset, req.Limit)
	}

	resp, err := client.Get(url)
	defer resp.Body.Close()

	if err != nil {
		return LocationAreaResponse{}, fmt.Errorf("error getting location area: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return LocationAreaResponse{}, PokeDexServerError
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return LocationAreaResponse{}, fmt.Errorf("error unmarshalling location area: %w", err)
	}

	var locationAreas LocationAreaResponse
	
	err = json.Unmarshal(data, &locationAreas)

	if err != nil {
		return LocationAreaResponse{}, fmt.Errorf("error unmarshalling location area: %w", err)
	}

	return locationAreas, nil
}
