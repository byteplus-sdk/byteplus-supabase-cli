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

package serve

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/testing/apitest"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/h2non/gock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLogStreamer(t *testing.T) {
	containerID := "test-container"
	retryInterval = 0

	t.Run("streams logs from container", func(t *testing.T) {
		// Setup mock docker
		require.NoError(t, apitest.MockDocker(utils.Docker))
		defer gock.OffAll()
		require.NoError(t, apitest.MockDockerLogsStream(utils.Docker, containerID, 1, strings.NewReader("")))
		// Run test
		streamer := NewLogStreamer(context.Background())
		streamer.Start(containerID)
		// Check error
		select {
		case err := <-streamer.ErrCh:
			assert.ErrorContains(t, err, "error running container: exit 1")
		case <-time.After(2 * time.Second):
			assert.Fail(t, "missing error signal from closing")
		}
		assert.Empty(t, apitest.ListUnmatchedRequests())
	})

	t.Run("retries on container exit", func(t *testing.T) {
		// Setup mock docker
		require.NoError(t, apitest.MockDocker(utils.Docker))
		defer gock.OffAll()
		require.NoError(t, apitest.MockDockerLogsStream(utils.Docker, containerID, 0, strings.NewReader("")))
		require.NoError(t, apitest.MockDockerLogsStream(utils.Docker, containerID, 137, strings.NewReader("")))
		require.NoError(t, apitest.MockDockerLogsStream(utils.Docker, containerID, 1, strings.NewReader("")))
		// Run test
		streamer := NewLogStreamer(context.Background())
		streamer.Start(containerID)
		// Check error
		select {
		case err := <-streamer.ErrCh:
			assert.ErrorContains(t, err, "error running container: exit 1")
		case <-time.After(2 * time.Second):
			assert.Fail(t, "missing error signal from closing")
		}
		assert.Empty(t, apitest.ListUnmatchedRequests())
	})

	t.Run("retries on missing container", func(t *testing.T) {
		// Setup mock docker
		require.NoError(t, apitest.MockDocker(utils.Docker))
		defer gock.OffAll()
		gock.New(utils.Docker.DaemonHost()).
			Get("/v" + utils.Docker.ClientVersion() + "/containers/" + containerID + "/logs").
			Reply(http.StatusNotFound).
			BodyString("No such container")
		gock.New(utils.Docker.DaemonHost()).
			Get("/v" + utils.Docker.ClientVersion() + "/containers/" + containerID + "/logs").
			Reply(http.StatusConflict).
			BodyString("can not get logs from container which is dead or marked for removal")
		gock.New(utils.Docker.DaemonHost()).
			Get("/v" + utils.Docker.ClientVersion() + "/containers/" + containerID + "/logs").
			Reply(http.StatusOK)
		gock.New(utils.Docker.DaemonHost()).
			Get("/v" + utils.Docker.ClientVersion() + "/containers/" + containerID + "/json").
			Reply(http.StatusNotFound).
			BodyString("No such object")
		require.NoError(t, apitest.MockDockerLogsStream(utils.Docker, containerID, 1, strings.NewReader("")))
		// Run test
		streamer := NewLogStreamer(context.Background())
		streamer.Start(containerID)
		// Check error
		select {
		case err := <-streamer.ErrCh:
			assert.ErrorContains(t, err, "error running container: exit 1")
		case <-time.After(2 * time.Second):
			assert.Fail(t, "missing error signal from closing")
		}
		assert.Empty(t, apitest.ListUnmatchedRequests())
	})
}
