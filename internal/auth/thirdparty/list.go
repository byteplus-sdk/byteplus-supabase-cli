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

package thirdparty

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/pagination"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/go-errors/errors"
)

type ThirdPartyProvider struct {
	ID            string `json:"id"`
	Type          string `json:"type"`
	OIDCIssuerURL string `json:"oidc_issuer_url,omitempty"`
	ResolvedAt    string `json:"resolved_at,omitempty"`
	CreatedAt     string `json:"created_at,omitempty"`
	UpdatedAt     string `json:"updated_at,omitempty"`
}

func RunBytePlusList(ctx context.Context, client *byteplus.Client, workspaceID, branchID string, paging ...int) error {
	providers, err := ListThirdPartyProviders(ctx, client, workspaceID, branchID)
	if err != nil {
		return err
	}
	limit, offset := pagination.DefaultLimit, 0
	if len(paging) > 0 {
		limit = paging[0]
	}
	if len(paging) > 1 {
		offset = paging[1]
	}
	return outputProviders(providers, limit, offset)
}

func ListThirdPartyProviders(ctx context.Context, client *byteplus.Client, workspaceID, branchID string) ([]ThirdPartyProvider, error) {
	access, err := client.ResolvePgMetaAccess(ctx, workspaceID, branchID)
	if err != nil {
		return nil, err
	}
	body, err := access.DoRequest(ctx, http.MethodGet, "/auth/v1/config/third-party-auth", nil)
	if err != nil {
		return nil, err
	}
	var providers []ThirdPartyProvider
	if err := json.Unmarshal(body, &providers); err != nil {
		return nil, errors.Errorf("failed to decode third-party list response: %w", err)
	}
	return providers, nil
}

func outputProviders(providers []ThirdPartyProvider, limit, offset int) error {
	total := len(providers)
	providers = pagination.Slice(providers, offset, limit)
	switch utils.OutputFormat.Value {
	case utils.OutputPretty:
		table := "|ID|TYPE|OIDC ISSUER URL|RESOLVED AT|\n|-|-|-|-|\n"
		for _, p := range providers {
			table += fmt.Sprintf("|`%s`|`%s`|`%s`|`%s`|\n", p.ID, p.Type, p.OIDCIssuerURL, p.ResolvedAt)
		}
		if err := utils.RenderTable(table); err != nil {
			return err
		}
		pagination.FprintFooter(os.Stderr, "third-party auth providers", "", offset, len(providers), total, limit)
		return nil
	default:
		return utils.EncodeOutput(utils.OutputFormat.Value, os.Stdout,
			pagination.NewListOutput(providers, offset, len(providers), total, limit))
	}
}
