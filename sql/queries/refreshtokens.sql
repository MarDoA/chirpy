-- name: CreateRefreshToken :one
insert into refresh_tokens(token,created_at,updated_at,user_id,expires_at)
values($1,$2,$3,$4,$5)
returning *;

-- name: GetRefreshToken :one
select * from refresh_tokens 
where token = $1 
and expires_at > $2 
and revoked_at is null;

-- name: RevokeRefreshToken :exec
update refresh_tokens 
set revoked_at = $1, updated_at = $1
where token = $2;

-- name: GetUserFromRefreshToken :one
SELECT users.* FROM users
INNER JOIN refresh_tokens ON users.id = refresh_tokens.user_id
WHERE refresh_tokens.token = $1 and expires_at > $2 and revoked_at is null;
