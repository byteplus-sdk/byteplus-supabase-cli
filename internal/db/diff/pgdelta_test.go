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

package diff

import (
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestContainerRef(t *testing.T) {
	t.Run("passes empty string through", func(t *testing.T) {
		assert.Equal(t, "", containerRef(""))
	})

	t.Run("passes postgres URLs through", func(t *testing.T) {
		assert.Equal(t, "postgresql://user@host:5432/db", containerRef("postgresql://user@host:5432/db"))
		assert.Equal(t, "postgres://user@host:5432/db", containerRef("postgres://user@host:5432/db"))
	})

	t.Run("normalises Windows path separators", func(t *testing.T) {
		if runtime.GOOS != "windows" {
			t.Skip("path separator behaviour is Windows-only")
		}
		// On Windows, filepath.Join produces backslashes which the Linux
		// container cannot read; containerRef must convert them.
		ref := `supabase\.temp\pgdelta\catalog-baseline-17.6.1.106.json`
		assert.Equal(t, "/workspace/supabase/.temp/pgdelta/catalog-baseline-17.6.1.106.json", containerRef(ref))
	})

	t.Run("leaves unix paths untouched", func(t *testing.T) {
		ref := "supabase/.temp/pgdelta/catalog-baseline-17.6.1.106.json"
		assert.Equal(t, "/workspace/supabase/.temp/pgdelta/catalog-baseline-17.6.1.106.json", containerRef(ref))
	})
}
