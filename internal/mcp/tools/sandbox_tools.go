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
	"net/http"
	"net/url"
	"strings"
	"unicode/utf8"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
	sandboxclient "github.com/byteplus-sdk/byteplus-supabase-cli/internal/sandbox"
	"github.com/go-errors/errors"
)

// sandboxTools registers the Sandbox group: lifecycle and quota operations go
// through the ByteAIDAP management API, while exec/code/process/port operations
// run against the branch data-plane proxy.
//
// File transfer (upload/download) is deliberately absent: an MCP tool call
// carries text, not binary payloads, so those operations stay CLI-only.
func sandboxTools() []toolSpec {
	return []toolSpec{
		defineTool(meta{
			name:        "list_sandboxes",
			title:       "List sandboxes",
			feature:     featureSandbox,
			description: "List the Sandboxes in a workspace branch.",
		}, listSandboxes),
		defineTool(meta{
			name:        "get_sandbox",
			title:       "Get sandbox",
			feature:     featureSandbox,
			description: "Show one Sandbox's details.",
		}, getSandbox),
		defineTool(meta{
			name:        "create_sandbox",
			title:       "Create sandbox",
			feature:     featureSandbox,
			mutating:    true,
			description: "Create a Sandbox from a template. Resolve the template with list_sandbox_templates first.",
		}, createSandbox),
		defineTool(meta{
			name:        "kill_sandbox",
			title:       "Kill sandbox",
			feature:     featureSandbox,
			mutating:    true,
			description: "Stop one or more Sandboxes. Irreversible for the Sandbox instance.",
		}, killSandbox),
		defineTool(meta{
			name:        "set_sandbox_timeout",
			title:       "Set sandbox timeout",
			feature:     featureSandbox,
			mutating:    true,
			description: "Set how long a Sandbox keeps running, in seconds.",
		}, setSandboxTimeout),
		defineTool(meta{
			name:        "connect_sandbox",
			title:       "Connect to sandbox",
			feature:     featureSandbox,
			mutating:    true,
			description: "Connect to a running or paused Sandbox, resuming it if needed.",
		}, connectSandbox),
		defineTool(meta{
			name:        "exec_sandbox",
			title:       "Execute a command in a sandbox",
			feature:     featureSandbox,
			mutating:    true,
			description: "Run a command inside a Sandbox and return its output.",
		}, execSandbox),
		defineTool(meta{
			name:        "run_sandbox_code",
			title:       "Run code in a sandbox",
			feature:     featureSandbox,
			mutating:    true,
			description: "Execute Python code in a code-interpreter Sandbox and return its output.",
		}, runSandboxCode),
		defineTool(meta{
			name:        "list_sandbox_files",
			title:       "List sandbox files",
			feature:     featureSandbox,
			description: "List files and directories inside a Sandbox.",
		}, listSandboxFiles),
		defineTool(meta{
			name:        "read_sandbox_file",
			title:       "Read sandbox file",
			feature:     featureSandbox,
			description: "Read a UTF-8 text file from a Sandbox. Binary files are rejected; use the CLI for those.",
		}, readSandboxFile),
		defineTool(meta{
			name:        "write_sandbox_file",
			title:       "Write sandbox file",
			feature:     featureSandbox,
			mutating:    true,
			description: "Write UTF-8 text content to a file inside a Sandbox, creating or overwriting it.",
		}, writeSandboxFile),
		defineTool(meta{
			name:        "sandbox_file_exists",
			title:       "Check sandbox file exists",
			feature:     featureSandbox,
			description: "Report whether a path exists inside a Sandbox.",
		}, sandboxFileExists),
		defineTool(meta{
			name:        "make_sandbox_dir",
			title:       "Create sandbox directory",
			feature:     featureSandbox,
			mutating:    true,
			description: "Create a directory inside a Sandbox.",
		}, makeSandboxDir),
		defineTool(meta{
			name:        "get_sandbox_file_info",
			title:       "Get sandbox file info",
			feature:     featureSandbox,
			description: "Show stat information for a path inside a Sandbox.",
		}, getSandboxFileInfo),
		defineTool(meta{
			name:        "remove_sandbox_file",
			title:       "Remove sandbox file",
			feature:     featureSandbox,
			mutating:    true,
			description: "Remove a file or directory inside a Sandbox.",
		}, removeSandboxFile),
		defineTool(meta{
			name:        "rename_sandbox_file",
			title:       "Rename sandbox file",
			feature:     featureSandbox,
			mutating:    true,
			description: "Move or rename a path inside a Sandbox.",
		}, renameSandboxFile),
		defineTool(meta{
			name:        "get_sandbox_port_url",
			title:       "Get sandbox port preview URL",
			feature:     featureSandbox,
			description: "Return the preview URL that exposes a port from a Sandbox.",
		}, getSandboxPortURL),
		defineTool(meta{
			name:        "start_sandbox_process",
			title:       "Start sandbox process",
			feature:     featureSandbox,
			mutating:    true,
			description: "Start a process in a Sandbox and wait for its output.",
		}, startSandboxProcess),
		defineTool(meta{
			name:        "get_sandbox_health",
			title:       "Check sandbox health",
			feature:     featureSandbox,
			description: "Check whether a Sandbox is healthy and responsive.",
		}, getSandboxHealth),
		defineTool(meta{
			name:        "get_sandbox_logs",
			title:       "Get sandbox logs",
			feature:     featureSandbox,
			description: "Fetch the runtime logs of a Sandbox.",
		}, getSandboxLogs),
		defineTool(meta{
			name:        "get_sandbox_metrics",
			title:       "Get sandbox metrics",
			feature:     featureSandbox,
			description: "Fetch runtime metrics of a Sandbox.",
		}, getSandboxMetrics),
		defineTool(meta{
			name:        "list_sandbox_templates",
			title:       "List sandbox templates",
			feature:     featureSandbox,
			description: "List the Sandbox templates available in a workspace branch.",
		}, listSandboxTemplates),
		defineTool(meta{
			name:        "get_sandbox_quota",
			title:       "Get sandbox quota",
			feature:     featureSandbox,
			description: "Show the default daily Sandbox quota for the branch.",
		}, getSandboxQuota),
		defineTool(meta{
			name:        "set_sandbox_quota",
			title:       "Set sandbox quota",
			feature:     featureSandbox,
			mutating:    true,
			description: "Set the default daily Sandbox limit per user for the branch.",
		}, setSandboxQuota),
		defineTool(meta{
			name:        "list_sandbox_users",
			title:       "List sandbox users",
			feature:     featureSandbox,
			description: "List Sandbox user permissions, quotas, and usage.",
		}, listSandboxUsers),
	}
}

