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
	"reflect"
	"strings"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
	"github.com/go-errors/errors"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// meta holds the static metadata for a tool, driving registration and access policy (feature gating, read-only filtering).
type meta struct {
	name        string
	title       string
	description string
	// aliases are additional, backward-compatible names that route to this tool's
	// canonical name. They are deliberately NOT advertised in tools/list (kept hidden
	// to avoid duplicating the ~47-tool catalog for the model) but remain callable via
	// the alias-rewrite middleware (see aliases.go). Used when a tool's canonical name
	// is realigned with the CLI verb while old callers may still use the previous name
	// (e.g. start_workspace keeps restore_workspace working).
	aliases []string
	// feature is the group this tool belongs to; empty means unconditional (only the denylist can remove it), used for transport-layer tools.
	feature string
	// mutating marks a write tool; hidden in read-only mode.
	mutating bool
}

// handler is the business logic for a tool, returning a text result (usually JSON) or
// an error. Cross-cutting concerns such as input schema, parameter decoding, validation,
// and error mapping are handled centrally by defineTool; the handler is just a thin
// adapter over the fork-specific Run functions and byteplus.Client.
type handler[In any] func(ctx context.Context, p *policy, in In) (string, error)

// toolSpec is a registered tool: metadata plus a closure that adds it to the server
// (the closure captures the concrete In type so the registry stays a flat heterogeneous slice).
type toolSpec struct {
	meta     meta
	register func(s *mcp.Server, p *policy)
}

// defineTool wraps a typed business handler into a toolSpec.
//
// The SDK derives the input schema from In, validates and deserialises parameters
// before the handler runs; any error returned by the handler is packed into the
// result's IsError content (not a protocol-level error, so the model can self-correct).
// Out is an empty interface, so no output schema is produced and the handler's text
// is returned verbatim.
//
// The schema is generated here rather than left to mcp.AddTool so every tool can
// advertise `region`; see inputSchemaFor.
func defineTool[In any](m meta, h handler[In]) toolSpec {
	return toolSpec{
		meta: m,
		register: func(s *mcp.Server, p *policy) {
			schema, err := inputSchemaFor(reflect.TypeFor[In]())
			if err != nil {
				// The schema is a startup-time contract, so a derivation failure is a
				// programming error: fail loudly instead of registering a tool whose
				// parameters the model cannot see.
				panic(fmt.Sprintf("tool %q: %v", m.name, err))
			}
			mcp.AddTool(s, &mcp.Tool{
				Name:        m.name,
				Title:       m.title,
				Description: m.description,
				InputSchema: schema,
			}, func(ctx context.Context, req *mcp.CallToolRequest, in In) (*mcp.CallToolResult, any, error) {
				ctx = withToolRegion(ctx, in)
				// Most inputs have no Region field, so the region the caller passed is
				// read from the raw arguments; a typed value wins when both exist.
				if toolRegion(ctx) == "" && req != nil && req.Params != nil {
					ctx = withRegionValue(ctx, regionArgument(req.Params.Arguments))
				}
				out, err := h(ctx, p, in)
				if err != nil {
					if p.onToolError != nil {
						p.onToolError(ctx, m.name, err)
					}
					return nil, nil, annotateRequestID(err)
				}
				return textResult(out), nil, nil
			})
		},
	}
}

// annotateRequestID appends safe BytePlus diagnostics to a failing tool's
// error, so the model (and the human reading the transcript) can quote them when
// reporting an API failure. No-op when the error carries no BytePlus details.
func annotateRequestID(err error) error {
	details := byteplus.BytePlusErrorDetailsFromErr(err)
	if details.Empty() {
		return err
	}
	return errors.Errorf("%w%s", err, formatBytePlusErrorDetails(details))
}

func formatBytePlusErrorDetails(details byteplus.ErrorDetails) string {
	var b strings.Builder
	if details.RequestID != "" {
		fmt.Fprintf(&b, "\nRequest ID: %s", details.RequestID)
	}
	if details.StatusCode != "" {
		fmt.Fprintf(&b, "\nStatus Code: %s", details.StatusCode)
	}
	if details.ErrorCode != "" {
		fmt.Fprintf(&b, "\nError Code: %s", details.ErrorCode)
	}
	if details.Message != "" {
		fmt.Fprintf(&b, "\nMessage: %s", details.Message)
	}
	return b.String()
}

func textResult(text string) *mcp.CallToolResult {
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: text}}}
}

// toJSON serialises a value as indented JSON, the standard output format for tools.
func toJSON(v any) (string, error) {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return "", errors.Errorf("failed to encode result: %w", err)
	}
	return string(b), nil
}

// rawJSON pretty-prints a payload that the API layer already encoded, so tool
// output stays consistent without re-marshalling into an untyped map.
func rawJSON(raw json.RawMessage) (string, error) {
	if len(raw) == 0 {
		return "{}", nil
	}
	var value any
	if err := json.Unmarshal(raw, &value); err != nil {
		return string(raw), nil
	}
	return toJSON(value)
}
