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
	"time"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/resources"
	"github.com/byteplus-sdk/byteplus-supabase-cli/pkg/api"
	"github.com/go-errors/errors"
)

type byteplusFunctionResponse struct {
	CreatedAt      string                     `json:"created_at"`
	EntrypointPath *string                    `json:"entrypoint_path,omitempty"`
	EzbrSHA256     *string                    `json:"ezbr_sha256,omitempty"`
	ID             string                     `json:"id"`
	ImportMap      *bool                      `json:"import_map,omitempty"`
	ImportMapPath  *string                    `json:"import_map_path,omitempty"`
	Name           string                     `json:"name"`
	Slug           string                     `json:"slug"`
	Status         api.FunctionResponseStatus `json:"status"`
	UpdatedAt      string                     `json:"updated_at"`
	VerifyJWT      *bool                      `json:"verify_jwt,omitempty"`
	Version        int                        `json:"version"`
}

// RunBytePlus lists Edge Functions through the selected branch gateway.
func RunBytePlus(ctx context.Context, client *byteplus.Client, target resources.ResourceContext, paging ...int) error {
	functions, err := GetBytePlusFunctions(ctx, client, target)
	if err != nil {
		return err
	}
	limit, offset := pageArgs(paging)
	return outputFunctions(functions, limit, offset)
}

// GetBytePlusFunctions resolves the selected branch and fetches deployed functions.
func GetBytePlusFunctions(ctx context.Context, client *byteplus.Client, target resources.ResourceContext) ([]api.FunctionResponse, error) {
	access, err := client.ResolvePgMetaAccess(ctx, target.WorkspaceID, target.BranchID)
	if err != nil {
		return nil, err
	}
	return GetBytePlusFunctionsWithAccess(ctx, access)
}

// GetBytePlusFunctionsWithAccess fetches functions using already resolved branch access.
func GetBytePlusFunctionsWithAccess(ctx context.Context, access byteplus.PgMetaAccess) ([]api.FunctionResponse, error) {
	// The trailing slash is required by the edge-function-go route for /functions/v1/.
	body, err := access.DoRequest(ctx, http.MethodGet, "/functions/v1/", nil)
	if err != nil {
		return nil, err
	}
	var remoteFunctions []byteplusFunctionResponse
	if err := json.Unmarshal(body, &remoteFunctions); err != nil {
		return nil, errors.Errorf("failed to decode functions list response: %w", err)
	}
	functions := make([]api.FunctionResponse, 0, len(remoteFunctions))
	for _, remoteFunction := range remoteFunctions {
		createdAt, err := parseBytePlusTimestamp(remoteFunction.CreatedAt)
		if err != nil {
			return nil, errors.Errorf("failed to decode function %s created_at: %w", remoteFunction.Slug, err)
		}
		updatedAt, err := parseBytePlusTimestamp(remoteFunction.UpdatedAt)
		if err != nil {
			return nil, errors.Errorf("failed to decode function %s updated_at: %w", remoteFunction.Slug, err)
		}
		functions = append(functions, api.FunctionResponse{
			CreatedAt:      createdAt,
			EntrypointPath: remoteFunction.EntrypointPath,
			EzbrSha256:     remoteFunction.EzbrSHA256,
			Id:             remoteFunction.ID,
			ImportMap:      remoteFunction.ImportMap,
			ImportMapPath:  remoteFunction.ImportMapPath,
			Name:           remoteFunction.Name,
			Slug:           remoteFunction.Slug,
			Status:         remoteFunction.Status,
			UpdatedAt:      updatedAt,
			VerifyJwt:      remoteFunction.VerifyJWT,
			Version:        remoteFunction.Version,
		})
	}
	return functions, nil
}

func parseBytePlusTimestamp(value string) (int64, error) {
	timestamp, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return 0, err
	}
	return timestamp.UnixMilli(), nil
}
