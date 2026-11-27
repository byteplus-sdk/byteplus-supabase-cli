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

package list

import (
	"context"
	"encoding/json"
	"net/http"
	"sort"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
	"github.com/byteplus-sdk/byteplus-supabase-cli/pkg/api"
	"github.com/go-errors/errors"
)

// RunBytePlus lists Edge Function secret digests through the selected branch gateway.
func RunBytePlus(ctx context.Context, client *byteplus.Client, workspaceID, branchID string, paging ...int) error {
	secrets, err := GetSecretDigestsBytePlus(ctx, client, workspaceID, branchID)
	if err != nil {
		return err
	}
	limit, offset := pageArgs(paging)
	return outputSecrets(secrets, limit, offset)
}

// GetSecretDigestsBytePlus resolves the selected branch and fetches secret digests.
func GetSecretDigestsBytePlus(ctx context.Context, client *byteplus.Client, workspaceID, branchID string) ([]api.SecretResponse, error) {
	access, err := client.ResolvePgMetaAccess(ctx, workspaceID, branchID)
	if err != nil {
		return nil, err
	}
	body, err := access.DoRequest(ctx, http.MethodGet, "/v1/projects/default/secrets", nil)
	if err != nil {
		return nil, err
	}
	var secrets []api.SecretResponse
	if err := json.Unmarshal(body, &secrets); err != nil {
		return nil, errors.Errorf("failed to decode secrets list response: %w", err)
	}
	sort.Slice(secrets, func(i, j int) bool {
		return secrets[i].Name < secrets[j].Name
	})
	return secrets, nil
}
