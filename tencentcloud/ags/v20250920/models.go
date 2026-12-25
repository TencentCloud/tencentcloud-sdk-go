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

package v20250920

import (
    tcerr "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/errors"
    tchttp "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/http"
    "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/json"
)

type APIKeyInfo struct {
	// <p>API密钥名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>API密钥ID</p>
	KeyId *string `json:"KeyId,omitnil,omitempty" name:"KeyId"`

	// <p>密钥状态。可以为API_KEY_STATUS_ACTIVE，或API_KEY_STATUS_INACTIVE</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>隐藏部分字符的API密钥，方便用户辨认</p>
	MaskedKey *string `json:"MaskedKey,omitnil,omitempty" name:"MaskedKey"`

	// <p>API密钥创建时间</p>
	CreatedAt *string `json:"CreatedAt,omitnil,omitempty" name:"CreatedAt"`

	// <p>API密钥最后使用时间</p><p>参数格式：遵循RFC3339规范的UTC时间格式，例如2025-09-12T09:05:00Z</p><p>密钥从未使用过时不返回该字段；使用时间异步聚合更新，存在分钟级延迟。</p>
	LastUsedAt *string `json:"LastUsedAt,omitnil,omitempty" name:"LastUsedAt"`
}

type AccountQuotaOverview struct {
	// <p>主账号各资源维度的配额上限</p>
	Quota *QuotaResourceInfo `json:"Quota,omitnil,omitempty" name:"Quota"`

	// <p>主账号各资源维度的当前用量</p>
	Usage *QuotaResourceInfo `json:"Usage,omitnil,omitempty" name:"Usage"`
}

// Predefined struct for user
type AcquireDeploymentTokenRequestParams struct {
	// <p>目标 ACTIVE Deployment 的稳定 ID。</p>
	DeploymentId *string `json:"DeploymentId,omitnil,omitempty" name:"DeploymentId"`
}

type AcquireDeploymentTokenRequest struct {
	*tchttp.BaseRequest
	
	// <p>目标 ACTIVE Deployment 的稳定 ID。</p>
	DeploymentId *string `json:"DeploymentId,omitnil,omitempty" name:"DeploymentId"`
}

func (r *AcquireDeploymentTokenRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AcquireDeploymentTokenRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DeploymentId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "AcquireDeploymentTokenRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AcquireDeploymentTokenResponseParams struct {
	// <p>只用于目标 Deployment 数据面入口的短期 bearer Token，格式为 dpt_ 加非空、无 padding 的 Base64URL opaque 后缀。</p>
	Token *string `json:"Token,omitnil,omitempty" name:"Token"`

	// <p>Token 的绝对过期时间，UTC、秒精度 RFC3339 格式。</p>
	ExpiresAt *string `json:"ExpiresAt,omitnil,omitempty" name:"ExpiresAt"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type AcquireDeploymentTokenResponse struct {
	*tchttp.BaseResponse
	Response *AcquireDeploymentTokenResponseParams `json:"Response"`
}

func (r *AcquireDeploymentTokenResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AcquireDeploymentTokenResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AcquireSandboxInstanceTokenRequestParams struct {
	// <p>沙箱实例ID，生成的访问Token将仅可用于访问此沙箱实例</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

type AcquireSandboxInstanceTokenRequest struct {
	*tchttp.BaseRequest
	
	// <p>沙箱实例ID，生成的访问Token将仅可用于访问此沙箱实例</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

func (r *AcquireSandboxInstanceTokenRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AcquireSandboxInstanceTokenRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "AcquireSandboxInstanceTokenRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AcquireSandboxInstanceTokenResponseParams struct {
	// <p>访问Token</p>
	Token *string `json:"Token,omitnil,omitempty" name:"Token"`

	// <p>过期时间</p>
	ExpiresAt *string `json:"ExpiresAt,omitnil,omitempty" name:"ExpiresAt"`

	// <p>除管控面envd端口(49983)以外端口的访问Token</p>
	TrafficToken *string `json:"TrafficToken,omitnil,omitempty" name:"TrafficToken"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type AcquireSandboxInstanceTokenResponse struct {
	*tchttp.BaseResponse
	Response *AcquireSandboxInstanceTokenResponseParams `json:"Response"`
}

func (r *AcquireSandboxInstanceTokenResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AcquireSandboxInstanceTokenResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type AffinityConfiguration struct {
	// <p>Affinity 模式。</p><p>枚举值：</p><ul><li>BEST_EFFORT：优先复用原 Instance，不可用时允许改选。</li><li>STRICT：只复用原 Instance，不可用时失败且不改选。</li><li>EXCLUSIVE：一个 Affinity ID 独占一个 Instance，不能迁移。</li></ul><p>缺失或空字符串表示关闭 Affinity。</p>
	Mode *string `json:"Mode,omitnil,omitempty" name:"Mode"`

	// <p>请求和响应使用的 Affinity Header 名称。必须符合 HTTP field-name token 语法，长度为 1..128 个 ASCII 字节，且不能使用平台保留 Header。</p>
	HeaderName *string `json:"HeaderName,omitnil,omitempty" name:"HeaderName"`
}

type AgentBucketStorageSource struct {
	// <p>用于传入 AgentBucket 的 LibraryID</p>
	LibraryId *string `json:"LibraryId,omitnil,omitempty" name:"LibraryId"`

	// <p>用于传入 AgentBucket 的 spaceId</p>
	SpaceId *string `json:"SpaceId,omitnil,omitempty" name:"SpaceId"`

	// <p>用于传入 AgentBucket 的 AccessDomain</p>
	AccessDomain *string `json:"AccessDomain,omitnil,omitempty" name:"AccessDomain"`
}

type AgentCbsSource struct {
	// <p>AgentCbs 数据盘容量</p>
	Capacity *string `json:"Capacity,omitnil,omitempty" name:"Capacity"`
}

type AgentCbsSpec struct {
	// <p>AgentCBS 数据盘容量。</p><p>参数格式：无前导零的正整数加 Gi 后缀。</p><p>入参限制：容量须符合支持的容量档位；新建模板时不得超过账号在当前地域的生效上限。</p>
	Capacity *string `json:"Capacity,omitnil,omitempty" name:"Capacity"`
}

// Predefined struct for user
type AppendEventRequestParams struct {
	// <p>会话所属空间 ID。</p>
	SpaceId *string `json:"SpaceId,omitnil,omitempty" name:"SpaceId"`

	// <p>用户 ID。可通过调用方业务系统接口获取。</p>
	UserId *string `json:"UserId,omitnil,omitempty" name:"UserId"`

	// <p>会话 ID。可通过 CreateSession 或 DescribeSessions 接口获取。</p>
	SessionId *string `json:"SessionId,omitnil,omitempty" name:"SessionId"`

	// <p>事件内容。</p>
	Event *EventInfo `json:"Event,omitnil,omitempty" name:"Event"`

	// <p>Agent ID。可选。</p>
	//
	// Deprecated: AgentId is deprecated.
	AgentId *string `json:"AgentId,omitnil,omitempty" name:"AgentId"`
}

type AppendEventRequest struct {
	*tchttp.BaseRequest
	
	// <p>会话所属空间 ID。</p>
	SpaceId *string `json:"SpaceId,omitnil,omitempty" name:"SpaceId"`

	// <p>用户 ID。可通过调用方业务系统接口获取。</p>
	UserId *string `json:"UserId,omitnil,omitempty" name:"UserId"`

	// <p>会话 ID。可通过 CreateSession 或 DescribeSessions 接口获取。</p>
	SessionId *string `json:"SessionId,omitnil,omitempty" name:"SessionId"`

	// <p>事件内容。</p>
	Event *EventInfo `json:"Event,omitnil,omitempty" name:"Event"`

	// <p>Agent ID。可选。</p>
	AgentId *string `json:"AgentId,omitnil,omitempty" name:"AgentId"`
}

func (r *AppendEventRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AppendEventRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "SpaceId")
	delete(f, "UserId")
	delete(f, "SessionId")
	delete(f, "Event")
	delete(f, "AgentId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "AppendEventRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AppendEventResponseParams struct {
	// <p>事件信息。</p>
	Event *EventInfo `json:"Event,omitnil,omitempty" name:"Event"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type AppendEventResponse struct {
	*tchttp.BaseResponse
	Response *AppendEventResponseParams `json:"Response"`
}

func (r *AppendEventResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AppendEventResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ApproveRegistryRecordRequestParams struct {
	// <p>父 Registry ID。</p>
	RegistryId *string `json:"RegistryId,omitnil,omitempty" name:"RegistryId"`

	// <p>Record ID。</p>
	RecordId *string `json:"RecordId,omitnil,omitempty" name:"RecordId"`

	// <p>Version ID。</p>
	VersionId *string `json:"VersionId,omitnil,omitempty" name:"VersionId"`

	// <p>动作留言；非空。</p>
	Comment *string `json:"Comment,omitnil,omitempty" name:"Comment"`
}

type ApproveRegistryRecordRequest struct {
	*tchttp.BaseRequest
	
	// <p>父 Registry ID。</p>
	RegistryId *string `json:"RegistryId,omitnil,omitempty" name:"RegistryId"`

	// <p>Record ID。</p>
	RecordId *string `json:"RecordId,omitnil,omitempty" name:"RecordId"`

	// <p>Version ID。</p>
	VersionId *string `json:"VersionId,omitnil,omitempty" name:"VersionId"`

	// <p>动作留言；非空。</p>
	Comment *string `json:"Comment,omitnil,omitempty" name:"Comment"`
}

func (r *ApproveRegistryRecordRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ApproveRegistryRecordRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "RegistryId")
	delete(f, "RecordId")
	delete(f, "VersionId")
	delete(f, "Comment")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ApproveRegistryRecordRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ApproveRegistryRecordResponseParams struct {
	// <p>更新后的 Version。</p>
	Version *CloudRecordVersion `json:"Version,omitnil,omitempty" name:"Version"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ApproveRegistryRecordResponse struct {
	*tchttp.BaseResponse
	Response *ApproveRegistryRecordResponseParams `json:"Response"`
}

func (r *ApproveRegistryRecordResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ApproveRegistryRecordResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type AsyncTask struct {
	// <p>异步任务 ID。变配任务的 ID 由 ResizeSandboxInstance 接口返回。</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>异步任务类型。SANDBOX_INSTANCE_RESIZE 表示沙箱实例变配。</p>
	TaskType *string `json:"TaskType,omitnil,omitempty" name:"TaskType"`

	// <p>任务关联的资源 ID。变配任务中为沙箱实例 ID。</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>任务创建时间，采用 RFC 3339 格式，使用 UTC 时间。</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>任务结束时间，采用 RFC 3339 格式，使用 UTC 时间。任务尚未结束时不返回。</p>
	FinishTime *string `json:"FinishTime,omitnil,omitempty" name:"FinishTime"`

	// <p>任务失败时返回的错误码和错误描述。</p>
	Error *AsyncTaskError `json:"Error,omitnil,omitempty" name:"Error"`

	// <p>与任务类型对应的执行详情。沙箱实例变配任务可查看 Resize 字段。</p>
	Details *AsyncTaskDetails `json:"Details,omitnil,omitempty" name:"Details"`
}

type AsyncTaskDetails struct {
	// <p>沙箱实例变配任务详情，包含原规格、目标规格及是否保留内存。</p>
	Resize *AsyncTaskResizeDetails `json:"Resize,omitnil,omitempty" name:"Resize"`
}

type AsyncTaskError struct {
	// <p>任务失败的错误码。FailedOperation.ResizeRolledBack 表示变配失败，实例已回退至原规格。</p>
	Code *string `json:"Code,omitnil,omitempty" name:"Code"`

	// <p>任务失败的原因，可结合错误码判断是否需要检查实例状态后再重试。</p>
	Message *string `json:"Message,omitnil,omitempty" name:"Message"`
}

type AsyncTaskResizeDetails struct {
	// <p>是否保留进程内存。当前仅支持 false，恢复后需重新启动业务进程。</p>
	PreserveMemory *bool `json:"PreserveMemory,omitnil,omitempty" name:"PreserveMemory"`

	// <p>本次变配前的主容器规格。</p>
	SourceResources *ResizeResources `json:"SourceResources,omitnil,omitempty" name:"SourceResources"`

	// <p>本次变配请求指定的主容器目标规格。</p>
	TargetResources *ResizeResources `json:"TargetResources,omitnil,omitempty" name:"TargetResources"`
}

type CLSConfig struct {
	// 沙箱工具日志推送所使用的CLS日志主题ID
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`
}

// Predefined struct for user
type CancelRegistryRecordRequestParams struct {
	// <p>父 Registry ID。</p>
	RegistryId *string `json:"RegistryId,omitnil,omitempty" name:"RegistryId"`

	// <p>Record ID。</p>
	RecordId *string `json:"RecordId,omitnil,omitempty" name:"RecordId"`

	// <p>Version ID。</p>
	VersionId *string `json:"VersionId,omitnil,omitempty" name:"VersionId"`

	// <p>动作留言；非空。</p>
	Comment *string `json:"Comment,omitnil,omitempty" name:"Comment"`
}

type CancelRegistryRecordRequest struct {
	*tchttp.BaseRequest
	
	// <p>父 Registry ID。</p>
	RegistryId *string `json:"RegistryId,omitnil,omitempty" name:"RegistryId"`

	// <p>Record ID。</p>
	RecordId *string `json:"RecordId,omitnil,omitempty" name:"RecordId"`

	// <p>Version ID。</p>
	VersionId *string `json:"VersionId,omitnil,omitempty" name:"VersionId"`

	// <p>动作留言；非空。</p>
	Comment *string `json:"Comment,omitnil,omitempty" name:"Comment"`
}

func (r *CancelRegistryRecordRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CancelRegistryRecordRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "RegistryId")
	delete(f, "RecordId")
	delete(f, "VersionId")
	delete(f, "Comment")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CancelRegistryRecordRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CancelRegistryRecordResponseParams struct {
	// <p>更新后的 Version。</p>
	Version *CloudRecordVersion `json:"Version,omitnil,omitempty" name:"Version"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CancelRegistryRecordResponse struct {
	*tchttp.BaseResponse
	Response *CancelRegistryRecordResponseParams `json:"Response"`
}

func (r *CancelRegistryRecordResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CancelRegistryRecordResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type Capabilities struct {
	// <p>要添加的capabilities</p><p>取值参考：[&quot;SYS_ADMIN&quot;]</p>
	Add []*string `json:"Add,omitnil,omitempty" name:"Add"`

	// <p>要移除的capabilities</p><p>取值参考：[&quot;ALL&quot;]</p>
	Drop []*string `json:"Drop,omitnil,omitempty" name:"Drop"`
}

type CfsSource struct {
	// CFS 文件系统 ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`

	// 已固化的 CFS 路径，不包含模板变量
	// 注意：此字段可能返回 null，表示取不到有效值。
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`
}

type CfsSpec struct {
	// <p>CFS 或 Agent CFS 文件系统 ID。</p><p>参数格式：以 cfs- 开头。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`

	// <p>CFS 文件系统内的路径模板。</p><p>参数格式：支持 ${reuse_key} 变量，派生时替换为实际复用键。</p><p>入参限制：新建存储模板时必须包含 ${reuse_key}。</p><p>历史固定路径模板仍兼容。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	PathPattern *string `json:"PathPattern,omitnil,omitempty" name:"PathPattern"`
}

type CfsStorageSource struct {
	// CFS资源ID
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`

	// CFS挂载路径
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`
}

type CloudAgentSourceInput struct {
	// <p>来源类型。MANUAL：直接提交 Agent Descriptors JSON 文本；URL_IMPORT：从远端 Agent Card / AGUI 端点导入。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>Type=MANUAL 时必填；值为通用 JSON object 文本；A2A 标准校验或 AGUI/CUSTOM 规则由后端执行。（JSON 字符串形式）</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Descriptors *string `json:"Descriptors,omitnil,omitempty" name:"Descriptors"`

	// <p>A2A：Agent Card URL；AGUI：Runtime Endpoint URL。Type=URL_IMPORT 时必填，HTTPS。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	EndpointURL *string `json:"EndpointURL,omitnil,omitempty" name:"EndpointURL"`
}

type CloudAuditLog struct {
	// <p>审计日志 ID。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AuditLogId *string `json:"AuditLogId,omitnil,omitempty" name:"AuditLogId"`

	// <p>所属 Registry ID。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RegistryId *string `json:"RegistryId,omitnil,omitempty" name:"RegistryId"`

	// <p>动作发起者（主账号 UIN 或子账号 UIN）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Actor *string `json:"Actor,omitnil,omitempty" name:"Actor"`

	// <p>Action 名称，等同 X-TC-Action。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Action *string `json:"Action,omitnil,omitempty" name:"Action"`

	// <p>动作脱敏摘要对象；使用云 API 字段命名，字段随 Action 而变；不包含凭据、预签名 URL 或完整 Descriptor。（JSON 字符串形式）</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Details *string `json:"Details,omitnil,omitempty" name:"Details"`

	// <p>动作发生时间。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>关联 Record ID；仅 Record / Version 相关动作。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RecordId *string `json:"RecordId,omitnil,omitempty" name:"RecordId"`

	// <p>关联 Version ID；仅 Version 相关动作。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	VersionId *string `json:"VersionId,omitnil,omitempty" name:"VersionId"`
}

type CloudFileSourceInput struct {
	// <p>通用文件来源类型，区分大小写。</p><p>枚举值：</p><ul><li>FILE： 创建 Plugin 文件版本，必须填写 SizeBytes，SHA256 可选；随后通过预签名 PUT 链接上传原始文件。</li><li>VERSION： 仅 UpdateRegistryRecord 支持，复用同一 Skill 或 Plugin Record 的 READY 文件版本，仅填写 SourceVersionId。</li></ul><p>Registry 不做 Plugin 文件内容格式或语义校验，由运行端解析加载。VERSION 不继承来源版本的 Metadata 和 SupportedHarnessVersions。</p>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>待上传 Plugin 文件的原始字节数。FILE 时必填，VERSION 时禁止填写。</p><p>取值范围：[1, 54525952]</p><p>单位：字节</p><p>上限 52 MiB，服务端校验实际上传文件的字节数；不推断文件格式。</p>
	SizeBytes *int64 `json:"SizeBytes,omitnil,omitempty" name:"SizeBytes"`

	// <p>期望的文件 SHA-256 摘要。FILE 时可选，VERSION 时禁止填写。</p><p>参数格式：64 位小写十六进制字符串。</p><p>提供时服务端计算实际文件摘要并比对；省略时仍计算摘要并在 READY 版本的 ContentSHA256 中返回。</p>
	SHA256 *string `json:"SHA256,omitnil,omitempty" name:"SHA256"`

	// <p>用于复用文件内容的来源 Version ID。</p><p>参数格式：rv- 前缀的 Version ID。</p><p>入参限制：VERSION 时必填，FILE 时禁止填写。只能在 UpdateRegistryRecord 中引用同一 Record 下未删除、内容 READY 且存在可用制品的 Skill 或 Plugin 文件版本。</p><p>只复用文件，不继承来源版本的 Metadata 和 SupportedHarnessVersions；不能跨 Record 或跨 Registry 复用。</p>
	SourceVersionId *string `json:"SourceVersionId,omitnil,omitempty" name:"SourceVersionId"`
}

type CloudFilter struct {
	// <p>过滤字段名。DescribeRegistryList 支持 <code>name</code> / <code>search</code>（模糊搜索）与 <code>archived</code> / <code>status</code>（true / false / all）；DescribeRegistryRecordList 支持 <code>name</code> / <code>search</code>（模糊）、<code>descriptor-type</code>、<code>lifecycle-status</code>（精确）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>过滤字段候选值列表；至少 1 项。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Values []*string `json:"Values,omitnil,omitempty" name:"Values"`
}

type CloudMCPSourceInput struct {
	// <p>来源类型。MANUAL：直接提交 MCP Descriptors JSON 文本；URL_IMPORT：从远端 MCP server.json URL 导入。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>Type=MANUAL 时必填；值为完整 MCP server.json 对象的 JSON 文本；完整 MCP 2025-12-11 标准校验由后端执行。（JSON 字符串形式）</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Descriptors *string `json:"Descriptors,omitnil,omitempty" name:"Descriptors"`

	// <p>远端 MCP server.json URL；HTTPS。Type=URL_IMPORT 时必填。Version 从远端 initialize.serverInfo.version 观测获得，无需请求参数。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	EndpointURL *string `json:"EndpointURL,omitnil,omitempty" name:"EndpointURL"`
}

type CloudRecord struct {
	// <p>Record ID；格式 <code>rec-</code> + 8 位小写字母/数字。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RecordId *string `json:"RecordId,omitnil,omitempty" name:"RecordId"`

	// <p>所属 Registry ID。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RegistryId *string `json:"RegistryId,omitnil,omitempty" name:"RegistryId"`

	// <p>Record 名称；同一 Registry 内可重复。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>描述。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>协议描述符类型；创建后不可变。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DescriptorType *string `json:"DescriptorType,omitnil,omitempty" name:"DescriptorType"`

	// <p>生命周期状态。ACTIVE：可用；DELETED：软删除墓碑，不再参与常规查询、下发或版本配额。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	LifecycleStatus *string `json:"LifecycleStatus,omitnil,omitempty" name:"LifecycleStatus"`

	// <p>创建时间，ISO 8601 UTC。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>最近一次更新时间。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// <p>所属租户 AppId。</p><p>普通模式返回，MARKETPLACE 模式不返回。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AppId *int64 `json:"AppId,omitnil,omitempty" name:"AppId"`

	// <p>创建者主账号 UIN。</p><p>普通模式返回，MARKETPLACE 模式不返回。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreatorUin *string `json:"CreatorUin,omitnil,omitempty" name:"CreatorUin"`

	// <p>创建者子账号 UIN；主账号直接创建时为空。</p><p>普通模式返回，MARKETPLACE 模式不返回。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreatorSubAccountUin *string `json:"CreatorSubAccountUin,omitnil,omitempty" name:"CreatorSubAccountUin"`

	// <p>Record 下未删除 Version 数量。</p><p>MARKETPLACE 模式仅统计市场可读版本。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	VersionCount *int64 `json:"VersionCount,omitnil,omitempty" name:"VersionCount"`

	// <p>Record 下所有 Label Name（含未绑定 Label），包括系统 Label（stable / latest）和自定义 Label。仅名称，不含 VersionId、更新时间或操作者。</p><p>MARKETPLACE 模式仅统计市场可读版本。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	LabelSet []*string `json:"LabelSet,omitnil,omitempty" name:"LabelSet"`
}

type CloudRecordLabelMutation struct {
	// <p>操作类型。SET：创建或移动 Label；DELETE：删除自定义 Label（stable/latest 保留 Label 禁止删除）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Operation *string `json:"Operation,omitnil,omitempty" name:"Operation"`

	// <p>Label 名称，长度 1..63，格式 ^[a-z][a-z0-9._-]{0,62}$，按小写规范化。stable、latest 为系统保留 Label。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>目标 Version ID。SET 时可选：省略表示未绑定（自定义 Label 允许，stable 禁止）；DELETE 时禁止携带。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	VersionId *string `json:"VersionId,omitnil,omitempty" name:"VersionId"`

	// <p>变更原因，最大 1024 字符，可选。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Reason *string `json:"Reason,omitnil,omitempty" name:"Reason"`
}

type CloudRecordVersion struct {
	// <p>Version ID；格式 <code>rv-</code> + 8 位小写字母/数字。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	VersionId *string `json:"VersionId,omitnil,omitempty" name:"VersionId"`

	// <p>所属 Record ID。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RecordId *string `json:"RecordId,omitnil,omitempty" name:"RecordId"`

	// <p>Version 递增序号（1 起）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Revision *int64 `json:"Revision,omitnil,omitempty" name:"Revision"`

	// <p>Version 状态。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>审批模式；创建时锁定，后续变更 Registry 审批模式不影响本 Version。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ApprovalMode *string `json:"ApprovalMode,omitnil,omitempty" name:"ApprovalMode"`

	// <p>所属租户 AppId。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AppId *int64 `json:"AppId,omitnil,omitempty" name:"AppId"`

	// <p>创建者主账号 UIN。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreatorUin *string `json:"CreatorUin,omitnil,omitempty" name:"CreatorUin"`

	// <p>创建时间。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>最近一次更新时间。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// <p>Version 别名（可选）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	VersionName *string `json:"VersionName,omitnil,omitempty" name:"VersionName"`

	// <p>协议描述符对象。（JSON 字符串形式）</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Descriptors *string `json:"Descriptors,omitnil,omitempty" name:"Descriptors"`

	// <p>内容来源。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SourceType *string `json:"SourceType,omitnil,omitempty" name:"SourceType"`

	// <p>规范化来源配置对象。（JSON 字符串形式）</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SourceConfig *string `json:"SourceConfig,omitnil,omitempty" name:"SourceConfig"`

	// <p>内容状态。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ContentStatus *string `json:"ContentStatus,omitnil,omitempty" name:"ContentStatus"`

	// <p>READY 内容 SHA-256。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ContentSHA256 *string `json:"ContentSHA256,omitnil,omitempty" name:"ContentSHA256"`

	// <p>READY 内容字节数。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ContentSizeBytes *int64 `json:"ContentSizeBytes,omitnil,omitempty" name:"ContentSizeBytes"`

	// <p>配置内容规范化后的 SHA-256（用于幂等去重）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ConfigSHA256 *string `json:"ConfigSHA256,omitnil,omitempty" name:"ConfigSHA256"`

	// <p>创建者子账号 UIN。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreatorSubAccountUin *string `json:"CreatorSubAccountUin,omitnil,omitempty" name:"CreatorSubAccountUin"`

	// <p>Version 历次审批动作。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ApprovalActions []*CloudVersionApprovalAction `json:"ApprovalActions,omitnil,omitempty" name:"ApprovalActions"`

	// <p>文件内容就绪时间，UTC RFC3339 格式。</p><p>仅 TAR_PACKAGE 或 FILE 来源且 ContentStatus=READY 的版本返回；其他来源或未就绪文件为空。Skill 沿用现有 TAR 内容校验机制，Plugin 仅确认文件大小和完整性。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ContentReadyTime *string `json:"ContentReadyTime,omitnil,omitempty" name:"ContentReadyTime"`

	// <p>本次 Version 的变更原因，最大 4096 字符；不可修改。Revision 1 或未填写时返回空字符串。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ChangeLog *string `json:"ChangeLog,omitnil,omitempty" name:"ChangeLog"`

	// <p>当前绑定该 Version 的 Label Name 列表（例如 stable / latest 或自定义 Label 名称）。未绑定 Label 不在此返回。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	LabelSet []*string `json:"LabelSet,omitnil,omitempty" name:"LabelSet"`

	// <p>该资产版本支持的 Harness 引擎与具体版本对象列表。</p><p>参数格式：元素为 HarnessVersionReference，包含必填的 HarnessEngine 和 HarnessEngineVersion，原样使用 DescribeHarnessEngineList 返回值；每个字段 1 至 128 字符，最多 128 项，按二元组区分大小写去重。不使用拼接标识、通配符或版本范围。</p><p>默认值：[]</p><p>随版本创建，不继承。省略或空列表表示未声明，不代表支持所有 Harness。旧字符串快照按未声明返回 []，不推断引擎，不匹配兼容筛选。supported_harness_engine 和 supported_harness_version 必须同时传入并精确匹配同一个对象；Managed Harness 按目标引擎与版本二元组校验。</p>
	SupportedHarnessVersions []*HarnessVersionReference `json:"SupportedHarnessVersions,omitnil,omitempty" name:"SupportedHarnessVersions"`

	// <p>版本元数据的 Name/Value 对象数组。</p><p>参数格式：每项仅包含必填的 Name、Value 两个字符串字段。Name 非空、小写且数组内唯一，不自动转换；重复 Name 即使 Value 相同也返回 InvalidParameter。Value 允许空字符串，保留大小写；不接受嵌套对象、数组或非字符串值。</p><p>默认值：空数组 []。创建新版本时省略或 [] 均为空，不继承；null、JSON 字符串和原生对象非法。响应按 Name 升序返回，旧 SQL NULL 归一为 []。服务内部使用 map[string]string，数据库 JSON 列保存对象。publisher 表示发布者展示名称；metadata.&lt;key&gt; 按完整小写名称精确筛选，规则不变。</p>
	Metadata []*MetadataEntry `json:"Metadata,omitnil,omitempty" name:"Metadata"`

	// <p>所属 Record 当前的名称。仅 DescribeRegistryRecordVersionList 在普通模式和市场模式中返回，用于卡片展示。</p><p>展示投影不保存到不可变版本快照；其他返回版本信息的接口可不包含此字段。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>所属 Record 当前的描述。仅 DescribeRegistryRecordVersionList 在普通模式和市场模式中返回，允许为空字符串。</p><p>Record 描述更新后，列表查询同步反映新值，包括空字符串；固定 VersionId、Descriptors 和其他版本内容不变。其他返回版本信息的接口可不包含此字段。</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>所属 Record 的底层资产类型。仅 DescribeRegistryRecordVersionList 在普通模式和市场模式中返回，用于卡片展示及 descriptor_type 筛选。</p><p>取值包括 MCP、A2A、AGUI、CUSTOM、AGENT_SKILLS 和 PLUGIN。不新增 Kind 或 TOOL 类型；此展示投影不保存到版本快照，其他返回版本信息的接口可不包含此字段。</p>
	DescriptorType *string `json:"DescriptorType,omitnil,omitempty" name:"DescriptorType"`
}

type CloudRegistry struct {
	// <p>Registry ID；格式 <code>reg-</code> + 8 位小写字母/数字。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RegistryId *string `json:"RegistryId,omitnil,omitempty" name:"RegistryId"`

	// <p>Registry 同一 AppId + Region 唯一名称。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>描述。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>审批模式；AUTO 自动通过，MANUAL 需人工审批；创建时确定，不可修改。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ApprovalMode *string `json:"ApprovalMode,omitnil,omitempty" name:"ApprovalMode"`

	// <p>Registry 所在腾讯云地域，如 <code>ap-guangzhou</code>。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// <p>Registry 状态。ACTIVE / ARCHIVED。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>创建时间，ISO 8601 UTC，如 <code>2026-08-11T10:00:00Z</code>。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>最近一次更新时间，ISO 8601 UTC。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// <p>Registry 下 Record 总数。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RecordCount *int64 `json:"RecordCount,omitnil,omitempty" name:"RecordCount"`

	// <p>权威读取的腾讯云自定义标签，按 Key、Value 稳定排序；无标签时固定返回空数组，不返回 null。</p>
	Tags []*CloudTag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>Stable Label 已绑定的 Record 数量。Approved Version 数量和可对外消费的 Record 数量已不再等价。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	PublishedRecordCount *int64 `json:"PublishedRecordCount,omitnil,omitempty" name:"PublishedRecordCount"`

	// <p>所属租户 AppId。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AppId *int64 `json:"AppId,omitnil,omitempty" name:"AppId"`

	// <p>创建者主账号 UIN。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreatorUin *string `json:"CreatorUin,omitnil,omitempty" name:"CreatorUin"`

	// <p>创建者子账号 UIN；主账号直接创建时为空字符串。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreatorSubAccountUin *string `json:"CreatorSubAccountUin,omitnil,omitempty" name:"CreatorSubAccountUin"`
}

type CloudSkillSourceInput struct {
	// <p>来源类型。MANUAL：直接提交 SKILL.md 文本；TAR_PACKAGE：由服务端签发 COS PUT 预签名 URL，客户端上传后由服务端异步校验。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>SKILL.md 原文；Type=MANUAL 时必填非空；Type=TAR_PACKAGE 时不得提供。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SkillMd *string `json:"SkillMd,omitnil,omitempty" name:"SkillMd"`
}

type CloudTag struct {
	// <p>自定义标签键；不可使用 qcs:、project 或项目预留前缀，且不可包含首尾空格。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// <p>自定义标签值，不可包含首尾空格。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

type CloudVersionApprovalAction struct {
	// <p>动作 ID。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ActionId *string `json:"ActionId,omitnil,omitempty" name:"ActionId"`

	// <p>动作类型。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ActionType *string `json:"ActionType,omitnil,omitempty" name:"ActionType"`

	// <p>动作发起者类型。USER 用户；SYSTEM 系统自动通过。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ActorType *string `json:"ActorType,omitnil,omitempty" name:"ActorType"`

	// <p>发起者主账号 UIN。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ActorUin *string `json:"ActorUin,omitnil,omitempty" name:"ActorUin"`

	// <p>发起者子账号 UIN。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ActorSubAccountUin *string `json:"ActorSubAccountUin,omitnil,omitempty" name:"ActorSubAccountUin"`

	// <p>动作留言。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Comment *string `json:"Comment,omitnil,omitempty" name:"Comment"`

	// <p>发生时间。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>对应云 API 请求的 RequestId。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ComputerConfiguration struct {
	// <p>waa沙箱工具配置</p>
	WAAConfiguration *WAAConfiguration `json:"WAAConfiguration,omitnil,omitempty" name:"WAAConfiguration"`

	// <p>配置内置 OSWorld</p>
	OSWorldConfiguration *OSWorldConfiguration `json:"OSWorldConfiguration,omitnil,omitempty" name:"OSWorldConfiguration"`
}

type CosSource struct {
	// COS 访问 Endpoint
	// 注意：此字段可能返回 null，表示取不到有效值。
	Endpoint *string `json:"Endpoint,omitnil,omitempty" name:"Endpoint"`

	// COS Bucket 名称
	// 注意：此字段可能返回 null，表示取不到有效值。
	BucketName *string `json:"BucketName,omitnil,omitempty" name:"BucketName"`

	// 已固化的 COS Bucket 路径，不包含模板变量
	// 注意：此字段可能返回 null，表示取不到有效值。
	BucketPath *string `json:"BucketPath,omitnil,omitempty" name:"BucketPath"`
}

type CosSpec struct {
	// <p>COS 访问域名。</p><p>填写 default 时，系统生成默认访问域名。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Endpoint *string `json:"Endpoint,omitnil,omitempty" name:"Endpoint"`

	// <p>COS 存储桶名称。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BucketName *string `json:"BucketName,omitnil,omitempty" name:"BucketName"`

	// <p>COS 存储桶内的路径模板。</p><p>参数格式：支持 ${reuse_key} 变量，派生时替换为实际复用键。</p><p>入参限制：新建存储模板时必须包含 ${reuse_key}。</p><p>历史固定路径模板仍兼容。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BucketPathPattern *string `json:"BucketPathPattern,omitnil,omitempty" name:"BucketPathPattern"`
}

type CosStorageSource struct {
	// 对象存储访问域名
	Endpoint *string `json:"Endpoint,omitnil,omitempty" name:"Endpoint"`

	// 对象存储桶名称
	BucketName *string `json:"BucketName,omitnil,omitempty" name:"BucketName"`

	// 对象存储桶路径，必须为以/起始的绝对路径
	BucketPath *string `json:"BucketPath,omitnil,omitempty" name:"BucketPath"`
}

// Predefined struct for user
type CreateAPIKeyRequestParams struct {
	// API密钥名称，方便用户记忆
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`
}

type CreateAPIKeyRequest struct {
	*tchttp.BaseRequest
	
	// API密钥名称，方便用户记忆
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`
}

func (r *CreateAPIKeyRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateAPIKeyRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Name")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateAPIKeyRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateAPIKeyResponseParams struct {
	// 用户传入的API密钥名称，方便用户记忆
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 生成的API密钥，仅返回此一次，后续无法获取
	APIKey *string `json:"APIKey,omitnil,omitempty" name:"APIKey"`

	// API密钥ID
	KeyId *string `json:"KeyId,omitnil,omitempty" name:"KeyId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateAPIKeyResponse struct {
	*tchttp.BaseResponse
	Response *CreateAPIKeyResponseParams `json:"Response"`
}

func (r *CreateAPIKeyResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateAPIKeyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateDeploymentRequestParams struct {
	// <p>唯一的 Deployment 名称，必须符合 DNS-1123 命名规范，创建后不可修改。</p>
	DeploymentName *string `json:"DeploymentName,omitnil,omitempty" name:"DeploymentName"`

	// <p>用于关联 Sandbox Tool 的标识，格式为 sdt- 加 8 位小写 base36 字符。</p>
	ToolId *string `json:"ToolId,omitnil,omitempty" name:"ToolId"`

	// <p>伸缩配置；省略的成员由服务端补全默认值。</p>
	ScalingConfiguration *ScalingConfiguration `json:"ScalingConfiguration,omitnil,omitempty" name:"ScalingConfiguration"`

	// <p>空闲生命周期配置；省略的成员由服务端补全默认值。</p>
	LifecycleConfiguration *LifecycleConfiguration `json:"LifecycleConfiguration,omitnil,omitempty" name:"LifecycleConfiguration"`

	// <p>Affinity 配置；省略或空 Mode 表示不启用。</p>
	AffinityConfiguration *AffinityConfiguration `json:"AffinityConfiguration,omitnil,omitempty" name:"AffinityConfiguration"`

	// <p>标签</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`
}

type CreateDeploymentRequest struct {
	*tchttp.BaseRequest
	
	// <p>唯一的 Deployment 名称，必须符合 DNS-1123 命名规范，创建后不可修改。</p>
	DeploymentName *string `json:"DeploymentName,omitnil,omitempty" name:"DeploymentName"`

	// <p>用于关联 Sandbox Tool 的标识，格式为 sdt- 加 8 位小写 base36 字符。</p>
	ToolId *string `json:"ToolId,omitnil,omitempty" name:"ToolId"`

	// <p>伸缩配置；省略的成员由服务端补全默认值。</p>
	ScalingConfiguration *ScalingConfiguration `json:"ScalingConfiguration,omitnil,omitempty" name:"ScalingConfiguration"`

	// <p>空闲生命周期配置；省略的成员由服务端补全默认值。</p>
	LifecycleConfiguration *LifecycleConfiguration `json:"LifecycleConfiguration,omitnil,omitempty" name:"LifecycleConfiguration"`

	// <p>Affinity 配置；省略或空 Mode 表示不启用。</p>
	AffinityConfiguration *AffinityConfiguration `json:"AffinityConfiguration,omitnil,omitempty" name:"AffinityConfiguration"`

	// <p>标签</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`
}

func (r *CreateDeploymentRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateDeploymentRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DeploymentName")
	delete(f, "ToolId")
	delete(f, "ScalingConfiguration")
	delete(f, "LifecycleConfiguration")
	delete(f, "AffinityConfiguration")
	delete(f, "Tags")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateDeploymentRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateDeploymentResponseParams struct {
	// <p>已创建并完成默认值物化的 Deployment。</p>
	Deployment *Deployment `json:"Deployment,omitnil,omitempty" name:"Deployment"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateDeploymentResponse struct {
	*tchttp.BaseResponse
	Response *CreateDeploymentResponseParams `json:"Response"`
}

func (r *CreateDeploymentResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateDeploymentResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreatePreCacheImageCleanupPolicyRequestParams struct {
	// <p>策略名</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>闲置过期时间</p><p>参数格式：正数 m/h/d</p>
	IdleTTL *string `json:"IdleTTL,omitnil,omitempty" name:"IdleTTL"`

	// <p>镜像仓库地址</p><p>入参限制：精准匹配，不传或空串表示不限，最多 255 字符</p>
	RegistryHost *string `json:"RegistryHost,omitnil,omitempty" name:"RegistryHost"`

	// <p>镜像仓库名</p><p>入参限制：正则匹配，最多 256 字符，编译后指令数不超过 128，账号全部启用策略合计不超过 1280；不传或空串表示全部 Repo</p>
	RepoPattern *string `json:"RepoPattern,omitnil,omitempty" name:"RepoPattern"`

	// <p>策略启用配置</p><p>枚举值：</p><ul><li>true： 启用策略</li><li>false： 禁用策略</li></ul><p>默认值：true</p>
	Enabled *bool `json:"Enabled,omitnil,omitempty" name:"Enabled"`
}

type CreatePreCacheImageCleanupPolicyRequest struct {
	*tchttp.BaseRequest
	
	// <p>策略名</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>闲置过期时间</p><p>参数格式：正数 m/h/d</p>
	IdleTTL *string `json:"IdleTTL,omitnil,omitempty" name:"IdleTTL"`

	// <p>镜像仓库地址</p><p>入参限制：精准匹配，不传或空串表示不限，最多 255 字符</p>
	RegistryHost *string `json:"RegistryHost,omitnil,omitempty" name:"RegistryHost"`

	// <p>镜像仓库名</p><p>入参限制：正则匹配，最多 256 字符，编译后指令数不超过 128，账号全部启用策略合计不超过 1280；不传或空串表示全部 Repo</p>
	RepoPattern *string `json:"RepoPattern,omitnil,omitempty" name:"RepoPattern"`

	// <p>策略启用配置</p><p>枚举值：</p><ul><li>true： 启用策略</li><li>false： 禁用策略</li></ul><p>默认值：true</p>
	Enabled *bool `json:"Enabled,omitnil,omitempty" name:"Enabled"`
}

func (r *CreatePreCacheImageCleanupPolicyRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreatePreCacheImageCleanupPolicyRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Name")
	delete(f, "IdleTTL")
	delete(f, "RegistryHost")
	delete(f, "RepoPattern")
	delete(f, "Enabled")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreatePreCacheImageCleanupPolicyRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreatePreCacheImageCleanupPolicyResponseParams struct {
	// <p>清理策略详情</p>
	CleanupPolicy *PreCacheImageCleanupPolicy `json:"CleanupPolicy,omitnil,omitempty" name:"CleanupPolicy"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreatePreCacheImageCleanupPolicyResponse struct {
	*tchttp.BaseResponse
	Response *CreatePreCacheImageCleanupPolicyResponseParams `json:"Response"`
}

func (r *CreatePreCacheImageCleanupPolicyResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreatePreCacheImageCleanupPolicyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreatePreCacheImageTaskRequestParams struct {
	// <p>镜像地址。仅支持 repository:tag、repository@sha256:&lt;64 位摘要&gt; 或 repository:tag@sha256:&lt;64 位摘要&gt;。</p>
	Image *string `json:"Image,omitnil,omitempty" name:"Image"`

	// <p>镜像仓库类型：<code>enterprise</code>、<code>personal</code>、<code>custom</code></p><p>枚举值：</p><ul><li>enterprise： tcr 企业容器镜像服务</li><li>personal： ccr 个人容器镜像服务</li></ul>
	ImageRegistryType *string `json:"ImageRegistryType,omitnil,omitempty" name:"ImageRegistryType"`

	// <p>镜像仓库配置</p>
	ImageRegistryConfig *ImageRegistryConfig `json:"ImageRegistryConfig,omitnil,omitempty" name:"ImageRegistryConfig"`

	// <p>镜像预热类型</p><p>枚举值：</p><ul><li>image： 镜像预热</li><li>image_volume： 镜像卷预热</li></ul><p>默认值：image</p>
	PreCacheType *string `json:"PreCacheType,omitnil,omitempty" name:"PreCacheType"`

	// <p>镜像或镜像卷的闲置清理设置。</p><p>枚举值：</p><ul><li>inherit： 继承账号配置的自动清理策略</li><li>0： 永不自动清理</li><li>正整数加 m/h/d： 空闲相应时间后自动清理</li></ul><p>默认值：inherit</p><p>新建资源时，未传此参数则继承账号策略。重复预热并复用已有资源时，未传此参数则保留原设置。</p>
	IdleTTL *string `json:"IdleTTL,omitnil,omitempty" name:"IdleTTL"`
}

type CreatePreCacheImageTaskRequest struct {
	*tchttp.BaseRequest
	
	// <p>镜像地址。仅支持 repository:tag、repository@sha256:&lt;64 位摘要&gt; 或 repository:tag@sha256:&lt;64 位摘要&gt;。</p>
	Image *string `json:"Image,omitnil,omitempty" name:"Image"`

	// <p>镜像仓库类型：<code>enterprise</code>、<code>personal</code>、<code>custom</code></p><p>枚举值：</p><ul><li>enterprise： tcr 企业容器镜像服务</li><li>personal： ccr 个人容器镜像服务</li></ul>
	ImageRegistryType *string `json:"ImageRegistryType,omitnil,omitempty" name:"ImageRegistryType"`

	// <p>镜像仓库配置</p>
	ImageRegistryConfig *ImageRegistryConfig `json:"ImageRegistryConfig,omitnil,omitempty" name:"ImageRegistryConfig"`

	// <p>镜像预热类型</p><p>枚举值：</p><ul><li>image： 镜像预热</li><li>image_volume： 镜像卷预热</li></ul><p>默认值：image</p>
	PreCacheType *string `json:"PreCacheType,omitnil,omitempty" name:"PreCacheType"`

	// <p>镜像或镜像卷的闲置清理设置。</p><p>枚举值：</p><ul><li>inherit： 继承账号配置的自动清理策略</li><li>0： 永不自动清理</li><li>正整数加 m/h/d： 空闲相应时间后自动清理</li></ul><p>默认值：inherit</p><p>新建资源时，未传此参数则继承账号策略。重复预热并复用已有资源时，未传此参数则保留原设置。</p>
	IdleTTL *string `json:"IdleTTL,omitnil,omitempty" name:"IdleTTL"`
}

func (r *CreatePreCacheImageTaskRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreatePreCacheImageTaskRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Image")
	delete(f, "ImageRegistryType")
	delete(f, "ImageRegistryConfig")
	delete(f, "PreCacheType")
	delete(f, "IdleTTL")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreatePreCacheImageTaskRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreatePreCacheImageTaskResponseParams struct {
	// <p>镜像地址</p>
	Image *string `json:"Image,omitnil,omitempty" name:"Image"`

	// <p>镜像 Digest</p>
	ImageDigest *string `json:"ImageDigest,omitnil,omitempty" name:"ImageDigest"`

	// <p>镜像仓库类型：<code>enterprise</code>、<code>personal</code>。</p>
	ImageRegistryType *string `json:"ImageRegistryType,omitnil,omitempty" name:"ImageRegistryType"`

	// <p>预热资源 ID。普通镜像以 pcimg- 开头，镜像卷以 pcvol- 开头。</p><p>使用此 ID 调用 DescribePreCacheImageTask 查询进度。查询镜像卷时，同时指定 PreCacheType 为 image_volume。</p>
	PreCacheImageId *string `json:"PreCacheImageId,omitnil,omitempty" name:"PreCacheImageId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreatePreCacheImageTaskResponse struct {
	*tchttp.BaseResponse
	Response *CreatePreCacheImageTaskResponseParams `json:"Response"`
}

func (r *CreatePreCacheImageTaskResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreatePreCacheImageTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateRegistryRecordRequestParams struct {
	// <p>所属 Registry ID。</p>
	RegistryId *string `json:"RegistryId,omitnil,omitempty" name:"RegistryId"`

	// <p>Record 名称，长度 1..255，同一租户、Registry 内按规范化 Name 唯一（大小写不敏感）；软删除后允许复用。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>资产类型。取值包括 MCP、A2A、AGUI、CUSTOM、AGENT_SKILLS 和 PLUGIN。Record 创建后不可修改。PLUGIN 按通用文件资产保存，由运行端解析和加载。</p>
	DescriptorType *string `json:"DescriptorType,omitnil,omitempty" name:"DescriptorType"`

	// <p>Record 描述，最大 4096 字符，可选，默认空。</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>Revision 1 的展示名称，可选。</p>
	VersionName *string `json:"VersionName,omitnil,omitempty" name:"VersionName"`

	// <p>DescriptorType=MCP 时必填，其他类型禁止。</p>
	MCPSource *CloudMCPSourceInput `json:"MCPSource,omitnil,omitempty" name:"MCPSource"`

	// <p>DescriptorType=A2A 或 AGUI 时必填，其他类型禁止。</p>
	AgentSource *CloudAgentSourceInput `json:"AgentSource,omitnil,omitempty" name:"AgentSource"`

	// <p>DescriptorType=AGENT_SKILLS 时必填，其他类型禁止。</p>
	SkillSource *CloudSkillSourceInput `json:"SkillSource,omitnil,omitempty" name:"SkillSource"`

	// <p>DescriptorType=CUSTOM 时必填，其他类型禁止。内容必须是 JSON object 字符串；服务端解析后写入 CloudRecordVersion.Descriptors，Version 的 SourceType 固定为 MANUAL、SourceConfig 固定为空对象。</p>
	CustomDescriptors *string `json:"CustomDescriptors,omitnil,omitempty" name:"CustomDescriptors"`

	// <p>Plugin 通用文件来源。DescriptorType=PLUGIN 时必填，其他类型禁止。</p><p>入参限制：Create 仅支持 Type=FILE；声明 SizeBytes 为 1..54525952 字节，可选 SHA256 为 64 位小写十六进制摘要。</p><p>Registry 保存原始文件，不校验插件内容格式或语义；由运行端解析和加载。Skill 继续使用原 SkillSource。</p>
	FileSource *CloudFileSourceInput `json:"FileSource,omitnil,omitempty" name:"FileSource"`

	// <p>本版本支持的 HarnessVersionReference 对象列表；每项包含 HarnessEngine 和 HarnessEngineVersion，原样使用 DescribeHarnessEngineList 返回的选项。</p><p>入参限制：两个字段均必填，各为 1 至 128 字符的精确值，区分大小写，不含空白、通配符或版本范围；最多 128 项，按引擎与版本二元组去重。不接受旧字符串数组、null、缺少字段或额外字段。</p><p>省略或空数组表示未声明，不继承前一版本，不代表支持所有 Harness。兼容性按同一对象的引擎与版本共同判断。修改兼容声明需创建新 Version，文件资产可通过 FileSource.Type=VERSION 复用制品。</p>
	SupportedHarnessVersions []*HarnessVersionReference `json:"SupportedHarnessVersions,omitnil,omitempty" name:"SupportedHarnessVersions"`

	// <p>版本元数据的 Name/Value 对象数组。</p><p>参数格式：每项仅包含必填的 Name、Value 两个字符串字段。Name 非空、小写且数组内唯一，不自动转换；重复 Name 即使 Value 相同也返回 InvalidParameter。Value 允许空字符串，保留大小写；不接受嵌套对象、数组或非字符串值。</p><p>默认值：空数组 []。创建新版本时省略或 [] 均为空，不继承；null、JSON 字符串和原生对象非法。响应按 Name 升序返回，旧 SQL NULL 归一为 []。服务内部使用 map[string]string，数据库 JSON 列保存对象。publisher 表示发布者展示名称；metadata.&lt;key&gt; 按完整小写名称精确筛选，规则不变。</p>
	Metadata []*MetadataEntry `json:"Metadata,omitnil,omitempty" name:"Metadata"`
}

type CreateRegistryRecordRequest struct {
	*tchttp.BaseRequest
	
	// <p>所属 Registry ID。</p>
	RegistryId *string `json:"RegistryId,omitnil,omitempty" name:"RegistryId"`

	// <p>Record 名称，长度 1..255，同一租户、Registry 内按规范化 Name 唯一（大小写不敏感）；软删除后允许复用。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>资产类型。取值包括 MCP、A2A、AGUI、CUSTOM、AGENT_SKILLS 和 PLUGIN。Record 创建后不可修改。PLUGIN 按通用文件资产保存，由运行端解析和加载。</p>
	DescriptorType *string `json:"DescriptorType,omitnil,omitempty" name:"DescriptorType"`

	// <p>Record 描述，最大 4096 字符，可选，默认空。</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>Revision 1 的展示名称，可选。</p>
	VersionName *string `json:"VersionName,omitnil,omitempty" name:"VersionName"`

	// <p>DescriptorType=MCP 时必填，其他类型禁止。</p>
	MCPSource *CloudMCPSourceInput `json:"MCPSource,omitnil,omitempty" name:"MCPSource"`

	// <p>DescriptorType=A2A 或 AGUI 时必填，其他类型禁止。</p>
	AgentSource *CloudAgentSourceInput `json:"AgentSource,omitnil,omitempty" name:"AgentSource"`

	// <p>DescriptorType=AGENT_SKILLS 时必填，其他类型禁止。</p>
	SkillSource *CloudSkillSourceInput `json:"SkillSource,omitnil,omitempty" name:"SkillSource"`

	// <p>DescriptorType=CUSTOM 时必填，其他类型禁止。内容必须是 JSON object 字符串；服务端解析后写入 CloudRecordVersion.Descriptors，Version 的 SourceType 固定为 MANUAL、SourceConfig 固定为空对象。</p>
	CustomDescriptors *string `json:"CustomDescriptors,omitnil,omitempty" name:"CustomDescriptors"`

	// <p>Plugin 通用文件来源。DescriptorType=PLUGIN 时必填，其他类型禁止。</p><p>入参限制：Create 仅支持 Type=FILE；声明 SizeBytes 为 1..54525952 字节，可选 SHA256 为 64 位小写十六进制摘要。</p><p>Registry 保存原始文件，不校验插件内容格式或语义；由运行端解析和加载。Skill 继续使用原 SkillSource。</p>
	FileSource *CloudFileSourceInput `json:"FileSource,omitnil,omitempty" name:"FileSource"`

	// <p>本版本支持的 HarnessVersionReference 对象列表；每项包含 HarnessEngine 和 HarnessEngineVersion，原样使用 DescribeHarnessEngineList 返回的选项。</p><p>入参限制：两个字段均必填，各为 1 至 128 字符的精确值，区分大小写，不含空白、通配符或版本范围；最多 128 项，按引擎与版本二元组去重。不接受旧字符串数组、null、缺少字段或额外字段。</p><p>省略或空数组表示未声明，不继承前一版本，不代表支持所有 Harness。兼容性按同一对象的引擎与版本共同判断。修改兼容声明需创建新 Version，文件资产可通过 FileSource.Type=VERSION 复用制品。</p>
	SupportedHarnessVersions []*HarnessVersionReference `json:"SupportedHarnessVersions,omitnil,omitempty" name:"SupportedHarnessVersions"`

	// <p>版本元数据的 Name/Value 对象数组。</p><p>参数格式：每项仅包含必填的 Name、Value 两个字符串字段。Name 非空、小写且数组内唯一，不自动转换；重复 Name 即使 Value 相同也返回 InvalidParameter。Value 允许空字符串，保留大小写；不接受嵌套对象、数组或非字符串值。</p><p>默认值：空数组 []。创建新版本时省略或 [] 均为空，不继承；null、JSON 字符串和原生对象非法。响应按 Name 升序返回，旧 SQL NULL 归一为 []。服务内部使用 map[string]string，数据库 JSON 列保存对象。publisher 表示发布者展示名称；metadata.&lt;key&gt; 按完整小写名称精确筛选，规则不变。</p>
	Metadata []*MetadataEntry `json:"Metadata,omitnil,omitempty" name:"Metadata"`
}

func (r *CreateRegistryRecordRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateRegistryRecordRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "RegistryId")
	delete(f, "Name")
	delete(f, "DescriptorType")
	delete(f, "Description")
	delete(f, "VersionName")
	delete(f, "MCPSource")
	delete(f, "AgentSource")
	delete(f, "SkillSource")
	delete(f, "CustomDescriptors")
	delete(f, "FileSource")
	delete(f, "SupportedHarnessVersions")
	delete(f, "Metadata")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateRegistryRecordRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateRegistryRecordResponseParams struct {
	// <p>新 Record ID。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RecordId *string `json:"RecordId,omitnil,omitempty" name:"RecordId"`

	// <p>新建的 Record 详情。</p>
	Record *CloudRecord `json:"Record,omitnil,omitempty" name:"Record"`

	// <p>本次创建的 Revision 1 Version 详情。</p>
	Version *CloudRecordVersion `json:"Version,omitnil,omitempty" name:"Version"`

	// <p>文件上传预签名 URL。使用文件上传方式创建 Skill 或 Plugin 版本时返回；Plugin 文件使用 application/octet-stream 上传。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	UploadURL *string `json:"UploadURL,omitnil,omitempty" name:"UploadURL"`

	// <p>文件上传链接的过期时间，使用文件上传方式创建 Skill 或 Plugin 版本时返回。</p><p>参数格式：ISO 8601 UTC，例如 2026-10-21T15:30:08Z。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ExpireTime *string `json:"ExpireTime,omitnil,omitempty" name:"ExpireTime"`

	// <p>文件版本的内容状态，使用文件上传方式创建 Skill 或 Plugin 版本时返回。创建上传会话后通常为 UPLOADING；文件处理完成后为 READY，失败为 FAILED。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ContentStatus *string `json:"ContentStatus,omitnil,omitempty" name:"ContentStatus"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateRegistryRecordResponse struct {
	*tchttp.BaseResponse
	Response *CreateRegistryRecordResponseParams `json:"Response"`
}

func (r *CreateRegistryRecordResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateRegistryRecordResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateRegistryRequestParams struct {
	// <p>同一 AppId + Region 唯一、长度 1–255</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>描述文本；最长 4096。</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>审批模式；创建时确定，创建后不可修改；省略时默认为 AUTO，枚举值区分大小写。</p>
	ApprovalMode *string `json:"ApprovalMode,omitnil,omitempty" name:"ApprovalMode"`

	// <p>创建时绑定的腾讯云自定义标签；Key 不可重复；最多 10 个。</p>
	Tags []*CloudTag `json:"Tags,omitnil,omitempty" name:"Tags"`
}

type CreateRegistryRequest struct {
	*tchttp.BaseRequest
	
	// <p>同一 AppId + Region 唯一、长度 1–255</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>描述文本；最长 4096。</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>审批模式；创建时确定，创建后不可修改；省略时默认为 AUTO，枚举值区分大小写。</p>
	ApprovalMode *string `json:"ApprovalMode,omitnil,omitempty" name:"ApprovalMode"`

	// <p>创建时绑定的腾讯云自定义标签；Key 不可重复；最多 10 个。</p>
	Tags []*CloudTag `json:"Tags,omitnil,omitempty" name:"Tags"`
}

func (r *CreateRegistryRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateRegistryRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Name")
	delete(f, "Description")
	delete(f, "ApprovalMode")
	delete(f, "Tags")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateRegistryRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateRegistryResponseParams struct {
	// <p>创建成功的 Registry ID。</p>
	RegistryId *string `json:"RegistryId,omitnil,omitempty" name:"RegistryId"`

	// <p>Registry 详细信息。</p>
	Registry *CloudRegistry `json:"Registry,omitnil,omitempty" name:"Registry"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateRegistryResponse struct {
	*tchttp.BaseResponse
	Response *CreateRegistryResponseParams `json:"Response"`
}

func (r *CreateRegistryResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateRegistryResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateSandboxSnapshotRequestParams struct {
	// <p>待制作快照的沙箱实例 ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>快照名称</p>
	SnapshotName *string `json:"SnapshotName,omitnil,omitempty" name:"SnapshotName"`

	// <p>制作快照时是否包含内存状态</p>
	Memory *bool `json:"Memory,omitnil,omitempty" name:"Memory"`

	// <p>云资源标签</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>幂等 token</p>
	ClientToken *string `json:"ClientToken,omitnil,omitempty" name:"ClientToken"`
}

type CreateSandboxSnapshotRequest struct {
	*tchttp.BaseRequest
	
	// <p>待制作快照的沙箱实例 ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>快照名称</p>
	SnapshotName *string `json:"SnapshotName,omitnil,omitempty" name:"SnapshotName"`

	// <p>制作快照时是否包含内存状态</p>
	Memory *bool `json:"Memory,omitnil,omitempty" name:"Memory"`

	// <p>云资源标签</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>幂等 token</p>
	ClientToken *string `json:"ClientToken,omitnil,omitempty" name:"ClientToken"`
}

func (r *CreateSandboxSnapshotRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateSandboxSnapshotRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "SnapshotName")
	delete(f, "Memory")
	delete(f, "Tags")
	delete(f, "ClientToken")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateSandboxSnapshotRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateSandboxSnapshotResponseParams struct {
	// <p>沙箱快照</p>
	Snapshot *SandboxSnapshot `json:"Snapshot,omitnil,omitempty" name:"Snapshot"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateSandboxSnapshotResponse struct {
	*tchttp.BaseResponse
	Response *CreateSandboxSnapshotResponseParams `json:"Response"`
}

func (r *CreateSandboxSnapshotResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateSandboxSnapshotResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateSandboxToolRequestParams struct {
	// <p>沙箱工具名称，长度 1-50 字符，支持英文、数字、下划线和连接线。同一 AppId 下沙箱工具名称必须唯一</p>
	ToolName *string `json:"ToolName,omitnil,omitempty" name:"ToolName"`

	// <p>沙箱工具类型，目前支持：browser、code-interpreter、custom等</p><p>枚举值：</p><ul><li>browser： browser</li><li>code-interpreter： code-interpreter</li><li>mobile： mobile</li><li>osworld： osworld</li><li>custom： custom</li><li>swebench： swebench</li><li>aio： aio</li><li>android-world： android-world</li><li>waa： waa</li></ul>
	ToolType *string `json:"ToolType,omitnil,omitempty" name:"ToolType"`

	// <p>网络配置</p>
	NetworkConfiguration *NetworkConfiguration `json:"NetworkConfiguration,omitnil,omitempty" name:"NetworkConfiguration"`

	// <p>沙箱工具描述，最大长度 200 字符</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>默认超时时间，支持格式：5m、300s、1h 等，不指定则使用系统默认值（5 分钟）。最大 24 小时</p>
	DefaultTimeout *string `json:"DefaultTimeout,omitnil,omitempty" name:"DefaultTimeout"`

	// <p>标签规格，为沙箱工具绑定标签，支持多种资源类型的标签绑定</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>幂等性 Token，长度不超过 64 字符</p>
	ClientToken *string `json:"ClientToken,omitnil,omitempty" name:"ClientToken"`

	// <p>角色ARN</p>
	RoleArn *string `json:"RoleArn,omitnil,omitempty" name:"RoleArn"`

	// <p>沙箱工具存储配置</p>
	StorageMounts []*StorageMount `json:"StorageMounts,omitnil,omitempty" name:"StorageMounts"`

	// <p>沙箱工具自定义配置</p>
	CustomConfiguration *CustomConfiguration `json:"CustomConfiguration,omitnil,omitempty" name:"CustomConfiguration"`

	// <p>桌面电脑环境类沙箱配置</p>
	ComputerConfiguration *ComputerConfiguration `json:"ComputerConfiguration,omitnil,omitempty" name:"ComputerConfiguration"`

	// <p>沙箱工具日志推送相关配置</p>
	LogConfiguration *LogConfiguration `json:"LogConfiguration,omitnil,omitempty" name:"LogConfiguration"`

	// <p>常驻沙箱标识</p>
	Persistent *bool `json:"Persistent,omitnil,omitempty" name:"Persistent"`
}

type CreateSandboxToolRequest struct {
	*tchttp.BaseRequest
	
	// <p>沙箱工具名称，长度 1-50 字符，支持英文、数字、下划线和连接线。同一 AppId 下沙箱工具名称必须唯一</p>
	ToolName *string `json:"ToolName,omitnil,omitempty" name:"ToolName"`

	// <p>沙箱工具类型，目前支持：browser、code-interpreter、custom等</p><p>枚举值：</p><ul><li>browser： browser</li><li>code-interpreter： code-interpreter</li><li>mobile： mobile</li><li>osworld： osworld</li><li>custom： custom</li><li>swebench： swebench</li><li>aio： aio</li><li>android-world： android-world</li><li>waa： waa</li></ul>
	ToolType *string `json:"ToolType,omitnil,omitempty" name:"ToolType"`

	// <p>网络配置</p>
	NetworkConfiguration *NetworkConfiguration `json:"NetworkConfiguration,omitnil,omitempty" name:"NetworkConfiguration"`

	// <p>沙箱工具描述，最大长度 200 字符</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>默认超时时间，支持格式：5m、300s、1h 等，不指定则使用系统默认值（5 分钟）。最大 24 小时</p>
	DefaultTimeout *string `json:"DefaultTimeout,omitnil,omitempty" name:"DefaultTimeout"`

	// <p>标签规格，为沙箱工具绑定标签，支持多种资源类型的标签绑定</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>幂等性 Token，长度不超过 64 字符</p>
	ClientToken *string `json:"ClientToken,omitnil,omitempty" name:"ClientToken"`

	// <p>角色ARN</p>
	RoleArn *string `json:"RoleArn,omitnil,omitempty" name:"RoleArn"`

	// <p>沙箱工具存储配置</p>
	StorageMounts []*StorageMount `json:"StorageMounts,omitnil,omitempty" name:"StorageMounts"`

	// <p>沙箱工具自定义配置</p>
	CustomConfiguration *CustomConfiguration `json:"CustomConfiguration,omitnil,omitempty" name:"CustomConfiguration"`

	// <p>桌面电脑环境类沙箱配置</p>
	ComputerConfiguration *ComputerConfiguration `json:"ComputerConfiguration,omitnil,omitempty" name:"ComputerConfiguration"`

	// <p>沙箱工具日志推送相关配置</p>
	LogConfiguration *LogConfiguration `json:"LogConfiguration,omitnil,omitempty" name:"LogConfiguration"`

	// <p>常驻沙箱标识</p>
	Persistent *bool `json:"Persistent,omitnil,omitempty" name:"Persistent"`
}

func (r *CreateSandboxToolRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateSandboxToolRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ToolName")
	delete(f, "ToolType")
	delete(f, "NetworkConfiguration")
	delete(f, "Description")
	delete(f, "DefaultTimeout")
	delete(f, "Tags")
	delete(f, "ClientToken")
	delete(f, "RoleArn")
	delete(f, "StorageMounts")
	delete(f, "CustomConfiguration")
	delete(f, "ComputerConfiguration")
	delete(f, "LogConfiguration")
	delete(f, "Persistent")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateSandboxToolRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateSandboxToolResponseParams struct {
	// <p>创建的沙箱工具 ID</p>
	ToolId *string `json:"ToolId,omitnil,omitempty" name:"ToolId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateSandboxToolResponse struct {
	*tchttp.BaseResponse
	Response *CreateSandboxToolResponseParams `json:"Response"`
}

func (r *CreateSandboxToolResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateSandboxToolResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateSessionRequestParams struct {
	// <p>会话所属空间 ID。</p>
	SpaceId *string `json:"SpaceId,omitnil,omitempty" name:"SpaceId"`

	// <p>用户 ID。可通过调用方业务系统接口获取。</p>
	UserId *string `json:"UserId,omitnil,omitempty" name:"UserId"`

	// <p>Agent ID。可选。</p>
	//
	// Deprecated: AgentId is deprecated.
	AgentId *string `json:"AgentId,omitnil,omitempty" name:"AgentId"`

	// <p>会话 ID。可通过 CreateSession 或 DescribeSessions 接口获取。</p>
	SessionId *string `json:"SessionId,omitnil,omitempty" name:"SessionId"`

	// <p>会话标题，最大长度 256 字符。</p>
	Title *string `json:"Title,omitnil,omitempty" name:"Title"`

	// <p>初始会话状态。</p>
	State *SessionState `json:"State,omitnil,omitempty" name:"State"`

	// <p>创建会话时设置的初始元数据，以键值对数组形式表示。每个元素包含 Metadata 名称和对应值。</p><p>入参限制：本参数可选，最多支持 64 项。Name 不能为空或重复，最大长度为 253 字节；Value 最大长度为 1024 字节，允许为空字符串。Metadata 序列化后的总大小不能超过 64 KiB。</p>
	Metadata []*MetadataVar `json:"Metadata,omitnil,omitempty" name:"Metadata"`
}

type CreateSessionRequest struct {
	*tchttp.BaseRequest
	
	// <p>会话所属空间 ID。</p>
	SpaceId *string `json:"SpaceId,omitnil,omitempty" name:"SpaceId"`

	// <p>用户 ID。可通过调用方业务系统接口获取。</p>
	UserId *string `json:"UserId,omitnil,omitempty" name:"UserId"`

	// <p>Agent ID。可选。</p>
	AgentId *string `json:"AgentId,omitnil,omitempty" name:"AgentId"`

	// <p>会话 ID。可通过 CreateSession 或 DescribeSessions 接口获取。</p>
	SessionId *string `json:"SessionId,omitnil,omitempty" name:"SessionId"`

	// <p>会话标题，最大长度 256 字符。</p>
	Title *string `json:"Title,omitnil,omitempty" name:"Title"`

	// <p>初始会话状态。</p>
	State *SessionState `json:"State,omitnil,omitempty" name:"State"`

	// <p>创建会话时设置的初始元数据，以键值对数组形式表示。每个元素包含 Metadata 名称和对应值。</p><p>入参限制：本参数可选，最多支持 64 项。Name 不能为空或重复，最大长度为 253 字节；Value 最大长度为 1024 字节，允许为空字符串。Metadata 序列化后的总大小不能超过 64 KiB。</p>
	Metadata []*MetadataVar `json:"Metadata,omitnil,omitempty" name:"Metadata"`
}

func (r *CreateSessionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateSessionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "SpaceId")
	delete(f, "UserId")
	delete(f, "AgentId")
	delete(f, "SessionId")
	delete(f, "Title")
	delete(f, "State")
	delete(f, "Metadata")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateSessionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateSessionResponseParams struct {
	// <p>会话信息。</p>
	Session *SessionInfo `json:"Session,omitnil,omitempty" name:"Session"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateSessionResponse struct {
	*tchttp.BaseResponse
	Response *CreateSessionResponseParams `json:"Response"`
}

func (r *CreateSessionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateSessionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateSessionSpaceRequestParams struct {
	// <p>会话空间名称，用于标识会话空间的业务用途。</p><p>入参限制：必填；去除首尾空白后不能为空；最大长度为 128 个字符。</p><p>建议名称包含业务和环境信息，便于识别和管理。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>会话空间描述，用于补充说明会话空间的业务用途。</p><p>入参限制：选填；最大长度为 512 个字符。</p><p>未传入时创建为空描述。</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>创建 SessionSpace 时为资源绑定标签。</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`
}

type CreateSessionSpaceRequest struct {
	*tchttp.BaseRequest
	
	// <p>会话空间名称，用于标识会话空间的业务用途。</p><p>入参限制：必填；去除首尾空白后不能为空；最大长度为 128 个字符。</p><p>建议名称包含业务和环境信息，便于识别和管理。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>会话空间描述，用于补充说明会话空间的业务用途。</p><p>入参限制：选填；最大长度为 512 个字符。</p><p>未传入时创建为空描述。</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>创建 SessionSpace 时为资源绑定标签。</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`
}

func (r *CreateSessionSpaceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateSessionSpaceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Name")
	delete(f, "Description")
	delete(f, "Tags")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateSessionSpaceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateSessionSpaceResponseParams struct {
	// <p>创建成功后的会话空间完整信息。</p><p>接口成功时一定返回；接口失败时返回 Error，不会返回该字段。</p>
	SessionSpace *SessionSpaceInfo `json:"SessionSpace,omitnil,omitempty" name:"SessionSpace"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateSessionSpaceResponse struct {
	*tchttp.BaseResponse
	Response *CreateSessionSpaceResponseParams `json:"Response"`
}

func (r *CreateSessionSpaceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateSessionSpaceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateVolumeRequestParams struct {
	// <p>数据卷名称</p>
	VolumeName *string `json:"VolumeName,omitnil,omitempty" name:"VolumeName"`

	// <p>访问模式：ReadWriteOnce、ReadWriteMany 或 ReadOnlyMany</p><p>枚举值：</p><ul><li>ReadWriteOnce： 单实例独占读写</li><li>ReadWriteMany： 多实例共享读写</li><li>ReadOnlyMany： 多实例共享只读</li></ul>
	AccessMode *string `json:"AccessMode,omitnil,omitempty" name:"AccessMode"`

	// <p>存储类型，例如 Cos、Cfs、AgentBucket；StorageSpec 或 Storage 中对应类型的字段必须与该值一致；Volume 必填，模板派生 Volume 从 VolumeTemplate 继承</p><p>枚举值：</p><ul><li>Cos： 使用 Cos 作为 Volume 存储后端</li><li>Cfs： 使用 Cfs 作为存储后端</li></ul>
	StorageType *string `json:"StorageType,omitnil,omitempty" name:"StorageType"`

	// <p>Volume 的真实存储信息</p>
	Storage *Storage `json:"Storage,omitnil,omitempty" name:"Storage"`

	// <p>标签</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>幂等 Token，最长 64 字符</p>
	ClientToken *string `json:"ClientToken,omitnil,omitempty" name:"ClientToken"`

	// <p>访问底层存储使用的角色 ARN （暂未使用，目前使用沙箱工具的角色ARN）</p>
	StorageRoleArn *string `json:"StorageRoleArn,omitnil,omitempty" name:"StorageRoleArn"`
}

type CreateVolumeRequest struct {
	*tchttp.BaseRequest
	
	// <p>数据卷名称</p>
	VolumeName *string `json:"VolumeName,omitnil,omitempty" name:"VolumeName"`

	// <p>访问模式：ReadWriteOnce、ReadWriteMany 或 ReadOnlyMany</p><p>枚举值：</p><ul><li>ReadWriteOnce： 单实例独占读写</li><li>ReadWriteMany： 多实例共享读写</li><li>ReadOnlyMany： 多实例共享只读</li></ul>
	AccessMode *string `json:"AccessMode,omitnil,omitempty" name:"AccessMode"`

	// <p>存储类型，例如 Cos、Cfs、AgentBucket；StorageSpec 或 Storage 中对应类型的字段必须与该值一致；Volume 必填，模板派生 Volume 从 VolumeTemplate 继承</p><p>枚举值：</p><ul><li>Cos： 使用 Cos 作为 Volume 存储后端</li><li>Cfs： 使用 Cfs 作为存储后端</li></ul>
	StorageType *string `json:"StorageType,omitnil,omitempty" name:"StorageType"`

	// <p>Volume 的真实存储信息</p>
	Storage *Storage `json:"Storage,omitnil,omitempty" name:"Storage"`

	// <p>标签</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>幂等 Token，最长 64 字符</p>
	ClientToken *string `json:"ClientToken,omitnil,omitempty" name:"ClientToken"`

	// <p>访问底层存储使用的角色 ARN （暂未使用，目前使用沙箱工具的角色ARN）</p>
	StorageRoleArn *string `json:"StorageRoleArn,omitnil,omitempty" name:"StorageRoleArn"`
}

func (r *CreateVolumeRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateVolumeRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "VolumeName")
	delete(f, "AccessMode")
	delete(f, "StorageType")
	delete(f, "Storage")
	delete(f, "Tags")
	delete(f, "ClientToken")
	delete(f, "StorageRoleArn")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateVolumeRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateVolumeResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateVolumeResponse struct {
	*tchttp.BaseResponse
	Response *CreateVolumeResponseParams `json:"Response"`
}

func (r *CreateVolumeResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateVolumeResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateVolumeTemplateRequestParams struct {
	// <p>volume 模板名称</p>
	VolumeTemplateName *string `json:"VolumeTemplateName,omitnil,omitempty" name:"VolumeTemplateName"`

	// <p>访问模式：ReadWriteOnce、ReadWriteMany 或 ReadOnlyMany</p><p>枚举值：</p><ul><li>ReadWriteOnce： 单实例独占读写</li><li>ReadWriteMany： 多实例共享读写</li><li>ReadOnlyMany： 多实例共享只读</li></ul>
	AccessMode *string `json:"AccessMode,omitnil,omitempty" name:"AccessMode"`

	// <p>回收策略：Retain 或 Delete</p><p>枚举值：</p><ul><li>Retain： 派生出的 Volume 在被沙箱使用后会保留</li><li>Delete： 派生出的 Volume 在沙箱删除后会跟随删除</li></ul>
	ReclaimPolicy *string `json:"ReclaimPolicy,omitnil,omitempty" name:"ReclaimPolicy"`

	// <p>模板存储规格；内部类型字段与 StorageType 一致</p>
	StorageSpec *StorageSpec `json:"StorageSpec,omitnil,omitempty" name:"StorageSpec"`

	// <p>存储类型，例如 Cos、Cfs、AgentBucket、AgentCBS；StorageSpec 或 Storage 中对应类型的字段必须与该值一致</p>
	StorageType *string `json:"StorageType,omitnil,omitempty" name:"StorageType"`

	// <p>派生 Volume 名称模板，可包含 ${reuse_key}</p>
	VolumeNamePattern *string `json:"VolumeNamePattern,omitnil,omitempty" name:"VolumeNamePattern"`

	// <p>预留容量字段，COS/CFS 不生效</p>
	DefaultCapacity *string `json:"DefaultCapacity,omitnil,omitempty" name:"DefaultCapacity"`

	// <p>访问底层存储使用的角色 ARN</p>
	StorageRoleArn *string `json:"StorageRoleArn,omitnil,omitempty" name:"StorageRoleArn"`

	// <p>资源标签</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>幂等 Token，最长 64 字符</p>
	ClientToken *string `json:"ClientToken,omitnil,omitempty" name:"ClientToken"`
}

type CreateVolumeTemplateRequest struct {
	*tchttp.BaseRequest
	
	// <p>volume 模板名称</p>
	VolumeTemplateName *string `json:"VolumeTemplateName,omitnil,omitempty" name:"VolumeTemplateName"`

	// <p>访问模式：ReadWriteOnce、ReadWriteMany 或 ReadOnlyMany</p><p>枚举值：</p><ul><li>ReadWriteOnce： 单实例独占读写</li><li>ReadWriteMany： 多实例共享读写</li><li>ReadOnlyMany： 多实例共享只读</li></ul>
	AccessMode *string `json:"AccessMode,omitnil,omitempty" name:"AccessMode"`

	// <p>回收策略：Retain 或 Delete</p><p>枚举值：</p><ul><li>Retain： 派生出的 Volume 在被沙箱使用后会保留</li><li>Delete： 派生出的 Volume 在沙箱删除后会跟随删除</li></ul>
	ReclaimPolicy *string `json:"ReclaimPolicy,omitnil,omitempty" name:"ReclaimPolicy"`

	// <p>模板存储规格；内部类型字段与 StorageType 一致</p>
	StorageSpec *StorageSpec `json:"StorageSpec,omitnil,omitempty" name:"StorageSpec"`

	// <p>存储类型，例如 Cos、Cfs、AgentBucket、AgentCBS；StorageSpec 或 Storage 中对应类型的字段必须与该值一致</p>
	StorageType *string `json:"StorageType,omitnil,omitempty" name:"StorageType"`

	// <p>派生 Volume 名称模板，可包含 ${reuse_key}</p>
	VolumeNamePattern *string `json:"VolumeNamePattern,omitnil,omitempty" name:"VolumeNamePattern"`

	// <p>预留容量字段，COS/CFS 不生效</p>
	DefaultCapacity *string `json:"DefaultCapacity,omitnil,omitempty" name:"DefaultCapacity"`

	// <p>访问底层存储使用的角色 ARN</p>
	StorageRoleArn *string `json:"StorageRoleArn,omitnil,omitempty" name:"StorageRoleArn"`

	// <p>资源标签</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>幂等 Token，最长 64 字符</p>
	ClientToken *string `json:"ClientToken,omitnil,omitempty" name:"ClientToken"`
}

func (r *CreateVolumeTemplateRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateVolumeTemplateRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "VolumeTemplateName")
	delete(f, "AccessMode")
	delete(f, "ReclaimPolicy")
	delete(f, "StorageSpec")
	delete(f, "StorageType")
	delete(f, "VolumeNamePattern")
	delete(f, "DefaultCapacity")
	delete(f, "StorageRoleArn")
	delete(f, "Tags")
	delete(f, "ClientToken")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateVolumeTemplateRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateVolumeTemplateResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateVolumeTemplateResponse struct {
	*tchttp.BaseResponse
	Response *CreateVolumeTemplateResponseParams `json:"Response"`
}

func (r *CreateVolumeTemplateResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateVolumeTemplateResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CustomConfiguration struct {
	// <p>镜像地址</p>
	Image *string `json:"Image,omitnil,omitempty" name:"Image"`

	// <p>镜像仓库类型：<code>enterprise</code>、<code>personal</code>、<code>custom</code></p><p>枚举值：</p><ul><li>enterprise： tcr 企业容器镜像服务</li><li>personal： ccr 个人容器镜像服务</li></ul>
	ImageRegistryType *string `json:"ImageRegistryType,omitnil,omitempty" name:"ImageRegistryType"`

	// <p>启动命令</p>
	Command []*string `json:"Command,omitnil,omitempty" name:"Command"`

	// <p>启动参数</p>
	Args []*string `json:"Args,omitnil,omitempty" name:"Args"`

	// <p>环境变量</p>
	Env []*EnvVar `json:"Env,omitnil,omitempty" name:"Env"`

	// <p>端口配置</p>
	Ports []*PortConfiguration `json:"Ports,omitnil,omitempty" name:"Ports"`

	// <p>资源配置</p>
	Resources *ResourceConfiguration `json:"Resources,omitnil,omitempty" name:"Resources"`

	// <p>探针配置</p>
	Probe *ProbeConfiguration `json:"Probe,omitnil,omitempty" name:"Probe"`

	// <p>沙箱 DNS 配置</p>
	DNSConfig *DNSConfig `json:"DNSConfig,omitnil,omitempty" name:"DNSConfig"`

	// <p>沙箱安全上下文</p>
	SecurityContext *SecurityContext `json:"SecurityContext,omitnil,omitempty" name:"SecurityContext"`

	// <p>业务容器运行期间的存活探针</p><p>入参限制：仅支持 HTTP GET，必须指定 HttpGet 的路径和端口。</p><p>启动实例时，省略此项会继承工具配置，指定此项会整体替换工具的存活探针。更新工具仅影响后续新启动的实例。重启策略为 Never 时仅保存配置。</p>
	LivenessProbe *LivenessProbeConfiguration `json:"LivenessProbe,omitnil,omitempty" name:"LivenessProbe"`

	// <p>业务容器重启策略</p><p>枚举值：</p><ul><li>Always： 存活探测连续失败达到阈值时，按重启配置自动重启业务容器。</li><li>Never： 不自动重启业务容器。当前仅保存存活探针配置，不执行业务存活探测。</li></ul><p>启动实例时，实例指定的策略优先，未指定时沿用工具策略。合并后若已指定 LivenessProbe 或 RestartConfig 且未指定策略，按 Always 处理。三项均未设置时沿用原有规则。</p>
	RestartPolicy *string `json:"RestartPolicy,omitnil,omitempty" name:"RestartPolicy"`

	// <p>业务容器自动重启的次数限制和退避配置</p><p>启动实例时，未指定的字段沿用工具配置。自动重启需要有效的存活探针。重启策略为 Never 时仅保存配置。</p>
	RestartConfig *RestartConfiguration `json:"RestartConfig,omitnil,omitempty" name:"RestartConfig"`
}

type CustomConfigurationDetail struct {
	// <p>镜像地址</p>
	Image *string `json:"Image,omitnil,omitempty" name:"Image"`

	// <p>镜像仓库类型：<code>enterprise</code>、<code>personal</code>、<code>custom</code>。</p><p>枚举值：</p><ul><li>enterprise： TCR 企业容器镜像服务</li><li>personal： CCR 个人容器镜像服务</li></ul>
	ImageRegistryType *string `json:"ImageRegistryType,omitnil,omitempty" name:"ImageRegistryType"`

	// <p>镜像 Digest</p>
	ImageDigest *string `json:"ImageDigest,omitnil,omitempty" name:"ImageDigest"`

	// <p>启动命令</p>
	Command []*string `json:"Command,omitnil,omitempty" name:"Command"`

	// <p>启动参数</p>
	Args []*string `json:"Args,omitnil,omitempty" name:"Args"`

	// <p>环境变量</p>
	Env []*EnvVar `json:"Env,omitnil,omitempty" name:"Env"`

	// <p>端口配置</p>
	Ports []*PortConfiguration `json:"Ports,omitnil,omitempty" name:"Ports"`

	// <p>资源配置</p>
	Resources *ResourceConfiguration `json:"Resources,omitnil,omitempty" name:"Resources"`

	// <p>探针配置</p>
	Probe *ProbeConfiguration `json:"Probe,omitnil,omitempty" name:"Probe"`

	// <p>沙箱 DNS 配置</p>
	DNSConfig *DNSConfig `json:"DNSConfig,omitnil,omitempty" name:"DNSConfig"`

	// <p>沙箱安全上下文</p>
	SecurityContext *SecurityContext `json:"SecurityContext,omitnil,omitempty" name:"SecurityContext"`

	// <p>已保存的业务容器 HTTP 存活探针配置</p><p>未声明时省略此字段。重启策略为 Never 时，返回配置不代表正在执行存活探测。</p>
	LivenessProbe *LivenessProbeConfiguration `json:"LivenessProbe,omitnil,omitempty" name:"LivenessProbe"`

	// <p>已保存的业务容器重启策略</p><p>枚举值：</p><ul><li>Always： 存活探测连续失败达到阈值时，按重启配置自动重启业务容器。</li><li>Never： 不自动重启业务容器。当前仅保存存活探针配置，不执行业务存活探测。</li></ul><p>未声明策略时可省略此字段。</p>
	RestartPolicy *string `json:"RestartPolicy,omitnil,omitempty" name:"RestartPolicy"`

	// <p>已保存的业务容器自动重启配置</p><p>未指定的子字段不返回。MaxRestarts 为 0 表示重启次数不限。</p>
	RestartConfig *RestartConfiguration `json:"RestartConfig,omitnil,omitempty" name:"RestartConfig"`
}

type DNSConfig struct {
	// <p>DNS 服务器地址</p><p>参数格式：需要有效 IP 地址</p><p>默认值：10.0.0.1</p>
	Servers []*string `json:"Servers,omitnil,omitempty" name:"Servers"`

	// <p>搜索域(对应 resolv.conf 的 search 指令)</p>
	Searches []*string `json:"Searches,omitnil,omitempty" name:"Searches"`

	// <p>配置项(对应  resolv.conf 选项)</p>
	Options []*string `json:"Options,omitnil,omitempty" name:"Options"`
}

// Predefined struct for user
type DeleteAPIKeyRequestParams struct {
	// 需要删除的API密钥ID
	KeyId *string `json:"KeyId,omitnil,omitempty" name:"KeyId"`
}

type DeleteAPIKeyRequest struct {
	*tchttp.BaseRequest
	
	// 需要删除的API密钥ID
	KeyId *string `json:"KeyId,omitnil,omitempty" name:"KeyId"`
}

func (r *DeleteAPIKeyRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteAPIKeyRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "KeyId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteAPIKeyRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteAPIKeyResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteAPIKeyResponse struct {
	*tchttp.BaseResponse
	Response *DeleteAPIKeyResponseParams `json:"Response"`
}

func (r *DeleteAPIKeyResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteAPIKeyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteDeploymentRequestParams struct {
	// <p>待删除的 Deployment ID。</p>
	DeploymentId *string `json:"DeploymentId,omitnil,omitempty" name:"DeploymentId"`
}

type DeleteDeploymentRequest struct {
	*tchttp.BaseRequest
	
	// <p>待删除的 Deployment ID。</p>
	DeploymentId *string `json:"DeploymentId,omitnil,omitempty" name:"DeploymentId"`
}

func (r *DeleteDeploymentRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteDeploymentRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DeploymentId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteDeploymentRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteDeploymentResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteDeploymentResponse struct {
	*tchttp.BaseResponse
	Response *DeleteDeploymentResponseParams `json:"Response"`
}

func (r *DeleteDeploymentResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteDeploymentResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteGPUResourceGroupRequestParams struct {
	// 待删除的 GPU 资源组 ID，必填、非空，最多 64 字节。资源组必须属于当前租户，且已清空有效 GPU 实例、占用绑定和关联沙箱工具。
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`
}

type DeleteGPUResourceGroupRequest struct {
	*tchttp.BaseRequest
	
	// 待删除的 GPU 资源组 ID，必填、非空，最多 64 字节。资源组必须属于当前租户，且已清空有效 GPU 实例、占用绑定和关联沙箱工具。
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`
}

func (r *DeleteGPUResourceGroupRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteGPUResourceGroupRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ResourceGroupId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteGPUResourceGroupRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteGPUResourceGroupResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteGPUResourceGroupResponse struct {
	*tchttp.BaseResponse
	Response *DeleteGPUResourceGroupResponseParams `json:"Response"`
}

func (r *DeleteGPUResourceGroupResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteGPUResourceGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeletePreCacheImageCleanupPolicyRequestParams struct {
	// <p>清理策略ID</p>
	CleanupPolicyId *string `json:"CleanupPolicyId,omitnil,omitempty" name:"CleanupPolicyId"`
}

type DeletePreCacheImageCleanupPolicyRequest struct {
	*tchttp.BaseRequest
	
	// <p>清理策略ID</p>
	CleanupPolicyId *string `json:"CleanupPolicyId,omitnil,omitempty" name:"CleanupPolicyId"`
}

func (r *DeletePreCacheImageCleanupPolicyRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeletePreCacheImageCleanupPolicyRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "CleanupPolicyId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeletePreCacheImageCleanupPolicyRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeletePreCacheImageCleanupPolicyResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeletePreCacheImageCleanupPolicyResponse struct {
	*tchttp.BaseResponse
	Response *DeletePreCacheImageCleanupPolicyResponseParams `json:"Response"`
}

func (r *DeletePreCacheImageCleanupPolicyResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeletePreCacheImageCleanupPolicyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeletePreCacheImageRequestParams struct {
	// <p>镜像地址</p>
	Image *string `json:"Image,omitnil,omitempty" name:"Image"`

	// <p>镜像摘要。按镜像参数定位时，请使用创建预热任务返回的 ImageDigest。</p>
	ImageDigest *string `json:"ImageDigest,omitnil,omitempty" name:"ImageDigest"`

	// <p>镜像仓库类型：<code>enterprise</code>、<code>personal</code>、<code>custom</code> 。</p><p>枚举值：</p><ul><li>enterprise： tcr 企业容器镜像服务</li><li>personal： ccr 个人容器镜像服务</li></ul>
	ImageRegistryType *string `json:"ImageRegistryType,omitnil,omitempty" name:"ImageRegistryType"`

	// <p>预热资源 ID。普通镜像以 pcimg- 开头，镜像卷以 pcvol- 开头。</p><p>按 ID 卸载镜像卷须同时指定 PreCacheType 为 image_volume。也可改用 Image、ImageDigest 和 ImageRegistryType 三个参数定位，两种方式互斥。</p>
	PreCacheImageId *string `json:"PreCacheImageId,omitnil,omitempty" name:"PreCacheImageId"`

	// <p>预热资源类型</p><p>枚举值：</p><ul><li>image： 普通镜像</li><li>image_volume： 镜像卷</li></ul><p>默认值：image</p><p>卸载镜像卷时请指定 image_volume。仅卸载当前账号的预热记录，保留底层镜像卷，资源被引用时不能卸载。</p>
	PreCacheType *string `json:"PreCacheType,omitnil,omitempty" name:"PreCacheType"`
}

type DeletePreCacheImageRequest struct {
	*tchttp.BaseRequest
	
	// <p>镜像地址</p>
	Image *string `json:"Image,omitnil,omitempty" name:"Image"`

	// <p>镜像摘要。按镜像参数定位时，请使用创建预热任务返回的 ImageDigest。</p>
	ImageDigest *string `json:"ImageDigest,omitnil,omitempty" name:"ImageDigest"`

	// <p>镜像仓库类型：<code>enterprise</code>、<code>personal</code>、<code>custom</code> 。</p><p>枚举值：</p><ul><li>enterprise： tcr 企业容器镜像服务</li><li>personal： ccr 个人容器镜像服务</li></ul>
	ImageRegistryType *string `json:"ImageRegistryType,omitnil,omitempty" name:"ImageRegistryType"`

	// <p>预热资源 ID。普通镜像以 pcimg- 开头，镜像卷以 pcvol- 开头。</p><p>按 ID 卸载镜像卷须同时指定 PreCacheType 为 image_volume。也可改用 Image、ImageDigest 和 ImageRegistryType 三个参数定位，两种方式互斥。</p>
	PreCacheImageId *string `json:"PreCacheImageId,omitnil,omitempty" name:"PreCacheImageId"`

	// <p>预热资源类型</p><p>枚举值：</p><ul><li>image： 普通镜像</li><li>image_volume： 镜像卷</li></ul><p>默认值：image</p><p>卸载镜像卷时请指定 image_volume。仅卸载当前账号的预热记录，保留底层镜像卷，资源被引用时不能卸载。</p>
	PreCacheType *string `json:"PreCacheType,omitnil,omitempty" name:"PreCacheType"`
}

func (r *DeletePreCacheImageRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeletePreCacheImageRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Image")
	delete(f, "ImageDigest")
	delete(f, "ImageRegistryType")
	delete(f, "PreCacheImageId")
	delete(f, "PreCacheType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeletePreCacheImageRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeletePreCacheImageResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeletePreCacheImageResponse struct {
	*tchttp.BaseResponse
	Response *DeletePreCacheImageResponseParams `json:"Response"`
}

func (r *DeletePreCacheImageResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeletePreCacheImageResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteRegistryRecordRequestParams struct {
	// <p>父 Registry ID。</p>
	RegistryId *string `json:"RegistryId,omitnil,omitempty" name:"RegistryId"`

	// <p>Record ID。</p>
	RecordId *string `json:"RecordId,omitnil,omitempty" name:"RecordId"`

	// <p>可选。传入时只删除 Record 下指定 Version（软删除）；省略时删除整个 Record。显式传入空字符串或 null 返回 InvalidParameter.VersionId，不得回退为删除整个 Record。</p>
	VersionId *string `json:"VersionId,omitnil,omitempty" name:"VersionId"`

	// <p>删除原因，最大 1024 字符。删除单个 Version 时必填；删除整个 Record 时可选。</p>
	Reason *string `json:"Reason,omitnil,omitempty" name:"Reason"`
}

type DeleteRegistryRecordRequest struct {
	*tchttp.BaseRequest
	
	// <p>父 Registry ID。</p>
	RegistryId *string `json:"RegistryId,omitnil,omitempty" name:"RegistryId"`

	// <p>Record ID。</p>
	RecordId *string `json:"RecordId,omitnil,omitempty" name:"RecordId"`

	// <p>可选。传入时只删除 Record 下指定 Version（软删除）；省略时删除整个 Record。显式传入空字符串或 null 返回 InvalidParameter.VersionId，不得回退为删除整个 Record。</p>
	VersionId *string `json:"VersionId,omitnil,omitempty" name:"VersionId"`

	// <p>删除原因，最大 1024 字符。删除单个 Version 时必填；删除整个 Record 时可选。</p>
	Reason *string `json:"Reason,omitnil,omitempty" name:"Reason"`
}

func (r *DeleteRegistryRecordRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteRegistryRecordRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "RegistryId")
	delete(f, "RecordId")
	delete(f, "VersionId")
	delete(f, "Reason")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteRegistryRecordRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteRegistryRecordResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteRegistryRecordResponse struct {
	*tchttp.BaseResponse
	Response *DeleteRegistryRecordResponseParams `json:"Response"`
}

func (r *DeleteRegistryRecordResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteRegistryRecordResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteRegistryRequestParams struct {
	// <p>Registry ID。</p>
	RegistryId *string `json:"RegistryId,omitnil,omitempty" name:"RegistryId"`
}

type DeleteRegistryRequest struct {
	*tchttp.BaseRequest
	
	// <p>Registry ID。</p>
	RegistryId *string `json:"RegistryId,omitnil,omitempty" name:"RegistryId"`
}

func (r *DeleteRegistryRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteRegistryRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "RegistryId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteRegistryRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteRegistryResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteRegistryResponse struct {
	*tchttp.BaseResponse
	Response *DeleteRegistryResponseParams `json:"Response"`
}

func (r *DeleteRegistryResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteRegistryResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteSandboxSnapshotRequestParams struct {
	// <p>待删除的沙箱快照 ID</p>
	SnapshotId *string `json:"SnapshotId,omitnil,omitempty" name:"SnapshotId"`
}

type DeleteSandboxSnapshotRequest struct {
	*tchttp.BaseRequest
	
	// <p>待删除的沙箱快照 ID</p>
	SnapshotId *string `json:"SnapshotId,omitnil,omitempty" name:"SnapshotId"`
}

func (r *DeleteSandboxSnapshotRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteSandboxSnapshotRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "SnapshotId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteSandboxSnapshotRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteSandboxSnapshotResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteSandboxSnapshotResponse struct {
	*tchttp.BaseResponse
	Response *DeleteSandboxSnapshotResponseParams `json:"Response"`
}

func (r *DeleteSandboxSnapshotResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteSandboxSnapshotResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteSandboxToolRequestParams struct {
	// 沙箱工具ID
	ToolId *string `json:"ToolId,omitnil,omitempty" name:"ToolId"`
}

type DeleteSandboxToolRequest struct {
	*tchttp.BaseRequest
	
	// 沙箱工具ID
	ToolId *string `json:"ToolId,omitnil,omitempty" name:"ToolId"`
}

func (r *DeleteSandboxToolRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteSandboxToolRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ToolId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteSandboxToolRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteSandboxToolResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteSandboxToolResponse struct {
	*tchttp.BaseResponse
	Response *DeleteSandboxToolResponseParams `json:"Response"`
}

func (r *DeleteSandboxToolResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteSandboxToolResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteSessionRequestParams struct {
	// <p>会话所属空间 ID。</p>
	SpaceId *string `json:"SpaceId,omitnil,omitempty" name:"SpaceId"`

	// <p>用户 ID。可通过调用方业务系统接口获取。</p>
	UserId *string `json:"UserId,omitnil,omitempty" name:"UserId"`

	// <p>会话 ID。可通过 CreateSession 或 DescribeSessions 接口获取。</p>
	SessionId *string `json:"SessionId,omitnil,omitempty" name:"SessionId"`

	// <p>Agent ID。可选。</p>
	//
	// Deprecated: AgentId is deprecated.
	AgentId *string `json:"AgentId,omitnil,omitempty" name:"AgentId"`
}

type DeleteSessionRequest struct {
	*tchttp.BaseRequest
	
	// <p>会话所属空间 ID。</p>
	SpaceId *string `json:"SpaceId,omitnil,omitempty" name:"SpaceId"`

	// <p>用户 ID。可通过调用方业务系统接口获取。</p>
	UserId *string `json:"UserId,omitnil,omitempty" name:"UserId"`

	// <p>会话 ID。可通过 CreateSession 或 DescribeSessions 接口获取。</p>
	SessionId *string `json:"SessionId,omitnil,omitempty" name:"SessionId"`

	// <p>Agent ID。可选。</p>
	AgentId *string `json:"AgentId,omitnil,omitempty" name:"AgentId"`
}

func (r *DeleteSessionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteSessionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "SpaceId")
	delete(f, "UserId")
	delete(f, "SessionId")
	delete(f, "AgentId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteSessionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteSessionResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteSessionResponse struct {
	*tchttp.BaseResponse
	Response *DeleteSessionResponseParams `json:"Response"`
}

func (r *DeleteSessionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteSessionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteSessionSpaceRequestParams struct {
	// <p>需要删除的会话空间唯一标识。</p>
	SpaceId *string `json:"SpaceId,omitnil,omitempty" name:"SpaceId"`
}

type DeleteSessionSpaceRequest struct {
	*tchttp.BaseRequest
	
	// <p>需要删除的会话空间唯一标识。</p>
	SpaceId *string `json:"SpaceId,omitnil,omitempty" name:"SpaceId"`
}

func (r *DeleteSessionSpaceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteSessionSpaceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "SpaceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteSessionSpaceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteSessionSpaceResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteSessionSpaceResponse struct {
	*tchttp.BaseResponse
	Response *DeleteSessionSpaceResponseParams `json:"Response"`
}

func (r *DeleteSessionSpaceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteSessionSpaceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteVolumeRequestParams struct {
	// <p>稳定 Volume ID，格式 vol-xxxxxxxx</p>
	VolumeId *string `json:"VolumeId,omitnil,omitempty" name:"VolumeId"`

	// <p>volume 名称</p><p> 和 VolumeId 二选一</p>
	VolumeName *string `json:"VolumeName,omitnil,omitempty" name:"VolumeName"`
}

type DeleteVolumeRequest struct {
	*tchttp.BaseRequest
	
	// <p>稳定 Volume ID，格式 vol-xxxxxxxx</p>
	VolumeId *string `json:"VolumeId,omitnil,omitempty" name:"VolumeId"`

	// <p>volume 名称</p><p> 和 VolumeId 二选一</p>
	VolumeName *string `json:"VolumeName,omitnil,omitempty" name:"VolumeName"`
}

func (r *DeleteVolumeRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteVolumeRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "VolumeId")
	delete(f, "VolumeName")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteVolumeRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteVolumeResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteVolumeResponse struct {
	*tchttp.BaseResponse
	Response *DeleteVolumeResponseParams `json:"Response"`
}

func (r *DeleteVolumeResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteVolumeResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteVolumeTemplateRequestParams struct {
	// <p>稳定 VolumeTemplate ID，格式 volt-xxxxxxxx</p>
	VolumeTemplateId *string `json:"VolumeTemplateId,omitnil,omitempty" name:"VolumeTemplateId"`

	// <p>Template 名称 </p><p>和 VolumeTemplateId 二选一</p>
	VolumeTemplateName *string `json:"VolumeTemplateName,omitnil,omitempty" name:"VolumeTemplateName"`
}

type DeleteVolumeTemplateRequest struct {
	*tchttp.BaseRequest
	
	// <p>稳定 VolumeTemplate ID，格式 volt-xxxxxxxx</p>
	VolumeTemplateId *string `json:"VolumeTemplateId,omitnil,omitempty" name:"VolumeTemplateId"`

	// <p>Template 名称 </p><p>和 VolumeTemplateId 二选一</p>
	VolumeTemplateName *string `json:"VolumeTemplateName,omitnil,omitempty" name:"VolumeTemplateName"`
}

func (r *DeleteVolumeTemplateRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteVolumeTemplateRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "VolumeTemplateId")
	delete(f, "VolumeTemplateName")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteVolumeTemplateRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteVolumeTemplateResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteVolumeTemplateResponse struct {
	*tchttp.BaseResponse
	Response *DeleteVolumeTemplateResponseParams `json:"Response"`
}

func (r *DeleteVolumeTemplateResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteVolumeTemplateResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type Deployment struct {
	// <p>Deployment 稳定 ID，格式为 dpl- 加 8 位小写 base36 字符。</p>
	DeploymentId *string `json:"DeploymentId,omitnil,omitempty" name:"DeploymentId"`

	// <p>唯一且创建后不可修改的名称，必须符合 DNS-1123 命名规范。</p>
	DeploymentName *string `json:"DeploymentName,omitnil,omitempty" name:"DeploymentName"`

	// <p>用于关联 Sandbox Tool 的标识，格式为 sdt- 加 8 位小写 base36 字符。</p>
	ToolId *string `json:"ToolId,omitnil,omitempty" name:"ToolId"`

	// <p>完整的活跃容量配置。</p>
	ScalingConfiguration *ScalingConfiguration `json:"ScalingConfiguration,omitnil,omitempty" name:"ScalingConfiguration"`

	// <p>完整的空闲生命周期配置。</p>
	LifecycleConfiguration *LifecycleConfiguration `json:"LifecycleConfiguration,omitnil,omitempty" name:"LifecycleConfiguration"`

	// <p>可选 Affinity 配置；未启用时省略。</p>
	AffinityConfiguration *AffinityConfiguration `json:"AffinityConfiguration,omitnil,omitempty" name:"AffinityConfiguration"`

	// <p>Deployment 控制面状态。</p><p>枚举值：</p><ul><li>ACTIVE：入口可用。</li><li>DELETING：入口已关闭并正在异步删除。</li><li>DELETE_FAILED：最近一次异步删除失败，可再次调用 DeleteDeployment。</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>DELETE_FAILED 状态下 1..1024 个 UTF-8 字节的安全失败摘要，格式为 {Code}[.{SubCode}]: {Message}；其他状态省略。</p>
	StatusReason *string `json:"StatusReason,omitnil,omitempty" name:"StatusReason"`

	// <p>创建时间，UTC、秒精度 RFC3339 格式。</p>
	CreatedTime *string `json:"CreatedTime,omitnil,omitempty" name:"CreatedTime"`

	// <p>最近一次成功公共配置写入或 Deployment 状态迁移时间，UTC、秒精度 RFC3339 格式。</p>
	UpdatedTime *string `json:"UpdatedTime,omitnil,omitempty" name:"UpdatedTime"`

	// <p>标签</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`
}

// Predefined struct for user
type DescribeAPIKeyListRequestParams struct {

}

type DescribeAPIKeyListRequest struct {
	*tchttp.BaseRequest
	
}

func (r *DescribeAPIKeyListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAPIKeyListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAPIKeyListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAPIKeyListResponseParams struct {
	// API密钥简略信息列表。
	APIKeySet []*APIKeyInfo `json:"APIKeySet,omitnil,omitempty" name:"APIKeySet"`

	// 列表中API密钥数量
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAPIKeyListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAPIKeyListResponseParams `json:"Response"`
}

func (r *DescribeAPIKeyListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAPIKeyListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAsyncTaskRequestParams struct {
	// <p>异步任务 ID。查询变配结果时，传入 ResizeSandboxInstance 返回的 ResizeTaskId。未传入时须同时指定 TaskType 和 ResourceId。</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>异步任务类型。沙箱实例变配使用 SANDBOX_INSTANCE_RESIZE。按实例查询时须同时指定 ResourceId。</p>
	TaskType *string `json:"TaskType,omitnil,omitempty" name:"TaskType"`

	// <p>任务关联的资源 ID。查询沙箱实例变配任务时填写实例 ID，并指定 TaskType。未指定 TaskId 时返回该实例最近一次变配任务。</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`
}

type DescribeAsyncTaskRequest struct {
	*tchttp.BaseRequest
	
	// <p>异步任务 ID。查询变配结果时，传入 ResizeSandboxInstance 返回的 ResizeTaskId。未传入时须同时指定 TaskType 和 ResourceId。</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>异步任务类型。沙箱实例变配使用 SANDBOX_INSTANCE_RESIZE。按实例查询时须同时指定 ResourceId。</p>
	TaskType *string `json:"TaskType,omitnil,omitempty" name:"TaskType"`

	// <p>任务关联的资源 ID。查询沙箱实例变配任务时填写实例 ID，并指定 TaskType。未指定 TaskId 时返回该实例最近一次变配任务。</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`
}

func (r *DescribeAsyncTaskRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAsyncTaskRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TaskId")
	delete(f, "TaskType")
	delete(f, "ResourceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAsyncTaskRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAsyncTaskResponseParams struct {
	// <p>任务状态。NOT_FOUND 表示未找到匹配任务，PROCESSING 表示处理中，SUCCEEDED 表示成功，FAILED 表示失败。失败时可查看 AsyncTask.Error。</p>
	TaskStatus *string `json:"TaskStatus,omitnil,omitempty" name:"TaskStatus"`

	// <p>匹配的异步任务信息。TaskStatus 为 NOT_FOUND 时不返回此字段。</p>
	AsyncTask *AsyncTask `json:"AsyncTask,omitnil,omitempty" name:"AsyncTask"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAsyncTaskResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAsyncTaskResponseParams `json:"Response"`
}

func (r *DescribeAsyncTaskResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAsyncTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDeploymentListRequestParams struct {
	// <p>分页偏移量，默认 0，必须大于等于 0。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>分页返回数量，默认 20，范围 1..200。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>查询过滤条件。</p><p>Filter.Name 枚举值：</p><ul><li>deployment-id：按 DeploymentId 精确匹配</li><li>deployment-name：按 DeploymentName 精确匹配</li><li>deployment-name-like：按 DeploymentName 进行普通文本包含匹配，%、_ 等字符没有通配语义</li><li>tool-id：按 ToolId 精确匹配</li><li>status：按 Deployment 状态精确匹配，支持 ACTIVE、DELETING、DELETE_FAILED</li></ul><p>所有匹配均区分大小写。不同 Filter 之间为 AND，同一 Filter 的 Values 之间为 OR。</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

type DescribeDeploymentListRequest struct {
	*tchttp.BaseRequest
	
	// <p>分页偏移量，默认 0，必须大于等于 0。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>分页返回数量，默认 20，范围 1..200。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>查询过滤条件。</p><p>Filter.Name 枚举值：</p><ul><li>deployment-id：按 DeploymentId 精确匹配</li><li>deployment-name：按 DeploymentName 精确匹配</li><li>deployment-name-like：按 DeploymentName 进行普通文本包含匹配，%、_ 等字符没有通配语义</li><li>tool-id：按 ToolId 精确匹配</li><li>status：按 Deployment 状态精确匹配，支持 ACTIVE、DELETING、DELETE_FAILED</li></ul><p>所有匹配均区分大小写。不同 Filter 之间为 AND，同一 Filter 的 Values 之间为 OR。</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

func (r *DescribeDeploymentListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDeploymentListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Filters")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDeploymentListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDeploymentListResponseParams struct {
	// <p>当前页完整 Deployment；无匹配时为空数组。</p>
	DeploymentSet []*Deployment `json:"DeploymentSet,omitnil,omitempty" name:"DeploymentSet"`

	// <p>应用 Filters 后、分页前的结果总数。</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDeploymentListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDeploymentListResponseParams `json:"Response"`
}

func (r *DescribeDeploymentListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDeploymentListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDeploymentRequestParams struct {
	// <p>待查询的 Deployment ID。</p>
	DeploymentId *string `json:"DeploymentId,omitnil,omitempty" name:"DeploymentId"`
}

type DescribeDeploymentRequest struct {
	*tchttp.BaseRequest
	
	// <p>待查询的 Deployment ID。</p>
	DeploymentId *string `json:"DeploymentId,omitnil,omitempty" name:"DeploymentId"`
}

func (r *DescribeDeploymentRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDeploymentRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DeploymentId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDeploymentRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDeploymentResponseParams struct {
	// <p>完整 Deployment。</p>
	Deployment *Deployment `json:"Deployment,omitnil,omitempty" name:"Deployment"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDeploymentResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDeploymentResponseParams `json:"Response"`
}

func (r *DescribeDeploymentResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDeploymentResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeEventCenterEventsRequestParams struct {
	// <p>事件筛选条件，用于按事件来源、对象、类型、级别及工具等信息查询事件。</p><p>入参限制：最多支持 12 个筛选条件，同名筛选条件不可重复；每个条件支持 1～20 个值，每个值非空且不超过 256 字节。</p><p>支持的筛选字段：Source、ObjectType、ObjectId、EventType、EventLevel、Reason、EventId、ToolId、ToolType、Message。</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>查询开始时间，包含该时间点。</p><p>参数格式：RFC3339 格式，例如 2026-10-23T13:28:00Z。</p><p>入参限制：必须早于 EndTime，且不能早于当前时间前 7 天。</p><p>默认值：不传时默认为 EndTime 前 1 小时。</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>查询结束时间，不包含该时间点。</p><p>参数格式：RFC3339 格式，例如 2026-10-23T14:28:00Z。</p><p>入参限制：必须晚于 StartTime，不应晚于当前时间。</p><p>默认值：不传时默认为当前时间。</p><p>查询范围为 [StartTime, EndTime)。</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>分页偏移量。</p><p>取值范围：[0, 10000]</p><p>默认值：0</p><p>Raw 模式按去重后的事件分页，Aggregate 模式按聚合结果分页。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>单次返回的最大结果条数。</p><p>取值范围：[1, 100]</p><p>默认值：10</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>事件结果的时间排序方向。</p><p>枚举值：</p><ul><li>Asc： 按时间升序排列，较早的事件在前。</li><li>Desc： 按时间降序排列，较新的事件在前。默认值。</li></ul><p>默认值：Desc</p><p>Raw 模式按事件发生时间排序；Aggregate 模式按聚合结果最近发生时间排序。</p>
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// <p>事件查询模式。</p><p>枚举值：</p><ul><li>Raw： 明细模式，返回去重后的事件明细。默认值。</li><li>Aggregate： 聚合模式，返回聚合结果及事件数量、首次和最近发生时间；生命周期事件仍逐条展示。</li></ul><p>默认值：Raw</p><p>Raw 返回去重后的事件明细；Aggregate 返回聚合结果。</p>
	Mode *string `json:"Mode,omitnil,omitempty" name:"Mode"`
}

type DescribeEventCenterEventsRequest struct {
	*tchttp.BaseRequest
	
	// <p>事件筛选条件，用于按事件来源、对象、类型、级别及工具等信息查询事件。</p><p>入参限制：最多支持 12 个筛选条件，同名筛选条件不可重复；每个条件支持 1～20 个值，每个值非空且不超过 256 字节。</p><p>支持的筛选字段：Source、ObjectType、ObjectId、EventType、EventLevel、Reason、EventId、ToolId、ToolType、Message。</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>查询开始时间，包含该时间点。</p><p>参数格式：RFC3339 格式，例如 2026-10-23T13:28:00Z。</p><p>入参限制：必须早于 EndTime，且不能早于当前时间前 7 天。</p><p>默认值：不传时默认为 EndTime 前 1 小时。</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>查询结束时间，不包含该时间点。</p><p>参数格式：RFC3339 格式，例如 2026-10-23T14:28:00Z。</p><p>入参限制：必须晚于 StartTime，不应晚于当前时间。</p><p>默认值：不传时默认为当前时间。</p><p>查询范围为 [StartTime, EndTime)。</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>分页偏移量。</p><p>取值范围：[0, 10000]</p><p>默认值：0</p><p>Raw 模式按去重后的事件分页，Aggregate 模式按聚合结果分页。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>单次返回的最大结果条数。</p><p>取值范围：[1, 100]</p><p>默认值：10</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>事件结果的时间排序方向。</p><p>枚举值：</p><ul><li>Asc： 按时间升序排列，较早的事件在前。</li><li>Desc： 按时间降序排列，较新的事件在前。默认值。</li></ul><p>默认值：Desc</p><p>Raw 模式按事件发生时间排序；Aggregate 模式按聚合结果最近发生时间排序。</p>
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// <p>事件查询模式。</p><p>枚举值：</p><ul><li>Raw： 明细模式，返回去重后的事件明细。默认值。</li><li>Aggregate： 聚合模式，返回聚合结果及事件数量、首次和最近发生时间；生命周期事件仍逐条展示。</li></ul><p>默认值：Raw</p><p>Raw 返回去重后的事件明细；Aggregate 返回聚合结果。</p>
	Mode *string `json:"Mode,omitnil,omitempty" name:"Mode"`
}

func (r *DescribeEventCenterEventsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeEventCenterEventsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Filters")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Order")
	delete(f, "Mode")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeEventCenterEventsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeEventCenterEventsResponseParams struct {
	// <p>本次查询返回的事件明细或聚合结果列表。无匹配结果时返回空数组。</p>
	Events []*EventItem `json:"Events,omitnil,omitempty" name:"Events"`

	// <p>符合查询条件的结果总数，不受 Offset 和 Limit 影响。Raw 模式为去重后的事件总数，Aggregate 模式为聚合结果总数。</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>本次查询实际使用的开始时间，RFC3339 格式，包含该时间点。</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>本次查询实际使用的结束时间，RFC3339 格式，不包含该时间点。</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>本次查询实际使用的模式。</p><p>枚举值：</p><ul><li>Raw： 明细模式。</li><li>Aggregate： 聚合模式。</li></ul>
	Mode *string `json:"Mode,omitnil,omitempty" name:"Mode"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeEventCenterEventsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeEventCenterEventsResponseParams `json:"Response"`
}

func (r *DescribeEventCenterEventsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeEventCenterEventsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeEventsRequestParams struct {
	// <p>会话所属空间 ID。</p>
	SpaceId *string `json:"SpaceId,omitnil,omitempty" name:"SpaceId"`

	// <p>用户 ID。可通过调用方业务系统接口获取。</p>
	UserId *string `json:"UserId,omitnil,omitempty" name:"UserId"`

	// <p>会话 ID。可通过 CreateSession 或 DescribeSessions 接口获取。</p>
	SessionId *string `json:"SessionId,omitnil,omitempty" name:"SessionId"`

	// <p>Agent ID。可选。</p>
	//
	// Deprecated: AgentId is deprecated.
	AgentId *string `json:"AgentId,omitnil,omitempty" name:"AgentId"`

	// <p>事件作者。取值示例：user、assistant、tool。</p>
	Author *string `json:"Author,omitnil,omitempty" name:"Author"`

	// <p>起始时间，仅返回该时间之后的事件，使用 RFC3339 格式，最大长度 64 字符。</p>
	AfterTimestamp *string `json:"AfterTimestamp,omitnil,omitempty" name:"AfterTimestamp"`

	// <p>分页偏移量，默认为 0。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>返回数量，默认为 50，最大值为 200。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeEventsRequest struct {
	*tchttp.BaseRequest
	
	// <p>会话所属空间 ID。</p>
	SpaceId *string `json:"SpaceId,omitnil,omitempty" name:"SpaceId"`

	// <p>用户 ID。可通过调用方业务系统接口获取。</p>
	UserId *string `json:"UserId,omitnil,omitempty" name:"UserId"`

	// <p>会话 ID。可通过 CreateSession 或 DescribeSessions 接口获取。</p>
	SessionId *string `json:"SessionId,omitnil,omitempty" name:"SessionId"`

	// <p>Agent ID。可选。</p>
	AgentId *string `json:"AgentId,omitnil,omitempty" name:"AgentId"`

	// <p>事件作者。取值示例：user、assistant、tool。</p>
	Author *string `json:"Author,omitnil,omitempty" name:"Author"`

	// <p>起始时间，仅返回该时间之后的事件，使用 RFC3339 格式，最大长度 64 字符。</p>
	AfterTimestamp *string `json:"AfterTimestamp,omitnil,omitempty" name:"AfterTimestamp"`

	// <p>分页偏移量，默认为 0。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>返回数量，默认为 50，最大值为 200。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeEventsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeEventsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "SpaceId")
	delete(f, "UserId")
	delete(f, "SessionId")
	delete(f, "AgentId")
	delete(f, "Author")
	delete(f, "AfterTimestamp")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeEventsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeEventsResponseParams struct {
	// <p>事件列表。</p>
	Events []*EventInfo `json:"Events,omitnil,omitempty" name:"Events"`

	// <p>符合条件的事件总数。</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeEventsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeEventsResponseParams `json:"Response"`
}

func (r *DescribeEventsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeEventsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeGPUResourceGroupsRequestParams struct {
	// 过滤条件，最多 10 项，Name 不可重复，每项 Values 为 1–10 个值。不同 Name 为 AND、同一 Values 为 OR。支持 resource-group-id（精确 ID）、resource-group-name（精确名称）、resource-group-name-like（普通文本子串，% 和 _ 不作为通配符）、gpu-type、gpu-num、cpu、memory。ID/GPUType 最多 64 字节，名称最多 128 字节；gpu-num 为正整数字符串，cpu/memory 为正数字符串，单位核/GiB。
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 分页偏移量，默认为 0，必须大于等于 0。
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 每页条数，省略或传 0 时取 100；非零取值范围 1–500。
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeGPUResourceGroupsRequest struct {
	*tchttp.BaseRequest
	
	// 过滤条件，最多 10 项，Name 不可重复，每项 Values 为 1–10 个值。不同 Name 为 AND、同一 Values 为 OR。支持 resource-group-id（精确 ID）、resource-group-name（精确名称）、resource-group-name-like（普通文本子串，% 和 _ 不作为通配符）、gpu-type、gpu-num、cpu、memory。ID/GPUType 最多 64 字节，名称最多 128 字节；gpu-num 为正整数字符串，cpu/memory 为正数字符串，单位核/GiB。
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 分页偏移量，默认为 0，必须大于等于 0。
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 每页条数，省略或传 0 时取 100；非零取值范围 1–500。
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeGPUResourceGroupsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeGPUResourceGroupsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeGPUResourceGroupsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeGPUResourceGroupsResponseParams struct {
	// 匹配的资源组列表；无匹配时为 []。
	ResourceGroups []*GPUResourceGroup `json:"ResourceGroups,omitnil,omitempty" name:"ResourceGroups"`

	// 匹配的资源组总数，分页前计算。
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeGPUResourceGroupsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeGPUResourceGroupsResponseParams `json:"Response"`
}

func (r *DescribeGPUResourceGroupsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeGPUResourceGroupsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeGPUResourceSpecsRequestParams struct {
	// <p>GPU 类型标识，例如 5090d；指定时必须同时提供 CPU、Memory、GPUNum。</p>
	GPUType *string `json:"GPUType,omitnil,omitempty" name:"GPUType"`

	// <p>CPU 核数，必须为正数；与 GPUType、Memory、GPUNum 同时提供。</p>
	CPU *uint64 `json:"CPU,omitnil,omitempty" name:"CPU"`

	// <p>主机内存 GiB，必须为正数；与 GPUType、CPU、GPUNum 同时提供。</p>
	Memory *uint64 `json:"Memory,omitnil,omitempty" name:"Memory"`

	// <p>单台 GPU 卡数，必须为正整数；与 GPUType、CPU、Memory 同时提供。</p>
	GPUNum *uint64 `json:"GPUNum,omitnil,omitempty" name:"GPUNum"`

	// <p>分页偏移量，默认为 0，必须大于等于 0。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>每页条数，省略或传 0 时取 100；非零取值范围 1–500。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeGPUResourceSpecsRequest struct {
	*tchttp.BaseRequest
	
	// <p>GPU 类型标识，例如 5090d；指定时必须同时提供 CPU、Memory、GPUNum。</p>
	GPUType *string `json:"GPUType,omitnil,omitempty" name:"GPUType"`

	// <p>CPU 核数，必须为正数；与 GPUType、Memory、GPUNum 同时提供。</p>
	CPU *uint64 `json:"CPU,omitnil,omitempty" name:"CPU"`

	// <p>主机内存 GiB，必须为正数；与 GPUType、CPU、GPUNum 同时提供。</p>
	Memory *uint64 `json:"Memory,omitnil,omitempty" name:"Memory"`

	// <p>单台 GPU 卡数，必须为正整数；与 GPUType、CPU、Memory 同时提供。</p>
	GPUNum *uint64 `json:"GPUNum,omitnil,omitempty" name:"GPUNum"`

	// <p>分页偏移量，默认为 0，必须大于等于 0。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>每页条数，省略或传 0 时取 100；非零取值范围 1–500。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeGPUResourceSpecsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeGPUResourceSpecsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GPUType")
	delete(f, "CPU")
	delete(f, "Memory")
	delete(f, "GPUNum")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeGPUResourceSpecsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeGPUResourceSpecsResponseParams struct {
	// <p>可售规格与额度列表；无可售规格时为 []。</p>
	GPUResourceSpecSet []*GPUResourceSpec `json:"GPUResourceSpecSet,omitnil,omitempty" name:"GPUResourceSpecSet"`

	// <p>筛选后、分页前的总数。</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeGPUResourceSpecsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeGPUResourceSpecsResponseParams `json:"Response"`
}

func (r *DescribeGPUResourceSpecsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeGPUResourceSpecsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeGPUResourcesRequestParams struct {
	// <p>按资源组 ID 过滤，可省略，最多 64 字节。</p>
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// <p>按GPU资源 ID 过滤，最多 500 个，每个为非空字符串且最多 64 字节；值之间为 OR，与其他条件为 AND。</p>
	ResourceIds []*string `json:"ResourceIds,omitnil,omitempty" name:"ResourceIds"`

	// <p>按GPU状态过滤，可省略。大小写敏感：Delivering、Active、Isolated、Destroying。</p>
	State *string `json:"State,omitnil,omitempty" name:"State"`

	// <p>按占用状态过滤，可省略。大小写敏感：Idle、Allocating、InUse、Returning、Unavailable。</p>
	AllocationState *string `json:"AllocationState,omitnil,omitempty" name:"AllocationState"`

	// <p>分页偏移量，默认为 0，必须大于等于 0。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>每页条数，省略或传 0 时取 100；非零取值范围 1–500。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeGPUResourcesRequest struct {
	*tchttp.BaseRequest
	
	// <p>按资源组 ID 过滤，可省略，最多 64 字节。</p>
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// <p>按GPU资源 ID 过滤，最多 500 个，每个为非空字符串且最多 64 字节；值之间为 OR，与其他条件为 AND。</p>
	ResourceIds []*string `json:"ResourceIds,omitnil,omitempty" name:"ResourceIds"`

	// <p>按GPU状态过滤，可省略。大小写敏感：Delivering、Active、Isolated、Destroying。</p>
	State *string `json:"State,omitnil,omitempty" name:"State"`

	// <p>按占用状态过滤，可省略。大小写敏感：Idle、Allocating、InUse、Returning、Unavailable。</p>
	AllocationState *string `json:"AllocationState,omitnil,omitempty" name:"AllocationState"`

	// <p>分页偏移量，默认为 0，必须大于等于 0。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>每页条数，省略或传 0 时取 100；非零取值范围 1–500。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeGPUResourcesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeGPUResourcesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ResourceGroupId")
	delete(f, "ResourceIds")
	delete(f, "State")
	delete(f, "AllocationState")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeGPUResourcesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeGPUResourcesResponseParams struct {
	// <p>GPU 资源列表；每台一条，无匹配时为 []。</p>
	Resources []*GPUResource `json:"Resources,omitnil,omitempty" name:"Resources"`

	// <p>筛选后、分页前的总数。</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeGPUResourcesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeGPUResourcesResponseParams `json:"Response"`
}

func (r *DescribeGPUResourcesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeGPUResourcesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribePreCacheImageCleanupPolicyListRequestParams struct {
	// <p>策略 ID 列表</p><p>入参限制：最多 100 个，每个 1～64 字符；指定时 Offset、Limit、Filters 不生效，不存在或已删除的 ID 被忽略</p>
	CleanupPolicyIds []*string `json:"CleanupPolicyIds,omitnil,omitempty" name:"CleanupPolicyIds"`

	// <p>过滤器</p><p>入参限制：Filter={Name:String,Values:String[]}；最多 10 个 Filter，每个 Filter 的 Name 和 Values 必填，Values 最多 10 个、每个最多 255 字符</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>偏移值</p><p>默认值：0</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>返回数量限制</p><p>取值范围：[1, 100]</p><p>默认值：20</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribePreCacheImageCleanupPolicyListRequest struct {
	*tchttp.BaseRequest
	
	// <p>策略 ID 列表</p><p>入参限制：最多 100 个，每个 1～64 字符；指定时 Offset、Limit、Filters 不生效，不存在或已删除的 ID 被忽略</p>
	CleanupPolicyIds []*string `json:"CleanupPolicyIds,omitnil,omitempty" name:"CleanupPolicyIds"`

	// <p>过滤器</p><p>入参限制：Filter={Name:String,Values:String[]}；最多 10 个 Filter，每个 Filter 的 Name 和 Values 必填，Values 最多 10 个、每个最多 255 字符</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>偏移值</p><p>默认值：0</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>返回数量限制</p><p>取值范围：[1, 100]</p><p>默认值：20</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribePreCacheImageCleanupPolicyListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribePreCacheImageCleanupPolicyListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "CleanupPolicyIds")
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribePreCacheImageCleanupPolicyListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribePreCacheImageCleanupPolicyListResponseParams struct {
	// <p>清理策略集合</p>
	CleanupPolicySet []*PreCacheImageCleanupPolicy `json:"CleanupPolicySet,omitnil,omitempty" name:"CleanupPolicySet"`

	// <p>返回策略数</p><p>单位：个</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribePreCacheImageCleanupPolicyListResponse struct {
	*tchttp.BaseResponse
	Response *DescribePreCacheImageCleanupPolicyListResponseParams `json:"Response"`
}

func (r *DescribePreCacheImageCleanupPolicyListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribePreCacheImageCleanupPolicyListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribePreCacheImageListRequestParams struct {
	// <p>查询过滤条件。支持 pre-cache-image-id、image、image-digest、image-registry-type、status 和 source-type。</p><p>入参限制：最多传入 10 项。仅普通镜像支持 pre-cache-image-repository-id，镜像卷不支持该条件。</p><p>不同条件之间为“且”，同一条件的多个取值之间为“或”。image 按前缀匹配，不传 status 时返回所有状态。</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>返回数据列数</p><p>取值范围：[1, 100]</p><p>默认值：20</p>
	MaxResults *int64 `json:"MaxResults,omitnil,omitempty" name:"MaxResults"`

	// <p>NextToken是每个页面唯一的分页令牌。使用返回的令牌再次调用以检索下一页。需要保持所有其他参数不变。</p>
	NextToken *string `json:"NextToken,omitnil,omitempty" name:"NextToken"`

	// <p>默认 false；仅控制是否返回精确总数</p>
	NeedTotalCount *bool `json:"NeedTotalCount,omitnil,omitempty" name:"NeedTotalCount"`

	// <p>返回数量</p><p>取值范围：[1, 100]</p><p>默认值：20</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>普通分页的起始偏移量</p><p>默认值：0</p><p>取值为非负整数，查询镜像卷时最大为 20000。与 Limit 配合使用，不能与 MaxResults 或 NextToken 同时使用。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>预热资源类型</p><p>枚举值：</p><ul><li>image： 普通镜像</li><li>image_volume： 镜像卷</li></ul><p>默认值：image</p><p>查询镜像卷时请指定 image_volume。一次仅查询一种资源。</p>
	PreCacheType *string `json:"PreCacheType,omitnil,omitempty" name:"PreCacheType"`
}

type DescribePreCacheImageListRequest struct {
	*tchttp.BaseRequest
	
	// <p>查询过滤条件。支持 pre-cache-image-id、image、image-digest、image-registry-type、status 和 source-type。</p><p>入参限制：最多传入 10 项。仅普通镜像支持 pre-cache-image-repository-id，镜像卷不支持该条件。</p><p>不同条件之间为“且”，同一条件的多个取值之间为“或”。image 按前缀匹配，不传 status 时返回所有状态。</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>返回数据列数</p><p>取值范围：[1, 100]</p><p>默认值：20</p>
	MaxResults *int64 `json:"MaxResults,omitnil,omitempty" name:"MaxResults"`

	// <p>NextToken是每个页面唯一的分页令牌。使用返回的令牌再次调用以检索下一页。需要保持所有其他参数不变。</p>
	NextToken *string `json:"NextToken,omitnil,omitempty" name:"NextToken"`

	// <p>默认 false；仅控制是否返回精确总数</p>
	NeedTotalCount *bool `json:"NeedTotalCount,omitnil,omitempty" name:"NeedTotalCount"`

	// <p>返回数量</p><p>取值范围：[1, 100]</p><p>默认值：20</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>普通分页的起始偏移量</p><p>默认值：0</p><p>取值为非负整数，查询镜像卷时最大为 20000。与 Limit 配合使用，不能与 MaxResults 或 NextToken 同时使用。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>预热资源类型</p><p>枚举值：</p><ul><li>image： 普通镜像</li><li>image_volume： 镜像卷</li></ul><p>默认值：image</p><p>查询镜像卷时请指定 image_volume。一次仅查询一种资源。</p>
	PreCacheType *string `json:"PreCacheType,omitnil,omitempty" name:"PreCacheType"`
}

func (r *DescribePreCacheImageListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribePreCacheImageListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Filters")
	delete(f, "MaxResults")
	delete(f, "NextToken")
	delete(f, "NeedTotalCount")
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "PreCacheType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribePreCacheImageListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribePreCacheImageListResponseParams struct {
	// <p>镜像预热总数</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>镜像预热列表</p>
	PreCacheImageList []*PreCacheImage `json:"PreCacheImageList,omitnil,omitempty" name:"PreCacheImageList"`

	// <p>如果NextToken返回非空字符串 ，表示还有更多可用结果。 NextToken是每个页面唯一的分页令牌。使用返回的令牌再次调用以检索下一页。需要保持所有其他参数不变。</p>
	NextToken *string `json:"NextToken,omitnil,omitempty" name:"NextToken"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribePreCacheImageListResponse struct {
	*tchttp.BaseResponse
	Response *DescribePreCacheImageListResponseParams `json:"Response"`
}

func (r *DescribePreCacheImageListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribePreCacheImageListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribePreCacheImageTaskRequestParams struct {
	// <p>镜像地址</p>
	Image *string `json:"Image,omitnil,omitempty" name:"Image"`

	// <p>镜像仓库类型：<code>enterprise</code>、<code>personal</code>、<code>custom</code> 。</p><p>枚举值：</p><ul><li>enterprise： tcr 企业容器镜像服务</li><li>personal： ccr 个人容器镜像服务</li></ul>
	ImageRegistryType *string `json:"ImageRegistryType,omitnil,omitempty" name:"ImageRegistryType"`

	// <p>镜像 Digest</p>
	ImageDigest *string `json:"ImageDigest,omitnil,omitempty" name:"ImageDigest"`

	// <p>预热资源 ID。普通镜像以 pcimg- 开头，镜像卷以 pcvol- 开头。</p><p>查询镜像卷时须指定 PreCacheType 为 image_volume。按 ID 查询时不可同时传入 Image、ImageDigest、ImageRegistryType、Scopes 或 ImageRegistryConfig。</p>
	PreCacheImageId *string `json:"PreCacheImageId,omitnil,omitempty" name:"PreCacheImageId"`

	// <p>镜像预热类型</p><p>枚举值：</p><ul><li>image： 镜像预热</li><li>image_volume： 镜像卷预热</li></ul><p>默认值：image</p>
	PreCacheType *string `json:"PreCacheType,omitnil,omitempty" name:"PreCacheType"`
}

type DescribePreCacheImageTaskRequest struct {
	*tchttp.BaseRequest
	
	// <p>镜像地址</p>
	Image *string `json:"Image,omitnil,omitempty" name:"Image"`

	// <p>镜像仓库类型：<code>enterprise</code>、<code>personal</code>、<code>custom</code> 。</p><p>枚举值：</p><ul><li>enterprise： tcr 企业容器镜像服务</li><li>personal： ccr 个人容器镜像服务</li></ul>
	ImageRegistryType *string `json:"ImageRegistryType,omitnil,omitempty" name:"ImageRegistryType"`

	// <p>镜像 Digest</p>
	ImageDigest *string `json:"ImageDigest,omitnil,omitempty" name:"ImageDigest"`

	// <p>预热资源 ID。普通镜像以 pcimg- 开头，镜像卷以 pcvol- 开头。</p><p>查询镜像卷时须指定 PreCacheType 为 image_volume。按 ID 查询时不可同时传入 Image、ImageDigest、ImageRegistryType、Scopes 或 ImageRegistryConfig。</p>
	PreCacheImageId *string `json:"PreCacheImageId,omitnil,omitempty" name:"PreCacheImageId"`

	// <p>镜像预热类型</p><p>枚举值：</p><ul><li>image： 镜像预热</li><li>image_volume： 镜像卷预热</li></ul><p>默认值：image</p>
	PreCacheType *string `json:"PreCacheType,omitnil,omitempty" name:"PreCacheType"`
}

func (r *DescribePreCacheImageTaskRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribePreCacheImageTaskRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Image")
	delete(f, "ImageRegistryType")
	delete(f, "ImageDigest")
	delete(f, "PreCacheImageId")
	delete(f, "PreCacheType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribePreCacheImageTaskRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribePreCacheImageTaskResponseParams struct {
	// <p>镜像地址</p>
	Image *string `json:"Image,omitnil,omitempty" name:"Image"`

	// <p>镜像 Digest</p>
	ImageDigest *string `json:"ImageDigest,omitnil,omitempty" name:"ImageDigest"`

	// <p>镜像仓库类型：<code>enterprise</code>、<code>personal</code>。</p>
	ImageRegistryType *string `json:"ImageRegistryType,omitnil,omitempty" name:"ImageRegistryType"`

	// <p>普通镜像或镜像卷的预热状态。</p><p>枚举值：</p><ul><li>Pending： 等待预热</li><li>Processing： 预热中</li><li>Success： 预热成功</li><li>Failed： 预热失败</li><li>Cancelled： 已取消</li><li>Deleted： 已删除或已卸载</li><li>Isolated： 已隔离，仅适用于普通镜像</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>镜像预热状态描述</p>
	Message *string `json:"Message,omitnil,omitempty" name:"Message"`

	// <p>镜像预热创建时间</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>预热资源 ID。普通镜像以 pcimg- 开头，镜像卷以 pcvol- 开头。</p><p>命中已登记的预热资源时返回。仅按镜像参数查到尚未登记的结果时，不返回此字段。</p>
	PreCacheImageId *string `json:"PreCacheImageId,omitnil,omitempty" name:"PreCacheImageId"`

	// <p>镜像预热资源的来源类型，取值为 EXPLICIT、AUTO</p><p>枚举值：</p><ul><li>EXPLICIT： 手动创建</li><li>AUTO： 自动创建</li><li>TCR_AUTO： TCR自动预热</li></ul>
	SourceType *string `json:"SourceType,omitnil,omitempty" name:"SourceType"`

	// <p>镜像预热存储大小</p><p>单位：Byte</p>
	CachedImageSizeBytes *int64 `json:"CachedImageSizeBytes,omitnil,omitempty" name:"CachedImageSizeBytes"`

	// <p>镜像预热完成时间</p>
	ReadyTime *string `json:"ReadyTime,omitnil,omitempty" name:"ReadyTime"`

	// <p>该预热镜像最近一次被沙箱实例使用时间</p>
	LastUsedTime *string `json:"LastUsedTime,omitnil,omitempty" name:"LastUsedTime"`

	// <p>镜像预热闲置清理时间</p><p>枚举值：</p><ul><li>inherit： 继承账号配置的自动清理策略</li><li>0： 永不自动清理</li><li>正整数加 m/h/d： 空闲相应时间后自动清理</li></ul>
	IdleTTL *string `json:"IdleTTL,omitnil,omitempty" name:"IdleTTL"`

	// <p>预计过期清理时间</p>
	ExpireTime *string `json:"ExpireTime,omitnil,omitempty" name:"ExpireTime"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribePreCacheImageTaskResponse struct {
	*tchttp.BaseResponse
	Response *DescribePreCacheImageTaskResponseParams `json:"Response"`
}

func (r *DescribePreCacheImageTaskResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribePreCacheImageTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeQuotaOverviewRequestParams struct {
	// <p>分页偏移量，从 0 开始，默认值为 0，必须大于等于 0。</p><p>单位：偏移量</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>每页返回的配额组数量</p><p>单位：个</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>配额组过滤条件</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

type DescribeQuotaOverviewRequest struct {
	*tchttp.BaseRequest
	
	// <p>分页偏移量，从 0 开始，默认值为 0，必须大于等于 0。</p><p>单位：偏移量</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>每页返回的配额组数量</p><p>单位：个</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>配额组过滤条件</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

func (r *DescribeQuotaOverviewRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeQuotaOverviewRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Filters")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeQuotaOverviewRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeQuotaOverviewResponseParams struct {
	// <p>主账号配额上限及全账号当前用量</p>
	AccountQuotaOverview *AccountQuotaOverview `json:"AccountQuotaOverview,omitnil,omitempty" name:"AccountQuotaOverview"`

	// <p>当前分页下的配额组配额与用量列表。没有数据时返回空数组。</p>
	QuotaGroupSet []*QuotaGroupOverview `json:"QuotaGroupSet,omitnil,omitempty" name:"QuotaGroupSet"`

	// <p>满足过滤条件的配额组总数，不受当前分页大小影响。</p><p>单位：个</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>本次查询完成时间，格式为 RFC3339</p>
	DataTime *string `json:"DataTime,omitnil,omitempty" name:"DataTime"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeQuotaOverviewResponse struct {
	*tchttp.BaseResponse
	Response *DescribeQuotaOverviewResponseParams `json:"Response"`
}

func (r *DescribeQuotaOverviewResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeQuotaOverviewResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRegistryAuditLogListRequestParams struct {
	// <p>父 Registry ID。</p>
	RegistryId *string `json:"RegistryId,omitnil,omitempty" name:"RegistryId"`

	// <p>Record ID。</p>
	RecordId *string `json:"RecordId,omitnil,omitempty" name:"RecordId"`

	// <p>Version ID；仅过滤 Version 维度动作，可选。</p>
	VersionId *string `json:"VersionId,omitnil,omitempty" name:"VersionId"`

	// <p>Action 精确过滤（如 <code>record.version.create</code>），可选。</p>
	ActionFilter *string `json:"ActionFilter,omitnil,omitempty" name:"ActionFilter"`

	// <p>发起者过滤（主账号 UIN 或子账号 UIN），可选。</p>
	Actor *string `json:"Actor,omitnil,omitempty" name:"Actor"`

	// <p>起始时间；ISO 8601，可选。</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>结束时间；ISO 8601，可选。</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>分页起始偏移，默认 0。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>分页条数，默认 20，最大 100。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeRegistryAuditLogListRequest struct {
	*tchttp.BaseRequest
	
	// <p>父 Registry ID。</p>
	RegistryId *string `json:"RegistryId,omitnil,omitempty" name:"RegistryId"`

	// <p>Record ID。</p>
	RecordId *string `json:"RecordId,omitnil,omitempty" name:"RecordId"`

	// <p>Version ID；仅过滤 Version 维度动作，可选。</p>
	VersionId *string `json:"VersionId,omitnil,omitempty" name:"VersionId"`

	// <p>Action 精确过滤（如 <code>record.version.create</code>），可选。</p>
	ActionFilter *string `json:"ActionFilter,omitnil,omitempty" name:"ActionFilter"`

	// <p>发起者过滤（主账号 UIN 或子账号 UIN），可选。</p>
	Actor *string `json:"Actor,omitnil,omitempty" name:"Actor"`

	// <p>起始时间；ISO 8601，可选。</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>结束时间；ISO 8601，可选。</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>分页起始偏移，默认 0。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>分页条数，默认 20，最大 100。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeRegistryAuditLogListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRegistryAuditLogListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "RegistryId")
	delete(f, "RecordId")
	delete(f, "VersionId")
	delete(f, "ActionFilter")
	delete(f, "Actor")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeRegistryAuditLogListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRegistryAuditLogListResponseParams struct {
	// <p>Record 维度的审计日志。</p>
	AuditLogSet []*CloudAuditLog `json:"AuditLogSet,omitnil,omitempty" name:"AuditLogSet"`

	// <p>符合条件的总数。</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeRegistryAuditLogListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeRegistryAuditLogListResponseParams `json:"Response"`
}

func (r *DescribeRegistryAuditLogListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRegistryAuditLogListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRegistryListRequestParams struct {
	// <p>分页起始偏移，默认 0。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>分页条数，默认 20，最大 100。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>过滤条件。Name 支持：<code>name</code>/<code>search</code>（模糊）、<code>archived</code>/<code>status</code>（true/false/all）、<code>tag-key</code> 和 <code>tag:&lt;key&gt;</code>；最多 6 个标签过滤组，每个标签过滤组最多 10 个 Values，同 Key 多值为 OR，不同 Key 为 AND。</p>
	Filters []*CloudFilter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

type DescribeRegistryListRequest struct {
	*tchttp.BaseRequest
	
	// <p>分页起始偏移，默认 0。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>分页条数，默认 20，最大 100。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>过滤条件。Name 支持：<code>name</code>/<code>search</code>（模糊）、<code>archived</code>/<code>status</code>（true/false/all）、<code>tag-key</code> 和 <code>tag:&lt;key&gt;</code>；最多 6 个标签过滤组，每个标签过滤组最多 10 个 Values，同 Key 多值为 OR，不同 Key 为 AND。</p>
	Filters []*CloudFilter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

func (r *DescribeRegistryListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRegistryListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Filters")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeRegistryListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRegistryListResponseParams struct {
	// <p>Registry 对象数组。</p>
	RegistrySet []*CloudRegistry `json:"RegistrySet,omitnil,omitempty" name:"RegistrySet"`

	// <p>符合条件的总数。</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeRegistryListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeRegistryListResponseParams `json:"Response"`
}

func (r *DescribeRegistryListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRegistryListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRegistryRecordListRequestParams struct {
	// <p>RegistryId 必填。大写常量 MARKETPLACE 表示服务端主 YAML marketplace.registry_ids 配置的工具市场；真实 reg-xxx 表示具体 Registry。省略、空字符串、null 或其他大小写均拒绝。市场读取要求已认证身份，只返回配置来源内未删除、已审批的可读版本，文件还须 READY 和有效制品；不回退私有目录。</p>
	RegistryId *string `json:"RegistryId,omitnil,omitempty" name:"RegistryId"`

	// <p>分页起始偏移，默认 0。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>分页条数，默认 20，最大 100。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>过滤条件。支持 Filter.Name：<code>name</code>/<code>search</code>（按 Record Name 模糊搜索）；其他名称返回 <code>InvalidParameter.Filters.Name</code>。</p>
	Filters []*CloudFilter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

type DescribeRegistryRecordListRequest struct {
	*tchttp.BaseRequest
	
	// <p>RegistryId 必填。大写常量 MARKETPLACE 表示服务端主 YAML marketplace.registry_ids 配置的工具市场；真实 reg-xxx 表示具体 Registry。省略、空字符串、null 或其他大小写均拒绝。市场读取要求已认证身份，只返回配置来源内未删除、已审批的可读版本，文件还须 READY 和有效制品；不回退私有目录。</p>
	RegistryId *string `json:"RegistryId,omitnil,omitempty" name:"RegistryId"`

	// <p>分页起始偏移，默认 0。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>分页条数，默认 20，最大 100。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>过滤条件。支持 Filter.Name：<code>name</code>/<code>search</code>（按 Record Name 模糊搜索）；其他名称返回 <code>InvalidParameter.Filters.Name</code>。</p>
	Filters []*CloudFilter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

func (r *DescribeRegistryRecordListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRegistryRecordListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "RegistryId")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Filters")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeRegistryRecordListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRegistryRecordListResponseParams struct {
	// <p>Record 对象数组。</p>
	RecordSet []*CloudRecord `json:"RecordSet,omitnil,omitempty" name:"RecordSet"`

	// <p>符合条件的总数。</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeRegistryRecordListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeRegistryRecordListResponseParams `json:"Response"`
}

func (r *DescribeRegistryRecordListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRegistryRecordListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRegistryRecordRequestParams struct {
	// <p>RegistryId 必填。大写常量 MARKETPLACE 表示服务端主 YAML marketplace.registry_ids 配置的工具市场；真实 reg-xxx 表示具体 Registry。省略、空字符串、null 或其他大小写均拒绝。市场读取要求已认证身份，只返回配置来源内未删除、已审批的可读版本，文件还须 READY 和有效制品；不回退私有目录。</p>
	RegistryId *string `json:"RegistryId,omitnil,omitempty" name:"RegistryId"`

	// <p>Record ID。</p>
	RecordId *string `json:"RecordId,omitnil,omitempty" name:"RecordId"`

	// <p>Version ID，与 Label 互斥。指定时返回该 Version；均省略时等价于 Label=stable。</p>
	VersionId *string `json:"VersionId,omitnil,omitempty" name:"VersionId"`

	// <p>Label 名称，与 VersionId 互斥。指定时返回 Label 当前指向的 Version；均省略时等价于 stable。</p>
	Label *string `json:"Label,omitnil,omitempty" name:"Label"`
}

type DescribeRegistryRecordRequest struct {
	*tchttp.BaseRequest
	
	// <p>RegistryId 必填。大写常量 MARKETPLACE 表示服务端主 YAML marketplace.registry_ids 配置的工具市场；真实 reg-xxx 表示具体 Registry。省略、空字符串、null 或其他大小写均拒绝。市场读取要求已认证身份，只返回配置来源内未删除、已审批的可读版本，文件还须 READY 和有效制品；不回退私有目录。</p>
	RegistryId *string `json:"RegistryId,omitnil,omitempty" name:"RegistryId"`

	// <p>Record ID。</p>
	RecordId *string `json:"RecordId,omitnil,omitempty" name:"RecordId"`

	// <p>Version ID，与 Label 互斥。指定时返回该 Version；均省略时等价于 Label=stable。</p>
	VersionId *string `json:"VersionId,omitnil,omitempty" name:"VersionId"`

	// <p>Label 名称，与 VersionId 互斥。指定时返回 Label 当前指向的 Version；均省略时等价于 stable。</p>
	Label *string `json:"Label,omitnil,omitempty" name:"Label"`
}

func (r *DescribeRegistryRecordRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRegistryRecordRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "RegistryId")
	delete(f, "RecordId")
	delete(f, "VersionId")
	delete(f, "Label")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeRegistryRecordRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRegistryRecordResponseParams struct {
	// <p>Record 元数据和全部 Label。</p>
	Record *CloudRecord `json:"Record,omitnil,omitempty" name:"Record"`

	// <p>根据 VersionId / Label 解析得到的完整 Version。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Version *CloudRecordVersion `json:"Version,omitnil,omitempty" name:"Version"`

	// <p>解析方式：DEFAULT_STABLE / LABEL / VERSION_ID。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ResolvedBy *string `json:"ResolvedBy,omitnil,omitempty" name:"ResolvedBy"`

	// <p>通过 Label 解析（ResolvedBy=LABEL 或 DEFAULT_STABLE）时返回该 Label 名称，例如 stable。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ResolvedLabel *string `json:"ResolvedLabel,omitnil,omitempty" name:"ResolvedLabel"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeRegistryRecordResponse struct {
	*tchttp.BaseResponse
	Response *DescribeRegistryRecordResponseParams `json:"Response"`
}

func (r *DescribeRegistryRecordResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRegistryRecordResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRegistryRecordVersionListRequestParams struct {
	// <p>父 Registry ID，与 RecordId 同时省略或为空字符串时使用市场查询；两者均非空时使用普通查询。</p><p>市场查询仅返回服务端 marketplace.registry_ids 配置来源的未删除资产的 APPROVED 版本；文件还需 READY 且制品可用。普通查询保持 AppID 隔离和原 CAM 权限，即使显式指定官方 Registry 也按普通权限处理。仅一个 ID 非空返回 InvalidParameter。</p>
	RegistryId *string `json:"RegistryId,omitnil,omitempty" name:"RegistryId"`

	// <p>Record ID。市场和普通 Registry 查询均可省略，提供时仅查询该 Record 的版本。</p><p>省略时查询 RegistryId 所选范围内的可读版本。查询各 Record 的稳定版本时显式传 Filters 的 label=stable。</p>
	RecordId *string `json:"RecordId,omitnil,omitempty" name:"RecordId"`

	// <p>分页起始偏移，默认 0。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>分页条数，默认 20，最大 100。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>过滤条件。两种模式默认支持 label、search、descriptor_type、supported_harness_engine、supported_harness_version、metadata. 前缀、status、source_type；record_id 和 version_id 仅支持市场模式。</p><p>同 key 多值 OR，不同 key AND。supported_harness_engine 与 supported_harness_version 必须同时提供，分别对 HarnessEngine 和 HarnessEngineVersion 区分大小写精确匹配，并命中 SupportedHarnessVersions 中同一个对象；禁止跨元素组合，未声明兼容性时不匹配，只提供其中一个返回 InvalidParameter.Filters。search 仅允许单个关键词，匹配 Record 名称或描述；label 匹配当前绑定版本。metadata. 后完整小写文本作为顶层 key，按字符串值精确匹配，不解析嵌套路径。status 支持 PREPARING/PENDING_APPROVAL/APPROVED/REJECTED/CANCELED；source_type 支持 MANUAL/URL_IMPORT/TAR_PACKAGE/FILE。未知或重复 key、空 Values、非法值拒绝。无 Filters 不默认 stable，市场默认浏览显式传 label=stable；筛选不能扩大可读范围。</p>
	Filters []*CloudFilter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

type DescribeRegistryRecordVersionListRequest struct {
	*tchttp.BaseRequest
	
	// <p>父 Registry ID，与 RecordId 同时省略或为空字符串时使用市场查询；两者均非空时使用普通查询。</p><p>市场查询仅返回服务端 marketplace.registry_ids 配置来源的未删除资产的 APPROVED 版本；文件还需 READY 且制品可用。普通查询保持 AppID 隔离和原 CAM 权限，即使显式指定官方 Registry 也按普通权限处理。仅一个 ID 非空返回 InvalidParameter。</p>
	RegistryId *string `json:"RegistryId,omitnil,omitempty" name:"RegistryId"`

	// <p>Record ID。市场和普通 Registry 查询均可省略，提供时仅查询该 Record 的版本。</p><p>省略时查询 RegistryId 所选范围内的可读版本。查询各 Record 的稳定版本时显式传 Filters 的 label=stable。</p>
	RecordId *string `json:"RecordId,omitnil,omitempty" name:"RecordId"`

	// <p>分页起始偏移，默认 0。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>分页条数，默认 20，最大 100。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>过滤条件。两种模式默认支持 label、search、descriptor_type、supported_harness_engine、supported_harness_version、metadata. 前缀、status、source_type；record_id 和 version_id 仅支持市场模式。</p><p>同 key 多值 OR，不同 key AND。supported_harness_engine 与 supported_harness_version 必须同时提供，分别对 HarnessEngine 和 HarnessEngineVersion 区分大小写精确匹配，并命中 SupportedHarnessVersions 中同一个对象；禁止跨元素组合，未声明兼容性时不匹配，只提供其中一个返回 InvalidParameter.Filters。search 仅允许单个关键词，匹配 Record 名称或描述；label 匹配当前绑定版本。metadata. 后完整小写文本作为顶层 key，按字符串值精确匹配，不解析嵌套路径。status 支持 PREPARING/PENDING_APPROVAL/APPROVED/REJECTED/CANCELED；source_type 支持 MANUAL/URL_IMPORT/TAR_PACKAGE/FILE。未知或重复 key、空 Values、非法值拒绝。无 Filters 不默认 stable，市场默认浏览显式传 label=stable；筛选不能扩大可读范围。</p>
	Filters []*CloudFilter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

func (r *DescribeRegistryRecordVersionListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRegistryRecordVersionListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "RegistryId")
	delete(f, "RecordId")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Filters")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeRegistryRecordVersionListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRegistryRecordVersionListResponseParams struct {
	// <p>筛选和分页后的版本数组。普通模式指定 RecordId 时按 Revision 降序，普通跨 Record 查询与市场查询均按 CreateTime 降序、VersionId 升序。</p><p>市场模式只返回公开字段。支持此版本契约的后端返回 SupportedHarnessVersions 和 Metadata 数组，未设置时返回空数组。Metadata 的每项由字符串 Name 和 Value 组成。无匹配时返回空数组。</p>
	VersionSet []*CloudRecordVersion `json:"VersionSet,omitnil,omitempty" name:"VersionSet"`

	// <p>符合条件的总数。</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeRegistryRecordVersionListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeRegistryRecordVersionListResponseParams `json:"Response"`
}

func (r *DescribeRegistryRecordVersionListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRegistryRecordVersionListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRegistryRequestParams struct {
	// <p>Registry ID。</p>
	RegistryId *string `json:"RegistryId,omitnil,omitempty" name:"RegistryId"`
}

type DescribeRegistryRequest struct {
	*tchttp.BaseRequest
	
	// <p>Registry ID。</p>
	RegistryId *string `json:"RegistryId,omitnil,omitempty" name:"RegistryId"`
}

func (r *DescribeRegistryRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRegistryRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "RegistryId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeRegistryRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRegistryResponseParams struct {
	// <p>Registry 详情。</p>
	Registry *CloudRegistry `json:"Registry,omitnil,omitempty" name:"Registry"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeRegistryResponse struct {
	*tchttp.BaseResponse
	Response *DescribeRegistryResponseParams `json:"Response"`
}

func (r *DescribeRegistryResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRegistryResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSandboxInstanceListRequestParams struct {
	// <p>沙箱实例ID列表，指定要查询的实例。如果为空则查询所有实例。最大支持100个ID</p>
	InstanceIds []*string `json:"InstanceIds,omitnil,omitempty" name:"InstanceIds"`

	// <p>沙箱工具ID，指定时查询该沙箱模板下的实例，为空则查询所有沙箱模板的实例</p>
	ToolId *string `json:"ToolId,omitnil,omitempty" name:"ToolId"`

	// <p>偏移量，默认为0</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>返回数量，默认为20，最大值为100</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>过滤条件</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>每次调用返回的最大结果数。如果查询返回的时候有NextToken返回，您可以使用NextToken值获取更多页结果， 当NextToke返回空或者返回的结果数量小于MaxResults时，表示没有更多数据了。允许的最大页面大小为 100。</p>
	MaxResults *int64 `json:"MaxResults,omitnil,omitempty" name:"MaxResults"`

	// <p>如果NextToken返回非空字符串 ，表示还有更多可用结果。 NextToken是每个页面唯一的分页令牌。使用返回的令牌再次调用以检索下一页。需要保持所有其他参数不变。每个分页令牌在 24 小时后过期。</p>
	NextToken *string `json:"NextToken,omitnil,omitempty" name:"NextToken"`

	// <p>是否返回符合当前查询条件的沙箱实例总数，仅在使用 MaxResults/NextToken 分页时生效。设置为 true 时，首次请求（NextToken 为空）计算并返回精确的 TotalCount；后续使用 NextToken 翻页时返回首次请求计算的 TotalCount，分页期间该值保持不变。重新发起不带 NextToken 的请求时将重新计算。使用 NextToken 翻页时，本参数及其他查询参数必须与首次请求保持一致。默认值为 false，此时 TotalCount 返回 0。</p>
	NeedTotalCount *bool `json:"NeedTotalCount,omitnil,omitempty" name:"NeedTotalCount"`
}

type DescribeSandboxInstanceListRequest struct {
	*tchttp.BaseRequest
	
	// <p>沙箱实例ID列表，指定要查询的实例。如果为空则查询所有实例。最大支持100个ID</p>
	InstanceIds []*string `json:"InstanceIds,omitnil,omitempty" name:"InstanceIds"`

	// <p>沙箱工具ID，指定时查询该沙箱模板下的实例，为空则查询所有沙箱模板的实例</p>
	ToolId *string `json:"ToolId,omitnil,omitempty" name:"ToolId"`

	// <p>偏移量，默认为0</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>返回数量，默认为20，最大值为100</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>过滤条件</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>每次调用返回的最大结果数。如果查询返回的时候有NextToken返回，您可以使用NextToken值获取更多页结果， 当NextToke返回空或者返回的结果数量小于MaxResults时，表示没有更多数据了。允许的最大页面大小为 100。</p>
	MaxResults *int64 `json:"MaxResults,omitnil,omitempty" name:"MaxResults"`

	// <p>如果NextToken返回非空字符串 ，表示还有更多可用结果。 NextToken是每个页面唯一的分页令牌。使用返回的令牌再次调用以检索下一页。需要保持所有其他参数不变。每个分页令牌在 24 小时后过期。</p>
	NextToken *string `json:"NextToken,omitnil,omitempty" name:"NextToken"`

	// <p>是否返回符合当前查询条件的沙箱实例总数，仅在使用 MaxResults/NextToken 分页时生效。设置为 true 时，首次请求（NextToken 为空）计算并返回精确的 TotalCount；后续使用 NextToken 翻页时返回首次请求计算的 TotalCount，分页期间该值保持不变。重新发起不带 NextToken 的请求时将重新计算。使用 NextToken 翻页时，本参数及其他查询参数必须与首次请求保持一致。默认值为 false，此时 TotalCount 返回 0。</p>
	NeedTotalCount *bool `json:"NeedTotalCount,omitnil,omitempty" name:"NeedTotalCount"`
}

func (r *DescribeSandboxInstanceListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSandboxInstanceListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceIds")
	delete(f, "ToolId")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Filters")
	delete(f, "MaxResults")
	delete(f, "NextToken")
	delete(f, "NeedTotalCount")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeSandboxInstanceListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSandboxInstanceListResponseParams struct {
	// <p>沙箱实例列表</p>
	InstanceSet []*SandboxInstance `json:"InstanceSet,omitnil,omitempty" name:"InstanceSet"`

	// <p>符合条件的实例总数</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>如果NextToken返回非空字符串 ，表示还有更多可用结果。 NextToken是每个页面唯一的分页令牌。使用返回的令牌再次调用以检索下一页。需要保持所有其他参数不变。每个分页令牌在 24 小时后过期。</p>
	NextToken *string `json:"NextToken,omitnil,omitempty" name:"NextToken"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeSandboxInstanceListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeSandboxInstanceListResponseParams `json:"Response"`
}

func (r *DescribeSandboxInstanceListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSandboxInstanceListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSandboxInstancesRequestParams struct {
	// <p>沙箱实例ID列表，指定要查询的实例。如果为空则查询所有实例。最大支持100个ID</p>
	InstanceIds []*string `json:"InstanceIds,omitnil,omitempty" name:"InstanceIds"`
}

type DescribeSandboxInstancesRequest struct {
	*tchttp.BaseRequest
	
	// <p>沙箱实例ID列表，指定要查询的实例。如果为空则查询所有实例。最大支持100个ID</p>
	InstanceIds []*string `json:"InstanceIds,omitnil,omitempty" name:"InstanceIds"`
}

func (r *DescribeSandboxInstancesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSandboxInstancesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeSandboxInstancesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSandboxInstancesResponseParams struct {
	// <p>沙箱实例列表</p>
	InstanceSet []*SandboxInstance `json:"InstanceSet,omitnil,omitempty" name:"InstanceSet"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeSandboxInstancesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeSandboxInstancesResponseParams `json:"Response"`
}

func (r *DescribeSandboxInstancesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSandboxInstancesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSandboxSnapshotListRequestParams struct {
	// <p>待查询的沙箱快照 ID 列表</p>
	SnapshotIds []*string `json:"SnapshotIds,omitnil,omitempty" name:"SnapshotIds"`

	// <p>过滤条件</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>偏移量，与 NextToken 参数互斥</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>返回数量上限</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>分页偏移 token，与 Offset 参数互斥</p>
	NextToken *string `json:"NextToken,omitnil,omitempty" name:"NextToken"`

	// <p>每次调用返回的最大结果数。如果查询返回的时候有NextToken返回，您可以使用NextToken值获取更多页结果， 当NextToke返回空或者返回的结果数量小于MaxResults时，表示没有更多数据了。允许的最大页面大小为 100。</p>
	MaxResults *int64 `json:"MaxResults,omitnil,omitempty" name:"MaxResults"`
}

type DescribeSandboxSnapshotListRequest struct {
	*tchttp.BaseRequest
	
	// <p>待查询的沙箱快照 ID 列表</p>
	SnapshotIds []*string `json:"SnapshotIds,omitnil,omitempty" name:"SnapshotIds"`

	// <p>过滤条件</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>偏移量，与 NextToken 参数互斥</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>返回数量上限</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>分页偏移 token，与 Offset 参数互斥</p>
	NextToken *string `json:"NextToken,omitnil,omitempty" name:"NextToken"`

	// <p>每次调用返回的最大结果数。如果查询返回的时候有NextToken返回，您可以使用NextToken值获取更多页结果， 当NextToke返回空或者返回的结果数量小于MaxResults时，表示没有更多数据了。允许的最大页面大小为 100。</p>
	MaxResults *int64 `json:"MaxResults,omitnil,omitempty" name:"MaxResults"`
}

func (r *DescribeSandboxSnapshotListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSandboxSnapshotListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "SnapshotIds")
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "NextToken")
	delete(f, "MaxResults")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeSandboxSnapshotListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSandboxSnapshotListResponseParams struct {
	// <p>查询到的沙箱快照列表</p>
	SnapshotSet []*SandboxSnapshot `json:"SnapshotSet,omitnil,omitempty" name:"SnapshotSet"`

	// <p>查询到的沙箱快照数量</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>分页偏移 token，可用于下一次查询</p>
	NextToken *string `json:"NextToken,omitnil,omitempty" name:"NextToken"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeSandboxSnapshotListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeSandboxSnapshotListResponseParams `json:"Response"`
}

func (r *DescribeSandboxSnapshotListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSandboxSnapshotListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSandboxToolListRequestParams struct {
	// 沙箱工具ID列表，指定要查询的工具。如果为空则查询所有工具。最大支持100个ID
	ToolIds []*string `json:"ToolIds,omitnil,omitempty" name:"ToolIds"`

	// 偏移量，默认为0
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 返回数量，默认为20，最大值为100
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 过滤条件。支持 access-policy-id 按关联的访问策略 ID 反向查询；其他过滤条件沿用沙箱工具列表接口约定。
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

type DescribeSandboxToolListRequest struct {
	*tchttp.BaseRequest
	
	// 沙箱工具ID列表，指定要查询的工具。如果为空则查询所有工具。最大支持100个ID
	ToolIds []*string `json:"ToolIds,omitnil,omitempty" name:"ToolIds"`

	// 偏移量，默认为0
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 返回数量，默认为20，最大值为100
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 过滤条件。支持 access-policy-id 按关联的访问策略 ID 反向查询；其他过滤条件沿用沙箱工具列表接口约定。
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

func (r *DescribeSandboxToolListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSandboxToolListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ToolIds")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Filters")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeSandboxToolListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSandboxToolListResponseParams struct {
	// 沙箱工具列表
	SandboxToolSet []*SandboxTool `json:"SandboxToolSet,omitnil,omitempty" name:"SandboxToolSet"`

	// 符合条件的沙箱工具总数
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeSandboxToolListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeSandboxToolListResponseParams `json:"Response"`
}

func (r *DescribeSandboxToolListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSandboxToolListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSessionRequestParams struct {
	// <p>会话所属空间 ID。</p>
	SpaceId *string `json:"SpaceId,omitnil,omitempty" name:"SpaceId"`

	// <p>用户 ID。可通过调用方业务系统接口获取。</p>
	UserId *string `json:"UserId,omitnil,omitempty" name:"UserId"`

	// <p>会话 ID。可通过 CreateSession 或 DescribeSessions 接口获取。</p>
	SessionId *string `json:"SessionId,omitnil,omitempty" name:"SessionId"`

	// <p>Agent ID。可选。</p>
	//
	// Deprecated: AgentId is deprecated.
	AgentId *string `json:"AgentId,omitnil,omitempty" name:"AgentId"`

	// <p>返回最近事件数量，默认为 0，最大值为 200。</p>
	NumRecentEvents *int64 `json:"NumRecentEvents,omitnil,omitempty" name:"NumRecentEvents"`

	// <p>事件起始时间，RFC3339 格式，最大长度 64 字符。</p>
	AfterTimestamp *string `json:"AfterTimestamp,omitnil,omitempty" name:"AfterTimestamp"`
}

type DescribeSessionRequest struct {
	*tchttp.BaseRequest
	
	// <p>会话所属空间 ID。</p>
	SpaceId *string `json:"SpaceId,omitnil,omitempty" name:"SpaceId"`

	// <p>用户 ID。可通过调用方业务系统接口获取。</p>
	UserId *string `json:"UserId,omitnil,omitempty" name:"UserId"`

	// <p>会话 ID。可通过 CreateSession 或 DescribeSessions 接口获取。</p>
	SessionId *string `json:"SessionId,omitnil,omitempty" name:"SessionId"`

	// <p>Agent ID。可选。</p>
	AgentId *string `json:"AgentId,omitnil,omitempty" name:"AgentId"`

	// <p>返回最近事件数量，默认为 0，最大值为 200。</p>
	NumRecentEvents *int64 `json:"NumRecentEvents,omitnil,omitempty" name:"NumRecentEvents"`

	// <p>事件起始时间，RFC3339 格式，最大长度 64 字符。</p>
	AfterTimestamp *string `json:"AfterTimestamp,omitnil,omitempty" name:"AfterTimestamp"`
}

func (r *DescribeSessionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSessionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "SpaceId")
	delete(f, "UserId")
	delete(f, "SessionId")
	delete(f, "AgentId")
	delete(f, "NumRecentEvents")
	delete(f, "AfterTimestamp")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeSessionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSessionResponseParams struct {
	// <p>会话信息。</p>
	Session *SessionInfo `json:"Session,omitnil,omitempty" name:"Session"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeSessionResponse struct {
	*tchttp.BaseResponse
	Response *DescribeSessionResponseParams `json:"Response"`
}

func (r *DescribeSessionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSessionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSessionSpaceRequestParams struct {
	// <p>需要查询的会话空间唯一标识。</p><p>入参限制：必填，不能为空。</p><p>可通过 CreateSessionSpace 或 DescribeSessionSpaces 获取，不应自行构造。</p>
	SpaceId *string `json:"SpaceId,omitnil,omitempty" name:"SpaceId"`
}

type DescribeSessionSpaceRequest struct {
	*tchttp.BaseRequest
	
	// <p>需要查询的会话空间唯一标识。</p><p>入参限制：必填，不能为空。</p><p>可通过 CreateSessionSpace 或 DescribeSessionSpaces 获取，不应自行构造。</p>
	SpaceId *string `json:"SpaceId,omitnil,omitempty" name:"SpaceId"`
}

func (r *DescribeSessionSpaceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSessionSpaceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "SpaceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeSessionSpaceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSessionSpaceResponseParams struct {
	// <p>查询到的会话空间信息。</p>
	SessionSpace *SessionSpaceInfo `json:"SessionSpace,omitnil,omitempty" name:"SessionSpace"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeSessionSpaceResponse struct {
	*tchttp.BaseResponse
	Response *DescribeSessionSpaceResponseParams `json:"Response"`
}

func (r *DescribeSessionSpaceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSessionSpaceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSessionSpacesRequestParams struct {
	// <p>分页查询的起始偏移量。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>单次分页查询返回的会话空间数量。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>会话空间筛选条件列表，支持按空间 ID 精确匹配、名称精确或模糊匹配、描述模糊匹配。同一 Filter 内多个 Values 之间为 OR，不同 Filter 之间为 AND。不传或传空数组时不增加筛选限制。</p><p>入参限制：Filter.Name 支持 space-id、name、name-like、description-like，不可重复。name 与 name-like 不可同时提供。Values 不可为空数组，筛选值不可为空或纯空白。匹配区分大小写，包含匹配中的 %、_ 按普通字符处理，不具有通配含义。</p><p>例如 Name 为 name-like，Values 为 [&quot;客服&quot;,&quot;测试&quot;]，表示查询名称包含“客服”或“测试”的会话空间。</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

type DescribeSessionSpacesRequest struct {
	*tchttp.BaseRequest
	
	// <p>分页查询的起始偏移量。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>单次分页查询返回的会话空间数量。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>会话空间筛选条件列表，支持按空间 ID 精确匹配、名称精确或模糊匹配、描述模糊匹配。同一 Filter 内多个 Values 之间为 OR，不同 Filter 之间为 AND。不传或传空数组时不增加筛选限制。</p><p>入参限制：Filter.Name 支持 space-id、name、name-like、description-like，不可重复。name 与 name-like 不可同时提供。Values 不可为空数组，筛选值不可为空或纯空白。匹配区分大小写，包含匹配中的 %、_ 按普通字符处理，不具有通配含义。</p><p>例如 Name 为 name-like，Values 为 [&quot;客服&quot;,&quot;测试&quot;]，表示查询名称包含“客服”或“测试”的会话空间。</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

func (r *DescribeSessionSpacesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSessionSpacesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Filters")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeSessionSpacesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSessionSpacesResponseParams struct {
	// <p>会话空间列表。</p>
	SessionSpaces []*SessionSpaceInfo `json:"SessionSpaces,omitnil,omitempty" name:"SessionSpaces"`

	// <p>满足查询条件的会话空间总数。</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeSessionSpacesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeSessionSpacesResponseParams `json:"Response"`
}

func (r *DescribeSessionSpacesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSessionSpacesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSessionsRequestParams struct {
	// <p>查询的会话空间 ID。</p>
	SpaceId *string `json:"SpaceId,omitnil,omitempty" name:"SpaceId"`

	// <p>Agent ID 列表，最多支持 100 个。</p>
	//
	// Deprecated: AgentIds is deprecated.
	AgentIds []*string `json:"AgentIds,omitnil,omitempty" name:"AgentIds"`

	// <p>用户 ID 列表，最多支持 100 个。</p>
	UserIds []*string `json:"UserIds,omitnil,omitempty" name:"UserIds"`

	// <p>分页偏移量，默认为 0。</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>返回数量，默认为 20，最大值为 100。</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>会话 ID 列表，最多支持 100 个。</p>
	SessionIds []*string `json:"SessionIds,omitnil,omitempty" name:"SessionIds"`

	// <p>会话筛选条件列表，支持 Metadata 精确匹配、标题精确匹配和标题模糊匹配。同一 Filter 内多个 Values 之间为 OR，不同 Filter 之间为 AND。不传或传空数组时不增加筛选限制。</p><p>入参限制：最多传入 10 个 Filter，每个 Filter 最多支持 100 个 Values。Filter.Name 不可重复，支持 metadata:MetadataKey、title、title-like；title 与 title-like 不可同时提供。标题筛选值不可为空或纯空白。匹配区分大小写，标题包含匹配中的 %、_ 按普通字符处理，不具有通配含义。</p><p>例如 Name 为 title-like，Values 为 [&quot;客服&quot;,&quot;测试&quot;]，表示查询标题包含“客服”或“测试”的会话。Name 为 metadata:env，Values 为 [&quot;dev&quot;,&quot;test&quot;]，表示按 Metadata env 的值精确筛选。标题条件与 Metadata、SessionIds、UserIds 筛选条件可组合使用，条件之间为 AND。筛选在分页前执行，TotalCount 为符合条件的会话总数。</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

type DescribeSessionsRequest struct {
	*tchttp.BaseRequest
	
	// <p>查询的会话空间 ID。</p>
	SpaceId *string `json:"SpaceId,omitnil,omitempty" name:"SpaceId"`

	// <p>Agent ID 列表，最多支持 100 个。</p>
	AgentIds []*string `json:"AgentIds,omitnil,omitempty" name:"AgentIds"`

	// <p>用户 ID 列表，最多支持 100 个。</p>
	UserIds []*string `json:"UserIds,omitnil,omitempty" name:"UserIds"`

	// <p>分页偏移量，默认为 0。</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>返回数量，默认为 20，最大值为 100。</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>会话 ID 列表，最多支持 100 个。</p>
	SessionIds []*string `json:"SessionIds,omitnil,omitempty" name:"SessionIds"`

	// <p>会话筛选条件列表，支持 Metadata 精确匹配、标题精确匹配和标题模糊匹配。同一 Filter 内多个 Values 之间为 OR，不同 Filter 之间为 AND。不传或传空数组时不增加筛选限制。</p><p>入参限制：最多传入 10 个 Filter，每个 Filter 最多支持 100 个 Values。Filter.Name 不可重复，支持 metadata:MetadataKey、title、title-like；title 与 title-like 不可同时提供。标题筛选值不可为空或纯空白。匹配区分大小写，标题包含匹配中的 %、_ 按普通字符处理，不具有通配含义。</p><p>例如 Name 为 title-like，Values 为 [&quot;客服&quot;,&quot;测试&quot;]，表示查询标题包含“客服”或“测试”的会话。Name 为 metadata:env，Values 为 [&quot;dev&quot;,&quot;test&quot;]，表示按 Metadata env 的值精确筛选。标题条件与 Metadata、SessionIds、UserIds 筛选条件可组合使用，条件之间为 AND。筛选在分页前执行，TotalCount 为符合条件的会话总数。</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

func (r *DescribeSessionsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSessionsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "SpaceId")
	delete(f, "AgentIds")
	delete(f, "UserIds")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "SessionIds")
	delete(f, "Filters")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeSessionsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSessionsResponseParams struct {
	// <p>符合条件的会话总数。</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>会话列表。</p>
	Sessions []*SessionInfo `json:"Sessions,omitnil,omitempty" name:"Sessions"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeSessionsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeSessionsResponseParams `json:"Response"`
}

func (r *DescribeSessionsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSessionsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeVolumeListRequestParams struct {
	// <p>数据卷 ID 精确过滤列表。</p><p>参数格式：数据卷 ID 以 vol- 开头，请使用创建或查询接口返回的完整 ID。</p><p>入参限制：最多 100 个 ID，单个 ID 最长 64 个字符。</p><p>VolumeIds 非空时优先按 ID 查询，VolumeNames 不参与过滤；Filters 仍然生效。</p>
	VolumeIds []*string `json:"VolumeIds,omitnil,omitempty" name:"VolumeIds"`

	// <p>数据卷名称精确过滤列表，名称在当前账号内解析。</p><p>入参限制：最多 100 个名称，单个名称最长 128 个字符。</p><p>仅在 VolumeIds 为空时按名称查询；Filters 仍然生效。</p>
	VolumeNames []*string `json:"VolumeNames,omitnil,omitempty" name:"VolumeNames"`

	// <p>数据卷过滤条件。支持 volume-name（数据卷名称）、status（状态）、volume-template-id（来源存储模板 ID）、tag-key（标签键）、tag-value（标签值）及 tag:标签键（指定标签键的值）。</p><p>入参限制：最多 10 个过滤条件；每个条件的 Name 最长 64 个字符，Values 为 1～10 项，单项最长 256 个字符。status 支持 CREATING、ACTIVE、DELETING、DELETED、FAILED。</p><p>不同过滤名称之间为 AND；同名过滤条件的 Values 合并去重，值之间为 OR。标签过滤对独立数据卷使用自身标签，对模板派生数据卷使用模板标签。</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>分页偏移量，从 0 开始。</p><p>默认值：0</p><p>取值须为非负整数。</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>单次返回的数据卷数量上限。</p><p>取值范围：[1, 100]</p><p>默认值：20</p><p>未传入或传入 0 时按默认值 20 处理。</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeVolumeListRequest struct {
	*tchttp.BaseRequest
	
	// <p>数据卷 ID 精确过滤列表。</p><p>参数格式：数据卷 ID 以 vol- 开头，请使用创建或查询接口返回的完整 ID。</p><p>入参限制：最多 100 个 ID，单个 ID 最长 64 个字符。</p><p>VolumeIds 非空时优先按 ID 查询，VolumeNames 不参与过滤；Filters 仍然生效。</p>
	VolumeIds []*string `json:"VolumeIds,omitnil,omitempty" name:"VolumeIds"`

	// <p>数据卷名称精确过滤列表，名称在当前账号内解析。</p><p>入参限制：最多 100 个名称，单个名称最长 128 个字符。</p><p>仅在 VolumeIds 为空时按名称查询；Filters 仍然生效。</p>
	VolumeNames []*string `json:"VolumeNames,omitnil,omitempty" name:"VolumeNames"`

	// <p>数据卷过滤条件。支持 volume-name（数据卷名称）、status（状态）、volume-template-id（来源存储模板 ID）、tag-key（标签键）、tag-value（标签值）及 tag:标签键（指定标签键的值）。</p><p>入参限制：最多 10 个过滤条件；每个条件的 Name 最长 64 个字符，Values 为 1～10 项，单项最长 256 个字符。status 支持 CREATING、ACTIVE、DELETING、DELETED、FAILED。</p><p>不同过滤名称之间为 AND；同名过滤条件的 Values 合并去重，值之间为 OR。标签过滤对独立数据卷使用自身标签，对模板派生数据卷使用模板标签。</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>分页偏移量，从 0 开始。</p><p>默认值：0</p><p>取值须为非负整数。</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>单次返回的数据卷数量上限。</p><p>取值范围：[1, 100]</p><p>默认值：20</p><p>未传入或传入 0 时按默认值 20 处理。</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeVolumeListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeVolumeListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "VolumeIds")
	delete(f, "VolumeNames")
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeVolumeListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeVolumeListResponseParams struct {
	// <p>当前分页中符合过滤条件且调用者有权限访问的数据卷列表。</p><p>按创建时间降序排列；创建时间相同时按数据卷 ID 降序排列。无匹配数据时返回空列表。</p>
	VolumeSet []*Volume `json:"VolumeSet,omitnil,omitempty" name:"VolumeSet"`

	// <p>符合过滤条件且调用者有权限访问的 Volume 总数</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeVolumeListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeVolumeListResponseParams `json:"Response"`
}

func (r *DescribeVolumeListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeVolumeListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeVolumeTemplateListRequestParams struct {
	// <p>VolumeTemplate ID 精确过滤列表，单次最多 100 个，格式为 volt-xxxxxxxx</p>
	VolumeTemplateIds []*string `json:"VolumeTemplateIds,omitnil,omitempty" name:"VolumeTemplateIds"`

	// <p>VolumeTemplate 名称精确过滤列表</p>
	VolumeTemplateNames []*string `json:"VolumeTemplateNames,omitnil,omitempty" name:"VolumeTemplateNames"`

	// <p>通用过滤条件；不同 Filter 之间为 AND，同一 Filter 的 Values 之间为 OR</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>分页偏移量，从 0 开始，默认值为 0</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>单次返回数量，默认值为 20，最大值为 100</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeVolumeTemplateListRequest struct {
	*tchttp.BaseRequest
	
	// <p>VolumeTemplate ID 精确过滤列表，单次最多 100 个，格式为 volt-xxxxxxxx</p>
	VolumeTemplateIds []*string `json:"VolumeTemplateIds,omitnil,omitempty" name:"VolumeTemplateIds"`

	// <p>VolumeTemplate 名称精确过滤列表</p>
	VolumeTemplateNames []*string `json:"VolumeTemplateNames,omitnil,omitempty" name:"VolumeTemplateNames"`

	// <p>通用过滤条件；不同 Filter 之间为 AND，同一 Filter 的 Values 之间为 OR</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>分页偏移量，从 0 开始，默认值为 0</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>单次返回数量，默认值为 20，最大值为 100</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeVolumeTemplateListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeVolumeTemplateListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "VolumeTemplateIds")
	delete(f, "VolumeTemplateNames")
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeVolumeTemplateListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeVolumeTemplateListResponseParams struct {
	// <p>模板列表</p>
	VolumeTemplateSet []*VolumeTemplate `json:"VolumeTemplateSet,omitnil,omitempty" name:"VolumeTemplateSet"`

	// <p>符合过滤条件且调用者有权限访问的 VolumeTemplate 总数</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeVolumeTemplateListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeVolumeTemplateListResponseParams `json:"Response"`
}

func (r *DescribeVolumeTemplateListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeVolumeTemplateListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type EnvVar struct {
	// 环境变量名
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 环境变量值
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

type EventActionsInfo struct {
	// 状态增量，JSON 字符串，最大长度 8192 字符。
	// 注意：此字段可能返回 null，表示取不到有效值。
	StateDelta *string `json:"StateDelta,omitnil,omitempty" name:"StateDelta"`
}

type EventContentInfo struct {
	// 角色，最大长度 64 字符。
	// 注意：此字段可能返回 null，表示取不到有效值。
	Role *string `json:"Role,omitnil,omitempty" name:"Role"`

	// 内容片段列表。
	// 注意：此字段可能返回 null，表示取不到有效值。
	Parts []*EventPartInfo `json:"Parts,omitnil,omitempty" name:"Parts"`
}

type EventInfo struct {
	// <p>事件 ID。为空时由服务生成。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	EventId *string `json:"EventId,omitnil,omitempty" name:"EventId"`

	// <p>调用 ID，最大长度 128 字符。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	InvocationId *string `json:"InvocationId,omitnil,omitempty" name:"InvocationId"`

	// <p>事件作者，最大长度 128 字符。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Author *string `json:"Author,omitnil,omitempty" name:"Author"`

	// <p>事件内容。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Content *EventContentInfo `json:"Content,omitnil,omitempty" name:"Content"`

	// <p>事件动作信息。StateDelta 为 JSON 对象字符串</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Actions *EventActionsInfo `json:"Actions,omitnil,omitempty" name:"Actions"`

	// <p>事件元数据。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Metadata *string `json:"Metadata,omitnil,omitempty" name:"Metadata"`

	// <p>事件扩展信息 JSON 对象字符串，最大长度 8192 字符。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Extensions *string `json:"Extensions,omitnil,omitempty" name:"Extensions"`

	// <p>错误码，最大长度 128 字符。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ErrorCode *string `json:"ErrorCode,omitnil,omitempty" name:"ErrorCode"`

	// <p>错误信息，最大长度 2048 字符。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ErrorMessage *string `json:"ErrorMessage,omitnil,omitempty" name:"ErrorMessage"`

	// <p>事件时间。</p>
	Timestamp *string `json:"Timestamp,omitnil,omitempty" name:"Timestamp"`
}

type EventItem struct {
	// <p>事件唯一标识，用于区分事件及识别重复投递。聚合模式下为该聚合结果代表事件的标识。</p>
	EventId *string `json:"EventId,omitnil,omitempty" name:"EventId"`

	// <p>事件来源。</p>
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`

	// <p>事件关联的对象类型。</p>
	ObjectType *string `json:"ObjectType,omitnil,omitempty" name:"ObjectType"`

	// <p>事件关联的对象 ID。</p>
	ObjectId *string `json:"ObjectId,omitnil,omitempty" name:"ObjectId"`

	// <p>事件级别。Normal 表示正常事件，Warning 表示告警事件。</p>
	EventLevel *string `json:"EventLevel,omitnil,omitempty" name:"EventLevel"`

	// <p>事件类型。</p>
	EventType *string `json:"EventType,omitnil,omitempty" name:"EventType"`

	// <p>事件原因标识，无原因信息时不返回。例如 Manual 表示通过停止接口主动停止，包括人工、脚本或 SDK 调用，不代表一定由人工操作。</p>
	Reason *string `json:"Reason,omitnil,omitempty" name:"Reason"`

	// <p>事件的说明文本。建议使用 EventType 和 Reason 判断事件类型及原因，不依赖说明文本进行业务判断。</p>
	Message *string `json:"Message,omitnil,omitempty" name:"Message"`

	// <p>事件扩展信息，以 JSON 字符串返回。当前 Sandbox 事件包含 ToolId、ToolType，以及可选的 ToolName。调用方需解析 JSON 字符串后读取扩展字段。</p>
	Extensions *string `json:"Extensions,omitnil,omitempty" name:"Extensions"`

	// <p>事件发生时间，RFC3339 格式。仅 Raw 模式返回。</p>
	OccurredAt *string `json:"OccurredAt,omitnil,omitempty" name:"OccurredAt"`

	// <p>当前查询范围内，该聚合结果包含的去重事件数。仅 Aggregate 模式返回。当前生命周期事件逐条展示，该值为 1。</p>
	Count *int64 `json:"Count,omitnil,omitempty" name:"Count"`

	// <p>当前查询范围内，该聚合结果中最早的事件发生时间，RFC3339 格式。仅 Aggregate 模式返回，不代表该对象历史上的首次事件时间。</p>
	FirstOccurredAt *string `json:"FirstOccurredAt,omitnil,omitempty" name:"FirstOccurredAt"`

	// <p>当前查询范围内，该聚合结果中最近的事件发生时间，RFC3339 格式。仅 Aggregate 模式返回，不代表该对象此后不会再发生事件。</p>
	LastOccurredAt *string `json:"LastOccurredAt,omitnil,omitempty" name:"LastOccurredAt"`
}

type EventPartInfo struct {
	// 文本内容，最大长度 8192 字符。
	// 注意：此字段可能返回 null，表示取不到有效值。
	Text *string `json:"Text,omitnil,omitempty" name:"Text"`

	// 是否为思考内容。
	// 注意：此字段可能返回 null，表示取不到有效值。
	Thought *bool `json:"Thought,omitnil,omitempty" name:"Thought"`

	// 工具调用信息，JSON 字符串，最大长度 8192 字符。
	// 注意：此字段可能返回 null，表示取不到有效值。
	FunctionCall *string `json:"FunctionCall,omitnil,omitempty" name:"FunctionCall"`

	// 工具返回信息，JSON 字符串，最大长度 8192 字符。
	// 注意：此字段可能返回 null，表示取不到有效值。
	FunctionResponse *string `json:"FunctionResponse,omitnil,omitempty" name:"FunctionResponse"`

	// 内联数据。
	// 注意：此字段可能返回 null，表示取不到有效值。
	InlineData *InlineDataInfo `json:"InlineData,omitnil,omitempty" name:"InlineData"`
}

type Filter struct {
	// 属性名称, 若存在多个Filter时，Filter间的关系为逻辑与（AND）关系。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 属性值, 若同一个Filter存在多个Values，同一Filter下Values间的关系为逻辑或（OR）关系。
	Values []*string `json:"Values,omitnil,omitempty" name:"Values"`
}

type GPUResource struct {
	// <p>GPU 资源 ID，与沙箱 InstanceId、底层 VM ID 不同。</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>所属 GPU 资源组 ID。</p>
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// <p>GPU资源状态，大小写敏感：Delivering（准备中）、Active（已生效）、Isolated（已隔离）、Destroying（释放中）。不返回 Destroyed 和补偿完成的 Failed。</p>
	State *string `json:"State,omitnil,omitempty" name:"State"`

	// <p>占用状态，大小写敏感：Idle（可领取）、Allocating（领取中）、InUse（使用中）、Returning（归还中）、Unavailable（暂不可用）。不能根据 InstanceId 是否存在判断是否空闲。</p>
	AllocationState *string `json:"AllocationState,omitnil,omitempty" name:"AllocationState"`

	// <p>已绑定的最终 AGS 沙箱实例 ID；尚未绑定或未占用时可能不返回。</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>生效时间，未生效时可能不返回。</p>
	ActiveAt *string `json:"ActiveAt,omitnil,omitempty" name:"ActiveAt"`

	// <p>到期时间，未生效时可能不返回。</p>
	ExpireAt *string `json:"ExpireAt,omitnil,omitempty" name:"ExpireAt"`

	// <p>续费标记：0 不自动续费，1 自动续费，2 不再续费。</p>
	RenewFlag *int64 `json:"RenewFlag,omitnil,omitempty" name:"RenewFlag"`

	// <p>安全的状态原因标识；空串表示无额外原因，PhysicalUnavailable 表示物理状态不可用，BindingPending 表示绑定身份尚待确认。未知值应作状态确认中处理。</p>
	StatusReason *string `json:"StatusReason,omitnil,omitempty" name:"StatusReason"`
}

type GPUResourceGroup struct {
	// GPU 资源组 ID。
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// 资源组名称。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 资源组固定规格；已下架规格的已购组仍可查询。
	Spec *GPUResourceGroupSpec `json:"Spec,omitnil,omitempty" name:"Spec"`

	// 当前资源统计。
	Statistics *GPUResourceGroupStatistics `json:"Statistics,omitnil,omitempty" name:"Statistics"`
}

type GPUResourceGroupSpec struct {
	// <p>GPU 类型标识，例如 5090d。</p>
	GPUType *string `json:"GPUType,omitnil,omitempty" name:"GPUType"`

	// <p>GPU 类型展示名称；为空时使用 GPUType 展示。</p>
	GPUTypeAlias *string `json:"GPUTypeAlias,omitnil,omitempty" name:"GPUTypeAlias"`

	// <p>单台实例全部 GPU 的总显存，单位 GiB；不需要再乘 GPUNum。0 表示展示元数据未维护。</p>
	GPUMemoryGiB *uint64 `json:"GPUMemoryGiB,omitnil,omitempty" name:"GPUMemoryGiB"`

	// <p>单台实例 CPU 核数。</p>
	CPU *uint64 `json:"CPU,omitnil,omitempty" name:"CPU"`

	// <p>单台实例主机内存，单位 GiB；不是 GPU 显存。</p>
	Memory *uint64 `json:"Memory,omitnil,omitempty" name:"Memory"`

	// <p>单台实例的 GPU 卡数。</p>
	GPUNum *uint64 `json:"GPUNum,omitnil,omitempty" name:"GPUNum"`
}

type GPUResourceGroupStatistics struct {
	// <p>组内当前资源总数，单位台；不含已销毁和补偿完成的失败资源。</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>Active、无占用且物理状态当前可领取的资源数量，单位台。</p>
	AvailableCount *int64 `json:"AvailableCount,omitnil,omitempty" name:"AvailableCount"`

	// <p>仍被占用或绑定的资源数量，含领取中、使用中及归还未完成，单位台。</p>
	AllocatedCount *int64 `json:"AllocatedCount,omitnil,omitempty" name:"AllocatedCount"`

	// <p>资源状态计数，四项之和等于本组 TotalCount。</p>
	StateCounts *GPUResourceStateCount `json:"StateCounts,omitnil,omitempty" name:"StateCounts"`
}

type GPUResourceSpec struct {
	// <p>GPU 类型标识，例如 5090d。</p>
	GPUType *string `json:"GPUType,omitnil,omitempty" name:"GPUType"`

	// <p>GPU 类型展示名称；为空时使用 GPUType 展示。</p>
	GPUTypeAlias *string `json:"GPUTypeAlias,omitnil,omitempty" name:"GPUTypeAlias"`

	// <p>单台实例全部 GPU 的总显存，单位 GiB；不需要再乘 GPUNum。0 表示展示元数据未维护。</p>
	GPUMemoryGiB *uint64 `json:"GPUMemoryGiB,omitnil,omitempty" name:"GPUMemoryGiB"`

	// <p>单台实例 CPU 核数。</p>
	CPU *uint64 `json:"CPU,omitnil,omitempty" name:"CPU"`

	// <p>单台实例主机内存，单位 GiB；不是 GPU 显存。</p>
	Memory *uint64 `json:"Memory,omitnil,omitempty" name:"Memory"`

	// <p>单台实例的 GPU 卡数。</p>
	GPUNum *uint64 `json:"GPUNum,omitnil,omitempty" name:"GPUNum"`

	// <p>当前可购买数量，单位台，不是卡数；0 表示确认无额度，null 表示额度未知。实际购买时仍会重新校验。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AvailableCount *uint64 `json:"AvailableCount,omitnil,omitempty" name:"AvailableCount"`
}

type GPUResourceStateCount struct {
	// <p>准备中的资源数量，单位台。</p>
	Delivering *int64 `json:"Delivering,omitnil,omitempty" name:"Delivering"`

	// <p>已生效的资源数量，单位台；不等于当前可领取数量。</p>
	Active *int64 `json:"Active,omitnil,omitempty" name:"Active"`

	// <p>已隔离的资源数量，单位台。</p>
	Isolated *int64 `json:"Isolated,omitnil,omitempty" name:"Isolated"`

	// <p>正在释放的资源数量，单位台。</p>
	Destroying *int64 `json:"Destroying,omitnil,omitempty" name:"Destroying"`
}

// Predefined struct for user
type GetSkillPackageDownloadURLRequestParams struct {
	// <p>父 Registry ID。</p>
	RegistryId *string `json:"RegistryId,omitnil,omitempty" name:"RegistryId"`

	// <p>Record ID；必须 AGENT_SKILLS 且 ContentStatus=READY。</p>
	RecordId *string `json:"RecordId,omitnil,omitempty" name:"RecordId"`

	// <p>可选。指定要下载的 Version；与 Label 互斥；均省略时使用 Stable。</p>
	VersionId *string `json:"VersionId,omitnil,omitempty" name:"VersionId"`

	// <p>可选。指定要下载的 Label 目标；与 VersionId 互斥；均省略时使用 Stable。</p>
	Label *string `json:"Label,omitnil,omitempty" name:"Label"`
}

type GetSkillPackageDownloadURLRequest struct {
	*tchttp.BaseRequest
	
	// <p>父 Registry ID。</p>
	RegistryId *string `json:"RegistryId,omitnil,omitempty" name:"RegistryId"`

	// <p>Record ID；必须 AGENT_SKILLS 且 ContentStatus=READY。</p>
	RecordId *string `json:"RecordId,omitnil,omitempty" name:"RecordId"`

	// <p>可选。指定要下载的 Version；与 Label 互斥；均省略时使用 Stable。</p>
	VersionId *string `json:"VersionId,omitnil,omitempty" name:"VersionId"`

	// <p>可选。指定要下载的 Label 目标；与 VersionId 互斥；均省略时使用 Stable。</p>
	Label *string `json:"Label,omitnil,omitempty" name:"Label"`
}

func (r *GetSkillPackageDownloadURLRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetSkillPackageDownloadURLRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "RegistryId")
	delete(f, "RecordId")
	delete(f, "VersionId")
	delete(f, "Label")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetSkillPackageDownloadURLRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetSkillPackageDownloadURLResponseParams struct {
	// <p>COS GET 预签名 URL；带 response-content-disposition；默认 TTL 5 分钟；bearer 凭证禁止持久化。</p>
	DownloadURL *string `json:"DownloadURL,omitnil,omitempty" name:"DownloadURL"`

	// <p>URL 过期时间。</p>
	ExpireTime *string `json:"ExpireTime,omitnil,omitempty" name:"ExpireTime"`

	// <p>服务端记录的 SHA-256；下载后应本地自检。</p>
	SHA256 *string `json:"SHA256,omitnil,omitempty" name:"SHA256"`

	// <p>解析出的 Version ID（Stable Version）。</p>
	ResolvedVersionId *string `json:"ResolvedVersionId,omitnil,omitempty" name:"ResolvedVersionId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetSkillPackageDownloadURLResponse struct {
	*tchttp.BaseResponse
	Response *GetSkillPackageDownloadURLResponseParams `json:"Response"`
}

func (r *GetSkillPackageDownloadURLResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetSkillPackageDownloadURLResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetSkillPackageUploadURLRequestParams struct {
	// <p>父 Registry ID。</p>
	RegistryId *string `json:"RegistryId,omitnil,omitempty" name:"RegistryId"`

	// <p>Record ID。</p>
	RecordId *string `json:"RecordId,omitnil,omitempty" name:"RecordId"`

	// <p>Version ID；格式 <code>rv-</code> + 8 位小写字母/数字。</p>
	VersionId *string `json:"VersionId,omitnil,omitempty" name:"VersionId"`
}

type GetSkillPackageUploadURLRequest struct {
	*tchttp.BaseRequest
	
	// <p>父 Registry ID。</p>
	RegistryId *string `json:"RegistryId,omitnil,omitempty" name:"RegistryId"`

	// <p>Record ID。</p>
	RecordId *string `json:"RecordId,omitnil,omitempty" name:"RecordId"`

	// <p>Version ID；格式 <code>rv-</code> + 8 位小写字母/数字。</p>
	VersionId *string `json:"VersionId,omitnil,omitempty" name:"VersionId"`
}

func (r *GetSkillPackageUploadURLRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetSkillPackageUploadURLRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "RegistryId")
	delete(f, "RecordId")
	delete(f, "VersionId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetSkillPackageUploadURLRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetSkillPackageUploadURLResponseParams struct {
	// <p>Version 详情（Revision 不变）。</p>
	Version *CloudRecordVersion `json:"Version,omitnil,omitempty" name:"Version"`

	// <p>新的 COS PUT 预签名 URL。</p>
	UploadURL *string `json:"UploadURL,omitnil,omitempty" name:"UploadURL"`

	// <p>重试后的内容状态。</p>
	ContentStatus *string `json:"ContentStatus,omitnil,omitempty" name:"ContentStatus"`

	// <p>UploadURL 过期时间。</p>
	ExpireTime *string `json:"ExpireTime,omitnil,omitempty" name:"ExpireTime"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetSkillPackageUploadURLResponse struct {
	*tchttp.BaseResponse
	Response *GetSkillPackageUploadURLResponseParams `json:"Response"`
}

func (r *GetSkillPackageUploadURLResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetSkillPackageUploadURLResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type HarnessVersionReference struct {
	// <p>Harness 引擎标识，原样使用 DescribeHarnessEngineList 返回的 HarnessEngine，例如 pi。</p><p>参数格式：必填，1 至 128 字符，区分大小写，不含空白、通配符或范围表达式。与同一对象的 HarnessEngineVersion 共同标识支持的版本。</p>
	HarnessEngine *string `json:"HarnessEngine,omitnil,omitempty" name:"HarnessEngine"`

	// <p>Harness 引擎的具体版本，原样使用 DescribeHarnessEngineList 返回的 HarnessEngineVersion，例如 1.3.0。</p><p>参数格式：必填，1 至 128 字符，区分大小写，不含空白、通配符或版本范围。必须与同一个对象的 HarnessEngine 精确匹配；不能只比较版本号，也不自行拼接标识。</p>
	HarnessEngineVersion *string `json:"HarnessEngineVersion,omitnil,omitempty" name:"HarnessEngineVersion"`
}

type HttpGetAction struct {
	// 路径
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`

	// 端口
	Port *int64 `json:"Port,omitnil,omitempty" name:"Port"`

	// 协议
	Scheme *string `json:"Scheme,omitnil,omitempty" name:"Scheme"`
}

type ImageRegistryConfig struct {
	// <p>registry 凭证资源 ID，作为唯一 credential 字段</p>
	CredentialId *string `json:"CredentialId,omitnil,omitempty" name:"CredentialId"`

	// <p>registry 只能通过用户 VPC 访问时传入</p>
	NetworkConfig *ImageRegistryNetworkConfig `json:"NetworkConfig,omitnil,omitempty" name:"NetworkConfig"`
}

type ImageRegistryNetworkConfig struct {
	// <p>镜像仓库所在vpc，ImageRegistryNetworkConfig 非空时必填</p>
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// <p>镜像仓库所在subnet，ImageRegistryNetworkConfig 非空时必填</p>
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`

	// <p>可以访问镜像仓库的安全组，ImageRegistryNetworkConfig 非空时必填</p>
	SecurityGroupId *string `json:"SecurityGroupId,omitnil,omitempty" name:"SecurityGroupId"`
}

type ImageStorageSource struct {
	// <p>镜像地址</p>
	Reference *string `json:"Reference,omitnil,omitempty" name:"Reference"`

	// <p>镜像仓库类型：<code>enterprise</code>、<code>personal</code>。</p>
	ImageRegistryType *string `json:"ImageRegistryType,omitnil,omitempty" name:"ImageRegistryType"`

	// <p>镜像内部的路径</p>
	SubPath *string `json:"SubPath,omitnil,omitempty" name:"SubPath"`

	// <p>镜像 Digest，请求时无需传入</p>
	Digest *string `json:"Digest,omitnil,omitempty" name:"Digest"`
}

type InitScript struct {
	// <p>脚本内容类型。可选值为 powershell、python。未配置时默认为 powershell。使用 python 时，镜像需预装 Python 3。</p><p>枚举值：</p><ul><li>powershell： 脚本内容为powershell，不填写即为默认powershell</li><li>python： 脚本内容为python</li></ul>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>UTF-8 编码的脚本正文，最大 32 KiB（32,768 字节），不能包含空字符（NUL）。启动实例时显式传入空字符串 &quot;&quot; 可禁用本次脚本。</p>
	Content *string `json:"Content,omitnil,omitempty" name:"Content"`

	// <p>脚本执行的超时时间，单位为秒。取值为 1 至 300 的整数，未配置时默认为 300 秒。</p><p>取值范围：[1, 300]</p><p>单位：秒</p>
	TimeoutSeconds *uint64 `json:"TimeoutSeconds,omitnil,omitempty" name:"TimeoutSeconds"`
}

type InlineDataInfo struct {
	// 媒体类型，最大长度 128 字符。
	// 注意：此字段可能返回 null，表示取不到有效值。
	MimeType *string `json:"MimeType,omitnil,omitempty" name:"MimeType"`

	// Base64 编码数据，最大长度 8192 字符。
	// 注意：此字段可能返回 null，表示取不到有效值。
	Data *string `json:"Data,omitnil,omitempty" name:"Data"`
}

type LifecycleConfiguration struct {
	// <p>Sandbox Instance 没有活跃 Deployment 请求或连接后进入 IdleAction 的秒数，必须大于等于 30。</p>
	IdleTimeoutSeconds *int64 `json:"IdleTimeoutSeconds,omitnil,omitempty" name:"IdleTimeoutSeconds"`

	// <p>空闲处理动作。</p><p>枚举值：</p><ul><li>STOP：停止并释放 Sandbox Instance。</li><li>PAUSE：暂停并保留 Sandbox Instance 状态。</li></ul>
	IdleAction *string `json:"IdleAction,omitnil,omitempty" name:"IdleAction"`
}

type LivenessProbeConfiguration struct {
	// <p>HTTP GET 探测配置</p>
	HttpGet *HttpGetAction `json:"HttpGet,omitnil,omitempty" name:"HttpGet"`

	// <p>业务容器开始运行后，首次存活探测前的等待时间</p><p>取值范围：[1, 2147483647]</p><p>单位：秒</p><p>默认值：30</p>
	InitialDelaySeconds *int64 `json:"InitialDelaySeconds,omitnil,omitempty" name:"InitialDelaySeconds"`

	// <p>单次 HTTP 存活探测的超时时间</p><p>取值范围：[1, 2147483647]</p><p>单位：秒</p><p>默认值：3</p><p>填写超过 5 秒的值时，实际按 5 秒执行。</p>
	TimeoutSeconds *int64 `json:"TimeoutSeconds,omitnil,omitempty" name:"TimeoutSeconds"`

	// <p>相邻两次存活探测的时间间隔</p><p>取值范围：[1, 2147483647]</p><p>单位：秒</p><p>默认值：10</p><p>填写小于 10 秒的值时，实际按 10 秒执行。</p>
	PeriodSeconds *int64 `json:"PeriodSeconds,omitnil,omitempty" name:"PeriodSeconds"`

	// <p>判定存活探测成功所需的连续成功次数，仅支持 1</p><p>默认值：1</p>
	SuccessThreshold *int64 `json:"SuccessThreshold,omitnil,omitempty" name:"SuccessThreshold"`

	// <p>判定业务容器存活探测失败所需的连续失败次数</p><p>取值范围：[1, 2147483647]</p><p>默认值：3</p><p>填写 1 或 2 时按 3 次生效。达到阈值后，系统根据重启策略和重启次数上限决定是否重启业务容器。</p>
	FailureThreshold *int64 `json:"FailureThreshold,omitnil,omitempty" name:"FailureThreshold"`
}

type LogConfiguration struct {
	// <p>日志推送CLS的配置。</p>
	CLSConfig *CLSConfig `json:"CLSConfig,omitnil,omitempty" name:"CLSConfig"`

	// <p>日志源配置</p>
	LogSources *LogSources `json:"LogSources,omitnil,omitempty" name:"LogSources"`
}

type LogSources struct {
	// <p>需要采集的日志文件路径，必须是 /logs/ 目录下的文件，不支持子目录，最大支持 10 个文件。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Files []*string `json:"Files,omitnil,omitempty" name:"Files"`
}

type MetadataEntry struct {
	// <p>元数据名称。</p><p>参数格式：非空小写字符串，同一 Metadata 数组内唯一，不自动转换大小写。重复名称返回 InvalidParameter，即使 Value 相同也拒绝。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>元数据的字符串值。</p><p>参数格式：允许空字符串，保留大小写，不支持嵌套对象、数组、数字、布尔值或 null。publisher 的 Value 为发布者展示名称。</p>
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

type MetadataVar struct {
	// <p>元数据名</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>元数据值</p>
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

// Predefined struct for user
type ModifyDeploymentRequestParams struct {
	// <p>待修改的 Deployment ID。</p>
	DeploymentId *string `json:"DeploymentId,omitnil,omitempty" name:"DeploymentId"`

	// <p>完整替换伸缩配置；提供时必须包含全部三个成员。</p>
	ScalingConfiguration *ScalingConfiguration `json:"ScalingConfiguration,omitnil,omitempty" name:"ScalingConfiguration"`

	// <p>完整替换生命周期配置；提供时必须包含全部两个成员。</p>
	LifecycleConfiguration *LifecycleConfiguration `json:"LifecycleConfiguration,omitnil,omitempty" name:"LifecycleConfiguration"`

	// <p>标签</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`
}

type ModifyDeploymentRequest struct {
	*tchttp.BaseRequest
	
	// <p>待修改的 Deployment ID。</p>
	DeploymentId *string `json:"DeploymentId,omitnil,omitempty" name:"DeploymentId"`

	// <p>完整替换伸缩配置；提供时必须包含全部三个成员。</p>
	ScalingConfiguration *ScalingConfiguration `json:"ScalingConfiguration,omitnil,omitempty" name:"ScalingConfiguration"`

	// <p>完整替换生命周期配置；提供时必须包含全部两个成员。</p>
	LifecycleConfiguration *LifecycleConfiguration `json:"LifecycleConfiguration,omitnil,omitempty" name:"LifecycleConfiguration"`

	// <p>标签</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`
}

func (r *ModifyDeploymentRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyDeploymentRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DeploymentId")
	delete(f, "ScalingConfiguration")
	delete(f, "LifecycleConfiguration")
	delete(f, "Tags")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyDeploymentRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyDeploymentResponseParams struct {
	// <p>修改后的完整 Deployment。</p>
	Deployment *Deployment `json:"Deployment,omitnil,omitempty" name:"Deployment"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyDeploymentResponse struct {
	*tchttp.BaseResponse
	Response *ModifyDeploymentResponseParams `json:"Response"`
}

func (r *ModifyDeploymentResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyDeploymentResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyGPUResourceGroupRequestParams struct {
	// GPU 资源组 ID，必填、非空，最多 64 字节。
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// 新的资源组名称；去除首尾空白后不能为空，最多 128 字节，UTF-8 中文通常占 3 字节。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`
}

type ModifyGPUResourceGroupRequest struct {
	*tchttp.BaseRequest
	
	// GPU 资源组 ID，必填、非空，最多 64 字节。
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// 新的资源组名称；去除首尾空白后不能为空，最多 128 字节，UTF-8 中文通常占 3 字节。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`
}

func (r *ModifyGPUResourceGroupRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyGPUResourceGroupRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ResourceGroupId")
	delete(f, "Name")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyGPUResourceGroupRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyGPUResourceGroupResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyGPUResourceGroupResponse struct {
	*tchttp.BaseResponse
	Response *ModifyGPUResourceGroupResponseParams `json:"Response"`
}

func (r *ModifyGPUResourceGroupResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyGPUResourceGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifySessionRequestParams struct {
	// <p>会话所属的 SessionSpace ID。</p>
	SpaceId *string `json:"SpaceId,omitnil,omitempty" name:"SpaceId"`

	// <p>会话所属的用户 ID。</p>
	UserId *string `json:"UserId,omitnil,omitempty" name:"UserId"`

	// <p>待修改的会话 ID。</p>
	SessionId *string `json:"SessionId,omitnil,omitempty" name:"SessionId"`

	// <p>修改后的会话标题。</p><p>入参限制：本参数可选，最大长度为 255 个字符。</p><p>不传表示保持原会话标题不变，传空字符串表示清空会话标题。Title 与 Metadata 至少传入一项。</p>
	Title *string `json:"Title,omitnil,omitempty" name:"Title"`

	// <p>修改后的完整会话元数据，以键值对数组形式表示。</p><p>入参限制：本参数可选，最多支持 64 项。Name 不能为空或重复，最大长度为 253 字节；Value 最大长度为 1024 字节，允许为空字符串。Metadata 序列化后的总大小不能超过 64 KiB。</p><p>不传表示保持原 Metadata 不变；传空数组表示清空全部 Metadata；传非空数组表示使用传入内容全量覆盖原 Metadata。Metadata 与 Title 至少传入一项。</p>
	Metadata []*MetadataVar `json:"Metadata,omitnil,omitempty" name:"Metadata"`
}

type ModifySessionRequest struct {
	*tchttp.BaseRequest
	
	// <p>会话所属的 SessionSpace ID。</p>
	SpaceId *string `json:"SpaceId,omitnil,omitempty" name:"SpaceId"`

	// <p>会话所属的用户 ID。</p>
	UserId *string `json:"UserId,omitnil,omitempty" name:"UserId"`

	// <p>待修改的会话 ID。</p>
	SessionId *string `json:"SessionId,omitnil,omitempty" name:"SessionId"`

	// <p>修改后的会话标题。</p><p>入参限制：本参数可选，最大长度为 255 个字符。</p><p>不传表示保持原会话标题不变，传空字符串表示清空会话标题。Title 与 Metadata 至少传入一项。</p>
	Title *string `json:"Title,omitnil,omitempty" name:"Title"`

	// <p>修改后的完整会话元数据，以键值对数组形式表示。</p><p>入参限制：本参数可选，最多支持 64 项。Name 不能为空或重复，最大长度为 253 字节；Value 最大长度为 1024 字节，允许为空字符串。Metadata 序列化后的总大小不能超过 64 KiB。</p><p>不传表示保持原 Metadata 不变；传空数组表示清空全部 Metadata；传非空数组表示使用传入内容全量覆盖原 Metadata。Metadata 与 Title 至少传入一项。</p>
	Metadata []*MetadataVar `json:"Metadata,omitnil,omitempty" name:"Metadata"`
}

func (r *ModifySessionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifySessionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "SpaceId")
	delete(f, "UserId")
	delete(f, "SessionId")
	delete(f, "Title")
	delete(f, "Metadata")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifySessionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifySessionResponseParams struct {
	// <p>修改后的完整会话信息。</p>
	Session *SessionInfo `json:"Session,omitnil,omitempty" name:"Session"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifySessionResponse struct {
	*tchttp.BaseResponse
	Response *ModifySessionResponseParams `json:"Response"`
}

func (r *ModifySessionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifySessionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifySessionSpaceRequestParams struct {
	// <p>需要修改的会话空间唯一标识。</p>
	SpaceId *string `json:"SpaceId,omitnil,omitempty" name:"SpaceId"`

	// <p>修改后的会话空间名称。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>修改后的会话空间描述。</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`
}

type ModifySessionSpaceRequest struct {
	*tchttp.BaseRequest
	
	// <p>需要修改的会话空间唯一标识。</p>
	SpaceId *string `json:"SpaceId,omitnil,omitempty" name:"SpaceId"`

	// <p>修改后的会话空间名称。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>修改后的会话空间描述。</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`
}

func (r *ModifySessionSpaceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifySessionSpaceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "SpaceId")
	delete(f, "Name")
	delete(f, "Description")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifySessionSpaceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifySessionSpaceResponseParams struct {
	// <p>修改后的会话空间信息。</p>
	SessionSpace *SessionSpaceInfo `json:"SessionSpace,omitnil,omitempty" name:"SessionSpace"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifySessionSpaceResponse struct {
	*tchttp.BaseResponse
	Response *ModifySessionSpaceResponseParams `json:"Response"`
}

func (r *ModifySessionSpaceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifySessionSpaceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type MountOption struct {
	// 指定沙箱工具中的存储配置名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 沙箱实例本地挂载路径（可选），默认继承工具中的存储配置
	MountPath *string `json:"MountPath,omitnil,omitempty" name:"MountPath"`

	// 沙箱实例存储挂载子路径（可选）
	SubPath *string `json:"SubPath,omitnil,omitempty" name:"SubPath"`

	// 沙箱实例存储挂载读写权限（可选），默认继承工具存储配置
	ReadOnly *bool `json:"ReadOnly,omitnil,omitempty" name:"ReadOnly"`
}

type NetworkConfiguration struct {
	// 网络模式（当前支持 PUBLIC, VPC, SANDBOX）
	NetworkMode *string `json:"NetworkMode,omitnil,omitempty" name:"NetworkMode"`

	// VPC网络相关配置
	VpcConfig *VPCConfig `json:"VpcConfig,omitnil,omitempty" name:"VpcConfig"`
}

type OSWorldConfiguration struct {
	// <p>指定内置 OSWorld 版本</p><p>枚举值：</p><ul><li>osworld1： osworld v1</li><li>osworld2： osworld v2</li></ul><p>默认值：osworld1</p>
	Version *string `json:"Version,omitnil,omitempty" name:"Version"`
}

// Predefined struct for user
type PauseSandboxInstanceRequestParams struct {
	// <p>沙箱实例ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>可选。带内存暂停，恢复后保留进程和内存状态。true=带内存；false=仅磁盘；不传=系统默认（当前默认 true，带内存）。</p>
	Memory *bool `json:"Memory,omitnil,omitempty" name:"Memory"`
}

type PauseSandboxInstanceRequest struct {
	*tchttp.BaseRequest
	
	// <p>沙箱实例ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>可选。带内存暂停，恢复后保留进程和内存状态。true=带内存；false=仅磁盘；不传=系统默认（当前默认 true，带内存）。</p>
	Memory *bool `json:"Memory,omitnil,omitempty" name:"Memory"`
}

func (r *PauseSandboxInstanceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *PauseSandboxInstanceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "Memory")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "PauseSandboxInstanceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type PauseSandboxInstanceResponseParams struct {
	// <p>目标沙箱实例当前的状态</p><p>枚举值：</p><ul><li>PAUSING： 正在暂停中</li><li>PAUSED： 已暂停</li><li>PAUSE_FAILED： 暂停失败</li></ul>
	InstanceStatus *string `json:"InstanceStatus,omitnil,omitempty" name:"InstanceStatus"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type PauseSandboxInstanceResponse struct {
	*tchttp.BaseResponse
	Response *PauseSandboxInstanceResponseParams `json:"Response"`
}

func (r *PauseSandboxInstanceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *PauseSandboxInstanceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type PortConfiguration struct {
	// 端口名
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 端口
	Port *int64 `json:"Port,omitnil,omitempty" name:"Port"`

	// 协议
	Protocol *string `json:"Protocol,omitnil,omitempty" name:"Protocol"`
}

type PreCacheImage struct {
	// <p>镜像地址</p>
	Image *string `json:"Image,omitnil,omitempty" name:"Image"`

	// <p>镜像 Digest</p>
	ImageDigest *string `json:"ImageDigest,omitnil,omitempty" name:"ImageDigest"`

	// <p>镜像仓库类型：<code>enterprise</code>、<code>personal</code>、<code>custom</code> 。</p><p>枚举值：</p><ul><li>enterprise： tcr 企业容器镜像服务</li><li>personal： ccr 个人容器镜像服务</li></ul>
	ImageRegistryType *string `json:"ImageRegistryType,omitnil,omitempty" name:"ImageRegistryType"`

	// <p>镜像预热状态</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>镜像预热创建时间</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>镜像预热ID</p>
	PreCacheImageId *string `json:"PreCacheImageId,omitnil,omitempty" name:"PreCacheImageId"`

	// <p>镜像预热来源</p><p>枚举值：</p><ul><li>AUTO： Sandbox Tool / Instance 自动预热</li><li>EXPLICIT： 手动预热</li><li>TCR_AUTO： TCR自动预热</li></ul>
	SourceType *string `json:"SourceType,omitnil,omitempty" name:"SourceType"`

	// <p>镜像预热存储大小</p><p>单位：Byte</p>
	CachedImageSizeBytes *int64 `json:"CachedImageSizeBytes,omitnil,omitempty" name:"CachedImageSizeBytes"`

	// <p>镜像预热完成时间</p>
	ReadyTime *string `json:"ReadyTime,omitnil,omitempty" name:"ReadyTime"`

	// <p>该预热镜像最近一次被沙箱实例使用时间</p>
	LastUsedTime *string `json:"LastUsedTime,omitnil,omitempty" name:"LastUsedTime"`

	// <p>镜像预热闲置过期清理配置</p>
	IdleTTL *string `json:"IdleTTL,omitnil,omitempty" name:"IdleTTL"`

	// <p>预计镜像预热过期清理时间</p>
	ExpireTime *string `json:"ExpireTime,omitnil,omitempty" name:"ExpireTime"`

	// <p>镜像仓库ID</p>
	PreCacheImageRepositoryId *string `json:"PreCacheImageRepositoryId,omitnil,omitempty" name:"PreCacheImageRepositoryId"`
}

type PreCacheImageCleanupPolicy struct {
	// <p>自动清理策略ID</p>
	CleanupPolicyId *string `json:"CleanupPolicyId,omitnil,omitempty" name:"CleanupPolicyId"`

	// <p>自动清理策略名</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>策略启用配置</p>
	Enabled *bool `json:"Enabled,omitnil,omitempty" name:"Enabled"`

	// <p>镜像仓库地址</p><p>精准匹配，空串表示不限域名</p>
	RegistryHost *string `json:"RegistryHost,omitnil,omitempty" name:"RegistryHost"`

	// <p>镜像仓库名</p><p>正则匹配，匹配 命名空间/仓库 完整路径，非锚定子串匹配，语法与 TCR 预热触发器一致；空串表示全部 Repo</p>
	RepoPattern *string `json:"RepoPattern,omitnil,omitempty" name:"RepoPattern"`

	// <p>闲置过期清理时间</p><p>规范化正数时长，例如 7d</p>
	IdleTTL *string `json:"IdleTTL,omitnil,omitempty" name:"IdleTTL"`

	// <p>策略创建时间</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>策略最近更新时间</p>
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`
}

// Predefined struct for user
type PreviewRegistryRecordRequestParams struct {
	// <p>父 Registry ID。</p>
	RegistryId *string `json:"RegistryId,omitnil,omitempty" name:"RegistryId"`

	// <p>Record ID。</p>
	RecordId *string `json:"RecordId,omitnil,omitempty" name:"RecordId"`

	// <p>可选。指定要预览的目标 Version；与 Label 互斥；均省略时使用 Stable。</p>
	VersionId *string `json:"VersionId,omitnil,omitempty" name:"VersionId"`

	// <p>可选。指定要预览的目标 Label；与 VersionId 互斥；均省略时使用 Stable。</p>
	Label *string `json:"Label,omitnil,omitempty" name:"Label"`
}

type PreviewRegistryRecordRequest struct {
	*tchttp.BaseRequest
	
	// <p>父 Registry ID。</p>
	RegistryId *string `json:"RegistryId,omitnil,omitempty" name:"RegistryId"`

	// <p>Record ID。</p>
	RecordId *string `json:"RecordId,omitnil,omitempty" name:"RecordId"`

	// <p>可选。指定要预览的目标 Version；与 Label 互斥；均省略时使用 Stable。</p>
	VersionId *string `json:"VersionId,omitnil,omitempty" name:"VersionId"`

	// <p>可选。指定要预览的目标 Label；与 VersionId 互斥；均省略时使用 Stable。</p>
	Label *string `json:"Label,omitnil,omitempty" name:"Label"`
}

func (r *PreviewRegistryRecordRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *PreviewRegistryRecordRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "RegistryId")
	delete(f, "RecordId")
	delete(f, "VersionId")
	delete(f, "Label")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "PreviewRegistryRecordRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type PreviewRegistryRecordResponseParams struct {
	// <p>只读元数据预览结果对象（JSON 字符串形式）。字段：StatusCode（远端 HTTP 状态码，必返）、Body（远端响应体截断字符串，必返）、HasUpdate（Boolean，必返；远端内容按 Sync 相同的规范化规则处理后是否与请求 Version 配置不同；Error 非空时固定返回 false，此时不表示远端没有变化）、Error（调用错误信息，可选）。</p>
	PreviewResult *string `json:"PreviewResult,omitnil,omitempty" name:"PreviewResult"`

	// <p>实际预览的 Version ID（由 VersionId / Label 解析得到）。</p>
	ResolvedVersionId *string `json:"ResolvedVersionId,omitnil,omitempty" name:"ResolvedVersionId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type PreviewRegistryRecordResponse struct {
	*tchttp.BaseResponse
	Response *PreviewRegistryRecordResponseParams `json:"Response"`
}

func (r *PreviewRegistryRecordResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *PreviewRegistryRecordResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ProbeConfiguration struct {
	// HTTP GET 探测配置
	HttpGet *HttpGetAction `json:"HttpGet,omitnil,omitempty" name:"HttpGet"`

	// 健康检查就绪超时
	ReadyTimeoutMs *int64 `json:"ReadyTimeoutMs,omitnil,omitempty" name:"ReadyTimeoutMs"`

	// 健康检查单次探测超时
	ProbeTimeoutMs *int64 `json:"ProbeTimeoutMs,omitnil,omitempty" name:"ProbeTimeoutMs"`

	// 健康检查间隔
	ProbePeriodMs *int64 `json:"ProbePeriodMs,omitnil,omitempty" name:"ProbePeriodMs"`

	// 健康检查成功阈值
	SuccessThreshold *int64 `json:"SuccessThreshold,omitnil,omitempty" name:"SuccessThreshold"`

	// 健康检查失败阈值
	FailureThreshold *int64 `json:"FailureThreshold,omitnil,omitempty" name:"FailureThreshold"`
}

type QuotaGroupOverview struct {
	// <p>配额组关联的标签键值</p>
	Tag *Tag `json:"Tag,omitnil,omitempty" name:"Tag"`

	// <p>配额组名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>配额组各资源维度的配额上限</p>
	Quota *QuotaResourceInfo `json:"Quota,omitnil,omitempty" name:"Quota"`

	// <p>配额组各资源维度的当前用量</p>
	Usage *QuotaResourceInfo `json:"Usage,omitnil,omitempty" name:"Usage"`

	// <p>创建时间</p><p>参数格式：RFC3339 格式</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>最后更新时间</p><p>参数格式：RFC3339 格式</p>
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`
}

type QuotaResourceInfo struct {
	// <p>沙箱工具配额或当前用量</p><p>单位：个</p>
	SandboxTools *int64 `json:"SandboxTools,omitnil,omitempty" name:"SandboxTools"`

	// <p>沙箱实例配额或当前用量</p><p>单位：个</p>
	SandboxInstances *int64 `json:"SandboxInstances,omitnil,omitempty" name:"SandboxInstances"`

	// <p>暂停实例配额或当前用量</p><p>单位：个</p>
	PausedInstances *int64 `json:"PausedInstances,omitnil,omitempty" name:"PausedInstances"`

	// <p>暂停实例配额或当前用量。目前只在主账号中返回</p><p>单位：核</p>
	CPUCores *float64 `json:"CPUCores,omitnil,omitempty" name:"CPUCores"`

	// <p>内存配额或当前用量</p><p>单位：GiB</p>
	MemoryGiB *float64 `json:"MemoryGiB,omitnil,omitempty" name:"MemoryGiB"`

	// <p>最大镜像预热并发处理数量</p><p>单位：个</p>
	PreCacheImageConcurrency *int64 `json:"PreCacheImageConcurrency,omitnil,omitempty" name:"PreCacheImageConcurrency"`
}

// Predefined struct for user
type RejectRegistryRecordRequestParams struct {
	// <p>父 Registry ID。</p>
	RegistryId *string `json:"RegistryId,omitnil,omitempty" name:"RegistryId"`

	// <p>Record ID。</p>
	RecordId *string `json:"RecordId,omitnil,omitempty" name:"RecordId"`

	// <p>Version ID。</p>
	VersionId *string `json:"VersionId,omitnil,omitempty" name:"VersionId"`

	// <p>动作留言；非空。</p>
	Comment *string `json:"Comment,omitnil,omitempty" name:"Comment"`
}

type RejectRegistryRecordRequest struct {
	*tchttp.BaseRequest
	
	// <p>父 Registry ID。</p>
	RegistryId *string `json:"RegistryId,omitnil,omitempty" name:"RegistryId"`

	// <p>Record ID。</p>
	RecordId *string `json:"RecordId,omitnil,omitempty" name:"RecordId"`

	// <p>Version ID。</p>
	VersionId *string `json:"VersionId,omitnil,omitempty" name:"VersionId"`

	// <p>动作留言；非空。</p>
	Comment *string `json:"Comment,omitnil,omitempty" name:"Comment"`
}

func (r *RejectRegistryRecordRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RejectRegistryRecordRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "RegistryId")
	delete(f, "RecordId")
	delete(f, "VersionId")
	delete(f, "Comment")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "RejectRegistryRecordRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RejectRegistryRecordResponseParams struct {
	// <p>更新后的 Version。</p>
	Version *CloudRecordVersion `json:"Version,omitnil,omitempty" name:"Version"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type RejectRegistryRecordResponse struct {
	*tchttp.BaseResponse
	Response *RejectRegistryRecordResponseParams `json:"Response"`
}

func (r *RejectRegistryRecordResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RejectRegistryRecordResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ResizeResources struct {
	// <p>沙箱实例主容器的 CPU 规格。可按核或毫核指定，例如 2 和 2000m 均表示 2 核。</p>
	CPU *string `json:"CPU,omitnil,omitempty" name:"CPU"`

	// <p>沙箱实例主容器的内存规格。使用 Gi 或 Mi 指定，例如 4Gi 和 4096Mi 均表示 4 GiB。</p>
	Memory *string `json:"Memory,omitnil,omitempty" name:"Memory"`
}

// Predefined struct for user
type ResizeSandboxInstanceRequestParams struct {
	// <p>待变配的自定义沙箱实例 ID。</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>主容器的目标规格。需同时指定 CPU 和内存。</p>
	Resources *ResizeResources `json:"Resources,omitnil,omitempty" name:"Resources"`

	// <p>是否保留进程内存。当前仅支持传入 false，运行中的实例会重启，进程内存不会保留。</p>
	PreserveMemory *bool `json:"PreserveMemory,omitnil,omitempty" name:"PreserveMemory"`

	// <p>用于保证请求幂等性的客户端令牌，区分大小写，最长 64 个字符。重试同一请求时请保持令牌和请求参数不变。</p>
	ClientToken *string `json:"ClientToken,omitnil,omitempty" name:"ClientToken"`
}

type ResizeSandboxInstanceRequest struct {
	*tchttp.BaseRequest
	
	// <p>待变配的自定义沙箱实例 ID。</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>主容器的目标规格。需同时指定 CPU 和内存。</p>
	Resources *ResizeResources `json:"Resources,omitnil,omitempty" name:"Resources"`

	// <p>是否保留进程内存。当前仅支持传入 false，运行中的实例会重启，进程内存不会保留。</p>
	PreserveMemory *bool `json:"PreserveMemory,omitnil,omitempty" name:"PreserveMemory"`

	// <p>用于保证请求幂等性的客户端令牌，区分大小写，最长 64 个字符。重试同一请求时请保持令牌和请求参数不变。</p>
	ClientToken *string `json:"ClientToken,omitnil,omitempty" name:"ClientToken"`
}

func (r *ResizeSandboxInstanceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ResizeSandboxInstanceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "Resources")
	delete(f, "PreserveMemory")
	delete(f, "ClientToken")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ResizeSandboxInstanceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ResizeSandboxInstanceResponseParams struct {
	// <p>变配任务 ID。返回该 ID 表示请求已受理。将其作为 TaskId 传给 DescribeAsyncTask 可查询执行结果。</p>
	ResizeTaskId *string `json:"ResizeTaskId,omitnil,omitempty" name:"ResizeTaskId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ResizeSandboxInstanceResponse struct {
	*tchttp.BaseResponse
	Response *ResizeSandboxInstanceResponseParams `json:"Response"`
}

func (r *ResizeSandboxInstanceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ResizeSandboxInstanceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type Resolution struct {
	// <p>桌面分辨率的宽度，单位为像素。取值范围为 640–4096，含边界。</p><p>单位：像素</p>
	Width *uint64 `json:"Width,omitnil,omitempty" name:"Width"`

	// <p>桌面分辨率的高度，单位为像素。取值范围为 480–2160，含边界。</p><p>单位：像素</p>
	Height *uint64 `json:"Height,omitnil,omitempty" name:"Height"`
}

type ResourceConfiguration struct {
	// <p>cpu 资源量</p>
	CPU *string `json:"CPU,omitnil,omitempty" name:"CPU"`

	// <p>内存资源量</p>
	Memory *string `json:"Memory,omitnil,omitempty" name:"Memory"`

	// <p>自定义磁盘大小</p><p>枚举值：</p><ul><li>1Gi： 1Gi</li><li>5Gi： 5Gi</li><li>10Gi： 10Gi</li><li>20Gi： 20Gi</li></ul>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Storage *string `json:"Storage,omitnil,omitempty" name:"Storage"`

	// <p>关联的GPU资源组ID</p>
	GPUResourceGroupId *string `json:"GPUResourceGroupId,omitnil,omitempty" name:"GPUResourceGroupId"`
}

type RestartConfiguration struct {
	// <p>业务容器连续异常时允许的最大自动重启次数</p><p>取值范围：[0, 2147483647]</p><p>默认值：5</p><p>0 表示不限次数。启动实例时优先继承工具配置。显式启用自动重启且实例和工具均未设置此项时，默认最多重启 5 次。每次判断是否重启前，若距上次记录的重启时间已达到 StableDurationSeconds，则先将重启计数清零。</p>
	MaxRestarts *int64 `json:"MaxRestarts,omitnil,omitempty" name:"MaxRestarts"`

	// <p>自动重启计数的重置间隔</p><p>取值范围：[1, 2147483647]</p><p>单位：秒</p><p>判断是否重启时，若距上次记录的重启时间已达到该间隔，则先将重启计数清零。此间隔按经过的时间计算，不要求期间每次探测都成功。实例和工具均未设置时，使用运行节点的配置。</p>
	StableDurationSeconds *int64 `json:"StableDurationSeconds,omitnil,omitempty" name:"StableDurationSeconds"`

	// <p>连续自动重启时基础退避间隔的上限</p><p>取值范围：[1, 2147483647]</p><p>单位：秒</p><p>该上限在加入随机抖动前生效，实际等待时间可能超过该值。初始退避间隔由运行节点配置决定，不受该上限限制。首次重启前若没有历史重启记录，无需等待退避间隔。实例和工具均未设置时，使用运行节点的配置。</p>
	MaxIntervalSeconds *int64 `json:"MaxIntervalSeconds,omitnil,omitempty" name:"MaxIntervalSeconds"`
}

// Predefined struct for user
type ResumeSandboxInstanceRequestParams struct {
	// <p>沙箱实例ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>超时时间，超过这个时间就自动回收实例。支持格式：5m、300s、1h 等，默认 5m。最小 30s，最大 24h</p>
	Timeout *string `json:"Timeout,omitnil,omitempty" name:"Timeout"`
}

type ResumeSandboxInstanceRequest struct {
	*tchttp.BaseRequest
	
	// <p>沙箱实例ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>超时时间，超过这个时间就自动回收实例。支持格式：5m、300s、1h 等，默认 5m。最小 30s，最大 24h</p>
	Timeout *string `json:"Timeout,omitnil,omitempty" name:"Timeout"`
}

func (r *ResumeSandboxInstanceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ResumeSandboxInstanceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "Timeout")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ResumeSandboxInstanceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ResumeSandboxInstanceResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ResumeSandboxInstanceResponse struct {
	*tchttp.BaseResponse
	Response *ResumeSandboxInstanceResponseParams `json:"Response"`
}

func (r *ResumeSandboxInstanceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ResumeSandboxInstanceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type SandboxInstance struct {
	// <p>沙箱实例唯一标识符</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>所属沙箱工具 ID</p>
	ToolId *string `json:"ToolId,omitnil,omitempty" name:"ToolId"`

	// <p>所属沙箱工具名称</p>
	ToolName *string `json:"ToolName,omitnil,omitempty" name:"ToolName"`

	// <p>实例状态：STARTING（启动中）、RUNNING（运行中）、STOPPING（停止中）、STOPPED（已停止）、STOP_FAILED（停止失败）、FAILED（失败状态）、RESIZING（规格配置更新中）</p><p>枚举值：</p><ul><li>STARTING： 启动中</li><li>RUNNING： 运行中</li><li>STOPPING： 停止中</li><li>STOPPED： 已停止</li><li>STOP_FAILED： 停止失败</li><li>FAILED： 失败状态</li><li>RESIZING： 规格配置更新中</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>是否常驻实例</p>
	Persistent *bool `json:"Persistent,omitnil,omitempty" name:"Persistent"`

	// <p>超时时间（秒），null 表示无超时设置</p>
	TimeoutSeconds *uint64 `json:"TimeoutSeconds,omitnil,omitempty" name:"TimeoutSeconds"`

	// <p>过期时间（ISO 8601 格式），null 表示无过期时间</p>
	ExpiresAt *string `json:"ExpiresAt,omitnil,omitempty" name:"ExpiresAt"`

	// <p>停止原因：manual（手动）、timeout（超时）、error（错误）、system（系统），仅在状态为 STOPPED、STOP_FAILED 或 FAILED 时有值。当 provider 停止失败时，状态为 STOP_FAILED，原因为 error</p>
	StopReason *string `json:"StopReason,omitnil,omitempty" name:"StopReason"`

	// <p>创建时间（ISO 8601 格式）</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>更新时间（ISO 8601 格式）</p>
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// <p>存储挂载选项</p>
	MountOptions []*MountOption `json:"MountOptions,omitnil,omitempty" name:"MountOptions"`

	// <p>沙箱实例自定义配置</p>
	CustomConfiguration *CustomConfigurationDetail `json:"CustomConfiguration,omitnil,omitempty" name:"CustomConfiguration"`

	// <p>桌面电脑环境类沙箱配置</p>
	ComputerConfiguration *ComputerConfiguration `json:"ComputerConfiguration,omitnil,omitempty" name:"ComputerConfiguration"`

	// <p>网络模式</p><p>枚举值：</p><ul><li>PUBLIC： 公网访问</li><li>SANDBOX： 无网络</li><li>INTERNAL_SERVICE： 腾讯云内部公共服务</li></ul><p>可以覆盖工具级别的网络配置。但如果一个工具本身就不支持 VPC 网络，那么即便在实例设置里选了 VPC 模式，也是无效的</p>
	NetworkMode *string `json:"NetworkMode,omitnil,omitempty" name:"NetworkMode"`

	// <p>沙箱实例元数据</p>
	Metadata []*MetadataVar `json:"Metadata,omitnil,omitempty" name:"Metadata"`

	// <p>沙箱访问认证模式</p><p>枚举值：</p><ul><li>DEFAULT： 默认，即 TOKEN 认证</li><li>TOKEN： Token认证，即所有端口访问都需携带TOKEN</li><li>NONE： 免认证，即所有端口访问无需携带TOKEN</li><li>PUBLIC： 公开模式，即ENVD管理端口（49983）访问需携带TOKEN，其他端口无需携带TOKEN</li></ul><p>默认值：DEFAULT</p>
	AuthMode *string `json:"AuthMode,omitnil,omitempty" name:"AuthMode"`

	// <p>表示发起实例启动并取得该实例的账号 UIN</p>
	SubAccountUin *string `json:"SubAccountUin,omitnil,omitempty" name:"SubAccountUin"`
}

type SandboxSnapshot struct {
	// <p>沙箱快照 ID</p>
	SnapshotId *string `json:"SnapshotId,omitnil,omitempty" name:"SnapshotId"`

	// <p>沙箱快照名称</p>
	SnapshotName *string `json:"SnapshotName,omitnil,omitempty" name:"SnapshotName"`

	// <p>源沙箱实例 ID，沙箱快照由其派生</p>
	SourceInstanceId *string `json:"SourceInstanceId,omitnil,omitempty" name:"SourceInstanceId"`

	// <p>制作快照时是否包含内存状态</p>
	MemoryIncluded *bool `json:"MemoryIncluded,omitnil,omitempty" name:"MemoryIncluded"`

	// <p>沙箱快照状态</p><p>枚举值：</p><ul><li>ACTIVE： 可用</li><li>DELETING： 删除中</li><li>DELETED： 已删除</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>用于说明沙箱快照处于该状态的原因</p>
	StatusReason *string `json:"StatusReason,omitnil,omitempty" name:"StatusReason"`

	// <p>云资源标签</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>创建时间</p><p>参数格式：ISO8601</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>更新时间</p><p>参数格式：ISO8601</p>
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`
}

type SandboxTool struct {
	// <p>沙箱工具唯一标识符</p>
	ToolId *string `json:"ToolId,omitnil,omitempty" name:"ToolId"`

	// <p>沙箱工具名称，长度 1-50 字符，支持中英文、数字、下划线。同一 AppId 下沙箱工具名称必须唯一</p>
	ToolName *string `json:"ToolName,omitnil,omitempty" name:"ToolName"`

	// <p>沙箱工具类型，取值：browser（浏览器工具）、code-interpreter（代码解释器工具）、computer（计算机控制工具）、mobile（移动设备工具）</p>
	ToolType *string `json:"ToolType,omitnil,omitempty" name:"ToolType"`

	// <p>沙箱工具状态，取值：CREATING（创建中）、ACTIVE（可用）、DELETING（删除中）、FAILED（失败）</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>沙箱工具描述信息，最大长度 200 字符</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>是否常驻沙箱</p>
	Persistent *bool `json:"Persistent,omitnil,omitempty" name:"Persistent"`

	// <p>默认超时时间，支持格式：5m、300s、1h 等，不指定则使用系统默认值（5 分钟）。最大 24 小时</p>
	DefaultTimeoutSeconds *uint64 `json:"DefaultTimeoutSeconds,omitnil,omitempty" name:"DefaultTimeoutSeconds"`

	// <p>网络配置</p>
	NetworkConfiguration *NetworkConfiguration `json:"NetworkConfiguration,omitnil,omitempty" name:"NetworkConfiguration"`

	// <p>标签规格，包含资源标签绑定关系。用于为沙箱工具绑定标签，支持多种资源类型的标签绑定</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>沙箱工具创建时间，格式：ISO8601</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>沙箱工具更新时间，格式：ISO8601</p>
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// <p>沙箱工具绑定角色ARN</p>
	RoleArn *string `json:"RoleArn,omitnil,omitempty" name:"RoleArn"`

	// <p>沙箱工具中实例存储挂载配置</p>
	StorageMounts []*StorageMount `json:"StorageMounts,omitnil,omitempty" name:"StorageMounts"`

	// <p>沙箱工具自定义配置</p>
	CustomConfiguration *CustomConfigurationDetail `json:"CustomConfiguration,omitnil,omitempty" name:"CustomConfiguration"`

	// <p>沙箱工具日志推送相关配置</p>
	LogConfiguration *LogConfiguration `json:"LogConfiguration,omitnil,omitempty" name:"LogConfiguration"`

	// <p>桌面电脑环境类沙箱配置</p>
	ComputerConfiguration *ComputerConfiguration `json:"ComputerConfiguration,omitnil,omitempty" name:"ComputerConfiguration"`

	// <p>用于说明沙箱工具处于该状态的原因</p>
	StatusReason *string `json:"StatusReason,omitnil,omitempty" name:"StatusReason"`
}

type ScalingConfiguration struct {
	// <p>活跃 Sandbox Instance 下限，必须大于等于 0。</p>
	MinInstanceCount *int64 `json:"MinInstanceCount,omitnil,omitempty" name:"MinInstanceCount"`

	// <p>活跃 Sandbox Instance 上限，必须大于等于 1，并且不小于 MinInstanceCount。</p>
	MaxInstanceCount *int64 `json:"MaxInstanceCount,omitnil,omitempty" name:"MaxInstanceCount"`

	// <p>每个活跃 Sandbox Instance 同时持有的 Deployment 请求或连接 Lease 上限，必须大于等于 1。</p>
	MaxInstanceRequestConcurrency *int64 `json:"MaxInstanceRequestConcurrency,omitnil,omitempty" name:"MaxInstanceRequestConcurrency"`
}

type SecurityContext struct {
	// <p>是否开启特权</p><p>默认值：true</p>
	Privileged *bool `json:"Privileged,omitnil,omitempty" name:"Privileged"`

	// <p>Capabilities 指的是可以添加到正在运行的容器中或从中移除的 POSIX capabilities。</p>
	Capabilities *Capabilities `json:"Capabilities,omitnil,omitempty" name:"Capabilities"`
}

type SessionInfo struct {
	// <p>会话 ID。</p>
	SessionId *string `json:"SessionId,omitnil,omitempty" name:"SessionId"`

	// <p>会话所属空间 ID。</p>
	SpaceId *string `json:"SpaceId,omitnil,omitempty" name:"SpaceId"`

	// <p>Session 快照状态</p>
	State *SessionState `json:"State,omitnil,omitempty" name:"State"`

	// <p>会话元数据，以键值对数组形式表示。每个元素包含 Metadata 名称和对应值，最多支持 64 项。</p>
	Metadata []*MetadataVar `json:"Metadata,omitnil,omitempty" name:"Metadata"`

	// <p>Agent ID。</p>
	//
	// Deprecated: AgentId is deprecated.
	AgentId *string `json:"AgentId,omitnil,omitempty" name:"AgentId"`

	// <p>用户 ID。</p>
	UserId *string `json:"UserId,omitnil,omitempty" name:"UserId"`

	// <p>会话标题。</p>
	Title *string `json:"Title,omitnil,omitempty" name:"Title"`

	// <p>事件数量。</p>
	EventCount *int64 `json:"EventCount,omitnil,omitempty" name:"EventCount"`

	// <p>创建时间。</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>更新时间。</p>
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`
}

type SessionSpaceInfo struct {
	// <p>会话空间唯一标识，由服务端生成，最大长度为 128 个字符。调用方不应自行构造或解析。</p>
	SpaceId *string `json:"SpaceId,omitnil,omitempty" name:"SpaceId"`

	// <p>会话空间名称，用于标识会话空间的业务用途，最大长度为 128 个字符。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>会话空间描述，用于说明业务用途和使用范围，最大长度为 512 个字符。为空时该字段可能不返回</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>会话空间当前状态。</p><p>枚举值：</p><ul><li>Active： 正常可用</li><li>Deleting： 正在删除</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>是否为系统默认会话空间。true 表示默认会话空间，false 表示普通会话空间。默认会话空间不允许删除。</p>
	Default *bool `json:"Default,omitnil,omitempty" name:"Default"`

	// <p>会话空间创建时间，采用 ISO 8601/RFC 3339 格式。</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>会话空间最后更新时间，采用 ISO 8601/RFC 3339 格式。</p>
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`
}

type SessionState struct {
	// <p>自定义状态 JSON 对象字符串</p>
	CustomState *string `json:"CustomState,omitnil,omitempty" name:"CustomState"`
}

// Predefined struct for user
type StartSandboxInstanceRequestParams struct {
	// <p>沙箱工具 ID，与 ToolName 至少有一个要填</p>
	ToolId *string `json:"ToolId,omitnil,omitempty" name:"ToolId"`

	// <p>沙箱工具名称，与 ToolId 至少有一个要填</p>
	ToolName *string `json:"ToolName,omitnil,omitempty" name:"ToolName"`

	// <p>待克隆的源沙箱 ID</p>
	SourceInstanceId *string `json:"SourceInstanceId,omitnil,omitempty" name:"SourceInstanceId"`

	// <p>待启动的沙箱快照 ID</p>
	SnapshotId *string `json:"SnapshotId,omitnil,omitempty" name:"SnapshotId"`

	// <p>超时时间，超过这个时间就自动回收实例。支持格式：5m、300s、1h 等，默认 5m。最小 30s，最大 24h</p>
	Timeout *string `json:"Timeout,omitnil,omitempty" name:"Timeout"`

	// <p>幂等性 Token，长度不超过 64 字符</p>
	ClientToken *string `json:"ClientToken,omitnil,omitempty" name:"ClientToken"`

	// <p>沙箱实例存储挂载配置</p>
	MountOptions []*MountOption `json:"MountOptions,omitnil,omitempty" name:"MountOptions"`

	// <p>沙箱实例自定义配置</p>
	CustomConfiguration *CustomConfiguration `json:"CustomConfiguration,omitnil,omitempty" name:"CustomConfiguration"`

	// <p>沙箱访问认证模式</p><p>枚举值：</p><ul><li>DEFAULT： 默认，即TOKEN认证</li><li>TOKEN： Token认证，即所有端口访问都需携带Token</li><li>NONE： 免认证，即所有端口访问无需携带Token</li><li>PUBLIC： 公开模式，即ENVD管理端口（49983）访问需携带Token，其他端口无需携带Token</li></ul><p>默认值：DEFAULT</p>
	AuthMode *string `json:"AuthMode,omitnil,omitempty" name:"AuthMode"`

	// <p>沙箱元数据</p>
	Metadata []*MetadataVar `json:"Metadata,omitnil,omitempty" name:"Metadata"`

	// <p>启动沙箱实例时追加挂载规则，仅支持 volume、cfs、cos、image</p>
	StorageMounts []*StorageMount `json:"StorageMounts,omitnil,omitempty" name:"StorageMounts"`

	// <p>实例启动模式。DEFAULT：使用原有同步创建流程，为默认值；WAIT_UNTIL_HEALTHY：使用持久化后台创建流程，受理后可能返回 STARTING，需查询实例状态确认最终结果，当前仅支持WAA沙箱和GPU沙箱。</p>
	StartMode *string `json:"StartMode,omitnil,omitempty" name:"StartMode"`

	// <p>桌面电脑环境类沙箱配置</p>
	ComputerConfiguration *ComputerConfiguration `json:"ComputerConfiguration,omitnil,omitempty" name:"ComputerConfiguration"`

	// <p>指定配额组</p>
	QuotaGroupId *string `json:"QuotaGroupId,omitnil,omitempty" name:"QuotaGroupId"`
}

type StartSandboxInstanceRequest struct {
	*tchttp.BaseRequest
	
	// <p>沙箱工具 ID，与 ToolName 至少有一个要填</p>
	ToolId *string `json:"ToolId,omitnil,omitempty" name:"ToolId"`

	// <p>沙箱工具名称，与 ToolId 至少有一个要填</p>
	ToolName *string `json:"ToolName,omitnil,omitempty" name:"ToolName"`

	// <p>待克隆的源沙箱 ID</p>
	SourceInstanceId *string `json:"SourceInstanceId,omitnil,omitempty" name:"SourceInstanceId"`

	// <p>待启动的沙箱快照 ID</p>
	SnapshotId *string `json:"SnapshotId,omitnil,omitempty" name:"SnapshotId"`

	// <p>超时时间，超过这个时间就自动回收实例。支持格式：5m、300s、1h 等，默认 5m。最小 30s，最大 24h</p>
	Timeout *string `json:"Timeout,omitnil,omitempty" name:"Timeout"`

	// <p>幂等性 Token，长度不超过 64 字符</p>
	ClientToken *string `json:"ClientToken,omitnil,omitempty" name:"ClientToken"`

	// <p>沙箱实例存储挂载配置</p>
	MountOptions []*MountOption `json:"MountOptions,omitnil,omitempty" name:"MountOptions"`

	// <p>沙箱实例自定义配置</p>
	CustomConfiguration *CustomConfiguration `json:"CustomConfiguration,omitnil,omitempty" name:"CustomConfiguration"`

	// <p>沙箱访问认证模式</p><p>枚举值：</p><ul><li>DEFAULT： 默认，即TOKEN认证</li><li>TOKEN： Token认证，即所有端口访问都需携带Token</li><li>NONE： 免认证，即所有端口访问无需携带Token</li><li>PUBLIC： 公开模式，即ENVD管理端口（49983）访问需携带Token，其他端口无需携带Token</li></ul><p>默认值：DEFAULT</p>
	AuthMode *string `json:"AuthMode,omitnil,omitempty" name:"AuthMode"`

	// <p>沙箱元数据</p>
	Metadata []*MetadataVar `json:"Metadata,omitnil,omitempty" name:"Metadata"`

	// <p>启动沙箱实例时追加挂载规则，仅支持 volume、cfs、cos、image</p>
	StorageMounts []*StorageMount `json:"StorageMounts,omitnil,omitempty" name:"StorageMounts"`

	// <p>实例启动模式。DEFAULT：使用原有同步创建流程，为默认值；WAIT_UNTIL_HEALTHY：使用持久化后台创建流程，受理后可能返回 STARTING，需查询实例状态确认最终结果，当前仅支持WAA沙箱和GPU沙箱。</p>
	StartMode *string `json:"StartMode,omitnil,omitempty" name:"StartMode"`

	// <p>桌面电脑环境类沙箱配置</p>
	ComputerConfiguration *ComputerConfiguration `json:"ComputerConfiguration,omitnil,omitempty" name:"ComputerConfiguration"`

	// <p>指定配额组</p>
	QuotaGroupId *string `json:"QuotaGroupId,omitnil,omitempty" name:"QuotaGroupId"`
}

func (r *StartSandboxInstanceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *StartSandboxInstanceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ToolId")
	delete(f, "ToolName")
	delete(f, "SourceInstanceId")
	delete(f, "SnapshotId")
	delete(f, "Timeout")
	delete(f, "ClientToken")
	delete(f, "MountOptions")
	delete(f, "CustomConfiguration")
	delete(f, "AuthMode")
	delete(f, "Metadata")
	delete(f, "StorageMounts")
	delete(f, "StartMode")
	delete(f, "ComputerConfiguration")
	delete(f, "QuotaGroupId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "StartSandboxInstanceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type StartSandboxInstanceResponseParams struct {
	// <p>创建的沙箱实例完整信息</p>
	Instance *SandboxInstance `json:"Instance,omitnil,omitempty" name:"Instance"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type StartSandboxInstanceResponse struct {
	*tchttp.BaseResponse
	Response *StartSandboxInstanceResponseParams `json:"Response"`
}

func (r *StartSandboxInstanceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *StartSandboxInstanceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type StopSandboxInstanceRequestParams struct {
	// 沙箱实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

type StopSandboxInstanceRequest struct {
	*tchttp.BaseRequest
	
	// 沙箱实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

func (r *StopSandboxInstanceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *StopSandboxInstanceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "StopSandboxInstanceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type StopSandboxInstanceResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type StopSandboxInstanceResponse struct {
	*tchttp.BaseResponse
	Response *StopSandboxInstanceResponseParams `json:"Response"`
}

func (r *StopSandboxInstanceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *StopSandboxInstanceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type Storage struct {
	// <p>真实 COS 存储来源</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Cos *CosSource `json:"Cos,omitnil,omitempty" name:"Cos"`

	// <p>真实 CFS 存储来源</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Cfs *CfsSource `json:"Cfs,omitnil,omitempty" name:"Cfs"`

	// <p>AgentCBS 配置</p>
	AgentCbs *AgentCbsSource `json:"AgentCbs,omitnil,omitempty" name:"AgentCbs"`
}

type StorageMount struct {
	// <p>存储挂载配置名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>存储配置</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	StorageSource *StorageSource `json:"StorageSource,omitnil,omitempty" name:"StorageSource"`

	// <p>沙箱实例本地挂载路径</p>
	MountPath *string `json:"MountPath,omitnil,omitempty" name:"MountPath"`

	// <p>存储挂载读写权限配置，默认为false</p>
	ReadOnly *bool `json:"ReadOnly,omitnil,omitempty" name:"ReadOnly"`

	// <p>Volume的引用</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Volume *VolumeRef `json:"Volume,omitnil,omitempty" name:"Volume"`

	// <p>VolumeTemplate 的引用以及派生规则</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	VolumeTemplate *VolumeTemplateRef `json:"VolumeTemplate,omitnil,omitempty" name:"VolumeTemplate"`
}

type StorageSource struct {
	// <p>对象存储桶配置</p>
	Cos *CosStorageSource `json:"Cos,omitnil,omitempty" name:"Cos"`

	// <p>镜像卷配置</p>
	Image *ImageStorageSource `json:"Image,omitnil,omitempty" name:"Image"`

	// <p>文件存储配置</p>
	Cfs *CfsStorageSource `json:"Cfs,omitnil,omitempty" name:"Cfs"`

	// <p>AgentBucket 存储配置</p>
	AgentBucket *AgentBucketStorageSource `json:"AgentBucket,omitnil,omitempty" name:"AgentBucket"`
}

type StorageSpec struct {
	// <p>COS 模板存储规格。</p><p>入参限制：StorageType 为 Cos 时使用，与 Cfs、AgentCbs 互斥。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Cos *CosSpec `json:"Cos,omitnil,omitempty" name:"Cos"`

	// <p>CFS 模板存储规格。</p><p>入参限制：StorageType 为 Cfs 时使用，与 Cos、AgentCbs 互斥。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Cfs *CfsSpec `json:"Cfs,omitnil,omitempty" name:"Cfs"`

	// <p>AgentCBS 模板存储规格。</p><p>入参限制：StorageType 为 AgentCbs 时使用，与 Cos、Cfs 互斥。</p>
	AgentCbs *AgentCbsSpec `json:"AgentCbs,omitnil,omitempty" name:"AgentCbs"`
}

// Predefined struct for user
type SyncRegistryRecordRequestParams struct {
	// <p>父 Registry ID。</p>
	RegistryId *string `json:"RegistryId,omitnil,omitempty" name:"RegistryId"`

	// <p>Record ID。</p>
	RecordId *string `json:"RecordId,omitnil,omitempty" name:"RecordId"`

	// <p>可选。指定要同步的目标 Version；与 Label 互斥；均省略时使用 Stable。</p>
	VersionId *string `json:"VersionId,omitnil,omitempty" name:"VersionId"`

	// <p>可选。指定要同步的目标 Label；与 VersionId 互斥；均省略时使用 Stable。Label 在请求开始时只解析一次。</p>
	Label *string `json:"Label,omitnil,omitempty" name:"Label"`

	// <p>可选，最大 4096 字符。若同步创建新 Version，将写入新 Version 的 ChangeLog；省略时保存为空。</p>
	ChangeLog *string `json:"ChangeLog,omitnil,omitempty" name:"ChangeLog"`
}

type SyncRegistryRecordRequest struct {
	*tchttp.BaseRequest
	
	// <p>父 Registry ID。</p>
	RegistryId *string `json:"RegistryId,omitnil,omitempty" name:"RegistryId"`

	// <p>Record ID。</p>
	RecordId *string `json:"RecordId,omitnil,omitempty" name:"RecordId"`

	// <p>可选。指定要同步的目标 Version；与 Label 互斥；均省略时使用 Stable。</p>
	VersionId *string `json:"VersionId,omitnil,omitempty" name:"VersionId"`

	// <p>可选。指定要同步的目标 Label；与 VersionId 互斥；均省略时使用 Stable。Label 在请求开始时只解析一次。</p>
	Label *string `json:"Label,omitnil,omitempty" name:"Label"`

	// <p>可选，最大 4096 字符。若同步创建新 Version，将写入新 Version 的 ChangeLog；省略时保存为空。</p>
	ChangeLog *string `json:"ChangeLog,omitnil,omitempty" name:"ChangeLog"`
}

func (r *SyncRegistryRecordRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *SyncRegistryRecordRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "RegistryId")
	delete(f, "RecordId")
	delete(f, "VersionId")
	delete(f, "Label")
	delete(f, "ChangeLog")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "SyncRegistryRecordRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type SyncRegistryRecordResponseParams struct {
	// <p>同步结果：UNCHANGED（远端无变化）/ VERSION_CREATED（远端有变化，已生成新 Version）/ FAILED（同步失败）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SyncStatus *string `json:"SyncStatus,omitnil,omitempty" name:"SyncStatus"`

	// <p>作为同步来源解析出的 Version ID（可能由 Label 解析而来）；不为空。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ResolvedVersionId *string `json:"ResolvedVersionId,omitnil,omitempty" name:"ResolvedVersionId"`

	// <p>SyncStatus=VERSION_CREATED 时返回：本次新建的 Version。</p>
	CreatedVersion *CloudRecordVersion `json:"CreatedVersion,omitnil,omitempty" name:"CreatedVersion"`

	// <p>SyncStatus=VERSION_CREATED 时返回：同步后的最新 Record。</p>
	Record *CloudRecord `json:"Record,omitnil,omitempty" name:"Record"`

	// <p>最后一次同步时间，ISO 8601 UTC。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	LastSyncTime *string `json:"LastSyncTime,omitnil,omitempty" name:"LastSyncTime"`

	// <p>失败错误码；SyncStatus=FAILED 时返回。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ErrorCode *string `json:"ErrorCode,omitnil,omitempty" name:"ErrorCode"`

	// <p>失败错误信息；SyncStatus=FAILED 时返回。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ErrorMessage *string `json:"ErrorMessage,omitnil,omitempty" name:"ErrorMessage"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type SyncRegistryRecordResponse struct {
	*tchttp.BaseResponse
	Response *SyncRegistryRecordResponseParams `json:"Response"`
}

func (r *SyncRegistryRecordResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *SyncRegistryRecordResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type Tag struct {
	// 标签键
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 标签值
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

// Predefined struct for user
type UpdatePreCacheImageCleanupPolicyRequestParams struct {
	// <p>清理策略ID</p>
	CleanupPolicyId *string `json:"CleanupPolicyId,omitnil,omitempty" name:"CleanupPolicyId"`

	// <p>清理策略名</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>镜像仓库地址</p><p>入参限制：精准匹配，不传或空串表示不限，最多 255 字符</p>
	RegistryHost *string `json:"RegistryHost,omitnil,omitempty" name:"RegistryHost"`

	// <p>镜像仓库名</p><p>入参限制：正则匹配，最多 256 字符，编译后指令数不超过 128，账号全部启用策略合计不超过 1280。不传或空串表示全部 Repo。</p>
	RepoPattern *string `json:"RepoPattern,omitnil,omitempty" name:"RepoPattern"`

	// <p>闲置过期时间</p><p>参数格式：正数 m/h/d</p>
	IdleTTL *string `json:"IdleTTL,omitnil,omitempty" name:"IdleTTL"`

	// <p>策略启用配置</p><p>枚举值：</p><ul><li>true： 启用策略</li><li>false： 禁用策略</li></ul><p>默认值：true</p>
	Enabled *bool `json:"Enabled,omitnil,omitempty" name:"Enabled"`
}

type UpdatePreCacheImageCleanupPolicyRequest struct {
	*tchttp.BaseRequest
	
	// <p>清理策略ID</p>
	CleanupPolicyId *string `json:"CleanupPolicyId,omitnil,omitempty" name:"CleanupPolicyId"`

	// <p>清理策略名</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>镜像仓库地址</p><p>入参限制：精准匹配，不传或空串表示不限，最多 255 字符</p>
	RegistryHost *string `json:"RegistryHost,omitnil,omitempty" name:"RegistryHost"`

	// <p>镜像仓库名</p><p>入参限制：正则匹配，最多 256 字符，编译后指令数不超过 128，账号全部启用策略合计不超过 1280。不传或空串表示全部 Repo。</p>
	RepoPattern *string `json:"RepoPattern,omitnil,omitempty" name:"RepoPattern"`

	// <p>闲置过期时间</p><p>参数格式：正数 m/h/d</p>
	IdleTTL *string `json:"IdleTTL,omitnil,omitempty" name:"IdleTTL"`

	// <p>策略启用配置</p><p>枚举值：</p><ul><li>true： 启用策略</li><li>false： 禁用策略</li></ul><p>默认值：true</p>
	Enabled *bool `json:"Enabled,omitnil,omitempty" name:"Enabled"`
}

func (r *UpdatePreCacheImageCleanupPolicyRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdatePreCacheImageCleanupPolicyRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "CleanupPolicyId")
	delete(f, "Name")
	delete(f, "RegistryHost")
	delete(f, "RepoPattern")
	delete(f, "IdleTTL")
	delete(f, "Enabled")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdatePreCacheImageCleanupPolicyRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdatePreCacheImageCleanupPolicyResponseParams struct {
	// <p>清理策略详情</p>
	CleanupPolicy *PreCacheImageCleanupPolicy `json:"CleanupPolicy,omitnil,omitempty" name:"CleanupPolicy"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdatePreCacheImageCleanupPolicyResponse struct {
	*tchttp.BaseResponse
	Response *UpdatePreCacheImageCleanupPolicyResponseParams `json:"Response"`
}

func (r *UpdatePreCacheImageCleanupPolicyResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdatePreCacheImageCleanupPolicyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateRegistryRecordRequestParams struct {
	// <p>Registry ID。</p>
	RegistryId *string `json:"RegistryId,omitnil,omitempty" name:"RegistryId"`

	// <p>Record ID。</p>
	RecordId *string `json:"RecordId,omitnil,omitempty" name:"RecordId"`

	// <p>Record 描述，可选。Record 更新模式下允许，允许空字符串清空；Version 创建模式禁止。</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>新 Version 的展示名，可选。仅 Version 创建模式允许。</p>
	VersionName *string `json:"VersionName,omitnil,omitempty" name:"VersionName"`

	// <p>新 Version 的变更原因，最大 4096 字符，可选。仅 Version 创建模式允许。</p>
	ChangeLog *string `json:"ChangeLog,omitnil,omitempty" name:"ChangeLog"`

	// <p>Version 创建模式：现有 Record 的 DescriptorType=MCP 时可提交。</p>
	MCPSource *CloudMCPSourceInput `json:"MCPSource,omitnil,omitempty" name:"MCPSource"`

	// <p>Version 创建模式：现有 Record 的 DescriptorType=A2A 或 AGUI 时可提交。</p>
	AgentSource *CloudAgentSourceInput `json:"AgentSource,omitnil,omitempty" name:"AgentSource"`

	// <p>Version 创建模式：现有 Record 的 DescriptorType=AGENT_SKILLS 时可提交。</p>
	SkillSource *CloudSkillSourceInput `json:"SkillSource,omitnil,omitempty" name:"SkillSource"`

	// <p>Version 创建模式：现有 Record 的 DescriptorType=CUSTOM 时可提交，必须是 JSON object 字符串。</p>
	CustomDescriptors *string `json:"CustomDescriptors,omitnil,omitempty" name:"CustomDescriptors"`

	// <p>Record 更新模式：Label 变更列表，最多 32 条，同一次请求中 Label Name 不可重复。</p>
	LabelMutations []*CloudRecordLabelMutation `json:"LabelMutations,omitnil,omitempty" name:"LabelMutations"`

	// <p>Skill 或 Plugin 后续版本的文件来源。PLUGIN 可使用 FILE 上传新文件，或使用 VERSION 复用同一 Record 的 READY 制品；Skill 仅通过 VERSION 复用现有文件。与其他内容来源互斥。</p><p>VERSION 只提交 Type、SourceVersionId；Metadata 和 SupportedHarnessVersions 由本次请求单独声明，不继承来源版本。</p>
	FileSource *CloudFileSourceInput `json:"FileSource,omitnil,omitempty" name:"FileSource"`

	// <p>资产版本支持的 Harness 引擎与具体版本列表。每个元素同时包含 HarnessEngine 和 HarnessEngineVersion，取值原样使用 DescribeHarnessEngineList 返回的选项。</p><p>入参限制：最多 128 个元素；两个字段均必填，长度 1～128，区分大小写，不允许空白、通配符或版本范围。按完整配对去重；不接受字符串数组或 null。</p><p>省略或空数组表示未声明兼容性，不表示兼容全部。仅随新 Version 写入，后续修改需创建新 Version。筛选时 supported_harness_engine 与 supported_harness_version 必须同时传入，并在同一元素中精确匹配。</p>
	SupportedHarnessVersions []*HarnessVersionReference `json:"SupportedHarnessVersions,omitnil,omitempty" name:"SupportedHarnessVersions"`

	// <p>版本元数据的 Name/Value 对象数组。</p><p>参数格式：每项仅包含必填的 Name、Value 两个字符串字段。Name 非空、小写且数组内唯一，不自动转换；重复 Name 即使 Value 相同也返回 InvalidParameter。Value 允许空字符串，保留大小写；不接受嵌套对象、数组或非字符串值。</p><p>默认值：空数组 []。创建新版本时省略或 [] 均为空，不继承；null、JSON 字符串和原生对象非法。响应按 Name 升序返回，旧 SQL NULL 归一为 []。服务内部使用 map[string]string，数据库 JSON 列保存对象。publisher 表示发布者展示名称；metadata.&lt;key&gt; 按完整小写名称精确筛选，规则不变。</p>
	Metadata []*MetadataEntry `json:"Metadata,omitnil,omitempty" name:"Metadata"`
}

type UpdateRegistryRecordRequest struct {
	*tchttp.BaseRequest
	
	// <p>Registry ID。</p>
	RegistryId *string `json:"RegistryId,omitnil,omitempty" name:"RegistryId"`

	// <p>Record ID。</p>
	RecordId *string `json:"RecordId,omitnil,omitempty" name:"RecordId"`

	// <p>Record 描述，可选。Record 更新模式下允许，允许空字符串清空；Version 创建模式禁止。</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>新 Version 的展示名，可选。仅 Version 创建模式允许。</p>
	VersionName *string `json:"VersionName,omitnil,omitempty" name:"VersionName"`

	// <p>新 Version 的变更原因，最大 4096 字符，可选。仅 Version 创建模式允许。</p>
	ChangeLog *string `json:"ChangeLog,omitnil,omitempty" name:"ChangeLog"`

	// <p>Version 创建模式：现有 Record 的 DescriptorType=MCP 时可提交。</p>
	MCPSource *CloudMCPSourceInput `json:"MCPSource,omitnil,omitempty" name:"MCPSource"`

	// <p>Version 创建模式：现有 Record 的 DescriptorType=A2A 或 AGUI 时可提交。</p>
	AgentSource *CloudAgentSourceInput `json:"AgentSource,omitnil,omitempty" name:"AgentSource"`

	// <p>Version 创建模式：现有 Record 的 DescriptorType=AGENT_SKILLS 时可提交。</p>
	SkillSource *CloudSkillSourceInput `json:"SkillSource,omitnil,omitempty" name:"SkillSource"`

	// <p>Version 创建模式：现有 Record 的 DescriptorType=CUSTOM 时可提交，必须是 JSON object 字符串。</p>
	CustomDescriptors *string `json:"CustomDescriptors,omitnil,omitempty" name:"CustomDescriptors"`

	// <p>Record 更新模式：Label 变更列表，最多 32 条，同一次请求中 Label Name 不可重复。</p>
	LabelMutations []*CloudRecordLabelMutation `json:"LabelMutations,omitnil,omitempty" name:"LabelMutations"`

	// <p>Skill 或 Plugin 后续版本的文件来源。PLUGIN 可使用 FILE 上传新文件，或使用 VERSION 复用同一 Record 的 READY 制品；Skill 仅通过 VERSION 复用现有文件。与其他内容来源互斥。</p><p>VERSION 只提交 Type、SourceVersionId；Metadata 和 SupportedHarnessVersions 由本次请求单独声明，不继承来源版本。</p>
	FileSource *CloudFileSourceInput `json:"FileSource,omitnil,omitempty" name:"FileSource"`

	// <p>资产版本支持的 Harness 引擎与具体版本列表。每个元素同时包含 HarnessEngine 和 HarnessEngineVersion，取值原样使用 DescribeHarnessEngineList 返回的选项。</p><p>入参限制：最多 128 个元素；两个字段均必填，长度 1～128，区分大小写，不允许空白、通配符或版本范围。按完整配对去重；不接受字符串数组或 null。</p><p>省略或空数组表示未声明兼容性，不表示兼容全部。仅随新 Version 写入，后续修改需创建新 Version。筛选时 supported_harness_engine 与 supported_harness_version 必须同时传入，并在同一元素中精确匹配。</p>
	SupportedHarnessVersions []*HarnessVersionReference `json:"SupportedHarnessVersions,omitnil,omitempty" name:"SupportedHarnessVersions"`

	// <p>版本元数据的 Name/Value 对象数组。</p><p>参数格式：每项仅包含必填的 Name、Value 两个字符串字段。Name 非空、小写且数组内唯一，不自动转换；重复 Name 即使 Value 相同也返回 InvalidParameter。Value 允许空字符串，保留大小写；不接受嵌套对象、数组或非字符串值。</p><p>默认值：空数组 []。创建新版本时省略或 [] 均为空，不继承；null、JSON 字符串和原生对象非法。响应按 Name 升序返回，旧 SQL NULL 归一为 []。服务内部使用 map[string]string，数据库 JSON 列保存对象。publisher 表示发布者展示名称；metadata.&lt;key&gt; 按完整小写名称精确筛选，规则不变。</p>
	Metadata []*MetadataEntry `json:"Metadata,omitnil,omitempty" name:"Metadata"`
}

func (r *UpdateRegistryRecordRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateRegistryRecordRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "RegistryId")
	delete(f, "RecordId")
	delete(f, "Description")
	delete(f, "VersionName")
	delete(f, "ChangeLog")
	delete(f, "MCPSource")
	delete(f, "AgentSource")
	delete(f, "SkillSource")
	delete(f, "CustomDescriptors")
	delete(f, "LabelMutations")
	delete(f, "FileSource")
	delete(f, "SupportedHarnessVersions")
	delete(f, "Metadata")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateRegistryRecordRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateRegistryRecordResponseParams struct {
	// <p>更新后的 Record。</p>
	Record *CloudRecord `json:"Record,omitnil,omitempty" name:"Record"`

	// <p>Version 创建模式返回：本次创建的新 Version。</p>
	Version *CloudRecordVersion `json:"Version,omitnil,omitempty" name:"Version"`

	// <p>Version 创建模式且 SkillSource.Type=TAR_PACKAGE 时返回。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	UploadURL *string `json:"UploadURL,omitnil,omitempty" name:"UploadURL"`

	// <p>Version 创建模式且 SkillSource.Type=TAR_PACKAGE 时返回。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ExpireTime *string `json:"ExpireTime,omitnil,omitempty" name:"ExpireTime"`

	// <p>Version 创建模式且 SkillSource.Type=TAR_PACKAGE 时返回。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ContentStatus *string `json:"ContentStatus,omitnil,omitempty" name:"ContentStatus"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateRegistryRecordResponse struct {
	*tchttp.BaseResponse
	Response *UpdateRegistryRecordResponseParams `json:"Response"`
}

func (r *UpdateRegistryRecordResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateRegistryRecordResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateRegistryRequestParams struct {
	// <p>Registry ID。</p>
	RegistryId *string `json:"RegistryId,omitnil,omitempty" name:"RegistryId"`

	// <p>新的描述；必填；最长 4096。</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`
}

type UpdateRegistryRequest struct {
	*tchttp.BaseRequest
	
	// <p>Registry ID。</p>
	RegistryId *string `json:"RegistryId,omitnil,omitempty" name:"RegistryId"`

	// <p>新的描述；必填；最长 4096。</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`
}

func (r *UpdateRegistryRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateRegistryRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "RegistryId")
	delete(f, "Description")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateRegistryRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateRegistryResponseParams struct {
	// <p>更新后的 Registry 详情。</p>
	Registry *CloudRegistry `json:"Registry,omitnil,omitempty" name:"Registry"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateRegistryResponse struct {
	*tchttp.BaseResponse
	Response *UpdateRegistryResponseParams `json:"Response"`
}

func (r *UpdateRegistryResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateRegistryResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateSandboxInstanceRequestParams struct {
	// <p>沙箱实例ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 手动设置实例还需运行多久，如 5m、300s、1h。未传入时保持原设置；传入后从本次设置开始重新计时。仅正在运行、且未设置为永久运行的实例可修改。修改时不会缩短已获得的自动续期时间。
	Timeout *string `json:"Timeout,omitnil,omitempty" name:"Timeout"`

	// 实例元数据。
	Metadata []*MetadataVar `json:"Metadata,omitnil,omitempty" name:"Metadata"`
}

type UpdateSandboxInstanceRequest struct {
	*tchttp.BaseRequest
	
	// <p>沙箱实例ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 手动设置实例还需运行多久，如 5m、300s、1h。未传入时保持原设置；传入后从本次设置开始重新计时。仅正在运行、且未设置为永久运行的实例可修改。修改时不会缩短已获得的自动续期时间。
	Timeout *string `json:"Timeout,omitnil,omitempty" name:"Timeout"`

	// 实例元数据。
	Metadata []*MetadataVar `json:"Metadata,omitnil,omitempty" name:"Metadata"`
}

func (r *UpdateSandboxInstanceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateSandboxInstanceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "Timeout")
	delete(f, "Metadata")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateSandboxInstanceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateSandboxInstanceResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateSandboxInstanceResponse struct {
	*tchttp.BaseResponse
	Response *UpdateSandboxInstanceResponseParams `json:"Response"`
}

func (r *UpdateSandboxInstanceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateSandboxInstanceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateSandboxToolRequestParams struct {
	// <p>沙箱工具ID</p>
	ToolId *string `json:"ToolId,omitnil,omitempty" name:"ToolId"`

	// <p>沙箱工具描述，最大长度200字符</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>网络配置</p>
	NetworkConfiguration *NetworkConfiguration `json:"NetworkConfiguration,omitnil,omitempty" name:"NetworkConfiguration"`

	// <p>标签</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>沙箱工具自定义配置</p>
	CustomConfiguration *CustomConfiguration `json:"CustomConfiguration,omitnil,omitempty" name:"CustomConfiguration"`

	// <p>桌面电脑环境类沙箱配置</p>
	ComputerConfiguration *ComputerConfiguration `json:"ComputerConfiguration,omitnil,omitempty" name:"ComputerConfiguration"`

	// <p>按挂载名称更新沙箱工具已有镜像卷的镜像来源和镜像内目录。</p><p>入参限制：每项须提供已有镜像卷的 Name，以及 StorageSource.Image 中的 Reference 和 ImageRegistryType。同一请求中的 Name 须唯一。Reference 须包含镜像标签或 SHA-256 摘要。</p><p>取值参考：[{&quot;Name&quot;:&quot;runtime&quot;,&quot;StorageSource&quot;:{&quot;Image&quot;:{&quot;Reference&quot;:&quot;ccr.ccs.tencentyun.com/example/runtime:v2&quot;,&quot;ImageRegistryType&quot;:&quot;personal&quot;,&quot;SubPath&quot;:&quot;assets&quot;}}}]</p><p>省略本参数或传空数组时保留原配置。SubPath 省略时保留原目录，传空字符串时使用镜像根目录，传非空路径时使用指定目录。工具沿用原有 MountPath 和 ReadOnly，镜像摘要由服务解析。</p>
	StorageMounts []*StorageMount `json:"StorageMounts,omitnil,omitempty" name:"StorageMounts"`


	LogConfiguration *LogConfiguration `json:"LogConfiguration,omitnil,omitempty" name:"LogConfiguration"`
}

type UpdateSandboxToolRequest struct {
	*tchttp.BaseRequest
	
	// <p>沙箱工具ID</p>
	ToolId *string `json:"ToolId,omitnil,omitempty" name:"ToolId"`

	// <p>沙箱工具描述，最大长度200字符</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>网络配置</p>
	NetworkConfiguration *NetworkConfiguration `json:"NetworkConfiguration,omitnil,omitempty" name:"NetworkConfiguration"`

	// <p>标签</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>沙箱工具自定义配置</p>
	CustomConfiguration *CustomConfiguration `json:"CustomConfiguration,omitnil,omitempty" name:"CustomConfiguration"`

	// <p>桌面电脑环境类沙箱配置</p>
	ComputerConfiguration *ComputerConfiguration `json:"ComputerConfiguration,omitnil,omitempty" name:"ComputerConfiguration"`

	// <p>按挂载名称更新沙箱工具已有镜像卷的镜像来源和镜像内目录。</p><p>入参限制：每项须提供已有镜像卷的 Name，以及 StorageSource.Image 中的 Reference 和 ImageRegistryType。同一请求中的 Name 须唯一。Reference 须包含镜像标签或 SHA-256 摘要。</p><p>取值参考：[{&quot;Name&quot;:&quot;runtime&quot;,&quot;StorageSource&quot;:{&quot;Image&quot;:{&quot;Reference&quot;:&quot;ccr.ccs.tencentyun.com/example/runtime:v2&quot;,&quot;ImageRegistryType&quot;:&quot;personal&quot;,&quot;SubPath&quot;:&quot;assets&quot;}}}]</p><p>省略本参数或传空数组时保留原配置。SubPath 省略时保留原目录，传空字符串时使用镜像根目录，传非空路径时使用指定目录。工具沿用原有 MountPath 和 ReadOnly，镜像摘要由服务解析。</p>
	StorageMounts []*StorageMount `json:"StorageMounts,omitnil,omitempty" name:"StorageMounts"`

	LogConfiguration *LogConfiguration `json:"LogConfiguration,omitnil,omitempty" name:"LogConfiguration"`
}

func (r *UpdateSandboxToolRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateSandboxToolRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ToolId")
	delete(f, "Description")
	delete(f, "NetworkConfiguration")
	delete(f, "Tags")
	delete(f, "CustomConfiguration")
	delete(f, "ComputerConfiguration")
	delete(f, "StorageMounts")
	delete(f, "LogConfiguration")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateSandboxToolRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateSandboxToolResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateSandboxToolResponse struct {
	*tchttp.BaseResponse
	Response *UpdateSandboxToolResponseParams `json:"Response"`
}

func (r *UpdateSandboxToolResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateSandboxToolResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateVolumeRequestParams struct {
	// <p>稳定 Volume ID，格式 vol-xxxxxxxx</p>
	VolumeId *string `json:"VolumeId,omitnil,omitempty" name:"VolumeId"`

	// <p>标签</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>volume 名称</p><p> 和 VolumeId 二选一</p>
	VolumeName *string `json:"VolumeName,omitnil,omitempty" name:"VolumeName"`
}

type UpdateVolumeRequest struct {
	*tchttp.BaseRequest
	
	// <p>稳定 Volume ID，格式 vol-xxxxxxxx</p>
	VolumeId *string `json:"VolumeId,omitnil,omitempty" name:"VolumeId"`

	// <p>标签</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>volume 名称</p><p> 和 VolumeId 二选一</p>
	VolumeName *string `json:"VolumeName,omitnil,omitempty" name:"VolumeName"`
}

func (r *UpdateVolumeRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateVolumeRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "VolumeId")
	delete(f, "Tags")
	delete(f, "VolumeName")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateVolumeRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateVolumeResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateVolumeResponse struct {
	*tchttp.BaseResponse
	Response *UpdateVolumeResponseParams `json:"Response"`
}

func (r *UpdateVolumeResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateVolumeResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateVolumeTemplateRequestParams struct {
	// <p>稳定 VolumeTemplate ID，格式 volt-xxxxxxxx</p>
	VolumeTemplateId *string `json:"VolumeTemplateId,omitnil,omitempty" name:"VolumeTemplateId"`

	// <p>标签</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>默认容量</p>
	DefaultCapacity *string `json:"DefaultCapacity,omitnil,omitempty" name:"DefaultCapacity"`

	// <p>Template 名称</p><p>和VolumeTemplateId 二选一</p>
	VolumeTemplateName *string `json:"VolumeTemplateName,omitnil,omitempty" name:"VolumeTemplateName"`
}

type UpdateVolumeTemplateRequest struct {
	*tchttp.BaseRequest
	
	// <p>稳定 VolumeTemplate ID，格式 volt-xxxxxxxx</p>
	VolumeTemplateId *string `json:"VolumeTemplateId,omitnil,omitempty" name:"VolumeTemplateId"`

	// <p>标签</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>默认容量</p>
	DefaultCapacity *string `json:"DefaultCapacity,omitnil,omitempty" name:"DefaultCapacity"`

	// <p>Template 名称</p><p>和VolumeTemplateId 二选一</p>
	VolumeTemplateName *string `json:"VolumeTemplateName,omitnil,omitempty" name:"VolumeTemplateName"`
}

func (r *UpdateVolumeTemplateRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateVolumeTemplateRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "VolumeTemplateId")
	delete(f, "Tags")
	delete(f, "DefaultCapacity")
	delete(f, "VolumeTemplateName")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateVolumeTemplateRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateVolumeTemplateResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateVolumeTemplateResponse struct {
	*tchttp.BaseResponse
	Response *UpdateVolumeTemplateResponseParams `json:"Response"`
}

func (r *UpdateVolumeTemplateResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateVolumeTemplateResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type VPCConfig struct {
	// <p>VPC子网ID列表</p>
	SubnetIds []*string `json:"SubnetIds,omitnil,omitempty" name:"SubnetIds"`

	// <p>安全组ID列表</p>
	SecurityGroupIds []*string `json:"SecurityGroupIds,omitnil,omitempty" name:"SecurityGroupIds"`
}

type Volume struct {
	// <p>数据卷唯一标识。</p><p>参数格式：以 vol- 开头，后接 UUID 字符串。</p><p>请使用接口返回的完整 ID。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	VolumeId *string `json:"VolumeId,omitnil,omitempty" name:"VolumeId"`

	// <p>Volume 名称</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	VolumeName *string `json:"VolumeName,omitnil,omitempty" name:"VolumeName"`

	// <p>数据卷访问模式。</p><p>枚举值：</p><ul><li>ReadWriteOnce： 同一个数据卷同一时间仅允许一个沙箱实例读写挂载。</li><li>ReadWriteMany： 允许多个沙箱实例同时读写挂载同一个数据卷。</li><li>ReadOnlyMany： 允许多个沙箱实例同时只读挂载同一个数据卷。</li></ul><p>访问模式约束同一个数据卷的并发挂载能力。AgentCBS 数据卷使用 ReadWriteOnce。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AccessMode *string `json:"AccessMode,omitnil,omitempty" name:"AccessMode"`

	// <p>数据卷回收策略。</p><p>枚举值：</p><ul><li>Retain： 沙箱实例停止后保留数据卷。</li><li>Delete： 沙箱实例停止后自动删除模板派生的 ReadWriteOnce 数据卷记录；不会删除 COS/CFS 底层数据。</li></ul><p>独立创建的数据卷使用 Retain；模板派生数据卷继承模板策略。ReadWriteMany 和 ReadOnlyMany 数据卷不会因单个实例停止而自动回收。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ReclaimPolicy *string `json:"ReclaimPolicy,omitnil,omitempty" name:"ReclaimPolicy"`

	// <p>数据卷生命周期状态。</p><p>枚举值：</p><ul><li>CREATING： 创建中。</li><li>ACTIVE： 可供引用和挂载。</li><li>DELETING： 删除中。</li><li>DELETED： 已删除。</li><li>FAILED： 创建失败。</li></ul><p>该字段不区分已挂载和未挂载；ReadWriteOnce 数据卷的当前挂载实例见 MountedInstanceId。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>数据卷存储类型。</p><p>枚举值：</p><ul><li>Cos： COS 对象存储。</li><li>Cfs： CFS 文件存储，包含 AgentCFS。</li><li>AgentCbs： AgentCBS 数据盘。</li></ul><p>Storage 中的对应成员与该值一致。AgentCFS 使用 Cfs 类型。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	StorageType *string `json:"StorageType,omitnil,omitempty" name:"StorageType"`

	// <p>真实存储信息；内部类型字段与 StorageType 一致</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Storage *Storage `json:"Storage,omitnil,omitempty" name:"Storage"`

	// <p>派生数据卷的来源存储模板 ID。</p><p>参数格式：volt-xxxxxxxx。</p><p>仅模板派生的数据卷返回；独立创建的数据卷不返回。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	VolumeTemplateId *string `json:"VolumeTemplateId,omitnil,omitempty" name:"VolumeTemplateId"`

	// <p>模板派生数据卷实际使用的复用键。</p><p>与来源模板共同标识派生卷的复用身份，独立创建的数据卷不返回。未显式指定复用键时，ReadWriteOnce 使用系统生成的唯一键，ReadWriteMany 和 ReadOnlyMany 使用 <code>__shared__</code>。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ReuseKey *string `json:"ReuseKey,omitnil,omitempty" name:"ReuseKey"`

	// <p>AgentCBS 数据盘容量。</p><p>参数格式：正整数后接 Gi，不包含前导零。</p><p>仅 AgentCbs 类型使用该字段；COS/CFS 数据卷不返回。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Capacity *string `json:"Capacity,omitnil,omitempty" name:"Capacity"`

	// <p>Standalone 自有标签；派生 Volume 投影模板标签</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>数据卷创建时间。</p><p>参数格式：UTC 时间，格式为 YYYY-MM-DDTHH:mm:ssZ。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreatedAt *string `json:"CreatedAt,omitnil,omitempty" name:"CreatedAt"`

	// <p>数据卷更新时间。</p><p>参数格式：UTC 时间，格式为 YYYY-MM-DDTHH:mm:ssZ。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	UpdatedAt *string `json:"UpdatedAt,omitnil,omitempty" name:"UpdatedAt"`

	// <p>数据卷预留的存储访问角色 ARN。</p><p>当前仅保存并返回该配置，不作为数据卷存储凭证来源；实际凭证仍使用 SandboxTool.RoleArn。未配置时不返回。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	StorageRoleArn *string `json:"StorageRoleArn,omitnil,omitempty" name:"StorageRoleArn"`

	// <p>当前挂载该 ReadWriteOnce 数据卷的沙箱实例 ID。</p><p>未挂载或访问模式不是 ReadWriteOnce 时不返回。</p>
	MountedInstanceId *string `json:"MountedInstanceId,omitnil,omitempty" name:"MountedInstanceId"`
}

type VolumeRef struct {
	// <p>Volume 名称；服务端在当前认证 AppId 下解析为稳定 VolumeId</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	VolumeName *string `json:"VolumeName,omitnil,omitempty" name:"VolumeName"`

	// <p>稳定 Volume ID，格式 vol-xxxxxxxx</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	VolumeId *string `json:"VolumeId,omitnil,omitempty" name:"VolumeId"`
}

type VolumeTemplate struct {
	// <p>存储模板 ID。</p><p>参数格式：volt-xxxxxxxx。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	VolumeTemplateId *string `json:"VolumeTemplateId,omitnil,omitempty" name:"VolumeTemplateId"`

	// <p>存储模板名称。</p><p>参数格式：仅支持小写字母、数字、连字符（-）和下划线（_），且必须以小写字母或数字开头。</p><p>入参限制：长度为 1～128 个字符；同一账号内未删除的模板名称不可重复。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	VolumeTemplateName *string `json:"VolumeTemplateName,omitnil,omitempty" name:"VolumeTemplateName"`

	// <p>派生数据卷的访问模式。</p><p>入参限制：AgentCBS 仅支持 ReadWriteOnce。</p><p>枚举值：</p><ul><li>ReadWriteOnce： 同一数据卷同一时间仅允许一个沙箱实例挂载，可读写。</li><li>ReadWriteMany： 支持多个沙箱实例读写。</li><li>ReadOnlyMany： 支持多个沙箱实例只读挂载。</li></ul>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AccessMode *string `json:"AccessMode,omitnil,omitempty" name:"AccessMode"`

	// <p>派生数据卷的回收策略。</p><p>入参限制：AgentCBS 仅支持 Retain。</p><p>枚举值：</p><ul><li>Retain： 实例停止后保留数据卷。</li><li>Delete： 实例停止后回收其使用的派生 ReadWriteOnce 数据卷记录，不删除 COS/CFS 中的实际数据。</li></ul><p>ReadWriteMany 和 ReadOnlyMany 数据卷不随单个实例停止自动回收。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ReclaimPolicy *string `json:"ReclaimPolicy,omitnil,omitempty" name:"ReclaimPolicy"`

	// <p>存储模板状态。</p><p>枚举值：</p><ul><li>CREATING： 创建中。</li><li>ACTIVE： 可用。</li><li>DELETING： 删除中。</li><li>FAILED： 创建失败。</li></ul>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>存储模板的存储规格。</p><p>入参限制：Cos、Cfs、AgentCbs 必须且只能设置一个，并与 StorageType 对应。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	StorageSpec *StorageSpec `json:"StorageSpec,omitnil,omitempty" name:"StorageSpec"`

	// <p>存储类型。</p><p>入参限制：StorageSpec 中对应类型的字段必须与本字段一致。</p><p>枚举值：</p><ul><li>Cos： COS 对象存储。</li><li>Cfs： CFS 文件存储。</li><li>AgentCbs： AgentCBS 数据盘。</li></ul><p>Agent CFS 同样使用 Cfs 类型。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	StorageType *string `json:"StorageType,omitnil,omitempty" name:"StorageType"`

	// <p>派生数据卷的名称模板。</p><p>参数格式：支持 ${reuse_key} 变量，不支持其他变量。新建模板的派生卷名称为“模板名称-替换复用键后的名称模板”。</p><p>入参限制：最长 256 个字符。新建存储模板时必须且只能包含一次 ${reuse_key}；最终派生的数据卷名称不得超过 128 个字符。</p><p>历史模板仍兼容原有命名规则。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	VolumeNamePattern *string `json:"VolumeNamePattern,omitnil,omitempty" name:"VolumeNamePattern"`

	// <p>AgentCBS 模板的兼容容量字段。</p><p>参数格式：AgentCBS 容量使用无前导零的正整数加 Gi 后缀。</p><p>入参限制：创建 AgentCBS 模板时应使用 StorageSpec.AgentCbs.Capacity；同时填写本字段时，两者必须一致。</p><p>更新时可通过本字段调整模板容量，仅影响此后新生成的数据卷，复用已有数据卷时容量不变。COS/CFS 不使用本字段限制容量。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DefaultCapacity *string `json:"DefaultCapacity,omitnil,omitempty" name:"DefaultCapacity"`

	// <p>预留的存储访问角色 ARN。</p><p>入参限制：AgentCBS 不支持填写本字段。</p><p>当前不作为挂载鉴权角色的来源。COS 挂载使用沙箱工具的 RoleArn。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	StorageRoleArn *string `json:"StorageRoleArn,omitnil,omitempty" name:"StorageRoleArn"`

	// <p>存储模板的资源标签。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>存储模板创建时间。</p><p>参数格式：采用 UTC 时间，格式为 YYYY-MM-DDTHH:mm:ssZ。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreatedAt *string `json:"CreatedAt,omitnil,omitempty" name:"CreatedAt"`

	// <p>存储模板更新时间。</p><p>参数格式：采用 UTC 时间，格式为 YYYY-MM-DDTHH:mm:ssZ。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	UpdatedAt *string `json:"UpdatedAt,omitnil,omitempty" name:"UpdatedAt"`
}

type VolumeTemplateRef struct {
	// <p>VolumeTemplate 名称</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	VolumeTemplateName *string `json:"VolumeTemplateName,omitnil,omitempty" name:"VolumeTemplateName"`

	// <p>复用键，可为字面量或 ${metadata.xxx}</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ReuseKey *string `json:"ReuseKey,omitnil,omitempty" name:"ReuseKey"`
}

type WAAConfiguration struct {
	// <p>自定义waa镜像ID</p>
	ImageId *string `json:"ImageId,omitnil,omitempty" name:"ImageId"`

	// <p>WAA 沙箱的桌面分辨率配置，单位为像素。</p>
	Resolution *Resolution `json:"Resolution,omitnil,omitempty" name:"Resolution"`

	// <p>WAA 沙箱实例的一次性初始化脚本，在实例交付前执行。</p>
	InitScript *InitScript `json:"InitScript,omitnil,omitempty" name:"InitScript"`
}