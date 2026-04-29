INSERT INTO users (email, name) VALUES
  ('alice@example.com', 'Alice'),
  ('bob@example.com',   'Bob');

INSERT INTO posts (user_id, title, body, updated_at) VALUES
  (1, 'First post',  'Hello world',  '2024-01-01 10:00:00+00'),
  (1, 'Second post', 'More content', '2024-01-03 10:00:00+00'),
  (2, 'Bob first',   'Bob says hi',  '2024-01-02 10:00:00+00');
