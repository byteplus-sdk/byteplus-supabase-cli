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

package pagination

import (
	"fmt"
	"io"
)

const (
	DefaultLimit     = 10
	InteractiveLimit = 20
	MaxLimit         = 100
	MaxOffset        = 100000
)

func NormalizeLimit(value int) int {
	if value <= 0 {
		return DefaultLimit
	}
	if value > MaxLimit {
		return MaxLimit
	}
	return value
}

// NormalizeListLimit applies the CLI list-flag contract: omitting --limit uses
// DefaultLimit, while explicitly passing --limit 0 requests the maximum page.
func NormalizeListLimit(value int) int {
	if value == 0 {
		return MaxLimit
	}
	if value < 0 {
		return DefaultLimit
	}
	if value > MaxLimit {
		return MaxLimit
	}
	return value
}

func ValidateOffset(value int) error {
	if value < 0 {
		return fmt.Errorf("offset must be greater than or equal to 0")
	}
	if value > MaxOffset {
		return fmt.Errorf("offset must be less than or equal to %d", MaxOffset)
	}
	return nil
}

func HasNext(offset, count, total int) bool {
	return count > 0 && offset+count < total
}

func NextOffset(offset, returnedCount int) int {
	return offset + returnedCount
}

func Slice[T any](items []T, offset, limit int) []T {
	if offset >= len(items) {
		return []T{}
	}
	end := offset + limit
	if end > len(items) {
		end = len(items)
	}
	return items[offset:end]
}

// Page is the pagination metadata attached to a server-paginated list response
// under the "pagination" key. NextOffset is the --offset value for the next
// page and is omitted when the current page is the last one.
type Page struct {
	Offset     int `json:"offset" toml:"offset" yaml:"offset"`
	Limit      int `json:"limit" toml:"limit" yaml:"limit"`
	Total      int `json:"total" toml:"total" yaml:"total"`
	Count      int `json:"count" toml:"count" yaml:"count"`
	NextOffset int `json:"next_offset,omitempty" toml:"next_offset,omitempty" yaml:"next_offset,omitempty"`
}

// NewPage builds pagination metadata for one page. count is how many records
// this page holds, total is the server-reported grand total.
func NewPage(offset, count, total, limit int) Page {
	page := Page{
		Offset: offset,
		Limit:  limit,
		Total:  total,
		Count:  count,
	}
	if HasNext(offset, count, total) {
		page.NextOffset = NextOffset(offset, count)
	}
	return page
}

// ListOutput is the single JSON/YAML/TOML schema every server-paginated list
// command emits. It is a flat envelope — the records live under "items" (never
// a resource-specific key), the pagination cursor fields sit alongside them,
// and next_offset is present only when another page remains. Keeping one shape
// across projects/workspaces/branches lets a machine consumer parse any list
// the same way instead of special-casing each command.
type ListOutput struct {
	Items      any  `json:"items" toml:"items" yaml:"items"`
	Count      int  `json:"count" toml:"count" yaml:"count"`
	Total      int  `json:"total" toml:"total" yaml:"total"`
	Limit      int  `json:"limit" toml:"limit" yaml:"limit"`
	Offset     int  `json:"offset" toml:"offset" yaml:"offset"`
	NextOffset *int `json:"next_offset,omitempty" toml:"next_offset,omitempty" yaml:"next_offset,omitempty"`
}

// NewListOutput wraps one page of records in the shared ListOutput envelope.
// items must be a slice; count is derived from its length so callers cannot
// report a count that disagrees with the data. next_offset is set only when the
// server reports more rows beyond this page.
func NewListOutput(items any, offset, count, total, limit int) ListOutput {
	out := ListOutput{
		Items:  items,
		Count:  count,
		Total:  total,
		Limit:  limit,
		Offset: offset,
	}
	if HasNext(offset, count, total) {
		next := NextOffset(offset, count)
		out.NextOffset = &next
	}
	return out
}

// FprintFooter writes a one-line summary of a list page to w (stderr). It
// always reports the total so every list command surfaces it in pretty output.
// When the backend paginates and more rows remain, it also tells the user how
// to fetch the next page with --offset/--limit; otherwise it just states how
// many of the total were shown. noun is the plural resource name, e.g.
// "projects" or "branches"; scope is an optional trailing qualifier such as
// "in project aidap_demo" (pass "" for none).
func FprintFooter(w io.Writer, noun, scope string, offset, count, total, limit int) {
	where := ""
	if scope != "" {
		where = " " + scope
	}
	if HasNext(offset, count, total) {
		next := NextOffset(offset, count)
		remaining := total - next
		fmt.Fprintf(
			w,
			"Showing %d of %d %s%s (offset=%d, limit=%d). %d remaining; use --offset %d --limit %d to fetch the next page.\n",
			count,
			total,
			noun,
			where,
			offset,
			limit,
			remaining,
			next,
			limit,
		)
		return
	}
	fmt.Fprintf(w, "Showing %d of %d %s%s.\n", count, total, noun, where)
}

func FprintUnknownTotalFooter(w io.Writer, noun string, offset, count, limit int, hasNext bool) {
	if hasNext {
		next := offset + count
		fmt.Fprintf(w,
			"Showing %d %s (offset=%d, limit=%d). More results are available; use --offset %d --limit %d to fetch the next page.\n",
			count, noun, offset, limit, next, limit)
		return
	}
	fmt.Fprintf(w, "Showing %d %s (offset=%d, limit=%d).\n", count, noun, offset, limit)
}
