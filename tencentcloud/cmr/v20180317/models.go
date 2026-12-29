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

package v20180317

import (
    tcerr "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/errors"
    tchttp "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/http"
    "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/json"
)

type CreditUsage struct {
	// <p>Budget刷新周期。</p><p>枚举值：</p><ul><li>1d：按天刷新</li><li>7d：按周刷新</li><li>30d：按月刷新</li></ul><p>仅在 CreditUsageSet 数组元素中返回。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BudgetDuration *string `json:"BudgetDuration,omitnil,omitempty" name:"BudgetDuration"`

	// <p>下次刷新时间。</p><p>用户组关联Budget且Budget设置重置周期时返回；未关联Budget或未设置重置周期时为空。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BudgetResetAt *string `json:"BudgetResetAt,omitnil,omitempty" name:"BudgetResetAt"`

	// <p>Credit上限。</p><p>用户组关联Budget且Budget设置最大预算时返回；未设置最大预算时为空。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Limit *float64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>用户组已使用的Credit数量。</p>
	Used *float64 `json:"Used,omitnil,omitempty" name:"Used"`
}

// Predefined struct for user
type DescribeKeysRequestParams struct {
	// <p>模型路由实例ID</p>
	ModelRouterId *string `json:"ModelRouterId,omitnil,omitempty" name:"ModelRouterId"`

	// <p>过滤列表</p><p>支持：KeyName、BudgetId、tag-key、tag:&lt;tag-key&gt;。</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>API Key的ID列表</p>
	KeyIds []*string `json:"KeyIds,omitnil,omitempty" name:"KeyIds"`

	// <p>本次查询限制的数量</p><p>取值范围：[1, 100]</p><p>默认值：20</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>本次查询偏移量</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`
}

type DescribeKeysRequest struct {
	*tchttp.BaseRequest
	
	// <p>模型路由实例ID</p>
	ModelRouterId *string `json:"ModelRouterId,omitnil,omitempty" name:"ModelRouterId"`

	// <p>过滤列表</p><p>支持：KeyName、BudgetId、tag-key、tag:&lt;tag-key&gt;。</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>API Key的ID列表</p>
	KeyIds []*string `json:"KeyIds,omitnil,omitempty" name:"KeyIds"`

	// <p>本次查询限制的数量</p><p>取值范围：[1, 100]</p><p>默认值：20</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>本次查询偏移量</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`
}

func (r *DescribeKeysRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeKeysRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ModelRouterId")
	delete(f, "Filters")
	delete(f, "KeyIds")
	delete(f, "Limit")
	delete(f, "Offset")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeKeysRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeKeysResponseParams struct {
	// <p>API Key列表</p>
	Keys []*KeyInfo `json:"Keys,omitnil,omitempty" name:"Keys"`

	// <p>符合条件的总数</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeKeysResponse struct {
	*tchttp.BaseResponse
	Response *DescribeKeysResponseParams `json:"Response"`
}

func (r *DescribeKeysResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeKeysResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type Filter struct {
	// <p>过滤器的名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>过滤器的值数组</p>
	Values []*string `json:"Values,omitnil,omitempty" name:"Values"`
}

type KeyInfo struct {
	// <p>是否禁用Key</p>
	Blocked *bool `json:"Blocked,omitnil,omitempty" name:"Blocked"`

	// <p>Key关联的Budget ID。</p><p>未关联Budget时返回空字符串。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BudgetId *string `json:"BudgetId,omitnil,omitempty" name:"BudgetId"`

	// <p>Key关联的Budget名称。</p><p>未关联Budget时返回空字符串。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BudgetName *string `json:"BudgetName,omitnil,omitempty" name:"BudgetName"`

	// <p>创建时间</p>
	CreatedTime *string `json:"CreatedTime,omitnil,omitempty" name:"CreatedTime"`

	// <p>Key按Budget刷新周期划分的Credit使用情况。</p><p>当关联Budget配置多个刷新周期时，按1d、7d、30d顺序返回各周期用量；未关联Budget时返回空数组。</p>
	CreditUsageSet []*CreditUsage `json:"CreditUsageSet,omitnil,omitempty" name:"CreditUsageSet"`

	// <p>Key的值</p>
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// <p>Key的ID</p>
	KeyId *string `json:"KeyId,omitnil,omitempty" name:"KeyId"`

	// <p>Key名称</p>
	KeyName *string `json:"KeyName,omitnil,omitempty" name:"KeyName"`

	// <p>修改时间</p>
	ModifiedTime *string `json:"ModifiedTime,omitnil,omitempty" name:"ModifiedTime"`

	// <p>限速信息</p>
	RateLimitConfig *RateLimitConfigForKey `json:"RateLimitConfig,omitnil,omitempty" name:"RateLimitConfig"`

	// <p>Key状态</p><p>枚举值：</p><ul><li>Active： 正常</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>标签</p>
	Tags []*TagInfo `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>所属的用户组ID</p>
	UserGroupId *string `json:"UserGroupId,omitnil,omitempty" name:"UserGroupId"`

	// <p>所属的用户组名称</p>
	UserGroupName *string `json:"UserGroupName,omitnil,omitempty" name:"UserGroupName"`
}

type RateLimitConfigForKey struct {
	// <p>最大并发请求数量</p><p>单位：次</p>
	MaxParallelRequest *uint64 `json:"MaxParallelRequest,omitnil,omitempty" name:"MaxParallelRequest"`

	// <p>每分钟限制的请求数量</p><p>单位：次/分钟</p>
	RPM *uint64 `json:"RPM,omitnil,omitempty" name:"RPM"`

	// <p>每分钟限制的Token数量</p><p>单位：个/分钟</p>
	TPM *uint64 `json:"TPM,omitnil,omitempty" name:"TPM"`
}

type TagInfo struct {
	// 标签的键
	TagKey *string `json:"TagKey,omitnil,omitempty" name:"TagKey"`

	// 标签的值
	TagValue *string `json:"TagValue,omitnil,omitempty" name:"TagValue"`
}