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

package v20250115

import (
    tcerr "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/errors"
    tchttp "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/http"
    "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/json"
)

type AcceleratorAreas struct {
	// <p>加速地域。</p>
	AccelerateRegion *string `json:"AccelerateRegion,omitnil,omitempty" name:"AccelerateRegion"`

	// <p>加速地域名称。</p>
	AccelerateRegionName *string `json:"AccelerateRegionName,omitnil,omitempty" name:"AccelerateRegionName"`

	// <p>带宽。</p>
	Bandwidth *uint64 `json:"Bandwidth,omitnil,omitempty" name:"Bandwidth"`

	// <p>支持&#39;BGP&#39;, &#39;QUALITY_BGP&#39;, &#39;STATIC_IP&#39;，默认BGP。</p><p>枚举值：</p><ul><li>BGP： BGP</li><li>STATIC_IP： 三网</li><li>QUALITY_BGP： 精品BGP</li></ul>
	IspType *string `json:"IspType,omitnil,omitempty" name:"IspType"`

	// <p>仅支持IPv4，默认是IPv4。</p>
	IpVersion *string `json:"IpVersion,omitnil,omitempty" name:"IpVersion"`

	// <p>加速地域ID。</p>
	AcceleratorAreaId *string `json:"AcceleratorAreaId,omitnil,omitempty" name:"AcceleratorAreaId"`

	// <p>IP。</p>
	IpAddress []*string `json:"IpAddress,omitnil,omitempty" name:"IpAddress"`

	// <p>IP信息。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IpAddressInfoSet []*IpAddressInfoSet `json:"IpAddressInfoSet,omitnil,omitempty" name:"IpAddressInfoSet"`
}

type AcceleratorRegionSet struct {
	// <p>地域名称。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>是否可用；0：不可用，1:可用。</p>
	IsAvailable *int64 `json:"IsAvailable,omitnil,omitempty" name:"IsAvailable"`

	// <p>地域。</p>
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// <p>地区名称。</p>
	AreaName *string `json:"AreaName,omitnil,omitempty" name:"AreaName"`

	// <p>是否中国地域。1 代表是中国地域，0代表不是中国地域。</p>
	IsChinaMainland *uint64 `json:"IsChinaMainland,omitnil,omitempty" name:"IsChinaMainland"`

	// <p>支持IspType类型。</p>
	SupportIspType []*string `json:"SupportIspType,omitnil,omitempty" name:"SupportIspType"`

	// <p>是否腾讯云地域。1代表是腾讯云地域，0代表不是。</p>
	IsTencentRegion *uint64 `json:"IsTencentRegion,omitnil,omitempty" name:"IsTencentRegion"`
}

type AclEntries struct {
	// <p>协议。</p><p>入参限制：支持配置&#39;TCP&#39;, &#39;UDP&#39;, &#39;ALL&#39;；</p>
	Protocol *string `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// <p>端口。</p>
	Port *string `json:"Port,omitnil,omitempty" name:"Port"`

	// <p>网段。</p>
	SourceCidrBlock *string `json:"SourceCidrBlock,omitnil,omitempty" name:"SourceCidrBlock"`

	// <p>执行动作。</p><p>入参限制：支持配置&#39;ACCEPT&#39;, &#39;DROP&#39;；</p>
	Policy *string `json:"Policy,omitnil,omitempty" name:"Policy"`

	// <p>描述信息，最大长度不能超过100个字节。</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`
}

// Predefined struct for user
type CreateAccelerateAreasRequestParams struct {
	// <p>全球加速实例ID。</p>
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`

	// <p>加速地域信息。一次最多创建10组加速地域。</p>
	AcceleratorAreas []*CreateAcceleratorAreasInfo `json:"AcceleratorAreas,omitnil,omitempty" name:"AcceleratorAreas"`
}

type CreateAccelerateAreasRequest struct {
	*tchttp.BaseRequest
	
	// <p>全球加速实例ID。</p>
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`

	// <p>加速地域信息。一次最多创建10组加速地域。</p>
	AcceleratorAreas []*CreateAcceleratorAreasInfo `json:"AcceleratorAreas,omitnil,omitempty" name:"AcceleratorAreas"`
}

