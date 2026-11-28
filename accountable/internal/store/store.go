package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	_ "github.com/mattn/go-sqlite3"
)

// DB is the package-level database handle, set by the entrypoint after InitSchema.
var DB *sql.DB

type actorKey struct{}

// WithActor returns a copy of ctx that records id as the acting user for
// created_by / updated_by attribution on store writes.
func WithActor(ctx context.Context, id int64) context.Context {
	return context.WithValue(ctx, actorKey{}, id)
}

// actorFrom returns the acting user's id from ctx, or nil when none is set.
func actorFrom(ctx context.Context) sql.NullInt64 {
	id, ok := ctx.Value(actorKey{}).(int64)
	if !ok {
		return sql.NullInt64{}
	}
	return sql.NullInt64{Int64: id, Valid: true}
}

// ErrNotFound is returned when a requested row does not exist.
var ErrNotFound = errors.New("not found")

// ErrInvalid is returned when input fails validation.
var ErrInvalid = errors.New("invalid input")

var contactStatuses = map[string]bool{"lead": true, "qualified": true, "customer": true}

const (
	orgCols     = "id, name, website, industry, notes, created_at"
	contactCols = "id, name, email, phone, job_title, organization_id, status, created_at"
)

type rowScanner interface {
	Scan(dest ...any) error
}

func database() (*sql.DB, error) {
	if DB == nil {
		return nil, errors.New("store: DB is not initialized")
	}
	return DB, nil
}

func invalid(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrInvalid, fmt.Sprintf(format, args...))
}

func requireText(field, s string) error {
	if strings.TrimSpace(s) == "" {
		return invalid("%s is required", field)
	}
	return nil
}

// requireName enforces a non-empty name of at most 200 runes.
func requireName(field, s string) error {
	if err := requireText(field, s); err != nil {
		return err
	}
	if utf8.RuneCountInString(s) > 200 {
		return invalid("%s must be at most 200 characters", field)
	}
	return nil
}

// validateStage rejects any stage outside the SPEC deal pipeline.
func validateStage(stage string) error {
	if _, ok := stageProbability[stage]; !ok {
		return invalid("stage must be one of New, Qualified, Proposal, Negotiation, Won, Lost")
	}
	return nil
}

func nowRFC3339() string {
	return time.Now().UTC().Format(time.RFC3339)
}

