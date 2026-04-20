-- Payments — платежи. Интеграция с YooKassa (на учебный период — mock-сервис).
-- US 1.9: оплата заказа.

CREATE TABLE IF NOT EXISTS payments (
    id          UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    order_id    UUID NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    provider    TEXT NOT NULL DEFAULT 'yookassa'
                CHECK (provider IN ('yookassa','stub')),
    external_id TEXT NOT NULL DEFAULT '',
    status      TEXT NOT NULL DEFAULT 'pending'
                CHECK (status IN ('pending','succeeded','cancelled','failed')),
    amount      NUMERIC(12,2) NOT NULL CHECK (amount >= 0),
    currency    TEXT NOT NULL DEFAULT 'RUB',
    confirm_url TEXT NOT NULL DEFAULT '',
    raw         JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    paid_at     TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_payments_order     ON payments(order_id);
CREATE INDEX IF NOT EXISTS idx_payments_external  ON payments(provider, external_id);
CREATE INDEX IF NOT EXISTS idx_payments_status    ON payments(status);

DROP TRIGGER IF EXISTS payments_updated_at ON payments;
CREATE TRIGGER payments_updated_at
BEFORE UPDATE ON payments
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

COMMENT ON TABLE payments IS 'Платежи (интеграция с YooKassa; учебный mock)';