func (r *CreateAccelerateAreasRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateAccelerateAreasRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GlobalAcceleratorId")
	delete(f, "AcceleratorAreas")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateAccelerateAreasRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateAccelerateAreasResponseParams struct {
	// <p>异步任务ID。</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateAccelerateAreasResponse struct {
	*tchttp.BaseResponse
	Response *CreateAccelerateAreasResponseParams `json:"Response"`
}

func (r *CreateAccelerateAreasResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateAccelerateAreasResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CreateAcceleratorAreasInfo struct {
	// <p>加速地域</p>
	AccelerateRegion *string `json:"AccelerateRegion,omitnil,omitempty" name:"AccelerateRegion"`

	// <p>带宽</p><p>单位：Mbps</p>
	Bandwidth *uint64 `json:"Bandwidth,omitnil,omitempty" name:"Bandwidth"`

	// <p>公网质量类型</p><p>枚举值：</p><ul><li>BGP： BGP</li><li>QUALITY_BGP： 精品BGP</li><li>STATIC_IP： 三网</li></ul><p>默认值：BGP</p>
	IspType *string `json:"IspType,omitnil,omitempty" name:"IspType"`

	// <p>IP 地址协议</p><p>枚举值：</p><ul><li>IPv4： IPv4</li></ul><p>默认值：IPv4</p>
	IpVersion *string `json:"IpVersion,omitnil,omitempty" name:"IpVersion"`
}

// Predefined struct for user
type CreateEndpointGroupRequestParams struct {
	// <p>全球加速实例ID。</p>
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`

	// <p>监听器ID。</p>
	ListenerId *string `json:"ListenerId,omitnil,omitempty" name:"ListenerId"`

	// <p>终端节点组类型。</p><p>枚举值：</p><ul><li>VIRTUAL： 自定义终端节点组</li><li>DEFAULT： 默认终端节点组</li></ul>
	EndpointGroupType *string `json:"EndpointGroupType,omitnil,omitempty" name:"EndpointGroupType"`

	// <p>终端节点组配置。</p>
	EndpointGroupConfiguration *EndpointGroupConfiguration `json:"EndpointGroupConfiguration,omitnil,omitempty" name:"EndpointGroupConfiguration"`
}

type CreateEndpointGroupRequest struct {
	*tchttp.BaseRequest
	
	// <p>全球加速实例ID。</p>
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`

	// <p>监听器ID。</p>
	ListenerId *string `json:"ListenerId,omitnil,omitempty" name:"ListenerId"`

	// <p>终端节点组类型。</p><p>枚举值：</p><ul><li>VIRTUAL： 自定义终端节点组</li><li>DEFAULT： 默认终端节点组</li></ul>
	EndpointGroupType *string `json:"EndpointGroupType,omitnil,omitempty" name:"EndpointGroupType"`

	// <p>终端节点组配置。</p>
	EndpointGroupConfiguration *EndpointGroupConfiguration `json:"EndpointGroupConfiguration,omitnil,omitempty" name:"EndpointGroupConfiguration"`
}

func (r *CreateEndpointGroupRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateEndpointGroupRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GlobalAcceleratorId")
	delete(f, "ListenerId")
	delete(f, "EndpointGroupType")
	delete(f, "EndpointGroupConfiguration")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateEndpointGroupRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateEndpointGroupResponseParams struct {
	// <p>任务ID。</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>终端节点组实例ID。</p>
	EndpointGroupId *string `json:"EndpointGroupId,omitnil,omitempty" name:"EndpointGroupId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateEndpointGroupResponse struct {
	*tchttp.BaseResponse
	Response *CreateEndpointGroupResponseParams `json:"Response"`
}

func (r *CreateEndpointGroupResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateEndpointGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateForwardingPolicyRequestParams struct {
	// <p>全球加速实例ID。</p>
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`

	// <p>监听器ID。</p>
	ListenerId *string `json:"ListenerId,omitnil,omitempty" name:"ListenerId"`

	// <p>域名。</p><p>参数格式：必须满足正则表达式：^(?:*.)?(<a href="?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9]">a-zA-Z0-9</a>?.)+[a-zA-Z]{2,}$</p><p>入参限制：长度范围是1-128</p>
	Host *string `json:"Host,omitnil,omitempty" name:"Host"`
}

type CreateForwardingPolicyRequest struct {
	*tchttp.BaseRequest
	
	// <p>全球加速实例ID。</p>
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`

	// <p>监听器ID。</p>
	ListenerId *string `json:"ListenerId,omitnil,omitempty" name:"ListenerId"`

	// <p>域名。</p><p>参数格式：必须满足正则表达式：^(?:*.)?(<a href="?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9]">a-zA-Z0-9</a>?.)+[a-zA-Z]{2,}$</p><p>入参限制：长度范围是1-128</p>
	Host *string `json:"Host,omitnil,omitempty" name:"Host"`
}

func (r *CreateForwardingPolicyRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateForwardingPolicyRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GlobalAcceleratorId")
	delete(f, "ListenerId")
	delete(f, "Host")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateForwardingPolicyRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateForwardingPolicyResponseParams struct {
	// <p>异步任务ID。</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>七层转发策略ID。</p>
	ForwardingPolicyId *string `json:"ForwardingPolicyId,omitnil,omitempty" name:"ForwardingPolicyId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateForwardingPolicyResponse struct {
	*tchttp.BaseResponse
	Response *CreateForwardingPolicyResponseParams `json:"Response"`
}

func (r *CreateForwardingPolicyResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateForwardingPolicyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateForwardingRuleRequestParams struct {
	// <p>全球加速实例ID。</p>
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`

	// <p>监听器ID。</p>
	ListenerId *string `json:"ListenerId,omitnil,omitempty" name:"ListenerId"`

	// <p>策略ID。</p>
	ForwardingPolicyId *string `json:"ForwardingPolicyId,omitnil,omitempty" name:"ForwardingPolicyId"`

	// <p>七层转发规则条件信息。</p><p>数组长度最大不能超过1。</p>
	RuleConditions []*RuleCondition `json:"RuleConditions,omitnil,omitempty" name:"RuleConditions"`

	// <p>七层转发规则行为信息。</p><p>数组长度最大不能超过1。</p>
	RuleActions []*RuleAction `json:"RuleActions,omitnil,omitempty" name:"RuleActions"`

	// <p>回源Header信息。</p><p>数组长度最大不能超过5。当RuleActions.RuleActionType是ForwardGroup时，此字段必传。</p>
	OriginHeaders []*OriginHeader `json:"OriginHeaders,omitnil,omitempty" name:"OriginHeaders"`

	// <p>是否开启回源sni。</p><p>默认值：True</p>
	EnableOriginSni *bool `json:"EnableOriginSni,omitnil,omitempty" name:"EnableOriginSni"`

	// <p>回源sni。长度不能超过80。</p><p>默认值：$host</p>
	OriginSni *string `json:"OriginSni,omitnil,omitempty" name:"OriginSni"`

	// <p>回源host。</p><p>入参限制：长度不超过80。</p><p>当RuleActions.RuleActionType是ForwardGroup时，此字段必传。</p>
	OriginHost *string `json:"OriginHost,omitnil,omitempty" name:"OriginHost"`

	// <p>源站响应头</p><p>数组长度不超过5。可以传空数组，代表清空配置。</p>
	ResponseHeaders []*ResponseHeaders `json:"ResponseHeaders,omitnil,omitempty" name:"ResponseHeaders"`

	// <p>删除源站响应头</p><p>数组长度不超过5。可以传空数组，代表清空配置。</p>
	HideResponseHeaders []*HideResponseHeaders `json:"HideResponseHeaders,omitnil,omitempty" name:"HideResponseHeaders"`
}

type CreateForwardingRuleRequest struct {
	*tchttp.BaseRequest
	
	// <p>全球加速实例ID。</p>
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`

	// <p>监听器ID。</p>
	ListenerId *string `json:"ListenerId,omitnil,omitempty" name:"ListenerId"`

	// <p>策略ID。</p>
	ForwardingPolicyId *string `json:"ForwardingPolicyId,omitnil,omitempty" name:"ForwardingPolicyId"`

	// <p>七层转发规则条件信息。</p><p>数组长度最大不能超过1。</p>
	RuleConditions []*RuleCondition `json:"RuleConditions,omitnil,omitempty" name:"RuleConditions"`

	// <p>七层转发规则行为信息。</p><p>数组长度最大不能超过1。</p>
	RuleActions []*RuleAction `json:"RuleActions,omitnil,omitempty" name:"RuleActions"`

	// <p>回源Header信息。</p><p>数组长度最大不能超过5。当RuleActions.RuleActionType是ForwardGroup时，此字段必传。</p>
	OriginHeaders []*OriginHeader `json:"OriginHeaders,omitnil,omitempty" name:"OriginHeaders"`

	// <p>是否开启回源sni。</p><p>默认值：True</p>
	EnableOriginSni *bool `json:"EnableOriginSni,omitnil,omitempty" name:"EnableOriginSni"`

	// <p>回源sni。长度不能超过80。</p><p>默认值：$host</p>
	OriginSni *string `json:"OriginSni,omitnil,omitempty" name:"OriginSni"`

	// <p>回源host。</p><p>入参限制：长度不超过80。</p><p>当RuleActions.RuleActionType是ForwardGroup时，此字段必传。</p>
	OriginHost *string `json:"OriginHost,omitnil,omitempty" name:"OriginHost"`

	// <p>源站响应头</p><p>数组长度不超过5。可以传空数组，代表清空配置。</p>
	ResponseHeaders []*ResponseHeaders `json:"ResponseHeaders,omitnil,omitempty" name:"ResponseHeaders"`

	// <p>删除源站响应头</p><p>数组长度不超过5。可以传空数组，代表清空配置。</p>
	HideResponseHeaders []*HideResponseHeaders `json:"HideResponseHeaders,omitnil,omitempty" name:"HideResponseHeaders"`
}

func (r *CreateForwardingRuleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateForwardingRuleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GlobalAcceleratorId")
	delete(f, "ListenerId")
	delete(f, "ForwardingPolicyId")
	delete(f, "RuleConditions")
	delete(f, "RuleActions")
	delete(f, "OriginHeaders")
	delete(f, "EnableOriginSni")
	delete(f, "OriginSni")
	delete(f, "OriginHost")
	delete(f, "ResponseHeaders")
	delete(f, "HideResponseHeaders")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateForwardingRuleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateForwardingRuleResponseParams struct {
	// <p>异步任务ID。</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>七层转发规则ID。</p>
	ForwardingRuleId *string `json:"ForwardingRuleId,omitnil,omitempty" name:"ForwardingRuleId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateForwardingRuleResponse struct {
	*tchttp.BaseResponse
	Response *CreateForwardingRuleResponseParams `json:"Response"`
}

func (r *CreateForwardingRuleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateForwardingRuleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateGlobalAcceleratorAccessLogRequestParams struct {
	// <p>GA实例唯一Id</p>
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`

	// <p>监听器Id</p>
	ListenerId *string `json:"ListenerId,omitnil,omitempty" name:"ListenerId"`

	// <p>终端节点组Id</p>
	EndpointGroupId *string `json:"EndpointGroupId,omitnil,omitempty" name:"EndpointGroupId"`

	// <p>日志集所在地域</p>
	CloudRegion *string `json:"CloudRegion,omitnil,omitempty" name:"CloudRegion"`

	// <p>日志主题Id</p>
	CloudLogId *string `json:"CloudLogId,omitnil,omitempty" name:"CloudLogId"`

	// <p>日志集Id</p>
	CloudLogSetId *string `json:"CloudLogSetId,omitnil,omitempty" name:"CloudLogSetId"`

	// <p>指定采集字段</p><p>枚举值：</p><ul><li>session_time： 四层，会话持续时间</li><li>upstream_bytes_received： 四层、七层，从终端节点接收的字节数</li><li>upstream_bytes_sent： 四层、七层，发送给终端节点的字节数</li><li>request_method： 七层，GET/POST</li><li>scheme： 七层，http/https</li><li>request_uri： 七层，客户端原始请求的URI</li><li>uri： 七层，当前请求的URI</li><li>host： 七层，客户端访问域名（七层）</li><li>remote_user： 七层，基本认证时的用户名（未认证时为&quot;-&quot;）</li><li>http_user_agent： 七层，客户端浏览器标识</li><li>http_referer： 七层，请求来源URL（直接从地址栏访问时为&quot;-&quot;）</li><li>http_x_forwarded_for： 七层，记录客户端原始IP及经过的代理服务器IP链</li><li>content_type： 七层，content_type</li><li>body_bytes_sent： 七层，发送给客户端的http body大小，不包含header</li><li>request_time： 七层，从接收到客户端请求的第一个字节到发送完响应最后一个字节之间的总时间（单位：秒）</li><li>sent_http_content_type： 七层，响应内容类型</li><li>upstream_header_time： 七层，终端节点的响应头到达时间</li><li>upstream_response_length： 七层，终端节点返回的响应体长度</li><li>upstream_response_time： 七层，终端节点完整响应时间</li><li>upstream_status： 七层，终端节点返回的HTTP状态码</li></ul>
	FieldKeys []*string `json:"FieldKeys,omitnil,omitempty" name:"FieldKeys"`

	// <p>日志描述</p>
	FlowLogDescription *string `json:"FlowLogDescription,omitnil,omitempty" name:"FlowLogDescription"`
}

type CreateGlobalAcceleratorAccessLogRequest struct {
	*tchttp.BaseRequest
	
	// <p>GA实例唯一Id</p>
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`

	// <p>监听器Id</p>
	ListenerId *string `json:"ListenerId,omitnil,omitempty" name:"ListenerId"`

	// <p>终端节点组Id</p>
	EndpointGroupId *string `json:"EndpointGroupId,omitnil,omitempty" name:"EndpointGroupId"`

	// <p>日志集所在地域</p>
	CloudRegion *string `json:"CloudRegion,omitnil,omitempty" name:"CloudRegion"`

	// <p>日志主题Id</p>
	CloudLogId *string `json:"CloudLogId,omitnil,omitempty" name:"CloudLogId"`

	// <p>日志集Id</p>
	CloudLogSetId *string `json:"CloudLogSetId,omitnil,omitempty" name:"CloudLogSetId"`

	// <p>指定采集字段</p><p>枚举值：</p><ul><li>session_time： 四层，会话持续时间</li><li>upstream_bytes_received： 四层、七层，从终端节点接收的字节数</li><li>upstream_bytes_sent： 四层、七层，发送给终端节点的字节数</li><li>request_method： 七层，GET/POST</li><li>scheme： 七层，http/https</li><li>request_uri： 七层，客户端原始请求的URI</li><li>uri： 七层，当前请求的URI</li><li>host： 七层，客户端访问域名（七层）</li><li>remote_user： 七层，基本认证时的用户名（未认证时为&quot;-&quot;）</li><li>http_user_agent： 七层，客户端浏览器标识</li><li>http_referer： 七层，请求来源URL（直接从地址栏访问时为&quot;-&quot;）</li><li>http_x_forwarded_for： 七层，记录客户端原始IP及经过的代理服务器IP链</li><li>content_type： 七层，content_type</li><li>body_bytes_sent： 七层，发送给客户端的http body大小，不包含header</li><li>request_time： 七层，从接收到客户端请求的第一个字节到发送完响应最后一个字节之间的总时间（单位：秒）</li><li>sent_http_content_type： 七层，响应内容类型</li><li>upstream_header_time： 七层，终端节点的响应头到达时间</li><li>upstream_response_length： 七层，终端节点返回的响应体长度</li><li>upstream_response_time： 七层，终端节点完整响应时间</li><li>upstream_status： 七层，终端节点返回的HTTP状态码</li></ul>
	FieldKeys []*string `json:"FieldKeys,omitnil,omitempty" name:"FieldKeys"`

	// <p>日志描述</p>
	FlowLogDescription *string `json:"FlowLogDescription,omitnil,omitempty" name:"FlowLogDescription"`
}

func (r *CreateGlobalAcceleratorAccessLogRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateGlobalAcceleratorAccessLogRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GlobalAcceleratorId")
	delete(f, "ListenerId")
	delete(f, "EndpointGroupId")
	delete(f, "CloudRegion")
	delete(f, "CloudLogId")
	delete(f, "CloudLogSetId")
	delete(f, "FieldKeys")
	delete(f, "FlowLogDescription")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateGlobalAcceleratorAccessLogRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateGlobalAcceleratorAccessLogResponseParams struct {
	// <p>日志任务唯一Id</p>
	LogPushTaskId *string `json:"LogPushTaskId,omitnil,omitempty" name:"LogPushTaskId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateGlobalAcceleratorAccessLogResponse struct {
	*tchttp.BaseResponse
	Response *CreateGlobalAcceleratorAccessLogResponseParams `json:"Response"`
}

func (r *CreateGlobalAcceleratorAccessLogResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateGlobalAcceleratorAccessLogResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateGlobalAcceleratorAclPolicyRequestParams struct {
	// <p>全球加速实例ID。</p>
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`

	// <p>默认行为。</p><p>枚举值：</p><ul><li>ACCEPT： 默认准许所有流量访问通道</li><li>DROP： 默认拒绝所有流量访问通道</li></ul>
	DefaultAction *string `json:"DefaultAction,omitnil,omitempty" name:"DefaultAction"`
}

type CreateGlobalAcceleratorAclPolicyRequest struct {
	*tchttp.BaseRequest
	
	// <p>全球加速实例ID。</p>
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`

	// <p>默认行为。</p><p>枚举值：</p><ul><li>ACCEPT： 默认准许所有流量访问通道</li><li>DROP： 默认拒绝所有流量访问通道</li></ul>
	DefaultAction *string `json:"DefaultAction,omitnil,omitempty" name:"DefaultAction"`
}

func (r *CreateGlobalAcceleratorAclPolicyRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateGlobalAcceleratorAclPolicyRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GlobalAcceleratorId")
	delete(f, "DefaultAction")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateGlobalAcceleratorAclPolicyRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateGlobalAcceleratorAclPolicyResponseParams struct {
	// <p>异步任务ID。</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>访问控制策略ID。</p>
	GlobalAcceleratorAclPolicyId *string `json:"GlobalAcceleratorAclPolicyId,omitnil,omitempty" name:"GlobalAcceleratorAclPolicyId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateGlobalAcceleratorAclPolicyResponse struct {
	*tchttp.BaseResponse
	Response *CreateGlobalAcceleratorAclPolicyResponseParams `json:"Response"`
}

func (r *CreateGlobalAcceleratorAclPolicyResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateGlobalAcceleratorAclPolicyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateGlobalAcceleratorAclRuleRequestParams struct {
	// 全球加速实例ID。
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`

	// 安全策略ID
	GlobalAcceleratorAclPolicyId *string `json:"GlobalAcceleratorAclPolicyId,omitnil,omitempty" name:"GlobalAcceleratorAclPolicyId"`

	// Acl信息。
	AclEntries []*AclEntries `json:"AclEntries,omitnil,omitempty" name:"AclEntries"`
}

type CreateGlobalAcceleratorAclRuleRequest struct {
	*tchttp.BaseRequest
	
	// 全球加速实例ID。
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`

	// 安全策略ID
	GlobalAcceleratorAclPolicyId *string `json:"GlobalAcceleratorAclPolicyId,omitnil,omitempty" name:"GlobalAcceleratorAclPolicyId"`

	// Acl信息。
	AclEntries []*AclEntries `json:"AclEntries,omitnil,omitempty" name:"AclEntries"`
}

func (r *CreateGlobalAcceleratorAclRuleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateGlobalAcceleratorAclRuleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GlobalAcceleratorId")
	delete(f, "GlobalAcceleratorAclPolicyId")
	delete(f, "AclEntries")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateGlobalAcceleratorAclRuleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateGlobalAcceleratorAclRuleResponseParams struct {
	// 异步任务ID。
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// ACL规则ID。
	GlobalAcceleratorAclRuleIds []*string `json:"GlobalAcceleratorAclRuleIds,omitnil,omitempty" name:"GlobalAcceleratorAclRuleIds"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateGlobalAcceleratorAclRuleResponse struct {
	*tchttp.BaseResponse
	Response *CreateGlobalAcceleratorAclRuleResponseParams `json:"Response"`
}

func (r *CreateGlobalAcceleratorAclRuleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateGlobalAcceleratorAclRuleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateGlobalAcceleratorRequestParams struct {
	// <p>名称。</p><p>参数格式：以字母或中文开头，长度 2–128 个字符，支持字母、数字、中文、. - _</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>计费模式。</p><p>枚举值：</p><ul><li>POSTPAID： 按量计费。</li></ul><p>默认值：POSTPAID</p>
	InstanceChargeType *string `json:"InstanceChargeType,omitnil,omitempty" name:"InstanceChargeType"`

	// <p>描述信息。</p><p>参数格式：最大长度不超过100 个字符。</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>跨境类型；HighQuality：精品BGP-IP跨境；Unicom：联通专线跨境。</p>
	CrossBorderType *string `json:"CrossBorderType,omitnil,omitempty" name:"CrossBorderType"`

	// <p>此Flag代表签署跨境服务承诺书。当使用跨境服务时候，此字段必传。True：代表签署。</p>
	CrossBorderPromiseFlag *bool `json:"CrossBorderPromiseFlag,omitnil,omitempty" name:"CrossBorderPromiseFlag"`

	// <p>标签信息</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`
}

type CreateGlobalAcceleratorRequest struct {
	*tchttp.BaseRequest
	
	// <p>名称。</p><p>参数格式：以字母或中文开头，长度 2–128 个字符，支持字母、数字、中文、. - _</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>计费模式。</p><p>枚举值：</p><ul><li>POSTPAID： 按量计费。</li></ul><p>默认值：POSTPAID</p>
	InstanceChargeType *string `json:"InstanceChargeType,omitnil,omitempty" name:"InstanceChargeType"`

	// <p>描述信息。</p><p>参数格式：最大长度不超过100 个字符。</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>跨境类型；HighQuality：精品BGP-IP跨境；Unicom：联通专线跨境。</p>
	CrossBorderType *string `json:"CrossBorderType,omitnil,omitempty" name:"CrossBorderType"`

	// <p>此Flag代表签署跨境服务承诺书。当使用跨境服务时候，此字段必传。True：代表签署。</p>
	CrossBorderPromiseFlag *bool `json:"CrossBorderPromiseFlag,omitnil,omitempty" name:"CrossBorderPromiseFlag"`

	// <p>标签信息</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`
}

func (r *CreateGlobalAcceleratorRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateGlobalAcceleratorRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Name")
	delete(f, "InstanceChargeType")
	delete(f, "Description")
	delete(f, "CrossBorderType")
	delete(f, "CrossBorderPromiseFlag")
	delete(f, "Tags")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateGlobalAcceleratorRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateGlobalAcceleratorResponseParams struct {
	// <p>任务ID。</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>全球加速实例ID。</p>
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateGlobalAcceleratorResponse struct {
	*tchttp.BaseResponse
	Response *CreateGlobalAcceleratorResponseParams `json:"Response"`
}

func (r *CreateGlobalAcceleratorResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateGlobalAcceleratorResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateListenerAdditionalCertRequestParams struct {
	// <p>全球加速实例ID。</p>
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`

	// <p>监听器ID。</p>
	ListenerId *string `json:"ListenerId,omitnil,omitempty" name:"ListenerId"`

	// <p>证书ID。</p><p>当前只能添加服务器证书。</p>
	AdditionalCertificates []*string `json:"AdditionalCertificates,omitnil,omitempty" name:"AdditionalCertificates"`
}

type CreateListenerAdditionalCertRequest struct {
	*tchttp.BaseRequest
	
	// <p>全球加速实例ID。</p>
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`

	// <p>监听器ID。</p>
	ListenerId *string `json:"ListenerId,omitnil,omitempty" name:"ListenerId"`

	// <p>证书ID。</p><p>当前只能添加服务器证书。</p>
	AdditionalCertificates []*string `json:"AdditionalCertificates,omitnil,omitempty" name:"AdditionalCertificates"`
}

func (r *CreateListenerAdditionalCertRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateListenerAdditionalCertRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GlobalAcceleratorId")
	delete(f, "ListenerId")
	delete(f, "AdditionalCertificates")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateListenerAdditionalCertRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateListenerAdditionalCertResponseParams struct {
	// <p>任务ID。</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateListenerAdditionalCertResponse struct {
	*tchttp.BaseResponse
	Response *CreateListenerAdditionalCertResponseParams `json:"Response"`
}

func (r *CreateListenerAdditionalCertResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateListenerAdditionalCertResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateListenerRequestParams struct {
	// <p>全球加速实例ID。</p>
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`

	// <p>名称。</p><p>参数格式：以字母或中文开头，长度 2–128 个字符，支持字母、数字、中文、. - _</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>端口范围。</p>
	PortRanges *PortRanges `json:"PortRanges,omitnil,omitempty" name:"PortRanges"`

	// <p>描述信息，最大长度不能超过100个字符。</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>监听类型，默认为智能路由。</p><p>枚举值：</p><ul><li>Standard： 智能路由。</li></ul><p>默认值：Standard</p>
	ListenerType *string `json:"ListenerType,omitnil,omitempty" name:"ListenerType"`

	// <p>协议。</p><p>枚举值：</p><ul><li>TCP： TCP</li><li>UDP： UDP</li><li>HTTP： HTTP</li><li>HTTPS： HTTPS</li></ul><p>默认值：TCP</p>
	Protocol *string `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// <p>连接空闲等待时间。</p><p>1、HTTP/HTTPS监听器，默认值为15，支持范围为1-60；<br>2、TCP监听器，默认值为900，支持范围为10-900；<br>3、UDP监听器，默认值为20，支持范围为10-20；</p>
	IdleTimeout *uint64 `json:"IdleTimeout,omitnil,omitempty" name:"IdleTimeout"`

	// <p>四层获取源IP方式。</p><p>枚举值：</p><ul><li>TOA： TOA</li><li>ProxyProtocol： ProxyProtocol</li><li>ProxyProtocolV2： ProxyProtocolV2</li></ul><p>需要开启四层获取源IP方式，才填写此参数。</p>
	GetRealIpType *string `json:"GetRealIpType,omitnil,omitempty" name:"GetRealIpType"`

	// <p>是否开启会话保持。</p><p>枚举值：</p><ul><li>Open： 开启。</li><li>Close： 关闭。</li></ul><p>默认值：Close</p>
	ClientAffinity *string `json:"ClientAffinity,omitnil,omitempty" name:"ClientAffinity"`

	// <p>请求超时时间。</p><p>取值范围：[1, 180]</p><p>默认值：60</p><p>当HTTPS监听器时才可配置此参数。</p>
	RequestTimeout *uint64 `json:"RequestTimeout,omitnil,omitempty" name:"RequestTimeout"`

	// <p>是否打开七层获取源IP方式。</p>
	XForwardedForRealIp *bool `json:"XForwardedForRealIp,omitnil,omitempty" name:"XForwardedForRealIp"`

	// <p>解析方式。</p><p>枚举值：</p><ul><li>UNIDIRECTIONAL： 单向。</li><li>MUTUAL： 双向。</li></ul><p>HTTPS监听器，此字段必传。</p>
	CertificationType *string `json:"CertificationType,omitnil,omitempty" name:"CertificationType"`

	// <p>加密算法套件。支持配置&#39;tls_policy_1.0-2&#39;, &#39;tls_policy_1.1-2&#39;, &#39;tls_policy_1.2&#39;, &#39;tls_policy_1.2_strict&#39;, &#39;tls_policy_1.2_strict-1.3&#39;。</p>
	CipherPolicyId *string `json:"CipherPolicyId,omitnil,omitempty" name:"CipherPolicyId"`

	// <p>服务器证书。</p><p>入参限制：当前仅支持传入一本证书；如果要使用多本证书，使用证书接口CreateListenerAdditionalCert来加其他证书。</p><p>当是HTTPS监听器时，此字段必传。</p>
	ServerCertificates []*string `json:"ServerCertificates,omitnil,omitempty" name:"ServerCertificates"`

	// <p>客户端证书。</p><p>入参限制：1、当前仅支持传入一本证书；如果要使用多本证书，使用证书接口CreateListenerAdditionalCert来加其他证书。2、证书必须为CA证书。</p><p>当时HTTPS监听器且开启双向认证时，此字段必传。</p>
	ClientCaCertificates []*string `json:"ClientCaCertificates,omitnil,omitempty" name:"ClientCaCertificates"`

	// <p>HTTPS监听器支持选择版本</p><p>枚举值：</p><ul><li>HTTP/1.1： HTTP/1.1</li><li>HTTP/2： HTTP/2</li></ul>
	HttpVersion *string `json:"HttpVersion,omitnil,omitempty" name:"HttpVersion"`
}

type CreateListenerRequest struct {
	*tchttp.BaseRequest
	
	// <p>全球加速实例ID。</p>
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`

	// <p>名称。</p><p>参数格式：以字母或中文开头，长度 2–128 个字符，支持字母、数字、中文、. - _</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>端口范围。</p>
	PortRanges *PortRanges `json:"PortRanges,omitnil,omitempty" name:"PortRanges"`

	// <p>描述信息，最大长度不能超过100个字符。</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>监听类型，默认为智能路由。</p><p>枚举值：</p><ul><li>Standard： 智能路由。</li></ul><p>默认值：Standard</p>
	ListenerType *string `json:"ListenerType,omitnil,omitempty" name:"ListenerType"`

	// <p>协议。</p><p>枚举值：</p><ul><li>TCP： TCP</li><li>UDP： UDP</li><li>HTTP： HTTP</li><li>HTTPS： HTTPS</li></ul><p>默认值：TCP</p>
	Protocol *string `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// <p>连接空闲等待时间。</p><p>1、HTTP/HTTPS监听器，默认值为15，支持范围为1-60；<br>2、TCP监听器，默认值为900，支持范围为10-900；<br>3、UDP监听器，默认值为20，支持范围为10-20；</p>
	IdleTimeout *uint64 `json:"IdleTimeout,omitnil,omitempty" name:"IdleTimeout"`

	// <p>四层获取源IP方式。</p><p>枚举值：</p><ul><li>TOA： TOA</li><li>ProxyProtocol： ProxyProtocol</li><li>ProxyProtocolV2： ProxyProtocolV2</li></ul><p>需要开启四层获取源IP方式，才填写此参数。</p>
	GetRealIpType *string `json:"GetRealIpType,omitnil,omitempty" name:"GetRealIpType"`

	// <p>是否开启会话保持。</p><p>枚举值：</p><ul><li>Open： 开启。</li><li>Close： 关闭。</li></ul><p>默认值：Close</p>
	ClientAffinity *string `json:"ClientAffinity,omitnil,omitempty" name:"ClientAffinity"`

	// <p>请求超时时间。</p><p>取值范围：[1, 180]</p><p>默认值：60</p><p>当HTTPS监听器时才可配置此参数。</p>
	RequestTimeout *uint64 `json:"RequestTimeout,omitnil,omitempty" name:"RequestTimeout"`

	// <p>是否打开七层获取源IP方式。</p>
	XForwardedForRealIp *bool `json:"XForwardedForRealIp,omitnil,omitempty" name:"XForwardedForRealIp"`

	// <p>解析方式。</p><p>枚举值：</p><ul><li>UNIDIRECTIONAL： 单向。</li><li>MUTUAL： 双向。</li></ul><p>HTTPS监听器，此字段必传。</p>
	CertificationType *string `json:"CertificationType,omitnil,omitempty" name:"CertificationType"`

	// <p>加密算法套件。支持配置&#39;tls_policy_1.0-2&#39;, &#39;tls_policy_1.1-2&#39;, &#39;tls_policy_1.2&#39;, &#39;tls_policy_1.2_strict&#39;, &#39;tls_policy_1.2_strict-1.3&#39;。</p>
	CipherPolicyId *string `json:"CipherPolicyId,omitnil,omitempty" name:"CipherPolicyId"`

	// <p>服务器证书。</p><p>入参限制：当前仅支持传入一本证书；如果要使用多本证书，使用证书接口CreateListenerAdditionalCert来加其他证书。</p><p>当是HTTPS监听器时，此字段必传。</p>
	ServerCertificates []*string `json:"ServerCertificates,omitnil,omitempty" name:"ServerCertificates"`

	// <p>客户端证书。</p><p>入参限制：1、当前仅支持传入一本证书；如果要使用多本证书，使用证书接口CreateListenerAdditionalCert来加其他证书。2、证书必须为CA证书。</p><p>当时HTTPS监听器且开启双向认证时，此字段必传。</p>
	ClientCaCertificates []*string `json:"ClientCaCertificates,omitnil,omitempty" name:"ClientCaCertificates"`

	// <p>HTTPS监听器支持选择版本</p><p>枚举值：</p><ul><li>HTTP/1.1： HTTP/1.1</li><li>HTTP/2： HTTP/2</li></ul>
	HttpVersion *string `json:"HttpVersion,omitnil,omitempty" name:"HttpVersion"`
}

func (r *CreateListenerRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateListenerRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GlobalAcceleratorId")
	delete(f, "Name")
	delete(f, "PortRanges")
	delete(f, "Description")
	delete(f, "ListenerType")
	delete(f, "Protocol")
	delete(f, "IdleTimeout")
	delete(f, "GetRealIpType")
	delete(f, "ClientAffinity")
	delete(f, "RequestTimeout")
	delete(f, "XForwardedForRealIp")
	delete(f, "CertificationType")
	delete(f, "CipherPolicyId")
	delete(f, "ServerCertificates")
	delete(f, "ClientCaCertificates")
	delete(f, "HttpVersion")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateListenerRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateListenerResponseParams struct {
	// <p>任务ID。</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>监听器ID。</p>
	ListenerId *string `json:"ListenerId,omitnil,omitempty" name:"ListenerId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateListenerResponse struct {
	*tchttp.BaseResponse
	Response *CreateListenerResponseParams `json:"Response"`
}

func (r *CreateListenerResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateListenerResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteAccelerateAreasRequestParams struct {
	// 全球加速实例ID。
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`

	// 加速地域ID。
	AcceleratorAreaIds []*string `json:"AcceleratorAreaIds,omitnil,omitempty" name:"AcceleratorAreaIds"`
}

type DeleteAccelerateAreasRequest struct {
	*tchttp.BaseRequest
	
	// 全球加速实例ID。
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`

	// 加速地域ID。
	AcceleratorAreaIds []*string `json:"AcceleratorAreaIds,omitnil,omitempty" name:"AcceleratorAreaIds"`
}

func (r *DeleteAccelerateAreasRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteAccelerateAreasRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GlobalAcceleratorId")
	delete(f, "AcceleratorAreaIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteAccelerateAreasRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteAccelerateAreasResponseParams struct {
	// 异步任务ID。
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteAccelerateAreasResponse struct {
	*tchttp.BaseResponse
	Response *DeleteAccelerateAreasResponseParams `json:"Response"`
}

func (r *DeleteAccelerateAreasResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteAccelerateAreasResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteEndpointGroupsRequestParams struct {
	// 全球加速实例ID。
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`

	// 监听器ID。
	ListenerId *string `json:"ListenerId,omitnil,omitempty" name:"ListenerId"`

	// 终端节点组ID。
	EndpointGroupIds []*string `json:"EndpointGroupIds,omitnil,omitempty" name:"EndpointGroupIds"`
}

type DeleteEndpointGroupsRequest struct {
	*tchttp.BaseRequest
	
	// 全球加速实例ID。
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`

	// 监听器ID。
	ListenerId *string `json:"ListenerId,omitnil,omitempty" name:"ListenerId"`

	// 终端节点组ID。
	EndpointGroupIds []*string `json:"EndpointGroupIds,omitnil,omitempty" name:"EndpointGroupIds"`
}

func (r *DeleteEndpointGroupsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteEndpointGroupsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GlobalAcceleratorId")
	delete(f, "ListenerId")
	delete(f, "EndpointGroupIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteEndpointGroupsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteEndpointGroupsResponseParams struct {
	// 任务ID。
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteEndpointGroupsResponse struct {
	*tchttp.BaseResponse
	Response *DeleteEndpointGroupsResponseParams `json:"Response"`
}

func (r *DeleteEndpointGroupsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteEndpointGroupsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteForwardingPolicyRequestParams struct {
	// 全球加速实例ID。
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`

	// 监听器ID。
	ListenerId *string `json:"ListenerId,omitnil,omitempty" name:"ListenerId"`

	// 策略ID。
	ForwardingPolicyId *string `json:"ForwardingPolicyId,omitnil,omitempty" name:"ForwardingPolicyId"`
}

type DeleteForwardingPolicyRequest struct {
	*tchttp.BaseRequest
	
	// 全球加速实例ID。
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`

	// 监听器ID。
	ListenerId *string `json:"ListenerId,omitnil,omitempty" name:"ListenerId"`

	// 策略ID。
	ForwardingPolicyId *string `json:"ForwardingPolicyId,omitnil,omitempty" name:"ForwardingPolicyId"`
}

func (r *DeleteForwardingPolicyRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteForwardingPolicyRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GlobalAcceleratorId")
	delete(f, "ListenerId")
	delete(f, "ForwardingPolicyId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteForwardingPolicyRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteForwardingPolicyResponseParams struct {
	// 异步任务ID。
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteForwardingPolicyResponse struct {
	*tchttp.BaseResponse
	Response *DeleteForwardingPolicyResponseParams `json:"Response"`
}

func (r *DeleteForwardingPolicyResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteForwardingPolicyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteForwardingRuleRequestParams struct {
	// <p>全球加速实例ID。</p>
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`

	// <p>监听器ID。</p>
	ListenerId *string `json:"ListenerId,omitnil,omitempty" name:"ListenerId"`

	// <p>七层转发策略ID。</p>
	ForwardingPolicyId *string `json:"ForwardingPolicyId,omitnil,omitempty" name:"ForwardingPolicyId"`

	// <p>七层转发规则ID。</p>
	ForwardingRuleId *string `json:"ForwardingRuleId,omitnil,omitempty" name:"ForwardingRuleId"`
}

type DeleteForwardingRuleRequest struct {
	*tchttp.BaseRequest
	
	// <p>全球加速实例ID。</p>
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`

	// <p>监听器ID。</p>
	ListenerId *string `json:"ListenerId,omitnil,omitempty" name:"ListenerId"`

	// <p>七层转发策略ID。</p>
	ForwardingPolicyId *string `json:"ForwardingPolicyId,omitnil,omitempty" name:"ForwardingPolicyId"`

	// <p>七层转发规则ID。</p>
	ForwardingRuleId *string `json:"ForwardingRuleId,omitnil,omitempty" name:"ForwardingRuleId"`
}

func (r *DeleteForwardingRuleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteForwardingRuleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GlobalAcceleratorId")
	delete(f, "ListenerId")
	delete(f, "ForwardingPolicyId")
	delete(f, "ForwardingRuleId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteForwardingRuleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteForwardingRuleResponseParams struct {
	// <p>异步任务ID。</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteForwardingRuleResponse struct {
	*tchttp.BaseResponse
	Response *DeleteForwardingRuleResponseParams `json:"Response"`
}

func (r *DeleteForwardingRuleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteForwardingRuleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteGlobalAcceleratorAccessLogRequestParams struct {
	// <p>日志唯一Id</p>
	LogPushTaskId *string `json:"LogPushTaskId,omitnil,omitempty" name:"LogPushTaskId"`

	// <p>全球加速实例ID</p>
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`
}

type DeleteGlobalAcceleratorAccessLogRequest struct {
	*tchttp.BaseRequest
	
	// <p>日志唯一Id</p>
	LogPushTaskId *string `json:"LogPushTaskId,omitnil,omitempty" name:"LogPushTaskId"`

	// <p>全球加速实例ID</p>
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`
}

func (r *DeleteGlobalAcceleratorAccessLogRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteGlobalAcceleratorAccessLogRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "LogPushTaskId")
	delete(f, "GlobalAcceleratorId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteGlobalAcceleratorAccessLogRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteGlobalAcceleratorAccessLogResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteGlobalAcceleratorAccessLogResponse struct {
	*tchttp.BaseResponse
	Response *DeleteGlobalAcceleratorAccessLogResponseParams `json:"Response"`
}

func (r *DeleteGlobalAcceleratorAccessLogResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteGlobalAcceleratorAccessLogResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteGlobalAcceleratorAclPolicyRequestParams struct {
	// 全球加速实例ID。
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`

	// 访问控制策略ID。
	GlobalAcceleratorAclPolicyId *string `json:"GlobalAcceleratorAclPolicyId,omitnil,omitempty" name:"GlobalAcceleratorAclPolicyId"`
}

type DeleteGlobalAcceleratorAclPolicyRequest struct {
	*tchttp.BaseRequest
	
	// 全球加速实例ID。
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`

	// 访问控制策略ID。
	GlobalAcceleratorAclPolicyId *string `json:"GlobalAcceleratorAclPolicyId,omitnil,omitempty" name:"GlobalAcceleratorAclPolicyId"`
}

func (r *DeleteGlobalAcceleratorAclPolicyRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteGlobalAcceleratorAclPolicyRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GlobalAcceleratorId")
	delete(f, "GlobalAcceleratorAclPolicyId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteGlobalAcceleratorAclPolicyRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteGlobalAcceleratorAclPolicyResponseParams struct {
	// 异步任务ID。
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteGlobalAcceleratorAclPolicyResponse struct {
	*tchttp.BaseResponse
	Response *DeleteGlobalAcceleratorAclPolicyResponseParams `json:"Response"`
}

func (r *DeleteGlobalAcceleratorAclPolicyResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteGlobalAcceleratorAclPolicyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteGlobalAcceleratorAclRuleRequestParams struct {
	// <p>全球加速实例ID。</p>
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`

	// <p>访问控制策略ID</p>
	GlobalAcceleratorAclPolicyId *string `json:"GlobalAcceleratorAclPolicyId,omitnil,omitempty" name:"GlobalAcceleratorAclPolicyId"`

	// <p>访问规则ID</p>
	GlobalAcceleratorAclRuleIds []*string `json:"GlobalAcceleratorAclRuleIds,omitnil,omitempty" name:"GlobalAcceleratorAclRuleIds"`
}

type DeleteGlobalAcceleratorAclRuleRequest struct {
	*tchttp.BaseRequest
	
	// <p>全球加速实例ID。</p>
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`

	// <p>访问控制策略ID</p>
	GlobalAcceleratorAclPolicyId *string `json:"GlobalAcceleratorAclPolicyId,omitnil,omitempty" name:"GlobalAcceleratorAclPolicyId"`

	// <p>访问规则ID</p>
	GlobalAcceleratorAclRuleIds []*string `json:"GlobalAcceleratorAclRuleIds,omitnil,omitempty" name:"GlobalAcceleratorAclRuleIds"`
}

func (r *DeleteGlobalAcceleratorAclRuleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteGlobalAcceleratorAclRuleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GlobalAcceleratorId")
	delete(f, "GlobalAcceleratorAclPolicyId")
	delete(f, "GlobalAcceleratorAclRuleIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteGlobalAcceleratorAclRuleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteGlobalAcceleratorAclRuleResponseParams struct {
	// <p>异步任务ID。</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteGlobalAcceleratorAclRuleResponse struct {
	*tchttp.BaseResponse
	Response *DeleteGlobalAcceleratorAclRuleResponseParams `json:"Response"`
}

func (r *DeleteGlobalAcceleratorAclRuleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteGlobalAcceleratorAclRuleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteGlobalAcceleratorRequestParams struct {
	// 全球加速实例ID。
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`
}

type DeleteGlobalAcceleratorRequest struct {
	*tchttp.BaseRequest
	
	// 全球加速实例ID。
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`
}

func (r *DeleteGlobalAcceleratorRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteGlobalAcceleratorRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GlobalAcceleratorId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteGlobalAcceleratorRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteGlobalAcceleratorResponseParams struct {
	// 任务ID。
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteGlobalAcceleratorResponse struct {
	*tchttp.BaseResponse
	Response *DeleteGlobalAcceleratorResponseParams `json:"Response"`
}

func (r *DeleteGlobalAcceleratorResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteGlobalAcceleratorResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteListenerAdditionalCertRequestParams struct {
	// 全球加速实例ID。
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`

	// 监听器ID。
	ListenerId *string `json:"ListenerId,omitnil,omitempty" name:"ListenerId"`

	// 证书ID。
	AdditionalCertificates []*string `json:"AdditionalCertificates,omitnil,omitempty" name:"AdditionalCertificates"`
}

type DeleteListenerAdditionalCertRequest struct {
	*tchttp.BaseRequest
	
	// 全球加速实例ID。
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`

	// 监听器ID。
	ListenerId *string `json:"ListenerId,omitnil,omitempty" name:"ListenerId"`

	// 证书ID。
	AdditionalCertificates []*string `json:"AdditionalCertificates,omitnil,omitempty" name:"AdditionalCertificates"`
}

func (r *DeleteListenerAdditionalCertRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteListenerAdditionalCertRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GlobalAcceleratorId")
	delete(f, "ListenerId")
	delete(f, "AdditionalCertificates")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteListenerAdditionalCertRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteListenerAdditionalCertResponseParams struct {
	// 任务ID。
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteListenerAdditionalCertResponse struct {
	*tchttp.BaseResponse
	Response *DeleteListenerAdditionalCertResponseParams `json:"Response"`
}

func (r *DeleteListenerAdditionalCertResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteListenerAdditionalCertResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteListenerRequestParams struct {
	// 全球加速实例ID。
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`

	// 监听器ID。
	ListenerId *string `json:"ListenerId,omitnil,omitempty" name:"ListenerId"`
}

type DeleteListenerRequest struct {
	*tchttp.BaseRequest
	
	// 全球加速实例ID。
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`

	// 监听器ID。
	ListenerId *string `json:"ListenerId,omitnil,omitempty" name:"ListenerId"`
}

func (r *DeleteListenerRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteListenerRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GlobalAcceleratorId")
	delete(f, "ListenerId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteListenerRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteListenerResponseParams struct {
	// 任务ID。
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteListenerResponse struct {
	*tchttp.BaseResponse
	Response *DeleteListenerResponseParams `json:"Response"`
}

func (r *DeleteListenerResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteListenerResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAccelerateAreasRequestParams struct {
	// <p>全球加速实例ID。</p>
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`

	// <p>偏移量。默认为0。</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>符合条件实例数量。默认为20，最大200。</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>过滤条件。 accelerate-region- String -（过滤条件）终端节点组地域。</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

type DescribeAccelerateAreasRequest struct {
	*tchttp.BaseRequest
	
	// <p>全球加速实例ID。</p>
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`

	// <p>偏移量。默认为0。</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>符合条件实例数量。默认为20，最大200。</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>过滤条件。 accelerate-region- String -（过滤条件）终端节点组地域。</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

func (r *DescribeAccelerateAreasRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAccelerateAreasRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GlobalAcceleratorId")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Filters")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAccelerateAreasRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAccelerateAreasResponseParams struct {
	// <p>加速地域信息。</p>
	AccelerateAreaSet []*AcceleratorAreas `json:"AccelerateAreaSet,omitnil,omitempty" name:"AccelerateAreaSet"`

	// <p>实例个数。</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAccelerateAreasResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAccelerateAreasResponseParams `json:"Response"`
}

func (r *DescribeAccelerateAreasResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAccelerateAreasResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAccelerateRegionsRequestParams struct {

}

type DescribeAccelerateRegionsRequest struct {
	*tchttp.BaseRequest
	
}

func (r *DescribeAccelerateRegionsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAccelerateRegionsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAccelerateRegionsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAccelerateRegionsResponseParams struct {
	// <p>加速地域信息。</p>
	AcceleratorRegionSet []*AcceleratorRegionSet `json:"AcceleratorRegionSet,omitnil,omitempty" name:"AcceleratorRegionSet"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAccelerateRegionsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAccelerateRegionsResponseParams `json:"Response"`
}

func (r *DescribeAccelerateRegionsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAccelerateRegionsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAccessLogParamRequestParams struct {
	// <p>全球加速实例ID。</p>
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`
}

type DescribeAccessLogParamRequest struct {
	*tchttp.BaseRequest
	
	// <p>全球加速实例ID。</p>
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`
}

func (r *DescribeAccessLogParamRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAccessLogParamRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GlobalAcceleratorId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAccessLogParamRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAccessLogParamResponseParams struct {
	// <p>七层可选参数</p>
	L7Param []*string `json:"L7Param,omitnil,omitempty" name:"L7Param"`

	// <p>四层可选参数</p>
	L4Param []*string `json:"L4Param,omitnil,omitempty" name:"L4Param"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAccessLogParamResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAccessLogParamResponseParams `json:"Response"`
}

func (r *DescribeAccessLogParamResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAccessLogParamResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCrossBorderSettlementRequestParams struct {
	// 全球加速实例ID。
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`

	// 加速地域。
	AccelerateRegion *string `json:"AccelerateRegion,omitnil,omitempty" name:"AccelerateRegion"`

	// 终端节点组地域。
	EndpointGroupRegion *string `json:"EndpointGroupRegion,omitnil,omitempty" name:"EndpointGroupRegion"`

	// 账单年月时间。
	SettlementMonth *uint64 `json:"SettlementMonth,omitnil,omitempty" name:"SettlementMonth"`
}

type DescribeCrossBorderSettlementRequest struct {
	*tchttp.BaseRequest
	
	// 全球加速实例ID。
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`

	// 加速地域。
	AccelerateRegion *string `json:"AccelerateRegion,omitnil,omitempty" name:"AccelerateRegion"`

	// 终端节点组地域。
	EndpointGroupRegion *string `json:"EndpointGroupRegion,omitnil,omitempty" name:"EndpointGroupRegion"`

	// 账单年月时间。
	SettlementMonth *uint64 `json:"SettlementMonth,omitnil,omitempty" name:"SettlementMonth"`
}

func (r *DescribeCrossBorderSettlementRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCrossBorderSettlementRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GlobalAcceleratorId")
	delete(f, "AccelerateRegion")
	delete(f, "EndpointGroupRegion")
	delete(f, "SettlementMonth")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCrossBorderSettlementRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCrossBorderSettlementResponseParams struct {
	// 流量用量，单位是GB；精度为保留小数点6位。
	Traffic *float64 `json:"Traffic,omitnil,omitempty" name:"Traffic"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCrossBorderSettlementResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCrossBorderSettlementResponseParams `json:"Response"`
}

func (r *DescribeCrossBorderSettlementResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCrossBorderSettlementResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeEndpointGroupsRequestParams struct {
	// <p>全球加速实例ID。</p>
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`

	// <p>偏移量</p><p>默认值：0</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>返回数量</p><p>取值范围：[1, 10]</p><p>默认值：10</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>过滤条件。  endpoint-group-id- String -（过滤条件）终端节点组实例ID。endpoint-group-type- String -（过滤条件）终端节点组实例类型。listener-id- String -（过滤条件）监听器实例ID。endpoint-group-name- String -（过滤条件）终端节点组名称。</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

type DescribeEndpointGroupsRequest struct {
	*tchttp.BaseRequest
	
	// <p>全球加速实例ID。</p>
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`

	// <p>偏移量</p><p>默认值：0</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>返回数量</p><p>取值范围：[1, 10]</p><p>默认值：10</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>过滤条件。  endpoint-group-id- String -（过滤条件）终端节点组实例ID。endpoint-group-type- String -（过滤条件）终端节点组实例类型。listener-id- String -（过滤条件）监听器实例ID。endpoint-group-name- String -（过滤条件）终端节点组名称。</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

func (r *DescribeEndpointGroupsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeEndpointGroupsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GlobalAcceleratorId")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Filters")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeEndpointGroupsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeEndpointGroupsResponseParams struct {
	// <p>符合条件的终端节点组。</p>
	EndpointGroupConfigurationSet []*EndpointGroupConfigurationSet `json:"EndpointGroupConfigurationSet,omitnil,omitempty" name:"EndpointGroupConfigurationSet"`

	// <p>符合条件的实例个数。</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeEndpointGroupsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeEndpointGroupsResponseParams `json:"Response"`
}

func (r *DescribeEndpointGroupsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeEndpointGroupsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeForwardingPolicyRequestParams struct {
	// <p>全球加速实例ID。</p>
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`

	// <p>监听器ID。</p>
	ListenerId *string `json:"ListenerId,omitnil,omitempty" name:"ListenerId"`

	// <p>偏移量</p><p>默认值：0</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>返回数量</p><p>取值范围：[0, 200]</p><p>默认值：20</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>过滤条件。<li>forwarding-policy-id - String -（过滤条件）策略ID。</li></p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

type DescribeForwardingPolicyRequest struct {
	*tchttp.BaseRequest
	
	// <p>全球加速实例ID。</p>
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`

	// <p>监听器ID。</p>
	ListenerId *string `json:"ListenerId,omitnil,omitempty" name:"ListenerId"`

	// <p>偏移量</p><p>默认值：0</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>返回数量</p><p>取值范围：[0, 200]</p><p>默认值：20</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>过滤条件。<li>forwarding-policy-id - String -（过滤条件）策略ID。</li></p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

func (r *DescribeForwardingPolicyRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeForwardingPolicyRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GlobalAcceleratorId")
	delete(f, "ListenerId")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Filters")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeForwardingPolicyRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeForwardingPolicyResponseParams struct {
	// <p>符合条件的策略信息。</p>
	ForwardingPolicySet []*ForwardingPolicySet `json:"ForwardingPolicySet,omitnil,omitempty" name:"ForwardingPolicySet"`

	// <p>符合条件的实例个数。</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeForwardingPolicyResponse struct {
	*tchttp.BaseResponse
	Response *DescribeForwardingPolicyResponseParams `json:"Response"`
}

func (r *DescribeForwardingPolicyResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeForwardingPolicyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeForwardingRuleRequestParams struct {
	// <p>全球加速实例ID。</p>
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`

	// <p>监听器ID。</p>
	ListenerId *string `json:"ListenerId,omitnil,omitempty" name:"ListenerId"`

	// <p>七层转发规则ID。</p>
	ForwardingPolicyId *string `json:"ForwardingPolicyId,omitnil,omitempty" name:"ForwardingPolicyId"`

	// <p>偏移量</p><p>默认值：0</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>返回数量</p><p>取值范围：[0, 200]</p><p>默认值：20</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>过滤条件。<li>forwarding-rule-id - String -（过滤条件）规则ID。</li></p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

type DescribeForwardingRuleRequest struct {
	*tchttp.BaseRequest
	
	// <p>全球加速实例ID。</p>
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`

	// <p>监听器ID。</p>
	ListenerId *string `json:"ListenerId,omitnil,omitempty" name:"ListenerId"`

	// <p>七层转发规则ID。</p>
	ForwardingPolicyId *string `json:"ForwardingPolicyId,omitnil,omitempty" name:"ForwardingPolicyId"`

	// <p>偏移量</p><p>默认值：0</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>返回数量</p><p>取值范围：[0, 200]</p><p>默认值：20</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>过滤条件。<li>forwarding-rule-id - String -（过滤条件）规则ID。</li></p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

func (r *DescribeForwardingRuleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeForwardingRuleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GlobalAcceleratorId")
	delete(f, "ListenerId")
	delete(f, "ForwardingPolicyId")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Filters")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeForwardingRuleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeForwardingRuleResponseParams struct {
	// <p>符合条件的规则信息。</p>
	ForwardingRuleSet []*ForwardingRuleSet `json:"ForwardingRuleSet,omitnil,omitempty" name:"ForwardingRuleSet"`

	// <p>符合条件的实例个数。</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeForwardingRuleResponse struct {
	*tchttp.BaseResponse
	Response *DescribeForwardingRuleResponseParams `json:"Response"`
}

func (r *DescribeForwardingRuleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeForwardingRuleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeGlobalAcceleratorAccessLogRequestParams struct {
	// <p>ga实例唯一Id</p>
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`

	// <p>查询过滤参数。{ &quot;Name&quot;: &quot;listener-id&quot;, &quot;Values&quot;: [&quot;监听器唯一Id&quot;] },{ &quot;Name&quot;: &quot;endpoint-group-id&quot;, &quot;Values&quot;: [&quot;终端节点组唯一Id&quot;] },{ &quot;Name&quot;: &quot;access_log_id&quot;, &quot;Values&quot;: [&quot;日志唯一Id&quot;] }</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>偏移量，默认为0。</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>返回数量。</p><p>取值范围：[1, 200]</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeGlobalAcceleratorAccessLogRequest struct {
	*tchttp.BaseRequest
	
	// <p>ga实例唯一Id</p>
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`

	// <p>查询过滤参数。{ &quot;Name&quot;: &quot;listener-id&quot;, &quot;Values&quot;: [&quot;监听器唯一Id&quot;] },{ &quot;Name&quot;: &quot;endpoint-group-id&quot;, &quot;Values&quot;: [&quot;终端节点组唯一Id&quot;] },{ &quot;Name&quot;: &quot;access_log_id&quot;, &quot;Values&quot;: [&quot;日志唯一Id&quot;] }</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>偏移量，默认为0。</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>返回数量。</p><p>取值范围：[1, 200]</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeGlobalAcceleratorAccessLogRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeGlobalAcceleratorAccessLogRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GlobalAcceleratorId")
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeGlobalAcceleratorAccessLogRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeGlobalAcceleratorAccessLogResponseParams struct {
	// <p>返回日志任务详情</p>
	GlobalAcceleratorAccessLog []*GlobalAcceleratorAccessLog `json:"GlobalAcceleratorAccessLog,omitnil,omitempty" name:"GlobalAcceleratorAccessLog"`

	// <p>日志任务条数。</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeGlobalAcceleratorAccessLogResponse struct {
	*tchttp.BaseResponse
	Response *DescribeGlobalAcceleratorAccessLogResponseParams `json:"Response"`
}

func (r *DescribeGlobalAcceleratorAccessLogResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeGlobalAcceleratorAccessLogResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeGlobalAcceleratorAclPoliciesRequestParams struct {
	// <p>全球加速实例ID。</p>
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`

	// <p>偏移量</p><p>默认值：0</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>返回数量</p><p>入参限制：取值范围：[1, 200]</p><p>默认值：20</p>
	Limit *string `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeGlobalAcceleratorAclPoliciesRequest struct {
	*tchttp.BaseRequest
	
	// <p>全球加速实例ID。</p>
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`

	// <p>偏移量</p><p>默认值：0</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>返回数量</p><p>入参限制：取值范围：[1, 200]</p><p>默认值：20</p>
	Limit *string `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeGlobalAcceleratorAclPoliciesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeGlobalAcceleratorAclPoliciesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GlobalAcceleratorId")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeGlobalAcceleratorAclPoliciesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeGlobalAcceleratorAclPoliciesResponseParams struct {
	// <p>访问控制策略信息。</p>
	GlobalAcceleratorAclPolicySet []*GlobalAcceleratorAclPolicies `json:"GlobalAcceleratorAclPolicySet,omitnil,omitempty" name:"GlobalAcceleratorAclPolicySet"`

	// <p>符合条件实例总个数。</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeGlobalAcceleratorAclPoliciesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeGlobalAcceleratorAclPoliciesResponseParams `json:"Response"`
}

func (r *DescribeGlobalAcceleratorAclPoliciesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeGlobalAcceleratorAclPoliciesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeGlobalAcceleratorAclRulesRequestParams struct {
	// <p>访问控制策略ID。</p>
	GlobalAcceleratorAclPolicyId *string `json:"GlobalAcceleratorAclPolicyId,omitnil,omitempty" name:"GlobalAcceleratorAclPolicyId"`

	// <p>偏移量</p><p>默认值：0</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>返回数量</p><p>取值范围：[1, 200]</p><p>默认值：20</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>过滤条件。<li>global-accelerator-acl-rule-id - String -（过滤条件）ACL规则ID。</li></p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

type DescribeGlobalAcceleratorAclRulesRequest struct {
	*tchttp.BaseRequest
	
	// <p>访问控制策略ID。</p>
	GlobalAcceleratorAclPolicyId *string `json:"GlobalAcceleratorAclPolicyId,omitnil,omitempty" name:"GlobalAcceleratorAclPolicyId"`

	// <p>偏移量</p><p>默认值：0</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>返回数量</p><p>取值范围：[1, 200]</p><p>默认值：20</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>过滤条件。<li>global-accelerator-acl-rule-id - String -（过滤条件）ACL规则ID。</li></p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

func (r *DescribeGlobalAcceleratorAclRulesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeGlobalAcceleratorAclRulesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GlobalAcceleratorAclPolicyId")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Filters")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeGlobalAcceleratorAclRulesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeGlobalAcceleratorAclRulesResponseParams struct {
	// <p>符合条件的Acl规则实例。</p>
	GlobalAcceleratorAclRuleSet []*GlobalAcceleratorAclRuleSet `json:"GlobalAcceleratorAclRuleSet,omitnil,omitempty" name:"GlobalAcceleratorAclRuleSet"`

	// <p>符合条件的实例个数。</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeGlobalAcceleratorAclRulesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeGlobalAcceleratorAclRulesResponseParams `json:"Response"`
}

func (r *DescribeGlobalAcceleratorAclRulesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeGlobalAcceleratorAclRulesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeGlobalAcceleratorsRequestParams struct {
	// <p>偏移量。</p><p>默认值：0</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>返回数量。</p><p>取值范围：[1, 200]</p><p>默认值：20</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>过滤条件。<li>global-accelerator-id - String -（过滤条件）全球加速实例ID。</li> <li>global-accelerator-state - String -（过滤条件）全球加速实例状态。</li><li>global-accelerator-name - String -（过滤条件）全球加速实例名称。</li></p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

type DescribeGlobalAcceleratorsRequest struct {
	*tchttp.BaseRequest
	
	// <p>偏移量。</p><p>默认值：0</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>返回数量。</p><p>取值范围：[1, 200]</p><p>默认值：20</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>过滤条件。<li>global-accelerator-id - String -（过滤条件）全球加速实例ID。</li> <li>global-accelerator-state - String -（过滤条件）全球加速实例状态。</li><li>global-accelerator-name - String -（过滤条件）全球加速实例名称。</li></p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

func (r *DescribeGlobalAcceleratorsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeGlobalAcceleratorsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Filters")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeGlobalAcceleratorsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeGlobalAcceleratorsResponseParams struct {
	// <p>符合条件的全球加速实例。</p>
	GlobalAcceleratorSet []*GlobalAcceleratorSet `json:"GlobalAcceleratorSet,omitnil,omitempty" name:"GlobalAcceleratorSet"`

	// <p>符合条件的实例个数。</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeGlobalAcceleratorsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeGlobalAcceleratorsResponseParams `json:"Response"`
}

func (r *DescribeGlobalAcceleratorsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeGlobalAcceleratorsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeListenersRequestParams struct {
	// <p>全球加速实例ID。</p>
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`

	// <p>偏移量</p><p>默认值：0</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>返回数量。</p><p>取值范围：[1, 200]</p><p>默认值：20</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>过滤条件。  listener-id- String -（过滤条件）监听器实例ID。</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

type DescribeListenersRequest struct {
	*tchttp.BaseRequest
	
	// <p>全球加速实例ID。</p>
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`

	// <p>偏移量</p><p>默认值：0</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>返回数量。</p><p>取值范围：[1, 200]</p><p>默认值：20</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>过滤条件。  listener-id- String -（过滤条件）监听器实例ID。</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

func (r *DescribeListenersRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeListenersRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GlobalAcceleratorId")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Filters")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeListenersRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeListenersResponseParams struct {
	// <p>符合条件的监听器实例。</p>
	ListenerSet []*ListenerSet `json:"ListenerSet,omitnil,omitempty" name:"ListenerSet"`

	// <p>符合条件的实例个数。</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeListenersResponse struct {
	*tchttp.BaseResponse
	Response *DescribeListenersResponseParams `json:"Response"`
}

func (r *DescribeListenersResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeListenersResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTaskResultRequestParams struct {
	// <p>异步任务ID。</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`
}

type DescribeTaskResultRequest struct {
	*tchttp.BaseRequest
	
	// <p>异步任务ID。</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`
}

func (r *DescribeTaskResultRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTaskResultRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TaskId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeTaskResultRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTaskResultResponseParams struct {
	// <p>任务状态。</p><p>枚举值：</p><ul><li>SUCCESS： 任务成功。</li><li>FAILURE： 任务失败。</li><li>RUNNING： 任务运行。</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeTaskResultResponse struct {
	*tchttp.BaseResponse
	Response *DescribeTaskResultResponseParams `json:"Response"`
}

func (r *DescribeTaskResultResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTaskResultResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type EndpointConfigurationInfo struct {
	// <p>终端节点服务类型。</p><p>枚举值：</p><ul><li>CustomDomain： 自定义域名。</li><li>CustomPublicIp： 自定义公网IP。</li><li>VpcPrivateIp： 自定义私网IP。</li><li>CVM： 云服务器。</li><li>ENI： 弹性网卡。</li><li>CLB： 负载均衡。</li><li>COS： 对象存储。</li></ul>
	EndpointType *string `json:"EndpointType,omitnil,omitempty" name:"EndpointType"`

	// <p>域名。</p>
	EndpointService *string `json:"EndpointService,omitnil,omitempty" name:"EndpointService"`

	// <p>权重。</p>
	Weight *uint64 `json:"Weight,omitnil,omitempty" name:"Weight"`

	// <p>内网IP地址/域名</p>
	EndpointPrivateAddress *string `json:"EndpointPrivateAddress,omitnil,omitempty" name:"EndpointPrivateAddress"`

	// <p>VPC实例ID</p>
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// <p>VPC子网ID</p>
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`
}

type EndpointConfigurations struct {
	// <p>终端节点服务类型</p><p>枚举值：</p><ul><li>CustomDomain： 自定义域名</li><li>CustomPublicIp： 自定义公网IP</li><li>VpcPrivateIp： 自定义私网IP</li><li>CVM： CVM实例。</li><li>ENI： 弹性网卡</li><li>CLB： 负载均衡</li><li>COS： 对象存储</li></ul>
	EndpointType *string `json:"EndpointType,omitnil,omitempty" name:"EndpointType"`

	// <p>域名。</p>
	EndpointService *string `json:"EndpointService,omitnil,omitempty" name:"EndpointService"`

	// <p>权重。</p>
	Weight *uint64 `json:"Weight,omitnil,omitempty" name:"Weight"`

	// <p>健康检查状态；HEALTH：健康；UNHEALTH：不健康。</p>
	HealthCheckStatus *string `json:"HealthCheckStatus,omitnil,omitempty" name:"HealthCheckStatus"`
}

type EndpointGroupConfiguration struct {
	// <p>终端节点组名称。</p><p>参数格式：以字母或中文开头，长度 2–128 个字符，支持字母、数字、中文、. - _</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>终端节点组所在地域。</p>
	EndpointGroupRegion *string `json:"EndpointGroupRegion,omitnil,omitempty" name:"EndpointGroupRegion"`

	// <p>终端节点配置。</p>
	EndpointConfigurations []*EndpointConfigurationInfo `json:"EndpointConfigurations,omitnil,omitempty" name:"EndpointConfigurations"`

	// <p>检查协议。支持配置&#39;TCP&#39;, &#39;HTTP&#39;, &#39;PING&#39;, &#39;CUSTOM&#39;。</p><p>枚举值：</p><ul><li>TCP： 当终端节点组所在监听器协议是TCP时，可以选择检查协议为TCP。</li><li>HTTP： 当终端节点组所在监听器协议是HTTP或HTTPS时，可以选择检查协议为HTTP。</li><li>PING： 当终端节点组所在监听器协议是UDP时，可以选择检查协议为PING。</li><li>CUSTOM： 当终端节点组所在监听器协议是UDP或TCP时，可以选择检查协议为CUSTOM。</li><li>HTTPS： 当终端节点组所在监听器协议是HTTPS时，可以选择检查协议为HTTPS。</li></ul><p>当开启健康检查时此字段必传。</p>
	CheckType *string `json:"CheckType,omitnil,omitempty" name:"CheckType"`

	// <p>描述信息。</p><p>默认值：默认值为空，代表不配置描述信息。</p><p>最大长度不能超过100个字节。</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>检查端口。</p><p>入参限制：范围是1-65535。</p><p>当CheckType为CUSTOM时候，此字段必传。</p>
	CheckPort *string `json:"CheckPort,omitnil,omitempty" name:"CheckPort"`

	// <p>检查内容。支持配置&#39;TEXT&#39;。</p><p>枚举值：</p><ul><li>TEXT： 文本内容。</li></ul><p>当CheckType为CUSTOM时候，此字段必传。</p>
	ContextType *string `json:"ContextType,omitnil,omitempty" name:"ContextType"`

	// <p>检查请求。</p><p>入参限制：字节长度要在1-500范围内。</p><p>当CheckType为CUSTOM时候，此字段必传。</p>
	CheckSendContext *string `json:"CheckSendContext,omitnil,omitempty" name:"CheckSendContext"`

	// <p>检查返回结果。</p><p>入参限制：字节长度要在1-500范围内。</p><p>当CheckType为CUSTOM时候，此字段必传。</p>
	CheckRecvContext *string `json:"CheckRecvContext,omitnil,omitempty" name:"CheckRecvContext"`

	// <p>是否开启健康检查。</p><p>默认值：False</p>
	EnableHealthCheck *bool `json:"EnableHealthCheck,omitnil,omitempty" name:"EnableHealthCheck"`

	// <p>响应超时时间。</p><p>取值范围：[1, 100]</p><p>默认值：2</p><p>开启健康检查时，此字段必传。</p>
	ConnectTimeout *uint64 `json:"ConnectTimeout,omitnil,omitempty" name:"ConnectTimeout"`

	// <p>健康检查间隔。</p><p>取值范围：[5, 300]</p><p>默认值：30</p><p>开启健康检查，此字段必传。</p>
	HealthCheckInterval *uint64 `json:"HealthCheckInterval,omitnil,omitempty" name:"HealthCheckInterval"`

	// <p>不健康阀值。</p><p>取值范围：[1, 10]</p><p>默认值：3</p><p>开启健康检查，此字段必传。</p>
	UnhealthyThreshold *uint64 `json:"UnhealthyThreshold,omitnil,omitempty" name:"UnhealthyThreshold"`

	// <p>健康阈值。</p><p>取值范围：[1, 10]</p><p>默认值：3</p><p>开启健康检查，此字段必传。</p>
	HealthyThreshold *uint64 `json:"HealthyThreshold,omitnil,omitempty" name:"HealthyThreshold"`

	// <p>回源协议。支持配置&#39;HTTP&#39;, &#39;HTTPS&#39;。</p><p>枚举值：</p><ul><li>HTTP： HTTP回源；当终端节点组所在监听器协议是HTTP或HTTPS时可以配置HTTP。</li><li>HTTPS： HTTPS回源；当终端节点组所在监听器协议是HTTPS时可以配置HTTPS。</li></ul><p>当终端节点组所在监听器协议为HTTP或HTTPS时候，此字段必传。</p>
	ForwardProtocol *string `json:"ForwardProtocol,omitnil,omitempty" name:"ForwardProtocol"`

	// <p>检查域名。</p><p>入参限制：字节长度范围是3-80。</p><p>当CheckType是HTTP时，此字段必传。</p>
	CheckDomain *string `json:"CheckDomain,omitnil,omitempty" name:"CheckDomain"`

	// <p>检查URL。</p><p>参数格式：必须满足正则：^[a-zA-Z0-9_.\-\/]{1,80}$</p><p>当CheckType是HTTP时，此字段必传。</p>
	CheckPath *string `json:"CheckPath,omitnil,omitempty" name:"CheckPath"`

	// <p>请求方式。支持配置&#39;GET&#39;, &#39;HEAD&#39;。</p><p>枚举值：</p><ul><li>GET： 请求方式为GET。</li><li>HEAD： 请求方式为HEAD。</li></ul><p>当CheckType是HTTP时，此字段必传。</p>
	CheckMethod *string `json:"CheckMethod,omitnil,omitempty" name:"CheckMethod"`

	// <p>状态检测码。支持配置&#39;http_2xx&#39;, &#39;http_3xx&#39;, &#39;http_4xx&#39;, &#39;http_5xx&#39;。</p><p>枚举值：</p><ul><li>http_2xx： 2开头的http code。</li><li>http_3xx： 3开头的http code。</li><li>http_4xx： 4开头的http code。</li><li>http_5xx： 5开头的http code。</li></ul><p>当CheckType是HTTP时，此字段必传。</p>
	StatusMask []*string `json:"StatusMask,omitnil,omitempty" name:"StatusMask"`

	// <p>端口映射。</p><p>入参限制：七层支持1个端口映射，四层支持最多30个端口映射。</p>
	PortOverrides []*PortOverride `json:"PortOverrides,omitnil,omitempty" name:"PortOverrides"`

	// <p>运营商类型。支持配置&#39;CMCC&#39;, &#39;CTCC&#39;, &#39;CUCC&#39;。</p><p>枚举值：</p><ul><li>CMCC： 中国移动</li><li>CUCC： 中国联通</li><li>CTCC： 中国电信</li></ul><p>当终端节点组地域为三网地域时，此字段必传。</p>
	IspType *string `json:"IspType,omitnil,omitempty" name:"IspType"`

	// <p>HPPTS加密算法套件；支持配置&#39;tls_policy_1.0-2&#39;, &#39;tls_policy_1.1-2&#39;, &#39;tls_policy_1.2&#39;, &#39;tls_policy_1.2_strict&#39;, &#39;tls_policy_1.2_strict-1.3&#39;；</p><p>枚举值：</p><ul><li>tls_policy_1.0-2： 加密算法套件。</li><li>tls_policy_1.1-2： 加密算法套件。</li><li>tls_policy_1.2： 加密算法套件。</li><li>tls_policy_1.2_strict： 加密算法套件。</li><li>tls_policy_1.2_strict-1.3： 加密算法套件。</li></ul><p>当回源协议为HTTPS，此字段必传。</p>
	CipherPolicyId *string `json:"CipherPolicyId,omitnil,omitempty" name:"CipherPolicyId"`

	// <p>回源协议。支持配置&#39;HTTP/1.1&#39;, &#39;HTTP/2&#39;。</p><p>枚举值：</p><ul><li>HTTP/1.1： 版本HTTP/1.1</li><li>HTTP/2： 版本HTTP/2</li></ul><p>当回源协议为HTTPS时，此字段必传。</p>
	HttpVersion *string `json:"HttpVersion,omitnil,omitempty" name:"HttpVersion"`
}

type EndpointGroupConfigurationSet struct {
	// <p>全球加速实例ID。</p>
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`

	// <p>监听器实例ID。</p>
	ListenerId *string `json:"ListenerId,omitnil,omitempty" name:"ListenerId"`

	// <p>终端节点组ID。</p>
	EndpointGroupId *string `json:"EndpointGroupId,omitnil,omitempty" name:"EndpointGroupId"`

	// <p>名称。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>地域。</p>
	EndpointGroupRegion *string `json:"EndpointGroupRegion,omitnil,omitempty" name:"EndpointGroupRegion"`

	// <p>描述。</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>终端节点信息。</p>
	EndpointConfigurations []*EndpointConfigurations `json:"EndpointConfigurations,omitnil,omitempty" name:"EndpointConfigurations"`

	// <p>是否开启健康检查。</p>
	EnableHealthCheck *bool `json:"EnableHealthCheck,omitnil,omitempty" name:"EnableHealthCheck"`

	// <p>响应超时时间。</p>
	ConnectTimeout *uint64 `json:"ConnectTimeout,omitnil,omitempty" name:"ConnectTimeout"`

	// <p>健康检查间隔。</p>
	HealthCheckInterval *uint64 `json:"HealthCheckInterval,omitnil,omitempty" name:"HealthCheckInterval"`

	// <p>不健康阈值。</p>
	UnhealthyThreshold *uint64 `json:"UnhealthyThreshold,omitnil,omitempty" name:"UnhealthyThreshold"`

	// <p>健康阈值。</p>
	HealthyThreshold *uint64 `json:"HealthyThreshold,omitnil,omitempty" name:"HealthyThreshold"`

	// <p>检查协议。</p>
	CheckType *string `json:"CheckType,omitnil,omitempty" name:"CheckType"`

	// <p>检查端口。</p>
	CheckPort *uint64 `json:"CheckPort,omitnil,omitempty" name:"CheckPort"`

	// <p>检查内容。</p>
	ContextType *string `json:"ContextType,omitnil,omitempty" name:"ContextType"`

	// <p>检查请求。</p>
	CheckSendContext *string `json:"CheckSendContext,omitnil,omitempty" name:"CheckSendContext"`

	// <p>检查返回结果。</p>
	CheckRecvContext *string `json:"CheckRecvContext,omitnil,omitempty" name:"CheckRecvContext"`

	// <p>检查域名。</p>
	CheckDomain *string `json:"CheckDomain,omitnil,omitempty" name:"CheckDomain"`

	// <p>检查URL。</p>
	CheckPath *string `json:"CheckPath,omitnil,omitempty" name:"CheckPath"`

	// <p>请求方式。</p>
	CheckMethod *string `json:"CheckMethod,omitnil,omitempty" name:"CheckMethod"`

	// <p>状态检测码。</p>
	StatusMask []*string `json:"StatusMask,omitnil,omitempty" name:"StatusMask"`

	// <p>终端节点组类型。</p>
	EndpointGroupType *string `json:"EndpointGroupType,omitnil,omitempty" name:"EndpointGroupType"`

	// <p>回源协议。</p>
	ForwardProtocol *string `json:"ForwardProtocol,omitnil,omitempty" name:"ForwardProtocol"`

	// <p>端口映射信息。</p>
	PortOverrides []*PortOverride `json:"PortOverrides,omitnil,omitempty" name:"PortOverrides"`

	// <p>自定义终端节点组是否绑定七层转发规则。</p>
	VirtualExistForwardingRuleFlag *bool `json:"VirtualExistForwardingRuleFlag,omitnil,omitempty" name:"VirtualExistForwardingRuleFlag"`

	// <p>出终端节点组公网IP。</p>
	OriginPublicIps []*string `json:"OriginPublicIps,omitnil,omitempty" name:"OriginPublicIps"`

	// <p>运营商类型；中国移动(CMCC)，中国联通(CUCC)，中国电信(CTCC)。</p>
	IspType *string `json:"IspType,omitnil,omitempty" name:"IspType"`

	// <p>HPPTS加密算法套件</p>
	CipherPolicyId *string `json:"CipherPolicyId,omitnil,omitempty" name:"CipherPolicyId"`

	// <p>仅HTTPS回源协议支持选择[&#39;HTTP/1.1&#39;, &#39;HTTP/2&#39;]</p><p>枚举值：</p><ul><li>HTTP/1.1： 版本HTTP/1.1</li><li>HTTP/2： 版本HTTP/2</li></ul>
	HttpVersion *string `json:"HttpVersion,omitnil,omitempty" name:"HttpVersion"`

	// <p>出终端节点组内网IP</p>
	OriginPrivateIps []*string `json:"OriginPrivateIps,omitnil,omitempty" name:"OriginPrivateIps"`

	// <p>出终端节点组公网CIDR</p>
	OriginPublicCidrs []*string `json:"OriginPublicCidrs,omitnil,omitempty" name:"OriginPublicCidrs"`
}

type Filter struct {
	// 属性名称, 若存在多个Filter时，Filter间的关系为逻辑与（AND）关系。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 属性值, 若同一个Filter存在多个Values，同一Filter下Values间的关系为逻辑或（OR）关系。
	Values []*string `json:"Values,omitnil,omitempty" name:"Values"`
}

type ForwardingPolicySet struct {
	// 全球加速实例ID。
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`

	// 监听器ID。
	ListenerId *string `json:"ListenerId,omitnil,omitempty" name:"ListenerId"`

	// 策略ID。
	ForwardingPolicyId *string `json:"ForwardingPolicyId,omitnil,omitempty" name:"ForwardingPolicyId"`

	// 域名。
	Host *string `json:"Host,omitnil,omitempty" name:"Host"`

	// 是否为默认域名。
	DefaultHostFlag *bool `json:"DefaultHostFlag,omitnil,omitempty" name:"DefaultHostFlag"`
}

type ForwardingRuleSet struct {
	// <p>七层转发规则条件信息。</p>
	RuleCondition []*RuleCondition `json:"RuleCondition,omitnil,omitempty" name:"RuleCondition"`

	// <p>七层转发规则行为信息。</p>
	RuleAction []*RuleAction `json:"RuleAction,omitnil,omitempty" name:"RuleAction"`

	// <p>是否开启回源Sni。</p>
	EnableOriginSni *bool `json:"EnableOriginSni,omitnil,omitempty" name:"EnableOriginSni"`

	// <p>回源Sni。</p>
	OriginSni *string `json:"OriginSni,omitnil,omitempty" name:"OriginSni"`

	// <p>回源Header信息。</p>
	OriginHeaders []*OriginHeader `json:"OriginHeaders,omitnil,omitempty" name:"OriginHeaders"`

	// <p>回源Host。</p>
	OriginHost *string `json:"OriginHost,omitnil,omitempty" name:"OriginHost"`

	// <p>全球加速实例ID。</p>
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`

	// <p>监听器ID。</p>
	ListenerId *string `json:"ListenerId,omitnil,omitempty" name:"ListenerId"`

	// <p>七层转发策略ID。</p>
	ForwardingPolicyId *string `json:"ForwardingPolicyId,omitnil,omitempty" name:"ForwardingPolicyId"`

	// <p>七层转发规则ID。</p>
	ForwardingRuleId *string `json:"ForwardingRuleId,omitnil,omitempty" name:"ForwardingRuleId"`

	// <p>删除源站响应头</p>
	HideResponseHeaders []*HideResponseHeaders `json:"HideResponseHeaders,omitnil,omitempty" name:"HideResponseHeaders"`

	// <p>源站响应头</p>
	ResponseHeaders []*ResponseHeaders `json:"ResponseHeaders,omitnil,omitempty" name:"ResponseHeaders"`
}

type GlobalAcceleratorAccessLog struct {
	// <p>日志唯一Id</p>
	LogPushTaskId *string `json:"LogPushTaskId,omitnil,omitempty" name:"LogPushTaskId"`

	// <p>GA实例唯一Id</p>
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`

	// <p>监听器唯一Id</p>
	ListenerId *string `json:"ListenerId,omitnil,omitempty" name:"ListenerId"`

	// <p>终端节点组唯一Id</p>
	EndpointGroupId *string `json:"EndpointGroupId,omitnil,omitempty" name:"EndpointGroupId"`

	// <p>日志任务描述</p>
	FlowLogDescription *string `json:"FlowLogDescription,omitnil,omitempty" name:"FlowLogDescription"`

	// <p>日志所在地域</p>
	CloudRegion *string `json:"CloudRegion,omitnil,omitempty" name:"CloudRegion"`

	// <p>日志主题Id</p>
	CloudLogId *string `json:"CloudLogId,omitnil,omitempty" name:"CloudLogId"`

	// <p>日志集Id</p>
	CloudLogSetId *string `json:"CloudLogSetId,omitnil,omitempty" name:"CloudLogSetId"`

	// <p>选择日志采集字段</p>
	FieldKeys []*string `json:"FieldKeys,omitnil,omitempty" name:"FieldKeys"`

	// <p>日志任务状态</p><p>枚举值：</p><ul><li>active： 运行中</li><li>stopped： 已暂停</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`
}

type GlobalAcceleratorAclPolicies struct {
	// 访问控制策略ID。
	GlobalAcceleratorAclPolicyId *string `json:"GlobalAcceleratorAclPolicyId,omitnil,omitempty" name:"GlobalAcceleratorAclPolicyId"`

	// 默认动作。
	DefaultAction *string `json:"DefaultAction,omitnil,omitempty" name:"DefaultAction"`

	// 状态。
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`
}

type GlobalAcceleratorAclRuleSet struct {
	// 访问控制策略ID。
	GlobalAcceleratorPolicyId *string `json:"GlobalAcceleratorPolicyId,omitnil,omitempty" name:"GlobalAcceleratorPolicyId"`

	// Acl规则ID。
	GlobalAcceleratorAclRuleId *string `json:"GlobalAcceleratorAclRuleId,omitnil,omitempty" name:"GlobalAcceleratorAclRuleId"`

	// 协议。
	Protocol *string `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// 端口。
	Port *string `json:"Port,omitnil,omitempty" name:"Port"`

	// 网段。
	SourceCidrBlock *string `json:"SourceCidrBlock,omitnil,omitempty" name:"SourceCidrBlock"`

	// 动作。
	Policy *string `json:"Policy,omitnil,omitempty" name:"Policy"`

	// 描述。
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`
}

type GlobalAcceleratorSet struct {
	// <p>全球加速实例ID。</p>
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`

	// <p>全球加速实例名称。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>全球加速实例描述。</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>全球加速实例创建时间。</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>全球加速实例状态。</p>
	State *string `json:"State,omitnil,omitempty" name:"State"`

	// <p>全球加速实例付费类型。</p>
	InstanceChargeType *string `json:"InstanceChargeType,omitnil,omitempty" name:"InstanceChargeType"`

	// <p>全球加速实例DdosId。</p>
	DdosId *string `json:"DdosId,omitnil,omitempty" name:"DdosId"`

	// <p>所属加速实例监听器个数。</p>
	ListenerCounts *uint64 `json:"ListenerCounts,omitnil,omitempty" name:"ListenerCounts"`

	// <p>所属加速实例加速地域个数。</p>
	AcceleratorAreaCounts *uint64 `json:"AcceleratorAreaCounts,omitnil,omitempty" name:"AcceleratorAreaCounts"`

	// <p>全球加速实例状态。</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>域名。</p>
	Cname *string `json:"Cname,omitnil,omitempty" name:"Cname"`

	// <p>跨境类型；HighQuality（精品跨境）、Unicom（联通跨境）、NotAvailable（未开通）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CrossBorderType *string `json:"CrossBorderType,omitnil,omitempty" name:"CrossBorderType"`

	// <p>标签信息。</p>
	TagSet []*Tag `json:"TagSet,omitnil,omitempty" name:"TagSet"`

	// <p>WAF防护地域类型</p><p>枚举值：</p><ul><li>0： 未关联</li><li>1： 中国大陆</li><li>2： 海外</li></ul>
	WafProtectRegionType []*uint64 `json:"WafProtectRegionType,omitnil,omitempty" name:"WafProtectRegionType"`
}

type HideResponseHeaders struct {
	// <p>key</p><p>参数格式：1、字符串只包含可打印的ASCII字符 2、不能包含这些字符()&lt;&gt;@,;:\&quot;/[ ]?={ }</p><p>入参限制：长度在1-40。</p>
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// <p>value值</p><p>枚举值：</p><ul><li>&#39;&#39;： &#39;&#39;</li></ul>
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

type IpAddressInfoSet struct {
	// <p>IP地址。</p>
	IpAddress *string `json:"IpAddress,omitnil,omitempty" name:"IpAddress"`

	// <p>IP类型。</p>
	IspType *string `json:"IspType,omitnil,omitempty" name:"IspType"`

	// <p>Ddos类型</p>
	DdosProtectionType *string `json:"DdosProtectionType,omitnil,omitempty" name:"DdosProtectionType"`
}

type ListenerSet struct {
	// <p>全球加速实例ID。</p>
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`

	// <p>监听器ID。</p>
	ListenerId *string `json:"ListenerId,omitnil,omitempty" name:"ListenerId"`

	// <p>监听器名称。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>监听器描述。</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>协议。</p>
	Protocol *string `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// <p>端口范围。</p>
	PortRanges *PortRanges `json:"PortRanges,omitnil,omitempty" name:"PortRanges"`

	// <p>是否打开七层获取源IP方式。</p>
	XForwardedForRealIp *bool `json:"XForwardedForRealIp,omitnil,omitempty" name:"XForwardedForRealIp"`

	// <p>开启会话保持。</p>
	ClientAffinity *string `json:"ClientAffinity,omitnil,omitempty" name:"ClientAffinity"`

	// <p>会话保持时间。</p>
	ClientAffinityTime *uint64 `json:"ClientAffinityTime,omitnil,omitempty" name:"ClientAffinityTime"`

	// <p>SSL解析方式。</p>
	CertificationType *string `json:"CertificationType,omitnil,omitempty" name:"CertificationType"`

	// <p>服务器证书。</p>
	ServerCertificates []*string `json:"ServerCertificates,omitnil,omitempty" name:"ServerCertificates"`

	// <p>客户端证书。</p>
	ClientCaCertificates []*string `json:"ClientCaCertificates,omitnil,omitempty" name:"ClientCaCertificates"`

	// <p>TLS密码套件包。</p>
	CipherPolicyId *string `json:"CipherPolicyId,omitnil,omitempty" name:"CipherPolicyId"`

	// <p>HTTP版本。</p>
	HttpVersion *string `json:"HttpVersion,omitnil,omitempty" name:"HttpVersion"`

	// <p>请求超时时间。</p>
	RequestTimeout *uint64 `json:"RequestTimeout,omitnil,omitempty" name:"RequestTimeout"`

	// <p>创建时间。</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>监听路由类型。</p>
	ListenerType *string `json:"ListenerType,omitnil,omitempty" name:"ListenerType"`

	// <p>监听器状态。</p><p>枚举值：</p><ul><li>ACTIVE： 可用。</li><li>CREATING： 创建中。</li><li>DELETING： 删除中。</li><li>CONFIGURING： 修改配置中。</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>所属监听器终端节点组个数。</p>
	EndpointGroupCounts *uint64 `json:"EndpointGroupCounts,omitnil,omitempty" name:"EndpointGroupCounts"`

	// <p>四层获取源IP方式。</p>
	GetRealIpType *string `json:"GetRealIpType,omitnil,omitempty" name:"GetRealIpType"`

	// <p>连接超时时间。</p>
	IdleTimeout *uint64 `json:"IdleTimeout,omitnil,omitempty" name:"IdleTimeout"`
}

type ModifyAccelerateAreasInfo struct {
	// <p>加速地域</p>
	AccelerateRegion *string `json:"AccelerateRegion,omitnil,omitempty" name:"AccelerateRegion"`

	// <p>带宽</p><p>单位：Mbps</p>
	Bandwidth *uint64 `json:"Bandwidth,omitnil,omitempty" name:"Bandwidth"`

	// <p>公网质量类型</p><p>枚举值：</p><ul><li>BGP： BGP</li><li>QUALITY_BGP： 精品BGP</li><li>STATIC_IP： 三网</li></ul>
	IspType *string `json:"IspType,omitnil,omitempty" name:"IspType"`

	// <p>IP 地址协议</p><p>枚举值：</p><ul><li>IPv4： IPv4</li></ul>
	IpVersion *string `json:"IpVersion,omitnil,omitempty" name:"IpVersion"`
}

// Predefined struct for user
type ModifyAccelerateAreasRequestParams struct {
	// <p>全球加速实例ID。</p>
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`

	// <p>加速地域信息。</p><p>入参限制：数组长度不能超过10。</p>
	AcceleratorAreas []*ModifyAccelerateAreasInfo `json:"AcceleratorAreas,omitnil,omitempty" name:"AcceleratorAreas"`
}

type ModifyAccelerateAreasRequest struct {
	*tchttp.BaseRequest
	
	// <p>全球加速实例ID。</p>
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`

	// <p>加速地域信息。</p><p>入参限制：数组长度不能超过10。</p>
	AcceleratorAreas []*ModifyAccelerateAreasInfo `json:"AcceleratorAreas,omitnil,omitempty" name:"AcceleratorAreas"`
}

func (r *ModifyAccelerateAreasRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyAccelerateAreasRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GlobalAcceleratorId")
	delete(f, "AcceleratorAreas")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyAccelerateAreasRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyAccelerateAreasResponseParams struct {
	// <p>异步任务ID。</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyAccelerateAreasResponse struct {
	*tchttp.BaseResponse
	Response *ModifyAccelerateAreasResponseParams `json:"Response"`
}

func (r *ModifyAccelerateAreasResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyAccelerateAreasResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyAccessLogStatusRequestParams struct {
	// <p>日志唯一Id</p>
	LogPushTaskId *string `json:"LogPushTaskId,omitnil,omitempty" name:"LogPushTaskId"`

	// <p>状态（启动START， 停止STOP）</p><p>枚举值：</p><ul><li>START： 启动</li><li>STOP： 停止</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>全球加速实例ID。</p>
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`
}

type ModifyAccessLogStatusRequest struct {
	*tchttp.BaseRequest
	
	// <p>日志唯一Id</p>
	LogPushTaskId *string `json:"LogPushTaskId,omitnil,omitempty" name:"LogPushTaskId"`

	// <p>状态（启动START， 停止STOP）</p><p>枚举值：</p><ul><li>START： 启动</li><li>STOP： 停止</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>全球加速实例ID。</p>
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`
}

func (r *ModifyAccessLogStatusRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyAccessLogStatusRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "LogPushTaskId")
	delete(f, "Status")
	delete(f, "GlobalAcceleratorId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyAccessLogStatusRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyAccessLogStatusResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyAccessLogStatusResponse struct {
	*tchttp.BaseResponse
	Response *ModifyAccessLogStatusResponseParams `json:"Response"`
}

func (r *ModifyAccessLogStatusResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyAccessLogStatusResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyEndpointGroupRequestParams struct {
	// <p>全球加速实例ID。</p>
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`

	// <p>监听器ID。</p>
	ListenerId *string `json:"ListenerId,omitnil,omitempty" name:"ListenerId"`

	// <p>终端节点组ID。</p>
	EndpointGroupId *string `json:"EndpointGroupId,omitnil,omitempty" name:"EndpointGroupId"`

	// <p>终端节点配置。</p>
	EndpointConfigurations []*EndpointConfigurations `json:"EndpointConfigurations,omitnil,omitempty" name:"EndpointConfigurations"`

	// <p>名称。</p><p>参数格式：以字母或中文开头，长度 2–128 个字符，支持字母、数字、中文、. - _</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>描述信息。</p><p>入参限制：最大长度不能超过100个字节。</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>是否开启健康检查。</p>
	EnableHealthCheck *bool `json:"EnableHealthCheck,omitnil,omitempty" name:"EnableHealthCheck"`

	// <p>响应超时时间。</p><p>取值范围：[1, 100]</p><p>当开启健康检查时候，此参数必传。</p>
	ConnectTimeout *uint64 `json:"ConnectTimeout,omitnil,omitempty" name:"ConnectTimeout"`

	// <p>健康检查间隔。</p><p>取值范围：[5, 300]</p><p>当开启健康检查时，此参数必传。</p>
	HealthCheckInterval *uint64 `json:"HealthCheckInterval,omitnil,omitempty" name:"HealthCheckInterval"`

	// <p>不健康阀值。</p><p>取值范围：[1, 10]</p><p>当开启健康检查时，此字段必传。</p>
	UnhealthyThreshold *uint64 `json:"UnhealthyThreshold,omitnil,omitempty" name:"UnhealthyThreshold"`

	// <p>健康阀值。</p><p>取值范围：[1, 10]</p><p>当开启健康检查时，此字段必传。</p>
	HealthyThreshold *uint64 `json:"HealthyThreshold,omitnil,omitempty" name:"HealthyThreshold"`

	// <p>检查协议。</p><p>入参限制：支持填写：&#39;TCP&#39;, &#39;HTTP&#39;, &#39;PING&#39;, &#39;CUSTOM&#39;,&#39;HTTPS&#39;。</p><p>1、当监听器是TCP时，可以选CUSTOM+TCP。2、当监听器是UDP时，可以选PING+CUSTOM。3、当监听器是HTTP或HTTPS时，可以选HTTP。4、当监听器是HTTS时，可以选HTTPS。</p>
	CheckType *string `json:"CheckType,omitnil,omitempty" name:"CheckType"`

	// <p>检查端口。</p><p>取值范围：[1, 65535]</p><p>当CheckType是CUSTOM时，此字段必传。</p>
	CheckPort *uint64 `json:"CheckPort,omitnil,omitempty" name:"CheckPort"`

	// <p>检查内容。</p><p>入参限制：仅支持TEXT。</p><p>当CheckType是CUSTOM时，此字段必传。</p>
	ContextType *string `json:"ContextType,omitnil,omitempty" name:"ContextType"`

	// <p>检查请求。</p><p>入参限制：长度范围在1-500。</p><p>当CheckType是CUSTOM时，此字段必传。</p>
	CheckSendContext *string `json:"CheckSendContext,omitnil,omitempty" name:"CheckSendContext"`

	// <p>检查返回结果。</p><p>入参限制：长度范围在1-500。</p><p>当CheckType是CUSTOM时，此字段必传。</p>
	CheckRecvContext *string `json:"CheckRecvContext,omitnil,omitempty" name:"CheckRecvContext"`

	// <p>检查域名。</p><p>入参限制：长度范围在3-80。</p><p>当CheckType是HTTP时，此字段必传。</p>
	CheckDomain *string `json:"CheckDomain,omitnil,omitempty" name:"CheckDomain"`

	// <p>检查URL。</p><p>入参限制：长度范围在3-80。</p><p>当CheckType是HTTP时，此字段必传。</p>
	CheckPath *string `json:"CheckPath,omitnil,omitempty" name:"CheckPath"`

	// <p>请求方式。</p><p>入参限制：支持填写 &#39;GET&#39;, &#39;HEAD&#39;。</p><p>当CheckType是HTTP时，此字段必传。</p>
	CheckMethod *string `json:"CheckMethod,omitnil,omitempty" name:"CheckMethod"`

	// <p>状态检测码。</p><p>入参限制：支持选择&#39;http_2xx&#39;, &#39;http_3xx&#39;, &#39;http_4xx&#39;, &#39;http_5xx&#39;。</p><p>当CheckType是HTTP时，此字段必传。</p>
	StatusMask []*string `json:"StatusMask,omitnil,omitempty" name:"StatusMask"`

	// <p>回源协议。</p><p>入参限制：支持选择：&#39;HTTP&#39;, &#39;HTTPS&#39;。</p><p>当监听器协议是HTTP时只能配置HTTP，是HTTPS时能配HTTP或HTTPS。</p>
	ForwardProtocol *string `json:"ForwardProtocol,omitnil,omitempty" name:"ForwardProtocol"`

	// <p>端口映射。</p><p>当监听器协议是HTTP或HTTPS支持配置一对。当监听器协议是UDP或TCP支持配置最多30对。</p>
	PortOverrides []*PortOverride `json:"PortOverrides,omitnil,omitempty" name:"PortOverrides"`

	// <p>HPPTS加密算法套件</p><p>入参限制：支持选择&#39;tls_policy_1.0-2&#39;, &#39;tls_policy_1.1-2&#39;, &#39;tls_policy_1.2&#39;, &#39;tls_policy_1.2_strict&#39;, &#39;tls_policy_1.2_strict-1.3&#39;。</p><p>当监听器协议是HTTPS时，才支持修改此参数。</p>
	CipherPolicyId *string `json:"CipherPolicyId,omitnil,omitempty" name:"CipherPolicyId"`

	// <p>仅HTTPS回源协议支持选择[&#39;HTTP/1.1&#39;, &#39;HTTP/2&#39;]</p><p>枚举值：</p><ul><li>HTTP/1.1： 版本HTTP/1.1</li><li>HTTP/2： 版本HTTP/2</li></ul>
	HttpVersion *string `json:"HttpVersion,omitnil,omitempty" name:"HttpVersion"`
}

type ModifyEndpointGroupRequest struct {
	*tchttp.BaseRequest
	
	// <p>全球加速实例ID。</p>
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`

	// <p>监听器ID。</p>
	ListenerId *string `json:"ListenerId,omitnil,omitempty" name:"ListenerId"`

	// <p>终端节点组ID。</p>
	EndpointGroupId *string `json:"EndpointGroupId,omitnil,omitempty" name:"EndpointGroupId"`

	// <p>终端节点配置。</p>
	EndpointConfigurations []*EndpointConfigurations `json:"EndpointConfigurations,omitnil,omitempty" name:"EndpointConfigurations"`

	// <p>名称。</p><p>参数格式：以字母或中文开头，长度 2–128 个字符，支持字母、数字、中文、. - _</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>描述信息。</p><p>入参限制：最大长度不能超过100个字节。</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>是否开启健康检查。</p>
	EnableHealthCheck *bool `json:"EnableHealthCheck,omitnil,omitempty" name:"EnableHealthCheck"`

	// <p>响应超时时间。</p><p>取值范围：[1, 100]</p><p>当开启健康检查时候，此参数必传。</p>
	ConnectTimeout *uint64 `json:"ConnectTimeout,omitnil,omitempty" name:"ConnectTimeout"`

	// <p>健康检查间隔。</p><p>取值范围：[5, 300]</p><p>当开启健康检查时，此参数必传。</p>
	HealthCheckInterval *uint64 `json:"HealthCheckInterval,omitnil,omitempty" name:"HealthCheckInterval"`

	// <p>不健康阀值。</p><p>取值范围：[1, 10]</p><p>当开启健康检查时，此字段必传。</p>
	UnhealthyThreshold *uint64 `json:"UnhealthyThreshold,omitnil,omitempty" name:"UnhealthyThreshold"`

	// <p>健康阀值。</p><p>取值范围：[1, 10]</p><p>当开启健康检查时，此字段必传。</p>
	HealthyThreshold *uint64 `json:"HealthyThreshold,omitnil,omitempty" name:"HealthyThreshold"`

	// <p>检查协议。</p><p>入参限制：支持填写：&#39;TCP&#39;, &#39;HTTP&#39;, &#39;PING&#39;, &#39;CUSTOM&#39;,&#39;HTTPS&#39;。</p><p>1、当监听器是TCP时，可以选CUSTOM+TCP。2、当监听器是UDP时，可以选PING+CUSTOM。3、当监听器是HTTP或HTTPS时，可以选HTTP。4、当监听器是HTTS时，可以选HTTPS。</p>
	CheckType *string `json:"CheckType,omitnil,omitempty" name:"CheckType"`

	// <p>检查端口。</p><p>取值范围：[1, 65535]</p><p>当CheckType是CUSTOM时，此字段必传。</p>
	CheckPort *uint64 `json:"CheckPort,omitnil,omitempty" name:"CheckPort"`

	// <p>检查内容。</p><p>入参限制：仅支持TEXT。</p><p>当CheckType是CUSTOM时，此字段必传。</p>
	ContextType *string `json:"ContextType,omitnil,omitempty" name:"ContextType"`

	// <p>检查请求。</p><p>入参限制：长度范围在1-500。</p><p>当CheckType是CUSTOM时，此字段必传。</p>
	CheckSendContext *string `json:"CheckSendContext,omitnil,omitempty" name:"CheckSendContext"`

	// <p>检查返回结果。</p><p>入参限制：长度范围在1-500。</p><p>当CheckType是CUSTOM时，此字段必传。</p>
	CheckRecvContext *string `json:"CheckRecvContext,omitnil,omitempty" name:"CheckRecvContext"`

	// <p>检查域名。</p><p>入参限制：长度范围在3-80。</p><p>当CheckType是HTTP时，此字段必传。</p>
	CheckDomain *string `json:"CheckDomain,omitnil,omitempty" name:"CheckDomain"`

	// <p>检查URL。</p><p>入参限制：长度范围在3-80。</p><p>当CheckType是HTTP时，此字段必传。</p>
	CheckPath *string `json:"CheckPath,omitnil,omitempty" name:"CheckPath"`

	// <p>请求方式。</p><p>入参限制：支持填写 &#39;GET&#39;, &#39;HEAD&#39;。</p><p>当CheckType是HTTP时，此字段必传。</p>
	CheckMethod *string `json:"CheckMethod,omitnil,omitempty" name:"CheckMethod"`

	// <p>状态检测码。</p><p>入参限制：支持选择&#39;http_2xx&#39;, &#39;http_3xx&#39;, &#39;http_4xx&#39;, &#39;http_5xx&#39;。</p><p>当CheckType是HTTP时，此字段必传。</p>
	StatusMask []*string `json:"StatusMask,omitnil,omitempty" name:"StatusMask"`

	// <p>回源协议。</p><p>入参限制：支持选择：&#39;HTTP&#39;, &#39;HTTPS&#39;。</p><p>当监听器协议是HTTP时只能配置HTTP，是HTTPS时能配HTTP或HTTPS。</p>
	ForwardProtocol *string `json:"ForwardProtocol,omitnil,omitempty" name:"ForwardProtocol"`

	// <p>端口映射。</p><p>当监听器协议是HTTP或HTTPS支持配置一对。当监听器协议是UDP或TCP支持配置最多30对。</p>
	PortOverrides []*PortOverride `json:"PortOverrides,omitnil,omitempty" name:"PortOverrides"`

	// <p>HPPTS加密算法套件</p><p>入参限制：支持选择&#39;tls_policy_1.0-2&#39;, &#39;tls_policy_1.1-2&#39;, &#39;tls_policy_1.2&#39;, &#39;tls_policy_1.2_strict&#39;, &#39;tls_policy_1.2_strict-1.3&#39;。</p><p>当监听器协议是HTTPS时，才支持修改此参数。</p>
	CipherPolicyId *string `json:"CipherPolicyId,omitnil,omitempty" name:"CipherPolicyId"`

	// <p>仅HTTPS回源协议支持选择[&#39;HTTP/1.1&#39;, &#39;HTTP/2&#39;]</p><p>枚举值：</p><ul><li>HTTP/1.1： 版本HTTP/1.1</li><li>HTTP/2： 版本HTTP/2</li></ul>
	HttpVersion *string `json:"HttpVersion,omitnil,omitempty" name:"HttpVersion"`
}

func (r *ModifyEndpointGroupRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyEndpointGroupRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GlobalAcceleratorId")
	delete(f, "ListenerId")
	delete(f, "EndpointGroupId")
	delete(f, "EndpointConfigurations")
	delete(f, "Name")
	delete(f, "Description")
	delete(f, "EnableHealthCheck")
	delete(f, "ConnectTimeout")
	delete(f, "HealthCheckInterval")
	delete(f, "UnhealthyThreshold")
	delete(f, "HealthyThreshold")
	delete(f, "CheckType")
	delete(f, "CheckPort")
	delete(f, "ContextType")
	delete(f, "CheckSendContext")
	delete(f, "CheckRecvContext")
	delete(f, "CheckDomain")
	delete(f, "CheckPath")
	delete(f, "CheckMethod")
	delete(f, "StatusMask")
	delete(f, "ForwardProtocol")
	delete(f, "PortOverrides")
	delete(f, "CipherPolicyId")
	delete(f, "HttpVersion")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyEndpointGroupRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyEndpointGroupResponseParams struct {
	// <p>任务ID。</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyEndpointGroupResponse struct {
	*tchttp.BaseResponse
	Response *ModifyEndpointGroupResponseParams `json:"Response"`
}

func (r *ModifyEndpointGroupResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyEndpointGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyForwardingPolicyRequestParams struct {
	// <p>全球加速实例ID。</p>
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`

	// <p>监听器ID。</p>
	ListenerId *string `json:"ListenerId,omitnil,omitempty" name:"ListenerId"`

	// <p>策略ID。</p>
	ForwardingPolicyId *string `json:"ForwardingPolicyId,omitnil,omitempty" name:"ForwardingPolicyId"`

	// <p>域名。</p><p>参数格式：必须满足正则表达式：^(?:*.)?(<a href="?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9]">a-zA-Z0-9</a>?.)+[a-zA-Z]{2,}$</p><p>入参限制：长度范围在1-128</p>
	Host *string `json:"Host,omitnil,omitempty" name:"Host"`
}

type ModifyForwardingPolicyRequest struct {
	*tchttp.BaseRequest
	
	// <p>全球加速实例ID。</p>
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`

	// <p>监听器ID。</p>
	ListenerId *string `json:"ListenerId,omitnil,omitempty" name:"ListenerId"`

	// <p>策略ID。</p>
	ForwardingPolicyId *string `json:"ForwardingPolicyId,omitnil,omitempty" name:"ForwardingPolicyId"`

	// <p>域名。</p><p>参数格式：必须满足正则表达式：^(?:*.)?(<a href="?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9]">a-zA-Z0-9</a>?.)+[a-zA-Z]{2,}$</p><p>入参限制：长度范围在1-128</p>
	Host *string `json:"Host,omitnil,omitempty" name:"Host"`
}

func (r *ModifyForwardingPolicyRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyForwardingPolicyRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GlobalAcceleratorId")
	delete(f, "ListenerId")
	delete(f, "ForwardingPolicyId")
	delete(f, "Host")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyForwardingPolicyRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyForwardingPolicyResponseParams struct {
	// <p>异步任务ID。</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyForwardingPolicyResponse struct {
	*tchttp.BaseResponse
	Response *ModifyForwardingPolicyResponseParams `json:"Response"`
}

func (r *ModifyForwardingPolicyResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyForwardingPolicyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyForwardingRuleRequestParams struct {
	// <p>全球加速实例ID。</p>
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`

	// <p>监听器ID。</p>
	ListenerId *string `json:"ListenerId,omitnil,omitempty" name:"ListenerId"`

	// <p>策略ID。</p>
	ForwardingPolicyId *string `json:"ForwardingPolicyId,omitnil,omitempty" name:"ForwardingPolicyId"`

	// <p>七层转发规则ID。</p>
	ForwardingRuleId *string `json:"ForwardingRuleId,omitnil,omitempty" name:"ForwardingRuleId"`

	// <p>七层转发规则条件信息。</p><p>入参限制：数组长度不能超过1。</p>
	RuleConditions []*RuleCondition `json:"RuleConditions,omitnil,omitempty" name:"RuleConditions"`

	// <p>七层转发规则行为信息。</p><p>入参限制：数组长度不能超过1。</p>
	RuleActions []*RuleAction `json:"RuleActions,omitnil,omitempty" name:"RuleActions"`

	// <p>回源Header信息。</p><p>入参限制：数组长度在1-5。</p>
	OriginHeaders []*OriginHeader `json:"OriginHeaders,omitnil,omitempty" name:"OriginHeaders"`

	// <p>是否开启回源sni。</p>
	EnableOriginSni *bool `json:"EnableOriginSni,omitnil,omitempty" name:"EnableOriginSni"`

	// <p>回源sni。</p><p>入参限制：长度不能超过80。</p><p>当开启回源sni时，此字段必传。</p>
	OriginSni *string `json:"OriginSni,omitnil,omitempty" name:"OriginSni"`

	// <p>回源host。</p><p>入参限制：长度不能超过80。</p><p>当开启回源sni时，此字段必传。</p>
	OriginHost *string `json:"OriginHost,omitnil,omitempty" name:"OriginHost"`

	// <p>源站响应头</p><p>入参限制：数组长度不能超过5。</p>
	ResponseHeaders []*ResponseHeaders `json:"ResponseHeaders,omitnil,omitempty" name:"ResponseHeaders"`

	// <p>删除源站响应头</p><p>入参限制：数组长度不能超过5。</p>
	HideResponseHeaders []*HideResponseHeaders `json:"HideResponseHeaders,omitnil,omitempty" name:"HideResponseHeaders"`
}

type ModifyForwardingRuleRequest struct {
	*tchttp.BaseRequest
	
	// <p>全球加速实例ID。</p>
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`

	// <p>监听器ID。</p>
	ListenerId *string `json:"ListenerId,omitnil,omitempty" name:"ListenerId"`

	// <p>策略ID。</p>
	ForwardingPolicyId *string `json:"ForwardingPolicyId,omitnil,omitempty" name:"ForwardingPolicyId"`

	// <p>七层转发规则ID。</p>
	ForwardingRuleId *string `json:"ForwardingRuleId,omitnil,omitempty" name:"ForwardingRuleId"`

	// <p>七层转发规则条件信息。</p><p>入参限制：数组长度不能超过1。</p>
	RuleConditions []*RuleCondition `json:"RuleConditions,omitnil,omitempty" name:"RuleConditions"`

	// <p>七层转发规则行为信息。</p><p>入参限制：数组长度不能超过1。</p>
	RuleActions []*RuleAction `json:"RuleActions,omitnil,omitempty" name:"RuleActions"`

	// <p>回源Header信息。</p><p>入参限制：数组长度在1-5。</p>
	OriginHeaders []*OriginHeader `json:"OriginHeaders,omitnil,omitempty" name:"OriginHeaders"`

	// <p>是否开启回源sni。</p>
	EnableOriginSni *bool `json:"EnableOriginSni,omitnil,omitempty" name:"EnableOriginSni"`

	// <p>回源sni。</p><p>入参限制：长度不能超过80。</p><p>当开启回源sni时，此字段必传。</p>
	OriginSni *string `json:"OriginSni,omitnil,omitempty" name:"OriginSni"`

	// <p>回源host。</p><p>入参限制：长度不能超过80。</p><p>当开启回源sni时，此字段必传。</p>
	OriginHost *string `json:"OriginHost,omitnil,omitempty" name:"OriginHost"`

	// <p>源站响应头</p><p>入参限制：数组长度不能超过5。</p>
	ResponseHeaders []*ResponseHeaders `json:"ResponseHeaders,omitnil,omitempty" name:"ResponseHeaders"`

	// <p>删除源站响应头</p><p>入参限制：数组长度不能超过5。</p>
	HideResponseHeaders []*HideResponseHeaders `json:"HideResponseHeaders,omitnil,omitempty" name:"HideResponseHeaders"`
}

func (r *ModifyForwardingRuleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyForwardingRuleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GlobalAcceleratorId")
	delete(f, "ListenerId")
	delete(f, "ForwardingPolicyId")
	delete(f, "ForwardingRuleId")
	delete(f, "RuleConditions")
	delete(f, "RuleActions")
	delete(f, "OriginHeaders")
	delete(f, "EnableOriginSni")
	delete(f, "OriginSni")
	delete(f, "OriginHost")
	delete(f, "ResponseHeaders")
	delete(f, "HideResponseHeaders")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyForwardingRuleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyForwardingRuleResponseParams struct {
	// <p>异步任务ID。</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyForwardingRuleResponse struct {
	*tchttp.BaseResponse
	Response *ModifyForwardingRuleResponseParams `json:"Response"`
}

func (r *ModifyForwardingRuleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyForwardingRuleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyGlobalAcceleratorAccessLogRequestParams struct {
	// <p>日志唯一Id</p>
	LogPushTaskId *string `json:"LogPushTaskId,omitnil,omitempty" name:"LogPushTaskId"`

	// <p>GA实例唯一Id</p>
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`

	// <p>日志主题Id</p>
	CloudLogId *string `json:"CloudLogId,omitnil,omitempty" name:"CloudLogId"`

	// <p>日志集Id</p>
	CloudLogSetId *string `json:"CloudLogSetId,omitnil,omitempty" name:"CloudLogSetId"`

	// <p>用户可选日志监听字段</p><p>枚举值：</p><ul><li>session_time： 四层，会话持续时间</li><li>upstream_bytes_received： 四层、七层，从终端节点接收的字节数</li><li>upstream_bytes_sent： 四层、七层，发送给终端节点的字节数</li><li>request_method： 七层，GET/POST</li><li>scheme： 七层，http/https</li><li>request_uri： 七层，客户端原始请求的URI</li><li>uri： 七层，当前请求的URI</li><li>host： 七层，客户端访问域名（七层）</li><li>remote_user： 七层，基本认证时的用户名（未认证时为&quot;-&quot;）</li><li>http_user_agent： 七层，客户端浏览器标识</li><li>http_referer： 七层，请求来源URL（直接从地址栏访问时为&quot;-&quot;）</li><li>http_x_forwarded_for： 七层，记录客户端原始IP及经过的代理服务器IP链</li><li>content_type： 七层，content_type</li><li>body_bytes_sent： 七层，发送给客户端的http body大小，不包含header</li><li>request_time： 七层，从接收到客户端请求的第一个字节到发送完响应最后一个字节之间的总时间（单位：秒）</li><li>sent_http_content_type： 七层，响应内容类型</li><li>upstream_header_time： 七层，终端节点的响应头到达时间</li><li>upstream_response_length： 七层，终端节点返回的响应体长度</li><li>upstream_response_time： 七层，终端节点完整响应时间</li><li>upstream_status： 七层，终端节点返回的HTTP状态码</li></ul>
	FieldKeys []*string `json:"FieldKeys,omitnil,omitempty" name:"FieldKeys"`

	// <p>日志描述</p>
	FlowLogDescription *string `json:"FlowLogDescription,omitnil,omitempty" name:"FlowLogDescription"`
}

type ModifyGlobalAcceleratorAccessLogRequest struct {
	*tchttp.BaseRequest
	
	// <p>日志唯一Id</p>
	LogPushTaskId *string `json:"LogPushTaskId,omitnil,omitempty" name:"LogPushTaskId"`

	// <p>GA实例唯一Id</p>
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`

	// <p>日志主题Id</p>
	CloudLogId *string `json:"CloudLogId,omitnil,omitempty" name:"CloudLogId"`

	// <p>日志集Id</p>
	CloudLogSetId *string `json:"CloudLogSetId,omitnil,omitempty" name:"CloudLogSetId"`

	// <p>用户可选日志监听字段</p><p>枚举值：</p><ul><li>session_time： 四层，会话持续时间</li><li>upstream_bytes_received： 四层、七层，从终端节点接收的字节数</li><li>upstream_bytes_sent： 四层、七层，发送给终端节点的字节数</li><li>request_method： 七层，GET/POST</li><li>scheme： 七层，http/https</li><li>request_uri： 七层，客户端原始请求的URI</li><li>uri： 七层，当前请求的URI</li><li>host： 七层，客户端访问域名（七层）</li><li>remote_user： 七层，基本认证时的用户名（未认证时为&quot;-&quot;）</li><li>http_user_agent： 七层，客户端浏览器标识</li><li>http_referer： 七层，请求来源URL（直接从地址栏访问时为&quot;-&quot;）</li><li>http_x_forwarded_for： 七层，记录客户端原始IP及经过的代理服务器IP链</li><li>content_type： 七层，content_type</li><li>body_bytes_sent： 七层，发送给客户端的http body大小，不包含header</li><li>request_time： 七层，从接收到客户端请求的第一个字节到发送完响应最后一个字节之间的总时间（单位：秒）</li><li>sent_http_content_type： 七层，响应内容类型</li><li>upstream_header_time： 七层，终端节点的响应头到达时间</li><li>upstream_response_length： 七层，终端节点返回的响应体长度</li><li>upstream_response_time： 七层，终端节点完整响应时间</li><li>upstream_status： 七层，终端节点返回的HTTP状态码</li></ul>
	FieldKeys []*string `json:"FieldKeys,omitnil,omitempty" name:"FieldKeys"`

	// <p>日志描述</p>
	FlowLogDescription *string `json:"FlowLogDescription,omitnil,omitempty" name:"FlowLogDescription"`
}

func (r *ModifyGlobalAcceleratorAccessLogRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyGlobalAcceleratorAccessLogRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "LogPushTaskId")
	delete(f, "GlobalAcceleratorId")
	delete(f, "CloudLogId")
	delete(f, "CloudLogSetId")
	delete(f, "FieldKeys")
	delete(f, "FlowLogDescription")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyGlobalAcceleratorAccessLogRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyGlobalAcceleratorAccessLogResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyGlobalAcceleratorAccessLogResponse struct {
	*tchttp.BaseResponse
	Response *ModifyGlobalAcceleratorAccessLogResponseParams `json:"Response"`
}

func (r *ModifyGlobalAcceleratorAccessLogResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyGlobalAcceleratorAccessLogResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyGlobalAcceleratorAclPolicyRequestParams struct {
	// <p>全球加速实例ID。</p>
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`

	// <p>访问控制策略ID。</p>
	GlobalAcceleratorAclPolicyId *string `json:"GlobalAcceleratorAclPolicyId,omitnil,omitempty" name:"GlobalAcceleratorAclPolicyId"`

	// <p>访问控制策略状态。</p><p>枚举值：</p><ul><li>OPEN： 打开。</li><li>CLOSE： 关闭。</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`
}

type ModifyGlobalAcceleratorAclPolicyRequest struct {
	*tchttp.BaseRequest
	
	// <p>全球加速实例ID。</p>
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`

	// <p>访问控制策略ID。</p>
	GlobalAcceleratorAclPolicyId *string `json:"GlobalAcceleratorAclPolicyId,omitnil,omitempty" name:"GlobalAcceleratorAclPolicyId"`

	// <p>访问控制策略状态。</p><p>枚举值：</p><ul><li>OPEN： 打开。</li><li>CLOSE： 关闭。</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`
}

func (r *ModifyGlobalAcceleratorAclPolicyRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyGlobalAcceleratorAclPolicyRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GlobalAcceleratorId")
	delete(f, "GlobalAcceleratorAclPolicyId")
	delete(f, "Status")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyGlobalAcceleratorAclPolicyRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyGlobalAcceleratorAclPolicyResponseParams struct {
	// <p>异步任务ID。</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyGlobalAcceleratorAclPolicyResponse struct {
	*tchttp.BaseResponse
	Response *ModifyGlobalAcceleratorAclPolicyResponseParams `json:"Response"`
}

func (r *ModifyGlobalAcceleratorAclPolicyResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyGlobalAcceleratorAclPolicyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyGlobalAcceleratorAclRuleRequestParams struct {
	// <p>全球加速实例ID。</p>
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`

	// <p>安全策略ID</p>
	GlobalAcceleratorAclPolicyId *string `json:"GlobalAcceleratorAclPolicyId,omitnil,omitempty" name:"GlobalAcceleratorAclPolicyId"`

	// <p>Acl规则ID。</p>
	GlobalAcceleratorAclRuleId *string `json:"GlobalAcceleratorAclRuleId,omitnil,omitempty" name:"GlobalAcceleratorAclRuleId"`

	// <p>协议。</p><p>入参限制：支持选择&#39;TCP&#39;, &#39;UDP&#39;。</p>
	Protocol *string `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// <p>端口。</p>
	Port *string `json:"Port,omitnil,omitempty" name:"Port"`

	// <p>网段。</p>
	SourceCidrBlock *string `json:"SourceCidrBlock,omitnil,omitempty" name:"SourceCidrBlock"`

	// <p>动作。</p><p>入参限制：支持选择&#39;ACCEPT&#39;, &#39;DROP&#39;。</p><p>枚举值：</p><ul><li>ACCEPT： 允许。</li><li>DROP： 拒绝。</li></ul>
	Policy *string `json:"Policy,omitnil,omitempty" name:"Policy"`

	// <p>描述信息，最大长度不能超过100个字节。</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`
}

type ModifyGlobalAcceleratorAclRuleRequest struct {
	*tchttp.BaseRequest
	
	// <p>全球加速实例ID。</p>
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`

	// <p>安全策略ID</p>
	GlobalAcceleratorAclPolicyId *string `json:"GlobalAcceleratorAclPolicyId,omitnil,omitempty" name:"GlobalAcceleratorAclPolicyId"`

	// <p>Acl规则ID。</p>
	GlobalAcceleratorAclRuleId *string `json:"GlobalAcceleratorAclRuleId,omitnil,omitempty" name:"GlobalAcceleratorAclRuleId"`

	// <p>协议。</p><p>入参限制：支持选择&#39;TCP&#39;, &#39;UDP&#39;。</p>
	Protocol *string `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// <p>端口。</p>
	Port *string `json:"Port,omitnil,omitempty" name:"Port"`

	// <p>网段。</p>
	SourceCidrBlock *string `json:"SourceCidrBlock,omitnil,omitempty" name:"SourceCidrBlock"`

	// <p>动作。</p><p>入参限制：支持选择&#39;ACCEPT&#39;, &#39;DROP&#39;。</p><p>枚举值：</p><ul><li>ACCEPT： 允许。</li><li>DROP： 拒绝。</li></ul>
	Policy *string `json:"Policy,omitnil,omitempty" name:"Policy"`

	// <p>描述信息，最大长度不能超过100个字节。</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`
}

func (r *ModifyGlobalAcceleratorAclRuleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyGlobalAcceleratorAclRuleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GlobalAcceleratorId")
	delete(f, "GlobalAcceleratorAclPolicyId")
	delete(f, "GlobalAcceleratorAclRuleId")
	delete(f, "Protocol")
	delete(f, "Port")
	delete(f, "SourceCidrBlock")
	delete(f, "Policy")
	delete(f, "Description")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyGlobalAcceleratorAclRuleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyGlobalAcceleratorAclRuleResponseParams struct {
	// <p>异步任务ID。</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyGlobalAcceleratorAclRuleResponse struct {
	*tchttp.BaseResponse
	Response *ModifyGlobalAcceleratorAclRuleResponseParams `json:"Response"`
}

func (r *ModifyGlobalAcceleratorAclRuleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyGlobalAcceleratorAclRuleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyGlobalAcceleratorRequestParams struct {
	// <p>全球加速实例ID。</p>
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`

	// <p>名称。</p><p>参数格式：以字母或中文开头，长度 2–128 个字符，支持字母、数字、中文、. - _</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>描述信息。</p><p>参数格式：最大长度不超过100 个字符。</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>跨境类型。</p><p>枚举值：</p><ul><li>HighQuality： 精品跨境。</li><li>Unicom： 联通跨境。</li></ul>
	CrossBorderType *string `json:"CrossBorderType,omitnil,omitempty" name:"CrossBorderType"`

	// <p>代表是否填写跨境服务承诺书。</p><p>当CrossBorderType传入时，此字段必须填ture，代表填写跨境承诺书。</p>
	CrossBorderPromiseFlag *bool `json:"CrossBorderPromiseFlag,omitnil,omitempty" name:"CrossBorderPromiseFlag"`
}

type ModifyGlobalAcceleratorRequest struct {
	*tchttp.BaseRequest
	
	// <p>全球加速实例ID。</p>
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`

	// <p>名称。</p><p>参数格式：以字母或中文开头，长度 2–128 个字符，支持字母、数字、中文、. - _</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>描述信息。</p><p>参数格式：最大长度不超过100 个字符。</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>跨境类型。</p><p>枚举值：</p><ul><li>HighQuality： 精品跨境。</li><li>Unicom： 联通跨境。</li></ul>
	CrossBorderType *string `json:"CrossBorderType,omitnil,omitempty" name:"CrossBorderType"`

	// <p>代表是否填写跨境服务承诺书。</p><p>当CrossBorderType传入时，此字段必须填ture，代表填写跨境承诺书。</p>
	CrossBorderPromiseFlag *bool `json:"CrossBorderPromiseFlag,omitnil,omitempty" name:"CrossBorderPromiseFlag"`
}

func (r *ModifyGlobalAcceleratorRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyGlobalAcceleratorRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GlobalAcceleratorId")
	delete(f, "Name")
	delete(f, "Description")
	delete(f, "CrossBorderType")
	delete(f, "CrossBorderPromiseFlag")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyGlobalAcceleratorRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyGlobalAcceleratorResponseParams struct {
	// <p>异步任务ID。</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyGlobalAcceleratorResponse struct {
	*tchttp.BaseResponse
	Response *ModifyGlobalAcceleratorResponseParams `json:"Response"`
}

func (r *ModifyGlobalAcceleratorResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyGlobalAcceleratorResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyListenerRequestParams struct {
	// <p>全球加速实例ID。</p>
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`

	// <p>监听器ID。</p>
	ListenerId *string `json:"ListenerId,omitnil,omitempty" name:"ListenerId"`

	// <p>名称。</p><p>参数格式：以字母或中文开头，长度 2–128 个字符，支持字母、数字、中文、. - _</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>描述信息，最大长度不能超过100个字节。</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>连接空闲等待时间。</p><p>1、HTTP/HTTPS监听器，支持范围为1-60；2、TCP监听器，支持范围为10-900；3、UDP监听器，支持范围为10-20；</p>
	IdleTimeout *uint64 `json:"IdleTimeout,omitnil,omitempty" name:"IdleTimeout"`

	// <p>是否开启会话保持。</p><p>枚举值：</p><ul><li>Open： 打开。</li><li>Close： 关闭。</li></ul>
	ClientAffinity *string `json:"ClientAffinity,omitnil,omitempty" name:"ClientAffinity"`

	// <p>会话保持时间。</p><p>取值范围：[60, 3600]</p>
	ClientAffinityTime *uint64 `json:"ClientAffinityTime,omitnil,omitempty" name:"ClientAffinityTime"`

	// <p>请求超时时间。</p><p>取值范围：[1, 180]</p><p>HTTPS监听器才支持此参数修改。</p>
	RequestTimeout *uint64 `json:"RequestTimeout,omitnil,omitempty" name:"RequestTimeout"`

	// <p>是否打开七层获取源IP方式。</p><p>HTTPS/HTTP监听器才支持此参数修改。</p>
	XForwardedForRealIp *bool `json:"XForwardedForRealIp,omitnil,omitempty" name:"XForwardedForRealIp"`

	// <p>解析方式。</p><p>枚举值：</p><ul><li>UNIDIRECTIONAL： 双向。</li><li>MUTUAL： 单向。</li></ul><p>HTTPS/HTTP监听器才支持修改此参数。</p>
	CertificationType *string `json:"CertificationType,omitnil,omitempty" name:"CertificationType"`

	// <p>加密算法套件。</p><p>入参限制：支持选择tls_policy_1.0-2&#39;, &#39;tls_policy_1.1-2&#39;, &#39;tls_policy_1.2&#39;, &#39;tls_policy_1.2_strict&#39;, &#39;tls_policy_1.2_strict-1.3&#39;。</p><p>HTTPS监听器才支持此参数修改。</p>
	CipherPolicyId *string `json:"CipherPolicyId,omitnil,omitempty" name:"CipherPolicyId"`

	// <p>服务器证书。</p><p>入参限制：当前仅支持传入一本证书；如果要使用多本证书，使用证书接口CreateListenerAdditionalCert来加其他证书。</p><p>HTTPS监听器才支持此参数修改。</p>
	ServerCertificates []*string `json:"ServerCertificates,omitnil,omitempty" name:"ServerCertificates"`

	// <p>客户端证书。</p><p>入参限制：1、当前仅支持传入一本证书；如果要使用多本证书，使用证书接口CreateListenerAdditionalCert来加其他证书。2、证书必须为CA证书。</p><p>HTTPS监听器才支持此参数修改，并且开启双向认证。</p>
	ClientCaCertificates []*string `json:"ClientCaCertificates,omitnil,omitempty" name:"ClientCaCertificates"`

	// <p>获取源IP方式。</p><p>入参限制：支持选择&#39;ProxyProtocol&#39;, &#39;Close&#39;, &#39;ProxyProtocolV2&#39;, &#39;TOA&#39;。</p><p>TCP监听器才支持此参数修改。</p>
	GetRealIpType *string `json:"GetRealIpType,omitnil,omitempty" name:"GetRealIpType"`

	// <p>HTTPS监听器支持选择版本</p><p>枚举值：</p><ul><li>HTTP/1.1： 版本HTTP/1.1</li><li>HTTP/2： 版本HTTP/2</li></ul><p>当前还支持修改。</p>
	HttpVersion *string `json:"HttpVersion,omitnil,omitempty" name:"HttpVersion"`
}

type ModifyListenerRequest struct {
	*tchttp.BaseRequest
	
	// <p>全球加速实例ID。</p>
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`

	// <p>监听器ID。</p>
	ListenerId *string `json:"ListenerId,omitnil,omitempty" name:"ListenerId"`

	// <p>名称。</p><p>参数格式：以字母或中文开头，长度 2–128 个字符，支持字母、数字、中文、. - _</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>描述信息，最大长度不能超过100个字节。</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>连接空闲等待时间。</p><p>1、HTTP/HTTPS监听器，支持范围为1-60；2、TCP监听器，支持范围为10-900；3、UDP监听器，支持范围为10-20；</p>
	IdleTimeout *uint64 `json:"IdleTimeout,omitnil,omitempty" name:"IdleTimeout"`

	// <p>是否开启会话保持。</p><p>枚举值：</p><ul><li>Open： 打开。</li><li>Close： 关闭。</li></ul>
	ClientAffinity *string `json:"ClientAffinity,omitnil,omitempty" name:"ClientAffinity"`

	// <p>会话保持时间。</p><p>取值范围：[60, 3600]</p>
	ClientAffinityTime *uint64 `json:"ClientAffinityTime,omitnil,omitempty" name:"ClientAffinityTime"`

	// <p>请求超时时间。</p><p>取值范围：[1, 180]</p><p>HTTPS监听器才支持此参数修改。</p>
	RequestTimeout *uint64 `json:"RequestTimeout,omitnil,omitempty" name:"RequestTimeout"`

	// <p>是否打开七层获取源IP方式。</p><p>HTTPS/HTTP监听器才支持此参数修改。</p>
	XForwardedForRealIp *bool `json:"XForwardedForRealIp,omitnil,omitempty" name:"XForwardedForRealIp"`

	// <p>解析方式。</p><p>枚举值：</p><ul><li>UNIDIRECTIONAL： 双向。</li><li>MUTUAL： 单向。</li></ul><p>HTTPS/HTTP监听器才支持修改此参数。</p>
	CertificationType *string `json:"CertificationType,omitnil,omitempty" name:"CertificationType"`

	// <p>加密算法套件。</p><p>入参限制：支持选择tls_policy_1.0-2&#39;, &#39;tls_policy_1.1-2&#39;, &#39;tls_policy_1.2&#39;, &#39;tls_policy_1.2_strict&#39;, &#39;tls_policy_1.2_strict-1.3&#39;。</p><p>HTTPS监听器才支持此参数修改。</p>
	CipherPolicyId *string `json:"CipherPolicyId,omitnil,omitempty" name:"CipherPolicyId"`

	// <p>服务器证书。</p><p>入参限制：当前仅支持传入一本证书；如果要使用多本证书，使用证书接口CreateListenerAdditionalCert来加其他证书。</p><p>HTTPS监听器才支持此参数修改。</p>
	ServerCertificates []*string `json:"ServerCertificates,omitnil,omitempty" name:"ServerCertificates"`

	// <p>客户端证书。</p><p>入参限制：1、当前仅支持传入一本证书；如果要使用多本证书，使用证书接口CreateListenerAdditionalCert来加其他证书。2、证书必须为CA证书。</p><p>HTTPS监听器才支持此参数修改，并且开启双向认证。</p>
	ClientCaCertificates []*string `json:"ClientCaCertificates,omitnil,omitempty" name:"ClientCaCertificates"`

	// <p>获取源IP方式。</p><p>入参限制：支持选择&#39;ProxyProtocol&#39;, &#39;Close&#39;, &#39;ProxyProtocolV2&#39;, &#39;TOA&#39;。</p><p>TCP监听器才支持此参数修改。</p>
	GetRealIpType *string `json:"GetRealIpType,omitnil,omitempty" name:"GetRealIpType"`

	// <p>HTTPS监听器支持选择版本</p><p>枚举值：</p><ul><li>HTTP/1.1： 版本HTTP/1.1</li><li>HTTP/2： 版本HTTP/2</li></ul><p>当前还支持修改。</p>
	HttpVersion *string `json:"HttpVersion,omitnil,omitempty" name:"HttpVersion"`
}

func (r *ModifyListenerRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyListenerRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GlobalAcceleratorId")
	delete(f, "ListenerId")
	delete(f, "Name")
	delete(f, "Description")
	delete(f, "IdleTimeout")
	delete(f, "ClientAffinity")
	delete(f, "ClientAffinityTime")
	delete(f, "RequestTimeout")
	delete(f, "XForwardedForRealIp")
	delete(f, "CertificationType")
	delete(f, "CipherPolicyId")
	delete(f, "ServerCertificates")
	delete(f, "ClientCaCertificates")
	delete(f, "GetRealIpType")
	delete(f, "HttpVersion")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyListenerRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyListenerResponseParams struct {
	// <p>任务ID。</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyListenerResponse struct {
	*tchttp.BaseResponse
	Response *ModifyListenerResponseParams `json:"Response"`
}

func (r *ModifyListenerResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyListenerResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type OriginHeader struct {
	// <p>键。</p><p>参数格式：1、字符串只包含可打印的ASCII字符 2、不能包含这些字符()&lt;&gt;@,;:\&quot;/[ ]?={ }</p><p>入参限制：长度在1-40。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// <p>值。</p><p>入参限制：长度不能超过128</p><p>如果字符串包含$，那仅能配置&#39;$remote_addr&#39;, &#39;$remote_port&#39;，否则不支持。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

type PortOverride struct {
	// 监听端口。
	// 注意：此字段可能返回 null，表示取不到有效值。
	ListenerPort *uint64 `json:"ListenerPort,omitnil,omitempty" name:"ListenerPort"`

	// 映射端口。
	// 注意：此字段可能返回 null，表示取不到有效值。
	EndpointPort *uint64 `json:"EndpointPort,omitnil,omitempty" name:"EndpointPort"`
}

type PortRanges struct {
	// 起始端口。
	// 注意：此字段可能返回 null，表示取不到有效值。
	FromPort *uint64 `json:"FromPort,omitnil,omitempty" name:"FromPort"`

	// 终点端口。
	// 注意：此字段可能返回 null，表示取不到有效值。
	ToPort *uint64 `json:"ToPort,omitnil,omitempty" name:"ToPort"`
}

// Predefined struct for user
type ReplaceListenerAdditionalCertRequestParams struct {
	// 全球加速实例ID。
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`

	// 监听器ID。
	ListenerId *string `json:"ListenerId,omitnil,omitempty" name:"ListenerId"`

	// 证书ID。
	AdditionalCertificate *string `json:"AdditionalCertificate,omitnil,omitempty" name:"AdditionalCertificate"`

	// 旧的证书ID。
	OldCertificate *string `json:"OldCertificate,omitnil,omitempty" name:"OldCertificate"`
}

type ReplaceListenerAdditionalCertRequest struct {
	*tchttp.BaseRequest
	
	// 全球加速实例ID。
	GlobalAcceleratorId *string `json:"GlobalAcceleratorId,omitnil,omitempty" name:"GlobalAcceleratorId"`

	// 监听器ID。
	ListenerId *string `json:"ListenerId,omitnil,omitempty" name:"ListenerId"`

	// 证书ID。
	AdditionalCertificate *string `json:"AdditionalCertificate,omitnil,omitempty" name:"AdditionalCertificate"`

	// 旧的证书ID。
	OldCertificate *string `json:"OldCertificate,omitnil,omitempty" name:"OldCertificate"`
}

func (r *ReplaceListenerAdditionalCertRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ReplaceListenerAdditionalCertRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GlobalAcceleratorId")
	delete(f, "ListenerId")
	delete(f, "AdditionalCertificate")
	delete(f, "OldCertificate")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ReplaceListenerAdditionalCertRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ReplaceListenerAdditionalCertResponseParams struct {
	// 任务ID。
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ReplaceListenerAdditionalCertResponse struct {
	*tchttp.BaseResponse
	Response *ReplaceListenerAdditionalCertResponseParams `json:"Response"`
}

func (r *ReplaceListenerAdditionalCertResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ReplaceListenerAdditionalCertResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ResponseHeaders struct {
	// <p>key</p><p>参数格式：1、字符串只包含可打印的ASCII字符 2、不能包含这些字符()&lt;&gt;@,;:\&quot;/[ ]?={ }</p><p>入参限制：长度在1-40。</p>
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// <p>value</p><p>入参限制：长度不能超过128</p><p>如果字符串包含$，那仅能配置&#39;$remote_addr&#39;, &#39;$remote_port&#39;，否则不支持。</p>
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

type RuleAction struct {
	// <p>七层转发规则行为类型</p><p>枚举值：</p><ul><li>ForwardGroup： 转发策略为转发至终端节点组。</li><li>Drop： 转发策略为丢弃。</li></ul>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RuleActionType *string `json:"RuleActionType,omitnil,omitempty" name:"RuleActionType"`

	// <p>七层转发规则行为值</p><p>当RuleActionType是Drop时，此字段不用传；当RuleActionType是ForwardGroup时，此字段必传，需要填写的是自定义终端节点组ID， 不支持配置默认终端节点组。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RuleActionValue *string `json:"RuleActionValue,omitnil,omitempty" name:"RuleActionValue"`
}

type RuleCondition struct {
	// <p>七层转发规则条件类型</p><p>枚举值：</p><ul><li>Path： Path</li></ul>
	RuleConditionType *string `json:"RuleConditionType,omitnil,omitempty" name:"RuleConditionType"`

	// <p>七层转发规则条件值</p><p>参数格式：当 PathMatchType 为 LEGACY 时，只允许大小写字母、数字及 $ - _ . + / &amp; ~ @ : 单引号；当 PathMatchType 为 REGEX 或 REGEX_IGNORE_CASE 时，为 PCRE 兼容的正则表达式（不带 ~ 前缀），只允许大小写字母、数字及 . - _ / = ? ~ ^ * $ : ( ) [ ] + | ! &amp; 单引号 @ 反斜杠；</p><p>入参限制：数组长度不能超过1</p>
	RuleConditionValue []*string `json:"RuleConditionValue,omitnil,omitempty" name:"RuleConditionValue"`

	// <p>七层转发规则路径匹配类型</p><p>枚举值：</p><ul><li>LEGACY： 精确匹配</li><li>REGEX： 正则匹配（区分大小写）</li><li>REGEX_IGNORE_CASE： 正则匹配（不区分大小写）</li></ul><p>默认值：LEGACY</p>
	PathMatchType *string `json:"PathMatchType,omitnil,omitempty" name:"PathMatchType"`
}

type Tag struct {
	// 标签键
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 标签值
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}