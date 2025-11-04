-- Добавляем поле description
ALTER TABLE lists ADD COLUMN description TEXT;

-- Комментарий для документации
COMMENT ON COLUMN lists.description IS 'Описание списка (необязательное поле)';