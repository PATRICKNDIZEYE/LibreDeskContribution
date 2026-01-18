// Package organization handles organization management.
package organization

import (
	"context"
	"embed"

	"github.com/abhinavxd/libredesk/internal/dbutil"
	"github.com/abhinavxd/libredesk/internal/envelope"
	"github.com/abhinavxd/libredesk/internal/organization/models"
	"github.com/jmoiron/sqlx"
	"github.com/knadh/go-i18n"
	"github.com/zerodha/logf"
)

var (
	//go:embed queries.sql
	efs embed.FS
)

// Manager manages organizations.
type Manager struct {
	db   *sqlx.DB
	q    queries
	lo   *logf.Logger
	i18n *i18n.I18n
}

// Opts contains options for initializing the Manager.
type Opts struct {
	DB   *sqlx.DB
	Lo   *logf.Logger
	I18n *i18n.I18n
}

// queries contains prepared SQL queries.
type queries struct {
	GetAllOrganizations *sqlx.Stmt `query:"get-all-organizations"`
	GetOrganization     *sqlx.Stmt `query:"get-organization"`
	InsertOrganization  *sqlx.Stmt `query:"insert-organization"`
	UpdateOrganization  *sqlx.Stmt `query:"update-organization"`
}

// New creates and returns a new instance of the Manager.
func New(opts Opts) (*Manager, error) {
	var q queries
	if err := dbutil.ScanSQLFile("queries.sql", &q, opts.DB, efs); err != nil {
		return nil, err
	}
	return &Manager{
		db:   opts.DB,
		q:    q,
		lo:   opts.Lo,
		i18n: opts.I18n,
	}, nil
}

// GetAll retrieves all organizations.
func (m *Manager) GetAll() ([]models.Organization, error) {
	var orgs []models.Organization
	if err := m.q.GetAllOrganizations.Select(&orgs); err != nil {
		m.lo.Error("error fetching organizations", "error", err)
		return nil, envelope.NewError(envelope.GeneralError, m.i18n.Ts("globals.messages.errorFetching", "name", "{globals.terms.organization}"), nil)
	}
	return orgs, nil
}

// Get retrieves a single organization.
func (m *Manager) Get(id int) (models.Organization, error) {
	var org models.Organization
	if err := m.q.GetOrganization.Get(&org, id); err != nil {
		m.lo.Error("error fetching organization", "id", id, "error", err)
		return org, envelope.NewError(envelope.GeneralError, m.i18n.Ts("globals.messages.errorFetching", "name", "{globals.terms.organization}"), nil)
	}
	return org, nil
}

// CreateWithDefaults creates a new organization and seeds defaults from the default org.
func (m *Manager) CreateWithDefaults(name, slug string) (models.Organization, error) {
	tx, err := m.db.BeginTxx(context.Background(), nil)
	if err != nil {
		return models.Organization{}, err
	}
	defer tx.Rollback()

	var org models.Organization
	row := tx.QueryRowx(`
		INSERT INTO organizations ("name", slug, settings)
		VALUES ($1, $2, '{}'::jsonb)
		RETURNING id, created_at, updated_at, "name", slug
	`, name, slug)
	if err := row.StructScan(&org); err != nil {
		if dbutil.IsUniqueViolationError(err) {
			return org, envelope.NewError(envelope.ConflictError, m.i18n.Ts("globals.messages.errorAlreadyExists", "name", "{globals.terms.organization}"), nil)
		}
		m.lo.Error("error inserting organization", "error", err)
		return org, envelope.NewError(envelope.GeneralError, m.i18n.Ts("globals.messages.errorCreating", "name", "{globals.terms.organization}"), nil)
	}

	var defaultOrgID int
	if err := tx.Get(&defaultOrgID, `SELECT id FROM organizations WHERE slug = 'default' LIMIT 1`); err != nil {
		m.lo.Error("error fetching default organization", "error", err)
		return org, envelope.NewError(envelope.GeneralError, m.i18n.Ts("globals.messages.errorFetching", "name", "{globals.terms.organization}"), nil)
	}

	copyStatements := []struct {
		query string
	}{
		{
			query: `INSERT INTO settings (organization_id, "key", value)
				SELECT $1, "key", value FROM settings WHERE organization_id = $2
				ON CONFLICT (organization_id, "key") DO NOTHING`,
		},
		{
			query: `INSERT INTO roles (organization_id, permissions, "name", description)
				SELECT $1, permissions, "name", description FROM roles WHERE organization_id = $2
				ON CONFLICT (organization_id, "name") DO NOTHING`,
		},
		{
			query: `INSERT INTO conversation_statuses (organization_id, "name")
				SELECT $1, "name" FROM conversation_statuses WHERE organization_id = $2
				ON CONFLICT (organization_id, "name") DO NOTHING`,
		},
		{
			query: `INSERT INTO conversation_priorities (organization_id, "name")
				SELECT $1, "name" FROM conversation_priorities WHERE organization_id = $2
				ON CONFLICT (organization_id, "name") DO NOTHING`,
		},
		{
			query: `INSERT INTO templates (organization_id, type, body, is_default, "name", subject, is_builtin)
				SELECT $1, type, body, is_default, "name", subject, is_builtin
				FROM templates WHERE organization_id = $2
				ON CONFLICT DO NOTHING`,
		},
	}

	for _, stmt := range copyStatements {
		if _, err := tx.Exec(stmt.query, org.ID, defaultOrgID); err != nil {
			m.lo.Error("error copying default organization data", "error", err)
			return org, envelope.NewError(envelope.GeneralError, m.i18n.Ts("globals.messages.errorCreating", "name", "{globals.terms.organization}"), nil)
		}
	}

	if _, err := tx.Exec(`
		UPDATE settings
		SET value = to_jsonb($1::text)
		WHERE organization_id = $2 AND "key" = 'app.site_name'
	`, name, org.ID); err != nil {
		m.lo.Error("error setting organization site name", "error", err)
		return org, envelope.NewError(envelope.GeneralError, m.i18n.Ts("globals.messages.errorUpdating", "name", "{globals.terms.organization}"), nil)
	}

	if err := tx.Commit(); err != nil {
		return org, err
	}
	return org, nil
}

// Update updates an organization.
func (m *Manager) Update(id int, name, slug string) (models.Organization, error) {
	var org models.Organization
	if err := m.q.UpdateOrganization.Get(&org, id, name, slug); err != nil {
		if dbutil.IsUniqueViolationError(err) {
			return org, envelope.NewError(envelope.ConflictError, m.i18n.Ts("globals.messages.errorAlreadyExists", "name", "{globals.terms.organization}"), nil)
		}
		m.lo.Error("error updating organization", "error", err)
		return org, envelope.NewError(envelope.GeneralError, m.i18n.Ts("globals.messages.errorUpdating", "name", "{globals.terms.organization}"), nil)
	}
	return org, nil
}
