CREATE TABLE roles (
    id bigserial PRIMARY KEY,
    name TEXT UNIQUE NOT NULL
);

INSERT INTO roles (name)
VALUES ('admin'), ('tutor'), ('student'), ('teacher');