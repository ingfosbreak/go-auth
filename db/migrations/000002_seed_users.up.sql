INSERT INTO users (email, password, created_at)
VALUES 
  ('admin@example.com', 'hashed-password', NOW()),
  ('user@example.com', 'hashed-password', NOW());