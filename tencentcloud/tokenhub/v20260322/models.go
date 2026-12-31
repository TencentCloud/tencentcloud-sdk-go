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

package v20260322

import (
    tcerr "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/errors"
    tchttp "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/http"
    "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/json"
)

type ApiKeyDetail struct {
	// <p>API 密钥 ID。</p>
	ApiKeyId *string `json:"ApiKeyId,omitnil,omitempty" name:"ApiKeyId"`

	// <p>名称。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>API 密钥值。接口返回脱敏值</p>
	ApiKey *string `json:"ApiKey,omitnil,omitempty" name:"ApiKey"`

	// <p>备注。</p>
	Remark *string `json:"Remark,omitnil,omitempty" name:"Remark"`

	// <p>平台类型。当前支持填值：maas</p>
	Platform *string `json:"Platform,omitnil,omitempty" name:"Platform"`

	// <p>主账号。</p>
	Uin *string `json:"Uin,omitnil,omitempty" name:"Uin"`

	// <p>子账号。</p>
	SubUin *string `json:"SubUin,omitnil,omitempty" name:"SubUin"`

	// <p>状态。取值：enable（启用）、disable（禁用）。</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>绑定类型。取值：all（全部模型和服务）、model_all_endpoint_custom（全部模型+自定义服务）、model_custom_endpoint_all（自定义模型+全部服务）、model_custom_endpoint_custom（自定义模型+自定义服务）。</p>
	BindType *string `json:"BindType,omitnil,omitempty" name:"BindType"`

	// <p>创建时间。格式：YYYY-MM-DD HH:mm:ss。</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>更新时间。格式：YYYY-MM-DD HH:mm:ss。</p>
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// <p>应用 ID。</p>
	AppId *string `json:"AppId,omitnil,omitempty" name:"AppId"`

	// <p>是否可编辑。true 表示可编辑，false 表示不可编辑。</p>
	Editable *bool `json:"Editable,omitnil,omitempty" name:"Editable"`

	// <p>绑定资源列表，区分 endpoint 和 model 类型。</p>
	BindingItems []*BindingItem `json:"BindingItems,omitnil,omitempty" name:"BindingItems"`

	// <p>IP 白名单列表。支持 IPv4 和 CIDR 格式。空数组表示不限制 IP。</p>
	IpWhitelist []*string `json:"IpWhitelist,omitnil,omitempty" name:"IpWhitelist"`

	// <p>当Platform为maas时该字段为空</p>
	Creator *string `json:"Creator,omitnil,omitempty" name:"Creator"`

	// <p>Token 限额信息多维度列表。未配置限额时不返回该字段。</p>
	QuotaSet []*QuotaInfo `json:"QuotaSet,omitnil,omitempty" name:"QuotaSet"`

	// <p>Token 限额状态。空字符串表示未配置任何限额包；active 表示已配置且当前可用；inactive 表示已配置但额度耗尽</p>
	QuotaStatus *string `json:"QuotaStatus,omitnil,omitempty" name:"QuotaStatus"`

	// <p>所属企业空间 ID。</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`
}

type BatchCreateFailedItem struct {
	// 失败项的序号（从 1 开始，对应后缀编号）。
	Index *int64 `json:"Index,omitnil,omitempty" name:"Index"`

	// 失败项的名称。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 失败原因。
	Reason *string `json:"Reason,omitnil,omitempty" name:"Reason"`
}

type BindingItem struct {
	// <p>资源 ID（模型 ID 或服务 ID）。</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>资源类型。取值：endpoint（推理服务）、model（模型）。推荐绑定endpoint，绑定model即将下线。已绑定model的apikey仍可使用，但控制台回显将不会展示模型绑定列表。</p><p>枚举值：</p><ul><li>endpoint： 绑定到endpoint（默认推理服务或自定义推理服务）</li></ul>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>资源状态</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`
}

// Predefined struct for user
type CreateApiKeyRequestParams struct {
	// <p>API 密钥名称，创建后不可修改。</p>
	ApiKeyName *string `json:"ApiKeyName,omitnil,omitempty" name:"ApiKeyName"`

	// <p>平台类型。取值：maas</p>
	Platform *string `json:"Platform,omitnil,omitempty" name:"Platform"`

	// <p>绑定类型。取值：all（全部模型和接入点）、model_custom_endpoint_custom（自定义模型+自定义接入点）。</p><p>枚举值：</p><ul><li>all： 全部模型和接入点</li><li>model_custom_endpoint_custom： 自定义模型+自定义接入点</li></ul>
	BindType *string `json:"BindType,omitnil,omitempty" name:"BindType"`

	// <p>备注信息</p>
	Remark *string `json:"Remark,omitnil,omitempty" name:"Remark"`

	// <p>初始状态。取值：enable（启用）、disable（禁用）。不传默认 enable。</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>资源绑定列表（model 和 endpoint 混合），每项需显式指定 ResourceType。BindType 为 all 时不填；BindType 为model_custom_endpoint_custom时必填。</p>
	Bindings []*BindingItem `json:"Bindings,omitnil,omitempty" name:"Bindings"`

	// <p>IP 白名单列表。支持 IPv4（如 1.2.3.4）和 CIDR（如 10.0.0.0/24）格式，IPv6暂不支持。最多 50 个条目，不支持重复。不传或传空数组表示不限制 IP。</p>
	IpWhitelist []*string `json:"IpWhitelist,omitnil,omitempty" name:"IpWhitelist"`

	// <p>Token 限额配置多维度列表。可选，不传表示不开启限额。</p>
	Quotas []*QuotaCreateItem `json:"Quotas,omitnil,omitempty" name:"Quotas"`
}

type CreateApiKeyRequest struct {
	*tchttp.BaseRequest
	
	// <p>API 密钥名称，创建后不可修改。</p>
	ApiKeyName *string `json:"ApiKeyName,omitnil,omitempty" name:"ApiKeyName"`

	// <p>平台类型。取值：maas</p>
	Platform *string `json:"Platform,omitnil,omitempty" name:"Platform"`

	// <p>绑定类型。取值：all（全部模型和接入点）、model_custom_endpoint_custom（自定义模型+自定义接入点）。</p><p>枚举值：</p><ul><li>all： 全部模型和接入点</li><li>model_custom_endpoint_custom： 自定义模型+自定义接入点</li></ul>
	BindType *string `json:"BindType,omitnil,omitempty" name:"BindType"`

	// <p>备注信息</p>
	Remark *string `json:"Remark,omitnil,omitempty" name:"Remark"`

	// <p>初始状态。取值：enable（启用）、disable（禁用）。不传默认 enable。</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>资源绑定列表（model 和 endpoint 混合），每项需显式指定 ResourceType。BindType 为 all 时不填；BindType 为model_custom_endpoint_custom时必填。</p>
	Bindings []*BindingItem `json:"Bindings,omitnil,omitempty" name:"Bindings"`

	// <p>IP 白名单列表。支持 IPv4（如 1.2.3.4）和 CIDR（如 10.0.0.0/24）格式，IPv6暂不支持。最多 50 个条目，不支持重复。不传或传空数组表示不限制 IP。</p>
	IpWhitelist []*string `json:"IpWhitelist,omitnil,omitempty" name:"IpWhitelist"`

	// <p>Token 限额配置多维度列表。可选，不传表示不开启限额。</p>
	Quotas []*QuotaCreateItem `json:"Quotas,omitnil,omitempty" name:"Quotas"`
}

