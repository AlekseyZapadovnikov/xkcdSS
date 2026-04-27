-- name: Search :many
SELECT id, url
FROM comics
WHERE words && $1::text[]
ORDER BY (SELECT count(*) FROM unnest($1::text[]) AS t WHERE t = ANY(words)) DESC
LIMIT $2;

-- name: AllComics :many
SELECT id, url, words
FROM comics;

-- name: ComicsByListIDs :many
SELECT * FROM comics
where comics.id = ANY($1::int[]);