// Package core provides shared HTTP auth for the Ziviola SDK.
package core

import (
	"fmt"
	"os"
)

// Auth holds credentials for API requests.
type Auth struct {
	headerName  string
	headerValue string
}

// FromAPIKey creates Auth from an API key.
func FromAPIKey(apiKey string) *Auth {
	return &Auth{headerName: "x-api-key", headerValue: apiKey}
}

// FromAccessToken creates Auth from a bearer token.
func FromAccessToken(token string) *Auth {
	return &Auth{headerName: "Authorization", headerValue: "Bearer " + token}
}

// FromEnvironment reads credentials from the given env var, falling back to explicit values.
func FromEnvironment(envVarName, apiKey, accessToken string) (*Auth, error) {
	if apiKey != "" {
		return FromAPIKey(apiKey), nil
	}
	if accessToken != "" {
		return FromAccessToken(accessToken), nil
	}
	if val := os.Getenv(envVarName); val != "" {
		return FromAPIKey(val), nil
	}
	return nil, fmt.Errorf("no API credentials found; set %s or pass apiKey/accessToken", envVarName)
}

// HeaderName returns the HTTP header name for this auth.
func (a *Auth) HeaderName() string { return a.headerName }

// HeaderValue returns the HTTP header value for this auth.
func (a *Auth) HeaderValue() string { return a.headerValue }
