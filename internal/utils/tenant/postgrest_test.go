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

package tenant

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/h2non/gock"
	"github.com/stretchr/testify/assert"
)

func TestPostgrestVersion(t *testing.T) {
	t.Run("appends prefix v", func(t *testing.T) {
		// Setup mock api
		defer gock.OffAll()
		gock.New("http://127.0.0.1").
			Get("/rest/v1/").
			Reply(http.StatusOK).
			JSON(SwaggerResponse{Info: SwaggerInfo{Version: "11.1.0"}})
		// Run test
		version, err := mockApi.GetPostgrestVersion(context.Background())
		// Check error
		assert.NoError(t, err)
		assert.Equal(t, "v11.1.0", version)
	})

	t.Run("ignores commit hash", func(t *testing.T) {
		// Setup mock api
		defer gock.OffAll()
		gock.New("http://127.0.0.1").
			Get("/rest/v1/").
			Reply(http.StatusOK).
			JSON(SwaggerResponse{Info: SwaggerInfo{Version: "11.2.0 (c820efb)"}})
		// Run test
		version, err := mockApi.GetPostgrestVersion(context.Background())
		// Check error
		assert.NoError(t, err)
		assert.Equal(t, "v11.2.0", version)
	})

	t.Run("throws error on network error", func(t *testing.T) {
		// Setup mock api
		defer gock.OffAll()
		gock.New("http://127.0.0.1").
			Get("/rest/v1/").
			ReplyError(errors.New("network error"))
		// Run test
		version, err := mockApi.GetPostgrestVersion(context.Background())
		// Check error
		assert.ErrorContains(t, err, "network error")
		assert.Empty(t, version)
	})

	t.Run("throws error on missing version", func(t *testing.T) {
		// Setup mock api
		defer gock.OffAll()
		gock.New("http://127.0.0.1").
			Get("/rest/v1/").
			Reply(http.StatusOK).
			JSON(SwaggerResponse{})
		// Run test
		version, err := mockApi.GetPostgrestVersion(context.Background())
		// Check error
		assert.ErrorIs(t, err, errPostgrestVersion)
		assert.Empty(t, version)
	})
}
