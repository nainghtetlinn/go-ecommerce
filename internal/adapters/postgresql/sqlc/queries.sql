-- name: ListProducts :many
SELECT * FROM products;

-- name: FindProductByID :one
SELECT * FROM products
WHERE id = $1; 

-- name: UpdateProductStockByID :one
UPDATE products
SET quantity = quantity - $2
WHERE id = $1
  AND quantity >= $2
RETURNING *;

-- name: ListOrders :many
SELECT
    o.id AS order_id,
    o.customer_id,
    o.created_at,
    oi.id AS order_item_id,
    oi.product_id AS order_item_product_id,
    oi.quantity AS order_item_quantity,
    oi.price_cents AS order_item_price_cents
FROM orders o
LEFT JOIN order_items oi ON oi.order_id = o.id
ORDER BY o.id, oi.id;

-- name: CreateOrder :one
INSERT INTO orders (customer_id) VALUES ($1) RETURNING *;

-- name: CreateOrderItem :one
INSERT INTO order_items (order_id, product_id, quantity, price_cents)
VALUES ($1, $2, $3, $4) RETURNING *;
