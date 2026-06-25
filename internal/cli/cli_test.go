package cli

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yourname/wordbook-cli/internal/app"
	"github.com/yourname/wordbook-cli/internal/store"
)

func TestPlanAppendAddsWordsToExistingPlan(t *testing.T) {
	root := tempRootWithWords(t, []store.Word{
		{ID: 1, Word: "alpha", SourceLanguage: "en", TargetLanguage: "zh-CN", Explanation: "A", Tags: []string{}, CreatedAt: 1},
		{ID: 2, Word: "bravo", SourceLanguage: "en", TargetLanguage: "zh-CN", Explanation: "B", Tags: []string{}, CreatedAt: 1},
		{ID: 3, Word: "charlie", SourceLanguage: "en", TargetLanguage: "zh-CN", Explanation: "C", Tags: []string{}, CreatedAt: 1},
		{ID: 4, Word: "delta", SourceLanguage: "en", TargetLanguage: "zh-CN", Explanation: "D", Tags: []string{}, CreatedAt: 1},
		{ID: 5, Word: "echo", SourceLanguage: "en", TargetLanguage: "zh-CN", Explanation: "E", Tags: []string{}, CreatedAt: 1},
	})

	if _, _, err := runCLI(t, root, "plan", "--book", "default", "--count", "3", "--date", "2026-06-03"); err != nil {
		t.Fatalf("create plan error = %v", err)
	}
	initial := loadPlan(t, root, "2026-06-03", "default")
	out, _, err := runCLI(t, root, "plan", "--book", "default", "--count", "2", "--date", "2026-06-03", "--append")
	if err != nil {
		t.Fatalf("append plan error = %v", err)
	}

	updated := loadPlan(t, root, "2026-06-03", "default")
	if !strings.Contains(out, "appended plan: 2026-06-03 default +2 words, 5 total") {
		t.Fatalf("append output = %q", out)
	}
	if updated.TargetCount != 5 {
		t.Fatalf("TargetCount = %d, want 5", updated.TargetCount)
	}
	if len(updated.Words) != 5 {
		t.Fatalf("len(Words) = %d, want 5", len(updated.Words))
	}
	for i, word := range initial.Words {
		if updated.Words[i] != word {
			t.Fatalf("existing plan order changed: before %v after %v", initial.Words, updated.Words)
		}
	}
	seen := map[string]int{}
	for _, word := range updated.Words {
		seen[word]++
	}
	for word, count := range seen {
		if count != 1 {
			t.Fatalf("duplicate word %q in %v", word, updated.Words)
		}
	}
	progress, err := store.New(root).LoadProgress()
	if err != nil {
		t.Fatal(err)
	}
	if len(progress) != 5 {
		t.Fatalf("len(progress) = %d, want 5", len(progress))
	}
}

func TestPlanAppendRequiresExistingPlan(t *testing.T) {
	root := tempRootWithWords(t, []store.Word{
		{ID: 1, Word: "alpha", SourceLanguage: "en", TargetLanguage: "zh-CN", Explanation: "A", Tags: []string{}, CreatedAt: 1},
	})

	_, _, err := runCLI(t, root, "plan", "--book", "default", "--count", "1", "--date", "2026-06-03", "--append")
	if err == nil || !strings.Contains(err.Error(), "daily plan not found") {
		t.Fatalf("append missing plan error = %v, want daily plan not found", err)
	}
}

func TestPlanAppendAndForceConflict(t *testing.T) {
	root := t.TempDir()

	_, _, err := runCLI(t, root, "plan", "--book", "default", "--count", "1", "--append", "--force")
	if err == nil || !strings.Contains(err.Error(), "append and force cannot be used together") {
		t.Fatalf("append force conflict error = %v", err)
	}
}

