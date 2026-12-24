-- Regenerating codes deletes the old set first (AC-2), in the same transaction.
-- name: DeleteRecoveryCodes :exec
DELETE FROM recovery_codes WHERE user_id = ?;

-- name: InsertRecoveryCode :exec
INSERT INTO recovery_codes (id, user_id, set_id, code_hash, used_at, created_at)
VALUES (?, ?, ?, ?, NULL, ?);

-- name: ListUnusedRecoveryCodes :many
SELECT * FROM recovery_codes WHERE user_id = ? AND used_at IS NULL ORDER BY id;

-- MarkRecoveryCodeUsed only affects an unused code, so a code works at most once
-- even if two requests race (zero rows affected means already used).
-- name: MarkRecoveryCodeUsed :execrows
UPDATE recovery_codes SET used_at = ? WHERE id = ? AND used_at IS NULL;

-- name: CountUnusedRecoveryCodes :one
SELECT count(*) FROM recovery_codes WHERE user_id = ? AND used_at IS NULL;
