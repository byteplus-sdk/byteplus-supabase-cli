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
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

const (
	DefaultRegistry = "https://registry.npmjs.org"
	DefaultPackage  = "@byteplus-supabase/cli"
)

type Options struct {
	HTTPClient  *http.Client
	Registry    string
	PackageName string
}

type Client struct {
	httpClient  *http.Client
	registry    string
	packageName string
}

func NewClient(options Options) *Client {
	httpClient := options.HTTPClient
	if httpClient == nil {
		httpClient = http.DefaultClient
	}
	registry := strings.TrimRight(options.Registry, "/")
	if registry == "" {
		registry = DefaultRegistry
	}
	packageName := strings.TrimSpace(options.PackageName)
	if packageName == "" {
		packageName = DefaultPackage
	}
	return &Client{
		httpClient:  httpClient,
		registry:    registry,
		packageName: packageName,
	}
}

func DefaultClient() *Client {
	return NewClient(Options{})
}

func (c *Client) GetLatestVersion(ctx context.Context) (string, error) {
	requestURL := c.registry + "/" + c.packageName + "/latest"
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, requestURL, nil)
	if err != nil {
		return "", fmt.Errorf("creating release request: %w", err)
	}
	response, err := c.httpClient.Do(request)
	if err != nil {
		return "", fmt.Errorf("fetching latest release: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("fetching latest release: status %d", response.StatusCode)
	}
	var manifest struct {
		Version string `json:"version"`
	}
	if err := json.NewDecoder(response.Body).Decode(&manifest); err != nil {
		return "", fmt.Errorf("parsing latest release: %w", err)
	}
	if strings.TrimSpace(manifest.Version) == "" {
		return "", nil
	}
	return "v" + strings.TrimPrefix(strings.TrimSpace(manifest.Version), "v"), nil
}
