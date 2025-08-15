-- name: ListUsers :many
SELECT id, username, email FROM users;

-- name: CreateUser :one
INSERT INTO users (username, email)
VALUES ($1, $2)
RETURNING id, username, email;

-- name: GetUser :one
SELECT id, username, email
FROM users
WHERE id = $1;

-- name: UpdateUser :exec
UPDATE users
SET username = $1, email = $2
WHERE id = $3;

-- name: DeleteUser :exec
DELETE FROM users WHERE id = $1;
