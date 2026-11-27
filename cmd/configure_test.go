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
	"bytes"
	"encoding/json"
	"testing"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConfigureSetStoresOfflineProfile(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	command := newConfigureSetCmd()
	var output bytes.Buffer
	command.SetOut(&output)
	command.SetArgs([]string{
		"--profile", "default",
		"--access-key", "testAK",
		"--secret-key", "testSK",
		"--region", "offline-region",
		"--endpoint", "https://gateway.example.test",
		"--iam-endpoint", "https://iam-gateway.example.test",
	})

	require.NoError(t, command.Execute())
	cfg, err := byteplus.LoadFileConfig()
	require.NoError(t, err)
	require.Equal(t, "default", cfg.Current)
	require.NotNil(t, cfg.Profiles["default"])
	assert.Equal(t, byteplus.ModeAK, cfg.Profiles["default"].Mode)
	assert.Equal(t, "testAK", cfg.Profiles["default"].AccessKey)
	assert.Equal(t, "testSK", cfg.Profiles["default"].SecretKey)
	assert.Equal(t, "offline-region", cfg.Profiles["default"].Region)
	assert.Equal(t, "https://gateway.example.test", cfg.Profiles["default"].Endpoint)
	assert.Equal(t, "https://iam-gateway.example.test", cfg.Profiles["default"].IAMEndpoint)
	assert.NotContains(t, output.String(), "testAK")
	assert.NotContains(t, output.String(), "testSK")

	resolved, err := byteplus.ResolveConfig(command.Context())
	require.NoError(t, err)
	assert.Equal(t, "testAK", resolved.AccessKeyID)
	assert.Equal(t, "testSK", resolved.SecretAccessKey)
	assert.Equal(t, "offline-region", resolved.Region)
	assert.Equal(t, "https://gateway.example.test", resolved.Endpoint)
	assert.Equal(t, "https://iam-gateway.example.test", resolved.IAMEndpoint)
}

func TestConfigureSetRequiresCredentialsAndRegion(t *testing.T) {
	for _, args := range [][]string{
		{"--secret-key", "sk", "--region", "ap-southeast-1"},
		{"--access-key", "ak", "--region", "ap-southeast-1"},
		{"--access-key", "ak", "--secret-key", "sk"},
	} {
		command := newConfigureSetCmd()
		command.SetArgs(args)
		require.Error(t, command.Execute())
	}
}

func TestConfigureEndpointsCanBeOverriddenByEnvironment(t *testing.T) {
	t.Setenv(byteplus.EnvAccessKeyID, "env-ak")
	t.Setenv(byteplus.EnvSecretAccessKey, "env-sk")
	t.Setenv(byteplus.EnvRegion, "offline-region")
	t.Setenv(byteplus.EnvEndpoint, "https://aidap-gateway.example.test")
	t.Setenv(byteplus.EnvIAMEndpoint, "https://iam-gateway.example.test")

	resolved, err := byteplus.ResolveConfig(t.Context())
	require.NoError(t, err)
	assert.Equal(t, "https://aidap-gateway.example.test", resolved.Endpoint)
	assert.Equal(t, "https://iam-gateway.example.test", resolved.IAMEndpoint)
}

func TestConfigureGetMasksCredentials(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	require.NoError(t, byteplus.SaveFileConfig(byteplus.FileConfig{
		Current: "prod",
		Profiles: map[string]*byteplus.Profile{
			"prod": {
				Name:         "prod",
				Mode:         byteplus.ModeAK,
				AccessKey:    "AKLT1234567890",
				SecretKey:    "super-secret",
				SessionToken: "session-token",
				Region:       "ap-southeast-1",
				Endpoint:     "https://gateway.example.test",
				IAMEndpoint:  "https://iam-gateway.example.test",
			},
		},
	}))

	command := newConfigureGetCmd()
	var output bytes.Buffer
	command.SetOut(&output)

	require.NoError(t, command.Execute())
	assert.Contains(t, output.String(), "AKLT******7890")
	assert.NotContains(t, output.String(), "AKLT1234567890")
	assert.NotContains(t, output.String(), "super-secret")
	assert.NotContains(t, output.String(), "session-token")
	assert.NotContains(t, output.String(), "https://gateway.example.test")
	assert.NotContains(t, output.String(), "https://iam-gateway.example.test")
}

func TestConfigureGetStructuredOutputContainsNoSecrets(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	previousFormat := utils.OutputFormat.Value
	t.Cleanup(func() { utils.OutputFormat.Value = previousFormat })
	utils.OutputFormat.Value = utils.OutputJson
	require.NoError(t, byteplus.SaveFileConfig(byteplus.FileConfig{
		Current: "prod",
		Profiles: map[string]*byteplus.Profile{
			"prod": {
				Name:         "prod",
				Mode:         byteplus.ModeAK,
				AccessKey:    "AKLT1234567890",
				SecretKey:    "super-secret",
				SessionToken: "session-token",
				Region:       "ap-southeast-1",
			},
		},
	}))

	command := newConfigureGetCmd()
	var output bytes.Buffer
	command.SetOut(&output)

	require.NoError(t, command.Execute())
	var result map[string]any
	require.NoError(t, json.Unmarshal(output.Bytes(), &result))
	assert.Equal(t, "prod", result["profile"])
	assert.Equal(t, "AKLT******7890", result["access_key"])
	assert.NotContains(t, output.String(), "AKLT1234567890")
	assert.NotContains(t, output.String(), "super-secret")
	assert.NotContains(t, output.String(), "session-token")
}

