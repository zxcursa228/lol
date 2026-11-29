-- Этап 5: пользователи, сессии и привязка трат к пользователю

CREATE TABLE users (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    email         TEXT    NOT NULL UNIQUE COLLATE NOCASE, -- без учёта регистра
    password_hash TEXT    NOT NULL,                       -- bcrypt, пароль в открытом виде не хранится
    created_at    INTEGER NOT NULL                        -- unix-время регистрации
);

-- Сессии хранятся в базе: переживают перезапуск сервера.
-- expires_at — unix-время; просроченные сессии считаются недействительными.
CREATE TABLE sessions (
    id         TEXT    PRIMARY KEY,
    user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    expires_at INTEGER NOT NULL
);

CREATE INDEX idx_sessions_user    ON sessions(user_id);
CREATE INDEX idx_sessions_expires ON sessions(expires_at);

-- Каждая трата принадлежит пользователю. Траты, созданные на этапах 3–4,
-- получат user_id = NULL: они никому не принадлежат и в интерфейсе не видны.
ALTER TABLE expenses ADD COLUMN user_id INTEGER REFERENCES users(id) ON DELETE CASCADE;

CREATE INDEX idx_expenses_user ON expenses(user_id);
