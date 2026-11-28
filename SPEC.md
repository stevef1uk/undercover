Accountable CRM – MVP spec (pipeline-friendly)

Goal

A single-user sales CRM: manage organizations, contacts, deals, and activities, with a simple pipeline board.

Success for the automated pipeline means:

cd accountable && go mod tidy && go test ./...

passes, the server starts cleanly, and the full Playwright suite (npx playwright test) verifies every major UI section and user flow end-to-end.

Keep implementations small and literal. Prefer the exact names and shapes below over extra abstractions.

Layout (implement beads only)

accountable/
├── go.mod
├── cmd/server/main.go
├── internal/store/schema.go    # models + InitSchema + DDL only
├── internal/store/store.go     # package-level List/Create/Update/Delete
├── internal/api/handlers.go    # HTTP handlers
├── web/
│   ├── index.html
│   ├── app.js
│   └── style.css
├── playwright.config.ts
├── package.json                # only for Playwright + devDependency @playwright/test
└── e2e/
    ├── navigation.spec.ts
    ├── organizations.spec.ts
    ├── contacts.spec.ts
    ├── deals.spec.ts
    ├── pipeline.spec.ts
    ├── activities.spec.ts
    └── dashboard.spec.ts

Module

module accountable

go 1.22

require github.com/mattn/go-sqlite3 v1.14.22

(go mod tidy may adjust the sqlite driver version.)

Data model

All structs and CREATE TABLE statements live in schema.go only.

type Organization struct {
    ID        int64  json:"id"
    Name      string json:"name"
    Website   string json:"website"
    Industry  string json:"industry"
    Notes     string json:"notes"
    CreatedAt string json:"created_at" // RFC3339 UTC
}

type Contact struct {
    ID             int64  json:"id"
    Name           string json:"name"
    Email          string json:"email"
    Phone          string json:"phone"
    JobTitle       string json:"job_title"
    OrganizationID *int64 json:"organization_id" // nullable
    Status         string json:"status"          // "lead" | "qualified" | "customer"
    CreatedAt      string json:"created_at"
}

type Deal struct {
    ID             int64   json:"id"
    Name           string  json:"name"
    OrganizationID *int64  json:"organization_id"
    ContactID      *int64  json:"contact_id"
    Stage          string  json:"stage"           // "New"|"Qualified"|"Proposal"|"Negotiation"|"Won"|"Lost"
    ValueCents     int64   json:"value_cents"     // non-negative
    Probability    int     json:"probability"     // 0-100
    CloseDate      string  json:"close_date"      // YYYY-MM-DD or empty
    Position       int     json:"position"        // order within stage
    CreatedAt      string  json:"created_at"
}

type Activity struct {
    ID          int64  json:"id"
    Type        string json:"type"         // "note" | "call" | "email"
    ContactID   *int64 json:"contact_id"
    DealID      *int64 json:"deal_id"
    Description string json:"description"
    HappenedAt  string json:"happened_at"  // RFC3339 UTC
    FollowUp    string json:"follow_up"    // YYYY-MM-DD or empty
    Done        bool   json:"done"
    CreatedAt   string json:"created_at"
}

func InitSchema(db *sql.DB) error

store.go must not contain CREATE TABLE. Call InitSchema from main and any tests.

Default stage for a new deal is "New".  
On stage change, set probability to the stage default:

New → 10  
Qualified → 25  
Proposal → 50  
Negotiation → 75  
Won → 100  
Lost → 0  

Store API (internal/store/store.go)

Use package-level functions and a package variable — not a Store struct:

var DB *sql.DB

// Organizations
func ListOrganizations(ctx context.Context) ([]Organization, error)
func CreateOrganization(ctx context.Context, name, website, industry, notes string) (Organization, error)
func UpdateOrganization(ctx context.Context, id int64, name, website, industry, notes string) (Organization, error)
func DeleteOrganization(ctx context.Context, id int64) error

// Contacts
func ListContacts(ctx context.Context, status string) ([]Contact, error) // status "" = all
func CreateContact(ctx context.Context, name, email, phone, jobTitle string, orgID *int64, status string) (Contact, error)
func UpdateContact(ctx context.Context, id int64, name, email, phone, jobTitle string, orgID *int64, status string) (Contact, error)
func DeleteContact(ctx context.Context, id int64) error

// Deals
func ListDeals(ctx context.Context) ([]Deal, error)
func CreateDeal(ctx context.Context, name string, orgID, contactID *int64, stage string, valueCents int64, closeDate string) (Deal, error)
func UpdateDeal(ctx context.Context, id int64, name string, orgID, contactID *int64, stage string, valueCents int64, probability int, closeDate string, position int) (Deal, error)
func DeleteDeal(ctx context.Context, id int64) error

// Activities
func ListActivities(ctx context.Context, contactID, dealID *int64) ([]Activity, error) // newest first
func CreateActivity(ctx context.Context, typ string, contactID, dealID *int64, description, happenedAt, followUp string) (Activity, error)
func UpdateActivity(ctx context.Context, id int64, typ, description, happenedAt, followUp string, done bool) (Activity, error)
func DeleteActivity(ctx context.Context, id int64) error

Validation rules (return clear error messages):

Organization name: non-empty, max 200 runes  
Contact name: non-empty, max 200 runes; status ∈ {lead, qualified, customer}  
Deal name: non-empty, max 200 runes; stage ∈ the six values; valueCents ≥ 0; probability 0–100  
Activity type ∈ {note, call, email}; description non-empty  

Cascade deletes for linked records is acceptable and preferred for MVP simplicity.

HTTP API (internal/api/handlers.go)

Register on http.DefaultServeMux from main.

