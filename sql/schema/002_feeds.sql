-- +goose Up
create table feeds (
    id integer primary key,
    created_at timestamp not null,
    uploaded_at timestamp not null,
    name varchar(255) not null,
    url varchar unique,
    user_id varchar(36) not null
    references users (id)
    on delete cascade
);


-- +goose Down
drop table feeds;