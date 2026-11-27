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
	"testing"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/mcp/common"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWithToolRegionReadsRegionField(t *testing.T) {
	ctx := withToolRegion(context.Background(), listWorkspacesInput{Region: " ap-southeast-1 "})
	assert.Equal(t, "ap-southeast-1", toolRegion(ctx))
}

func TestWithToolRegionIgnoresInputsWithoutRegion(t *testing.T) {
	ctx := withToolRegion(context.Background(), struct{ WorkspaceID string }{WorkspaceID: "ws-1"})
	assert.Empty(t, toolRegion(ctx))
}

func TestWithToolRegionReadsEmbeddedRegion(t *testing.T) {
	type embedded struct {
		Region string
	}
	type outer struct {
		embedded
		Count int
	}
	ctx := withToolRegion(context.Background(), outer{embedded: embedded{Region: "ap-southeast-1"}})
	assert.Equal(t, "ap-southeast-1", toolRegion(ctx))
}

// An omitted region resolves to the CLI default for local (non-hosted) calls.
func TestResolveRegionDefaultsWhenUnset(t *testing.T) {
	region, err := newPolicy(Options{}).resolveRegion(context.Background(), "")
	require.NoError(t, err)
	assert.Equal(t, "ap-southeast-1", region)
}

// A per-call region overrides the credential's region.
func TestResolveRegionPrefersRequestedRegion(t *testing.T) {
	ctx := withToolRegion(context.Background(), listWorkspacesInput{Region: "cn-beijing"})
	region, err := newPolicy(Options{}).resolveRegion(ctx, "ap-southeast-1")
	require.NoError(t, err)
	assert.Equal(t, "cn-beijing", region)
}

// The region is passed through untouched: the backend, not this package, decides
// which regions exist, so a new region needs no code change.
func TestResolveRegionPassesThroughUnknownRegion(t *testing.T) {
	ctx := withToolRegion(context.Background(), listWorkspacesInput{Region: "some-future-region"})
	region, err := newPolicy(Options{}).resolveRegion(ctx, "")
	require.NoError(t, err)
	assert.Equal(t, "some-future-region", region)
}

// A session-scoped region wins over both the call input and the credential region.
func TestResolveRegionPrefersSessionScope(t *testing.T) {
	ctx := withToolRegion(context.Background(), listWorkspacesInput{Region: "cn-beijing"})
	region, err := newPolicy(Options{Region: "ap-southeast-1"}).resolveRegion(ctx, "cn-shanghai")
	require.NoError(t, err)
	assert.Equal(t, "ap-southeast-1", region)
}

// hostedContext stands in for a Remote MCP request: the STS credentials it
// carries name no region.
func hostedContext() context.Context {
	return common.WithRequestCredentials(context.Background(), common.RequestCredentials{
		AccessKeyID: "ak", SecretAccessKey: "sk", SessionToken: "sts",
	})
}

// The hosted server serves every region, so a call that names none must be
// rejected rather than silently sent to the CLI's default region.
func TestResolveRegionRequiresRegionWhenHosted(t *testing.T) {
	_, err := newPolicy(Options{}).resolveRegion(hostedContext(), "")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "region is required")
}

// A hosted call that names a region is passed through unchanged.
func TestResolveRegionUsesCallRegionWhenHosted(t *testing.T) {
	ctx := withToolRegion(hostedContext(), listWorkspacesInput{Region: "cn-beijing"})
	region, err := newPolicy(Options{}).resolveRegion(ctx, "")
	require.NoError(t, err)
	assert.Equal(t, "cn-beijing", region)
}

// A region in the MCP URL is enough for a hosted call: no per-call value needed.
func TestResolveRegionUsesSessionRegionWhenHosted(t *testing.T) {
	region, err := newPolicy(Options{Region: "ap-southeast-1"}).resolveRegion(hostedContext(), "")
	require.NoError(t, err)
	assert.Equal(t, "ap-southeast-1", region)
}

// The session scope is a hard boundary: a call naming another region is rejected,
// while an omitted region is simply pinned to the session's region.
func TestCheckRegionEnforcesSessionScope(t *testing.T) {
	p := newPolicy(Options{Region: "ap-southeast-1"})

	assert.NoError(t, p.checkRegion(context.Background()))

	ctx := withToolRegion(context.Background(), listWorkspacesInput{Region: "cn-beijing"})
	err := p.checkRegion(ctx)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "cn-beijing")
	assert.Contains(t, err.Error(), "ap-southeast-1")

	ctx = withToolRegion(context.Background(), listWorkspacesInput{Region: "ap-southeast-1"})
	assert.NoError(t, p.checkRegion(ctx))

	// Without a session scope there is no boundary to enforce.
	assert.NoError(t, newPolicy(Options{}).checkRegion(ctx))
}
