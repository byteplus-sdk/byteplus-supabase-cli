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
	"context"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	byteplusSDK "github.com/byteplus-sdk/byteplus-go-sdk-v2/byteplus"
	"github.com/byteplus-sdk/byteplus-go-sdk-v2/byteplus/byteplusquery"
	"github.com/byteplus-sdk/byteplus-go-sdk-v2/byteplus/client"
	"github.com/byteplus-sdk/byteplus-go-sdk-v2/byteplus/client/metadata"
	"github.com/byteplus-sdk/byteplus-go-sdk-v2/byteplus/corehandlers"
	"github.com/byteplus-sdk/byteplus-go-sdk-v2/byteplus/credentials"
	"github.com/byteplus-sdk/byteplus-go-sdk-v2/byteplus/custom"
	"github.com/byteplus-sdk/byteplus-go-sdk-v2/byteplus/endpoints"
	"github.com/byteplus-sdk/byteplus-go-sdk-v2/byteplus/request"
	"github.com/byteplus-sdk/byteplus-go-sdk-v2/byteplus/session"
	"github.com/byteplus-sdk/byteplus-go-sdk-v2/byteplus/signer/byteplussign"
	"github.com/byteplus-sdk/byteplus-go-sdk-v2/service/aidap"
	"github.com/byteplus-sdk/byteplus-go-sdk-v2/service/iam20210801"
	"github.com/byteplus-sdk/byteplus-go-sdk-v2/service/vpc"
	"github.com/go-errors/errors"
)

// Client wraps the BytePlus AIDAP client. Every exported method on
// Client corresponds to one ByteAIDAP Action (see resources.go, workspaces.go).
type Client struct {
	cfg     Config
	aidap   *aidap.AIDAP
	iam     *iam20210801.IAM20210801
	vpc     *vpc.VPC
	session *session.Session
}

func (c *Client) legacyAction(ctx context.Context, action string, body map[string]interface{}) (map[string]interface{}, error) {
	if c.session == nil {
		return nil, errors.New("official BytePlus AIDAP client is unavailable")
	}
	config := c.session.ClientConfig(aidap.ServiceName)
	sdkClient := client.New(*config.Config, metadata.ClientInfo{
		SigningName: config.SigningName, SigningRegion: config.SigningRegion,
		Endpoint: config.Endpoint, APIVersion: "2025-10-01",
		ServiceName: aidap.ServiceName, ServiceID: aidap.ServiceName,
	}, config.Handlers)
	sdkClient.Handlers.Build.PushBackNamed(corehandlers.SDKVersionUserAgentHandler)
	sdkClient.Handlers.Sign.PushBackNamed(byteplussign.SignRequestHandler)
	sdkClient.Handlers.Build.PushBackNamed(byteplusquery.BuildHandler)
	sdkClient.Handlers.Unmarshal.PushBackNamed(byteplusquery.UnmarshalHandler)
	sdkClient.Handlers.UnmarshalMeta.PushBackNamed(byteplusquery.UnmarshalMetaHandler)
	sdkClient.Handlers.UnmarshalError.PushBackNamed(byteplusquery.UnmarshalErrorHandler)
	output := map[string]interface{}{}
	req := sdkClient.NewRequest(&request.Operation{HTTPMethod: "POST", HTTPPath: "/", Name: action}, &body, &output)
	req.HTTPRequest.Header.Set("Content-Type", "application/json")
	req.SetContext(ctx)
	if err := req.Send(); err != nil {
		return nil, errors.Errorf("%s: %w", action, err)
	}
	return output, nil
}

func (c *Client) doRawAction(ctx context.Context, action string, body map[string]interface{}) (map[string]interface{}, error) {
	return c.legacyAction(ctx, action, body)
}

const (
	managementAPIRequestTimeout      = 60 * time.Second
	managementAPITLSHandshakeTimeout = 15 * time.Second
)

// NewClient builds a client for read (Describe*) calls.
func NewClient(cfg Config) *Client {
	return newClient(cfg)
}

// NewWriteClient builds a client for mutating (Create/Update/Delete/Modify)
// calls. It exists as a separate constructor (mirroring NewClient) so callers
// keep signalling read/write intent at the call site, even though the
// ByteAIDAP SDK has no retry policy to differentiate today.
func NewWriteClient(cfg Config) *Client {
	return newClient(cfg)
}

func newClient(cfg Config) *Client {
	sess := officialSession(cfg)
	var official *aidap.AIDAP
	var iamClient *iam20210801.IAM20210801
	var vpcClient *vpc.VPC
	if sess != nil {
		official = aidap.New(sess)
		// IAM has its own service host. Reusing the AIDAP session would send IAM
		// calls to the wrong virtual host and fail with InvalidEndpoint.
		if iamSess := iamSession(cfg); iamSess != nil {
			iamClient = iam20210801.New(iamSess)
		}
		// VPC is also its own service host; it resolves the network a workspace
		// can be attached to.
		if vpcSess := vpcSession(cfg); vpcSess != nil {
			vpcClient = vpc.New(vpcSess)
		}
	}
	return &Client{cfg: cfg, aidap: official, iam: iamClient, vpc: vpcClient, session: sess}
}

