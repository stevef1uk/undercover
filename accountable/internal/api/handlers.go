package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"accountable/internal/auth"
	"accountable/internal/store"
)

// webDir is the directory served for "/" and "/static/{file}". It is a
// variable so tests can point it at the module's web/ folder.
var webDir = "web"

// RegisterRoutes wires the foundation routes (index, static files,
// organizations and contacts) onto mux.
func RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/health", healthHandler)
	mux.HandleFunc("POST /api/auth/login", loginHandler)
	mux.HandleFunc("POST /api/auth/logout", logoutHandler)
	mux.HandleFunc("GET /api/auth/me", requireAuth(meHandler))

	mux.HandleFunc("GET /{$}", serveIndex)
	mux.HandleFunc("GET /static/{file}", serveStatic)

	mux.HandleFunc("GET /api/search", searchHandler)

	mux.HandleFunc("GET /api/organizations", requireAuth(listOrganizations))
	mux.HandleFunc("POST /api/organizations", requireAuth(createOrganization))
	mux.HandleFunc("PUT /api/organizations/{id}", requireAuth(updateOrganization))
	mux.HandleFunc("DELETE /api/organizations/{id}", requireAuth(deleteOrganization))

	mux.HandleFunc("GET /api/contacts", requireAuth(listContacts))
	mux.HandleFunc("POST /api/contacts", requireAuth(createContact))
	mux.HandleFunc("PUT /api/contacts/{id}", requireAuth(updateContact))
	mux.HandleFunc("DELETE /api/contacts/{id}", requireAuth(deleteContact))

	mux.HandleFunc("GET /api/deals", requireAuth(listDeals))
	mux.HandleFunc("POST /api/deals", requireAuth(createDeal))
	mux.HandleFunc("PUT /api/deals/{id}", requireAuth(updateDeal))
	mux.HandleFunc("DELETE /api/deals/{id}", requireAuth(deleteDeal))

	mux.HandleFunc("GET /api/activities", requireAuth(listActivities))
	mux.HandleFunc("POST /api/activities", requireAuth(createActivity))
	mux.HandleFunc("PUT /api/activities/{id}", requireAuth(updateActivity))
	mux.HandleFunc("DELETE /api/activities/{id}", requireAuth(deleteActivity))
}

type crmContactIn struct {
	Name           string `json:"name"`
	Email          string `json:"email"`
	Phone          string `json:"phone"`
	JobTitle       string `json:"job_title"`
	OrganizationID *int64 `json:"organization_id"`
	Status         string `json:"status"`
}

func createContact(w http.ResponseWriter, r *http.Request) {
	var in crmContactIn
	if err := decodeJSON(r, &in); err != nil {
		writeStoreError(w, err)
		return
	}
	c, err := store.CreateContact(r.Context(), in.Name, in.Email, in.Phone, in.JobTitle, in.OrganizationID, in.Status)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, c)
}

func updateContact(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	var in crmContactIn
	if err := decodeJSON(r, &in); err != nil {
		writeStoreError(w, err)
		return
	}
	c, err := store.UpdateContact(r.Context(), id, in.Name, in.Email, in.Phone, in.JobTitle, in.OrganizationID, in.Status)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, c)
}

func deleteContact(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	if err := store.DeleteContact(r.Context(), id); err != nil {
		writeStoreError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type crmDealIn struct {
	Name        string `json:"name"`
	OrgID       *int64 `json:"organization_id"`
	ContactID   *int64 `json:"contact_id"`
	Stage       string `json:"stage"`
	ValueCents  int64  `json:"value_cents"`
	Probability int    `json:"probability"`
	Position    int    `json:"position"`
	CloseDate   string `json:"close_date"`
}

func listDeals(w http.ResponseWriter, r *http.Request) {
	deals, err := store.ListDeals(r.Context())
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, deals)
}

func createDeal(w http.ResponseWriter, r *http.Request) {
	var in crmDealIn
	if err := decodeJSON(r, &in); err != nil {
		writeStoreError(w, err)
		return
	}
	d, err := store.CreateDeal(r.Context(), in.Name, in.OrgID, in.ContactID, in.Stage, in.ValueCents, in.CloseDate)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, d)
}

func updateDeal(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	var in crmDealIn
	if err := decodeJSON(r, &in); err != nil {
		writeStoreError(w, err)
		return
	}
	prev, err := currentDealStage(r, id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	if in.Probability < 0 || in.Probability > 100 {
		writeStoreError(w, fmt.Errorf("%w: probability must be between 0 and 100", store.ErrInvalid))
		return
	}
	prob := in.Probability
	if prev != "" && prev != in.Stage {
		if p, ok := dealStageProbability[in.Stage]; ok {
			prob = p
		}
	}
	d, err := store.UpdateDeal(r.Context(), id, in.Name, in.OrgID, in.ContactID, in.Stage, in.ValueCents, prob, in.CloseDate, in.Position)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, d)
}

// dealStageProbability mirrors the store's stage-to-probability rule (percent).
var dealStageProbability = map[string]int{
	"New":         5,
	"Qualified":   20,
	"Proposal":    40,
	"Negotiation": 70,
	"Won":         100,
	"Lost":        0,
}

