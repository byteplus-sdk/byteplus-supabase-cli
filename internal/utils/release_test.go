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

// Copyright (c) 2021 Supabase, Inc. and contributors
//
// This file has been modified by BytePlus Pte. Ltd.
//
// Original file was released under MIT License, with the full license text
// available at https://github.com/supabase/cli/blob/main/LICENSE.
//
// This modified file is released under the same license.

package utils

import (
	"context"
	"net/http"
	"testing"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/testing/apitest"
	"github.com/go-errors/errors"
	"github.com/h2non/gock"
	"github.com/stretchr/testify/assert"
)

func TestLatestRelease(t *testing.T) {
	t.Run("fetches latest release", func(t *testing.T) {
		// Setup api mock
		defer gock.OffAll()
		gock.New(NpmRegistry).
			Get("/" + NpmPackage + "/latest").
			Reply(http.StatusOK).
			JSON(map[string]string{"version": "2.0.0"})
		// Run test
		version, err := GetLatestRelease(context.Background())
		// Check error
		assert.NoError(t, err)
		assert.Equal(t, version, "v2.0.0")
		assert.Empty(t, apitest.ListUnmatchedRequests())
	})

	t.Run("ignores missing version", func(t *testing.T) {
		// Setup api mock
		defer gock.OffAll()
		gock.New(NpmRegistry).
			Get("/" + NpmPackage + "/latest").
			Reply(http.StatusOK).
			JSON(map[string]string{})
		// Run test
		version, err := GetLatestRelease(context.Background())
		// Check error
		assert.NoError(t, err)
		assert.Empty(t, version)
		assert.Empty(t, apitest.ListUnmatchedRequests())
	})

	t.Run("throws error on network error", func(t *testing.T) {
		errNetwork := errors.New("network error")
		// Setup api mock
		defer gock.OffAll()
		gock.New(NpmRegistry).
			Get("/" + NpmPackage + "/latest").
			ReplyError(errNetwork)
		// Run test
		version, err := GetLatestRelease(context.Background())
		// Check error
		assert.ErrorIs(t, err, errNetwork)
		assert.Empty(t, version)
		assert.Empty(t, apitest.ListUnmatchedRequests())
	})
}
