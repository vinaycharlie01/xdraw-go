-- +goose Up
CREATE TABLE blobs (
    key        text PRIMARY KEY,
    data       bytea NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

-- it is encrypted, so trying to compress it is a waste of time
ALTER TABLE blobs ALTER COLUMN data SET STORAGE EXTERNAL;

-- +goose Down
DROP TABLE blobs;