// vpcSession builds a service-specific VPC session, leaving the AIDAP endpoint
// override to officialSession.
func vpcSession(cfg Config) *session.Session {
	if strings.TrimSpace(cfg.AccessKeyID) == "" {
		return nil
	}
	region := cfg.Region
	if region == "" {
		region = DefaultRegion
	}
	config := byteplusSDK.NewConfig().
		WithRegion(region).
		WithCredentials(credentials.NewStaticCredentials(cfg.AccessKeyID, cfg.SecretAccessKey, cfg.SessionToken)).
		WithMaxRetries(0).
		WithHTTPClient(&http.Client{
			Timeout:   managementAPIRequestTimeout,
			Transport: newTransport(),
		}).
		WithEndpointResolver(endpoints.NewStandardEndpointResolver())
	applyAttributionHook(config)
	return session.New(config)
}

// iamSession builds a service-specific IAM session, leaving the AIDAP endpoint
// override to officialSession.
func iamSession(cfg Config) *session.Session {
	if strings.TrimSpace(cfg.AccessKeyID) == "" {
		return nil
	}
	region := cfg.Region
	if region == "" {
		region = DefaultRegion
	}
	config := byteplusSDK.NewConfig().
		WithRegion(region).
		WithCredentials(credentials.NewStaticCredentials(cfg.AccessKeyID, cfg.SecretAccessKey, cfg.SessionToken)).
		WithMaxRetries(0).
		WithHTTPClient(&http.Client{
			Timeout:   managementAPIRequestTimeout,
			Transport: newTransport(),
		})
	if cfg.IAMEndpoint != "" {
		config.WithEndpoint(cfg.IAMEndpoint)
	} else {
		config.WithEndpointResolver(endpoints.NewStandardEndpointResolver())
	}
	applyAttributionHook(config)
	return session.New(config)
}

func officialSession(cfg Config) *session.Session {
	if strings.TrimSpace(cfg.AccessKeyID) == "" {
		return nil
	}
	region := cfg.Region
	if region == "" {
		region = DefaultRegion
	}
	config := byteplusSDK.NewConfig().
		WithRegion(region).
		WithCredentials(credentials.NewStaticCredentials(cfg.AccessKeyID, cfg.SecretAccessKey, cfg.SessionToken)).
		WithMaxRetries(0).
		WithHTTPClient(&http.Client{
			Timeout:   managementAPIRequestTimeout,
			Transport: newTransport(),
		})
	if cfg.Endpoint != "" {
		config.WithEndpoint(cfg.Endpoint)
	} else {
		config.WithEndpointResolver(endpoints.NewStandardEndpointResolver())
	}
	if cfg.CallerService != "" {
		// Signin-issued STS scopes openapi access to the ServiceCode declared at
		// registration, and the gateway only honours that scope when the call
		// names the calling service.
		callerService := cfg.CallerService
		config.WithExtraHttpJsonBody(func(_ context.Context, input *map[string]interface{}, _ custom.RequestMetadata) {
			if *input == nil {
				*input = map[string]interface{}{}
			}
			(*input)["callerService"] = callerService
		})
	}
	applyAttributionHook(config)
	return session.New(config)
}

// applyAttributionHook stamps the traffic-source, creation-source, and
// client-version headers on every SDK request. The SDK's own User-Agent only
// identifies the Go SDK version, so without this the management plane cannot
// tell a CLI call from any other SDK client, nor which CLI build sent it. The
// request context carries the calling agent for hosted MCP sessions. AIDAP and
// IAM share this hook so IAM traffic is attributable too.
func applyAttributionHook(config *byteplusSDK.Config) {
	config.WithExtendHttpRequest(func(ctx context.Context, req *http.Request) {
		ApplyAttributionHeadersWithContext(ctx, req)
	})
}

func newTransport() http.RoundTripper {
	return &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		DialContext:           dialIPv4First,
		ForceAttemptHTTP2:     false,
		TLSHandshakeTimeout:   managementAPITLSHandshakeTimeout,
		ResponseHeaderTimeout: managementAPIRequestTimeout,
		ExpectContinueTimeout: 1 * time.Second,
	}
}

func dialIPv4First(ctx context.Context, network, address string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return nil, errors.Errorf("failed to split address %q: %w", address, err)
	}
	portNumber, err := strconv.Atoi(port)
	if err != nil {
		return nil, errors.Errorf("invalid port %q: %w", port, err)
	}
	addrs, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	if err != nil {
		return nil, err
	}
	addrs = sortIPv4First(addrs)
	dialer := net.Dialer{Timeout: 5 * time.Second, KeepAlive: 30 * time.Second}
	var lastErr error
	for _, addr := range addrs {
		conn, err := dialer.DialContext(ctx, network, net.JoinHostPort(addr.IP.String(), strconv.Itoa(portNumber)))
		if err == nil {
			return conn, nil
		}
		lastErr = err
	}
	if lastErr != nil {
		return nil, lastErr
	}
	return dialer.DialContext(ctx, network, address)
}

func sortIPv4First(addrs []net.IPAddr) []net.IPAddr {
	sorted := append([]net.IPAddr(nil), addrs...)
	for i := 0; i < len(sorted); i++ {
		for j := i + 1; j < len(sorted); j++ {
			if sorted[i].IP.To4() == nil && sorted[j].IP.To4() != nil {
				sorted[i], sorted[j] = sorted[j], sorted[i]
			}
		}
	}
	return sorted
}
