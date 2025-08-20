CREATE TABLE IF NOT EXISTS users
(
    id            serial PRIMARY KEY,
    email         varchar(100) UNIQUE NOT NULL,
    password_hash varchar(512)        NOT NULL,
    created_at    date                NOT NULL
);

DO $$
    BEGIN
        IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'statuses') THEN
            CREATE TYPE statuses AS ENUM ('todo', 'in_progress', 'done');
        END IF;
    END
$$;

CREATE TABLE IF NOT EXISTS tasks
(
    id          serial PRIMARY KEY,
    user_id     integer                  NOT NULL,
    title       varchar(50)              NOT NULL,
    description varchar(250),
    status      statuses                 NOT NULL,
    created_at  timestamp with time zone NOT NULL DEFAULT now(),
    updated_at  timestamp with time zone NOT NULL DEFAULT now(),
    FOREIGN KEY (user_id) REFERENCES users (id)
);