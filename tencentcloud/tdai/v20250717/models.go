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

package v20250717

import (
    tcerr "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/errors"
    tchttp "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/http"
    "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/json"
)

type Agent struct {
	// 智能体Id
	AgentId *string `json:"AgentId,omitnil,omitempty" name:"AgentId"`

	// 智能体名称
	AgentName *string `json:"AgentName,omitnil,omitempty" name:"AgentName"`

	// 智能体类型
	AgentInternalName *string `json:"AgentInternalName,omitnil,omitempty" name:"AgentInternalName"`

	// 架构：共享版-intranet，企业版-userVpc
	DeployPlace *string `json:"DeployPlace,omitnil,omitempty" name:"DeployPlace"`

	// 智能体状态
	AgentStatus *string `json:"AgentStatus,omitnil,omitempty" name:"AgentStatus"`

	// 默认版本
	DefaultVersion *string `json:"DefaultVersion,omitnil,omitempty" name:"DefaultVersion"`

	// 智能体模式
	AgentType *string `json:"AgentType,omitnil,omitempty" name:"AgentType"`

	// 描述
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 创建者
	Creator *string `json:"Creator,omitnil,omitempty" name:"Creator"`

	// 创建时间
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 更新者
	Updater *string `json:"Updater,omitnil,omitempty" name:"Updater"`

	// 更新时间
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`
}

type AgentDutyTask struct {
	// 任务ID
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 任务创建时间
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 任务开始运行时间
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 任务结束时间
	FinishTime *string `json:"FinishTime,omitnil,omitempty" name:"FinishTime"`

	// 任务状态
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// 对外展示的Extra信息
	ResultExtraKey []*string `json:"ResultExtraKey,omitnil,omitempty" name:"ResultExtraKey"`

	// 业务的额外敏感信息
	Extra []*ExtraInfo `json:"Extra,omitnil,omitempty" name:"Extra"`
}

type AgentInstance struct {
	// <p>智能体实例ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>智能体实例名称</p>
	InstanceName *string `json:"InstanceName,omitnil,omitempty" name:"InstanceName"`

	// <p>智能体ID</p>
	AgentId *string `json:"AgentId,omitnil,omitempty" name:"AgentId"`

	// <p>智能体名称</p>
	AgentName *string `json:"AgentName,omitnil,omitempty" name:"AgentName"`

	// <p>智能体类型</p>
	AgentInternalName *string `json:"AgentInternalName,omitnil,omitempty" name:"AgentInternalName"`

	// <p>智能体服务模式</p>
	AgentType *string `json:"AgentType,omitnil,omitempty" name:"AgentType"`

	// <p>智能体版本</p>
	AgentVersion *string `json:"AgentVersion,omitnil,omitempty" name:"AgentVersion"`

	// <p>智能体实例状态</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>智能体实例参数列表</p>
	Parameters []*Parameter `json:"Parameters,omitnil,omitempty" name:"Parameters"`

	// <p>创建时间</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>修改时间</p>
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// <p>资源绑定Tag列表</p>
	Tags []*TagItem `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>部署位置,intranet-共享版，userVpc-专享版</p>
	DeployPlace *string `json:"DeployPlace,omitnil,omitempty" name:"DeployPlace"`

	// <p>关联的告警策略ID。</p>
	PolicyIds []*string `json:"PolicyIds,omitnil,omitempty" name:"PolicyIds"`

	// <p>无</p>
	ClawConfig *ClawConfigInfo `json:"ClawConfig,omitnil,omitempty" name:"ClawConfig"`

	// <p>无</p>
	InstanceType *string `json:"InstanceType,omitnil,omitempty" name:"InstanceType"`

	// <p>无</p>
	AllowedActions []*string `json:"AllowedActions,omitnil,omitempty" name:"AllowedActions"`

	// <p>无</p>
	LastActiveTime *string `json:"LastActiveTime,omitnil,omitempty" name:"LastActiveTime"`

	// <p>无</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>发货进度详情</p>
	CreatingProgress *CreatingProgress `json:"CreatingProgress,omitnil,omitempty" name:"CreatingProgress"`

	// <p>实例关联的角色名称</p>
	RoleName *string `json:"RoleName,omitnil,omitempty" name:"RoleName"`

	// <p>实例下线时间</p><p>参数格式：2026-08-12 17:02:43</p>
	OfflineTime *string `json:"OfflineTime,omitnil,omitempty" name:"OfflineTime"`

	// <p>商业化资源归属</p>
	ProductName *string `json:"ProductName,omitnil,omitempty" name:"ProductName"`

	// <p>具备能力</p>
	Capabilities []*string `json:"Capabilities,omitnil,omitempty" name:"Capabilities"`

	// <p>是否是免部署实例</p>
	DeploymentFree *bool `json:"DeploymentFree,omitnil,omitempty" name:"DeploymentFree"`

	// <p>agent memory 服务详情</p>
	AgentMem *AgentMemInfo `json:"AgentMem,omitnil,omitempty" name:"AgentMem"`

	// <p>关联的 memory（AGM）实例ID（仅免部署实例有值）</p>
	MemInstanceId *string `json:"MemInstanceId,omitnil,omitempty" name:"MemInstanceId"`
}

type AgentMemInfo struct {
	// <p>Memory实例ID</p>
	MemInstanceId *string `json:"MemInstanceId,omitnil,omitempty" name:"MemInstanceId"`

	// <p>1=active, 0=disabled（软删/关闭/下线历史行）</p>
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>0=待安装,1=成功,2=失败待重试,3=开启中,4=关闭中/已关闭</p>
	InstallStatus *int64 `json:"InstallStatus,omitnil,omitempty" name:"InstallStatus"`

	// <p>creating/online/isolated/error/</p>
	MemStatus *string `json:"MemStatus,omitnil,omitempty" name:"MemStatus"`
}

type Attachments struct {
	// <p>cos key</p>
	CosKey *string `json:"CosKey,omitnil,omitempty" name:"CosKey"`

	// <p>图片类型</p>
	MimeType *string `json:"MimeType,omitnil,omitempty" name:"MimeType"`

	// <p>原始文件名</p>
	FileName *string `json:"FileName,omitnil,omitempty" name:"FileName"`
}

