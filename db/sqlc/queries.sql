-- CreateUser: Insert a new user
-- name: CreateUser :one
INSERT INTO users (name, dob)
VALUES ($1, $2)
RETURNING id, name, dob;

-- GetUserByID: Get a user by ID
-- name: GetUserByID :one
SELECT id, name, dob
FROM users
WHERE id = $1;

-- ListUsers: Get all users
-- name: ListUsers :many
SELECT id, name, dob
FROM users
ORDER BY id;

-- UpdateUser: Update a user's name and dob
-- name: UpdateUser :one
UPDATE users
SET name = $1, dob = $2
WHERE id = $3
RETURNING id, name, dob;

-- DeleteUser: Delete a user by ID
-- name: DeleteUser :exec
DELETE FROM users
WHERE id = $1;
