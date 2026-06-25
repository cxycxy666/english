package store

import (
	"os"
	"testing"
)

func TestValidateWordsRejectsDuplicateWords(t *testing.T) {
	words := []Word{
		{ID: 1, Word: "material", SourceLanguage: "en", TargetLanguage: "zh-CN", Explanation: "材料", Tags: []string{}, CreatedAt: 1},
		{ID: 2, Word: "Material", SourceLanguage: "en", TargetLanguage: "zh-CN", Explanation: "材料", Tags: []string{}, CreatedAt: 2},
	}

	if err := ValidateWords(words); err == nil {
		t.Fatal("ValidateWords returned nil, want duplicate error")
	}
}

func TestValidateWordsAcceptsEmptyWordbook(t *testing.T) {
	if err := ValidateWords(nil); err != nil {
		t.Fatalf("ValidateWords(nil) = %v, want nil", err)
	}
}

func TestEnsureBaseFilesIncludesImportedWordbooks(t *testing.T) {
	root := t.TempDir()
	store := New(root)

	if err := store.EnsureBaseFiles(); err != nil {
		t.Fatalf("EnsureBaseFiles() error = %v", err)
	}

	index, err := store.LoadIndex()
	if err != nil {
		t.Fatalf("LoadIndex() error = %v", err)
	}

	wantIDs := []string{
		"default",
		"popular",
		"cet4",
		"kylebing_junior",
		"kylebing_senior",
		"kylebing_cet4",
		"kylebing_cet6",
		"kylebing_kaoyan",
		"kylebing_toefl",
		"kylebing_sat",
		"custom",
	}
	seen := make(map[string]bool, len(index))
	for _, meta := range index {
		seen[meta.ID] = true
		if _, err := os.Stat(store.Resolve(meta.Path)); err != nil {
			t.Fatalf("wordbook file missing for %s: %v", meta.ID, err)
		}
	}
	for _, id := range wantIDs {
		if !seen[id] {
			t.Fatalf("index missing %q in %v", id, index)
		}
	}
}
