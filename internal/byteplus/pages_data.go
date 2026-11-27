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
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/cenkalti/backoff/v4"
	"github.com/go-errors/errors"
)

// pagesDataPlanePath is the branch-scoped Pages data plane. It is addressed
// through the branch gateway (the same base URL and Service Role Key pg-meta
// uses), not through the ByteAIDAP control plane.
const pagesDataPlanePath = "pages/v1"

const (
	pagesUploadTimeout = 10 * time.Minute
	pagesDeployTimeout = 2 * time.Minute

	// pagesReadyTimeout bounds how long CreatePagesDeploy waits for a freshly
	// created project to leave its provisioning state before giving up with a
	// typed busy error. pagesReadyPollInterval is the short-poll cadence.
	pagesReadyTimeout      = 2 * time.Minute
	pagesReadyPollInterval = 2 * time.Second
)

// Pages project statuses that gate a deployment. A freshly created project is
// briefly not deployable while the backend provisions it, so the deploy step
// waits for a status in pagesDeployableStatuses before starting.
const (
	pagesStatusDeploySuccess = "deploysuccess"
	pagesStatusDeployFail    = "deployfail"
	pagesStatusDeployFailed  = "deployfailed"
	pagesStatusDelete        = "delete"
	pagesStatusDeleted       = "deleted"
	pagesStatusCancel        = "cancel"
	pagesStatusCanceled      = "canceled"
	pagesStatusCancelled     = "cancelled"
)

// pagesResourceBusyError reports that a Pages project stayed in a transition
// state past the readiness wait. It is a typed error rather than a generic
// gateway failure so callers can render it as an actionable timeout instead of
// an opaque upstream code.
type pagesResourceBusyError struct {
	PagesProjectID string
	Status         string
	Timeout        time.Duration
}

func (e *pagesResourceBusyError) Error() string {
	return fmt.Sprintf(
		"Pages project %s is still %q after waiting %s; retry once provisioning completes",
		e.PagesProjectID, e.Status, e.Timeout,
	)
}

// IsPagesResourceBusy reports whether err means a Pages project stayed busy
// (in a transition state) for the whole readiness wait.
func IsPagesResourceBusy(err error) bool {
	var busy *pagesResourceBusyError
	return errors.As(err, &busy)
}

// pagesProjectDeployability classifies a Pages project status into the three
// outcomes the deploy step cares about: deployable, still transitioning, or
// permanently unavailable.
type pagesProjectDeployability int

const (
	pagesProjectTransitioning pagesProjectDeployability = iota
	pagesProjectDeployable
	pagesProjectUnavailable
)

func classifyPagesProjectStatus(status string) pagesProjectDeployability {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case pagesStatusDeploySuccess, pagesStatusDeployFail, pagesStatusDeployFailed:
		return pagesProjectDeployable
	case pagesStatusDelete, pagesStatusDeleted,
		pagesStatusCancel, pagesStatusCanceled, pagesStatusCancelled:
		return pagesProjectUnavailable
	default:
		// "Deploy", "Creating", "Deploying", "变配中" and any status the backend
		// adds later are treated as transitional: waiting is always safe, while
		// assuming readiness on an unknown value is not.
		return pagesProjectTransitioning
	}
}

// isPagesProjectNotFound reports whether the gateway answered that the Pages
// project does not exist.
func isPagesProjectNotFound(err error) bool {
	if err == nil {
		return false
	}
	var se *StatusError
	if errors.As(err, &se) && se.StatusCode == http.StatusNotFound {
		return true
	}
	details := BytePlusErrorDetailsFromErr(err)
	if strings.EqualFold(details.ErrorCode, "ResourceNotFound") {
		return true
	}
	return strings.Contains(strings.ToLower(err.Error()), "resourcenotfound")
}

// PagesDataClient calls the branch-scoped Pages data plane. Uploading source,
// creating a project, creating deployments, and listing deployments only exist
// there; the control plane exposes the account-level project and binding
// Actions instead.
type PagesDataClient struct {
	access PgMetaAccess
}

