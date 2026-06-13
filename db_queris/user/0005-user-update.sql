UPDATE users 
SET first_name = :first_name, 
    last_name = :last_name, 
    email = :email, 
    password = :password, 
    is_shop_owner = :is_shop_owner
WHERE id = :id;