package client

import (
	"net/http"
	"testing"

	"github.com/therewardstore/httpmatter"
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

	// Add request -> response mapping
	h.Add("bangalore", "bangalore_response").Respond(nil)

	// Activate mocking
	h.Init()
	defer h.Destroy()

	// Create real HTTP client (intercepted by httpmatter)
	httpClient := &http.Client{}
	cityClient := NewCityClient(httpClient, "http://example.com")

	// Call the method under test
	city, err := cityClient.GetCity("Bangalore")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Assertions on domain object
	if city.Name != "Bangalore" {
		t.Fatalf("expected name Bangalore, got %s", city.Name)
	}

	if city.State != "Karnataka" {
		t.Fatalf("expected state Karnataka, got %s", city.State)
	}

	if city.Country != "India" {
		t.Fatalf("expected country India, got %s", city.Country)
	}

	if city.Population != 13608000 {
		t.Fatalf("expected population 13608000, got %d", city.Population)
	}
}
