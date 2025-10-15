-- name: CreateUser :one
insert into users(id,hashed_password,created_at,updated_at,email)
values (
    $1,
    $2,
    $3,
    $4,
    $5
)
returning *;

-- name: DeleteUSers :exec
delete from users;

-- name: GetUserFromEmail :one
select * from users where email = $1;

-- name: GetUserFromID :one
select * from users where id = $1;

-- name: ChangeUserEmailPassword :one
update users
set email = $1, hashed_password = $2, updated_at = $3
where id = $4
returning *;

-- name: UpgradeUserToChirpyRed :exec
update users
set is_chirpy_red = true, updated_at = $2
where id = $1;