-- Создаем индекс для поиска по title
CREATE INDEX idx_lists_title ON lists(title);

-- Комментарий для документации
COMMENT ON INDEX idx_lists_title IS 'Индекс для поиска списков по названию';