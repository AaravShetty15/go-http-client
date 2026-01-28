package client

// City represents the domain model returned by the CityClient.
// This is what users of the client will work with.
type City struct {
	Name       string `json:"name"`
	State      string `json:"state"`
	Country    string `json:"country"`
	Population int64  `json:"population"`
}
