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

package pages

import (
	"testing"

	"github.com/spf13/afero"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadDeploymentConfigAndMapWireContract(t *testing.T) {
	fsys := afero.NewMemMapFs()
	require.NoError(t, afero.WriteFile(fsys, "pages.yaml", []byte(`
framework: nextjs
root_dir: web
output_dir: dist
build_command: pnpm build
install_command: pnpm install
nodejs_version: "22.x"
project_version: v1
environment:
  API_URL: https://example.com
  FEATURE: enabled
network:
  public_access: false
  internal_only: true
  auth_protocol: sso
  sso:
    client_id: client-1
    protocol: oidc
    regions: [cn, boe]
`), 0o644))

	config, err := LoadDeploymentConfig(fsys, "pages.yaml")
	require.NoError(t, err)
	wire := config.BytePlus()

	require.NotNil(t, wire.Framework)
	assert.Equal(t, "nextjs", *wire.Framework)
	require.NotNil(t, wire.RootDir)
	assert.Equal(t, "web", *wire.RootDir)
	require.NotNil(t, wire.OutputDir)
	assert.Equal(t, "dist", *wire.OutputDir)
	require.NotNil(t, wire.BuildCmd)
	assert.Equal(t, "pnpm build", *wire.BuildCmd)
	require.NotNil(t, wire.InstallCmd)
	assert.Equal(t, "pnpm install", *wire.InstallCmd)
	require.NotNil(t, wire.NodejsVersion)
	assert.Equal(t, "22.x", *wire.NodejsVersion)
}

func TestLoadDeploymentConfigPreservesExplicitEmptyFields(t *testing.T) {
	fsys := afero.NewMemMapFs()
	require.NoError(t, afero.WriteFile(fsys, "pages.yaml", []byte("framework: \"\"\nenvironment: {}\n"), 0o644))

	config, err := LoadDeploymentConfig(fsys, "pages.yaml")
	require.NoError(t, err)
	wire := config.BytePlus()
	require.NotNil(t, wire.Framework)
	assert.Empty(t, *wire.Framework)
}

func TestLoadDeploymentConfigRejectsUnknownKeys(t *testing.T) {
	fsys := afero.NewMemMapFs()
	require.NoError(t, afero.WriteFile(fsys, "pages.yaml", []byte("unknown: value\n"), 0o644))

	_, err := LoadDeploymentConfig(fsys, "pages.yaml")
	require.Error(t, err)
	assert.ErrorContains(t, err, "field unknown not found")
}

func TestLoadDeploymentConfigRejectsMultipleDocuments(t *testing.T) {
	fsys := afero.NewMemMapFs()
	require.NoError(t, afero.WriteFile(fsys, "pages.yaml", []byte("framework: nextjs\n---\nframework: vite\n"), 0o644))

	_, err := LoadDeploymentConfig(fsys, "pages.yaml")
	require.Error(t, err)
	assert.ErrorContains(t, err, "multiple documents")
}

func TestParseEnvironment(t *testing.T) {
	actual, err := ParseEnvironment([]string{"A=1", "B=value=with=equals"})
	require.NoError(t, err)
	assert.Equal(t, map[string]string{"A": "1", "B": "value=with=equals"}, actual)

	_, err = ParseEnvironment([]string{"missing-separator"})
	require.Error(t, err)
}
