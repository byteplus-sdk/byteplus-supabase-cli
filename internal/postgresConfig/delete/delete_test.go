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

package delete

import (
	"context"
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
	"github.com/stretchr/testify/assert"
)

func TestDeleteConfig(t *testing.T) {
	flags.Target.ProjectID = apitest.RandomProjectRef()

	t.Run("deletes postgres config", func(t *testing.T) {
		t.Cleanup(fstest.MockStdout(t, `
  
   Parameter | Value 
  -----------|-------

`))
		t.Cleanup(apitest.MockPlatformAPI(t))
		// Setup mock api
		gock.New(utils.DefaultApiHost).
			Get("v1/projects/" + flags.Target.ProjectID + "/config/database/postgres").
			Reply(http.StatusOK).
			JSON(api.PostgresConfigResponse{
				MaxConnections: cast.Ptr(100),
			})
		gock.New(utils.DefaultApiHost).
			Put("v1/projects/" + flags.Target.ProjectID + "/config/database/postgres").
			Reply(http.StatusOK).
			JSON(api.PostgresConfigResponse{})
		// Run test
		err := Run(context.Background(), flags.Target.ProjectID, []string{"max_connections"}, true, nil)
		assert.NoError(t, err)
	})

	t.Run("throws error on missing project", func(t *testing.T) {
		errNetwork := errors.New("network error")
		t.Cleanup(apitest.MockPlatformAPI(t))
		// Setup mock api
		gock.New(utils.DefaultApiHost).
			Get("/v1/projects/" + flags.Target.ProjectID + "/config/database/postgres").
			ReplyError(errNetwork)
		// Run test
		err := Run(context.Background(), flags.Target.ProjectID, []string{}, false, nil)
		assert.ErrorIs(t, err, errNetwork)
	})

	t.Run("throws error on network error", func(t *testing.T) {
		errNetwork := errors.New("network error")
		t.Cleanup(apitest.MockPlatformAPI(t))
		// Setup mock api
		gock.New(utils.DefaultApiHost).
			Get("v1/projects/" + flags.Target.ProjectID + "/config/database/postgres").
			Reply(http.StatusOK).
			JSON(api.PostgresConfigResponse{
				MaxConnections: cast.Ptr(100),
			})
		gock.New(utils.DefaultApiHost).
			Put("/v1/projects/" + flags.Target.ProjectID + "/config/database/postgres").
			ReplyError(errNetwork)
		// Run test
		err := Run(context.Background(), flags.Target.ProjectID, []string{}, false, nil)
		assert.ErrorIs(t, err, errNetwork)
	})

	t.Run("throws error on service unavailable", func(t *testing.T) {
		utils.OutputFormat.Value = utils.OutputEnv
		t.Cleanup(func() { utils.OutputFormat.Value = utils.OutputPretty })
		t.Cleanup(apitest.MockPlatformAPI(t))
		// Setup mock api
		gock.New(utils.DefaultApiHost).
			Get("v1/projects/" + flags.Target.ProjectID + "/config/database/postgres").
			Reply(http.StatusOK).
			JSON(api.PostgresConfigResponse{
				MaxConnections: cast.Ptr(100),
			})
		gock.New(utils.DefaultApiHost).
			Put("/v1/projects/" + flags.Target.ProjectID + "/config/database/postgres").
			Reply(http.StatusServiceUnavailable)
		// Run test
		err := Run(context.Background(), flags.Target.ProjectID, []string{}, false, nil)
		assert.ErrorContains(t, err, "unexpected delete config overrides status 503:")
	})
}
