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

package apiKeys

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/testing/apitest"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/byteplus-sdk/byteplus-supabase-cli/pkg/api"
	"github.com/h2non/gock"
	"github.com/oapi-codegen/nullable"
	"github.com/spf13/afero"
	"github.com/stretchr/testify/assert"
)

func TestProjectApiKeysCommand(t *testing.T) {
	// Setup valid project ref
	project := apitest.RandomProjectRef()
	// Setup valid access token
	token := apitest.RandomAccessToken(t)
	t.Setenv("SUPABASE_ACCESS_TOKEN", string(token))

	t.Run("lists all api-keys", func(t *testing.T) {
		// Setup in-memory fs
		fsys := afero.NewMemMapFs()
		// Flush pending mocks after test execution
		defer gock.OffAll()
		gock.New(utils.DefaultApiHost).
			Get("/v1/projects/" + project + "/api-keys").
			Reply(200).
			JSON([]api.ApiKeyResponse{{
				Name:   "Test ApiKey",
				ApiKey: nullable.NewNullableWithValue("dummy-api-key-value"),
			}, {
				Name:   "Test NullKey",
				ApiKey: nullable.NewNullNullable[string](),
			}})
		// Run test
		err := Run(context.Background(), project, fsys)
		// Check error
		assert.NoError(t, err)
		assert.Empty(t, apitest.ListUnmatchedRequests())
	})

	t.Run("throws error on network error", func(t *testing.T) {
		// Setup in-memory fs
		fsys := afero.NewMemMapFs()
		// Flush pending mocks after test execution
		defer gock.OffAll()
		gock.New(utils.DefaultApiHost).
			Get("/v1/projects/" + project + "/api-keys").
			ReplyError(errors.New("network error"))
		// Run test
		err := Run(context.Background(), project, fsys)
		// Check error
		assert.ErrorContains(t, err, "network error")
		assert.Empty(t, apitest.ListUnmatchedRequests())
	})

	t.Run("throws error on service unavailable", func(t *testing.T) {
		// Setup in-memory fs
		fsys := afero.NewMemMapFs()
		// Flush pending mocks after test execution
		defer gock.OffAll()
		gock.New(utils.DefaultApiHost).
			Get("/v1/projects/" + project + "/api-keys").
			Reply(http.StatusServiceUnavailable)
		// Run test
		err := Run(context.Background(), project, fsys)
		// Check error
		assert.ErrorContains(t, err, "unexpected get api keys status 503:")
	})
}

func TestAPIKeysMaskByDefault(t *testing.T) {
	keys := []api.ApiKeyResponse{{
		Name:   "anon",
		ApiKey: nullable.NewNullableWithValue("anon-secret"),
	}}

	assert.Equal(t, "anon-secret", ToEnv(keys)["SUPABASE_ANON_KEY"])
	assert.Equal(t, "****", toEnv(keys, false)["SUPABASE_ANON_KEY"])
	assert.Equal(t, "anon-secret", toEnv(keys, true)["SUPABASE_ANON_KEY"])
	assert.Equal(t, []apiKeyOutput{{Name: "anon", Key: "****"}}, mapAPIKeys(keys, false))
	assert.Equal(t, []apiKeyOutput{{Name: "anon", Key: "anon-secret"}}, mapAPIKeys(keys, true))
}

func TestBytePlusAPIKeysMaskByDefault(t *testing.T) {
	keys := []byteplus.APIKey{{
		Name:       "service_role",
		Key:        "service-secret",
		Type:       "Service",
		CreateTime: "2026-08-02T00:00:00Z",
	}}

	assert.Equal(t, "****", mapBytePlusAPIKeys(keys, false)[0].Key)
	assert.Equal(t, "service-secret", mapBytePlusAPIKeys(keys, true)[0].Key)
	assert.Equal(t, "****", toBytePlusEnv(mapBytePlusAPIKeys(keys, false))["SUPABASE_SERVICE_ROLE_KEY"])
}
