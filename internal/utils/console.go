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

package utils

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/byteplus-sdk/byteplus-supabase-cli/pkg/cast"
	"github.com/go-errors/errors"
	"github.com/spf13/viper"
	"golang.org/x/term"
)

type Console struct {
	IsTTY bool
	stdin *bufio.Scanner
	token chan string
	mu    sync.Mutex
}

func NewConsole() *Console {
	return &Console{
		IsTTY: term.IsTerminal(int(os.Stdin.Fd())),
		stdin: bufio.NewScanner(os.Stdin),
		token: make(chan string),
		mu:    sync.Mutex{},
	}
}

// Prevent interactive terminals from hanging more than 10 minutes
const ttyTimeout = time.Minute * 10

func (c *Console) ReadLine(ctx context.Context) string {
	// Wait a few ms for input
	timeout := time.Millisecond
	if c.IsTTY {
		timeout = ttyTimeout
	}
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	// Read from stdin in background
	go func() {
		c.mu.Lock()
		defer c.mu.Unlock()
		// Scan one line from input or file
		if c.stdin.Scan() {
			c.token <- strings.TrimSpace(c.stdin.Text())
		}
	}()
	var input string
	select {
	case input = <-c.token:
	case <-ctx.Done():
	case <-timer.C:
	}
	return input
}

// PromptYesNo asks yes/no questions using the label.
func (c *Console) PromptYesNo(ctx context.Context, label string, def bool) (bool, error) {
	choices := "Y/n"
	if !def {
		choices = "y/N"
	}
	labelWithChoice := fmt.Sprintf("%s [%s] ", label, choices)
	if viper.GetBool("YES") {
		fmt.Fprintln(os.Stderr, labelWithChoice+"y")
		return true, nil
	}
	if !c.IsTTY || IsAgentMode() {
		return false, errors.New("confirmation required in non-interactive or agent mode; re-run with --yes to confirm.")
	}
	// Any error will be handled as default value
	input, err := c.PromptText(ctx, labelWithChoice)
	if len(input) > 0 {
		if answer := parseYesNo(input); answer != nil {
			return *answer, nil
		}
	}
	return def, err
}

func parseYesNo(s string) *bool {
	s = strings.ToLower(s)
	if s == "y" || s == "yes" {
		return cast.Ptr(true)
	}
	if s == "n" || s == "no" {
		return cast.Ptr(false)
	}
	return nil
}

// PromptText asks for input using the label.
func (c *Console) PromptText(ctx context.Context, label string) (string, error) {
	fmt.Fprint(os.Stderr, label)
	input := c.ReadLine(ctx)
	// Echo to stderr for non-interactive terminals
	if !c.IsTTY {
		fmt.Fprintln(os.Stderr, input)
	}
	if err := ctx.Err(); err != nil {
		return "", errors.New(err)
	}
	return input, nil
}
