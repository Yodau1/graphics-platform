BEGIN;

-- Текст и категория в том виде, в котором их одобрил модератор.
CREATE TABLE graphics.resource_publications (
    resource_id UUID NOT NULL REFERENCES graphics.resources (id),
    version BIGINT NOT NULL CHECK (version > 0),
    category_id UUID NOT NULL REFERENCES graphics.categories (id),
    title VARCHAR(100) NOT NULL,
    description TEXT NOT NULL,
    published_at TIMESTAMPTZ NOT NULL,

    PRIMARY KEY (resource_id, version)
);

-- У каждой опубликованной редакции свой набор тегов.
CREATE TABLE graphics.resource_publication_tags (
    resource_id UUID NOT NULL,
    version BIGINT NOT NULL,
    tag_id UUID NOT NULL REFERENCES graphics.tags (id),

    PRIMARY KEY (resource_id, version, tag_id),
    FOREIGN KEY (resource_id, version)
        REFERENCES graphics.resource_publications (resource_id, version)
        ON DELETE CASCADE
);

-- Сохраняем ключ и метаданные файла на момент одобрения.
CREATE TABLE graphics.resource_publication_files (
    resource_id UUID NOT NULL,
    version BIGINT NOT NULL,
    file_id UUID NOT NULL REFERENCES graphics.resource_files (id),
    kind TEXT NOT NULL,
    storage_key TEXT NOT NULL,
    original_name TEXT NOT NULL,
    format TEXT NOT NULL,
    size_bytes BIGINT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,

    PRIMARY KEY (resource_id, version, file_id),
    FOREIGN KEY (resource_id, version)
        REFERENCES graphics.resource_publications (resource_id, version)
        ON DELETE CASCADE
);

-- Указывает, какую редакцию видит посетитель. NULL означает отсутствие публикации.
ALTER TABLE graphics.resources
ADD COLUMN published_version BIGINT,
ADD CONSTRAINT resources_published_version_fk
    FOREIGN KEY (id, published_version)
    REFERENCES graphics.resource_publications (resource_id, version);

-- Сохраняем текущее содержимое карточек, которые уже видны в каталоге.
INSERT INTO graphics.resource_publications (
    resource_id, version, category_id, title, description, published_at
)
SELECT id, version, category_id, title, description,
       COALESCE(published_at, updated_at, created_at)
FROM graphics.resources
WHERE status = 'published';

INSERT INTO graphics.resource_publication_tags (resource_id, version, tag_id)
SELECT p.resource_id, p.version, t.tag_id
FROM graphics.resource_publications AS p
JOIN graphics.resource_tags AS t ON t.resource_id = p.resource_id;

INSERT INTO graphics.resource_publication_files (
    resource_id, version, file_id, kind, storage_key,
    original_name, format, size_bytes, created_at
)
SELECT p.resource_id, p.version, f.id, f.kind, f.storage_key,
       f.original_name, f.format, f.size_bytes, f.created_at
FROM graphics.resource_publications AS p
JOIN graphics.resource_files AS f ON f.resource_id = p.resource_id
WHERE f.retired_at IS NULL;

UPDATE graphics.resources AS r
SET published_version = p.version
FROM graphics.resource_publications AS p
WHERE p.resource_id = r.id;

COMMIT;