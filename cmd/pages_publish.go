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
	"context"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/pages"
	"github.com/go-errors/errors"
)

type pagesPublishResult struct {
	ResourceID    string
	DeployID      string
	Status        string
	PreviewDomain string
}

type pagesPublishRequest struct {
	Archive       []byte
	FileName      string
	Name          string
	Scope         string
	Config        pages.DeploymentConfig
	ConfigChanged bool
}

type pagesPublishOptions struct {
	Wait         bool
	WaitTimeout  time.Duration
	PollInterval time.Duration
	Progress     *pagesPublishProgress
}

const pagesPublishProgressInterval = 15 * time.Second

type pagesPublishProgress struct {
	writer         io.Writer
	now            func() time.Time
	repeatInterval time.Duration
	waitPhase      string
	waitStartedAt  time.Time
	lastWaitState  string
	lastWaitReport time.Time
}

func newPagesPublishProgress(writer io.Writer) *pagesPublishProgress {
	return &pagesPublishProgress{
		writer:         writer,
		now:            time.Now,
		repeatInterval: pagesPublishProgressInterval,
	}
}

func (p *pagesPublishProgress) step(name, detail string) {
	if p == nil || p.writer == nil {
		return
	}
	if strings.TrimSpace(detail) == "" {
		fmt.Fprintf(p.writer, "[pages] %s\n", name)
		return
	}
	fmt.Fprintf(p.writer, "[pages] %s: %s\n", name, detail)
}

func (p *pagesPublishProgress) beginWait(phase, detail string) {
	if p == nil {
		return
	}
	p.waitPhase = phase
	p.waitStartedAt = p.now()
	p.lastWaitState = ""
	p.lastWaitReport = time.Time{}
	p.step(phase, detail)
}

func (p *pagesPublishProgress) reportWait(state string) {
	if p == nil || p.writer == nil || p.waitPhase == "" {
		return
	}
	now := p.now()
	state = strings.TrimSpace(state)
	if state == "" {
		state = "not available yet"
	}
	if state == p.lastWaitState && !p.lastWaitReport.IsZero() && now.Sub(p.lastWaitReport) < p.repeatInterval {
		return
	}
	elapsed := now.Sub(p.waitStartedAt).Truncate(time.Second)
	if elapsed < 0 {
		elapsed = 0
	}
	fmt.Fprintf(p.writer, "[pages] %s: status=%s, elapsed=%s\n", p.waitPhase, state, elapsed)
	p.lastWaitState = state
	p.lastWaitReport = now
}

func (p *pagesPublishProgress) failed(result pagesPublishResult) {
	details := make([]string, 0, 3)
	if result.ResourceID != "" {
		details = append(details, "resource_id="+result.ResourceID)
	}
	if result.DeployID != "" {
		details = append(details, "deploy_id="+result.DeployID)
	}
	if result.Status != "" {
		details = append(details, "last_status="+result.Status)
	}
	if len(details) == 0 {
		details = append(details, "no recovery IDs available")
	}
	p.step("Failed", strings.Join(details, ", "))
}

