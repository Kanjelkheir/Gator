-- name: CreateUser :one
insert into users (id, created_at, updated_at, name)
values (
    $1,
    $2,
    $3,
    $4
)
returning *;

-- name: GetUser :one
select * from users where name = $1;

-- name: Reset :exec
delete from users;

-- name: GetUsers :many
select name from users;

-- name: CreateFeed :one
insert into feeds (id, created_at, uploaded_at, name, url, user_id)
values (
    $1,
    $2,
    $3,
    $4,
    $5,
    $6
)
returning *;

-- name: GetFeeds :many
select feeds.id, feeds.name, feeds.url, users.name from feeds left join users on feeds.user_id = users.id;

-- name: CreateFeedFollow :one
with inserted_feed_follow as (insert into feed_follows (created_at, updated_at, user_id, feed_id)
values (
    $1,
    $2,
    $3,
    $4
) returning *)
select  inserted_feed_follow.*,
feeds.name as feed_name,
users.name as user_name,
users.name as user_name
from inserted_feed_follow
inner join feeds on inserted_feed_follow.feed_id = feeds.id
inner join users on inserted_feed_follow.user_id = users.id;

-- name: GetFeedsByUrl :one 
select * from feeds where url = $1;

-- name: GetFeedFollowsForUser :many
SELECT feeds.url, feeds.name, users.name AS user_name
FROM users
INNER JOIN feeds ON users.id = feeds.user_id
where users.id = $1;

-- name: GetFeedFollow :one
SELECT * FROM feed_follows WHERE user_id = $1 AND feed_id = $2;
