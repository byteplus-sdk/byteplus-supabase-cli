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

	"github.com/byteplus-sdk/byteplus-go-sdk-v2/service/vpc"
	"github.com/go-errors/errors"
)

// Vpc is one virtual private cloud a workspace can be attached to.
type Vpc struct {
	VpcID     string `json:"VpcId"`
	VpcName   string `json:"VpcName"`
	CidrBlock string `json:"CidrBlock"`
	Status    string `json:"Status"`
	IsDefault bool   `json:"IsDefault"`
}

// Subnet is one subnet inside a VPC.
type Subnet struct {
	SubnetID                string `json:"SubnetId"`
	SubnetName              string `json:"SubnetName"`
	VpcID                   string `json:"VpcId"`
	ZoneID                  string `json:"ZoneId"`
	CidrBlock               string `json:"CidrBlock"`
	AvailableIpAddressCount int64  `json:"AvailableIpAddressCount"`
	Status                  string `json:"Status"`
	IsDefault               bool   `json:"IsDefault"`
}

// Eip is one elastic IP that can be attached to a workspace endpoint.
type Eip struct {
	AllocationID string `json:"AllocationId"`
	Name         string `json:"Name"`
	EipAddress   string `json:"EipAddress"`
	Status       string `json:"Status"`
	ISP          string `json:"ISP"`
	InstanceID   string `json:"InstanceId"`
	InstanceType string `json:"InstanceType"`
	Bandwidth    int64  `json:"Bandwidth"`
}

// VpcList is one page of VPCs.
type VpcList struct {
	Total int
	Vpcs  []Vpc
}

// SubnetList is one page of subnets.
type SubnetList struct {
	Total   int
	Subnets []Subnet
}

// EipList is one page of elastic IPs.
type EipList struct {
	Total int
	Eips  []Eip
}

// ListVpcs enumerates the VPCs visible in the client's region. The VPC service
// is region-scoped, so the caller must build the client for the region the
// workspace lives in.
func (c *Client) ListVpcs(ctx context.Context, limit, offset int) (VpcList, error) {
	if c.vpc == nil {
		return VpcList{}, errors.New("VPC client is unavailable; configure BytePlus credentials first")
	}
	input := (&vpc.DescribeVpcsInput{}).SetPageNumber(int64(vpcPageNumber(limit, offset)))
	if limit > 0 {
		input.SetPageSize(int64(limit))
	}
	resp, err := c.vpc.DescribeVpcsWithContext(ctx, input)
	if err != nil {
		return VpcList{}, errors.Errorf("failed to list VPCs: %w", err)
	}
	if resp == nil {
		return VpcList{}, nil
	}
	list := VpcList{Total: int(int64Value(resp.TotalCount))}
	for _, item := range resp.Vpcs {
		if item == nil {
			continue
		}
		list.Vpcs = append(list.Vpcs, Vpc{
			VpcID:     stringValue(item.VpcId),
			VpcName:   stringValue(item.VpcName),
			CidrBlock: stringValue(item.CidrBlock),
			Status:    stringValue(item.Status),
			IsDefault: boolValue(item.IsDefault),
		})
	}
	return list, nil
}

// ListSubnets enumerates the subnets of one VPC.
func (c *Client) ListSubnets(ctx context.Context, vpcID string, limit, offset int) (SubnetList, error) {
	if c.vpc == nil {
		return SubnetList{}, errors.New("VPC client is unavailable; configure BytePlus credentials first")
	}
	input := (&vpc.DescribeSubnetsInput{}).SetVpcId(vpcID).SetPageNumber(int64(vpcPageNumber(limit, offset)))
	if limit > 0 {
		input.SetPageSize(int64(limit))
	}
	resp, err := c.vpc.DescribeSubnetsWithContext(ctx, input)
	if err != nil {
		return SubnetList{}, errors.Errorf("failed to list subnets: %w", err)
	}
	if resp == nil {
		return SubnetList{}, nil
	}
	list := SubnetList{Total: int(int64Value(resp.TotalCount))}
	for _, item := range resp.Subnets {
		if item == nil {
			continue
		}
		list.Subnets = append(list.Subnets, Subnet{
			SubnetID:                stringValue(item.SubnetId),
			SubnetName:              stringValue(item.SubnetName),
			VpcID:                   stringValue(item.VpcId),
			ZoneID:                  stringValue(item.ZoneId),
			CidrBlock:               stringValue(item.CidrBlock),
			AvailableIpAddressCount: int64Value(item.AvailableIpAddressCount),
			Status:                  stringValue(item.Status),
			IsDefault:               boolValue(item.IsDefault),
		})
	}
	return list, nil
}

// ListEips enumerates the elastic IPs visible in the client's region.
func (c *Client) ListEips(ctx context.Context, limit, offset int) (EipList, error) {
	if c.vpc == nil {
		return EipList{}, errors.New("VPC client is unavailable; configure BytePlus credentials first")
	}
	input := (&vpc.DescribeEipAddressesInput{}).SetPageNumber(int64(vpcPageNumber(limit, offset)))
	if limit > 0 {
		input.SetPageSize(int64(limit))
	}
	resp, err := c.vpc.DescribeEipAddressesWithContext(ctx, input)
	if err != nil {
		return EipList{}, errors.Errorf("failed to list elastic IPs: %w", err)
	}
	if resp == nil {
		return EipList{}, nil
	}
	list := EipList{Total: int(int64Value(resp.TotalCount))}
	for _, item := range resp.EipAddresses {
		if item == nil {
			continue
		}
		list.Eips = append(list.Eips, Eip{
			AllocationID: stringValue(item.AllocationId),
			Name:         stringValue(item.Name),
			EipAddress:   stringValue(item.EipAddress),
			Status:       stringValue(item.Status),
			ISP:          stringValue(item.ISP),
			InstanceID:   stringValue(item.InstanceId),
			InstanceType: stringValue(item.InstanceType),
			Bandwidth:    int64Value(item.Bandwidth),
		})
	}
	return list, nil
}

// vpcPageNumber converts the shared limit/offset paging model into the page
// number the VPC API takes.
func vpcPageNumber(limit, offset int) int {
	if limit <= 0 {
		return 1
	}
	return offset/limit + 1
}
