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

package client

import (
	"context"
	"net/http"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/resources"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/status"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils/tenant"
	"github.com/byteplus-sdk/byteplus-supabase-cli/pkg/fetcher"
	"github.com/byteplus-sdk/byteplus-supabase-cli/pkg/storage"
	"github.com/spf13/viper"
)

func NewStorageAPI(ctx context.Context, projectRef string) (storage.StorageAPI, error) {
	client := storage.StorageAPI{}
	if len(projectRef) == 0 {
		client.Fetcher = newLocalClient()
	} else if viper.IsSet("AUTH_SERVICE_ROLE_KEY") {
		// Special case for calling storage API without personal access token
		client.Fetcher = newRemoteClient(projectRef, utils.Config.Auth.ServiceRoleKey.Value)
	} else if apiKey, err := tenant.GetApiKeys(ctx, projectRef); err == nil {
		client.Fetcher = newRemoteClient(projectRef, apiKey.ServiceRole)
	} else {
		return client, err
	}
	return client, nil
}

// NewBytePlusStorageAPI resolves a branch gateway and service role key for
// the lifetime of one Storage command. Credentials are never persisted.
func NewBytePlusStorageAPI(ctx context.Context, api *byteplus.Client, target resources.ResourceContext) (storage.StorageAPI, error) {
	access, err := api.ResolvePgMetaAccess(ctx, target.WorkspaceID, target.BranchID)
	if err != nil {
		return storage.StorageAPI{}, err
	}
	return storage.StorageAPI{Fetcher: newBytePlusRemoteClient(access.BaseURL, access.ServiceRoleKey)}, nil
}

func newLocalClient() *fetcher.Fetcher {
	return fetcher.NewServiceGateway(
		utils.Config.Api.ExternalUrl,
		utils.Config.Auth.ServiceRoleKey.Value,
		fetcher.WithHTTPClient(status.NewKongClient()),
		fetcher.WithUserAgent("SupabaseCLI/"+utils.Version),
	)
}

func newRemoteClient(projectRef, token string) *fetcher.Fetcher {
	return fetcher.NewServiceGateway(
		"https://"+utils.GetSupabaseHost(projectRef),
		token,
		fetcher.WithHTTPClient(http.DefaultClient),
		fetcher.WithUserAgent("SupabaseCLI/"+utils.Version),
	)
}

func newBytePlusRemoteClient(baseURL, token string) *fetcher.Fetcher {
	return fetcher.NewServiceGateway(
		baseURL,
		token,
		fetcher.WithHTTPClient(http.DefaultClient),
		fetcher.WithUserAgent("SupabaseCLI/"+utils.Version),
		fetcher.WithRequestEditor(func(req *http.Request) {
			// The fetcher builds each request from the caller's context, so the
			// agent driving a hosted MCP tool call is available here.
			byteplus.ApplyAttributionHeadersWithContext(req.Context(), req)
		}),
	)
}
