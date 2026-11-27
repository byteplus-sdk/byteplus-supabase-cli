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

package cmd

import (
	"fmt"
	"io"
	"strings"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/pages"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/spf13/afero"
	"github.com/spf13/cobra"
)

type pagesConfigOptions struct {
	path           string
	framework      string
	rootDir        string
	outputDir      string
	buildCommand   string
	installCommand string
	nodeJSVersion  string
	projectVersion string
	environment    []string
	publicAccess   bool
	internalOnly   bool
	authProtocol   string
	ssoClientID    string
	ssoProtocol    string
	ssoRegions     []string
}

func bindPagesConfigFlags(command *cobra.Command, options *pagesConfigOptions) {
	flags := command.Flags()
	flags.StringVar(&options.path, "config", "", "Pages config file in YAML or JSON format.")
	flags.StringVar(&options.framework, "framework", "", "Frontend framework.")
	flags.StringVar(&options.rootDir, "root-dir", "", "Frontend source root directory.")
	flags.StringVar(&options.outputDir, "output-dir", "", "Frontend build output directory.")
	flags.StringVar(&options.buildCommand, "build-command", "", "Frontend build command.")
	flags.StringVar(&options.installCommand, "install-command", "", "Dependency installation command.")
	flags.StringVar(&options.nodeJSVersion, "nodejs-version", "", "Node.js version used by the build environment.")
	flags.StringVar(&options.projectVersion, "project-version", "", "Pages project version.")
	flags.StringSliceVar(&options.environment, "env", nil, "Environment variable as KEY=VALUE. Repeat for multiple values.")
	flags.BoolVar(&options.publicAccess, "public-access", false, "Allow public access.")
	flags.BoolVar(&options.internalOnly, "internal-only", true, "Restrict access to the internal network (default for Pages create and publish).")
	flags.StringVar(&options.authProtocol, "auth-protocol", "", "Network authentication protocol.")
	flags.StringVar(&options.ssoClientID, "sso-client-id", "", "SSO client ID.")
	flags.StringVar(&options.ssoProtocol, "sso-protocol", "", "SSO protocol.")
	flags.StringSliceVar(&options.ssoRegions, "sso-region", nil, "SSO region. Repeat for multiple regions.")
}

func withPagesPublishDefaults(config pages.DeploymentConfig, changed bool) (pages.DeploymentConfig, bool) {
	if config.Network == nil {
		config.Network = &pages.NetworkConfig{}
	}
	if config.Network.InternalOnly == nil {
		internalOnly := true
		config.Network.InternalOnly = &internalOnly
		changed = true
	}
	return config, changed
}

func warnPagesPublicPreview(writer io.Writer, config pages.DeploymentConfig) {
	if writer == nil || config.Network == nil || config.Network.InternalOnly == nil || *config.Network.InternalOnly {
		return
	}
	fmt.Fprintln(writer, "[pages] Warning: internal_only=false requests a public preview domain; set it to true for an internal preview domain.")
}

func loadPagesConfig(command *cobra.Command, options *pagesConfigOptions, fsys afero.Fs) (pages.DeploymentConfig, bool, error) {
	config, err := pages.LoadDeploymentConfig(fsys, options.path)
	if err != nil {
		return pages.DeploymentConfig{}, false, utils.NewValidationError(err.Error())
	}
	flags := command.Flags()
	changed := strings.TrimSpace(options.path) != ""
	for name, destination := range map[string]**string{
		"framework":       &config.Framework,
		"root-dir":        &config.RootDir,
		"output-dir":      &config.OutputDir,
		"build-command":   &config.BuildCommand,
		"install-command": &config.InstallCommand,
		"nodejs-version":  &config.NodeJSVersion,
		"project-version": &config.ProjectVersion,
	} {
		if flags.Changed(name) {
			value := strings.TrimSpace(flags.Lookup(name).Value.String())
			*destination = &value
			changed = true
		}
	}
	if flags.Changed("env") {
		values, err := pages.ParseEnvironment(options.environment)
		if err != nil {
			return pages.DeploymentConfig{}, false, utils.NewValidationError(err.Error())
		}
		if config.Environment == nil {
			config.Environment = map[string]string{}
		}
		for key, value := range values {
			config.Environment[key] = value
		}
		changed = true
	}
	networkChanged := flags.Changed("public-access") || flags.Changed("internal-only") || flags.Changed("auth-protocol") ||
		flags.Changed("sso-client-id") || flags.Changed("sso-protocol") || flags.Changed("sso-region")
	if networkChanged && config.Network == nil {
		config.Network = &pages.NetworkConfig{}
	}
	if flags.Changed("public-access") {
		config.Network.PublicAccess = &options.publicAccess
	}
	if flags.Changed("internal-only") {
		config.Network.InternalOnly = &options.internalOnly
	}
	if flags.Changed("auth-protocol") {
		value := strings.TrimSpace(options.authProtocol)
		config.Network.AuthProtocol = &value
	}
	ssoChanged := flags.Changed("sso-client-id") || flags.Changed("sso-protocol") || flags.Changed("sso-region")
	if ssoChanged && config.Network.SSO == nil {
		config.Network.SSO = &pages.SSOConfig{}
	}
	if flags.Changed("sso-client-id") {
		value := strings.TrimSpace(options.ssoClientID)
		config.Network.SSO.ClientID = &value
	}
	if flags.Changed("sso-protocol") {
		value := strings.TrimSpace(options.ssoProtocol)
		config.Network.SSO.Protocol = &value
	}
	if flags.Changed("sso-region") {
		config.Network.SSO.Regions = append([]string(nil), options.ssoRegions...)
	}
	return config, changed || networkChanged, nil
}
