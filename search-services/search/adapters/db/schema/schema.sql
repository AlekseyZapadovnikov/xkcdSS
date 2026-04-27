CREATE TABLE comics
(
    id    int PRIMARY KEY,
    url   text NOT NULL,
    words text[] NOT NULL DEFAULT '{}'
);
