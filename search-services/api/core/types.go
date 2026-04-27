package core

type PingResult map[string]string

type WordsResult struct {
	Words []string
	Total int
}

type UpdateStatus string

const (
	StatusIdle    UpdateStatus = "idle"
	StatusRunning UpdateStatus = "running"
)

type UpdateStats struct {
	WordsTotal    int64
	WordsUnique   int64
	ComicsTotal   int64
	ComicsFetched int64
}

type ComicsSearchInfo struct {
	Id  int
	Url string
}
type SearchResult struct {
	Comics []ComicsSearchInfo
	Total  int
}
