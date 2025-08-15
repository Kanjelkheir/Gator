-- +goose Up
create table feed_follows (
    id serial primary key,
    created_at timestamp not null,
    updated_at timestamp not null,
    user_id varchar(36) not null,
    feed_id integer not null,
    constraint fk_user_id
    foreign key (user_id) references users(id) ON DELETE CASCADE,
    constraint fk_feed_id
    foreign key (feed_id) references feeds(id) ON DELETE CASCADE,
    unique(user_id, feed_id)
);

-- +goose Down
Drop table feed_follows;