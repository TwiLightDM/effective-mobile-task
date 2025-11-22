create table users(
    id uuid primary key,
    login varchar(50) not null,
    password varchar(50) not null
);