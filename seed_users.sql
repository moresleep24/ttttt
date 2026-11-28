-- 用户表：5 个字段
CREATE TABLE IF NOT EXISTS users (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    username   TEXT    NOT NULL UNIQUE,
    email      TEXT    NOT NULL UNIQUE,
    age        INTEGER NOT NULL CHECK (age >= 0 AND age <= 150),
    created_at TEXT    NOT NULL DEFAULT (datetime('now', 'localtime'))
);

-- 先清空，方便重复执行
DELETE FROM users;

INSERT INTO users (username, email, age, created_at) VALUES
    ('zhangsan',  'zhangsan@example.com',  28, '2025-01-05 09:12:00'),
    ('lisi',      'lisi@example.com',      34, '2025-01-18 14:37:22'),
    ('wangwu',    'wangwu@example.com',    22, '2025-02-02 08:05:41'),
    ('zhaoliu',   'zhaoliu@example.com',   45, '2025-02-21 19:48:10'),
    ('sunqi',     'sunqi@example.com',     31, '2025-03-09 11:23:55'),
    ('zhouba',    'zhouba@example.com',    27, '2025-03-27 16:02:33'),
    ('wujiu',     'wujiu@example.com',     38, '2025-04-11 07:41:09'),
    ('zhengshi',  'zhengshi@example.com',  53, '2025-05-06 21:15:47'),
    ('chenyi',    'chenyi@example.com',    24, '2025-06-19 13:30:18'),
    ('liner',     'liner@example.com',     29, '2025-07-30 10:56:04');

-- 建索引，方便按用户名查
CREATE INDEX IF NOT EXISTS idx_users_username ON users (username);
