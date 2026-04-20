-- Orders (заказы) — оформление, статусы, позиции.
-- US 1.6: оформление заказа, US 1.7: история заказов, US 3.1: смена статуса на складе.

CREATE TABLE IF NOT EXISTS orders (
    id               UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id          UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    status           TEXT NOT NULL DEFAULT 'pending'
                     CHECK (status IN ('pending','paid','packed','shipped','delivered','cancelled')),
    total            NUMERIC(12,2) NOT NULL CHECK (total >= 0),
    currency         TEXT NOT NULL DEFAULT 'RUB',
    delivery_method  TEXT NOT NULL DEFAULT 'courier'
                     CHECK (delivery_method IN ('courier','pickup','post')),
    delivery_address JSONB NOT NULL DEFAULT '{}'::jsonb,
    customer_name    TEXT NOT NULL DEFAULT '',
    customer_phone   TEXT NOT NULL DEFAULT '',
    notes            TEXT NOT NULL DEFAULT '',
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_orders_user       ON orders(user_id);
CREATE INDEX IF NOT EXISTS idx_orders_status     ON orders(status);
CREATE INDEX IF NOT EXISTS idx_orders_created_at ON orders(created_at DESC);

-- Позиции заказа со снимком цены/названия (не должны меняться при редактировании товара).
CREATE TABLE IF NOT EXISTS order_items (
    id         UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    order_id   UUID NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    product_id UUID NOT NULL REFERENCES products(id) ON DELETE RESTRICT,
    sku        TEXT NOT NULL,
    name       TEXT NOT NULL,
    brand      TEXT NOT NULL DEFAULT '',
    price      NUMERIC(12,2) NOT NULL CHECK (price >= 0),
    qty        INT NOT NULL CHECK (qty > 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_order_items_order ON order_items(order_id);

-- История статусов — для аудита в админке.
CREATE TABLE IF NOT EXISTS order_status_log (
    id          BIGSERIAL PRIMARY KEY,
    order_id    UUID NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    from_status TEXT NOT NULL,
    to_status   TEXT NOT NULL,
    actor_id    UUID REFERENCES users(id) ON DELETE SET NULL,
    note        TEXT NOT NULL DEFAULT '',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_order_status_log_order ON order_status_log(order_id, created_at DESC);

DROP TRIGGER IF EXISTS orders_updated_at ON orders;
CREATE TRIGGER orders_updated_at
BEFORE UPDATE ON orders
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

COMMENT ON TABLE orders           IS 'Заказы покупателей';
COMMENT ON TABLE order_items      IS 'Позиции заказа со снимком цены и названия';
COMMENT ON TABLE order_status_log IS 'Журнал изменений статуса заказа';
