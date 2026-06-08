-- +goose Up
-- +goose StatementBegin

create table IF NOT EXISTS users (
    id int primary key,
    login text not null,
    password text not null
);

create table IF NOT EXISTS drinks (
     id int primary key,
     name text not null,
    type text,
    country text
);

create table IF NOT EXISTS ratings (
   id int primary key,
    id_user int references users(id) on delete cascade,
    id_drinks int references drinks(id) on delete cascade,
   rating float
);

create table IF NOT EXISTS similarities (
    id_drink1 int references drinks(id) on delete cascade,
    id_drink2 int references drinks(id) on delete cascade,
    score double precision
);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
drop table if exists similarities;
drop table if exists ratings;
drop table if exists drinks;
drop table if exists users;
-- +goose StatementEnd

