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

// Package engine dispatches a CLI command to the implementation that fits a
// workspace's engine, so a command that behaves differently on the Supabase and
// PostgreSQL engines does not decide with an "if engine == X" at the call site.
//
// The model is: each engine is a Provider that registers the capabilities it
// implements — a capability is a small interface (EndpointResolver, and more as
// other seams diverge). A command asks For the provider of a workspace's engine
// and reaches for the capability it needs; a capability the engine did not
// register is a clear "not supported for this engine" rather than a downstream
// API error.
//
// The registry below is the one place a new engine, or a new per-engine method,
// is wired. Whether an engine is managed at all stays with
// byteplus.IsManageableEngine — the lightweight gate every control-plane
// command already shares — and For reuses it, so the two never drift.
package engine

import (
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
	"github.com/go-errors/errors"
)

// Provider is one workspace engine and the capabilities it registers. An engine
// wires only the capabilities it implements and leaves the rest nil; a nil
// capability means the command that needs it is not available on that engine.
type Provider struct {
	Type     string
	Endpoint EndpointResolver
	Query    QueryExecutor
}

// registry holds the engine supported by this CLI.
var registry = map[string]*Provider{
	byteplus.EngineTypeSupabase: {
		Type:     byteplus.EngineTypeSupabase,
		Endpoint: supabaseEndpointResolver{},
		Query:    supabaseQueryExecutor{},
	},
}

// generic is the provider for a workspace the API did not tag with an engine.
// It is managed by engine-agnostic commands but carries no engine-specific
// capability, so a command that needs one reports it unsupported rather than
// guessing which engine's method to run.
var generic = &Provider{}

// For returns the provider for a workspace's engine. An engine the CLI does not
// manage yields an error using the same gate as control-plane commands.
func For(engineType string) (*Provider, error) {
	if !byteplus.IsManageableEngine(engineType) {
		return nil, errors.Errorf("workspace engine %q is not supported by this CLI (expected Supabase or PostgreSQL)", engineType)
	}
	if p, ok := registry[engineType]; ok {
		return p, nil
	}
	return generic, nil
}

// Unsupported is the uniform error for a command whose capability an engine did
// not register: the engine is managed, but this particular method is not wired
// for it.
func Unsupported(command, engineType string) error {
	if engineType == "" {
		engineType = "unknown"
	}
	return errors.Errorf("%s is not supported for %s-engine workspaces", command, engineType)
}
