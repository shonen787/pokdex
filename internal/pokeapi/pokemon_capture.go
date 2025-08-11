package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
)

// ListLocations -
func (c *Client) CapturePokemon(pokemon string) (PokemonStr, error) {
	url := baseURL + "/pokemon/" + pokemon

	if val, ok := c.cache.Get(url); ok {

		locationsResp := PokemonStr{}
		err := json.Unmarshal(val, &locationsResp)
		if err != nil {
			return PokemonStr{}, err
		}

		return locationsResp, nil
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return PokemonStr{}, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return PokemonStr{}, err
	}
	defer resp.Body.Close()

	dat, err := io.ReadAll(resp.Body)
	if err != nil {
		return PokemonStr{}, err
	}

	locationsResp := PokemonStr{}
	err = json.Unmarshal(dat, &locationsResp)
	if err != nil {
		return PokemonStr{}, err
	}

	c.cache.Add(url, dat)
	return locationsResp, nil
}
