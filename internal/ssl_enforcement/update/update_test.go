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

func TestUpdateSSL(t *testing.T) {
	flags.Target.ProjectID = apitest.RandomProjectRef()

	t.Run("enable ssl enforcement", func(t *testing.T) {
		t.Cleanup(fstest.MockStdout(t, "SSL is being enforced.\n"))
		t.Cleanup(apitest.MockPlatformAPI(t))
		// Setup mock api
		gock.New(utils.DefaultApiHost).
			Put("v1/projects/" + flags.Target.ProjectID + "/ssl-enforcement").
			Reply(http.StatusOK).
			JSON(api.SslEnforcementResponse{
				AppliedSuccessfully: true,
				CurrentConfig: struct {
					Database bool `json:"database"`
				}{
					Database: true,
				},
			})
		// Run test
		err := Run(context.Background(), flags.Target.ProjectID, true, nil)
		assert.NoError(t, err)
	})

	t.Run("encodes toml format", func(t *testing.T) {
		utils.OutputFormat.Value = utils.OutputEnv
		t.Cleanup(func() { utils.OutputFormat.Value = utils.OutputPretty })
		t.Cleanup(fstest.MockStdout(t, `APPLIEDSUCCESSFULLY="false"
CURRENTCONFIG_DATABASE="false"
`))
		t.Cleanup(apitest.MockPlatformAPI(t))
		// Setup mock api
		gock.New(utils.DefaultApiHost).
			Put("v1/projects/" + flags.Target.ProjectID + "/ssl-enforcement").
			Reply(http.StatusOK).
			JSON(api.SslEnforcementResponse{})
		// Run test
		err := Run(context.Background(), flags.Target.ProjectID, false, nil)
		assert.NoError(t, err)
	})

	t.Run("throws error on network error", func(t *testing.T) {
		errNetwork := errors.New("network error")
		t.Cleanup(apitest.MockPlatformAPI(t))
		// Setup mock api
		gock.New(utils.DefaultApiHost).
			Put("/v1/projects/" + flags.Target.ProjectID + "/ssl-enforcement").
			ReplyError(errNetwork)
		// Run test
		err := Run(context.Background(), flags.Target.ProjectID, false, nil)
		assert.ErrorIs(t, err, errNetwork)
	})

	t.Run("throws error on service unavailable", func(t *testing.T) {
		utils.OutputFormat.Value = utils.OutputEnv
		t.Cleanup(func() { utils.OutputFormat.Value = utils.OutputPretty })
		t.Cleanup(apitest.MockPlatformAPI(t))
		// Setup mock api
		gock.New(utils.DefaultApiHost).
			Put("/v1/projects/" + flags.Target.ProjectID + "/ssl-enforcement").
			Reply(http.StatusServiceUnavailable)
		// Run test
		err := Run(context.Background(), flags.Target.ProjectID, false, nil)
		assert.ErrorContains(t, err, "unexpected update SSL status 503:")
	})
}
