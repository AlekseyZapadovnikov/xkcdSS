-- name: Add :exec
INSERT INTO comics (id, url, words)
VALUES ($1, $2, $3);

-- name: Stats :one
SELECT
    (SELECT COUNT(*)::bigint FROM comics) AS comics_fetched,
    (SELECT COALESCE(SUM(cardinality(words)), 0)::bigint FROM comics) AS words_total,
    (
        SELECT COUNT(DISTINCT word)::bigint
        FROM comics
                 CROSS JOIN UNNEST(words) AS word
    ) AS words_unique;

-- name: IDs :many
SELECT id FROM comics;

-- name: Drop :exec
TRUNCATE TABLE comics;

--name: ComicsByListIDs :many
SELECT
