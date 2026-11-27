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
	"reflect"
	"sort"
	"strings"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/mcp/common"
	"github.com/go-errors/errors"
)

// Feature groups matching the official groupings of the legacy Python server (only groups with implemented tools).
const (
	featureAccount     = "account"
	featureDatabase    = "database"
	featureDevelopment = "development"
	featureFunctions   = "functions"
	featureBranching   = "branching"
	featureStorage     = "storage"
	featureCompute     = "compute"
	// featureAuth is a fork-specific group (no upstream equivalent) for Supabase Auth
	// configuration: general config, hooks, and third-party providers.
	featureAuth = "auth"
	// featureSandbox covers Sandbox lifecycle, execution, files and quota.
	featureSandbox = "sandbox"
	// featureAIGateway covers the branch AI Gateway: models, chat, quota and usage.
	featureAIGateway = "ai-gateway"
	// featurePages covers IGA Pages projects, deployments, and the branch binding.
	featurePages = "pages"
)

// officialFeatures is the full upstream set of supported feature group names.
var officialFeatures = map[string]bool{
	featureAccount:     true,
	featureDatabase:    true,
	featureDevelopment: true,
	featureFunctions:   true,
	featureBranching:   true,
	featureStorage:     true,
	featureCompute:     true,
	featureAuth:        true,
	featureSandbox:     true,
	featureAIGateway:   true,
	featurePages:       true,
}

// availableFeatures returns the feature groups that exist in this build.
func availableFeatures() map[string]bool {
	out := make(map[string]bool, len(officialFeatures))
	for f := range officialFeatures {
		out[f] = true
	}
	return out
}

// defaultFeatures enables all available feature groups (including storage) by default.
//
// This fork deliberately diverges from the upstream "storage off by default" convention
// and enables everything; pass an explicit --features subset to narrow the set (replaces,
// does not extend). Derived from availableFeatures so newly added groups are included
// automatically.
func defaultFeatures() []string {
	avail := availableFeatures()
	out := make([]string, 0, len(avail))
	for f := range avail {
		out = append(out, f)
	}
	sort.Strings(out)
	return out
}

// legacyFeatures are feature groups declared by the legacy Python server that this fork
// has not implemented. They already mapped to zero tools in the old server (pure
// placeholders). They are "accepted" here only to stay compatible with legacy configs
// during validation, but expose no tools and do not appear in enabledFeatures / health_check.
var legacyFeatures = map[string]bool{
	"docs":      true,
	"debugging": true,
}

// policy is the resolved access policy that determines which tools are exposed.
type policy struct {
	features      map[string]bool
	readOnly      bool
	workspaceRef  string
	region        string
	serviceCode   string
	disabledTools map[string]bool
	onToolError   func(ctx context.Context, tool string, err error)
}

func newPolicy(opts Options) policy {
	features := opts.Features
	if len(features) == 0 {
		features = defaultFeatures()
	}
	fm := make(map[string]bool, len(features))
	for _, f := range features {
		if f = strings.TrimSpace(f); f != "" {
			fm[f] = true
		}
	}
	dm := make(map[string]bool, len(opts.DisabledTools))
	for _, d := range opts.DisabledTools {
		if d = strings.TrimSpace(d); d != "" {
			dm[d] = true
		}
	}
	return policy{
		features:      fm,
		readOnly:      opts.ReadOnly,
		workspaceRef:  strings.TrimSpace(opts.WorkspaceRef),
		region:        strings.TrimSpace(opts.Region),
		serviceCode:   strings.TrimSpace(opts.ServiceCode),
		disabledTools: dm,
		onToolError:   opts.OnToolError,
	}
}

// validateOptions validates the features and disabled-tools values before startup,
// failing fast on any unknown name (mirrors _validate_features / _validate_tools from
// the legacy server) to prevent typos from silently disabling entire tool groups.
// features accepts both the official groups implemented by this fork and the legacy
// placeholder groups (docs/debugging) for backward-config compatibility.
func ValidateOptions(opts Options) error {
	if bad := unknownNames(opts.Features, knownFeature); len(bad) > 0 {
		return errors.Errorf("unsupported features: %s", strings.Join(bad, ", "))
	}
	if region := strings.TrimSpace(opts.Region); region != "" {
		if err := byteplus.ValidateRegion(region); err != nil {
			return errors.Errorf("unsupported region %q: %w", region, err)
		}
	}
	tools := allToolNames()
	if bad := unknownNames(opts.DisabledTools, func(n string) bool { return tools[n] }); len(bad) > 0 {
		return errors.Errorf("unsupported disabled-tools: %s", strings.Join(bad, ", "))
	}
	return nil
}

