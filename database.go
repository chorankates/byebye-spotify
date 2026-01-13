package main

import (
	"database/sql"
	"fmt"
	"time"

	_ "modernc.org/sqlite"
)

func InitDB(dbPath string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		return nil, err
	}

	return db, nil
}

func CreateTables(db *sql.DB) error {
	// Songs table - stores unique songs
	songsTable := `
	CREATE TABLE IF NOT EXISTS songs (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		spotify_id TEXT UNIQUE NOT NULL,
		track_name TEXT NOT NULL,
		artist_name TEXT NOT NULL,
		album_name TEXT NOT NULL,
		duration_ms INTEGER,
		explicit BOOLEAN,
		popularity INTEGER,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		UNIQUE(spotify_id)
	);`

	// Playlists table
	playlistsTable := `
	CREATE TABLE IF NOT EXISTS playlists (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		spotify_id TEXT UNIQUE NOT NULL,
		name TEXT NOT NULL,
		description TEXT,
		public BOOLEAN,
		collaborative BOOLEAN,
		owner_id TEXT,
		track_count INTEGER,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		UNIQUE(spotify_id)
	);`

	// Playlist songs junction table
	playlistSongsTable := `
	CREATE TABLE IF NOT EXISTS playlist_songs (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		playlist_id INTEGER NOT NULL,
		song_id INTEGER NOT NULL,
		added_at DATETIME,
		position INTEGER,
		FOREIGN KEY (playlist_id) REFERENCES playlists(id) ON DELETE CASCADE,
		FOREIGN KEY (song_id) REFERENCES songs(id) ON DELETE CASCADE,
		UNIQUE(playlist_id, song_id)
	);`

	// Create indexes for better performance
	indexes := []string{
		"CREATE INDEX IF NOT EXISTS idx_songs_spotify_id ON songs(spotify_id);",
		"CREATE INDEX IF NOT EXISTS idx_playlists_spotify_id ON playlists(spotify_id);",
		"CREATE INDEX IF NOT EXISTS idx_playlist_songs_playlist_id ON playlist_songs(playlist_id);",
		"CREATE INDEX IF NOT EXISTS idx_playlist_songs_song_id ON playlist_songs(song_id);",
	}

	tables := []string{songsTable, playlistsTable, playlistSongsTable}
	tables = append(tables, indexes...)

	for _, table := range tables {
		if _, err := db.Exec(table); err != nil {
			return fmt.Errorf("failed to create table/index: %v", err)
		}
	}

	return nil
}
