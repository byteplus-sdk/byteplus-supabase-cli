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
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestBundledSkillArgsInstallStandaloneSkill(t *testing.T) {
	args := bundledSkillArgs()
	joined := strings.Join(args, " ")

	if !strings.HasPrefix(joined, "--yes --registry=https://registry.npmjs.org") {
		t.Fatalf("unexpected command shape: %q", joined)
	}
	if len(args) != 5 {
		t.Errorf("standalone Skill installer has unexpected arguments: %q", joined)
	}
	if !strings.Contains(joined, "@byteplus-supabase/cli@latest install --force") {
		t.Errorf("standalone Skill installer must use the bundled package asset: %q", joined)
	}
	if strings.Contains(joined, "agentbuddy") {
		t.Errorf("bundled install must not invoke AgentBuddy: %q", joined)
	}
}

// A grandchild that outlives the killed child keeps the output pipes open, and
// Wait blocks on those pipes. Without the process group and WaitDelay the
// install timeout fires and the CLI still never returns. This reproduces that
// shape with a plain shell: a parent that exits immediately, leaving a child
// holding stdout.
func TestInstallDoesNotBlockOnOrphanedGrandchild(t *testing.T) {
	if _, err := exec.LookPath("sh"); err != nil {
		t.Skip("sh not available")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	var out bytes.Buffer
	cmd := exec.CommandContext(ctx, "sh", "-c", "sh -c 'sleep 120' & exit 0")
	setProcessGroup(cmd)
	cmd.Cancel = func() error { return killProcessGroup(cmd) }
	cmd.WaitDelay = waitDelay
	cmd.Stdout = &out
	cmd.Stderr = &out

	done := make(chan error, 1)
	go func() { done <- cmd.Run() }()

	select {
	case <-done:
		// Returned rather than blocking on the orphan's pipe. That is the point.
	case <-time.After(waitDelay + 15*time.Second):
		t.Fatal("Run blocked on a grandchild holding the output pipes; process group / WaitDelay not applied")
	}
}

// Progress output is echoed live and still captured for the failure detail.
func TestTeeWritesToBothTargets(t *testing.T) {
	var buf, progress bytes.Buffer
	if _, err := tee(&buf, &progress).Write([]byte("downloading")); err != nil {
		t.Fatalf("write: %v", err)
	}
	if buf.String() != "downloading" || progress.String() != "downloading" {
		t.Fatalf("tee lost output: buf=%q progress=%q", buf.String(), progress.String())
	}

	// A nil progress writer (the --json path) must not panic.
	buf.Reset()
	if _, err := tee(&buf, nil).Write([]byte("quiet")); err != nil {
		t.Fatalf("write: %v", err)
	}
	if buf.String() != "quiet" {
		t.Fatalf("tee dropped output with nil progress: %q", buf.String())
	}
}
