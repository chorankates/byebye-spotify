package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/zmb3/spotify/v2"
	spotifyauth "github.com/zmb3/spotify/v2/auth"

	"golang.org/x/oauth2"
)

// Authenticate creates a Spotify client using OAuth authorization code flow
// For accessing user playlists (including private ones), we need user authorization
func Authenticate(ctx context.Context) (*spotify.Client, error) {
	clientID := os.Getenv("SPOTIFY_CLIENT_ID")
	clientSecret := os.Getenv("SPOTIFY_CLIENT_SECRET")
	redirectURL := os.Getenv("SPOTIFY_REDIRECT_URL")

	if clientID == "" || clientSecret == "" {
		return nil, fmt.Errorf("SPOTIFY_CLIENT_ID and SPOTIFY_CLIENT_SECRET must be set")
	}

	if redirectURL == "" {
		redirectURL = "http://localhost:8080/callback"
	}

	auth := spotifyauth.New(
		spotifyauth.WithClientID(clientID),
		spotifyauth.WithClientSecret(clientSecret),
		spotifyauth.WithRedirectURL(redirectURL),
		spotifyauth.WithScopes(
			spotifyauth.ScopeUserReadPrivate,
			spotifyauth.ScopePlaylistReadPrivate,
			spotifyauth.ScopePlaylistReadCollaborative,
		),
	)

	// Check if we have a stored token
	token, err := loadToken()
	if err == nil && token != nil {
		// Use stored token
		httpClient := auth.Client(ctx, token)
		client := spotify.New(httpClient)
		return client, nil
	}

	// Need to get authorization
	state := "abc123" // Should be random in production
	url := auth.AuthURL(state)
	fmt.Printf("Please log in to Spotify by visiting the following page in your browser:\n%s\n\n", url)
	fmt.Println("After authorization, Spotify will redirect you. Please enter the code from the redirect URL:")

	var code string
	fmt.Scan(&code)

	// Exchange code for token
	token, err = auth.Exchange(ctx, code)
	if err != nil {
		return nil, fmt.Errorf("failed to exchange code: %w", err)
	}

	// Store token for future use
	if err := saveToken(token); err != nil {
		log.Printf("Warning: failed to save token: %v", err)
	}

	httpClient := auth.Client(ctx, token)
	client := spotify.New(httpClient)

	return client, nil
}

// Simple token storage (in production, use secure storage)
func loadToken() (*oauth2.Token, error) {
	// For simplicity, we'll use environment variables or a file
	// In production, use secure storage (encrypted file, keychain, etc.)
	accessToken := os.Getenv("SPOTIFY_ACCESS_TOKEN")
	refreshToken := os.Getenv("SPOTIFY_REFRESH_TOKEN")
	tokenType := os.Getenv("SPOTIFY_TOKEN_TYPE")

	if accessToken == "" {
		return nil, fmt.Errorf("no token found")
	}

	token := &oauth2.Token{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    tokenType,
	}

	return token, nil
}

func saveToken(token *oauth2.Token) error {
	// In production, use secure storage
	// For now, just print instructions
	fmt.Printf("\nTo reuse this token, set these environment variables:\n")
	fmt.Printf("export SPOTIFY_ACCESS_TOKEN='%s'\n", token.AccessToken)
	fmt.Printf("export SPOTIFY_REFRESH_TOKEN='%s'\n", token.RefreshToken)
	fmt.Printf("export SPOTIFY_TOKEN_TYPE='%s'\n", token.TokenType)
	fmt.Println()
	return nil
}
