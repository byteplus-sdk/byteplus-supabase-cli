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

package tools

import (
	"encoding/json"
	"reflect"

	"github.com/go-errors/errors"
	"github.com/google/jsonschema-go/jsonschema"
)

// regionFieldName is the input property every tool uses to name its target
// region.
const regionFieldName = "region"

// regionFieldDescription is what every tool's `region` input tells the model.
// It is advertised in the input schema, so it must stay true to what the backend
// serves: when ByteAIDAP opens more regions, change this one line and every
// tool's schema follows.
const regionFieldDescription = "BytePlus region the call targets, e.g. ap-southeast-1. " +
	"Required unless the MCP URL already pins the session to a region."

// inputSchemaFor derives a tool's input schema from its In type, makes sure it
// declares `region`, and rewrites that property's description to
// regionFieldDescription.
//
// The schema is generated here rather than left to mcp.AddTool for two reasons.
// Go struct tags must be string literals, so the description cannot reference a
// constant — which is how it ended up copy-pasted across every tool input. And
// most tool inputs have no `region` field of their own: the region is read from
// the raw arguments (see withRegionArgument), so the property has to be added
// here rather than declared on each of the ~40 input structs.
func inputSchemaFor(t reflect.Type) (any, error) {
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	schema, err := jsonschema.ForType(t, &jsonschema.ForOptions{})
	if err != nil {
		return nil, errors.Errorf("derive input schema for %s: %w", t, err)
	}
	if schema.Properties == nil {
		schema.Properties = map[string]*jsonschema.Schema{}
	}
	prop, ok := schema.Properties[regionFieldName]
	if !ok {
		prop = &jsonschema.Schema{Type: "string"}
		schema.Properties[regionFieldName] = prop
	}
	prop.Description = regionFieldDescription
	return schema, nil
}

// regionArgument reads `region` from a tool call's raw arguments. It returns ""
// when the caller did not supply one.
//
// The value is read from the wire arguments rather than the typed input because
// most tool inputs do not declare a Region field; adding one to ~40 structs would
// also force every composite literal in the package to be rewritten.
func regionArgument(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var args struct {
		Region string `json:"region"`
	}
	if err := json.Unmarshal(raw, &args); err != nil {
		return ""
	}
	return args.Region
}