// currentDealStage returns the stored stage of deal id, or "" when it does not exist.
func currentDealStage(r *http.Request, id int64) (string, error) {
	deals, err := store.ListDeals(r.Context())
	if err != nil {
		return "", err
	}
	b, err := json.Marshal(deals)
	if err != nil {
		return "", err
	}
	var rows []struct {
		ID    int64  `json:"id"`
		Stage string `json:"stage"`
	}
	if err := json.Unmarshal(b, &rows); err != nil {
		return "", err
	}
	for _, row := range rows {
		if row.ID == id {
			return row.Stage, nil
		}
	}
	return "", nil
}

func deleteDeal(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	if err := store.DeleteDeal(r.Context(), id); err != nil {
		writeStoreError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type crmActivityIn struct {
	Type        string `json:"type"`
	Description string `json:"description"`
	HappenedAt  string `json:"happened_at"`
	FollowUp    string `json:"follow_up"`
	Done        bool   `json:"done"`
	ContactID   *int64 `json:"contact_id"`
	DealID      *int64 `json:"deal_id"`
}

func listActivities(w http.ResponseWriter, r *http.Request) {
	contactID, err := optionalIDQuery(r, "contact_id")
	if err != nil {
		writeStoreError(w, err)
		return
	}
	dealID, err := optionalIDQuery(r, "deal_id")
	if err != nil {
		writeStoreError(w, err)
		return
	}
	acts, err := store.ListActivities(r.Context(), contactID, dealID)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	b, err := json.Marshal(acts)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	rows := []map[string]any{}
	if err := json.Unmarshal(b, &rows); err != nil {
		writeStoreError(w, err)
		return
	}
	// Newest first: RFC3339 timestamps order correctly as strings.
	sort.SliceStable(rows, func(i, j int) bool {
		hi, _ := rows[i]["happened_at"].(string)
		hj, _ := rows[j]["happened_at"].(string)
		return hi > hj
	})
	writeJSON(w, http.StatusOK, rows)
}

// optionalIDQuery parses an optional positive int64 query parameter.
// It returns nil when the parameter is absent or empty.
func optionalIDQuery(r *http.Request, name string) (*int64, error) {
	raw := r.URL.Query().Get(name)
	if raw == "" {
		return nil, nil
	}
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return nil, fmt.Errorf("%w: invalid %s", store.ErrInvalid, name)
	}
	return &id, nil
}

func createActivity(w http.ResponseWriter, r *http.Request) {
	var in crmActivityIn
	if err := decodeJSON(r, &in); err != nil {
		writeStoreError(w, err)
		return
	}
	a, err := store.CreateActivity(r.Context(), in.Type, in.ContactID, in.DealID, in.Description, in.HappenedAt, in.FollowUp)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, a)
}

func updateActivity(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	var in crmActivityIn
	if err := decodeJSON(r, &in); err != nil {
		writeStoreError(w, err)
		return
	}
	a, err := store.UpdateActivity(r.Context(), id, in.Type, in.Description, in.HappenedAt, in.FollowUp, in.Done)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, a)
}

func deleteActivity(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	if err := store.DeleteActivity(r.Context(), id); err != nil {
		writeStoreError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// healthHandler reports liveness. It is public and needs no session.
func healthHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

type loginIn struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// loginHandler verifies credentials, creates a session and sets the session cookie.
func loginHandler(w http.ResponseWriter, r *http.Request) {
	var in loginIn
	if err := decodeJSON(r, &in); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if store.DB == nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	u, token, err := auth.Login(r.Context(), store.DB, in.Email, in.Password)
	if errors.Is(err, auth.ErrInvalidCredentials) {
		writeError(w, http.StatusUnauthorized, "invalid email or password")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	auth.SetSessionCookie(w, token)
	writeJSON(w, http.StatusOK, u)
}

// logoutHandler deletes the current session and clears the cookie.
func logoutHandler(w http.ResponseWriter, r *http.Request) {
	if store.DB != nil {
		if err := auth.DeleteSession(r.Context(), store.DB, auth.SessionToken(r)); err != nil {
			writeError(w, http.StatusInternalServerError, "internal error")
			return
		}
	}
	auth.ClearSessionCookie(w)
	w.WriteHeader(http.StatusNoContent)
}

// meHandler returns the user attached to the request by requireAuth.
func meHandler(w http.ResponseWriter, r *http.Request) {
	u, ok := auth.UserFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "not signed in")
		return
	}
	writeJSON(w, http.StatusOK, u)
}

// requireAuth rejects requests without a valid session cookie using 401 and
// otherwise attaches the authenticated user to the request context.
func requireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if store.DB == nil {
			writeError(w, http.StatusUnauthorized, "not signed in")
			return
		}
		u, err := auth.UserBySession(r.Context(), store.DB, auth.SessionToken(r))
		if err != nil {
			writeError(w, http.StatusUnauthorized, "not signed in")
			return
		}
		ctx := auth.WithUser(r.Context(), u)
		ctx = store.WithActor(ctx, u.ID)
		next(w, r.WithContext(ctx))
	}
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