| Method | Path | Success | Error |
|--------|------|---------|-------|
| GET | / | 200, web/index.html | — |
| GET | /static/{file} | 200, file under web/ | 404 |
| GET | /api/organizations | 200 JSON array | — |
| POST | /api/organizations | 201 JSON org | 400 |
| PUT | /api/organizations/{id} | 200 JSON org | 400/404 |
| DELETE | /api/organizations/{id} | 204 | 404 |
| GET | /api/contacts?status= | 200 JSON array | — |
| POST | /api/contacts | 201 JSON contact | 400 |
| PUT | /api/contacts/{id} | 200 JSON contact | 400/404 |
| DELETE | /api/contacts/{id} | 204 | 404 |
| GET | /api/deals | 200 JSON array | — |
| POST | /api/deals | 201 JSON deal | 400 |
| PUT | /api/deals/{id} | 200 JSON deal | 400/404 |
| DELETE | /api/deals/{id} | 204 | 404 |
| GET | /api/activities?contact_id=&deal_id= | 200 JSON array | — |
| POST | /api/activities | 201 JSON activity | 400 |
| PUT | /api/activities/{id} | 200 JSON activity | 400/404 |
| DELETE | /api/activities/{id} | 204 | 404 |

Reject static paths containing ...  
Error bodies: {"error":"..."}.

cmd/server/main.go

Open SQLite file accountable.db in the current working directory.  
InitSchema(db) then store.DB = db.  
Register handlers and static routes.  
http.ListenAndServe(":8080", nil) and log listening on :8080.

Frontend (web/)

Single-page application with five clearly navigable sections:

Dashboard  
   Total open pipeline value  
   Count of open deals  
   Upcoming / overdue follow-ups  
   Recent activities  

Organizations – searchable table + Add / Edit / Delete  

Contacts – status filter (All / Lead / Qualified / Customer) + searchable table + Add / Edit / Delete  

Deals – searchable table showing stage, value (USD), probability, close date; highlight late open deals  

Pipeline – six columns (one per stage). Cards show name + value. Drag-and-drop between columns updates stage via PUT. Ability to create a deal directly into a column.

Requirements for the UI:

Clear navigation that shows which section is active  
All primary actions (Add, Edit, Delete, Mark Done, etc.) must be visible and clickable  
Forms must show validation errors returned by the API  
Empty states must be visible when lists are empty  

Delivery phasing

Work must be delivered in the following phases. Each phase is independently verifiable.

Phase 1 – Foundation
Module, schema, InitSchema  
Package-level store functions for all four entities  
Basic HTTP API for Organizations + Contacts (list/create/delete)  
Server starts and serves / and static files  

Phase 2 – Full API
Complete CRUD for Deals and Activities  
Stage change correctly updates probability  
All API endpoints return correct status codes and JSON  

Phase 3 – Core UI
Navigation between the five sections  
Organizations and Contacts tables fully working (list, create, edit, delete)  
Deals table fully working  
Dashboard shows basic summary numbers  

Phase 4 – Pipeline & Activities
Pipeline board with six columns and drag-and-drop stage changes  
Create deal from pipeline column  
Activity logging and follow-up display on Dashboard  
Late deals visually highlighted  

Phase 5 – Hardening & E2E
Full Playwright suite (see below)  
Empty states, error handling, and basic polish  
go test ./... green and Playwright suite green  

Playwright end-to-end requirements (mandatory)

Playwright tests must run against a live server and prove the UI is fully functional.

Required coverage

| Spec file | Must verify |
|-----------|-------------|
| navigation.spec.ts | All five nav items are visible and switch the correct view. Active state is indicated. |
| organizations.spec.ts | List is visible; can create, see in list, edit, and delete an organization. Empty state appears after delete. |
| contacts.spec.ts | Status filter works. Can create/edit/delete contacts. Filter shows correct subset. |
| deals.spec.ts | Can create/edit/delete deals. Value formatted as currency. Late open deals are visually distinct. |
| pipeline.spec.ts | All six stage columns visible. Deal cards appear in correct column. Changing stage (via UI) moves the card and updates data. |
| activities.spec.ts | Can log an activity against a contact or deal. Activity appears in the relevant timeline/list. Follow-up shows on Dashboard. Can mark done. |
| dashboard.spec.ts | Dashboard loads. Shows pipeline value, open deal count, follow-ups, and recent activity. Numbers update after creating a deal/activity. |

Technical requirements for Playwright

playwright.config.ts with baseURL: 'http://localhost:8080'
Tests start the Go server (or assume it is already running on :8080)
Use realistic user flows (fill forms, click buttons, assert visible text)
Prefer getByRole, getByText, getByLabel over brittle CSS selectors
At least one test must fail if a major section is missing from the DOM

Definition of Done

The MVP is done only when all of the following are true:

Backend  
      cd accountable && go test ./...
      is green.

Server  
      cd accountable && go run ./cmd/server
      starts without error and logs listening on :8080.

Playwright E2E (mandatory and comprehensive)  
      npx playwright test
      passes with zero failures and covers every item listed in the Playwright requirements table above.

Manual smoke (recommended final check)  
   Open http://localhost:8080  
   Navigate to every section  
   Create one Organization, one Contact, one Deal  
   Move the Deal across at least two pipeline stages  
   Log an Activity with a follow-up  
   Confirm the Dashboard reflects the new data  
   Delete the records  

No critical UI gaps  
   Every primary component (nav, tables, forms, pipeline columns, dashboard cards) is visible and interactive when the corresponding data exists (or shows a clear empty state).

Out of scope

Sign-in, multi-user, dark mode, mobile layout, AI features, email/calendar integrations, custom pipeline stages, import/export, multi-currency, tags, custom fields, charts beyond simple numbers.


