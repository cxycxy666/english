package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

type sourceEntry struct {
	Word         string              `json:"word"`
	Translations []sourceTranslation `json:"translations"`
}

type sourceTranslation struct {
	Translation string `json:"translation"`
	Type        string `json:"type"`
}

type targetWord struct {
	ID             int      `json:"id"`
	Word           string   `json:"word"`
	Phonetic       string   `json:"phonetic,omitempty"`
	SourceLanguage string   `json:"sourceLanguage"`
	TargetLanguage string   `json:"targetLanguage"`
	Explanation    string   `json:"explanation"`
	Tags           []string `json:"tags"`
	CreatedAt      int64    `json:"createdAt"`
}

type wordbookMeta struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Path        string `json:"path"`
	Description string `json:"description,omitempty"`
	Enabled     bool   `json:"enabled"`
}

type bookSpec struct {
	SourceFile  string
	ID          string
	Name        string
	Path        string
	Description string
}

var specs = []bookSpec{
	{
		SourceFile:  "1-初中-顺序.json",
		ID:          "kylebing_junior",
		Name:        "KyleBing 初中",
		Path:        "wordbooks/kylebing-junior.json",
		Description: "导入自 KyleBing/english-vocabulary：初中词库",
	},
	{
		SourceFile:  "2-高中-顺序.json",
		ID:          "kylebing_senior",
		Name:        "KyleBing 高中",
		Path:        "wordbooks/kylebing-senior.json",
		Description: "导入自 KyleBing/english-vocabulary：高中词库",
	},
	{
		SourceFile:  "3-CET4-顺序.json",
		ID:          "kylebing_cet4",
		Name:        "KyleBing CET4",
		Path:        "wordbooks/kylebing-cet4.json",
		Description: "导入自 KyleBing/english-vocabulary：四级词库",
	},
	{
		SourceFile:  "4-CET6-顺序.json",
		ID:          "kylebing_cet6",
		Name:        "KyleBing CET6",
		Path:        "wordbooks/kylebing-cet6.json",
		Description: "导入自 KyleBing/english-vocabulary：六级词库",
	},
	{
		SourceFile:  "5-考研-顺序.json",
		ID:          "kylebing_kaoyan",
		Name:        "KyleBing 考研",
		Path:        "wordbooks/kylebing-kaoyan.json",
		Description: "导入自 KyleBing/english-vocabulary：考研词库",
	},
	{
		SourceFile:  "6-托福-顺序.json",
		ID:          "kylebing_toefl",
		Name:        "KyleBing TOEFL",
		Path:        "wordbooks/kylebing-toefl.json",
		Description: "导入自 KyleBing/english-vocabulary：托福词库",
	},
	{
		SourceFile:  "7-SAT-顺序.json",
		ID:          "kylebing_sat",
		Name:        "KyleBing SAT",
		Path:        "wordbooks/kylebing-sat.json",
		Description: "导入自 KyleBing/english-vocabulary：SAT 词库",
	},
}

func main() {
	root := flag.String("root", ".", "project root")
	sourceDir := flag.String("source", "", "source json directory")
	flag.Parse()

	if strings.TrimSpace(*sourceDir) == "" {
		candidate := filepath.Join(*root, ".tmp_kylebing_english_vocabulary", "json")
		if _, err := os.Stat(candidate); err == nil {
			*sourceDir = candidate
		} else {
			exitf("missing source json directory: pass -source or clone KyleBing/english-vocabulary into %s", candidate)
		}
	}

	if err := os.MkdirAll(filepath.Join(*root, "wordbooks"), 0o755); err != nil {
		exitf("create wordbooks dir: %v", err)
	}

	createdAt := time.Now().UnixMilli()
	imported := make([]wordbookMeta, 0, len(specs))
	for _, spec := range specs {
		words, err := convertBook(filepath.Join(*sourceDir, spec.SourceFile), createdAt)
		if err != nil {
			exitf("convert %s: %v", spec.SourceFile, err)
		}
		if err := saveJSON(filepath.Join(*root, filepath.FromSlash(spec.Path)), words); err != nil {
			exitf("save %s: %v", spec.Path, err)
		}
		fmt.Printf("imported %-18s %6d words -> %s\n", spec.ID, len(words), spec.Path)
		imported = append(imported, wordbookMeta{
			ID:          spec.ID,
			Name:        spec.Name,
			Path:        spec.Path,
			Description: spec.Description,
			Enabled:     true,
		})
	}

	indexPath := filepath.Join(*root, "wordbooks.index.json")
	index, err := loadIndex(indexPath)
	if err != nil {
		exitf("load index: %v", err)
	}
	index = mergeIndex(index, imported)
	if err := saveJSON(indexPath, index); err != nil {
		exitf("save index: %v", err)
	}

	fmt.Printf("updated wordbook index with %d imported books\n", len(imported))
}

