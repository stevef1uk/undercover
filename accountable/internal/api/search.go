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
		if strings.Contains(strings.ToLower(o.Name), q) {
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
		if strings.Contains(strings.ToLower(c.Name), q) ||
			strings.Contains(strings.ToLower(c.Email), q) {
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
		if strings.Contains(strings.ToLower(d.Name), q) {
			res.Deals = append(res.Deals, d)
		}
	}

	writeJSON(w, http.StatusOK, res)
}