type sandboxIDInput struct {
	WorkspaceID string `json:"workspace_id,omitempty" jsonschema:"Supabase workspace (project) id; omit when the server is scoped to a single workspace"`
	BranchID    string `json:"branch_id,omitempty" jsonschema:"branch id; defaults to the workspace's default branch"`
	SandboxID   string `json:"sandbox_id" jsonschema:"Sandbox id"`
	Region      string `json:"region,omitempty"`
}

type listSandboxesInput struct {
	WorkspaceID string `json:"workspace_id,omitempty" jsonschema:"Supabase workspace (project) id; omit when the server is scoped to a single workspace"`
	BranchID    string `json:"branch_id,omitempty" jsonschema:"branch id; defaults to the workspace's default branch"`
	Limit       int    `json:"limit,omitempty" jsonschema:"maximum number of sandboxes to return; defaults to 10"`
	Offset      int    `json:"offset,omitempty" jsonschema:"pagination offset"`
	Region      string `json:"region,omitempty"`
}

func listSandboxes(ctx context.Context, p *policy, in listSandboxesInput) (string, error) {
	client, workspaceID, branchID, err := p.resolveSandboxTarget(ctx, sandboxTarget{
		WorkspaceID: in.WorkspaceID, BranchID: in.BranchID, Region: in.Region,
	})
	if err != nil {
		return "", err
	}
	result, err := client.DescribeSandboxes(ctx, byteplus.DescribeSandboxesParams{
		WorkspaceID: workspaceID, BranchID: branchID,
		Limit: listLimit(in.Limit), Offset: in.Offset,
	})
	if err != nil {
		return "", err
	}
	return toJSON(result)
}

func getSandbox(ctx context.Context, p *policy, in sandboxIDInput) (string, error) {
	sandboxID, err := requireSandboxID(in.SandboxID)
	if err != nil {
		return "", err
	}
	client, workspaceID, branchID, err := p.resolveSandboxTarget(ctx, sandboxTarget{
		WorkspaceID: in.WorkspaceID, BranchID: in.BranchID, Region: in.Region,
	})
	if err != nil {
		return "", err
	}
	result, err := client.DescribeSandboxes(ctx, byteplus.DescribeSandboxesParams{
		WorkspaceID: workspaceID, BranchID: branchID, SandboxID: sandboxID, Limit: 1,
	})
	if err != nil {
		return "", err
	}
	return toJSON(result)
}

