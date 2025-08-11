package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
)

// ListPokemon-
func (c *Client) ListPokemon(pokemon string) (PokemonEncounters, error) {
	url := baseURL + "/location-area/" + pokemon

	if val, ok := c.cache.Get(url); ok {
		locationsResp := PokemonEncounters{}
		err := json.Unmarshal(val, &locationsResp)
		if err != nil {
			return PokemonEncounters{}, err
		}

		return locationsResp, nil
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return PokemonEncounters{}, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return PokemonEncounters{}, err
	}
	defer resp.Body.Close()

	dat, err := io.ReadAll(resp.Body)
	if err != nil {
		return PokemonEncounters{}, err
	}

	locationsResp := PokemonEncounters{}
	err = json.Unmarshal(dat, &locationsResp)
	if err != nil {
		return PokemonEncounters{}, err
	}

	c.cache.Add(url, dat)
	return locationsResp, nil
}
