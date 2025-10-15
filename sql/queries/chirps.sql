-- name: CreateChirp :one
insert into chirps(id,created_at,updated_at,body,user_id)
values (
    $1,
    $2,
    $3,
    $4,
    $5
)
returning *;

-- name: DeleteChirps :exec
delete from chirps;

-- name: GetAllChirps :many
select * from chirps order by created_at asc;

-- name: GetAllChirpsByAuthorID :many
select * from chirps where user_id = $1 order by created_at asc;

-- name: GetChirpByID :one
select * from chirps where id = $1;

-- name: DeleteChirpByID :exec
delete from chirps where id = $1;