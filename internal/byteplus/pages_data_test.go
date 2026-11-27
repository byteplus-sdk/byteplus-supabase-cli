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
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newPagesDataTestClient(t *testing.T, handler http.Handler) *PagesDataClient {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	client, err := NewPagesDataClient(PgMetaAccess{
		BranchID: "branch-1", BaseURL: srv.URL, ServiceRoleKey: "service-role-key",
	})
	require.NoError(t, err)
	return client
}

func TestPagesDataClientUsesBranchScopedRoutes(t *testing.T) {
	type call struct {
		method string
		path   string
		apiKey string
		body   map[string]interface{}
	}
	var calls []call
	client := newPagesDataTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		record := call{method: r.Method, path: r.URL.Path, apiKey: r.Header.Get("apikey")}
		if r.Body != nil {
			_ = json.NewDecoder(r.Body).Decode(&record.body)
		}
		calls = append(calls, record)
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.URL.Path == "/pages/v1/binding":
			_, _ = w.Write([]byte(`{"Binding":{"WorkspaceId":"ws-1","BranchId":"branch-1","PagesProjectId":"proj-1","EnvVarNames":["SUPABASE_URL"],"FrameworkPrefix":"NEXT_PUBLIC_"},"PagesProject":{"PagesProjectId":"proj-1","PagesProjectName":"site","Status":"DeploySuccess","LatestDeploy":"deploy-1"}}`))
		case r.URL.Path == "/pages/v1/projects":
			_, _ = w.Write([]byte(`{"ProjectID":"proj-new","Name":"site","Status":"Creating"}`))
		case strings.HasSuffix(r.URL.Path, "/deploys") && r.Method == http.MethodPost:
			_, _ = w.Write([]byte(`{"DeployId":"deploy-2","PagesProjectId":"proj-1","Status":"Deploying"}`))
		case strings.HasSuffix(r.URL.Path, "/deploys"):
			_, _ = w.Write([]byte(`{"Total":1,"Deploys":[{"DeployId":"deploy-1","Status":"DeploySuccess","PreviewDomain":"site.example.com"}]}`))
		case r.URL.Path == "/pages/v1/resources":
			_, _ = w.Write([]byte(`{"ProjectDeployResourceId":"res-1","TosUploadUrl":"http://` + r.Host + `/tos/res-1"}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	ctx := context.Background()

	deployment, err := client.DescribePagesDeployment(ctx)
	require.NoError(t, err)
	assert.Equal(t, "proj-1", deployment.PagesProject.PagesProjectID)
	assert.Equal(t, "site", deployment.PagesProject.PagesProjectName)
	assert.Equal(t, []string{"SUPABASE_URL"}, deployment.Binding.EnvVarNames)

	project, err := client.CreatePagesProject(ctx, CreatePagesProjectParams{
		Name: "site", Scope: "overseas", ResourceID: "res-1",
		Config: PagesProjectConfig{Framework: strPtr("vite"), OutputDir: strPtr("dist")},
	})
	require.NoError(t, err)
	assert.Equal(t, "proj-new", project.PagesProjectID)

	require.NoError(t, client.WaitForPagesProjectReady(ctx, "proj-1"))
	deploy, err := client.CreatePagesDeploy(ctx, "proj-1", "res-1")
	require.NoError(t, err)
	assert.Equal(t, "deploy-2", deploy.DeployID)

	list, err := client.ListPagesDeploys(ctx, "proj-1", 20, 0)
	require.NoError(t, err)
	require.Len(t, list.Deploys, 1)
	assert.Equal(t, "deploy-1", list.Deploys[0].DeployID)
	assert.Equal(t, "proj-1", list.Deploys[0].PagesProjectID)

	// DescribePagesDeployment, CreatePagesProject, the explicit CLI readiness
	// wait, the deploy itself, then ListPagesDeploys.
	require.Len(t, calls, 5)
	assert.Equal(t, "/pages/v1/binding", calls[0].path)
	assert.Equal(t, "service-role-key", calls[0].apiKey)
	assert.Equal(t, "/pages/v1/projects", calls[1].path)
	assert.Equal(t, "site", calls[1].body["Name"])
	assert.Equal(t, "overseas", calls[1].body["Scope"])
	assert.Equal(t, "res-1", calls[1].body["ProjectDeployResourceId"])
	assert.Equal(t, map[string]interface{}{"Framework": "vite", "OutputDir": "dist"}, calls[1].body["ProjectParam"])
	// The CLI waits for a settled project status before CreatePagesDeploy.
	assert.Equal(t, "/pages/v1/binding", calls[2].path)
	assert.Equal(t, http.MethodGet, calls[2].method)
	assert.Equal(t, "/pages/v1/projects/proj-1/deploys", calls[3].path)
	assert.Equal(t, "res-1", calls[3].body["ProjectDeployResourceId"])
	assert.Equal(t, http.MethodGet, calls[4].method)
	assert.Equal(t, float64(1), calls[4].body["PageNumber"])
	assert.Equal(t, float64(20), calls[4].body["PageSize"])
}

func TestPagesDataClientUploadStagesThenPutsToPresignedURL(t *testing.T) {
	var putPath string
	var putBody string
	client := newPagesDataTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPut {
			putPath = r.URL.Path
			body, _ := io.ReadAll(r.Body)
			putBody = string(body)
			w.WriteHeader(http.StatusOK)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ProjectDeployResourceId":"res-9","TosUploadUrl":"http://` + r.Host + `/tos/res-9"}`))
	}))

	upload, err := client.UploadSource(context.Background(), "web.zip", []byte("zip-bytes"))
	require.NoError(t, err)
	assert.Equal(t, "res-9", upload.ResourceID)
	assert.Equal(t, int64(len("zip-bytes")), upload.Size)
	assert.Equal(t, "/tos/res-9", putPath)
	assert.Equal(t, "zip-bytes", putBody)
}

