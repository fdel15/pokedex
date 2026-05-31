package main

import (
	"bytes"
	"errors"
	"io"
	"os"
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
	LocationAreaResponse      LocationAreaResponse
	LocationAreaResponseError bool
}

var mockLocationAreaError = errors.New("mock api error for location area request")

func (ta *TestApiClient) GetLocationAreas(req LocationAreaRequest) (LocationAreaResponse, error) {
	if ta.LocationAreaResponseError {
		return LocationAreaResponse{}, mockLocationAreaError
	}
	return ta.LocationAreaResponse, nil
}

func TestMapHelper(t *testing.T) {
	mockApiResponse := LocationAreaResponse{
		Next:     "next-url",
		Previous: "prev-url",
		Results: []LocationArea{
			{Name: "fake-result-1", Url: "fake url1"},
			{Name: "fake-result-2", Url: "fake url2"},
		},
	}
	mockApiClient := TestApiClient{LocationAreaResponse: mockApiResponse}
	cases := []struct {
		name     string
		url      string
		cfg      *commandConfig
		expected error
	}{
		{
			name:     "Successful API call",
			url:      "https://fake-api-call.com",
			cfg:      &commandConfig{ApiClient: &mockApiClient},
			expected: nil,
		},
		{
			name:     "Unsuccessful API call",
			url:      "https://fake-api-call.com",
			cfg:      &commandConfig{ApiClient: &TestApiClient{LocationAreaResponseError: true}},
			expected: mockLocationAreaError,
		},
	}

	for _, c := range cases {
		// caputre stdout
		old := os.Stdout
		r, w, _ := os.Pipe()
		os.Stdout = w

		// call function
		actual := mapHelper(c.cfg, c.url)
		// Restore and Read
		w.Close()
		os.Stdout = old

		if actual != c.expected {
			t.Errorf("expected mapHelper to return :%v, got: %v", c.expected, actual)
		}

		// happy path, no error returned
		if actual == nil {
			var buf bytes.Buffer
			io.Copy(&buf, r)
			got := buf.String()

			for _, res := range mockApiClient.LocationAreaResponse.Results {
				locationArea := res.String()
				if !strings.Contains(got, locationArea) {
					t.Errorf("expected output to contain: %s, actual: %s", locationArea, got)
				}
			}

			if c.cfg.nextLocationAreaUrl != mockApiClient.LocationAreaResponse.Next {
				t.Errorf("expected next location area url to equal: %s, got: %s", mockApiClient.LocationAreaResponse.Next, c.cfg.nextLocationAreaUrl)
			}

			if c.cfg.prevLocationAreaUrl != mockApiClient.LocationAreaResponse.Previous {
				t.Errorf("expected previous location area url to equal: %s, got: %s", mockApiClient.LocationAreaResponse.Previous, c.cfg.prevLocationAreaUrl)
			}
		}

	}
}
