SELECT id, first_name, last_name, email, password, is_shop_owner 
FROM users 
WHERE email = $1 AND password = $2;