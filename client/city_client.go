package client

import (
	"fmt"
	"net/http"
)

type CityClient struct {
	client  *http.Client
	baseURL string
}

func NewCityClient(c *http.Client, baseURL string) *CityClient {
	return &CityClient{client: c, baseURL: baseURL}
}

func (c *CityClient) GetCity(name string) (*http.Response, error) {
	url := fmt.Sprintf("%s/cities/%s", c.baseURL, name)
	return c.client.Get(url)
}
