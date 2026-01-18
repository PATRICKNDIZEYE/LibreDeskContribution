package models

import "time"

// Organization represents an organization tenant.
type Organization struct {
	ID        int       `db:"id" json:"id"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
	UpdatedAt time.Time `db:"updated_at" json:"updated_at"`
	Name      string    `db:"name" json:"name"`
	Slug      string    `db:"slug" json:"slug"`
}
