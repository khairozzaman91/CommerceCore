INSERT INTO products (
    title,
    description,
    image,
    price
)
VALUES (
    :title,
    :description,
    :image,
    :price
)
RETURNING id;