func NewPagesDataClient(access PgMetaAccess) (*PagesDataClient, error) {
	if strings.TrimSpace(access.BaseURL) == "" {
		return nil, errors.New("missing branch data-plane base URL")
	}
	if strings.TrimSpace(access.ServiceRoleKey) == "" {
		return nil, errors.New("missing branch service role API key")
	}
	return &PagesDataClient{access: access}, nil
}

// NewPagesDataClientForBranch resolves the branch endpoint and Service Role Key
// and returns a client scoped to it.
func (c *Client) NewPagesDataClientForBranch(ctx context.Context, workspaceID, branchID string) (*PagesDataClient, error) {
	access, err := c.ResolvePgMetaAccess(ctx, workspaceID, branchID)
	if err != nil {
		return nil, err
	}
	return NewPagesDataClient(access)
}

// PagesUpload is the result of staging a source archive.
type PagesUpload struct {
	ResourceID string
	Size       int64
}

func (c *PagesDataClient) request(ctx context.Context, method, route string, payload interface{}, timeout time.Duration) ([]byte, error) {
	var body io.Reader
	if payload != nil {
		data, err := json.Marshal(payload)
		if err != nil {
			return nil, errors.Errorf("failed to encode Pages request: %w", err)
		}
		body = bytes.NewReader(data)
	}
	return c.access.DoRequest(ctx, method, pagesDataPlanePath+"/"+strings.TrimLeft(route, "/"), body, WithTimeout(timeout))
}

