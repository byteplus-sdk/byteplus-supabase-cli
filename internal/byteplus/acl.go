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
	"net/http"
	"strconv"

	"github.com/byteplus-sdk/byteplus-go-sdk-v2/service/aidap"
	"github.com/go-errors/errors"
)

type AccessControlListParams struct {
	WorkspaceID string
	Name        string
	AclType     string
	IPList      []string
}

type ModifyAccessControlListParams struct {
	WorkspaceID string
	Name        string
	ModifyMode  string
	IPList      []string
}

type DescribeAccessControlListResult struct {
	Total              int                 `json:"Total"`
	AccessControlLists []AccessControlList `json:"AccessControlLists"`
}

type AccessControlList struct {
	Name    string   `json:"Name"`
	AclType string   `json:"AclType"`
	IPList  []string `json:"IPList"`
}

func (c *Client) CreateAccessControlList(ctx context.Context, params AccessControlListParams) error {
	input := (&aidap.CreateAccessControlListInput{}).
		SetWorkspaceId(params.WorkspaceID).
		SetAccessControlListName(params.Name).
		SetAclType(params.AclType)
	input.IPList = stringPointers(params.IPList)
	_, err := c.aidap.CreateAccessControlListWithContext(ctx, input)
	return err
}

func (c *Client) DescribeAccessControlList(ctx context.Context, workspaceID, name string) (DescribeAccessControlListResult, error) {
	input := (&aidap.DescribeAccessControlListInput{}).SetWorkspaceId(workspaceID)
	if name != "" {
		input.SetAccessControlListName(name)
	}
	resp, err := c.aidap.DescribeAccessControlListWithContext(ctx, input)
	if err != nil {
		if details := BytePlusErrorDetailsFromErr(err); details.StatusCode == strconv.Itoa(http.StatusNotFound) {
			return DescribeAccessControlListResult{}, nil
		}
		return DescribeAccessControlListResult{}, errors.Errorf("failed to describe access control list: %w", err)
	}
	var out struct {
		Total int `json:"Total"`
		Datas []struct {
			AccessControlListName string   `json:"AccessControlListName"`
			AclType               string   `json:"AclType"`
			IPList                []string `json:"IPList"`
		} `json:"Datas"`
	}
	if err := remarshal(resp, &out); err != nil {
		return DescribeAccessControlListResult{}, err
	}
	result := DescribeAccessControlListResult{Total: out.Total}
	for _, data := range out.Datas {
		result.AccessControlLists = append(result.AccessControlLists, AccessControlList{
			Name: data.AccessControlListName, AclType: data.AclType, IPList: data.IPList,
		})
	}
	return result, nil
}

func (c *Client) ModifyAccessControlList(ctx context.Context, params ModifyAccessControlListParams) error {
	input := (&aidap.ModifyAccessControlListInput{}).
		SetWorkspaceId(params.WorkspaceID).
		SetAccessControlListName(params.Name).
		SetModifyMode(params.ModifyMode)
	input.IPList = stringPointers(params.IPList)
	_, err := c.aidap.ModifyAccessControlListWithContext(ctx, input)
	return err
}

func (c *Client) DeleteAccessControlList(ctx context.Context, workspaceID, name string) error {
	_, err := c.aidap.DeleteAccessControlListWithContext(ctx, (&aidap.DeleteAccessControlListInput{}).
		SetWorkspaceId(workspaceID).
		SetAccessControlListName(name))
	return err
}

func stringPointers(values []string) []*string {
	result := make([]*string, len(values))
	for index, value := range values {
		value := value
		result[index] = &value
	}
	return result
}
