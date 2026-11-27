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
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/pagination"
	"github.com/byteplus-sdk/byteplus-supabase-cli/pkg/api"
	"github.com/go-errors/errors"
)

// secretsTools registers the secrets group: the Edge Function secret store of a
// branch, read and written through the branch gateway.
func secretsTools() []toolSpec {
	return []toolSpec{
		defineTool(meta{
			name:        "list_secrets",
			title:       "List secrets",
			feature:     featureFunctions,
			description: "List the Edge Function secret names of a branch. Values are digests and are never returned in clear text.",
		}, listSecrets),
		defineTool(meta{
			name:        "set_secrets",
			title:       "Set secrets",
			feature:     featureFunctions,
			mutating:    true,
			description: "Create or overwrite Edge Function secrets on a branch from name/value pairs.",
		}, setSecrets),
		defineTool(meta{
			name:        "unset_secrets",
			title:       "Unset secrets",
			feature:     featureFunctions,
			mutating:    true,
			description: "Delete Edge Function secrets from a branch by name.",
		}, unsetSecrets),
	}
}

type secretsTarget struct {
	WorkspaceID string `json:"workspace_id,omitempty" jsonschema:"Supabase workspace (project) id; omit when the server is scoped to a single workspace"`
	BranchID    string `json:"branch_id,omitempty" jsonschema:"branch id; defaults to the workspace's default branch"`
}

type listSecretsInput struct {
	secretsTarget
	Count  int `json:"count,omitempty" jsonschema:"maximum number of secrets to return per page; defaults to 10"`
	Offset int `json:"offset,omitempty" jsonschema:"pagination offset (number of secrets to skip); defaults to 0"`
}

type secretView struct {
	Name      string `json:"name"`
	UpdatedAt string `json:"updated_at,omitempty"`
}

func listSecrets(ctx context.Context, p *policy, in listSecretsInput) (string, error) {
	if err := pagination.ValidateOffset(in.Offset); err != nil {
		return "", err
	}
	access, workspaceID, branchID, err := resolveSecretsAccess(ctx, p, in.secretsTarget, false)
	if err != nil {
		return "", err
	}
	body, err := access.DoRequest(ctx, http.MethodGet, secretsRoute, nil)
	if err != nil {
		return "", err
	}
	var secrets []api.SecretResponse
	if err := json.Unmarshal(body, &secrets); err != nil {
		return "", errors.Errorf("failed to decode secrets list response: %w", err)
	}
	views := make([]secretView, 0, len(secrets))
	for _, secret := range secrets {
		view := secretView{Name: secret.Name}
		if secret.UpdatedAt != nil {
			view.UpdatedAt = *secret.UpdatedAt
		}
		views = append(views, view)
	}
	limit := listLimit(in.Count)
	page := pagination.Slice(views, in.Offset, limit)
	return toJSON(map[string]any{
		"workspace_id": workspaceID,
		"branch_id":    branchID,
		"secrets":      page,
		"count":        len(page),
		"total":        len(views),
		"limit":        limit,
		"offset":       in.Offset,
	})
}

const secretsRoute = "/v1/projects/default/secrets"

// systemSecretHTTPProxyDisableKeepAlive is platform-managed, so it must not be
// deleted through the secret tools.
const systemSecretHTTPProxyDisableKeepAlive = "FAAS_HTTP_PROXY_DISABLE_KEEPALIVE"

// isSystemSecret reports whether a secret is platform-managed and therefore
// must not be removed by a caller.
func isSystemSecret(name string) bool {
	return strings.HasPrefix(name, "SUPABASE_") || name == systemSecretHTTPProxyDisableKeepAlive
}

// resolveSecretsAccess resolves the branch and returns the gateway access used
// to reach the secret store.
func resolveSecretsAccess(ctx context.Context, p *policy, in secretsTarget, write bool) (byteplus.PgMetaAccess, string, string, error) {
	var (
		client      *byteplus.Client
		workspaceID string
		err         error
	)
	if write {
		client, workspaceID, err = p.writeClientFor(ctx, in.WorkspaceID)
	} else {
		client, workspaceID, err = p.client(ctx, in.WorkspaceID)
	}
	if err != nil {
		return byteplus.PgMetaAccess{}, "", "", err
	}
	branchID, err := client.ResolveDefaultBranchID(ctx, workspaceID, in.BranchID)
	if err != nil {
		return byteplus.PgMetaAccess{}, "", "", err
	}
	access, err := client.ResolvePgMetaAccess(ctx, workspaceID, branchID)
	if err != nil {
		return byteplus.PgMetaAccess{}, "", "", err
	}
	return access, workspaceID, branchID, nil
}

type setSecretsInput struct {
	secretsTarget
	Secrets map[string]string `json:"secrets" jsonschema:"secret name/value pairs to create or overwrite"`
}

func setSecrets(ctx context.Context, p *policy, in setSecretsInput) (string, error) {
	secrets := make(map[string]string, len(in.Secrets))
	for name, value := range in.Secrets {
		trimmed := strings.TrimSpace(name)
		if trimmed == "" {
			return "", errors.New("secret names must not be empty")
		}
		secrets[trimmed] = value
	}
	if len(secrets) == 0 {
		return "", errors.New("secrets is required and must contain at least one name/value pair")
	}
	access, workspaceID, branchID, err := resolveSecretsAccess(ctx, p, in.secretsTarget, true)
	if err != nil {
		return "", err
	}
	payload, err := json.Marshal(secrets)
	if err != nil {
		return "", errors.Errorf("failed to encode secrets request: %w", err)
	}
	if _, err := access.DoRequest(ctx, http.MethodPost, secretsRoute, bytes.NewReader(payload)); err != nil {
		return "", err
	}
	names := make([]string, 0, len(secrets))
	for name := range secrets {
		names = append(names, name)
	}
	return toJSON(map[string]any{
		"success":      true,
		"workspace_id": workspaceID,
		"branch_id":    branchID,
		"names":        names,
		"count":        len(names),
	})
}

type unsetSecretsInput struct {
	secretsTarget
	Names []string `json:"names" jsonschema:"secret names to delete"`
}

func unsetSecrets(ctx context.Context, p *policy, in unsetSecretsInput) (string, error) {
	names := make([]string, 0, len(in.Names))
	for _, name := range in.Names {
		if trimmed := strings.TrimSpace(name); trimmed != "" {
			names = append(names, trimmed)
		}
	}
	if len(names) == 0 {
		return "", errors.New("names is required and must contain at least one secret name")
	}
	for _, name := range names {
		if isSystemSecret(name) {
			return "", errors.Errorf("cannot unset system-managed function secret %s", name)
		}
	}
	access, workspaceID, branchID, err := resolveSecretsAccess(ctx, p, in.secretsTarget, true)
	if err != nil {
		return "", err
	}
	payload, err := json.Marshal(names)
	if err != nil {
		return "", errors.Errorf("failed to encode secrets request: %w", err)
	}
	if _, err := access.DoRequest(ctx, http.MethodDelete, secretsRoute, bytes.NewReader(payload)); err != nil {
		return "", err
	}
	return toJSON(map[string]any{
		"success":      true,
		"workspace_id": workspaceID,
		"branch_id":    branchID,
		"names":        names,
		"count":        len(names),
	})
}
