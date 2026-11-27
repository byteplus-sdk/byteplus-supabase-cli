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

package create

import (
	"context"
	"net"
	"net/http"
	"testing"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/testing/apitest"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/testing/fstest"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils/flags"
	"github.com/byteplus-sdk/byteplus-supabase-cli/pkg/api"
	"github.com/byteplus-sdk/byteplus-supabase-cli/pkg/cast"
	"github.com/google/uuid"
	"github.com/h2non/gock"
	"github.com/spf13/afero"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreateCommand(t *testing.T) {
	fstest.MockConfirm(t)
	// Setup valid project ref
	flags.Target.ProjectID = apitest.RandomProjectRef()

	t.Run("creates preview branch", func(t *testing.T) {
		// Setup valid access token
		token := apitest.RandomAccessToken(t)
		t.Setenv("SUPABASE_ACCESS_TOKEN", string(token))
		// Setup in-memory fs
		fsys := afero.NewMemMapFs()
		// Setup mock api
		defer gock.OffAll()
		gock.New(utils.DefaultApiHost).
			Post("/v1/projects/" + flags.Target.ProjectID + "/branches").
			Reply(http.StatusCreated).
			JSON(api.BranchResponse{
				Id: uuid.New(),
			})
		// Run test
		err := Run(context.Background(), api.CreateBranchBody{
			Region: cast.Ptr("sin"),
		}, fsys)
		// Check error
		assert.NoError(t, err)
	})

	t.Run("throws error on network disconnected", func(t *testing.T) {
		// Setup in-memory fs
		fsys := afero.NewMemMapFs()
		require.NoError(t, afero.WriteFile(fsys, utils.ProjectRefPath, []byte(flags.Target.ProjectID), 0644))
		// Setup mock api
		defer gock.OffAll()
		gock.New(utils.DefaultApiHost).
			Post("/v1/projects/" + flags.Target.ProjectID + "/branches").
			ReplyError(net.ErrClosed)
		// Run test
		err := Run(context.Background(), api.CreateBranchBody{
			Region: cast.Ptr("sin"),
		}, fsys)
		// Check error
		assert.ErrorIs(t, err, net.ErrClosed)
	})

	t.Run("throws error on service unavailable", func(t *testing.T) {
		// Setup in-memory fs
		fsys := afero.NewMemMapFs()
		require.NoError(t, afero.WriteFile(fsys, utils.ProjectRefPath, []byte(flags.Target.ProjectID), 0644))
		// Setup mock api
		defer gock.OffAll()
		gock.New(utils.DefaultApiHost).
			Post("/v1/projects/" + flags.Target.ProjectID + "/branches").
			Reply(http.StatusServiceUnavailable)
		// Run test
		err := Run(context.Background(), api.CreateBranchBody{
			Region: cast.Ptr("sin"),
		}, fsys)
		// Check error
		assert.ErrorContains(t, err, "unexpected create branch status 503:")
	})

	t.Run("suggests upgrade on payment required", func(t *testing.T) {
		t.Cleanup(apitest.MockPlatformAPI(t))
		t.Cleanup(func() { utils.CmdSuggestion = "" })
		// Mock branches create returns 402
		gock.New(utils.DefaultApiHost).
			Post("/v1/projects/" + flags.Target.ProjectID + "/branches").
			Reply(http.StatusPaymentRequired).
			JSON(map[string]interface{}{"message": "branching requires a paid plan"})
		// Mock project lookup for SuggestUpgradeOnError
		gock.New(utils.DefaultApiHost).
			Get("/v1/projects/" + flags.Target.ProjectID).
			Reply(http.StatusOK).
			JSON(map[string]interface{}{
				"ref":               flags.Target.ProjectID,
				"organization_slug": "test-org",
				"name":              "test",
				"region":            "us-east-1",
				"created_at":        "2024-01-01T00:00:00Z",
				"status":            "ACTIVE_HEALTHY",
				"database":          map[string]interface{}{"host": "db.example.supabase.co", "version": "15.1.0.117"},
			})
		// Mock entitlements
		gock.New(utils.DefaultApiHost).
			Get("/v1/organizations/test-org/entitlements").
			Reply(http.StatusOK).
			JSON(map[string]interface{}{
				"entitlements": []map[string]interface{}{
					{
						"feature":   map[string]interface{}{"key": "branching_limit", "type": "numeric"},
						"hasAccess": false,
						"type":      "numeric",
						"config":    map[string]interface{}{"enabled": false, "value": 0, "unlimited": false, "unit": "count"},
					},
				},
			})
		fsys := afero.NewMemMapFs()
		err := Run(context.Background(), api.CreateBranchBody{Region: cast.Ptr("sin")}, fsys)
		assert.ErrorContains(t, err, "unexpected create branch status 402")
		assert.Contains(t, utils.CmdSuggestion, "/org/test-org/billing")
	})
}
