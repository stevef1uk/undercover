package api

import (
	"fmt"
	"net/http"
	"strings"

	"accountable/internal/store"
)

// searchLimit caps the number of results returned per category.
const searchLimit = 10

// searchResult is the JSON body for GET /api/search. Arrays are never null.
type searchResult struct {
	Organizations []store.Organization `json:"organizations"`
	Contacts      []store.Contact      `json:"contacts"`
	Deals         []store.Deal         `json:"deals"`
}

// containsAny reports whether q (already lowercased) is a substring of any of
// fields, compared case-insensitively.
func containsAny(q string, fields ...string) bool {
	for _, f := range fields {
		if strings.Contains(strings.ToLower(f), q) {
			return true
		}
	}
	return false
}

// searchHandler implements GET /api/search?q= as a case-insensitive substring
// match across organizations, contacts and deals, capped at searchLimit each.
func searchHandler(w http.ResponseWriter, r *http.Request) {
	q := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))
	res := searchResult{
		Organizations: []store.Organization{},
		Contacts:      []store.Contact{},
		Deals:         []store.Deal{},
	}
	if q == "" {
		writeJSON(w, http.StatusOK, res)
		return
	}

	ctx := r.Context()

	orgs, err := store.ListOrganizations(ctx)
	if err != nil {
		writeStoreError(w, fmt.Errorf("search organizations: %w", err))
		return
	}
	for _, o := range orgs {
		if len(res.Organizations) >= searchLimit {
			break
		}
		if containsAny(q, o.Name, o.Industry, o.Website) {
			res.Organizations = append(res.Organizations, o)
		}
	}

	contacts, err := store.ListContacts(ctx, "")
	if err != nil {
		writeStoreError(w, fmt.Errorf("search contacts: %w", err))
		return
	}
	for _, c := range contacts {
		if len(res.Contacts) >= searchLimit {
			break
		}
		if containsAny(q, c.Name, c.Email, c.JobTitle) {
			res.Contacts = append(res.Contacts, c)
		}
	}

	deals, err := store.ListDeals(ctx)
	if err != nil {
		writeStoreError(w, fmt.Errorf("search deals: %w", err))
		return
	}
	for _, d := range deals {
		if len(res.Deals) >= searchLimit {
			break
		}
		if containsAny(q, d.Name, d.Stage) {
			res.Deals = append(res.Deals, d)
		}
	}

	writeJSON(w, http.StatusOK, res)
}
