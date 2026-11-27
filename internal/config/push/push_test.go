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

package push

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/testing/apitest"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/testing/fstest"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/byteplus-sdk/byteplus-supabase-cli/pkg/api"
	"github.com/h2non/gock"
	"github.com/spf13/afero"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPushConfig(t *testing.T) {
	project := apitest.RandomProjectRef()

	t.Run("pushes local config", func(t *testing.T) {
		errNetwork := errors.New("network error")
		fstest.MockConfirm(t)
		t.Cleanup(apitest.MockPlatformAPI(t))
		// Setup in-memory fs
		fsys := afero.NewMemMapFs()
		// Setup mock api
		gock.New(utils.DefaultApiHost).
			Get("/v1/projects/"+project+"/billing/addons").
			Reply(http.StatusOK).
			SetHeader("Content-Type", "application/json").
			BodyString(`{
				"available_addons":[{
					"name": "GraphQL",
					"type": "api",
					"variants": [{
						"id": "api_graphql",
						"name": "GraphQL",
						"price": {
						  "amount": 0.1027,
						  "description": "$75/month, then $10/month",
						  "interval": "hourly",
						  "type": "usage"
						}
					}]
				}]
			}`)
		gock.New(utils.DefaultApiHost).
			Get("/v1/projects/" + project + "/postgrest").
			Reply(http.StatusOK).
			JSON(api.V1PostgrestConfigResponse{})
		gock.New(utils.DefaultApiHost).
			Patch("/v1/projects/" + project + "/postgrest").
			ReplyError(errNetwork)
		// Run test
		err := Run(context.Background(), project, fsys)
		// Check error
		assert.ErrorIs(t, err, errNetwork)
	})

	t.Run("throws error on malformed config", func(t *testing.T) {
		// Setup in-memory fs
		fsys := afero.NewMemMapFs()
		require.NoError(t, utils.WriteFile(utils.ConfigPath, []byte("malformed"), fsys))
		// Run test
		err := Run(context.Background(), "", fsys)
		// Check error
		assert.ErrorContains(t, err, "toml: expected = after a key, but the document ends there")
	})

	t.Run("throws error on service unavailable", func(t *testing.T) {
		t.Cleanup(apitest.MockPlatformAPI(t))
		// Setup in-memory fs
		fsys := afero.NewMemMapFs()
		// Setup mock api
		gock.New(utils.DefaultApiHost).
			Get("/v1/projects/" + project + "/billing/addons").
			Reply(http.StatusServiceUnavailable)
		// Run test
		err := Run(context.Background(), project, fsys)
		// Check error
		assert.ErrorContains(t, err, "unexpected list addons status 503:")
	})
}

func TestCostMatrix(t *testing.T) {
	project := apitest.RandomProjectRef()

	t.Run("fetches cost matrix", func(t *testing.T) {
		t.Cleanup(apitest.MockPlatformAPI(t))
		// Setup mock api
		gock.New(utils.DefaultApiHost).
			Get("/v1/projects/"+project+"/billing/addons").
			Reply(http.StatusOK).
			SetHeader("Content-Type", "application/json").
			BodyString(`{
				"available_addons":[{
					"name": "Advanced MFA - Phone",
					"type": "auth_mfa_phone",
					"variants": [{
						"id": "auth_mfa_phone_default",
						"name": "Advanced MFA - Phone",
						"price": {
						  "amount": 0.1027,
						  "description": "$75/month, then $10/month",
						  "interval": "hourly",
						  "type": "usage"
						}
					}]
				}, {
					"name": "Advanced MFA - WebAuthn",
					"type": "auth_mfa_web_authn",
					"variants": [{
						"id": "auth_mfa_web_authn_default",
						"name": "Advanced MFA - WebAuthn",
						"price": {
						  "amount": 0.1027,
						  "description": "$75/month, then $10/month",
						  "interval": "hourly",
						  "type": "usage"
						}
					}]
				}]
			}`)
		// Run test
		cost, err := getCostMatrix(context.Background(), project)
		// Check error
		assert.NoError(t, err)
		require.Len(t, cost, 2)
		assert.Equal(t, "Advanced MFA - Phone", cost["auth_mfa_phone"].Name)
		assert.Equal(t, "$75/month, then $10/month", cost["auth_mfa_phone"].Price)
		assert.Equal(t, "Advanced MFA - WebAuthn", cost["auth_mfa_web_authn"].Name)
		assert.Equal(t, "$75/month, then $10/month", cost["auth_mfa_web_authn"].Price)
	})

	t.Run("throws error on network error", func(t *testing.T) {
		errNetwork := errors.New("network error")
		t.Cleanup(apitest.MockPlatformAPI(t))
		// Setup mock api
		gock.New(utils.DefaultApiHost).
			Get("/v1/projects/" + project + "/billing/addons").
			ReplyError(errNetwork)
		// Run test
		cost, err := getCostMatrix(context.Background(), project)
		// Check error
		assert.ErrorIs(t, err, errNetwork)
		assert.Nil(t, cost)
	})

	t.Run("throws error on service unavailable", func(t *testing.T) {
		t.Cleanup(apitest.MockPlatformAPI(t))
		// Setup mock api
		gock.New(utils.DefaultApiHost).
			Get("/v1/projects/" + project + "/billing/addons").
			Reply(http.StatusServiceUnavailable)
		// Run test
		cost, err := getCostMatrix(context.Background(), project)
		// Check error
		assert.ErrorContains(t, err, "unexpected list addons status 503:")
		assert.Nil(t, cost)
	})
}
