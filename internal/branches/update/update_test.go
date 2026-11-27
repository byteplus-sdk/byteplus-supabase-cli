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

package update

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/testing/apitest"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/testing/fstest"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils/flags"
	"github.com/byteplus-sdk/byteplus-supabase-cli/pkg/api"
	"github.com/h2non/gock"
	"github.com/stretchr/testify/assert"
)

func TestUpdateBranch(t *testing.T) {
	flags.Target.ProjectID = apitest.RandomProjectRef()

	t.Run("update branch attributes", func(t *testing.T) {
		t.Cleanup(fstest.MockStdout(t, `
  
   ID                 | NAME | DEFAULT | GIT BRANCH | WITH DATA | STATUS           | CREATED AT (UTC)    | UPDATED AT (UTC)    
  --------------------|------|---------|------------|-----------|------------------|---------------------|---------------------
   branch-project-ref | Dev  | false   |            | false     | CREATING_PROJECT | 0001-01-01 00:00:00 | 0001-01-01 00:00:00 

`))
		t.Cleanup(apitest.MockPlatformAPI(t))
		// Setup mock api
		gock.New(utils.DefaultApiHost).
			Patch("/v1/branches/" + flags.Target.ProjectID).
			Reply(http.StatusOK).
			JSON(api.BranchResponse{
				Name:       "Dev",
				ProjectRef: "branch-project-ref",
				Status:     api.BranchResponseStatusCREATINGPROJECT,
			})
		// Run test
		err := Run(context.Background(), flags.Target.ProjectID, api.UpdateBranchBody{}, nil)
		assert.NoError(t, err)
	})

	t.Run("encodes json format", func(t *testing.T) {
		utils.OutputFormat.Value = utils.OutputJson
		t.Cleanup(func() { utils.OutputFormat.Value = utils.OutputPretty })
		t.Cleanup(fstest.MockStdout(t, `{
  "created_at": "0001-01-01T00:00:00Z",
  "id": "00000000-0000-0000-0000-000000000000",
  "is_default": false,
  "name": "Dev",
  "parent_project_ref": "",
  "persistent": false,
  "project_ref": "branch-project-ref",
  "status": "CREATING_PROJECT",
  "updated_at": "0001-01-01T00:00:00Z",
  "with_data": false
}
`))
		t.Cleanup(apitest.MockPlatformAPI(t))
		// Setup mock api
		gock.New(utils.DefaultApiHost).
			Patch("/v1/branches/" + flags.Target.ProjectID).
			Reply(http.StatusOK).
			JSON(api.BranchResponse{
				Name:       "Dev",
				ProjectRef: "branch-project-ref",
				Status:     api.BranchResponseStatusCREATINGPROJECT,
			})
		// Run test
		err := Run(context.Background(), flags.Target.ProjectID, api.UpdateBranchBody{}, nil)
		assert.NoError(t, err)
	})

	t.Run("throws error on missing branch", func(t *testing.T) {
		errNetwork := errors.New("network error")
		t.Cleanup(apitest.MockPlatformAPI(t))
		// Setup mock api
		gock.New(utils.DefaultApiHost).
			Get("/v1/projects/" + flags.Target.ProjectID + "/branches/missing").
			ReplyError(errNetwork)
		// Run test
		err := Run(context.Background(), "missing", api.UpdateBranchBody{}, nil)
		assert.ErrorIs(t, err, errNetwork)
	})

	t.Run("throws error on network error", func(t *testing.T) {
		errNetwork := errors.New("network error")
		t.Cleanup(apitest.MockPlatformAPI(t))
		// Setup mock api
		gock.New(utils.DefaultApiHost).
			Patch("/v1/branches/" + flags.Target.ProjectID).
			ReplyError(errNetwork)
		// Run test
		err := Run(context.Background(), flags.Target.ProjectID, api.UpdateBranchBody{}, nil)
		assert.ErrorIs(t, err, errNetwork)
	})

	t.Run("throws error on service unavailable", func(t *testing.T) {
		t.Cleanup(apitest.MockPlatformAPI(t))
		// Setup mock api
		gock.New(utils.DefaultApiHost).
			Patch("/v1/branches/" + flags.Target.ProjectID).
			Reply(http.StatusServiceUnavailable)
		// Run test
		err := Run(context.Background(), flags.Target.ProjectID, api.UpdateBranchBody{}, nil)
		assert.ErrorContains(t, err, "unexpected update branch status 503:")
	})

	t.Run("suggests upgrade on payment required for persistent", func(t *testing.T) {
		t.Cleanup(apitest.MockPlatformAPI(t))
		t.Cleanup(func() { utils.CmdSuggestion = "" })
		// Mock branch update returns 402
		gock.New(utils.DefaultApiHost).
			Patch("/v1/branches/" + flags.Target.ProjectID).
			Reply(http.StatusPaymentRequired).
			JSON(map[string]interface{}{"message": "Persistent branches are not available on your plan"})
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
						"feature":   map[string]interface{}{"key": "branching_persistent", "type": "boolean"},
						"hasAccess": false,
						"type":      "boolean",
						"config":    map[string]interface{}{"enabled": false},
					},
				},
			})
		persistent := true
		err := Run(context.Background(), flags.Target.ProjectID, api.UpdateBranchBody{Persistent: &persistent}, nil)
		assert.ErrorContains(t, err, "unexpected update branch status 402")
		assert.Contains(t, utils.CmdSuggestion, "/org/test-org/billing")
	})
}
