# Contributing

## Workflow

1. **Задача** создаётся в Trello / GitHub Issues с идентификатором вида `MS-123`.
2. Разработчик создаёт ветку от `develop`:
   ```bash
   git checkout develop
   git pull
   git checkout -b feature/MS-123-add-fulltext-search
   ```
3. Работа ведётся в этой ветке. Коммиты — маленькие и атомарные.
4. По готовности — Pull Request в `develop`, минимум 1 approve от второго разработчика.
5. После стабилизации релиза — `release/vX.Y.0` от `develop`, мерж в `main` + тэг.
6. Hotfix — ветка от `main`, мерж обратно в `main` и `develop`.

## Ветки

| Ветка | Назначение |
|---|---|
| `main` | Стабильный прод-код, каждый коммит — релиз |
| `develop` | Интеграционная, будущий релиз |
| `feature/<ID>-<slug>` | Одна user story |
| `release/<version>` | Стабилизация релиза |
| `hotfix/<ID>-<slug>` | Срочная правка в прод |

## Коммиты (Conventional Commits 1.0)

Формат: `<type>(<scope>): <short description>`

**Типы:** `feat`, `fix`, `docs`, `style`, `refactor`, `test`, `chore`, `perf`, `ci`.

**Scope** — имя сервиса или модуля: `auth`, `catalog`, `cart`, `order`, `payment`, `review`, `notification`, `analytics`, `admin`, `mobile`, `ios`, `warehouse`, `infra`, `docs`.

Примеры:

```
feat(catalog): add fulltext search endpoint
fix(auth): reject expired refresh tokens
docs(api): clarify pagination params
chore(deps): bump gin to v1.10.0
ci: cache go modules between runs
```

Проверяется хуком `commitlint`.

## Стиль кода

| Стек | Линтер | Формат |
|---|---|---|
| Go | `golangci-lint run` | `gofmt -s` |
| Kotlin | `ktlint` | `ktlint --format` |
| TypeScript | `eslint` | `prettier --write` |

Перед коммитом — `make lint` (запускает все линтеры).

## Тесты

- Go: `go test ./...`, покрытие по критическим путям ≥ 70%.
- Kotlin: JUnit 5 + Mockk (shared), Espresso (Android UI).
- TypeScript: Vitest.

Запуск всех тестов: `make test`.

## Definition of Done

1. Код соответствует код-стайлу (`make lint` зелёный).
2. Добавлены/обновлены тесты; `make test` зелёный.
3. Код прошёл ревью второго разработчика.
4. CI-пайплайн зелёный.
5. Функциональность протестирована вручную.
6. Документация обновлена (при необходимости).
7. Изменения смержены в `develop`.
