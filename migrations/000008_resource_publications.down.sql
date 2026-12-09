BEGIN;

ALTER TABLE graphics.resources DROP COLUMN published_version;

DROP TABLE graphics.resource_publication_files;
DROP TABLE graphics.resource_publication_tags;
DROP TABLE graphics.resource_publications;

COMMIT;