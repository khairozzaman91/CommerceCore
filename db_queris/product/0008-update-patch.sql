UPDATE products 
SET title = CASE WHEN 
    :title != '' THEN :title ELSE title END,
    description = CASE WHEN :description != '' THEN :description ELSE description END,
    price = CASE WHEN :price != 0 THEN :price ELSE price END
WHERE id = :id;