package main

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/zmb3/spotify/v2"
)

type Song struct {
	ID         int64
	SpotifyID  string
	TrackName  string
	ArtistName string
	AlbumName  string
	DurationMs int
	Explicit   bool
	Popularity int
}

type Playlist struct {
	ID            int64
	SpotifyID     string
	Name          string
	Description   string
	Public        bool
	Collaborative bool
	OwnerID       string
	TrackCount    int
}

// StorePlaylist stores a playlist in the database
func StorePlaylist(db *sql.DB, playlist spotify.SimplePlaylist) error {
	query := `
		INSERT OR REPLACE INTO playlists 
		(spotify_id, name, description, public, collaborative, owner_id, track_count)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`

	_, err := db.Exec(
		query,
		playlist.ID,
		playlist.Name,
		playlist.Description,
		playlist.IsPublic,
		playlist.Collaborative,
		playlist.Owner.ID,
		playlist.Tracks.Total,
	)

	return err
}

// GetOrCreateSong gets a song by Spotify ID or creates it if it doesn't exist
func GetOrCreateSong(db *sql.DB, track spotify.FullTrack) (int64, error) {
	// First, try to get existing song
	var songID int64
	query := "SELECT id FROM songs WHERE spotify_id = ?"
	err := db.QueryRow(query, track.ID).Scan(&songID)

	if err == nil {
		// Song exists, return its ID
		return songID, nil
	}

	if err != sql.ErrNoRows {
		// Unexpected error
		return 0, err
	}

	// Song doesn't exist, create it
	// Get artist name (handle multiple artists)
	artistName := ""
	if len(track.Artists) > 0 {
		artistName = track.Artists[0].Name
		if len(track.Artists) > 1 {
			// Add additional artists
			for i := 1; i < len(track.Artists); i++ {
				artistName += ", " + track.Artists[i].Name
			}
		}
	}

	albumName := ""
	if track.Album.Name != "" {
		albumName = track.Album.Name
	}

	insertQuery := `
		INSERT INTO songs 
		(spotify_id, track_name, artist_name, album_name, duration_ms, explicit, popularity)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`

	result, err := db.Exec(
		insertQuery,
		track.ID,
		track.Name,
		artistName,
		albumName,
		track.Duration,
		track.Explicit,
		track.Popularity,
	)

	if err != nil {
		return 0, err
	}

	songID, err = result.LastInsertId()
	if err != nil {
		return 0, err
	}

	return songID, nil
}

// GetPlaylistID gets the database ID for a playlist by its Spotify ID
func GetPlaylistID(db *sql.DB, spotifyPlaylistID spotify.ID) (int64, error) {
	var playlistID int64
	query := "SELECT id FROM playlists WHERE spotify_id = ?"
	err := db.QueryRow(query, spotifyPlaylistID).Scan(&playlistID)
	if err != nil {
		return 0, err
	}
	return playlistID, nil
}

// StoreTrackAndLink stores a track and creates a link to the playlist
func StoreTrackAndLink(db *sql.DB, playlistSpotifyID spotify.ID, track spotify.PlaylistTrack) error {
	// Get or create the song
	songID, err := GetOrCreateSong(db, track.Track.Track)
	if err != nil {
		return fmt.Errorf("failed to get/create song: %w", err)
	}

	// Get the playlist database ID
	playlistID, err := GetPlaylistID(db, playlistSpotifyID)
	if err != nil {
		return fmt.Errorf("failed to get playlist ID: %w", err)
	}

	// Store the link
	linkQuery := `
		INSERT OR IGNORE INTO playlist_songs 
		(playlist_id, song_id, added_at, position)
		VALUES (?, ?, ?, ?)
	`

	var addedAt *time.Time
	if !track.AddedAt.IsZero() {
		addedAt = &track.AddedAt
	}

	_, err = db.Exec(
		linkQuery,
		playlistID,
		songID,
		addedAt,
		// Position could be tracked if needed
		nil,
	)

	return err
}
