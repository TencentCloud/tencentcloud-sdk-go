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

package v20250903

import (
    tcerr "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/errors"
    tchttp "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/http"
    "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/json"
)

type AbnormalConnectCondition struct {
	// <p>SYN占比阈值（百分比）， 0为不检查。 同一连接中，SYN 包占比超过配置占比时，将被视为异常连接处置。</p><p>取值范围：[0, 100]</p>
	SynRatioThreshold *uint64 `json:"SynRatioThreshold,omitnil,omitempty" name:"SynRatioThreshold"`

	// <p>SYN占比阈值（百分比）， 0为不检查。 同一连接中，SYN 包占比超过配置占比时，将被视为异常连接处置。</p><p>取值范围：[0, 65535]</p>
	SynCountThreshold *uint64 `json:"SynCountThreshold,omitnil,omitempty" name:"SynCountThreshold"`

	// <p>连接超时（秒），0为不检查。 连接超过配置时间内未收到数据时，将被视为异常连接处置。</p><p>取值范围：[0, 65535]</p>
	ConnectTimeout *uint64 `json:"ConnectTimeout,omitnil,omitempty" name:"ConnectTimeout"`

	// <p>是否开启空连接防护。 同一客户端对应了较大数量的空连接时，将被视为异常连接处置。</p><p>枚举值：</p><ul><li>on： 开启</li><li>off： 关闭</li></ul>
	EmptyConnection *string `json:"EmptyConnection,omitnil,omitempty" name:"EmptyConnection"`
}

type AbnormalConnectionLimit struct {
	// <p>异常连接数限制，限制同一时间单个源 IP 异常连接数量， 0为不启用, 范围: 0-4294967295。</p><p>取值范围：[0, 4294967295]</p>
	AbnormalConnectThreshold *uint64 `json:"AbnormalConnectThreshold,omitnil,omitempty" name:"AbnormalConnectThreshold"`

	// <p>异常连接判定条件。满足任意条件则计为一次异常统计。</p>
	AbnormalConnectCondition *AbnormalConnectCondition `json:"AbnormalConnectCondition,omitnil,omitempty" name:"AbnormalConnectCondition"`
}

type ConnectionProtectionConfig struct {
	// <p>源 IP 每秒新建连接数限制，为 0 为不限制（关闭），大于 0 开启限制。命中后限制新建连接。</p><p>取值范围：[0, 4294967295]</p>
	SourceIPNewConnectionLimit *uint64 `json:"SourceIPNewConnectionLimit,omitnil,omitempty" name:"SourceIPNewConnectionLimit"`

	// <p>源 IP 并发连接数限制，为 0 不限制（关闭），大于 0 开启限制。命中后限制新建连接。</p><p>取值范围：[0, 4294967295]</p>
	SourceIPConcurrentConnectionLimit *uint64 `json:"SourceIPConcurrentConnectionLimit,omitnil,omitempty" name:"SourceIPConcurrentConnectionLimit"`

	// <p>目的 IP 每秒新建连接数限制，为 0 不限制（关闭），大于 0 开启限制。命中后限制新建连接。</p><p>取值范围：[0, 4294967295]</p>
	DestinationIPNewConnectionLimit *uint64 `json:"DestinationIPNewConnectionLimit,omitnil,omitempty" name:"DestinationIPNewConnectionLimit"`

	// <p>目的 IP 并发连接数限制，为 0 不限制（关闭）， 大于 0 开启限制。命中后限制新建连接。</p><p>取值范围：[0, 4294967295]</p>
	DestinationIPConcurrentConnectionLimit *uint64 `json:"DestinationIPConcurrentConnectionLimit,omitnil,omitempty" name:"DestinationIPConcurrentConnectionLimit"`

	// <p>源 IP 异常连接限制。</p>
	AbnormalConnectionLimit *AbnormalConnectionLimit `json:"AbnormalConnectionLimit,omitnil,omitempty" name:"AbnormalConnectionLimit"`
}

// Predefined struct for user
type CreateProtectionRequestParams struct {
	// <p>防护实例名称。</p><p>入参限制：防护实例名称最多 60 个字符，同一主账号下不可重名。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>防护实例的防护级别。</p><p>枚举值：</p><ul><li>advanced： 增强防护；</li><li>ultimate： 卓越防护，仅在当前主账号已订阅任意扩展包时可用。</li></ul><p>默认值：advanced</p><p>不同订阅套餐版本下可用的防护级别不同，可接入的防护资源类型与防护容量也相应不同，具体请参见 <a href="https://cloud.tencent.com/document/product/297/137986">DDoS 防护容量说明</a>。</p>
	ProtectionLevel *string `json:"ProtectionLevel,omitnil,omitempty" name:"ProtectionLevel"`

	// <p>标签。用于对防护实例进行分权限管控与分账。<p>需要先前往 <a href="https://console.cloud.tencent.com/tag/taglist">标签控制台</a> 创建对应标签，方可在此处传入标签键与标签值。</p></p>
	Tags []*TagInfo `json:"Tags,omitnil,omitempty" name:"Tags"`
}

type CreateProtectionRequest struct {
	*tchttp.BaseRequest
	
	// <p>防护实例名称。</p><p>入参限制：防护实例名称最多 60 个字符，同一主账号下不可重名。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>防护实例的防护级别。</p><p>枚举值：</p><ul><li>advanced： 增强防护；</li><li>ultimate： 卓越防护，仅在当前主账号已订阅任意扩展包时可用。</li></ul><p>默认值：advanced</p><p>不同订阅套餐版本下可用的防护级别不同，可接入的防护资源类型与防护容量也相应不同，具体请参见 <a href="https://cloud.tencent.com/document/product/297/137986">DDoS 防护容量说明</a>。</p>
	ProtectionLevel *string `json:"ProtectionLevel,omitnil,omitempty" name:"ProtectionLevel"`

	// <p>标签。用于对防护实例进行分权限管控与分账。<p>需要先前往 <a href="https://console.cloud.tencent.com/tag/taglist">标签控制台</a> 创建对应标签，方可在此处传入标签键与标签值。</p></p>
	Tags []*TagInfo `json:"Tags,omitnil,omitempty" name:"Tags"`
}

