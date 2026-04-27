package core

type DBStats struct {
	WordsTotal    int
	WordsUnique   int
	ComicsFetched int
}

type ServiceStats struct {
	DBStats
	ComicsTotal int
}

type Comics struct {
	ID    int
	URL   string // url картинки
	Words []string
}

type XKCDInfo struct {
	ID            int
	URL           string
	Title         string
	Description   string
	Transcription string
}
