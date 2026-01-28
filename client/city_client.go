package client // this file groups code related to calling external services

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// CityClient is responsible for calling the City HTTP service
type CityClient struct {
	client  *http.Client // HTTP client used to make requests
	baseURL string       // base URL of the city service
}

// NewCityClient constructs a new CityClient
func NewCityClient(c *http.Client, baseURL string) *CityClient {
	return &CityClient{client: c, baseURL: baseURL}
}

// GetCity fetches city details and returns a City domain object
func (c *CityClient) GetCity(name string) (*City, error) {
	url := fmt.Sprintf("%s/cities/%s", c.baseURL, name)

	resp, err := c.client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// Basic HTTP status check
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var city City
	if err := json.NewDecoder(resp.Body).Decode(&city); err != nil {
		return nil, err
	}

	return &city, nil
}