func TestPlanExistingPlanBehaviorUnchanged(t *testing.T) {
	root := tempRootWithWords(t, []store.Word{
		{ID: 1, Word: "alpha", SourceLanguage: "en", TargetLanguage: "zh-CN", Explanation: "A", Tags: []string{}, CreatedAt: 1},
		{ID: 2, Word: "bravo", SourceLanguage: "en", TargetLanguage: "zh-CN", Explanation: "B", Tags: []string{}, CreatedAt: 1},
		{ID: 3, Word: "charlie", SourceLanguage: "en", TargetLanguage: "zh-CN", Explanation: "C", Tags: []string{}, CreatedAt: 1},
	})

	if _, _, err := runCLI(t, root, "plan", "--book", "default", "--count", "2", "--date", "2026-06-03"); err != nil {
		t.Fatalf("create plan error = %v", err)
	}
	out, _, err := runCLI(t, root, "plan", "--book", "default", "--count", "1", "--date", "2026-06-03")
	if err != nil {
		t.Fatalf("reuse plan error = %v", err)
	}

	plan := loadPlan(t, root, "2026-06-03", "default")
	if !strings.Contains(out, "existing plan: 2026-06-03 default 2 words") {
		t.Fatalf("existing output = %q", out)
	}
	if len(plan.Words) != 2 {
		t.Fatalf("len(Words) = %d, want 2", len(plan.Words))
	}
}

func TestStudyHistoryUsesPlannedWords(t *testing.T) {
	root := tempRootWithWords(t, []store.Word{
		{ID: 1, Word: "alpha", SourceLanguage: "en", TargetLanguage: "zh-CN", Explanation: "A", Tags: []string{}, CreatedAt: 1},
		{ID: 2, Word: "bravo", SourceLanguage: "en", TargetLanguage: "zh-CN", Explanation: "B", Tags: []string{}, CreatedAt: 1},
	})
	if _, _, err := runCLI(t, root, "plan", "--book", "default", "--count", "2", "--date", "2026-06-03"); err != nil {
		t.Fatalf("create plan error = %v", err)
	}
	input := tempInputFile(t, "q\n")
	defer input.Close()

	out, _, err := runCLIWithInput(t, root, input, "study", "--book", "default", "--history")
	if err != nil {
		t.Fatalf("study history error = %v", err)
	}

	if !strings.Contains(out, "word 1/2") {
		t.Fatalf("study history output = %q", out)
	}
	if !strings.Contains(out, "alpha") && !strings.Contains(out, "bravo") {
		t.Fatalf("study history should show a planned word, got %q", out)
	}
}

func TestTestHistoryUsesPlannedWords(t *testing.T) {
	root := tempRootWithWords(t, []store.Word{
		{ID: 1, Word: "alpha", SourceLanguage: "en", TargetLanguage: "zh-CN", Explanation: "A", Tags: []string{}, CreatedAt: 1},
	})
	if _, _, err := runCLI(t, root, "plan", "--book", "default", "--count", "1", "--date", "2026-06-03"); err != nil {
		t.Fatalf("create plan error = %v", err)
	}

	out, _, err := runCLIWithInput(t, root, strings.NewReader("A\ns\n"), "test", "--book", "default", "--history")
	if err != nil {
		t.Fatalf("test history error = %v", err)
	}

	if !strings.Contains(out, "test 1/1") || !strings.Contains(out, "alpha") {
		t.Fatalf("test history output = %q", out)
	}
}

func TestReviewHistoryUsesStudyMode(t *testing.T) {
	root := tempRootWithWords(t, []store.Word{
		{ID: 1, Word: "alpha", SourceLanguage: "en", TargetLanguage: "zh-CN", Explanation: "A", Tags: []string{}, CreatedAt: 1},
	})
	if _, _, err := runCLI(t, root, "plan", "--book", "default", "--count", "1", "--date", "2026-06-03"); err != nil {
		t.Fatalf("create plan error = %v", err)
	}
	input := tempInputFile(t, "q\n")
	defer input.Close()

	out, _, err := runCLIWithInput(t, root, input, "review", "--book", "default", "--history")
	if err != nil {
		t.Fatalf("review history error = %v", err)
	}

	if !strings.Contains(out, "word 1/1") || !strings.Contains(out, "alpha") {
		t.Fatalf("review history output = %q", out)
	}
}

