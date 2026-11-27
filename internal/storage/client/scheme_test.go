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

package client

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestParseStorageURL(t *testing.T) {
	t.Run("parses valid url", func(t *testing.T) {
		path, err := ParseStorageURL("ss:///bucket/folder/name.png")
		assert.NoError(t, err)
		assert.Equal(t, path, "/bucket/folder/name.png")
	})

	t.Run("throws error on invalid host", func(t *testing.T) {
		path, err := ParseStorageURL("ss://bucket")
		assert.ErrorIs(t, err, ErrInvalidURL)
		assert.Empty(t, path)
	})

	t.Run("throws error on missing path", func(t *testing.T) {
		path, err := ParseStorageURL("ss:")
		assert.ErrorIs(t, err, ErrInvalidURL)
		assert.Empty(t, path)
	})

	t.Run("throws error on invalid scheme", func(t *testing.T) {
		path, err := ParseStorageURL(".")
		assert.ErrorIs(t, err, ErrInvalidURL)
		assert.Empty(t, path)
	})

	t.Run("throws error on invalid url", func(t *testing.T) {
		path, err := ParseStorageURL(":")
		assert.ErrorContains(t, err, "missing protocol scheme")
		assert.Empty(t, path)
	})
}

func TestSplitBucketPrefix(t *testing.T) {
	t.Run("splits empty path", func(t *testing.T) {
		bucket, prefix := SplitBucketPrefix("")
		assert.Equal(t, bucket, "")
		assert.Equal(t, prefix, "")
	})

	t.Run("splits root path", func(t *testing.T) {
		bucket, prefix := SplitBucketPrefix("/")
		assert.Equal(t, bucket, "")
		assert.Equal(t, prefix, "")
	})

	t.Run("splits no slash", func(t *testing.T) {
		bucket, prefix := SplitBucketPrefix("bucket")
		assert.Equal(t, bucket, "bucket")
		assert.Equal(t, prefix, "")
	})

	t.Run("splits prefix slash", func(t *testing.T) {
		bucket, prefix := SplitBucketPrefix("/bucket")
		assert.Equal(t, bucket, "bucket")
		assert.Equal(t, prefix, "")
	})

	t.Run("splits suffix slash", func(t *testing.T) {
		bucket, prefix := SplitBucketPrefix("bucket/")
		assert.Equal(t, bucket, "bucket")
		assert.Equal(t, prefix, "")
	})

	t.Run("splits file path", func(t *testing.T) {
		bucket, prefix := SplitBucketPrefix("/bucket/folder/name.png")
		assert.Equal(t, bucket, "bucket")
		assert.Equal(t, prefix, "folder/name.png")
	})

	t.Run("splits dir path", func(t *testing.T) {
		bucket, prefix := SplitBucketPrefix("/bucket/folder/")
		assert.Equal(t, bucket, "bucket")
		assert.Equal(t, prefix, "folder/")
	})
}
