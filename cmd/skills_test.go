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
	"strings"
	"testing"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/skills"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
)

// isolateSkillsEnv isolates global state so the help builders see the CLI name.
func isolateSkillsEnv(t *testing.T) {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
}

// TestSkillsHelpDefaults verifies the help text uses the CLI identity.
func TestRefreshSkillsHelpUpstreamDefaults(t *testing.T) {
	isolateSkillsEnv(t)

	skillsCmd := newSkillsCmd(ResolveRuntimeContext())
	skillsInstallCmd := commandByPath(skillsCmd, "install")

	if !strings.Contains(skillsInstallCmd.Long, "@byteplus-supabase/cli@latest install") {
		t.Fatalf("bundled npm install command expected in Long, got %q", skillsInstallCmd.Long)
	}
	if !strings.Contains(skillsInstallCmd.Example, "byteplus-supabase-cli skills install") {
		t.Fatalf("upstream CLI name expected in Example, got %q", skillsInstallCmd.Example)
	}
}

func TestSkillsStatusHonorsGlobalJSONOutput(t *testing.T) {
	isolateSkillsEnv(t)
	utils.OutputFormat.Value = utils.OutputJson
	t.Cleanup(func() { utils.OutputFormat.Value = utils.OutputPretty })
	utils.Version = "1.2.3"
	t.Cleanup(func() { utils.Version = "" })

	requireNoError(t, skills.WriteState(skills.State{
		Skill:     "byteplus-supabase",
		Source:    "npm-bundled",
		Version:   "1.2.3",
		UpdatedAt: "2026-08-02T00:00:00Z",
	}))

	var stdout, stderr bytes.Buffer
	requireNoError(t, runSkillsStatus(skillsStructuredOutput(), &stdout, &stderr))
	if stderr.Len() != 0 {
		t.Fatalf("structured status should not write stderr, got %q", stderr.String())
	}
	var payload map[string]any
	requireNoError(t, json.Unmarshal(stdout.Bytes(), &payload))
	if payload["installed"] != true || payload["in_sync"] != true {
		t.Fatalf("unexpected status payload: %+v", payload)
	}
}

func requireNoError(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
