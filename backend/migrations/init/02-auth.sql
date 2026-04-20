-- Миграция auth-service: пользователи и refresh-токены.
-- US 1.1 (регистрация), US 1.2 (вход), US 1.3 (восстановление пароля — скелет).
-- Применяется автоматически контейнером postgres при первом старте.

CREATE TABLE IF NOT EXISTS users (
    id             UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    email          CITEXT NOT NULL UNIQUE,
    password_hash  TEXT NOT NULL,
    full_name      TEXT NOT NULL DEFAULT '',
    phone          TEXT NOT NULL DEFAULT '',
    role           TEXT NOT NULL DEFAULT 'customer' CHECK (role IN ('customer', 'admin', 'warehouse')),
    oauth_provider TEXT NOT NULL DEFAULT '' CHECK (oauth_provider IN ('', 'google', 'vk')),
    oauth_sub      TEXT NOT NULL DEFAULT '',
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_users_oauth ON users(oauth_provider, oauth_sub)
    WHERE oauth_provider <> '';

CREATE TABLE IF NOT EXISTS refresh_tokens (
    id          UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash  TEXT NOT NULL UNIQUE,
    expires_at  TIMESTAMPTZ NOT NULL,
    revoked_at  TIMESTAMPTZ,
    user_agent  TEXT NOT NULL DEFAULT '',
    ip          TEXT NOT NULL DEFAULT '',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_refresh_tokens_user ON refresh_tokens(user_id);
CREATE INDEX IF NOT EXISTS idx_refresh_tokens_expires ON refresh_tokens(expires_at);

COMMENT ON TABLE users IS 'Пользователи системы (покупатели, админы, сотрудники склада)';
COMMENT ON TABLE refresh_tokens IS 'Refresh-токены с хешированным значением и TTL';
