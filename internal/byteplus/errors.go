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
	"net/http"
	"strconv"
	"strings"

	"github.com/byteplus-sdk/byteplus-go-sdk-v2/byteplus/bytepluserr"
	"github.com/go-errors/errors"
)

// requestIDHeaders are the response headers, in priority order, that may carry
// the data-plane (branch gateway / pg-meta) request id. X-Tt-Logid is the
// ByteDance infra trace id; the others are set by Kong / PostgREST sitting in
// front of pg-meta.
var requestIDHeaders = []string{"X-Tt-Logid", "X-Request-Id", "X-Kong-Request-Id"}

// requestIDFromHeader returns the first non-empty request-id header, or "".
func requestIDFromHeader(h http.Header) string {
	for _, name := range requestIDHeaders {
		if v := h.Get(name); v != "" {
			return v
		}
	}
	return ""
}

// RequestIDFromErr extracts the BytePlus request id from an error returned by
// any Client method, or "" when none is available.
func RequestIDFromErr(err error) string {
	return BytePlusErrorDetailsFromErr(err).RequestID
}

// ErrorDetails is safe-to-print diagnostic metadata for BytePlus API errors.
// It intentionally excludes request payloads, endpoints, credentials, tokens, and
// response bodies because those may contain sensitive information.
type ErrorDetails struct {
	RequestID  string
	StatusCode string
	ErrorCode  string
	Message    string
}

// IsPermissionDenied reports whether err is the BytePlus gateway refusing a
// call for lack of resource permission (HTTP 403).
//
// This is routine when enumerating: DescribeProjects returns every project a
// user can see, but DescribeWorkspaces is authorized per project, so a caller
// with access to one project still gets a 403 on the others. Callers that
// enumerate skip those; callers that named a project report the error.
func IsPermissionDenied(err error) bool {
	if err == nil {
		return false
	}
	var se *StatusError
	if errors.As(err, &se) && se.StatusCode == http.StatusForbidden {
		return true
	}
	var official bytepluserr.RequestFailure
	if errors.As(err, &official) {
		return official.StatusCode() == http.StatusForbidden
	}
	return false
}

// Empty reports whether no diagnostic metadata was found in the error chain.
func (d ErrorDetails) Empty() bool {
	return d.RequestID == "" && d.StatusCode == "" && d.ErrorCode == "" && d.Message == ""
}

// BytePlusErrorDetailsFromErr extracts printable diagnostic metadata from
// ByteAIDAP OpenAPI SDK errors and data-plane (pg-meta) HTTP errors.
func BytePlusErrorDetailsFromErr(err error) ErrorDetails {
	if err == nil {
		return ErrorDetails{}
	}
	var details ErrorDetails
	var official bytepluserr.RequestFailure
	if errors.As(err, &official) {
		details.RequestID = official.RequestID()
		if official.StatusCode() != 0 {
			details.StatusCode = strconv.Itoa(official.StatusCode())
		}
		details.ErrorCode = official.Code()
		details.Message = sanitizeGatewayMessage(official.Message())
		return details
	}
	var se *StatusError
	if errors.As(err, &se) {
		details.RequestID = se.RequestID
		if se.StatusCode != 0 {
			details.StatusCode = strconv.Itoa(se.StatusCode)
		}
	}
	return details
}

// sanitizeGatewayMessage trims a BytePlus gateway error message down to its
// human-readable guidance. ByteAIDAP IAM denials append the raw permission-check
// response ("iam error: iam check permission response body: {...}") plus heavy
// trailing whitespace; that JSON blob is machine-only noise that drowns the
// actionable message (and, as one enormous line, forces terminal wrapping that
// looks like stray whitespace). We keep everything up to the IAM-internals
// marker and drop the rest. Messages without the marker pass through unchanged
// apart from surrounding whitespace, preserving raw gateway error pass-through.
func sanitizeGatewayMessage(msg string) string {
	if i := strings.Index(msg, "iam error:"); i >= 0 {
		msg = msg[:i]
	}
	msg = strings.TrimRight(msg, " \t\r\n")
	msg = strings.TrimRight(msg, ",")
	return strings.TrimSpace(msg)
}
