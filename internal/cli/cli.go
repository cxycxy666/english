package cli

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"math/rand"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/yourname/wordbook-cli/internal/app"
	"github.com/yourname/wordbook-cli/internal/store"
	"github.com/yourname/wordbook-cli/internal/terminal"
)

type CLI struct {
	store *store.Store
	in    io.Reader
	out   io.Writer
	err   io.Writer
}

func New(root string, in io.Reader, out io.Writer, err io.Writer) *CLI {
	return &CLI{
		store: store.New(root),
		in:    in,
		out:   out,
		err:   err,
	}
}

func (c *CLI) Run(args []string) error {
	if len(args) == 0 {
		c.printUsage()
		return nil
	}
	switch args[0] {
	case "help", "-h", "--help":
		c.printUsage()
		return nil
	case "init":
		return c.cmdInit(args[1:])
	case "list":
		return c.cmdList(args[1:])
	case "plan":
		return c.cmdPlan(args[1:])
	case "study":
		return c.cmdStudy(args[1:])
	case "test":
		return c.cmdTest(args[1:])
	case "mistakes":
		return c.cmdMistakes(args[1:])
	case "review":
		return c.cmdReview(args[1:])
	case "search":
		return c.cmdSearch(args[1:])
	case "add":
		return c.cmdAdd(args[1:])
	case "stats":
		return c.cmdStats(args[1:])
	case "check":
		return c.cmdCheck(args[1:])
	default:
		return fmt.Errorf("unknown command: %s", args[0])
	}
}

func (c *CLI) printUsage() {
	fmt.Fprintln(c.out, "wb - quiet command-line wordbook")
	fmt.Fprintln(c.out)
	fmt.Fprintln(c.out, "usage:")
	fmt.Fprintln(c.out, "  wb init")
	fmt.Fprintln(c.out, "  wb list")
	fmt.Fprintln(c.out, "  wb plan --book default --count 20")
	fmt.Fprintln(c.out, "  wb study --book default --today")
	fmt.Fprintln(c.out, "  wb study --book default --history")
	fmt.Fprintln(c.out, "  wb test --book default --today")
	fmt.Fprintln(c.out, "  wb test --book default --history")
	fmt.Fprintln(c.out, "  wb test --mistakes")
	fmt.Fprintln(c.out, "  wb mistakes")
	fmt.Fprintln(c.out, "  wb review --book default --history")
	fmt.Fprintln(c.out, "  wb search material")
	fmt.Fprintln(c.out, "  wb add --book custom")
	fmt.Fprintln(c.out, "  wb stats --book default")
	fmt.Fprintln(c.out, "  wb check --book default")
}

func (c *CLI) cmdInit(args []string) error {
	fs := flag.NewFlagSet("init", flag.ContinueOnError)
	fs.SetOutput(c.err)
	if err := fs.Parse(args); err != nil {
		return err
	}
	if err := c.store.EnsureBaseFiles(); err != nil {
		return err
	}
	fmt.Fprintln(c.out, "initialized")
	return nil
}

func (c *CLI) cmdList(args []string) error {
	fs := flag.NewFlagSet("list", flag.ContinueOnError)
	fs.SetOutput(c.err)
	all := fs.Bool("all", false, "show disabled wordbooks")
	if err := fs.Parse(args); err != nil {
		return err
	}
	index, err := c.store.LoadIndex()
	if err != nil {
		return err
	}
	for _, meta := range index {
		if !meta.Enabled && !*all {
			continue
		}
		count := 0
		words, err := c.store.LoadBook(meta)
		if err == nil {
			count = len(words)
		}
		fmt.Fprintf(c.out, "%-8s %-12s %d words\n", meta.ID, meta.Name, count)
	}
	return nil
}

