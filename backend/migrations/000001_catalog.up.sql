CREATE EXTENSION IF NOT EXISTS pg_trgm;

CREATE TABLE platforms (
    id    SMALLSERIAL PRIMARY KEY,
    code  TEXT NOT NULL UNIQUE,
    name  TEXT NOT NULL
);

CREATE TABLE regions (
    id    SMALLSERIAL PRIMARY KEY,
    code  TEXT NOT NULL UNIQUE,
    name  TEXT NOT NULL
);

CREATE TABLE sellers (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name       TEXT NOT NULL UNIQUE,
    rating_bp  INT CHECK (rating_bp IS NULL OR rating_bp BETWEEN 0 AND 10000),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE products (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    slug             TEXT NOT NULL UNIQUE,
    name             TEXT NOT NULL,
    description      TEXT NOT NULL DEFAULT '',
    kind             TEXT NOT NULL CHECK (kind IN ('game', 'gift_card', 'subscription')),
    platform_id      SMALLINT REFERENCES platforms (id),
    region_id        SMALLINT REFERENCES regions (id),
    image_url        TEXT,
    msrp_cents       BIGINT CHECK (msrp_cents IS NULL OR msrp_cents >= 0),
    popularity_score INT NOT NULL DEFAULT 0,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX products_name_trgm_idx ON products USING GIN (name gin_trgm_ops);
CREATE INDEX products_platform_region_idx ON products (platform_id, region_id);

CREATE TABLE offers (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    product_id   UUID NOT NULL REFERENCES products (id) ON DELETE CASCADE,
    seller_id    UUID NOT NULL REFERENCES sellers (id),
    price_cents  BIGINT NOT NULL CHECK (price_cents >= 0),
    currency     CHAR(3) NOT NULL,
    is_active    BOOLEAN NOT NULL DEFAULT true,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT offers_product_seller_key UNIQUE (product_id, seller_id)
);

CREATE INDEX offers_active_price_idx ON offers (product_id, price_cents) WHERE is_active;
