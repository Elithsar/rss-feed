-- name: CreateFeedFollow :one
WITH inserted_feed_follow AS (
    INSERT INTO feed_follows (id, user_id, feed_id)
    VALUES (
        $1,
        $2,
        $3
    )
    RETURNING *
)
SELECT
    iff.*,
    f.name AS feed_name,
    u.name AS user_name
FROM inserted_feed_follow iff
INNER JOIN feeds f ON iff.feed_id = f.id
INNER JOIN users u ON iff.user_id = u.id;

-- name: GetFeedFollowsForUser :many
SELECT 
    f.name AS feed_name,
    f.url AS feed_url,
    u.name AS user_name
FROM feed_follows ff
INNER JOIN feeds f ON ff.feed_id = f.id
INNER JOIN users u ON ff.user_id = u.id
WHERE ff.user_id = $1
ORDER BY f.name;

-- name: DeleteFeedFollowByUserAndUrl :exec
DELETE FROM feed_follows
USING feeds f, users u
WHERE feed_follows.feed_id = f.id
  AND feed_follows.user_id = u.id
  AND u.name = $1
  AND f.url = $2;