func TestConfigureListSortsProfilesAndMarksCurrent(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	require.NoError(t, byteplus.SaveFileConfig(byteplus.FileConfig{
		Current: "prod",
		Profiles: map[string]*byteplus.Profile{
			"prod": {
				Name:      "prod",
				Mode:      byteplus.ModeAK,
				AccessKey: "prod-access-key",
				SecretKey: "prod-secret-key",
				Region:    "ap-southeast-1",
			},
			"alpha": {
				Name:      "alpha",
				Mode:      byteplus.ModeAK,
				AccessKey: "alpha-access-key",
				SecretKey: "alpha-secret-key",
				Region:    "ap-southeast-1",
			},
		},
	}))

	command := newConfigureListCmd()
	var output bytes.Buffer
	command.SetOut(&output)

	require.NoError(t, command.Execute())
	assert.Less(t, bytes.Index(output.Bytes(), []byte("alpha")), bytes.Index(output.Bytes(), []byte("prod")))
	assert.Contains(t, output.String(), "*        prod")
	assert.NotContains(t, output.String(), "prod-access-key")
	assert.NotContains(t, output.String(), "prod-secret-key")
	assert.NotContains(t, output.String(), "alpha-secret-key")
}

func TestConfigureDeleteRemovesProfileAndMovesCurrent(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	require.NoError(t, byteplus.SaveFileConfig(byteplus.FileConfig{
		Current: "prod",
		Profiles: map[string]*byteplus.Profile{
			"alpha": {
				Name:      "alpha",
				Mode:      byteplus.ModeAK,
				AccessKey: "alpha-ak",
				SecretKey: "alpha-sk",
				Region:    "ap-southeast-1",
			},
			"prod": {
				Name:      "prod",
				Mode:      byteplus.ModeAK,
				AccessKey: "prod-ak",
				SecretKey: "prod-sk",
				Region:    "ap-southeast-1",
			},
		},
	}))

	command := newConfigureDeleteCmd()
	var output bytes.Buffer
	command.SetOut(&output)
	command.SetArgs([]string{"prod", "--yes"})

	require.NoError(t, command.Execute())
	cfg, err := byteplus.LoadFileConfig()
	require.NoError(t, err)
	assert.Nil(t, cfg.Profiles["prod"])
	assert.Equal(t, "alpha", cfg.Current)
	assert.Contains(t, output.String(), `Deleted BytePlus profile "prod".`)
	assert.NotContains(t, output.String(), "prod-ak")
	assert.NotContains(t, output.String(), "prod-sk")
}

func TestConfigureDeleteLastProfileResetsCurrent(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	require.NoError(t, byteplus.SaveFileConfig(byteplus.FileConfig{
		Current: "prod",
		Profiles: map[string]*byteplus.Profile{
			"prod": {
				Name:      "prod",
				Mode:      byteplus.ModeAK,
				AccessKey: "prod-ak",
				SecretKey: "prod-sk",
				Region:    "ap-southeast-1",
			},
		},
	}))

	command := newConfigureDeleteCmd()
	command.SetArgs([]string{"prod", "--yes"})

	require.NoError(t, command.Execute())
	cfg, err := byteplus.LoadFileConfig()
	require.NoError(t, err)
	assert.Empty(t, cfg.Profiles)
	assert.Equal(t, "default", cfg.Current)
}

func TestConfigureDeleteRequiresNameConfirmationAndExistingProfile(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	require.NoError(t, byteplus.SaveFileConfig(byteplus.FileConfig{
		Current: "prod",
		Profiles: map[string]*byteplus.Profile{
			"prod": {
				Name:      "prod",
				Mode:      byteplus.ModeAK,
				AccessKey: "prod-ak",
				SecretKey: "prod-sk",
				Region:    "ap-southeast-1",
			},
		},
	}))

	for _, args := range [][]string{
		{},
		{"prod"},
		{"missing", "--yes"},
		{"prod", "extra", "--yes"},
	} {
		command := newConfigureDeleteCmd()
		command.SetArgs(args)
		require.Error(t, command.Execute())
	}

	cfg, err := byteplus.LoadFileConfig()
	require.NoError(t, err)
	assert.NotNil(t, cfg.Profiles["prod"])
	assert.Equal(t, "prod", cfg.Current)
}

func TestConfigureDeleteCommandSpec(t *testing.T) {
	configure := newConfigureCmd(RuntimeContext{})
	del := commandByPath(configure, "delete")
	get := commandByPath(configure, "get")
	list := commandByPath(configure, "list")
	require.NotNil(t, del)
	require.NotNil(t, get)
	require.NotNil(t, list)
	assert.Equal(t, MutationDestructive, del.Annotations[annotationMutation])
	assert.Equal(t, "true", del.Annotations[annotationRequiresConfirmation])
	assert.Equal(t, MutationReadOnly, get.Annotations[annotationMutation])
	assert.Equal(t, MutationReadOnly, list.Annotations[annotationMutation])
}

func TestConfigureSetHidesTestOnlyEndpointFlags(t *testing.T) {
	command := newConfigureSetCmd()
	assert.True(t, command.Flags().Lookup("endpoint").Hidden)
	assert.True(t, command.Flags().Lookup("iam-endpoint").Hidden)
}
