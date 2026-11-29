-- Этап 3: таблица трат
CREATE TABLE expenses (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    amount      REAL    NOT NULL CHECK (amount > 0),
    description TEXT    NOT NULL,
    date        TEXT    NOT NULL  -- формат YYYY-MM-DD
);

CREATE INDEX idx_expenses_date ON expenses(date);
