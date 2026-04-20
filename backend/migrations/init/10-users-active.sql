-- 10-users-active.sql — флаг блокировки пользователя (US 2.3).
-- Существующие пользователи получают is_active = TRUE по умолчанию.
ALTER TABLE users
    ADD COLUMN IF NOT EXISTS is_active BOOLEAN NOT NULL DEFAULT TRUE;

CREATE INDEX IF NOT EXISTS idx_users_is_active ON users (is_active) WHERE is_active = FALSE;
