-- Базовая инициализация БД musicstore.
-- Применяется автоматически контейнером postgres при первом старте
-- (смонтировано в /docker-entrypoint-initdb.d).
--
-- Таблицы бизнес-модели (users, products, orders и т.д.) создаются
-- полноценными миграциями в этапах 1-3 через tool goose / migrate.

CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pg_trgm";
CREATE EXTENSION IF NOT EXISTS "citext";

-- Таблица истории миграций (используется инструментом миграций)
CREATE TABLE IF NOT EXISTS schema_migrations (
    version BIGINT PRIMARY KEY,
    dirty   BOOLEAN NOT NULL DEFAULT FALSE,
    applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

COMMENT ON DATABASE musicstore IS 'MusicStore — интернет-магазин музыкальных инструментов';
