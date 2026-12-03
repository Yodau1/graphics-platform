ALTER TABLE graphics.downloads
    ADD COLUMN original_name TEXT;

-- Если в таблице уже есть записи, переносим текущее имя связанного файла.
UPDATE graphics.downloads AS d
SET original_name = f.original_name
FROM graphics.resource_files AS f
WHERE f.id = d.file_id;

ALTER TABLE graphics.downloads
    ALTER COLUMN original_name SET NOT NULL,
    ADD CONSTRAINT downloads_original_name_not_empty
        CHECK (char_length(original_name) > 0);