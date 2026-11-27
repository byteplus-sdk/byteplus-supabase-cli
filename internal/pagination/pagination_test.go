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
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNormalizeLimit(t *testing.T) {
	assert.Equal(t, DefaultLimit, NormalizeLimit(0))
	assert.Equal(t, DefaultLimit, NormalizeLimit(-1))
	assert.Equal(t, 25, NormalizeLimit(25))
	assert.Equal(t, MaxLimit, NormalizeLimit(MaxLimit+1))
}

func TestNormalizeListLimit(t *testing.T) {
	assert.Equal(t, MaxLimit, NormalizeListLimit(0))
	assert.Equal(t, DefaultLimit, NormalizeListLimit(-1))
	assert.Equal(t, 25, NormalizeListLimit(25))
	assert.Equal(t, MaxLimit, NormalizeListLimit(MaxLimit+1))
}

func TestPaginationContractConstants(t *testing.T) {
	assert.Equal(t, 10, DefaultLimit)
	assert.Equal(t, 100, MaxLimit)
	assert.Equal(t, 100000, MaxOffset)
}

func TestValidateOffset(t *testing.T) {
	assert.NoError(t, ValidateOffset(0))
	assert.NoError(t, ValidateOffset(MaxOffset))
	assert.Error(t, ValidateOffset(-1))
	assert.Error(t, ValidateOffset(MaxOffset+1))
}

func TestPageProgression(t *testing.T) {
	assert.True(t, HasNext(0, 10, 20))
	assert.False(t, HasNext(10, 10, 20))
	assert.False(t, HasNext(0, 0, 20))
	assert.Equal(t, 10, NextOffset(0, 10))
}

func TestSlice(t *testing.T) {
	items := []string{"a", "b", "c"}
	assert.Equal(t, []string{"a"}, Slice(items, 0, 1))
	assert.Equal(t, []string{"b", "c"}, Slice(items, 1, 10))
	assert.Empty(t, Slice(items, 3, 10))
}

func TestNewPage(t *testing.T) {
	t.Run("sets next offset when more pages remain", func(t *testing.T) {
		assert.Equal(t, Page{Offset: 0, Limit: 10, Total: 17, Count: 10, NextOffset: 10}, NewPage(0, 10, 17, 10))
	})
	t.Run("omits next offset on the last page", func(t *testing.T) {
		assert.Equal(t, Page{Offset: 10, Limit: 10, Total: 17, Count: 7}, NewPage(10, 7, 17, 10))
	})
	t.Run("omits next offset when the page is empty", func(t *testing.T) {
		assert.Equal(t, Page{Offset: 20, Limit: 10, Total: 17, Count: 0}, NewPage(20, 0, 17, 10))
	})
}

func TestNewListOutput(t *testing.T) {
	t.Run("wraps items under the shared envelope with a next cursor", func(t *testing.T) {
		out := NewListOutput([]string{"a", "b"}, 0, 2, 5, 10)
		assert.Equal(t, []string{"a", "b"}, out.Items)
		assert.Equal(t, 2, out.Count)
		assert.Equal(t, 5, out.Total)
		assert.Equal(t, 10, out.Limit)
		assert.Equal(t, 0, out.Offset)
		if assert.NotNil(t, out.NextOffset) {
			assert.Equal(t, 2, *out.NextOffset)
		}
	})
	t.Run("omits next offset on the last page", func(t *testing.T) {
		out := NewListOutput([]string{"a"}, 4, 1, 5, 10)
		assert.Nil(t, out.NextOffset)
	})
}

func TestFprintFooter(t *testing.T) {
	t.Run("prints next page instruction when more remain", func(t *testing.T) {
		var buf bytes.Buffer
		FprintFooter(&buf, "projects", "", 0, 10, 32, 10)
		assert.Equal(t,
			"Showing 10 of 32 projects (offset=0, limit=10). 22 remaining; use --offset 10 --limit 10 to fetch the next page.\n",
			buf.String())
	})
	t.Run("prints the exact single-item project hint", func(t *testing.T) {
		var buf bytes.Buffer
		FprintFooter(&buf, "projects", "", 0, 1, 5, 1)
		assert.Equal(t,
			"Showing 1 of 5 projects (offset=0, limit=1). 4 remaining; use --offset 1 --limit 1 to fetch the next page.\n",
			buf.String())
	})
	t.Run("prints only the total on the last page", func(t *testing.T) {
		var buf bytes.Buffer
		FprintFooter(&buf, "computes", "", 0, 3, 3, 10)
		assert.Equal(t, "Showing 3 of 3 computes.\n", buf.String())
	})
	t.Run("includes the scope qualifier", func(t *testing.T) {
		var buf bytes.Buffer
		FprintFooter(&buf, "branches", "in workspace ws-1", 0, 2, 2, 10)
		assert.Equal(t, "Showing 2 of 2 branches in workspace ws-1.\n", buf.String())
	})
}

func TestFprintUnknownTotalFooter(t *testing.T) {
	var buf bytes.Buffer
	FprintUnknownTotalFooter(&buf, "objects", 0, 10, 10, true)
	assert.Equal(t,
		"Showing 10 objects (offset=0, limit=10). More results are available; use --offset 10 --limit 10 to fetch the next page.\n",
		buf.String())
}
