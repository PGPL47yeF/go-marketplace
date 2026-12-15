-- name: CreateUser :one
INSERT INTO users (email, password_hash)
VALUES (sqlc.arg(email), sqlc.arg(password_hash))
RETURNING id, email, password_hash, created_at;

-- name: GetUserByEmail :one
SELECT id, email, password_hash, created_at
FROM users
WHERE email = sqlc.arg(email);

-- name: GetUserByID :one
SELECT id, email, password_hash, created_at
FROM users
WHERE id = sqlc.arg(id);

-- name: CreateRefreshToken :exec
INSERT INTO refresh_tokens (user_id, token_hash, expires_at)
VALUES (sqlc.arg(user_id), sqlc.arg(token_hash), sqlc.arg(expires_at));

-- ConsumeRefreshToken атомарно удаляет токен: повторно использовать его нельзя (rotation).
-- name: ConsumeRefreshToken :one
DELETE FROM refresh_tokens
WHERE token_hash = sqlc.arg(token_hash)
RETURNING user_id, expires_at;

-- name: DeleteRefreshToken :exec
DELETE FROM refresh_tokens
WHERE token_hash = sqlc.arg(token_hash);
