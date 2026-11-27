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

package pause

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/testing/apitest"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils/flags"
	"github.com/byteplus-sdk/byteplus-supabase-cli/pkg/api"
	"github.com/google/uuid"
	"github.com/h2non/gock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPauseBranch(t *testing.T) {
	flags.Target.ProjectID = apitest.RandomProjectRef()

	t.Run("pauses a branch", func(t *testing.T) {
		t.Cleanup(apitest.MockPlatformAPI(t))
		// Setup mock api
		gock.New(utils.DefaultApiHost).
			Post("/v1/projects/" + flags.Target.ProjectID + "/pause").
			Reply(http.StatusOK)
		// Run test
		err := Run(context.Background(), flags.Target.ProjectID)
		assert.NoError(t, err)
	})

	t.Run("throws error on network error", func(t *testing.T) {
		errNetwork := errors.New("network error")
		t.Cleanup(apitest.MockPlatformAPI(t))
		// Setup mock api
		gock.New(utils.DefaultApiHost).
			Post("/v1/projects/" + flags.Target.ProjectID + "/pause").
			ReplyError(errNetwork)
		// Run test
		err := Run(context.Background(), flags.Target.ProjectID)
		assert.ErrorIs(t, err, errNetwork)
	})

	t.Run("throws error on service unavailable", func(t *testing.T) {
		t.Cleanup(apitest.MockPlatformAPI(t))
		// Setup mock api
		gock.New(utils.DefaultApiHost).
			Post("/v1/projects/" + flags.Target.ProjectID + "/pause").
			Reply(http.StatusServiceUnavailable)
		// Run test
		err := Run(context.Background(), flags.Target.ProjectID)
		assert.ErrorContains(t, err, "unexpected pause branch status 503:")
	})
}

func TestBranchProjectRef(t *testing.T) {
	flags.Target.ProjectID = apitest.RandomProjectRef()

	t.Run("get by name", func(t *testing.T) {
		branchRef := apitest.RandomProjectRef()
		t.Cleanup(apitest.MockPlatformAPI(t))
		// Setup mock api
		gock.New(utils.DefaultApiHost).
			Get("/v1/projects/" + flags.Target.ProjectID + "/branches/develop").
			Reply(http.StatusOK).
			JSON(api.BranchResponse{ProjectRef: branchRef})
		// run test
		ref, err := GetBranchProjectRef(context.Background(), "develop")
		assert.NoError(t, err)
		assert.Equal(t, branchRef, ref)
	})

	t.Run("throws error on missing branch", func(t *testing.T) {
		t.Cleanup(apitest.MockPlatformAPI(t))
		// Setup mock api
		gock.New(utils.DefaultApiHost).
			Get("/v1/projects/" + flags.Target.ProjectID + "/branches/missing").
			Reply(http.StatusNotFound)
		// Run test
		_, err := GetBranchProjectRef(context.Background(), "missing")
		assert.ErrorContains(t, err, "unexpected find branch status 404:")
	})

	t.Run("get by id", func(t *testing.T) {
		brancRef := apitest.RandomProjectRef()
		branchId, err := uuid.NewUUID()
		require.NoError(t, err)
		t.Cleanup(apitest.MockPlatformAPI(t))
		// Setup mock api
		gock.New(utils.DefaultApiHost).
			Get("/v1/branches/" + branchId.String()).
			Reply(http.StatusOK).
			JSON(api.BranchDetailResponse{Ref: brancRef})
		// Run test
		ref, err := GetBranchProjectRef(context.Background(), branchId.String())
		assert.NoError(t, err)
		assert.Equal(t, brancRef, ref)
	})

	t.Run("throws error on network error", func(t *testing.T) {
		errNetwork := errors.New("network error")
		branchId, err := uuid.NewUUID()
		require.NoError(t, err)
		t.Cleanup(apitest.MockPlatformAPI(t))
		// Setup mock api
		gock.New(utils.DefaultApiHost).
			Get("/v1/branches/" + branchId.String()).
			ReplyError(errNetwork)
		// Run test
		_, err = GetBranchProjectRef(context.Background(), branchId.String())
		assert.ErrorIs(t, err, errNetwork)
	})

	t.Run("throws error on service unavailable", func(t *testing.T) {
		branchId, err := uuid.NewUUID()
		require.NoError(t, err)
		t.Cleanup(apitest.MockPlatformAPI(t))
		// Setup mock api
		gock.New(utils.DefaultApiHost).
			Get("/v1/branches/" + branchId.String()).
			Reply(http.StatusServiceUnavailable)
		// Run test
		_, err = GetBranchProjectRef(context.Background(), branchId.String())
		assert.ErrorContains(t, err, "unexpected get branch status 503:")
	})
}
