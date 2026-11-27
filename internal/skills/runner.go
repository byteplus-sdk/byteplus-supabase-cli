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

package skills

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"time"
)

var errEmptyResult = errors.New("skills install produced no result")

// waitDelay bounds how long Wait may block on the subprocess pipes after the
// process itself has been killed. Without it a hung grandchild that inherited
// those pipes keeps them open forever and Wait never returns — the install
// timeout would fire and still leave the CLI stuck. See Install.
const waitDelay = 5 * time.Second

// CmdResult captures the output of a skill install invocation.
type CmdResult struct {
	Stdout bytes.Buffer
	Stderr bytes.Buffer
	Err    error
}

func (r *CmdResult) combined() string { return r.Stdout.String() + r.Stderr.String() }

func bundledSkillArgs() []string {
	return []string{
		"--yes", "--registry=" + registry,
		"@byteplus-supabase/cli@latest", "install",
		"--force",
	}
}

// bundledSkillRunner refreshes the CLI package and installs its bundled Skill.
type bundledSkillRunner struct{}

func (bundledSkillRunner) Install(ctx context.Context, spec InstallSpec, _ bool) *CmdResult {
	r := &CmdResult{}
	npx, err := exec.LookPath("npx")
	if err != nil {
		r.Err = fmt.Errorf("npx not found in PATH (install Node.js to manage bundled Skills): %w", err)
		return r
	}

	ctx, cancel := context.WithTimeout(ctx, installTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, npx, bundledSkillArgs()...)
	cmd.Env = append(os.Environ(), "npm_config_registry="+registry)

	// npx execs npm/node: killing the direct child alone
	// orphans the rest, and they keep the output pipes open. Run the whole tree
	// in its own process group so the timeout can take all of it down, and cap
	// how long Wait will hold on regardless.
	setProcessGroup(cmd)
	cmd.Cancel = func() error { return killProcessGroup(cmd) }
	cmd.WaitDelay = waitDelay

	// Tee rather than buffer: this install downloads two packages over the
	// network and can legitimately take a minute. With the output captured and
	// nothing echoed, that minute is indistinguishable from a freeze — which is
	// exactly how the interactive-prompt hang above was experienced.
	cmd.Stdout = tee(&r.Stdout, spec.Progress)
	cmd.Stderr = tee(&r.Stderr, spec.Progress)

	r.Err = cmd.Run()
	if ctx.Err() == context.DeadlineExceeded {
		r.Err = fmt.Errorf("skills install timed out after %s", installTimeout)
		return r
	}
	return r
}

// tee writes to buf, and additionally to progress when the caller supplied one.
func tee(buf *bytes.Buffer, progress io.Writer) io.Writer {
	if progress == nil {
		return buf
	}
	return io.MultiWriter(buf, progress)
}

// combinedTail returns the trailing portion of combined output, for embedding in
// error envelopes without dumping a full npm log.
func combinedTail(r *CmdResult) string {
	if r == nil {
		return ""
	}
	const maxLen = 1000
	out := strings.TrimSpace(r.combined())
	runes := []rune(out)
	if len(runes) <= maxLen {
		return out
	}
	return string(runes[len(runes)-maxLen:])
}
