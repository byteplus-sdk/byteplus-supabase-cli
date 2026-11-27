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

package byteplus

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/byteplus-sdk/byteplus-go-sdk-v2/byteplus/endpoints"
	"github.com/byteplus-sdk/byteplus-go-sdk-v2/service/aidap"
)

const (
	// defaultCredentialRegion is the BytePlus region used when none is configured.
	defaultCredentialRegion = "ap-southeast-1"

	// ConfigDirName is the BytePlus config directory under $HOME, shared with
	// the official byteplus-postgresql-cli so profiles configured there are reused.
	ConfigDirName = ".byteplus"

	// BytePlus credential + routing environment variables.
	EnvAccessKeyID     = "BYTEPLUS_ACCESS_KEY"
	EnvSecretAccessKey = "BYTEPLUS_SECRET_KEY"
	EnvSessionToken    = "BYTEPLUS_SESSION_TOKEN"
	EnvRegion          = "BYTEPLUS_REGION"
	// EnvEndpoint and EnvIAMEndpoint are test-only service endpoint overrides.
	// User-facing flows resolve public endpoints through the BytePlus SDK.
	EnvEndpoint    = "BYTEPLUS_ENDPOINT"
	EnvIAMEndpoint = "BYTEPLUS_IAM_ENDPOINT"
	EnvProfile     = "BYTEPLUS_PROFILE"

	// ModeAK is a static Access Key / Secret Key profile.
	ModeAK = "ak"
	// ModeConsoleLogin is a browser Console Login profile whose temporary STS
	// credentials are cached under ~/.byteplus/login/cache and refreshed on
	// demand (see console_login.go).
	ModeConsoleLogin = "console-login"
)

// ErrNoCredentials is returned when no credentials could be resolved from env
// or the on-disk profile. The message points the user at browser login (the
// common path) as well as the AK/SK and environment-variable alternatives.
var ErrNoCredentials = fmt.Errorf(
	"missing BytePlus credentials; run `byteplus-supabase-cli login` to authenticate in your browser, or `byteplus-supabase-cli configure set --access-key <key> --secret-key <secret> --region <region>`, or set %s and %s",
	EnvAccessKeyID, EnvSecretAccessKey)

// AIDAPEndpoint returns the AIDAP service endpoint for a BytePlus region.
func AIDAPEndpoint(region string) string {
	return "https://aidap." + strings.TrimSpace(region) + ".byteplusapi.com"
}

// CredentialConfig is the resolved AK/SK credential + region for a single Client.
type CredentialConfig struct {
	AccessKeyID     string
	SecretAccessKey string
	SessionToken    string
	Region          string
	Endpoint        string
	IAMEndpoint     string
}

// FileConfig is the on-disk profile store (~/.byteplus/config.json), shared
// with the official byteplus-postgresql-cli CLI so profiles configured there are reused.
type FileConfig struct {
	Current  string              `json:"current"`
	Profiles map[string]*Profile `json:"profiles"`
}

// Profile is one named credential set. AK/SK profiles carry AccessKey/SecretKey
// directly; console-login profiles carry only a LoginSession that points at the
// cached STS token bundle (see console_login.go).
type Profile struct {
	Name         string `json:"name"`
	Mode         string `json:"mode"`
	AccessKey    string `json:"access-key"`
	SecretKey    string `json:"secret-key"`
	Region       string `json:"region"`
	Endpoint     string `json:"endpoint"`
	IAMEndpoint  string `json:"iam-endpoint,omitempty"`
	SessionToken string `json:"session-token"`
	// LoginSession identifies the cached Console Login STS token for
	// console-login profiles. It is empty for AK/SK profiles.
	LoginSession string `json:"login-session,omitempty"`
}

// ResolveConfig builds a Config for API calls. Credentials come from env vars
// first, then the selected profile in ~/.byteplus/config.json. The region
// comes from env/profile (in that order), defaulting to DefaultRegion.
//
// The ctx argument is accepted for symmetry with the previous site-based
// resolver and future credential providers; it is currently unused.
func ResolveConfig(ctx context.Context) (CredentialConfig, error) {
	_ = ctx
	cfg := CredentialConfig{
		AccessKeyID:     strings.TrimSpace(os.Getenv(EnvAccessKeyID)),
		SecretAccessKey: strings.TrimSpace(os.Getenv(EnvSecretAccessKey)),
		SessionToken:    strings.TrimSpace(os.Getenv(EnvSessionToken)),
		Region:          RegionSetting(),
		Endpoint:        firstEnv(EnvEndpoint),
		IAMEndpoint:     firstEnv(EnvIAMEndpoint),
	}

	// Env AK/SK win outright when either is set.
	if cfg.AccessKeyID != "" || cfg.SecretAccessKey != "" {
		if cfg.AccessKeyID == "" {
			return CredentialConfig{}, fmt.Errorf("missing %s environment variable", EnvAccessKeyID)
		}
		if cfg.SecretAccessKey == "" {
			return CredentialConfig{}, fmt.Errorf("missing %s environment variable", EnvSecretAccessKey)
		}
	} else {
		fileCfg, profileName, profile, err := LoadSelectedProfile()
		if err != nil {
			return CredentialConfig{}, err
		}
		if profile == nil {
			return CredentialConfig{}, ErrNoCredentials
		}
		switch strings.ToLower(strings.TrimSpace(profile.Mode)) {
		case "", ModeAK:
			cfg.AccessKeyID = strings.TrimSpace(profile.AccessKey)
			cfg.SecretAccessKey = strings.TrimSpace(profile.SecretKey)
			cfg.SessionToken = strings.TrimSpace(profile.SessionToken)
		case ModeConsoleLogin:
			// Browser Console Login profiles hold no static AK/SK; resolve (and
			// transparently refresh) the cached temporary STS credentials.
			creds, err := EnsureValidLoginToken(fileCfg, profileName)
			if err != nil {
				return CredentialConfig{}, err
			}
			cfg.AccessKeyID = creds.AccessKeyID
			cfg.SecretAccessKey = creds.SecretAccessKey
			cfg.SessionToken = creds.SessionToken
		default:
			return CredentialConfig{}, fmt.Errorf("unsupported BytePlus profile mode %q; only AK/SK and console-login profiles are supported", profile.Mode)
		}
		if cfg.Region == "" {
			cfg.Region = strings.TrimSpace(profile.Region)
		}
		if cfg.Endpoint == "" {
			cfg.Endpoint = strings.TrimSpace(profile.Endpoint)
		}
		if cfg.IAMEndpoint == "" {
			cfg.IAMEndpoint = strings.TrimSpace(profile.IAMEndpoint)
		}
		if cfg.AccessKeyID == "" {
			return CredentialConfig{}, fmt.Errorf("missing access-key in BytePlus profile")
		}
		if cfg.SecretAccessKey == "" {
			return CredentialConfig{}, fmt.Errorf("missing secret-key in BytePlus profile")
		}
	}

	if cfg.Region == "" {
		cfg.Region = defaultCredentialRegion
	}
	if cfg.Endpoint == "" {
		if err := ValidateRegion(cfg.Region); err != nil {
			return CredentialConfig{}, err
		}
		cfg.Endpoint = AIDAPEndpoint(cfg.Region)
	}
	return cfg, nil
}

