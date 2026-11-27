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

package get

import (
	"context"
	"fmt"
	"net/http"
	"testing"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/testing/apitest"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/testing/fstest"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils/flags"
	"github.com/byteplus-sdk/byteplus-supabase-cli/pkg/api"
	"github.com/byteplus-sdk/byteplus-supabase-cli/pkg/cast"
	"github.com/go-errors/errors"
	"github.com/h2non/gock"
	"github.com/oapi-codegen/nullable"
	"github.com/stretchr/testify/assert"
)

func TestGetBranch(t *testing.T) {
	flags.Target.ProjectID = apitest.RandomProjectRef()

	t.Run("fetches branch details", func(t *testing.T) {
		t.Cleanup(fstest.MockStdout(t, `
  
   HOST      | PORT | USER   | PASSWORD | JWT SECRET | POSTGRES VERSION             | STATUS         
  -----------|------|--------|----------|------------|------------------------------|----------------
   127.0.0.1 | 5432 | ****** | ******   | ******     | supabase-postgres-17.4.1.074 | ACTIVE_HEALTHY 

`))
		t.Cleanup(apitest.MockPlatformAPI(t))
		// Setup mock api
		gock.New(utils.DefaultApiHost).
			Get("/v1/branches/" + flags.Target.ProjectID).
			Reply(http.StatusOK).
			JSON(api.BranchDetailResponse{
				DbHost:          "127.0.0.1",
				DbPort:          5432,
				PostgresVersion: "supabase-postgres-17.4.1.074",
				Status:          api.BranchDetailResponseStatusACTIVEHEALTHY,
			})
		// Run test
		err := Run(context.Background(), flags.Target.ProjectID, nil)
		assert.NoError(t, err)
	})

	t.Run("throws error on network error", func(t *testing.T) {
		errNetwork := errors.New("network error")
		t.Cleanup(apitest.MockPlatformAPI(t))
		// Setup mock api
		gock.New(utils.DefaultApiHost).
			Get("/v1/branches/" + flags.Target.ProjectID).
			ReplyError(errNetwork)
		// Run test
		err := Run(context.Background(), flags.Target.ProjectID, nil)
		assert.ErrorIs(t, err, errNetwork)
	})

	t.Run("throws error on service unavailable", func(t *testing.T) {
		t.Cleanup(apitest.MockPlatformAPI(t))
		// Setup mock api
		gock.New(utils.DefaultApiHost).
			Get("/v1/branches/" + flags.Target.ProjectID).
			Reply(http.StatusServiceUnavailable)
		// Run test
		err := Run(context.Background(), flags.Target.ProjectID, nil)
		assert.ErrorContains(t, err, "unexpected get branch status 503:")
	})
}

