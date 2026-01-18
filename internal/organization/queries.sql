-- name: get-all-organizations
SELECT id, created_at, updated_at, "name", slug
FROM organizations
ORDER BY id;

-- name: get-organization
SELECT id, created_at, updated_at, "name", slug
FROM organizations
WHERE id = $1;

-- name: insert-organization
INSERT INTO organizations ("name", slug, settings)
VALUES ($1, $2, '{}'::jsonb)
RETURNING id, created_at, updated_at, "name", slug;

-- name: update-organization
UPDATE organizations
SET "name" = $2, slug = $3, updated_at = NOW()
WHERE id = $1
RETURNING id, created_at, updated_at, "name", slug;
