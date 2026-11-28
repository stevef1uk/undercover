package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"accountable/internal/store"
)

// webDir is the directory served for "/" and "/static/{file}". It is a
// variable so tests can point it at the module's web/ folder.
var webDir = "web"

// RegisterRoutes wires the foundation routes (index, static files,
// organizations and contacts) onto mux.
func RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /{$}", serveIndex)
	mux.HandleFunc("GET /static/{file}", serveStatic)

	mux.HandleFunc("GET /api/organizations", listOrganizations)
	mux.HandleFunc("POST /api/organizations", createOrganization)
	mux.HandleFunc("PUT /api/organizations/{id}", updateOrganization)
	mux.HandleFunc("DELETE /api/organizations/{id}", deleteOrganization)

	mux.HandleFunc("GET /api/contacts", listContacts)
}

type errorBody struct {
	Error string `json:"error"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, errorBody{Error: msg})
}

func writeStoreError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, store.ErrInvalid):
		writeError(w, http.StatusBadRequest, err.Error())
	default:
		writeError(w, http.StatusInternalServerError, "internal error")
	}
}

func parseID(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		return 0, fmt.Errorf("%w: invalid id", store.ErrInvalid)
	}
	return id, nil
}

func decodeJSON(r *http.Request, v any) error {
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		return fmt.Errorf("%w: malformed JSON: %v", store.ErrInvalid, err)
	}
	return nil
}

func serveIndex(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, filepath.Join(webDir, "index.html"))
}

func serveStatic(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("file")
	if name == "" || strings.Contains(name, "..") ||
		strings.Contains(r.URL.Path, "..") || strings.ContainsAny(name, `/\`) {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	path := filepath.Join(webDir, name)
	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	http.ServeFile(w, r, path)
}

// ---- Organizations ----

func listOrganizations(w http.ResponseWriter, r *http.Request) {
	orgs, err := store.ListOrganizations(r.Context())
	if err != nil {
		writeStoreError(w, err)
		return
	}
	if orgs == nil {
		orgs = []store.Organization{}
	}
	writeJSON(w, http.StatusOK, orgs)
}

func createOrganization(w http.ResponseWriter, r *http.Request) {
	var o store.Organization
	if err := decodeJSON(r, &o); err != nil {
		writeStoreError(w, err)
		return
	}
	created, err := store.CreateOrganization(r.Context(), o.Name, o.Website, o.Industry, o.Notes)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func updateOrganization(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	var o store.Organization
	if err := decodeJSON(r, &o); err != nil {
		writeStoreError(w, err)
		return
	}
	updated, err := store.UpdateOrganization(r.Context(), id, o.Name, o.Website, o.Industry, o.Notes)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func deleteOrganization(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	if err := store.DeleteOrganization(r.Context(), id); err != nil {
		writeStoreError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ---- Contacts ----

func listContacts(w http.ResponseWriter, r *http.Request) {
	contacts, err := store.ListContacts(r.Context(), r.URL.Query().Get("status"))
	if err != nil {
		writeStoreError(w, err)
		return
	}
	if contacts == nil {
		contacts = []store.Contact{}
	}
	writeJSON(w, http.StatusOK, contacts)
}
