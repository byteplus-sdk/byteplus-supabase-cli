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

package remove

import (
	"context"
	"fmt"
	"net/http"
	"testing"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/testing/apitest"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/h2non/gock"
	"github.com/stretchr/testify/assert"
)

func TestSSOProvidersRemoveCommand(t *testing.T) {
	t.Run("remove provider", func(t *testing.T) {
		// Setup valid access token
		token := apitest.RandomAccessToken(t)
		t.Setenv("SUPABASE_ACCESS_TOKEN", string(token))

		// Flush pending mocks after test execution
		defer gock.OffAll()

		projectRef := "abcdefghijklmnopqrst"
		providerId := "0b0d48f6-878b-4190-88d7-2ca33ed800bc"

		gock.New(utils.DefaultApiHost).
			Delete("/v1/projects/" + projectRef + "/config/auth/sso/providers/" + providerId).
			Reply(200).
			JSON(map[string]any{
				"id":         providerId,
				"created_at": "2023-03-28T13:50:14.464Z",
				"updated_at": "2023-03-28T13:50:14.464Z",
				"saml": map[string]any{
					"id":           "8682fcf4-4056-455c-bd93-f33295604929",
					"metadata_url": "https://example.com",
					"metadata_xml": "<?xml version=\"2.0\"?>",
					"entity_id":    "https://example.com",
					"attribute_mapping": map[string]any{
						"keys": map[string]any{
							"a": map[string]any{
								"name": "xyz",
								"names": []string{
									"x",
									"y",
									"z",
								},
								"default": 3,
							},
						},
					},
					"created_at": "2023-03-28T13:50:14.464Z",
					"updated_at": "2023-03-28T13:50:14.464Z",
				},
				"domains": []map[string]any{
					{
						"id":         "9484591c-a203-4500-bea7-d0aaa845e2f5",
						"domain":     "example.com",
						"created_at": "2023-03-28T13:50:14.464Z",
						"updated_at": "2023-03-28T13:50:14.464Z",
					},
				},
			})

		// Run test
		assert.NoError(t, Run(context.Background(), projectRef, providerId, utils.OutputPretty))
		// Validate api
		assert.Empty(t, apitest.ListUnmatchedRequests())
	})

	t.Run("remove provider that does not exist", func(t *testing.T) {
		// Setup valid access token
		token := apitest.RandomAccessToken(t)
		t.Setenv("SUPABASE_ACCESS_TOKEN", string(token))

		// Flush pending mocks after test execution
		defer gock.OffAll()

		projectRef := "abcdefghijklmnopqrst"
		providerId := "0b0d48f6-878b-4190-88d7-2ca33ed800bc"

		gock.New(utils.DefaultApiHost).
			Delete("/v1/projects/" + projectRef + "/config/auth/sso/providers/" + providerId).
			Reply(404).
			JSON(map[string]string{})
		// SuggestUpgradeOnError triggers on non-2xx; project lookup will 404
		gock.New(utils.DefaultApiHost).
			Get("/v1/projects/" + projectRef).
			Reply(http.StatusNotFound)

		err := Run(context.Background(), projectRef, providerId, utils.OutputPretty)

		// Run test
		assert.Error(t, err)
		assert.Equal(t, err.Error(), fmt.Sprintf("An identity provider with ID %q could not be found.", providerId))

		// Validate api
		assert.Empty(t, apitest.ListUnmatchedRequests())
	})
}