func ConfigFilePath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to get $HOME directory: %w", err)
	}
	return filepath.Join(home, ConfigDirName, "config.json"), nil
}

func LoadFileConfig() (FileConfig, error) {
	path, err := ConfigFilePath()
	if err != nil {
		return FileConfig{}, err
	}
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return FileConfig{Current: "default", Profiles: map[string]*Profile{}}, nil
	}
	if err != nil {
		return FileConfig{}, fmt.Errorf("failed to read BytePlus config: %w", err)
	}
	if len(bytes.TrimSpace(data)) == 0 {
		return FileConfig{Current: "default", Profiles: map[string]*Profile{}}, nil
	}
	var cfg FileConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return FileConfig{}, fmt.Errorf("failed to parse BytePlus config: %w", err)
	}
	if cfg.Current == "" {
		cfg.Current = "default"
	}
	if cfg.Profiles == nil {
		cfg.Profiles = map[string]*Profile{}
	}
	return cfg, nil
}

func SaveFileConfig(cfg FileConfig) error {
	path, err := ConfigFilePath()
	if err != nil {
		return err
	}
	if cfg.Current == "" {
		cfg.Current = "default"
	}
	if cfg.Profiles == nil {
		cfg.Profiles = map[string]*Profile{}
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("failed to create BytePlus config directory: %w", err)
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to encode BytePlus config: %w", err)
	}
	tmp, err := os.CreateTemp(dir, "config-*.tmp")
	if err != nil {
		return fmt.Errorf("failed to create temporary BytePlus config: %w", err)
	}
	tmpPath := tmp.Name()
	if _, err := tmp.Write(append(data, '\n')); err != nil {
		tmp.Close()
		os.Remove(tmpPath)
		return fmt.Errorf("failed to write temporary BytePlus config: %w", err)
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpPath)
		return fmt.Errorf("failed to close temporary BytePlus config: %w", err)
	}
	if err := os.Rename(tmpPath, path); err != nil {
		os.Remove(tmpPath)
		return fmt.Errorf("failed to save BytePlus config: %w", err)
	}
	if err := os.Chmod(path, 0o600); err != nil {
		return fmt.Errorf("failed to chmod BytePlus config: %w", err)
	}
	return nil
}

// LoadCurrentProfile returns the currently selected profile, or nil if none.
func LoadCurrentProfile() (*Profile, error) {
	_, _, profile, err := LoadSelectedProfile()
	return profile, err
}

// LoadSelectedProfile resolves the effective profile name (env > file "current"
// > "default") and returns the matching profile.
func LoadSelectedProfile() (FileConfig, string, *Profile, error) {
	cfg, err := LoadFileConfig()
	if err != nil {
		return FileConfig{}, "", nil, err
	}
	profileName := firstEnv(EnvProfile)
	if profileName == "" {
		profileName = cfg.Current
	}
	if profileName == "" {
		profileName = "default"
	}
	profile, ok := cfg.Profiles[profileName]
	if !ok {
		return cfg, profileName, nil, nil
	}
	return cfg, profileName, profile, nil
}

// RegionSetting returns the region in effect: env var first, then the selected
// profile. It returns "" when neither is set.
func RegionSetting() string {
	if region := firstEnv(EnvRegion); region != "" {
		return region
	}
	profile, err := LoadCurrentProfile()
	if err == nil && profile != nil {
		return strings.TrimSpace(profile.Region)
	}
	return ""
}

// ValidateRegion checks the region resolves for the aidap service.
func ValidateRegion(region string) error {
	region = strings.TrimSpace(region)
	if region == "" {
		return fmt.Errorf("region cannot be empty")
	}
	if _, err := endpoints.NewStandardEndpointResolver().EndpointFor(aidap.ServiceName, region); err != nil {
		return fmt.Errorf("invalid BytePlus region %q: %w", region, err)
	}
	return nil
}

func firstEnv(names ...string) string {
	for _, name := range names {
		if value := strings.TrimSpace(os.Getenv(name)); value != "" {
			return value
		}
	}
	return ""
}
