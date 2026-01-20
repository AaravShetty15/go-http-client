package client // this file groups code related to calling external services

import (
	"fmt"
	"net/http"   // standard http library
)
// struct helps in storing variables of different data types
type CityClient struct {
	client  *http.Client // HTTP request is made
	baseURL string // requests are sent
}

// Constructor- sets which http client to use and what base url to use
func NewCityClient(c *http.Client, baseURL string) *CityClient {
	return &CityClient{client: c, baseURL: baseURL}
}

// build the url
func (c *CityClient) GetCity(name string) (*http.Response, error) {
	url := fmt.Sprintf("%s/cities/%s", c.baseURL, name)
	return c.client.Get(url) // make the http get call
}