// UploadSource stages a source archive. The data plane hands back a pre-signed
// TOS URL, so the archive itself never passes through the branch gateway.
func (c *PagesDataClient) UploadSource(ctx context.Context, fileName string, archive []byte) (PagesUpload, error) {
	data, err := c.request(ctx, http.MethodPost, "resources", map[string]string{
		"FileName": fileName,
	}, DefaultTimeout)
	if err != nil {
		return PagesUpload{}, errors.Errorf("failed to create Pages resource upload: %w", err)
	}
	var staged struct {
		ResourceID string `json:"ProjectDeployResourceId"`
		UploadURL  string `json:"TosUploadUrl"`
	}
	if err := decodePagesDataJSON(data, &staged); err != nil {
		return PagesUpload{}, errors.Errorf("failed to decode Pages upload response: %w", err)
	}
	if strings.TrimSpace(staged.ResourceID) == "" || strings.TrimSpace(staged.UploadURL) == "" {
		return PagesUpload{}, errors.New("Pages upload response did not include a resource id and upload URL")
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPut, staged.UploadURL, bytes.NewReader(archive))
	if err != nil {
		return PagesUpload{}, errors.Errorf("failed to build Pages archive upload: %w", err)
	}
	req.ContentLength = int64(len(archive))
	req.Header.Set("Content-Type", "application/octet-stream")
	resp, err := (&http.Client{Timeout: pagesUploadTimeout}).Do(req)
	if err != nil {
		return PagesUpload{}, errors.Errorf("failed to upload Pages archive: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		message, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
		return PagesUpload{}, errors.Errorf("Pages archive upload returned status %d: %s", resp.StatusCode, strings.TrimSpace(string(message)))
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	return PagesUpload{ResourceID: staged.ResourceID, Size: int64(len(archive))}, nil
}

// CreatePagesProject creates a Pages project from an uploaded resource. Name is
// required and must contain only lowercase letters, numbers, and hyphens.
func (c *PagesDataClient) CreatePagesProject(ctx context.Context, params CreatePagesProjectParams) (PagesProject, error) {
	body := map[string]interface{}{"Name": params.Name}
	if params.Scope != "" {
		body["Scope"] = params.Scope
	}
	if params.ResourceID != "" {
		body["ProjectDeployResourceId"] = params.ResourceID
	}
	if params.NoDeploy {
		body["NoDeploy"] = true
	}
	if param := pagesProjectParam(params.Config); len(param) > 0 {
		body["ProjectParam"] = param
	}
	data, err := c.request(ctx, http.MethodPost, "projects", body, pagesDeployTimeout)
	if err != nil {
		return PagesProject{}, errors.Errorf("failed to create Pages project: %w", err)
	}
	var created struct {
		ProjectID      string `json:"ProjectID"`
		PagesProjectID string `json:"PagesProjectId"`
		Name           string `json:"Name"`
		Status         string `json:"Status"`
	}
	if err := decodePagesDataJSON(data, &created); err != nil {
		return PagesProject{}, errors.Errorf("failed to decode Pages project response: %w", err)
	}
	projectID := strings.TrimSpace(created.ProjectID)
	if projectID == "" {
		projectID = strings.TrimSpace(created.PagesProjectID)
	}
	if projectID == "" {
		return PagesProject{}, errors.New("Pages project response did not include a project id")
	}
	return PagesProject{
		PagesProjectID: projectID, PagesProjectName: created.Name, Status: created.Status,
	}, nil
}

// CreatePagesDeploy starts one deployment run for an uploaded resource. It is
// fire-and-return: poll ListPagesDeploys for the terminal status. Callers must
// wait for a newly created project with WaitForPagesProjectReady first.
func (c *PagesDataClient) CreatePagesDeploy(ctx context.Context, pagesProjectID, resourceID string) (PagesDeploy, error) {
	route := "projects/" + url.PathEscape(pagesProjectID) + "/deploys"
	payload := map[string]string{
		"PagesProjectId": pagesProjectID, "ProjectDeployResourceId": resourceID,
	}
	var deploy PagesDeploy
	start := func() error {
		data, err := c.request(ctx, http.MethodPost, route, payload, pagesDeployTimeout)
		if err != nil {
			if isPagesResourceChanging(err) {
				return err
			}
			return backoff.Permanent(errors.Errorf("failed to create Pages deployment: %w", err))
		}
		if err := decodePagesDataJSON(data, &deploy); err != nil {
			return backoff.Permanent(errors.Errorf("failed to decode Pages deployment response: %w", err))
		}
		return nil
	}
	policy := backoff.WithContext(backoff.WithMaxRetries(
		backoff.NewConstantBackOff(pagesTransitionRetryInterval),
		pagesTransitionMaxRetries,
	), ctx)
	if err := backoff.Retry(start, policy); err != nil {
		return PagesDeploy{}, err
	}
	if strings.TrimSpace(deploy.DeployID) == "" {
		return PagesDeploy{}, errors.New("Pages deployment response did not include a deploy id")
	}
	if deploy.PagesProjectID == "" {
		deploy.PagesProjectID = pagesProjectID
	}
	if deploy.ResourceID == "" {
		deploy.ResourceID = resourceID
	}
	return deploy, nil
}

// WaitForPagesProjectReady short-polls the branch binding until the project is
// deployable, then gives up with a typed busy error. A project reported as
// deleted or cancelled fails immediately because waiting cannot change it, and
// a missing project surfaces ResourceNotFound as-is.
func (c *PagesDataClient) WaitForPagesProjectReady(ctx context.Context, pagesProjectID string) error {
	waitCtx, cancel := context.WithTimeout(ctx, pagesReadyTimeout)
	defer cancel()
	var lastStatus string
	for {
		deployment, err := c.DescribePagesDeployment(waitCtx)
		if err != nil {
			if isPagesProjectNotFound(err) {
				return errors.Errorf("Pages project %s was not found: %w", pagesProjectID, err)
			}
			return errors.Errorf("failed to check Pages project readiness: %w", err)
		}
		status := strings.TrimSpace(deployment.PagesProject.Status)
		if status != "" {
			lastStatus = status
		}
		switch classifyPagesProjectStatus(status) {
		case pagesProjectDeployable:
			return nil
		case pagesProjectUnavailable:
			return errors.Errorf("Pages project %s is %q and cannot be deployed", pagesProjectID, status)
		}
		if err := waitForPagesReadyPoll(waitCtx, pagesReadyPollInterval); err != nil {
			return &pagesResourceBusyError{
				PagesProjectID: pagesProjectID,
				Status:         lastStatus,
				Timeout:        pagesReadyTimeout,
			}
		}
	}
}

func waitForPagesReadyPoll(ctx context.Context, interval time.Duration) error {
	timer := time.NewTimer(interval)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

// ListPagesDeploys lists the deployment runs of one Pages project.
func (c *PagesDataClient) ListPagesDeploys(ctx context.Context, pagesProjectID string, limit, offset int) (PagesDeployList, error) {
	route := "projects/" + url.PathEscape(pagesProjectID) + "/deploys"
	payload := map[string]interface{}{"PagesProjectId": pagesProjectID}
	if limit > 0 {
		payload["PageNumber"] = pagesPageNumber(limit, offset)
		payload["PageSize"] = limit
	}
	data, err := c.request(ctx, http.MethodGet, route, payload, DefaultTimeout)
	if err != nil {
		return PagesDeployList{}, errors.Errorf("failed to list Pages deployments: %w", err)
	}
	var result struct {
		Total   int           `json:"Total"`
		Deploys []PagesDeploy `json:"Deploys"`
	}
	if err := decodePagesDataJSON(data, &result); err != nil {
		return PagesDeployList{}, errors.Errorf("failed to decode Pages deployments response: %w", err)
	}
	list := PagesDeployList{Total: result.Total, Deploys: result.Deploys}
	for i := range list.Deploys {
		if list.Deploys[i].PagesProjectID == "" {
			list.Deploys[i].PagesProjectID = pagesProjectID
		}
	}
	return list, nil
}

// DescribePagesDeployment returns the project bound to this branch. The data
// plane is branch-scoped by its base URL and Service Role Key, so the binding
// lookup needs no workspace or branch parameters.
func (c *PagesDataClient) DescribePagesDeployment(ctx context.Context) (PagesDeployment, error) {
	data, err := c.request(ctx, http.MethodGet, "binding", nil, DefaultTimeout)
	if err != nil {
		return PagesDeployment{}, errors.Errorf("failed to describe the Pages binding: %w", err)
	}
	var result struct {
		Binding      pagesBindingResult `json:"Binding"`
		PagesProject pagesProjectResult `json:"PagesProject"`
	}
	if err := decodePagesDataJSON(data, &result); err != nil {
		return PagesDeployment{}, errors.Errorf("failed to decode the Pages binding response: %w", err)
	}
	return PagesDeployment{
		Binding:      result.Binding.binding(),
		PagesProject: result.PagesProject.project(),
	}, nil
}

type CreatePagesProjectParams struct {
	Name       string
	Scope      string
	ResourceID string
	NoDeploy   bool
	Config     PagesProjectConfig
}

func pagesProjectParam(config PagesProjectConfig) map[string]string {
	param := map[string]string{}
	set := func(key string, value *string) {
		if value != nil && strings.TrimSpace(*value) != "" {
			param[key] = strings.TrimSpace(*value)
		}
	}
	set("Framework", config.Framework)
	set("RootDir", config.RootDir)
	set("OutputDir", config.OutputDir)
	set("BuildCmd", config.BuildCmd)
	set("InstallCmd", config.InstallCmd)
	set("NodejsVersion", config.NodejsVersion)
	return param
}

// decodePagesDataJSON accepts both the plain JSON body and the base64-wrapped
// JSON some gateway routes return.
func decodePagesDataJSON(data []byte, target interface{}) error {
	var value interface{}
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	if encoded, ok := value.(string); ok {
		decoded, err := base64.StdEncoding.DecodeString(encoded)
		if err != nil {
			decoded, err = base64.RawStdEncoding.DecodeString(encoded)
		}
		if err == nil {
			data = decoded
		}
	}
	return json.Unmarshal(data, target)
}
