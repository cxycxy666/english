package terminal

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"golang.org/x/term"

	"github.com/yourname/wordbook-cli/internal/store"
)

type SeenFunc func(store.Word) error

type StudyOptions struct {
	Reverse   bool
	OnMistake SeenFunc
}

func RunStudySession(in *os.File, out io.Writer, words []store.Word, options StudyOptions, onSeen SeenFunc) error {
	if len(words) == 0 {
		fmt.Fprintln(out, "no words to study")
		return nil
	}
	if !term.IsTerminal(int(in.Fd())) {
		return runLineStudy(in, out, words, options, onSeen)
	}
	oldState, err := term.MakeRaw(int(in.Fd()))
	if err != nil {
		return runLineStudy(in, out, words, options, onSeen)
	}
	defer term.Restore(int(in.Fd()), oldState)

	reader := bufio.NewReader(in)
	holdSpace := spaceHoldSupported()
	if !holdSpace {
		fmt.Fprintf(out, "space toggles %s on this terminal\n", hiddenLabel(options))
	}

	for i, word := range words {
		front, back := studySides(word, options)
		hiddenLines := hiddenLineCount(back)
		fmt.Fprintf(out, "\nword %d/%d\n\n%s\n%sEnter: next  Space: show %s  .: mistake  q: quit\n", i+1, len(words), front, blankLines(hiddenLines+1), hiddenLabel(options))
		showing := false
		markedMistake := false
		for {
			b, err := reader.ReadByte()
			if err != nil {
				return err
			}
			switch b {
			case 3:
				return errors.New("interrupted")
			case '\r', '\n':
				fmt.Fprintln(out)
				if err := onSeen(word); err != nil {
					return err
				}
				goto nextWord
			case 'q', 'Q':
				fmt.Fprintln(out)
				return nil
			case '.':
				if !markedMistake {
					marked, err := markMistake(word, options)
					if err != nil {
						return err
					}
					if marked {
						markedMistake = true
						setStatus(out, "marked mistake")
					}
				} else {
					setStatus(out, "already marked")
				}
			case ' ':
				if holdSpace {
					setHidden(out, back, hiddenLines)
					waitSpaceRelease()
					setHidden(out, "", hiddenLines)
					continue
				}
				showing = !showing
				if showing {
					setHidden(out, back, hiddenLines)
				} else {
					setHidden(out, "", hiddenLines)
				}
			}
		}
	nextWord:
	}
	return nil
}

func runLineStudy(in io.Reader, out io.Writer, words []store.Word, options StudyOptions, onSeen SeenFunc) error {
	reader := bufio.NewReader(in)
	for i, word := range words {
		front, back := studySides(word, options)
		markedMistake := false
		fmt.Fprintf(out, "\nword %d/%d\n\n%s\n", i+1, len(words), front)
		for {
			fmt.Fprintf(out, "Enter: next  space+Enter: show %s  .+Enter: mistake  q+Enter: quit\n> ", hiddenLabel(options))
			line, err := reader.ReadString('\n')
			if err != nil && !errors.Is(err, io.EOF) {
				return err
			}
			line = strings.TrimRight(line, "\r\n")
			switch strings.ToLower(strings.TrimSpace(line)) {
			case "q":
				return nil
			case "":
				if err := onSeen(word); err != nil {
					return err
				}
				goto nextWord
			case ".":
				if !markedMistake {
					marked, err := markMistake(word, options)
					if err != nil {
						return err
					}
					if marked {
						markedMistake = true
						fmt.Fprintln(out, "marked mistake")
					}
				} else {
					fmt.Fprintln(out, "already marked")
				}
			default:
				if line == " " || strings.EqualFold(strings.TrimSpace(line), "space") {
					fmt.Fprintln(out, back)
				}
			}
			if errors.Is(err, io.EOF) {
				return nil
			}
		}
	nextWord:
	}
	return nil
}

func markMistake(word store.Word, options StudyOptions) (bool, error) {
	if options.OnMistake == nil {
		return false, nil
	}
	return true, options.OnMistake(word)
}

func studySides(word store.Word, options StudyOptions) (front string, back string) {
	back = word.Explanation
	if options.Reverse {
		back = word.Word
	}
	if strings.TrimSpace(word.Phonetic) != "" {
		back = word.Phonetic + "\n" + back
	}
	if options.Reverse {
		return word.Explanation, back
	}
	return word.Word, back
}

func hiddenLabel(options StudyOptions) string {
	if options.Reverse {
		return "word"
	}
	return "meaning"
}

func hiddenLineCount(text string) int {
	if text == "" {
		return 1
	}
	return len(strings.Split(text, "\n"))
}

func blankLines(count int) string {
	if count < 1 {
		count = 1
	}
	return strings.Repeat("\n", count)
}

func setHidden(out io.Writer, text string, lineCount int) {
	if lineCount < 1 {
		lineCount = 1
	}
	parts := strings.Split(text, "\n")
	fmt.Fprintf(out, "\x1b[%dA\r", lineCount+2)
	for i := 0; i < lineCount; i++ {
		fmt.Fprint(out, "\x1b[2K")
		if text != "" && i < len(parts) {
			fmt.Fprint(out, parts[i])
		}
		if i < lineCount-1 {
			fmt.Fprint(out, "\n")
		}
	}
	fmt.Fprint(out, "\x1b[3B\r")
}

func setStatus(out io.Writer, text string) {
	fmt.Fprint(out, "\x1b[2A\r\x1b[2K")
	fmt.Fprint(out, text)
	fmt.Fprint(out, "\x1b[2B\r")
}