type createSandboxInput struct {
	WorkspaceID         string            `json:"workspace_id,omitempty" jsonschema:"Supabase workspace (project) id; omit when the server is scoped to a single workspace"`
	BranchID            string            `json:"branch_id,omitempty" jsonschema:"branch id; defaults to the workspace's default branch"`
	TemplateID          string            `json:"template_id" jsonschema:"Sandbox template id; resolve it with list_sandbox_templates"`
	Timeout             int               `json:"timeout,omitempty" jsonschema:"Sandbox lifetime in seconds; omit for the template default"`
	Secure              *bool             `json:"secure,omitempty" jsonschema:"require an access token for data-plane calls to this sandbox"`
	AllowInternetAccess *bool             `json:"allow_internet_access,omitempty" jsonschema:"allow outbound internet access from the sandbox"`
	Metadata            map[string]string `json:"metadata,omitempty" jsonschema:"key/value metadata attached to the sandbox"`
	EnvVars             map[string]string `json:"env_vars,omitempty" jsonschema:"environment variables for the sandbox"`
	Region              string            `json:"region,omitempty"`
}

func createSandbox(ctx context.Context, p *policy, in createSandboxInput) (string, error) {
	client, _, _, _, err := p.sandboxDataPlaneClient(ctx, sandboxTarget{
		WorkspaceID: in.WorkspaceID, BranchID: in.BranchID, Region: in.Region,
	})
	if err != nil {
		return "", err
	}
	result, err := client.Create(ctx, sandboxclient.CreateRequest{
		TemplateID:          strings.TrimSpace(in.TemplateID),
		Timeout:             in.Timeout,
		Secure:              in.Secure,
		AllowInternetAccess: in.AllowInternetAccess,
		Metadata:            in.Metadata,
		EnvVars:             in.EnvVars,
	})
	if err != nil {
		return "", err
	}
	return rawJSON(result)
}

type killSandboxInput struct {
	WorkspaceID string   `json:"workspace_id,omitempty" jsonschema:"Supabase workspace (project) id; omit when the server is scoped to a single workspace"`
	BranchID    string   `json:"branch_id,omitempty" jsonschema:"branch id; defaults to the workspace's default branch"`
	SandboxIDs  []string `json:"sandbox_ids" jsonschema:"Sandbox ids to stop"`
	Region      string   `json:"region,omitempty"`
}

func killSandbox(ctx context.Context, p *policy, in killSandboxInput) (string, error) {
	if len(in.SandboxIDs) == 0 {
		return "", errors.New("sandbox_ids is required")
	}
	client, _, _, _, err := p.sandboxDataPlaneClient(ctx, sandboxTarget{
		WorkspaceID: in.WorkspaceID, BranchID: in.BranchID, Region: in.Region,
	})
	if err != nil {
		return "", err
	}
	items := make([]map[string]any, 0, len(in.SandboxIDs))
	failed := 0
	for _, raw := range in.SandboxIDs {
		sandboxID, idErr := requireSandboxID(raw)
		if idErr != nil {
			return "", idErr
		}
		_, killErr := client.Request(ctx, http.MethodDelete,
			"/sandbox/v1/sandboxes/"+url.PathEscape(sandboxID), sandboxID, nil)
		item := map[string]any{"sandbox_id": sandboxID, "success": killErr == nil}
		if killErr != nil {
			failed++
			item["error"] = killErr.Error()
		}
		items = append(items, item)
	}
	return toJSON(map[string]any{
		"requested": len(in.SandboxIDs),
		"killed":    len(in.SandboxIDs) - failed,
		"failed":    failed,
		"items":     items,
	})
}

type sandboxTimeoutInput struct {
	WorkspaceID string `json:"workspace_id,omitempty" jsonschema:"Supabase workspace (project) id; omit when the server is scoped to a single workspace"`
	BranchID    string `json:"branch_id,omitempty" jsonschema:"branch id; defaults to the workspace's default branch"`
	SandboxID   string `json:"sandbox_id" jsonschema:"Sandbox id"`
	Timeout     int    `json:"timeout" jsonschema:"Sandbox lifetime in seconds"`
	Region      string `json:"region,omitempty"`
}