func validateOptions(opts Options) error {
	return ValidateOptions(opts)
}

// knownFeature reports whether name is an accepted feature group (an available
// official group or a legacy placeholder). Agent-excluded groups are rejected
// like any other unknown name, so --features cannot resurrect them.
func knownFeature(name string) bool {
	return availableFeatures()[name] || legacyFeatures[name]
}

// allToolNames returns the names of all registered tools (including feature-less
// transport-layer tools) for validating disabled-tools. Backward-compatible aliases are
// included too, so a --disabled-tools entry using a tool's old (pre-rename) name still
// validates and disables that alias route.
func allToolNames() map[string]bool {
	specs := allSpecs()
	names := make(map[string]bool, len(specs))
	for _, t := range specs {
		names[t.meta.name] = true
		for _, a := range t.meta.aliases {
			names[a] = true
		}
	}
	return names
}

// unknownNames returns the entries in values that are not accepted by known, trimmed, deduplicated, and sorted (for use in error messages).
func unknownNames(values []string, known func(string) bool) []string {
	seen := make(map[string]bool)
	var bad []string
	for _, v := range values {
		if v = strings.TrimSpace(v); v == "" || known(v) || seen[v] {
			continue
		}
		seen[v] = true
		bad = append(bad, v)
	}
	sort.Strings(bad)
	return bad
}

// allows reports whether a tool should be exposed under the current policy.
//
// Tools without a feature group are always exposed (only the denylist can remove them);
// this is used for transport-layer tools such as health_check.
func (p policy) allows(name, feature string, mutating bool) bool {
	if p.disabledTools[name] {
		return false
	}
	if p.readOnly && mutating {
		return false
	}
	if feature == "" {
		return true
	}
	if feature == featureAccount && p.workspaceRef != "" {
		return false
	}
	return p.features[feature]
}

// enabledFeatures returns the currently active supported feature groups, sorted.
func (p policy) enabledFeatures() []string {
	avail := availableFeatures()
	out := make([]string, 0, len(p.features))
	for f := range p.features {
		if avail[f] {
			out = append(out, f)
		}
	}
	sort.Strings(out)
	return out
}

// config is the single credential/region resolution point shared by all tools.
// It resolves the JWT from the stored BytePlus Auth session; when none is
// present LoadConfigFromEnv returns a login-guidance error, which is surfaced
// as-is so the caller knows to run `login`.
func (p policy) config(ctx context.Context) (byteplus.Config, error) {
	if credentials, ok := common.RequestCredentialsFromContext(ctx); ok {
		return byteplus.Config{
			AccessKeyID:     credentials.AccessKeyID,
			SecretAccessKey: credentials.SecretAccessKey,
			SessionToken:    credentials.SessionToken,
			Region:          credentials.Region,
			// Signin-issued STS is scoped to the ServiceCode declared when the
			// OAuth client was registered.
			CallerService: p.serviceCode,
		}, nil
	}
	return byteplus.LoadConfigFromEnv()
}

// hosted reports whether this call runs inside the hosted Remote MCP server,
// which is exactly when the request carries STS credentials. The local stdio
// server and the CLI resolve credentials from the user's own config instead, so
// they keep the CLI's default-region behaviour.
func hosted(ctx context.Context) bool {
	_, ok := common.RequestCredentialsFromContext(ctx)
	return ok
}

// toolRegionContextKey carries the region a single tool call asked for.
type toolRegionContextKey struct{}

// withToolRegion lifts an optional `region` input field into the context so
// every client built for this call targets the region the caller named. The
// field is optional and read reflectively, so adding it to a tool's input does
// not change the handler signature.
func withToolRegion(ctx context.Context, input any) context.Context {
	value := reflect.ValueOf(input)
	for value.IsValid() && value.Kind() == reflect.Pointer {
		if value.IsNil() {
			return ctx
		}
		value = value.Elem()
	}
	if !value.IsValid() || value.Kind() != reflect.Struct {
		return ctx
	}
	field := value.FieldByName("Region")
	if field.IsValid() && field.Kind() == reflect.String {
		return withRegionValue(ctx, field.String())
	}
	for i := 0; i < value.NumField(); i++ {
		if value.Type().Field(i).Anonymous {
			next := withToolRegion(ctx, value.Field(i).Interface())
			if toolRegion(next) != "" {
				return next
			}
		}
	}
	return ctx
}

// withRegionValue binds a region string to ctx. A blank value leaves ctx
// untouched so an absent region never overwrites one already resolved.
func withRegionValue(ctx context.Context, region string) context.Context {
	if region = strings.TrimSpace(region); region == "" {
		return ctx
	}
	return context.WithValue(ctx, toolRegionContextKey{}, region)
}

