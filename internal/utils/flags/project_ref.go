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

package flags

import (
	"bytes"
	"context"
	"fmt"
	"os"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/resources"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/go-errors/errors"
	"github.com/spf13/afero"
	"github.com/spf13/viper"
	"golang.org/x/term"
)

var Target resources.ResourceContext

func ParseProjectRef(ctx context.Context, fsys afero.Fs) error {
	if err := LoadProjectRef(fsys); !errors.Is(err, utils.ErrNotLinked) {
		return err
	}
	// Prompt as the last resort
	if term.IsTerminal(int(os.Stdin.Fd())) {
		return PromptProjectRef(ctx, "Select a project:")
	}
	return errors.New(utils.ErrNotLinked)
}

func PromptProjectRef(ctx context.Context, title string, opts ...tea.ProgramOption) error {
	resp, err := utils.GetSupabase().V1ListAllProjectsWithResponse(ctx)
	if err != nil {
		return errors.Errorf("failed to retrieve projects: %w", err)
	}
	if resp.JSON200 == nil {
		return errors.New("Unexpected error retrieving projects: " + string(resp.Body))
	}
	items := make([]utils.PromptItem, len(*resp.JSON200))
	for i, project := range *resp.JSON200 {
		items[i] = utils.PromptItem{
			Summary: project.Id,
			Details: fmt.Sprintf("name: %s, org: %s, region: %s", project.Name, project.OrganizationSlug, project.Region),
		}
	}
	choice, err := utils.PromptChoice(ctx, title, items, opts...)
	if err != nil {
		return err
	}
	Target.ProjectID = choice.Summary
	fmt.Fprintln(os.Stderr, "Selected project:", Target.ProjectID)
	return nil
}

func LoadProjectRef(fsys afero.Fs) error {
	debuglogger := utils.GetDebugLogger()
	// Flag takes highest precedence
	if len(Target.ProjectID) > 0 {
		fmt.Fprintf(debuglogger, "Loading project ref from flag: %s\n", Target.ProjectID)
		return utils.AssertProjectRefIsValid(Target.ProjectID)
	}
	// Env var takes precedence over ref file
	if Target.ProjectID = viper.GetString("PROJECT_ID"); len(Target.ProjectID) > 0 {
		fmt.Fprintf(debuglogger, "Loading project ref from env var: %s\n", Target.ProjectID)
		return utils.AssertProjectRefIsValid(Target.ProjectID)
	}
	// Load from local file last
	projectRefBytes, err := afero.ReadFile(fsys, utils.ProjectRefPath)
	fmt.Fprintf(debuglogger, "Loading project ref from file: %s\n", utils.ProjectRefPath)
	if errors.Is(err, os.ErrNotExist) {
		return errors.New(utils.ErrNotLinked)
	} else if err != nil {
		return errors.Errorf("failed to load project ref: %w", err)
	}
	Target.ProjectID = string(bytes.TrimSpace(projectRefBytes))
	return utils.AssertProjectRefIsValid(Target.ProjectID)
}
