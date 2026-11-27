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

package local

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"os"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/mcp/tools"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	serverName         = "byteplus-supabase-cli"
	serverTitle        = "BytePlus Supabase CLI"
	serverInstructions = "Tools for managing ByteAIDAP Supabase workspaces, branches, " +
		"database, edge functions and storage."
)

// Serve builds the MCP server and runs it over stdio until the context is cancelled
// (Ctrl-C) or the client disconnects.
//
// stdout carries the JSON-RPC stream only; all logs go to stderr.
//
// A client disconnect closes stdin, causing the transport to return io.EOF; both that
// and a context cancellation are treated as clean shutdowns — the function returns nil
// so the process exits with status 0 rather than surfacing a spurious error.
func Serve(ctx context.Context, opts tools.Options) error {
	if err := tools.ValidateOptions(opts); err != nil {
		return err
	}
	err := newServer(opts, os.Stderr).Run(ctx, &mcp.StdioTransport{})
	if errors.Is(err, io.EOF) || errors.Is(err, context.Canceled) {
		return nil
	}
	return err
}

// newServer assembles an MCP server from the given options. logw receives all structured logs (never written to stdout to keep the protocol stream clean).
func newServer(opts tools.Options, logw io.Writer) *mcp.Server {
	level := slog.LevelInfo
	if opts.Debug {
		level = slog.LevelDebug
	}
	logger := slog.New(slog.NewTextHandler(logw, &slog.HandlerOptions{Level: level}))

	srv := mcp.NewServer(&mcp.Implementation{
		Name:    serverName,
		Title:   serverTitle,
		Version: tools.Version(),
	}, &mcp.ServerOptions{
		Logger:       logger,
		Instructions: serverInstructions,
	})

	tools.RegisterTools(srv, opts)
	return srv
}

// version returns the build-time CLI version; falls back to "dev" when running from source (ldflags only inject utils.Version in release builds).
