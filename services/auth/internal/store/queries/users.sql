-- name: CreateUser :exec
INSERT INTO users (id, username, username_norm, display_name, time_zone, password_hash,
                   password_changed_at, version, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, 1, ?, ?);

-- name: GetUserByID :one
SELECT * FROM users WHERE id = ?;

-- name: GetUserByUsernameNorm :one
SELECT * FROM users WHERE username_norm = ?;

-- UpdateProfile succeeds only when the stored version matches (If-Match, API-2f);
-- zero rows affected means the user is gone or the version is stale.
-- name: UpdateProfile :execrows
UPDATE users
SET display_name = ?, time_zone = ?, version = version + 1, updated_at = ?
WHERE id = ? AND version = ?;

-- name: UpdatePassword :execrows
UPDATE users
SET password_hash = ?, password_changed_at = ?, updated_at = ?
WHERE id = ?;

-- name: DeleteUser :execrows
DELETE FROM users WHERE id = ?;
