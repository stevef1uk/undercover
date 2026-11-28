package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

// DB is the package-level database handle, set by the entrypoint after InitSchema.
var DB *sql.DB

// ErrNotFound is returned when a requested row does not exist.
var ErrNotFound = errors.New("not found")

// ErrInvalid is returned when input fails validation.
var ErrInvalid = errors.New("invalid input")

var contactStatuses = map[string]bool{"lead": true, "qualified": true, "customer": true}

const (
	orgCols      = "id, name, website, industry, notes, created_at"
	contactCols  = "id, name, email, phone, job_title, organization_id, status, created_at"
	dealCols     = "id, name, organization_id, contact_id, stage, amount_cents, close_date, created_at"
	activityCols = "id, type, subject, notes, due_date, contact_id, deal_id, organization_id, created_at"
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

func nowRFC3339() string {
	return time.Now().UTC().Format(time.RFC3339)
}

func invalid(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrInvalid, fmt.Sprintf(format, args...))
}

func validDate(field, s string) error {
	if s == "" {
		return nil
	}
	if _, err := time.Parse("2006-01-02", s); err != nil {
		return invalid("%s must be YYYY-MM-DD", field)
	}
	return nil
}

func notFoundIfNoRows(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	return err
}

func checkAffected(res sql.Result) error {
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func toNullInt(p *int64) sql.NullInt64 {
	if p == nil {
		return sql.NullInt64{}
	}
	return sql.NullInt64{Int64: *p, Valid: true}
}

func fromNullInt(n sql.NullInt64) *int64 {
	if !n.Valid {
		return nil
	}
	v := n.Int64
	return &v
}

// ---- Organizations ----

func scanOrganization(s rowScanner) (Organization, error) {
	var o Organization
	err := s.Scan(&o.ID, &o.Name, &o.Website, &o.Industry, &o.Notes, &o.CreatedAt)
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
		return nil, fmt.Errorf("list organizations: %w", err)
	}
	defer rows.Close()
	out := []Organization{}
	for rows.Next() {
		o, err := scanOrganization(rows)
		if err != nil {
			return nil, fmt.Errorf("scan organization: %w", err)
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

// CreateOrganization inserts an organization and returns it with ID and CreatedAt set.
func CreateOrganization(ctx context.Context, o Organization) (Organization, error) {
	if strings.TrimSpace(o.Name) == "" {
		return Organization{}, invalid("name is required")
	}
	d, err := database()
	if err != nil {
		return Organization{}, err
	}
	o.CreatedAt = nowRFC3339()
	res, err := d.ExecContext(ctx,
		`INSERT INTO organizations (name, website, industry, notes, created_at) VALUES (?, ?, ?, ?, ?)`,
		o.Name, o.Website, o.Industry, o.Notes, o.CreatedAt)
	if err != nil {
		return Organization{}, fmt.Errorf("create organization: %w", err)
	}
	if o.ID, err = res.LastInsertId(); err != nil {
		return Organization{}, fmt.Errorf("create organization: %w", err)
	}
	return o, nil
}

// UpdateOrganization updates the mutable fields of the row with o.ID.
func UpdateOrganization(ctx context.Context, o Organization) error {
	if strings.TrimSpace(o.Name) == "" {
		return invalid("name is required")
	}
	d, err := database()
	if err != nil {
		return err
	}
	res, err := d.ExecContext(ctx,
		`UPDATE organizations SET name = ?, website = ?, industry = ?, notes = ? WHERE id = ?`,
		o.Name, o.Website, o.Industry, o.Notes, o.ID)
	if err != nil {
		return fmt.Errorf("update organization: %w", err)
	}
	return checkAffected(res)
}

// DeleteOrganization removes the organization with the given id.
func DeleteOrganization(ctx context.Context, id int64) error {
	d, err := database()
	if err != nil {
		return err
	}
	res, err := d.ExecContext(ctx, `DELETE FROM organizations WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete organization: %w", err)
	}
	return checkAffected(res)
}

// ---- Contacts ----

func scanContact(s rowScanner) (Contact, error) {
	var c Contact
	var orgID sql.NullInt64
	err := s.Scan(&c.ID, &c.Name, &c.Email, &c.Phone, &c.JobTitle, &orgID, &c.Status, &c.CreatedAt)
	c.OrganizationID = fromNullInt(orgID)
	return c, err
}

func validateContact(c *Contact) error {
	if strings.TrimSpace(c.Name) == "" {
		return invalid("name is required")
	}
	if c.Status == "" {
		c.Status = "lead"
	}
	if !contactStatuses[c.Status] {
		return invalid("status must be lead, qualified or customer")
	}
	return nil
}

// ListContacts returns all contacts. It never returns nil.
func ListContacts(ctx context.Context) ([]Contact, error) {
	d, err := database()
	if err != nil {
		return nil, err
	}
	rows, err := d.QueryContext(ctx, `SELECT `+contactCols+` FROM contacts ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("list contacts: %w", err)
	}
	defer rows.Close()
	out := []Contact{}
	for rows.Next() {
		c, err := scanContact(rows)
		if err != nil {
			return nil, fmt.Errorf("scan contact: %w", err)
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// CreateContact inserts a contact and returns it with
