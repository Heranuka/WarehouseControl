# WarehouseControl

WarehouseControl — сервис для управления складом, поддерживающий работу с товарами (создание, обновление, удаление) и историей их изменения.
Проект поддерживает ролевую модель доступа (Viewer, Dispatcher, Admin) и предоставляет удобный интерфейс для взаимодействия с системой.

## Возможности

- Авторизация и аутентификация по JWT (Register, Login, Refresh).
- Ролевая модель доступа к операциям (Viewer, Dispatcher, Admin).
- Просмотр списка товаров и профиля пользователя.
- Управление товарами: добавление, обновление, удаление (с доступом по ролям).
- Ведение истории изменений по каждому товару.
- Современный веб-интерфейс (React + Vite + TailwindCSS).

## Технологический стек

- Язык программирования: Go 1.25.
- Web-фреймворк: Ginext (поверх Gin).
- База данных: PostgreSQL 16.
- Драйвер БД: pgx.
- Миграции: Migrate.
- Логирование: Zerolog (через wbf).
- Контейнеризация: Docker, Docker Compose.
- Фронтенд: React 19, Vite, TailwindCSS 4.

## Структура проекта

```text
.
├── cmd                 # Точка входа в приложение (cmd/main)
├── configs             # Конфигурационные файлы
├── internal            # Внутренняя логика проекта
│   ├── config          # Загрузка конфигурации
│   ├── middleware      # Middleware (Auth, CORS и проверка ролей)
│   ├── models          # Доменные модели
│   ├── service         # Бизнес-логика
│   └── transport       # HTTP роутинг и хендлеры (auth, items, history)
├── migrations          # SQL-миграции
└── web                 # Фронтенд-приложение (React)
    ├── node_modules
    └── src
```

## Требования

- Docker.
- Docker Compose.
- Make.
- Go 1.25.
- Node.js и npm (для локальной разработки фронтенда).

## Установка и запуск

### Подготовка окружения

Перед запуском необходимо создать файл `.env` на основе примера:

```bash
cp .env.example .env
```
Заполните необходимые переменные (JWT секреты, доступы к БД) в созданном файле.

### Быстрый старт

```bash
make up
```
Фронтенд-приложение доступно по адресу http://localhost:3000 (Vite dev server, работающий внутри контейнера).
Бэкенд API доступен по адресу http://localhost:8080.

## Миграции

Миграции можно запускать через отдельный сервис `migrator`, сконфигурированный в docker-compose:

### Применить миграции

```bash
make migrate-up
```

### Откатить одну миграцию

```bash
make migrate-down
```

## Тестирование

### Запуск тестов

```bash
make test
```

## Форматирование и линтинг

### Форматирование Go-кода

```bash
make fmt
```

### Проверка линтером

```bash
make lint
```

## HTTP API

### Маршруты

#### Auth

| Method | Route             | Description                     |
|--------|-------------------|---------------------------------|
| POST   | `/user/register`  | Регистрация пользователя        |
| POST   | `/user/login`     | Авторизация пользователя        |
| POST   | `/user/refresh`   | Обновление токена               |

#### Viewer (требуется авторизация)

| Method | Route              | Description                     |
|--------|--------------------|---------------------------------|
| GET    | `/viewer/items`    | Получить список товаров         |
| GET    | `/viewer/profile`  | Просмотр профиля пользователя   |

#### Dispatcher (требуется роль Dispatcher или Admin)

| Method | Route                         | Description                       |
|--------|-------------------------------|-----------------------------------|
| POST   | `/dispatcher/items/create`    | Создать новый товар               |
| PUT    | `/dispatcher/items/update/:id`| Обновить информацию о товаре      |
| DELETE | `/dispatcher/items/delete/:id`| Удалить товар                     |
| GET    | `/dispatcher/items/history/:id`| Просмотр истории изменения товара |

#### Admin (требуется роль Admin)

| Method | Route                    | Description                       |
|--------|--------------------------|-----------------------------------|
| GET    | `/admin/items`           | Получить список всех товаров      |
| POST   | `/admin/items/create`    | Создать новый товар               |
| PUT    | `/admin/items/update/:id`| Обновить информацию о товаре      |
| DELETE | `/admin/items/delete/:id`| Удалить товар                     |
| GET    | `/admin/items/history/:id`| Просмотр истории изменения товара |

## Примеры запросов

### Авторизация пользователя

```bash
curl -X POST http://localhost:8080/user/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "admin",
    "password": "password123"
  }'
```

### Получение списка товаров (Viewer)

```bash
curl -X GET http://localhost:8080/viewer/items \
  -H "Authorization: Bearer <your_token>"
```

## Конфигурация

Конфигурация находится в папке `configs/`. Секретные данные задаются через `.env` файл. 

## Полезные команды

```bash
make help      # Список всех команд
make up        # Запуск проекта
make down      # Остановка проекта (с удалением volume)
make logs      # Просмотр логов
make restart   # Перезапуск сервиса
```