func setSandboxTimeout(ctx context.Context, p *policy, in sandboxTimeoutInput) (string, error) {
	sandboxID, err := requireSandboxID(in.SandboxID)
	if err != nil {
		return "", err
	}
	if in.Timeout < 0 {
		return "", errors.New("timeout must be non-negative")
	}
	client, _, _, _, err := p.sandboxDataPlaneClient(ctx, sandboxTarget{
		WorkspaceID: in.WorkspaceID, BranchID: in.BranchID, Region: in.Region,
	})
	if err != nil {
		return "", err
	}
	body, err := json.Marshal(map[string]int{"timeout": in.Timeout})
	if err != nil {
		return "", err
	}
	result, err := client.Request(ctx, http.MethodPost,
		"/sandbox/v1/sandboxes/"+url.PathEscape(sandboxID)+"/timeout", sandboxID, body)
	if err != nil {
		return "", err
	}
	return rawJSON(result)
}

func connectSandbox(ctx context.Context, p *policy, in sandboxIDInput) (string, error) {
	sandboxID, err := requireSandboxID(in.SandboxID)
	if err != nil {
		return "", err
	}
	client, _, _, _, err := p.sandboxDataPlaneClient(ctx, sandboxTarget{
		WorkspaceID: in.WorkspaceID, BranchID: in.BranchID, Region: in.Region,
	})
	if err != nil {
		return "", err
	}
	result, err := client.Request(ctx, http.MethodPost,
		"/sandbox/v1/sandboxes/"+url.PathEscape(sandboxID)+"/connect", sandboxID, nil)
	if err != nil {
		return "", err
	}
	return rawJSON(result)
}

type sandboxExecInput struct {
	WorkspaceID string            `json:"workspace_id,omitempty" jsonschema:"Supabase workspace (project) id; omit when the server is scoped to a single workspace"`
	BranchID    string            `json:"branch_id,omitempty" jsonschema:"branch id; defaults to the workspace's default branch"`
	SandboxID   string            `json:"sandbox_id" jsonschema:"Sandbox id"`
	Command     string            `json:"command" jsonschema:"executable to run"`
	Args        []string          `json:"args,omitempty" jsonschema:"command arguments"`
	Cwd         string            `json:"cwd,omitempty" jsonschema:"working directory inside the sandbox"`
	User        string            `json:"user,omitempty" jsonschema:"user to run the command as; defaults to user"`
	Env         map[string]string `json:"env,omitempty" jsonschema:"environment variables for the command"`
	Background  bool              `json:"background,omitempty" jsonschema:"start in the background and return immediately"`
	Region      string            `json:"region,omitempty"`
}

func execSandbox(ctx context.Context, p *policy, in sandboxExecInput) (string, error) {
	sandboxID, err := requireSandboxID(in.SandboxID)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(in.Command) == "" {
		return "", errors.New("command is required")
	}
	client, _, _, _, err := p.sandboxDataPlaneClient(ctx, sandboxTarget{
		WorkspaceID: in.WorkspaceID, BranchID: in.BranchID, Region: in.Region,
	})
	if err != nil {
		return "", err
	}
	user := strings.TrimSpace(in.User)
	if user == "" {
		user = "user"
	}
	result, err := client.StartProcessWithOptions(ctx, sandboxID, in.Command, in.Args,
		in.Cwd, user, in.Env, in.Background)
	if err != nil {
		return "", err
	}
	return rawJSON(result)
}

type sandboxCodeInput struct {
	WorkspaceID string `json:"workspace_id,omitempty" jsonschema:"Supabase workspace (project) id; omit when the server is scoped to a single workspace"`
	BranchID    string `json:"branch_id,omitempty" jsonschema:"branch id; defaults to the workspace's default branch"`
	SandboxID   string `json:"sandbox_id" jsonschema:"Sandbox id"`
	Code        string `json:"code" jsonschema:"Python source code to execute"`
	Region      string `json:"region,omitempty"`
}

