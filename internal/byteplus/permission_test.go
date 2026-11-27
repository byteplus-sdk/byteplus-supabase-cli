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

package byteplus

import (
	"net/http"
	"testing"

	"github.com/byteplus-sdk/byteplus-go-sdk-v2/byteplus/bytepluserr"
	"github.com/go-errors/errors"
	"github.com/stretchr/testify/assert"
)

func TestIsPermissionDenied(t *testing.T) {
	t.Run("detects the gateway refusing a project", func(t *testing.T) {
		// The real shape: DescribeWorkspaces on a project the user can see but
		// has no resource permission on.
		err := bytepluserr.NewRequestFailure(
			bytepluserr.New("-1", "no resource permission", nil),
			http.StatusForbidden,
			"req-forbidden",
		)
		assert.True(t, IsPermissionDenied(err))
		// Callers wrap before the enumeration loop sees it.
		assert.True(t, IsPermissionDenied(errors.Errorf("failed to list workspaces: %w", err)))
	})

	t.Run("ignores other gateway failures", func(t *testing.T) {
		err := bytepluserr.NewRequestFailure(
			bytepluserr.New("InternalError", "broken", nil),
			http.StatusInternalServerError,
			"",
		)
		assert.False(t, IsPermissionDenied(err))
	})

	t.Run("detects a data-plane 403", func(t *testing.T) {
		assert.True(t, IsPermissionDenied(&StatusError{StatusCode: http.StatusForbidden}))
		assert.True(t, IsPermissionDenied(errors.Errorf("query failed: %w", &StatusError{StatusCode: http.StatusForbidden})))
	})

	t.Run("ignores everything else", func(t *testing.T) {
		assert.False(t, IsPermissionDenied(nil))
		assert.False(t, IsPermissionDenied(errors.New("connection refused")))
		assert.False(t, IsPermissionDenied(&StatusError{StatusCode: http.StatusNotFound}))
	})
}
