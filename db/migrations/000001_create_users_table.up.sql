create extension if not exists "pgcrypto";

create table
    users (
        id uuid primary key default gen_random_uuid(),
        name varchar(150) not null,
        email varchar(255) unique not null,
        password varchar(255) not null,
        address varchar(255) not null,
        role varchar(7) null default 'user',
        created_at timestamp not null default current_timestamp,
        updated_at timestamp null default current_timestamp,
        deleted_at timestamp null default current_timestamp
    )