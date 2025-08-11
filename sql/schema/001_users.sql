-- +goose Up
create table users(
    id varchar(36) primary key,
    created_at timestamp not null,
    updated_at timestamp not null,
    name text unique not null
);



-- +goose Down
drop table users;