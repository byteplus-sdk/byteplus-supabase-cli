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

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPagesToolsMeta(t *testing.T) {
	specs := pagesTools()

	byName := make(map[string]meta, len(specs))
	for _, s := range specs {
		byName[s.meta.name] = s.meta
	}
	require.Len(t, specs, 9)

	want := map[string]bool{ // name -> mutating
		"list_pages_projects":    false,
		"list_pages_deployments": false,
		"get_pages_env_vars":     false,
		"get_pages_binding":      false,
		"create_pages_project":   true,
		"deploy_pages_project":   true,
		"bind_pages_project":     true,
		"unbind_pages_project":   true,
		"sync_pages_env_vars":    true,
	}
	for name, mutating := range want {
		m, ok := byName[name]
		require.True(t, ok, "expected tool %s to be defined", name)
		assert.Equal(t, featurePages, m.feature, "tool %s should belong to the pages feature", name)
		assert.Equal(t, mutating, m.mutating, "tool %s mutating flag mismatch", name)
	}
}

func TestPagesToolsHiddenInReadOnlyMode(t *testing.T) {
	p := newPolicy(Options{ReadOnly: true})
	for _, spec := range pagesTools() {
		assert.Equal(t, !spec.meta.mutating, p.allows(spec.meta.name, spec.meta.feature, spec.meta.mutating),
			"tool %s read-only exposure mismatch", spec.meta.name)
	}
}

func TestCreatePagesProjectValidatesName(t *testing.T) {
	p := newPolicy(Options{Features: []string{featurePages}})
	cases := map[string]string{
		"empty":      "",
		"uppercase":  "MySite",
		"underscore": "my_site",
		"leading":    "-mysite",
		"trailing":   "mysite-",
	}
	for name, value := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := createPagesProject(context.Background(), &p, createPagesProjectInput{Name: value})
			require.Error(t, err)
		})
	}
}

func TestCreatePagesProjectRequiresResourceID(t *testing.T) {
	p := newPolicy(Options{Features: []string{featurePages}})
	_, err := createPagesProject(context.Background(), &p, createPagesProjectInput{Name: "my-site"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "resource_id is required")
}

func TestDeployPagesProjectRequiresResourceID(t *testing.T) {
	p := newPolicy(Options{Features: []string{featurePages}})
	_, err := deployPagesProject(context.Background(), &p, deployPagesProjectInput{})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "resource_id is required")
}

func TestBindPagesProjectRequiresProjectID(t *testing.T) {
	p := newPolicy(Options{Features: []string{featurePages}})
	_, err := bindPagesProject(context.Background(), &p, bindPagesProjectInput{})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "pages_project_id is required")
}

func TestPagesWorkspaceFilterHonoursScope(t *testing.T) {
	scoped := newPolicy(Options{Features: []string{featurePages}, WorkspaceRef: "ws-1"})

	got, err := pagesWorkspaceFilter(&scoped, "")
	require.NoError(t, err)
	assert.Equal(t, "ws-1", got)

	got, err = pagesWorkspaceFilter(&scoped, "ws-1")
	require.NoError(t, err)
	assert.Equal(t, "ws-1", got)

	_, err = pagesWorkspaceFilter(&scoped, "ws-2")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "is not allowed")

	open := newPolicy(Options{Features: []string{featurePages}})
	got, err = pagesWorkspaceFilter(&open, " ws-2 ")
	require.NoError(t, err)
	assert.Equal(t, "ws-2", got)
}

func TestNormalizePagesScope(t *testing.T) {
	got, err := normalizePagesScope("")
	require.NoError(t, err)
	assert.Equal(t, "overseas", got)

	for _, scope := range []string{"domestic", "overseas", "global"} {
		got, err := normalizePagesScope(scope)
		require.NoError(t, err)
		assert.Equal(t, scope, got)
	}

	_, err = normalizePagesScope("moon")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid scope")
}
