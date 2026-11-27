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
	"net/http"

	"github.com/byteplus-sdk/byteplus-supabase-cli/pkg/fetcher"
	"github.com/go-errors/errors"
)

var errGotrueVersion = errors.New("GoTrue version not found.")

type HealthResponse struct {
	Version     string `json:"version"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

func (t *TenantAPI) GetGotrueVersion(ctx context.Context) (string, error) {
	resp, err := t.Send(ctx, http.MethodGet, "/auth/v1/health", nil)
	if err != nil {
		return "", err
	}
	data, err := fetcher.ParseJSON[HealthResponse](resp.Body)
	if err != nil {
		return "", err
	}
	if len(data.Version) == 0 {
		return "", errors.New(errGotrueVersion)
	}
	return data.Version, nil
}
