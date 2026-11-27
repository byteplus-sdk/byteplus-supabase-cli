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
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestResolvePrimaryDatabaseComputeIDUsesDatabasePrimaryCompute(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Query().Get("Action") {
		case "DescribeComputes":
			_, _ = w.Write([]byte(`{"ResponseMetadata":{},"Result":{"Total":3,"Computes":[
				{"WorkspaceId":"ws-1","BranchId":"branch-1","ComputeId":"compute-supabase","ComputeRole":"Primary","ServiceType":"Supabase"},
				{"WorkspaceId":"ws-1","BranchId":"branch-1","ComputeId":"compute-database","ComputeRole":"Primary","ServiceType":"Database"},
				{"WorkspaceId":"ws-1","BranchId":"branch-1","ComputeId":"compute-secondary","ComputeRole":"Secondary","ServiceType":"Database"}
			]}}`))
		default:
			t.Fatalf("unexpected action %q", r.URL.Query().Get("Action"))
		}
	}))
	defer srv.Close()

	branchID, computeID, err := newTestClient(t, srv).ResolvePrimaryDatabaseComputeID(context.Background(), "ws-1", "branch-1")
	require.NoError(t, err)
	assert.Equal(t, "branch-1", branchID)
	assert.Equal(t, "compute-database", computeID)
}

func TestDescribeBranchComputeUsesDescribeComputesAndPreservesSupabaseWorkspaceID(t *testing.T) {
	var requests []map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "DescribeComputes", r.URL.Query().Get("Action"))
		var request map[string]any
		require.NoError(t, json.NewDecoder(r.Body).Decode(&request))
		requests = append(requests, request)

		serviceType, _ := request["ServiceType"].(string)
		computes := `[]`
		if serviceType == ServiceTypeSupabase {
			computes = `[{"WorkspaceId":"supabase-ws-1","BranchId":"branch-1","ComputeId":"compute-1","ComputeName":"primary","ServiceType":"Supabase"}]`
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ResponseMetadata":{},"Result":{"Total":1,"Computes":` + computes + `}}`))
	}))
	defer srv.Close()

	compute, err := newTestClient(t, srv).DescribeBranchCompute(context.Background(), "supabase-ws-1", "branch-1", "compute-1")
	require.NoError(t, err)
	assert.Equal(t, "supabase-ws-1", compute.WorkspaceID)
	assert.Equal(t, "branch-1", compute.BranchID)
	assert.Equal(t, "compute-1", compute.ComputeID)
	require.Len(t, requests, 2)
	assert.Equal(t, ServiceTypeDatabase, requests[0]["ServiceType"])
	assert.Equal(t, ServiceTypeSupabase, requests[1]["ServiceType"])
}

func TestDescribeBranchComputeReturnsScopedNotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "DescribeComputes", r.URL.Query().Get("Action"))
		_, _ = w.Write([]byte(`{"ResponseMetadata":{},"Result":{"Total":0,"Computes":[]}}`))
	}))
	defer srv.Close()

	_, err := newTestClient(t, srv).DescribeBranchCompute(context.Background(), "supabase-ws-1", "branch-1", "missing")
	require.Error(t, err)
	assert.ErrorContains(t, err, "compute missing not found in branch branch-1")
}
