package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	IndexFile    = "wordbooks.index.json"
	ProgressFile = "progress.json"
	PlansFile    = "daily-plans.json"
	MistakesFile = "mistakes.json"
)

type Store struct {
	Root string
}

func New(root string) *Store {
	if strings.TrimSpace(root) == "" {
		root = "."
	}
	return &Store{Root: root}
}

func (s *Store) Resolve(path string) string {
	if filepath.IsAbs(path) {
		return path
	}
	return filepath.Join(s.Root, filepath.FromSlash(path))
}

func defaultIndex() []WordbookMeta {
	return []WordbookMeta{
		{ID: "default", Name: "默认词库", Path: "wordbook.json", Description: "当前已有本地词库", Enabled: true},
		{ID: "popular", Name: "热门单词", Path: "wordbooks/popular.json", Description: "热门常用英语词汇", Enabled: true},
		{ID: "cet4", Name: "四级必考词", Path: "wordbooks/cet4.json", Description: "大学英语四级高频核心词汇", Enabled: true},
		{ID: "kylebing_junior", Name: "KyleBing 初中", Path: "wordbooks/kylebing-junior.json", Description: "导入自 KyleBing/english-vocabulary：初中词库", Enabled: true},
		{ID: "kylebing_senior", Name: "KyleBing 高中", Path: "wordbooks/kylebing-senior.json", Description: "导入自 KyleBing/english-vocabulary：高中词库", Enabled: true},
		{ID: "kylebing_cet4", Name: "KyleBing CET4", Path: "wordbooks/kylebing-cet4.json", Description: "导入自 KyleBing/english-vocabulary：四级词库", Enabled: true},
		{ID: "kylebing_cet6", Name: "KyleBing CET6", Path: "wordbooks/kylebing-cet6.json", Description: "导入自 KyleBing/english-vocabulary：六级词库", Enabled: true},
		{ID: "kylebing_kaoyan", Name: "KyleBing 考研", Path: "wordbooks/kylebing-kaoyan.json", Description: "导入自 KyleBing/english-vocabulary：考研词库", Enabled: true},
		{ID: "kylebing_toefl", Name: "KyleBing TOEFL", Path: "wordbooks/kylebing-toefl.json", Description: "导入自 KyleBing/english-vocabulary：托福词库", Enabled: true},
		{ID: "kylebing_sat", Name: "KyleBing SAT", Path: "wordbooks/kylebing-sat.json", Description: "导入自 KyleBing/english-vocabulary：SAT 词库", Enabled: true},
		{ID: "custom", Name: "自定义词库", Path: "wordbooks/custom.json", Description: "用户自定义词汇", Enabled: true},
	}
}

func defaultWordbookFiles() []string {
	paths := make([]string, 0, len(defaultIndex()))
	for _, meta := range defaultIndex() {
		paths = append(paths, meta.Path)
	}
	return paths
}

func (s *Store) EnsureBaseFiles() error {
	if err := os.MkdirAll(s.Resolve("wordbooks"), 0o755); err != nil {
		return err
	}
	for _, path := range defaultWordbookFiles() {
		if err := writeIfMissing(s.Resolve(path), []byte("[]\n")); err != nil {
			return err
		}
	}
	for _, path := range []string{ProgressFile, PlansFile, MistakesFile} {
		if err := writeIfMissing(s.Resolve(path), []byte("[]\n")); err != nil {
			return err
		}
	}
	if _, err := os.Stat(s.Resolve(IndexFile)); errors.Is(err, os.ErrNotExist) {
		return s.SaveIndex(defaultIndex())
	}
	return nil
}

func writeIfMissing(path string, body []byte) error {
	if _, err := os.Stat(path); err == nil {
		return nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, body, 0o644)
}

func (s *Store) LoadIndex() ([]WordbookMeta, error) {
	var out []WordbookMeta
	if err := loadJSON(s.Resolve(IndexFile), &out); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return defaultIndex(), nil
		}
		return nil, err
	}
	return out, nil
}

func (s *Store) SaveIndex(index []WordbookMeta) error {
	return saveJSON(s.Resolve(IndexFile), index)
}

func (s *Store) FindBook(id string) (WordbookMeta, error) {
	index, err := s.LoadIndex()
	if err != nil {
		return WordbookMeta{}, err
	}
	for _, meta := range index {
		if meta.ID == id && meta.Enabled {
			return meta, nil
		}
	}
	return WordbookMeta{}, fmt.Errorf("wordbook not found: %s", id)
}

func (s *Store) LoadBookByID(id string) (WordbookMeta, []Word, error) {
	meta, err := s.FindBook(id)
	if err != nil {
		return WordbookMeta{}, nil, err
	}
	words, err := s.LoadBook(meta)
	return meta, words, err
}

func (s *Store) LoadBook(meta WordbookMeta) ([]Word, error) {
	var out []Word
	if err := loadJSON(s.Resolve(meta.Path), &out); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("wordbook not found: %s", meta.Path)
		}
		return nil, err
	}
	if err := ValidateWords(out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Store) SaveBook(meta WordbookMeta, words []Word) error {
	if err := ValidateWords(words); err != nil {
		return err
	}
	return saveJSON(s.Resolve(meta.Path), words)
}

func (s *Store) LoadProgress() ([]ProgressEntry, error) {
	var out []ProgressEntry
	err := loadJSONArrayOrEmpty(s.Resolve(ProgressFile), &out)
	return out, err
}

func (s *Store) SaveProgress(progress []ProgressEntry) error {
	return saveJSON(s.Resolve(ProgressFile), progress)
}

func (s *Store) LoadPlans() ([]DailyPlan, error) {
	var out []DailyPlan
	err := loadJSONArrayOrEmpty(s.Resolve(PlansFile), &out)
	return out, err
}

func (s *Store) SavePlans(plans []DailyPlan) error {
	return saveJSON(s.Resolve(PlansFile), plans)
}

func (s *Store) LoadMistakes() ([]MistakeEntry, error) {
	var out []MistakeEntry
	err := loadJSONArrayOrEmpty(s.Resolve(MistakesFile), &out)
	return out, err
}

func (s *Store) SaveMistakes(mistakes []MistakeEntry) error {
	return saveJSON(s.Resolve(MistakesFile), mistakes)
}

func ValidateWords(words []Word) error {
	seen := make(map[string]struct{}, len(words))
	for _, item := range words {
		key := strings.ToLower(strings.TrimSpace(item.Word))
		if item.ID == 0 || key == "" || item.SourceLanguage == "" || item.TargetLanguage == "" || strings.TrimSpace(item.Explanation) == "" || item.Tags == nil || item.CreatedAt == 0 {
			return fmt.Errorf("invalid word item: %s", item.Word)
		}
		if _, ok := seen[key]; ok {
			return fmt.Errorf("duplicate word: %s", item.Word)
		}
		seen[key] = struct{}{}
	}
	return nil
}

func loadJSONArrayOrEmpty[T any](path string, out *[]T) error {
	if err := loadJSON(path, out); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			*out = []T{}
			return nil
		}
		return err
	}
	if *out == nil {
		*out = []T{}
	}
	return nil
}

func loadJSON(path string, out any) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	decoder := json.NewDecoder(file)
	if err := decoder.Decode(out); err != nil {
		return fmt.Errorf("invalid json: %s: %w", path, err)
	}
	return nil
}

func saveJSON(path string, data any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	body, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}
	body = append(body, '\n')
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, body, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
