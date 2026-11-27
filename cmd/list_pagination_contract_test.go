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
	"strconv"
	"strings"
	"testing"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/pagination"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
)

func TestListCommandsExposeBoundedPagination(t *testing.T) {
	root := rootCmd
	var visit func(*cobra.Command)
	visit = func(command *cobra.Command) {
		name := command.Name()
		isCollection := name == "list" || name == "ls" || strings.HasPrefix(strings.ToLower(command.Short), "list ")
		if !command.Hidden && command.Runnable() && isCollection {
			limit := command.Flag("limit")
			offset := command.Flag("offset")
			if assert.NotNil(t, limit, "%s must define --limit", command.CommandPath()) {
				assert.Equal(t, strconv.Itoa(pagination.DefaultLimit), limit.DefValue, "%s must default --limit to %d", command.CommandPath(), pagination.DefaultLimit)
			}
			if assert.NotNil(t, offset, "%s must define --offset", command.CommandPath()) {
				assert.Equal(t, "0", offset.DefValue, "%s must default --offset to 0", command.CommandPath())
			}
			assert.Nil(t, command.Flag("all"), "%s must not support --all", command.CommandPath())
			assert.NotContains(t, strings.ToLower(command.Short), "all ", "%s must not promise an unbounded result", command.CommandPath())
		}
		for _, child := range command.Commands() {
			visit(child)
		}
	}
	visit(root)
}

func TestListPaginationBoundaryValidation(t *testing.T) {
	assert.NoError(t, validateBytePlusPageFlags(0, 0, false))
	assert.NoError(t, validateBytePlusPageFlags(pagination.MaxLimit, pagination.MaxOffset, false))
	assert.Error(t, validateBytePlusPageFlags(-1, 0, false))
	assert.Error(t, validateBytePlusPageFlags(pagination.MaxLimit+1, 0, false))
	assert.Error(t, validateBytePlusPageFlags(10, -1, false))
	assert.Error(t, validateBytePlusPageFlags(10, pagination.MaxOffset+1, false))
	assert.Equal(t, pagination.MaxLimit, normalizeBytePlusPageLimit(0))
}

func TestPublicCommandTreeDoesNotExposeAllFlag(t *testing.T) {
	var visit func(*cobra.Command)
	visit = func(command *cobra.Command) {
		if !command.Hidden {
			assert.Nil(t, command.Flag("all"), "%s must not expose --all", command.CommandPath())
		}
		for _, child := range command.Commands() {
			visit(child)
		}
	}
	visit(rootCmd)
}
