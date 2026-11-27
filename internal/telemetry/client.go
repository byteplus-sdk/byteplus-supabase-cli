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

package telemetry

import (
	"net/http"
	"strings"

	"github.com/go-errors/errors"
	"github.com/posthog/posthog-go"
)

type Analytics interface {
	Enabled() bool
	Capture(distinctID string, event string, properties map[string]any, groups map[string]string) error
	Identify(distinctID string, properties map[string]any) error
	Alias(distinctID string, alias string) error
	GroupIdentify(groupType string, groupKey string, properties map[string]any) error
	Close() error
}

type queueClient interface {
	Enqueue(posthog.Message) error
	Close() error
}

type constructor func(apiKey string, config posthog.Config) (queueClient, error)

type Client struct {
	client         queueClient
	baseProperties posthog.Properties
}

func NewClient(apiKey string, endpoint string, baseProperties map[string]any, factory constructor) (*Client, error) {
	if strings.TrimSpace(apiKey) == "" {
		return &Client{baseProperties: makeProperties(baseProperties)}, nil
	}
	if factory == nil {
		factory = func(apiKey string, config posthog.Config) (queueClient, error) {
			return posthog.NewWithConfig(apiKey, config)
		}
	}
	config := posthog.Config{}
	if endpoint != "" {
		config.Endpoint = endpoint
	}
	// Preserve the active process-wide transport, which may be wrapped by debug.NewTransport()
	// instead of assuming http.DefaultTransport is always a *http.Transport.
	config.Transport = http.DefaultTransport
	client, err := factory(apiKey, config)
	if err != nil {
		return nil, errors.Errorf("failed to initialize posthog client: %w", err)
	}
	return &Client{
		client:         client,
		baseProperties: makeProperties(baseProperties),
	}, nil
}

func (c *Client) Enabled() bool {
	return c != nil && c.client != nil
}

func (c *Client) Capture(distinctID string, event string, properties map[string]any, groups map[string]string) error {
	if !c.Enabled() {
		return nil
	}
	msg := posthog.Capture{
		DistinctId: distinctID,
		Event:      event,
		Properties: c.properties(properties),
	}
	if len(groups) > 0 {
		msg.Groups = makeGroups(groups)
	}
	return c.client.Enqueue(msg)
}

func (c *Client) Identify(distinctID string, properties map[string]any) error {
	if !c.Enabled() {
		return nil
	}
	return c.client.Enqueue(posthog.Identify{
		DistinctId: distinctID,
		Properties: c.properties(properties),
	})
}

func (c *Client) Alias(distinctID string, alias string) error {
	if !c.Enabled() {
		return nil
	}
	return c.client.Enqueue(posthog.Alias{
		DistinctId: distinctID,
		Alias:      alias,
	})
}

func (c *Client) GroupIdentify(groupType string, groupKey string, properties map[string]any) error {
	if !c.Enabled() {
		return nil
	}
	return c.client.Enqueue(posthog.GroupIdentify{
		Type:       groupType,
		Key:        groupKey,
		Properties: c.properties(properties),
	})
}

func (c *Client) Close() error {
	if !c.Enabled() {
		return nil
	}
	return c.client.Close()
}

func (c *Client) properties(properties map[string]any) posthog.Properties {
	merged := posthog.NewProperties()
	merged.Merge(c.baseProperties)
	merged.Merge(makeProperties(properties))
	return merged
}

func makeProperties(values map[string]any) posthog.Properties {
	props := posthog.NewProperties()
	for key, value := range values {
		props.Set(key, value)
	}
	return props
}

func makeGroups(values map[string]string) posthog.Groups {
	groups := posthog.NewGroups()
	for key, value := range values {
		groups.Set(key, value)
	}
	return groups
}
