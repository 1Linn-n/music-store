-- Reviews (отзывы на товар) — US 1.9.
-- Отзыв оставляет только тот, кто получил товар (order.status='delivered').
-- Один отзыв на товар от пользователя (UNIQUE).
-- Модерация: флаг hidden выставляется админом, скрытые не участвуют в rating.

ALTER TABLE products
    ADD COLUMN IF NOT EXISTS rating        NUMERIC(2,1) NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS reviews_count INT          NOT NULL DEFAULT 0;

CREATE TABLE IF NOT EXISTS reviews (
    id         UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    product_id UUID NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    user_id    UUID NOT NULL REFERENCES users(id)    ON DELETE CASCADE,
    rating     INT  NOT NULL CHECK (rating BETWEEN 1 AND 5),
    text       TEXT NOT NULL DEFAULT '',
    photo_urls TEXT[] NOT NULL DEFAULT '{}',
    hidden     BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (product_id, user_id)
);

CREATE INDEX IF NOT EXISTS reviews_product_idx ON reviews(product_id, created_at DESC);
CREATE INDEX IF NOT EXISTS reviews_user_idx    ON reviews(user_id);

DROP TRIGGER IF EXISTS reviews_updated_at ON reviews;
CREATE TRIGGER reviews_updated_at
BEFORE UPDATE ON reviews
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- Пересчёт products.rating/reviews_count на основе видимых отзывов.
CREATE OR REPLACE FUNCTION refresh_product_rating(p_product UUID)
RETURNS VOID AS $$
BEGIN
    UPDATE products p SET
        rating = COALESCE((
            SELECT ROUND(AVG(r.rating)::numeric, 1)
            FROM reviews r
            WHERE r.product_id = p_product AND r.hidden = FALSE
        ), 0),
        reviews_count = (
            SELECT COUNT(*) FROM reviews r
            WHERE r.product_id = p_product AND r.hidden = FALSE
        )
    WHERE p.id = p_product;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION reviews_rating_recalc()
RETURNS TRIGGER AS $$
BEGIN
    IF TG_OP = 'DELETE' THEN
        PERFORM refresh_product_rating(OLD.product_id);
        RETURN OLD;
    ELSIF TG_OP = 'UPDATE' AND OLD.product_id <> NEW.product_id THEN
        PERFORM refresh_product_rating(OLD.product_id);
        PERFORM refresh_product_rating(NEW.product_id);
        RETURN NEW;
    ELSE
        PERFORM refresh_product_rating(NEW.product_id);
        RETURN NEW;
    END IF;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS reviews_recalc_trg ON reviews;
CREATE TRIGGER reviews_recalc_trg
AFTER INSERT OR UPDATE OR DELETE ON reviews
FOR EACH ROW EXECUTE FUNCTION reviews_rating_recalc();

COMMENT ON TABLE reviews IS 'Отзывы покупателей на товары (US 1.9)';
