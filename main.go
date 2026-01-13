package main

import (
	"context"
	"fmt"
	"log"
)

func main() {
	// Initialize database
	db, err := InitDB("spotify_data.db")
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	// Create tables
	if err := CreateTables(db); err != nil {
		log.Fatalf("Failed to create tables: %v", err)
	}

	// Authenticate with Spotify
	ctx := context.Background()
	client, err := Authenticate(ctx)
	if err != nil {
		log.Fatalf("Failed to authenticate: %v", err)
	}

	// Get user's playlists
	fmt.Println("Fetching playlists...")
	playlists, err := FetchAllPlaylists(ctx, client)
	if err != nil {
		log.Fatalf("Failed to fetch playlists: %v", err)
	}

	fmt.Printf("Found %d playlists\n", len(playlists))

	// Fetch and store each playlist
	for _, playlist := range playlists {
		fmt.Printf("Processing playlist: %s\n", playlist.Name)
		
		if err := StorePlaylist(db, playlist); err != nil {
			log.Printf("Failed to store playlist %s: %v", playlist.Name, err)
			continue
		}

		tracks, err := FetchPlaylistTracks(ctx, client, playlist.ID)
		if err != nil {
			log.Printf("Failed to fetch tracks for playlist %s: %v", playlist.Name, err)
			continue
		}

		for _, track := range tracks {
			if err := StoreTrackAndLink(db, playlist.ID, track); err != nil {
				log.Printf("Failed to store track: %v", err)
			}
		}

		fmt.Printf("  Stored %d tracks\n", len(tracks))
	}

	fmt.Println("Done!")
}
