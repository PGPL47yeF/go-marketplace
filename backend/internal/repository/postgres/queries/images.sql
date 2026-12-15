-- name: CreateProductImage :one
INSERT INTO product_images (product_id, object_key, content_type, size_bytes, position)
VALUES (sqlc.arg(product_id),
        sqlc.arg(object_key),
        sqlc.arg(content_type),
        sqlc.arg(size_bytes),
        (SELECT COALESCE(MAX(pi.position) + 1, 0)::int FROM product_images pi WHERE pi.product_id = sqlc.arg(product_id)))
RETURNING id, product_id, object_key, content_type, size_bytes, position, created_at;

-- name: CountProductImages :one
SELECT count(*)
FROM product_images
WHERE product_id = sqlc.arg(product_id);

-- name: ListImagesByProductIDs :many
SELECT id, product_id, object_key, content_type, size_bytes, position, created_at
FROM product_images
WHERE product_id = ANY (sqlc.arg(product_ids)::bigint[])
ORDER BY product_id, position, id;

-- name: DeleteProductImage :one
DELETE
FROM product_images
WHERE id = sqlc.arg(id)
  AND product_id = sqlc.arg(product_id)
RETURNING object_key;

-- name: ListProductImageKeys :many
SELECT object_key
FROM product_images
WHERE product_id = sqlc.arg(product_id);
