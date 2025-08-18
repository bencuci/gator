-- name: CreateFeedFollow :one
WITH inserted_feed_follows AS (
    INSERT INTO feed_follows (id, created_at, updated_at, user_id, feed_id)
    VALUES ($1, $2, $3, $4, $5) RETURNING *
)
SELECT
    inserted_feed_follows.*,
    feeds.name AS feed_name,
    users.name AS user_name
FROM inserted_feed_follows
INNER JOIN users ON users.id = inserted_feed_follows.user_id
INNER JOIN feeds ON feeds.id = inserted_feed_follows.feed_id;

-- name: GetFeedFollowsForUser :many
WITH user_feed_follows AS (
    SELECT * FROM feed_follows
    WHERE feed_follows.user_id = $1
)
SELECT users.name AS user_name, feeds.name AS feed_name, user_feed_follows.*
FROM user_feed_follows
INNER JOIN users ON users.id = user_feed_follows.user_id
INNER JOIN feeds ON feeds.id = user_feed_follows.feed_id;

-- name: Unfollow :exec
DELETE FROM feed_follows
USING users, feeds
WHERE feed_follows.user_id = users.id
    AND feed_follows.feed_id = feeds.id
    AND feeds.url = $1
    AND users.id = $2;
