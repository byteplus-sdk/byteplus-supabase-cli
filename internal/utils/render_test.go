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
	"regexp"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestFormatTimeLocalHasSingleTimezone(t *testing.T) {
	ts := time.Date(2026, time.July, 31, 10, 0, 0, 0, time.UTC)

	// The layout must carry exactly one timezone token. The old
	// "-0700 MST" layout printed the numeric offset twice for zones without a
	// symbolic name (e.g. "+0800 +08"); assert that no such duplication leaks
	// through in any local zone by checking the rendered shape.
	for _, name := range []string{"Asia/Singapore", "America/New_York", "UTC"} {
		loc, err := time.LoadLocation(name)
		if err != nil {
			t.Skipf("timezone %s unavailable: %v", name, err)
		}
		got := FormatTimeLocal(ts.In(loc))
		// Expect "2006-01-02 15:04:05 -0700" and nothing after the offset.
		re := regexp.MustCompile(`^\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2} [+-]\d{4}$`)
		assert.Regexp(t, re, got, "unexpected format for %s", name)
	}
}

func TestFormatTimeIsUTC(t *testing.T) {
	ts := time.Date(2026, time.July, 31, 10, 30, 0, 0, time.FixedZone("X", 8*3600))
	assert.Equal(t, "2026-07-31 02:30:00", FormatTime(ts))
}