func (c *CLI) cmdPlan(args []string) error {
	fs := flag.NewFlagSet("plan", flag.ContinueOnError)
	fs.SetOutput(c.err)
	bookID := fs.String("book", "default", "wordbook id")
	count := fs.Int("count", 0, "word count")
	force := fs.Bool("force", false, "recreate today's plan")
	appendPlan := fs.Bool("append", false, "append words to an existing plan")
	date := fs.String("date", app.DateString(time.Now()), "plan date YYYY-MM-DD")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *appendPlan && *force {
		return errors.New("append and force cannot be used together")
	}
	if err := c.store.EnsureBaseFiles(); err != nil {
		return err
	}
	_, words, err := c.store.LoadBookByID(*bookID)
	if err != nil {
		return err
	}
	if *count == 0 {
		prompt := "how many words today: "
		if *appendPlan {
			prompt = "how many words to append: "
		}
		n, err := c.askInt(prompt)
		if err != nil {
			return err
		}
		*count = n
	}
	if *count < 1 {
		return errors.New("count must be greater than 0")
	}
	plans, err := c.store.LoadPlans()
	if err != nil {
		return err
	}
	if existing, idx, ok := app.FindPlan(plans, *date, *bookID); ok {
		if *appendPlan {
			progress, err := c.store.LoadProgress()
			if err != nil {
				return err
			}
			updated, appended, fallbackUsed := app.AppendDailyPlan(existing, words, progress, *count, rand.New(rand.NewSource(time.Now().UnixNano())))
			progress = app.MarkPlanProgress(progress, store.DailyPlan{
				Date:   updated.Date,
				BookID: updated.BookID,
				Words:  updated.Words[len(existing.Words):],
			})
			plans[idx] = updated
			if err := c.store.SavePlans(plans); err != nil {
				return err
			}
			if err := c.store.SaveProgress(progress); err != nil {
				return err
			}
			fmt.Fprintf(c.out, "appended plan: %s %s +%d words, %d total\n", updated.Date, updated.BookID, appended, len(updated.Words))
			if appended < *count {
				fmt.Fprintf(c.out, "requested %d words, appended %d\n", *count, appended)
			}
			if fallbackUsed > 0 {
				fmt.Fprintf(c.out, "filled with %d learned words\n", fallbackUsed)
			}
			return nil
		}
		if !*force {
			fmt.Fprintf(c.out, "existing plan: %s %s %d words\n", existing.Date, existing.BookID, len(existing.Words))
			return nil
		}
		plans = append(plans[:idx], plans[idx+1:]...)
	} else if *appendPlan {
		return fmt.Errorf("daily plan not found: run wb plan --book %s", *bookID)
	}
	progress, err := c.store.LoadProgress()
	if err != nil {
		return err
	}
	now := time.Now().UnixMilli()
	plan, fallbackUsed := app.BuildDailyPlan(*bookID, words, progress, *count, *date, now, rand.New(rand.NewSource(time.Now().UnixNano())))
	progress = app.MarkPlanProgress(progress, plan)
	plans = append(plans, plan)
	if err := c.store.SavePlans(plans); err != nil {
		return err
	}
	if err := c.store.SaveProgress(progress); err != nil {
		return err
	}
	fmt.Fprintf(c.out, "created plan: %s %s %d words\n", plan.Date, plan.BookID, len(plan.Words))
	if fallbackUsed > 0 {
		fmt.Fprintf(c.out, "filled with %d learned words\n", fallbackUsed)
	}
	return nil
}