// execOne runs an UPDATE or DELETE and returns ErrNotFound when no row matched.
func execOne(ctx context.Context, q string, args ...any) error {
	d, err := database()
	if err != nil {
		return err
	}
	res, err := d.ExecContext(ctx, q, args...)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// ---- Organizations ----

func scanOrg(s rowScanner) (Organization, error) {
	var o Organization
	err := s.Scan(&o.ID, &o.Name, &o.Website, &o.Industry, &o.Notes, &o.CreatedAt)
	return o, err
}

func getOrg(ctx context.Context, d *sql.DB, id int64) (Organization, error) {
	o, err := scanOrg(d.QueryRowContext(ctx, `SELECT `+orgCols+` FROM organizations WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return o, ErrNotFound
	}
	return o, err
}

// ListOrganizations returns all organizations. It never returns nil.
func ListOrganizations(ctx context.Context) ([]Organization, error) {
	d, err := database()
	if err != nil {
		return nil, err
	}
	rows, err := d.QueryContext(ctx, `SELECT `+orgCols+` FROM organizations ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Organization{}
	for rows.Next() {
		o, err := scanOrg(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

// CreateOrganization inserts an organization and returns it.
func CreateOrganization(ctx context.Context, name, website, industry, notes string) (Organization, error) {
	if err := requireName("name", name); err != nil {
		return Organization{}, err
	}
	d, err := database()
	if err != nil {
		return Organization{}, err
	}
	res, err := d.ExecContext(ctx,
		`INSERT INTO organizations (name, website, industry, notes, created_at, created_by, updated_by) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		name, website, industry, notes, nowRFC3339(), actorFrom(ctx), actorFrom(ctx))
	if err != nil {
		return Organization{}, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return Organization{}, err
	}
	return getOrg(ctx, d, id)
}

// UpdateOrganization updates the row with id and returns it.
func UpdateOrganization(ctx context.Context, id int64, name, website, industry, notes string) (Organization, error) {
	if err := requireName("name", name); err != nil {
		return Organization{}, err
	}
	if err := execOne(ctx,
		`UPDATE organizations SET name = ?, website = ?, industry = ?, notes = ?, updated_by = ? WHERE id = ?`,
		name, website, industry, notes, actorFrom(ctx), id); err != nil {
		return Organization{}, err
	}
	d, err := database()
	if err != nil {
		return Organization{}, err
	}
	return getOrg(ctx, d, id)
}

// DeleteOrganization removes the organization with the given id.
func DeleteOrganization(ctx context.Context, id int64) error {
	return execOne(ctx, `DELETE FROM organizations WHERE id = ?`, id)
}

// ---- Contacts ----

func scanContact(s rowScanner) (Contact, error) {
	var c Contact
	var orgID sql.NullInt64
	err := s.Scan(&c.ID, &c.Name, &c.Email, &c.Phone, &c.JobTitle, &orgID, &c.Status, &c.CreatedAt)
	if orgID.Valid {
		v := orgID.Int64
		c.OrganizationID = &v
	}
	return c, err
}

// ListContacts returns contacts, optionally filtered by status ("" = all). Never nil.
func ListContacts(ctx context.Context, status string) ([]Contact, error) {
	d, err := database()
	if err != nil {
		return nil, err
	}
	q := `SELECT ` + contactCols + ` FROM contacts`
	var args []any
	if status != "" {
		if !contactStatuses[status] {
			return nil, invalid("status must be lead, qualified or customer")
		}
		q += ` WHERE status = ?`
		args = append(args, status)
	}
	rows, err := d.QueryContext(ctx, q+` ORDER BY id`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Contact{}
	for rows.Next() {
		c, err := scanContact(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// CreateContact inserts a contact and returns it. An empty status defaults to "lead".
func CreateContact(ctx context.Context, name, email, phone, jobTitle string, orgID *int64, status string) (Contact, error) {
	if err := requireName("name", name); err != nil {
		return Contact{}, err
	}
	if status == "" {
		status = "lead"
	}
	if !contactStatuses[status] {
		return Contact{}, invalid("status must be lead, qualified or customer")
	}
	d, err := database()
	if err != nil {
		return Contact{}, err
	}
	var org sql.NullInt64
	if orgID != nil {
		org = sql.NullInt64{Int64: *orgID, Valid: true}
	}
	res, err := d.ExecContext(ctx,
		`INSERT INTO contacts (name, email, phone, job_title, organization_id, status, created_at, created_by, updated_by) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		name, email, phone, jobTitle, org, status, nowRFC3339(), actorFrom(ctx), actorFrom(ctx))
	if err != nil {
		return Contact{}, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return Contact{}, err
	}
	c, err := scanContact(d.QueryRowContext(ctx, `SELECT `+contactCols+` FROM contacts WHERE id = ?`, id))
	return c, err
}

// DeleteContact removes the contact with the given id.
func DeleteContact(ctx context.Context, id int64) error {
	return execOne(ctx, `DELETE FROM contacts WHERE id = ?`, id)
}

// UpdateContact updates the row with id and returns it.
func UpdateContact(ctx context.Context, id int64, name, email, phone, jobTitle string, orgID *int64, status string) (Contact, error) {
	if err := requireName("name", name); err != nil {
		return Contact{}, err
	}
	if status == "" {
		status = "lead"
	}
	if !contactStatuses[status] {
		return Contact{}, invalid("status must be lead, qualified or customer")
	}
	if err := execOne(ctx,
		`UPDATE contacts SET name = ?, email = ?, phone = ?, job_title = ?, organization_id = ?, status = ?, updated_by = ? WHERE id = ?`,
		name, email, phone, jobTitle, nullID(orgID), status, actorFrom(ctx), id); err != nil {
		return Contact{}, err
	}
	d, err := database()
	if err != nil {
		return Contact{}, err
	}
	c, err := scanContact(d.QueryRowContext(ctx, `SELECT `+contactCols+` FROM contacts WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return c, ErrNotFound
	}
	return c, err
}

func nullID(p *int64) sql.NullInt64 {
	if p == nil {
		return sql.NullInt64{}
	}
	return sql.NullInt64{Int64: *p, Valid: true}
}

func ptrID(n sql.NullInt64) *int64 {
	if !n.Valid {
		return nil
	}
	v := n.Int64
	return &v
}

// stageProbability maps each deal stage to its default probability (percent).
var stageProbability = map[string]int{
	"New":         5,
	"Qualified":   20,
	"Proposal":    40,
	"Negotiation": 70,
	"Won":         100,
	"Lost":        0,
}

const dealSelect = "id, name, organization_id, contact_id, stage, value_cents, probability, position, close_date, created_at"

func validateDate(field, s string) error {
	if s == "" {
		return nil
	}
	if _, err := time.Parse("2006-01-02", s); err != nil {
		return invalid("%s must be YYYY-MM-DD", field)
	}
	return nil
}

func scanDeal(s rowScanner) (Deal, error) {
	var dl Deal
	var orgID, contactID sql.NullInt64
	err := s.Scan(&dl.ID, &dl.Name, &orgID, &contactID, &dl.Stage, &dl.ValueCents, &dl.Probability, &dl.Position, &dl.CloseDate, &dl.CreatedAt)
	dl.OrganizationID = ptrID(orgID)
	dl.ContactID = ptrID(contactID)
	return dl, err
}

func getDeal(ctx context.Context, d *sql.DB, id int64) (Deal, error) {
	dl, err := scanDeal(d.QueryRowContext(ctx, `SELECT `+dealSelect+` FROM deals WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return dl, ErrNotFound
	}
	return dl, err
}

// ListDeals returns all deals. It never returns nil.
func ListDeals(ctx context.Context) ([]Deal, error) {
	d, err := database()
	if err != nil {
		return nil, err
	}
	rows, err := d.QueryContext(ctx, `SELECT `+dealSelect+` FROM deals ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Deal{}
	for rows.Next() {
		dl, err := scanDeal(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, dl)
	}
	return out, rows.Err()
}

// CreateDeal inserts a deal and returns it. valueCents must be non-negative.
// Probability is derived from the stage.
func CreateDeal(ctx context.Context, name string, orgID, contactID *int64, stage string, valueCents int64, closeDate string) (Deal, error) {
	if err := requireName("name", name); err != nil {
		return Deal{}, err
	}
	if err := validateStage(stage); err != nil {
		return Deal{}, err
	}
	if valueCents < 0 {
		return Deal{}, invalid("value_cents must be non-negative")
	}
	probability := stageProbability[stage]
	if err := validateDate("close_date", closeDate); err != nil {
		return Deal{}, err
	}
	d, err := database()
	if err != nil {
		return Deal{}, err
	}
	res, err := d.ExecContext(ctx,
		`INSERT INTO deals (name, organization_id, contact_id, stage, value_cents, probability, position, close_date, created_at, created_by, updated_by) VALUES (?, ?, ?, ?, ?, ?, 0, ?, ?, ?, ?)`,
		name, nullID(orgID), nullID(contactID), stage, valueCents, probability, closeDate, nowRFC3339(), actorFrom(ctx), actorFrom(ctx))
	if err != nil {
		return Deal{}, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return Deal{}, err
	}
	return getDeal(ctx, d, id)
}

// UpdateDeal updates the row with id and returns it.
func UpdateDeal(ctx context.Context, id int64, name string, orgID, contactID *int64, stage string, valueCents int64, probability int, closeDate string, position int) (Deal, error) {
	if err := requireName("name", name); err != nil {
		return Deal{}, err
	}
	if err := validateStage(stage); err != nil {
		return Deal{}, err
	}
	if valueCents < 0 {
		return Deal{}, invalid("value_cents must be non-negative")
	}
	if err := validateDate("close_date", closeDate); err != nil {
		return Deal{}, err
	}
	d, err := database()
	if err != nil {
		return Deal{}, err
	}
	// Stage-change rule: a changed stage resets probability to the stage default;
	// the caller's probability argument is ignored in that case.
	cur, err := getDeal(ctx, d, id)
	if err != nil {
		return Deal{}, err
	}
	if cur.Stage != stage {
		probability = stageProbability[stage]
	}
	if err := execOne(ctx,
		`UPDATE deals SET name = ?, organization_id = ?, contact_id = ?, stage = ?, value_cents = ?, probability = ?, close_date = ?, position = ?, updated_by = ? WHERE id = ?`,
		name, nullID(orgID), nullID(contactID), stage, valueCents, probability, closeDate, position, actorFrom(ctx), id); err != nil {
		return Deal{}, err
	}
	return getDeal(ctx, d, id)
}

// DeleteDeal removes the deal with the given id.
func DeleteDeal(ctx context.Context, id int64) error {
	return execOne(ctx, `DELETE FROM deals WHERE id = ?`, id)
}

const activitySelect = "id, type, description, happened_at, follow_up, done, contact_id, deal_id, created_at"

var activityTypes = map[string]bool{"note": true, "call": true, "email": true}

func scanActivity(s rowScanner) (Activity, error) {
	var a Activity
	var contactID, dealID sql.NullInt64
	err := s.Scan(&a.ID, &a.Type, &a.Description, &a.HappenedAt, &a.FollowUp, &a.Done, &contactID, &dealID, &a.CreatedAt)
	a.ContactID = ptrID(contactID)
	a.DealID = ptrID(dealID)
	return a, err
}

func getActivity(ctx context.Context, d *sql.DB, id int64) (Activity, error) {
	a, err := scanActivity(d.QueryRowContext(ctx, `SELECT `+activitySelect+` FROM activities WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return a, ErrNotFound
	}
	return a, err
}

// ListActivities returns activities, optionally filtered by contactID and/or dealID (nil = no filter).
// Results are ordered newest first by happened_at. It never returns nil.
func ListActivities(ctx context.Context, contactID, dealID *int64) ([]Activity, error) {
	d, err := database()
	if err != nil {
		return nil, err
	}
	q := `SELECT ` + activitySelect + ` FROM activities WHERE 1=1`
	var args []any
	if contactID != nil {
		q += ` AND contact_id = ?`
		args = append(args, *contactID)
	}
	if dealID != nil {
		q += ` AND deal_id = ?`
		args = append(args, *dealID)
	}
	rows, err := d.QueryContext(ctx, q+` ORDER BY happened_at DESC, id DESC`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Activity{}
	for rows.Next() {
		a, err := scanActivity(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// CreateActivity inserts an activity and returns it. typ must be call, email, meeting or task.
func CreateActivity(ctx context.Context, typ string, contactID, dealID *int64, description, happenedAt, followUp string) (Activity, error) {
	if !activityTypes[typ] {
		return Activity{}, invalid("type must be note, call or email")
	}
	if happenedAt == "" {
		happenedAt = nowRFC3339()
	}
	if err := validateDate("follow_up", followUp); err != nil {
		return Activity{}, err
	}
	d, err := database()
	if err != nil {
		return Activity{}, err
	}
	res, err := d.ExecContext(ctx,
		`INSERT INTO activities (type, description, happened_at, follow_up, done, contact_id, deal_id, created_at, created_by, updated_by) VALUES (?, ?, ?, ?, 0, ?, ?, ?, ?, ?)`,
		typ, description, happenedAt, followUp, nullID(contactID), nullID(dealID), nowRFC3339(), actorFrom(ctx), actorFrom(ctx))
	if err != nil {
		return Activity{}, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return Activity{}, err
	}
	return getActivity(ctx, d, id)
}

// UpdateActivity updates the row with id and returns it.
func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func UpdateActivity(ctx context.Context, id int64, typ, description, happenedAt, followUp string, done bool) (Activity, error) {
	if !activityTypes[typ] {
		return Activity{}, invalid("type must be note, call or email")
	}
	if err := validateDate("follow_up", followUp); err != nil {
		return Activity{}, err
	}
	if err := execOne(ctx,
		`UPDATE activities SET type = ?, description = ?, happened_at = ?, follow_up = ?, done = ?, updated_by = ? WHERE id = ?`,
		typ, description, happenedAt, followUp, boolInt(done), actorFrom(ctx), id); err != nil {
		return Activity{}, err
	}
	d, err := database()
	if err != nil {
		return Activity{}, err
	}
	return getActivity(ctx, d, id)
}

// DeleteActivity removes the activity with the given id.
func DeleteActivity(ctx context.Context, id int64) error {
	return execOne(ctx, `DELETE FROM activities WHERE id = ?`, id)
}