func runSandboxCode(ctx context.Context, p *policy, in sandboxCodeInput) (string, error) {
	sandboxID, err := requireSandboxID(in.SandboxID)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(in.Code) == "" {
		return "", errors.New("code is required")
	}
	client, _, _, _, err := p.sandboxDataPlaneClient(ctx, sandboxTarget{
		WorkspaceID: in.WorkspaceID, BranchID: in.BranchID, Region: in.Region,
	})
	if err != nil {
		return "", err
	}
	result, err := client.ExecuteCode(ctx, sandboxID, in.Code)
	if err != nil {
		return "", err
	}
	return rawJSON(result)
}

type sandboxFilePathInput struct {
	WorkspaceID string `json:"workspace_id,omitempty" jsonschema:"Supabase workspace (project) id; omit when the server is scoped to a single workspace"`
	BranchID    string `json:"branch_id,omitempty" jsonschema:"branch id; defaults to the workspace's default branch"`
	SandboxID   string `json:"sandbox_id" jsonschema:"Sandbox id"`
	Path        string `json:"path" jsonschema:"absolute path inside the sandbox"`
	Region      string `json:"region,omitempty"`
}

type listSandboxFilesInput struct {
	WorkspaceID string `json:"workspace_id,omitempty" jsonschema:"Supabase workspace (project) id; omit when the server is scoped to a single workspace"`
	BranchID    string `json:"branch_id,omitempty" jsonschema:"branch id; defaults to the workspace's default branch"`
	SandboxID   string `json:"sandbox_id" jsonschema:"Sandbox id"`
	Path        string `json:"path,omitempty" jsonschema:"directory path inside the sandbox; defaults to /"`
	Depth       int    `json:"depth,omitempty" jsonschema:"recursion depth; defaults to 1"`
	Region      string `json:"region,omitempty"`
}

func listSandboxFiles(ctx context.Context, p *policy, in listSandboxFilesInput) (string, error) {
	sandboxID, err := requireSandboxID(in.SandboxID)
	if err != nil {
		return "", err
	}
	path := strings.TrimSpace(in.Path)
	if path == "" {
		path = "/"
	}
	depth := in.Depth
	if depth < 1 {
		depth = 1
	}
	client, _, _, _, err := p.sandboxDataPlaneClient(ctx, sandboxTarget{
		WorkspaceID: in.WorkspaceID, BranchID: in.BranchID, Region: in.Region,
	})
	if err != nil {
		return "", err
	}
	result, err := client.ListFiles(ctx, sandboxID, path, depth)
	if err != nil {
		return "", err
	}
	return rawJSON(result)
}

func readSandboxFile(ctx context.Context, p *policy, in sandboxFilePathInput) (string, error) {
	sandboxID, err := requireSandboxID(in.SandboxID)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(in.Path) == "" {
		return "", errors.New("path is required")
	}
	client, _, _, _, err := p.sandboxDataPlaneClient(ctx, sandboxTarget{
		WorkspaceID: in.WorkspaceID, BranchID: in.BranchID, Region: in.Region,
	})
	if err != nil {
		return "", err
	}
	content, err := client.ReadFile(ctx, sandboxID, in.Path)
	if err != nil {
		return "", err
	}
	if !utf8.Valid(content) {
		return "", errors.New("file is not valid UTF-8 text; use the CLI to download binary files")
	}
	return string(content), nil
}

type writeSandboxFileInput struct {
	WorkspaceID string `json:"workspace_id,omitempty" jsonschema:"Supabase workspace (project) id; omit when the server is scoped to a single workspace"`
	BranchID    string `json:"branch_id,omitempty" jsonschema:"branch id; defaults to the workspace's default branch"`
	SandboxID   string `json:"sandbox_id" jsonschema:"Sandbox id"`
	Path        string `json:"path" jsonschema:"absolute path inside the sandbox"`
	Content     string `json:"content" jsonschema:"UTF-8 text content to write"`
	Region      string `json:"region,omitempty"`
}

func writeSandboxFile(ctx context.Context, p *policy, in writeSandboxFileInput) (string, error) {
	sandboxID, err := requireSandboxID(in.SandboxID)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(in.Path) == "" {
		return "", errors.New("path is required")
	}
	client, _, _, _, err := p.sandboxDataPlaneClient(ctx, sandboxTarget{
		WorkspaceID: in.WorkspaceID, BranchID: in.BranchID, Region: in.Region,
	})
	if err != nil {
		return "", err
	}
	result, err := client.WriteFile(ctx, sandboxID, in.Path, []byte(in.Content))
	if err != nil {
		return "", err
	}
	return rawJSON(result)
}

