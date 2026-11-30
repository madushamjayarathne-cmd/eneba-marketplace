CREATE TABLE digital_keys (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    offer_id      UUID NOT NULL REFERENCES offers (id) ON DELETE CASCADE,
    ciphertext    BYTEA NOT NULL,
    nonce         BYTEA NOT NULL CHECK (octet_length(nonce) = 12),
    status        TEXT NOT NULL DEFAULT 'available' CHECK (status IN ('available', 'reserved', 'sold')),
    order_item_id UUID REFERENCES order_items (id),
    allocated_at  TIMESTAMPTZ,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT digital_keys_allocation_state CHECK (
        (status = 'available' AND order_item_id IS NULL AND allocated_at IS NULL)
        OR (status IN ('reserved', 'sold') AND order_item_id IS NOT NULL AND allocated_at IS NOT NULL)
    )
);

CREATE INDEX digital_keys_available_offer_idx ON digital_keys (offer_id) WHERE status = 'available';

CREATE TABLE homepage_blocks (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    key        TEXT NOT NULL UNIQUE CHECK (key ~ '^[a-z0-9_]{1,64}$'),
    type       TEXT NOT NULL CHECK (type IN ('banner', 'product_row')),
    title      TEXT NOT NULL DEFAULT '',
    position   INT NOT NULL,
    is_enabled BOOLEAN NOT NULL DEFAULT true,
    config     JSONB NOT NULL DEFAULT '{}'::jsonb
);

CREATE TABLE homepage_block_items (
    block_id         UUID NOT NULL REFERENCES homepage_blocks (id) ON DELETE CASCADE,
    position         INT NOT NULL CHECK (position >= 1),
    product_id       UUID REFERENCES products (id) ON DELETE CASCADE,
    banner_title     TEXT,
    banner_image_url TEXT,
    banner_link      TEXT,
    PRIMARY KEY (block_id, position)
);