func TestHistoryConflictsWithTodayAndMistakes(t *testing.T) {
	root := tempRootWithWords(t, []store.Word{
		{ID: 1, Word: "alpha", SourceLanguage: "en", TargetLanguage: "zh-CN", Explanation: "A", Tags: []string{}, CreatedAt: 1},
	})

	_, _, err := runCLI(t, root, "study", "--book", "default", "--history", "--today")
	if err == nil || !strings.Contains(err.Error(), "history cannot be used with today/date/mistakes") {
		t.Fatalf("study conflict error = %v", err)
	}
	_, _, err = runCLI(t, root, "test", "--book", "default", "--history", "--mistakes")
	if err == nil || !strings.Contains(err.Error(), "history cannot be used with today/date/mistakes") {
		t.Fatalf("test conflict error = %v", err)
	}
}

func TestStudyShortcutAddsCurrentWordToMistakes(t *testing.T) {
	root := tempRootWithWords(t, []store.Word{
		{ID: 1, Word: "alpha", SourceLanguage: "en", TargetLanguage: "zh-CN", Explanation: "A", Tags: []string{}, CreatedAt: 1},
	})
	if _, _, err := runCLI(t, root, "plan", "--book", "default", "--count", "1", "--date", "2026-06-03"); err != nil {
		t.Fatalf("create plan error = %v", err)
	}
	input := tempInputFile(t, ".\n.\n\n")
	defer input.Close()

	out, _, err := runCLIWithInput(t, root, input, "study", "--book", "default", "--date", "2026-06-03")
	if err != nil {
		t.Fatalf("study error = %v", err)
	}

	mistakes, err := store.New(root).LoadMistakes()
	if err != nil {
		t.Fatal(err)
	}
	if len(mistakes) != 1 {
		t.Fatalf("len(mistakes) = %d, want 1; output: %q", len(mistakes), out)
	}
	if mistakes[0].Word != "alpha" {
		t.Fatalf("mistake word = %s, want alpha", mistakes[0].Word)
	}
	if mistakes[0].WrongCount != 1 {
		t.Fatalf("WrongCount = %d, want 1", mistakes[0].WrongCount)
	}
	if !strings.Contains(out, "marked mistake") || !strings.Contains(out, "already marked") {
		t.Fatalf("study output should confirm mark and dedupe, got %q", out)
	}
}

func TestShouldShuffleStudyWords(t *testing.T) {
	cases := []struct {
		name         string
		useDailyPlan bool
		history      bool
		mistakesOnly bool
		want         bool
	}{
		{name: "plain fallback", want: false},
		{name: "daily plan", useDailyPlan: true, want: true},
		{name: "history", history: true, want: true},
		{name: "mistakes", mistakesOnly: true, want: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := shouldShuffleStudyWords(tc.useDailyPlan, tc.history, tc.mistakesOnly)
			if got != tc.want {
				t.Fatalf("shouldShuffleStudyWords() = %v, want %v", got, tc.want)
			}
		})
	}
}

func runCLI(t *testing.T, root string, args ...string) (string, string, error) {
	t.Helper()
	return runCLIWithInput(t, root, strings.NewReader(""), args...)
}

func runCLIWithInput(t *testing.T, root string, in io.Reader, args ...string) (string, string, error) {
	t.Helper()
	var out bytes.Buffer
	var errOut bytes.Buffer
	err := New(root, in, &out, &errOut).Run(args)
	return out.String(), errOut.String(), err
}

func tempRootWithWords(t *testing.T, words []store.Word) string {
	t.Helper()
	root := t.TempDir()
	body, err := json.MarshalIndent(words, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	body = append(body, '\n')
	if err := os.WriteFile(filepath.Join(root, "wordbook.json"), body, 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

func tempInputFile(t *testing.T, body string) *os.File {
	t.Helper()
	file, err := os.CreateTemp(t.TempDir(), "input-*.txt")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := file.WriteString(body); err != nil {
		t.Fatal(err)
	}
	if _, err := file.Seek(0, 0); err != nil {
		t.Fatal(err)
	}
	return file
}

func loadPlan(t *testing.T, root, date, bookID string) store.DailyPlan {
	t.Helper()
	plans, err := store.New(root).LoadPlans()
	if err != nil {
		t.Fatal(err)
	}
	plan, _, ok := app.FindPlan(plans, date, bookID)
	if !ok {
		t.Fatalf("plan not found: %s %s in %v", date, bookID, plans)
	}
	return plan
}
