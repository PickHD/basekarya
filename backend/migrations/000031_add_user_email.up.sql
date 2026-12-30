-- Company admins have no employee record, so their email is kept on the account itself.
-- The binary collation keeps addresses that differ only in accents apart.
ALTER TABLE users
  ADD COLUMN email VARCHAR(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_bin NULL AFTER username,
  ADD UNIQUE INDEX idx_users_email (email);

-- Registration stored the admin's email on the company. If several companies have the same one,
-- the first admin gets it.
UPDATE users
JOIN (
  SELECT MIN(admins.id) AS id, admins.email
  FROM (
    SELECT u.id, LOWER(TRIM(c.email)) COLLATE utf8mb4_bin AS email
    FROM users u
    JOIN roles r ON r.id = u.role_id AND r.name = 'SUPERADMIN'
    JOIN companies c ON c.id = u.company_id
    LEFT JOIN employees e ON e.user_id = u.id
    WHERE e.id IS NULL AND u.is_platform_admin = 0 AND TRIM(c.email) <> ''
  ) AS admins
  GROUP BY admins.email
) AS first_admins ON first_admins.id = users.id
SET users.email = first_admins.email;
