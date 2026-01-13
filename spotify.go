package main

import (
	"context"
	"fmt"

	"github.com/zmb3/spotify/v2"
)

// FetchAllPlaylists fetches all playlists for the authenticated user
func FetchAllPlaylists(ctx context.Context, client *spotify.Client) ([]spotify.SimplePlaylist, error) {
	var allPlaylists []spotify.SimplePlaylist

	// Get current user first (needed for user playlists)
	user, err := client.CurrentUser(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get current user: %w", err)
	}

	// Fetch user's playlists
	limit := 50
	offset := 0

	for {
		playlists, err := client.GetPlaylistsForUser(ctx, user.ID, spotify.Limit(limit), spotify.Offset(offset))
		if err != nil {
			return nil, fmt.Errorf("failed to fetch playlists: %w", err)
		}

		allPlaylists = append(allPlaylists, playlists.Playlists...)

		if offset+limit >= playlists.Total {
			break
		}

		offset += limit
	}

	return allPlaylists, nil
}

// FetchPlaylistTracks fetches all tracks from a playlist
func FetchPlaylistTracks(ctx context.Context, client *spotify.Client, playlistID spotify.ID) ([]spotify.PlaylistTrack, error) {
	var allTracks []spotify.PlaylistTrack

	limit := 100
	offset := 0

	for {
		page, err := client.GetPlaylistItems(ctx, playlistID, spotify.Limit(limit), spotify.Offset(offset))
		if err != nil {
			return nil, fmt.Errorf("failed to fetch playlist items: %w", err)
		}

		allTracks = append(allTracks, page.Items...)

		if offset+limit >= page.Total {
			break
		}

		offset += limit
	}

	return allTracks, nil
}
