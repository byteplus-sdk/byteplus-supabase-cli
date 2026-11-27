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

package aigateway

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/attribution"
)

const (
	// DefaultModel is used when the caller does not pick one.
	DefaultModel = "bytedance/doubao-seed-2.0-mini"
	// DefaultPath is the OpenAI-compatible base path behind the branch proxy.
	// Verified against the BytePlus branch data plane: /v1/models returns the
	// model list while /ai/v1 and /ai/models return 401.
	DefaultPath = "/v1"
)

const defaultHTTPTimeout = 60 * time.Second

// Client talks to the branch AI Gateway, which exposes an OpenAI-compatible
// surface at <branch-base-url>/ai/v1.
type Client struct {
	BaseURL string
	Token   string
	HTTP    *http.Client
	// Attribution identifies this client to the branch gateway. The AI Gateway
	// shares the gateway with pg-meta, so its requests must report the same
	// source and version or those calls look like unknown traffic.
	Attribution attribution.Config
}

type ChatRequest struct {
	Model       string          `json:"model"`
	Messages    json.RawMessage `json:"messages,omitempty"`
	Temperature *float64        `json:"temperature,omitempty"`
	MaxTokens   *int            `json:"max_tokens,omitempty"`
	TopP        *float64        `json:"top_p,omitempty"`
	Stream      bool            `json:"stream,omitempty"`
}

type Model struct {
	ID      string `json:"id"`
	Object  string `json:"object,omitempty"`
	OwnedBy string `json:"owned_by,omitempty"`
}

type ModelsResponse struct {
	Data []Model `json:"data"`
}

// NewMessages builds the chat message array from an optional system prompt and
// one user message.
func NewMessages(system, message string) (json.RawMessage, error) {
	if strings.TrimSpace(message) == "" {
		return nil, fmt.Errorf("message must not be empty")
	}
	messages := make([]map[string]string, 0, 2)
	if strings.TrimSpace(system) != "" {
		messages = append(messages, map[string]string{"role": "system", "content": system})
	}
	messages = append(messages, map[string]string{"role": "user", "content": message})
	return json.Marshal(messages)
}

func (c Client) Chat(ctx context.Context, request ChatRequest, out io.Writer) error {
	if strings.TrimSpace(request.Model) == "" {
		request.Model = DefaultModel
	}
	if len(request.Messages) == 0 {
		return fmt.Errorf("messages must not be empty")
	}
	body, err := json.Marshal(request)
	if err != nil {
		return fmt.Errorf("encode chat request: %w", err)
	}
	return c.ChatRaw(ctx, body, request.Stream, out)
}

func (c Client) ChatRaw(ctx context.Context, body []byte, stream bool, out io.Writer) error {
	path := "/chat/completions"
	if stream {
		return c.stream(ctx, path, body, out)
	}
	resp, err := c.do(ctx, http.MethodPost, path, body)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if err := requireOK(resp); err != nil {
		return err
	}
	_, err = io.Copy(out, resp.Body)
	return err
}

// Models lists the models the gateway exposes.
func (c Client) Models(ctx context.Context) (ModelsResponse, error) {
	resp, err := c.do(ctx, http.MethodGet, "/models", nil)
	if err != nil {
		return ModelsResponse{}, err
	}
	defer resp.Body.Close()
	if err := requireOK(resp); err != nil {
		return ModelsResponse{}, err
	}
	var result ModelsResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return ModelsResponse{}, fmt.Errorf("decode models response: %w", err)
	}
	return result, nil
}

// Check issues a lightweight request to confirm the gateway is reachable and
// the token is accepted.
func (c Client) Check(ctx context.Context) (time.Duration, error) {
	start := time.Now()
	resp, err := c.do(ctx, http.MethodGet, "/models", nil)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	if err := requireOK(resp); err != nil {
		return 0, err
	}
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<20))
	return time.Since(start), nil
}

func (c Client) stream(ctx context.Context, path string, body []byte, out io.Writer) error {
	resp, err := c.do(ctx, http.MethodPost, path, body)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if err := requireOK(resp); err != nil {
		return err
	}
	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 0, 64*1024), 4<<20)
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}
		if _, err := fmt.Fprintln(out, line); err != nil {
			return err
		}
	}
	return scanner.Err()
}

func (c Client) do(ctx context.Context, method, path string, body []byte) (*http.Response, error) {
	base := strings.TrimRight(strings.TrimSpace(c.BaseURL), "/")
	if base == "" {
		return nil, fmt.Errorf("AI Gateway base URL is empty")
	}
	var reader io.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	}
	request, err := http.NewRequestWithContext(ctx, method, base+DefaultPath+path, reader)
	if err != nil {
		return nil, fmt.Errorf("create AI Gateway request: %w", err)
	}
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	request.Header.Set("Accept", "application/json")
	if strings.TrimSpace(c.Token) != "" {
		request.Header.Set("Authorization", "Bearer "+strings.TrimSpace(c.Token))
		request.Header.Set("apikey", strings.TrimSpace(c.Token))
	}
	return c.httpClient().Do(request)
}

func requireOK(resp *http.Response) error {
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return nil
	}
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	return fmt.Errorf("AI Gateway request failed (%s): %s", resp.Status, strings.TrimSpace(string(body)))
}

// httpClient returns the client every request in this package goes through.
// Attribution is stamped here rather than at each call site so a new call site
// cannot silently omit the headers.
func (c Client) httpClient() *http.Client {
	if c.HTTP != nil {
		return attribution.WrapTransport(c.HTTP, c.Attribution)
	}
	return attribution.WrapTransport(&http.Client{Timeout: defaultHTTPTimeout}, c.Attribution)
}