func sandboxFileExists(ctx context.Context, p *policy, in sandboxFilePathInput) (string, error) {
	sandboxID, err := requireSandboxID(in.SandboxID)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(in.Path) == "" {
		return "", errors.New("path is required")
	}
	client, _, _, _, err := p.sandboxDataPlaneClient(ctx, sandboxTarget{
		WorkspaceID: in.WorkspaceID, BranchID: in.BranchID, Region: in.Region,
	})
	if err != nil {
		return "", err
	}
	exists, err := client.FileExists(ctx, sandboxID, in.Path)
	if err != nil {
		return "", err
	}
	return toJSON(map[string]any{"sandbox_id": sandboxID, "path": in.Path, "exists": exists})
}

func makeSandboxDir(ctx context.Context, p *policy, in sandboxFilePathInput) (string, error) {
	sandboxID, err := requireSandboxID(in.SandboxID)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(in.Path) == "" {
		return "", errors.New("path is required")
	}
	client, _, _, _, err := p.sandboxDataPlaneClient(ctx, sandboxTarget{
		WorkspaceID: in.WorkspaceID, BranchID: in.BranchID, Region: in.Region,
	})
	if err != nil {
		return "", err
	}
	result, err := client.MakeDir(ctx, sandboxID, in.Path)
	if err != nil {
		return "", err
	}
	return rawJSON(result)
}

func getSandboxFileInfo(ctx context.Context, p *policy, in sandboxFilePathInput) (string, error) {
	sandboxID, err := requireSandboxID(in.SandboxID)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(in.Path) == "" {
		return "", errors.New("path is required")
	}
	client, _, _, _, err := p.sandboxDataPlaneClient(ctx, sandboxTarget{
		WorkspaceID: in.WorkspaceID, BranchID: in.BranchID, Region: in.Region,
	})
	if err != nil {
		return "", err
	}
	result, err := client.FileInfo(ctx, sandboxID, in.Path)
	if err != nil {
		return "", err
	}
	return rawJSON(result)
}

func removeSandboxFile(ctx context.Context, p *policy, in sandboxFilePathInput) (string, error) {
	sandboxID, err := requireSandboxID(in.SandboxID)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(in.Path) == "" {
		return "", errors.New("path is required")
	}
	client, _, _, _, err := p.sandboxDataPlaneClient(ctx, sandboxTarget{
		WorkspaceID: in.WorkspaceID, BranchID: in.BranchID, Region: in.Region,
	})
	if err != nil {
		return "", err
	}
	result, err := client.RemoveFile(ctx, sandboxID, in.Path)
	if err != nil {
		return "", err
	}
	return rawJSON(result)
}

type renameSandboxFileInput struct {
	WorkspaceID string `json:"workspace_id,omitempty" jsonschema:"Supabase workspace (project) id; omit when the server is scoped to a single workspace"`
	BranchID    string `json:"branch_id,omitempty" jsonschema:"branch id; defaults to the workspace's default branch"`
	SandboxID   string `json:"sandbox_id" jsonschema:"Sandbox id"`
	Source      string `json:"source" jsonschema:"current path inside the sandbox"`
	Destination string `json:"destination" jsonschema:"target path inside the sandbox"`
	Region      string `json:"region,omitempty"`
}

func renameSandboxFile(ctx context.Context, p *policy, in renameSandboxFileInput) (string, error) {
	sandboxID, err := requireSandboxID(in.SandboxID)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(in.Source) == "" || strings.TrimSpace(in.Destination) == "" {
		return "", errors.New("source and destination are required")
	}
	client, _, _, _, err := p.sandboxDataPlaneClient(ctx, sandboxTarget{
		WorkspaceID: in.WorkspaceID, BranchID: in.BranchID, Region: in.Region,
	})
	if err != nil {
		return "", err
	}
	result, err := client.RenameFile(ctx, sandboxID, in.Source, in.Destination)
	if err != nil {
		return "", err
	}
	return rawJSON(result)
}

type sandboxPortInput struct {
	WorkspaceID string `json:"workspace_id,omitempty" jsonschema:"Supabase workspace (project) id; omit when the server is scoped to a single workspace"`
	BranchID    string `json:"branch_id,omitempty" jsonschema:"branch id; defaults to the workspace's default branch"`
	SandboxID   string `json:"sandbox_id" jsonschema:"Sandbox id"`
	Port        int    `json:"port" jsonschema:"port exposed inside the sandbox"`
	Region      string `json:"region,omitempty"`
}

