-- +goose Up
create table if not exists cats (
    id               uuid primary key,
    name             varchar(255) not null,
    years_experience int not null,
    breed            varchar(100) not null,
    salary           float not null
);

-- +goose Down
drop table if exists cats;