func toolRegion(ctx context.Context) string {
	value, _ := ctx.Value(toolRegionContextKey{}).(string)
	return value
}

// resolveRegion applies the region a tool call requested, falling back to the
// session's region, then the region the credential config already selected.
//
// The hosted Remote MCP server has no default region: it serves every region the
// backend offers and its STS credentials carry none, so guessing would silently
// send a call to the wrong region. A hosted call that names no region anywhere is
// rejected instead. The CLI and the local stdio server keep the CLI default,
// since their credentials are the user's own and already carry a region.
func (p policy) resolveRegion(ctx context.Context, fallback string) (string, error) {
	if p.region != "" {
		return p.region, nil
	}
	requested := strings.TrimSpace(toolRegion(ctx))
	if requested == "" {
		requested = strings.TrimSpace(fallback)
	}
	if requested == "" && hosted(ctx) {
		return "", errors.New("region is required: pass the region the workspace lives in (for example ap-southeast-1), or set the region in the MCP URL")
	}
	return byteplus.NormalizeRegion(requested), nil
}

// checkRegion enforces the session's region boundary. A tool call that names a
// different region is rejected rather than silently retargeted, so a caller
// cannot believe it addressed one region while the server used another.
func (p policy) checkRegion(ctx context.Context) error {
	requested := strings.TrimSpace(toolRegion(ctx))
	if p.region == "" || requested == "" || requested == p.region {
		return nil
	}
	return errors.Errorf("region %q is outside this session's scope; this MCP session is limited to %s", requested, p.region)
}

// readClient builds a client for read operations (without workspace binding).
func (p policy) readClient(ctx context.Context) (*byteplus.Client, error) {
	cfg, err := p.config(ctx)
	if err != nil {
		return nil, err
	}
	if err := p.checkRegion(ctx); err != nil {
		return nil, err
	}
	region, err := p.resolveRegion(ctx, cfg.Region)
	if err != nil {
		return nil, err
	}
	cfg.Region = region
	return byteplus.NewClient(cfg), nil
}

// writeClient builds a client for write operations with retries disabled to prevent duplicate side effects.
func (p policy) writeClient(ctx context.Context) (*byteplus.Client, error) {
	cfg, err := p.config(ctx)
	if err != nil {
		return nil, err
	}
	if err := p.checkRegion(ctx); err != nil {
		return nil, err
	}
	region, err := p.resolveRegion(ctx, cfg.Region)
	if err != nil {
		return nil, err
	}
	cfg.Region = region
	return byteplus.NewWriteClient(cfg), nil
}

// readClientWithoutRegion builds a read client that tolerates a missing region,
// falling back to the CLI default. Region discovery needs it: list_regions is how
// a caller learns which region to pass, so it cannot require one up front.
func (p policy) readClientWithoutRegion(ctx context.Context) (*byteplus.Client, error) {
	cfg, err := p.config(ctx)
	if err != nil {
		return nil, err
	}
	region := p.region
	if region == "" {
		region = strings.TrimSpace(toolRegion(ctx))
	}
	if region == "" {
		region = cfg.Region
	}
	cfg.Region = byteplus.NormalizeRegion(region)
	return byteplus.NewClient(cfg), nil
}

// client resolves the target workspace and returns a read client bound to it.
func (p policy) client(ctx context.Context, workspaceID string) (*byteplus.Client, string, error) {
	wsID, err := p.resolveWorkspace(workspaceID)
	if err != nil {
		return nil, "", err
	}
	client, err := p.readClient(ctx)
	if err != nil {
		return nil, "", err
	}
	return client, wsID, nil
}

// writeClientFor resolves the target workspace and returns a write client.
func (p policy) writeClientFor(ctx context.Context, workspaceID string) (*byteplus.Client, string, error) {
	wsID, err := p.resolveWorkspace(workspaceID)
	if err != nil {
		return nil, "", err
	}
	client, err := p.writeClient(ctx)
	if err != nil {
		return nil, "", err
	}
	return client, wsID, nil
}

// resolveWorkspace applies the workspace-ref binding rule: when the server is hard-scoped,
// the bound workspace wins and a mismatched caller-supplied id is rejected; otherwise the
// caller is required to supply a workspace id.
func (p policy) resolveWorkspace(input string) (string, error) {
	input = strings.TrimSpace(input)
	if p.workspaceRef != "" {
		if input != "" && input != p.workspaceRef {
			return "", errors.Errorf("workspace %q is not allowed; this server is scoped to %s", input, p.workspaceRef)
		}
		return p.workspaceRef, nil
	}
	if input == "" {
		return "", errors.New("workspace_id is required")
	}
	return input, nil
}