func getSandboxPortURL(ctx context.Context, p *policy, in sandboxPortInput) (string, error) {
	sandboxID, err := requireSandboxID(in.SandboxID)
	if err != nil {
		return "", err
	}
	if in.Port <= 0 || in.Port > 65535 {
		return "", errors.New("port must be between 1 and 65535")
	}
	client, _, _, _, err := p.sandboxDataPlaneClient(ctx, sandboxTarget{
		WorkspaceID: in.WorkspaceID, BranchID: in.BranchID, Region: in.Region,
	})
	if err != nil {
		return "", err
	}
	return toJSON(map[string]any{
		"sandbox_id": sandboxID,
		"port":       in.Port,
		"url":        client.PreviewURL(sandboxID, in.Port),
	})
}

type sandboxProcessInput struct {
	WorkspaceID string            `json:"workspace_id,omitempty" jsonschema:"Supabase workspace (project) id; omit when the server is scoped to a single workspace"`
	BranchID    string            `json:"branch_id,omitempty" jsonschema:"branch id; defaults to the workspace's default branch"`
	SandboxID   string            `json:"sandbox_id" jsonschema:"Sandbox id"`
	Command     string            `json:"command" jsonschema:"executable to run"`
	Args        []string          `json:"args,omitempty" jsonschema:"command arguments"`
	Cwd         string            `json:"cwd,omitempty" jsonschema:"working directory inside the sandbox"`
	User        string            `json:"user,omitempty" jsonschema:"user to run the process as; defaults to user"`
	Env         map[string]string `json:"env,omitempty" jsonschema:"environment variables for the process"`
	Region      string            `json:"region,omitempty"`
}

func startSandboxProcess(ctx context.Context, p *policy, in sandboxProcessInput) (string, error) {
	sandboxID, err := requireSandboxID(in.SandboxID)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(in.Command) == "" {
		return "", errors.New("command is required")
	}
	client, _, _, _, err := p.sandboxDataPlaneClient(ctx, sandboxTarget{
		WorkspaceID: in.WorkspaceID, BranchID: in.BranchID, Region: in.Region,
	})
	if err != nil {
		return "", err
	}
	user := strings.TrimSpace(in.User)
	if user == "" {
		user = "user"
	}
	result, err := client.StartProcessWithOptions(ctx, sandboxID, in.Command, in.Args,
		in.Cwd, user, in.Env, false)
	if err != nil {
		return "", err
	}
	return rawJSON(result)
}

func getSandboxHealth(ctx context.Context, p *policy, in sandboxIDInput) (string, error) {
	sandboxID, err := requireSandboxID(in.SandboxID)
	if err != nil {
		return "", err
	}
	client, _, _, _, err := p.sandboxDataPlaneClient(ctx, sandboxTarget{
		WorkspaceID: in.WorkspaceID, BranchID: in.BranchID, Region: in.Region,
	})
	if err != nil {
		return "", err
	}
	result, err := client.Health(ctx, sandboxID)
	if err != nil {
		return "", err
	}
	return rawJSON(result)
}

func getSandboxLogs(ctx context.Context, p *policy, in sandboxIDInput) (string, error) {
	return sandboxDataPlaneRead(ctx, p, in, "/sandbox/v1/v2/sandboxes/{id}/logs")
}

func getSandboxMetrics(ctx context.Context, p *policy, in sandboxIDInput) (string, error) {
	return sandboxDataPlaneRead(ctx, p, in, "/metrics")
}

// sandboxDataPlaneRead proxies a GET to the branch data plane for one sandbox.
func sandboxDataPlaneRead(ctx context.Context, p *policy, in sandboxIDInput, path string) (string, error) {
	sandboxID, err := requireSandboxID(in.SandboxID)
	if err != nil {
		return "", err
	}
	client, _, _, _, err := p.sandboxDataPlaneClient(ctx, sandboxTarget{
		WorkspaceID: in.WorkspaceID, BranchID: in.BranchID, Region: in.Region,
	})
	if err != nil {
		return "", err
	}
	result, err := client.Request(ctx, http.MethodGet,
		strings.ReplaceAll(path, "{id}", url.PathEscape(sandboxID)), sandboxID, nil)
	if err != nil {
		return "", err
	}
	return rawJSON(result)
}

