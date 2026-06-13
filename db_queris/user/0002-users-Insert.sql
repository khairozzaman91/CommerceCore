INSERT INTO users 
(
    first_name, 
    last_name, 
    email, 
    password, 
    is_shop_owner
    )
VALUES (
    :first_name, 
    :last_name, 
    :email, 
    :password, 
    :is_shop_owner
    )
RETURNING id;