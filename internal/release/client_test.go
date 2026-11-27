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

package release

import (
	"context"
	"net/http"
	"testing"

	"github.com/h2non/gock"
	"github.com/stretchr/testify/require"
)

func TestClientGetLatestVersion(t *testing.T) {
	defer gock.OffAll()
	gock.New(DefaultRegistry).
		Get("/" + DefaultPackage + "/latest").
		Reply(http.StatusOK).
		JSON(map[string]string{"version": "v2.0.0"})

	version, err := DefaultClient().GetLatestVersion(context.Background())
	require.NoError(t, err)
	require.Equal(t, "v2.0.0", version)
	require.Empty(t, gock.Pending())
}

func TestClientGetLatestVersionAllowsMissingVersion(t *testing.T) {
	defer gock.OffAll()
	gock.New(DefaultRegistry).
		Get("/" + DefaultPackage + "/latest").
		Reply(http.StatusOK).
		JSON(map[string]string{})

	version, err := DefaultClient().GetLatestVersion(context.Background())
	require.NoError(t, err)
	require.Empty(t, version)
}