type sandboxQuotaTarget struct {
	WorkspaceID string `json:"workspace_id,omitempty" jsonschema:"Supabase workspace (project) id; omit when the server is scoped to a single workspace"`
	BranchID    string `json:"branch_id,omitempty" jsonschema:"branch id; defaults to the workspace's default branch"`
	Region      string `json:"region,omitempty"`
}

func listSandboxTemplates(ctx context.Context, p *policy, in sandboxQuotaTarget) (string, error) {
	client, workspaceID, branchID, err := p.resolveSandboxTarget(ctx, sandboxTarget{
		WorkspaceID: in.WorkspaceID, BranchID: in.BranchID, Region: in.Region,
	})
	if err != nil {
		return "", err
	}
	result, err := client.DescribeSandboxTemplates(ctx, byteplus.DescribeSandboxTemplatesParams{
		WorkspaceID: workspaceID, BranchID: branchID,
	})
	if err != nil {
		return "", err
	}
	return toJSON(result)
}

func getSandboxQuota(ctx context.Context, p *policy, in sandboxQuotaTarget) (string, error) {
	client, workspaceID, branchID, err := p.resolveSandboxTarget(ctx, sandboxTarget{
		WorkspaceID: in.WorkspaceID, BranchID: in.BranchID, Region: in.Region,
	})
	if err != nil {
		return "", err
	}
	result, err := client.DescribeSandboxGlobalQuota(ctx, workspaceID, branchID)
	if err != nil {
		return "", err
	}
	return toJSON(result)
}

type setSandboxQuotaInput struct {
	WorkspaceID       string `json:"workspace_id,omitempty" jsonschema:"Supabase workspace (project) id; omit when the server is scoped to a single workspace"`
	BranchID          string `json:"branch_id,omitempty" jsonschema:"branch id; defaults to the workspace's default branch"`
	DailySandboxLimit int64  `json:"daily_sandbox_limit" jsonschema:"default daily Sandbox limit per user"`
	Region            string `json:"region,omitempty"`
}

func setSandboxQuota(ctx context.Context, p *policy, in setSandboxQuotaInput) (string, error) {
	if in.DailySandboxLimit < 0 {
		return "", errors.New("daily_sandbox_limit must be non-negative")
	}
	client, workspaceID, branchID, err := p.resolveSandboxTarget(ctx, sandboxTarget{
		WorkspaceID: in.WorkspaceID, BranchID: in.BranchID, Region: in.Region,
	})
	if err != nil {
		return "", err
	}
	if err := client.ModifySandboxGlobalQuota(ctx, workspaceID, branchID, in.DailySandboxLimit); err != nil {
		return "", err
	}
	return toJSON(map[string]any{
		"workspace_id":        workspaceID,
		"branch_id":           branchID,
		"daily_sandbox_limit": in.DailySandboxLimit,
	})
}

type listSandboxUsersInput struct {
	WorkspaceID string `json:"workspace_id,omitempty" jsonschema:"Supabase workspace (project) id; omit when the server is scoped to a single workspace"`
	BranchID    string `json:"branch_id,omitempty" jsonschema:"branch id; defaults to the workspace's default branch"`
	UserID      string `json:"user_id,omitempty" jsonschema:"filter by user id"`
	UserName    string `json:"user_name,omitempty" jsonschema:"filter by user name"`
	Email       string `json:"email,omitempty" jsonschema:"filter by email"`
	Limit       int    `json:"limit,omitempty" jsonschema:"maximum number of users to return; defaults to 10"`
	Offset      int    `json:"offset,omitempty" jsonschema:"pagination offset"`
	Region      string `json:"region,omitempty"`
}

func listSandboxUsers(ctx context.Context, p *policy, in listSandboxUsersInput) (string, error) {
	client, workspaceID, branchID, err := p.resolveSandboxTarget(ctx, sandboxTarget{
		WorkspaceID: in.WorkspaceID, BranchID: in.BranchID, Region: in.Region,
	})
	if err != nil {
		return "", err
	}
	result, err := client.DescribeSandboxUserSummaries(ctx, byteplus.DescribeSandboxUserSummariesParams{
		WorkspaceID: workspaceID, BranchID: branchID,
		UserID: strings.TrimSpace(in.UserID), UserName: strings.TrimSpace(in.UserName),
		Email: strings.TrimSpace(in.Email), Limit: listLimit(in.Limit), Offset: in.Offset,
	})
	if err != nil {
		return "", err
	}
	return toJSON(result)
}