type ChatBrief struct {
	// 主账号Id
	AppId *int64 `json:"AppId,omitnil,omitempty" name:"AppId"`

	// 主账号uin
	Uin *string `json:"Uin,omitnil,omitempty" name:"Uin"`

	// 子账号uin
	OwnerUin *string `json:"OwnerUin,omitnil,omitempty" name:"OwnerUin"`

	// 智能体实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 会话ID
	ChatId *string `json:"ChatId,omitnil,omitempty" name:"ChatId"`

	// 创建时间
	CreateTime *int64 `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 会话标题
	Title *string `json:"Title,omitnil,omitempty" name:"Title"`

	// 会话状态
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// 最后一条流式ID
	LastStreamingId *string `json:"LastStreamingId,omitnil,omitempty" name:"LastStreamingId"`

	// 最后一条流式TokenID
	LastStreamingTokenId *int64 `json:"LastStreamingTokenId,omitnil,omitempty" name:"LastStreamingTokenId"`
}

type ChatDetail struct {
	// 角色
	Role *string `json:"Role,omitnil,omitempty" name:"Role"`

	// 用户消息
	UserMessage *string `json:"UserMessage,omitnil,omitempty" name:"UserMessage"`

	// 助手消息
	// 注意：此字段可能返回 null，表示取不到有效值。
	AssistantMessage []*CreateChatCompletionRes `json:"AssistantMessage,omitnil,omitempty" name:"AssistantMessage"`
}

type ClawConfigInfo struct {
	// <p>无</p>
	TemplateId *int64 `json:"TemplateId,omitnil,omitempty" name:"TemplateId"`

	// <p>无</p>
	DbTypes []*string `json:"DbTypes,omitnil,omitempty" name:"DbTypes"`

	// <p>无</p>
	Deploy *ClawDeployInfo `json:"Deploy,omitnil,omitempty" name:"Deploy"`
}

type ClawDeployInfo struct {
	// <p>无</p>
	UserVpcId *string `json:"UserVpcId,omitnil,omitempty" name:"UserVpcId"`

	// <p>无</p>
	UserSubnetId *string `json:"UserSubnetId,omitnil,omitempty" name:"UserSubnetId"`

	// <p>无</p>
	UserVpcRegion *string `json:"UserVpcRegion,omitnil,omitempty" name:"UserVpcRegion"`
}

type CodeRepo struct {
	// 代码仓库地址
	RepoUrl *string `json:"RepoUrl,omitnil,omitempty" name:"RepoUrl"`

	// 分支名
	Branch *string `json:"Branch,omitnil,omitempty" name:"Branch"`

	// Commit信息
	GitCommitPipelines []*string `json:"GitCommitPipelines,omitnil,omitempty" name:"GitCommitPipelines"`

	// 数据库ORM类型
	GitORMType *string `json:"GitORMType,omitnil,omitempty" name:"GitORMType"`

	// 代码编写语言
	GitCodeLanguage *string `json:"GitCodeLanguage,omitnil,omitempty" name:"GitCodeLanguage"`
}

// Predefined struct for user
type ContinueAgentWorkRequestParams struct {
	// 实例ID，为空时查询所有，如果填写则会根据InstanceId筛选
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// Agent任务类型
	AgentTaskType *string `json:"AgentTaskType,omitnil,omitempty" name:"AgentTaskType"`
}

type ContinueAgentWorkRequest struct {
	*tchttp.BaseRequest
	
	// 实例ID，为空时查询所有，如果填写则会根据InstanceId筛选
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// Agent任务类型
	AgentTaskType *string `json:"AgentTaskType,omitnil,omitempty" name:"AgentTaskType"`
}

func (r *ContinueAgentWorkRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ContinueAgentWorkRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "AgentTaskType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ContinueAgentWorkRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ContinueAgentWorkResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ContinueAgentWorkResponse struct {
	*tchttp.BaseResponse
	Response *ContinueAgentWorkResponseParams `json:"Response"`
}

func (r *ContinueAgentWorkResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ContinueAgentWorkResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateAgentInstanceRequestParams struct {
	// <p>智能体ID</p>
	AgentId *string `json:"AgentId,omitnil,omitempty" name:"AgentId"`

	// <p>智能体版本</p>
	AgentVersion *string `json:"AgentVersion,omitnil,omitempty" name:"AgentVersion"`

	// <p>实例名</p>
	InstanceName *string `json:"InstanceName,omitnil,omitempty" name:"InstanceName"`

	// <p>智能体实例的参数列表</p>
	Parameters []*Parameter `json:"Parameters,omitnil,omitempty" name:"Parameters"`

	// <p>资源的标签信息</p>
	Tags []*TagItem `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>无</p>
	InstanceType *string `json:"InstanceType,omitnil,omitempty" name:"InstanceType"`

	// <p>无</p>
	TemplateId *int64 `json:"TemplateId,omitnil,omitempty" name:"TemplateId"`

	// <p>无</p>
	Skills []*string `json:"Skills,omitnil,omitempty" name:"Skills"`

	// <p>无</p>
	SoulId *int64 `json:"SoulId,omitnil,omitempty" name:"SoulId"`

	// <p>无</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>企业版是否使用平台大账号模式发货</p>
	UsePlatformAccount *bool `json:"UsePlatformAccount,omitnil,omitempty" name:"UsePlatformAccount"`

	// <p>是否是免部署实例</p>
	DeploymentFree *bool `json:"DeploymentFree,omitnil,omitempty" name:"DeploymentFree"`

	// <p>是否支持记忆</p>
	EnableMemory *bool `json:"EnableMemory,omitnil,omitempty" name:"EnableMemory"`
}

