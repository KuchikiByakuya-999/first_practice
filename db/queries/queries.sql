-- name: GetAllSources :many
SELECT id, full_name, url, trust_level, is_blocked FROM media_sources;

-- name: FindSourceByID :one
SELECT id, full_name, url, trust_level, is_blocked FROM media_sources
WHERE id = $1;

-- name: CreateSource :one
INSERT INTO media_sources (full_name, url, trust_level, is_blocked)
VALUES ($1, $2, $3, false)
RETURNING *;

-- name: BlockSource :execrows
UPDATE media_sources SET is_blocked = true WHERE id = $1;

-- name: GetAllPublications :many
SELECT id, title, url, source_id, status FROM publications;

-- name: FindPublicationByID :one
SELECT id, title, url, source_id, status FROM publications
WHERE id = $1;

-- name: CreatePublication :one
INSERT INTO publications (title, url, source_id, status)
VALUES ($1, $2, $3, 'pending')
RETURNING *;

-- name: UpdatePublicationStatus :execrows
UPDATE publications SET status = $1 WHERE id = $2;

-- name: GetAllIncidents :many
SELECT id, category, descript, severity, publication_id FROM incidents;

-- name: FindIncidentByID :one
SELECT id, category, descript, severity, publication_id FROM incidents
WHERE id = $1;

-- name: CreateIncident :one
INSERT INTO incidents (category, descript, severity, publication_id)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: UpdateIncidentSeverity :execrows
UPDATE incidents SET severity = $1 WHERE id = $2;
