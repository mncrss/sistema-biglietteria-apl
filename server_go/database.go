package main

import (
	"database/sql"
	_ "modernc.org/sqlite"
)

func initDB(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}

	query := `
	CREATE TABLE IF NOT EXISTS users (
		username TEXT PRIMARY KEY,
		password TEXT NOT NULL,
		role     TEXT NOT NULL
	);

	CREATE TABLE IF NOT EXISTS events (
		id              INTEGER PRIMARY KEY AUTOINCREMENT,
		name            TEXT NOT NULL,
		location        TEXT NOT NULL,
		date            TEXT NOT NULL,
		price           REAL NOT NULL,
		seats_available INTEGER NOT NULL,
		seats_sold      INTEGER NOT NULL DEFAULT 0,
		revenue         REAL NOT NULL DEFAULT 0
	);

	CREATE TABLE IF NOT EXISTS tickets (
		id          INTEGER PRIMARY KEY AUTOINCREMENT,
		code        TEXT UNIQUE NOT NULL,
		event_id    INTEGER NOT NULL,
		category    TEXT NOT NULL,
		final_price REAL NOT NULL,
		FOREIGN KEY (event_id) REFERENCES events(id)
	);
	
	INSERT OR IGNORE INTO users (username, password, role) VALUES
		('admin', '1234', 'organizzatore'),
		('monica', '1234', 'cliente');`

	
	_, err = db.Exec(query)
	if err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}