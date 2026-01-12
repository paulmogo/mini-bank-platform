-- Remove test users and their associated data
DELETE FROM users
WHERE email IN (
    'alice@example.com',
    'bob@example.com',
    'charlie@example.com',
    'admin@example.com'
);
