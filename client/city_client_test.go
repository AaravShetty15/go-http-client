package client

import (
	"io"  // used to read http response body
	"net/http"  // used to create a normal http client
	"strings"  // used to compare response body
	"testing"  // standard testing framework

	"github.com/therewardstore/httpmatter"  // intercepts http calls and returns fixture based responses
)
func TestGetCitySuccess(t *testing.T) {
	// Initialize httpmatter with repo root as base dir
	if err := httpmatter.Init(&httpmatter.Config{
		BaseDir: "..",
	}); err != nil {
		t.Fatalf("failed to init httpmatter: %v", err)
	}

	// Setup HTTP mock using "cities" namespace
	h := httpmatter.NewHTTP(t, "cities")

	// Add request -> response mapping and commit it
	h.Add("bangalore", "bangalore_response").Respond(nil)

	// Activate mocking
	h.Init()
	defer h.Destroy()

	// Normal HTTP client (httpmatter intercepts internally)
	httpClient := &http.Client{}
	cityClient := NewCityClient(httpClient, "http://example.com")

	// Call the method under test
	resp, err := cityClient.GetCity("Bangalore")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("failed to read response body: %v", err)
	}
	resp.Body.Close()

	// Trim whitespace to avoid newline issues from fixture files
	if strings.TrimSpace(string(body)) != `{"name":"Bangalore"}` {
		t.Fatalf("unexpected body: %s", string(body))
	}
}
