# Лавка — маркетплейс на Go

Небольшой, но законченный маркетплейс: регистрация и вход по JWT, каталог с категориями, поиск и фильтры средствами PostgreSQL, фотографии товаров в MinIO, избранное, метрики и логи в Grafana.

- **Backend:** Go 1.26, chi, pgx v5 + sqlc, goose, minio-go, slog, Prometheus client
- **Хранилища:** PostgreSQL 16 (данные), MinIO (изображения). Официальный образ `minio/minio` удалён с Docker Hub, поэтому используется `pgsty/minio` — поддерживаемая сообществом сборка того же MinIO
- **Frontend:** React 19 + TypeScript + Vite, отдаётся через nginx. У товаров без фото — мемная иконка своей категории (разряженный телефон, одинокий носок, драма-фикус…), в пустых состояниях и на 404 — свои мемы. Все иллюстрации нарисованы в SVG прямо в коде (`frontend/src/memes.tsx`), внешних картинок нет
- **Наблюдаемость:** Prometheus, Grafana, Loki + Grafana Alloy
- **Тесты:** unit-тесты с моками mockery, интеграционные тесты на Testcontainers (настоящие PostgreSQL и MinIO), CI в GitHub Actions

## Быстрый старт

Нужен только Docker (Docker Desktop или Docker Engine с Compose v2).

```bash
git clone https://github.com/PGPL47yeF/go-marketplace.git && cd go-marketplace
docker compose up -d --build
```

Проверить, что всё поднялось и работает (нужны `curl` и `jq`; тот же скрипт гоняет CI):

```bash
bash scripts/smoke.sh
```

Через ~1 минуту всё готово:

| Что | Адрес |
| --- | --- |
| Сайт | http://localhost:3000 |
| REST API | http://localhost:8080/api |
| Swagger UI | http://localhost:8080/api/docs |
| Grafana (дашборд «Marketplace backend») | http://localhost:3001 (admin / admin) |
| Prometheus | http://localhost:9090 |
| Консоль MinIO | http://localhost:9001 (minioadmin / minioadmin) |

Миграции применяются автоматически при старте backend, категории создаются миграцией. Остановить: `docker compose down` (с удалением данных: `docker compose down -v`).

Настройки по умолчанию подходят для локального запуска. Чтобы их поменять, скопируйте `.env.example` в `.env`.

### Проверка основных сценариев через curl

```bash
# Регистрация (вход — то же самое на /api/auth/login)
curl -s -X POST localhost:8080/api/auth/register -H 'Content-Type: application/json' \
  -d '{"email":"me@example.com","password":"password123"}'
TOKEN=<access_token из ответа>

# Создать товар (цена в рублях)
curl -s -X POST localhost:8080/api/products -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{"title":"iPhone 15","description":"Как новый","price":79990,"category_id":1}'

# Загрузить фото
curl -s -X POST localhost:8080/api/products/1/images -H "Authorization: Bearer $TOKEN" -F image=@photo.jpg

# Поиск: подстрока без учёта регистра + категория + цена + сортировка + пагинация
curl -s 'localhost:8080/api/products?q=IPHONE&category_id=1&min_price=1000&max_price=100000&sort=price_asc&page=1&page_size=20'
```

## Тесты

```bash
cd backend
go test ./...                                                   # unit-тесты (Docker не нужен)
go test -tags=integration -count=1 ./internal/integration/...   # интеграционные (нужен Docker)
```

| Сценарий из задания | Где проверяется |
| --- | --- |
| Регистрация и авторизация | `service/auth_test.go`, `integration/api_test.go: TestAuth_*` |
| Неверные учётные данные | `TestLogin_WrongPassword`, `TestLogin_UnknownEmail`, `TestAuth_InvalidCredentials` |
| Запрет создания товара без авторизации | `httpapi/router_test.go: TestCreateProduct_RequiresAuth`, `TestProducts_Permissions` |
| Запрет редактирования чужих товаров | `TestUpdateProduct_ForbiddenForNonOwner`, `TestProducts_Permissions` |
| Валидация при создании товара | `TestCreateProduct_Validation`, `TestProducts_Validation` |
| Поиск и фильтрация | `TestListProducts_ParsesFiltersAndPagination`, `TestSearch_AndFilters` |
| Пагинация | `TestNormalizeFilter`, `TestPagination` |
| Изображения в MinIO | `TestAddImage_*`, `TestImages_UploadViewDelete` |

