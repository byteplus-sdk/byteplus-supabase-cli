// Copyright (c) 2026 BytePlus Pte. Ltd.
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in all
// copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.
//
// SPDX-License-Identifier: MIT

package utils

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/go-errors/errors"
)

var (
	titleStyle        = lipgloss.NewStyle().MarginLeft(2)
	itemStyle         = lipgloss.NewStyle().PaddingLeft(4)
	selectedItemStyle = lipgloss.NewStyle().PaddingLeft(2).Foreground(lipgloss.Color("170"))
	paginationStyle   = list.DefaultStyles().PaginationStyle.PaddingLeft(4)
	helpStyle         = list.DefaultStyles().HelpStyle.PaddingLeft(4).PaddingBottom(1)
)

// PromptItem is exposed as prompt input, empty summary + details will be excluded.
type PromptItem struct {
	Summary string
	Details string
	Index   int
	// Label overrides the text shown to the user when non-empty. Summary stays
	// the value matched/returned by callers, so a synthetic row can carry an
	// internal sentinel in Summary while still displaying a friendly label.
	Label string
}

func (i PromptItem) displayTitle() string {
	if i.Label != "" {
		return i.Label
	}
	return i.Summary
}

func (i PromptItem) Title() string       { return i.displayTitle() }
func (i PromptItem) Description() string { return i.Details }
func (i PromptItem) FilterValue() string { return i.displayTitle() + " " + i.Details }

// Item delegate is used to finetune the list item renderer.
type itemDelegate struct{}

func (d itemDelegate) Height() int                               { return 1 }
func (d itemDelegate) Spacing() int                              { return 0 }
func (d itemDelegate) Update(msg tea.Msg, m *list.Model) tea.Cmd { return nil }
func (d itemDelegate) Render(w io.Writer, m list.Model, index int, listItem list.Item) {
	i, ok := listItem.(PromptItem)
	if !ok {
		return
	}

	str := fmt.Sprintf("%d. %s", index+1, i.displayTitle())
	if i.Details != "" {
		str += fmt.Sprintf(" [%s]", i.Details)
	}

	fn := itemStyle.Render
	if index == m.Index() {
		fn = func(s ...string) string {
			items := append([]string{"> "}, s...)
			return selectedItemStyle.Render(items...)
		}
	}

	fmt.Fprint(w, fn(str))
}

// Model is used to store state of user choices.
type model struct {
	cancel context.CancelFunc
	list   list.Model
	choice PromptItem
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.list.SetWidth(msg.Width)
		return m, nil

	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyCtrlC:
			m.cancel()
			return m, tea.Quit

		case tea.KeyEnter:
			if choice, ok := m.list.SelectedItem().(PromptItem); ok {
				m.choice = choice
			}
			return m, tea.Quit
		}
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m model) View() string {
	if m.choice.Summary != "" {
		return ""
	}
	return "\n" + m.list.View()
}

// Sentinels used as the Summary of the navigation rows injected by
// PromptPaged. They are prefixed so they cannot collide with a real resource
// id returned by the backend.
const (
	pagedNextChoice = "\x00paged-next"
	pagedPrevChoice = "\x00paged-prev"
)

// PagedPage is one fetched page handed back to PromptPaged: the prompt items to
// show plus the totals needed to decide whether more pages exist. Count is how
// many records this page holds (the len of Items before nav rows are added);
// Total is the server-reported grand total.
type PagedPage struct {
	Items []PromptItem
	Count int
	Total int
}

// PromptPaged drives an interactive picker over server-paginated data so the
// user can move in BOTH directions. fetch loads the page starting at the given
// offset; titleFn renders the prompt title for the visible window. Unlike a
// forward-only loop, it injects a "Previous page" row whenever the user is past
// the first page and remembers every offset visited, so going back always lands
// on the exact page seen before. The returned PromptItem is the user's real
// choice (navigation rows are handled internally and never returned).
func PromptPaged(
	ctx context.Context,
	fetch func(offset int) (PagedPage, error),
	titleFn func(offset, pageEnd, total int) string,
	opts ...tea.ProgramOption,
) (PromptItem, error) {
	return promptPagedWith(ctx, fetch, titleFn, func(title string, items []PromptItem) (PromptItem, error) {
		return PromptChoice(ctx, title, items, opts...)
	})
}

// promptPagedWith holds the bidirectional paging loop, with the chooser
// injected so the navigation logic can be unit tested without driving the
// bubbletea program (whose input reader cannot be shared across the multiple
// runs one paging session performs).
func promptPagedWith(
	ctx context.Context,
	fetch func(offset int) (PagedPage, error),
	titleFn func(offset, pageEnd, total int) string,
	choose func(title string, items []PromptItem) (PromptItem, error),
) (PromptItem, error) {
	// history is the stack of offsets already visited, so "Previous page" can
	// pop back to the precise window instead of guessing from the page width.
	history := []int{}
	offset := 0
	for {
		page, err := fetch(offset)
		if err != nil {
			return PromptItem{}, err
		}
		items := make([]PromptItem, 0, len(page.Items)+2)
		if len(history) > 0 {
			prevOffset := history[len(history)-1]
			items = append(items, PromptItem{
				Summary: pagedPrevChoice,
				Label:   "Previous page",
				Details: fmt.Sprintf("Load the previous page (back to offset %d)", prevOffset),
			})
		}
		items = append(items, page.Items...)
		nextOffset := offset + page.Count
		if page.Count > 0 && nextOffset < page.Total {
			items = append(items, PromptItem{
				Summary: pagedNextChoice,
				Label:   "Next page",
				Details: fmt.Sprintf("Load the next page (from offset %d, showing %d-%d of %d)", nextOffset, offset+1, nextOffset, page.Total),
			})
		}
		if len(items) == 0 {
			return PromptItem{}, errors.New("no items to choose from")
		}
		pageEnd := offset + page.Count
		choice, err := choose(titleFn(offset, pageEnd, page.Total), items)
		if err != nil {
			return PromptItem{}, err
		}
		switch choice.Summary {
		case pagedNextChoice:
			history = append(history, offset)
			offset = nextOffset
		case pagedPrevChoice:
			offset = history[len(history)-1]
			history = history[:len(history)-1]
		default:
			return choice, nil
		}
	}
}

// Prompt user to choose from a list of items, returns the chosen index.
func PromptChoice(ctx context.Context, title string, items []PromptItem, opts ...tea.ProgramOption) (PromptItem, error) {
	// Create list items
	var listItems []list.Item
	for _, v := range items {
		if strings.TrimSpace(v.FilterValue()) == "" {
			continue
		}
		listItems = append(listItems, v)
	}
	// Create list model
	height := min(len(listItems)*4, 14)
	l := list.New(listItems, itemDelegate{}, 0, height)
	l.Title = title
	l.SetShowStatusBar(false)
	l.Styles.Title = titleStyle
	l.Styles.PaginationStyle = paginationStyle
	l.Styles.HelpStyle = helpStyle
	// Create our model
	ctx, cancel := context.WithCancel(ctx)
	initial := model{cancel: cancel, list: l}
	// Interactive prompts should always be written to stderr
	opts = append(opts, tea.WithOutput(os.Stderr))
	prog := tea.NewProgram(initial, opts...)
	state, err := prog.Run()
	if err != nil {
		return initial.choice, errors.Errorf("failed to prompt choice: %w", err)
	}
	if ctx.Err() != nil {
		return initial.choice, ctx.Err()
	}
	if m, ok := state.(model); ok {
		if m.choice == initial.choice {
			return initial.choice, errors.New("user aborted")
		}
		return m.choice, nil
	}
	return initial.choice, err
}
