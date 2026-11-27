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
	"testing"

	"github.com/go-errors/errors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// pagedFetch returns a fetch func that serves one record per page from ids,
// reporting the grand total so promptPagedWith renders the navigation rows. It
// records every offset it is asked for so a test can assert the pages actually
// visited.
func pagedFetch(ids []string, visited *[]int) func(int) (PagedPage, error) {
	return func(offset int) (PagedPage, error) {
		*visited = append(*visited, offset)
		if offset >= len(ids) {
			return PagedPage{Items: nil, Count: 0, Total: len(ids)}, nil
		}
		return PagedPage{
			Items: []PromptItem{{Summary: ids[offset], Details: "detail " + ids[offset]}},
			Count: 1,
			Total: len(ids),
		}, nil
	}
}

func pagedTitle(offset, pageEnd, total int) string { return "Select" }

// scriptedChooser replays a fixed sequence of selections. Each script entry is
// matched against the offered items by Summary, so "\x00paged-next" picks the
// injected next-page row; a plain id picks that record. It fails the test if
// the loop asks for more choices than scripted or a scripted id is not offered.
func scriptedChooser(t *testing.T, script []string) func(string, []PromptItem) (PromptItem, error) {
	t.Helper()
	i := 0
	return func(_ string, items []PromptItem) (PromptItem, error) {
		require.Less(t, i, len(script), "chooser called more times than scripted")
		want := script[i]
		i++
		for _, item := range items {
			if item.Summary == want {
				return item, nil
			}
		}
		t.Fatalf("scripted choice %q not offered; items=%v", want, items)
		return PromptItem{}, nil
	}
}

func TestPromptPaged(t *testing.T) {
	ctx := context.Background()

	t.Run("selects an item on the first page", func(t *testing.T) {
		var visited []int
		choice, err := promptPagedWith(
			ctx,
			pagedFetch([]string{"a", "b", "c"}, &visited),
			pagedTitle,
			scriptedChooser(t, []string{"a"}),
		)
		require.NoError(t, err)
		assert.Equal(t, "a", choice.Summary)
		assert.Equal(t, []int{0}, visited)
	})

	t.Run("first page shows no previous-page row", func(t *testing.T) {
		var visited []int
		var firstPage []PromptItem
		_, err := promptPagedWith(
			ctx,
			pagedFetch([]string{"a", "b"}, &visited),
			pagedTitle,
			func(_ string, items []PromptItem) (PromptItem, error) {
				firstPage = items
				return items[0], nil // select "a"
			},
		)
		require.NoError(t, err)
		// Only the record and the next-page row, never a previous-page row.
		require.Len(t, firstPage, 2)
		assert.Equal(t, "a", firstPage[0].Summary)
		assert.Equal(t, pagedNextChoice, firstPage[1].Summary)
	})

	t.Run("pages forward then back to the first page", func(t *testing.T) {
		var visited []int
		// page 0 -> Next (offset 0->1); page 1 -> Prev (offset 1->0); page 0 -> a
		choice, err := promptPagedWith(
			ctx,
			pagedFetch([]string{"a", "b", "c"}, &visited),
			pagedTitle,
			scriptedChooser(t, []string{pagedNextChoice, pagedPrevChoice, "a"}),
		)
		require.NoError(t, err)
		assert.Equal(t, "a", choice.Summary)
		// Proves we advanced to page 1 and then returned to page 0.
		assert.Equal(t, []int{0, 1, 0}, visited)
	})

	t.Run("second page offers both previous and next rows", func(t *testing.T) {
		var visited []int
		var secondPage []PromptItem
		call := 0
		_, err := promptPagedWith(
			ctx,
			pagedFetch([]string{"a", "b", "c"}, &visited),
			pagedTitle,
			func(_ string, items []PromptItem) (PromptItem, error) {
				call++
				if call == 1 {
					return items[len(items)-1], nil // Next -> go to page 1
				}
				secondPage = items
				return items[1], nil // select the middle record "b"
			},
		)
		require.NoError(t, err)
		require.Len(t, secondPage, 3)
		assert.Equal(t, pagedPrevChoice, secondPage[0].Summary)
		assert.Equal(t, "b", secondPage[1].Summary)
		assert.Equal(t, pagedNextChoice, secondPage[2].Summary)
	})

	t.Run("last page hides the next-page row", func(t *testing.T) {
		var visited []int
		var lastPage []PromptItem
		call := 0
		_, err := promptPagedWith(
			ctx,
			pagedFetch([]string{"a", "b"}, &visited),
			pagedTitle,
			func(_ string, items []PromptItem) (PromptItem, error) {
				call++
				if call == 1 {
					return items[len(items)-1], nil // Next -> page 1 (last page)
				}
				lastPage = items
				return items[1], nil // select "b"
			},
		)
		require.NoError(t, err)
		// Last page: previous-page row + record, but no next-page row.
		require.Len(t, lastPage, 2)
		assert.Equal(t, pagedPrevChoice, lastPage[0].Summary)
		assert.Equal(t, "b", lastPage[1].Summary)
	})

	t.Run("propagates fetch errors", func(t *testing.T) {
		errBoom := errors.New("boom")
		_, err := promptPagedWith(
			ctx,
			func(int) (PagedPage, error) { return PagedPage{}, errBoom },
			pagedTitle,
			func(string, []PromptItem) (PromptItem, error) { return PromptItem{}, nil },
		)
		assert.ErrorIs(t, err, errBoom)
	})

	t.Run("errors when the first page is empty", func(t *testing.T) {
		_, err := promptPagedWith(
			ctx,
			func(int) (PagedPage, error) { return PagedPage{Items: nil, Count: 0, Total: 0}, nil },
			pagedTitle,
			func(string, []PromptItem) (PromptItem, error) { return PromptItem{}, nil },
		)
		assert.ErrorContains(t, err, "no items to choose from")
	})
}
