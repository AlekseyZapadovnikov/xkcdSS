package core

import "errors"

var ErrSearchFailed = errors.New("search failed")

type ComicsSearchInfo struct {
	Id  int
	Url string
}

type SearchResult struct {
	Comics []ComicsSearchInfo
	Total  int
}

// ComicWithWords contains full comic info for loading into the index.
type ComicWithWords struct {
	ID    int
	URL   string
	Words []string
}

// ComicMatch contains comic ID and match count for ranking.
type ComicMatch struct {
	ID      int
	URL     string
	Matches int
}
