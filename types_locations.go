package main

type PokemonConfig struct {
	Next   string `json:"next"`
	Prev   string `json:"previous"`
	Cities []struct {
		Name string `json:"name"`
		Url  string `json:"url"`
	} `json:"results"`
}