func convertBook(path string, createdAt int64) ([]targetWord, error) {
	var entries []sourceEntry
	if err := loadJSON(path, &entries); err != nil {
		return nil, err
	}

	seen := make(map[string]int, len(entries))
	out := make([]targetWord, 0, len(entries))
	for _, entry := range entries {
		word := strings.TrimSpace(entry.Word)
		if word == "" {
			continue
		}
		explanation := buildExplanation(entry.Translations)
		if explanation == "" {
			continue
		}

		key := strings.ToLower(word)
		if idx, ok := seen[key]; ok {
			out[idx].Explanation = mergeExplanation(out[idx].Explanation, explanation)
			continue
		}

		out = append(out, targetWord{
			ID:             len(out) + 1,
			Word:           word,
			SourceLanguage: "en",
			TargetLanguage: "zh-CN",
			Explanation:    explanation,
			Tags:           []string{},
			CreatedAt:      createdAt,
		})
		seen[key] = len(out) - 1
	}
	return out, nil
}

func buildExplanation(items []sourceTranslation) string {
	parts := make([]string, 0, len(items))
	seen := make(map[string]struct{}, len(items))
	for _, item := range items {
		translation := strings.TrimSpace(item.Translation)
		if translation == "" {
			continue
		}
		part := translation
		if wordType := strings.TrimSpace(item.Type); wordType != "" {
			part = wordType + " " + translation
		}
		if _, ok := seen[part]; ok {
			continue
		}
		seen[part] = struct{}{}
		parts = append(parts, part)
	}
	return strings.Join(parts, "；")
}

func mergeExplanation(existing, incoming string) string {
	if existing == incoming || incoming == "" {
		return existing
	}
	parts := strings.Split(existing, "；")
	for _, part := range strings.Split(incoming, "；") {
		part = strings.TrimSpace(part)
		if part == "" || slices.Contains(parts, part) {
			continue
		}
		parts = append(parts, part)
	}
	return strings.Join(parts, "；")
}

func loadIndex(path string) ([]wordbookMeta, error) {
	var index []wordbookMeta
	err := loadJSON(path, &index)
	if err == nil {
		return index, nil
	}
	if errors.Is(err, os.ErrNotExist) {
		return []wordbookMeta{}, nil
	}
	return nil, err
}

func mergeIndex(existing []wordbookMeta, imported []wordbookMeta) []wordbookMeta {
	byID := make(map[string]wordbookMeta, len(existing)+len(imported))
	for _, meta := range existing {
		byID[meta.ID] = meta
	}
	for _, meta := range imported {
		byID[meta.ID] = meta
	}

	order := []string{"default", "popular", "cet4"}
	for _, meta := range imported {
		order = append(order, meta.ID)
	}
	order = append(order, "custom")

	merged := make([]wordbookMeta, 0, len(byID))
	seen := make(map[string]struct{}, len(byID))
	for _, id := range order {
		meta, ok := byID[id]
		if !ok {
			continue
		}
		merged = append(merged, meta)
		seen[id] = struct{}{}
	}
	for _, meta := range existing {
		if _, ok := seen[meta.ID]; ok {
			continue
		}
		merged = append(merged, meta)
		seen[meta.ID] = struct{}{}
	}
	for _, meta := range imported {
		if _, ok := seen[meta.ID]; ok {
			continue
		}
		merged = append(merged, meta)
		seen[meta.ID] = struct{}{}
	}
	return merged
}

func loadJSON(path string, out any) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	decoder := json.NewDecoder(file)
	if err := decoder.Decode(out); err != nil {
		return fmt.Errorf("decode %s: %w", path, err)
	}
	return nil
}

func saveJSON(path string, data any) error {
	body, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}
	body = append(body, '\n')
	return os.WriteFile(path, body, 0o644)
}

func exitf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}
