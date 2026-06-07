SET NAMES utf8mb4;

CREATE TABLE IF NOT EXISTS users (
    id INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    email VARCHAR(255) NOT NULL UNIQUE,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

INSERT INTO
    users (name, email)
VALUES
    ('Іван Іванов', 'ivan@example.com'),
    ('Петро Петров', 'petro@example.com'),
    ('Марія Марієнко', 'maria@example.com');