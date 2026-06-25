package app

import (
	"math/rand"
	"strings"
	"time"

	"github.com/yourname/wordbook-cli/internal/store"
)

func DateString(t time.Time) string {
	return t.Local().Format("2006-01-02")
}

func FindPlan(plans []store.DailyPlan, date, bookID string) (store.DailyPlan, int, bool) {
	for i, plan := range plans {
		if plan.Date == date && plan.BookID == bookID {
			return plan, i, true
		}
	}
	return store.DailyPlan{}, -1, false
}

func BuildDailyPlan(bookID string, words []store.Word, progress []store.ProgressEntry, count int, date string, now int64, rng *rand.Rand) (store.DailyPlan, int) {
	if count < 1 {
		count = 1
	}
	selected, fallbackUsed := selectPlanWords(bookID, words, progress, nil, count, rng)

	return store.DailyPlan{
		Date:        date,
		BookID:      bookID,
		TargetCount: count,
		Words:       selected,
		CreatedAt:   now,
	}, fallbackUsed
}

func AppendDailyPlan(plan store.DailyPlan, words []store.Word, progress []store.ProgressEntry, count int, rng *rand.Rand) (store.DailyPlan, int, int) {
	if count < 1 {
		count = 1
	}
	excluded := make(map[string]bool, len(plan.Words))
	for _, word := range plan.Words {
		excluded[norm(word)] = true
	}
	selected, fallbackUsed := selectPlanWords(plan.BookID, words, progress, excluded, count, rng)
	plan.Words = append(plan.Words, selected...)
	plan.TargetCount = len(plan.Words)
	return plan, len(selected), fallbackUsed
}

func selectPlanWords(bookID string, words []store.Word, progress []store.ProgressEntry, excluded map[string]bool, count int, rng *rand.Rand) ([]string, int) {
	learned := map[string]bool{}
	mastered := map[string]bool{}
	for _, item := range progress {
		if item.BookID != bookID {
			continue
		}
		key := norm(item.Word)
		if item.LearnedAt > 0 {
			learned[key] = true
		}
		if item.Status == "mastered" {
			mastered[key] = true
		}
	}

	primary := make([]store.Word, 0, len(words))
	fallback := make([]store.Word, 0, len(words))
	for _, word := range words {
		key := norm(word.Word)
		if excluded[key] {
			continue
		}
		if !learned[key] {
			primary = append(primary, word)
			continue
		}
		if !mastered[key] {
			fallback = append(fallback, word)
		}
	}
	shuffle(primary, rng)
	shuffle(fallback, rng)

	selected := make([]string, 0, count)
	for _, word := range primary {
		if len(selected) >= count {
			break
		}
		selected = append(selected, word.Word)
	}
	fallbackUsed := 0
	for _, word := range fallback {
		if len(selected) >= count {
			break
		}
		selected = append(selected, word.Word)
		fallbackUsed++
	}
	return selected, fallbackUsed
}

func WordsByText(words []store.Word, selected []string) []store.Word {
	byWord := make(map[string]store.Word, len(words))
	for _, word := range words {
		byWord[norm(word.Word)] = word
	}
	out := make([]store.Word, 0, len(selected))
	for _, text := range selected {
		if word, ok := byWord[norm(text)]; ok {
			out = append(out, word)
		}
	}
	return out
}

func HistoryWords(words []store.Word, progress []store.ProgressEntry, plans []store.DailyPlan, bookID string) []store.Word {
	selected := []string{}
	seen := map[string]bool{}
	add := func(text string) {
		key := norm(text)
		if key == "" || seen[key] {
			return
		}
		seen[key] = true
		selected = append(selected, text)
	}
	for _, item := range progress {
		if item.BookID == bookID && item.PlannedAt != "" {
			add(item.Word)
		}
	}
	for _, plan := range plans {
		if plan.BookID != bookID {
			continue
		}
		for _, word := range plan.Words {
			add(word)
		}
	}
	return WordsByText(words, selected)
}

func ShuffleWords(words []store.Word, rng *rand.Rand) []store.Word {
	out := append([]store.Word(nil), words...)
	shuffle(out, rng)
	return out
}

