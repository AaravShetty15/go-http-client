[![Go CI](https://github.com/AaravShetty15/go-http-client/actions/workflows/ci.yml/badge.svg)](https://github.com/AaravShetty15/go-http-client/actions/workflows/ci.yml)


# Go HTTP Client with Mocked Tests

## Overview

This project is a small Go module that demonstrates how to build a testable HTTP client.
It performs an HTTP GET request to a city endpoint: https://example.com/cities/Bangalore


The endpoint is not real and is never called over the network.
Instead, HTTP calls are mocked using the `httpmatter` library, as required by the assignment.

The focus of this project is:
- Clean Go code
- Dependency injection for testability
- Mocking external HTTP calls
- Running tests via CI

---

## Project Structure
├── client/
│ ├── city_client.go # HTTP client implementation
│ └── city_client_test.go # Unit tests using httpmatter
├── cities/
│ ├── bangalore.http # HTTP request fixture
│ └── bangalore_response.http # HTTP response fixture
├── .github/workflows/
│ └── ci.yml # GitHub Actions CI workflow
├── go.mod
├── go.sum
└── README.md


---

## How It Works

- `CityClient` accepts an injected `*http.Client` to make HTTP requests
- This design allows HTTP calls to be intercepted during tests
- `httpmatter` uses raw HTTP request and response fixtures to mock external calls
- No real network requests are made

---

## Running Tests Locally

Make sure Go is installed (Go 1.22 or newer).

From the repository root, run:

```bash
go test ./...

