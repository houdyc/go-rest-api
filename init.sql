create schema if not exists core;

create table if not exists core.account
(
    id          serial      primary key,
    username    varchar     not null,
    email       varchar     not null,
    phone       varchar     not null,
    password    varchar     not null,
    is_active   boolean     default true,
    created_at  timestamptz default (now() AT TIME ZONE 'Europe/Moscow'::text)              not null,
    updated_at  timestamptz default (now() AT TIME ZONE 'Europe/Moscow'::text)              not null
);

create table if not exists core.role
(
    id          serial      primary key,
    name        varchar     not null,
    is_active   boolean     default true,
    created_at  timestamptz default (now() AT TIME ZONE 'Europe/Moscow'::text)              not null,
    updated_at  timestamptz default (now() AT TIME ZONE 'Europe/Moscow'::text)              not null
);

create table if not exists core.user_role
(
    role_id     integer     references core.role(id),
    user_id     integer     references core.account(id),
    created_at  timestamptz default (now() AT TIME ZONE 'Europe/Moscow'::text)              not null,
    updated_at  timestamptz default (now() AT TIME ZONE 'Europe/Moscow'::text)              not null,
    PRIMARY KEY (user_id, role_id)
);

create table if not exists core.role_permission
(
    id          serial      primary key,
    role_id     integer     references core.role(id),
    mask        bigint      default 0,
    service_id  varchar     not null,
    created_at  timestamptz default (now() AT TIME ZONE 'Europe/Moscow'::text)              not null,
    updated_at  timestamptz default (now() AT TIME ZONE 'Europe/Moscow'::text)              not null,
    UNIQUE (role_id, service_id)
);

create table if not exists core.user_permission
(
    id          serial      primary key,
    user_id     integer     references core.account(id),
    exception   bigint      default 0,
    exclusion   bigint      default 0,
    service_id  varchar     not null,
    created_at  timestamptz default (now() AT TIME ZONE 'Europe/Moscow'::text)              not null,
    updated_at  timestamptz default (now() AT TIME ZONE 'Europe/Moscow'::text)              not null
);