func TestPagesDataClientRejectsMissingCredentials(t *testing.T) {
	_, err := NewPagesDataClient(PgMetaAccess{BaseURL: "https://example.com"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "service role")

	_, err = NewPagesDataClient(PgMetaAccess{ServiceRoleKey: "key"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "base URL")
}

func TestPagesDataClientSurfacesGatewayStatus(t *testing.T) {
	client := newPagesDataTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"code":40002,"message":"The specified parameter Name is not valid."}`))
	}))

	_, err := client.CreatePagesProject(context.Background(), CreatePagesProjectParams{Name: "site"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "40002")
}

func TestCreatePagesDeployDoesNotWaitImplicitly(t *testing.T) {
	var paths []string
	client := newPagesDataTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.URL.Path)
		require.Equal(t, "/pages/v1/projects/proj-1/deploys", r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"DeployId":"deploy-1","PagesProjectId":"proj-1","Status":"Deploying"}`))
	}))

	deploy, err := client.CreatePagesDeploy(context.Background(), "proj-1", "res-1")

	require.NoError(t, err)
	assert.Equal(t, "deploy-1", deploy.DeployID)
	assert.Equal(t, []string{"/pages/v1/projects/proj-1/deploys"}, paths)
}

func strPtr(value string) *string { return &value }

func TestClassifyPagesProjectStatus(t *testing.T) {
	for _, status := range []string{"DeploySuccess", "deployfail", "DeployFailed"} {
		assert.Equal(t, pagesProjectDeployable, classifyPagesProjectStatus(status), status)
	}
	for _, status := range []string{"Deploy", "Creating", "Deploying", "变配中", "", "SomeNewState"} {
		assert.Equal(t, pagesProjectTransitioning, classifyPagesProjectStatus(status), status)
	}
	for _, status := range []string{"Delete", "Deleted", "Cancel", "Canceled", "Cancelled"} {
		assert.Equal(t, pagesProjectUnavailable, classifyPagesProjectStatus(status), status)
	}
}

func TestWaitForPagesProjectReadyReturnsWhenDeployable(t *testing.T) {
	var calls int
	client := newPagesDataTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"PagesProject":{"PagesProjectId":"proj-1","Status":"DeploySuccess"}}`))
	}))

	require.NoError(t, client.WaitForPagesProjectReady(context.Background(), "proj-1"))
	assert.Equal(t, 1, calls)
}

func TestWaitForPagesProjectReadyFailsFastWhenUnavailable(t *testing.T) {
	client := newPagesDataTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"PagesProject":{"PagesProjectId":"proj-1","Status":"Deleted"}}`))
	}))

	err := client.WaitForPagesProjectReady(context.Background(), "proj-1")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "Deleted")
	assert.Contains(t, err.Error(), "cannot be deployed")
}

func TestWaitForPagesProjectReadyReportsNotFound(t *testing.T) {
	client := newPagesDataTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"code":"ResourceNotFound","message":"project not found"}`))
	}))

	err := client.WaitForPagesProjectReady(context.Background(), "proj-1")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "was not found")
}

func TestWaitForPagesProjectReadyTimesOutAsBusy(t *testing.T) {
	client := newPagesDataTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"PagesProject":{"PagesProjectId":"proj-1","Status":"Creating"}}`))
	}))

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()

	err := client.WaitForPagesProjectReady(ctx, "proj-1")
	require.Error(t, err)
	assert.True(t, IsPagesResourceBusy(err))
	assert.Contains(t, err.Error(), "Creating")
}