func (r *CreateProtectionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateProtectionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Name")
	delete(f, "ProtectionLevel")
	delete(f, "Tags")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateProtectionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateProtectionResponseParams struct {
	// <p>防护实例 ID。</p>
	ProtectionId *string `json:"ProtectionId,omitnil,omitempty" name:"ProtectionId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateProtectionResponse struct {
	*tchttp.BaseResponse
	Response *CreateProtectionResponseParams `json:"Response"`
}

func (r *CreateProtectionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateProtectionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DDoSBlockRecord struct {
	// <p>被封堵的资源，公网 IP，示例如下：</p><ul><li> 公网 IP：117.175.94.231。</li></ul>
	Resource *string `json:"Resource,omitnil,omitempty" name:"Resource"`

	// <p>被封堵的时间。</p>
	BlockTime *string `json:"BlockTime,omitnil,omitempty" name:"BlockTime"`

	// <p>封堵解封状态。</p><p>枚举值：</p><ul><li>Blocked：已封堵；</li><li>Unblocking：解封中；</li><li>Unblocked：已解封。</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`
}

type DDoSUnblockQuota struct {
	// <p>解封次数配额总数。</p>
	TotalQuota *uint64 `json:"TotalQuota,omitnil,omitempty" name:"TotalQuota"`

	// <p>已使用的配额总数。</p>
	UsedQuota *uint64 `json:"UsedQuota,omitnil,omitempty" name:"UsedQuota"`

	// <p>配额生效的起始时间。</p>
	QuotaStartTime *string `json:"QuotaStartTime,omitnil,omitempty" name:"QuotaStartTime"`

	// <p>配额生效的结束时间。</p>
	QuotaEndTime *string `json:"QuotaEndTime,omitnil,omitempty" name:"QuotaEndTime"`
}

type DefaultProtectionConfig struct {
	// <p>DDoS 防护等级配置，决定清洗策略的灵敏度。</p><p>枚举值：</p><ul><li>high： 高灵敏度。清洗策略相对严格，建议在正常模式出现攻击透传时使用。</li><li>medium： 适中灵敏度（默认）。清洗策略适配绝大多数业务，可有效防护常见攻击。</li><li>low： 宽松灵敏度。清洗策略相对宽松，仅对具有明确攻击特征的攻击包进行防护。</li></ul><p>详见 <a href="https://cloud.tencent.com/document/product/297/139103">各个防护等级防护策略</a> 说明。</p>
	SensitivityLevel *string `json:"SensitivityLevel,omitnil,omitempty" name:"SensitivityLevel"`
}

// Predefined struct for user
type DeleteProtectionRequestParams struct {
	// <p>防护实例 ID。</p>
	ProtectionId *string `json:"ProtectionId,omitnil,omitempty" name:"ProtectionId"`
}

type DeleteProtectionRequest struct {
	*tchttp.BaseRequest
	
	// <p>防护实例 ID。</p>
	ProtectionId *string `json:"ProtectionId,omitnil,omitempty" name:"ProtectionId"`
}

func (r *DeleteProtectionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteProtectionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ProtectionId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteProtectionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteProtectionResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteProtectionResponse struct {
	*tchttp.BaseResponse
	Response *DeleteProtectionResponseParams `json:"Response"`
}

func (r *DeleteProtectionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteProtectionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDDoSBlockRecordsRequestParams struct {
	// <p>查询的起始时间。最高支持近一年的数据查询。</p><p>参数格式：2026-02-04T11:30:00+08:00。</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>查询的结束时间。查询时间范围（EndTime - StartTime）需小于等于 31 天。</p><p>参数格式：2026-03-04T11:30:00+08:00。</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>过滤条件，Filters.Values 的上限为 20。该参数不填写时，返回当前 appid 下所有被封堵过的资源列表。详细的过滤条件如下：</p><ul><li> Resource：可按照被封堵的 IP 或者被封堵的资源六段式进行过滤；</li><li> Status：可按照被封堵的资源状态进行过滤。</li></ul><p>当 Filters.Name 取值为 Status 时，Filters.Values 取值有：</p><ul><li>Blocked：已封堵；</li><li>Unblocking：解封中；</li><li>Unblocked：已解封。</li></ul>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>分页查询限制数，最大值为 100。</p><p>默认值：20</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>分页查询偏移量。</p><p>默认值：0</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`
}

type DescribeDDoSBlockRecordsRequest struct {
	*tchttp.BaseRequest
	
	// <p>查询的起始时间。最高支持近一年的数据查询。</p><p>参数格式：2026-02-04T11:30:00+08:00。</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>查询的结束时间。查询时间范围（EndTime - StartTime）需小于等于 31 天。</p><p>参数格式：2026-03-04T11:30:00+08:00。</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>过滤条件，Filters.Values 的上限为 20。该参数不填写时，返回当前 appid 下所有被封堵过的资源列表。详细的过滤条件如下：</p><ul><li> Resource：可按照被封堵的 IP 或者被封堵的资源六段式进行过滤；</li><li> Status：可按照被封堵的资源状态进行过滤。</li></ul><p>当 Filters.Name 取值为 Status 时，Filters.Values 取值有：</p><ul><li>Blocked：已封堵；</li><li>Unblocking：解封中；</li><li>Unblocked：已解封。</li></ul>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>分页查询限制数，最大值为 100。</p><p>默认值：20</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>分页查询偏移量。</p><p>默认值：0</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`
}

func (r *DescribeDDoSBlockRecordsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDDoSBlockRecordsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "Filters")
	delete(f, "Limit")
	delete(f, "Offset")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDDoSBlockRecordsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDDoSBlockRecordsResponseParams struct {
	// <p>封堵解封记录总数。</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>封堵解封记录。</p>
	BlockRecords []*DDoSBlockRecord `json:"BlockRecords,omitnil,omitempty" name:"BlockRecords"`

	// <p>解封次数配额信息。</p>
	UnblockQuotaInfo *DDoSUnblockQuota `json:"UnblockQuotaInfo,omitnil,omitempty" name:"UnblockQuotaInfo"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDDoSBlockRecordsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDDoSBlockRecordsResponseParams `json:"Response"`
}

func (r *DescribeDDoSBlockRecordsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDDoSBlockRecordsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDDoSProtectionPolicyRequestParams struct {
	// <p>防护实例 ID。</p>
	ProtectionId *string `json:"ProtectionId,omitnil,omitempty" name:"ProtectionId"`
}

type DescribeDDoSProtectionPolicyRequest struct {
	*tchttp.BaseRequest
	
	// <p>防护实例 ID。</p>
	ProtectionId *string `json:"ProtectionId,omitnil,omitempty" name:"ProtectionId"`
}

func (r *DescribeDDoSProtectionPolicyRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDDoSProtectionPolicyRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ProtectionId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDDoSProtectionPolicyRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDDoSProtectionPolicyResponseParams struct {
	// <p>DDoS 防护策略。</p>
	ProtectionPolicy *ProtectionPolicy `json:"ProtectionPolicy,omitnil,omitempty" name:"ProtectionPolicy"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDDoSProtectionPolicyResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDDoSProtectionPolicyResponseParams `json:"Response"`
}

func (r *DescribeDDoSProtectionPolicyResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDDoSProtectionPolicyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeProtectionResourcesRequestParams struct {
	// <p>防护实例 ID。</p>
	ProtectionId *string `json:"ProtectionId,omitnil,omitempty" name:"ProtectionId"`

	// <p>分页查询偏移量。默认值：0。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>分页查询限制数目。默认值：20，最大值：100。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>过滤条件。<p><code>Filters</code> 数组的元素个数上限为 20。不填写该参数时，返回防护实例下的全部防护资源。</p><p>支持的过滤字段：</p><ul><li><code>ResourceType</code>：按防护资源类型过滤。可选项：<ul><li><code>cvm</code>：云服务器。</li><li><code>lighthouse</code>：轻量应用服务器。</li><li><code>clb</code>：负载均衡。</li><li><code>eip</code>：弹性公网 IP。</li><li><code>waf</code>：Web 应用防火墙。</li><li><code>teo_l7_domain</code>：EdgeOne 域名。</li><li><code>teo_l4_proxy</code>：EdgeOne 四层代理。</li></ul></li></ul></p>
	Filters []*ProtectionFilter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

type DescribeProtectionResourcesRequest struct {
	*tchttp.BaseRequest
	
	// <p>防护实例 ID。</p>
	ProtectionId *string `json:"ProtectionId,omitnil,omitempty" name:"ProtectionId"`

	// <p>分页查询偏移量。默认值：0。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>分页查询限制数目。默认值：20，最大值：100。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>过滤条件。<p><code>Filters</code> 数组的元素个数上限为 20。不填写该参数时，返回防护实例下的全部防护资源。</p><p>支持的过滤字段：</p><ul><li><code>ResourceType</code>：按防护资源类型过滤。可选项：<ul><li><code>cvm</code>：云服务器。</li><li><code>lighthouse</code>：轻量应用服务器。</li><li><code>clb</code>：负载均衡。</li><li><code>eip</code>：弹性公网 IP。</li><li><code>waf</code>：Web 应用防火墙。</li><li><code>teo_l7_domain</code>：EdgeOne 域名。</li><li><code>teo_l4_proxy</code>：EdgeOne 四层代理。</li></ul></li></ul></p>
	Filters []*ProtectionFilter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

func (r *DescribeProtectionResourcesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeProtectionResourcesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ProtectionId")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Filters")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeProtectionResourcesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeProtectionResourcesResponseParams struct {
	// <p>符合条件的防护资源总数。</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>防护资源详细信息列表。</p>
	ResourceInfos []*ResourceInfo `json:"ResourceInfos,omitnil,omitempty" name:"ResourceInfos"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeProtectionResourcesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeProtectionResourcesResponseParams `json:"Response"`
}

func (r *DescribeProtectionResourcesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeProtectionResourcesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeProtectionsRequestParams struct {
	// <p>过滤条件。<p><code>Filters</code> 数组的元素个数上限为 20。不填写该参数时，返回当前账号下有权限的全部防护实例。</p><p>支持的过滤字段：</p><ul><li><code>Name</code>：按防护实例名称过滤。</li><li><code>ProtectionId</code>：按防护实例 ID 过滤。</li><li><code>ProtectionLevel</code>：按防护实例级别过滤。可选项：<ul><li><code>advanced</code>：增强防护。</li><li><code>ultimate</code>：卓越防护。</li></ul></li><li><code>Status</code>：按防护实例状态过滤。可选项：<ul><li><code>protecting</code>：防护中。</li><li><code>processing</code>：变更中。</li><li><code>disabling</code>：隔离中或删除中。</li><li><code>disabled</code>：已隔离。</li></ul></li><li><code>TagKey</code>：按标签键过滤。</li><li><code>TagValue</code>：按标签值过滤。</li></ul><p>模糊查询时支持过滤字段名包括 <code>Name</code>、<code>ProtectionId</code>、<code>ProtectionLevel</code>、<code>Status</code>、<code>TagKey</code>、<code>TagValue</code>。</p></p>
	Filters []*ProtectionFilter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>分页查询偏移量。默认值：0。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>分页查询限制数目。默认值：20，最大值：100。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeProtectionsRequest struct {
	*tchttp.BaseRequest
	
	// <p>过滤条件。<p><code>Filters</code> 数组的元素个数上限为 20。不填写该参数时，返回当前账号下有权限的全部防护实例。</p><p>支持的过滤字段：</p><ul><li><code>Name</code>：按防护实例名称过滤。</li><li><code>ProtectionId</code>：按防护实例 ID 过滤。</li><li><code>ProtectionLevel</code>：按防护实例级别过滤。可选项：<ul><li><code>advanced</code>：增强防护。</li><li><code>ultimate</code>：卓越防护。</li></ul></li><li><code>Status</code>：按防护实例状态过滤。可选项：<ul><li><code>protecting</code>：防护中。</li><li><code>processing</code>：变更中。</li><li><code>disabling</code>：隔离中或删除中。</li><li><code>disabled</code>：已隔离。</li></ul></li><li><code>TagKey</code>：按标签键过滤。</li><li><code>TagValue</code>：按标签值过滤。</li></ul><p>模糊查询时支持过滤字段名包括 <code>Name</code>、<code>ProtectionId</code>、<code>ProtectionLevel</code>、<code>Status</code>、<code>TagKey</code>、<code>TagValue</code>。</p></p>
	Filters []*ProtectionFilter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>分页查询偏移量。默认值：0。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>分页查询限制数目。默认值：20，最大值：100。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeProtectionsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeProtectionsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeProtectionsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeProtectionsResponseParams struct {
	// <p>符合条件的防护实例个数。</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>防护实例详细信息列表。</p>
	Protections []*ProtectionInfo `json:"Protections,omitnil,omitempty" name:"Protections"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeProtectionsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeProtectionsResponseParams `json:"Response"`
}

func (r *DescribeProtectionsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeProtectionsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeResourceProtectionsRequestParams struct {
	// <p>防护资源，须采用资源六段式格式。具体格式如下：<ul><li>云服务器：<code>qcs::cvm:${region}:uin/${uin}:instance/${InstanceId}</code></li><li>轻量应用服务器：<code>qcs::lighthouse:${region}:uin/${uin}:instance/${InstanceId}</code></li><li>负载均衡：<code>qcs::clb:${region}:uin/${uin}:clb/${LoadBalancerId}</code></li><li>弹性公网 IP：<code>qcs::cvm:${region}:uin/${uin}:eip/${AddressId}</code></li><li>Web 应用防火墙：<code>qcs::waf:${region}:uin/${uin}:waf/${InstanceId}</code></li><li>EdgeOne 域名：<code>qcs::teo::uin/${uin}:zone/${ZoneId}/Domain/${Domain}</code></li><li>EdgeOne 四层代理：<code>qcs::teo::uin/${uin}:zone/${ZoneId}/L4Proxy/${InstanceId}</code></li></ul></p><p>取值参考：<a href="https://cloud.tencent.com/document/product/598/67350">支持 CAM 的业务接口</a></p>
	Resources []*string `json:"Resources,omitnil,omitempty" name:"Resources"`
}

type DescribeResourceProtectionsRequest struct {
	*tchttp.BaseRequest
	
	// <p>防护资源，须采用资源六段式格式。具体格式如下：<ul><li>云服务器：<code>qcs::cvm:${region}:uin/${uin}:instance/${InstanceId}</code></li><li>轻量应用服务器：<code>qcs::lighthouse:${region}:uin/${uin}:instance/${InstanceId}</code></li><li>负载均衡：<code>qcs::clb:${region}:uin/${uin}:clb/${LoadBalancerId}</code></li><li>弹性公网 IP：<code>qcs::cvm:${region}:uin/${uin}:eip/${AddressId}</code></li><li>Web 应用防火墙：<code>qcs::waf:${region}:uin/${uin}:waf/${InstanceId}</code></li><li>EdgeOne 域名：<code>qcs::teo::uin/${uin}:zone/${ZoneId}/Domain/${Domain}</code></li><li>EdgeOne 四层代理：<code>qcs::teo::uin/${uin}:zone/${ZoneId}/L4Proxy/${InstanceId}</code></li></ul></p><p>取值参考：<a href="https://cloud.tencent.com/document/product/598/67350">支持 CAM 的业务接口</a></p>
	Resources []*string `json:"Resources,omitnil,omitempty" name:"Resources"`
}

func (r *DescribeResourceProtectionsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeResourceProtectionsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Resources")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeResourceProtectionsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeResourceProtectionsResponseParams struct {
	// <p>防护资源对应的防护实例列表。资源未绑定任何防护实例时，返回空数组。</p>
	ResourceProtections []*ResourceProtection `json:"ResourceProtections,omitnil,omitempty" name:"ResourceProtections"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeResourceProtectionsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeResourceProtectionsResponseParams `json:"Response"`
}

func (r *DescribeResourceProtectionsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeResourceProtectionsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type Filter struct {
	// <p>需要过滤的字段；具体可选择值请查看对应的引用接口。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>字段的过滤值。</p>
	Values []*string `json:"Values,omitnil,omitempty" name:"Values"`
}

type GeoBlockingConfig struct {
	// <p>封禁地域列表。采用<a href="https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2"> ISO 3166-1 alpha-2 </a>标准的两字代码。</p>
	GeoCode []*string `json:"GeoCode,omitnil,omitempty" name:"GeoCode"`
}

type IPACLRule struct {
	// <p>处置方式。</p><p>枚举值：</p><ul><li>drop： 黑名单（拦截）。</li><li>allow： 白名单（放行）。</li></ul>
	Action *string `json:"Action,omitnil,omitempty" name:"Action"`

	// <p>IP 列表。</p><p>参数格式：支持 IPv4、IPv6 和 CIDR 格式。</p>
	IPs []*string `json:"IPs,omitnil,omitempty" name:"IPs"`
}

type IPACLRules struct {
	// <p>IP 黑白名单规则列表。</p>
	Rules []*IPACLRule `json:"Rules,omitnil,omitempty" name:"Rules"`
}

// Predefined struct for user
type ModifyDDoSProtectionPolicyRequestParams struct {
	// <p>防护实例 ID。</p>
	ProtectionId *string `json:"ProtectionId,omitnil,omitempty" name:"ProtectionId"`

	// <p>防护策略。</p><p>支持部分修改：对于 <code>ProtectionPolicy</code> 下的各子策略，入参未传入的子策略保持原值不变。</p>
	ProtectionPolicy *ProtectionPolicy `json:"ProtectionPolicy,omitnil,omitempty" name:"ProtectionPolicy"`
}

type ModifyDDoSProtectionPolicyRequest struct {
	*tchttp.BaseRequest
	
	// <p>防护实例 ID。</p>
	ProtectionId *string `json:"ProtectionId,omitnil,omitempty" name:"ProtectionId"`

	// <p>防护策略。</p><p>支持部分修改：对于 <code>ProtectionPolicy</code> 下的各子策略，入参未传入的子策略保持原值不变。</p>
	ProtectionPolicy *ProtectionPolicy `json:"ProtectionPolicy,omitnil,omitempty" name:"ProtectionPolicy"`
}

func (r *ModifyDDoSProtectionPolicyRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyDDoSProtectionPolicyRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ProtectionId")
	delete(f, "ProtectionPolicy")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyDDoSProtectionPolicyRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyDDoSProtectionPolicyResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyDDoSProtectionPolicyResponse struct {
	*tchttp.BaseResponse
	Response *ModifyDDoSProtectionPolicyResponseParams `json:"Response"`
}

func (r *ModifyDDoSProtectionPolicyResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyDDoSProtectionPolicyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyProtectionRequestParams struct {
	// <p>防护实例 ID。</p>
	ProtectionId *string `json:"ProtectionId,omitnil,omitempty" name:"ProtectionId"`

	// <p>防护实例名称。</p><p>入参限制：防护实例名称最多 60 个字符，同一主账号下不可重名。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`
}

type ModifyProtectionRequest struct {
	*tchttp.BaseRequest
	
	// <p>防护实例 ID。</p>
	ProtectionId *string `json:"ProtectionId,omitnil,omitempty" name:"ProtectionId"`

	// <p>防护实例名称。</p><p>入参限制：防护实例名称最多 60 个字符，同一主账号下不可重名。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`
}

func (r *ModifyProtectionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyProtectionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ProtectionId")
	delete(f, "Name")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyProtectionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyProtectionResourceRequestParams struct {
	// <p>防护实例 ID。</p>
	ProtectionId *string `json:"ProtectionId,omitnil,omitempty" name:"ProtectionId"`

	// <p>操作类型。</p><p>枚举值：</p><ul><li>APPEND： 向防护实例中添加新的防护资源；</li><li>UPDATE： 替换防护实例中的全部防护资源；</li><li>REMOVE： 从防护实例中移除指定的防护资源。</li></ul><p>默认值：APPEND</p>
	Mode *string `json:"Mode,omitnil,omitempty" name:"Mode"`

	// <p>防护资源，须采用资源六段式格式。具体格式如下：<ul><li>云服务器：<code>qcs::cvm:${region}:uin/${uin}:instance/${InstanceId}</code></li><li>轻量应用服务器：<code>qcs::lighthouse:${region}:uin/${uin}:instance/${InstanceId}</code></li><li>负载均衡：<code>qcs::clb:${region}:uin/${uin}:clb/${LoadBalancerId}</code></li><li>弹性公网 IP：<code>qcs::cvm:${region}:uin/${uin}:eip/${AddressId}</code></li><li>Web 应用防火墙：<code>qcs::waf:${region}:uin/${uin}:waf/${InstanceId}</code></li><li>EdgeOne 域名：<code>qcs::teo::uin/${uin}:zone/${ZoneId}/Domain/${Domain}</code></li><li>EdgeOne 四层代理：<code>qcs::teo::uin/${uin}:zone/${ZoneId}/L4Proxy/${InstanceId}</code></li></ul></p><p>取值参考：<a href="https://cloud.tencent.com/document/product/598/67350">支持 CAM 的业务接口</a></p>
	Resources []*string `json:"Resources,omitnil,omitempty" name:"Resources"`

	// <p>冲突策略。</p><p>枚举值：</p><ul><li>REJECT： 若任一防护资源已存在于其他防护实例，则拒绝本次操作。</li><li>FORCE： 若任一防护资源已存在于其他防护实例，则强制将其添加至当前实例。</li></ul><p>默认值：REJECT</p>
	ConflictStrategy *string `json:"ConflictStrategy,omitnil,omitempty" name:"ConflictStrategy"`
}

type ModifyProtectionResourceRequest struct {
	*tchttp.BaseRequest
	
	// <p>防护实例 ID。</p>
	ProtectionId *string `json:"ProtectionId,omitnil,omitempty" name:"ProtectionId"`

	// <p>操作类型。</p><p>枚举值：</p><ul><li>APPEND： 向防护实例中添加新的防护资源；</li><li>UPDATE： 替换防护实例中的全部防护资源；</li><li>REMOVE： 从防护实例中移除指定的防护资源。</li></ul><p>默认值：APPEND</p>
	Mode *string `json:"Mode,omitnil,omitempty" name:"Mode"`

	// <p>防护资源，须采用资源六段式格式。具体格式如下：<ul><li>云服务器：<code>qcs::cvm:${region}:uin/${uin}:instance/${InstanceId}</code></li><li>轻量应用服务器：<code>qcs::lighthouse:${region}:uin/${uin}:instance/${InstanceId}</code></li><li>负载均衡：<code>qcs::clb:${region}:uin/${uin}:clb/${LoadBalancerId}</code></li><li>弹性公网 IP：<code>qcs::cvm:${region}:uin/${uin}:eip/${AddressId}</code></li><li>Web 应用防火墙：<code>qcs::waf:${region}:uin/${uin}:waf/${InstanceId}</code></li><li>EdgeOne 域名：<code>qcs::teo::uin/${uin}:zone/${ZoneId}/Domain/${Domain}</code></li><li>EdgeOne 四层代理：<code>qcs::teo::uin/${uin}:zone/${ZoneId}/L4Proxy/${InstanceId}</code></li></ul></p><p>取值参考：<a href="https://cloud.tencent.com/document/product/598/67350">支持 CAM 的业务接口</a></p>
	Resources []*string `json:"Resources,omitnil,omitempty" name:"Resources"`

	// <p>冲突策略。</p><p>枚举值：</p><ul><li>REJECT： 若任一防护资源已存在于其他防护实例，则拒绝本次操作。</li><li>FORCE： 若任一防护资源已存在于其他防护实例，则强制将其添加至当前实例。</li></ul><p>默认值：REJECT</p>
	ConflictStrategy *string `json:"ConflictStrategy,omitnil,omitempty" name:"ConflictStrategy"`
}

func (r *ModifyProtectionResourceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyProtectionResourceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ProtectionId")
	delete(f, "Mode")
	delete(f, "Resources")
	delete(f, "ConflictStrategy")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyProtectionResourceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyProtectionResourceResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyProtectionResourceResponse struct {
	*tchttp.BaseResponse
	Response *ModifyProtectionResourceResponseParams `json:"Response"`
}

func (r *ModifyProtectionResourceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyProtectionResourceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyProtectionResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyProtectionResponse struct {
	*tchttp.BaseResponse
	Response *ModifyProtectionResponseParams `json:"Response"`
}

func (r *ModifyProtectionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyProtectionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type PacketFilterCondition struct {
	// <p>报文匹配的起始位置。</p><p>枚举值：</p><ul><li>ip_header： 从 IP 头部开始匹配。</li><li>transport_header： 从 TCP/UDP 头部开始匹配。</li><li>payload： 从应用层载荷开始匹配。</li></ul>
	MatchBegin *string `json:"MatchBegin,omitnil,omitempty" name:"MatchBegin"`

	// <p>报文匹配内容。</p>
	Content *PacketMatchContent `json:"Content,omitnil,omitempty" name:"Content"`
}

type PacketFilterRule struct {
	// <p>匹配后执行的动作。</p><p>枚举值：</p><ul><li>drop： 丢弃。</li><li>allow： 放行。</li><li>drop_and_block： 丢弃并拉黑。</li><li>forward： 继续防护，即继续执行下一个防护子策略，而非特征过滤内的其他规则。</li></ul>
	Action *string `json:"Action,omitnil,omitempty" name:"Action"`

	// <p>协议类型。</p><p>枚举值：</p><ul><li>tcp： TCP 协议。</li><li>udp： UDP 协议。</li><li>all： 所有协议。</li></ul>
	Protocol *string `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// <p>报文长度范围。</p>
	PacketSizeRange *SizeRange `json:"PacketSizeRange,omitnil,omitempty" name:"PacketSizeRange"`

	// <p>源端口范围。</p>
	SourcePortRange *PortRange `json:"SourcePortRange,omitnil,omitempty" name:"SourcePortRange"`

	// <p>目的端口范围。</p>
	DestinationPortRange *PortRange `json:"DestinationPortRange,omitnil,omitempty" name:"DestinationPortRange"`

	// <p>报文匹配条件列表。</p>
	PacketFilterConditions []*PacketFilterCondition `json:"PacketFilterConditions,omitnil,omitempty" name:"PacketFilterConditions"`
}

type PacketFilterRules struct {
	// <p>特征过滤规则列表。</p>
	Rules []*PacketFilterRule `json:"Rules,omitnil,omitempty" name:"Rules"`
}

type PacketMatchContent struct {
	// <p>匹配值 Value 的格式类型。</p><p>枚举值：</p><ul><li>string： 明文字符串。</li><li>hex： 十六进制字符串。</li></ul>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>匹配值。Type=string 时为明文字符串，例如 <code>GET /index</code>；Type=hex 时为十六进制字符串，例如 <code>0x7e2f68656c6c6f</code>。</p>
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`

	// <p>匹配起始偏移量，从匹配起始位置（MatchBegin）开始计算。</p><p>取值范围：[0, 1500]</p><p>单位：字节</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>检查深度，即从 Offset 开始的最大检查字节数。</p><p>取值范围：[0, 1500]</p><p>单位：字节</p>
	Depth *uint64 `json:"Depth,omitnil,omitempty" name:"Depth"`
}

type PortACLRule struct {
	// <p>源端口范围。</p>
	SourcePortRange *PortRange `json:"SourcePortRange,omitnil,omitempty" name:"SourcePortRange"`

	// <p>目的端口范围。</p>
	DestinationPortRange *PortRange `json:"DestinationPortRange,omitnil,omitempty" name:"DestinationPortRange"`

	// <p>协议类型。</p><p>枚举值：</p><ul><li>all ： 所有协议。</li><li>tcp： TCP 协议。</li><li>udp： UDP 协议。</li></ul>
	Protocol *string `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// <p>处置动作。</p><p>枚举值：</p><ul><li>drop： 丢弃。</li><li>allow： 放行。</li><li>forward： 继续防护，即继续执行下一个防护子策略模块，而非端口过滤内的其他规则。</li></ul>
	Action *string `json:"Action,omitnil,omitempty" name:"Action"`
}

type PortACLRules struct {
	// <p>端口过滤规则列表。</p>
	Rules []*PortACLRule `json:"Rules,omitnil,omitempty" name:"Rules"`
}

type PortRange struct {
	// <p>起始端口。</p><p>取值范围：[1, 65535]</p><p>与 <code>ToPort</code> 相同时表示单个端口。</p>
	FromPort *uint64 `json:"FromPort,omitnil,omitempty" name:"FromPort"`

	// <p>结束端口</p><p>取值范围：[1, 65535]</p>
	ToPort *uint64 `json:"ToPort,omitnil,omitempty" name:"ToPort"`
}

type ProtectionFilter struct {
	// <p>需要过滤的字段名。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>对应字段的过滤值。</p>
	Values []*string `json:"Values,omitnil,omitempty" name:"Values"`

	// <p>是否启用模糊查询。</p>
	Fuzzy *bool `json:"Fuzzy,omitnil,omitempty" name:"Fuzzy"`
}

type ProtectionInfo struct {
	// <p>防护实例 ID。</p>
	ProtectionId *string `json:"ProtectionId,omitnil,omitempty" name:"ProtectionId"`

	// <p>防护实例名称。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>防护实例的防护级别。</p><p>枚举值：</p><ul><li>advanced： 增强防护；</li><li>ultimate： 卓越防护。</li></ul>
	ProtectionLevel *string `json:"ProtectionLevel,omitnil,omitempty" name:"ProtectionLevel"`

	// <p>防护实例状态。</p><p>枚举值：</p><ul><li>protecting： 防护中；</li><li>processing： 变更中；</li><li>disabling： 停用中；</li><li>disabled： 已停用。</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>资源标签列表。</p>
	Tags []*TagInfo `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>防护实例中的防护资源数量。</p>
	ResourceCount *int64 `json:"ResourceCount,omitnil,omitempty" name:"ResourceCount"`
}

type ProtectionPolicy struct {
	// <p>默认防护配置。</p>
	DefaultProtection *DefaultProtectionConfig `json:"DefaultProtection,omitnil,omitempty" name:"DefaultProtection"`

	// <p>IP 黑白名单规则列表。</p>
	IPACLRules *IPACLRules `json:"IPACLRules,omitnil,omitempty" name:"IPACLRules"`

	// <p>端口过滤规则列表。</p>
	PortACLRules *PortACLRules `json:"PortACLRules,omitnil,omitempty" name:"PortACLRules"`

	// <p>限速规则列表。</p>
	SpeedLimitRules *SpeedLimitRules `json:"SpeedLimitRules,omitnil,omitempty" name:"SpeedLimitRules"`

	// <p>包特征过滤规则列表。</p>
	PacketFilterRules *PacketFilterRules `json:"PacketFilterRules,omitnil,omitempty" name:"PacketFilterRules"`

	// <p>区域封禁配置。</p>
	GeoBlocking *GeoBlockingConfig `json:"GeoBlocking,omitnil,omitempty" name:"GeoBlocking"`

	// <p>协议封禁配置。</p>
	ProtocolBlocking *ProtocolBlockingConfig `json:"ProtocolBlocking,omitnil,omitempty" name:"ProtocolBlocking"`

	// <p>连接类攻击防护配置。</p>
	ConnectionProtection *ConnectionProtectionConfig `json:"ConnectionProtection,omitnil,omitempty" name:"ConnectionProtection"`

	// <p>流量签名配置。</p>
	TrafficSignature *TrafficSignatureConfig `json:"TrafficSignature,omitnil,omitempty" name:"TrafficSignature"`
}

type ProtocolBlockingConfig struct {
	// <p>TCP 协议封禁。</p><p>枚举值：</p><ul><li>on： 开启</li><li>off： 关闭</li></ul>
	TCPProtocol *string `json:"TCPProtocol,omitnil,omitempty" name:"TCPProtocol"`

	// <p>UDP 协议封禁。</p><p>枚举值：</p><ul><li>on： 开启</li><li>off： 关闭</li></ul>
	UDPProtocol *string `json:"UDPProtocol,omitnil,omitempty" name:"UDPProtocol"`

	// <p>ICMP 协议封禁。</p><p>枚举值：</p><ul><li>on： 开启</li><li>off： 关闭</li></ul>
	ICMPProtocol *string `json:"ICMPProtocol,omitnil,omitempty" name:"ICMPProtocol"`

	// <p>其它协议封禁（除 TCP/UDP/ICMP 外的协议）。</p><p>枚举值：</p><ul><li>on： 开启</li><li>off： 关闭</li></ul>
	OtherProtocol *string `json:"OtherProtocol,omitnil,omitempty" name:"OtherProtocol"`
}

type ResourceInfo struct {
	// <p>防护资源的资源六段式标识。</p>
	Resource *string `json:"Resource,omitnil,omitempty" name:"Resource"`

	// <p>防护资源类型。</p><p>枚举值：</p><ul><li>cvm： 云服务器</li><li>lighthouse： 轻量应用服务器</li><li>clb： 负载均衡</li><li>eip： 弹性公网 IP</li><li>waf： Web 应用防火墙</li><li>teo_l7_domain： EdgeOne 域名</li><li>teo_l4_proxy： EdgeOne 四层代理</li></ul>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>防护资源的防护状态。</p><p>枚举值：</p><ul><li>protecting： 防护中</li><li>processing： 防护变更中</li><li>disabling： 防护停用中</li><li>disabled： 防护已停用</li><li>process_failed： 防护变更失败</li><li>disabled_failed： 防护停用失败</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>防护资源所属地域，例如 <code>ap-beijing</code>。</p><p>资源类型为 EdgeOne 时，Region 取以下枚举值：</p><ul><li>global：全球可用区。</li><li>mainland：中国大陆可用区。</li><li>overseas：全球可用区（中国大陆除外）。</li></ul>
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// <p>公网访问地址。</p><ul><li>资源类型是以公网 IP 提供接入的云资产时，返回对应的公网 IP。</li><li>资源类型是以域名提供接入的云资产时，返回对应域名，例如 <a href="https://cloud.tencent.com/document/product/214/86948">域名化负载均衡实例</a>。</li><li>资源类型为 EdgeOne 四层代理或七层域名时，不返回该字段。</li></ul>
	PublicAddresses []*string `json:"PublicAddresses,omitnil,omitempty" name:"PublicAddresses"`
}

type ResourceProtection struct {
	// <p>防护资源的资源六段式标识。</p>
	Resource *string `json:"Resource,omitnil,omitempty" name:"Resource"`

	// <p>该资源绑定的防护实例 ID。</p>
	ProtectionId *string `json:"ProtectionId,omitnil,omitempty" name:"ProtectionId"`
}

type SizeRange struct {
	// <p>最小值。</p><p>与 <code>Max</code> 相等时表示单个值。</p>
	Min *uint64 `json:"Min,omitnil,omitempty" name:"Min"`

	// <p>最大值。</p>
	Max *uint64 `json:"Max,omitnil,omitempty" name:"Max"`
}

type SpeedLimitRule struct {
	// <p>IP 协议号。取值参考 <a href="https://en.wikipedia.org/wiki/List_of_IP_protocol_numbers">IP 协议号列表</a> 。</p><p>参数格式：0-255 范围的数字。支持单个 IP 协议号和 IP 协议号范围。</p><p><code>0-255</code> 表示全部协议。</p>
	IPProtocolNumbers []*string `json:"IPProtocolNumbers,omitnil,omitempty" name:"IPProtocolNumbers"`

	// <p>目的端口范围列表。</p>
	DestinationPortRanges []*PortRange `json:"DestinationPortRanges,omitnil,omitempty" name:"DestinationPortRanges"`

	// <p>限速统计维度。</p><p>枚举值：</p><ul><li>destination_ip： 按目的 IP 维度统计。</li><li>source_destination_ip： 按源 IP + 目的 IP 维度统计。</li></ul>
	Mode *string `json:"Mode,omitnil,omitempty" name:"Mode"`

	// <p>流量带宽限制。</p><p>取值范围：[0, 4294967295]</p><p>单位：bps</p><p>为 0 时表示不限制。BandwidthLimit 和 PacketRateLimit 至少需要设置一个大于 0 的值。</p>
	BandwidthLimit *uint64 `json:"BandwidthLimit,omitnil,omitempty" name:"BandwidthLimit"`

	// <p>包速率限制。</p><p>取值范围：[0, 4294967295]</p><p>单位：pps</p><p>为 0 时表示不限制。BandwidthLimit 和 PacketRateLimit 至少需要设置一个大于 0 的值。</p>
	PacketRateLimit *uint64 `json:"PacketRateLimit,omitnil,omitempty" name:"PacketRateLimit"`
}

type SpeedLimitRules struct {
	// <p>端口限速规则列表。</p>
	Rules []*SpeedLimitRule `json:"Rules,omitnil,omitempty" name:"Rules"`
}

type TagInfo struct {
	// <p>标签键。</p>
	TagKey *string `json:"TagKey,omitnil,omitempty" name:"TagKey"`

	// <p>标签值。</p>
	TagValue *string `json:"TagValue,omitnil,omitempty" name:"TagValue"`
}

type TrafficSignatureConfig struct {
	// <p>流量签名配置开关。</p>
	Switch *string `json:"Switch,omitnil,omitempty" name:"Switch"`

	// <p>流量签名密钥。</p>
	TrafficSignatureKeys []*string `json:"TrafficSignatureKeys,omitnil,omitempty" name:"TrafficSignatureKeys"`

	// <p>UDP 协议校验的端口范围，支持输入多个端口或端口范围。</p>
	UdpCheckPortRanges []*PortRange `json:"UdpCheckPortRanges,omitnil,omitempty" name:"UdpCheckPortRanges"`

	// <p>TCP 协议校验的端口范围，支持输入多个端口或端口范围。</p>
	TcpCheckPortRanges []*PortRange `json:"TcpCheckPortRanges,omitnil,omitempty" name:"TcpCheckPortRanges"`

	// <p>UDP 协议下签名在数据包负载中的起始偏移位置，支持 0 至 100 字节偏移量。默认为0。</p>
	UdpTrafficSignatureOffset *uint64 `json:"UdpTrafficSignatureOffset,omitnil,omitempty" name:"UdpTrafficSignatureOffset"`

	// <p>TCP 协议下签名在数据包负载中的起始偏移位置，支持 0 至 100 字节偏移量。默认为0</p>
	TcpTrafficSignatureOffset *int64 `json:"TcpTrafficSignatureOffset,omitnil,omitempty" name:"TcpTrafficSignatureOffset"`
}

// Predefined struct for user
type UnblockResourcesRequestParams struct {
	// <p>申请解封的资源列表。支持按照公网 IP 解封；可通过 DescribeDDoSBlockRecords 接口获取被封堵的资源详情。参数示例如下：</p><ul><li>公网 IP：117.175.94.230。</li></ul><p>入参限制：列表长度最大限制 10。</p>
	Resources []*string `json:"Resources,omitnil,omitempty" name:"Resources"`
}

type UnblockResourcesRequest struct {
	*tchttp.BaseRequest
	
	// <p>申请解封的资源列表。支持按照公网 IP 解封；可通过 DescribeDDoSBlockRecords 接口获取被封堵的资源详情。参数示例如下：</p><ul><li>公网 IP：117.175.94.230。</li></ul><p>入参限制：列表长度最大限制 10。</p>
	Resources []*string `json:"Resources,omitnil,omitempty" name:"Resources"`
}

func (r *UnblockResourcesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UnblockResourcesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Resources")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UnblockResourcesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UnblockResourcesResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UnblockResourcesResponse struct {
	*tchttp.BaseResponse
	Response *UnblockResourcesResponseParams `json:"Response"`
}

func (r *UnblockResourcesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UnblockResourcesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}