func (c *CLI) cmdStudy(args []string) error {
	fs := flag.NewFlagSet("study", flag.ContinueOnError)
	fs.SetOutput(c.err)
	bookID := fs.String("book", "default", "wordbook id")
	today := fs.Bool("today", false, "study today's plan")
	limit := fs.Int("limit", 20, "fallback word count")
	mistakesOnly := fs.Bool("mistakes", false, "study mistakes")
	history := fs.Bool("history", false, "study history")
	reverse := fs.Bool("reverse", false, "show meaning first and hide word")
	date := fs.String("date", app.DateString(time.Now()), "plan date YYYY-MM-DD")
	dateProvided := hasFlag(args, "date")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *history && (*today || dateProvided || *mistakesOnly) {
		return errors.New("history cannot be used with today/date/mistakes")
	}
	useDailyPlan := *today || dateProvided
	if err := c.store.EnsureBaseFiles(); err != nil {
		return err
	}
	_, bookWords, err := c.store.LoadBookByID(*bookID)
	if err != nil {
		return err
	}
	progress, err := c.store.LoadProgress()
	if err != nil {
		return err
	}
	words, err := c.studyWords(*bookID, bookWords, progress, useDailyPlan, *mistakesOnly, *history, *date, *limit)
	if err != nil {
		return err
	}
	if *history && len(words) == 0 {
		fmt.Fprintln(c.out, "no history words")
		return nil
	}
	if shouldShuffleStudyWords(useDailyPlan, *history, *mistakesOnly) {
		words = app.ShuffleWords(words, nil)
	}
	options := terminal.StudyOptions{
		Reverse: *reverse,
		OnMistake: func(word store.Word) error {
			return c.saveMistake(*bookID, word)
		},
	}
	inFile, ok := c.in.(*os.File)
	if !ok {
		return terminal.RunStudySession(os.Stdin, c.out, words, options, func(word store.Word) error {
			return c.saveLearned(*bookID, word)
		})
	}
	return terminal.RunStudySession(inFile, c.out, words, options, func(word store.Word) error {
		return c.saveLearned(*bookID, word)
	})
}

func shouldShuffleStudyWords(useDailyPlan, history, mistakesOnly bool) bool {
	return useDailyPlan || history || mistakesOnly
}

func (c *CLI) studyWords(bookID string, bookWords []store.Word, progress []store.ProgressEntry, today, mistakesOnly, history bool, date string, limit int) ([]store.Word, error) {
	if mistakesOnly {
		mistakes, err := c.store.LoadMistakes()
		if err != nil {
			return nil, err
		}
		return app.WordsByText(bookWords, app.MistakeWords(mistakes, bookID)), nil
	}
	if history {
		plans, err := c.store.LoadPlans()
		if err != nil {
			return nil, err
		}
		return app.HistoryWords(bookWords, progress, plans, bookID), nil
	}
	if today {
		plans, err := c.store.LoadPlans()
		if err != nil {
			return nil, err
		}
		plan, _, ok := app.FindPlan(plans, date, bookID)
		if !ok {
			return nil, fmt.Errorf("daily plan not found: run wb plan --book %s", bookID)
		}
		return app.WordsByText(bookWords, plan.Words), nil
	}
	return app.FirstUnlearned(bookWords, progress, bookID, limit), nil
}

func (c *CLI) saveLearned(bookID string, word store.Word) error {
	progress, err := c.store.LoadProgress()
	if err != nil {
		return err
	}
	progress = app.MarkLearned(progress, bookID, word.Word, time.Now().UnixMilli())
	return c.store.SaveProgress(progress)
}

func (c *CLI) cmdTest(args []string) error {
	fs := flag.NewFlagSet("test", flag.ContinueOnError)
	fs.SetOutput(c.err)
	bookID := fs.String("book", "default", "wordbook id")
	today := fs.Bool("today", false, "test today's plan")
	mistakesOnly := fs.Bool("mistakes", false, "test mistakes")
	history := fs.Bool("history", false, "test history")
	limit := fs.Int("limit", 20, "fallback word count")
	date := fs.String("date", app.DateString(time.Now()), "plan date YYYY-MM-DD")
	dateProvided := hasFlag(args, "date")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *history && (*today || dateProvided || *mistakesOnly) {
		return errors.New("history cannot be used with today/date/mistakes")
	}
	useDailyPlan := *today || dateProvided
	if err := c.store.EnsureBaseFiles(); err != nil {
		return err
	}
	_, bookWords, err := c.store.LoadBookByID(*bookID)
	if err != nil {
		return err
	}
	progress, err := c.store.LoadProgress()
	if err != nil {
		return err
	}
	words, err := c.studyWords(*bookID, bookWords, progress, useDailyPlan, *mistakesOnly, *history, *date, *limit)
	if err != nil {
		return err
	}
	if *history && len(words) == 0 {
		fmt.Fprintln(c.out, "no history words")
		return nil
	}
	return c.runTest(*bookID, words)
}

