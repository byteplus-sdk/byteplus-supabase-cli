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

package services

import (
	"context"
	"net/http"
	"testing"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/testing/apitest"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils/flags"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils/tenant"
	"github.com/byteplus-sdk/byteplus-supabase-cli/pkg/api"
	"github.com/h2non/gock"
	"github.com/oapi-codegen/nullable"
	"github.com/spf13/afero"
	"github.com/stretchr/testify/assert"
)

func TestServicesCommand(t *testing.T) {
	t.Run("output pretty", func(t *testing.T) {
		utils.OutputFormat.Value = utils.OutputPretty
		// Run test
		err := Run(context.Background(), afero.NewMemMapFs())
		// Check error
		assert.NoError(t, err)
	})

	t.Run("output toml", func(t *testing.T) {
		utils.OutputFormat.Value = utils.OutputToml
		// Run test
		err := Run(context.Background(), afero.NewMemMapFs())
		// Check error
		assert.NoError(t, err)
	})

	t.Run("output json", func(t *testing.T) {
		utils.OutputFormat.Value = utils.OutputJson
		// Run test
		err := Run(context.Background(), afero.NewMemMapFs())
		// Check error
		assert.NoError(t, err)
	})

	t.Run("output env", func(t *testing.T) {
		utils.OutputFormat.Value = utils.OutputEnv
		// Run test
		err := Run(context.Background(), afero.NewMemMapFs())
		// Check error
		assert.ErrorIs(t, err, utils.ErrEnvNotSupported)
	})
}

func TestCheckVersions(t *testing.T) {
	// Setup valid access token
	token := apitest.RandomAccessToken(t)
	t.Setenv("SUPABASE_ACCESS_TOKEN", string(token))
	// Setup valid project ref
	flags.Target.ProjectID = apitest.RandomProjectRef()
	projectHost := "https://" + utils.GetSupabaseHost(flags.Target.ProjectID)
	// Setup mock project
	mockProject := api.V1ProjectWithDatabaseResponse{}
	mockProject.Database.Version = "14.1.0.99"

	t.Run("diff service versions", func(t *testing.T) {
		// Setup mock api
		defer gock.OffAll()
		gock.New(utils.DefaultApiHost).
			Get("/v1/projects/" + flags.Target.ProjectID + "/api-keys").
			Reply(http.StatusOK).
			JSON([]api.ApiKeyResponse{{
				Name:   "service_role",
				ApiKey: nullable.NewNullableWithValue("service-key"),
			}})
		gock.New(utils.DefaultApiHost).
			Get("/v1/projects/" + flags.Target.ProjectID).
			Reply(http.StatusOK).
			JSON(mockProject)
		// Mock service versions
		gock.New(projectHost).
			Get("/auth/v1/health").
			Reply(http.StatusOK).
			JSON(tenant.HealthResponse{Version: "v2.74.2"})
		gock.New(projectHost).
			Get("/rest/v1/").
			Reply(http.StatusOK).
			JSON(tenant.SwaggerResponse{Info: tenant.SwaggerInfo{Version: "11.1.0"}})
		gock.New(projectHost).
			Get("/storage/v1/version").
			Reply(http.StatusOK).
			BodyString("1.28.0")
		// Run test
		images := CheckVersions(context.Background(), afero.NewMemMapFs())
		// Check error
		assert.Equal(t, len(images), 10)
		for _, img := range images {
			assert.NotEqual(t, img.Local, img.Remote)
		}
		assert.Empty(t, apitest.ListUnmatchedRequests())
	})

	t.Run("list remote images", func(t *testing.T) {
		// Setup mock api
		defer gock.OffAll()
		gock.New(utils.DefaultApiHost).
			Get("/v1/projects/" + flags.Target.ProjectID + "/api-keys").
			Reply(http.StatusOK).
			JSON([]api.ApiKeyResponse{{
				Name:   "service_role",
				ApiKey: nullable.NewNullableWithValue("service-key"),
			}})
		gock.New(utils.DefaultApiHost).
			Get("/v1/projects/" + flags.Target.ProjectID).
			Reply(http.StatusOK).
			JSON(mockProject)
		// Mock service versions
		gock.New(projectHost).
			Get("/auth/v1/health").
			Reply(http.StatusOK).
			JSON(tenant.HealthResponse{Version: "v2.74.2"})
		gock.New(projectHost).
			Get("/rest/v1/").
			Reply(http.StatusOK).
			JSON(tenant.SwaggerResponse{Info: tenant.SwaggerInfo{Version: "11.1.0"}})
		gock.New(projectHost).
			Get("/storage/v1/version").
			Reply(http.StatusOK).
			BodyString("1.28.0")
		// Run test
		images := listRemoteImages(context.Background(), flags.Target.ProjectID)
		// Check error
		assert.Equal(t, images, map[string]string{
			utils.Config.Db.Image:      "14.1.0.99",
			utils.Config.Auth.Image:    "v2.74.2",
			utils.Config.Api.Image:     "v11.1.0",
			utils.Config.Storage.Image: "v1.28.0",
		})
		assert.Empty(t, apitest.ListUnmatchedRequests())
	})
}