func (r *CreateApiKeyRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateApiKeyRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ApiKeyName")
	delete(f, "Platform")
	delete(f, "BindType")
	delete(f, "Remark")
	delete(f, "Status")
	delete(f, "Bindings")
	delete(f, "IpWhitelist")
	delete(f, "Quotas")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateApiKeyRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateApiKeyResponseParams struct {
	// <p>apikey id</p>
	ApiKeyId *string `json:"ApiKeyId,omitnil,omitempty" name:"ApiKeyId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateApiKeyResponse struct {
	*tchttp.BaseResponse
	Response *CreateApiKeyResponseParams `json:"Response"`
}

func (r *CreateApiKeyResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateApiKeyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CreateApiKeysResultItem struct {
	// APIKey ID。
	ApiKeyId *string `json:"ApiKeyId,omitnil,omitempty" name:"ApiKeyId"`
}

// Predefined struct for user
type CreateEndpointRequestParams struct {
	// <p>服务名称。最大 64 字符。</p>
	EndpointName *string `json:"EndpointName,omitnil,omitempty" name:"EndpointName"`

	// <p>模型 ID。可通过 DescribeModelList 接口获取。</p>
	ModelId *string `json:"ModelId,omitnil,omitempty" name:"ModelId"`

	// <p>服务类型。取值：TEXT_GENERATION（文本生成）、IMAGE_GENERATION（图片生成）、VIDEO_GENERATION（视频生成）。</p>
	ServiceType *string `json:"ServiceType,omitnil,omitempty" name:"ServiceType"`

	// <p>计费方式。取值：FREE（免费体验）、TOKEN（按 Token 计费）、TPM（TPM 保障）、COMPUTE_UNIT（按算力单元计费）。</p>
	ChargeType *string `json:"ChargeType,omitnil,omitempty" name:"ChargeType"`

	// <p>RPM（每分钟请求数）限流上限。可选。必须大于 0，且不能超过用户在该模型上的 RPM 上限。不传则使用默认值（60）。</p>
	RPM *int64 `json:"RPM,omitnil,omitempty" name:"RPM"`

	// <p>TPM（每分钟 Token 数）限流上限，单位为 tokens/min。可选。必须大于 0，且不能超过用户在该模型上的 TPM 上限。设置后会同时作用于输入 TPM 和输出 TPM。不传则使用默认值（0 表示不限流）。</p>
	TPM *int64 `json:"TPM,omitnil,omitempty" name:"TPM"`

	// <p>自动调整配额</p>
	AutoAdjustQuota *int64 `json:"AutoAdjustQuota,omitnil,omitempty" name:"AutoAdjustQuota"`

	// <p>自定义推理服务 id</p>
	EndpointId *string `json:"EndpointId,omitnil,omitempty" name:"EndpointId"`
}

type CreateEndpointRequest struct {
	*tchttp.BaseRequest
	
	// <p>服务名称。最大 64 字符。</p>
	EndpointName *string `json:"EndpointName,omitnil,omitempty" name:"EndpointName"`

	// <p>模型 ID。可通过 DescribeModelList 接口获取。</p>
	ModelId *string `json:"ModelId,omitnil,omitempty" name:"ModelId"`

	// <p>服务类型。取值：TEXT_GENERATION（文本生成）、IMAGE_GENERATION（图片生成）、VIDEO_GENERATION（视频生成）。</p>
	ServiceType *string `json:"ServiceType,omitnil,omitempty" name:"ServiceType"`

	// <p>计费方式。取值：FREE（免费体验）、TOKEN（按 Token 计费）、TPM（TPM 保障）、COMPUTE_UNIT（按算力单元计费）。</p>
	ChargeType *string `json:"ChargeType,omitnil,omitempty" name:"ChargeType"`

	// <p>RPM（每分钟请求数）限流上限。可选。必须大于 0，且不能超过用户在该模型上的 RPM 上限。不传则使用默认值（60）。</p>
	RPM *int64 `json:"RPM,omitnil,omitempty" name:"RPM"`

	// <p>TPM（每分钟 Token 数）限流上限，单位为 tokens/min。可选。必须大于 0，且不能超过用户在该模型上的 TPM 上限。设置后会同时作用于输入 TPM 和输出 TPM。不传则使用默认值（0 表示不限流）。</p>
	TPM *int64 `json:"TPM,omitnil,omitempty" name:"TPM"`

	// <p>自动调整配额</p>
	AutoAdjustQuota *int64 `json:"AutoAdjustQuota,omitnil,omitempty" name:"AutoAdjustQuota"`

	// <p>自定义推理服务 id</p>
	EndpointId *string `json:"EndpointId,omitnil,omitempty" name:"EndpointId"`
}

func (r *CreateEndpointRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateEndpointRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "EndpointName")
	delete(f, "ModelId")
	delete(f, "ServiceType")
	delete(f, "ChargeType")
	delete(f, "RPM")
	delete(f, "TPM")
	delete(f, "AutoAdjustQuota")
	delete(f, "EndpointId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateEndpointRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateEndpointResponseParams struct {
	// <p>推理服务 ID。</p>
	EndpointId *string `json:"EndpointId,omitnil,omitempty" name:"EndpointId"`

	// <p>推理服务详情信息。</p>
	Endpoint *EndpointCreateDetail `json:"Endpoint,omitnil,omitempty" name:"Endpoint"`

	// <p>停止原因。当推理服务状态为已停止时返回。取值：FREE_QUOTA_EXHAUSTED（免费额度已用尽）、NO_FREE_PACKAGE（无可用免费包）、INSUFFICIENT_BALANCE（余额不足）、BILLING_ISOLATED（账户欠费隔离）、INTERNAL_ERROR（内部错误）。</p>
	StopReason *string `json:"StopReason,omitnil,omitempty" name:"StopReason"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateEndpointResponse struct {
	*tchttp.BaseResponse
	Response *CreateEndpointResponseParams `json:"Response"`
}

func (r *CreateEndpointResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateEndpointResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateGlossaryEntriesRequestParams struct {
	// 术语库 ID。可通过 DescribeGlossaries 接口获取。
	GlossaryId *string `json:"GlossaryId,omitnil,omitempty" name:"GlossaryId"`

	// 术语条目列表。单次最多 100 个。
	Entries []*GlossaryEntryInput `json:"Entries,omitnil,omitempty" name:"Entries"`
}

type CreateGlossaryEntriesRequest struct {
	*tchttp.BaseRequest
	
	// 术语库 ID。可通过 DescribeGlossaries 接口获取。
	GlossaryId *string `json:"GlossaryId,omitnil,omitempty" name:"GlossaryId"`

	// 术语条目列表。单次最多 100 个。
	Entries []*GlossaryEntryInput `json:"Entries,omitnil,omitempty" name:"Entries"`
}

func (r *CreateGlossaryEntriesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateGlossaryEntriesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GlossaryId")
	delete(f, "Entries")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateGlossaryEntriesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateGlossaryEntriesResponseParams struct {
	// 创建成功的术语条目列表。
	Entries []*GlossaryEntryItem `json:"Entries,omitnil,omitempty" name:"Entries"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateGlossaryEntriesResponse struct {
	*tchttp.BaseResponse
	Response *CreateGlossaryEntriesResponseParams `json:"Response"`
}

func (r *CreateGlossaryEntriesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateGlossaryEntriesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateGlossaryRequestParams struct {
	// 术语库名称。最大 50 字符。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 源语言代码。最大 16 字符。例如：zh（中文）、en（英文）。
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`

	// 目标语言代码。最大 16 字符。例如：zh（中文）、en（英文）。
	Target *string `json:"Target,omitnil,omitempty" name:"Target"`

	// 术语库描述。最大 255 字符。
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`
}

type CreateGlossaryRequest struct {
	*tchttp.BaseRequest
	
	// 术语库名称。最大 50 字符。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 源语言代码。最大 16 字符。例如：zh（中文）、en（英文）。
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`

	// 目标语言代码。最大 16 字符。例如：zh（中文）、en（英文）。
	Target *string `json:"Target,omitnil,omitempty" name:"Target"`

	// 术语库描述。最大 255 字符。
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`
}

func (r *CreateGlossaryRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateGlossaryRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Name")
	delete(f, "Source")
	delete(f, "Target")
	delete(f, "Description")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateGlossaryRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateGlossaryResponseParams struct {
	// 术语库 ID。
	GlossaryId *string `json:"GlossaryId,omitnil,omitempty" name:"GlossaryId"`

	// 术语库名称。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 创建时间。Unix 时间戳（毫秒）。
	CreatedAt *int64 `json:"CreatedAt,omitnil,omitempty" name:"CreatedAt"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateGlossaryResponse struct {
	*tchttp.BaseResponse
	Response *CreateGlossaryResponseParams `json:"Response"`
}

func (r *CreateGlossaryResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateGlossaryResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateLogUsageDetailExportRequestParams struct {
	// <p>起始时间，RFC3339 格式（例如：2026-10-01T00:00:00+08:00）。最大 32 字符。必填。</p>
	From *string `json:"From,omitnil,omitempty" name:"From"`

	// <p>结束时间，RFC3339 格式（例如：2026-10-02T00:00:00+08:00）。最大 32 字符。必填，且必须晚于 From。</p>
	To *string `json:"To,omitnil,omitempty" name:"To"`

	// <p>服务类型。必填。取值：</p><ul><li>tokenhub：TokenHub 按量付费</li><li>token_plan_personal_common：TokenPlan 个人版</li><li>token_plan_personal_hy：TokenPlan 个人版（混元）</li><li>token_plan_enterprise：TokenPlan 企业版</li></ul>
	ServiceType *string `json:"ServiceType,omitnil,omitempty" name:"ServiceType"`

	// <p>排序方向。取值：</p><ul><li>asc：按时间升序</li><li>desc：按时间降序（默认）</li></ul>
	Sort *string `json:"Sort,omitnil,omitempty" name:"Sort"`

	// <p>在线推理服务 ID（endpoint id）。选填，仅 tokenhub 场景生效。可通过 DescribeEndpointList 接口获取。</p>
	ServiceId *string `json:"ServiceId,omitnil,omitempty" name:"ServiceId"`

	// <p>套餐 ID。选填，仅 token_plan_enterprise 场景生效。可通过 DescribeTokenPlanList 接口获取。</p>
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`

	// <p>APIKey ID 精确过滤。选填。可通过 DescribeApiKeyList 或 DescribeTokenPlanApiKeyList 接口获取。</p>
	ApiKeyId *string `json:"ApiKeyId,omitnil,omitempty" name:"ApiKeyId"`

	// <p>HTTP 状态码过滤（如 200、429）。选填，仅 tokenhub 场景生效。取值为三位数字字符串。</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>模糊搜索关键字（匹配 request_id / api_key_id 等）。选填。支持字母、数字、点、下划线和中划线，最大 128 字符。</p>
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`

	// <p>模型分类过滤。选填。取值：llm / embedding / multimodal / vision / speech。</p>
	ModelType *string `json:"ModelType,omitnil,omitempty" name:"ModelType"`

	// <p>模型 ID 精确过滤（如 glm-4.5-turbo）。选填。可通过 DescribeModelList 接口获取。</p>
	ModelId *string `json:"ModelId,omitnil,omitempty" name:"ModelId"`
}

type CreateLogUsageDetailExportRequest struct {
	*tchttp.BaseRequest
	
	// <p>起始时间，RFC3339 格式（例如：2026-10-01T00:00:00+08:00）。最大 32 字符。必填。</p>
	From *string `json:"From,omitnil,omitempty" name:"From"`

	// <p>结束时间，RFC3339 格式（例如：2026-10-02T00:00:00+08:00）。最大 32 字符。必填，且必须晚于 From。</p>
	To *string `json:"To,omitnil,omitempty" name:"To"`

	// <p>服务类型。必填。取值：</p><ul><li>tokenhub：TokenHub 按量付费</li><li>token_plan_personal_common：TokenPlan 个人版</li><li>token_plan_personal_hy：TokenPlan 个人版（混元）</li><li>token_plan_enterprise：TokenPlan 企业版</li></ul>
	ServiceType *string `json:"ServiceType,omitnil,omitempty" name:"ServiceType"`

	// <p>排序方向。取值：</p><ul><li>asc：按时间升序</li><li>desc：按时间降序（默认）</li></ul>
	Sort *string `json:"Sort,omitnil,omitempty" name:"Sort"`

	// <p>在线推理服务 ID（endpoint id）。选填，仅 tokenhub 场景生效。可通过 DescribeEndpointList 接口获取。</p>
	ServiceId *string `json:"ServiceId,omitnil,omitempty" name:"ServiceId"`

	// <p>套餐 ID。选填，仅 token_plan_enterprise 场景生效。可通过 DescribeTokenPlanList 接口获取。</p>
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`

	// <p>APIKey ID 精确过滤。选填。可通过 DescribeApiKeyList 或 DescribeTokenPlanApiKeyList 接口获取。</p>
	ApiKeyId *string `json:"ApiKeyId,omitnil,omitempty" name:"ApiKeyId"`

	// <p>HTTP 状态码过滤（如 200、429）。选填，仅 tokenhub 场景生效。取值为三位数字字符串。</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>模糊搜索关键字（匹配 request_id / api_key_id 等）。选填。支持字母、数字、点、下划线和中划线，最大 128 字符。</p>
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`

	// <p>模型分类过滤。选填。取值：llm / embedding / multimodal / vision / speech。</p>
	ModelType *string `json:"ModelType,omitnil,omitempty" name:"ModelType"`

	// <p>模型 ID 精确过滤（如 glm-4.5-turbo）。选填。可通过 DescribeModelList 接口获取。</p>
	ModelId *string `json:"ModelId,omitnil,omitempty" name:"ModelId"`
}

func (r *CreateLogUsageDetailExportRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateLogUsageDetailExportRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "From")
	delete(f, "To")
	delete(f, "ServiceType")
	delete(f, "Sort")
	delete(f, "ServiceId")
	delete(f, "TeamId")
	delete(f, "ApiKeyId")
	delete(f, "Status")
	delete(f, "Keyword")
	delete(f, "ModelType")
	delete(f, "ModelId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateLogUsageDetailExportRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateLogUsageDetailExportResponseParams struct {
	// <p>导出任务 ID。</p>
	ExportId *string `json:"ExportId,omitnil,omitempty" name:"ExportId"`

	// <p>任务状态。取值：</p><ul><li>pending：排队中，等待后台推进</li><li>exporting：CLS 导出中</li><li>merging：CLS 已完成，正在回填结算状态并生成文件</li><li>completed：已完成，DownloadUrl 可用</li><li>failed：失败</li><li>expired：已过期</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>实际生效的起始时间，RFC3339 格式。若请求的 From 早于日志保留期，会被裁剪到此值，此时 Truncated 为 true。</p>
	EffectiveFrom *string `json:"EffectiveFrom,omitnil,omitempty" name:"EffectiveFrom"`

	// <p>日志主题当前保留天数。由 CLS 主题配置动态读取，非固定值。</p>
	RetentionDays *int64 `json:"RetentionDays,omitnil,omitempty" name:"RetentionDays"`

	// <p>是否因超出日志保留期被裁剪。为 true 表示请求的起始时间早于保留期，仅导出了保留期内的数据。</p>
	Truncated *bool `json:"Truncated,omitnil,omitempty" name:"Truncated"`

	// <p>预估导出条数。预检为强制步骤，创建前必定执行；本字段为预检得到的精确行数。</p>
	EstimatedRows *int64 `json:"EstimatedRows,omitnil,omitempty" name:"EstimatedRows"`

	// <p>实际创建的分片数。CLS 单任务有 5000 万条上限，数据量较大时会自动分片。</p>
	ShardCount *int64 `json:"ShardCount,omitnil,omitempty" name:"ShardCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateLogUsageDetailExportResponse struct {
	*tchttp.BaseResponse
	Response *CreateLogUsageDetailExportResponseParams `json:"Response"`
}

func (r *CreateLogUsageDetailExportResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateLogUsageDetailExportResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateTokenPlanApiKeysRequestParams struct {
	// <p>套餐 ID。可通过DescribeTokenPlanList接口获取。</p>
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`

	// <p>API Key 名称，最大 128 字符。如果创建 API Key 的数量超过1个，实际名称格式为 {ApiKeyName}-{序号}（如 mykey-1, mykey-2）。</p>
	ApiKeyName *string `json:"ApiKeyName,omitnil,omitempty" name:"ApiKeyName"`

	// <p>创建数量。取值范围：1 ~ 10。</p>
	Count *int64 `json:"Count,omitnil,omitempty" name:"Count"`

	// <p>可用模型列表。如果套餐类型为企业版专业套餐，该字段必传！可以指定模型，也可以传入“all”，传入 “all“表示可以使用套餐支持的所有模型，如果要指定具体模型，传入 Model ID，“all“和具体的 Model ID 不能同时传入。如果套餐类型为企业版轻享套餐，则无论是否传入该字段，以及该字段传入什么值，都会被强制覆盖为[&quot;auto&quot;]。</p>
	AllowedModels []*string `json:"AllowedModels,omitnil,omitempty" name:"AllowedModels"`

	// <p>独占额度。不传则为0，代表该 API Key 不被分配任何独占配额。单位说明如下：</p><ul><li>套餐类型为专业，单位取值为积分；</li><li>套餐类型为轻享套餐，单位取值为 token。</li></ul>
	ExclusiveQuota *int64 `json:"ExclusiveQuota,omitnil,omitempty" name:"ExclusiveQuota"`

	// <p>总额度上限。-1 表示不限，必须为 -1 或 &gt;= API Key 当前的 ExclusiveQuota（独占额度）。不传表示不设置上限。单位说明如下：</p><ul><li>套餐类型为专业，单位取值为积分；</li><li>套餐类型为轻享套餐，单位取值为 token。</li></ul>
	TotalQuota *int64 `json:"TotalQuota,omitnil,omitempty" name:"TotalQuota"`

	// <p>TPM（Tokens Per Minute）限制。不传使用套餐级别 TPM。必须 &gt;= 0 且 &lt;= 套餐 TPM。</p>
	TPM *int64 `json:"TPM,omitnil,omitempty" name:"TPM"`

	// <p>IP 白名单列表。支持 IPv4 单地址（如 1.2.3.4）和 IPv4 CIDR（如 10.0.0.0/24）格式。最多 50 个条目，不允许重复；不支持 IPv6 与 IP 范围。不传或传空数组表示不限制。批量创建时所有 APIKey 共用同一份白名单。</p>
	IpWhitelist []*string `json:"IpWhitelist,omitnil,omitempty" name:"IpWhitelist"`

	// <p>是否开启超额按量计费。默认值为 false。开启后，若 APIKey 用量达到总额度上限，并且使用的模型已开启按量计费，将自动切换至按量计费模式，该部分将按所用模型的按量计费定价额外计费；未开启时用量达上限后调用报错。</p>
	OverageEnabled *bool `json:"OverageEnabled,omitnil,omitempty" name:"OverageEnabled"`
}

type CreateTokenPlanApiKeysRequest struct {
	*tchttp.BaseRequest
	
	// <p>套餐 ID。可通过DescribeTokenPlanList接口获取。</p>
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`

	// <p>API Key 名称，最大 128 字符。如果创建 API Key 的数量超过1个，实际名称格式为 {ApiKeyName}-{序号}（如 mykey-1, mykey-2）。</p>
	ApiKeyName *string `json:"ApiKeyName,omitnil,omitempty" name:"ApiKeyName"`

	// <p>创建数量。取值范围：1 ~ 10。</p>
	Count *int64 `json:"Count,omitnil,omitempty" name:"Count"`

	// <p>可用模型列表。如果套餐类型为企业版专业套餐，该字段必传！可以指定模型，也可以传入“all”，传入 “all“表示可以使用套餐支持的所有模型，如果要指定具体模型，传入 Model ID，“all“和具体的 Model ID 不能同时传入。如果套餐类型为企业版轻享套餐，则无论是否传入该字段，以及该字段传入什么值，都会被强制覆盖为[&quot;auto&quot;]。</p>
	AllowedModels []*string `json:"AllowedModels,omitnil,omitempty" name:"AllowedModels"`

	// <p>独占额度。不传则为0，代表该 API Key 不被分配任何独占配额。单位说明如下：</p><ul><li>套餐类型为专业，单位取值为积分；</li><li>套餐类型为轻享套餐，单位取值为 token。</li></ul>
	ExclusiveQuota *int64 `json:"ExclusiveQuota,omitnil,omitempty" name:"ExclusiveQuota"`

	// <p>总额度上限。-1 表示不限，必须为 -1 或 &gt;= API Key 当前的 ExclusiveQuota（独占额度）。不传表示不设置上限。单位说明如下：</p><ul><li>套餐类型为专业，单位取值为积分；</li><li>套餐类型为轻享套餐，单位取值为 token。</li></ul>
	TotalQuota *int64 `json:"TotalQuota,omitnil,omitempty" name:"TotalQuota"`

	// <p>TPM（Tokens Per Minute）限制。不传使用套餐级别 TPM。必须 &gt;= 0 且 &lt;= 套餐 TPM。</p>
	TPM *int64 `json:"TPM,omitnil,omitempty" name:"TPM"`

	// <p>IP 白名单列表。支持 IPv4 单地址（如 1.2.3.4）和 IPv4 CIDR（如 10.0.0.0/24）格式。最多 50 个条目，不允许重复；不支持 IPv6 与 IP 范围。不传或传空数组表示不限制。批量创建时所有 APIKey 共用同一份白名单。</p>
	IpWhitelist []*string `json:"IpWhitelist,omitnil,omitempty" name:"IpWhitelist"`

	// <p>是否开启超额按量计费。默认值为 false。开启后，若 APIKey 用量达到总额度上限，并且使用的模型已开启按量计费，将自动切换至按量计费模式，该部分将按所用模型的按量计费定价额外计费；未开启时用量达上限后调用报错。</p>
	OverageEnabled *bool `json:"OverageEnabled,omitnil,omitempty" name:"OverageEnabled"`
}

func (r *CreateTokenPlanApiKeysRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateTokenPlanApiKeysRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TeamId")
	delete(f, "ApiKeyName")
	delete(f, "Count")
	delete(f, "AllowedModels")
	delete(f, "ExclusiveQuota")
	delete(f, "TotalQuota")
	delete(f, "TPM")
	delete(f, "IpWhitelist")
	delete(f, "OverageEnabled")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateTokenPlanApiKeysRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateTokenPlanApiKeysResponseParams struct {
	// <p>成功创建的项列表。</p>
	Items []*CreateApiKeysResultItem `json:"Items,omitnil,omitempty" name:"Items"`

	// <p>创建失败的项列表。</p>
	FailedItems []*BatchCreateFailedItem `json:"FailedItems,omitnil,omitempty" name:"FailedItems"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateTokenPlanApiKeysResponse struct {
	*tchttp.BaseResponse
	Response *CreateTokenPlanApiKeysResponseParams `json:"Response"`
}

func (r *CreateTokenPlanApiKeysResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateTokenPlanApiKeysResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateTokenPlanTeamOrderAndBuyRequestParams struct {
	// <p>套餐类型。取值：enterprise（企业版专业套餐）、enterprise-auto（企业版轻享套餐）。</p>
	ProductType *string `json:"ProductType,omitnil,omitempty" name:"ProductType"`

	// <p>套餐名称。只能包含中文、字母、数字、下划线、连字符，以中文或者字母开头，以中文或字母或数字结尾，2~50个字符</p>
	TeamName *string `json:"TeamName,omitnil,omitempty" name:"TeamName"`

	// <p>购买时长。单位：月。必须大于 0，支持1个月～12个月。</p>
	TimeSpan *int64 `json:"TimeSpan,omitnil,omitempty" name:"TimeSpan"`

	// <p>购买的套餐规格。套餐类型为专业套餐（enterprise），单位取值为积分；轻享套餐（enterprise-auto），单位取值为 tokens。</p>
	CreditOrToken *int64 `json:"CreditOrToken,omitnil,omitempty" name:"CreditOrToken"`

	// <p>是否开启自动续费。默认不开启。</p>
	EnableAutoRenew *bool `json:"EnableAutoRenew,omitnil,omitempty" name:"EnableAutoRenew"`

	// <p>已有套餐 ID（非空时走过期续费，空时走新购）</p>
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`
}

type CreateTokenPlanTeamOrderAndBuyRequest struct {
	*tchttp.BaseRequest
	
	// <p>套餐类型。取值：enterprise（企业版专业套餐）、enterprise-auto（企业版轻享套餐）。</p>
	ProductType *string `json:"ProductType,omitnil,omitempty" name:"ProductType"`

	// <p>套餐名称。只能包含中文、字母、数字、下划线、连字符，以中文或者字母开头，以中文或字母或数字结尾，2~50个字符</p>
	TeamName *string `json:"TeamName,omitnil,omitempty" name:"TeamName"`

	// <p>购买时长。单位：月。必须大于 0，支持1个月～12个月。</p>
	TimeSpan *int64 `json:"TimeSpan,omitnil,omitempty" name:"TimeSpan"`

	// <p>购买的套餐规格。套餐类型为专业套餐（enterprise），单位取值为积分；轻享套餐（enterprise-auto），单位取值为 tokens。</p>
	CreditOrToken *int64 `json:"CreditOrToken,omitnil,omitempty" name:"CreditOrToken"`

	// <p>是否开启自动续费。默认不开启。</p>
	EnableAutoRenew *bool `json:"EnableAutoRenew,omitnil,omitempty" name:"EnableAutoRenew"`

	// <p>已有套餐 ID（非空时走过期续费，空时走新购）</p>
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`
}

func (r *CreateTokenPlanTeamOrderAndBuyRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateTokenPlanTeamOrderAndBuyRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ProductType")
	delete(f, "TeamName")
	delete(f, "TimeSpan")
	delete(f, "CreditOrToken")
	delete(f, "EnableAutoRenew")
	delete(f, "TeamId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateTokenPlanTeamOrderAndBuyRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateTokenPlanTeamOrderAndBuyResponseParams struct {
	// <p>腾讯云订单 ID。用于关联一次购买操作下的所有子订单。</p>
	BigOrderId *string `json:"BigOrderId,omitnil,omitempty" name:"BigOrderId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateTokenPlanTeamOrderAndBuyResponse struct {
	*tchttp.BaseResponse
	Response *CreateTokenPlanTeamOrderAndBuyResponseParams `json:"Response"`
}

func (r *CreateTokenPlanTeamOrderAndBuyResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateTokenPlanTeamOrderAndBuyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteApiKeyRequestParams struct {
	// <p>API 密钥 ID。</p>
	ApiKeyId *string `json:"ApiKeyId,omitnil,omitempty" name:"ApiKeyId"`

	// <p>平台类型。取值：maas。</p>
	Platform *string `json:"Platform,omitnil,omitempty" name:"Platform"`
}

type DeleteApiKeyRequest struct {
	*tchttp.BaseRequest
	
	// <p>API 密钥 ID。</p>
	ApiKeyId *string `json:"ApiKeyId,omitnil,omitempty" name:"ApiKeyId"`

	// <p>平台类型。取值：maas。</p>
	Platform *string `json:"Platform,omitnil,omitempty" name:"Platform"`
}

func (r *DeleteApiKeyRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteApiKeyRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ApiKeyId")
	delete(f, "Platform")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteApiKeyRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteApiKeyResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteApiKeyResponse struct {
	*tchttp.BaseResponse
	Response *DeleteApiKeyResponseParams `json:"Response"`
}

func (r *DeleteApiKeyResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteApiKeyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteEndpointRequestParams struct {

}

type DeleteEndpointRequest struct {
	*tchttp.BaseRequest
	
}

func (r *DeleteEndpointRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteEndpointRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteEndpointRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteEndpointResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteEndpointResponse struct {
	*tchttp.BaseResponse
	Response *DeleteEndpointResponseParams `json:"Response"`
}

func (r *DeleteEndpointResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteEndpointResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteGlossaryEntriesRequestParams struct {
	// 术语库 ID。可通过 DescribeGlossaries 接口获取。
	GlossaryId *string `json:"GlossaryId,omitnil,omitempty" name:"GlossaryId"`

	// 待删除的术语条目列表。单次最多 200 个。
	Entries []*DeleteGlossaryEntryInput `json:"Entries,omitnil,omitempty" name:"Entries"`
}

type DeleteGlossaryEntriesRequest struct {
	*tchttp.BaseRequest
	
	// 术语库 ID。可通过 DescribeGlossaries 接口获取。
	GlossaryId *string `json:"GlossaryId,omitnil,omitempty" name:"GlossaryId"`

	// 待删除的术语条目列表。单次最多 200 个。
	Entries []*DeleteGlossaryEntryInput `json:"Entries,omitnil,omitempty" name:"Entries"`
}

func (r *DeleteGlossaryEntriesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteGlossaryEntriesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GlossaryId")
	delete(f, "Entries")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteGlossaryEntriesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteGlossaryEntriesResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteGlossaryEntriesResponse struct {
	*tchttp.BaseResponse
	Response *DeleteGlossaryEntriesResponseParams `json:"Response"`
}

func (r *DeleteGlossaryEntriesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteGlossaryEntriesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DeleteGlossaryEntryInput struct {
	// 术语条目 ID。可通过 DescribeGlossaryEntries 接口获取。
	EntryId *string `json:"EntryId,omitnil,omitempty" name:"EntryId"`
}

// Predefined struct for user
type DeleteGlossaryRequestParams struct {
	// 术语库 ID。可通过 DescribeGlossaries 接口获取。
	GlossaryId *string `json:"GlossaryId,omitnil,omitempty" name:"GlossaryId"`
}

type DeleteGlossaryRequest struct {
	*tchttp.BaseRequest
	
	// 术语库 ID。可通过 DescribeGlossaries 接口获取。
	GlossaryId *string `json:"GlossaryId,omitnil,omitempty" name:"GlossaryId"`
}

func (r *DeleteGlossaryRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteGlossaryRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GlossaryId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteGlossaryRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteGlossaryResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteGlossaryResponse struct {
	*tchttp.BaseResponse
	Response *DeleteGlossaryResponseParams `json:"Response"`
}

func (r *DeleteGlossaryResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteGlossaryResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteTokenPlanApiKeyRequestParams struct {
	// API Key ID。可通过DescribeTokenPlanApiKeyList接口获取。
	ApiKeyId *string `json:"ApiKeyId,omitnil,omitempty" name:"ApiKeyId"`
}

type DeleteTokenPlanApiKeyRequest struct {
	*tchttp.BaseRequest
	
	// API Key ID。可通过DescribeTokenPlanApiKeyList接口获取。
	ApiKeyId *string `json:"ApiKeyId,omitnil,omitempty" name:"ApiKeyId"`
}

func (r *DeleteTokenPlanApiKeyRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteTokenPlanApiKeyRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ApiKeyId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteTokenPlanApiKeyRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteTokenPlanApiKeyResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteTokenPlanApiKeyResponse struct {
	*tchttp.BaseResponse
	Response *DeleteTokenPlanApiKeyResponseParams `json:"Response"`
}

func (r *DeleteTokenPlanApiKeyResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteTokenPlanApiKeyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeApiKeyListRequestParams struct {
	// <p>平台类型。当前支持填值：maas</p>
	Platform *string `json:"Platform,omitnil,omitempty" name:"Platform"`

	// <p>返回数量，默认为 20，最大值为 100。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>偏移量，默认为 0。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>过滤条件列表。支持的过滤字段：apikeyId（API 密钥 ID）、apiKeyName（名称）、platform（平台类型）、status（状态）、bindType（绑定类型）。</p>
	Filters []*RequestFilter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>排序条件列表。支持的排序字段：apiKeyName</p>
	Sorts []*RequestSort `json:"Sorts,omitnil,omitempty" name:"Sorts"`
}

type DescribeApiKeyListRequest struct {
	*tchttp.BaseRequest
	
	// <p>平台类型。当前支持填值：maas</p>
	Platform *string `json:"Platform,omitnil,omitempty" name:"Platform"`

	// <p>返回数量，默认为 20，最大值为 100。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>偏移量，默认为 0。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>过滤条件列表。支持的过滤字段：apikeyId（API 密钥 ID）、apiKeyName（名称）、platform（平台类型）、status（状态）、bindType（绑定类型）。</p>
	Filters []*RequestFilter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>排序条件列表。支持的排序字段：apiKeyName</p>
	Sorts []*RequestSort `json:"Sorts,omitnil,omitempty" name:"Sorts"`
}

func (r *DescribeApiKeyListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeApiKeyListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Platform")
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "Filters")
	delete(f, "Sorts")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeApiKeyListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeApiKeyListResponseParams struct {
	// <p>API 密钥列表。</p>
	ApiKeySet []*ApiKeyDetail `json:"ApiKeySet,omitnil,omitempty" name:"ApiKeySet"`

	// <p>符合条件的 API 密钥总数。</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeApiKeyListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeApiKeyListResponseParams `json:"Response"`
}

func (r *DescribeApiKeyListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeApiKeyListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeApiKeyRequestParams struct {
	// <p>平台类型。当前支持填值：maas</p>
	Platform *string `json:"Platform,omitnil,omitempty" name:"Platform"`

	// <p>API 密钥 ID，与 ApiKey 至少需传入其一，优先使用 ApiKeyId。</p>
	ApiKeyId *string `json:"ApiKeyId,omitnil,omitempty" name:"ApiKeyId"`

	// <p>API 密钥明文，与 ApiKeyId 至少需传入其一。</p>
	ApiKey *string `json:"ApiKey,omitnil,omitempty" name:"ApiKey"`
}

type DescribeApiKeyRequest struct {
	*tchttp.BaseRequest
	
	// <p>平台类型。当前支持填值：maas</p>
	Platform *string `json:"Platform,omitnil,omitempty" name:"Platform"`

	// <p>API 密钥 ID，与 ApiKey 至少需传入其一，优先使用 ApiKeyId。</p>
	ApiKeyId *string `json:"ApiKeyId,omitnil,omitempty" name:"ApiKeyId"`

	// <p>API 密钥明文，与 ApiKeyId 至少需传入其一。</p>
	ApiKey *string `json:"ApiKey,omitnil,omitempty" name:"ApiKey"`
}

func (r *DescribeApiKeyRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeApiKeyRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Platform")
	delete(f, "ApiKeyId")
	delete(f, "ApiKey")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeApiKeyRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeApiKeyResponseParams struct {
	// <p>API 密钥 ID。</p>
	ApiKeyId *string `json:"ApiKeyId,omitnil,omitempty" name:"ApiKeyId"`

	// <p>名称。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>API 密钥值（明文）。</p>
	ApiKey *string `json:"ApiKey,omitnil,omitempty" name:"ApiKey"`

	// <p>备注。</p>
	Remark *string `json:"Remark,omitnil,omitempty" name:"Remark"`

	// <p>平台类型。枚举：maas</p>
	Platform *string `json:"Platform,omitnil,omitempty" name:"Platform"`

	// <p>主账号。</p>
	Uin *string `json:"Uin,omitnil,omitempty" name:"Uin"`

	// <p>子账号。</p>
	SubUin *string `json:"SubUin,omitnil,omitempty" name:"SubUin"`

	// <p>状态。取值：enable（启用）、disable（禁用）。</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>绑定类型。取值：all（全部模型和接入点）、model_all_endpoint_custom（全部模型+自定义接入点）、model_custom_endpoint_all（自定义模型+全部接入点）、model_custom_endpoint_custom（自定义模型+自定义接入点）。</p>
	BindType *string `json:"BindType,omitnil,omitempty" name:"BindType"`

	// <p>创建时间。格式：YYYY-MM-DD HH:mm:ss。</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>更新时间。格式：YYYY-MM-DD HH:mm:ss。</p>
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// <p>应用 ID。</p>
	AppId *string `json:"AppId,omitnil,omitempty" name:"AppId"`

	// <p>是否可编辑。true 表示可编辑，false 表示不可编辑。</p>
	Editable *bool `json:"Editable,omitnil,omitempty" name:"Editable"`

	// <p>绑定资源列表，区分 endpoint 和 model 类型。</p>
	BindingItems []*BindingItem `json:"BindingItems,omitnil,omitempty" name:"BindingItems"`

	// <p>IP 白名单列表。支持 IPv4和 CIDR 格式。空数组表示不限制 IP。</p>
	IpWhitelist []*string `json:"IpWhitelist,omitnil,omitempty" name:"IpWhitelist"`

	// <p>当Platform为maas时该字段为空</p>
	Creator *string `json:"Creator,omitnil,omitempty" name:"Creator"`

	// <p>Token 限额多维度信息。未配置限额时不返回该字段。</p>
	QuotaSet []*QuotaInfo `json:"QuotaSet,omitnil,omitempty" name:"QuotaSet"`

	// <p>Token 限额状态。空字符串表示未配置任何限额包；active 表示已配置且当前可用；inactive 表示已配置但额度耗尽</p>
	QuotaStatus *string `json:"QuotaStatus,omitnil,omitempty" name:"QuotaStatus"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeApiKeyResponse struct {
	*tchttp.BaseResponse
	Response *DescribeApiKeyResponseParams `json:"Response"`
}

func (r *DescribeApiKeyResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeApiKeyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeEndpointRequestParams struct {
	// <p>推理服务 ID。可通过 DescribeEndpointList 接口获取。</p>
	EndpointId *string `json:"EndpointId,omitnil,omitempty" name:"EndpointId"`
}

type DescribeEndpointRequest struct {
	*tchttp.BaseRequest
	
	// <p>推理服务 ID。可通过 DescribeEndpointList 接口获取。</p>
	EndpointId *string `json:"EndpointId,omitnil,omitempty" name:"EndpointId"`
}

func (r *DescribeEndpointRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeEndpointRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "EndpointId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeEndpointRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeEndpointResponseParams struct {
	// <p>推理服务详情。</p>
	Endpoint *EndpointDetail `json:"Endpoint,omitnil,omitempty" name:"Endpoint"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeEndpointResponse struct {
	*tchttp.BaseResponse
	Response *DescribeEndpointResponseParams `json:"Response"`
}

func (r *DescribeEndpointResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeEndpointResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeGlossariesRequestParams struct {
	// 返回数量。默认为 20，最大值为 100。
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 偏移量。默认为 0。
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 过滤条件列表。支持的过滤字段：GlossaryId（术语库 ID）、Name（名称）、Source（源语言代码）、Target（目标语言代码）。
	Filters []*RequestFilter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 排序条件列表。支持的排序字段：CreatedTime（创建时间）、UpdatedTime（更新时间）。
	Sorts []*RequestSort `json:"Sorts,omitnil,omitempty" name:"Sorts"`
}

type DescribeGlossariesRequest struct {
	*tchttp.BaseRequest
	
	// 返回数量。默认为 20，最大值为 100。
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 偏移量。默认为 0。
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 过滤条件列表。支持的过滤字段：GlossaryId（术语库 ID）、Name（名称）、Source（源语言代码）、Target（目标语言代码）。
	Filters []*RequestFilter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 排序条件列表。支持的排序字段：CreatedTime（创建时间）、UpdatedTime（更新时间）。
	Sorts []*RequestSort `json:"Sorts,omitnil,omitempty" name:"Sorts"`
}

func (r *DescribeGlossariesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeGlossariesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "Filters")
	delete(f, "Sorts")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeGlossariesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeGlossariesResponseParams struct {
	// 术语库列表。
	Items []*GlossaryItem `json:"Items,omitnil,omitempty" name:"Items"`

	// 符合条件的术语库总数。
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 当前页码。
	Current *int64 `json:"Current,omitnil,omitempty" name:"Current"`

	// 每页大小。
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeGlossariesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeGlossariesResponseParams `json:"Response"`
}

func (r *DescribeGlossariesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeGlossariesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeGlossaryEntriesRequestParams struct {
	// 术语库 ID。可通过 DescribeGlossaries 接口获取。
	GlossaryId *string `json:"GlossaryId,omitnil,omitempty" name:"GlossaryId"`

	// 页码。默认为 1。
	Page *int64 `json:"Page,omitnil,omitempty" name:"Page"`

	// 每页大小。默认为 20，最大值为 200。
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`
}

type DescribeGlossaryEntriesRequest struct {
	*tchttp.BaseRequest
	
	// 术语库 ID。可通过 DescribeGlossaries 接口获取。
	GlossaryId *string `json:"GlossaryId,omitnil,omitempty" name:"GlossaryId"`

	// 页码。默认为 1。
	Page *int64 `json:"Page,omitnil,omitempty" name:"Page"`

	// 每页大小。默认为 20，最大值为 200。
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`
}

func (r *DescribeGlossaryEntriesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeGlossaryEntriesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GlossaryId")
	delete(f, "Page")
	delete(f, "PageSize")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeGlossaryEntriesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeGlossaryEntriesResponseParams struct {
	// 术语条目列表。
	Entries []*GlossaryEntryItem `json:"Entries,omitnil,omitempty" name:"Entries"`

	// 符合条件的术语条目总数。
	Total *int64 `json:"Total,omitnil,omitempty" name:"Total"`

	// 当前页码。
	Page *int64 `json:"Page,omitnil,omitempty" name:"Page"`

	// 每页大小。
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeGlossaryEntriesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeGlossaryEntriesResponseParams `json:"Response"`
}

func (r *DescribeGlossaryEntriesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeGlossaryEntriesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeModelCapabilityListRequestParams struct {
	// <p>API 来源。取值：Model（模型广场）、ApiKey（推理服务）。默认值为 Model。</p>
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`

	// <p>模型 ID，不传则查询所有能力，传入则查询指定模型的能力。可通过 DescribeModelList 接口获取。</p>
	ModelId *string `json:"ModelId,omitnil,omitempty" name:"ModelId"`

	// <p>返回数量，默认为 20，最大值为 100。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>偏移量，默认为 0。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>过滤条件列表。支持的过滤字段：CapabilityName。</p>
	Filters []*RequestFilter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>排序条件列表。</p>
	Sorts []*RequestSort `json:"Sorts,omitnil,omitempty" name:"Sorts"`
}

type DescribeModelCapabilityListRequest struct {
	*tchttp.BaseRequest
	
	// <p>API 来源。取值：Model（模型广场）、ApiKey（推理服务）。默认值为 Model。</p>
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`

	// <p>模型 ID，不传则查询所有能力，传入则查询指定模型的能力。可通过 DescribeModelList 接口获取。</p>
	ModelId *string `json:"ModelId,omitnil,omitempty" name:"ModelId"`

	// <p>返回数量，默认为 20，最大值为 100。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>偏移量，默认为 0。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>过滤条件列表。支持的过滤字段：CapabilityName。</p>
	Filters []*RequestFilter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>排序条件列表。</p>
	Sorts []*RequestSort `json:"Sorts,omitnil,omitempty" name:"Sorts"`
}

func (r *DescribeModelCapabilityListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeModelCapabilityListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Source")
	delete(f, "ModelId")
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "Filters")
	delete(f, "Sorts")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeModelCapabilityListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeModelCapabilityListResponseParams struct {
	// <p>能力列表。</p>
	CapabilitySet []*ModelCapability `json:"CapabilitySet,omitnil,omitempty" name:"CapabilitySet"`

	// <p>符合条件的能力总数。</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeModelCapabilityListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeModelCapabilityListResponseParams `json:"Response"`
}

func (r *DescribeModelCapabilityListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeModelCapabilityListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeModelEndpointListRequestParams struct {
	// <p>偏移量，从 0 开始，默认为 0。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>每页返回数量，默认为 20，最大值为 100。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>过滤条件列表。支持的过滤字段：Status（状态，取值 ACTIVE/INACTIVE）、ChargeType（计费方式，取值 FREE/TOKEN）、RequestSource（创建来源，取值 MC/GW）、ModelName（模型名称）、ModelId（模型 ID）、PaymentEnabled（是否已开启后付费，取值 true/false）。</p>
	Filters []*RequestFilter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>排序条件列表。支持的排序字段：CreatedTime、UpdatedTime。不传时使用默认排序规则。</p>
	Sorts []*RequestSort `json:"Sorts,omitnil,omitempty" name:"Sorts"`
}

type DescribeModelEndpointListRequest struct {
	*tchttp.BaseRequest
	
	// <p>偏移量，从 0 开始，默认为 0。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>每页返回数量，默认为 20，最大值为 100。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>过滤条件列表。支持的过滤字段：Status（状态，取值 ACTIVE/INACTIVE）、ChargeType（计费方式，取值 FREE/TOKEN）、RequestSource（创建来源，取值 MC/GW）、ModelName（模型名称）、ModelId（模型 ID）、PaymentEnabled（是否已开启后付费，取值 true/false）。</p>
	Filters []*RequestFilter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>排序条件列表。支持的排序字段：CreatedTime、UpdatedTime。不传时使用默认排序规则。</p>
	Sorts []*RequestSort `json:"Sorts,omitnil,omitempty" name:"Sorts"`
}

func (r *DescribeModelEndpointListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeModelEndpointListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Filters")
	delete(f, "Sorts")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeModelEndpointListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeModelEndpointListResponseParams struct {
	// <p>模型接入点列表。</p>
	ModelEndpointSet []*ModelEndpointView `json:"ModelEndpointSet,omitnil,omitempty" name:"ModelEndpointSet"`

	// <p>符合条件的总数。</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeModelEndpointListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeModelEndpointListResponseParams `json:"Response"`
}

func (r *DescribeModelEndpointListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeModelEndpointListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeModelListRequestParams struct {
	// <p>模型 ID 列表。最多支持 10 个，不支持重复。</p>
	ModelIds []*string `json:"ModelIds,omitnil,omitempty" name:"ModelIds"`

	// <p>模型名称列表。最多支持 10 个，不支持重复。</p>
	ModelNames []*string `json:"ModelNames,omitnil,omitempty" name:"ModelNames"`

	// <p>模型类型列表，筛选指定类型的模型。最多支持 10 个，不支持重复。取值：Text（文本）、Vision（视觉）、Multimodal（多模态）、Speech（语音）、Embedding（向量）。</p>
	ModelTypes []*string `json:"ModelTypes,omitnil,omitempty" name:"ModelTypes"`

	// <p>模型标签</p>
	Tags []*string `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>返回数量，默认为 20，最大值为 100。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>偏移量，默认为 0。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`
}

type DescribeModelListRequest struct {
	*tchttp.BaseRequest
	
	// <p>模型 ID 列表。最多支持 10 个，不支持重复。</p>
	ModelIds []*string `json:"ModelIds,omitnil,omitempty" name:"ModelIds"`

	// <p>模型名称列表。最多支持 10 个，不支持重复。</p>
	ModelNames []*string `json:"ModelNames,omitnil,omitempty" name:"ModelNames"`

	// <p>模型类型列表，筛选指定类型的模型。最多支持 10 个，不支持重复。取值：Text（文本）、Vision（视觉）、Multimodal（多模态）、Speech（语音）、Embedding（向量）。</p>
	ModelTypes []*string `json:"ModelTypes,omitnil,omitempty" name:"ModelTypes"`

	// <p>模型标签</p>
	Tags []*string `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>返回数量，默认为 20，最大值为 100。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>偏移量，默认为 0。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`
}

func (r *DescribeModelListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeModelListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ModelIds")
	delete(f, "ModelNames")
	delete(f, "ModelTypes")
	delete(f, "Tags")
	delete(f, "Limit")
	delete(f, "Offset")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeModelListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeModelListResponseParams struct {
	// <p>模型列表。</p>
	ModelSet []*Model `json:"ModelSet,omitnil,omitempty" name:"ModelSet"`

	// <p>符合条件的模型总数。</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeModelListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeModelListResponseParams `json:"Response"`
}

func (r *DescribeModelListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeModelListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeModelQuotaRequestParams struct {
	// <p>模型 ID。可通过 DescribeModelList 获取。</p>
	ModelId *string `json:"ModelId,omitnil,omitempty" name:"ModelId"`
}

type DescribeModelQuotaRequest struct {
	*tchttp.BaseRequest
	
	// <p>模型 ID。可通过 DescribeModelList 获取。</p>
	ModelId *string `json:"ModelId,omitnil,omitempty" name:"ModelId"`
}

func (r *DescribeModelQuotaRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeModelQuotaRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ModelId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeModelQuotaRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeModelQuotaResponseParams struct {
	// <p>模型 ID。</p>
	ModelId *string `json:"ModelId,omitnil,omitempty" name:"ModelId"`

	// <p>TPM 限制（Tokens Per Minute）。模型无配额配置时不返回此字段。</p>
	TPMLimit *int64 `json:"TPMLimit,omitnil,omitempty" name:"TPMLimit"`

	// <p>RPM 限制（Request Per Minute）。模型无配额配置时不返回此字段。</p>
	RPMLimit *int64 `json:"RPMLimit,omitnil,omitempty" name:"RPMLimit"`

	// <p>TPM 保障包 input 配额</p>
	TPMInputQuotaLimit *int64 `json:"TPMInputQuotaLimit,omitnil,omitempty" name:"TPMInputQuotaLimit"`

	// <p>TPM 保障包 output 配额</p>
	TPMOutputQuotaLimit *int64 `json:"TPMOutputQuotaLimit,omitnil,omitempty" name:"TPMOutputQuotaLimit"`

	// <p>TPM 预留 input 配额</p>
	TPMInputReserveLimit *int64 `json:"TPMInputReserveLimit,omitnil,omitempty" name:"TPMInputReserveLimit"`

	// <p>TPM 预留 output 配额</p>
	TPMOutputReserveLimit *int64 `json:"TPMOutputReserveLimit,omitnil,omitempty" name:"TPMOutputReserveLimit"`

	// <p>TPM 预留后付费 input 配额</p>
	TPMInputReservePostPaidLimit *int64 `json:"TPMInputReservePostPaidLimit,omitnil,omitempty" name:"TPMInputReservePostPaidLimit"`

	// <p>TPM 预留后付费 output 配额</p>
	TPMOutputReservePostPaidLimit *int64 `json:"TPMOutputReservePostPaidLimit,omitnil,omitempty" name:"TPMOutputReservePostPaidLimit"`

	// <p>是否开通 Flex 低优模式</p>
	FlexEnabled *bool `json:"FlexEnabled,omitnil,omitempty" name:"FlexEnabled"`

	// <p>当前用户该模型生效的 Flex TPM 额度</p>
	FlexTpmLimit *int64 `json:"FlexTpmLimit,omitnil,omitempty" name:"FlexTpmLimit"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeModelQuotaResponse struct {
	*tchttp.BaseResponse
	Response *DescribeModelQuotaResponseParams `json:"Response"`
}

func (r *DescribeModelQuotaResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeModelQuotaResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTokenPlanApiKeyListRequestParams struct {
	// 套餐 ID。可通过DescribeTokenPlanList接口获取。
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`

	// 分页查询偏移量，默认为 0。
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页查询返回数量，默认为 20，最大值为 100。
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 分页查询过滤条件列表。支持的过滤字段：ApiKeyId （API Key ID）、Name （API Key 名称）、Status （API Key是否可用）、StopReason （API Key停用原因）、UseStatus （API Key用户侧开关）。
	Filters []*RequestFilter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 分页查询排序条件列表。支持的排序字段：CreatedAt（创建时间）、UpdatedAt（更新时间）。默认按 CreatedAt 降序。
	Sorts []*RequestSort `json:"Sorts,omitnil,omitempty" name:"Sorts"`
}

type DescribeTokenPlanApiKeyListRequest struct {
	*tchttp.BaseRequest
	
	// 套餐 ID。可通过DescribeTokenPlanList接口获取。
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`

	// 分页查询偏移量，默认为 0。
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页查询返回数量，默认为 20，最大值为 100。
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 分页查询过滤条件列表。支持的过滤字段：ApiKeyId （API Key ID）、Name （API Key 名称）、Status （API Key是否可用）、StopReason （API Key停用原因）、UseStatus （API Key用户侧开关）。
	Filters []*RequestFilter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 分页查询排序条件列表。支持的排序字段：CreatedAt（创建时间）、UpdatedAt（更新时间）。默认按 CreatedAt 降序。
	Sorts []*RequestSort `json:"Sorts,omitnil,omitempty" name:"Sorts"`
}

func (r *DescribeTokenPlanApiKeyListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTokenPlanApiKeyListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TeamId")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Filters")
	delete(f, "Sorts")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeTokenPlanApiKeyListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTokenPlanApiKeyListResponseParams struct {
	// API Key 列表。
	ApiKeySet []*TokenPlanApiKeyListItem `json:"ApiKeySet,omitnil,omitempty" name:"ApiKeySet"`

	// API Key总数量。
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeTokenPlanApiKeyListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeTokenPlanApiKeyListResponseParams `json:"Response"`
}

func (r *DescribeTokenPlanApiKeyListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTokenPlanApiKeyListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTokenPlanApiKeyRequestParams struct {
	// API Key ID。可通过DescribeTokenPlanApiKeyList接口获取。
	ApiKeyId *string `json:"ApiKeyId,omitnil,omitempty" name:"ApiKeyId"`
}

type DescribeTokenPlanApiKeyRequest struct {
	*tchttp.BaseRequest
	
	// API Key ID。可通过DescribeTokenPlanApiKeyList接口获取。
	ApiKeyId *string `json:"ApiKeyId,omitnil,omitempty" name:"ApiKeyId"`
}

func (r *DescribeTokenPlanApiKeyRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTokenPlanApiKeyRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ApiKeyId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeTokenPlanApiKeyRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTokenPlanApiKeyResponseParams struct {
	// API Key 详情信息。
	ApiKey *TokenPlanApiKeyInfo `json:"ApiKey,omitnil,omitempty" name:"ApiKey"`

	// API Key 额度及用量信息。
	Balance *SubPackageBalance `json:"Balance,omitnil,omitempty" name:"Balance"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeTokenPlanApiKeyResponse struct {
	*tchttp.BaseResponse
	Response *DescribeTokenPlanApiKeyResponseParams `json:"Response"`
}

func (r *DescribeTokenPlanApiKeyResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTokenPlanApiKeyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTokenPlanApiKeySecretRequestParams struct {
	// API Key ID。可通过DescribeTokenPlanApiKeyList接口获取。
	ApiKeyId *string `json:"ApiKeyId,omitnil,omitempty" name:"ApiKeyId"`
}

type DescribeTokenPlanApiKeySecretRequest struct {
	*tchttp.BaseRequest
	
	// API Key ID。可通过DescribeTokenPlanApiKeyList接口获取。
	ApiKeyId *string `json:"ApiKeyId,omitnil,omitempty" name:"ApiKeyId"`
}

func (r *DescribeTokenPlanApiKeySecretRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTokenPlanApiKeySecretRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ApiKeyId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeTokenPlanApiKeySecretRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTokenPlanApiKeySecretResponseParams struct {
	// APIKey ID。
	ApiKeyId *string `json:"ApiKeyId,omitnil,omitempty" name:"ApiKeyId"`

	// APIKey 密钥值（明文）。请妥善保管。
	ApiKey *string `json:"ApiKey,omitnil,omitempty" name:"ApiKey"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeTokenPlanApiKeySecretResponse struct {
	*tchttp.BaseResponse
	Response *DescribeTokenPlanApiKeySecretResponseParams `json:"Response"`
}

func (r *DescribeTokenPlanApiKeySecretResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTokenPlanApiKeySecretResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTokenPlanApiKeyUsageDetailRequestParams struct {
	// 套餐 ID。可通过DescribeTokenPlanList接口获取。
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`

	// 起始时间，RFC3339 格式。不传默认为结束时间前 15 分钟。
	From *string `json:"From,omitnil,omitempty" name:"From"`

	// 结束时间，RFC3339 格式。不传默认为当前时间。
	To *string `json:"To,omitnil,omitempty" name:"To"`

	// 排序方式。取值：asc（升序）、desc（降序），默认为 desc。
	Sort *string `json:"Sort,omitnil,omitempty" name:"Sort"`

	// 返回条数，默认为 20，最大值为 100。
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 翻页上下文，首次查询不传，后续传入上次返回的 Context，直到 ListOver 为 true。
	Context *string `json:"Context,omitnil,omitempty" name:"Context"`

	// 按 API Key ID 精确过滤。最大 128 字符。与 ApiKeyName 至少需传入其一，都传时以 ApiKeyId 为准。可通过 DescribeTokenPlanApiKeyList 接口获取。
	ApiKeyId *string `json:"ApiKeyId,omitnil,omitempty" name:"ApiKeyId"`

	// 按 API Key 名称模糊过滤。最大 64 字符。与 ApiKeyId 至少需传入其一，都传时以 ApiKeyId 为准。
	ApiKeyName *string `json:"ApiKeyName,omitnil,omitempty" name:"ApiKeyName"`

	// 按模型 ID (Model ID) 精确过滤。需要按模型名称过滤时传入该字段。
	ModelName *string `json:"ModelName,omitnil,omitempty" name:"ModelName"`
}

type DescribeTokenPlanApiKeyUsageDetailRequest struct {
	*tchttp.BaseRequest
	
	// 套餐 ID。可通过DescribeTokenPlanList接口获取。
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`

	// 起始时间，RFC3339 格式。不传默认为结束时间前 15 分钟。
	From *string `json:"From,omitnil,omitempty" name:"From"`

	// 结束时间，RFC3339 格式。不传默认为当前时间。
	To *string `json:"To,omitnil,omitempty" name:"To"`

	// 排序方式。取值：asc（升序）、desc（降序），默认为 desc。
	Sort *string `json:"Sort,omitnil,omitempty" name:"Sort"`

	// 返回条数，默认为 20，最大值为 100。
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 翻页上下文，首次查询不传，后续传入上次返回的 Context，直到 ListOver 为 true。
	Context *string `json:"Context,omitnil,omitempty" name:"Context"`

	// 按 API Key ID 精确过滤。最大 128 字符。与 ApiKeyName 至少需传入其一，都传时以 ApiKeyId 为准。可通过 DescribeTokenPlanApiKeyList 接口获取。
	ApiKeyId *string `json:"ApiKeyId,omitnil,omitempty" name:"ApiKeyId"`

	// 按 API Key 名称模糊过滤。最大 64 字符。与 ApiKeyId 至少需传入其一，都传时以 ApiKeyId 为准。
	ApiKeyName *string `json:"ApiKeyName,omitnil,omitempty" name:"ApiKeyName"`

	// 按模型 ID (Model ID) 精确过滤。需要按模型名称过滤时传入该字段。
	ModelName *string `json:"ModelName,omitnil,omitempty" name:"ModelName"`
}

func (r *DescribeTokenPlanApiKeyUsageDetailRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTokenPlanApiKeyUsageDetailRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TeamId")
	delete(f, "From")
	delete(f, "To")
	delete(f, "Sort")
	delete(f, "Limit")
	delete(f, "Context")
	delete(f, "ApiKeyId")
	delete(f, "ApiKeyName")
	delete(f, "ModelName")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeTokenPlanApiKeyUsageDetailRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTokenPlanApiKeyUsageDetailResponseParams struct {
	// 翻页上下文，传入下一次请求的 Context 参数继续翻页。
	Context *string `json:"Context,omitnil,omitempty" name:"Context"`

	// 是否已到末尾，为 true 时无需继续翻页。
	ListOver *bool `json:"ListOver,omitnil,omitempty" name:"ListOver"`

	// 调用明细列表。
	List []*UsageDetailItem `json:"List,omitnil,omitempty" name:"List"`

	// 	 套餐类型。取值：enterprise（企业版专业套餐）、enterprise-auto（企业版轻享套餐）
	ProductType *string `json:"ProductType,omitnil,omitempty" name:"ProductType"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeTokenPlanApiKeyUsageDetailResponse struct {
	*tchttp.BaseResponse
	Response *DescribeTokenPlanApiKeyUsageDetailResponseParams `json:"Response"`
}

func (r *DescribeTokenPlanApiKeyUsageDetailResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTokenPlanApiKeyUsageDetailResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTokenPlanListRequestParams struct {
	// 分页查询偏移量，默认为 0。
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页查询返回数量，默认为 20，最大值为 100。
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 分页查询过滤条件列表。支持的过滤字段：TeamId（套餐 ID）、Name（套餐名称）、StopReason（关停原因）、ProductType（套餐类型）。
	Filters []*RequestFilter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 排序条件列表。支持的排序字段：CreatedAt（创建时间）、UpdatedAt（更新时间）。默认按 CreatedAt 降序。
	Sorts []*RequestSort `json:"Sorts,omitnil,omitempty" name:"Sorts"`
}

type DescribeTokenPlanListRequest struct {
	*tchttp.BaseRequest
	
	// 分页查询偏移量，默认为 0。
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页查询返回数量，默认为 20，最大值为 100。
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 分页查询过滤条件列表。支持的过滤字段：TeamId（套餐 ID）、Name（套餐名称）、StopReason（关停原因）、ProductType（套餐类型）。
	Filters []*RequestFilter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 排序条件列表。支持的排序字段：CreatedAt（创建时间）、UpdatedAt（更新时间）。默认按 CreatedAt 降序。
	Sorts []*RequestSort `json:"Sorts,omitnil,omitempty" name:"Sorts"`
}

func (r *DescribeTokenPlanListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTokenPlanListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Filters")
	delete(f, "Sorts")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeTokenPlanListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTokenPlanListResponseParams struct {
	// 套餐列表。
	TokenPlanSet []*TokenPlanListItem `json:"TokenPlanSet,omitnil,omitempty" name:"TokenPlanSet"`

	// 套餐总数量。
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeTokenPlanListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeTokenPlanListResponseParams `json:"Response"`
}

func (r *DescribeTokenPlanListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTokenPlanListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTokenPlanPersonalPackageRequestParams struct {
	// <p>产品类型。取值：personal（个人版）、personal-hunyuan（个人版混元）。</p>
	ProductType *string `json:"ProductType,omitnil,omitempty" name:"ProductType"`
}

type DescribeTokenPlanPersonalPackageRequest struct {
	*tchttp.BaseRequest
	
	// <p>产品类型。取值：personal（个人版）、personal-hunyuan（个人版混元）。</p>
	ProductType *string `json:"ProductType,omitnil,omitempty" name:"ProductType"`
}

func (r *DescribeTokenPlanPersonalPackageRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTokenPlanPersonalPackageRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ProductType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeTokenPlanPersonalPackageRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTokenPlanPersonalPackageResponseParams struct {
	// <p>产品类型。</p>
	ProductType *string `json:"ProductType,omitnil,omitempty" name:"ProductType"`

	// <p>套餐状态。取值：active（生效中）、processing（处理中）、failed（创建失败）、isolated（隔离/欠费）、destroyed（已销毁）、used_up（额度用尽）、stopped（已停止）、unpurchased（未购买）。</p>
	PackageStatus *string `json:"PackageStatus,omitnil,omitempty" name:"PackageStatus"`

	// <p>计费资源ID</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>总额度，计量单位：积分（Credits）。</p>
	TotalCredits *string `json:"TotalCredits,omitnil,omitempty" name:"TotalCredits"`

	// <p>已使用额度，计量单位：积分（Credits）。</p>
	TotalUsed *string `json:"TotalUsed,omitnil,omitempty" name:"TotalUsed"`

	// <p>单周期额度，计量单位：积分（Credits）。</p>
	CycleCredits *string `json:"CycleCredits,omitnil,omitempty" name:"CycleCredits"`

	// <p>总周期数。</p>
	TotalCycles *int64 `json:"TotalCycles,omitnil,omitempty" name:"TotalCycles"`

	// <p>当前周期序号。</p>
	CurrentCycle *int64 `json:"CurrentCycle,omitnil,omitempty" name:"CurrentCycle"`

	// <p>剩余周期数。</p>
	RemainCycles *int64 `json:"RemainCycles,omitnil,omitempty" name:"RemainCycles"`

	// <p>套餐生效时间，ISO 8601 格式。</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>套餐过期时间，ISO 8601 格式。</p>
	ExpireTime *string `json:"ExpireTime,omitnil,omitempty" name:"ExpireTime"`

	// <p>当前周期到期日，ISO 8601 格式。</p>
	PeriodEndDate *string `json:"PeriodEndDate,omitnil,omitempty" name:"PeriodEndDate"`

	// <p>自动续费标识。取值：0（未开启）、1（已开启）。</p>
	AutoRenewFlag *int64 `json:"AutoRenewFlag,omitnil,omitempty" name:"AutoRenewFlag"`

	// <p>输出token数</p><p>单位：tokens</p>
	OutputToken *int64 `json:"OutputToken,omitnil,omitempty" name:"OutputToken"`

	// <p>输入token数</p><p>单位：token</p>
	InputToken *int64 `json:"InputToken,omitnil,omitempty" name:"InputToken"`

	// <p>缓存命中token数</p><p>单位：token</p>
	CacheToken *int64 `json:"CacheToken,omitnil,omitempty" name:"CacheToken"`

	// <p>写缓存（5 分钟 TTL）Token 用量</p>
	CacheWrite5mToken *int64 `json:"CacheWrite5mToken,omitnil,omitempty" name:"CacheWrite5mToken"`

	// <p>写缓存（1 小时 TTL）Token 用量</p>
	CacheWrite1hToken *int64 `json:"CacheWrite1hToken,omitnil,omitempty" name:"CacheWrite1hToken"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeTokenPlanPersonalPackageResponse struct {
	*tchttp.BaseResponse
	Response *DescribeTokenPlanPersonalPackageResponseParams `json:"Response"`
}

func (r *DescribeTokenPlanPersonalPackageResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTokenPlanPersonalPackageResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTokenPlanRequestParams struct {
	// <p>套餐 ID。可通过 DescribeTokenPlanList 接口获取。</p>
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`
}

type DescribeTokenPlanRequest struct {
	*tchttp.BaseRequest
	
	// <p>套餐 ID。可通过 DescribeTokenPlanList 接口获取。</p>
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`
}

func (r *DescribeTokenPlanRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTokenPlanRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TeamId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeTokenPlanRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTokenPlanResponseParams struct {
	// <p>套餐 ID。</p>
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`

	// <p>套餐名称。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>主账号 APP ID。</p>
	AppId *string `json:"AppId,omitnil,omitempty" name:"AppId"`

	// <p>主账号 UIN。</p>
	Uin *string `json:"Uin,omitnil,omitempty" name:"Uin"`

	// <p>状态。取值：enable（启用）、disable（停用）。</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>关停原因。取值：NORMAL（套餐正常）、ISOLATED（隔离/欠费）、FROZEN（冻结）、EXHAUSTED（额度耗尽）、DESTROYED（已销毁）。</p>
	StopReason *string `json:"StopReason,omitnil,omitempty" name:"StopReason"`

	// <p>可创建APIKey 上限。</p>
	ApiKeyMax *int64 `json:"ApiKeyMax,omitnil,omitempty" name:"ApiKeyMax"`

	// <p>云计费预付费资源包 ID。</p>
	PrepayResourceID *string `json:"PrepayResourceID,omitnil,omitempty" name:"PrepayResourceID"`

	// <p>创建人，子账号创建的套餐将展示子账号UIN。</p>
	Creator *string `json:"Creator,omitnil,omitempty" name:"Creator"`

	// <p>创建时间。</p>
	CreatedAt *string `json:"CreatedAt,omitnil,omitempty" name:"CreatedAt"`

	// <p>更新时间。</p>
	UpdatedAt *string `json:"UpdatedAt,omitnil,omitempty" name:"UpdatedAt"`

	// <p>套餐包基本信息</p>
	PackageInfo *TokenPlanPackageInfo `json:"PackageInfo,omitnil,omitempty" name:"PackageInfo"`

	// <p>自动续费标识。取值：0（手动续费）、1（自动续费）、2（明确不自动续费）。未绑定预付费资源时不返回。</p>
	AutoRenewFlag *int64 `json:"AutoRenewFlag,omitnil,omitempty" name:"AutoRenewFlag"`

	// <p>降配预检信息</p>
	DowngradeSpec *TokenPlanDowngradeSpec `json:"DowngradeSpec,omitnil,omitempty" name:"DowngradeSpec"`

	// <p>当前已创建的 API Key 数量</p>
	ApiKeyCount *int64 `json:"ApiKeyCount,omitnil,omitempty" name:"ApiKeyCount"`

	// <p>当前周期 Token 用量明细</p>
	TokenSummary *TokenSummary `json:"TokenSummary,omitnil,omitempty" name:"TokenSummary"`

	// <p>套餐类型。取值：enterprise（企业版专业套餐）、enterprise-auto（企业版轻享套餐）</p>
	ProductType *string `json:"ProductType,omitnil,omitempty" name:"ProductType"`

	// <p>套餐规格规则状态。取值：locked（已锁定，用 SpecChargeMin／SpecChargeStep 选档）、legacy（未记录规则，沿用账号配置）、error（读取失败，不得回退账号配置）。</p><p>枚举值：</p><ul><li>locked： 已锁定，用 SpecChargeMin／SpecChargeStep 选档</li><li>legacy： 未记录规则，沿用账号配置</li><li>error： 读取失败，不得回退账号配置</li></ul>
	SpecRuleStatus *string `json:"SpecRuleStatus,omitnil,omitempty" name:"SpecRuleStatus"`

	// <p>套餐购买时可锁定的最低规格，即该套餐可购买的最低积分额度。后续运营调整客户配置不影响本套餐。仅当 SpecRuleStatus 为 locked 时返回。</p><p>单位：积分</p>
	SpecChargeMin *int64 `json:"SpecChargeMin,omitnil,omitempty" name:"SpecChargeMin"`

	// <p>套餐购买时刻锁定的递增步长，即相邻两个合法档位之间的积分差值。后续运营调整客户配置不影响本套餐。仅当 SpecRuleStatus 为 locked 时返回。</p><p>单位：积分</p>
	SpecChargeStep *int64 `json:"SpecChargeStep,omitnil,omitempty" name:"SpecChargeStep"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeTokenPlanResponse struct {
	*tchttp.BaseResponse
	Response *DescribeTokenPlanResponseParams `json:"Response"`
}

func (r *DescribeTokenPlanResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTokenPlanResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeUsageRankListRequestParams struct {
	// <p>统计维度。取值：apikey（按 APIKey 统计）、endpoint（按接入点统计）、model（按模型统计）。</p>
	Dimension *string `json:"Dimension,omitnil,omitempty" name:"Dimension"`

	// <p>起始时间（闭区间），RFC3339 格式。</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>结束时间（开区间），RFC3339 格式。与 StartTime 的跨度最大 90 天。</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>指标族切换字段。</p><ul><li>tokens（默认）：Token 用量消耗（statistics=sum），支持 Dimension = apikey/endpoint/model</li><li>search：联网搜索调用次数（statistics=sum），仅支持 Dimension = model</li><li>apikey_usage: APIKey 锚定用量统计（某 APIKey 下按模型或接入点展开）（statistics=sum），支持 Dimension = endpoint/model</li><li>其他值返回 InvalidParameter。</li></ul>
	MetricType *string `json:"MetricType,omitnil,omitempty" name:"MetricType"`

	// <p>锚定对象，用于缩小统计范围「在哪个具体对象之内」，MetricType 为 apikey_usage 时必填。<br>各 MetricType 是否支持/如何使用 Anchor，见 MetricType 字段说明。</p>
	Anchor *string `json:"Anchor,omitnil,omitempty" name:"Anchor"`

	// <p>维度过滤值。空字符串表示查询全部对象，非空时仅查询指定单个对象（如指定 APIKey ID）。最大 256 字符。</p>
	Target *string `json:"Target,omitnil,omitempty" name:"Target"`

	// <p>统计粒度（秒）。取值：60、300、3600、86400。必须不小于跨度对应下限：跨度 ≤ 1 天 → 60；1 ~ 5 天 → 300；5 ~ 10 天 → 3600；&gt; 10 天 → 86400。仅 ShowAll=false 时使用。</p>
	Period *int64 `json:"Period,omitnil,omitempty" name:"Period"`

	// <p>翻页起点，从 0 起，默认 0。ShowAll=true 时忽略。页大小固定为 10。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>是否返回全量结果。</p><ul><li>false（默认）：按 Offset 分页返回 TopList（每页 10 条），每个对象包含<br>Series 时序点用于绘制曲线。</li><li>true：忽略 Offset，返回全量对象列表，不返回 Series（CSV 导出场景）。</li></ul>
	ShowAll *bool `json:"ShowAll,omitnil,omitempty" name:"ShowAll"`

	// <p>排序指标键（可选），具体值见响应 MetricKeys。为空时按 <code>MetricKeys[0]</code> 降序排序（tokens/apikey_usage 族为 TotalToken，search 族为 SearchRequestCount）。非法值返回 InvalidParameter。</p>
	SortKey *string `json:"SortKey,omitnil,omitempty" name:"SortKey"`
}

type DescribeUsageRankListRequest struct {
	*tchttp.BaseRequest
	
	// <p>统计维度。取值：apikey（按 APIKey 统计）、endpoint（按接入点统计）、model（按模型统计）。</p>
	Dimension *string `json:"Dimension,omitnil,omitempty" name:"Dimension"`

	// <p>起始时间（闭区间），RFC3339 格式。</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>结束时间（开区间），RFC3339 格式。与 StartTime 的跨度最大 90 天。</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>指标族切换字段。</p><ul><li>tokens（默认）：Token 用量消耗（statistics=sum），支持 Dimension = apikey/endpoint/model</li><li>search：联网搜索调用次数（statistics=sum），仅支持 Dimension = model</li><li>apikey_usage: APIKey 锚定用量统计（某 APIKey 下按模型或接入点展开）（statistics=sum），支持 Dimension = endpoint/model</li><li>其他值返回 InvalidParameter。</li></ul>
	MetricType *string `json:"MetricType,omitnil,omitempty" name:"MetricType"`

	// <p>锚定对象，用于缩小统计范围「在哪个具体对象之内」，MetricType 为 apikey_usage 时必填。<br>各 MetricType 是否支持/如何使用 Anchor，见 MetricType 字段说明。</p>
	Anchor *string `json:"Anchor,omitnil,omitempty" name:"Anchor"`

	// <p>维度过滤值。空字符串表示查询全部对象，非空时仅查询指定单个对象（如指定 APIKey ID）。最大 256 字符。</p>
	Target *string `json:"Target,omitnil,omitempty" name:"Target"`

	// <p>统计粒度（秒）。取值：60、300、3600、86400。必须不小于跨度对应下限：跨度 ≤ 1 天 → 60；1 ~ 5 天 → 300；5 ~ 10 天 → 3600；&gt; 10 天 → 86400。仅 ShowAll=false 时使用。</p>
	Period *int64 `json:"Period,omitnil,omitempty" name:"Period"`

	// <p>翻页起点，从 0 起，默认 0。ShowAll=true 时忽略。页大小固定为 10。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>是否返回全量结果。</p><ul><li>false（默认）：按 Offset 分页返回 TopList（每页 10 条），每个对象包含<br>Series 时序点用于绘制曲线。</li><li>true：忽略 Offset，返回全量对象列表，不返回 Series（CSV 导出场景）。</li></ul>
	ShowAll *bool `json:"ShowAll,omitnil,omitempty" name:"ShowAll"`

	// <p>排序指标键（可选），具体值见响应 MetricKeys。为空时按 <code>MetricKeys[0]</code> 降序排序（tokens/apikey_usage 族为 TotalToken，search 族为 SearchRequestCount）。非法值返回 InvalidParameter。</p>
	SortKey *string `json:"SortKey,omitnil,omitempty" name:"SortKey"`
}

func (r *DescribeUsageRankListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeUsageRankListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Dimension")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "MetricType")
	delete(f, "Anchor")
	delete(f, "Target")
	delete(f, "Period")
	delete(f, "Offset")
	delete(f, "ShowAll")
	delete(f, "SortKey")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeUsageRankListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeUsageRankListResponseParams struct {
	// <p>回填请求的统计维度。</p>
	Dimension *string `json:"Dimension,omitnil,omitempty" name:"Dimension"`

	// <p>回填请求的指标族：取值同入参 MetricType（tokens / search / apikey_usage）</p><p>枚举值：</p><ul><li>tokens： tokens</li></ul>
	MetricType *string `json:"MetricType,omitnil,omitempty" name:"MetricType"`

	// <p>本次响应中 Stats / Series / PageStats / TotalStats 实际包含的 metric key 列表，按MetricType 区分：<br>tokens=[TotalToken, InputTotalToken, OutputTotalToken, CacheTotalToken]<br>search=[SearchRequestCount,SearchCount]<br>apikey_usage=[TotalToken, InputTotalToken, OutputTotalToken, CacheTotalToken, RequestCount, RequestFailCount]</p>
	MetricKeys []*string `json:"MetricKeys,omitnil,omitempty" name:"MetricKeys"`

	// <p>视图（数据来源）</p>
	ViewName *string `json:"ViewName,omitnil,omitempty" name:"ViewName"`

	// <p>回填请求的统计粒度（秒）。ShowAll=true 时为 0。</p>
	Period *int64 `json:"Period,omitnil,omitempty" name:"Period"`

	// <p>回填请求的起始时间。</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>回填请求的结束时间。</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>全量对象数。</p>
	Total *int64 `json:"Total,omitnil,omitempty" name:"Total"`

	// <p>回填请求的翻页起点。ShowAll=true 时为 0。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>页大小，恒为 10。ShowAll=true 时为 Total。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>Series 数组对应的时间戳序列（Unix 秒）。ShowAll=true 时为空数组。</p>
	Timestamps []*int64 `json:"Timestamps,omitnil,omitempty" name:"Timestamps"`

	// <p>对象排行列表，按 SortKey 降序排序。ShowAll=false 时为当前页 10 个对象（含 Series）；ShowAll=true 时为全量对象（不含 Series，用于 CSV 导出）。</p>
	TopList []*UsageRankItem `json:"TopList,omitnil,omitempty" name:"TopList"`

	// <p>分页统计结果</p>
	PageStats *UsageStats `json:"PageStats,omitnil,omitempty" name:"PageStats"`

	// <p>总统计结果</p>
	TotalStats *UsageStats `json:"TotalStats,omitnil,omitempty" name:"TotalStats"`

	// <p>排序指标键</p>
	SortKey *string `json:"SortKey,omitnil,omitempty" name:"SortKey"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeUsageRankListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeUsageRankListResponseParams `json:"Response"`
}

func (r *DescribeUsageRankListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeUsageRankListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type EndpointCreateDetail struct {
	// <p>预付费包 id</p>
	PreResourceId *string `json:"PreResourceId,omitnil,omitempty" name:"PreResourceId"`
}

type EndpointDetail struct {
	// <p>推理服务 ID。</p>
	EndpointId *string `json:"EndpointId,omitnil,omitempty" name:"EndpointId"`

	// <p>所属企业空间 ID。</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>跨空间展开时的原始推理服务 ID；未展开时与 EndpointId 相同。</p>
	OriginEndpointId *string `json:"OriginEndpointId,omitnil,omitempty" name:"OriginEndpointId"`

	// <p>服务名称。</p>
	EndpointName *string `json:"EndpointName,omitnil,omitempty" name:"EndpointName"`

	// <p>模型名称。</p>
	ModelName *string `json:"ModelName,omitnil,omitempty" name:"ModelName"`

	// <p>模型 ID。</p>
	ModelId *string `json:"ModelId,omitnil,omitempty" name:"ModelId"`

	// <p>状态。取值：ACTIVE（使用中）、INACTIVE（停止中）。</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>服务类型。取值：TEXT_GENERATION（文本生成）、IMAGE_GENERATION（图片生成）、VIDEO_GENERATION（视频生成）。</p>
	ServiceType *string `json:"ServiceType,omitnil,omitempty" name:"ServiceType"`

	// <p>计费方式。取值：FREE（免费体验）、TOKEN（按 Token 计费）</p><p>枚举值：</p><ul><li>FREE： 免费体验</li><li>TOKEN： 按 Token 计费</li></ul>
	ChargeType *string `json:"ChargeType,omitnil,omitempty" name:"ChargeType"`

	// <p>是否开启付费计费。true 表示已开启付费资源包，false 表示仅使用免费额度。</p>
	PaymentEnabled *bool `json:"PaymentEnabled,omitnil,omitempty" name:"PaymentEnabled"`

	// <p>计费详情信息，JSON 格式字符串。不同 ChargeType 对应不同的 JSON 结构：</p><ul><li>免费额度信息（所有类型均可能包含）：{&quot;FreeQuota&quot;: {&quot;TotalQuota&quot;: 200, &quot;UsedQuota&quot;: 56, &quot;UsagePercent&quot;: 28, &quot;ExpireTime&quot;: &quot;2026-06-15T00:00:00Z&quot;}}</li><li>TPM 类型额外包含：{&quot;Tpm&quot;: {&quot;TpmInputLimit&quot;: 1000, &quot;TpmOutputLimit&quot;: 1000}}</li><li>其他类型：预留扩展。</li></ul>
	ChargeDetail *string `json:"ChargeDetail,omitnil,omitempty" name:"ChargeDetail"`

	// <p>停止原因。当状态为 INACTIVE 时返回。取值：FREE_QUOTA_EXHAUSTED（免费额度已用尽）、NO_FREE_PACKAGE（无可用免费包）、INSUFFICIENT_BALANCE（余额不足，格式为 INSUFFICIENT_BALANCE:&lt;待支付资源ID&gt;）、BILLING_ISOLATED（账户欠费隔离）、INTERNAL_ERROR（内部错误）。当值为 INSUFFICIENT_BALANCE 时，冒号后附带待支付的 TPM 包资源 ID，前端可据此引导用户前往对应订单页完成支付。</p>
	StopReason *string `json:"StopReason,omitnil,omitempty" name:"StopReason"`

	// <p>TPM（每分钟 Token 限流）。当推理服务未单独设置时，回退为关联模型的默认 TPM 值。</p>
	TPM *int64 `json:"TPM,omitnil,omitempty" name:"TPM"`

	// <p>自动调整配额</p>
	AutoAdjustQuota *int64 `json:"AutoAdjustQuota,omitnil,omitempty" name:"AutoAdjustQuota"`

	// <p>RPM（每分钟请求数限流）。当推理服务未单独设置时，回退为关联模型的默认 RPM 值。</p>
	RPM *int64 `json:"RPM,omitnil,omitempty" name:"RPM"`

	// <p>模型状态</p><p>枚举值：</p><ul><li>online： 在线</li><li>pre-offline： 预下线</li><li>discontinued： 停止新购</li><li>maintenance： 维护</li><li>offline： 下线</li></ul>
	ModelStatus *string `json:"ModelStatus,omitnil,omitempty" name:"ModelStatus"`

	// <p>是否参与夜间折扣。true 表示该接入点参与夜间时段折扣计费，false 表示不参与。</p>
	NightDiscountEnabled *bool `json:"NightDiscountEnabled,omitnil,omitempty" name:"NightDiscountEnabled"`
}

type GlossaryEntryInput struct {
	// 源语言术语。最大 1000 字符。
	SourceTerm *string `json:"SourceTerm,omitnil,omitempty" name:"SourceTerm"`

	// 目标语言术语。最大 1000 字符。
	TargetTerm *string `json:"TargetTerm,omitnil,omitempty" name:"TargetTerm"`
}

type GlossaryEntryItem struct {
	// 术语条目 ID。
	EntryId *string `json:"EntryId,omitnil,omitempty" name:"EntryId"`

	// 源语言术语。
	SourceTerm *string `json:"SourceTerm,omitnil,omitempty" name:"SourceTerm"`

	// 目标语言术语。
	TargetTerm *string `json:"TargetTerm,omitnil,omitempty" name:"TargetTerm"`

	// 更新时间。Unix 时间戳（毫秒）。
	UpdatedAt *int64 `json:"UpdatedAt,omitnil,omitempty" name:"UpdatedAt"`
}

type GlossaryItem struct {
	// 术语库 ID。
	GlossaryId *string `json:"GlossaryId,omitnil,omitempty" name:"GlossaryId"`

	// 术语库名称。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 术语库描述。
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 源语言代码。
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`

	// 目标语言代码。
	Target *string `json:"Target,omitnil,omitempty" name:"Target"`

	// 创建时间。
	CreatedTime *string `json:"CreatedTime,omitnil,omitempty" name:"CreatedTime"`

	// 更新时间。
	UpdatedTime *string `json:"UpdatedTime,omitnil,omitempty" name:"UpdatedTime"`
}

type Model struct {
	// <p>模型名称</p>
	ModelName *string `json:"ModelName,omitnil,omitempty" name:"ModelName"`

	// <p>模型 ID。</p>
	ModelId *string `json:"ModelId,omitnil,omitempty" name:"ModelId"`

	// <p>模型id别名列表</p>
	ExtraModelIds []*string `json:"ExtraModelIds,omitnil,omitempty" name:"ExtraModelIds"`

	// <p>模型显示名称。</p>
	DisplayName *string `json:"DisplayName,omitnil,omitempty" name:"DisplayName"`

	// <p>模型描述。</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>模型概要。</p>
	Summary *string `json:"Summary,omitnil,omitempty" name:"Summary"`

	// <p>模型类型。取值：Text（文本）、Vision（视觉）、Multimodal（多模态）、Speech（语音）、Embedding（向量）、Tool（多媒体工具）。</p><p>枚举值：</p><ul><li>Text： 语言模型</li><li>Vision： 视觉模型</li><li>Multimodal： 多模态模型</li><li>Speech： 语音模型</li><li>Embedding： 向量模型</li><li>Tool： 多媒体工具</li></ul>
	ModelType *string `json:"ModelType,omitnil,omitempty" name:"ModelType"`

	// <p>模型品牌。</p>
	Brand *string `json:"Brand,omitnil,omitempty" name:"Brand"`

	// <p>模型图标。</p>
	ModelImage *ModelImage `json:"ModelImage,omitnil,omitempty" name:"ModelImage"`

	// <p>模型供应商。</p>
	Provider *string `json:"Provider,omitnil,omitempty" name:"Provider"`

	// <p>markdown 原生内容的模型提供方详情</p>
	ProviderIntroduction *string `json:"ProviderIntroduction,omitnil,omitempty" name:"ProviderIntroduction"`

	// <p>模型状态。取值：online（上线）、pre-offline（预下线）、discontinued（停止新购）、maintenance（维护中）、offline（已下线）</p><p>枚举值：</p><ul><li>online ： 上线</li><li>pre-offline： 预下线</li><li>discontinued： 停止新购</li><li>maintenance： 维护中</li><li>offline： 下线</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>标签列表。</p>
	Tags []*string `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>计费信息列表。</p>
	ModelChargingInfo []*ModelChargingInfo `json:"ModelChargingInfo,omitnil,omitempty" name:"ModelChargingInfo"`

	// <p>模型规格。</p>
	ModelSpec *ModelSpec `json:"ModelSpec,omitnil,omitempty" name:"ModelSpec"`

	// <p>发布时间。</p>
	ReleaseAt *string `json:"ReleaseAt,omitnil,omitempty" name:"ReleaseAt"`

	// <p>推荐顺序，值越小排序越靠前。</p>
	RecommendWeight *int64 `json:"RecommendWeight,omitnil,omitempty" name:"RecommendWeight"`

	// <p>模型访问信息。包含模型在各站点和地域的可用性配置。为空时表示未配置地域信息，模型不可用。</p>
	ModelAccessInfo *ModelAccessInfo `json:"ModelAccessInfo,omitnil,omitempty" name:"ModelAccessInfo"`

	// <p>体验包信息。</p>
	FreeTrialInfo *ModelFreeTrialInfo `json:"FreeTrialInfo,omitnil,omitempty" name:"FreeTrialInfo"`

	// <p>模型下线时间，Status=pre-offline 时，会配置模型下线时间</p>
	OfflineAt *string `json:"OfflineAt,omitnil,omitempty" name:"OfflineAt"`

	// <p>停止新购时间</p>
	DiscontinuedAt *string `json:"DiscontinuedAt,omitnil,omitempty" name:"DiscontinuedAt"`
}

type ModelAccessInfo struct {
	// 各站点的地域可用性列表。为空时表示未配置地域信息，模型不可用。
	ModelSiteRegions []*ModelSiteRegion `json:"ModelSiteRegions,omitnil,omitempty" name:"ModelSiteRegions"`
}

type ModelCapability struct {
	// <p>能力标识。</p><p>枚举值：</p><ul><li>DeepThink： 深度思考</li><li>StructOutput： 结构化输出</li><li>WebSearch： 联网搜索</li><li>FunctionCall： Function Calling</li><li>InputText： 文本输入</li><li>InputImage： 图片输入</li><li>InputVideo： 视频输入</li><li>InputAudio： 音频输入</li><li>Input3DModelFile： 3D模型文件输入</li><li>InputFile： 文件输入</li><li>OutputText： 文本输出</li><li>OutputImage： 图片输出</li><li>OutputVideo： 视频输出</li><li>OutputAudio： 音频输出</li><li>Output3DModelFile： 3D模型文件输出</li><li>CompletionsAPI： Completions API</li><li>AnthropicAPI： Anthropic API</li><li>ResponsesAPI： Response API</li></ul>
	CapabilityName *string `json:"CapabilityName,omitnil,omitempty" name:"CapabilityName"`

	// <p>能力值。</p><p>枚举值：</p><ul><li>true： 支持</li></ul>
	CapabilityValue *string `json:"CapabilityValue,omitnil,omitempty" name:"CapabilityValue"`

	// <p>能力显示名称。</p>
	DisplayName *string `json:"DisplayName,omitnil,omitempty" name:"DisplayName"`

	// <p>能力描述。</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`
}

type ModelChargingInfo struct {
	// 计费类型。取值：Uniform（统一计费）、Tiered（阶梯计费）。
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 计费名称，阶梯计费时表示区间标识，统一计费为空。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 计费场景，用于区分同一产品不同功能的计费。
	Scenario *string `json:"Scenario,omitnil,omitempty" name:"Scenario"`

	// 计费条目列表，顺序即前端展示顺序。
	ChargingItems []*ModelChargingItem `json:"ChargingItems,omitnil,omitempty" name:"ChargingItems"`

	// 计费单位。取值：TOKEN（词元）、COUNT（次）、CREDIT（积分）、PICTURE（张）。
	ChargeUnit *string `json:"ChargeUnit,omitnil,omitempty" name:"ChargeUnit"`

	// 计费参考链接。
	Reference *string `json:"Reference,omitnil,omitempty" name:"Reference"`
}

type ModelChargingItem struct {
	// <p>价格维度标识。取值：Input（输入）、Output（输出）、Cache（缓存命中）、Thinking（思考）、BatchInput（批量输入）、BatchOutput（批量输出）、BatchCache（批量缓存命中）、ImageInput（输入图片）、ImageOutput（输出图片）、Search（搜索调用）。</p>
	PriceName *string `json:"PriceName,omitnil,omitempty" name:"PriceName"`

	// <p>价格维度展示名，后端直接提供当前语言文本（如 输入、Input），前端无需翻译。</p>
	DisplayName *string `json:"DisplayName,omitnil,omitempty" name:"DisplayName"`

	// <p>价格数值。</p>
	Price *string `json:"Price,omitnil,omitempty" name:"Price"`

	// <p>价格单位，后端直接提供当前语言文本（如 元/百万tokens、元/张、积分/次）。</p>
	PriceUnit *string `json:"PriceUnit,omitnil,omitempty" name:"PriceUnit"`

	// <p>高峰价格，为空表示无高峰定价</p>
	PeakPrice *string `json:"PeakPrice,omitnil,omitempty" name:"PeakPrice"`

	// <p>规格描述，例如视觉/语音类模型有值（如 有参考视频 540P、图生视频 首帧 720P、动作控制 1080P、有声-未指定音色），其他模型为空。</p>
	Specification *string `json:"Specification,omitnil,omitempty" name:"Specification"`

	// <p>Token 用量描述，例如视觉/语音类模型有值（如 第1秒 62,500 Tokens，后续每秒 15,625 Tokens），其他模型为空。</p>
	Usage *string `json:"Usage,omitnil,omitempty" name:"Usage"`

	// <p>参考费用/预估费用描述，例如视觉/语音类模型有值（如 第1秒 0.625 元，后续每秒 0.15625 元），其他模型为空。</p>
	ReferencePrice *string `json:"ReferencePrice,omitnil,omitempty" name:"ReferencePrice"`
}

type ModelEndpointView struct {
	// <p>推理服务 ID。网关默认创建的 id 与模型 id 相同；控制台自定义推理服务以 ep- 开头。</p>
	EndpointId *string `json:"EndpointId,omitnil,omitempty" name:"EndpointId"`

	// <p>推理服务名称。未激活时与 ModelId 相同。</p>
	EndpointName *string `json:"EndpointName,omitnil,omitempty" name:"EndpointName"`

	// <p>模型 ID。</p>
	ModelId *string `json:"ModelId,omitnil,omitempty" name:"ModelId"`

	// <p>模型id别名列表</p>
	ExtraModelIds []*string `json:"ExtraModelIds,omitnil,omitempty" name:"ExtraModelIds"`

	// <p>模型名称。</p>
	ModelName *string `json:"ModelName,omitnil,omitempty" name:"ModelName"`

	// <p>状态。取值：ACTIVE（运行中）、INACTIVE（已停止）。</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>模型状态</p><p>枚举值：</p><ul><li>online： 在线</li><li>pre-offline： 预下线</li><li>discontinued： 停止新购</li><li>maintenance： 维护中</li><li>offline： 下线</li></ul>
	ModelStatus *string `json:"ModelStatus,omitnil,omitempty" name:"ModelStatus"`

	// <p>模型计费单位（模型维度属性，区别于计费方式 ChargeType）。取值：TOKEN（词元）、COUNT（次）、CREDIT（积分）、PICTURE（张）。未激活时为空。</p>
	ModelChargeUnit *string `json:"ModelChargeUnit,omitnil,omitempty" name:"ModelChargeUnit"`

	// <p>服务类型。固定为 TEXT_GENERATION（文本生成）。</p>
	ServiceType *string `json:"ServiceType,omitnil,omitempty" name:"ServiceType"`

	// <p>计费方式。取值：FREE（免费体验）、TOKEN（按 Token 计费）。未激活时为空。</p>
	ChargeType *string `json:"ChargeType,omitnil,omitempty" name:"ChargeType"`

	// <p>是否已开启后付费。true 表示已开启，false 表示未开启。未激活时为 false。</p>
	PaymentEnabled *bool `json:"PaymentEnabled,omitnil,omitempty" name:"PaymentEnabled"`

	// <p>计费详情信息，JSON 格式字符串，包含免费额度用量等信息。未激活时为空。</p>
	ChargeDetail *string `json:"ChargeDetail,omitnil,omitempty" name:"ChargeDetail"`

	// <p>停止原因。当状态为 INACTIVE 时返回。取值：FREE_QUOTA_EXHAUSTED（免费额度已用尽）、NO_FREE_PACKAGE（无可用免费包）、INSUFFICIENT_BALANCE（余额不足）、BILLING_ISOLATED（账户欠费隔离）、INTERNAL_ERROR（内部错误）。</p>
	StopReason *string `json:"StopReason,omitnil,omitempty" name:"StopReason"`

	// <p>推理服务的 rpm 限制，没设置就按模型维度 rpm 限制展示</p>
	RPM *int64 `json:"RPM,omitnil,omitempty" name:"RPM"`

	// <p>推理服务的tpm 限制，没设置就按模型维度 tpm 限制展示</p>
	TPM *int64 `json:"TPM,omitnil,omitempty" name:"TPM"`

	// <p>模型图标。</p>
	ModelImage *ModelImage `json:"ModelImage,omitnil,omitempty" name:"ModelImage"`

	// <p>模型下线时间，Status=pre-offline 时，会配置模型下线时间</p>
	OfflineAt *string `json:"OfflineAt,omitnil,omitempty" name:"OfflineAt"`

	// <p>停止新购时间</p>
	DiscontinuedAt *string `json:"DiscontinuedAt,omitnil,omitempty" name:"DiscontinuedAt"`

	// <p>是否参与夜间折扣。true 表示该接入点参与夜间时段折扣计费，false 表示不参与。</p>
	NightDiscountEnabled *bool `json:"NightDiscountEnabled,omitnil,omitempty" name:"NightDiscountEnabled"`
}

type ModelFreeTrialInfo struct {
	// 推荐顺序，值越小排序越靠前。为空表示使用模型默认权重。
	RecommendWeight *int64 `json:"RecommendWeight,omitnil,omitempty" name:"RecommendWeight"`

	// 体验包容量大小。
	CapacitySize *int64 `json:"CapacitySize,omitnil,omitempty" name:"CapacitySize"`

	// 容量单位。取值：token。
	Unit *string `json:"Unit,omitnil,omitempty" name:"Unit"`

	// 有效期天数（如90天）。为空表示不限期。
	ValidityDays *int64 `json:"ValidityDays,omitnil,omitempty" name:"ValidityDays"`
}

type ModelImage struct {
	// 图标 URL。
	Url *string `json:"Url,omitnil,omitempty" name:"Url"`
}

type ModelSiteRegion struct {
	// 站点标识。取值：domestic（国内站）、international（国际站）。
	Site *string `json:"Site,omitnil,omitempty" name:"Site"`

	// 该站点下可用的地域列表，遵循腾讯云标准地域编码（如 ap-guangzhou、ap-beijing、ap-singapore、na-siliconvalley 等）。为空数组时表示该站点无可用地域。
	Regions []*string `json:"Regions,omitnil,omitempty" name:"Regions"`
}

type ModelSpec struct {
	// 每分钟处理 Token 数（Tokens Per Minute）。
	TPM *string `json:"TPM,omitnil,omitempty" name:"TPM"`

	// 每分钟请求数（Queries Per Minute）。
	QPM *string `json:"QPM,omitnil,omitempty" name:"QPM"`

	// 最大输入 Token 长度。
	MaxInputToken *string `json:"MaxInputToken,omitnil,omitempty" name:"MaxInputToken"`

	// 最大输出 Token 长度。
	MaxOutputToken *string `json:"MaxOutputToken,omitnil,omitempty" name:"MaxOutputToken"`

	// 上下文窗口长度。
	ContextLength *string `json:"ContextLength,omitnil,omitempty" name:"ContextLength"`

	// 并发数。
	Concurrency *string `json:"Concurrency,omitnil,omitempty" name:"Concurrency"`

	// 输入要求描述。
	InputDescription *string `json:"InputDescription,omitnil,omitempty" name:"InputDescription"`
}

// Predefined struct for user
type ModifyApiKeyBindingsRequestParams struct {
	// <p>API 密钥 ID。</p>
	ApiKeyId *string `json:"ApiKeyId,omitnil,omitempty" name:"ApiKeyId"`

	// <p>平台类型。取值：maas。</p>
	Platform *string `json:"Platform,omitnil,omitempty" name:"Platform"`

	// <p>绑定类型。取值：all（全部模型和接入点）、model_custom_endpoint_custom（自定义模型+自定义接入点）。</p><p>枚举值：</p><ul><li>model_custom_endpoint_custom： 自定义模型+自定义接入点</li></ul>
	BindType *string `json:"BindType,omitnil,omitempty" name:"BindType"`

	// <p>修改后的apikey的模型或服务绑定列表</p>
	Bindings []*BindingItem `json:"Bindings,omitnil,omitempty" name:"Bindings"`
}

type ModifyApiKeyBindingsRequest struct {
	*tchttp.BaseRequest
	
	// <p>API 密钥 ID。</p>
	ApiKeyId *string `json:"ApiKeyId,omitnil,omitempty" name:"ApiKeyId"`

	// <p>平台类型。取值：maas。</p>
	Platform *string `json:"Platform,omitnil,omitempty" name:"Platform"`

	// <p>绑定类型。取值：all（全部模型和接入点）、model_custom_endpoint_custom（自定义模型+自定义接入点）。</p><p>枚举值：</p><ul><li>model_custom_endpoint_custom： 自定义模型+自定义接入点</li></ul>
	BindType *string `json:"BindType,omitnil,omitempty" name:"BindType"`

	// <p>修改后的apikey的模型或服务绑定列表</p>
	Bindings []*BindingItem `json:"Bindings,omitnil,omitempty" name:"Bindings"`
}

func (r *ModifyApiKeyBindingsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyApiKeyBindingsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ApiKeyId")
	delete(f, "Platform")
	delete(f, "BindType")
	delete(f, "Bindings")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyApiKeyBindingsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyApiKeyBindingsResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyApiKeyBindingsResponse struct {
	*tchttp.BaseResponse
	Response *ModifyApiKeyBindingsResponseParams `json:"Response"`
}

func (r *ModifyApiKeyBindingsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyApiKeyBindingsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyApiKeyInfoRequestParams struct {
	// <p>API 密钥 ID。</p>
	ApiKeyId *string `json:"ApiKeyId,omitnil,omitempty" name:"ApiKeyId"`

	// <p>平台类型。取值：maas。</p>
	Platform *string `json:"Platform,omitnil,omitempty" name:"Platform"`

	// <p>API 密钥名称。最大 128 字符。不传表示不修改。</p>
	ApiKeyName *string `json:"ApiKeyName,omitnil,omitempty" name:"ApiKeyName"`

	// <p>备注。</p>
	Remark *string `json:"Remark,omitnil,omitempty" name:"Remark"`

	// <p>IP 白名单列表。支持 IPv4（如 1.2.3.4）、CIDR（如 10.0.0.0/24）格式，IPv6暂不支持。最多 50 个，不支持重复。传入空数组表示清空白名单（不限制 IP）。不传表示不修改。</p>
	IpWhitelist []*string `json:"IpWhitelist,omitnil,omitempty" name:"IpWhitelist"`

	// <p>【修改限额推荐使用QuotaDesired参数】Token 限额期望状态。可选，不传表示不修改，传入空数组表示清空。和 Quotas（Token限额配置）字段互斥，不支持同时传入</p>
	QuotasDesired []*QuotasDesired `json:"QuotasDesired,omitnil,omitempty" name:"QuotasDesired"`
}

type ModifyApiKeyInfoRequest struct {
	*tchttp.BaseRequest
	
	// <p>API 密钥 ID。</p>
	ApiKeyId *string `json:"ApiKeyId,omitnil,omitempty" name:"ApiKeyId"`

	// <p>平台类型。取值：maas。</p>
	Platform *string `json:"Platform,omitnil,omitempty" name:"Platform"`

	// <p>API 密钥名称。最大 128 字符。不传表示不修改。</p>
	ApiKeyName *string `json:"ApiKeyName,omitnil,omitempty" name:"ApiKeyName"`

	// <p>备注。</p>
	Remark *string `json:"Remark,omitnil,omitempty" name:"Remark"`

	// <p>IP 白名单列表。支持 IPv4（如 1.2.3.4）、CIDR（如 10.0.0.0/24）格式，IPv6暂不支持。最多 50 个，不支持重复。传入空数组表示清空白名单（不限制 IP）。不传表示不修改。</p>
	IpWhitelist []*string `json:"IpWhitelist,omitnil,omitempty" name:"IpWhitelist"`

	// <p>【修改限额推荐使用QuotaDesired参数】Token 限额期望状态。可选，不传表示不修改，传入空数组表示清空。和 Quotas（Token限额配置）字段互斥，不支持同时传入</p>
	QuotasDesired []*QuotasDesired `json:"QuotasDesired,omitnil,omitempty" name:"QuotasDesired"`
}

func (r *ModifyApiKeyInfoRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyApiKeyInfoRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ApiKeyId")
	delete(f, "Platform")
	delete(f, "ApiKeyName")
	delete(f, "Remark")
	delete(f, "IpWhitelist")
	delete(f, "QuotasDesired")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyApiKeyInfoRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyApiKeyInfoResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyApiKeyInfoResponse struct {
	*tchttp.BaseResponse
	Response *ModifyApiKeyInfoResponseParams `json:"Response"`
}

func (r *ModifyApiKeyInfoResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyApiKeyInfoResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyApiKeyStatusRequestParams struct {
	// <p>API 密钥 ID。</p>
	ApiKeyId *string `json:"ApiKeyId,omitnil,omitempty" name:"ApiKeyId"`

	// <p>平台类型。取值：maas。</p>
	Platform *string `json:"Platform,omitnil,omitempty" name:"Platform"`

	// <p>状态。取值：enable（启用）、disable（禁用）。</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`
}

type ModifyApiKeyStatusRequest struct {
	*tchttp.BaseRequest
	
	// <p>API 密钥 ID。</p>
	ApiKeyId *string `json:"ApiKeyId,omitnil,omitempty" name:"ApiKeyId"`

	// <p>平台类型。取值：maas。</p>
	Platform *string `json:"Platform,omitnil,omitempty" name:"Platform"`

	// <p>状态。取值：enable（启用）、disable（禁用）。</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`
}

func (r *ModifyApiKeyStatusRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyApiKeyStatusRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ApiKeyId")
	delete(f, "Platform")
	delete(f, "Status")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyApiKeyStatusRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyApiKeyStatusResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyApiKeyStatusResponse struct {
	*tchttp.BaseResponse
	Response *ModifyApiKeyStatusResponseParams `json:"Response"`
}

func (r *ModifyApiKeyStatusResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyApiKeyStatusResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyEndpointRequestParams struct {
	// <p>自动调整配额</p>
	AutoAdjustQuota *int64 `json:"AutoAdjustQuota,omitnil,omitempty" name:"AutoAdjustQuota"`
}

type ModifyEndpointRequest struct {
	*tchttp.BaseRequest
	
	// <p>自动调整配额</p>
	AutoAdjustQuota *int64 `json:"AutoAdjustQuota,omitnil,omitempty" name:"AutoAdjustQuota"`
}

func (r *ModifyEndpointRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyEndpointRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "AutoAdjustQuota")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyEndpointRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyEndpointResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyEndpointResponse struct {
	*tchttp.BaseResponse
	Response *ModifyEndpointResponseParams `json:"Response"`
}

func (r *ModifyEndpointResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyEndpointResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyGlossaryEntriesRequestParams struct {
	// 术语库 ID。可通过 DescribeGlossaries 接口获取。
	GlossaryId *string `json:"GlossaryId,omitnil,omitempty" name:"GlossaryId"`

	// 术语条目列表。单次最多 200 个。
	Entries []*ModifyGlossaryEntryInput `json:"Entries,omitnil,omitempty" name:"Entries"`
}

type ModifyGlossaryEntriesRequest struct {
	*tchttp.BaseRequest
	
	// 术语库 ID。可通过 DescribeGlossaries 接口获取。
	GlossaryId *string `json:"GlossaryId,omitnil,omitempty" name:"GlossaryId"`

	// 术语条目列表。单次最多 200 个。
	Entries []*ModifyGlossaryEntryInput `json:"Entries,omitnil,omitempty" name:"Entries"`
}

func (r *ModifyGlossaryEntriesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyGlossaryEntriesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GlossaryId")
	delete(f, "Entries")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyGlossaryEntriesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyGlossaryEntriesResponseParams struct {
	// 修改后的术语条目列表。
	Entries []*GlossaryEntryItem `json:"Entries,omitnil,omitempty" name:"Entries"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyGlossaryEntriesResponse struct {
	*tchttp.BaseResponse
	Response *ModifyGlossaryEntriesResponseParams `json:"Response"`
}

func (r *ModifyGlossaryEntriesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyGlossaryEntriesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ModifyGlossaryEntryInput struct {
	// 术语条目 ID。可通过 DescribeGlossaryEntries 接口获取。
	EntryId *string `json:"EntryId,omitnil,omitempty" name:"EntryId"`

	// 源语言术语。最大 1000 字符。不传则保持不变。
	SourceTerm *string `json:"SourceTerm,omitnil,omitempty" name:"SourceTerm"`

	// 目标语言术语。最大 1000 字符。不传则保持不变。
	TargetTerm *string `json:"TargetTerm,omitnil,omitempty" name:"TargetTerm"`
}

// Predefined struct for user
type ModifyTokenPlanApiKeyRequestParams struct {
	// <p>API Key ID。</p>
	ApiKeyId *string `json:"ApiKeyId,omitnil,omitempty" name:"ApiKeyId"`

	// <p>可用模型列表。不传则不修改。</p><ul><li><p>如果套餐类型为企业版专业套餐：<br>1）传入“all“ ：使用套餐支持的所有模型<br>2）传入 Model ID：指定具体模型。“all“和具体的 Model ID 不能同时传入。</p></li><li><p>如果套餐类型为企业版轻享套餐，不允许传该参数。</p></li></ul>
	AllowedModels []*string `json:"AllowedModels,omitnil,omitempty" name:"AllowedModels"`

	// <p>独占额度，不传则不修改。单位说明：</p><ul><li>套餐类型为专业套餐，单位取值为积分；</li><li>套餐类型为轻享套餐，单位取值为 token。</li></ul>
	ExclusiveQuota *int64 `json:"ExclusiveQuota,omitnil,omitempty" name:"ExclusiveQuota"`

	// <p>总额度上限。-1 表示不限，必须为 -1 或 &gt;= API Key 当前的 ExclusiveQuota（独占额度），不传则不修改。单位说明如下：</p><ul><li>套餐类型为专业套餐，单位取值为积分；</li><li>套餐类型为轻享套餐，单位取值为 token。</li></ul>
	TotalQuota *int64 `json:"TotalQuota,omitnil,omitempty" name:"TotalQuota"`

	// <p>是否启用该 API Key。取值：enable（启用）、disable（停用），不传则不修改。</p>
	UseStatus *string `json:"UseStatus,omitnil,omitempty" name:"UseStatus"`

	// <p>TPM（Tokens Per Minute）限制。不传则不修改。必须 &gt;= 0 且 &lt;= 套餐 TPM。</p>
	TPM *int64 `json:"TPM,omitnil,omitempty" name:"TPM"`

	// <p>IP 白名单列表。不传则不修改；传空数组表示清空（不限制 IP）；传非空数组表示覆盖。支持 IPv4 单地址（如 1.2.3.4）和 IPv4 CIDR（如 10.0.0.0/24）格式，最多 50 个条目，不允许重复；不支持 IPv6 与 IP 范围。</p>
	IpWhitelist []*string `json:"IpWhitelist,omitnil,omitempty" name:"IpWhitelist"`
}

type ModifyTokenPlanApiKeyRequest struct {
	*tchttp.BaseRequest
	
	// <p>API Key ID。</p>
	ApiKeyId *string `json:"ApiKeyId,omitnil,omitempty" name:"ApiKeyId"`

	// <p>可用模型列表。不传则不修改。</p><ul><li><p>如果套餐类型为企业版专业套餐：<br>1）传入“all“ ：使用套餐支持的所有模型<br>2）传入 Model ID：指定具体模型。“all“和具体的 Model ID 不能同时传入。</p></li><li><p>如果套餐类型为企业版轻享套餐，不允许传该参数。</p></li></ul>
	AllowedModels []*string `json:"AllowedModels,omitnil,omitempty" name:"AllowedModels"`

	// <p>独占额度，不传则不修改。单位说明：</p><ul><li>套餐类型为专业套餐，单位取值为积分；</li><li>套餐类型为轻享套餐，单位取值为 token。</li></ul>
	ExclusiveQuota *int64 `json:"ExclusiveQuota,omitnil,omitempty" name:"ExclusiveQuota"`

	// <p>总额度上限。-1 表示不限，必须为 -1 或 &gt;= API Key 当前的 ExclusiveQuota（独占额度），不传则不修改。单位说明如下：</p><ul><li>套餐类型为专业套餐，单位取值为积分；</li><li>套餐类型为轻享套餐，单位取值为 token。</li></ul>
	TotalQuota *int64 `json:"TotalQuota,omitnil,omitempty" name:"TotalQuota"`

	// <p>是否启用该 API Key。取值：enable（启用）、disable（停用），不传则不修改。</p>
	UseStatus *string `json:"UseStatus,omitnil,omitempty" name:"UseStatus"`

	// <p>TPM（Tokens Per Minute）限制。不传则不修改。必须 &gt;= 0 且 &lt;= 套餐 TPM。</p>
	TPM *int64 `json:"TPM,omitnil,omitempty" name:"TPM"`

	// <p>IP 白名单列表。不传则不修改；传空数组表示清空（不限制 IP）；传非空数组表示覆盖。支持 IPv4 单地址（如 1.2.3.4）和 IPv4 CIDR（如 10.0.0.0/24）格式，最多 50 个条目，不允许重复；不支持 IPv6 与 IP 范围。</p>
	IpWhitelist []*string `json:"IpWhitelist,omitnil,omitempty" name:"IpWhitelist"`
}

func (r *ModifyTokenPlanApiKeyRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyTokenPlanApiKeyRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ApiKeyId")
	delete(f, "AllowedModels")
	delete(f, "ExclusiveQuota")
	delete(f, "TotalQuota")
	delete(f, "UseStatus")
	delete(f, "TPM")
	delete(f, "IpWhitelist")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyTokenPlanApiKeyRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyTokenPlanApiKeyResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyTokenPlanApiKeyResponse struct {
	*tchttp.BaseResponse
	Response *ModifyTokenPlanApiKeyResponseParams `json:"Response"`
}

func (r *ModifyTokenPlanApiKeyResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyTokenPlanApiKeyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyTokenPlanApiKeySecretRequestParams struct {
	// API Key ID。可通过DescribeTokenPlanApiKeyList接口获取。
	ApiKeyId *string `json:"ApiKeyId,omitnil,omitempty" name:"ApiKeyId"`
}

type ModifyTokenPlanApiKeySecretRequest struct {
	*tchttp.BaseRequest
	
	// API Key ID。可通过DescribeTokenPlanApiKeyList接口获取。
	ApiKeyId *string `json:"ApiKeyId,omitnil,omitempty" name:"ApiKeyId"`
}

func (r *ModifyTokenPlanApiKeySecretRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyTokenPlanApiKeySecretRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ApiKeyId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyTokenPlanApiKeySecretRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyTokenPlanApiKeySecretResponseParams struct {
	// API Key ID。
	ApiKeyId *string `json:"ApiKeyId,omitnil,omitempty" name:"ApiKeyId"`

	// 重置后的密钥版本号。
	KeyVersion *int64 `json:"KeyVersion,omitnil,omitempty" name:"KeyVersion"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyTokenPlanApiKeySecretResponse struct {
	*tchttp.BaseResponse
	Response *ModifyTokenPlanApiKeySecretResponseParams `json:"Response"`
}

func (r *ModifyTokenPlanApiKeySecretResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyTokenPlanApiKeySecretResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type QuotaCreateItem struct {
	// <p>限额周期。取值：d（按日）、m（按月）、lifetime（总额度，不重置）。</p>
	CycleUnit *string `json:"CycleUnit,omitnil,omitempty" name:"CycleUnit"`

	// <p>维度当期限额总量（Token 数），不能大于10万亿。使用字符串避免大数精度丢失。</p>
	CycleCredits *string `json:"CycleCredits,omitnil,omitempty" name:"CycleCredits"`

	// <p>月度限额起始日。CycleUnit 为 m 时可选，1~31，默认 1。小月（如 2 月）由下游自动取该月最后一天。</p>
	MonthStartDay *int64 `json:"MonthStartDay,omitnil,omitempty" name:"MonthStartDay"`
}

type QuotaInfo struct {
	// <p>限额包 ID。</p>
	PkgId *string `json:"PkgId,omitnil,omitempty" name:"PkgId"`

	// <p>限额包状态。取值：1（正常）、3（已耗尽）、4（已销毁）。</p>
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>限额周期。取值：d（按日）、m（按月）、lifetime（总额度，不重置）。</p>
	CycleUnit *string `json:"CycleUnit,omitnil,omitempty" name:"CycleUnit"`

	// <p>维度当期限额总量（Token 数）。使用字符串避免大数精度丢失。</p>
	CycleCredits *string `json:"CycleCredits,omitnil,omitempty" name:"CycleCredits"`

	// <p>维度当期已使用量（Token 数）。使用字符串避免大数精度丢失。</p>
	CycleUsed *string `json:"CycleUsed,omitnil,omitempty" name:"CycleUsed"`

	// <p>限额生效起始时间。</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>限额过期时间。</p>
	ExpireTime *string `json:"ExpireTime,omitnil,omitempty" name:"ExpireTime"`

	// <p>月度重置日，1–31；仅月度周期返回。</p>
	MonthStartDay *int64 `json:"MonthStartDay,omitnil,omitempty" name:"MonthStartDay"`
}

type QuotasDesired struct {
	// <p>限额周期，必填。取值：d（按日）、m（按月）、lifetime（总额度）。</p>
	CycleUnit *string `json:"CycleUnit,omitnil,omitempty" name:"CycleUnit"`

	// <p>单周期额度（Token 数），必填，不能大于10万亿。使用字符串避免大数精度丢失。同维度若与现网不同视为升配/降配。</p>
	CycleCredits *string `json:"CycleCredits,omitnil,omitempty" name:"CycleCredits"`

	// <p>月度限额起始日。CycleUnit=m 时可选，1~31，默认 1。小月（如 2 月）由下游自动取该月最后一天。已有月度限额包时，更新月起始日视为周期窗口切换，会 delete 旧包后 add 新包，累计额度会重置</p>
	MonthStartDay *int64 `json:"MonthStartDay,omitnil,omitempty" name:"MonthStartDay"`
}

// Predefined struct for user
type RenewTokenPlanTeamOrderRequestParams struct {
	// 套餐 ID。可通过 DescribeTokenPlanList 接口获取。
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`

	// 续费时长。单位：月。必须大于 0。
	TimeSpan *int64 `json:"TimeSpan,omitnil,omitempty" name:"TimeSpan"`
}

type RenewTokenPlanTeamOrderRequest struct {
	*tchttp.BaseRequest
	
	// 套餐 ID。可通过 DescribeTokenPlanList 接口获取。
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`

	// 续费时长。单位：月。必须大于 0。
	TimeSpan *int64 `json:"TimeSpan,omitnil,omitempty" name:"TimeSpan"`
}

func (r *RenewTokenPlanTeamOrderRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RenewTokenPlanTeamOrderRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TeamId")
	delete(f, "TimeSpan")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "RenewTokenPlanTeamOrderRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RenewTokenPlanTeamOrderResponseParams struct {
	// 腾讯云订单 ID。用于关联一次续费操作下的所有子订单。
	BigOrderId *string `json:"BigOrderId,omitnil,omitempty" name:"BigOrderId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type RenewTokenPlanTeamOrderResponse struct {
	*tchttp.BaseResponse
	Response *RenewTokenPlanTeamOrderResponseParams `json:"Response"`
}

func (r *RenewTokenPlanTeamOrderResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RenewTokenPlanTeamOrderResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type RequestFilter struct {
	// <p>过滤字段名称。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>过滤操作符。取值：EXACT（精确匹配）、FUZZY（模糊匹配）、NOT（排除匹配）。</p>
	Op *string `json:"Op,omitnil,omitempty" name:"Op"`

	// <p>过滤值列表。最多支持 10 个。</p>
	Values []*string `json:"Values,omitnil,omitempty" name:"Values"`
}

type RequestSort struct {
	// <p>排序字段名称。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>排序方向。取值：ASC（升序）、DESC（降序）。</p>
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`
}

type SubPackageBalance struct {
	// <p>独占额度。单位说明如下：</p><ul><li>套餐类型为专业套餐，单位取值为积分；</li><li>套餐类型为轻享套餐，单位取值为 token。</li></ul>
	ExclusiveQuota *string `json:"ExclusiveQuota,omitnil,omitempty" name:"ExclusiveQuota"`

	// <p>独占额度已用量。单位说明如下：</p><ul><li>套餐类型为专业套餐，单位取值为积分；</li><li>套餐类型为轻享套餐，单位取值为 token。</li></ul>
	ExclusiveUsed *string `json:"ExclusiveUsed,omitnil,omitempty" name:"ExclusiveUsed"`

	// <p>独占额度剩余量。单位说明如下：</p><ul><li>套餐类型为专业套餐，单位取值为积分；</li><li>套餐类型为轻享套餐，单位取值为 token。</li></ul>
	ExclusiveRemain *string `json:"ExclusiveRemain,omitnil,omitempty" name:"ExclusiveRemain"`

	// <p>共享额度上限，-1 表示不限。单位说明如下：</p><ul><li>套餐类型为专业套餐，单位取值为积分；</li><li>套餐类型为轻享套餐，单位取值为 token。</li></ul>
	SharedQuota *string `json:"SharedQuota,omitnil,omitempty" name:"SharedQuota"`

	// <p>共享额度已用量。单位说明如下：</p><ul><li>套餐类型为专业套餐，单位取值为积分；</li><li>套餐类型为轻享套餐，单位取值为 token。</li></ul>
	SharedUsed *string `json:"SharedUsed,omitnil,omitempty" name:"SharedUsed"`

	// <p>共享额度剩余量。单位说明如下：</p><ul><li>套餐类型为专业套餐，单位取值为积分；</li><li>套餐类型为轻享套餐，单位取值为 token。</li></ul>
	SharedRemain *string `json:"SharedRemain,omitnil,omitempty" name:"SharedRemain"`

	// <p>当前周期已用总量 exclusive_used + shared_used + overflow_used</p>
	TotalUsed *string `json:"TotalUsed,omitnil,omitempty" name:"TotalUsed"`

	// <p>API Key 额度包状态。取值：0（正常）、1（耗尽）。</p>
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`
}

type TokenPlanApiKeyInfo struct {
	// <p>API Key ID。</p>
	ApiKeyId *string `json:"ApiKeyId,omitnil,omitempty" name:"ApiKeyId"`

	// <p>API Key 密钥值（脱敏）。</p>
	ApiKey *string `json:"ApiKey,omitnil,omitempty" name:"ApiKey"`

	// <p>API Key 名称。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>所属套餐 ID。</p>
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`

	// <p>账号APP ID。</p>
	AppId *string `json:"AppId,omitnil,omitempty" name:"AppId"`

	// <p>主账号 UIN。</p>
	Uin *string `json:"Uin,omitnil,omitempty" name:"Uin"`

	// <p>API Key 可用模型列表（JSON 数组字符串）。</p>
	AllowedModels *string `json:"AllowedModels,omitnil,omitempty" name:"AllowedModels"`

	// <p>API Key 是否可用。取值：enable（启用）、disable（停用）。</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>API Key 停用原因。取值：NORMAL（正常，默认值），QUOTA_EXHAUSTED（API Key额度包耗尽），ABNORMAL（异常，需人工介入）</p>
	StopReason *string `json:"StopReason,omitnil,omitempty" name:"StopReason"`

	// <p>用户侧开关。取值：enable（启用）、disable（停用）。</p>
	UseStatus *string `json:"UseStatus,omitnil,omitempty" name:"UseStatus"`

	// <p>密钥版本号。</p>
	KeyVersion *int64 `json:"KeyVersion,omitnil,omitempty" name:"KeyVersion"`

	// <p>最近一次重置时间。（ISO 8601）</p>
	LastRotatedAt *string `json:"LastRotatedAt,omitnil,omitempty" name:"LastRotatedAt"`

	// <p>创建人，如果是子账号创建，则该值为子账号UIN。</p>
	Creator *string `json:"Creator,omitnil,omitempty" name:"Creator"`

	// <p>创建时间。</p>
	CreatedAt *string `json:"CreatedAt,omitnil,omitempty" name:"CreatedAt"`

	// <p>更新时间。</p>
	UpdatedAt *string `json:"UpdatedAt,omitnil,omitempty" name:"UpdatedAt"`

	// <p>TPM 限制（Tokens Per Minute）。</p>
	TPM *int64 `json:"TPM,omitnil,omitempty" name:"TPM"`

	// <p>套餐类型。取值：enterprise（企业版专业套餐）、enterprise-auto（企业版轻享套餐）</p>
	ProductType *string `json:"ProductType,omitnil,omitempty" name:"ProductType"`

	// <p>IP 白名单列表。支持 IPv4 单地址与 IPv4 CIDR 格式，空数组表示不限制。</p>
	IpWhitelist []*string `json:"IpWhitelist,omitnil,omitempty" name:"IpWhitelist"`

	// <p>是否开启超额按量计费。开启后，若 APIKey 用量达到总额度上限，并且使用的模型已开启按量计费，将自动切换至按量计费模式；未开启时用量达上限后调用报错。</p>
	OverageEnabled *bool `json:"OverageEnabled,omitnil,omitempty" name:"OverageEnabled"`
}

type TokenPlanApiKeyListItem struct {
	// <p>API Key ID。</p>
	ApiKeyId *string `json:"ApiKeyId,omitnil,omitempty" name:"ApiKeyId"`

	// <p>API Key 密钥值（脱敏）。</p>
	ApiKey *string `json:"ApiKey,omitnil,omitempty" name:"ApiKey"`

	// <p>API Key 名称。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>所属套餐 ID。</p>
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`

	// <p>账号APP ID。</p>
	AppId *string `json:"AppId,omitnil,omitempty" name:"AppId"`

	// <p>主账号 UIN。最大 128 字符。</p>
	Uin *string `json:"Uin,omitnil,omitempty" name:"Uin"`

	// <p>API Key 可用模型列表（JSON 数组字符串）。</p>
	AllowedModels *string `json:"AllowedModels,omitnil,omitempty" name:"AllowedModels"`

	// <p>API Key 是否可用。取值：enable（启用）、disable（停用）。</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>API Key 停用原因。取值：NORMAL（正常，默认值），QUOTA_EXHAUSTED（API Key额度包耗尽），ABNORMAL（异常，需人工介入）</p>
	StopReason *string `json:"StopReason,omitnil,omitempty" name:"StopReason"`

	// <p>用户侧开关。取值：enable（启用）、disable（停用）。</p>
	UseStatus *string `json:"UseStatus,omitnil,omitempty" name:"UseStatus"`

	// <p>密钥版本号。</p>
	KeyVersion *int64 `json:"KeyVersion,omitnil,omitempty" name:"KeyVersion"`

	// <p>最近一次重置时间。（ISO 8601）</p>
	LastRotatedAt *string `json:"LastRotatedAt,omitnil,omitempty" name:"LastRotatedAt"`

	// <p>创建人，如果是子账号创建，则该值为子账号UIN。</p>
	Creator *string `json:"Creator,omitnil,omitempty" name:"Creator"`

	// <p>创建时间。</p>
	CreatedAt *string `json:"CreatedAt,omitnil,omitempty" name:"CreatedAt"`

	// <p>更新时间。</p>
	UpdatedAt *string `json:"UpdatedAt,omitnil,omitempty" name:"UpdatedAt"`

	// <p>API Key 额度用量信息</p>
	Balance *SubPackageBalance `json:"Balance,omitnil,omitempty" name:"Balance"`

	// <p>套餐类型。取值：enterprise（企业版专业套餐）、enterprise-auto（企业版轻享套餐）。</p>
	ProductType *string `json:"ProductType,omitnil,omitempty" name:"ProductType"`

	// <p>IP 白名单列表。支持 IPv4 单地址与 IPv4 CIDR 格式，空数组表示不限制。</p>
	IpWhitelist []*string `json:"IpWhitelist,omitnil,omitempty" name:"IpWhitelist"`

	// <p>是否开启超额按量计费。开启后，若 APIKey 用量达到总额度上限，并且使用的模型已开启按量计费，将自动切换至按量计费模式；未开启时用量达上限后调用报错。</p>
	OverageEnabled *bool `json:"OverageEnabled,omitnil,omitempty" name:"OverageEnabled"`
}

type TokenPlanDowngradeSpec struct {
	// <p>是否可降配</p>
	Enabled *bool `json:"Enabled,omitnil,omitempty" name:"Enabled"`

	// <p>最低可降配（步长归整后）的套餐规格，不可降配时为 0。套餐类型为专业套餐（enterprise），单位取值为积分；轻享套餐（enterprise-auto），单位取值为 tokens。</p>
	MinDowngradeSpec *int64 `json:"MinDowngradeSpec,omitnil,omitempty" name:"MinDowngradeSpec"`

	// <p>降配预检结果原因说明</p>
	Message *string `json:"Message,omitnil,omitempty" name:"Message"`

	// <p>不可降配原因码列表</p>
	ReasonCodes []*int64 `json:"ReasonCodes,omitnil,omitempty" name:"ReasonCodes"`
}

type TokenPlanListItem struct {
	// <p>套餐 ID。</p>
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`

	// <p>套餐类型。取值：enterprise（企业版专业套餐）、enterprise-auto（企业版轻享套餐）</p>
	ProductType *string `json:"ProductType,omitnil,omitempty" name:"ProductType"`

	// <p>套餐名称。最大 128 字符。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>账号 APP ID。</p>
	AppId *string `json:"AppId,omitnil,omitempty" name:"AppId"`

	// <p>主账号 UIN。</p>
	Uin *string `json:"Uin,omitnil,omitempty" name:"Uin"`

	// <p>套餐状态。取值：enable（启用）、disable（停用）。</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>套餐关停原因。取值：NORMAL（正常）、ISOLATED（隔离/欠费）、FROZEN（冻结）、EXHAUSTED（额度耗尽）、DESTROYED（已销毁）</p>
	StopReason *string `json:"StopReason,omitnil,omitempty" name:"StopReason"`

	// <p>可创建 API Key 上限。</p>
	ApiKeyMax *int64 `json:"ApiKeyMax,omitnil,omitempty" name:"ApiKeyMax"`

	// <p>当前已创建的 APIKey 数量</p>
	ApiKeyCount *int64 `json:"ApiKeyCount,omitnil,omitempty" name:"ApiKeyCount"`

	// <p>云计费预付费资源包 ID。</p>
	PrepayResourceID *string `json:"PrepayResourceID,omitnil,omitempty" name:"PrepayResourceID"`

	// <p>创建人。若为子账号创建的套餐，则该值为子账号UIN。</p>
	Creator *string `json:"Creator,omitnil,omitempty" name:"Creator"`

	// <p>创建时间。</p>
	CreatedAt *string `json:"CreatedAt,omitnil,omitempty" name:"CreatedAt"`

	// <p>更新时间。</p>
	UpdatedAt *string `json:"UpdatedAt,omitnil,omitempty" name:"UpdatedAt"`

	// <p>套餐包基本信息。</p>
	PackageInfo *TokenPlanPackageInfo `json:"PackageInfo,omitnil,omitempty" name:"PackageInfo"`

	// <p>是否开启自动续费。取值：0（未开启），1（开启）</p>
	AutoRenewFlag *int64 `json:"AutoRenewFlag,omitnil,omitempty" name:"AutoRenewFlag"`
}

type TokenPlanPackageInfo struct {
	// 总额度。根据套餐类型区分单位：credits（企业版专业套餐），tokens（企业版auto套餐）
	TotalQuota *string `json:"TotalQuota,omitnil,omitempty" name:"TotalQuota"`

	// 总已使用额度。根据套餐类型区分单位：credits（企业版专业套餐），tokens（企业版auto套餐）
	TotalUsed *string `json:"TotalUsed,omitnil,omitempty" name:"TotalUsed"`

	// 总周期数。
	TotalCycles *int64 `json:"TotalCycles,omitnil,omitempty" name:"TotalCycles"`

	// 周期单位。取值：month（月）
	CycleUnit *string `json:"CycleUnit,omitnil,omitempty" name:"CycleUnit"`

	// 套餐包生效时间。
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 套餐包到期时间。
	ExpireTime *string `json:"ExpireTime,omitnil,omitempty" name:"ExpireTime"`

	// 独占池已分配额度。根据套餐类型区分单位：credits（企业版专业套餐），tokens（企业版auto套餐）
	ExclusiveAllocated *string `json:"ExclusiveAllocated,omitnil,omitempty" name:"ExclusiveAllocated"`

	// 独占池已用额度。根据套餐类型区分单位：credits（企业版专业套餐），tokens（企业版auto套餐）
	ExclusiveUsed *string `json:"ExclusiveUsed,omitnil,omitempty" name:"ExclusiveUsed"`

	// 共享池总额度。根据套餐类型区分单位：credits（企业版专业套餐），tokens（企业版auto套餐）
	SharedPool *string `json:"SharedPool,omitnil,omitempty" name:"SharedPool"`

	// 共享已用额度。根据套餐类型区分单位：credits（企业版专业套餐），tokens（企业版auto套餐）
	SharedUsed *string `json:"SharedUsed,omitnil,omitempty" name:"SharedUsed"`

	// 当期额度。根据套餐类型区分单位：credits（企业版专业套餐），tokens（企业版auto套餐）
	CycleQuota *string `json:"CycleQuota,omitnil,omitempty" name:"CycleQuota"`

	// 当前周期。
	CurrentCycle *int64 `json:"CurrentCycle,omitnil,omitempty" name:"CurrentCycle"`

	// 剩余周期。
	RemainCycles *int64 `json:"RemainCycles,omitnil,omitempty" name:"RemainCycles"`
}

type TokenSummary struct {
	// 套餐包当前计费周期序号
	CycleSeq *int64 `json:"CycleSeq,omitnil,omitempty" name:"CycleSeq"`

	// 套餐包计费周期开始时间（RFC3339）
	CycleStartTime *string `json:"CycleStartTime,omitnil,omitempty" name:"CycleStartTime"`

	// 套餐包当前计费周期结束时间（RFC3339）
	CycleEndTime *string `json:"CycleEndTime,omitnil,omitempty" name:"CycleEndTime"`

	// 按计费项分组的 token 汇总列表
	BillingItems []*TokenSummaryBillingItem `json:"BillingItems,omitnil,omitempty" name:"BillingItems"`
}

type TokenSummaryBillingItem struct {
	// 计费项。取值：input（输入 Token）、output（输出 Token）、cache（缓存 Token）、call_count（调用次数）。
	BillingItem *string `json:"BillingItem,omitnil,omitempty" name:"BillingItem"`

	// 该计费项在周期内的原始用量汇总，单位：tokens。
	TotalQty *int64 `json:"TotalQty,omitnil,omitempty" name:"TotalQty"`
}

// Predefined struct for user
type UpgradeTokenPlanTeamOrderRequestParams struct {
	// 套餐 ID。可通过 DescribeTokenPlanList 接口获取。
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`

	// 升配后的新规格额度。套餐类型为 enterprise 时表示积分额度，套餐类型为 enterprise-auto 时表示 Token 数。必须大于当前额度。
	NewCreditOrToken *int64 `json:"NewCreditOrToken,omitnil,omitempty" name:"NewCreditOrToken"`
}

type UpgradeTokenPlanTeamOrderRequest struct {
	*tchttp.BaseRequest
	
	// 套餐 ID。可通过 DescribeTokenPlanList 接口获取。
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`

	// 升配后的新规格额度。套餐类型为 enterprise 时表示积分额度，套餐类型为 enterprise-auto 时表示 Token 数。必须大于当前额度。
	NewCreditOrToken *int64 `json:"NewCreditOrToken,omitnil,omitempty" name:"NewCreditOrToken"`
}

func (r *UpgradeTokenPlanTeamOrderRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpgradeTokenPlanTeamOrderRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TeamId")
	delete(f, "NewCreditOrToken")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpgradeTokenPlanTeamOrderRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpgradeTokenPlanTeamOrderResponseParams struct {
	// 腾讯云订单 ID。用于关联一次升配操作下的所有子订单。
	BigOrderId *string `json:"BigOrderId,omitnil,omitempty" name:"BigOrderId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpgradeTokenPlanTeamOrderResponse struct {
	*tchttp.BaseResponse
	Response *UpgradeTokenPlanTeamOrderResponseParams `json:"Response"`
}

func (r *UpgradeTokenPlanTeamOrderResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpgradeTokenPlanTeamOrderResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type UsageDetailItem struct {
	// <p>主账号 UIN。</p>
	Uin *string `json:"Uin,omitnil,omitempty" name:"Uin"`

	// <p>模型名称。</p>
	ModelName *string `json:"ModelName,omitnil,omitempty" name:"ModelName"`

	// <p>APIKey ID。</p>
	ApiKeyId *string `json:"ApiKeyId,omitnil,omitempty" name:"ApiKeyId"`

	// <p>APIKey 名称。</p>
	ApiKeyName *string `json:"ApiKeyName,omitnil,omitempty" name:"ApiKeyName"`

	// <p>请求 ID。</p>
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`

	// <p>请求时间（RFC3339 格式）。</p>
	RequestTime *string `json:"RequestTime,omitnil,omitempty" name:"RequestTime"`

	// <p>输入 token 数。</p>
	InputToken *int64 `json:"InputToken,omitnil,omitempty" name:"InputToken"`

	// <p>缓存 token 数。</p>
	CacheToken *int64 `json:"CacheToken,omitnil,omitempty" name:"CacheToken"`

	// <p>输出 token 数。</p>
	OutputToken *int64 `json:"OutputToken,omitnil,omitempty" name:"OutputToken"`

	// <p>总 token 数。</p>
	TotalToken *int64 `json:"TotalToken,omitnil,omitempty" name:"TotalToken"`

	// <p>未命中缓存输入消耗额度。单位说明如下：</p><ul><li>套餐类型为专业套餐（enterprise），单位取值为积分；</li><li>套餐类型轻享套餐（enterprise-auto），单位取值为 token。</li></ul>
	InputQuota *string `json:"InputQuota,omitnil,omitempty" name:"InputQuota"`

	// <p>缓存消耗额度。单位说明如下：</p><ul><li>套餐类型为专业套餐（enterprise），单位取值为积分；</li><li>套餐类型轻享套餐（enterprise-auto），单位取值为 token。</li></ul>
	CacheQuota *string `json:"CacheQuota,omitnil,omitempty" name:"CacheQuota"`

	// <p>输出消耗额度。单位说明如下：</p><ul><li>套餐类型为专业套餐（enterprise），单位取值为积分；</li><li>套餐类型轻享套餐（enterprise-auto），单位取值为 token。</li></ul>
	OutputQuota *string `json:"OutputQuota,omitnil,omitempty" name:"OutputQuota"`

	// <p>总消耗额度。单位说明如下：</p><ul><li>套餐类型为专业套餐（enterprise），单位取值为积分；</li><li>套餐类型轻享套餐（enterprise-auto），单位取值为 token。</li></ul>
	TotalQuota *string `json:"TotalQuota,omitnil,omitempty" name:"TotalQuota"`

	// <p>协议类型，如 /plan/v3/chat/completions</p>
	Protocol *string `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// <p>客户端会话标识（X-Session-ID 原值，≤256 字节）</p>
	SessionId *string `json:"SessionId,omitnil,omitempty" name:"SessionId"`

	// <p>写缓存（5 分钟 TTL）积分</p>
	CacheWrite5mQuota *string `json:"CacheWrite5mQuota,omitnil,omitempty" name:"CacheWrite5mQuota"`

	// <p>写缓存（1 小时 TTL）积分</p>
	CacheWrite1hQuota *string `json:"CacheWrite1hQuota,omitnil,omitempty" name:"CacheWrite1hQuota"`

	// <p>写缓存（5 分钟 TTL）token 数。</p>
	CacheWrite5mToken *int64 `json:"CacheWrite5mToken,omitnil,omitempty" name:"CacheWrite5mToken"`

	// <p>写缓存（1 小时 TTL）token 数。</p>
	CacheWrite1hToken *int64 `json:"CacheWrite1hToken,omitnil,omitempty" name:"CacheWrite1hToken"`
}

type UsageRankItem struct {
	// 全局排名（从 1 起）。分页场景下仍为全量排序中的位次，非页内序号
	Rank *int64 `json:"Rank,omitnil,omitempty" name:"Rank"`

	// 对象标识。apikey 维度为 APIKey ID；endpoint 维度为接入点；model 维度为模型名。
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 对象展示名。apikey 维度返回 APIKey 名称（已删除的 APIKey 仍保留原名）；
	// endpoint / model 维度等于 Key。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 时间周期内的统计值
	// 注意：此字段可能返回 null，表示取不到有效值。
	Stats *UsageStats `json:"Stats,omitnil,omitempty" name:"Stats"`

	// 时间周期内的时序点列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	Series *UsageSeries `json:"Series,omitnil,omitempty" name:"Series"`
}

type UsageSeries struct {
	// <p>[tokens / apikey_usage 族]总 token 数用量时间周期内的 JSON 字符串形式，如 <code>&quot;[12,null,15]&quot;</code>。</p>
	TotalToken *string `json:"TotalToken,omitnil,omitempty" name:"TotalToken"`

	// <p>[tokens / apikey_usage 族]输入 token 数用量时间周期内的 JSON 字符串形式，如 <code>&quot;[7,null,9]&quot;</code>。</p>
	InputTotalToken *string `json:"InputTotalToken,omitnil,omitempty" name:"InputTotalToken"`

	// <p>[tokens / apikey_usage 族]输出 token 数用量时间周期内的 JSON 字符串形式，如 <code>&quot;[5,null,6]&quot;</code>。</p>
	OutputTotalToken *string `json:"OutputTotalToken,omitnil,omitempty" name:"OutputTotalToken"`

	// <p>[tokens / apikey_usage 族]读缓存 token 数用量时间周期内的 JSON 字符串形式，如<code>&quot;[5,null,6]&quot;</code>。</p>
	CacheTotalToken *string `json:"CacheTotalToken,omitnil,omitempty" name:"CacheTotalToken"`

	// <p>[search 族] 搜索请求数用量时间周期内的 JSON 字符串形式，如<code>&quot;[5,null,6]&quot;</code>。</p>
	SearchRequestCount *string `json:"SearchRequestCount,omitnil,omitempty" name:"SearchRequestCount"`

	// <p>[search 族] 搜索引擎调用次数用量时间周期内的 JSON 字符串形式，如<code>&quot;[5,null,6]&quot;</code>。</p>
	SearchCount *string `json:"SearchCount,omitnil,omitempty" name:"SearchCount"`

	// <p>[apikey_usage 族] 请求次数在时间周期内的 JSON 字符串形式，如 <code>&quot;[12,null,15]&quot;</code>。</p>
	RequestCount *string `json:"RequestCount,omitnil,omitempty" name:"RequestCount"`

	// <p>[apikey_usage 族] 请求失败次数在时间周期内的 JSON 字符串形式，如 &quot;[12,null,15]&quot;。</p>
	RequestFailCount *string `json:"RequestFailCount,omitnil,omitempty" name:"RequestFailCount"`
}

type UsageStats struct {
	// <p>[tokens / apikey_usage 族] 时间周期内的累计总 token 数。</p>
	TotalToken *int64 `json:"TotalToken,omitnil,omitempty" name:"TotalToken"`

	// <p>[tokens / apikey_usage 族] 时间周期内的累计输入 token 数。</p>
	InputTotalToken *int64 `json:"InputTotalToken,omitnil,omitempty" name:"InputTotalToken"`

	// <p>[tokens / apikey_usage 族] 时间周期内的累计输出 token 数。</p>
	OutputTotalToken *int64 `json:"OutputTotalToken,omitnil,omitempty" name:"OutputTotalToken"`

	// <p>[tokens / apikey_usage 族] 时间周期内的累计读缓存 token 数（命中缓存部分）注意：CacheTotalToken 是 InputTotalToken 的子集（已包含在内）。</p>
	CacheTotalToken *int64 `json:"CacheTotalToken,omitnil,omitempty" name:"CacheTotalToken"`

	// <p>[search 族] 时间周期内的累计联网搜索请求数</p>
	SearchRequestCount *int64 `json:"SearchRequestCount,omitnil,omitempty" name:"SearchRequestCount"`

	// <p>[search 族] 时间周期内的累计搜索引擎调用次数</p>
	SearchCount *int64 `json:"SearchCount,omitnil,omitempty" name:"SearchCount"`

	// <p>[apikey_usage 族] 时间周期内的累计请求次数</p>
	RequestCount *int64 `json:"RequestCount,omitnil,omitempty" name:"RequestCount"`

	// <p>[apikey_usage 族] 时间周期内的累计请求失败次数</p>
	RequestFailCount *int64 `json:"RequestFailCount,omitnil,omitempty" name:"RequestFailCount"`
}