type CreateAgentInstanceRequest struct {
	*tchttp.BaseRequest
	
	// <p>智能体ID</p>
	AgentId *string `json:"AgentId,omitnil,omitempty" name:"AgentId"`

	// <p>智能体版本</p>
	AgentVersion *string `json:"AgentVersion,omitnil,omitempty" name:"AgentVersion"`

	// <p>实例名</p>
	InstanceName *string `json:"InstanceName,omitnil,omitempty" name:"InstanceName"`

	// <p>智能体实例的参数列表</p>
	Parameters []*Parameter `json:"Parameters,omitnil,omitempty" name:"Parameters"`

	// <p>资源的标签信息</p>
	Tags []*TagItem `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>无</p>
	InstanceType *string `json:"InstanceType,omitnil,omitempty" name:"InstanceType"`

	// <p>无</p>
	TemplateId *int64 `json:"TemplateId,omitnil,omitempty" name:"TemplateId"`

	// <p>无</p>
	Skills []*string `json:"Skills,omitnil,omitempty" name:"Skills"`

	// <p>无</p>
	SoulId *int64 `json:"SoulId,omitnil,omitempty" name:"SoulId"`

	// <p>无</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>企业版是否使用平台大账号模式发货</p>
	UsePlatformAccount *bool `json:"UsePlatformAccount,omitnil,omitempty" name:"UsePlatformAccount"`

	// <p>是否是免部署实例</p>
	DeploymentFree *bool `json:"DeploymentFree,omitnil,omitempty" name:"DeploymentFree"`

	// <p>是否支持记忆</p>
	EnableMemory *bool `json:"EnableMemory,omitnil,omitempty" name:"EnableMemory"`
}

func (r *CreateAgentInstanceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateAgentInstanceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "AgentId")
	delete(f, "AgentVersion")
	delete(f, "InstanceName")
	delete(f, "Parameters")
	delete(f, "Tags")
	delete(f, "InstanceType")
	delete(f, "TemplateId")
	delete(f, "Skills")
	delete(f, "SoulId")
	delete(f, "Description")
	delete(f, "UsePlatformAccount")
	delete(f, "DeploymentFree")
	delete(f, "EnableMemory")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateAgentInstanceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateAgentInstanceResponseParams struct {
	// <p>智能体实例ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>智能体实例名称</p>
	InstanceName *string `json:"InstanceName,omitnil,omitempty" name:"InstanceName"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateAgentInstanceResponse struct {
	*tchttp.BaseResponse
	Response *CreateAgentInstanceResponseParams `json:"Response"`
}

func (r *CreateAgentInstanceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateAgentInstanceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateChatCompletionRequestParams struct {
	// <p>输入内容</p>
	InputContent *string `json:"InputContent,omitnil,omitempty" name:"InputContent"`

	// <p>实例ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>对话窗口ID，空值表示新的会话</p>
	ChatId *string `json:"ChatId,omitnil,omitempty" name:"ChatId"`

	// <p>是否隐藏</p>
	IsHidden *bool `json:"IsHidden,omitnil,omitempty" name:"IsHidden"`

	// <p>是否隐藏会话</p>
	IsChatHidden *bool `json:"IsChatHidden,omitnil,omitempty" name:"IsChatHidden"`

	// <p>传递图片附件</p>
	Attachments []*Attachments `json:"Attachments,omitnil,omitempty" name:"Attachments"`
}

type CreateChatCompletionRequest struct {
	*tchttp.BaseRequest
	
	// <p>输入内容</p>
	InputContent *string `json:"InputContent,omitnil,omitempty" name:"InputContent"`

	// <p>实例ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>对话窗口ID，空值表示新的会话</p>
	ChatId *string `json:"ChatId,omitnil,omitempty" name:"ChatId"`

	// <p>是否隐藏</p>
	IsHidden *bool `json:"IsHidden,omitnil,omitempty" name:"IsHidden"`

	// <p>是否隐藏会话</p>
	IsChatHidden *bool `json:"IsChatHidden,omitnil,omitempty" name:"IsChatHidden"`

	// <p>传递图片附件</p>
	Attachments []*Attachments `json:"Attachments,omitnil,omitempty" name:"Attachments"`
}

func (r *CreateChatCompletionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateChatCompletionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InputContent")
	delete(f, "InstanceId")
	delete(f, "ChatId")
	delete(f, "IsHidden")
	delete(f, "IsChatHidden")
	delete(f, "Attachments")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateChatCompletionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

type CreateChatCompletionRes struct {
	// 枚举值，返回的数据类型
	Object *string `json:"Object,omitnil,omitempty" name:"Object"`

	// 消息时间戳
	Created *int64 `json:"Created,omitnil,omitempty" name:"Created"`

	// 输出模型
	Model *string `json:"Model,omitnil,omitempty" name:"Model"`

	// 用户标识
	AppId *int64 `json:"AppId,omitnil,omitempty" name:"AppId"`

	// 主账户标识
	OwnerUin *string `json:"OwnerUin,omitnil,omitempty" name:"OwnerUin"`

	// 当前账户标识
	Uin *string `json:"Uin,omitnil,omitempty" name:"Uin"`

	// Request ID
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`

	// 当前会话ID
	ChatId *string `json:"ChatId,omitnil,omitempty" name:"ChatId"`

	// 当前流ID
	StreamingId *string `json:"StreamingId,omitnil,omitempty" name:"StreamingId"`

	// 当前任务ID
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 消息的数据详情
	Choices []*UploadChoice `json:"Choices,omitnil,omitempty" name:"Choices"`
}

// Predefined struct for user
type CreateChatCompletionResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。本接口为流式响应接口，当请求成功时，RequestId 会被放在 HTTP 响应的 Header "X-TC-RequestId" 中。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateChatCompletionResponse struct {
	tchttp.BaseSSEResponse `json:"-"`
	Response *CreateChatCompletionResponseParams `json:"Response"`
}

func (r *CreateChatCompletionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateChatCompletionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateMemoryPlusSpaceRequestParams struct {
	// <p>Memory 实例的自定义名称，用于唯一标识和管理实例。支持 60 个字符内的中英文、数字、中划线（-）及下划线（_）。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>emory 实例的简要描述，包括使用场景、用途或背景信息，便于日常运维识别。长度限制为 0-200 个字符。</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>以键值对（Key-Value）形式为 Memory 实例绑定的标签，用于项目管理、成本分摊、环境隔离等场景。</p>
	ResourceTags []*ResourceTag `json:"ResourceTags,omitnil,omitempty" name:"ResourceTags"`

	// <p>单次批量创建 Memory 实例的数量。取值范围为 1-50。</p>
	GoodsNum *int64 `json:"GoodsNum,omitnil,omitempty" name:"GoodsNum"`

	// <p>计费模式。</p><p>枚举值：</p><ul><li>0： 按量计费。</li><li>1： 包年包月。</li></ul>
	PayMode *int64 `json:"PayMode,omitnil,omitempty" name:"PayMode"`

	// <p>包年包月周期</p>
	PayPeriod *int64 `json:"PayPeriod,omitnil,omitempty" name:"PayPeriod"`

	// <p>是否自动续费</p>
	AutoRenew *int64 `json:"AutoRenew,omitnil,omitempty" name:"AutoRenew"`
}

type CreateMemoryPlusSpaceRequest struct {
	*tchttp.BaseRequest
	
	// <p>Memory 实例的自定义名称，用于唯一标识和管理实例。支持 60 个字符内的中英文、数字、中划线（-）及下划线（_）。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>emory 实例的简要描述，包括使用场景、用途或背景信息，便于日常运维识别。长度限制为 0-200 个字符。</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>以键值对（Key-Value）形式为 Memory 实例绑定的标签，用于项目管理、成本分摊、环境隔离等场景。</p>
	ResourceTags []*ResourceTag `json:"ResourceTags,omitnil,omitempty" name:"ResourceTags"`

	// <p>单次批量创建 Memory 实例的数量。取值范围为 1-50。</p>
	GoodsNum *int64 `json:"GoodsNum,omitnil,omitempty" name:"GoodsNum"`

	// <p>计费模式。</p><p>枚举值：</p><ul><li>0： 按量计费。</li><li>1： 包年包月。</li></ul>
	PayMode *int64 `json:"PayMode,omitnil,omitempty" name:"PayMode"`

	// <p>包年包月周期</p>
	PayPeriod *int64 `json:"PayPeriod,omitnil,omitempty" name:"PayPeriod"`

	// <p>是否自动续费</p>
	AutoRenew *int64 `json:"AutoRenew,omitnil,omitempty" name:"AutoRenew"`
}

func (r *CreateMemoryPlusSpaceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateMemoryPlusSpaceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Name")
	delete(f, "Description")
	delete(f, "ResourceTags")
	delete(f, "GoodsNum")
	delete(f, "PayMode")
	delete(f, "PayPeriod")
	delete(f, "AutoRenew")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateMemoryPlusSpaceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateMemoryPlusSpaceResponseParams struct {
	// <p>实例 ID 列表。</p>
	SpaceIds []*string `json:"SpaceIds,omitnil,omitempty" name:"SpaceIds"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateMemoryPlusSpaceResponse struct {
	*tchttp.BaseResponse
	Response *CreateMemoryPlusSpaceResponseParams `json:"Response"`
}

func (r *CreateMemoryPlusSpaceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateMemoryPlusSpaceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CreatingProgress struct {
	// <p>总步骤数</p>
	TotalSteps *int64 `json:"TotalSteps,omitnil,omitempty" name:"TotalSteps"`

	// <p>当前步骤</p>
	CurrentStep *int64 `json:"CurrentStep,omitnil,omitempty" name:"CurrentStep"`

	// <p>步骤详情</p>
	Steps []*CreatingStepInfo `json:"Steps,omitnil,omitempty" name:"Steps"`
}

type CreatingStepInfo struct {
	// <p>步骤名称</p>
	StepName *string `json:"StepName,omitnil,omitempty" name:"StepName"`

	// <p>步骤描述</p>
	StepDesc *string `json:"StepDesc,omitnil,omitempty" name:"StepDesc"`

	// <p>步骤状态</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>完成时间</p>
	FinishTime *string `json:"FinishTime,omitnil,omitempty" name:"FinishTime"`

	// <p>错误信息描述</p>
	ErrMsg *string `json:"ErrMsg,omitnil,omitempty" name:"ErrMsg"`
}

// Predefined struct for user
type DescribeAgentDutyTaskDetailRequestParams struct {
	// 业务参数列表
	Parameters []*Parameter `json:"Parameters,omitnil,omitempty" name:"Parameters"`
}

type DescribeAgentDutyTaskDetailRequest struct {
	*tchttp.BaseRequest
	
	// 业务参数列表
	Parameters []*Parameter `json:"Parameters,omitnil,omitempty" name:"Parameters"`
}

func (r *DescribeAgentDutyTaskDetailRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAgentDutyTaskDetailRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Parameters")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAgentDutyTaskDetailRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAgentDutyTaskDetailResponseParams struct {
	// 任务详细信息
	AgentDutyTask *AgentDutyTask `json:"AgentDutyTask,omitnil,omitempty" name:"AgentDutyTask"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAgentDutyTaskDetailResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAgentDutyTaskDetailResponseParams `json:"Response"`
}

func (r *DescribeAgentDutyTaskDetailResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAgentDutyTaskDetailResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAgentDutyTasksRequestParams struct {
	// agent实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 会话ID
	ChatId *string `json:"ChatId,omitnil,omitempty" name:"ChatId"`

	// 查询开始位置
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 列表查询数量
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 任务启动时间
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 任务结束时间
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 任务类型
	AgentTaskType *string `json:"AgentTaskType,omitnil,omitempty" name:"AgentTaskType"`

	// 业务参数
	Parameters []*Parameter `json:"Parameters,omitnil,omitempty" name:"Parameters"`
}

type DescribeAgentDutyTasksRequest struct {
	*tchttp.BaseRequest
	
	// agent实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 会话ID
	ChatId *string `json:"ChatId,omitnil,omitempty" name:"ChatId"`

	// 查询开始位置
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 列表查询数量
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 任务启动时间
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 任务结束时间
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 任务类型
	AgentTaskType *string `json:"AgentTaskType,omitnil,omitempty" name:"AgentTaskType"`

	// 业务参数
	Parameters []*Parameter `json:"Parameters,omitnil,omitempty" name:"Parameters"`
}

func (r *DescribeAgentDutyTasksRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAgentDutyTasksRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "ChatId")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "AgentTaskType")
	delete(f, "Parameters")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAgentDutyTasksRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAgentDutyTasksResponseParams struct {
	// 查询结果总数量
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 任务详细信息
	DutyTasks []*AgentDutyTask `json:"DutyTasks,omitnil,omitempty" name:"DutyTasks"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAgentDutyTasksResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAgentDutyTasksResponseParams `json:"Response"`
}

func (r *DescribeAgentDutyTasksResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAgentDutyTasksResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAgentInstanceRequestParams struct {
	// 实例ID，为空时查询所有，如果填写则会根据InstanceId筛选
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

type DescribeAgentInstanceRequest struct {
	*tchttp.BaseRequest
	
	// 实例ID，为空时查询所有，如果填写则会根据InstanceId筛选
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

func (r *DescribeAgentInstanceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAgentInstanceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAgentInstanceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAgentInstanceResponseParams struct {
	// 智能体实例详情
	AgentInstance *AgentInstance `json:"AgentInstance,omitnil,omitempty" name:"AgentInstance"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAgentInstanceResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAgentInstanceResponseParams `json:"Response"`
}

func (r *DescribeAgentInstanceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAgentInstanceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAgentInstancesRequestParams struct {
	// 查询开始位置
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 列表查询数量
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>实例ID，为空时查询所有，如果填写则会根据InstanceId筛选</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>实例名，为空时查询所有，如果填写则会根据InstanceName筛选</p>
	InstanceName *string `json:"InstanceName,omitnil,omitempty" name:"InstanceName"`

	// <p>智能体ID，为空时查询所有，如果填写则会根据AgentId筛选</p>
	AgentId *string `json:"AgentId,omitnil,omitempty" name:"AgentId"`

	// <p>智能体名称，为空时查询所有，如果填写则会根据AgentName筛选</p>
	AgentName *string `json:"AgentName,omitnil,omitempty" name:"AgentName"`

	// <p>智能体类型，为空时查询所有，如果填写则会根据AgentName筛选</p>
	AgentInternalName *string `json:"AgentInternalName,omitnil,omitempty" name:"AgentInternalName"`

	// <p>智能体实例状态，为空时查询所有，如果填写则会根据Status筛选</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>标签过滤信息</p>
	TagFilter []*TagFilter `json:"TagFilter,omitnil,omitempty" name:"TagFilter"`

	// <p>实例类型</p>
	InstanceType *string `json:"InstanceType,omitnil,omitempty" name:"InstanceType"`
}

type DescribeAgentInstancesRequest struct {
	*tchttp.BaseRequest
	
	// 查询开始位置
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 列表查询数量
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>实例ID，为空时查询所有，如果填写则会根据InstanceId筛选</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>实例名，为空时查询所有，如果填写则会根据InstanceName筛选</p>
	InstanceName *string `json:"InstanceName,omitnil,omitempty" name:"InstanceName"`

	// <p>智能体ID，为空时查询所有，如果填写则会根据AgentId筛选</p>
	AgentId *string `json:"AgentId,omitnil,omitempty" name:"AgentId"`

	// <p>智能体名称，为空时查询所有，如果填写则会根据AgentName筛选</p>
	AgentName *string `json:"AgentName,omitnil,omitempty" name:"AgentName"`

	// <p>智能体类型，为空时查询所有，如果填写则会根据AgentName筛选</p>
	AgentInternalName *string `json:"AgentInternalName,omitnil,omitempty" name:"AgentInternalName"`

	// <p>智能体实例状态，为空时查询所有，如果填写则会根据Status筛选</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>标签过滤信息</p>
	TagFilter []*TagFilter `json:"TagFilter,omitnil,omitempty" name:"TagFilter"`

	// <p>实例类型</p>
	InstanceType *string `json:"InstanceType,omitnil,omitempty" name:"InstanceType"`
}

func (r *DescribeAgentInstancesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAgentInstancesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "InstanceId")
	delete(f, "InstanceName")
	delete(f, "AgentId")
	delete(f, "AgentName")
	delete(f, "AgentInternalName")
	delete(f, "Status")
	delete(f, "TagFilter")
	delete(f, "InstanceType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAgentInstancesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAgentInstancesResponseParams struct {
	// 查询结果总数量
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>智能体实例列表</p>
	Items []*AgentInstance `json:"Items,omitnil,omitempty" name:"Items"`

	// <p>无</p>
	StatusCounts []*StatusItem `json:"StatusCounts,omitnil,omitempty" name:"StatusCounts"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAgentInstancesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAgentInstancesResponseParams `json:"Response"`
}

func (r *DescribeAgentInstancesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAgentInstancesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAgentsRequestParams struct {
	// 查询开始位置
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 列表查询数量
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 智能体ID，为空时查询所有，如果填写则会根据AgentId筛选
	AgentId *string `json:"AgentId,omitnil,omitempty" name:"AgentId"`

	// 智能体名称，为空时查询所有，如果填写则会根据AgentName筛选
	AgentName *string `json:"AgentName,omitnil,omitempty" name:"AgentName"`

	// 智能体类型，为空时查询所有，如果填写则会根据AgentName筛选
	AgentInternalName *string `json:"AgentInternalName,omitnil,omitempty" name:"AgentInternalName"`

	// 智能体状态，为空时查询所有，如果填写则会根据AgentStatus筛选
	AgentStatus *string `json:"AgentStatus,omitnil,omitempty" name:"AgentStatus"`

	// 架构，共享版-intranet，企业版-userVpc
	DeployPlace *string `json:"DeployPlace,omitnil,omitempty" name:"DeployPlace"`
}

type DescribeAgentsRequest struct {
	*tchttp.BaseRequest
	
	// 查询开始位置
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 列表查询数量
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 智能体ID，为空时查询所有，如果填写则会根据AgentId筛选
	AgentId *string `json:"AgentId,omitnil,omitempty" name:"AgentId"`

	// 智能体名称，为空时查询所有，如果填写则会根据AgentName筛选
	AgentName *string `json:"AgentName,omitnil,omitempty" name:"AgentName"`

	// 智能体类型，为空时查询所有，如果填写则会根据AgentName筛选
	AgentInternalName *string `json:"AgentInternalName,omitnil,omitempty" name:"AgentInternalName"`

	// 智能体状态，为空时查询所有，如果填写则会根据AgentStatus筛选
	AgentStatus *string `json:"AgentStatus,omitnil,omitempty" name:"AgentStatus"`

	// 架构，共享版-intranet，企业版-userVpc
	DeployPlace *string `json:"DeployPlace,omitnil,omitempty" name:"DeployPlace"`
}

func (r *DescribeAgentsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAgentsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "AgentId")
	delete(f, "AgentName")
	delete(f, "AgentInternalName")
	delete(f, "AgentStatus")
	delete(f, "DeployPlace")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAgentsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAgentsResponseParams struct {
	// 查询结果总数量
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 智能体列表
	Items []*Agent `json:"Items,omitnil,omitempty" name:"Items"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAgentsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAgentsResponseParams `json:"Response"`
}

func (r *DescribeAgentsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAgentsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeChatDetailRequestParams struct {
	// 智能体ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 会话Id
	ChatId *string `json:"ChatId,omitnil,omitempty" name:"ChatId"`

	// 流ID
	StreamingId *string `json:"StreamingId,omitnil,omitempty" name:"StreamingId"`

	// 开始拉取的流式TokenID。0表示从该流最早的TokenID开始获取
	BeginStreamingTokenId *int64 `json:"BeginStreamingTokenId,omitnil,omitempty" name:"BeginStreamingTokenId"`

	// 单次获取的token数量，默认2000
	TokenLimit *int64 `json:"TokenLimit,omitnil,omitempty" name:"TokenLimit"`
}

type DescribeChatDetailRequest struct {
	*tchttp.BaseRequest
	
	// 智能体ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 会话Id
	ChatId *string `json:"ChatId,omitnil,omitempty" name:"ChatId"`

	// 流ID
	StreamingId *string `json:"StreamingId,omitnil,omitempty" name:"StreamingId"`

	// 开始拉取的流式TokenID。0表示从该流最早的TokenID开始获取
	BeginStreamingTokenId *int64 `json:"BeginStreamingTokenId,omitnil,omitempty" name:"BeginStreamingTokenId"`

	// 单次获取的token数量，默认2000
	TokenLimit *int64 `json:"TokenLimit,omitnil,omitempty" name:"TokenLimit"`
}

func (r *DescribeChatDetailRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeChatDetailRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "ChatId")
	delete(f, "StreamingId")
	delete(f, "BeginStreamingTokenId")
	delete(f, "TokenLimit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeChatDetailRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeChatDetailResponseParams struct {
	// 主账号ID
	AppId *int64 `json:"AppId,omitnil,omitempty" name:"AppId"`

	// 主账号Uin
	Uin *string `json:"Uin,omitnil,omitempty" name:"Uin"`

	// 子账号Uin
	OwnerUin *string `json:"OwnerUin,omitnil,omitempty" name:"OwnerUin"`

	// 智能体实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 会话ID
	ChatId *string `json:"ChatId,omitnil,omitempty" name:"ChatId"`

	// 最后一条流式TokenID
	LastStreamingTokenId *int64 `json:"LastStreamingTokenId,omitnil,omitempty" name:"LastStreamingTokenId"`

	// Streaming数量
	StreamingCount *int64 `json:"StreamingCount,omitnil,omitempty" name:"StreamingCount"`

	// 对话流列表
	Streamings []*ChatDetail `json:"Streamings,omitnil,omitempty" name:"Streamings"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeChatDetailResponse struct {
	*tchttp.BaseResponse
	Response *DescribeChatDetailResponseParams `json:"Response"`
}

func (r *DescribeChatDetailResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeChatDetailResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeChatsRequestParams struct {
	// 智能体ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 查询开始位置
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 列表查询数量
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeChatsRequest struct {
	*tchttp.BaseRequest
	
	// 智能体ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 查询开始位置
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 列表查询数量
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeChatsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeChatsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeChatsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeChatsResponseParams struct {
	// 查询结果总数量
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 对话流列表
	Chats []*ChatBrief `json:"Chats,omitnil,omitempty" name:"Chats"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeChatsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeChatsResponseParams `json:"Response"`
}

func (r *DescribeChatsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeChatsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMemoryPlusRecordRequestParams struct {
	// <p>查询的 Memory 实例 ID。</p>
	SpaceId *string `json:"SpaceId,omitnil,omitempty" name:"SpaceId"`

	// <p>查询列表的起始位置（偏移量）。用于分页查询，指明从符合条件的第几条数据开始返回。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>单次查询返回的记录数量上限（分页大小）。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>查询的记忆类型。</p><ul><li>conversation：L0 原始对话。</li><li>memory：L1 原子记忆。</li><li>scene：L2 场景记忆。</li><li>persona：L3 个性化画像。</li><li>memory/persona：L1 原子记忆-画像型。</li><li>memory/episodic：L1 原子记忆-事件型。</li><li>memory/instruction：L1 原子记忆-指令型。</li></ul>
	RecordType *string `json:"RecordType,omitnil,omitempty" name:"RecordType"`

	// <p>指定返回记录中的特定字段。</p>
	Output []*string `json:"Output,omitnil,omitempty" name:"Output"`

	// <p>过滤条件，当前仅支持 <strong>RecordType</strong> 为 <strong>conversation</strong> 的 <strong>session_id</strong> 过滤。</p>
	Filters []*VDBFieldMap `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>查询结果列表的排序规则。</p><ul><li>ASC：升序。</li><li>DESC：降序。</li></ul>
	OrderDirection *string `json:"OrderDirection,omitnil,omitempty" name:"OrderDirection"`

	// <p>查询时间范围的起始时间点。</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>查询时间范围的结束时间点。</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`
}

type DescribeMemoryPlusRecordRequest struct {
	*tchttp.BaseRequest
	
	// <p>查询的 Memory 实例 ID。</p>
	SpaceId *string `json:"SpaceId,omitnil,omitempty" name:"SpaceId"`

	// <p>查询列表的起始位置（偏移量）。用于分页查询，指明从符合条件的第几条数据开始返回。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>单次查询返回的记录数量上限（分页大小）。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>查询的记忆类型。</p><ul><li>conversation：L0 原始对话。</li><li>memory：L1 原子记忆。</li><li>scene：L2 场景记忆。</li><li>persona：L3 个性化画像。</li><li>memory/persona：L1 原子记忆-画像型。</li><li>memory/episodic：L1 原子记忆-事件型。</li><li>memory/instruction：L1 原子记忆-指令型。</li></ul>
	RecordType *string `json:"RecordType,omitnil,omitempty" name:"RecordType"`

	// <p>指定返回记录中的特定字段。</p>
	Output []*string `json:"Output,omitnil,omitempty" name:"Output"`

	// <p>过滤条件，当前仅支持 <strong>RecordType</strong> 为 <strong>conversation</strong> 的 <strong>session_id</strong> 过滤。</p>
	Filters []*VDBFieldMap `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>查询结果列表的排序规则。</p><ul><li>ASC：升序。</li><li>DESC：降序。</li></ul>
	OrderDirection *string `json:"OrderDirection,omitnil,omitempty" name:"OrderDirection"`

	// <p>查询时间范围的起始时间点。</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>查询时间范围的结束时间点。</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`
}

func (r *DescribeMemoryPlusRecordRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMemoryPlusRecordRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "SpaceId")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "RecordType")
	delete(f, "Output")
	delete(f, "Filters")
	delete(f, "OrderDirection")
	delete(f, "StartTime")
	delete(f, "EndTime")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMemoryPlusRecordRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMemoryPlusRecordResponseParams struct {
	// <p>查询结果总数量。</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>查询的记忆数据。</p>
	Documents []*VDBDocument `json:"Documents,omitnil,omitempty" name:"Documents"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMemoryPlusRecordResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMemoryPlusRecordResponseParams `json:"Response"`
}

func (r *DescribeMemoryPlusRecordResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMemoryPlusRecordResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMemoryPlusSpaceRequestParams struct {
	// <p>指定查询的 Memory 实例 ID。</p>
	SpaceId *string `json:"SpaceId,omitnil,omitempty" name:"SpaceId"`
}

type DescribeMemoryPlusSpaceRequest struct {
	*tchttp.BaseRequest
	
	// <p>指定查询的 Memory 实例 ID。</p>
	SpaceId *string `json:"SpaceId,omitnil,omitempty" name:"SpaceId"`
}

func (r *DescribeMemoryPlusSpaceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMemoryPlusSpaceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "SpaceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMemoryPlusSpaceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMemoryPlusSpaceResponseParams struct {
	// <p>Memory 实例 ID。</p>
	SpaceId *string `json:"SpaceId,omitnil,omitempty" name:"SpaceId"`

	// <p>Memory 实例的自定义名称。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Memory 实例的简要描述，包括使用场景、用途或背景信息，便于日常运维识别。</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>腾讯云账号的 APPID。</p>
	AppId *int64 `json:"AppId,omitnil,omitempty" name:"AppId"`

	// <p>Memroy 实例所属地域。</p>
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// <p>Memory 实例的标签信息。</p>
	ResourceTags []*ResourceTag `json:"ResourceTags,omitnil,omitempty" name:"ResourceTags"`

	// <p>Memory 实例当前运行状态。</p><ul><li>1：运行中。</li><li>2：创建中。</li><li>3：销毁中。</li><li>4：已销毁。</li><li>5：隔离中。</li><li>6：已隔离。</li><li>7：恢复中。</li></ul>
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>Memory 实例计费模式。</p><ul><li>-1：免费体验。</li><li>0：包年包月。</li><li>1：按量计费。</li></ul>
	PayMode *int64 `json:"PayMode,omitnil,omitempty" name:"PayMode"`

	// <p>是否自动续费</p><p>枚举值：</p><ul><li>0： 不自动续费</li><li>1： 自动续费</li></ul>
	AutoRenew *int64 `json:"AutoRenew,omitnil,omitempty" name:"AutoRenew"`

	// <p>Memory 版本信息：v1。</p>
	Version *string `json:"Version,omitnil,omitempty" name:"Version"`

	// <p>Memory 当前已写入的记忆条数。</p>
	MemoryUsage *int64 `json:"MemoryUsage,omitnil,omitempty" name:"MemoryUsage"`

	// <p>Memory 实例记忆条数配额上限。</p>
	MemoryLimit *int64 `json:"MemoryLimit,omitnil,omitempty" name:"MemoryLimit"`

	// <p>Memory 实例当前 Credit 的使用数量。</p>
	CreditUsage *float64 `json:"CreditUsage,omitnil,omitempty" name:"CreditUsage"`

	// <p>Memory 实例 Credit 的最大使用数量。</p>
	CreditLimit *float64 `json:"CreditLimit,omitnil,omitempty" name:"CreditLimit"`

	// <p>是否开启压缩</p>
	Compressed *bool `json:"Compressed,omitnil,omitempty" name:"Compressed"`

	// <p>Memory 实例的内网访问地址。</p>
	AccessUrl *string `json:"AccessUrl,omitnil,omitempty" name:"AccessUrl"`

	// <p>Memory 实例的外网访问地址。</p>
	WanAccessUrl *string `json:"WanAccessUrl,omitnil,omitempty" name:"WanAccessUrl"`

	// <p>Memory 实例的创建时间。</p>
	CreatedAt *string `json:"CreatedAt,omitnil,omitempty" name:"CreatedAt"`

	// <p>Memory 实例的到期时间。</p>
	ExpiredAt *string `json:"ExpiredAt,omitnil,omitempty" name:"ExpiredAt"`

	// <p>Memory 实例的隔离时间。</p>
	IsolatedAt *string `json:"IsolatedAt,omitnil,omitempty" name:"IsolatedAt"`

	// <p>到期销毁时间</p>
	DestroyAt *string `json:"DestroyAt,omitnil,omitempty" name:"DestroyAt"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMemoryPlusSpaceResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMemoryPlusSpaceResponseParams `json:"Response"`
}

func (r *DescribeMemoryPlusSpaceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMemoryPlusSpaceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMemoryPlusSpacesRequestParams struct {
	// <p>查询列表的起始位置（偏移量）。用于分页查询，指明从符合条件的第几条数据开始返回。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>单次查询返回的记录数量上限（分页大小）。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>查询实例名称或者实例id</p>
	SearchKeys []*string `json:"SearchKeys,omitnil,omitempty" name:"SearchKeys"`

	// <p>实例状态</p><p>枚举值：</p><ul><li>1： 运行中</li><li>2： 创建中</li><li>3： 删除中</li><li>4： 已删除</li><li>5： 隔离中</li><li>6： 已隔离（进入回收站）</li><li>7： 恢复中（从回收站恢复）</li></ul>
	Status []*int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>资源标签</p>
	ResourceTags []*ResourceTag `json:"ResourceTags,omitnil,omitempty" name:"ResourceTags"`

	// <p>排序字段</p>
	Orderby *string `json:"Orderby,omitnil,omitempty" name:"Orderby"`

	// <p>排序方向</p><p>枚举值：</p><ul><li>ASC： 升序</li><li>DESC： 降序</li></ul>
	OrderDirection *string `json:"OrderDirection,omitnil,omitempty" name:"OrderDirection"`
}

type DescribeMemoryPlusSpacesRequest struct {
	*tchttp.BaseRequest
	
	// <p>查询列表的起始位置（偏移量）。用于分页查询，指明从符合条件的第几条数据开始返回。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>单次查询返回的记录数量上限（分页大小）。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>查询实例名称或者实例id</p>
	SearchKeys []*string `json:"SearchKeys,omitnil,omitempty" name:"SearchKeys"`

	// <p>实例状态</p><p>枚举值：</p><ul><li>1： 运行中</li><li>2： 创建中</li><li>3： 删除中</li><li>4： 已删除</li><li>5： 隔离中</li><li>6： 已隔离（进入回收站）</li><li>7： 恢复中（从回收站恢复）</li></ul>
	Status []*int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>资源标签</p>
	ResourceTags []*ResourceTag `json:"ResourceTags,omitnil,omitempty" name:"ResourceTags"`

	// <p>排序字段</p>
	Orderby *string `json:"Orderby,omitnil,omitempty" name:"Orderby"`

	// <p>排序方向</p><p>枚举值：</p><ul><li>ASC： 升序</li><li>DESC： 降序</li></ul>
	OrderDirection *string `json:"OrderDirection,omitnil,omitempty" name:"OrderDirection"`
}

func (r *DescribeMemoryPlusSpacesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMemoryPlusSpacesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "SearchKeys")
	delete(f, "Status")
	delete(f, "ResourceTags")
	delete(f, "Orderby")
	delete(f, "OrderDirection")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMemoryPlusSpacesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMemoryPlusSpacesResponseParams struct {
	// <p>查询结果总数量。</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>实例列表信息</p>
	Items []*MemoryPlusInfo `json:"Items,omitnil,omitempty" name:"Items"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMemoryPlusSpacesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMemoryPlusSpacesResponseParams `json:"Response"`
}

func (r *DescribeMemoryPlusSpacesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMemoryPlusSpacesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeReportUrlRequestParams struct {

}

type DescribeReportUrlRequest struct {
	*tchttp.BaseRequest
	
}

func (r *DescribeReportUrlRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeReportUrlRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeReportUrlRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeReportUrlResponseParams struct {
	// 下载地址
	DownloadUrl *string `json:"DownloadUrl,omitnil,omitempty" name:"DownloadUrl"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeReportUrlResponse struct {
	*tchttp.BaseResponse
	Response *DescribeReportUrlResponseParams `json:"Response"`
}

func (r *DescribeReportUrlResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeReportUrlResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeServiceAccessKeyRequestParams struct {
	// <p>指定 Memroy 实例 ID。</p>
	ServiceId *string `json:"ServiceId,omitnil,omitempty" name:"ServiceId"`
}

type DescribeServiceAccessKeyRequest struct {
	*tchttp.BaseRequest
	
	// <p>指定 Memroy 实例 ID。</p>
	ServiceId *string `json:"ServiceId,omitnil,omitempty" name:"ServiceId"`
}

func (r *DescribeServiceAccessKeyRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeServiceAccessKeyRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ServiceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeServiceAccessKeyRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeServiceAccessKeyResponseParams struct {
	// <p>访问密钥。</p>
	AuthKey *string `json:"AuthKey,omitnil,omitempty" name:"AuthKey"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeServiceAccessKeyResponse struct {
	*tchttp.BaseResponse
	Response *DescribeServiceAccessKeyResponseParams `json:"Response"`
}

func (r *DescribeServiceAccessKeyResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeServiceAccessKeyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DestroyMemoryPlusSpaceRequestParams struct {
	// <p>指定需要销毁的 Memory 实例 ID 列表。</p>
	SpaceIds []*string `json:"SpaceIds,omitnil,omitempty" name:"SpaceIds"`
}

type DestroyMemoryPlusSpaceRequest struct {
	*tchttp.BaseRequest
	
	// <p>指定需要销毁的 Memory 实例 ID 列表。</p>
	SpaceIds []*string `json:"SpaceIds,omitnil,omitempty" name:"SpaceIds"`
}

func (r *DestroyMemoryPlusSpaceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DestroyMemoryPlusSpaceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "SpaceIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DestroyMemoryPlusSpaceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DestroyMemoryPlusSpaceResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DestroyMemoryPlusSpaceResponse struct {
	*tchttp.BaseResponse
	Response *DestroyMemoryPlusSpaceResponseParams `json:"Response"`
}

func (r *DestroyMemoryPlusSpaceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DestroyMemoryPlusSpaceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ExtraInfo struct {
	// 出参额外信息的Key
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 额外信息描述
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// ExtraInfo的值
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`

	// 值的数据结构类型
	ValueType *string `json:"ValueType,omitnil,omitempty" name:"ValueType"`
}

type InstanceInfos struct {
	// 数据库地域
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// 数据库实例id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 数据库名称
	DatabaseName *string `json:"DatabaseName,omitnil,omitempty" name:"DatabaseName"`

	// 表名称
	TableName *string `json:"TableName,omitnil,omitempty" name:"TableName"`
}

// Predefined struct for user
type IsolateAgentInstanceRequestParams struct {
	// 实例ID，为空时查询所有，如果填写则会根据InstanceId筛选
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

type IsolateAgentInstanceRequest struct {
	*tchttp.BaseRequest
	
	// 实例ID，为空时查询所有，如果填写则会根据InstanceId筛选
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

func (r *IsolateAgentInstanceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *IsolateAgentInstanceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "IsolateAgentInstanceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type IsolateAgentInstanceResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type IsolateAgentInstanceResponse struct {
	*tchttp.BaseResponse
	Response *IsolateAgentInstanceResponseParams `json:"Response"`
}

func (r *IsolateAgentInstanceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *IsolateAgentInstanceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type IsolateMemoryPlusSpaceRequestParams struct {
	// <p>指定需要放入回收站的 Memory 实例 ID 列表。</p>
	SpaceIds []*string `json:"SpaceIds,omitnil,omitempty" name:"SpaceIds"`
}

type IsolateMemoryPlusSpaceRequest struct {
	*tchttp.BaseRequest
	
	// <p>指定需要放入回收站的 Memory 实例 ID 列表。</p>
	SpaceIds []*string `json:"SpaceIds,omitnil,omitempty" name:"SpaceIds"`
}

func (r *IsolateMemoryPlusSpaceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *IsolateMemoryPlusSpaceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "SpaceIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "IsolateMemoryPlusSpaceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type IsolateMemoryPlusSpaceResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type IsolateMemoryPlusSpaceResponse struct {
	*tchttp.BaseResponse
	Response *IsolateMemoryPlusSpaceResponseParams `json:"Response"`
}

func (r *IsolateMemoryPlusSpaceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *IsolateMemoryPlusSpaceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type MemoryPlusInfo struct {
	// <p>实例id</p>
	SpaceId *string `json:"SpaceId,omitnil,omitempty" name:"SpaceId"`

	// <p>实例名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>实例状态</p>
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>地域</p>
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// <p>计费模式</p><p>枚举值：</p><ul><li>-1： 免费版</li><li>0： 按量付费</li><li>1： 包年包月</li></ul>
	PayMode *int64 `json:"PayMode,omitnil,omitempty" name:"PayMode"`

	// <p>是否自动续费</p><p>枚举值：</p><ul><li>0： 不自动续费</li><li>1： 自动续费</li></ul>
	AutoRenew *int64 `json:"AutoRenew,omitnil,omitempty" name:"AutoRenew"`

	// <p>记忆条数</p>
	MemoryUsage *int64 `json:"MemoryUsage,omitnil,omitempty" name:"MemoryUsage"`

	// <p>当月积分数</p>
	CreditUsage *float64 `json:"CreditUsage,omitnil,omitempty" name:"CreditUsage"`

	// <p>是否开启压缩</p>
	Compressed *bool `json:"Compressed,omitnil,omitempty" name:"Compressed"`

	// <p>资源标签</p>
	ResourceTags []*ResourceTag `json:"ResourceTags,omitnil,omitempty" name:"ResourceTags"`

	// <p>版本号</p>
	Version *string `json:"Version,omitnil,omitempty" name:"Version"`

	// <p>创建时间</p>
	CreatedAt *string `json:"CreatedAt,omitnil,omitempty" name:"CreatedAt"`

	// <p>隔离时间</p>
	IsolatedAt *string `json:"IsolatedAt,omitnil,omitempty" name:"IsolatedAt"`

	// <p>到期时间</p>
	ExpiredAt *string `json:"ExpiredAt,omitnil,omitempty" name:"ExpiredAt"`

	// <p>到期销毁时间</p>
	DestroyAt *string `json:"DestroyAt,omitnil,omitempty" name:"DestroyAt"`
}

// Predefined struct for user
type ModifyAgentInstanceParametersRequestParams struct {
	// 实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 任务类型, 可选，默认default
	TaskType *string `json:"TaskType,omitnil,omitempty" name:"TaskType"`

	// 更新的参数列表
	Parameters *Parameter `json:"Parameters,omitnil,omitempty" name:"Parameters"`

	// 风险SQL智能体参数列表
	SqlAgentParameter *SqlAgentParameter `json:"SqlAgentParameter,omitnil,omitempty" name:"SqlAgentParameter"`
}

type ModifyAgentInstanceParametersRequest struct {
	*tchttp.BaseRequest
	
	// 实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 任务类型, 可选，默认default
	TaskType *string `json:"TaskType,omitnil,omitempty" name:"TaskType"`

	// 更新的参数列表
	Parameters *Parameter `json:"Parameters,omitnil,omitempty" name:"Parameters"`

	// 风险SQL智能体参数列表
	SqlAgentParameter *SqlAgentParameter `json:"SqlAgentParameter,omitnil,omitempty" name:"SqlAgentParameter"`
}

func (r *ModifyAgentInstanceParametersRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyAgentInstanceParametersRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "TaskType")
	delete(f, "Parameters")
	delete(f, "SqlAgentParameter")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyAgentInstanceParametersRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyAgentInstanceParametersResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyAgentInstanceParametersResponse struct {
	*tchttp.BaseResponse
	Response *ModifyAgentInstanceParametersResponseParams `json:"Response"`
}

func (r *ModifyAgentInstanceParametersResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyAgentInstanceParametersResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyChatTitleRequestParams struct {
	// 智能体ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 会话Id
	ChatId *string `json:"ChatId,omitnil,omitempty" name:"ChatId"`

	// 标题
	Title *string `json:"Title,omitnil,omitempty" name:"Title"`
}

type ModifyChatTitleRequest struct {
	*tchttp.BaseRequest
	
	// 智能体ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 会话Id
	ChatId *string `json:"ChatId,omitnil,omitempty" name:"ChatId"`

	// 标题
	Title *string `json:"Title,omitnil,omitempty" name:"Title"`
}

func (r *ModifyChatTitleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyChatTitleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "ChatId")
	delete(f, "Title")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyChatTitleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyChatTitleResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyChatTitleResponse struct {
	*tchttp.BaseResponse
	Response *ModifyChatTitleResponseParams `json:"Response"`
}

func (r *ModifyChatTitleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyChatTitleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyMemoryPlusSpaceRequestParams struct {
	// <p>指定需要修改的 Memory 实例 ID。</p>
	SpaceId *string `json:"SpaceId,omitnil,omitempty" name:"SpaceId"`

	// <p>指定修改后的实例名称。支持 60 个字符内 的中英文、数字、中划线（-）及下划线（_）。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>指定修改后的实例描述。最多支持 200 个字符。</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>是否开启压缩</p>
	Compressed *bool `json:"Compressed,omitnil,omitempty" name:"Compressed"`
}

type ModifyMemoryPlusSpaceRequest struct {
	*tchttp.BaseRequest
	
	// <p>指定需要修改的 Memory 实例 ID。</p>
	SpaceId *string `json:"SpaceId,omitnil,omitempty" name:"SpaceId"`

	// <p>指定修改后的实例名称。支持 60 个字符内 的中英文、数字、中划线（-）及下划线（_）。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>指定修改后的实例描述。最多支持 200 个字符。</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>是否开启压缩</p>
	Compressed *bool `json:"Compressed,omitnil,omitempty" name:"Compressed"`
}

func (r *ModifyMemoryPlusSpaceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyMemoryPlusSpaceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "SpaceId")
	delete(f, "Name")
	delete(f, "Description")
	delete(f, "Compressed")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyMemoryPlusSpaceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyMemoryPlusSpaceResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyMemoryPlusSpaceResponse struct {
	*tchttp.BaseResponse
	Response *ModifyMemoryPlusSpaceResponseParams `json:"Response"`
}

func (r *ModifyMemoryPlusSpaceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyMemoryPlusSpaceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type Parameter struct {
	// 参数键
	// 注意：此字段可能返回 null，表示取不到有效值。
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 参数值
	// 注意：此字段可能返回 null，表示取不到有效值。
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`

	// 枚举值，可取值包括：string(字符串), int(整型), float(浮点型), bool(布尔型), struct(结构体), array(数组), 
	// 注意：此字段可能返回 null，表示取不到有效值。
	ValueType *string `json:"ValueType,omitnil,omitempty" name:"ValueType"`
}

// Predefined struct for user
type PauseAgentWorkRequestParams struct {
	// 实例ID，为空时查询所有，如果填写则会根据InstanceId筛选
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// Agent任务类型
	AgentTaskType *string `json:"AgentTaskType,omitnil,omitempty" name:"AgentTaskType"`
}

type PauseAgentWorkRequest struct {
	*tchttp.BaseRequest
	
	// 实例ID，为空时查询所有，如果填写则会根据InstanceId筛选
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// Agent任务类型
	AgentTaskType *string `json:"AgentTaskType,omitnil,omitempty" name:"AgentTaskType"`
}

func (r *PauseAgentWorkRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *PauseAgentWorkRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "AgentTaskType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "PauseAgentWorkRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type PauseAgentWorkResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type PauseAgentWorkResponse struct {
	*tchttp.BaseResponse
	Response *PauseAgentWorkResponseParams `json:"Response"`
}

func (r *PauseAgentWorkResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *PauseAgentWorkResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RecoverAgentInstanceRequestParams struct {
	// 实例ID，为空时查询所有，如果填写则会根据InstanceId筛选
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

type RecoverAgentInstanceRequest struct {
	*tchttp.BaseRequest
	
	// 实例ID，为空时查询所有，如果填写则会根据InstanceId筛选
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

func (r *RecoverAgentInstanceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RecoverAgentInstanceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "RecoverAgentInstanceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RecoverAgentInstanceResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type RecoverAgentInstanceResponse struct {
	*tchttp.BaseResponse
	Response *RecoverAgentInstanceResponseParams `json:"Response"`
}

func (r *RecoverAgentInstanceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RecoverAgentInstanceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RecoverMemoryPlusSpaceRequestParams struct {
	// <p>指定需要恢复的 Memory 实例 ID 列表。</p>
	SpaceIds []*string `json:"SpaceIds,omitnil,omitempty" name:"SpaceIds"`

	// <p>包年包月续费周期</p><p>单位：月</p>
	PayPeriod *int64 `json:"PayPeriod,omitnil,omitempty" name:"PayPeriod"`
}

type RecoverMemoryPlusSpaceRequest struct {
	*tchttp.BaseRequest
	
	// <p>指定需要恢复的 Memory 实例 ID 列表。</p>
	SpaceIds []*string `json:"SpaceIds,omitnil,omitempty" name:"SpaceIds"`

	// <p>包年包月续费周期</p><p>单位：月</p>
	PayPeriod *int64 `json:"PayPeriod,omitnil,omitempty" name:"PayPeriod"`
}

func (r *RecoverMemoryPlusSpaceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RecoverMemoryPlusSpaceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "SpaceIds")
	delete(f, "PayPeriod")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "RecoverMemoryPlusSpaceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RecoverMemoryPlusSpaceResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type RecoverMemoryPlusSpaceResponse struct {
	*tchttp.BaseResponse
	Response *RecoverMemoryPlusSpaceResponseParams `json:"Response"`
}

func (r *RecoverMemoryPlusSpaceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RecoverMemoryPlusSpaceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RemoveChatRequestParams struct {
	// 智能体ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 会话Id
	ChatId *string `json:"ChatId,omitnil,omitempty" name:"ChatId"`
}

type RemoveChatRequest struct {
	*tchttp.BaseRequest
	
	// 智能体ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 会话Id
	ChatId *string `json:"ChatId,omitnil,omitempty" name:"ChatId"`
}

func (r *RemoveChatRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RemoveChatRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "ChatId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "RemoveChatRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RemoveChatResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type RemoveChatResponse struct {
	*tchttp.BaseResponse
	Response *RemoveChatResponseParams `json:"Response"`
}

func (r *RemoveChatResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RemoveChatResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ResourceTag struct {
	// 标签键
	TagKey *string `json:"TagKey,omitnil,omitempty" name:"TagKey"`

	// 标签值
	TagValue *string `json:"TagValue,omitnil,omitempty" name:"TagValue"`
}

type SqlAgentParameter struct {
	// 数据库实例信息列表
	InstanceInfos []*InstanceInfos `json:"InstanceInfos,omitnil,omitempty" name:"InstanceInfos"`

	// 代码仓库信息
	CodeRepo *CodeRepo `json:"CodeRepo,omitnil,omitempty" name:"CodeRepo"`
}

// Predefined struct for user
type StartAgentTaskRequestParams struct {
	// 实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 配置Token
	InstanceToken *string `json:"InstanceToken,omitnil,omitempty" name:"InstanceToken"`
}

type StartAgentTaskRequest struct {
	*tchttp.BaseRequest
	
	// 实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 配置Token
	InstanceToken *string `json:"InstanceToken,omitnil,omitempty" name:"InstanceToken"`
}

func (r *StartAgentTaskRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *StartAgentTaskRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "InstanceToken")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "StartAgentTaskRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type StartAgentTaskResponseParams struct {
	// 任务ID
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type StartAgentTaskResponse struct {
	*tchttp.BaseResponse
	Response *StartAgentTaskResponseParams `json:"Response"`
}

func (r *StartAgentTaskResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *StartAgentTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type StatusItem struct {
	// <p>无</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>无</p>
	Count *int64 `json:"Count,omitnil,omitempty" name:"Count"`
}

type TagFilter struct {
	// 标签键
	TagKey *string `json:"TagKey,omitnil,omitempty" name:"TagKey"`

	// 标签值
	TagValue []*string `json:"TagValue,omitnil,omitempty" name:"TagValue"`
}

type TagItem struct {
	// 标签键
	TagKey *string `json:"TagKey,omitnil,omitempty" name:"TagKey"`

	// 标签值
	TagValue *string `json:"TagValue,omitnil,omitempty" name:"TagValue"`
}

// Predefined struct for user
type TerminateAgentInstanceRequestParams struct {
	// 实例ID，为空时查询所有，如果填写则会根据InstanceId筛选
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

type TerminateAgentInstanceRequest struct {
	*tchttp.BaseRequest
	
	// 实例ID，为空时查询所有，如果填写则会根据InstanceId筛选
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

func (r *TerminateAgentInstanceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *TerminateAgentInstanceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "TerminateAgentInstanceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type TerminateAgentInstanceResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type TerminateAgentInstanceResponse struct {
	*tchttp.BaseResponse
	Response *TerminateAgentInstanceResponseParams `json:"Response"`
}

func (r *TerminateAgentInstanceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *TerminateAgentInstanceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type UploadChoice struct {
	// 消息索引
	Index *int64 `json:"Index,omitnil,omitempty" name:"Index"`

	// 当前消息步骤
	StepNo *int64 `json:"StepNo,omitnil,omitempty" name:"StepNo"`

	// 当前步骤
	CurrentStep *string `json:"CurrentStep,omitnil,omitempty" name:"CurrentStep"`

	// 增量信息
	Delta *UploadDelta `json:"Delta,omitnil,omitempty" name:"Delta"`

	// 结束原因
	FinishReason *string `json:"FinishReason,omitnil,omitempty" name:"FinishReason"`

	// 错误信息，FinishReason为error时有效
	ErrorMessage *string `json:"ErrorMessage,omitnil,omitempty" name:"ErrorMessage"`
}

type UploadDelta struct {
	// 步骤摘要
	StepBrief *string `json:"StepBrief,omitnil,omitempty" name:"StepBrief"`

	// 步骤详情
	Content *string `json:"Content,omitnil,omitempty" name:"Content"`
}

type VDBDocument struct {
	// <p>vdb document数据id</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>vdb document数据标量字段</p>
	Fields []*VDBFieldMap `json:"Fields,omitnil,omitempty" name:"Fields"`
}

type VDBFieldMap struct {
	// <p>vdb document字段名</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>vdb document字段值</p>
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`

	// <p>vdb document字段类型</p>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>字段描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`
}