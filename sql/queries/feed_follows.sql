-- name: CreateFeedFollow :one
WITH inserted_feed_follows AS (
    INSERT INTO feed_follows (id, created_at, updated_at, user_id, feed_id)
    VALUES (
        $1,
        $2,
        $3,
        $4,
        $5
    )
    RETURNING *
) SELECT
    inserted_feed_follows.*,
    f.name AS feed_name, 
    u.name AS user_name
FROM inserted_feed_follows
INNER JOIN users u ON u.id = inserted_feed_follows.user_id
INNER JOIN feeds f ON f.id = inserted_feed_follows.feed_id;

-- name: GetFeedFollowsForUser :many
SELECT f.* FROM feed_follows ff
INNER JOIN feeds f ON ff.feed_id = f.id
WHERE ff.user_id = $1;


-- name: DeleteFeedFollowByUserAndFeedID :exec
DELETE FROM feed_follows
WHERE user_id = $1
AND feed_id = $2;
