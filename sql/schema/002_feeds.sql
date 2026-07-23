-- +goose Up
CREATE TABLE feeds (
    id UUID PRIMARY KEY,
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    name VARCHAR NOT NULL,
    url VARCHAR UNIQUE NOT NULL,
    user_id UUID NOT NULL,
    CONSTRAINT fk_feeds_users
        FOREIGN KEY (id)
        REFERENCES users (id)
        ON DELETE CASCADE
);
