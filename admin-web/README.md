# Admin Web

Веб-панель администратора MusicStore: React 18 + TypeScript + Vite.

## Стек

- **React 18** + **React Router 6** — UI и навигация
- **TanStack Query** — data-fetching, кэш, повторные запросы
- **axios** — HTTP-клиент
- **Zustand** — состояние (сессия, фильтры)
- **Recharts** — графики на странице статистики (этап 4)

## Локальный запуск

```bash
# через docker-compose (вместе с backend)
make up
# admin-web на http://localhost:3000

# отдельно, для dev-сборки с HMR
cd admin-web
npm install
npm run dev     # http://localhost:5173
```

## Структура

```
src/
├── api/         # axios-клиент, типы DTO
├── pages/       # страницы: Dashboard, Products, Orders, Users, Reviews, Stats
├── components/  # переиспользуемые компоненты
├── hooks/       # кастомные хуки
├── stores/      # zustand-сторы
└── test/        # setup для vitest
```

## Скрипты

```bash
npm run dev       # dev-сервер
npm run build     # прод-сборка
npm run lint      # eslint
npm run format    # prettier
npm test          # vitest
npm run docs      # TypeDoc
```
