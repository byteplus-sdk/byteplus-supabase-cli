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

package function

import (
	"context"
	"io"

	"github.com/byteplus-sdk/byteplus-supabase-cli/pkg/api"
)

type EdgeRuntimeAPI struct {
	project string
	client  api.ClientWithResponses
	eszip   EszipBundler
	maxJobs uint
}

type FunctionDeployMetadata struct {
	EntrypointPath string    `json:"entrypoint_path"`
	ImportMapPath  *string   `json:"import_map_path,omitempty"`
	Name           *string   `json:"name,omitempty"`
	StaticPatterns *[]string `json:"static_patterns,omitempty"`
	VerifyJwt      *bool     `json:"verify_jwt,omitempty"`
	SHA256         string    `json:"sha256,omitempty"`
}

type EszipBundler interface {
	Bundle(ctx context.Context, slug, entrypoint, importMap string, staticFiles []string, output io.Writer) (FunctionDeployMetadata, error)
}

func NewEdgeRuntimeAPI(project string, client api.ClientWithResponses, opts ...withOption) EdgeRuntimeAPI {
	result := EdgeRuntimeAPI{client: client, project: project}
	for _, apply := range opts {
		apply(&result)
	}
	if result.maxJobs == 0 {
		result.maxJobs = 1
	}
	return result
}

type withOption func(*EdgeRuntimeAPI)

func WithBundler(bundler EszipBundler) withOption {
	return func(era *EdgeRuntimeAPI) {
		era.eszip = bundler
	}
}

func WithMaxJobs(maxJobs uint) withOption {
	return func(era *EdgeRuntimeAPI) {
		era.maxJobs = maxJobs
	}
}