func FirstUnlearned(words []store.Word, progress []store.ProgressEntry, bookID string, count int) []store.Word {
	learned := map[string]bool{}
	for _, item := range progress {
		if item.BookID == bookID && item.LearnedAt > 0 {
			learned[norm(item.Word)] = true
		}
	}
	out := make([]store.Word, 0, count)
	for _, word := range words {
		if !learned[norm(word.Word)] {
			out = append(out, word)
			if len(out) >= count {
				break
			}
		}
	}
	return out
}

func MarkPlanProgress(progress []store.ProgressEntry, plan store.DailyPlan) []store.ProgressEntry {
	for _, word := range plan.Words {
		i := progressIndex(progress, plan.BookID, word)
		if i < 0 {
			progress = append(progress, store.ProgressEntry{BookID: plan.BookID, Word: word, PlannedAt: plan.Date, Status: "planned"})
			continue
		}
		if progress[i].PlannedAt == "" {
			progress[i].PlannedAt = plan.Date
		}
		if progress[i].Status == "" || progress[i].Status == "new" {
			progress[i].Status = "planned"
		}
	}
	return progress
}

func MarkLearned(progress []store.ProgressEntry, bookID, word string, now int64) []store.ProgressEntry {
	i := progressIndex(progress, bookID, word)
	if i < 0 {
		progress = append(progress, store.ProgressEntry{BookID: bookID, Word: word, LearnedAt: now, SeenCount: 1, Status: "learning"})
		return progress
	}
	progress[i].SeenCount++
	if progress[i].LearnedAt == 0 {
		progress[i].LearnedAt = now
	}
	if progress[i].Status == "" || progress[i].Status == "planned" || progress[i].Status == "new" {
		progress[i].Status = "learning"
	}
	return progress
}

func MarkTest(progress []store.ProgressEntry, bookID, word string, correct bool, now int64) []store.ProgressEntry {
	i := progressIndex(progress, bookID, word)
	if i < 0 {
		progress = append(progress, store.ProgressEntry{BookID: bookID, Word: word, Status: "tested"})
		i = len(progress) - 1
	}
	progress[i].LastTestedAt = now
	if correct {
		progress[i].TestCorrectCount++
		if progress[i].TestCorrectCount >= 3 && progress[i].TestWrongCount == 0 {
			progress[i].Status = "mastered"
		} else {
			progress[i].Status = "tested"
		}
		return progress
	}
	progress[i].TestWrongCount++
	progress[i].Status = "learning"
	return progress
}

func AddMistake(mistakes []store.MistakeEntry, bookID string, word store.Word, now int64) []store.MistakeEntry {
	for i := range mistakes {
		if mistakes[i].BookID == bookID && norm(mistakes[i].Word) == norm(word.Word) {
			mistakes[i].WrongCount++
			mistakes[i].LastWrongAt = now
			mistakes[i].Explanation = word.Explanation
			mistakes[i].Resolved = false
			return mistakes
		}
	}
	return append(mistakes, store.MistakeEntry{
		BookID:      bookID,
		Word:        word.Word,
		Explanation: word.Explanation,
		WrongCount:  1,
		AddedAt:     now,
		LastWrongAt: now,
		Resolved:    false,
	})
}

func MistakeWords(mistakes []store.MistakeEntry, bookID string) []string {
	out := []string{}
	for _, item := range mistakes {
		if item.Resolved {
			continue
		}
		if bookID != "" && item.BookID != bookID {
			continue
		}
		out = append(out, item.Word)
	}
	return out
}

func progressIndex(progress []store.ProgressEntry, bookID, word string) int {
	key := norm(word)
	for i, item := range progress {
		if item.BookID == bookID && norm(item.Word) == key {
			return i
		}
	}
	return -1
}

func norm(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}

func shuffle(words []store.Word, rng *rand.Rand) {
	if rng == nil {
		rng = rand.New(rand.NewSource(time.Now().UnixNano()))
	}
	rng.Shuffle(len(words), func(i, j int) {
		words[i], words[j] = words[j], words[i]
	})
}
