package store

type Word struct {
	ID             int      `json:"id"`
	Word           string   `json:"word"`
	Phonetic       string   `json:"phonetic,omitempty"`
	SourceLanguage string   `json:"sourceLanguage"`
	TargetLanguage string   `json:"targetLanguage"`
	Explanation    string   `json:"explanation"`
	Tags           []string `json:"tags"`
	CreatedAt      int64    `json:"createdAt"`
}

type WordbookMeta struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Path        string `json:"path"`
	Description string `json:"description,omitempty"`
	Enabled     bool   `json:"enabled"`
}

type ProgressEntry struct {
	BookID           string `json:"bookId"`
	Word             string `json:"word"`
	PlannedAt        string `json:"plannedAt,omitempty"`
	LearnedAt        int64  `json:"learnedAt,omitempty"`
	SeenCount        int    `json:"seenCount"`
	TestCorrectCount int    `json:"testCorrectCount"`
	TestWrongCount   int    `json:"testWrongCount"`
	LastTestedAt     int64  `json:"lastTestedAt,omitempty"`
	Status           string `json:"status"`
}

type DailyPlan struct {
	Date        string   `json:"date"`
	BookID      string   `json:"bookId"`
	TargetCount int      `json:"targetCount"`
	Words       []string `json:"words"`
	CreatedAt   int64    `json:"createdAt"`
}

type MistakeEntry struct {
	BookID      string `json:"bookId"`
	Word        string `json:"word"`
	Explanation string `json:"explanation"`
	WrongCount  int    `json:"wrongCount"`
	AddedAt     int64  `json:"addedAt"`
	LastWrongAt int64  `json:"lastWrongAt"`
	Resolved    bool   `json:"resolved"`
}
