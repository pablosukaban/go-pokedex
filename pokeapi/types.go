package pokeapi

import "net/http"

type Client struct {
	httpClient http.Client
}

type locationAreaResponse struct {
	Count    int    `json:"count"`
	Next     string `json:"next"`
	Previous string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	}
}

type pokemonEncounter struct {
	Pokemon struct {
		Name string `json:"name"`
		Url  string `json:"url"`
	}
}

type pokemonsByLocationResponse struct {
	Pokemon_encounters []pokemonEncounter
}