func (c *CLI) runTest(bookID string, words []store.Word) error {
	if len(words) == 0 {
		fmt.Fprintln(c.out, "no words to test")
		return nil
	}
	reader := bufio.NewReader(c.in)
	for i, word := range words {
		fmt.Fprintf(c.out, "\ntest %d/%d\n\n%s\nmeaning:\n> ", i+1, len(words), word.Word)
		if _, err := reader.ReadString('\n'); err != nil && !errors.Is(err, io.EOF) {
			return err
		}
		fmt.Fprintf(c.out, "answer: %s\n", word.Explanation)
		fmt.Fprint(c.out, "[y] correct  [n] wrong/add mistake  [s] skip  [q] quit\n> ")
		choice, err := reader.ReadString('\n')
		if err != nil && !errors.Is(err, io.EOF) {
			return err
		}
		switch strings.ToLower(strings.TrimSpace(choice)) {
		case "y":
			if err := c.saveTest(bookID, word, true); err != nil {
				return err
			}
		case "n":
			if err := c.saveTest(bookID, word, false); err != nil {
				return err
			}
			if err := c.saveMistake(bookID, word); err != nil {
				return err
			}
		case "s":
		case "q":
			return nil
		default:
			fmt.Fprintln(c.out, "skipped")
		}
		if errors.Is(err, io.EOF) {
			return nil
		}
	}
	return nil
}

func (c *CLI) saveTest(bookID string, word store.Word, correct bool) error {
	progress, err := c.store.LoadProgress()
	if err != nil {
		return err
	}
	progress = app.MarkTest(progress, bookID, word.Word, correct, time.Now().UnixMilli())
	return c.store.SaveProgress(progress)
}

func (c *CLI) saveMistake(bookID string, word store.Word) error {
	mistakes, err := c.store.LoadMistakes()
	if err != nil {
		return err
	}
	mistakes = app.AddMistake(mistakes, bookID, word, time.Now().UnixMilli())
	return c.store.SaveMistakes(mistakes)
}

func (c *CLI) cmdMistakes(args []string) error {
	fs := flag.NewFlagSet("mistakes", flag.ContinueOnError)
	fs.SetOutput(c.err)
	bookID := fs.String("book", "", "wordbook id")
	if err := fs.Parse(args); err != nil {
		return err
	}
	mistakes, err := c.store.LoadMistakes()
	if err != nil {
		return err
	}
	count := 0
	for _, item := range mistakes {
		if item.Resolved {
			continue
		}
		if *bookID != "" && item.BookID != *bookID {
			continue
		}
		count++
	}
	fmt.Fprintf(c.out, "mistakes: %d\n", count)
	for _, item := range mistakes {
		if item.Resolved {
			continue
		}
		if *bookID != "" && item.BookID != *bookID {
			continue
		}
		fmt.Fprintf(c.out, "%-16s wrong: %d\n", item.Word, item.WrongCount)
	}
	return nil
}

func (c *CLI) cmdReview(args []string) error {
	fs := flag.NewFlagSet("review", flag.ContinueOnError)
	fs.SetOutput(c.err)
	bookID := fs.String("book", "default", "wordbook id")
	mistakesOnly := fs.Bool("mistakes", false, "review mistakes")
	history := fs.Bool("history", false, "review history")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *history && *mistakesOnly {
		return errors.New("history cannot be used with today/date/mistakes")
	}
	if *history {
		return c.cmdStudy([]string{"--book", *bookID, "--history"})
	}
	if *mistakesOnly {
		return c.cmdStudy([]string{"--book", *bookID, "--mistakes"})
	}
	return c.cmdStudy([]string{"--book", *bookID})
}

