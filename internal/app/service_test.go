package app

import (
	"math/rand"
	"testing"

	"github.com/yourname/wordbook-cli/internal/store"
)

func TestBuildDailyPlanExcludesLearnedWords(t *testing.T) {
	words := []store.Word{
		{Word: "alpha"},
		{Word: "bravo"},
		{Word: "charlie"},
	}
	progress := []store.ProgressEntry{
		{BookID: "default", Word: "alpha", LearnedAt: 1, Status: "learning"},
	}

	plan, fallbackUsed := BuildDailyPlan("default", words, progress, 2, "2026-05-28", 123, rand.New(rand.NewSource(1)))

	if fallbackUsed != 0 {
		t.Fatalf("fallbackUsed = %d, want 0", fallbackUsed)
	}
	if len(plan.Words) != 2 {
		t.Fatalf("len(plan.Words) = %d, want 2", len(plan.Words))
	}
	for _, word := range plan.Words {
		if word == "alpha" {
			t.Fatalf("learned word should be excluded: %v", plan.Words)
		}
	}
}

func TestAppendDailyPlanExcludesExistingWords(t *testing.T) {
	words := []store.Word{
		{Word: "alpha"},
		{Word: "bravo"},
		{Word: "charlie"},
		{Word: "delta"},
	}
	plan := store.DailyPlan{
		Date:        "2026-06-03",
		BookID:      "default",
		TargetCount: 2,
		Words:       []string{"alpha", "bravo"},
	}

	updated, appended, fallbackUsed := AppendDailyPlan(plan, words, nil, 2, rand.New(rand.NewSource(1)))

	if appended != 2 {
		t.Fatalf("appended = %d, want 2", appended)
	}
	if fallbackUsed != 0 {
		t.Fatalf("fallbackUsed = %d, want 0", fallbackUsed)
	}
	if updated.TargetCount != 4 {
		t.Fatalf("TargetCount = %d, want 4", updated.TargetCount)
	}
	if len(updated.Words) != 4 {
		t.Fatalf("len(Words) = %d, want 4", len(updated.Words))
	}
	if updated.Words[0] != "alpha" || updated.Words[1] != "bravo" {
		t.Fatalf("existing words should stay first, got %v", updated.Words)
	}
	seen := map[string]int{}
	for _, word := range updated.Words {
		seen[word]++
	}
	for _, word := range []string{"alpha", "bravo", "charlie", "delta"} {
		if seen[word] != 1 {
			t.Fatalf("word %q count = %d, want 1 in %v", word, seen[word], updated.Words)
		}
	}
}

func TestAppendDailyPlanPrefersUnlearnedWords(t *testing.T) {
	words := []store.Word{
		{Word: "alpha"},
		{Word: "bravo"},
		{Word: "charlie"},
	}
	plan := store.DailyPlan{Date: "2026-06-03", BookID: "default", Words: []string{"alpha"}}
	progress := []store.ProgressEntry{
		{BookID: "default", Word: "bravo", LearnedAt: 1, Status: "learning"},
	}

	updated, appended, fallbackUsed := AppendDailyPlan(plan, words, progress, 1, rand.New(rand.NewSource(1)))

	if appended != 1 {
		t.Fatalf("appended = %d, want 1", appended)
	}
	if fallbackUsed != 0 {
		t.Fatalf("fallbackUsed = %d, want 0", fallbackUsed)
	}
	if updated.Words[1] != "charlie" {
		t.Fatalf("expected unlearned word charlie, got %v", updated.Words)
	}
}

func TestAppendDailyPlanFallsBackToLearnedUnmasteredWords(t *testing.T) {
	words := []store.Word{
		{Word: "alpha"},
		{Word: "bravo"},
		{Word: "charlie"},
	}
	plan := store.DailyPlan{Date: "2026-06-03", BookID: "default", Words: []string{"alpha"}}
	progress := []store.ProgressEntry{
		{BookID: "default", Word: "bravo", LearnedAt: 1, Status: "learning"},
		{BookID: "default", Word: "charlie", LearnedAt: 1, Status: "mastered"},
	}

	updated, appended, fallbackUsed := AppendDailyPlan(plan, words, progress, 2, rand.New(rand.NewSource(1)))

	if appended != 1 {
		t.Fatalf("appended = %d, want 1", appended)
	}
	if fallbackUsed != 1 {
		t.Fatalf("fallbackUsed = %d, want 1", fallbackUsed)
	}
	if updated.TargetCount != 2 {
		t.Fatalf("TargetCount = %d, want 2", updated.TargetCount)
	}
	if updated.Words[1] != "bravo" {
		t.Fatalf("expected learned unmastered word bravo, got %v", updated.Words)
	}
}

