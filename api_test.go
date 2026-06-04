package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestGetLocationAreas(t *testing.T) {
	cases := []struct {
		name          string
		input         LocationAreasRequest
		expected      LocationAreasResponse
		expectedError error
		handler       http.HandlerFunc
	}{
		{
			name:  "Happy path: 200 response",
			input: LocationAreasRequest{},
			handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
				w.Write([]byte(
					`{
						"count": 123,
						"next": "https://pokeapi.co/api/v2/location-area?offset=20&limit=20",
						"previous": null,
						"results": [
							{
								"name": "canalave-city-area",
								"url": "https://pokeapi.co/api/v2/location-area/1/"
							},
							{
								"name": "eterna-city-area",
								"url": "https://pokeapi.co/api/v2/location-area/2/"
							}
						]
					}`,
				))
			}),
			expected: LocationAreasResponse{
				Count: 123,
				Next:  "https://pokeapi.co/api/v2/location-area?offset=20&limit=20",
				Results: []LocationArea{
					{
						Name: "canalave-city-area",
						Url:  "https://pokeapi.co/api/v2/location-area/1/",
					},
					{
						Name: "eterna-city-area",
						Url:  "https://pokeapi.co/api/v2/location-area/2/",
					},
				},
			},
		},
		{
			name:          "Unhappy path: external API is down",
			input:         LocationAreasRequest{},
			expectedError: PokeDexServerError,
			handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusInternalServerError)
			}),
		},
	}

	for _, c := range cases {
		apiClient := NewApiClient()
		server := httptest.NewServer(c.handler)
		defer server.Close()

		c.input.Url = server.URL
		actual, err := apiClient.GetLocationAreas(c.input)

		if err != c.expectedError {
			t.Errorf("unexpected error: %v", err)
			continue
		}

		expected := c.expected

		if actual.Count != expected.Count {
			t.Errorf("failed count: expected: %d, actual: %d", expected.Count, actual.Count)
		}

		if actual.Next != expected.Next {
			t.Errorf("failed next: expected: %s, actual: %s", expected.Next, actual.Next)
		}

		if actual.Previous != expected.Previous {
			t.Errorf("failed previous: expected: %s, actual: %s", expected.Previous, actual.Previous)
		}

		for i := range actual.Results {
			result := actual.Results[i]
			expectedResult := expected.Results[i]

			if result.Name != expectedResult.Name {
				t.Errorf("failed result name: expected: %s, actual: %s", expectedResult.Name, result.Name)
			}

			if result.Url != expectedResult.Url {
				t.Errorf("failed result url: expected; %s, actual: %s", expectedResult.Url, result.Url)
			}
		}
	}
}

func TestGetLocationArea(t *testing.T) {
	data, err := os.ReadFile("testdata/api/location_area_stub.json")

	if err != nil {
		t.Fatalf("error reading testdata: %v", err)
	}

	var mockLocationAreaResponse LocationAreaResponse
	err = json.Unmarshal(data, &mockLocationAreaResponse)

	if err != nil {
		t.Fatalf("error unmarshaling testdata: %v", err)
	}

	cases := []struct {
		name   string
		input          string
		expected      LocationAreaResponse
		expectedError error
		handler       http.HandlerFunc
	}{
		{
			name: "Happy Path - 200 response",
			input:        "fake-location-area",
			expected:    mockLocationAreaResponse,
			handler: http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				w.WriteHeader(http.StatusOK)
				w.Write(data)
			}),
		},
		{
			name: "Invalid Location - Not a 200 resposne",
			input:        "fake-location-area",
			expectedError:  PokeDexServerError,
			handler: http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				w.WriteHeader(http.StatusInternalServerError)
			}),
		},

	}

	for _, c := range cases {
		apiClient := NewApiClient()
		server := httptest.NewServer(c.handler)
		defer server.Close()
		apiClient.BaseUrl = server.URL + "/"

		actual, err := apiClient.GetLocationArea(c.input)

		if err != c.expectedError {
			t.Errorf("failed result: %s\nunexpected error: %v", c.name, err)
			continue
		}

		if actual.Name != c.expected.Name {
			t.Errorf("failed result: %s\nexpected Name: %s, got: %s", c.name, c.expected.Name, actual.Name)
		}

		if len(actual.PokemonEncounters) != len(c.expected.PokemonEncounters) {
			t.Errorf("failed result: %s\nexpected %d PokemonEncounters, got: %d", c.name, len(c.expected.PokemonEncounters), len(actual.PokemonEncounters))
		}
	}
}
