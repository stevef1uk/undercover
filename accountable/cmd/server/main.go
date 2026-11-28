package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"
	"time"

	_ "github.com/mattn/go-sqlite3"

	"accountable/internal/api"
	"accountable/internal/auth"
	"accountable/internal/store"
)

// seedTeammates inserts the four demo teammates when the users table is empty.
func seedTeammates(db *sql.DB) error {
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		return nil
	}
	hash, err := auth.HashPassword("password123")
	if err != nil {
		return err
	}
	teammates := []struct{ name, email string }{
		{"Alex Rivera", "alex@accountable.local"},
		{"Sam Patel", "sam@accountable.local"},
		{"Jordan Lee", "jordan@accountable.local"},
		{"Taylor Kim", "taylor@accountable.local"},
	}
	now := time.Now().UTC().Format(time.RFC3339)
	for _, t := range teammates {
		if _, err := db.Exec(
			`INSERT INTO users (name, email, password_hash, created_at) VALUES (?, ?, ?, ?)`,
			t.name, t.email, hash, now); err != nil {
			return err
		}
	}
	return nil
}

func main() {
	db, err := sql.Open("sqlite3", "accountable.db")
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	defer db.Close()

	if err := store.InitSchema(db); err != nil {
		log.Fatalf("init schema: %v", err)
	}
	store.DB = db
	if err := seedTeammates(db); err != nil {
		log.Fatalf("seed teammates: %v", err)
	}

	// api.RegisterRoutes calls http.HandleFunc-equivalent registrations on the
	// default mux for every SPEC route (index, /static/{file}, organizations, contacts).
	// Register exactly once; a second registration of the same pattern panics.
	api.RegisterRoutes(http.DefaultServeMux)

	log.Println("listening on :8080")
	if err := http.ListenAndServe(listenAddr(), http.DefaultServeMux); err != nil {
		log.Fatalf("serve: %v", err)
	}
}

func listenAddr() string {
	if p := os.Getenv("PORT"); p != "" {
		return ":" + p
	}
	return ":8080"
}