func TestHistoryWordsCombinesProgressAndPlans(t *testing.T) {
	words := []store.Word{
		{Word: "alpha"},
		{Word: "bravo"},
		{Word: "charlie"},
		{Word: "delta"},
	}
	progress := []store.ProgressEntry{
		{BookID: "default", Word: "alpha", PlannedAt: "2026-06-01"},
		{BookID: "default", Word: "missing", PlannedAt: "2026-06-01"},
		{BookID: "cet4", Word: "delta", PlannedAt: "2026-06-01"},
		{BookID: "default", Word: "bravo"},
	}
	plans := []store.DailyPlan{
		{Date: "2026-06-01", BookID: "default", Words: []string{"alpha", "bravo"}},
		{Date: "2026-06-02", BookID: "default", Words: []string{"charlie", "alpha"}},
		{Date: "2026-06-02", BookID: "cet4", Words: []string{"delta"}},
	}

	history := HistoryWords(words, progress, plans, "default")

	if len(history) != 3 {
		t.Fatalf("len(history) = %d, want 3: %v", len(history), history)
	}
	for i, want := range []string{"alpha", "bravo", "charlie"} {
		if history[i].Word != want {
			t.Fatalf("history[%d] = %s, want %s in %v", i, history[i].Word, want, history)
		}
	}
}

func TestShuffleWordsKeepsOriginalAndWordSet(t *testing.T) {
	words := []store.Word{
		{Word: "alpha"},
		{Word: "bravo"},
		{Word: "charlie"},
		{Word: "delta"},
		{Word: "echo"},
	}

	shuffled := ShuffleWords(words, rand.New(rand.NewSource(5)))

	if len(shuffled) != len(words) {
		t.Fatalf("len(shuffled) = %d, want %d", len(shuffled), len(words))
	}
	for i, word := range []string{"alpha", "bravo", "charlie", "delta", "echo"} {
		if words[i].Word != word {
			t.Fatalf("original words changed: %v", words)
		}
	}
	seen := map[string]int{}
	for _, word := range shuffled {
		seen[word.Word]++
	}
	for _, word := range words {
		if seen[word.Word] != 1 {
			t.Fatalf("word %q count = %d, want 1 in %v", word.Word, seen[word.Word], shuffled)
		}
	}
	sameOrder := true
	for i := range words {
		if words[i].Word != shuffled[i].Word {
			sameOrder = false
			break
		}
	}
	if sameOrder {
		t.Fatalf("shuffle kept original order: %v", shuffled)
	}
}

func TestAddMistakeDeduplicatesByBookAndWord(t *testing.T) {
	now := int64(100)
	mistakes := AddMistake(nil, "default", store.Word{Word: "material", Explanation: "材料"}, now)
	mistakes = AddMistake(mistakes, "default", store.Word{Word: "Material", Explanation: "材料"}, now+1)

	if len(mistakes) != 1 {
		t.Fatalf("len(mistakes) = %d, want 1", len(mistakes))
	}
	if mistakes[0].WrongCount != 2 {
		t.Fatalf("WrongCount = %d, want 2", mistakes[0].WrongCount)
	}
	if mistakes[0].LastWrongAt != now+1 {
		t.Fatalf("LastWrongAt = %d, want %d", mistakes[0].LastWrongAt, now+1)
	}
}

func TestMarkLearnedSetsLearnedAtOnceAndIncrementsSeen(t *testing.T) {
	progress := []store.ProgressEntry{{BookID: "default", Word: "material", Status: "planned"}}

	progress = MarkLearned(progress, "default", "material", 100)
	progress = MarkLearned(progress, "default", "material", 200)

	if progress[0].LearnedAt != 100 {
		t.Fatalf("LearnedAt = %d, want 100", progress[0].LearnedAt)
	}
	if progress[0].SeenCount != 2 {
		t.Fatalf("SeenCount = %d, want 2", progress[0].SeenCount)
	}
	if progress[0].Status != "learning" {
		t.Fatalf("Status = %s, want learning", progress[0].Status)
	}
}
