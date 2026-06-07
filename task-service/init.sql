SET NAMES utf8mb4;

CREATE TABLE IF NOT EXISTS tasks (
    id INT AUTO_INCREMENT PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    done BOOLEAN NOT NULL DEFAULT FALSE,
    user_id INT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

INSERT INTO
    tasks (title, done, user_id)
VALUES
    ('Вивчити синтаксис Go', TRUE, 1),
    ('Написати перший HTTP сервер', FALSE, 1),
    ('Підключити MySQL', FALSE, 2);
    