Unit-тесты сервисного слоя используют моки, сгенерированные **mockery** (`internal/service/mocks`). Интеграционные тесты поднимают PostgreSQL и MinIO через **Testcontainers**, применяют миграции и гоняют сценарии через настоящий HTTP-сервер. В CI (`.github/workflows/ci.yml`) запускаются оба набора, проверка актуальности кода sqlc и сборка Docker-образов.

Перегенерация кода: `cd backend && sqlc generate && mockery` (sqlc v1.31, mockery v3).

## Архитектура

```
backend/
├── cmd/api/                 # точка входа: конфиг, DI, graceful shutdown
└── internal/
    ├── config/              # конфигурация из переменных окружения
    ├── domain/              # сущности и доменные ошибки (без зависимостей)
    ├── auth/                # JWT, bcrypt, refresh-токены
    ├── service/             # бизнес-логика + интерфейсы зависимостей
    │   └── mocks/           # моки mockery
    ├── repository/postgres/ # реализация репозиториев
    │   ├── migrations/      # миграции goose (встроены в бинарник)
    │   ├── queries/         # SQL-запросы для sqlc
    │   └── sqlcdb/          # сгенерированный sqlc код
    ├── storage/             # MinIO
    ├── httpapi/             # роутер, middleware, хендлеры, OpenAPI
    ├── metrics/             # метрики Prometheus
    └── integration/         # интеграционные тесты (build tag integration)
frontend/                    # React + TS, nginx проксирует /api на backend
deploy/                      # конфиги Prometheus, Grafana, Alloy
```

Зависимости направлены внутрь: `httpapi → service → domain`. Сервисный слой описывает нужные ему интерфейсы (`UserRepository`, `ProductRepository`, `ImageStorage`), а `repository/postgres` и `storage` их реализуют. Поэтому бизнес-логика тестируется на моках, без базы и сети.

### Схема БД

```
users (id, email UNIQUE, password_hash, created_at)
refresh_tokens (id, user_id → users, token_hash UNIQUE, expires_at)
categories (id, slug UNIQUE, name)
products (id, seller_id → users, category_id → categories, title, description, price_cents, created_at, updated_at)
product_images (id, product_id → products ON DELETE CASCADE, object_key UNIQUE, content_type, size_bytes, position)
favorites (user_id → users, product_id → products, PK(user_id, product_id))
```

- **Цена хранится в копейках (`BIGINT`).** Целые числа не теряют точность, в отличие от float. API принимает и отдаёт рубли (`price`), а также `price_cents`.
- **Email хранится в нижнем регистре** (это гарантирует `CHECK`), поэтому хватает обычного `UNIQUE`-индекса и `Me@Mail.com` не зарегистрируется второй раз.
- Ограничения целостности (`CHECK` на цену и длину полей, внешние ключи) продублированы в БД: это последний рубеж защиты, если валидацию в коде обойдут.

### Индексы и поиск

| Индекс | Зачем |
| --- | --- |
| `GIN (title gin_trgm_ops)` (pg_trgm) | `title ILIKE '%запрос%'` — поиск по подстроке без учёта регистра. B-tree тут не помогает из-за `%` в начале шаблона, а триграммный индекс помогает |
| `(created_at DESC, id DESC)` | сортировка по умолчанию «сначала новые» и стабильная пагинация |
| `(category_id, created_at DESC, id DESC)` | фильтр по категории + сортировка |
| `(price_cents, id)` | диапазон цен и сортировка по цене |
| `(seller_id, created_at DESC)` | «Мои товары» |
| `product_images (product_id, position, id)` | фото товаров одним запросом |

Все фильтры необязательные: в SQL они записаны как `(@param IS NULL OR условие)`, поэтому один статичный запрос sqlc покрывает любые комбинации. Значения передаются только параметрами (`$1, $2…`), SQL-инъекции исключены. Спецсимволы `%` и `_` в поисковой строке экранируются: они ищутся буквально, а не работают как шаблон. Сортировка выбирается из белого списка.

