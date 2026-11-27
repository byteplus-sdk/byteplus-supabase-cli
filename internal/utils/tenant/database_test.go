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
	"net/http"
	"testing"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/testing/apitest"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/byteplus-sdk/byteplus-supabase-cli/pkg/api"
	"github.com/h2non/gock"
	"github.com/stretchr/testify/assert"
)

func TestGetDatabaseVersion(t *testing.T) {
	// Setup valid access token
	token := apitest.RandomAccessToken(t)
	t.Setenv("SUPABASE_ACCESS_TOKEN", string(token))
	// Setup valid project ref
	projectRef := apitest.RandomProjectRef()

	t.Run("retrieves database version successfully", func(t *testing.T) {
		// Setup mock api
		defer gock.OffAll()
		mockPostgres := api.V1ProjectWithDatabaseResponse{}
		mockPostgres.Database.Version = "14.1.0.99"
		gock.New(utils.DefaultApiHost).
			Get("/v1/projects/" + projectRef).
			Reply(http.StatusOK).
			JSON(mockPostgres)
		// Run test
		version, err := GetDatabaseVersion(context.Background(), projectRef)
		// Check error
		assert.NoError(t, err)
		assert.Equal(t, "14.1.0.99", version)
		assert.Empty(t, apitest.ListUnmatchedRequests())
	})

	t.Run("handles project not found", func(t *testing.T) {
		// Setup mock api
		defer gock.OffAll()
		projectRef := apitest.RandomProjectRef()
		gock.New(utils.DefaultApiHost).
			Get("/v1/projects/" + projectRef).
			Reply(http.StatusNotFound)
		// Run test
		version, err := GetDatabaseVersion(context.Background(), projectRef)
		// Check error
		assert.ErrorContains(t, err, "unexpected retrieve project status 404:")
		assert.Empty(t, version)
		assert.Empty(t, apitest.ListUnmatchedRequests())
	})

	t.Run("handles empty database version", func(t *testing.T) {
		// Setup mock api
		defer gock.OffAll()
		projectRef := apitest.RandomProjectRef()
		gock.New(utils.DefaultApiHost).
			Get("/v1/projects/" + projectRef).
			Reply(http.StatusOK).
			JSON(api.V1ProjectWithDatabaseResponse{})
		// Run test
		version, err := GetDatabaseVersion(context.Background(), projectRef)
		// Check error
		assert.ErrorIs(t, err, errDatabaseVersion)
		assert.Empty(t, version)
		assert.Empty(t, apitest.ListUnmatchedRequests())
	})
}
