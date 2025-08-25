-- +migrate Up
CREATE TABLE tests (
                       id SERIAL PRIMARY KEY,
                       title TEXT NOT NULL UNIQUE,
                       description TEXT,
                       score INTEGER NOT NULL CHECK (score >= 0 AND score <= 100),
                       active BOOLEAN NOT NULL DEFAULT true,
                       created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
                       updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
                       deleted_at TIMESTAMP
);
