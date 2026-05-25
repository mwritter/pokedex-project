package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"example.com/mwritter/pokedex/internal/pokecache"
)

var cache = pokecache.NewCache(5 * time.Second)

type LocationAreaResponse struct {
	Count    int            `json:"count"`
	Next     string         `json:"next"`
	Previous string         `json:"previous"`
	Results  []LocationArea `json:"results"`
}

type LocationAreaDetailResponse struct {
	Location          LocationArea       `json:"location"`
	PokemonEncounters []PokemonEncounter `json:"pokemon_encounters"`
}

type PokemonResponse struct {
	Pokemon
}

type LocationArea struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type PokemonEncounter struct {
	Pokemon struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"pokemon"`
}

type Pokemon struct {
	ID      int    `json:"id"`
	Name    string `json:"name"`
	BaseExp int    `json:"base_experience"`
	Height  int    `json:"height"`
	Width   int    `json:"width"`
	Stats   []struct {
		BaseStat int `json:"base_stat"`
		Effert   int `json:"effert"`
		Stat     struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		}
	}
}

const (
	locationAreaBaseURL = "https://pokeapi.co/api/v2/location-area/"
	pokemonBaseURL      = "https://pokeapi.co/api/v2/pokemon/"
)

func checkCache(key string) ([]byte, error) {
	if hit, ok := cache.Get(key); ok {
		return hit, nil
	}
	return nil, fmt.Errorf("No cache value")
}

func makeRequest(url string) ([]byte, error) {
	resp, err := http.Get(url)
	if err != nil {
		return nil, nil
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Request was not successful: %v\n", resp.Status)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	return body, nil
}

func getLocationAreaDetails(locationAreaName string) (LocationAreaDetailResponse, error) {
	fullUrl := locationAreaBaseURL + locationAreaName
	var response LocationAreaDetailResponse
	// check cache
	if hit, _ := checkCache(fullUrl); hit != nil {
		if err := json.Unmarshal(hit, &response); err != nil {
			return LocationAreaDetailResponse{}, err
		}
		return response, nil
	}

	// make request
	body, err := makeRequest(fullUrl)
	if err != nil {
		return LocationAreaDetailResponse{}, err
	}

	// parse request
	if err := json.Unmarshal(body, &response); err != nil {
		return LocationAreaDetailResponse{}, err
	}

	// add to cache
	cache.Add(fullUrl, body)

	return response, nil
}

func getLoactionArea(url string) (LocationAreaResponse, error) {
	urlToUse := locationAreaBaseURL

	if url != "" {
		urlToUse = url
	}

	var response LocationAreaResponse
	// check cache
	if hit, _ := checkCache(urlToUse); hit != nil {
		if err := json.Unmarshal(hit, &response); err != nil {
			return LocationAreaResponse{}, err
		}
		return response, nil
	}

	body, err := makeRequest(urlToUse)
	if err != nil {
		return LocationAreaResponse{}, err
	}

	if err := json.Unmarshal(body, &response); err != nil {
		return LocationAreaResponse{}, err
	}

	cache.Add(locationAreaBaseURL, body)

	return response, nil
}

func getPokemon(name string) (PokemonResponse, error) {
	fullUrl := pokemonBaseURL + name

	var response PokemonResponse

	if hit, _ := checkCache(fullUrl); hit != nil {
		if err := json.Unmarshal(hit, &response); err != nil {
			return PokemonResponse{}, err
		}
		return response, nil
	}

	body, err := makeRequest(fullUrl)
	if err != nil {
		return PokemonResponse{}, err
	}

	if err := json.Unmarshal(body, &response); err != nil {
		return PokemonResponse{}, err
	}

	cache.Add(fullUrl, body)

	return response, nil
}
