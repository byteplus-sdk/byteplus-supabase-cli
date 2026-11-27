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

// Copyright (c) 2021 Supabase, Inc. and contributors
//
// This file has been modified by BytePlus Pte. Ltd.
//
// Original file was released under MIT License, with the full license text
// available at https://github.com/supabase/cli/blob/main/LICENSE.
//
// This modified file is released under the same license.

package utils

import (
	"context"
	"net/http"
	"os"
	"sync"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/release"
	"github.com/google/go-github/v62/github"
	"golang.org/x/oauth2"
)

var (
	githubClient *github.Client
	githubOnce   sync.Once
)

func GetGitHubClient(ctx context.Context) *github.Client {
	githubOnce.Do(func() {
		var client *http.Client
		if token := os.Getenv("GITHUB_TOKEN"); len(token) > 0 {
			ts := oauth2.StaticTokenSource(
				&oauth2.Token{AccessToken: token},
			)
			client = oauth2.NewClient(ctx, ts)
		}
		githubClient = github.NewClient(client)
	})
	return githubClient
}

const (
	CLI_OWNER = "supabase"
	CLI_REPO  = "cli"

	// Update check uses npm's latest dist-tag as the source of truth: the CLI is distributed
	// via npm and binaries are pulled from CDN by postinstall, so the latest npm version is
	// what `npm i -g ...@latest` actually installs. Both the check here and the install in
	// internal/update reference these shared constants.
	NpmRegistry = release.DefaultRegistry
	NpmPackage  = release.DefaultPackage
)

// GetLatestRelease queries the npm registry's latest dist-tag and returns a "v"-prefixed version
// string (for semver comparison with utils.Version).
func GetLatestRelease(ctx context.Context) (string, error) {
	return release.DefaultClient().GetLatestVersion(ctx)
}
