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

package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"

	"github.com/byteplus-sdk/byteplus-supabase-cli/pkg/config"
	"github.com/google/jsonschema-go/jsonschema"
)

func main() {
	if err := run(); err != nil {
		panic(err)
	}
}

func run() error {
	secret, err := jsonschema.For[config.Secret](&jsonschema.ForOptions{})
	if err != nil {
		return err
	}
	secretSchema, err := json.Marshal(secret)
	if err != nil {
		return err
	}
	// Replace secret schema because TypeSchemas is not working
	opts := &jsonschema.ForOptions{
		TypeSchemas: map[reflect.Type]*jsonschema.Schema{
			reflect.TypeFor[config.Secret](): {Type: "string"},
		},
	}
	js, err := jsonschema.For[config.Config](opts)
	if err != nil {
		return err
	}
	data, err := json.Marshal(js)
	if err != nil {
		return err
	}
	result := bytes.ReplaceAll(data, secretSchema, []byte(`{"type":"string"}`))
	_, err = fmt.Println(string(result))
	return err
}
