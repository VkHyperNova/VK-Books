package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"unicode/utf8"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/huh"
	"golang.org/x/term"
)

func (b *Books) Search(query string) error {
	query = strings.ToLower(strings.TrimSpace(query))

	var matches []Book
	for _, bk := range b.Books {
		if strings.Contains(strings.ToLower(bk.Name), query) ||
			strings.Contains(strings.ToLower(bk.Author), query) {
			matches = append(matches, bk)
		}
	}

	if len(matches) == 0 {
		fmt.Printf("\n%sNo books found for %q%s\n", Gray, query, Reset)
		return nil
	}

	if len(matches) == 1 {
		printBookCard(matches[0])
		return nil
	}

	id, err := pickBook(matches, fmt.Sprintf("Search books (%d)", len(matches)))
	if errors.Is(err, huh.ErrUserAborted) {
		return nil
	}
	if err != nil {
		return err
	}

	for _, bk := range matches {
		if bk.Id == id {
			printBookCard(bk)
			break
		}
	}
	return nil
}

func pickBook(books []Book, title string) (int, error) {
	w, _, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil || w <= 0 {
		w = 80
	}

	var chosen int
	form := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[int]().
				Title(title).
				Options(bookOptions(books, w)...).
				Filtering(true).
				Height(10).
				Value(&chosen),
		),
	).
		WithWidth(w).
		WithProgramOptions(tea.WithAltScreen()).
		WithShowHelp(w >= 75)

	if err := form.Run(); err != nil {
		return 0, err
	}
	return chosen, nil
}

func bookOptions(books []Book, w int) []huh.Option[int] {
	idW, titleW, authorW, dateW := 0, 0, 0, 0
	for _, bk := range books {
		idW = max(idW, len(strconv.Itoa(bk.Id)))
		titleW = max(titleW, utf8.RuneCountInString(bk.Name))
		authorW = max(authorW, utf8.RuneCountInString(bk.Author))
		dateW = max(dateW, utf8.RuneCountInString(bk.Date))
	}

	free := w - 13 - idW - dateW
	authorW = min(authorW, max(free/3, 8))
	titleW = min(titleW, max(free-authorW, 8))

	options := make([]huh.Option[int], len(books))
	for i, bk := range books {
		label := fmt.Sprintf("#%-*d  %s  %s  %s",
			idW, bk.Id,
			padRight(truncate(bk.Name, titleW), titleW),
			padRight(truncate(bk.Author, authorW), authorW),
			bk.Date)
		options[i] = huh.NewOption(label, bk.Id)
	}
	return options
}

func printBookCard(bk Book) {
	width := max(utf8.RuneCountInString(bk.Name), 40)

	fmt.Println(Bold + Cyan + bk.Name + Reset)
	fmt.Println(Gray + strings.Repeat("─", width) + Reset)

	row := func(label, color, value string) {
		if strings.TrimSpace(value) == "" {
			return
		}
		fmt.Printf("  %s%-9s%s %s%s%s\n", Gray, label, Reset, Bold+color, value, Reset)
	}

	row("Author", Yellow, bk.Author)
	row("Genre", Cyan, bk.Genre)
	row("Language", Cyan, bk.Language)
	row("Pages", Cyan, bk.Pages)
	row("Reads", Cyan, bk.ReadCount)
	row("Date", Cyan, bk.Date)
	row("ID", Gray, strconv.Itoa(bk.Id))

	if strings.TrimSpace(bk.Opinion) != "" {
		fmt.Printf("\n  %sOpinion%s\n", Gray, Reset)
		for _, line := range wrap(bk.Opinion, 60) {
			fmt.Println("  " + line)
		}
	}
	fmt.Println()
}

func wrap(text string, n int) []string {
	var lines []string
	line := ""
	for _, word := range strings.Fields(text) {
		switch {
		case line == "":
			line = word
		case utf8.RuneCountInString(line)+1+utf8.RuneCountInString(word) <= n:
			line += " " + word
		default:
			lines = append(lines, line)
			line = word
		}
	}
	if line != "" {
		lines = append(lines, line)
	}
	return lines
}
