CREATE TABLE graphics.resource_ratings (
    resource_id UUID NOT NULL REFERENCES graphics.resources (id),
    user_id UUID NOT NULL REFERENCES graphics.users (id) ON DELETE CASCADE,
    score SMALLINT NOT NULL CHECK (score BETWEEN 1 AND 5),

    PRIMARY KEY (resource_id, user_id)
);