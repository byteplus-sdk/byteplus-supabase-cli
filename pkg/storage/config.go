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

package storage

import (
	"context"
	"net/http"

	"github.com/byteplus-sdk/byteplus-supabase-cli/pkg/fetcher"
)

// StorageConfigResponse is the Storage service runtime configuration returned by
// GET /storage/v1/config.
type StorageConfigResponse struct {
	FileSizeLimit      *int64 `json:"fileSizeLimit,omitempty"`
	TotalFileSizeLimit *int64 `json:"totalFileSizeLimit,omitempty"`
	Features           any    `json:"features,omitempty"`
}

// GetStorageConfig fetches the Storage service config, mirroring the typed
// accessors in buckets.go.
func (s *StorageAPI) GetStorageConfig(ctx context.Context) (StorageConfigResponse, error) {
	resp, err := s.Send(ctx, http.MethodGet, "/storage/v1/config", nil)
	if err != nil {
		return StorageConfigResponse{}, err
	}
	return fetcher.ParseJSON[StorageConfigResponse](resp.Body)
}
