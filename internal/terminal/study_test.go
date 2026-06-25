package terminal

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/yourname/wordbook-cli/internal/store"
)

func TestRunStudySessionReverseLineMode(t *testing.T) {
	input := tempInput(t, "space\n\n")
	defer input.Close()
	var out bytes.Buffer
	seen := 0

	err := RunStudySession(input, &out, []store.Word{
		{Word: "material", Phonetic: "/məˈtɪəriəl/", Explanation: "材料"},
	}, StudyOptions{Reverse: true}, func(store.Word) error {
		seen++
		return nil
	})
	if err != nil {
		t.Fatalf("RunStudySession() error = %v", err)
	}

	text := out.String()
	if !strings.Contains(text, "\n材料\n") {
		t.Fatalf("reverse mode should show explanation first, got: %q", text)
	}
	if !strings.Contains(text, "show word") {
		t.Fatalf("reverse mode should prompt to show word, got: %q", text)
	}
	if !strings.Contains(text, "material") {
		t.Fatalf("reverse mode should reveal word, got: %q", text)
	}
	if !strings.Contains(text, "/məˈtɪəriəl/") {
		t.Fatalf("reverse mode should reveal phonetic, got: %q", text)
	}
	if strings.Index(text, "Enter: next") > strings.Index(text, "/məˈtɪəriəl/") {
		t.Fatalf("reverse mode should hide phonetic before reveal, got: %q", text)
	}
	if strings.Index(text, "Enter: next") > strings.LastIndex(text, "material") {
		t.Fatalf("reverse mode should hide word before reveal, got: %q", text)
	}
	if seen != 1 {
		t.Fatalf("seen = %d, want 1", seen)
	}
}

func TestRunStudySessionRevealsPhoneticAndMeaningInNormalMode(t *testing.T) {
	input := tempInput(t, "space\n\n")
	defer input.Close()
	var out bytes.Buffer

	err := RunStudySession(input, &out, []store.Word{
		{Word: "material", Phonetic: "/məˈtɪəriəl/", Explanation: "材料"},
	}, StudyOptions{}, func(store.Word) error {
		return nil
	})
	if err != nil {
		t.Fatalf("RunStudySession() error = %v", err)
	}

	text := out.String()
	if !strings.Contains(text, "\nmaterial\n") {
		t.Fatalf("normal mode should show word first, got: %q", text)
	}
	if !strings.Contains(text, "show meaning") {
		t.Fatalf("normal mode should prompt to show meaning, got: %q", text)
	}
	if !strings.Contains(text, "/məˈtɪəriəl/") {
		t.Fatalf("normal mode should reveal phonetic, got: %q", text)
	}
	if !strings.Contains(text, "材料") {
		t.Fatalf("normal mode should reveal meaning, got: %q", text)
	}
	if strings.Index(text, "Enter: next") > strings.Index(text, "/məˈtɪəriəl/") {
		t.Fatalf("normal mode should hide phonetic before reveal, got: %q", text)
	}
	if strings.Index(text, "Enter: next") > strings.Index(text, "材料") {
		t.Fatalf("normal mode should hide meaning before reveal, got: %q", text)
	}
}

func TestRunStudySessionMarksMistakeOnceInLineMode(t *testing.T) {
	input := tempInput(t, ".\n.\n\n")
	defer input.Close()
	var out bytes.Buffer
	mistakes := 0
	seen := 0

	err := RunStudySession(input, &out, []store.Word{
		{Word: "material", Explanation: "材料"},
	}, StudyOptions{OnMistake: func(store.Word) error {
		mistakes++
		return nil
	}}, func(store.Word) error {
		seen++
		return nil
	})
	if err != nil {
		t.Fatalf("RunStudySession() error = %v", err)
	}

	text := out.String()
	if mistakes != 1 {
		t.Fatalf("mistakes = %d, want 1; output: %q", mistakes, text)
	}
	if seen != 1 {
		t.Fatalf("seen = %d, want 1; output: %q", seen, text)
	}
	if !strings.Contains(text, ".+Enter: mistake") {
		t.Fatalf("line mode should prompt mistake shortcut, got: %q", text)
	}
	if !strings.Contains(text, "marked mistake") {
		t.Fatalf("line mode should confirm mistake mark, got: %q", text)
	}
	if !strings.Contains(text, "already marked") {
		t.Fatalf("line mode should deduplicate marks per word, got: %q", text)
	}
}

func tempInput(t *testing.T, body string) *os.File {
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
