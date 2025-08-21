-- name: GetUsersFeeds :many
SELECT 
 f.name,
 f.url,
 u.name AS user_name
FROM feeds f 
INNER JOIN users u
ON f.user_id = u.id
ORDER BY f.name;