func (c *CLI) cmdSearch(args []string) error {
	bookID, queryArgs, err := extractStringFlag(args, "book")
	if err != nil {
		return err
	}
	query := strings.TrimSpace(strings.Join(queryArgs, " "))
	if query == "" {
		return errors.New("missing search word")
	}
	index, err := c.store.LoadIndex()
	if err != nil {
		return err
	}
	found := false
	for _, meta := range index {
		if !meta.Enabled {
			continue
		}
		if bookID != "" && meta.ID != bookID {
			continue
		}
		words, err := c.store.LoadBook(meta)
		if err != nil {
			return err
		}
		for _, word := range words {
			if strings.EqualFold(word.Word, query) {
				fmt.Fprintln(c.out, word.Word)
				if strings.TrimSpace(word.Phonetic) != "" {
					fmt.Fprintf(c.out, "phonetic: %s\n", word.Phonetic)
				}
				fmt.Fprintf(c.out, "explanation: %s\n", word.Explanation)
				fmt.Fprintf(c.out, "book: %s\n", meta.ID)
				if len(word.Tags) == 0 {
					fmt.Fprintln(c.out, "tags: -")
				} else {
					fmt.Fprintf(c.out, "tags: %s\n", strings.Join(word.Tags, ","))
				}
				found = true
			}
		}
	}
	if !found {
		fmt.Fprintf(c.out, "not found: %s\n", query)
	}
	return nil
}

func (c *CLI) cmdAdd(args []string) error {
	fs := flag.NewFlagSet("add", flag.ContinueOnError)
	fs.SetOutput(c.err)
	bookID := fs.String("book", "custom", "wordbook id")
	wordText := fs.String("word", "", "word")
	phonetic := fs.String("phonetic", "", "phonetic")
	explanation := fs.String("explanation", "", "explanation")
	tagsText := fs.String("tags", "", "comma-separated tags")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if err := c.store.EnsureBaseFiles(); err != nil {
		return err
	}
	if *bookID != "custom" {
		return errors.New("add is only allowed for custom wordbook")
	}
	meta, words, err := c.store.LoadBookByID(*bookID)
	if err != nil {
		return err
	}
	reader := bufio.NewReader(c.in)
	if strings.TrimSpace(*wordText) == "" {
		fmt.Fprint(c.out, "word: ")
		value, err := reader.ReadString('\n')
		if err != nil && !errors.Is(err, io.EOF) {
			return err
		}
		*wordText = strings.TrimSpace(value)
	}
	if strings.TrimSpace(*explanation) == "" {
		fmt.Fprint(c.out, "explanation: ")
		value, err := reader.ReadString('\n')
		if err != nil && !errors.Is(err, io.EOF) {
			return err
		}
		*explanation = strings.TrimSpace(value)
	}
	if strings.TrimSpace(*wordText) == "" || strings.TrimSpace(*explanation) == "" {
		return errors.New("word and explanation are required")
	}
	for _, item := range words {
		if strings.EqualFold(item.Word, *wordText) {
			return fmt.Errorf("word already exists: %s", *wordText)
		}
	}
	nextID := 1
	for _, item := range words {
		if item.ID >= nextID {
			nextID = item.ID + 1
		}
	}
	tags := splitTags(*tagsText)
	words = append(words, store.Word{
		ID:             nextID,
		Word:           strings.TrimSpace(*wordText),
		Phonetic:       strings.TrimSpace(*phonetic),
		SourceLanguage: "en",
		TargetLanguage: "zh-CN",
		Explanation:    strings.TrimSpace(*explanation),
		Tags:           tags,
		CreatedAt:      time.Now().UnixMilli(),
	})
	if err := c.store.SaveBook(meta, words); err != nil {
		return err
	}
	fmt.Fprintf(c.out, "added to %s\n", *bookID)
	return nil
}

