package main

import (
	"database/sql"
	"log"
	"net/http"

	_ "github.com/mattn/go-sqlite3"

	"accountable/internal/api"
	"accountable/internal/store"
)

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

	// api.RegisterRoutes calls http.HandleFunc-equivalent registrations on the
	// default mux for every SPEC route (index, /static/{file}, organizations, contacts).
	// Register exactly once; a second registration of the same pattern panics.
	api.RegisterRoutes(http.DefaultServeMux)

	log.Println("listening on :8080")
	if err := http.ListenAndServe(":8080", http.DefaultServeMux); err != nil {
		log.Fatalf("serve: %v", err)
	}
}
