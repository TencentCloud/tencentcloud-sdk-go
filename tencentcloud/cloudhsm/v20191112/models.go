// Copyright (c) 2017-2025 Tencent. All Rights Reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//    http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package v20191112

import (
    tcerr "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/errors"
    tchttp "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/http"
    "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/json"
)

type AlarmPolicy struct {
	// 用户账号
	Uin *string `json:"Uin,omitnil,omitempty" name:"Uin"`

	// 告警事件
	Event *string `json:"Event,omitnil,omitempty" name:"Event"`

	// 告警阈值
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 告警策略是否生效，0：停用，1：启用
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 在这个时间后才允许发送告警
	BeginTime *string `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// 在这个时间前才允许发送告警
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`
}

// Predefined struct for user
type DescribeHSMBySubnetIdRequestParams struct {
	// <p>SubnetId，查询子网列表接口获取或在子网控制台查看。</p>
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`
}

type DescribeHSMBySubnetIdRequest struct {
	*tchttp.BaseRequest
	
	// <p>SubnetId，查询子网列表接口获取或在子网控制台查看。</p>
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`
}

func (r *DescribeHSMBySubnetIdRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeHSMBySubnetIdRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "SubnetId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeHSMBySubnetIdRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeHSMBySubnetIdResponseParams struct {
	// <p>HSM数量</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>SubnetId，可通过子网控制台查看。</p>
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeHSMBySubnetIdResponse struct {
	*tchttp.BaseResponse
	Response *DescribeHSMBySubnetIdResponseParams `json:"Response"`
}

func (r *DescribeHSMBySubnetIdResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeHSMBySubnetIdResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeHSMByVpcIdRequestParams struct {
	// VPC标识符
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`
}

type DescribeHSMByVpcIdRequest struct {
	*tchttp.BaseRequest
	
	// VPC标识符
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`
}

func (r *DescribeHSMByVpcIdRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeHSMByVpcIdRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "VpcId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeHSMByVpcIdRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeHSMByVpcIdResponseParams struct {
	// HSM数量
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 作为查询条件的VpcId
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeHSMByVpcIdResponse struct {
	*tchttp.BaseResponse
	Response *DescribeHSMByVpcIdResponseParams `json:"Response"`
}

func (r *DescribeHSMByVpcIdResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeHSMByVpcIdResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSubnetRequestParams struct {
	// <p>返回数量。Limit需要在[1, 100]之间。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>偏移量。偏移量最小为0。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>VpcId，可通过查询私有网络列表接口 DescribeVpc 获取或在vpc控制台查看。</p>
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// <p>过滤条件</p>
	SearchWord *string `json:"SearchWord,omitnil,omitempty" name:"SearchWord"`
}

type DescribeSubnetRequest struct {
	*tchttp.BaseRequest
	
	// <p>返回数量。Limit需要在[1, 100]之间。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>偏移量。偏移量最小为0。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>VpcId，可通过查询私有网络列表接口 DescribeVpc 获取或在vpc控制台查看。</p>
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// <p>过滤条件</p>
	SearchWord *string `json:"SearchWord,omitnil,omitempty" name:"SearchWord"`
}

func (r *DescribeSubnetRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSubnetRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "VpcId")
	delete(f, "SearchWord")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeSubnetRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSubnetResponseParams struct {
	// <p>返回的子网数量。</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>返回的子网实例列表。</p>
	SubnetList []*Subnet `json:"SubnetList,omitnil,omitempty" name:"SubnetList"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeSubnetResponse struct {
	*tchttp.BaseResponse
	Response *DescribeSubnetResponseParams `json:"Response"`
}

func (r *DescribeSubnetResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSubnetResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSupportedHsmRequestParams struct {
	// <p>Hsm类型，可选值all、virtualization、GHSM、EHSM、SHSM</p>
	HsmType *string `json:"HsmType,omitnil,omitempty" name:"HsmType"`
}

type DescribeSupportedHsmRequest struct {
	*tchttp.BaseRequest
	
	// <p>Hsm类型，可选值all、virtualization、GHSM、EHSM、SHSM</p>
	HsmType *string `json:"HsmType,omitnil,omitempty" name:"HsmType"`
}

func (r *DescribeSupportedHsmRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSupportedHsmRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "HsmType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeSupportedHsmRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSupportedHsmResponseParams struct {
	// <p>当前地域所支持的设备列表</p>
	DeviceTypes []*DeviceInfo `json:"DeviceTypes,omitnil,omitempty" name:"DeviceTypes"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeSupportedHsmResponse struct {
	*tchttp.BaseResponse
	Response *DescribeSupportedHsmResponseParams `json:"Response"`
}

func (r *DescribeSupportedHsmResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSupportedHsmResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeUsgRequestParams struct {
	// 偏移量，当Offset和Limit均为0时将一次性返回用户所有的安全组列表。
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 返回量，当Offset和Limit均为0时将一次性返回用户所有的安全组列表。
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 过滤条件，支持安全组id
	SearchWord *string `json:"SearchWord,omitnil,omitempty" name:"SearchWord"`
}

type DescribeUsgRequest struct {
	*tchttp.BaseRequest
	
	// 偏移量，当Offset和Limit均为0时将一次性返回用户所有的安全组列表。
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 返回量，当Offset和Limit均为0时将一次性返回用户所有的安全组列表。
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 过滤条件，支持安全组id
	SearchWord *string `json:"SearchWord,omitnil,omitempty" name:"SearchWord"`
}

func (r *DescribeUsgRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeUsgRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "SearchWord")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeUsgRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeUsgResponseParams struct {
	// 用户的安全组列表
	SgList []*SgUnit `json:"SgList,omitnil,omitempty" name:"SgList"`

	// 返回的安全组数量
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeUsgResponse struct {
	*tchttp.BaseResponse
	Response *DescribeUsgResponseParams `json:"Response"`
}

func (r *DescribeUsgResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeUsgResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeUsgRuleRequestParams struct {
	// 安全组Id列表
	SgIds []*string `json:"SgIds,omitnil,omitempty" name:"SgIds"`
}

type DescribeUsgRuleRequest struct {
	*tchttp.BaseRequest
	
	// 安全组Id列表
	SgIds []*string `json:"SgIds,omitnil,omitempty" name:"SgIds"`
}

func (r *DescribeUsgRuleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeUsgRuleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "SgIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeUsgRuleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeUsgRuleResponseParams struct {
	// 安全组详情
	SgRules []*UsgRuleDetail `json:"SgRules,omitnil,omitempty" name:"SgRules"`

	// 安全组详情数量
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeUsgRuleResponse struct {
	*tchttp.BaseResponse
	Response *DescribeUsgRuleResponseParams `json:"Response"`
}

func (r *DescribeUsgRuleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeUsgRuleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeVpcRequestParams struct {
	// 返回偏移量。Offset最小为0。
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 返回数量。Limit需要在[1, 100]之间。
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 搜索关键字
	SearchWord *string `json:"SearchWord,omitnil,omitempty" name:"SearchWord"`
}

type DescribeVpcRequest struct {
	*tchttp.BaseRequest
	
	// 返回偏移量。Offset最小为0。
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 返回数量。Limit需要在[1, 100]之间。
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 搜索关键字
	SearchWord *string `json:"SearchWord,omitnil,omitempty" name:"SearchWord"`
}

func (r *DescribeVpcRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeVpcRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "SearchWord")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeVpcRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeVpcResponseParams struct {
	// 可查询到的所有Vpc实例总数。
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// Vpc对象列表
	VpcList []*Vpc `json:"VpcList,omitnil,omitempty" name:"VpcList"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeVpcResponse struct {
	*tchttp.BaseResponse
	Response *DescribeVpcResponseParams `json:"Response"`
}

func (r *DescribeVpcResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeVpcResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeVsmAttributesRequestParams struct {
	// <p>资源Id</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`
}

type DescribeVsmAttributesRequest struct {
	*tchttp.BaseRequest
	
	// <p>资源Id</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`
}

func (r *DescribeVsmAttributesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeVsmAttributesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ResourceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeVsmAttributesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeVsmAttributesResponseParams struct {
	// <p>资源Id</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>资源名称</p>
	ResourceName *string `json:"ResourceName,omitnil,omitempty" name:"ResourceName"`

	// <p>资源状态，1表示资源为正常，2表示资源处于隔离状态</p>
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>资源IP</p>
	Vip *string `json:"Vip,omitnil,omitempty" name:"Vip"`

	// <p>资源所属Vpc</p>
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// <p>资源所属子网</p>
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`

	// <p>资源所属HSM的规格</p>
	Model *string `json:"Model,omitnil,omitempty" name:"Model"`

	// <p>资源类型，17表示EVSM，33表示GVSM，49表示SVSM</p>
	VsmType *int64 `json:"VsmType,omitnil,omitempty" name:"VsmType"`

	// <p>地域Id，返回腾讯云地域代码，如广州为1，北京为8</p>
	RegionId *int64 `json:"RegionId,omitnil,omitempty" name:"RegionId"`

	// <p>区域Id，返回腾讯云每个地域的可用区代码</p>
	ZoneId *int64 `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>资源过期时间，以时间戳形式展示。</p>
	ExpireTime *int64 `json:"ExpireTime,omitnil,omitempty" name:"ExpireTime"`

	// <p>安全组详情信息,如果未配置字段返回null</p>
	SgList []*UsgRuleDetail `json:"SgList,omitnil,omitempty" name:"SgList"`

	// <p>子网名</p>
	SubnetName *string `json:"SubnetName,omitnil,omitempty" name:"SubnetName"`

	// <p>地域名</p>
	RegionName *string `json:"RegionName,omitnil,omitempty" name:"RegionName"`

	// <p>区域名</p>
	ZoneName *string `json:"ZoneName,omitnil,omitempty" name:"ZoneName"`

	// <p>实例是否已经过期</p>
	Expired *bool `json:"Expired,omitnil,omitempty" name:"Expired"`

	// <p>为正数表示实例距离过期时间剩余秒数，为负数表示实例已经过期多少秒</p>
	RemainSeconds *int64 `json:"RemainSeconds,omitnil,omitempty" name:"RemainSeconds"`

	// <p>私有虚拟网络名称</p>
	VpcName *string `json:"VpcName,omitnil,omitempty" name:"VpcName"`

	// <p>VPC的IPv4 CIDR</p>
	VpcCidrBlock *string `json:"VpcCidrBlock,omitnil,omitempty" name:"VpcCidrBlock"`

	// <p>子网的CIDR</p>
	SubnetCidrBlock *string `json:"SubnetCidrBlock,omitnil,omitempty" name:"SubnetCidrBlock"`

	// <p>资源所关联的标签Tag</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>资源续费标识，0表示默认状态(用户未设置，即初始状态)， 1表示自动续费，2表示明确不自动续费(用户设置)</p>
	RenewFlag *int64 `json:"RenewFlag,omitnil,omitempty" name:"RenewFlag"`

	// <p>厂商</p>
	Manufacturer *string `json:"Manufacturer,omitnil,omitempty" name:"Manufacturer"`

	// <p>0-关闭，1-开启</p>
	PqcFlag *int64 `json:"PqcFlag,omitnil,omitempty" name:"PqcFlag"`

	// <p>环境</p><p>默认值：cloud</p><p>cloud或者cdc</p>
	DeployEnv *string `json:"DeployEnv,omitnil,omitempty" name:"DeployEnv"`

	// <p>集群id</p>
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`

	// <p>集群角色</p>
	ClusterRole *int64 `json:"ClusterRole,omitnil,omitempty" name:"ClusterRole"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeVsmAttributesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeVsmAttributesResponseParams `json:"Response"`
}

func (r *DescribeVsmAttributesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeVsmAttributesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeVsmsRequestParams struct {
	// <p>偏移</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>最大数量</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>资源ID或者资源名字模糊查询的关键字</p>
	SearchWord *string `json:"SearchWord,omitnil,omitempty" name:"SearchWord"`

	// <p>标签过滤条件</p>
	TagFilters []*TagFilter `json:"TagFilters,omitnil,omitempty" name:"TagFilters"`

	// <p>设备所属的厂商名称，根据厂商来进行筛选</p>
	Manufacturer *string `json:"Manufacturer,omitnil,omitempty" name:"Manufacturer"`

	// <p>Hsm服务类型，可选virtualization、physical、GHSM、EHSM、SHSM、all</p>
	HsmType *string `json:"HsmType,omitnil,omitempty" name:"HsmType"`

	// <p>集群id</p>
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`
}

type DescribeVsmsRequest struct {
	*tchttp.BaseRequest
	
	// <p>偏移</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>最大数量</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>资源ID或者资源名字模糊查询的关键字</p>
	SearchWord *string `json:"SearchWord,omitnil,omitempty" name:"SearchWord"`

	// <p>标签过滤条件</p>
	TagFilters []*TagFilter `json:"TagFilters,omitnil,omitempty" name:"TagFilters"`

	// <p>设备所属的厂商名称，根据厂商来进行筛选</p>
	Manufacturer *string `json:"Manufacturer,omitnil,omitempty" name:"Manufacturer"`

	// <p>Hsm服务类型，可选virtualization、physical、GHSM、EHSM、SHSM、all</p>
	HsmType *string `json:"HsmType,omitnil,omitempty" name:"HsmType"`

	// <p>集群id</p>
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`
}

func (r *DescribeVsmsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeVsmsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "SearchWord")
	delete(f, "TagFilters")
	delete(f, "Manufacturer")
	delete(f, "HsmType")
	delete(f, "ClusterId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeVsmsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeVsmsResponseParams struct {
	// <p>获取实例的总个数</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>资源信息</p>
	VsmList []*ResourceInfo `json:"VsmList,omitnil,omitempty" name:"VsmList"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeVsmsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeVsmsResponseParams `json:"Response"`
}

func (r *DescribeVsmsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeVsmsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DeviceInfo struct {
	// 厂商名称
	Manufacturer *string `json:"Manufacturer,omitnil,omitempty" name:"Manufacturer"`

	// 此厂商旗下的设备信息列表
	HsmTypes []*HsmInfo `json:"HsmTypes,omitnil,omitempty" name:"HsmTypes"`
}

// Predefined struct for user
type GetAlarmEventRequestParams struct {

}

type GetAlarmEventRequest struct {
	*tchttp.BaseRequest
	
}

func (r *GetAlarmEventRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetAlarmEventRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetAlarmEventRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetAlarmEventResponseParams struct {
	// 用户所有的告警策略
	AlarmConfig []*AlarmPolicy `json:"AlarmConfig,omitnil,omitempty" name:"AlarmConfig"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetAlarmEventResponse struct {
	*tchttp.BaseResponse
	Response *GetAlarmEventResponseParams `json:"Response"`
}

func (r *GetAlarmEventResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetAlarmEventResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetVsmMonitorInfoRequestParams struct {
	// <p>资源Id</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>资源名称</p>
	ResourceName *string `json:"ResourceName,omitnil,omitempty" name:"ResourceName"`
}

type GetVsmMonitorInfoRequest struct {
	*tchttp.BaseRequest
	
	// <p>资源Id</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>资源名称</p>
	ResourceName *string `json:"ResourceName,omitnil,omitempty" name:"ResourceName"`
}

func (r *GetVsmMonitorInfoRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetVsmMonitorInfoRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ResourceId")
	delete(f, "ResourceName")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetVsmMonitorInfoRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetVsmMonitorInfoResponseParams struct {
	// <p>VSM监控信息</p>
	MonitorInfo []*string `json:"MonitorInfo,omitnil,omitempty" name:"MonitorInfo"`

	// <p>vsm摘要列表</p>
	DigestList []*VsmDigestItem `json:"DigestList,omitnil,omitempty" name:"DigestList"`

	// <p>初始化状态</p>
	InitStatus *int64 `json:"InitStatus,omitnil,omitempty" name:"InitStatus"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetVsmMonitorInfoResponse struct {
	*tchttp.BaseResponse
	Response *GetVsmMonitorInfoResponseParams `json:"Response"`
}

func (r *GetVsmMonitorInfoResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetVsmMonitorInfoResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type HsmInfo struct {
	// 加密机型号
	Model *string `json:"Model,omitnil,omitempty" name:"Model"`

	// 此类型的加密机所支持的VSM类型列表
	VsmTypes []*VsmInfo `json:"VsmTypes,omitnil,omitempty" name:"VsmTypes"`

	// 加密机母机类型：virtualization、GHSM、EHSM、SHSM
	HsmType *string `json:"HsmType,omitnil,omitempty" name:"HsmType"`
}

// Predefined struct for user
type InquiryPriceBuyVsmRequestParams struct {
	// <p>需购买实例的数量</p>
	GoodsNum *int64 `json:"GoodsNum,omitnil,omitempty" name:"GoodsNum"`

	// <p>付费模式：0表示按需计费/后付费，1表示预付费</p>
	PayMode *int64 `json:"PayMode,omitnil,omitempty" name:"PayMode"`

	// <p>商品的时间大小，整型参数，举例：当TimeSpan为1，TimeUnit为m时，表示询价购买时长为1个月时的价格</p>
	TimeSpan *string `json:"TimeSpan,omitnil,omitempty" name:"TimeSpan"`

	// <p>商品的时间单位，m表示月，y表示年</p>
	TimeUnit *string `json:"TimeUnit,omitnil,omitempty" name:"TimeUnit"`

	// <p>默认为CREATE，可选RENEW</p>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>Hsm服务类型，可选值virtualization、physical、GHSM、EHSM、SHSM</p>
	HsmType *string `json:"HsmType,omitnil,omitempty" name:"HsmType"`

	// <p>货币类型，默认为CNY</p>
	Currency *string `json:"Currency,omitnil,omitempty" name:"Currency"`
}

type InquiryPriceBuyVsmRequest struct {
	*tchttp.BaseRequest
	
	// <p>需购买实例的数量</p>
	GoodsNum *int64 `json:"GoodsNum,omitnil,omitempty" name:"GoodsNum"`

	// <p>付费模式：0表示按需计费/后付费，1表示预付费</p>
	PayMode *int64 `json:"PayMode,omitnil,omitempty" name:"PayMode"`

	// <p>商品的时间大小，整型参数，举例：当TimeSpan为1，TimeUnit为m时，表示询价购买时长为1个月时的价格</p>
	TimeSpan *string `json:"TimeSpan,omitnil,omitempty" name:"TimeSpan"`

	// <p>商品的时间单位，m表示月，y表示年</p>
	TimeUnit *string `json:"TimeUnit,omitnil,omitempty" name:"TimeUnit"`

	// <p>默认为CREATE，可选RENEW</p>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>Hsm服务类型，可选值virtualization、physical、GHSM、EHSM、SHSM</p>
	HsmType *string `json:"HsmType,omitnil,omitempty" name:"HsmType"`

	// <p>货币类型，默认为CNY</p>
	Currency *string `json:"Currency,omitnil,omitempty" name:"Currency"`
}

func (r *InquiryPriceBuyVsmRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *InquiryPriceBuyVsmRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GoodsNum")
	delete(f, "PayMode")
	delete(f, "TimeSpan")
	delete(f, "TimeUnit")
	delete(f, "Type")
	delete(f, "HsmType")
	delete(f, "Currency")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "InquiryPriceBuyVsmRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type InquiryPriceBuyVsmResponseParams struct {
	// <p>原始总金额，浮点型参数，精确到小数点后两位，如：2000.99</p><p>单位：元</p>
	TotalCost *float64 `json:"TotalCost,omitnil,omitempty" name:"TotalCost"`

	// <p>购买的实例数量</p>
	GoodsNum *int64 `json:"GoodsNum,omitnil,omitempty" name:"GoodsNum"`

	// <p>商品的时间大小，整型参数，举例：当TimeSpan为1，TImeUnit为m时，表示询价购买时长为1个月时的价格</p>
	TimeSpan *string `json:"TimeSpan,omitnil,omitempty" name:"TimeSpan"`

	// <p>商品的时间单位，m表示月，y表示年</p>
	TimeUnit *string `json:"TimeUnit,omitnil,omitempty" name:"TimeUnit"`

	// <p>应付总金额，浮点型参数，精确到小数点后两位，如：2000.99</p><p>单位：元</p>
	OriginalCost *float64 `json:"OriginalCost,omitnil,omitempty" name:"OriginalCost"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type InquiryPriceBuyVsmResponse struct {
	*tchttp.BaseResponse
	Response *InquiryPriceBuyVsmResponseParams `json:"Response"`
}

func (r *InquiryPriceBuyVsmResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *InquiryPriceBuyVsmResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyAlarmEventRequestParams struct {
	// <p>告警事件，支持CPU、MEM、TCP，ClusterSync</p>
	Event *string `json:"Event,omitnil,omitempty" name:"Event"`

	// <p>告警阈值</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>告警状态，0表示停用，1表示启动</p>
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>告警开始时间，只有在这个时间后才会发送告警，当跟EndTime同时为空时表示全天告警</p>
	BeginTime *string `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// <p>告警结束时间，只有在这个时间前才会发送告警，当跟BeginTime同时为空时表示全天告警</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`
}

type ModifyAlarmEventRequest struct {
	*tchttp.BaseRequest
	
	// <p>告警事件，支持CPU、MEM、TCP，ClusterSync</p>
	Event *string `json:"Event,omitnil,omitempty" name:"Event"`

	// <p>告警阈值</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>告警状态，0表示停用，1表示启动</p>
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>告警开始时间，只有在这个时间后才会发送告警，当跟EndTime同时为空时表示全天告警</p>
	BeginTime *string `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// <p>告警结束时间，只有在这个时间前才会发送告警，当跟BeginTime同时为空时表示全天告警</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`
}

func (r *ModifyAlarmEventRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyAlarmEventRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Event")
	delete(f, "Limit")
	delete(f, "Status")
	delete(f, "BeginTime")
	delete(f, "EndTime")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyAlarmEventRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyAlarmEventResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyAlarmEventResponse struct {
	*tchttp.BaseResponse
	Response *ModifyAlarmEventResponseParams `json:"Response"`
}

func (r *ModifyAlarmEventResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyAlarmEventResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyVsmAttributesRequestParams struct {
	// <p>资源Id</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>UpdateResourceName-修改资源名称,<br>UpdateSgIds-修改安全组名称,<br>UpdateNetWork-修改网络,<br>Default-默认不修改</p>
	Type []*string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>资源名称</p>
	ResourceName *string `json:"ResourceName,omitnil,omitempty" name:"ResourceName"`

	// <p>安全组Id，可通过查询安全组列表接口或安全组控制台获取。</p>
	SgIds []*string `json:"SgIds,omitnil,omitempty" name:"SgIds"`

	// <p>VpcId，可通过查询私有网络列表接口获取或在VPC控制台查看。</p>
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// <p>子网Id，通过查询子网列表接口获取或在子网控制台查看。</p>
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`

	// <p>告警开关，0表示关闭告警，1表示启用告警</p>
	AlarmStatus *int64 `json:"AlarmStatus,omitnil,omitempty" name:"AlarmStatus"`
}

type ModifyVsmAttributesRequest struct {
	*tchttp.BaseRequest
	
	// <p>资源Id</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>UpdateResourceName-修改资源名称,<br>UpdateSgIds-修改安全组名称,<br>UpdateNetWork-修改网络,<br>Default-默认不修改</p>
	Type []*string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>资源名称</p>
	ResourceName *string `json:"ResourceName,omitnil,omitempty" name:"ResourceName"`

	// <p>安全组Id，可通过查询安全组列表接口或安全组控制台获取。</p>
	SgIds []*string `json:"SgIds,omitnil,omitempty" name:"SgIds"`

	// <p>VpcId，可通过查询私有网络列表接口获取或在VPC控制台查看。</p>
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// <p>子网Id，通过查询子网列表接口获取或在子网控制台查看。</p>
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`

	// <p>告警开关，0表示关闭告警，1表示启用告警</p>
	AlarmStatus *int64 `json:"AlarmStatus,omitnil,omitempty" name:"AlarmStatus"`
}

func (r *ModifyVsmAttributesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyVsmAttributesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ResourceId")
	delete(f, "Type")
	delete(f, "ResourceName")
	delete(f, "SgIds")
	delete(f, "VpcId")
	delete(f, "SubnetId")
	delete(f, "AlarmStatus")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyVsmAttributesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyVsmAttributesResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyVsmAttributesResponse struct {
	*tchttp.BaseResponse
	Response *ModifyVsmAttributesResponseParams `json:"Response"`
}

func (r *ModifyVsmAttributesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyVsmAttributesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ResourceInfo struct {
	// <p>资源Id</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>资源名称</p>
	ResourceName *string `json:"ResourceName,omitnil,omitempty" name:"ResourceName"`

	// <p>资源状态，1-正常，2-隔离，3-销毁</p>
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>资源IP</p>
	Vip *string `json:"Vip,omitnil,omitempty" name:"Vip"`

	// <p>资源所属Vpc</p>
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// <p>资源所属子网</p>
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`

	// <p>资源所属HSM规格</p>
	Model *string `json:"Model,omitnil,omitempty" name:"Model"`

	// <p>云加密机类型id</p>
	VsmType *int64 `json:"VsmType,omitnil,omitempty" name:"VsmType"`

	// <p>地域Id</p>
	RegionId *int64 `json:"RegionId,omitnil,omitempty" name:"RegionId"`

	// <p>区域Id</p>
	ZoneId *int64 `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>过期时间（Epoch Unix Timestamp）</p>
	ExpireTime *int64 `json:"ExpireTime,omitnil,omitempty" name:"ExpireTime"`

	// <p>地域名</p>
	RegionName *string `json:"RegionName,omitnil,omitempty" name:"RegionName"`

	// <p>区域名</p>
	ZoneName *string `json:"ZoneName,omitnil,omitempty" name:"ZoneName"`

	// <p>实例的安全组列表</p>
	SgList []*SgUnit `json:"SgList,omitnil,omitempty" name:"SgList"`

	// <p>子网名称</p>
	SubnetName *string `json:"SubnetName,omitnil,omitempty" name:"SubnetName"`

	// <p>当前实例是否已经过期</p>
	Expired *bool `json:"Expired,omitnil,omitempty" name:"Expired"`

	// <p>为正数表示实例距离过期时间还剩余多少秒，为负数表示已经过期多少秒</p>
	RemainSeconds *int64 `json:"RemainSeconds,omitnil,omitempty" name:"RemainSeconds"`

	// <p>Vpc名称</p>
	VpcName *string `json:"VpcName,omitnil,omitempty" name:"VpcName"`

	// <p>创建者Uin账号</p>
	CreateUin *string `json:"CreateUin,omitnil,omitempty" name:"CreateUin"`

	// <p>自动续费状态标识， 0-手动续费，1-自动续费，2-到期不续</p>
	RenewFlag *int64 `json:"RenewFlag,omitnil,omitempty" name:"RenewFlag"`

	// <p>标签列表</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>厂商</p>
	Manufacturer *string `json:"Manufacturer,omitnil,omitempty" name:"Manufacturer"`

	// <p>告警状态，0：停用，1：启用</p>
	AlarmStatus *int64 `json:"AlarmStatus,omitnil,omitempty" name:"AlarmStatus"`

	// <p>0不支持<br>1关闭<br>2开启</p>
	PqcStatus *int64 `json:"PqcStatus,omitnil,omitempty" name:"PqcStatus"`

	// <p>0关闭，1开启</p>
	PqcFlag *int64 `json:"PqcFlag,omitnil,omitempty" name:"PqcFlag"`

	// <p>环境</p><p>默认值：cloud</p><p>cloud或者cdc</p>
	DeployEnv *string `json:"DeployEnv,omitnil,omitempty" name:"DeployEnv"`

	// <p>vsm版本号</p>
	Version *string `json:"Version,omitnil,omitempty" name:"Version"`

	// <p>集群id</p>
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`

	// <p>集群角色，0-未加入集群 1-主 2-从</p>
	ClusterRole *int64 `json:"ClusterRole,omitnil,omitempty" name:"ClusterRole"`

	// <p>同步状态</p>
	SyncStatus *string `json:"SyncStatus,omitnil,omitempty" name:"SyncStatus"`
}

type SgUnit struct {
	// 安全组Id
	SgId *string `json:"SgId,omitnil,omitempty" name:"SgId"`

	// 安全组名称
	SgName *string `json:"SgName,omitnil,omitempty" name:"SgName"`

	// 备注
	SgRemark *string `json:"SgRemark,omitnil,omitempty" name:"SgRemark"`

	// 创建时间
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`
}

type Subnet struct {
	// VPC实例ID。
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// 子网实例ID，例如：subnet-bthucmmy。
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`

	// 子网名称。
	SubnetName *string `json:"SubnetName,omitnil,omitempty" name:"SubnetName"`

	// 子网的 IPv4 CIDR。
	CidrBlock *string `json:"CidrBlock,omitnil,omitempty" name:"CidrBlock"`

	// 创建时间。
	CreatedTime *string `json:"CreatedTime,omitnil,omitempty" name:"CreatedTime"`

	// 可用IP数。
	AvailableIpAddressCount *int64 `json:"AvailableIpAddressCount,omitnil,omitempty" name:"AvailableIpAddressCount"`

	// 子网的 IPv6 CIDR。
	Ipv6CidrBlock *string `json:"Ipv6CidrBlock,omitnil,omitempty" name:"Ipv6CidrBlock"`

	// 总IP数
	TotalIpAddressCount *int64 `json:"TotalIpAddressCount,omitnil,omitempty" name:"TotalIpAddressCount"`

	// 是否为默认Subnet
	IsDefault *bool `json:"IsDefault,omitnil,omitempty" name:"IsDefault"`
}

type Tag struct {
	// 标签键
	TagKey *string `json:"TagKey,omitnil,omitempty" name:"TagKey"`

	// 标签值
	TagValue *string `json:"TagValue,omitnil,omitempty" name:"TagValue"`
}

type TagFilter struct {
	// <p>标签键</p>
	TagKey *string `json:"TagKey,omitnil,omitempty" name:"TagKey"`

	// <p>标签值</p>
	TagValue []*string `json:"TagValue,omitnil,omitempty" name:"TagValue"`
}

type UsgPolicy struct {
	// cidr格式地址
	Ip *string `json:"Ip,omitnil,omitempty" name:"Ip"`

	// 安全组id代表的地址集合
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// 地址组id代表的地址集合
	AddressModule *string `json:"AddressModule,omitnil,omitempty" name:"AddressModule"`

	// 协议
	Proto *string `json:"Proto,omitnil,omitempty" name:"Proto"`

	// 端口
	Port *string `json:"Port,omitnil,omitempty" name:"Port"`

	// 服务组id代表的协议和端口集合
	ServiceModule *string `json:"ServiceModule,omitnil,omitempty" name:"ServiceModule"`

	// 备注
	Desc *string `json:"Desc,omitnil,omitempty" name:"Desc"`

	// 匹配后行为:ACCEPT/DROP
	Action *string `json:"Action,omitnil,omitempty" name:"Action"`
}

type UsgRuleDetail struct {
	// 入站规则
	InBound []*UsgPolicy `json:"InBound,omitnil,omitempty" name:"InBound"`

	// 出站规则
	OutBound []*UsgPolicy `json:"OutBound,omitnil,omitempty" name:"OutBound"`

	// 安全组Id
	SgId *string `json:"SgId,omitnil,omitempty" name:"SgId"`

	// 安全组名称
	SgName *string `json:"SgName,omitnil,omitempty" name:"SgName"`

	// 备注
	SgRemark *string `json:"SgRemark,omitnil,omitempty" name:"SgRemark"`

	// 创建时间
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 版本
	Version *int64 `json:"Version,omitnil,omitempty" name:"Version"`
}

type Vpc struct {
	// Vpc名称
	VpcName *string `json:"VpcName,omitnil,omitempty" name:"VpcName"`

	// VpcId
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// 创建时间
	CreatedTime *string `json:"CreatedTime,omitnil,omitempty" name:"CreatedTime"`

	// 是否为默认VPC
	IsDefault *bool `json:"IsDefault,omitnil,omitempty" name:"IsDefault"`
}

type VsmDigestItem struct {
	// <p>计数</p>
	DigestVer *int64 `json:"DigestVer,omitnil,omitempty" name:"DigestVer"`

	// <p>摘要值</p>
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

type VsmInfo struct {
	// VSM类型名称
	TypeName *string `json:"TypeName,omitnil,omitempty" name:"TypeName"`

	// VSM类型值
	TypeID *int64 `json:"TypeID,omitnil,omitempty" name:"TypeID"`
}