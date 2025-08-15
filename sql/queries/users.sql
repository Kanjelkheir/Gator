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
select feeds.url, feeds.name, users.name as user_name from users  
inner join feed_follows on users.id = feed_follows.user_id
inner join feeds on feed_follows.feed_id = feeds.id
where feed_follows.user_id = $1;


-- name: GetFeedFollow :one
SELECT * FROM feed_follows WHERE user_id = $1 AND feed_id = $2;


-- name: DeleteFeedFollow :exec
delete from feed_follows
where feed_follows.user_id = $2
and feed_follows.feed_id = (select id from feeds where url = $1);


-- name: MarkFeedFetched :exec
update feeds
set last_fetched_at = $1;

-- name: GetNextFeedToFetch :one
select * from feeds order by id desc limit 1;