func (c *CLI) cmdStats(args []string) error {
	fs := flag.NewFlagSet("stats", flag.ContinueOnError)
	fs.SetOutput(c.err)
	bookID := fs.String("book", "default", "wordbook id")
	date := fs.String("date", app.DateString(time.Now()), "date YYYY-MM-DD")
	if err := fs.Parse(args); err != nil {
		return err
	}
	_, words, err := c.store.LoadBookByID(*bookID)
	if err != nil {
		return err
	}
	plans, err := c.store.LoadPlans()
	if err != nil {
		return err
	}
	progress, err := c.store.LoadProgress()
	if err != nil {
		return err
	}
	mistakes, err := c.store.LoadMistakes()
	if err != nil {
		return err
	}
	plannedToday := 0
	if plan, _, ok := app.FindPlan(plans, *date, *bookID); ok {
		plannedToday = len(plan.Words)
	}
	learnedTotal, testedTotal, mastered := 0, 0, 0
	for _, item := range progress {
		if item.BookID != *bookID {
			continue
		}
		if item.LearnedAt > 0 {
			learnedTotal++
		}
		if item.TestCorrectCount+item.TestWrongCount > 0 {
			testedTotal++
		}
		if item.Status == "mastered" {
			mastered++
		}
	}
	mistakeCount := 0
	for _, item := range mistakes {
		if item.BookID == *bookID && !item.Resolved {
			mistakeCount++
		}
	}
	fmt.Fprintf(c.out, "book: %s\n", *bookID)
	fmt.Fprintf(c.out, "total: %d\n", len(words))
	fmt.Fprintf(c.out, "planned today: %d\n", plannedToday)
	fmt.Fprintf(c.out, "learned total: %d\n", learnedTotal)
	fmt.Fprintf(c.out, "tested total: %d\n", testedTotal)
	fmt.Fprintf(c.out, "mistakes: %d\n", mistakeCount)
	fmt.Fprintf(c.out, "mastered: %d\n", mastered)
	return nil
}

func (c *CLI) cmdCheck(args []string) error {
	fs := flag.NewFlagSet("check", flag.ContinueOnError)
	fs.SetOutput(c.err)
	bookID := fs.String("book", "", "wordbook id")
	if err := fs.Parse(args); err != nil {
		return err
	}
	index, err := c.store.LoadIndex()
	if err != nil {
		return err
	}
	total := 0
	for _, meta := range index {
		if *bookID != "" && meta.ID != *bookID {
			continue
		}
		words, err := c.store.LoadBook(meta)
		if err != nil {
			return err
		}
		fmt.Fprintf(c.out, "%s: ok (%d words)\n", meta.ID, len(words))
		total++
	}
	if total == 0 {
		return fmt.Errorf("wordbook not found: %s", *bookID)
	}
	return nil
}

func (c *CLI) askInt(prompt string) (int, error) {
	fmt.Fprint(c.out, prompt)
	reader := bufio.NewReader(c.in)
	line, err := reader.ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return 0, err
	}
	value, err := strconv.Atoi(strings.TrimSpace(line))
	if err != nil {
		return 0, errors.New("invalid number")
	}
	return value, nil
}

func splitTags(value string) []string {
	if strings.TrimSpace(value) == "" {
		return []string{}
	}
	parts := strings.Split(value, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			out = append(out, part)
		}
	}
	sort.Strings(out)
	return out
}

func extractStringFlag(args []string, name string) (string, []string, error) {
	long := "--" + name
	valuePrefix := long + "="
	value := ""
	rest := make([]string, 0, len(args))
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == long:
			if i+1 >= len(args) {
				return "", nil, fmt.Errorf("missing value for %s", long)
			}
			value = args[i+1]
			i++
		case strings.HasPrefix(arg, valuePrefix):
			value = strings.TrimPrefix(arg, valuePrefix)
		default:
			rest = append(rest, arg)
		}
	}
	return value, rest, nil
}

func hasFlag(args []string, name string) bool {
	long := "--" + name
	prefix := long + "="
	for _, arg := range args {
		if arg == long || strings.HasPrefix(arg, prefix) {
			return true
		}
	}
	return false
}
