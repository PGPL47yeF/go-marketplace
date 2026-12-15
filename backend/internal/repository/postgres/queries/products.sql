-- name: ListCategories :many
SELECT id, slug, name
FROM categories
ORDER BY id;

-- name: CategoryExists :one
SELECT EXISTS (SELECT 1 FROM categories WHERE id = sqlc.arg(id));

-- name: CreateProduct :one
INSERT INTO products (seller_id, category_id, title, description, price_cents)
VALUES (sqlc.arg(seller_id), sqlc.arg(category_id), sqlc.arg(title), sqlc.arg(description), sqlc.arg(price_cents))
RETURNING id;

-- name: GetProduct :one
SELECT p.id,
       p.seller_id,
       p.category_id,
       p.title,
       p.description,
       p.price_cents,
       p.created_at,
       p.updated_at,
       c.slug  AS category_slug,
       c.name  AS category_name,
       u.email AS seller_email
FROM products p
         JOIN categories c ON c.id = p.category_id
         JOIN users u ON u.id = p.seller_id
WHERE p.id = sqlc.arg(id);

-- name: GetProductSellerID :one
SELECT seller_id
FROM products
WHERE id = sqlc.arg(id);

-- name: UpdateProduct :execrows
UPDATE products
SET title       = sqlc.arg(title),
    description = sqlc.arg(description),
    price_cents = sqlc.arg(price_cents),
    category_id = sqlc.arg(category_id),
    updated_at  = now()
WHERE id = sqlc.arg(id);

-- name: DeleteProduct :execrows
DELETE
FROM products
WHERE id = sqlc.arg(id);

-- Все фильтры опциональны: NULL означает «не фильтровать».
-- Значения передаются параметрами ($1, $2, ...), поэтому SQL-инъекции невозможны.
-- name: SearchProducts :many
SELECT p.id,
       p.seller_id,
       p.category_id,
       p.title,
       p.description,
       p.price_cents,
       p.created_at,
       p.updated_at,
       c.slug  AS category_slug,
       c.name  AS category_name,
       u.email AS seller_email
FROM products p
         JOIN categories c ON c.id = p.category_id
         JOIN users u ON u.id = p.seller_id
WHERE (sqlc.narg(title_pattern)::text IS NULL OR p.title ILIKE sqlc.narg(title_pattern)::text)
  AND (sqlc.narg(category_id)::bigint IS NULL OR p.category_id = sqlc.narg(category_id)::bigint)
  AND (sqlc.narg(min_price)::bigint IS NULL OR p.price_cents >= sqlc.narg(min_price)::bigint)
  AND (sqlc.narg(max_price)::bigint IS NULL OR p.price_cents <= sqlc.narg(max_price)::bigint)
  AND (sqlc.narg(seller_id)::bigint IS NULL OR p.seller_id = sqlc.narg(seller_id)::bigint)
  AND (sqlc.narg(favorite_of)::bigint IS NULL OR EXISTS (SELECT 1
                                                         FROM favorites f
                                                         WHERE f.product_id = p.id
                                                           AND f.user_id = sqlc.narg(favorite_of)::bigint))
ORDER BY CASE WHEN sqlc.arg(sort)::text = 'price_asc' THEN p.price_cents END,
         CASE WHEN sqlc.arg(sort)::text = 'price_desc' THEN p.price_cents END DESC,
         CASE WHEN sqlc.arg(sort)::text = 'oldest' THEN p.created_at END,
         p.created_at DESC,
         p.id DESC
LIMIT sqlc.arg(page_limit) OFFSET sqlc.arg(page_offset);

-- name: CountProducts :one
SELECT count(*)
FROM products p
WHERE (sqlc.narg(title_pattern)::text IS NULL OR p.title ILIKE sqlc.narg(title_pattern)::text)
  AND (sqlc.narg(category_id)::bigint IS NULL OR p.category_id = sqlc.narg(category_id)::bigint)
  AND (sqlc.narg(min_price)::bigint IS NULL OR p.price_cents >= sqlc.narg(min_price)::bigint)
  AND (sqlc.narg(max_price)::bigint IS NULL OR p.price_cents <= sqlc.narg(max_price)::bigint)
  AND (sqlc.narg(seller_id)::bigint IS NULL OR p.seller_id = sqlc.narg(seller_id)::bigint)
  AND (sqlc.narg(favorite_of)::bigint IS NULL OR EXISTS (SELECT 1
                                                         FROM favorites f
                                                         WHERE f.product_id = p.id
                                                           AND f.user_id = sqlc.narg(favorite_of)::bigint));

-- name: AddFavorite :exec
INSERT INTO favorites (user_id, product_id)
VALUES (sqlc.arg(user_id), sqlc.arg(product_id))
ON CONFLICT DO NOTHING;

-- name: RemoveFavorite :exec
DELETE
FROM favorites
WHERE user_id = sqlc.arg(user_id)
  AND product_id = sqlc.arg(product_id);

-- name: ListFavoriteProductIDs :many
SELECT product_id
FROM favorites
WHERE user_id = sqlc.arg(user_id)
  AND product_id = ANY (sqlc.arg(product_ids)::bigint[]);
