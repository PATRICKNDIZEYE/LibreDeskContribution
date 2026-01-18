package migrations

import (
	"github.com/jmoiron/sqlx"
	"github.com/knadh/koanf/v2"
	"github.com/knadh/stuffbin"
)

// V0_10_0 updates the database schema to v0.10.0.
// Adds multi-tenancy support with organizations and widget channel.
func V0_10_0(db *sqlx.DB, fs stuffbin.FileSystem, ko *koanf.Koanf) error {
	// Add 'widget' to channels enum if it doesn't exist
	_, err := db.Exec(`
		DO $$
		BEGIN
			IF NOT EXISTS (SELECT 1 FROM pg_enum WHERE enumlabel = 'widget' AND enumtypid = (SELECT oid FROM pg_type WHERE typname = 'channels')) THEN
				ALTER TYPE channels ADD VALUE 'widget';
			END IF;
		END$$;
	`)
	if err != nil {
		return err
	}

	// Create organizations table if it doesn't exist
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS organizations (
			id SERIAL PRIMARY KEY,
			created_at TIMESTAMPTZ DEFAULT NOW(),
			updated_at TIMESTAMPTZ DEFAULT NOW(),
			"name" TEXT NOT NULL,
			slug TEXT NOT NULL UNIQUE,
			settings JSONB DEFAULT '{}'::jsonb NOT NULL,
			CONSTRAINT constraint_organizations_on_name CHECK (length("name") <= 255),
			CONSTRAINT constraint_organizations_on_slug CHECK (length(slug) <= 255)
		);
		CREATE INDEX IF NOT EXISTS index_organizations_on_slug ON organizations(slug);
	`)
	if err != nil {
		return err
	}

	// Create default organization if organizations table is empty
	var defaultOrgID int
	err = db.Get(&defaultOrgID, `SELECT id FROM organizations LIMIT 1`)
	if err != nil {
		// No organization exists, create default one
		err = db.Get(&defaultOrgID, `
			INSERT INTO organizations ("name", slug, settings)
			VALUES ('Default Organization', 'default', '{}'::jsonb)
			RETURNING id
		`)
		if err != nil {
			return err
		}
	}

	// List of tables that need organization_id column
	tables := []struct {
		name            string
		nullable        bool
		uniqueIndexes   []string // Columns to include in unique indexes
		hasUniqueName   bool     // Whether name column should be unique per org
	}{
		{"sla_policies", false, nil, false},
		{"business_hours", false, nil, false},
		{"inboxes", false, nil, false},
		{"teams", false, []string{"name"}, true},
		{"roles", false, []string{"name"}, true},
		{"users", true, nil, false}, // nullable for system user
		{"conversation_statuses", false, []string{"name"}, true},
		{"conversation_priorities", false, []string{"name"}, true},
		{"conversations", false, []string{"reference_number"}, false},
		{"automation_rules", false, nil, false},
		{"macros", false, nil, false},
		{"oidc", false, nil, false},
		{"settings", false, []string{"key"}, true},
		{"tags", false, []string{"name"}, true},
		{"templates", false, []string{"is_default"}, false},
		{"views", false, nil, false},
		{"ai_providers", false, []string{"name"}, true},
		{"ai_prompts", false, []string{"key"}, true},
		{"custom_attribute_definitions", false, []string{"key", "applies_to"}, false},
		{"contact_notes", false, nil, false},
		{"activity_logs", false, nil, false},
		{"webhooks", false, nil, false},
		{"media", false, nil, false},
	}

	// Add organization_id column to each table
	for _, table := range tables {
		// Check if column already exists
		var exists bool
		err = db.Get(&exists, `
			SELECT EXISTS (
				SELECT 1 FROM information_schema.columns
				WHERE table_name = $1 AND column_name = 'organization_id'
			)
		`, table.name)
		if err != nil {
			return err
		}

		if !exists {
			nullableClause := "NOT NULL"
			if table.nullable {
				nullableClause = "NULL"
			}

			_, err = db.Exec(`
				ALTER TABLE ` + table.name + `
				ADD COLUMN organization_id INT ` + nullableClause + `
			`)
			if err != nil {
				return err
			}

			// Update existing rows with default organization_id
			_, err = db.Exec(`
				UPDATE ` + table.name + `
				SET organization_id = $1
				WHERE organization_id IS NULL
			`, defaultOrgID)
			if err != nil {
				return err
			}

			// Make NOT NULL if it wasn't nullable
			if !table.nullable {
				_, err = db.Exec(`
					ALTER TABLE ` + table.name + `
					ALTER COLUMN organization_id SET NOT NULL
				`)
				if err != nil {
					return err
				}
			}

			// Add foreign key constraint (check if it already exists)
			var fkExists bool
			err = db.Get(&fkExists, `
				SELECT EXISTS (
					SELECT 1 FROM pg_constraint
					WHERE conname = $1
				)
			`, table.name+"_organization_id_fkey")
			if err != nil {
				return err
			}

			if !fkExists {
				_, err = db.Exec(`
					ALTER TABLE ` + table.name + `
					ADD CONSTRAINT ` + table.name + `_organization_id_fkey
					FOREIGN KEY (organization_id) REFERENCES organizations(id)
					ON DELETE CASCADE ON UPDATE CASCADE
				`)
				if err != nil {
					return err
				}
			}

			// Add index
			_, err = db.Exec(`
				CREATE INDEX IF NOT EXISTS index_` + table.name + `_on_organization_id
				ON ` + table.name + `(organization_id)
			`)
			if err != nil {
				return err
			}
		}
	}

	// Update unique constraints that included single columns to include organization_id
	// Drop old unique constraints and create new ones with organization_id
	uniqueConstraints := []struct {
		table         string
		oldConstraint string
		columns       []string
		newConstraint string
	}{
		{"teams", "constraint_teams_on_name_unique", []string{"organization_id", "name"}, "constraint_teams_on_name_unique"},
		{"roles", "roles_name_key", []string{"organization_id", "name"}, "constraint_roles_on_name_unique"},
		{"conversation_statuses", "conversation_statuses_name_key", []string{"organization_id", "name"}, "constraint_conversation_statuses_on_name_unique"},
		{"conversation_priorities", "conversation_priorities_name_key", []string{"organization_id", "name"}, "constraint_conversation_priorities_on_name_unique"},
		{"settings", "settings_key_key", []string{"organization_id", "key"}, "settings_key_key"},
		{"tags", "tags_name_key", []string{"organization_id", "name"}, "constraint_tags_on_name_unique"},
		{"ai_providers", "ai_providers_name_key", []string{"organization_id", "name"}, "constraint_ai_providers_on_name_unique"},
		{"ai_prompts", "ai_prompts_key_key", []string{"organization_id", "key"}, "constraint_ai_prompts_on_key_unique"},
		{"custom_attribute_definitions", "constraint_custom_attribute_definitions_key_applies_to_unique", []string{"organization_id", "key", "applies_to"}, "constraint_custom_attribute_definitions_key_applies_to_unique"},
	}

	for _, uc := range uniqueConstraints {
		// Check if old constraint exists
		var constraintExists bool
		err = db.Get(&constraintExists, `
			SELECT EXISTS (
				SELECT 1 FROM pg_constraint
				WHERE conname = $1
			)
		`, uc.oldConstraint)
		if err != nil {
			return err
		}

		if constraintExists {
			// Drop old constraint
			_, err = db.Exec(`ALTER TABLE ` + uc.table + ` DROP CONSTRAINT IF EXISTS ` + uc.oldConstraint)
			if err != nil {
				return err
			}
		}

		// Check if new constraint already exists
		var newConstraintExists bool
		err = db.Get(&newConstraintExists, `
			SELECT EXISTS (
				SELECT 1 FROM pg_constraint
				WHERE conname = $1
			)
		`, uc.newConstraint)
		if err != nil {
			return err
		}

		if !newConstraintExists {
			// Create new constraint with organization_id
			columns := ""
			for i, col := range uc.columns {
				if i > 0 {
					columns += ", "
				}
				columns += `"` + col + `"`
			}

			_, err = db.Exec(`
				ALTER TABLE ` + uc.table + `
				ADD CONSTRAINT ` + uc.newConstraint + `
				UNIQUE (` + columns + `)
			`)
			if err != nil {
				return err
			}
		}
	}

	// Update users email unique index to include organization_id
	_, err = db.Exec(`
		DROP INDEX IF EXISTS index_unique_users_on_email_and_type_when_deleted_at_is_null;
		CREATE UNIQUE INDEX index_unique_users_on_email_and_type_when_deleted_at_is_null
		ON users (organization_id, email, type)
		WHERE deleted_at IS NULL;
	`)
	if err != nil {
		return err
	}

	// Update templates is_default unique index to include organization_id
	_, err = db.Exec(`
		DROP INDEX IF EXISTS index_unique_templates_on_is_default_when_is_default_is_true;
		CREATE UNIQUE INDEX index_unique_templates_on_is_default_when_is_default_is_true
		ON templates USING btree (organization_id, is_default)
		WHERE (is_default = true);
	`)
	if err != nil {
		return err
	}

	// Update ai_providers is_default unique index to include organization_id
	_, err = db.Exec(`
		DROP INDEX IF EXISTS index_unique_ai_providers_on_is_default_when_is_default_is_true;
		CREATE UNIQUE INDEX index_unique_ai_providers_on_is_default_when_is_default_is_true
		ON ai_providers USING btree (organization_id, is_default)
		WHERE (is_default = true);
	`)
	if err != nil {
		return err
	}

	// Update conversations reference_number unique constraint
	var convConstraintExists bool
	err = db.Get(&convConstraintExists, `
		SELECT EXISTS (
			SELECT 1 FROM pg_constraint
			WHERE conname = 'constraint_conversations_on_reference_number_unique'
		)
	`)
	if err != nil {
		return err
	}

	if !convConstraintExists {
		_, err = db.Exec(`
			ALTER TABLE conversations
			DROP CONSTRAINT IF EXISTS conversations_reference_number_key;
			ALTER TABLE conversations
			ADD CONSTRAINT constraint_conversations_on_reference_number_unique
			UNIQUE (organization_id, reference_number);
		`)
		if err != nil {
			return err
		}
	}

	return nil
}

