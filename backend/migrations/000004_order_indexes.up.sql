CREATE INDEX orders_user_created_idx ON orders (user_id, created_at DESC);
CREATE INDEX order_items_order_idx ON order_items (order_id);
