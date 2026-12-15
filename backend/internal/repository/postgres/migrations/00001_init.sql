-- +goose Up
-- +goose StatementBegin
CREATE EXTENSION IF NOT EXISTS pg_trgm;
-- +goose StatementEnd

CREATE TABLE users (
    id            BIGSERIAL PRIMARY KEY,
    email         TEXT        NOT NULL,
    password_hash TEXT        NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT users_email_lowercase CHECK (email = lower(email))
);
-- Email хранится в нижнем регистре, поэтому достаточно обычного UNIQUE-индекса.
CREATE UNIQUE INDEX users_email_uniq ON users (email);

CREATE TABLE refresh_tokens (
    id         BIGSERIAL PRIMARY KEY,
    user_id    BIGINT      NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    -- В БД хранится только SHA-256 от токена: утечка таблицы не даёт рабочих токенов.
    token_hash TEXT        NOT NULL UNIQUE,
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX refresh_tokens_user_idx ON refresh_tokens (user_id);

CREATE TABLE categories (
    id   BIGSERIAL PRIMARY KEY,
    slug TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL
);

CREATE TABLE products (
    id          BIGSERIAL PRIMARY KEY,
    seller_id   BIGINT      NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    category_id BIGINT      NOT NULL REFERENCES categories (id) ON DELETE RESTRICT,
    title       TEXT        NOT NULL,
    description TEXT        NOT NULL DEFAULT '',
    -- Цена в копейках: целые числа не теряют точность в отличие от float.
    price_cents BIGINT      NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT products_price_positive CHECK (price_cents > 0),
    CONSTRAINT products_title_len CHECK (char_length(title) BETWEEN 1 AND 200),
    CONSTRAINT products_description_len CHECK (char_length(description) <= 5000)
);

-- Триграммный GIN-индекс ускоряет ILIKE '%часть%' (поиск по подстроке без учёта регистра),
-- который не может использовать обычный B-tree.
CREATE INDEX products_title_trgm_idx ON products USING gin (title gin_trgm_ops);
-- Каталог по умолчанию отсортирован по дате: индекс покрывает ORDER BY и keyset-подобный обход.
CREATE INDEX products_created_idx ON products (created_at DESC, id DESC);
-- Фильтр по категории + сортировка по дате.
CREATE INDEX products_category_created_idx ON products (category_id, created_at DESC, id DESC);
-- Фильтр по диапазону цен и сортировка по цене.
CREATE INDEX products_price_idx ON products (price_cents, id);
-- «Мои товары».
CREATE INDEX products_seller_created_idx ON products (seller_id, created_at DESC);

CREATE TABLE product_images (
    id           BIGSERIAL PRIMARY KEY,
    product_id   BIGINT      NOT NULL REFERENCES products (id) ON DELETE CASCADE,
    object_key   TEXT        NOT NULL UNIQUE,
    content_type TEXT        NOT NULL,
    size_bytes   BIGINT      NOT NULL,
    position     INT         NOT NULL DEFAULT 0,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX product_images_product_idx ON product_images (product_id, position, id);

CREATE TABLE favorites (
    user_id    BIGINT      NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    product_id BIGINT      NOT NULL REFERENCES products (id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, product_id)
);
CREATE INDEX favorites_product_idx ON favorites (product_id);

INSERT INTO categories (slug, name)
VALUES ('electronics', 'Электроника'),
       ('clothes', 'Одежда'),
       ('home', 'Дом и сад'),
       ('books', 'Книги'),
       ('sport', 'Спорт'),
       ('toys', 'Детские товары'),
       ('auto', 'Авто'),
       ('other', 'Другое');

-- +goose Down
DROP TABLE IF EXISTS favorites;
DROP TABLE IF EXISTS product_images;
DROP TABLE IF EXISTS products;
DROP TABLE IF EXISTS categories;
DROP TABLE IF EXISTS refresh_tokens;
DROP TABLE IF EXISTS users;