func publishPages(
	ctx context.Context,
	resolved resolvedPagesTarget,
	request pagesPublishRequest,
	options pagesPublishOptions,
) (pagesPublishResult, error) {
	binding, err := resolved.data.DescribePagesDeployment(ctx)
	if err != nil {
		return pagesPublishResult{}, errors.Errorf("failed to inspect the existing Pages binding: %w", err)
	}
	projectID := strings.TrimSpace(binding.PagesProject.PagesProjectID)

	options.Progress.step("Uploading", "source archive")
	upload, err := resolved.data.UploadSource(ctx, request.FileName, request.Archive)
	result := pagesPublishResult{ResourceID: upload.ResourceID}
	if err != nil {
		return result, err
	}

	if projectID == "" {
		if request.Name == "" {
			return result, errors.Errorf(
				"uploaded Pages resource %s but no Pages project is bound to this branch; re-run with --name to create one, or run `pages bind` first",
				upload.ResourceID,
			)
		}
		options.Progress.step("Creating Pages project", "name="+request.Name+", resource_id="+upload.ResourceID)
		project, err := resolved.data.CreatePagesProject(ctx, byteplus.CreatePagesProjectParams{
			Name: request.Name, Scope: request.Scope, ResourceID: upload.ResourceID,
			Config: pagesProjectConfig(request.Config),
		})
		if err != nil {
			return result, errors.Errorf("uploaded Pages resource %s but failed to create the Pages project: %w", upload.ResourceID, err)
		}
		projectID = project.PagesProjectID
		options.Progress.step("Binding Pages project", "pages_project_id="+projectID)
		if err := resolved.client.BindPagesProject(ctx, byteplus.BindPagesProjectParams{
			WorkspaceID: resolved.target.WorkspaceID, BranchID: resolved.target.BranchID,
			PagesProjectID: projectID,
		}); err != nil {
			return result, errors.Errorf("created Pages project %s but failed to bind it to the branch: %w", projectID, err)
		}
	} else {
		options.Progress.step("Reusing Pages project", "pages_project_id="+projectID)
		if request.ConfigChanged {
			options.Progress.step("Applying configuration", "syncing Supabase environment variables")
			if err := resolved.client.SyncPagesDeployEnvVars(ctx, resolved.target.WorkspaceID, resolved.target.BranchID, projectID); err != nil {
				return result, errors.Errorf("uploaded Pages resource %s but failed to sync its environment variables: %w", upload.ResourceID, err)
			}
		}
	}

	options.Progress.beginWait("Waiting for Pages project", "pages_project_id="+projectID)
	if err := resolved.data.WaitForPagesProjectReady(ctx, projectID); err != nil {
		return result, errors.Errorf("Pages project %s is not ready for deployment: %w", projectID, err)
	}
	options.Progress.reportWait("deployable")
	options.Progress.step("Starting deployment", "pages_project_id="+projectID+", resource_id="+upload.ResourceID)
	deploy, err := resolved.data.CreatePagesDeploy(ctx, projectID, upload.ResourceID)
	result.DeployID = deploy.DeployID
	if err != nil {
		return result, errors.Errorf("uploaded Pages resource %s but failed to start a deployment: %w", upload.ResourceID, err)
	}
	if !options.Wait {
		options.Progress.step("Complete", "deployment started, resource_id="+upload.ResourceID+", deploy_id="+deploy.DeployID)
		return result, nil
	}
	if options.WaitTimeout <= 0 || options.PollInterval <= 0 {
		return result, errors.New("invalid Pages deployment wait timeout or interval")
	}

	waitCtx, cancel := context.WithTimeout(ctx, options.WaitTimeout)
	defer cancel()
	options.Progress.beginWait("Waiting for deployment", "deploy_id="+deploy.DeployID)
	waited, err := waitForPagesDeployment(waitCtx, resolved.data, projectID, deploy.DeployID, options.WaitTimeout, options.PollInterval, options.Progress)
	result.Status = waited.Status
	if err != nil {
		return result, errors.Errorf("started Pages deployment %s with resource %s but failed while waiting for completion: %w", deploy.DeployID, upload.ResourceID, err)
	}
	result.PreviewDomain = strings.TrimSpace(waited.PreviewDomain)
	options.Progress.reportWait("available")
	options.Progress.step("Complete", "resource_id="+upload.ResourceID+", deploy_id="+deploy.DeployID+", status="+result.Status)
	return result, nil
}

func waitForPagesDeployment(
	ctx context.Context,
	client *byteplus.PagesDataClient,
	projectID string,
	deployID string,
	timeout time.Duration,
	interval time.Duration,
	progress *pagesPublishProgress,
) (byteplus.PagesDeploy, error) {
	if timeout <= 0 || interval <= 0 {
		return byteplus.PagesDeploy{}, errors.New("invalid Pages deployment wait timeout or interval")
	}
	waitCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	var lastDeploy byteplus.PagesDeploy
	var lastStatus string
	for {
		deploy, err := findPagesDeploy(waitCtx, client, projectID, deployID)
		if err != nil {
			return lastDeploy, err
		}
		if deploy != nil {
			lastDeploy = *deploy
			lastStatus = strings.TrimSpace(deploy.Status)
			progress.reportWait(lastStatus)
			terminal, successful := pagesDeploymentTerminalStatus(lastStatus)
			if terminal {
				if !successful {
					return lastDeploy, errors.Errorf("deployment reached terminal status %q", lastStatus)
				}
				return lastDeploy, nil
			}
		} else {
			progress.reportWait("")
		}
		if err := waitForPagesPoll(waitCtx, interval); err != nil {
			return lastDeploy, errors.Errorf("timed out after %s, last status %q: %w", timeout, lastStatus, err)
		}
	}
}

func findPagesDeploy(ctx context.Context, client *byteplus.PagesDataClient, projectID, deployID string) (*byteplus.PagesDeploy, error) {
	list, err := client.ListPagesDeploys(ctx, projectID, 100, 0)
	if err != nil {
		return nil, err
	}
	for i := range list.Deploys {
		if list.Deploys[i].DeployID == deployID {
			return &list.Deploys[i], nil
		}
	}
	return nil, nil
}

func pagesDeploymentTerminalStatus(status string) (terminal bool, successful bool) {
	normalized := strings.NewReplacer("_", "", "-", "", " ", "").Replace(strings.ToLower(strings.TrimSpace(status)))
	switch normalized {
	case "deploysuccess", "success", "succeeded":
		return true, true
	case "deployfailed", "failed", "failure", "cancel", "canceled", "cancelled", "delete", "deleted":
		return true, false
	default:
		return false, false
	}
}

func waitForPagesPoll(ctx context.Context, interval time.Duration) error {
	timer := time.NewTimer(interval)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
