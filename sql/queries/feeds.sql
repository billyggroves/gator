-- name: CreateFeed :one
INSERT INTO feeds (id, created_at, updated_at, name, url, user_id, last_fetched_at)
VALUES (
    $1,
    $2,
    $3,
    $4,
    $5,
    $6,
    $7
)
RETURNING *;

-- name: GetFeed :one
SELECT *
FROM feeds
WHERE url = $1;

-- name: GetFeeds :many
SELECT a.name AS feed, a.url AS link, b.name AS user
FROM feeds as a
LEFT JOIN users as b
ON a.user_id = b.id; 

-- name: MarkFeedFetched :exec
UPDATE feeds
SET last_fetched_at = now(),
         updated_at = now()
WHERE id = $1;

-- name: GetNextFeedToFetch :one
SELECT *
FROM feeds
ORDER BY last_fetched_at ASC NULLS FIRST
LIMIT 1;