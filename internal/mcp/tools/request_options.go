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
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

type requestOptionsContextKey struct{}

// requestOptionsFromURL derives the per-session access policy from the MCP URL
// query string. A hosted deployment serves many callers from one process, so the
// policy cannot be fixed at startup: each session names its own scope. Absent
// parameters keep the process-level defaults.
func requestOptionsFromURL(r *http.Request, defaults Options) (Options, error) {
	options := defaults
	query := r.URL.Query()

	if values, ok := query["features"]; ok {
		options.Features = splitRequestCSV(firstQueryValue(values))
	}
	if values, ok := query["workspace_id"]; ok {
		workspaceID := strings.TrimSpace(firstQueryValue(values))
		if workspaceID == "" {
			return Options{}, fmt.Errorf("workspace_id must not be empty")
		}
		options.WorkspaceRef = workspaceID
	}
	if values, ok := query["region"]; ok {
		region := strings.TrimSpace(firstQueryValue(values))
		if region == "" {
			return Options{}, fmt.Errorf("region must not be empty")
		}
		options.Region = region
	}
	if values, ok := query["read_only"]; ok {
		readOnly, err := parseQueryBool(firstQueryValue(values))
		if err != nil {
			return Options{}, fmt.Errorf("read_only must be a boolean")
		}
		options.ReadOnly = readOnly
	}
	if err := ValidateOptions(options); err != nil {
		return Options{}, err
	}
	return options, nil
}

func firstQueryValue(values []string) string {
	if len(values) == 0 {
		return ""
	}
	return values[0]
}

// parseQueryBool accepts the 1/yes/on spellings used by the CLI env vars as well
// as the strconv forms, so a working config is not rejected over its spelling.
func parseQueryBool(value string) (bool, error) {
	value = strings.ToLower(strings.TrimSpace(value))
	switch value {
	case "1", "true", "yes", "on":
		return true, nil
	case "0", "false", "no", "off":
		return false, nil
	}
	return false, fmt.Errorf("%q is not a boolean", value)
}

func splitRequestCSV(value string) []string {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	parts := strings.Split(value, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func withRequestOptions(ctx context.Context, options Options) context.Context {
	return context.WithValue(ctx, requestOptionsContextKey{}, options)
}

// RequestOptionsFromContext returns the policy bound to this request, falling
// back to the process defaults when the request carried none.
func RequestOptionsFromContext(ctx context.Context, defaults Options) Options {
	if options, ok := ctx.Value(requestOptionsContextKey{}).(Options); ok {
		return options
	}
	return defaults
}

// RequestOptionsMiddleware applies the URL-derived policy to the request context
// so the server factory can build a correctly scoped MCP server per session.
// Invalid values are rejected here rather than surfacing later as confusing
// per-tool errors.
func RequestOptionsMiddleware(next http.Handler, defaults Options) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		options, err := requestOptionsFromURL(r, defaults)
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
			return
		}
		next.ServeHTTP(w, r.WithContext(withRequestOptions(r.Context(), options)))
	})
}
