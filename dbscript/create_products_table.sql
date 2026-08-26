CREATE EXTENSION IF NOT EXISTS "pgcrypto";

CREATE TABLE IF NOT EXISTS products (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name        VARCHAR(255)     NOT NULL,
    description TEXT,
    price       NUMERIC(12, 2)   NOT NULL CHECK (price >= 0),
    sale_price  NUMERIC(12, 2)   CHECK (sale_price >= 0),
    created_at  TIMESTAMPTZ      NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ      NOT NULL DEFAULT now()
);
