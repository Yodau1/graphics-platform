ALTER TABLE graphics.resources
ADD COLUMN published_at TIMESTAMPTZ;

-- Восстанавливаем дату последнего одобрения по истории модерации
UPDATE graphics.resources AS r
SET published_at = approvals.published_at
FROM (
    SELECT resource_id, MAX(created_at) AS published_at
    FROM graphics.moderation_reviews
    WHERE decision = 'approved'
    GROUP BY resource_id
) AS approvals
WHERE r.id = approvals.resource_id;

-- Для старых публикаций без решения используем последнюю известную дату
UPDATE graphics.resources
SET published_at = COALESCE(updated_at, created_at)
WHERE status = 'published' AND published_at IS NULL;