Пагинация сделана через `LIMIT/OFFSET` с отдельным `COUNT(*)`: так проще перейти на нужную страницу и показать общее число результатов. Для очень глубоких страниц лучше keyset-пагинация, но в каталоге маркетплейса так далеко обычно не листают. Сортировка всегда заканчивается на `id DESC`, поэтому порядок детерминирован и товары не повторяются на соседних страницах.

### Изображения и MinIO

- **Загрузка:** `multipart/form-data`, поле `image`. Тело читается потоком через `MaxBytesReader`, без временных файлов. Ограничения: 5 МБ на файл, 10 фото на товар (настраивается).
- **Формат определяется по содержимому** (`http.DetectContentType`, magic bytes), а не по расширению или `Content-Type` клиента. Разрешены JPEG, PNG и WebP.
- **Ключи объектов:** `products/{product_id}/{uuid}.{ext}`. Имена непредсказуемы и не конфликтуют, а все файлы товара лежат под одним префиксом.
- **Ссылки:** бакет открыт только на анонимное чтение (`s3:GetObject`), запись — только через backend с ключами. Браузер грузит картинки напрямую из MinIO по `S3_PUBLIC_URL`, backend не тратит на это ресурсы, а объекты отдаются с `Cache-Control: immutable`. Фото товаров и так публичны, поэтому presigned URL здесь не нужны.
- **Согласованность БД и хранилища:**
  - при загрузке сначала пишется объект в MinIO, потом строка в БД; если запись в БД не удалась, объект удаляется (компенсирующее действие);
  - при удалении товара ключи всех его фото и сам товар удаляются в одной транзакции (строки `product_images` — каскадом), а объекты из MinIO — после коммита. Если MinIO недоступен, товар всё равно удаляется, а ключи «осиротевших» объектов пишутся в лог. Удалить данные из БД важнее, чем гарантированно убрать файл.

### Аутентификация и безопасность

- Пароли хешируются **bcrypt** (cost 11). Длина пароля — 8–72 байта (72 — предел bcrypt).
- **Access-токен** — JWT HS256 на 15 минут. При проверке жёстко заданы алгоритм, issuer и обязательный `exp`, поэтому атака с `alg: none` не пройдёт.
- **Refresh-токен** — случайные 256 бит, в БД хранится только SHA-256. Токен одноразовый: `DELETE … RETURNING` атомарно «потребляет» его и выдаёт новую пару (rotation). `POST /api/auth/logout` отзывает токен.
- При неудачном входе ответ одинаковый для «нет такого email» и «неверный пароль», а для несуществующего email всё равно выполняется сравнение bcrypt, чтобы по времени ответа нельзя было понять, зарегистрирован ли email.
- Редактировать и удалять товар, загружать и удалять его фото может только владелец (`403` для остальных).
- Неожиданные ошибки клиент видит как `500 internal_error`, без деталей реализации, а полная ошибка пишется в лог с `request_id`.

### Ошибки API

Единый формат:

```json
{ "error": { "code": "validation_error", "message": "некорректные данные", "fields": { "price": "цена должна быть больше нуля" } } }
```

Коды: `400 bad_request`, `401 unauthorized / invalid_credentials`, `403 forbidden`, `404 not_found`, `409 conflict`, `413 payload_too_large`, `422 validation_error`, `504 timeout`, `500 internal_error`.

### Таймауты

- HTTP-сервер: `ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout`, `IdleTimeout`.
- На каждый запрос к `/api` — дедлайн контекста (`REQUEST_TIMEOUT`, по умолчанию 15 с). Он доходит до pgx и minio-go.
- PostgreSQL: таймаут подключения (`DB_TIMEOUT`), ожидание готовности БД при старте.
- MinIO: каждая операция обёрнута в `context.WithTimeout(S3_TIMEOUT)`.
- Graceful shutdown по SIGTERM (`SHUTDOWN_TIMEOUT`).

### Логи и метрики

