-- Written in the same transaction as the change it announces (ARC-3).
-- name: InsertOutboxEvent :exec
INSERT INTO outbox (event_id, type, user_id, payload, created_at, published_at)
VALUES (?, ?, ?, ?, ?, NULL);

-- Oldest first: the relay publishes in write order (DBD-7).
-- name: ListUnpublishedOutbox :many
SELECT * FROM outbox WHERE published_at IS NULL ORDER BY id LIMIT ?;

-- name: MarkOutboxPublished :exec
UPDATE outbox SET published_at = ? WHERE id = ? AND published_at IS NULL;

-- Published rows are kept 7 days, then deleted (DBD-6).
-- name: DeletePublishedOutboxBefore :execrows
DELETE FROM outbox WHERE published_at IS NOT NULL AND published_at < ?;
