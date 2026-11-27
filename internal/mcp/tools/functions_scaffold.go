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

package tools

import (
	"strings"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/functions/gateway"
	functionsnew "github.com/byteplus-sdk/byteplus-supabase-cli/internal/functions/new"
)

// Python native runtimes boot via a `run.sh` launcher (uvicorn app:app) plus a
// `requirements.txt`. The CLI deploy path uploads these from disk (scaffolded by
// `functions new`), but the MCP tool only receives a single code string — so the
// gateway rejects the deploy with "no run.sh found". We reuse the exact templates
// embedded by `functions new` (single source of truth, no copy) and inject them
// here in the MCP layer.

// isPythonRuntime reports whether runtime is one of the native Python runtimes.
func isPythonRuntime(runtime string) bool {
	return strings.HasPrefix(strings.TrimSpace(runtime), "native-python")
}

// ensurePythonScaffold appends the run.sh launcher and requirements.txt that a
// native Python Edge Function needs to boot, unless the caller already supplied
// them. For non-Python runtimes it returns files unchanged. A non-empty
// requirements override replaces the default fastapi/uvicorn dependency list.
func ensurePythonScaffold(files []gateway.File, runtime, requirements string) []gateway.File {
	if !isPythonRuntime(runtime) {
		return files
	}
	if !hasGatewayFile(files, "run.sh") {
		files = append(files, gateway.File{Name: "run.sh", Content: functionsnew.PythonRunSh()})
	}
	if !hasGatewayFile(files, "requirements.txt") {
		content := strings.TrimSpace(requirements)
		if content == "" {
			content = functionsnew.PythonRequirements()
		} else {
			content += "\n"
		}
		files = append(files, gateway.File{Name: "requirements.txt", Content: content})
	}
	return files
}

func hasGatewayFile(files []gateway.File, name string) bool {
	for _, f := range files {
		if f.Name == name {
			return true
		}
	}
	return false
}