func TestTomlOutput(t *testing.T) {
	flags.Target.ProjectID = apitest.RandomProjectRef()
	// Setup output format
	utils.OutputFormat.Value = utils.OutputToml
	t.Cleanup(func() { utils.OutputFormat.Value = utils.OutputPretty })

	t.Run("encodes toml format", func(t *testing.T) {
		t.Cleanup(fstest.MockStdout(t, fmt.Sprintf(`POSTGRES_URL = "postgresql://postgres:postgres@127.0.0.1:6543/postgres?connect_timeout=10"
POSTGRES_URL_NON_POOLING = "postgresql://postgres:postgres@127.0.0.1:5432/postgres?connect_timeout=10"
SUPABASE_ANON_KEY = "anon-key"
SUPABASE_JWT_SECRET = "secret-key"
SUPABASE_SERVICE_ROLE_KEY = "service-role-key"
SUPABASE_URL = "https://%s."
`, flags.Target.ProjectID)))
		t.Cleanup(apitest.MockPlatformAPI(t))
		// Setup mock api
		gock.New(utils.DefaultApiHost).
			Get("/v1/branches/" + flags.Target.ProjectID).
			Reply(http.StatusOK).
			JSON(api.BranchDetailResponse{
				DbHost:    "127.0.0.1",
				DbPort:    5432,
				DbUser:    cast.Ptr("postgres"),
				DbPass:    cast.Ptr("postgres"),
				JwtSecret: cast.Ptr("secret-key"),
				Ref:       flags.Target.ProjectID,
			})
		gock.New(utils.DefaultApiHost).
			Get("/v1/projects/" + flags.Target.ProjectID + "/api-keys").
			Reply(http.StatusOK).
			JSON([]api.ApiKeyResponse{{
				Name:   "anon",
				ApiKey: nullable.NewNullableWithValue("anon-key"),
			}, {
				Name:   "service_role",
				ApiKey: nullable.NewNullableWithValue("service-role-key"),
			}})
		gock.New(utils.DefaultApiHost).
			Get("/v1/projects/" + flags.Target.ProjectID + "/config/database/pooler").
			Reply(http.StatusOK).
			JSON([]api.SupavisorConfigResponse{{
				ConnectionString: "postgres://postgres:postgres@127.0.0.1:6543/postgres",
				DatabaseType:     api.SupavisorConfigResponseDatabaseTypePRIMARY,
				PoolMode:         api.SupavisorConfigResponsePoolModeTransaction,
			}})
		// Run test
		err := Run(context.Background(), flags.Target.ProjectID, nil)
		assert.NoError(t, err)
	})

	t.Run("throws error on network error", func(t *testing.T) {
		errNetwork := errors.New("network error")
		t.Cleanup(apitest.MockPlatformAPI(t))
		// Setup mock api
		gock.New(utils.DefaultApiHost).
			Get("/v1/branches/" + flags.Target.ProjectID).
			Reply(http.StatusOK).
			JSON(api.BranchDetailResponse{
				Ref: flags.Target.ProjectID,
			})
		gock.New(utils.DefaultApiHost).
			Get("/v1/projects/" + flags.Target.ProjectID + "/api-keys").
			ReplyError(errNetwork)
		// Run test
		err := Run(context.Background(), flags.Target.ProjectID, nil)
		assert.ErrorIs(t, err, errNetwork)
	})

	t.Run("throws error on database not found", func(t *testing.T) {
		t.Cleanup(apitest.MockPlatformAPI(t))
		// Setup mock api
		gock.New(utils.DefaultApiHost).
			Get("/v1/branches/" + flags.Target.ProjectID).
			Reply(http.StatusOK).
			JSON(api.BranchDetailResponse{
				Ref: flags.Target.ProjectID,
			})
		gock.New(utils.DefaultApiHost).
			Get("/v1/projects/" + flags.Target.ProjectID + "/api-keys").
			Reply(http.StatusOK).
			JSON([]api.ApiKeyResponse{})
		gock.New(utils.DefaultApiHost).
			Get("/v1/projects/" + flags.Target.ProjectID + "/config/database/pooler").
			Reply(http.StatusOK).
			JSON([]api.SupavisorConfigResponse{})
		// Run test
		err := Run(context.Background(), flags.Target.ProjectID, nil)
		assert.ErrorIs(t, err, utils.ErrPrimaryNotFound)
	})
}

func TestBranchDetail(t *testing.T) {
	flags.Target.ProjectID = apitest.RandomProjectRef()

	t.Run("get branch by name", func(t *testing.T) {
		t.Cleanup(apitest.MockPlatformAPI(t))
		// Setup mock api
		gock.New(utils.DefaultApiHost).
			Get("/v1/projects/" + flags.Target.ProjectID + "/branches/main").
			Reply(http.StatusOK).
			JSON(api.BranchResponse{ProjectRef: flags.Target.ProjectID})
		gock.New(utils.DefaultApiHost).
			Get("/v1/branches/" + flags.Target.ProjectID).
			Reply(http.StatusOK).
			JSON(api.BranchDetailResponse{})
		// Run test
		_, err := getBranchDetail(context.Background(), "main")
		assert.NoError(t, err)
	})

	t.Run("throws error on network error", func(t *testing.T) {
		errNetwork := errors.New("network error")
		t.Cleanup(apitest.MockPlatformAPI(t))
		// Setup mock api
		gock.New(utils.DefaultApiHost).
			Get("/v1/projects/" + flags.Target.ProjectID + "/branches/main").
			ReplyError(errNetwork)
		// Run test
		_, err := getBranchDetail(context.Background(), "main")
		assert.ErrorIs(t, err, errNetwork)
	})

	t.Run("throws error on branch not found", func(t *testing.T) {
		t.Cleanup(apitest.MockPlatformAPI(t))
		// Setup mock api
		gock.New(utils.DefaultApiHost).
			Get("/v1/projects/" + flags.Target.ProjectID + "/branches/missing").
			Reply(http.StatusNotFound)
		// Run test
		_, err := getBranchDetail(context.Background(), "missing")
		assert.ErrorContains(t, err, "unexpected find branch status 404:")
	})
}
