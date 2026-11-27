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

package tenant

import (
	"context"
	"strings"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/byteplus-sdk/byteplus-supabase-cli/pkg/api"
	"github.com/byteplus-sdk/byteplus-supabase-cli/pkg/cast"
	"github.com/byteplus-sdk/byteplus-supabase-cli/pkg/fetcher"
	"github.com/go-errors/errors"
)

var (
	ErrAuthToken  = errors.New("Authorization failed for the access token and project ref pair")
	errMissingKey = errors.New("Anon key not found.")
)

type ApiKey struct {
	Anon        string
	ServiceRole string
}

func (a ApiKey) IsEmpty() bool {
	return len(a.Anon) == 0 && len(a.ServiceRole) == 0
}

func NewApiKey(resp []api.ApiKeyResponse) ApiKey {
	var result ApiKey
	for _, key := range resp {
		value, err := key.ApiKey.Get()
		if err != nil {
			continue
		}
		if t, err := key.Type.Get(); err == nil {
			switch t {
			case api.ApiKeyResponseTypePublishable:
				result.Anon = value
				continue
			case api.ApiKeyResponseTypeSecret:
				if isServiceRole(key) {
					result.ServiceRole = value
				}
				continue
			}
		}
		switch key.Name {
		case "anon":
			if len(result.Anon) == 0 {
				result.Anon = value
			}
		case "service_role":
			if len(result.ServiceRole) == 0 {
				result.ServiceRole = value
			}
		}
	}
	return result
}

func isServiceRole(key api.ApiKeyResponse) bool {
	if tmpl, err := key.SecretJwtTemplate.Get(); err == nil {
		if role, ok := tmpl["role"].(string); ok {
			return strings.EqualFold(role, "service_role")
		}
	}
	return false
}

func GetApiKeys(ctx context.Context, projectRef string) (ApiKey, error) {
	resp, err := utils.GetSupabase().V1GetProjectApiKeysWithResponse(ctx, projectRef, &api.V1GetProjectApiKeysParams{
		Reveal: cast.Ptr(true),
	})
	if err != nil {
		return ApiKey{}, errors.Errorf("failed to get api keys: %w", err)
	}
	if resp.JSON200 == nil {
		return ApiKey{}, errors.Errorf("%w: %s", ErrAuthToken, string(resp.Body))
	}
	keys := NewApiKey(*resp.JSON200)
	if keys.IsEmpty() {
		return ApiKey{}, errors.New(errMissingKey)
	}
	return keys, nil
}

type TenantAPI struct {
	*fetcher.Fetcher
}

func NewTenantAPI(ctx context.Context, projectRef, serviceKey string) TenantAPI {
	return TenantAPI{Fetcher: fetcher.NewServiceGateway(
		"https://"+utils.GetSupabaseHost(projectRef),
		serviceKey,
		fetcher.WithUserAgent("SupabaseCLI/"+utils.Version),
	)}
}
