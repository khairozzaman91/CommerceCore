UPDATE products 
SET title = :title, 
    description = :description, 
    image = :image, 
    price = :price 
WHERE id = :id;