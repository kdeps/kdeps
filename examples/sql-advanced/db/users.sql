CREATE TABLE users (
  id INTEGER PRIMARY KEY,
  email TEXT NOT NULL UNIQUE,
  age INTEGER,
  status TEXT NOT NULL DEFAULT 'active',
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

INSERT INTO users (email, age, status, created_at) VALUES
  ('user1@example.com', 25, 'active',   '2024-06-01 10:00:00'),
  ('user2@example.com', 30, 'active',   '2024-06-01 12:30:00'),
  ('user3@example.com', 35, 'inactive', '2024-06-02 09:15:00');
