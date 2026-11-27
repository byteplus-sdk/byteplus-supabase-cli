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
	"bytes"
	"io"
	"strings"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
	"github.com/go-errors/errors"
	"github.com/spf13/afero"
	"gopkg.in/yaml.v3"
)

// DeploymentConfig is the user-facing Pages config file schema. YAML and JSON
// both use snake_case keys; the conversion method owns the wire-name mapping.
type DeploymentConfig struct {
	Framework      *string           `yaml:"framework,omitempty" json:"framework,omitempty" toml:"framework,omitempty"`
	RootDir        *string           `yaml:"root_dir,omitempty" json:"root_dir,omitempty" toml:"root_dir,omitempty"`
	OutputDir      *string           `yaml:"output_dir,omitempty" json:"output_dir,omitempty" toml:"output_dir,omitempty"`
	BuildCommand   *string           `yaml:"build_command,omitempty" json:"build_command,omitempty" toml:"build_command,omitempty"`
	InstallCommand *string           `yaml:"install_command,omitempty" json:"install_command,omitempty" toml:"install_command,omitempty"`
	NodeJSVersion  *string           `yaml:"nodejs_version,omitempty" json:"nodejs_version,omitempty" toml:"nodejs_version,omitempty"`
	ProjectVersion *string           `yaml:"project_version,omitempty" json:"project_version,omitempty" toml:"project_version,omitempty"`
	Environment    map[string]string `yaml:"environment,omitempty" json:"environment,omitempty" toml:"environment,omitempty"`
	Network        *NetworkConfig    `yaml:"network,omitempty" json:"network,omitempty" toml:"network,omitempty"`
}

type NetworkConfig struct {
	PublicAccess *bool      `yaml:"public_access,omitempty" json:"public_access,omitempty" toml:"public_access,omitempty"`
	InternalOnly *bool      `yaml:"internal_only,omitempty" json:"internal_only,omitempty" toml:"internal_only,omitempty"`
	AuthProtocol *string    `yaml:"auth_protocol,omitempty" json:"auth_protocol,omitempty" toml:"auth_protocol,omitempty"`
	SSO          *SSOConfig `yaml:"sso,omitempty" json:"sso,omitempty" toml:"sso,omitempty"`
}

type SSOConfig struct {
	ClientID *string  `yaml:"client_id,omitempty" json:"client_id,omitempty" toml:"client_id,omitempty"`
	Protocol *string  `yaml:"protocol,omitempty" json:"protocol,omitempty" toml:"protocol,omitempty"`
	Regions  []string `yaml:"regions,omitempty" json:"regions,omitempty" toml:"regions,omitempty"`
}

func LoadDeploymentConfig(fsys afero.Fs, path string) (DeploymentConfig, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return DeploymentConfig{}, nil
	}
	data, err := afero.ReadFile(fsys, path)
	if err != nil {
		return DeploymentConfig{}, errors.Errorf("failed to read Pages config %s: %w", path, err)
	}
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)
	var config DeploymentConfig
	if err := decoder.Decode(&config); err != nil {
		return DeploymentConfig{}, errors.Errorf("invalid Pages config %s: %w", path, err)
	}
	var trailing interface{}
	if err := decoder.Decode(&trailing); err != io.EOF {
		if err == nil {
			return DeploymentConfig{}, errors.Errorf("invalid Pages config %s: multiple documents are not supported", path)
		}
		return DeploymentConfig{}, errors.Errorf("invalid Pages config %s: %w", path, err)
	}
	return config, nil
}

func ParseEnvironment(values []string) (map[string]string, error) {
	result := make(map[string]string, len(values))
	for _, value := range values {
		key, item, ok := strings.Cut(value, "=")
		key = strings.TrimSpace(key)
		if !ok || key == "" {
			return nil, errors.Errorf("invalid environment value %q; expected KEY=VALUE", value)
		}
		result[key] = item
	}
	return result, nil
}

// BytePlus converts the user-facing config into the build configuration the
// Pages data plane accepts. Only the build fields cross the wire: environment
// variables and network settings are managed by the branch binding.
func (c DeploymentConfig) BytePlus() byteplus.PagesProjectConfig {
	return byteplus.PagesProjectConfig{
		Framework:     trimmedStringPointer(c.Framework),
		RootDir:       trimmedStringPointer(c.RootDir),
		OutputDir:     trimmedStringPointer(c.OutputDir),
		BuildCmd:      trimmedStringPointer(c.BuildCommand),
		InstallCmd:    trimmedStringPointer(c.InstallCommand),
		NodejsVersion: trimmedStringPointer(c.NodeJSVersion),
	}
}

func trimmedStringPointer(value *string) *string {
	if value == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*value)
	return &trimmed
}