- Логи в JSON через `log/slog`: метод, маршрут, статус, длительность, `request_id`, `user_id`. Alloy забирает stdout контейнеров и отправляет в Loki, логи видны на дашборде Grafana.
- Метрики на `/metrics`: `http_requests_total{method,route,status}`, `http_request_duration_seconds`, `http_requests_in_flight`, бизнес-счётчики (регистрации, неудачные входы, новые товары, загруженные фото и их объём), а также метрики Go runtime. В метке `route` используется шаблон маршрута chi (`/api/products/{id}`), поэтому число временных рядов не растёт с каждым новым id.
- `/healthz` — liveness, `/readyz` — проверяет PostgreSQL и MinIO.

## API

Полная спецификация — `backend/internal/httpapi/openapi.yaml` и Swagger UI на `/api/docs`.

| Метод | Путь | Доступ |
| --- | --- | --- |
| POST | `/api/auth/register`, `/api/auth/login`, `/api/auth/refresh`, `/api/auth/logout` | все |
| GET | `/api/me` | авторизованные |
| GET | `/api/categories` | все |
| GET | `/api/products?q=&category_id=&min_price=&max_price=&sort=&page=&page_size=` | все |
| GET | `/api/products/{id}` | все |
| POST | `/api/products` | авторизованные |
| PUT, DELETE | `/api/products/{id}` | владелец |
| POST | `/api/products/{id}/images` | владелец |
| DELETE | `/api/products/{id}/images/{imageID}` | владелец |
| PUT, DELETE | `/api/products/{id}/favorite` | авторизованные |
| GET | `/api/me/products`, `/api/me/favorites` (те же фильтры) | авторизованные |

`sort`: `newest` (по умолчанию), `oldest`, `price_asc`, `price_desc`.

## Конфигурация

| Переменная | По умолчанию | Описание |
| --- | --- | --- |
| `DATABASE_URL` | — (обязательна) | строка подключения PostgreSQL |
| `JWT_SECRET` | — (обязательна, ≥ 32 символов) | ключ подписи JWT |
| `S3_ENDPOINT`, `S3_ACCESS_KEY`, `S3_SECRET_KEY` | — (обязательны) | доступ к MinIO |
| `S3_BUCKET` | `product-images` | бакет |
| `S3_PUBLIC_URL` | `http://{endpoint}/{bucket}` | откуда браузер берёт картинки |
| `HTTP_ADDR` | `:8080` | адрес сервера |
| `ACCESS_TOKEN_TTL` / `REFRESH_TOKEN_TTL` | `15m` / `720h` | время жизни токенов |
| `REQUEST_TIMEOUT`, `DB_TIMEOUT`, `S3_TIMEOUT`, `SHUTDOWN_TIMEOUT` | `15s`, `5s`, `10s`, `10s` | таймауты |
| `MAX_IMAGE_SIZE_BYTES`, `MAX_IMAGES_PER_PRODUCT` | `5242880`, `10` | ограничения на фото |
| `CORS_ORIGINS` | `http://localhost:3000,http://localhost:5173` | разрешённые origin |
| `MIGRATE_ON_START` | `true` | применять миграции при старте |
| `LOG_LEVEL` | `info` | `debug` / `info` / `warn` / `error` |

## Локальная разработка без Docker для приложения

```bash
docker compose up -d postgres minio
cd backend
DATABASE_URL='postgres://marketplace:marketplace@localhost:5432/marketplace?sslmode=disable' \
JWT_SECRET='dev-only-secret-change-me-please-32chars' \
S3_ENDPOINT=localhost:9000 S3_ACCESS_KEY=minioadmin S3_SECRET_KEY=minioadmin \
go run ./cmd/api

cd ../frontend && npm install && npm run dev   # http://localhost:5173, /api проксируется на :8080
```

## Что сделано из бонусов

- [x] Сортировка по цене и дате публикации
- [x] Избранные товары
- [x] Refresh-токены с ротацией и отзывом
- [x] Интеграционные тесты на Testcontainers
- [x] Swagger/OpenAPI
- [x] CI-пайплайн (тесты, проверка кода sqlc, сборка образов)
- [x] Prometheus + Grafana + логи в Loki
- [ ] Полнотекстовый поиск: вместо него триграммный поиск по подстроке, он лучше подходит под требование «поиск по части названия»
