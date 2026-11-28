package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/pablosukaban/go-pokedex/pokecache"
)

func NewClient(timeout, cacheInterval time.Duration) Client {
	return Client{
		httpClient: http.Client{
			Timeout: timeout,
		},
		cache: pokecache.NewCache(cacheInterval),
	}
}

func (c *Client) Get[T any](url string) (T, error) {
	var result T

	cachedData, ok := c.cache.Get(url)

	if ok {
		err := json.Unmarshal(cachedData, &result)
		if err != nil {
			return result, err
		}

		return result, nil
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return result, err
	}
	res, err := c.httpClient.Do(req)
	if err != nil {
		return result, err
	}
	defer res.Body.Close()

	if res.StatusCode < 200 || res.StatusCode > 299 {
		return result, fmt.Errorf("unexpected status: %s", res.Status)
	}

	bytesRes, err := io.ReadAll(res.Body)
	if err != nil {
		return result, err
	}

	c.cache.Add(url, bytesRes)

	err = json.Unmarshal(bytesRes, &result)
	if err != nil {
		var zero T
		return zero, err
	}

	return result, nil
}

func (c *Client) GetLocAreas(url string) (locationAreaResponse, error) {
	res, err := c.Get[locationAreaResponse](url)

	return res, err
}

func (c *Client) GetPokemonsByLocation(url string) (pokemonsByLocationResponse, error) {
	res, err := c.Get[pokemonsByLocationResponse](url)

	return res, err
}

func (c *Client) GetPokemonByName(url string) (PokemonByNameResponse, error) {
	res, err := c.Get[PokemonByNameResponse](url)

	return res, err
}
