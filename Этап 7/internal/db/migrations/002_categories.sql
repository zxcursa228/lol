-- Этап 4: справочник категорий и связь с тратами

CREATE TABLE categories (
    id   INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL UNIQUE
);

INSERT INTO categories (name) VALUES
    ('Еда'),
    ('Транспорт'),
    ('Жильё'),
    ('Развлечения'),
    ('Здоровье'),
    ('Другое');

-- Внешний ключ: category_id обязан ссылаться на существующую запись categories.
-- Для уже существующих трат (из этапа 3) значение будет NULL — их можно
-- отредактировать и выбрать категорию.
ALTER TABLE expenses ADD COLUMN category_id INTEGER REFERENCES categories(id);

CREATE INDEX idx_expenses_category ON expenses(category_id);
