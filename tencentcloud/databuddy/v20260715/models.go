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

package v20260715

import (
    tcerr "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/errors"
    tchttp "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/http"
    "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/json"
)

// Predefined struct for user
type AddConsoleUsersRequestParams struct {
	// <p>角色 ID 列表，可通过 ListConsoleRoles 接口获取</p><p>枚举值：</p><ul><li>2001： 控制台管理员</li><li>2002： 控制台成员</li></ul>
	RoleIds []*string `json:"RoleIds,omitnil,omitempty" name:"RoleIds"`

	// <p>用户 UIN 列表，单次最多100个，与 UserNames 二选一必传，同时传入或均不传入将返回错误。仅支持添加 CAM 中已存在的账号。</p>
	UserUins []*string `json:"UserUins,omitnil,omitempty" name:"UserUins"`

	// <p>要创建的角色SSO账号名列表，与 UserUins 二选一必传，同时传入或均不传入将返回错误</p><p>入参限制：字母、数字以及 +=,.@-_ 字符，最长 64 个字符</p>
	UserNames []*string `json:"UserNames,omitnil,omitempty" name:"UserNames"`

	// <p>Cam角色ID</p><p>身份提供商类型为SAML，且支持控制台登录的角色ID，您可以调用GetRole接口获取Role id：https://cloud.tencent.com/document/product/598/36221</p>
	CamRoleId *string `json:"CamRoleId,omitnil,omitempty" name:"CamRoleId"`
}

type AddConsoleUsersRequest struct {
	*tchttp.BaseRequest
	
	// <p>角色 ID 列表，可通过 ListConsoleRoles 接口获取</p><p>枚举值：</p><ul><li>2001： 控制台管理员</li><li>2002： 控制台成员</li></ul>
	RoleIds []*string `json:"RoleIds,omitnil,omitempty" name:"RoleIds"`

	// <p>用户 UIN 列表，单次最多100个，与 UserNames 二选一必传，同时传入或均不传入将返回错误。仅支持添加 CAM 中已存在的账号。</p>
	UserUins []*string `json:"UserUins,omitnil,omitempty" name:"UserUins"`

	// <p>要创建的角色SSO账号名列表，与 UserUins 二选一必传，同时传入或均不传入将返回错误</p><p>入参限制：字母、数字以及 +=,.@-_ 字符，最长 64 个字符</p>
	UserNames []*string `json:"UserNames,omitnil,omitempty" name:"UserNames"`

	// <p>Cam角色ID</p><p>身份提供商类型为SAML，且支持控制台登录的角色ID，您可以调用GetRole接口获取Role id：https://cloud.tencent.com/document/product/598/36221</p>
	CamRoleId *string `json:"CamRoleId,omitnil,omitempty" name:"CamRoleId"`
}

func (r *AddConsoleUsersRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddConsoleUsersRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "RoleIds")
	delete(f, "UserUins")
	delete(f, "UserNames")
	delete(f, "CamRoleId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "AddConsoleUsersRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AddConsoleUsersResponseParams struct {
	// <p>返回结果</p>
	Data *AddConsoleUsersRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type AddConsoleUsersResponse struct {
	*tchttp.BaseResponse
	Response *AddConsoleUsersResponseParams `json:"Response"`
}

func (r *AddConsoleUsersResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddConsoleUsersResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type AddConsoleUsersRsp struct {
	// <p>操作是否成功</p>
	Status *bool `json:"Status,omitnil,omitempty" name:"Status"`
}

// Predefined struct for user
type AddWorkspaceGroupsRequestParams struct {
	// <p>用户组ID，可通过 ListConsoleGroups 接口获取</p>
	GroupIds []*string `json:"GroupIds,omitnil,omitempty" name:"GroupIds"`

	// <p>工作空间ID</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>角色ID，可通过 ListWorkspaceRoles 接口获取</p>
	RoleIds []*string `json:"RoleIds,omitnil,omitempty" name:"RoleIds"`
}

type AddWorkspaceGroupsRequest struct {
	*tchttp.BaseRequest
	
	// <p>用户组ID，可通过 ListConsoleGroups 接口获取</p>
	GroupIds []*string `json:"GroupIds,omitnil,omitempty" name:"GroupIds"`

	// <p>工作空间ID</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>角色ID，可通过 ListWorkspaceRoles 接口获取</p>
	RoleIds []*string `json:"RoleIds,omitnil,omitempty" name:"RoleIds"`
}

func (r *AddWorkspaceGroupsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddWorkspaceGroupsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GroupIds")
	delete(f, "WorkspaceId")
	delete(f, "RoleIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "AddWorkspaceGroupsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AddWorkspaceGroupsResponseParams struct {
	// <p>添加结果</p>
	Data *PlatformStatusRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type AddWorkspaceGroupsResponse struct {
	*tchttp.BaseResponse
	Response *AddWorkspaceGroupsResponseParams `json:"Response"`
}

func (r *AddWorkspaceGroupsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddWorkspaceGroupsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AddWorkspaceUsersRequestParams struct {
	// <p>用户ID</p>
	UserUins []*string `json:"UserUins,omitnil,omitempty" name:"UserUins"`

	// <p>工作空间ID</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>角色ID，可通过 ListWorkspaceRoles 接口获取</p>
	RoleIds []*string `json:"RoleIds,omitnil,omitempty" name:"RoleIds"`
}

type AddWorkspaceUsersRequest struct {
	*tchttp.BaseRequest
	
	// <p>用户ID</p>
	UserUins []*string `json:"UserUins,omitnil,omitempty" name:"UserUins"`

	// <p>工作空间ID</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>角色ID，可通过 ListWorkspaceRoles 接口获取</p>
	RoleIds []*string `json:"RoleIds,omitnil,omitempty" name:"RoleIds"`
}

func (r *AddWorkspaceUsersRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddWorkspaceUsersRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "UserUins")
	delete(f, "WorkspaceId")
	delete(f, "RoleIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "AddWorkspaceUsersRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AddWorkspaceUsersResponseParams struct {
	// <p>结果</p>
	Data *PlatformStatusRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type AddWorkspaceUsersResponse struct {
	*tchttp.BaseResponse
	Response *AddWorkspaceUsersResponseParams `json:"Response"`
}

func (r *AddWorkspaceUsersResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddWorkspaceUsersResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type AdvancedDependencyConfig struct {
	// 逻辑运算符号OR / AND
	// 注意：此字段可能返回 null，表示取不到有效值。
	Operator *string `json:"Operator,omitnil,omitempty" name:"Operator"`

	// 任务运行条件规则列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	Conditions []*TaskRunConditionRule `json:"Conditions,omitnil,omitempty" name:"Conditions"`
}

type AdvancedParameter struct {
	// 参数名
	// 注意：此字段可能返回 null，表示取不到有效值。
	ParamKey *string `json:"ParamKey,omitnil,omitempty" name:"ParamKey"`

	// 参数值
	// 注意：此字段可能返回 null，表示取不到有效值。
	ParamValue *string `json:"ParamValue,omitnil,omitempty" name:"ParamValue"`
}

type AlarmBrief struct {
	// 告警 ID，创建时无需传入，由服务端生成
	// 注意：此字段可能返回 null，表示取不到有效值。
	AlarmId *string `json:"AlarmId,omitnil,omitempty" name:"AlarmId"`

	// 告警的监控对象类型，如工作流、任务等，当前支持 1. WORKFLOW 2. TASK
	// 注意：此字段可能返回 null，表示取不到有效值。
	AlarmMonitorType *string `json:"AlarmMonitorType,omitnil,omitempty" name:"AlarmMonitorType"`

	// 告警组，最多 50 个
	// 注意：此字段可能返回 null，表示取不到有效值。
	AlarmGroups []*AlarmGroup `json:"AlarmGroups,omitnil,omitempty" name:"AlarmGroups"`

	// 被跳过时免打扰，默认值 false
	// 注意：此字段可能返回 null，表示取不到有效值。
	DoNotDisturbWhenSkipped *bool `json:"DoNotDisturbWhenSkipped,omitnil,omitempty" name:"DoNotDisturbWhenSkipped"`

	// 被手动终止时免打扰，默认值 false
	// 注意：此字段可能返回 null，表示取不到有效值。
	DoNotDisturbWhenManuallyTerminated *bool `json:"DoNotDisturbWhenManuallyTerminated,omitnil,omitempty" name:"DoNotDisturbWhenManuallyTerminated"`

	// 最后一次重试前免打扰，默认值 false
	// 注意：此字段可能返回 null，表示取不到有效值。
	DoNotDisturbUntilTheLastRetry *bool `json:"DoNotDisturbUntilTheLastRetry,omitnil,omitempty" name:"DoNotDisturbUntilTheLastRetry"`
}

type AlarmGroup struct {
	// <p>通知渠道ID，可通过基础平台通知渠道相关接口获取</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ChannelId *string `json:"ChannelId,omitnil,omitempty" name:"ChannelId"`

	// <p>通知渠道名称，可以是用户组名称或邮箱地址</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ChannelName *string `json:"ChannelName,omitnil,omitempty" name:"ChannelName"`

	// <p>是否启用邮件渠道，默认值：false</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IsEmailChannel *bool `json:"IsEmailChannel,omitnil,omitempty" name:"IsEmailChannel"`

	// <p>告警条件列表。取值：<br>START：启动<br>SUCCESS：成功<br>FAILURE：失败<br>MONITOR_INDICATOR_ALARM：监控指标告警</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AlarmConditions []*string `json:"AlarmConditions,omitnil,omitempty" name:"AlarmConditions"`

	// <p>通知渠道类型。取值：0 未指定，1 Email，2 Webhook，3 Teams，4 Slack</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ChannelType *int64 `json:"ChannelType,omitnil,omitempty" name:"ChannelType"`
}

type AnalysisAgentHealth struct {
	// 健康状态。取值：NEEDS_ACTION / IMPROVABLE / GOOD / UNCHECKED
	HealthStatus *string `json:"HealthStatus,omitnil,omitempty" name:"HealthStatus"`

	// 检查后智能体配置或绑定资产有变化，结果已过期
	Stale *bool `json:"Stale,omitnil,omitempty" name:"Stale"`

	// BLOCKER 级别结论数
	BlockerCount *int64 `json:"BlockerCount,omitnil,omitempty" name:"BlockerCount"`

	// SUGGESTION 级别结论数
	SuggestionCount *int64 `json:"SuggestionCount,omitnil,omitempty" name:"SuggestionCount"`

	// HINT 级别结论数
	HintCount *int64 `json:"HintCount,omitnil,omitempty" name:"HintCount"`

	// 最近一次成功检查的完成时间，毫秒时间戳；从未成功检查过为 0
	LastCheckTime *string `json:"LastCheckTime,omitnil,omitempty" name:"LastCheckTime"`

	// 进行中的检查 ID；空串表示没有进行中的检查
	RunningCheckId *string `json:"RunningCheckId,omitnil,omitempty" name:"RunningCheckId"`
}

type AnalysisAgentModelChange struct {
	// 当前编辑者目录中的完整模型 ID，不能是 Auto。
	ModelId *string `json:"ModelId,omitnil,omitempty" name:"ModelId"`

	// 未传保留原状态；允许禁用全部真实模型。
	// 注意：此字段可能返回 null，表示取不到有效值。
	Enabled *bool `json:"Enabled,omitnil,omitempty" name:"Enabled"`

	// 未传保留原覆盖；空串清除覆盖；非空须为模型支持的强度档位。
	// 注意：此字段可能返回 null，表示取不到有效值。
	DefaultEffort *string `json:"DefaultEffort,omitnil,omitempty" name:"DefaultEffort"`
}

type AnalysisAgentModelPolicyPatch struct {
	// 必填：ListAgentModels 编辑视图返回的 PolicyRevision，初始为 0。
	// 注意：此字段可能返回 null，表示取不到有效值。
	ExpectedRevision *string `json:"ExpectedRevision,omitnil,omitempty" name:"ExpectedRevision"`

	// 未传保留原默认（若本次禁用它则改为 Auto）；空串或 Auto 模型 ID 表示显式选择 Auto。
	// 注意：此字段可能返回 null，表示取不到有效值。
	DefaultModelId *string `json:"DefaultModelId,omitnil,omitempty" name:"DefaultModelId"`

	// 只提交有变动的模型；未提交的模型配置不变。
	Changes []*AnalysisAgentModelChange `json:"Changes,omitnil,omitempty" name:"Changes"`
}

type AnalysisSpaceListItem struct {
	// <p>分析空间唯一标识。由 CreateAnalysisSpace 创建成功后返回；也可从 ListAnalysisSpaces 列表项或 GetAnalysisSpace 返回值获取。</p>
	AnalysisSpaceId *string `json:"AnalysisSpaceId,omitnil,omitempty" name:"AnalysisSpaceId"`

	// <p>分析空间名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>分析空间描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>创建人 UIN</p>
	CreateUserUin *string `json:"CreateUserUin,omitnil,omitempty" name:"CreateUserUin"`

	// <p>创建时间，毫秒级 Unix 时间戳</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>分析空间类型，枚举值：1=普通空间（默认），2=临时分析空间（DataBuddy 一次性会话等临时场景）</p>
	SpaceType *int64 `json:"SpaceType,omitnil,omitempty" name:"SpaceType"`

	// <p>分析空间绑定计算资源id</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ComputeResourceId *string `json:"ComputeResourceId,omitnil,omitempty" name:"ComputeResourceId"`

	// <p>分析空间绑定计算资源类型标签</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ClusterType *string `json:"ClusterType,omitnil,omitempty" name:"ClusterType"`

	// <p>负责人名称</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	OwnerName *string `json:"OwnerName,omitnil,omitempty" name:"OwnerName"`

	// <p>用户头像</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Avatar *string `json:"Avatar,omitnil,omitempty" name:"Avatar"`

	// <p>最新更新人uin</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	UpdateUserUin *string `json:"UpdateUserUin,omitnil,omitempty" name:"UpdateUserUin"`

	// <p>最新更新时间</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ModifyTime *string `json:"ModifyTime,omitnil,omitempty" name:"ModifyTime"`

	// <p>健康度汇总（2026-11），用于列表页健康状态标签。</p>
	Health *AnalysisAgentHealth `json:"Health,omitnil,omitempty" name:"Health"`

	// <p>数据资产准备状态：READY / PREPARING / FAILED；PREPARING 时前端应禁用对话等入口</p>
	PrepareStatus *string `json:"PrepareStatus,omitnil,omitempty" name:"PrepareStatus"`

	// <p>最近一次准备失败的原因，仅 FAILED 时有值</p>
	PrepareError *string `json:"PrepareError,omitnil,omitempty" name:"PrepareError"`

	// <p>分析智能体绑定知识库id</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	KbId *string `json:"KbId,omitnil,omitempty" name:"KbId"`
}

type AnalysisSpacePermissionInfo struct {
	// 粗粒度权限，取值：USE=使用权限，EDIT=编辑权限，MANAGE=管理权限
	Permission *string `json:"Permission,omitnil,omitempty" name:"Permission"`

	// 细粒度权限点列表（当前通常为空数组）
	AuthList []*string `json:"AuthList,omitnil,omitempty" name:"AuthList"`
}

type AnalysisSpaceResourceItem struct {
	// <p>资源类型枚举：TABLE=数据表；SEMANTIC_MODEL=指标模型；ENTITY=本体实体；LOGICAL_VIEW=逻辑视图。其他值返回 InvalidParameter.InvalidParameter。</p>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>资源稳定唯一标识。TABLE 时为 catalog.schema.table 三段全名；SEMANTIC_MODEL 时为指标模型 ID 字符串；ENTITY 时为实体名称，例如 order_entity；LOGICAL_VIEW 时为逻辑视图 ID 的 int64 字符串形式。</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>直连TABLE类型数据的数据源id，非直连TABLE此字段为空</p>
	ConnectionId *string `json:"ConnectionId,omitnil,omitempty" name:"ConnectionId"`

	// <p>判断是否是外部数据（联邦型/直连型）-表专用</p>
	IsExternal *bool `json:"IsExternal,omitnil,omitempty" name:"IsExternal"`

	// <p>数据目录来源。METALAKE（专业版tclake）/ CONNECTION（分析版Linked Catalog）/ SETATS（Setats元数据）</p>
	CatalogSource *string `json:"CatalogSource,omitnil,omitempty" name:"CatalogSource"`
}

type AssetFieldTagInfo struct {
	// 标签ID；特殊值：-1表示清除标记，服务端清除该FieldName下所有字段标签
	TagId *int64 `json:"TagId,omitnil,omitempty" name:"TagId"`

	// 标签名称
	TagName *string `json:"TagName,omitnil,omitempty" name:"TagName"`

	// 标签类型；枚举值：1-治理标签，2-自定义标签，3-属性标签，4-脱敏标签
	Type *int64 `json:"Type,omitnil,omitempty" name:"Type"`

	// 字段名称
	FieldName *string `json:"FieldName,omitnil,omitempty" name:"FieldName"`

	// 字段类型，如string、int等
	FieldType *string `json:"FieldType,omitnil,omitempty" name:"FieldType"`

	// 标签值ID；属性标签可为0
	TagValueId *int64 `json:"TagValueId,omitnil,omitempty" name:"TagValueId"`

	// 标签值；非脱敏标签必填
	TagValue *string `json:"TagValue,omitnil,omitempty" name:"TagValue"`
}

type AssetItem struct {
	// <p>资产类型（必填，大小写不敏感，服务端自动转大写处理）；来源：SearchAsset 返回的 Items[].AssetType</p><p>枚举值：</p><ul><li>CATALOG：目录</li><li>SCHEMA：模式</li><li>VOLUME：卷</li><li>TABLE：表</li><li>VIEW：视图</li><li>FUNCTION：函数</li><li>MODEL：模型</li><li>MODEL_VERSION：模型版本</li><li>NOTEBOOK_FILE：笔记本</li><li>DASHBOARD：仪表板</li><li>CHAT_BI：ChatBI空间</li><li>FILE：文件</li><li>FOLDER：文件夹</li><li>GIT_FOLDER：Git文件夹</li><li>SQL_FILE：SQL文件</li><li>WORKFLOW：工作流</li><li>SCIENCE_EXPERIENCE：实验</li><li>SCIENCE_ML_SERVER：模型服务</li><li>JOB：离线数据接入任务</li><li>STREAM_TASK：实时数据接入任务</li><li>AGENT：智能体</li><li>METRIC：指标</li><li>SEMANTIC_MODEL：语义模型</li></ul>
	AssetType *string `json:"AssetType,omitnil,omitempty" name:"AssetType"`

	// 资产全局ID（必填）；来源：SearchAsset 返回的 Items[].AssetGuid
	AssetGuid *string `json:"AssetGuid,omitnil,omitempty" name:"AssetGuid"`
}

type AssetTagInfo struct {
	// 标签ID
	TagId *string `json:"TagId,omitnil,omitempty" name:"TagId"`

	// 标签名称
	TagName *string `json:"TagName,omitnil,omitempty" name:"TagName"`

	// 标签值ID，属性标签可为0；TagType=4时非必填
	TagValueId *string `json:"TagValueId,omitnil,omitempty" name:"TagValueId"`

	// 标签值；TagType=4时非必填
	TagValue *string `json:"TagValue,omitnil,omitempty" name:"TagValue"`

	// 标签是否已被删除（true=已删除，前端可据此置灰展示）
	IsDeleted *bool `json:"IsDeleted,omitnil,omitempty" name:"IsDeleted"`

	// 标签类型；枚举值：1-治理标签，2-自定义标签，3-属性标签，4-脱敏标签
	Type *int64 `json:"Type,omitnil,omitempty" name:"Type"`
}

type AssetTagVote struct {
	// 主键ID
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// 资产类型，取值参考AssetType定义，如CATALOG、SCHEMA、TABLE、VIEW、MODEL、VOLUME、FUNCTION等
	PropertyType *string `json:"PropertyType,omitnil,omitempty" name:"PropertyType"`

	// 资产ID
	PropertyId *string `json:"PropertyId,omitnil,omitempty" name:"PropertyId"`

	// 标签ID
	LabelId *string `json:"LabelId,omitnil,omitempty" name:"LabelId"`

	// 标签名称
	LabelName *string `json:"LabelName,omitnil,omitempty" name:"LabelName"`

	// 标签值ID
	LabelValueId *string `json:"LabelValueId,omitnil,omitempty" name:"LabelValueId"`

	// 标签值
	LabelValue *string `json:"LabelValue,omitnil,omitempty" name:"LabelValue"`

	// 创建人
	Creator *string `json:"Creator,omitnil,omitempty" name:"Creator"`

	// 修改者
	Modifier *string `json:"Modifier,omitnil,omitempty" name:"Modifier"`

	// 创建时间
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 修改时间
	ModifiedTime *string `json:"ModifiedTime,omitnil,omitempty" name:"ModifiedTime"`

	// 所有者账号
	OwnerAccount *string `json:"OwnerAccount,omitnil,omitempty" name:"OwnerAccount"`

	// 标签类型，取值：0=未知，1=治理标签，2=自定义标签，3=属性标签，4=脱敏标签
	Type *int64 `json:"Type,omitnil,omitempty" name:"Type"`

	// 是否删除
	Deleted *bool `json:"Deleted,omitnil,omitempty" name:"Deleted"`
}

type AssetTagsResult struct {
	// 资产类型；对应 SearchAsset 返回的 Items[].AssetType
	AssetType *string `json:"AssetType,omitnil,omitempty" name:"AssetType"`

	// 资产全局ID；对应 SearchAsset 返回的 Items[].AssetGuid
	AssetGuid *string `json:"AssetGuid,omitnil,omitempty" name:"AssetGuid"`

	// 该资产上挂载的资产级标签列表
	Tags []*AssetTagInfo `json:"Tags,omitnil,omitempty" name:"Tags"`
}

type AsyncActionRsp struct {
	// 多个操作项的结果列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	ActionResults []*RunActionBrief `json:"ActionResults,omitnil,omitempty" name:"ActionResults"`
}

type AsyncOperation struct {
	// 是否异步执行；ZIP 解压创建时为 true
	// 注意：此字段可能返回 null，表示取不到有效值。
	IsAsync *bool `json:"IsAsync,omitnil,omitempty" name:"IsAsync"`

	// Workspace 持久化的异步作业 ID，用于查询作业进度
	// 注意：此字段可能返回 null，表示取不到有效值。
	JobId *string `json:"JobId,omitnil,omitempty" name:"JobId"`

	// 调用方生成的提交幂等与链路追踪标识
	// 注意：此字段可能返回 null，表示取不到有效值。
	OperationId *string `json:"OperationId,omitnil,omitempty" name:"OperationId"`

	// 异步作业状态：0-未指定，1-已受理，2-解压中，3-回调处理中，4-成功，5-部分失败，6-失败
	// 注意：此字段可能返回 null，表示取不到有效值。
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`
}

type AttachAssetTagItem struct {
	// 资产类型（必填），如 TABLE、VIEW 等；来源：SearchAsset 返回的 Items[].AssetType
	AssetType *string `json:"AssetType,omitnil,omitempty" name:"AssetType"`

	// 资产全局ID（必填）；来源：SearchAsset 返回的 Items[].AssetGuid
	AssetGuid *string `json:"AssetGuid,omitnil,omitempty" name:"AssetGuid"`

	// 资产级标签列表（可选），单个资产上限50个
	Tags []*AttachTagInfo `json:"Tags,omitnil,omitempty" name:"Tags"`

	// 字段级标签列表（可选），TagId=-1时视为清除标记
	FieldTags []*AssetFieldTagInfo `json:"FieldTags,omitnil,omitempty" name:"FieldTags"`
}

type AttachAssetTagResult struct {
	// 该资产打标是否成功
	Success *bool `json:"Success,omitnil,omitempty" name:"Success"`

	// 失败时的错误信息，成功时为空
	Message *string `json:"Message,omitnil,omitempty" name:"Message"`
}

type AttachTagInfo struct {
	// <p>标签ID（必填）；来源：ListTags 返回的 Items[].TagId；Type=2（自定义标签）且 CreateCustomTag=true 时可传 0，服务端按 TagName 自动创建</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TagId *int64 `json:"TagId,omitnil,omitempty" name:"TagId"`

	// <p>标签名称；Type=2 且 CreateCustomTag=true 时必填，服务端按名称 findOrCreate；其他类型可选，仅用于日志/展示</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TagName *string `json:"TagName,omitnil,omitempty" name:"TagName"`

	// <p>标签值ID；来源：ListTags 返回的 Items[].TagValues[].TagValueId；Type=1 必须已存在；Type=2 可传 0（按 TagValue 自动创建，每次只创建一个）；Type=3 可为 0；Type=4 传 0</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TagValueId *int64 `json:"TagValueId,omitnil,omitempty" name:"TagValueId"`

	// <p>标签值内容；Type=1 必须已存在；Type=2 非空时自动创建对应标签值；Type=3 可为空；Type=4 留空</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TagValue *string `json:"TagValue,omitnil,omitempty" name:"TagValue"`

	// <p>标签类型（必填）；枚举值：1-治理标签（标签和标签值必须已存在），2-自定义标签（CreateCustomTag=true 时自动创建），3-属性标签（只校验标签存在），4-脱敏标签（只校验标签存在，无标签值）</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Type *int64 `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>是否自动创建自定义标签（仅 Type=2 有效）；true=TagName 不存在时自动创建，TagValue 非空时自动创建标签值；false=不自动创建，TagId 必须已存在</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreateCustomTag *bool `json:"CreateCustomTag,omitnil,omitempty" name:"CreateCustomTag"`
}

type Audit struct {
	// 创建者。注意：此字段可能返回null，表示取不到有效值
	// 注意：此字段可能返回 null，表示取不到有效值。
	Creator *string `json:"Creator,omitnil,omitempty" name:"Creator"`

	// 创建时间戳
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreatedAt *string `json:"CreatedAt,omitnil,omitempty" name:"CreatedAt"`

	// 最后修改者。注意：此字段可能返回null，表示取不到有效值
	// 注意：此字段可能返回 null，表示取不到有效值。
	LastModifier *string `json:"LastModifier,omitnil,omitempty" name:"LastModifier"`

	// 最后修改时间戳
	// 注意：此字段可能返回 null，表示取不到有效值。
	LastModifiedAt *string `json:"LastModifiedAt,omitnil,omitempty" name:"LastModifiedAt"`

	// 创建者名称
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreatorName *string `json:"CreatorName,omitnil,omitempty" name:"CreatorName"`

	// 最后修改者名称
	// 注意：此字段可能返回 null，表示取不到有效值。
	LastModifierName *string `json:"LastModifierName,omitnil,omitempty" name:"LastModifierName"`
}

type AutoMlConf struct {
	// 评估指标（必填）。取值范围随实验类型不同：CLASSIFICATION：auto/f1/log_loss/precision/accuracy/roc_auc/rmse/mae（默认 auto，等价 log_loss）；REGRESSION：auto/deviance/rmse/mae/r2/mse（默认 auto，等价 deviance）；FORECASTING：smape/mse/rmse/mae/mdape（默认 smape）
	EvaluationMetric *string `json:"EvaluationMetric,omitnil,omitempty" name:"EvaluationMetric"`

	// 搜索空间算法框架列表（必填）。取值范围随实验类型不同：CLASSIFICATION、REGRESSION：sklearn/xgboost/lightgbm；FORECASTING：Prophet/ARIMA/Deep-AR。未传或为空时默认使用该实验类型支持的全部算法
	SearchSpace []*string `json:"SearchSpace,omitnil,omitempty" name:"SearchSpace"`

	// 最大运行时间（分钟），默认60
	MaxRuntimeMinutes *int64 `json:"MaxRuntimeMinutes,omitnil,omitempty" name:"MaxRuntimeMinutes"`

	// 最大运行次数，默认100
	MaxRunCount *int64 `json:"MaxRunCount,omitnil,omitempty" name:"MaxRunCount"`

	// 最大运行并发，默认1，最大100
	MaxConcurrency *int64 `json:"MaxConcurrency,omitnil,omitempty" name:"MaxConcurrency"`
}

// Predefined struct for user
type BatchAttachAssetTagRequestParams struct {
	// <p>工作空间ID（必填）</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>批量打标请求列表；每项指定一个资产及其标签信息</p>
	Items []*AttachAssetTagItem `json:"Items,omitnil,omitempty" name:"Items"`
}

type BatchAttachAssetTagRequest struct {
	*tchttp.BaseRequest
	
	// <p>工作空间ID（必填）</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>批量打标请求列表；每项指定一个资产及其标签信息</p>
	Items []*AttachAssetTagItem `json:"Items,omitnil,omitempty" name:"Items"`
}

func (r *BatchAttachAssetTagRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *BatchAttachAssetTagRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "WorkspaceId")
	delete(f, "Items")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "BatchAttachAssetTagRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type BatchAttachAssetTagResponseParams struct {
	// <p>返回结果</p>
	Data *BatchAttachAssetTagRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type BatchAttachAssetTagResponse struct {
	*tchttp.BaseResponse
	Response *BatchAttachAssetTagResponseParams `json:"Response"`
}

func (r *BatchAttachAssetTagResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *BatchAttachAssetTagResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type BatchAttachAssetTagRsp struct {
	// 打标成功的资产数量
	SuccessCount *int64 `json:"SuccessCount,omitnil,omitempty" name:"SuccessCount"`

	// 打标失败的资产数量
	FailureCount *int64 `json:"FailureCount,omitnil,omitempty" name:"FailureCount"`

	// 各资产打标详细结果，与入参 Items 顺序一一对应
	Results []*AttachAssetTagResult `json:"Results,omitnil,omitempty" name:"Results"`
}

type BucketPartitioning struct {
	// 分桶字段
	FiledNames []*string `json:"FiledNames,omitnil,omitempty" name:"FiledNames"`

	// 分桶数
	NumBuckets *string `json:"NumBuckets,omitnil,omitempty" name:"NumBuckets"`
}

type Catalog struct {
	// <p>数据目录唯一id</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>数据目录名称</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>数据目录类型</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>数据目录描述信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Comment *string `json:"Comment,omitnil,omitempty" name:"Comment"`

	// <p>状态信息：注册中0，待测试1，连接成功2，连接失败3，删除中4，已删除5</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>数据目录属性</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Properties []*KVPair `json:"Properties,omitnil,omitempty" name:"Properties"`

	// <p>操作人</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Operator *string `json:"Operator,omitnil,omitempty" name:"Operator"`

	// <p>责任人信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	MetaOwner *MetaOwner `json:"MetaOwner,omitnil,omitempty" name:"MetaOwner"`

	// <p>审计信息</p>
	Audit *Audit `json:"Audit,omitnil,omitempty" name:"Audit"`

	// <p>资产全局唯一ID</p>
	AssetGuid *string `json:"AssetGuid,omitnil,omitempty" name:"AssetGuid"`

	// <p>当前workspace权限级别，取值对应PermissionLevel，0-无权限，1-只读，2-读写</p>
	CurrentWorkspacePermissionLevel *int64 `json:"CurrentWorkspacePermissionLevel,omitnil,omitempty" name:"CurrentWorkspacePermissionLevel"`

	// <p>tccatalog属性中的tccatalog.identifier</p>
	Identifier *string `json:"Identifier,omitnil,omitempty" name:"Identifier"`

	// <p>当前用户对该实体的权限信息</p>
	PermissionDetail *PermissionDetail `json:"PermissionDetail,omitnil,omitempty" name:"PermissionDetail"`

	// <p>是否为外部数据目录（基于数据源连接创建的Catalog，如MYSQL、EMR_HIVE、TCHOUSE_D、POSTGRESQL、DLC等）。true:外部目录, false:内置目录（TABLE/MODEL/VOLUME）</p>
	IsExternal *bool `json:"IsExternal,omitnil,omitempty" name:"IsExternal"`

	// <p>标签信息列表。注意：仅当请求中 FetchTags=true 时返回，默认不返回</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Tags []*CommonTagInfo `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>数据目录来源</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CatalogSource *string `json:"CatalogSource,omitnil,omitempty" name:"CatalogSource"`

	// <p>连接侧数据目录名或数据库名（仅分析版三段式数据源有值，二段式数据源为空字符串）。Doris/StarRocks/TChouse-D 等 MySQL 内核三段式数据源：external catalog 名称；PostgreSQL/Tencent PG/GaussDB/Hologres 等 PG 内核三段式数据源：databaseName；MySQL 等二段式数据源：空字符串。注意：此字段仅分析版（CatalogSource=CONNECTION）有效，专业版（METALAKE）不填充。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ConnectionCatalogName *string `json:"ConnectionCatalogName,omitnil,omitempty" name:"ConnectionCatalogName"`
}

type CatalogAutoCollectConfig struct {
	// 计算资源ID，必填；目录落库后由采集编排校验，资源可用性及网络等由采集流程校验。
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// 采集调度配置，必填；复用现有 MetaCollectTriggerConfig，目录落库后由既有采集校验。
	TriggerConfig *MetaCollectTriggerConfig `json:"TriggerConfig,omitnil,omitempty" name:"TriggerConfig"`
}

type ColVO struct {
	// 字段名
	// 注意：此字段可能返回 null，表示取不到有效值。
	ColName *string `json:"ColName,omitnil,omitempty" name:"ColName"`

	// 字段属性类型: 0-DIMENSION 1-MEASURE
	// 注意：此字段可能返回 null，表示取不到有效值。
	ColAttributeType *int64 `json:"ColAttributeType,omitnil,omitempty" name:"ColAttributeType"`

	// 字段类型
	// 注意：此字段可能返回 null，表示取不到有效值。
	ColType *string `json:"ColType,omitnil,omitempty" name:"ColType"`

	// 字段描述
	// 注意：此字段可能返回 null，表示取不到有效值。
	ColDesc *string `json:"ColDesc,omitnil,omitempty" name:"ColDesc"`

	// 是否分区字段
	// 注意：此字段可能返回 null，表示取不到有效值。
	PartitionCol *bool `json:"PartitionCol,omitnil,omitempty" name:"PartitionCol"`

	// 字典表ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	DictCodeId *string `json:"DictCodeId,omitnil,omitempty" name:"DictCodeId"`

	// 字典表中文名
	// 注意：此字段可能返回 null，表示取不到有效值。
	DictCodeName *string `json:"DictCodeName,omitnil,omitempty" name:"DictCodeName"`

	// 时间精度: 1-YEAR 2-MONTH 3-DAY 4-HOUR 5-MINUTE 6-SECOND 7-MILLISECOND 8-WEEK 9-QUARTER -999-UNKNOW
	// 注意：此字段可能返回 null，表示取不到有效值。
	TimePrecision *int64 `json:"TimePrecision,omitnil,omitempty" name:"TimePrecision"`

	// 关联维度标识
	// 注意：此字段可能返回 null，表示取不到有效值。
	DimensionName *string `json:"DimensionName,omitnil,omitempty" name:"DimensionName"`

	// 关联维度名称
	// 注意：此字段可能返回 null，表示取不到有效值。
	DimensionLabel *string `json:"DimensionLabel,omitnil,omitempty" name:"DimensionLabel"`

	// 是否选中
	// 注意：此字段可能返回 null，表示取不到有效值。
	Selected *bool `json:"Selected,omitnil,omitempty" name:"Selected"`

	// 是否表达式字段
	// 注意：此字段可能返回 null，表示取不到有效值。
	IsExpression *bool `json:"IsExpression,omitnil,omitempty" name:"IsExpression"`

	// 表达式
	// 注意：此字段可能返回 null，表示取不到有效值。
	Expression *string `json:"Expression,omitnil,omitempty" name:"Expression"`

	// 表达式字段ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	ExpressionId *string `json:"ExpressionId,omitnil,omitempty" name:"ExpressionId"`
}

type ColumnBrief struct {
	// 字段名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 字段类型
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 描述配置
	Comment *string `json:"Comment,omitnil,omitempty" name:"Comment"`
}

type ColumnErrorMessages struct {
	// 字段名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 错误原因
	ErrorMessage *string `json:"ErrorMessage,omitnil,omitempty" name:"ErrorMessage"`
}

type ColumnInfo struct {
	// 字段名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 字段类型
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 字段描述
	Comment *string `json:"Comment,omitnil,omitempty" name:"Comment"`

	// 字段设置
	FieldSetting *string `json:"FieldSetting,omitnil,omitempty" name:"FieldSetting"`

	// 是否为主键
	IsPrimaryKey *bool `json:"IsPrimaryKey,omitnil,omitempty" name:"IsPrimaryKey"`

	// 字段策略
	DataMaskStrategyInfo *DataMaskStrategyInfo `json:"DataMaskStrategyInfo,omitnil,omitempty" name:"DataMaskStrategyInfo"`

	// 字段级标签列表，仅当请求中FetchOption.FetchTags=true时返回，默认不返回
	// 注意：此字段可能返回 null，表示取不到有效值。
	Tags []*CommonTagInfo `json:"Tags,omitnil,omitempty" name:"Tags"`

	// 字段关联的字典维度信息，仅当请求中FetchOption.FetchDictDimensions=true时返回，默认不返回；若该字段未关联任何字典维度则为空
	// 注意：此字段可能返回 null，表示取不到有效值。
	DictDimension *DictDimensionInfo `json:"DictDimension,omitnil,omitempty" name:"DictDimension"`
}

type CommonFailItem struct {
	// <p>uin或者groupId</p>
	Item *string `json:"Item,omitnil,omitempty" name:"Item"`

	// <p>错误信息</p>
	FailReason *string `json:"FailReason,omitnil,omitempty" name:"FailReason"`
}

type CommonTagInfo struct {
	// 标签ID
	LabelId *string `json:"LabelId,omitnil,omitempty" name:"LabelId"`

	// 标签名称
	LabelName *string `json:"LabelName,omitnil,omitempty" name:"LabelName"`

	// 标签值ID，属性标签（LabelType=3）可为0
	// 注意：此字段可能返回 null，表示取不到有效值。
	LabelValueId *string `json:"LabelValueId,omitnil,omitempty" name:"LabelValueId"`

	// 标签值，脱敏标签（LabelType=4）时可为空
	// 注意：此字段可能返回 null，表示取不到有效值。
	LabelValue *string `json:"LabelValue,omitnil,omitempty" name:"LabelValue"`

	// 标签类型，取值参考LabelType枚举定义：1-治理标签，2-自定义标签，3-属性标签，4-脱敏标签
	Type *int64 `json:"Type,omitnil,omitempty" name:"Type"`

	// 标签是否已删除。true表示该LabelId在meta_biz_label中查不到记录，标签已被物理删除；false（默认）表示标签仍存在
	Deleted *bool `json:"Deleted,omitnil,omitempty" name:"Deleted"`
}

type ComputeAccessInfo struct {
	// 接入连接详情
	AccessConnectionDetail *string `json:"AccessConnectionDetail,omitnil,omitempty" name:"AccessConnectionDetail"`

	// 接入方式类型。枚举值：0（未指定）、1（引擎 JDBC 连接）、2（引擎 ODBC 连接）
	AccessType *int64 `json:"AccessType,omitnil,omitempty" name:"AccessType"`
}

type ComputeBasicInfo struct {
	// 集群类型（引擎内核类型）。枚举值：SPARK（Spark 集群）、RAY（Ray 集群）、Flink（实时集群）、DORIS（TCHouse-D 集群）
	ClusterType *string `json:"ClusterType,omitnil,omitempty" name:"ClusterType"`

	// <p>引擎 ID</p>
	EngineId *string `json:"EngineId,omitnil,omitempty" name:"EngineId"`

	// 根据计算资源状态映射的执行可用状态。枚举值：0 不可用、1 可用
	ExecAvailableStatus *int64 `json:"ExecAvailableStatus,omitnil,omitempty" name:"ExecAvailableStatus"`

	// <p>[已废弃，请使用 ComputeResourceId]（原描述：资源 ID）</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>资源名称</p>
	ResourceName *string `json:"ResourceName,omitnil,omitempty" name:"ResourceName"`

	// 资源状态。枚举值：1 待创建、2 创建中、3 运行中、4 已停止、5 停止中、6 启动中、7 更新中、8 删除中、9 已删除、10 隔离中、11 已隔离、13 失败、14 续费中、15 待支付（12 未使用）
	ResourceStatus *int64 `json:"ResourceStatus,omitnil,omitempty" name:"ResourceStatus"`

	// 资源类型。枚举值：1（平台集群，仅 CPU，用于数据接入，不支持集群类型）、2（作业集群，批量作业运行）、3（交互式集群，即席分析，支持 Spark/Doris 等引擎内核，内核由 Config.ClusterType 指定）、4（实时集群，Flink 实时任务）
	ResourceType *int64 `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>Flink SQL 任务开关状态（仅实时集群 ClusterType=Flink 有意义；值域与 Oceanus ClusterSession.Status 对齐）。0-未指定；1-未开启；2-开启中；3-已开启（可承接 Flink SQL 查询）；4-开启失败；5-关闭中。上游筛选口径：ResourceType=4 且 ClusterType=Flink 且 FlinkSQLStatus=3</p>
	FlinkSQLStatus *int64 `json:"FlinkSQLStatus,omitnil,omitempty" name:"FlinkSQLStatus"`

	// 计算资源 ID（规范命名，替代已废弃的 ResourceId）；与 ResourceId 双写同值
	ComputeResourceId *string `json:"ComputeResourceId,omitnil,omitempty" name:"ComputeResourceId"`

	// 计费模式。枚举值：postpaid（按量计费）、prepaid（包年包月）
	BillType *string `json:"BillType,omitnil,omitempty" name:"BillType"`
}

type ComputeConfig struct {
	// <p>是否开启自动启停（默认 true）</p>
	AutoStartStop *bool `json:"AutoStartStop,omitnil,omitempty" name:"AutoStartStop"`

	// <p>自动停止时间（秒），开启 AutoStartStop 后生效，集群空闲超过该时长自动挂起，传引擎时按分钟换算</p>
	AutoStopSeconds *int64 `json:"AutoStopSeconds,omitnil,omitempty" name:"AutoStopSeconds"`

	// <p>集群类型（引擎内核类型），仅 ResourceType=3（交互式集群）等支持集群类型的场景生效。枚举值：SPARK（Spark 集群，默认）、RAY（Ray 集群，DLC Serverless Ray）、Flink（Flink 实时集群）、DORIS（Doris 集群，TCHouse-D）。不传默认 SPARK；平台集群（ResourceType=1）不支持此参数，列表集群类型显示为空</p>
	ClusterType *string `json:"ClusterType,omitnil,omitempty" name:"ClusterType"`

	// <p>计算类型：枚举值 1-CPU（默认）、2-GPU；取值 2 时需同时传 InstanceType 和 InstanceCount</p>
	ComputeType *int64 `json:"ComputeType,omitnil,omitempty" name:"ComputeType"`

	// <p>扩展信息（JSON 字符串）</p>
	Ext *string `json:"Ext,omitnil,omitempty" name:"Ext"`

	// <p>GPU 机器数量，范围 [1, 50]</p>
	InstanceCount *int64 `json:"InstanceCount,omitnil,omitempty" name:"InstanceCount"`

	// <p>GPU 机器规格，如 GN10X.2XLARGE40</p>
	InstanceType *string `json:"InstanceType,omitnil,omitempty" name:"InstanceType"`

	// <p>是否支持机器学习：true-支持，false-不支持（默认 false）</p>
	MLEnabled *bool `json:"MLEnabled,omitnil,omitempty" name:"MLEnabled"`

	// <p>最大 CU 数（仅数据接入/数据计算型可选，最小 1，最大 256，步长 1，且 max_cu &gt;= min_cu）</p>
	MaxCU *int64 `json:"MaxCU,omitnil,omitempty" name:"MaxCU"`

	// <p>数据分析型：单实例最大并发数（可选，最小 1，最大 512，步长 1，默认 32）</p>
	MaxConcurrency *int64 `json:"MaxConcurrency,omitnil,omitempty" name:"MaxConcurrency"`

	// <p>数据分析型: 实例个数，可选，最小 1，最大 200，步长 1</p>
	MaxInstances *int64 `json:"MaxInstances,omitnil,omitempty" name:"MaxInstances"`

	// <p>最小 CU 数（仅数据接入/数据计算型可选，最小 1，最大 256，步长 1）</p>
	MinCU *int64 `json:"MinCU,omitnil,omitempty" name:"MinCU"`

	// <p>交互式集群：最小实例数</p>
	MinInstances *int64 `json:"MinInstances,omitnil,omitempty" name:"MinInstances"`

	// <p>数据分析型：单实例配额（CU，可选，最小 1，最大 256，步长 1）</p>
	SingleInstanceQuota *int64 `json:"SingleInstanceQuota,omitnil,omitempty" name:"SingleInstanceQuota"`

	// <p>规格标识</p>
	Spec *string `json:"Spec,omitnil,omitempty" name:"Spec"`

	// <p>规格快照（JSON 字符串）</p>
	SpecSnapshot *string `json:"SpecSnapshot,omitnil,omitempty" name:"SpecSnapshot"`

	// <p>子网 ID</p>
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`

	// <p>VPC ID</p>
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// <p>计算资源id</p>
	BoundResourceId *string `json:"BoundResourceId,omitnil,omitempty" name:"BoundResourceId"`

	// <p>已绑定的计算资源 ID（规范命名，替代已废弃的 BoundResourceId）；空表示未绑定；与 BoundResourceId 双写同值</p>
	BoundComputeResourceId *string `json:"BoundComputeResourceId,omitnil,omitempty" name:"BoundComputeResourceId"`

	// <p>可用区</p>
	Zone *string `json:"Zone,omitnil,omitempty" name:"Zone"`
}

type ConsoleGroupInfo struct {
	// 用户组 ID
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// 用户组名称
	GroupName *string `json:"GroupName,omitnil,omitempty" name:"GroupName"`

	// 角色列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	Roles []*RoleBasicInfo `json:"Roles,omitnil,omitempty" name:"Roles"`

	// 创建时间
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 更新时间
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// 用户组下用户数量
	UserCount *int64 `json:"UserCount,omitnil,omitempty" name:"UserCount"`

	// 用户组类型。取值为枚举数值的字符串形式："0"=控制台系统类型（包含全部user）、"1"=控制台自定义类型、"2"=工作空间系统类型、"3"=工作空间自定义类型
	GroupType *string `json:"GroupType,omitnil,omitempty" name:"GroupType"`
}

type ConsoleGroupUserInfo struct {
	// 用户 UIN
	UserUin *string `json:"UserUin,omitnil,omitempty" name:"UserUin"`

	// 用户名
	UserName *string `json:"UserName,omitnil,omitempty" name:"UserName"`

	// 昵称
	Nickname *string `json:"Nickname,omitnil,omitempty" name:"Nickname"`

	// 创建时间
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 更新时间
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`
}

type ConsoleRoleInfo struct {
	// 角色基本信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	BasicInfo *RoleBasicInfo `json:"BasicInfo,omitnil,omitempty" name:"BasicInfo"`

	// 角色元信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	MetaData *RoleMetaData `json:"MetaData,omitnil,omitempty" name:"MetaData"`

	// 角色权限
	// 注意：此字段可能返回 null，表示取不到有效值。
	Permissions []*RolePermission `json:"Permissions,omitnil,omitempty" name:"Permissions"`
}

type ConsoleUserInfo struct {
	// 用户 UIN
	UserUin *string `json:"UserUin,omitnil,omitempty" name:"UserUin"`

	// 用户名
	UserName *string `json:"UserName,omitnil,omitempty" name:"UserName"`

	// 昵称
	Nickname *string `json:"Nickname,omitnil,omitempty" name:"Nickname"`

	// 角色列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	Roles []*RoleBasicInfo `json:"Roles,omitnil,omitempty" name:"Roles"`

	// 用户来源，group：用户组、user:用户
	UserSource *string `json:"UserSource,omitnil,omitempty" name:"UserSource"`

	// 创建时间
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 更新时间
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// 是否主账号
	IsOwner *bool `json:"IsOwner,omitnil,omitempty" name:"IsOwner"`

	// 0: 普通用户 1: entraId用户
	UserTag *int64 `json:"UserTag,omitnil,omitempty" name:"UserTag"`

	// 是否具有 admin 权限的子账号
	IsAdmin *bool `json:"IsAdmin,omitnil,omitempty" name:"IsAdmin"`
}

type CosEventSubscription struct {
	// CKafka 实例 ID，例如 ckafka-xxxxxxxx（订阅时必填）
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// CKafka 主题名称（订阅时必填）
	TopicName *string `json:"TopicName,omitnil,omitempty" name:"TopicName"`

	// 服务角色名称，例如 COSNotifyRole（订阅时必填；服务端按当前租户拼接完整 ARN）
	RoleArn *string `json:"RoleArn,omitnil,omitempty" name:"RoleArn"`

	// COS 存储桶所在地域，例如 ap-guangzhou（订阅时必填；过渡方案，后续可能改为服务端自动解析并移除）
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`
}

// Predefined struct for user
type CreateAnalysisSpaceRequestParams struct {
	// <p>工作空间 ID。可从当前 DataBuddy 工作空间上下文获取。</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>分析空间名称（必填；同企业同 workspace 下唯一；1.UTF-8 不超过255字节（大约85个汉字。2.不含含/或\。3.ASCII 控制字符范围（0-31和 127）。4.去掉首尾空格后不能是.或..）</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>分析空间描述（可选）</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>创建时同时绑定的资源列表，可选且不超过 30 条。支持 TABLE=数据表、SEMANTIC_MODEL=指标模型、ENTITY=本体实体、LOGICAL_VIEW=逻辑视图；每项传 ResourceType 和 ResourceId。</p>
	Resources []*AnalysisSpaceResourceItem `json:"Resources,omitnil,omitempty" name:"Resources"`

	// <p>示例问题列表（可选；最多 20 条，单条长度不超过 500 字符）</p>
	ExampleQuestions []*string `json:"ExampleQuestions,omitnil,omitempty" name:"ExampleQuestions"`

	// <p>分析空间类型，枚举值：1=普通空间（默认），2=临时分析空间（DataBuddy 一次性会话等临时场景）</p>
	SpaceType *int64 `json:"SpaceType,omitnil,omitempty" name:"SpaceType"`

	// <p>TC资源选择计算资源id（通过listComputeResources接口获取）</p>
	ComputeResourceId *string `json:"ComputeResourceId,omitnil,omitempty" name:"ComputeResourceId"`

	// <p>计算资源类型标签（通过listComputeResources接口获取）</p>
	ClusterType *string `json:"ClusterType,omitnil,omitempty" name:"ClusterType"`

	// <p>嵌出页首页图片 URL（可选；华莱士嵌出界面优化需求）。展示位置：嵌出页首页中部品牌图区。前端上传图片后拿到 URL 再传给后端，后端仅做持久化，不校验图片内容。空串=未设置首页图片。</p>
	HomepageImage *string `json:"HomepageImage,omitnil,omitempty" name:"HomepageImage"`

	// <p>嵌出页首页欢迎语（可选；华莱士嵌出界面优化需求）。展示位置：嵌出页首页顶部标题下方。建议 ≤ 30 字，空串=首页不展示欢迎语。</p>
	WelcomeMessage *string `json:"WelcomeMessage,omitnil,omitempty" name:"WelcomeMessage"`

	// <p>用户头像（只接受cos白名单cos.wedata3.hos以及随机头像CDN：cloudcache.tencent-cloud.com/qcloud/ui/static/We_Data/*.png）</p>
	Avatar *string `json:"Avatar,omitnil,omitempty" name:"Avatar"`

	// <p>是否在后台准备数据资产（可选，默认 false）：true 时请求内只做参数校验，智能体置为 PREPARING 后立即返回，资源校验、写入和知识库同步在后台完成，前端轮询 GetAnalysisSpace 的 PrepareStatus；不传保持同步行为</p>
	AsyncPrepare *bool `json:"AsyncPrepare,omitnil,omitempty" name:"AsyncPrepare"`

	// <p>分析报告偏好：TRACEABLE=分析溯源，PRESENTATION=汇报与分享。不传时按当前租户默认规则处理。</p>
	ReportStyle *string `json:"ReportStyle,omitnil,omitempty" name:"ReportStyle"`
}

type CreateAnalysisSpaceRequest struct {
	*tchttp.BaseRequest
	
	// <p>工作空间 ID。可从当前 DataBuddy 工作空间上下文获取。</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>分析空间名称（必填；同企业同 workspace 下唯一；1.UTF-8 不超过255字节（大约85个汉字。2.不含含/或\。3.ASCII 控制字符范围（0-31和 127）。4.去掉首尾空格后不能是.或..）</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>分析空间描述（可选）</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>创建时同时绑定的资源列表，可选且不超过 30 条。支持 TABLE=数据表、SEMANTIC_MODEL=指标模型、ENTITY=本体实体、LOGICAL_VIEW=逻辑视图；每项传 ResourceType 和 ResourceId。</p>
	Resources []*AnalysisSpaceResourceItem `json:"Resources,omitnil,omitempty" name:"Resources"`

	// <p>示例问题列表（可选；最多 20 条，单条长度不超过 500 字符）</p>
	ExampleQuestions []*string `json:"ExampleQuestions,omitnil,omitempty" name:"ExampleQuestions"`

	// <p>分析空间类型，枚举值：1=普通空间（默认），2=临时分析空间（DataBuddy 一次性会话等临时场景）</p>
	SpaceType *int64 `json:"SpaceType,omitnil,omitempty" name:"SpaceType"`

	// <p>TC资源选择计算资源id（通过listComputeResources接口获取）</p>
	ComputeResourceId *string `json:"ComputeResourceId,omitnil,omitempty" name:"ComputeResourceId"`

	// <p>计算资源类型标签（通过listComputeResources接口获取）</p>
	ClusterType *string `json:"ClusterType,omitnil,omitempty" name:"ClusterType"`

	// <p>嵌出页首页图片 URL（可选；华莱士嵌出界面优化需求）。展示位置：嵌出页首页中部品牌图区。前端上传图片后拿到 URL 再传给后端，后端仅做持久化，不校验图片内容。空串=未设置首页图片。</p>
	HomepageImage *string `json:"HomepageImage,omitnil,omitempty" name:"HomepageImage"`

	// <p>嵌出页首页欢迎语（可选；华莱士嵌出界面优化需求）。展示位置：嵌出页首页顶部标题下方。建议 ≤ 30 字，空串=首页不展示欢迎语。</p>
	WelcomeMessage *string `json:"WelcomeMessage,omitnil,omitempty" name:"WelcomeMessage"`

	// <p>用户头像（只接受cos白名单cos.wedata3.hos以及随机头像CDN：cloudcache.tencent-cloud.com/qcloud/ui/static/We_Data/*.png）</p>
	Avatar *string `json:"Avatar,omitnil,omitempty" name:"Avatar"`

	// <p>是否在后台准备数据资产（可选，默认 false）：true 时请求内只做参数校验，智能体置为 PREPARING 后立即返回，资源校验、写入和知识库同步在后台完成，前端轮询 GetAnalysisSpace 的 PrepareStatus；不传保持同步行为</p>
	AsyncPrepare *bool `json:"AsyncPrepare,omitnil,omitempty" name:"AsyncPrepare"`

	// <p>分析报告偏好：TRACEABLE=分析溯源，PRESENTATION=汇报与分享。不传时按当前租户默认规则处理。</p>
	ReportStyle *string `json:"ReportStyle,omitnil,omitempty" name:"ReportStyle"`
}

func (r *CreateAnalysisSpaceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateAnalysisSpaceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "WorkspaceId")
	delete(f, "Name")
	delete(f, "Description")
	delete(f, "Resources")
	delete(f, "ExampleQuestions")
	delete(f, "SpaceType")
	delete(f, "ComputeResourceId")
	delete(f, "ClusterType")
	delete(f, "HomepageImage")
	delete(f, "WelcomeMessage")
	delete(f, "Avatar")
	delete(f, "AsyncPrepare")
	delete(f, "ReportStyle")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateAnalysisSpaceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateAnalysisSpaceResponseParams struct {
	// <p>返回结果</p>
	Data *CreateAnalysisSpaceRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateAnalysisSpaceResponse struct {
	*tchttp.BaseResponse
	Response *CreateAnalysisSpaceResponseParams `json:"Response"`
}

func (r *CreateAnalysisSpaceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateAnalysisSpaceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CreateAnalysisSpaceRsp struct {
	// 新建分析空间唯一标识。请保存该值，用于后续 GetAnalysisSpace、UpdateAnalysisSpace、DeleteAnalysisSpace 及资源绑定相关接口。
	AnalysisSpaceId *string `json:"AnalysisSpaceId,omitnil,omitempty" name:"AnalysisSpaceId"`

	// <p>数据资产准备状态：同步执行时为 READY，后台准备时为 PREPARING</p>
	PrepareStatus *string `json:"PrepareStatus,omitnil,omitempty" name:"PrepareStatus"`
}

// Predefined struct for user
type CreateCatalogRequestParams struct {
	// <p>catalog名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>catalog类型, 可选值TABLE、MODEL、VOLUME</p>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>工作空间唯一id</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>描述</p>
	Comment *string `json:"Comment,omitnil,omitempty" name:"Comment"`

	// <p>connection 的 ID，通过ListConnections接口获取</p>
	ConnectionId *string `json:"ConnectionId,omitnil,omitempty" name:"ConnectionId"`

	// <p>数据目录来源，可选（融合版新增字段），取值参考 CatalogSourceEnum：METALAKE（专业版）/ CONNECTION（分析版），不传时默认按 METALAKE 处理</p>
	CatalogSource *string `json:"CatalogSource,omitnil,omitempty" name:"CatalogSource"`

	// <p>连接侧数据目录名或数据库名，三段式数据源必填，二段式数据源（如 MySQL）不填。Doris/StarRocks/TChouse-D 等 MySQL 内核三段式数据源填写 external catalog 名称；PostgreSQL/Tencent PG/GaussDB/Hologres 等 PG 内核三段式数据源填写 databaseName；MySQL 等二段式数据源不填。</p>
	ConnectionCatalogName *string `json:"ConnectionCatalogName,omitnil,omitempty" name:"ConnectionCatalogName"`

	// 自动元数据采集配置，可选；仅适用于原接口创建 CONNECTION 直连目录，不参与目录创建逻辑。按外层 message presence 区分行为：未传时保持旧行为，仅创建目录，不创建采集任务；已传且配置合法时，目录创建成功后创建采集任务，并固定立即运行一次；显式传 {} 属于非法配置，但不阻塞目录创建、不回滚目录，目录保留且不创建采集任务。自动采集结果不扩展 CreateCatalogRsp；响应仍只返回 CatalogId。
	AutoCollectConfig *CatalogAutoCollectConfig `json:"AutoCollectConfig,omitnil,omitempty" name:"AutoCollectConfig"`
}

type CreateCatalogRequest struct {
	*tchttp.BaseRequest
	
	// <p>catalog名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>catalog类型, 可选值TABLE、MODEL、VOLUME</p>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>工作空间唯一id</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>描述</p>
	Comment *string `json:"Comment,omitnil,omitempty" name:"Comment"`

	// <p>connection 的 ID，通过ListConnections接口获取</p>
	ConnectionId *string `json:"ConnectionId,omitnil,omitempty" name:"ConnectionId"`

	// <p>数据目录来源，可选（融合版新增字段），取值参考 CatalogSourceEnum：METALAKE（专业版）/ CONNECTION（分析版），不传时默认按 METALAKE 处理</p>
	CatalogSource *string `json:"CatalogSource,omitnil,omitempty" name:"CatalogSource"`

	// <p>连接侧数据目录名或数据库名，三段式数据源必填，二段式数据源（如 MySQL）不填。Doris/StarRocks/TChouse-D 等 MySQL 内核三段式数据源填写 external catalog 名称；PostgreSQL/Tencent PG/GaussDB/Hologres 等 PG 内核三段式数据源填写 databaseName；MySQL 等二段式数据源不填。</p>
	ConnectionCatalogName *string `json:"ConnectionCatalogName,omitnil,omitempty" name:"ConnectionCatalogName"`

	// 自动元数据采集配置，可选；仅适用于原接口创建 CONNECTION 直连目录，不参与目录创建逻辑。按外层 message presence 区分行为：未传时保持旧行为，仅创建目录，不创建采集任务；已传且配置合法时，目录创建成功后创建采集任务，并固定立即运行一次；显式传 {} 属于非法配置，但不阻塞目录创建、不回滚目录，目录保留且不创建采集任务。自动采集结果不扩展 CreateCatalogRsp；响应仍只返回 CatalogId。
	AutoCollectConfig *CatalogAutoCollectConfig `json:"AutoCollectConfig,omitnil,omitempty" name:"AutoCollectConfig"`
}

func (r *CreateCatalogRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateCatalogRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Name")
	delete(f, "Type")
	delete(f, "WorkspaceId")
	delete(f, "Comment")
	delete(f, "ConnectionId")
	delete(f, "CatalogSource")
	delete(f, "ConnectionCatalogName")
	delete(f, "AutoCollectConfig")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateCatalogRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateCatalogResponseParams struct {
	// <p>创建catalog响应</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Data *CreateCatalogRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateCatalogResponse struct {
	*tchttp.BaseResponse
	Response *CreateCatalogResponseParams `json:"Response"`
}

func (r *CreateCatalogResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateCatalogResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CreateCatalogRsp struct {
	// 新创建的数据目录的id
	// 注意：此字段可能返回 null，表示取不到有效值。
	CatalogId *string `json:"CatalogId,omitnil,omitempty" name:"CatalogId"`

	// 采集任务是否正常配置：仅确认任务已持久化时为 true；未开启、创建失败或无法确认时为 false。不包含首次执行结果，目录创建结果不受该字段影响。
	MetaCollectTaskConfigured *bool `json:"MetaCollectTaskConfigured,omitnil,omitempty" name:"MetaCollectTaskConfigured"`
}

// Predefined struct for user
type CreateComputeRequestParams struct {
	// <p>工作空间 ID</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>计算资源名称，字母、数字、下划线，最大 128 字符</p>
	ResourceName *string `json:"ResourceName,omitnil,omitempty" name:"ResourceName"`

	// 计算资源类型，必填，无默认值，需显式指定下列取值之一。枚举值：1（平台集群，仅 CPU，用于数据接入，不支持集群类型）、2（作业集群，批量作业运行）、3（交互式集群，即席分析，支持 Spark/Doris 等引擎内核，内核由 Config.ClusterType 指定）、4（实时集群，Flink 实时任务）。需创建带引擎内核的集群（如 Spark）请传 3，并配合 Config.ClusterType 字段
	ResourceType *int64 `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// 计费模式。枚举值：postpaid（按量计费，默认值）、prepaid（包年包月）。规则：取值 prepaid 时必须同时传 PayInfo（TimeSpan 取 1~120）；取值 postpaid 时不应传 PayInfo；不传默认 postpaid
	BillType *string `json:"BillType,omitnil,omitempty" name:"BillType"`

	// <p>资源配置信息</p>
	Config *ComputeConfig `json:"Config,omitnil,omitempty" name:"Config"`

	// 资源创建方式，可选，不传默认为 0。枚举值：0（未指定）、1（仅创建，集群创建后不自动启动）、2（创建并启动，集群创建后自动拉起）。0 与 1 行为一致，均为仅创建；ResourceType=2（作业集群）时后端强制按 2 处理，此参数不生效
	CreateType *int64 `json:"CreateType,omitnil,omitempty" name:"CreateType"`

	// <p>描述信息，最大 300 字符，可选</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 引擎 ID，仅包年包月（BillType=prepaid）场景需要传入：Ray 集群传在 DLC 购买页预创建的引擎 ID，TCHouse-D（ClusterType=DORIS）集群传在 TCHouse-D 购买页预生成的集群 ID；按量计费（postpaid）场景无需传入，由平台自动创建引擎
	EngineId *string `json:"EngineId,omitnil,omitempty" name:"EngineId"`

	// 引擎镜像版本，可选。对应引擎镜像 ID，如 "Standard-S 1.1"、"Ai-Universal"。不传默认使用最新版本；传入时需在配置的镜像列表中存在，否则报错
	EngineVersion *string `json:"EngineVersion,omitnil,omitempty" name:"EngineVersion"`

	// 付费信息，仅 BillType=prepaid（包年包月）时必填，postpaid 时不应传。TimeSpan：购买时长，必填，1~120；TimeUnit：时长单位，m-月（默认）、y-年；AutoRenew：续费方式，0-手动续费（默认）、1-自动续费、2-明确不续费
	PayInfo *PayInfoOpenAPI `json:"PayInfo,omitnil,omitempty" name:"PayInfo"`
}

type CreateComputeRequest struct {
	*tchttp.BaseRequest
	
	// <p>工作空间 ID</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>计算资源名称，字母、数字、下划线，最大 128 字符</p>
	ResourceName *string `json:"ResourceName,omitnil,omitempty" name:"ResourceName"`

	// 计算资源类型，必填，无默认值，需显式指定下列取值之一。枚举值：1（平台集群，仅 CPU，用于数据接入，不支持集群类型）、2（作业集群，批量作业运行）、3（交互式集群，即席分析，支持 Spark/Doris 等引擎内核，内核由 Config.ClusterType 指定）、4（实时集群，Flink 实时任务）。需创建带引擎内核的集群（如 Spark）请传 3，并配合 Config.ClusterType 字段
	ResourceType *int64 `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// 计费模式。枚举值：postpaid（按量计费，默认值）、prepaid（包年包月）。规则：取值 prepaid 时必须同时传 PayInfo（TimeSpan 取 1~120）；取值 postpaid 时不应传 PayInfo；不传默认 postpaid
	BillType *string `json:"BillType,omitnil,omitempty" name:"BillType"`

	// <p>资源配置信息</p>
	Config *ComputeConfig `json:"Config,omitnil,omitempty" name:"Config"`

	// 资源创建方式，可选，不传默认为 0。枚举值：0（未指定）、1（仅创建，集群创建后不自动启动）、2（创建并启动，集群创建后自动拉起）。0 与 1 行为一致，均为仅创建；ResourceType=2（作业集群）时后端强制按 2 处理，此参数不生效
	CreateType *int64 `json:"CreateType,omitnil,omitempty" name:"CreateType"`

	// <p>描述信息，最大 300 字符，可选</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 引擎 ID，仅包年包月（BillType=prepaid）场景需要传入：Ray 集群传在 DLC 购买页预创建的引擎 ID，TCHouse-D（ClusterType=DORIS）集群传在 TCHouse-D 购买页预生成的集群 ID；按量计费（postpaid）场景无需传入，由平台自动创建引擎
	EngineId *string `json:"EngineId,omitnil,omitempty" name:"EngineId"`

	// 引擎镜像版本，可选。对应引擎镜像 ID，如 "Standard-S 1.1"、"Ai-Universal"。不传默认使用最新版本；传入时需在配置的镜像列表中存在，否则报错
	EngineVersion *string `json:"EngineVersion,omitnil,omitempty" name:"EngineVersion"`

	// 付费信息，仅 BillType=prepaid（包年包月）时必填，postpaid 时不应传。TimeSpan：购买时长，必填，1~120；TimeUnit：时长单位，m-月（默认）、y-年；AutoRenew：续费方式，0-手动续费（默认）、1-自动续费、2-明确不续费
	PayInfo *PayInfoOpenAPI `json:"PayInfo,omitnil,omitempty" name:"PayInfo"`
}

func (r *CreateComputeRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateComputeRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "WorkspaceId")
	delete(f, "ResourceName")
	delete(f, "ResourceType")
	delete(f, "BillType")
	delete(f, "Config")
	delete(f, "CreateType")
	delete(f, "Description")
	delete(f, "EngineId")
	delete(f, "EngineVersion")
	delete(f, "PayInfo")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateComputeRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateComputeResponseParams struct {
	// <p>创建计算资源返回结果</p>
	Data *CreateComputeRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateComputeResponse struct {
	*tchttp.BaseResponse
	Response *CreateComputeResponseParams `json:"Response"`
}

func (r *CreateComputeResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateComputeResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CreateComputeRsp struct {
	// [已废弃，请使用 ComputeResourceId] 创建成功返回的计算资源 ID；与 ComputeResourceId 双写同值
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// 创建成功返回的计算资源 ID（规范命名，替代已废弃的 ResourceId）；与 ResourceId 双写同值
	ComputeResourceId *string `json:"ComputeResourceId,omitnil,omitempty" name:"ComputeResourceId"`
}

// Predefined struct for user
type CreateConsoleGroupRequestParams struct {
	// <p>用户组名称</p>
	GroupName *string `json:"GroupName,omitnil,omitempty" name:"GroupName"`

	// <p>用户组别名</p>
	GroupNickname *string `json:"GroupNickname,omitnil,omitempty" name:"GroupNickname"`

	// <p>用户组描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`
}

type CreateConsoleGroupRequest struct {
	*tchttp.BaseRequest
	
	// <p>用户组名称</p>
	GroupName *string `json:"GroupName,omitnil,omitempty" name:"GroupName"`

	// <p>用户组别名</p>
	GroupNickname *string `json:"GroupNickname,omitnil,omitempty" name:"GroupNickname"`

	// <p>用户组描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`
}

func (r *CreateConsoleGroupRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateConsoleGroupRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GroupName")
	delete(f, "GroupNickname")
	delete(f, "Description")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateConsoleGroupRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateConsoleGroupResponseParams struct {
	// <p>返回结果</p>
	Data *CreateConsoleGroupRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateConsoleGroupResponse struct {
	*tchttp.BaseResponse
	Response *CreateConsoleGroupResponseParams `json:"Response"`
}

func (r *CreateConsoleGroupResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateConsoleGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CreateConsoleGroupRsp struct {
	// 创建成功的用户组 ID
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`
}

// Predefined struct for user
type CreateExperimentRequestParams struct {
	// <p>工作空间ID（必填），可通过 ListWorkspaces 接口获取（返回 Items[].WorkspaceId）</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>实验名称（必填），同一工作空间内唯一</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>实验类型（必填），取值：MACHINE_LEARNING（机器学习）/ CLASSIFICATION（分类）/ REGRESSION（回归）/ FORECASTING（时间序列预测）/ AGENT（智能体）。传入其他值将返回 InvalidParameter.ExperimentTypeInvalid</p>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>实验描述（可选），建议长度不超过 1024 字符</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>Studio目录树文件夹节点ID（可选），即实验所在的目录节点，可通过 ListFiles 接口获取（返回 Items[].Node.FileId）</p>
	StudioId *string `json:"StudioId,omitnil,omitempty" name:"StudioId"`

	// <p>实验标签列表（可选），由调用方自定义的 key/value 键值对（key、value 均为字符串），无需从其他接口获取；系统保留标签 key 会被忽略</p>
	Tags []*ExperimentTag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>AutoML配置（可选，仅 Type 为 CLASSIFICATION/REGRESSION/FORECASTING 时需要），包含评估指标、搜索空间、最大运行时间/次数/并发等。未传时默认值：MaxRuntimeMinutes=60、MaxRunCount=100、MaxConcurrency=1；EvaluationMetric 与 SearchSpace 默认值见字段说明</p>
	AutoMlConf *AutoMlConf `json:"AutoMlConf,omitnil,omitempty" name:"AutoMlConf"`

	// <p>训练数据配置（可选，仅 AutoML 类型实验需要），指定训练数据表（Catalog.Schema.Table 三段式，可通过 ListCatalogs/ListSchemas/ListTables 接口获取）与目标标签列</p>
	TrainingData *TrainingData `json:"TrainingData,omitnil,omitempty" name:"TrainingData"`

	// <p>计算资源组ID（Type 为 CLASSIFICATION/REGRESSION/FORECASTING 时必填，其他类型可选），指定实验运行所使用的计算资源，可通过 ListComputeResourceOptions 接口获取（返回 Resources[].BasicInfo.ResourceId）</p>
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`
}

type CreateExperimentRequest struct {
	*tchttp.BaseRequest
	
	// <p>工作空间ID（必填），可通过 ListWorkspaces 接口获取（返回 Items[].WorkspaceId）</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>实验名称（必填），同一工作空间内唯一</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>实验类型（必填），取值：MACHINE_LEARNING（机器学习）/ CLASSIFICATION（分类）/ REGRESSION（回归）/ FORECASTING（时间序列预测）/ AGENT（智能体）。传入其他值将返回 InvalidParameter.ExperimentTypeInvalid</p>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>实验描述（可选），建议长度不超过 1024 字符</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>Studio目录树文件夹节点ID（可选），即实验所在的目录节点，可通过 ListFiles 接口获取（返回 Items[].Node.FileId）</p>
	StudioId *string `json:"StudioId,omitnil,omitempty" name:"StudioId"`

	// <p>实验标签列表（可选），由调用方自定义的 key/value 键值对（key、value 均为字符串），无需从其他接口获取；系统保留标签 key 会被忽略</p>
	Tags []*ExperimentTag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>AutoML配置（可选，仅 Type 为 CLASSIFICATION/REGRESSION/FORECASTING 时需要），包含评估指标、搜索空间、最大运行时间/次数/并发等。未传时默认值：MaxRuntimeMinutes=60、MaxRunCount=100、MaxConcurrency=1；EvaluationMetric 与 SearchSpace 默认值见字段说明</p>
	AutoMlConf *AutoMlConf `json:"AutoMlConf,omitnil,omitempty" name:"AutoMlConf"`

	// <p>训练数据配置（可选，仅 AutoML 类型实验需要），指定训练数据表（Catalog.Schema.Table 三段式，可通过 ListCatalogs/ListSchemas/ListTables 接口获取）与目标标签列</p>
	TrainingData *TrainingData `json:"TrainingData,omitnil,omitempty" name:"TrainingData"`

	// <p>计算资源组ID（Type 为 CLASSIFICATION/REGRESSION/FORECASTING 时必填，其他类型可选），指定实验运行所使用的计算资源，可通过 ListComputeResourceOptions 接口获取（返回 Resources[].BasicInfo.ResourceId）</p>
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`
}

func (r *CreateExperimentRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateExperimentRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "WorkspaceId")
	delete(f, "Name")
	delete(f, "Type")
	delete(f, "Description")
	delete(f, "StudioId")
	delete(f, "Tags")
	delete(f, "AutoMlConf")
	delete(f, "TrainingData")
	delete(f, "ResourceGroupId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateExperimentRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateExperimentResponseParams struct {
	// <p>返回结果</p>
	Data *CreateExperimentRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateExperimentResponse struct {
	*tchttp.BaseResponse
	Response *CreateExperimentResponseParams `json:"Response"`
}

func (r *CreateExperimentResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateExperimentResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CreateExperimentRsp struct {
	// 创建的实验ID
	ExperimentId *string `json:"ExperimentId,omitnil,omitempty" name:"ExperimentId"`
}

// Predefined struct for user
type CreateFileRequestParams struct {
	// <p>工作空间 ID。来源：ListWorkspaces 接口返回的 WorkspaceId</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>文件名，含后缀，最长 255 字节。不能以 . 或 .. 开头/结尾，不能含空格与控制字符</p>
	FileName *string `json:"FileName,omitnil,omitempty" name:"FileName"`

	// <p>父文件夹路径，以 / 开头、末尾不带 /，根目录传 /。来源：ListFiles 接口返回的 Path</p>
	ParentFolderPath *string `json:"ParentFolderPath,omitnil,omitempty" name:"ParentFolderPath"`

	// <p>文件类型。取值：FILE（普通文件/脚本）、NOTEBOOK_FILE（Notebook）、SQL_FILE（SQL文件）。对应 common/domain/entity.proto EntityType</p>
	FileType *string `json:"FileType,omitnil,omitempty" name:"FileType"`

	// <p>文件运行配置</p>
	FileConfig *FileConfig `json:"FileConfig,omitnil,omitempty" name:"FileConfig"`

	// <p>绑定的 BundleId。来源：ListBundles 接口返回的 BundleId</p>
	BundleId *string `json:"BundleId,omitnil,omitempty" name:"BundleId"`

	// <p>绑定的 BundleInfo，JSON 字符串</p>
	BundleInfo *string `json:"BundleInfo,omitnil,omitempty" name:"BundleInfo"`

	// <p>文件初始内容。不传则按FileType 生成默认内容</p>
	Storage *FileStorage `json:"Storage,omitnil,omitempty" name:"Storage"`

	// 是否将 Storage 中的 ZIP 文件异步解压创建，默认 false。true 时异步作业由 Workspace 负责全生命周期，响应仅通过 AsyncOperation 返回作业信息（FileId 为空）；作业进度查询由基础平台 WS 接口实现，不在本协议中定义。
	ExtractArchive *bool `json:"ExtractArchive,omitnil,omitempty" name:"ExtractArchive"`
}

type CreateFileRequest struct {
	*tchttp.BaseRequest
	
	// <p>工作空间 ID。来源：ListWorkspaces 接口返回的 WorkspaceId</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>文件名，含后缀，最长 255 字节。不能以 . 或 .. 开头/结尾，不能含空格与控制字符</p>
	FileName *string `json:"FileName,omitnil,omitempty" name:"FileName"`

	// <p>父文件夹路径，以 / 开头、末尾不带 /，根目录传 /。来源：ListFiles 接口返回的 Path</p>
	ParentFolderPath *string `json:"ParentFolderPath,omitnil,omitempty" name:"ParentFolderPath"`

	// <p>文件类型。取值：FILE（普通文件/脚本）、NOTEBOOK_FILE（Notebook）、SQL_FILE（SQL文件）。对应 common/domain/entity.proto EntityType</p>
	FileType *string `json:"FileType,omitnil,omitempty" name:"FileType"`

	// <p>文件运行配置</p>
	FileConfig *FileConfig `json:"FileConfig,omitnil,omitempty" name:"FileConfig"`

	// <p>绑定的 BundleId。来源：ListBundles 接口返回的 BundleId</p>
	BundleId *string `json:"BundleId,omitnil,omitempty" name:"BundleId"`

	// <p>绑定的 BundleInfo，JSON 字符串</p>
	BundleInfo *string `json:"BundleInfo,omitnil,omitempty" name:"BundleInfo"`

	// <p>文件初始内容。不传则按FileType 生成默认内容</p>
	Storage *FileStorage `json:"Storage,omitnil,omitempty" name:"Storage"`

	// 是否将 Storage 中的 ZIP 文件异步解压创建，默认 false。true 时异步作业由 Workspace 负责全生命周期，响应仅通过 AsyncOperation 返回作业信息（FileId 为空）；作业进度查询由基础平台 WS 接口实现，不在本协议中定义。
	ExtractArchive *bool `json:"ExtractArchive,omitnil,omitempty" name:"ExtractArchive"`
}

func (r *CreateFileRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateFileRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "WorkspaceId")
	delete(f, "FileName")
	delete(f, "ParentFolderPath")
	delete(f, "FileType")
	delete(f, "FileConfig")
	delete(f, "BundleId")
	delete(f, "BundleInfo")
	delete(f, "Storage")
	delete(f, "ExtractArchive")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateFileRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateFileResponseParams struct {
	// <p>返回结果</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Data *FileInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateFileResponse struct {
	*tchttp.BaseResponse
	Response *CreateFileResponseParams `json:"Response"`
}

func (r *CreateFileResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateFileResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateFolderRequestParams struct {
	// <p>工作空间名称</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>文件夹名称</p>
	FolderName *string `json:"FolderName,omitnil,omitempty" name:"FolderName"`

	// <p>文件夹类型</p><p>枚举值：</p><ul><li>FOLDER： 文件夹</li><li>GIT_FOLDER： git文件夹</li></ul>
	FolderType *string `json:"FolderType,omitnil,omitempty" name:"FolderType"`

	// <p>父节点</p>
	ParentFolder *FolderLocator `json:"ParentFolder,omitnil,omitempty" name:"ParentFolder"`

	// <p>git配置，FolderType=GIT_FOLDER 时必填</p>
	GitConfig *GitRepoConfig `json:"GitConfig,omitnil,omitempty" name:"GitConfig"`
}

type CreateFolderRequest struct {
	*tchttp.BaseRequest
	
	// <p>工作空间名称</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>文件夹名称</p>
	FolderName *string `json:"FolderName,omitnil,omitempty" name:"FolderName"`

	// <p>文件夹类型</p><p>枚举值：</p><ul><li>FOLDER： 文件夹</li><li>GIT_FOLDER： git文件夹</li></ul>
	FolderType *string `json:"FolderType,omitnil,omitempty" name:"FolderType"`

	// <p>父节点</p>
	ParentFolder *FolderLocator `json:"ParentFolder,omitnil,omitempty" name:"ParentFolder"`

	// <p>git配置，FolderType=GIT_FOLDER 时必填</p>
	GitConfig *GitRepoConfig `json:"GitConfig,omitnil,omitempty" name:"GitConfig"`
}

func (r *CreateFolderRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateFolderRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "WorkspaceId")
	delete(f, "FolderName")
	delete(f, "FolderType")
	delete(f, "ParentFolder")
	delete(f, "GitConfig")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateFolderRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateFolderResponseParams struct {
	// <p>创建文件夹结果</p>
	Data *CreateFolderRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateFolderResponse struct {
	*tchttp.BaseResponse
	Response *CreateFolderResponseParams `json:"Response"`
}

func (r *CreateFolderResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateFolderResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CreateFolderRsp struct {
	// <p>文件夹 ID</p>
	FolderId *string `json:"FolderId,omitnil,omitempty" name:"FolderId"`
}

// Predefined struct for user
type CreateLocationRequestParams struct {
	// COS 文件事件订阅配置，可选；不设置时不订阅（仅 COS 类型 Location 生效）。设置时先订阅 COS 桶事件投递到 CKafka 再创建 Location，创建失败自动回滚退订
	FileEventSubscription *CosEventSubscription `json:"FileEventSubscription,omitnil,omitempty" name:"FileEventSubscription"`
}

type CreateLocationRequest struct {
	*tchttp.BaseRequest
	
	// COS 文件事件订阅配置，可选；不设置时不订阅（仅 COS 类型 Location 生效）。设置时先订阅 COS 桶事件投递到 CKafka 再创建 Location，创建失败自动回滚退订
	FileEventSubscription *CosEventSubscription `json:"FileEventSubscription,omitnil,omitempty" name:"FileEventSubscription"`
}

func (r *CreateLocationRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateLocationRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "FileEventSubscription")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateLocationRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateLocationResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateLocationResponse struct {
	*tchttp.BaseResponse
	Response *CreateLocationResponseParams `json:"Response"`
}

func (r *CreateLocationResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateLocationResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateModelRequestParams struct {
	// catalog 信息
	CatalogName *string `json:"CatalogName,omitnil,omitempty" name:"CatalogName"`

	// schema 信息
	SchemaName *string `json:"SchemaName,omitnil,omitempty" name:"SchemaName"`

	// 模型名称
	ModelName *string `json:"ModelName,omitnil,omitempty" name:"ModelName"`

	// 调用时所在workspace唯一id
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// 描述信息
	Comment *string `json:"Comment,omitnil,omitempty" name:"Comment"`

	// 扩展参数
	Properties []*KVPair `json:"Properties,omitnil,omitempty" name:"Properties"`
}

type CreateModelRequest struct {
	*tchttp.BaseRequest
	
	// catalog 信息
	CatalogName *string `json:"CatalogName,omitnil,omitempty" name:"CatalogName"`

	// schema 信息
	SchemaName *string `json:"SchemaName,omitnil,omitempty" name:"SchemaName"`

	// 模型名称
	ModelName *string `json:"ModelName,omitnil,omitempty" name:"ModelName"`

	// 调用时所在workspace唯一id
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// 描述信息
	Comment *string `json:"Comment,omitnil,omitempty" name:"Comment"`

	// 扩展参数
	Properties []*KVPair `json:"Properties,omitnil,omitempty" name:"Properties"`
}

func (r *CreateModelRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateModelRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "CatalogName")
	delete(f, "SchemaName")
	delete(f, "ModelName")
	delete(f, "WorkspaceId")
	delete(f, "Comment")
	delete(f, "Properties")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateModelRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateModelResponseParams struct {
	// 创建返回模型信息
	Data *CreateModelRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateModelResponse struct {
	*tchttp.BaseResponse
	Response *CreateModelResponseParams `json:"Response"`
}

func (r *CreateModelResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateModelResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CreateModelRsp struct {
	// 模型信息
	Model *ModelInfo `json:"Model,omitnil,omitempty" name:"Model"`
}

// Predefined struct for user
type CreateModelVersionRequestParams struct {
	// <p>数据目录名称</p>
	CatalogName *string `json:"CatalogName,omitnil,omitempty" name:"CatalogName"`

	// <p>schema名称</p>
	SchemaName *string `json:"SchemaName,omitnil,omitempty" name:"SchemaName"`

	// <p>模型名称</p>
	ModelName *string `json:"ModelName,omitnil,omitempty" name:"ModelName"`

	// <p>地址</p>
	Uri *string `json:"Uri,omitnil,omitempty" name:"Uri"`

	// <p>调用时所在workspace唯一id</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>别名列表</p>
	Aliases []*string `json:"Aliases,omitnil,omitempty" name:"Aliases"`

	// <p>描述</p>
	Comment *string `json:"Comment,omitnil,omitempty" name:"Comment"`

	// <p>扩展信息</p>
	Properties []*KVPair `json:"Properties,omitnil,omitempty" name:"Properties"`
}

type CreateModelVersionRequest struct {
	*tchttp.BaseRequest
	
	// <p>数据目录名称</p>
	CatalogName *string `json:"CatalogName,omitnil,omitempty" name:"CatalogName"`

	// <p>schema名称</p>
	SchemaName *string `json:"SchemaName,omitnil,omitempty" name:"SchemaName"`

	// <p>模型名称</p>
	ModelName *string `json:"ModelName,omitnil,omitempty" name:"ModelName"`

	// <p>地址</p>
	Uri *string `json:"Uri,omitnil,omitempty" name:"Uri"`

	// <p>调用时所在workspace唯一id</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>别名列表</p>
	Aliases []*string `json:"Aliases,omitnil,omitempty" name:"Aliases"`

	// <p>描述</p>
	Comment *string `json:"Comment,omitnil,omitempty" name:"Comment"`

	// <p>扩展信息</p>
	Properties []*KVPair `json:"Properties,omitnil,omitempty" name:"Properties"`
}

func (r *CreateModelVersionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateModelVersionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "CatalogName")
	delete(f, "SchemaName")
	delete(f, "ModelName")
	delete(f, "Uri")
	delete(f, "WorkspaceId")
	delete(f, "Aliases")
	delete(f, "Comment")
	delete(f, "Properties")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateModelVersionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateModelVersionResponseParams struct {
	// <p>创建返回结果</p>
	Data *CreateModelVersionRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateModelVersionResponse struct {
	*tchttp.BaseResponse
	Response *CreateModelVersionResponseParams `json:"Response"`
}

func (r *CreateModelVersionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateModelVersionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CreateModelVersionRsp struct {
	// 创建成功
	Created *bool `json:"Created,omitnil,omitempty" name:"Created"`
}

// Predefined struct for user
type CreateQueryRequestParams struct {
	// <p>SQL脚本名称，必填</p>
	QueryName *string `json:"QueryName,omitnil,omitempty" name:"QueryName"`

	// <p>工作空间ID，必填</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>父文件夹ID，根目录为空字符串。来源：ListFiles 接口返回的 FileId</p>
	ParentFolderId *string `json:"ParentFolderId,omitnil,omitempty" name:"ParentFolderId"`
}

type CreateQueryRequest struct {
	*tchttp.BaseRequest
	
	// <p>SQL脚本名称，必填</p>
	QueryName *string `json:"QueryName,omitnil,omitempty" name:"QueryName"`

	// <p>工作空间ID，必填</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>父文件夹ID，根目录为空字符串。来源：ListFiles 接口返回的 FileId</p>
	ParentFolderId *string `json:"ParentFolderId,omitnil,omitempty" name:"ParentFolderId"`
}

func (r *CreateQueryRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateQueryRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "QueryName")
	delete(f, "WorkspaceId")
	delete(f, "ParentFolderId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateQueryRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateQueryResponseParams struct {
	// <p>SQL脚本详情返回</p>
	Data *QueryRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateQueryResponse struct {
	*tchttp.BaseResponse
	Response *CreateQueryResponseParams `json:"Response"`
}

func (r *CreateQueryResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateQueryResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateScheduledTaskRequestParams struct {
	// <p>工作空间 ID（通过listWorkSpaces接口获取）</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>任务名称，最大 256 字符</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>六段 cron 表达式</p>
	Schedule *string `json:"Schedule,omitnil,omitempty" name:"Schedule"`

	// <p>会话类型：1=数据分析，2=数据工程</p>
	SessionType *int64 `json:"SessionType,omitnil,omitempty" name:"SessionType"`

	// <p>调度类型：1=每天，2=间隔，3=单次</p>
	ScheduleType *int64 `json:"ScheduleType,omitnil,omitempty" name:"ScheduleType"`

	// <p>任务提示词（与 Prompts 二选一——结构化块模式下可不传本字段）</p><p>任务提示词</p>
	Prompt *string `json:"Prompt,omitnil,omitempty" name:"Prompt"`

	// <p>分析空间 ID（可选，含数据分析任务；通过 listAnalysisSpaces 接口获取）。不传时，执行前由后端默认创建隐藏智能体；传了则必须是当前工作空间下存在的分析空间</p>
	AnalysisSpaceId *string `json:"AnalysisSpaceId,omitnil,omitempty" name:"AnalysisSpaceId"`

	// <p>技能 ID 列表（通过listCustomSkills接口获取）</p>
	SkillIds *string `json:"SkillIds,omitnil,omitempty" name:"SkillIds"`

	// <p>模型 ID（通过listAIModels接口获取）</p>
	ModelId *string `json:"ModelId,omitnil,omitempty" name:"ModelId"`

	// <p>上海时区本地零点的毫秒时间戳字符串；0 表示不传</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>上海时区本地零点的毫秒时间戳字符串；0 表示不传</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>mcpid列表（mcpconnectionid），通过listMcpConnectors接口获取</p>
	MCPIds *string `json:"MCPIds,omitnil,omitempty" name:"MCPIds"`

	// <p>本次新上传的文件列表，在 Prompt 中通过占位符 [file:FileId/Name] 引用；创建时一次性写入任务沙箱 /root/uploads/{FileId}/{Name}，不落库。</p>
	Files []*ScheduledTaskFile `json:"Files,omitnil,omitempty" name:"Files"`

	// <p>标准时区，如 <code>Asia/Shanghai</code></p>
	//
	// Deprecated: Timezone is deprecated.
	Timezone *string `json:"Timezone,omitnil,omitempty" name:"Timezone"`

	// <p>是否开启失败告警</p>
	AlarmEnabled *bool `json:"AlarmEnabled,omitnil,omitempty" name:"AlarmEnabled"`

	// <p>告警渠道</p><p>参数格式：<code>AlarmEnabled=true</code> 时必填且必须是合法 JSON 数组（元素含 <code>notificationId</code>），≤512 字符</p>
	AlarmChannels *string `json:"AlarmChannels,omitnil,omitempty" name:"AlarmChannels"`

	// <p>结构化提示词块（与 ChatDataClaw prompt[] 对齐；与 Prompt 互斥，同传报错；文件类块的临时 URL 不可持久化，按 Name 与 Files 匹配转稳定引用）</p>
	Prompts []*ScheduledTaskPromptBlock `json:"Prompts,omitnil,omitempty" name:"Prompts"`

	// <p>模板 Tags，英文逗号分隔，整体最多 256 字符；不传表示无标签。</p>
	Tags *string `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>调度时区（IANA，如 Asia/Shanghai）。不传时使用部署地域默认时区；与 Timezone 同传时必须同值。</p>
	TimeZone *string `json:"TimeZone,omitnil,omitempty" name:"TimeZone"`
}

type CreateScheduledTaskRequest struct {
	*tchttp.BaseRequest
	
	// <p>工作空间 ID（通过listWorkSpaces接口获取）</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>任务名称，最大 256 字符</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>六段 cron 表达式</p>
	Schedule *string `json:"Schedule,omitnil,omitempty" name:"Schedule"`

	// <p>会话类型：1=数据分析，2=数据工程</p>
	SessionType *int64 `json:"SessionType,omitnil,omitempty" name:"SessionType"`

	// <p>调度类型：1=每天，2=间隔，3=单次</p>
	ScheduleType *int64 `json:"ScheduleType,omitnil,omitempty" name:"ScheduleType"`

	// <p>任务提示词（与 Prompts 二选一——结构化块模式下可不传本字段）</p><p>任务提示词</p>
	Prompt *string `json:"Prompt,omitnil,omitempty" name:"Prompt"`

	// <p>分析空间 ID（可选，含数据分析任务；通过 listAnalysisSpaces 接口获取）。不传时，执行前由后端默认创建隐藏智能体；传了则必须是当前工作空间下存在的分析空间</p>
	AnalysisSpaceId *string `json:"AnalysisSpaceId,omitnil,omitempty" name:"AnalysisSpaceId"`

	// <p>技能 ID 列表（通过listCustomSkills接口获取）</p>
	SkillIds *string `json:"SkillIds,omitnil,omitempty" name:"SkillIds"`

	// <p>模型 ID（通过listAIModels接口获取）</p>
	ModelId *string `json:"ModelId,omitnil,omitempty" name:"ModelId"`

	// <p>上海时区本地零点的毫秒时间戳字符串；0 表示不传</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>上海时区本地零点的毫秒时间戳字符串；0 表示不传</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>mcpid列表（mcpconnectionid），通过listMcpConnectors接口获取</p>
	MCPIds *string `json:"MCPIds,omitnil,omitempty" name:"MCPIds"`

	// <p>本次新上传的文件列表，在 Prompt 中通过占位符 [file:FileId/Name] 引用；创建时一次性写入任务沙箱 /root/uploads/{FileId}/{Name}，不落库。</p>
	Files []*ScheduledTaskFile `json:"Files,omitnil,omitempty" name:"Files"`

	// <p>标准时区，如 <code>Asia/Shanghai</code></p>
	Timezone *string `json:"Timezone,omitnil,omitempty" name:"Timezone"`

	// <p>是否开启失败告警</p>
	AlarmEnabled *bool `json:"AlarmEnabled,omitnil,omitempty" name:"AlarmEnabled"`

	// <p>告警渠道</p><p>参数格式：<code>AlarmEnabled=true</code> 时必填且必须是合法 JSON 数组（元素含 <code>notificationId</code>），≤512 字符</p>
	AlarmChannels *string `json:"AlarmChannels,omitnil,omitempty" name:"AlarmChannels"`

	// <p>结构化提示词块（与 ChatDataClaw prompt[] 对齐；与 Prompt 互斥，同传报错；文件类块的临时 URL 不可持久化，按 Name 与 Files 匹配转稳定引用）</p>
	Prompts []*ScheduledTaskPromptBlock `json:"Prompts,omitnil,omitempty" name:"Prompts"`

	// <p>模板 Tags，英文逗号分隔，整体最多 256 字符；不传表示无标签。</p>
	Tags *string `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>调度时区（IANA，如 Asia/Shanghai）。不传时使用部署地域默认时区；与 Timezone 同传时必须同值。</p>
	TimeZone *string `json:"TimeZone,omitnil,omitempty" name:"TimeZone"`
}

func (r *CreateScheduledTaskRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateScheduledTaskRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "WorkspaceId")
	delete(f, "Name")
	delete(f, "Schedule")
	delete(f, "SessionType")
	delete(f, "ScheduleType")
	delete(f, "Prompt")
	delete(f, "AnalysisSpaceId")
	delete(f, "SkillIds")
	delete(f, "ModelId")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "MCPIds")
	delete(f, "Files")
	delete(f, "Timezone")
	delete(f, "AlarmEnabled")
	delete(f, "AlarmChannels")
	delete(f, "Prompts")
	delete(f, "Tags")
	delete(f, "TimeZone")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateScheduledTaskRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateScheduledTaskResponseParams struct {
	// <p>返回结果</p>
	Data *CreateScheduledTaskRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateScheduledTaskResponse struct {
	*tchttp.BaseResponse
	Response *CreateScheduledTaskResponseParams `json:"Response"`
}

func (r *CreateScheduledTaskResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateScheduledTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CreateScheduledTaskRsp struct {
	// 创建的任务详情
	Task *ScheduledTaskDetail `json:"Task,omitnil,omitempty" name:"Task"`
}

// Predefined struct for user
type CreateSchemaRequestParams struct {
	// <p>catalog名称</p>
	CatalogName *string `json:"CatalogName,omitnil,omitempty" name:"CatalogName"`

	// <p>schema名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>调用时所在workspace唯一id</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>描述</p>
	Comment *string `json:"Comment,omitnil,omitempty" name:"Comment"`

	// <p>数据源连接ID，可选（融合版新增字段）。分析版catalog不支持创建schema，传入非空时服务端返回ANA_CATALOG_NOT_SUPPORTED错误。通过ListConnections接口获取</p>
	ConnectionId *string `json:"ConnectionId,omitnil,omitempty" name:"ConnectionId"`

	// <p>数据目录来源，可选（Setats融合新增字段）。取值：METALAKE（专业版tclake）/ CONNECTION（分析版Linked Catalog）/ SETATS（Setats元数据）。路由优先级：显式非空CatalogSource &gt; 非空ConnectionId（视为CONNECTION）&gt; 默认METALAKE；CatalogSource非空时ConnectionId将被忽略。</p>
	CatalogSource *string `json:"CatalogSource,omitnil,omitempty" name:"CatalogSource"`
}

type CreateSchemaRequest struct {
	*tchttp.BaseRequest
	
	// <p>catalog名称</p>
	CatalogName *string `json:"CatalogName,omitnil,omitempty" name:"CatalogName"`

	// <p>schema名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>调用时所在workspace唯一id</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>描述</p>
	Comment *string `json:"Comment,omitnil,omitempty" name:"Comment"`

	// <p>数据源连接ID，可选（融合版新增字段）。分析版catalog不支持创建schema，传入非空时服务端返回ANA_CATALOG_NOT_SUPPORTED错误。通过ListConnections接口获取</p>
	ConnectionId *string `json:"ConnectionId,omitnil,omitempty" name:"ConnectionId"`

	// <p>数据目录来源，可选（Setats融合新增字段）。取值：METALAKE（专业版tclake）/ CONNECTION（分析版Linked Catalog）/ SETATS（Setats元数据）。路由优先级：显式非空CatalogSource &gt; 非空ConnectionId（视为CONNECTION）&gt; 默认METALAKE；CatalogSource非空时ConnectionId将被忽略。</p>
	CatalogSource *string `json:"CatalogSource,omitnil,omitempty" name:"CatalogSource"`
}

func (r *CreateSchemaRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateSchemaRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "CatalogName")
	delete(f, "Name")
	delete(f, "WorkspaceId")
	delete(f, "Comment")
	delete(f, "ConnectionId")
	delete(f, "CatalogSource")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateSchemaRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateSchemaResponseParams struct {
	// <p>schema信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Data *CreateSchemaRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateSchemaResponse struct {
	*tchttp.BaseResponse
	Response *CreateSchemaResponseParams `json:"Response"`
}

func (r *CreateSchemaResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateSchemaResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CreateSchemaRsp struct {
	// schema信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	Schema *Schema `json:"Schema,omitnil,omitempty" name:"Schema"`
}

// Predefined struct for user
type CreateSemanticModelRequestParams struct {
	// <p>YAML</p>
	YamlContent *string `json:"YamlContent,omitnil,omitempty" name:"YamlContent"`

	// <p>工作空间ID</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>异步开关,缺省false保持同步;true时始终返回TaskId+TaskStatus=RUNNING</p>
	Async *bool `json:"Async,omitnil,omitempty" name:"Async"`
}

type CreateSemanticModelRequest struct {
	*tchttp.BaseRequest
	
	// <p>YAML</p>
	YamlContent *string `json:"YamlContent,omitnil,omitempty" name:"YamlContent"`

	// <p>工作空间ID</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>异步开关,缺省false保持同步;true时始终返回TaskId+TaskStatus=RUNNING</p>
	Async *bool `json:"Async,omitnil,omitempty" name:"Async"`
}

func (r *CreateSemanticModelRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateSemanticModelRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "YamlContent")
	delete(f, "WorkspaceId")
	delete(f, "Async")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateSemanticModelRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateSemanticModelResponseParams struct {
	// <p>返回结果</p>
	Data *YamlOpRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateSemanticModelResponse struct {
	*tchttp.BaseResponse
	Response *CreateSemanticModelResponseParams `json:"Response"`
}

func (r *CreateSemanticModelResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateSemanticModelResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CreateTagInfo struct {
	// <p>标签名称（必填，最大长度255）</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>标签描述（可选，最大长度1000）</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>管控状态（可选，默认为 1 未管控）</p><p>枚举值：</p><ul><li>1：UNCONTROLLED：未管控</li><li>2：SYSTEM_CONTROLLED：系统定义已管控</li><li>3：CUSTOMER_CONTROLLED：用户自定义已管控</li></ul>
	Control *int64 `json:"Control,omitnil,omitempty" name:"Control"`

	// <p>标签值列表（可选）；Type=4（脱敏标签）时非必填</p>
	TagValues []*CreateTagValueInfo `json:"TagValues,omitnil,omitempty" name:"TagValues"`

	// <p>标签类型</p><p>枚举值：</p><ul><li>1：治理标签</li><li>2：自定义标签</li><li>3：属性标签</li><li>4：脱敏标签</li></ul>
	Type *int64 `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>标签来源类型</p><p>枚举值：</p><ul><li>1：系统标签</li><li>2：自定义标签</li></ul>
	SourceType *int64 `json:"SourceType,omitnil,omitempty" name:"SourceType"`

	// <p>安全规范类型列表，仅对脱敏标签（Type=4）有效</p><p>枚举值：PII / GDPR / HIPAA / PCI-DSS / CCPA / PDPA</p>
	SecurityTypes []*string `json:"SecurityTypes,omitnil,omitempty" name:"SecurityTypes"`

	// <p>关联的脱敏策略ID（仅当 Type=4 脱敏标签时有效，可空）。空字符串=不关联策略，仅创建标签</p>
	PolicyId *string `json:"PolicyId,omitnil,omitempty" name:"PolicyId"`

	// <p>关联调用方的工作空间ID（仅当 PolicyId 非空时有效）</p>
	PolicyBindingWorkspaceId *string `json:"PolicyBindingWorkspaceId,omitnil,omitempty" name:"PolicyBindingWorkspaceId"`
}

type CreateTagResultItem struct {
	// 标签名称（回填请求入参 Tags[].Name）
	TagName *string `json:"TagName,omitnil,omitempty" name:"TagName"`

	// 标签 ID；Result=1 时非 0，Result=2 时为 0
	TagId *string `json:"TagId,omitnil,omitempty" name:"TagId"`

	// 处理结果状态码；1-成功（含同名复用），2-失败
	Result *int64 `json:"Result,omitnil,omitempty" name:"Result"`

	// 是否本次新增；true-本次新建，false-同名已存在复用
	IsNewAdd *bool `json:"IsNewAdd,omitnil,omitempty" name:"IsNewAdd"`

	// 失败错误码（Result=2 时非空）
	ErrorCode *string `json:"ErrorCode,omitnil,omitempty" name:"ErrorCode"`

	// 失败错误文案（Result=2 时非空）
	ErrorMessage *string `json:"ErrorMessage,omitnil,omitempty" name:"ErrorMessage"`

	// 该标签下的标签值创建结果（顺序与请求 Tags[i].TagValues[] 对应）
	TagValues []*CreateTagValueResultItem `json:"TagValues,omitnil,omitempty" name:"TagValues"`
}

type CreateTagValueInfo struct {
	// 标签值内容（必填）
	TagValue *string `json:"TagValue,omitnil,omitempty" name:"TagValue"`

	// 标签值权重（可选，正整数，默认为 1）；值越小排序越靠前；不传或传入小于等于 0 的值时自动取默认值 1
	Weight *int64 `json:"Weight,omitnil,omitempty" name:"Weight"`
}

type CreateTagValueResultItem struct {
	// 标签值内容（回填请求入参 TagValues[].TagValue）
	TagValue *string `json:"TagValue,omitnil,omitempty" name:"TagValue"`

	// 标签值 ID；Result=1 时非 0，Result=2 时为 0
	TagValueId *string `json:"TagValueId,omitnil,omitempty" name:"TagValueId"`

	// 处理结果状态码；1-成功，2-失败
	Result *int64 `json:"Result,omitnil,omitempty" name:"Result"`

	// 是否本次新增；true-本次新建，false-已存在复用
	IsNewAdd *bool `json:"IsNewAdd,omitnil,omitempty" name:"IsNewAdd"`

	// 失败错误码（Result=2 时非空）
	ErrorCode *string `json:"ErrorCode,omitnil,omitempty" name:"ErrorCode"`

	// 失败错误文案（Result=2 时非空）
	ErrorMessage *string `json:"ErrorMessage,omitnil,omitempty" name:"ErrorMessage"`
}

// Predefined struct for user
type CreateTagsRequestParams struct {
	// <p>工作空间ID（必填）</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>要创建的标签列表（必填）</p>
	Tags []*CreateTagInfo `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>请求来源（可选，内部标识，外部调用无需填写）</p>
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`

	// <p>是否为租户共享标签（可选，默认false）；true=跨工作空间共享，false=当前工作空间私有</p>
	Shared *bool `json:"Shared,omitnil,omitempty" name:"Shared"`
}

type CreateTagsRequest struct {
	*tchttp.BaseRequest
	
	// <p>工作空间ID（必填）</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>要创建的标签列表（必填）</p>
	Tags []*CreateTagInfo `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>请求来源（可选，内部标识，外部调用无需填写）</p>
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`

	// <p>是否为租户共享标签（可选，默认false）；true=跨工作空间共享，false=当前工作空间私有</p>
	Shared *bool `json:"Shared,omitnil,omitempty" name:"Shared"`
}

func (r *CreateTagsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateTagsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "WorkspaceId")
	delete(f, "Tags")
	delete(f, "Source")
	delete(f, "Shared")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateTagsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateTagsResponseParams struct {
	// <p>返回结果</p>
	Data *CreateTagsRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateTagsResponse struct {
	*tchttp.BaseResponse
	Response *CreateTagsResponseParams `json:"Response"`
}

func (r *CreateTagsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateTagsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CreateTagsRsp struct {
	// 响应消息
	Message *string `json:"Message,omitnil,omitempty" name:"Message"`

	// 创建成功的标签ID列表
	TagIds []*string `json:"TagIds,omitnil,omitempty" name:"TagIds"`

	// 标签与标签值的关联关系列表
	Tags []*TagIdRelation `json:"Tags,omitnil,omitempty" name:"Tags"`

	// 每个标签的创建结果（顺序与请求 Tags[] 一一对应）
	// 注意：此字段可能返回 null，表示取不到有效值。
	Items []*CreateTagResultItem `json:"Items,omitnil,omitempty" name:"Items"`
}

// Predefined struct for user
type CreateVolumeRequestParams struct {
	// catalog 信息
	CatalogName *string `json:"CatalogName,omitnil,omitempty" name:"CatalogName"`

	// schema 信息
	SchemaName *string `json:"SchemaName,omitnil,omitempty" name:"SchemaName"`

	// 数据卷名称
	VolumeName *string `json:"VolumeName,omitnil,omitempty" name:"VolumeName"`

	// 调用时所在workspace唯一id
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// 描述信息
	Comment *string `json:"Comment,omitnil,omitempty" name:"Comment"`

	// 扩展参数
	Properties []*KVPair `json:"Properties,omitnil,omitempty" name:"Properties"`

	// 存储位置
	StorageLocation *string `json:"StorageLocation,omitnil,omitempty" name:"StorageLocation"`

	// 数据卷类型
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`
}

type CreateVolumeRequest struct {
	*tchttp.BaseRequest
	
	// catalog 信息
	CatalogName *string `json:"CatalogName,omitnil,omitempty" name:"CatalogName"`

	// schema 信息
	SchemaName *string `json:"SchemaName,omitnil,omitempty" name:"SchemaName"`

	// 数据卷名称
	VolumeName *string `json:"VolumeName,omitnil,omitempty" name:"VolumeName"`

	// 调用时所在workspace唯一id
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// 描述信息
	Comment *string `json:"Comment,omitnil,omitempty" name:"Comment"`

	// 扩展参数
	Properties []*KVPair `json:"Properties,omitnil,omitempty" name:"Properties"`

	// 存储位置
	StorageLocation *string `json:"StorageLocation,omitnil,omitempty" name:"StorageLocation"`

	// 数据卷类型
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`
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
	delete(f, "CatalogName")
	delete(f, "SchemaName")
	delete(f, "VolumeName")
	delete(f, "WorkspaceId")
	delete(f, "Comment")
	delete(f, "Properties")
	delete(f, "StorageLocation")
	delete(f, "Type")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateVolumeRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateVolumeResponseParams struct {
	// 创建返回数据卷信息
	Data *CreateVolumeRsp `json:"Data,omitnil,omitempty" name:"Data"`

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

type CreateVolumeRsp struct {
	// 数据卷信息
	Volume *Volume `json:"Volume,omitnil,omitempty" name:"Volume"`
}

// Predefined struct for user
type CreateWorkflowRequestParams struct {
	// <p>工作空间ID，可通过 ListWorkspaces 获取。必填</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>工作流基本信息。必填，其中 WorkflowName 必填且工作空间内唯一</p>
	BaseInfo *WorkflowBaseInfo `json:"BaseInfo,omitnil,omitempty" name:"BaseInfo"`

	// <p>工作流调度配置</p>
	Trigger []*WorkflowTriggerConfiguration `json:"Trigger,omitnil,omitempty" name:"Trigger"`

	// <p>工作流参数列表</p>
	ParamList []*ParamInfo `json:"ParamList,omitnil,omitempty" name:"ParamList"`

	// <p>标签列表</p>
	LabelList []*LabelBrief `json:"LabelList,omitnil,omitempty" name:"LabelList"`

	// <p>工作流告警配置</p>
	Alarm *AlarmBrief `json:"Alarm,omitnil,omitempty" name:"Alarm"`

	// <p>监控指标配置。若告警条件中选择了监控告警，则本字段必填</p>
	MonitorMetric *MonitorMetricBrief `json:"MonitorMetric,omitnil,omitempty" name:"MonitorMetric"`

	// <p>工作流高级设置</p>
	AdvanceConfig *WorkflowAdvanceConfig `json:"AdvanceConfig,omitnil,omitempty" name:"AdvanceConfig"`

	// <p>工作流任务列表</p>
	TaskList []*WorkflowTask `json:"TaskList,omitnil,omitempty" name:"TaskList"`

	// <p>BundleId，可通过 Bundle 相关接口获取</p>
	BundleId *string `json:"BundleId,omitnil,omitempty" name:"BundleId"`

	// <p>Bundle信息</p>
	BundleInfo *string `json:"BundleInfo,omitnil,omitempty" name:"BundleInfo"`

	// <p>Git配置ID，可通过 Git 配置相关接口获取</p>
	GitConfigId *string `json:"GitConfigId,omitnil,omitempty" name:"GitConfigId"`

	// <p>Git分支信息</p>
	GitBranch *string `json:"GitBranch,omitnil,omitempty" name:"GitBranch"`
}

type CreateWorkflowRequest struct {
	*tchttp.BaseRequest
	
	// <p>工作空间ID，可通过 ListWorkspaces 获取。必填</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>工作流基本信息。必填，其中 WorkflowName 必填且工作空间内唯一</p>
	BaseInfo *WorkflowBaseInfo `json:"BaseInfo,omitnil,omitempty" name:"BaseInfo"`

	// <p>工作流调度配置</p>
	Trigger []*WorkflowTriggerConfiguration `json:"Trigger,omitnil,omitempty" name:"Trigger"`

	// <p>工作流参数列表</p>
	ParamList []*ParamInfo `json:"ParamList,omitnil,omitempty" name:"ParamList"`

	// <p>标签列表</p>
	LabelList []*LabelBrief `json:"LabelList,omitnil,omitempty" name:"LabelList"`

	// <p>工作流告警配置</p>
	Alarm *AlarmBrief `json:"Alarm,omitnil,omitempty" name:"Alarm"`

	// <p>监控指标配置。若告警条件中选择了监控告警，则本字段必填</p>
	MonitorMetric *MonitorMetricBrief `json:"MonitorMetric,omitnil,omitempty" name:"MonitorMetric"`

	// <p>工作流高级设置</p>
	AdvanceConfig *WorkflowAdvanceConfig `json:"AdvanceConfig,omitnil,omitempty" name:"AdvanceConfig"`

	// <p>工作流任务列表</p>
	TaskList []*WorkflowTask `json:"TaskList,omitnil,omitempty" name:"TaskList"`

	// <p>BundleId，可通过 Bundle 相关接口获取</p>
	BundleId *string `json:"BundleId,omitnil,omitempty" name:"BundleId"`

	// <p>Bundle信息</p>
	BundleInfo *string `json:"BundleInfo,omitnil,omitempty" name:"BundleInfo"`

	// <p>Git配置ID，可通过 Git 配置相关接口获取</p>
	GitConfigId *string `json:"GitConfigId,omitnil,omitempty" name:"GitConfigId"`

	// <p>Git分支信息</p>
	GitBranch *string `json:"GitBranch,omitnil,omitempty" name:"GitBranch"`
}

func (r *CreateWorkflowRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateWorkflowRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "WorkspaceId")
	delete(f, "BaseInfo")
	delete(f, "Trigger")
	delete(f, "ParamList")
	delete(f, "LabelList")
	delete(f, "Alarm")
	delete(f, "MonitorMetric")
	delete(f, "AdvanceConfig")
	delete(f, "TaskList")
	delete(f, "BundleId")
	delete(f, "BundleInfo")
	delete(f, "GitConfigId")
	delete(f, "GitBranch")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateWorkflowRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateWorkflowResponseParams struct {
	// <p>创建工作流响应内容</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Data *CreateWorkflowRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateWorkflowResponse struct {
	*tchttp.BaseResponse
	Response *CreateWorkflowResponseParams `json:"Response"`
}

func (r *CreateWorkflowResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateWorkflowResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CreateWorkflowRsp struct {
	// 工作流ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	WorkflowId *string `json:"WorkflowId,omitnil,omitempty" name:"WorkflowId"`
}

// Predefined struct for user
type CreateWorkspaceRequestParams struct {
	// <p>工作空间名称，max_len=128</p>
	WorkspaceName *string `json:"WorkspaceName,omitnil,omitempty" name:"WorkspaceName"`

	// <p>工作空间地域（如 ap-guangzhou），max_len=64</p>
	WorkspaceRegion *string `json:"WorkspaceRegion,omitnil,omitempty" name:"WorkspaceRegion"`

	// <p>工作空间描述，max_len=300</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`
}

type CreateWorkspaceRequest struct {
	*tchttp.BaseRequest
	
	// <p>工作空间名称，max_len=128</p>
	WorkspaceName *string `json:"WorkspaceName,omitnil,omitempty" name:"WorkspaceName"`

	// <p>工作空间地域（如 ap-guangzhou），max_len=64</p>
	WorkspaceRegion *string `json:"WorkspaceRegion,omitnil,omitempty" name:"WorkspaceRegion"`

	// <p>工作空间描述，max_len=300</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`
}

func (r *CreateWorkspaceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateWorkspaceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "WorkspaceName")
	delete(f, "WorkspaceRegion")
	delete(f, "Description")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateWorkspaceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateWorkspaceResponseParams struct {
	// <p>创建成功的工作空间ID</p>
	Data *CreateWorkspaceRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateWorkspaceResponse struct {
	*tchttp.BaseResponse
	Response *CreateWorkspaceResponseParams `json:"Response"`
}

func (r *CreateWorkspaceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateWorkspaceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateWorkspaceRoleRequestParams struct {
	// <p>工作空间id</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>角色基础信息</p>
	BasicInfo *RoleBasicInfo `json:"BasicInfo,omitnil,omitempty" name:"BasicInfo"`

	// <p>角色权限</p>
	Permissions []*RolePermission `json:"Permissions,omitnil,omitempty" name:"Permissions"`
}

type CreateWorkspaceRoleRequest struct {
	*tchttp.BaseRequest
	
	// <p>工作空间id</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>角色基础信息</p>
	BasicInfo *RoleBasicInfo `json:"BasicInfo,omitnil,omitempty" name:"BasicInfo"`

	// <p>角色权限</p>
	Permissions []*RolePermission `json:"Permissions,omitnil,omitempty" name:"Permissions"`
}

func (r *CreateWorkspaceRoleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateWorkspaceRoleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "WorkspaceId")
	delete(f, "BasicInfo")
	delete(f, "Permissions")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateWorkspaceRoleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateWorkspaceRoleResponseParams struct {
	// <p>创建工作空间角色返回</p>
	Data *CreateWorkspaceRoleResult `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateWorkspaceRoleResponse struct {
	*tchttp.BaseResponse
	Response *CreateWorkspaceRoleResponseParams `json:"Response"`
}

func (r *CreateWorkspaceRoleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateWorkspaceRoleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CreateWorkspaceRoleResult struct {
	// 角色id
	RoleId *string `json:"RoleId,omitnil,omitempty" name:"RoleId"`

	// 创建工作空间角色是否成功
	// 注意：此字段可能返回 null，表示取不到有效值。
	Status *bool `json:"Status,omitnil,omitempty" name:"Status"`
}

type CreateWorkspaceRsp struct {
	// 创建成功的工作空间ID
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`
}

type DataMaskGroup struct {
	// 工作组 ID，对应 WeData 用户组 ID，必填，字符串类型。示例值："17738042827013749"
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// 脱敏方法（策略类型），必填，直接透传给 DLC。合法值：MASK_SHOW_FIRST_4（保留前四个字符）、MASK_SHOW_LAST_4（保留后四个字符）、MASK_HASH（哈希脱敏）、MASK_DATE_SHOW_YEAR（日期脱敏保留年份）、MASK_NULL（置为 NULL）、MASK_DEFAULT（默认值脱敏）
	StrategyType *string `json:"StrategyType,omitnil,omitempty" name:"StrategyType"`

	// 用户组名称
	GroupName *string `json:"GroupName,omitnil,omitempty" name:"GroupName"`
}

type DataMaskLabelInfo struct {
	// 敏感标签 ID，对应 catalog-manager meta_biz_label.id
	LabelId *string `json:"LabelId,omitnil,omitempty" name:"LabelId"`

	// 敏感标签名称，对应 catalog-manager meta_biz_label.name
	LabelName *string `json:"LabelName,omitnil,omitempty" name:"LabelName"`

	// 标签类型，固定值 4（DESENSITIZATION_LABEL 脱敏标签）。参考 enum LabelType：1=业务标签、2=技术标签、3=分类标签、4=脱敏标签
	Type *int64 `json:"Type,omitnil,omitempty" name:"Type"`
}

type DataMaskStrategyInfo struct {
	// 策略名称，必填，长度 1~128 字符，同一项目下唯一
	// 注意：此字段可能返回 null，表示取不到有效值。
	StrategyName *string `json:"StrategyName,omitnil,omitempty" name:"StrategyName"`

	// 用户组脱敏规则列表，必填，至少包含一条规则。每条规则描述某个用户组对应的脱敏方法
	// 注意：此字段可能返回 null，表示取不到有效值。
	Groups []*DataMaskGroup `json:"Groups,omitnil,omitempty" name:"Groups"`

	// 策略类型，必填，直接透传给 DLC。合法值：MASK_SHOW_FIRST_4（保留前四个字符）、MASK_SHOW_LAST_4（保留后四个字符）、MASK_HASH（哈希脱敏）、MASK_DATE_SHOW_YEAR（日期脱敏保留年份）、MASK_NULL（置为 NULL）、MASK_DEFAULT（默认值脱敏）
	// 注意：此字段可能返回 null，表示取不到有效值。
	StrategyType *string `json:"StrategyType,omitnil,omitempty" name:"StrategyType"`

	// 策略描述，可选，最大 512 字符
	// 注意：此字段可能返回 null，表示取不到有效值。
	StrategyDesc *string `json:"StrategyDesc,omitnil,omitempty" name:"StrategyDesc"`

	// 策略ID
	StrategyId *string `json:"StrategyId,omitnil,omitempty" name:"StrategyId"`

	// 该脱敏策略当前绑定的敏感标签列表。使用场景：表详情弹窗回显“此策略关联了哪些敏感标签”，前端可 hover 展示。数据源：catalog-manager 域 meta_label_mask_policy_rel JOIN meta_biz_label，按 policy_id 反查。未关联任何敏感标签时为空数组。前置条件：仅当所在 ColumnInfo.DataMaskStrategyInfo 非空时才有查询意义。
	// 注意：此字段可能返回 null，表示取不到有效值。
	Labels []*DataMaskLabelInfo `json:"Labels,omitnil,omitempty" name:"Labels"`
}

// Predefined struct for user
type DeleteAnalysisSpaceRequestParams struct {
	// <p>分析空间唯一标识。可通过 CreateAnalysisSpace 的返回值、ListAnalysisSpaces 列表项或 GetAnalysisSpace 返回值获取。</p>
	AnalysisSpaceId *string `json:"AnalysisSpaceId,omitnil,omitempty" name:"AnalysisSpaceId"`

	// <p>工作空间 ID。可从当前 DataBuddy 工作空间上下文获取。</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`
}

type DeleteAnalysisSpaceRequest struct {
	*tchttp.BaseRequest
	
	// <p>分析空间唯一标识。可通过 CreateAnalysisSpace 的返回值、ListAnalysisSpaces 列表项或 GetAnalysisSpace 返回值获取。</p>
	AnalysisSpaceId *string `json:"AnalysisSpaceId,omitnil,omitempty" name:"AnalysisSpaceId"`

	// <p>工作空间 ID。可从当前 DataBuddy 工作空间上下文获取。</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`
}

func (r *DeleteAnalysisSpaceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteAnalysisSpaceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "AnalysisSpaceId")
	delete(f, "WorkspaceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteAnalysisSpaceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteAnalysisSpaceResponseParams struct {
	// <p>返回结果</p>
	Data *DeleteAnalysisSpaceRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteAnalysisSpaceResponse struct {
	*tchttp.BaseResponse
	Response *DeleteAnalysisSpaceResponseParams `json:"Response"`
}

func (r *DeleteAnalysisSpaceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteAnalysisSpaceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DeleteAnalysisSpaceRsp struct {
	// 已删除的分析空间唯一标识，与请求中的 AnalysisSpaceId 一致。
	AnalysisSpaceId *string `json:"AnalysisSpaceId,omitnil,omitempty" name:"AnalysisSpaceId"`

	// 是否删除成功
	Status *bool `json:"Status,omitnil,omitempty" name:"Status"`
}

// Predefined struct for user
type DeleteCatalogRequestParams struct {
	// <p>数据目录名</p>
	CatalogName *string `json:"CatalogName,omitnil,omitempty" name:"CatalogName"`

	// <p>调用时所在workspace唯一id</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>数据源连接ID，可选（融合版新增字段）。非空→走分析版路径，空/缺省→走专业版TcLake路径。通过ListConnections接口获取</p>
	ConnectionId *string `json:"ConnectionId,omitnil,omitempty" name:"ConnectionId"`

	// <p>数据目录来源，可选（Setats融合新增字段）。取值：METALAKE（专业版tclake）/ CONNECTION（分析版Linked Catalog）/ SETATS（Setats元数据）。路由优先级：显式非空CatalogSource &gt; 非空ConnectionId（视为CONNECTION）&gt; 默认METALAKE；CatalogSource非空时ConnectionId将被忽略。</p>
	CatalogSource *string `json:"CatalogSource,omitnil,omitempty" name:"CatalogSource"`
}

type DeleteCatalogRequest struct {
	*tchttp.BaseRequest
	
	// <p>数据目录名</p>
	CatalogName *string `json:"CatalogName,omitnil,omitempty" name:"CatalogName"`

	// <p>调用时所在workspace唯一id</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>数据源连接ID，可选（融合版新增字段）。非空→走分析版路径，空/缺省→走专业版TcLake路径。通过ListConnections接口获取</p>
	ConnectionId *string `json:"ConnectionId,omitnil,omitempty" name:"ConnectionId"`

	// <p>数据目录来源，可选（Setats融合新增字段）。取值：METALAKE（专业版tclake）/ CONNECTION（分析版Linked Catalog）/ SETATS（Setats元数据）。路由优先级：显式非空CatalogSource &gt; 非空ConnectionId（视为CONNECTION）&gt; 默认METALAKE；CatalogSource非空时ConnectionId将被忽略。</p>
	CatalogSource *string `json:"CatalogSource,omitnil,omitempty" name:"CatalogSource"`
}

func (r *DeleteCatalogRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCatalogRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "CatalogName")
	delete(f, "WorkspaceId")
	delete(f, "ConnectionId")
	delete(f, "CatalogSource")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteCatalogRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCatalogResponseParams struct {
	// <p>操作结果</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Data *DeleteCatalogRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteCatalogResponse struct {
	*tchttp.BaseResponse
	Response *DeleteCatalogResponseParams `json:"Response"`
}

func (r *DeleteCatalogResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCatalogResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DeleteCatalogRsp struct {
	// 操作结果
	// 注意：此字段可能返回 null，表示取不到有效值。
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`
}

// Predefined struct for user
type DeleteComputeRequestParams struct {
	// 工作空间 ID
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// 计算资源 ID，可通过 ListComputes 接口获取（返回字段 Items[].BasicInfo.ResourceId）。替代已废弃的 ResourceId；过渡期 ComputeResourceId 与 ResourceId 至少传一个，同时传时必须一致
	ComputeResourceId *string `json:"ComputeResourceId,omitnil,omitempty" name:"ComputeResourceId"`

	// 是否强制删除
	ForceDelete *bool `json:"ForceDelete,omitnil,omitempty" name:"ForceDelete"`
}

type DeleteComputeRequest struct {
	*tchttp.BaseRequest
	
	// 工作空间 ID
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// 计算资源 ID，可通过 ListComputes 接口获取（返回字段 Items[].BasicInfo.ResourceId）。替代已废弃的 ResourceId；过渡期 ComputeResourceId 与 ResourceId 至少传一个，同时传时必须一致
	ComputeResourceId *string `json:"ComputeResourceId,omitnil,omitempty" name:"ComputeResourceId"`

	// 是否强制删除
	ForceDelete *bool `json:"ForceDelete,omitnil,omitempty" name:"ForceDelete"`
}

func (r *DeleteComputeRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteComputeRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "WorkspaceId")
	delete(f, "ComputeResourceId")
	delete(f, "ForceDelete")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteComputeRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteComputeResponseParams struct {
	// 删除计算资源返回结果
	Data *DeleteComputeRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteComputeResponse struct {
	*tchttp.BaseResponse
	Response *DeleteComputeResponseParams `json:"Response"`
}

func (r *DeleteComputeResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteComputeResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DeleteComputeRsp struct {
	// 是否存在运行中的任务（强制删除场景下返回）
	HasRunningTasks *bool `json:"HasRunningTasks,omitnil,omitempty" name:"HasRunningTasks"`

	// 操作是否成功
	Status *bool `json:"Status,omitnil,omitempty" name:"Status"`
}

// Predefined struct for user
type DeleteConsoleGroupsRequestParams struct {
	// 要删除的用户组 ID 列表，单次最多100个；可通过 ListConsoleGroups 接口获取
	GroupIds []*string `json:"GroupIds,omitnil,omitempty" name:"GroupIds"`
}

type DeleteConsoleGroupsRequest struct {
	*tchttp.BaseRequest
	
	// 要删除的用户组 ID 列表，单次最多100个；可通过 ListConsoleGroups 接口获取
	GroupIds []*string `json:"GroupIds,omitnil,omitempty" name:"GroupIds"`
}

func (r *DeleteConsoleGroupsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteConsoleGroupsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GroupIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteConsoleGroupsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteConsoleGroupsResponseParams struct {
	// <p>返回结果</p>
	Data *DeleteConsoleGroupsRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteConsoleGroupsResponse struct {
	*tchttp.BaseResponse
	Response *DeleteConsoleGroupsResponseParams `json:"Response"`
}

func (r *DeleteConsoleGroupsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteConsoleGroupsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DeleteConsoleGroupsRsp struct {
	// 操作是否成功
	Status *bool `json:"Status,omitnil,omitempty" name:"Status"`
}

// Predefined struct for user
type DeleteFileRequestParams struct {
	// <p>工作空间 ID。来源：ListWorkspaces 接口返回的 WorkspaceId</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>文件 ID。来源：CreateFile / ListFiles / GetFile 接口返回的 FileId</p>
	FileId *string `json:"FileId,omitnil,omitempty" name:"FileId"`

	// <p>文件类型。取值：FILE（普通文件/脚本）、NOTEBOOK_FILE（Notebook）、SQL_FILE（SQL文件）。对应 common/domain/entity.proto EntityType</p>
	FileType *string `json:"FileType,omitnil,omitempty" name:"FileType"`
}

type DeleteFileRequest struct {
	*tchttp.BaseRequest
	
	// <p>工作空间 ID。来源：ListWorkspaces 接口返回的 WorkspaceId</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>文件 ID。来源：CreateFile / ListFiles / GetFile 接口返回的 FileId</p>
	FileId *string `json:"FileId,omitnil,omitempty" name:"FileId"`

	// <p>文件类型。取值：FILE（普通文件/脚本）、NOTEBOOK_FILE（Notebook）、SQL_FILE（SQL文件）。对应 common/domain/entity.proto EntityType</p>
	FileType *string `json:"FileType,omitnil,omitempty" name:"FileType"`
}

func (r *DeleteFileRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteFileRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "WorkspaceId")
	delete(f, "FileId")
	delete(f, "FileType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteFileRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteFileResponseParams struct {
	// <p>返回结果</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Data *DeleteFileResult `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteFileResponse struct {
	*tchttp.BaseResponse
	Response *DeleteFileResponseParams `json:"Response"`
}

func (r *DeleteFileResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteFileResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DeleteFileResult struct {
	// <p>被删除的文件 ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	FileId *string `json:"FileId,omitnil,omitempty" name:"FileId"`

	// <p>删除是否成功</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Status *bool `json:"Status,omitnil,omitempty" name:"Status"`
}

// Predefined struct for user
type DeleteFolderRequestParams struct {
	// <p>工作空间id</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>待删除的文件夹</p>
	Folder *FolderLocator `json:"Folder,omitnil,omitempty" name:"Folder"`

	// <p>软删除还是从回收站硬删除</p><p>枚举值：</p><ul><li>false： 软删除到回收站</li><li>true： 从回收站硬删除</li></ul>
	ForceDelete *bool `json:"ForceDelete,omitnil,omitempty" name:"ForceDelete"`
}

type DeleteFolderRequest struct {
	*tchttp.BaseRequest
	
	// <p>工作空间id</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>待删除的文件夹</p>
	Folder *FolderLocator `json:"Folder,omitnil,omitempty" name:"Folder"`

	// <p>软删除还是从回收站硬删除</p><p>枚举值：</p><ul><li>false： 软删除到回收站</li><li>true： 从回收站硬删除</li></ul>
	ForceDelete *bool `json:"ForceDelete,omitnil,omitempty" name:"ForceDelete"`
}

func (r *DeleteFolderRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteFolderRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "WorkspaceId")
	delete(f, "Folder")
	delete(f, "ForceDelete")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteFolderRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteFolderResponseParams struct {
	// <p>删除文件夹结果</p>
	Data *DeleteFolderRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteFolderResponse struct {
	*tchttp.BaseResponse
	Response *DeleteFolderResponseParams `json:"Response"`
}

func (r *DeleteFolderResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteFolderResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DeleteFolderRsp struct {
	// <p>删除文件夹状态</p>
	Status *bool `json:"Status,omitnil,omitempty" name:"Status"`
}

// Predefined struct for user
type DeleteLocationRequestParams struct {
	// 存储位置名，必填
	LocationName *string `json:"LocationName,omitnil,omitempty" name:"LocationName"`

	// 调用时所在workspace唯一id，必填
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`
}

type DeleteLocationRequest struct {
	*tchttp.BaseRequest
	
	// 存储位置名，必填
	LocationName *string `json:"LocationName,omitnil,omitempty" name:"LocationName"`

	// 调用时所在workspace唯一id，必填
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`
}

func (r *DeleteLocationRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteLocationRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "LocationName")
	delete(f, "WorkspaceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteLocationRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteLocationResponseParams struct {
	// 返回结果
	Data *DeleteLocationRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteLocationResponse struct {
	*tchttp.BaseResponse
	Response *DeleteLocationResponseParams `json:"Response"`
}

func (r *DeleteLocationResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteLocationResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DeleteLocationRsp struct {
	// 是否成功删除
	Deleted *bool `json:"Deleted,omitnil,omitempty" name:"Deleted"`
}

// Predefined struct for user
type DeleteModelRequestParams struct {
	// <p>数据目录名称</p>
	CatalogName *string `json:"CatalogName,omitnil,omitempty" name:"CatalogName"`

	// <p>schema名称</p>
	SchemaName *string `json:"SchemaName,omitnil,omitempty" name:"SchemaName"`

	// <p>模型名称</p>
	ModelName *string `json:"ModelName,omitnil,omitempty" name:"ModelName"`

	// <p>调用时所在workspace唯一id</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`
}

type DeleteModelRequest struct {
	*tchttp.BaseRequest
	
	// <p>数据目录名称</p>
	CatalogName *string `json:"CatalogName,omitnil,omitempty" name:"CatalogName"`

	// <p>schema名称</p>
	SchemaName *string `json:"SchemaName,omitnil,omitempty" name:"SchemaName"`

	// <p>模型名称</p>
	ModelName *string `json:"ModelName,omitnil,omitempty" name:"ModelName"`

	// <p>调用时所在workspace唯一id</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`
}

func (r *DeleteModelRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteModelRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "CatalogName")
	delete(f, "SchemaName")
	delete(f, "ModelName")
	delete(f, "WorkspaceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteModelRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteModelResponseParams struct {
	// <p>删除结果</p>
	Data *DeleteModelRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteModelResponse struct {
	*tchttp.BaseResponse
	Response *DeleteModelResponseParams `json:"Response"`
}

func (r *DeleteModelResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteModelResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DeleteModelRsp struct {
	// 是否删除成功
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`
}

// Predefined struct for user
type DeleteQueryRequestParams struct {
	// <p>SQL脚本ID，必填 来源CreateQuery / ListQueryRuns 接口返回的 QueryId</p>
	QueryId *string `json:"QueryId,omitnil,omitempty" name:"QueryId"`

	// <p>工作空间ID，必填</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`
}

type DeleteQueryRequest struct {
	*tchttp.BaseRequest
	
	// <p>SQL脚本ID，必填 来源CreateQuery / ListQueryRuns 接口返回的 QueryId</p>
	QueryId *string `json:"QueryId,omitnil,omitempty" name:"QueryId"`

	// <p>工作空间ID，必填</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`
}

func (r *DeleteQueryRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteQueryRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "QueryId")
	delete(f, "WorkspaceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteQueryRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteQueryResponseParams struct {
	// <p>删除SQL脚本响应</p>
	Data *DeleteQueryRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteQueryResponse struct {
	*tchttp.BaseResponse
	Response *DeleteQueryResponseParams `json:"Response"`
}

func (r *DeleteQueryResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteQueryResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DeleteQueryRsp struct {
	// SQL脚本ID
	QueryId *string `json:"QueryId,omitnil,omitempty" name:"QueryId"`

	// 操作状态：true(成功) 或 false(失败)
	Status *bool `json:"Status,omitnil,omitempty" name:"Status"`
}

// Predefined struct for user
type DeleteScheduledTaskRequestParams struct {
	// <p>工作空间 ID</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>定时任务唯一标识；由创建接口返回的 Task.ScheduledTaskId 获取</p>
	ScheduledTaskId *string `json:"ScheduledTaskId,omitnil,omitempty" name:"ScheduledTaskId"`
}

type DeleteScheduledTaskRequest struct {
	*tchttp.BaseRequest
	
	// <p>工作空间 ID</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>定时任务唯一标识；由创建接口返回的 Task.ScheduledTaskId 获取</p>
	ScheduledTaskId *string `json:"ScheduledTaskId,omitnil,omitempty" name:"ScheduledTaskId"`
}

func (r *DeleteScheduledTaskRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteScheduledTaskRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "WorkspaceId")
	delete(f, "ScheduledTaskId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteScheduledTaskRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteScheduledTaskResponseParams struct {
	// <p>返回结果</p>
	Data *DeleteScheduledTaskRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteScheduledTaskResponse struct {
	*tchttp.BaseResponse
	Response *DeleteScheduledTaskResponseParams `json:"Response"`
}

func (r *DeleteScheduledTaskResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteScheduledTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DeleteScheduledTaskRsp struct {
	// 删除是否成功
	Status *bool `json:"Status,omitnil,omitempty" name:"Status"`
}

// Predefined struct for user
type DeleteSchemaRequestParams struct {
	// <p>数据目录名</p>
	CatalogName *string `json:"CatalogName,omitnil,omitempty" name:"CatalogName"`

	// <p>数据库名</p>
	SchemaName *string `json:"SchemaName,omitnil,omitempty" name:"SchemaName"`

	// <p>调用时所在workspace唯一id</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>数据源连接ID，可选（融合版新增字段）。分析版catalog不支持删除schema，传入非空时服务端返回ANA_CATALOG_NOT_SUPPORTED错误。通过ListConnections接口获取</p>
	ConnectionId *string `json:"ConnectionId,omitnil,omitempty" name:"ConnectionId"`

	// <p>数据目录来源，可选（Setats融合新增字段）。取值：METALAKE（专业版tclake）/ CONNECTION（分析版Linked Catalog）/ SETATS（Setats元数据）。路由优先级：显式非空CatalogSource &gt; 非空ConnectionId（视为CONNECTION）&gt; 默认METALAKE；CatalogSource非空时ConnectionId将被忽略。</p>
	CatalogSource *string `json:"CatalogSource,omitnil,omitempty" name:"CatalogSource"`
}

type DeleteSchemaRequest struct {
	*tchttp.BaseRequest
	
	// <p>数据目录名</p>
	CatalogName *string `json:"CatalogName,omitnil,omitempty" name:"CatalogName"`

	// <p>数据库名</p>
	SchemaName *string `json:"SchemaName,omitnil,omitempty" name:"SchemaName"`

	// <p>调用时所在workspace唯一id</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>数据源连接ID，可选（融合版新增字段）。分析版catalog不支持删除schema，传入非空时服务端返回ANA_CATALOG_NOT_SUPPORTED错误。通过ListConnections接口获取</p>
	ConnectionId *string `json:"ConnectionId,omitnil,omitempty" name:"ConnectionId"`

	// <p>数据目录来源，可选（Setats融合新增字段）。取值：METALAKE（专业版tclake）/ CONNECTION（分析版Linked Catalog）/ SETATS（Setats元数据）。路由优先级：显式非空CatalogSource &gt; 非空ConnectionId（视为CONNECTION）&gt; 默认METALAKE；CatalogSource非空时ConnectionId将被忽略。</p>
	CatalogSource *string `json:"CatalogSource,omitnil,omitempty" name:"CatalogSource"`
}

func (r *DeleteSchemaRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteSchemaRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "CatalogName")
	delete(f, "SchemaName")
	delete(f, "WorkspaceId")
	delete(f, "ConnectionId")
	delete(f, "CatalogSource")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteSchemaRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteSchemaResponseParams struct {
	// <p>操作结果</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Data *DeleteSchemaRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteSchemaResponse struct {
	*tchttp.BaseResponse
	Response *DeleteSchemaResponseParams `json:"Response"`
}

func (r *DeleteSchemaResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteSchemaResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DeleteSchemaRsp struct {
	// 操作结果
	// 注意：此字段可能返回 null，表示取不到有效值。
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`
}

// Predefined struct for user
type DeleteSemanticModelRequestParams struct {
	// <p>YAML</p>
	YamlContent *string `json:"YamlContent,omitnil,omitempty" name:"YamlContent"`

	// <p>工作空间ID</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`
}

type DeleteSemanticModelRequest struct {
	*tchttp.BaseRequest
	
	// <p>YAML</p>
	YamlContent *string `json:"YamlContent,omitnil,omitempty" name:"YamlContent"`

	// <p>工作空间ID</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`
}

func (r *DeleteSemanticModelRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteSemanticModelRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "YamlContent")
	delete(f, "WorkspaceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteSemanticModelRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteSemanticModelResponseParams struct {
	// <p>返回结果</p>
	Data *YamlOpRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteSemanticModelResponse struct {
	*tchttp.BaseResponse
	Response *DeleteSemanticModelResponseParams `json:"Response"`
}

func (r *DeleteSemanticModelResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteSemanticModelResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteTableRequestParams struct {
	// <p>数据目录名</p>
	CatalogName *string `json:"CatalogName,omitnil,omitempty" name:"CatalogName"`

	// <p>数据库名</p>
	SchemaName *string `json:"SchemaName,omitnil,omitempty" name:"SchemaName"`

	// <p>表名</p>
	TableName *string `json:"TableName,omitnil,omitempty" name:"TableName"`

	// <p>调用时所在workspace唯一id</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>数据源连接ID，可选（融合版新增字段）。分析版catalog不支持删除表，传入非空时服务端返回ANA_CATALOG_NOT_SUPPORTED错误。通过ListConnections接口获取</p>
	ConnectionId *string `json:"ConnectionId,omitnil,omitempty" name:"ConnectionId"`

	// <p>数据目录来源，可选（Setats融合新增字段）。取值：METALAKE（专业版tclake）/ CONNECTION（分析版Linked Catalog）/ SETATS（Setats元数据）。路由优先级：显式非空CatalogSource &gt; 非空ConnectionId（视为CONNECTION）&gt; 默认METALAKE；CatalogSource非空时ConnectionId将被忽略。</p>
	CatalogSource *string `json:"CatalogSource,omitnil,omitempty" name:"CatalogSource"`
}

type DeleteTableRequest struct {
	*tchttp.BaseRequest
	
	// <p>数据目录名</p>
	CatalogName *string `json:"CatalogName,omitnil,omitempty" name:"CatalogName"`

	// <p>数据库名</p>
	SchemaName *string `json:"SchemaName,omitnil,omitempty" name:"SchemaName"`

	// <p>表名</p>
	TableName *string `json:"TableName,omitnil,omitempty" name:"TableName"`

	// <p>调用时所在workspace唯一id</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>数据源连接ID，可选（融合版新增字段）。分析版catalog不支持删除表，传入非空时服务端返回ANA_CATALOG_NOT_SUPPORTED错误。通过ListConnections接口获取</p>
	ConnectionId *string `json:"ConnectionId,omitnil,omitempty" name:"ConnectionId"`

	// <p>数据目录来源，可选（Setats融合新增字段）。取值：METALAKE（专业版tclake）/ CONNECTION（分析版Linked Catalog）/ SETATS（Setats元数据）。路由优先级：显式非空CatalogSource &gt; 非空ConnectionId（视为CONNECTION）&gt; 默认METALAKE；CatalogSource非空时ConnectionId将被忽略。</p>
	CatalogSource *string `json:"CatalogSource,omitnil,omitempty" name:"CatalogSource"`
}

func (r *DeleteTableRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteTableRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "CatalogName")
	delete(f, "SchemaName")
	delete(f, "TableName")
	delete(f, "WorkspaceId")
	delete(f, "ConnectionId")
	delete(f, "CatalogSource")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteTableRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteTableResponseParams struct {
	// <p>操作结果</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Data *DeleteTableRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteTableResponse struct {
	*tchttp.BaseResponse
	Response *DeleteTableResponseParams `json:"Response"`
}

func (r *DeleteTableResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteTableResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DeleteTableRsp struct {
	// 操作结果
	// 注意：此字段可能返回 null，表示取不到有效值。
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`
}

// Predefined struct for user
type DeleteTagsRequestParams struct {
	// 工作空间ID（必填）
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// 要删除的标签ID列表（必填）；来源：ListTags 返回的 Items[].TagId
	TagIds []*string `json:"TagIds,omitnil,omitempty" name:"TagIds"`
}

type DeleteTagsRequest struct {
	*tchttp.BaseRequest
	
	// 工作空间ID（必填）
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// 要删除的标签ID列表（必填）；来源：ListTags 返回的 Items[].TagId
	TagIds []*string `json:"TagIds,omitnil,omitempty" name:"TagIds"`
}

func (r *DeleteTagsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteTagsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "WorkspaceId")
	delete(f, "TagIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteTagsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteTagsResponseParams struct {
	// 返回结果
	Data *DeleteTagsRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteTagsResponse struct {
	*tchttp.BaseResponse
	Response *DeleteTagsResponseParams `json:"Response"`
}

func (r *DeleteTagsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteTagsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DeleteTagsRsp struct {
	// 响应消息
	Message *string `json:"Message,omitnil,omitempty" name:"Message"`

	// 物理删除成功的标签ID列表（治理标签转换为自定义标签，不在此列表中）
	TagIds []*string `json:"TagIds,omitnil,omitempty" name:"TagIds"`
}

// Predefined struct for user
type DeleteViewRequestParams struct {
	// 数据目录名
	CatalogName *string `json:"CatalogName,omitnil,omitempty" name:"CatalogName"`

	// 数据库名
	SchemaName *string `json:"SchemaName,omitnil,omitempty" name:"SchemaName"`

	// View名称
	ViewName *string `json:"ViewName,omitnil,omitempty" name:"ViewName"`

	// 调用时所在workspace唯一id
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// 数据源连接ID，可选（融合版新增字段）；分析版 catalog 不支持删除视图，传入非空（或 CatalogSource=CONNECTION）时返回 CATALOG_SOURCE_NOT_SUPPORTED。
	ConnectionId *string `json:"ConnectionId,omitnil,omitempty" name:"ConnectionId"`

	// 数据目录来源，可选（Setats 融合新增字段）；取值参考 CatalogSourceEnum；仅 METALAKE 支持删除视图，其它取值一律返回不支持错误。
	CatalogSource *string `json:"CatalogSource,omitnil,omitempty" name:"CatalogSource"`
}

type DeleteViewRequest struct {
	*tchttp.BaseRequest
	
	// 数据目录名
	CatalogName *string `json:"CatalogName,omitnil,omitempty" name:"CatalogName"`

	// 数据库名
	SchemaName *string `json:"SchemaName,omitnil,omitempty" name:"SchemaName"`

	// View名称
	ViewName *string `json:"ViewName,omitnil,omitempty" name:"ViewName"`

	// 调用时所在workspace唯一id
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// 数据源连接ID，可选（融合版新增字段）；分析版 catalog 不支持删除视图，传入非空（或 CatalogSource=CONNECTION）时返回 CATALOG_SOURCE_NOT_SUPPORTED。
	ConnectionId *string `json:"ConnectionId,omitnil,omitempty" name:"ConnectionId"`

	// 数据目录来源，可选（Setats 融合新增字段）；取值参考 CatalogSourceEnum；仅 METALAKE 支持删除视图，其它取值一律返回不支持错误。
	CatalogSource *string `json:"CatalogSource,omitnil,omitempty" name:"CatalogSource"`
}

func (r *DeleteViewRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteViewRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "CatalogName")
	delete(f, "SchemaName")
	delete(f, "ViewName")
	delete(f, "WorkspaceId")
	delete(f, "ConnectionId")
	delete(f, "CatalogSource")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteViewRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteViewResponseParams struct {
	// 操作结果
	// 注意：此字段可能返回 null，表示取不到有效值。
	Data *DeleteViewRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteViewResponse struct {
	*tchttp.BaseResponse
	Response *DeleteViewResponseParams `json:"Response"`
}

func (r *DeleteViewResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteViewResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DeleteViewRsp struct {
	// 操作结果
	// 注意：此字段可能返回 null，表示取不到有效值。
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`
}

// Predefined struct for user
type DeleteVolumeRequestParams struct {
	// <p>数据目录名称</p>
	CatalogName *string `json:"CatalogName,omitnil,omitempty" name:"CatalogName"`

	// <p>schema名称</p>
	SchemaName *string `json:"SchemaName,omitnil,omitempty" name:"SchemaName"`

	// <p>数据卷名称</p>
	VolumeName *string `json:"VolumeName,omitnil,omitempty" name:"VolumeName"`

	// <p>调用时所在workspace唯一id</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`
}

type DeleteVolumeRequest struct {
	*tchttp.BaseRequest
	
	// <p>数据目录名称</p>
	CatalogName *string `json:"CatalogName,omitnil,omitempty" name:"CatalogName"`

	// <p>schema名称</p>
	SchemaName *string `json:"SchemaName,omitnil,omitempty" name:"SchemaName"`

	// <p>数据卷名称</p>
	VolumeName *string `json:"VolumeName,omitnil,omitempty" name:"VolumeName"`

	// <p>调用时所在workspace唯一id</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`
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
	delete(f, "CatalogName")
	delete(f, "SchemaName")
	delete(f, "VolumeName")
	delete(f, "WorkspaceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteVolumeRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteVolumeResponseParams struct {
	// <p>删除结果</p>
	Data *DeleteVolumeRsp `json:"Data,omitnil,omitempty" name:"Data"`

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

type DeleteVolumeRsp struct {
	// 是否删除成功
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`
}

// Predefined struct for user
type DeleteWorkflowRequestParams struct {
	// <p>工作空间ID，可通过 ListWorkspaces 获取。必填</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>待删除的工作流ID，可通过 ListWorkflows 获取。必填</p>
	WorkflowId *string `json:"WorkflowId,omitnil,omitempty" name:"WorkflowId"`
}

type DeleteWorkflowRequest struct {
	*tchttp.BaseRequest
	
	// <p>工作空间ID，可通过 ListWorkspaces 获取。必填</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>待删除的工作流ID，可通过 ListWorkflows 获取。必填</p>
	WorkflowId *string `json:"WorkflowId,omitnil,omitempty" name:"WorkflowId"`
}

func (r *DeleteWorkflowRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteWorkflowRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "WorkspaceId")
	delete(f, "WorkflowId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteWorkflowRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteWorkflowResponseParams struct {
	// <p>删除工作流响应内容</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Data *DeleteWorkflowRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteWorkflowResponse struct {
	*tchttp.BaseResponse
	Response *DeleteWorkflowResponseParams `json:"Response"`
}

func (r *DeleteWorkflowResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteWorkflowResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DeleteWorkflowRsp struct {
	// 删除状态，true 表示成功
	// 注意：此字段可能返回 null，表示取不到有效值。
	Status *bool `json:"Status,omitnil,omitempty" name:"Status"`
}

// Predefined struct for user
type DeleteWorkspaceRequestParams struct {
	// <p>工作空间ID</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`
}

type DeleteWorkspaceRequest struct {
	*tchttp.BaseRequest
	
	// <p>工作空间ID</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`
}

func (r *DeleteWorkspaceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteWorkspaceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "WorkspaceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteWorkspaceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteWorkspaceResponseParams struct {
	// <p>操作结果</p>
	Data *DeleteWorkspaceRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteWorkspaceResponse struct {
	*tchttp.BaseResponse
	Response *DeleteWorkspaceResponseParams `json:"Response"`
}

func (r *DeleteWorkspaceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteWorkspaceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteWorkspaceRoleRequestParams struct {
	// 工作空间ID
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// 角色ID，可通过 ListWorkspaceRoles 接口获取
	RoleId *string `json:"RoleId,omitnil,omitempty" name:"RoleId"`
}

type DeleteWorkspaceRoleRequest struct {
	*tchttp.BaseRequest
	
	// 工作空间ID
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// 角色ID，可通过 ListWorkspaceRoles 接口获取
	RoleId *string `json:"RoleId,omitnil,omitempty" name:"RoleId"`
}

func (r *DeleteWorkspaceRoleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteWorkspaceRoleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "WorkspaceId")
	delete(f, "RoleId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteWorkspaceRoleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteWorkspaceRoleResponseParams struct {
	// 删除工作空间角色结果
	Data *DeleteWorkspaceRoleResult `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteWorkspaceRoleResponse struct {
	*tchttp.BaseResponse
	Response *DeleteWorkspaceRoleResponseParams `json:"Response"`
}

func (r *DeleteWorkspaceRoleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteWorkspaceRoleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DeleteWorkspaceRoleResult struct {
	// 删除工作空间角色是否成功
	Status *bool `json:"Status,omitnil,omitempty" name:"Status"`
}

type DeleteWorkspaceRsp struct {
	// 操作是否成功
	Status *bool `json:"Status,omitnil,omitempty" name:"Status"`
}

type DependOnBrief struct {
	// 任务ID，可通过 ListWorkflowTasks 获取
	// 注意：此字段可能返回 null，表示取不到有效值。
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 任务名称
	// 注意：此字段可能返回 null，表示取不到有效值。
	TaskName *string `json:"TaskName,omitnil,omitempty" name:"TaskName"`
}

type DictDimensionInfo struct {
	// 关联的标准字典代码ID
	DictCodeId *string `json:"DictCodeId,omitnil,omitempty" name:"DictCodeId"`

	// 字典项列表（key-value映射）
	// 注意：此字段可能返回 null，表示取不到有效值。
	DictItems []*DictItem `json:"DictItems,omitnil,omitempty" name:"DictItems"`
}

type DictItem struct {
	// 字典键
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 字典值
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

type DictItemVO struct {
	// 字典键
	// 注意：此字段可能返回 null，表示取不到有效值。
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 字典值
	// 注意：此字段可能返回 null，表示取不到有效值。
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

type DimensionSourceVO struct {
	// 绑定记录 ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// 来源类型：0-数据表 1-逻辑视图
	// 注意：此字段可能返回 null，表示取不到有效值。
	SourceCategory *int64 `json:"SourceCategory,omitnil,omitempty" name:"SourceCategory"`

	// 来源表信息（SourceCategory=0 时有值），含库名/表名/catalog
	// 注意：此字段可能返回 null，表示取不到有效值。
	Source *SourceVO `json:"Source,omitnil,omitempty" name:"Source"`

	// 逻辑视图 ID（SourceCategory=1 时有值）
	// 注意：此字段可能返回 null，表示取不到有效值。
	LogicalViewId *string `json:"LogicalViewId,omitnil,omitempty" name:"LogicalViewId"`

	// 逻辑视图名称（SourceCategory=1 时有值）
	// 注意：此字段可能返回 null，表示取不到有效值。
	LogicalViewName *string `json:"LogicalViewName,omitnil,omitempty" name:"LogicalViewName"`

	// 该来源下的维度字段名（各来源的列名可以不同）
	// 注意：此字段可能返回 null，表示取不到有效值。
	ColName *string `json:"ColName,omitnil,omitempty" name:"ColName"`

	// 该来源下的字段类型
	// 注意：此字段可能返回 null，表示取不到有效值。
	ColType *string `json:"ColType,omitnil,omitempty" name:"ColType"`

	// 该来源下的字段描述
	// 注意：此字段可能返回 null，表示取不到有效值。
	ColDesc *string `json:"ColDesc,omitnil,omitempty" name:"ColDesc"`

	// 该来源下的虚拟字段表达式；非空即虚拟字段；多来源限定同一目录，数据源/目录来源见顶层 DimensionVO 对应字段
	// 注意：此字段可能返回 null，表示取不到有效值。
	Expression *string `json:"Expression,omitnil,omitempty" name:"Expression"`

	// 该来源下是否分区字段
	// 注意：此字段可能返回 null，表示取不到有效值。
	PartitionCol *bool `json:"PartitionCol,omitnil,omitempty" name:"PartitionCol"`

	// 是否主绑定：字典取值来源、旧协议单值字段（ColName、Source）的取值来源；SourceList 中恰有一条为 true
	// 注意：此字段可能返回 null，表示取不到有效值。
	PrimaryBinding *bool `json:"PrimaryBinding,omitnil,omitempty" name:"PrimaryBinding"`
}

type DimensionTypeParamVO struct {
	// 时间单位: 1-NANOSECOND 2-MICROSECOND 3-MILLISECOND 4-SECOND 5-MINUTE 6-HOUR 7-DAY 8-WEEK 9-MONTH 10-QUARTER 11-YEAR -999-UNKNOW
	// 注意：此字段可能返回 null，表示取不到有效值。
	WindowUnit *int64 `json:"WindowUnit,omitnil,omitempty" name:"WindowUnit"`

	// 时间格式
	// 注意：此字段可能返回 null，表示取不到有效值。
	TimeFormat *string `json:"TimeFormat,omitnil,omitempty" name:"TimeFormat"`

	// 时间精度: 1-YEAR 2-MONTH 3-DAY 4-HOUR 5-MINUTE 6-SECOND 7-MILLISECOND 8-WEEK 9-QUARTER -999-UNKNOW
	// 注意：此字段可能返回 null，表示取不到有效值。
	TimePrecision *int64 `json:"TimePrecision,omitnil,omitempty" name:"TimePrecision"`

	// 字典表ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	DictCodeId *string `json:"DictCodeId,omitnil,omitempty" name:"DictCodeId"`

	// 是否开始时间
	// 注意：此字段可能返回 null，表示取不到有效值。
	IsStart *bool `json:"IsStart,omitnil,omitempty" name:"IsStart"`

	// 是否结束时间
	// 注意：此字段可能返回 null，表示取不到有效值。
	IsEnd *bool `json:"IsEnd,omitnil,omitempty" name:"IsEnd"`

	// 字典项列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	DictItems []*DictItemVO `json:"DictItems,omitnil,omitempty" name:"DictItems"`
}

// Predefined struct for user
type DisableSemanticModelRequestParams struct {
	// <p>YAML</p>
	YamlContent *string `json:"YamlContent,omitnil,omitempty" name:"YamlContent"`

	// <p>工作空间ID</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`
}

type DisableSemanticModelRequest struct {
	*tchttp.BaseRequest
	
	// <p>YAML</p>
	YamlContent *string `json:"YamlContent,omitnil,omitempty" name:"YamlContent"`

	// <p>工作空间ID</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`
}

func (r *DisableSemanticModelRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DisableSemanticModelRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "YamlContent")
	delete(f, "WorkspaceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DisableSemanticModelRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DisableSemanticModelResponseParams struct {
	// <p>返回结果</p>
	Data *YamlOpRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DisableSemanticModelResponse struct {
	*tchttp.BaseResponse
	Response *DisableSemanticModelResponseParams `json:"Response"`
}

func (r *DisableSemanticModelResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DisableSemanticModelResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type EdgeRelationVO struct {
	// 来源字段名
	// 注意：此字段可能返回 null，表示取不到有效值。
	SourceNodeColName *string `json:"SourceNodeColName,omitnil,omitempty" name:"SourceNodeColName"`

	// 目标字段名
	// 注意：此字段可能返回 null，表示取不到有效值。
	TargetNodeColName *string `json:"TargetNodeColName,omitnil,omitempty" name:"TargetNodeColName"`

	// 关系类型
	// 注意：此字段可能返回 null，表示取不到有效值。
	RelationType *string `json:"RelationType,omitnil,omitempty" name:"RelationType"`
}

type EdgeVO struct {
	// 连接ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	EdgeId *string `json:"EdgeId,omitnil,omitempty" name:"EdgeId"`

	// 来源节点ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	SourceNodeId *string `json:"SourceNodeId,omitnil,omitempty" name:"SourceNodeId"`

	// 来源handle
	// 注意：此字段可能返回 null，表示取不到有效值。
	SourceHandle *string `json:"SourceHandle,omitnil,omitempty" name:"SourceHandle"`

	// 目标节点ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	TargetNodeId *string `json:"TargetNodeId,omitnil,omitempty" name:"TargetNodeId"`

	// 目标handle
	// 注意：此字段可能返回 null，表示取不到有效值。
	TargetHandle *string `json:"TargetHandle,omitnil,omitempty" name:"TargetHandle"`

	// 关系列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	EdgeRelationList []*EdgeRelationVO `json:"EdgeRelationList,omitnil,omitempty" name:"EdgeRelationList"`

	// 连接类型
	// 注意：此字段可能返回 null，表示取不到有效值。
	EdgeType *string `json:"EdgeType,omitnil,omitempty" name:"EdgeType"`

	// join别名（YAML模型中joins[].name物化到edge的值；本体关系join_ref.name按此引用。非YAML创建或未命名时为空串）
	// 注意：此字段可能返回 null，表示取不到有效值。
	JoinName *string `json:"JoinName,omitnil,omitempty" name:"JoinName"`

	// join描述（YAML模型中joins[].description物化到edge的值，可为空串）
	// 注意：此字段可能返回 null，表示取不到有效值。
	JoinDescription *string `json:"JoinDescription,omitnil,omitempty" name:"JoinDescription"`
}

// Predefined struct for user
type EnableSemanticModelRequestParams struct {
	// <p>YAML</p>
	YamlContent *string `json:"YamlContent,omitnil,omitempty" name:"YamlContent"`

	// <p>工作空间ID</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`
}

type EnableSemanticModelRequest struct {
	*tchttp.BaseRequest
	
	// <p>YAML</p>
	YamlContent *string `json:"YamlContent,omitnil,omitempty" name:"YamlContent"`

	// <p>工作空间ID</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`
}

func (r *EnableSemanticModelRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *EnableSemanticModelRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "YamlContent")
	delete(f, "WorkspaceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "EnableSemanticModelRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type EnableSemanticModelResponseParams struct {
	// <p>返回结果</p>
	Data *YamlOpRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type EnableSemanticModelResponse struct {
	*tchttp.BaseResponse
	Response *EnableSemanticModelResponseParams `json:"Response"`
}

func (r *EnableSemanticModelResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *EnableSemanticModelResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type EntityTypeMeta struct {
	// 实体类型，参考 ListEntityTypeMetas 返回值为准
	EntityType *string `json:"EntityType,omitnil,omitempty" name:"EntityType"`

	// 显示名称
	DisplayName *string `json:"DisplayName,omitnil,omitempty" name:"DisplayName"`
}

type ExperimentTag struct {
	// 标签键（调用方自定义，系统保留 key 会被忽略）
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 标签值（调用方自定义）
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

// Predefined struct for user
type ExportSemanticModelRequestParams struct {
	// <p>工作空间ID</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>语义模型 ID，可通过 ListSemanticModels 接口获取</p>
	SemanticModelId *string `json:"SemanticModelId,omitnil,omitempty" name:"SemanticModelId"`

	// <p>指标 ID，可通过 ListMetrics 接口获取</p>
	MetricId *string `json:"MetricId,omitnil,omitempty" name:"MetricId"`

	// <p>维度 ID，可通过 ListDimensions 接口获取</p>
	DimensionId *string `json:"DimensionId,omitnil,omitempty" name:"DimensionId"`

	// <p>语义模型名称</p>
	SemanticModelName *string `json:"SemanticModelName,omitnil,omitempty" name:"SemanticModelName"`

	// <p>指标名称</p>
	MetricName *string `json:"MetricName,omitnil,omitempty" name:"MetricName"`

	// <p>维度名称</p>
	DimensionName *string `json:"DimensionName,omitnil,omitempty" name:"DimensionName"`

	// <p>实体 ID，可通过 wedata 云 API 的 ListEntities 接口获取，也可改传 EntityName（实体英文名称）</p>
	EntityId *string `json:"EntityId,omitnil,omitempty" name:"EntityId"`

	// <p>实体名称</p>
	EntityName *string `json:"EntityName,omitnil,omitempty" name:"EntityName"`
}

type ExportSemanticModelRequest struct {
	*tchttp.BaseRequest
	
	// <p>工作空间ID</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>语义模型 ID，可通过 ListSemanticModels 接口获取</p>
	SemanticModelId *string `json:"SemanticModelId,omitnil,omitempty" name:"SemanticModelId"`

	// <p>指标 ID，可通过 ListMetrics 接口获取</p>
	MetricId *string `json:"MetricId,omitnil,omitempty" name:"MetricId"`

	// <p>维度 ID，可通过 ListDimensions 接口获取</p>
	DimensionId *string `json:"DimensionId,omitnil,omitempty" name:"DimensionId"`

	// <p>语义模型名称</p>
	SemanticModelName *string `json:"SemanticModelName,omitnil,omitempty" name:"SemanticModelName"`

	// <p>指标名称</p>
	MetricName *string `json:"MetricName,omitnil,omitempty" name:"MetricName"`

	// <p>维度名称</p>
	DimensionName *string `json:"DimensionName,omitnil,omitempty" name:"DimensionName"`

	// <p>实体 ID，可通过 wedata 云 API 的 ListEntities 接口获取，也可改传 EntityName（实体英文名称）</p>
	EntityId *string `json:"EntityId,omitnil,omitempty" name:"EntityId"`

	// <p>实体名称</p>
	EntityName *string `json:"EntityName,omitnil,omitempty" name:"EntityName"`
}

func (r *ExportSemanticModelRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ExportSemanticModelRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "WorkspaceId")
	delete(f, "SemanticModelId")
	delete(f, "MetricId")
	delete(f, "DimensionId")
	delete(f, "SemanticModelName")
	delete(f, "MetricName")
	delete(f, "DimensionName")
	delete(f, "EntityId")
	delete(f, "EntityName")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ExportSemanticModelRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ExportSemanticModelResponseParams struct {
	// <p>返回结果</p>
	Data *ExportYamlRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ExportSemanticModelResponse struct {
	*tchttp.BaseResponse
	Response *ExportSemanticModelResponseParams `json:"Response"`
}

func (r *ExportSemanticModelResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ExportSemanticModelResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ExportYamlRsp struct {
	// <p>YAML</p>
	YamlContent *string `json:"YamlContent,omitnil,omitempty" name:"YamlContent"`

	// <p>类型</p>
	AssetType *string `json:"AssetType,omitnil,omitempty" name:"AssetType"`

	// <p>名称</p>
	AssetName *string `json:"AssetName,omitnil,omitempty" name:"AssetName"`
}

type ExpressionVO struct {
	// 字段名
	// 注意：此字段可能返回 null，表示取不到有效值。
	ColName *string `json:"ColName,omitnil,omitempty" name:"ColName"`

	// 字段类型
	// 注意：此字段可能返回 null，表示取不到有效值。
	ColType *string `json:"ColType,omitnil,omitempty" name:"ColType"`

	// 表达式
	// 注意：此字段可能返回 null，表示取不到有效值。
	Expression *string `json:"Expression,omitnil,omitempty" name:"Expression"`
}

type FeatureLookup struct {
	// 特征表全名（必填，三段式：catalog.schema.table_name），可通过 ListCatalogs、ListSchemas、ListTables 接口获取
	TableName *string `json:"TableName,omitnil,omitempty" name:"TableName"`

	// 关联键（必填），列名可通过 GetTable 接口获取（返回 Table.Columns[].Name）；事实表中用于 join 特征表 primary key 的列名；事实表与特征表 PK 列名一致时填一个，不一致时数量需与特征表 PK 一致
	LookupKey []*string `json:"LookupKey,omitnil,omitempty" name:"LookupKey"`

	// 时间戳关联键（可选，TimeSeries 特征表 / point-in-time join 时必填），列名可通过 GetTable 接口获取（返回 Table.Columns[].Name）；时序预测场景下若不指定，运行时默认使用事实表的 TimestampColumn
	TimestampLookupKey *string `json:"TimestampLookupKey,omitnil,omitempty" name:"TimestampLookupKey"`

	// 特征列名列表，列名可通过 GetTable 接口获取（返回 Table.Columns[].Name）
	FeatureNames []*string `json:"FeatureNames,omitnil,omitempty" name:"FeatureNames"`
}

type FeatureTable struct {
	// 表名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 全称
	FullName *string `json:"FullName,omitnil,omitempty" name:"FullName"`

	// 资产描述
	// 注意：此字段可能返回 null，表示取不到有效值。
	Comment *string `json:"Comment,omitnil,omitempty" name:"Comment"`

	// 数据库名称
	// 注意：此字段可能返回 null，表示取不到有效值。
	DatabaseName *string `json:"DatabaseName,omitnil,omitempty" name:"DatabaseName"`

	// 修改时间，iso8601格式
	// 注意：此字段可能返回 null，表示取不到有效值。
	ModifiedTime *string `json:"ModifiedTime,omitnil,omitempty" name:"ModifiedTime"`

	// 创建时间，iso8601格式
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 标签
	// 注意：此字段可能返回 null，表示取不到有效值。
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// 责任人
	// 注意：此字段可能返回 null，表示取不到有效值。
	Owner *Owner `json:"Owner,omitnil,omitempty" name:"Owner"`

	// 工作空间ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// 资产ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	AssetGuid *string `json:"AssetGuid,omitnil,omitempty" name:"AssetGuid"`
}

type FeatureTableDetail struct {
	// <p>特征表主键字段列表</p>
	PrimaryKeys []*string `json:"PrimaryKeys,omitnil,omitempty" name:"PrimaryKeys"`

	// <p>特征表时间戳字段名称</p>
	TimestampField *string `json:"TimestampField,omitnil,omitempty" name:"TimestampField"`

	// <p>在线特征表对应的来源表名称（离线表）</p>
	SourceTableName *string `json:"SourceTableName,omitnil,omitempty" name:"SourceTableName"`

	// <p>在线特征表关联的工作流ID</p>
	WorkflowId *string `json:"WorkflowId,omitnil,omitempty" name:"WorkflowId"`

	// <p>离线特征表对应生成的在线特征表名称</p>
	OnlineTableName *string `json:"OnlineTableName,omitnil,omitempty" name:"OnlineTableName"`

	// <p>离线特征表对应生成的在线特征表类型，取值：TENCENT_POSTGRESQL | REDIS），缺省 TENCENT_POSTGRESQL</p>
	OnlineTableType *string `json:"OnlineTableType,omitnil,omitempty" name:"OnlineTableType"`

	// <p>离线特征表对应生成的在线特征表ConnectionId</p>
	ConnectionId *string `json:"ConnectionId,omitnil,omitempty" name:"ConnectionId"`
}

type FetchOption struct {
	// <p>是否在响应中返回权限列表，默认false</p>
	FetchPermissions *bool `json:"FetchPermissions,omitnil,omitempty" name:"FetchPermissions"`

	// <p>是否获取特征表详情，当AssetType为TABLE时有效</p>
	FetchFeatureTableDetail *bool `json:"FetchFeatureTableDetail,omitnil,omitempty" name:"FetchFeatureTableDetail"`

	// <p>按权限过滤，传入权限列表，仅返回当前用户拥有指定权限的实体。例如传入[&quot;SELECT_TABLE&quot;]则仅返回当前用户有SELECT_TABLE权限的实体。只对list接口生效，为空时不进行权限过滤</p>
	FilterPermissions []*string `json:"FilterPermissions,omitnil,omitempty" name:"FilterPermissions"`

	// <p>是否在响应中返回负责人信息。不传或为true时返回负责人信息（默认返回），显式传false时不返回</p>
	FetchOwners *bool `json:"FetchOwners,omitnil,omitempty" name:"FetchOwners"`

	// <p>是否将用户Uin转换为用户名(userName)。影响范围：Audit中的CreatorName/LastModifierName、MetaOwner中的OwnerName。不传或为true时执行转换（默认转换），显式传false时不转换</p>
	FetchUserInfo *bool `json:"FetchUserInfo,omitnil,omitempty" name:"FetchUserInfo"`

	// <p>是否返回字段脱敏策略信息，默认不返回，传true则会查询表字段对应的字段脱敏策略信息</p>
	FetchMask *bool `json:"FetchMask,omitnil,omitempty" name:"FetchMask"`

	// <p>是否返回标签信息，默认不返回。传true时，GetTable/ListTables/GetCatalog/ListCatalogs/GetSchema/ListSchemas/GetView/ListViews/GetFunction/ListFunctions/GetVolume/ListVolumes/GetModel/ListModels等接口会在对应实体中返回标签（Tags）字段</p>
	FetchTags *bool `json:"FetchTags,omitnil,omitempty" name:"FetchTags"`

	// <p>是否返回字段关联的字典维度信息，默认不传，不返回</p>
	FetchDimensions *bool `json:"FetchDimensions,omitnil,omitempty" name:"FetchDimensions"`

	// <p>是否获取tclake表的snapshots文件信息（文件大小、文件数量、最后修改时间）<br>各接口默认行为不同：</p><ul><li>GetTable：不传或未设置时默认获取（true），显式传 false 时跳过</li><li>GetTables：不传或未设置时默认不获取（false），显式传 true 时获取；获取会显著增加接口耗时</li></ul>
	FetchTableFilesInfo *bool `json:"FetchTableFilesInfo,omitnil,omitempty" name:"FetchTableFilesInfo"`
}

type FieldInfo struct {
	// <p>字段名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>字段描述</p>
	Comment *string `json:"Comment,omitnil,omitempty" name:"Comment"`

	// <p>字段类型</p>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>语言类型</p>
	Lang *string `json:"Lang,omitnil,omitempty" name:"Lang"`

	// <p>字段内容或代码片段</p>
	Content *string `json:"Content,omitnil,omitempty" name:"Content"`

	// <p>字段采样值</p>
	SampleValues []*string `json:"SampleValues,omitnil,omitempty" name:"SampleValues"`
}

type FieldTagInfo struct {
	// 字段名称（必填）；清除标记场景（LabelId=-1）下为待清除字段名
	FieldName *string `json:"FieldName,omitnil,omitempty" name:"FieldName"`

	// <p>标签ID</p><p>特殊值：-1 表示「清除标记」，仅在 BatchAttachAssetTag 接口中生效：服务端会清除该 FieldName 下所有已有字段标签。使用 -1 时 FieldName 必填，其余字段可留空。</p>
	LabelId *string `json:"LabelId,omitnil,omitempty" name:"LabelId"`

	// 标签名称（可选）
	LabelName *string `json:"LabelName,omitnil,omitempty" name:"LabelName"`

	// <p>标签类型</p><p>枚举值：</p><ul><li>1：GOVERNANCE_LABEL：治理标签</li><li>2：CUSTOM_LABEL：自定义标签</li><li>3：PROPERTY_LABEL：属性标签</li><li>4：DESENSITIZATION_LABEL：脱敏标签</li></ul><p>字段打标规则：非脱敏标签（1/2/3）时 LabelValue 必填；脱敏标签（4）时 LabelValue 可为空</p>
	LabelType *int64 `json:"LabelType,omitnil,omitempty" name:"LabelType"`

	// 字段类型（可选），如 string、int、bigint 等
	FieldType *string `json:"FieldType,omitnil,omitempty" name:"FieldType"`

	// 标签值ID（可选）；非脱敏标签（LabelType!=4）建议填充；属性标签（LabelType=3）可为0；脱敏标签（LabelType=4）及清除标记（LabelId=-1）场景可留空
	LabelValueId *string `json:"LabelValueId,omitnil,omitempty" name:"LabelValueId"`

	// 标签值；非脱敏标签（LabelType!=4）必填，例如治理/自定义/属性标签均需携带业务语义值；脱敏标签（LabelType=4）及清除标记（LabelId=-1）场景可为空
	LabelValue *string `json:"LabelValue,omitnil,omitempty" name:"LabelValue"`
}

type FileArrivalConfig struct {
	// <p>运行命中的文件所在COS桶名</p><p>举例：dlc-sh-store-139153****</p><p>入参不填，如果填写则忽略；</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CosBucket *string `json:"CosBucket,omitnil,omitempty" name:"CosBucket"`

	// <p>运行命中的文件所在COS地域</p><p>举例：ap-shanghai</p><p>入参不填，如果填写则忽略；</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CosRegion *string `json:"CosRegion,omitnil,omitempty" name:"CosRegion"`

	// <p>文件存储路径</p><p>举例：cosn://dlc-sh-store-139153****/test/</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	FileStoragePath *string `json:"FileStoragePath,omitnil,omitempty" name:"FileStoragePath"`

	// <p>文件名匹配规则</p><p>举例：</p><ul><li>空: 当前监听范围内的全部文件</li><li><code>*.csv: 任意以 .csv 结尾的文件名</code></li><li><code>orders_*.csv: orders_ 开头且以 .csv 结尾的文件名</code></li><li>orders.csv: 精确匹配 orders.csv</li></ul>
	// 注意：此字段可能返回 null，表示取不到有效值。
	FileNamePattern *string `json:"FileNamePattern,omitnil,omitempty" name:"FileNamePattern"`

	// <p>是否包含子目录</p><p>默认值：false</p><p>是否递归匹配子目录，默认 false</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Recursive *bool `json:"Recursive,omitnil,omitempty" name:"Recursive"`

	// <p>最小触发间隔时间</p><p>参数格式：数字</p><p>默认值：300</p><p>单位：秒；默认 300秒（5 分钟）；60-86400 秒（1–1440 分钟）；两次触发之间的最小间隔。期间内到达的文件，需等待该时间结束后才会触发运行。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	MinTriggerIntervalTime *string `json:"MinTriggerIntervalTime,omitnil,omitempty" name:"MinTriggerIntervalTime"`

	// <p>批次等待时间</p><p>参数格式：数字</p><p>默认值：120</p><p>单位：秒；默认 120秒（2 分钟）；60-3600 秒（1–60 分钟）；文件到达后等待该时长才触发运行。若等待期间再次有新文件到达，则重新开始计时。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BatchWaitTime *string `json:"BatchWaitTime,omitnil,omitempty" name:"BatchWaitTime"`
}

type FileConfig struct {
	// <p>高级运行参数，变量替换用，map-json String,String</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Params *string `json:"Params,omitnil,omitempty" name:"Params"`

	// <p>执行资源 ID。来源：ListComputeResources 接口返回的 ResourceId</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>默认 catalog</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DefaultCatalog *string `json:"DefaultCatalog,omitnil,omitempty" name:"DefaultCatalog"`

	// <p>默认 schema</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DefaultSchema *string `json:"DefaultSchema,omitnil,omitempty" name:"DefaultSchema"`

	// <p>高级配置，JSON 字符串</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AdvanceConfig *string `json:"AdvanceConfig,omitnil,omitempty" name:"AdvanceConfig"`

	// <p>扩展参数，JSON 字符串</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ExtraParams *string `json:"ExtraParams,omitnil,omitempty" name:"ExtraParams"`

	// <p>Notebook 交互控件定义，JSON 字符串</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Widgets *string `json:"Widgets,omitnil,omitempty" name:"Widgets"`

	// <p>各单元格输出配置。仅 Get 出参返回，入参忽略</p>
	OutputConf []*FileOutputConf `json:"OutputConf,omitnil,omitempty" name:"OutputConf"`

	// <p>SQL脚本语法标记</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SqlSyntax *string `json:"SqlSyntax,omitnil,omitempty" name:"SqlSyntax"`

	// <p>平台集群id</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`

	// <p>默认 Catalog 的来源类型，用于区分默认 Catalog 属于哪一套 Catalog 体系，可选。长度上限 32。取值：METALAKE - TC Catalog（元数据湖 Catalog）；SETATS - Setats Catalog。空值/非法值时后端读取兜底为 METALAKE。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DefaultCatalogSource *string `json:"DefaultCatalogSource,omitnil,omitempty" name:"DefaultCatalogSource"`
}

type FileInfo struct {
	// <p>主账号 AppId</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AppId *string `json:"AppId,omitnil,omitempty" name:"AppId"`

	// <p>工作空间 ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>文件 ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	FileId *string `json:"FileId,omitnil,omitempty" name:"FileId"`

	// <p>文件名，含后缀</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	FileName *string `json:"FileName,omitnil,omitempty" name:"FileName"`

	// <p>文件类型。取值：FILE（普通文件/脚本）、NOTEBOOK_FILE（Notebook）、SQL_FILE（SQL文件）。对应 common/domain/entity.proto EntityType</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	FileType *string `json:"FileType,omitnil,omitempty" name:"FileType"`

	// <p>文件在工作空间中的完整路径，以 / 开头，如 /etl/daily/demo.ipynb</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`

	// <p>文件运行配置</p>
	FileConfig *FileConfig `json:"FileConfig,omitnil,omitempty" name:"FileConfig"`

	// <p>绑定的 BundleId</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BundleId *string `json:"BundleId,omitnil,omitempty" name:"BundleId"`

	// <p>绑定的 BundleInfo，JSON 字符串</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BundleInfo *string `json:"BundleInfo,omitnil,omitempty" name:"BundleInfo"`

	// <p>文件状态。active=正常，deleted=已删除</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>文件负责人用户名</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	OwnerUserName *string `json:"OwnerUserName,omitnil,omitempty" name:"OwnerUserName"`

	// <p>创建人子账号 Uin</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreateUserUin *string `json:"CreateUserUin,omitnil,omitempty" name:"CreateUserUin"`

	// <p>最近更新人子账号 Uin</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	UpdateUserUin *string `json:"UpdateUserUin,omitnil,omitempty" name:"UpdateUserUin"`

	// <p>创建时间，毫秒级时间戳</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>最近更新时间，毫秒级时间戳</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// <p>文件存储信息。仅当请求 IncludeContent=true 时返回内容</p>
	Storage *FileStorage `json:"Storage,omitnil,omitempty" name:"Storage"`

	// <p>当前调用方对该文件的权限点列表</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Permissions *string `json:"Permissions,omitnil,omitempty" name:"Permissions"`

	// <p>是否已发布</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ReleaseStatus *bool `json:"ReleaseStatus,omitnil,omitempty" name:"ReleaseStatus"`

	// <p>资源模式。1=分布式，2=单节点</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ResourceMode *int64 `json:"ResourceMode,omitnil,omitempty" name:"ResourceMode"`

	// <p>ZIP 异步创建时透传 Workspace 作业信息；普通同步创建或其他复用该返回结构的接口不设置该字段</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AsyncOperation *AsyncOperation `json:"AsyncOperation,omitnil,omitempty" name:"AsyncOperation"`

	// <p>脚本版本ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	VersionId *string `json:"VersionId,omitnil,omitempty" name:"VersionId"`
}

type FileMeta struct {
	// <p>文件id</p>
	FileId *string `json:"FileId,omitnil,omitempty" name:"FileId"`

	// <p>文件/文件夹名称</p>
	FileName *string `json:"FileName,omitnil,omitempty" name:"FileName"`

	// <p>文件类型</p>
	FileType *string `json:"FileType,omitnil,omitempty" name:"FileType"`

	// <p>创建时间，毫秒秒级时间戳</p><p>参数格式：时间戳</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>更新时间</p><p>参数格式：时间戳字符串</p>
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// <p>acl权限类型</p>
	AllowActions []*string `json:"AllowActions,omitnil,omitempty" name:"AllowActions"`

	// <p>是否收藏</p>
	IsFavorite *bool `json:"IsFavorite,omitnil,omitempty" name:"IsFavorite"`

	// <p>文件path</p>
	PathName *string `json:"PathName,omitnil,omitempty" name:"PathName"`

	// <p>是否系统创建</p>
	IsSystemGenerated *bool `json:"IsSystemGenerated,omitnil,omitempty" name:"IsSystemGenerated"`
}

type FileNode struct {
	// <p>当前节点</p>
	Node *FileMeta `json:"Node,omitnil,omitempty" name:"Node"`

	// <p>父节点</p>
	Parent *FileMeta `json:"Parent,omitnil,omitempty" name:"Parent"`

	// <p>创建人</p>
	Creator *UserInfo `json:"Creator,omitnil,omitempty" name:"Creator"`

	// <p>拥有者</p>
	Owner *UserInfo `json:"Owner,omitnil,omitempty" name:"Owner"`

	// <p>节点类型</p>
	NodeType *string `json:"NodeType,omitnil,omitempty" name:"NodeType"`

	// <p>原始路径</p>
	OriginPath *string `json:"OriginPath,omitnil,omitempty" name:"OriginPath"`

	// <p>回收时间</p>
	DeleteTime *string `json:"DeleteTime,omitnil,omitempty" name:"DeleteTime"`

	// <p>文件git配置</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	GitConfig *GitRepoConfig `json:"GitConfig,omitnil,omitempty" name:"GitConfig"`
}

type FileOutputConf struct {
	// 单元格 ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	CellId *string `json:"CellId,omitnil,omitempty" name:"CellId"`

	// Dashboard 图表配置，JSON 字符串
	// 注意：此字段可能返回 null，表示取不到有效值。
	DashboardConf *string `json:"DashboardConf,omitnil,omitempty" name:"DashboardConf"`

	// 执行结果文件的预签名下载链接
	// 注意：此字段可能返回 null，表示取不到有效值。
	OutputPath *string `json:"OutputPath,omitnil,omitempty" name:"OutputPath"`
}

type FileStorage struct {
	// 存储类型
	StorageType *int64 `json:"StorageType,omitnil,omitempty" name:"StorageType"`

	// 存储路径
	StoragePath *string `json:"StoragePath,omitnil,omitempty" name:"StoragePath"`

	// 文件内容
	Content *string `json:"Content,omitnil,omitempty" name:"Content"`
}

type FolderLocator struct {
	// <p>节点id</p>
	FolderId *string `json:"FolderId,omitnil,omitempty" name:"FolderId"`

	// <p>节点path</p>
	PathName *string `json:"PathName,omitnil,omitempty" name:"PathName"`
}

type Fragment struct {
	// 字段名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 字段类型
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 表字段描述
	Comment *string `json:"Comment,omitnil,omitempty" name:"Comment"`

	// 片段内容
	Content *string `json:"Content,omitnil,omitempty" name:"Content"`

	// 片段语言
	Lang *string `json:"Lang,omitnil,omitempty" name:"Lang"`
}

type FunctionInfo struct {
	// <p>函数名</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 函数类型，取值如JAVA、SCALA、PYTHON、SQL等
	FunctionType *string `json:"FunctionType,omitnil,omitempty" name:"FunctionType"`

	// 引擎类型，取值如SPARK、HIVE、PRESTO等
	EngineType *string `json:"EngineType,omitnil,omitempty" name:"EngineType"`

	// <p>类名</p>
	ClassName *string `json:"ClassName,omitnil,omitempty" name:"ClassName"`

	// <p>函数依赖的资源</p>
	Resources []*FunctionResource `json:"Resources,omitnil,omitempty" name:"Resources"`

	// <p>描述</p>
	Comment *string `json:"Comment,omitnil,omitempty" name:"Comment"`

	// <p>属性</p>
	Properties []*KVPair `json:"Properties,omitnil,omitempty" name:"Properties"`

	// <p>审计信息</p>
	Audit *Audit `json:"Audit,omitnil,omitempty" name:"Audit"`

	// <p>owner信息</p>
	MetaOwner *MetaOwner `json:"MetaOwner,omitnil,omitempty" name:"MetaOwner"`

	// <p>资产全局唯一ID</p>
	AssetGuid *string `json:"AssetGuid,omitnil,omitempty" name:"AssetGuid"`

	// <p>当前用户对该实体的权限信息</p>
	PermissionDetail *PermissionDetail `json:"PermissionDetail,omitnil,omitempty" name:"PermissionDetail"`

	// <p>标签信息列表。注意：仅当请求中 FetchTags=true 时返回，默认不返回</p>
	Tags []*CommonTagInfo `json:"Tags,omitnil,omitempty" name:"Tags"`
}

type FunctionResource struct {
	// 资源类型，取值如file(文件)、jar(jar包)、archive(归档文件)等
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// 资源路径
	Uri *string `json:"Uri,omitnil,omitempty" name:"Uri"`
}

// Predefined struct for user
type GetAnalysisSpaceRequestParams struct {
	// <p>分析空间唯一标识。可通过 CreateAnalysisSpace 的返回值、ListAnalysisSpaces 列表项或 GetAnalysisSpace 返回值获取。</p>
	AnalysisSpaceId *string `json:"AnalysisSpaceId,omitnil,omitempty" name:"AnalysisSpaceId"`

	// <p>工作空间 ID。可从当前 DataBuddy 工作空间上下文获取。</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`
}

type GetAnalysisSpaceRequest struct {
	*tchttp.BaseRequest
	
	// <p>分析空间唯一标识。可通过 CreateAnalysisSpace 的返回值、ListAnalysisSpaces 列表项或 GetAnalysisSpace 返回值获取。</p>
	AnalysisSpaceId *string `json:"AnalysisSpaceId,omitnil,omitempty" name:"AnalysisSpaceId"`

	// <p>工作空间 ID。可从当前 DataBuddy 工作空间上下文获取。</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`
}

func (r *GetAnalysisSpaceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetAnalysisSpaceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "AnalysisSpaceId")
	delete(f, "WorkspaceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetAnalysisSpaceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetAnalysisSpaceResponseParams struct {
	// <p>返回结果</p>
	Data *GetAnalysisSpaceRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetAnalysisSpaceResponse struct {
	*tchttp.BaseResponse
	Response *GetAnalysisSpaceResponseParams `json:"Response"`
}

func (r *GetAnalysisSpaceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetAnalysisSpaceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GetAnalysisSpaceRsp struct {
	// <p>分析空间唯一标识。由 CreateAnalysisSpace 创建成功后返回；也可从 ListAnalysisSpaces 列表项或 GetAnalysisSpace 返回值获取。</p>
	AnalysisSpaceId *string `json:"AnalysisSpaceId,omitnil,omitempty" name:"AnalysisSpaceId"`

	// <p>分析空间名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>分析空间描述（可能为空串）</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>创建人 UIN</p>
	CreateUserUin *string `json:"CreateUserUin,omitnil,omitempty" name:"CreateUserUin"`

	// <p>创建时间，毫秒级 Unix 时间戳（如 1784616382163）</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>最近修改人 UIN</p>
	UpdateUserUin *string `json:"UpdateUserUin,omitnil,omitempty" name:"UpdateUserUin"`

	// <p>最近修改时间，毫秒级 Unix 时间戳（如 1784616382163）</p>
	ModifyTime *string `json:"ModifyTime,omitnil,omitempty" name:"ModifyTime"`

	// <p>示例问题列表（无示例问题时为空数组 []）</p>
	ExampleQuestions []*string `json:"ExampleQuestions,omitnil,omitempty" name:"ExampleQuestions"`

	// <p>当前用户对该分析空间的权限信息（仅供 UI 展示，非鉴权依据）。权限服务异常时为 null，前端应按最小权限兜底</p>
	PermissionInfo *AnalysisSpacePermissionInfo `json:"PermissionInfo,omitnil,omitempty" name:"PermissionInfo"`

	// <p>绑定的私有知识库 ID（只要分析空间存在，此字段一定非空）</p>
	KbId *string `json:"KbId,omitnil,omitempty" name:"KbId"`

	// <p>分析空间类型，枚举值：1=普通空间（默认），2=临时分析空间（DataBuddy 一次性会话等临时场景）</p>
	SpaceType *int64 `json:"SpaceType,omitnil,omitempty" name:"SpaceType"`

	// <p>计算资源id</p>
	ComputeResourceId *string `json:"ComputeResourceId,omitnil,omitempty" name:"ComputeResourceId"`

	// <p>计算资源id类型（SPARK/DORIS）</p>
	ClusterType *string `json:"ClusterType,omitnil,omitempty" name:"ClusterType"`

	// <p>嵌出页首页图片 URL（华莱士嵌出界面优化需求）；空串表示未设置。DB 直读，展示在嵌出页首页中部品牌图区。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	HomepageImage *string `json:"HomepageImage,omitnil,omitempty" name:"HomepageImage"`

	// <p>嵌出页首页欢迎语（华莱士嵌出界面优化需求）；空串表示未设置（首页不展示）。DB 直读，展示在嵌出页首页顶部标题下方；建议 ≤ 30 字。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	WelcomeMessage *string `json:"WelcomeMessage,omitnil,omitempty" name:"WelcomeMessage"`

	// <p>sql是否展示（1-展示，0-不展示），默认1</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ShowSql *int64 `json:"ShowSql,omitnil,omitempty" name:"ShowSql"`

	// <p>负责人名称</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	OwnerName *string `json:"OwnerName,omitnil,omitempty" name:"OwnerName"`

	// <p>用户头像</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Avatar *string `json:"Avatar,omitnil,omitempty" name:"Avatar"`

	// 健康度汇总（2026-11）；HealthStatus=UNCHECKED 表示从未成功检查过或结果已过期。
	Health *AnalysisAgentHealth `json:"Health,omitnil,omitempty" name:"Health"`

	// <p>数据资产准备状态：READY（就绪）/ PREPARING（准备中，不能对话、不能再次编辑资源）/ FAILED（准备失败，资源已回滚到提交前）</p>
	PrepareStatus *string `json:"PrepareStatus,omitnil,omitempty" name:"PrepareStatus"`

	// <p>最近一次准备失败的原因，仅 FAILED 时有值</p>
	PrepareError *string `json:"PrepareError,omitnil,omitempty" name:"PrepareError"`

	// <p>分析报告偏好：TRACEABLE=分析溯源，PRESENTATION=汇报与分享。</p>
	ReportStyle *string `json:"ReportStyle,omitnil,omitempty" name:"ReportStyle"`
}

// Predefined struct for user
type GetAssetTagsRequestParams struct {
	// <p>工作空间ID（必填）</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>批量查询项列表（必填），每项指定资产类型和资产ID</p>
	QueryItems []*AssetItem `json:"QueryItems,omitnil,omitempty" name:"QueryItems"`
}

type GetAssetTagsRequest struct {
	*tchttp.BaseRequest
	
	// <p>工作空间ID（必填）</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>批量查询项列表（必填），每项指定资产类型和资产ID</p>
	QueryItems []*AssetItem `json:"QueryItems,omitnil,omitempty" name:"QueryItems"`
}

func (r *GetAssetTagsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetAssetTagsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "WorkspaceId")
	delete(f, "QueryItems")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetAssetTagsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetAssetTagsResponseParams struct {
	// <p>返回结果</p>
	Data *GetAssetTagsRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetAssetTagsResponse struct {
	*tchttp.BaseResponse
	Response *GetAssetTagsResponseParams `json:"Response"`
}

func (r *GetAssetTagsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetAssetTagsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GetAssetTagsRsp struct {
	// 资产标签查询结果列表
	Items []*AssetTagsResult `json:"Items,omitnil,omitempty" name:"Items"`

	// 总数
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`
}

// Predefined struct for user
type GetCatalogRequestParams struct {
	// <p>数据目录名</p>
	CatalogName *string `json:"CatalogName,omitnil,omitempty" name:"CatalogName"`

	// <p>调用时所在workspace唯一id</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>数据目录id，通过ListCatalogs接口获取</p>
	CatalogId *string `json:"CatalogId,omitnil,omitempty" name:"CatalogId"`

	// <p>数据获取选项，可选，控制是否返回权限信息及按权限过滤</p>
	FetchOption *FetchOption `json:"FetchOption,omitnil,omitempty" name:"FetchOption"`

	// <p>数据源连接ID，可选（融合版新增字段）。非空→走分析版路径，空/缺省→走专业版TcLake路径。通过ListConnections接口获取</p>
	ConnectionId *string `json:"ConnectionId,omitnil,omitempty" name:"ConnectionId"`

	// <p>数据目录来源，可选（Setats融合新增字段）。取值：METALAKE（专业版tclake）/ CONNECTION（分析版Linked Catalog）/ SETATS（Setats元数据）。路由优先级：显式非空CatalogSource &gt; 非空ConnectionId（视为CONNECTION）&gt; 默认METALAKE；CatalogSource非空时ConnectionId将被忽略。</p>
	CatalogSource *string `json:"CatalogSource,omitnil,omitempty" name:"CatalogSource"`
}

type GetCatalogRequest struct {
	*tchttp.BaseRequest
	
	// <p>数据目录名</p>
	CatalogName *string `json:"CatalogName,omitnil,omitempty" name:"CatalogName"`

	// <p>调用时所在workspace唯一id</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>数据目录id，通过ListCatalogs接口获取</p>
	CatalogId *string `json:"CatalogId,omitnil,omitempty" name:"CatalogId"`

	// <p>数据获取选项，可选，控制是否返回权限信息及按权限过滤</p>
	FetchOption *FetchOption `json:"FetchOption,omitnil,omitempty" name:"FetchOption"`

	// <p>数据源连接ID，可选（融合版新增字段）。非空→走分析版路径，空/缺省→走专业版TcLake路径。通过ListConnections接口获取</p>
	ConnectionId *string `json:"ConnectionId,omitnil,omitempty" name:"ConnectionId"`

	// <p>数据目录来源，可选（Setats融合新增字段）。取值：METALAKE（专业版tclake）/ CONNECTION（分析版Linked Catalog）/ SETATS（Setats元数据）。路由优先级：显式非空CatalogSource &gt; 非空ConnectionId（视为CONNECTION）&gt; 默认METALAKE；CatalogSource非空时ConnectionId将被忽略。</p>
	CatalogSource *string `json:"CatalogSource,omitnil,omitempty" name:"CatalogSource"`
}

func (r *GetCatalogRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetCatalogRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "CatalogName")
	delete(f, "WorkspaceId")
	delete(f, "CatalogId")
	delete(f, "FetchOption")
	delete(f, "ConnectionId")
	delete(f, "CatalogSource")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetCatalogRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetCatalogResponseParams struct {
	// <p>catalog详情</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Data *GetCatalogRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetCatalogResponse struct {
	*tchttp.BaseResponse
	Response *GetCatalogResponseParams `json:"Response"`
}

func (r *GetCatalogResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetCatalogResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GetCatalogRsp struct {
	// catalog详情
	// 注意：此字段可能返回 null，表示取不到有效值。
	Catalog *Catalog `json:"Catalog,omitnil,omitempty" name:"Catalog"`
}

// Predefined struct for user
type GetComputeRequestParams struct {
	// 工作空间 ID
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// 计算资源 ID，可通过 ListComputes 接口获取（返回字段 Items[].BasicInfo.ResourceId）。替代已废弃的 ResourceId；过渡期 ComputeResourceId 与 ResourceId 至少传一个，同时传时必须一致
	ComputeResourceId *string `json:"ComputeResourceId,omitnil,omitempty" name:"ComputeResourceId"`
}

type GetComputeRequest struct {
	*tchttp.BaseRequest
	
	// 工作空间 ID
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// 计算资源 ID，可通过 ListComputes 接口获取（返回字段 Items[].BasicInfo.ResourceId）。替代已废弃的 ResourceId；过渡期 ComputeResourceId 与 ResourceId 至少传一个，同时传时必须一致
	ComputeResourceId *string `json:"ComputeResourceId,omitnil,omitempty" name:"ComputeResourceId"`
}

func (r *GetComputeRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetComputeRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "WorkspaceId")
	delete(f, "ComputeResourceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetComputeRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetComputeResponseParams struct {
	// 查询计算资源详情返回结果
	Data *GetComputeRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetComputeResponse struct {
	*tchttp.BaseResponse
	Response *GetComputeResponseParams `json:"Response"`
}

func (r *GetComputeResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetComputeResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GetComputeRsp struct {
	// 接入信息列表
	AccessInfos []*ComputeAccessInfo `json:"AccessInfos,omitnil,omitempty" name:"AccessInfos"`

	// 基本信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	BasicInfo *ComputeBasicInfo `json:"BasicInfo,omitnil,omitempty" name:"BasicInfo"`

	// 计费模式。枚举值：postpaid（按量计费）、prepaid（包年包月）
	BillType *string `json:"BillType,omitnil,omitempty" name:"BillType"`

	// 资源能力列表：当前调用者对该计算资源拥有的操作能力，由平台 ACL 权限按最高档位收敛后返回。取值：read（查看资源）、read1（备用查看标识，历史兼容字段，始终与 read 成对返回、语义相同且无独立业务含义，调用方按 read 判断即可）、edit（编辑资源配置）、delete（删除资源）、manage（管理资源，含授权、变配与绑定）、run（启动资源）、stop（停止资源）、use（使用资源提交任务）。返回规则：MANAGE 档返回 read/read1/delete/edit/manage/run/stop/use 共 8 项；EDIT 档返回 read/read1/edit/run/stop/use；USE 档返回 read/read1/use；VIEW 档返回 read/read1；无查看权限时 GetCompute 直接返回权限错误，不返回空列表
	Capabilities []*string `json:"Capabilities,omitnil,omitempty" name:"Capabilities"`

	// 创建时间，Unix 时间戳（毫秒）
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 创建者
	Creator *string `json:"Creator,omitnil,omitempty" name:"Creator"`

	// 描述信息
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 引擎 ID
	EngineId *string `json:"EngineId,omitnil,omitempty" name:"EngineId"`

	// 引擎地域
	EngineRegion *string `json:"EngineRegion,omitnil,omitempty" name:"EngineRegion"`

	// 到期时间，Unix 时间戳（毫秒）
	ExpirationTime *string `json:"ExpirationTime,omitnil,omitempty" name:"ExpirationTime"`

	// 付费信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	PayInfo *PayInfoOpenAPI `json:"PayInfo,omitnil,omitempty" name:"PayInfo"`

	// 资源配置信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	ResourceConfig *ComputeConfig `json:"ResourceConfig,omitnil,omitempty" name:"ResourceConfig"`

	// 更新时间，Unix 时间戳（毫秒）
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`
}

// Predefined struct for user
type GetFileContentRequestParams struct {
	// <p>工作空间ID，必填，最大长度64</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>文件ID，FileId/FilePath 二选一，最大长度128；非空时优先生效</p>
	FileId *string `json:"FileId,omitnil,omitempty" name:"FileId"`
}

type GetFileContentRequest struct {
	*tchttp.BaseRequest
	
	// <p>工作空间ID，必填，最大长度64</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>文件ID，FileId/FilePath 二选一，最大长度128；非空时优先生效</p>
	FileId *string `json:"FileId,omitnil,omitempty" name:"FileId"`
}

func (r *GetFileContentRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetFileContentRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "WorkspaceId")
	delete(f, "FileId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetFileContentRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetFileContentResponseParams struct {
	// <p>文件内容查询结果</p>
	Data *GetFileContentRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetFileContentResponse struct {
	*tchttp.BaseResponse
	Response *GetFileContentResponseParams `json:"Response"`
}

func (r *GetFileContentResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetFileContentResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GetFileContentRsp struct {
	// 文件ID；按 FilePath 查询时回显解析结果，便于调用方缓存
	FileId *string `json:"FileId,omitnil,omitempty" name:"FileId"`

	// 文件名，不含路径
	FileName *string `json:"FileName,omitnil,omitempty" name:"FileName"`

	// 文件全路径
	FilePath *string `json:"FilePath,omitnil,omitempty" name:"FilePath"`

	// 文件类型，参考 ListEntityTypeMetas 返回值为准
	FileType *string `json:"FileType,omitnil,omitempty" name:"FileType"`

	// 文件大小，字节
	FileSize *string `json:"FileSize,omitnil,omitempty" name:"FileSize"`

	// 文件内容，base64 编码
	Content *string `json:"Content,omitnil,omitempty" name:"Content"`

	// 内容编码方式，当前固定 base64
	ContentEncoding *string `json:"ContentEncoding,omitnil,omitempty" name:"ContentEncoding"`
}

// Predefined struct for user
type GetFileRequestParams struct {
	// <p>工作空间 ID。来源：ListWorkspaces 接口返回的 WorkspaceId</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>文件 ID。来源：CreateFile / ListFiles 接口返回的 FileId。与 FilePath 二选一</p>
	FileId *string `json:"FileId,omitnil,omitempty" name:"FileId"`

	// <p>文件类型。取值：FILE（普通文件/脚本）、NOTEBOOK_FILE（Notebook）、SQL_FILE（SQL文件）。对应 common/domain/entity.proto EntityType</p>
	FileType *string `json:"FileType,omitnil,omitempty" name:"FileType"`

	// <p>是否返回文件内容。true 时 Storage.Content 返回 base64 内容，默认 false</p>
	IncludeContent *bool `json:"IncludeContent,omitnil,omitempty" name:"IncludeContent"`

	// <p>文件版本 ID。来源：ListCodeFileVersions 接口返回的 VersionId。不传则读取最新版本</p>
	VersionId *string `json:"VersionId,omitnil,omitempty" name:"VersionId"`

	// <p>文件完整路径，以 / 开头，如 /etl/daily/demo.ipynb。与 FileId 二选一</p>
	FilePath *string `json:"FilePath,omitnil,omitempty" name:"FilePath"`
}

type GetFileRequest struct {
	*tchttp.BaseRequest
	
	// <p>工作空间 ID。来源：ListWorkspaces 接口返回的 WorkspaceId</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>文件 ID。来源：CreateFile / ListFiles 接口返回的 FileId。与 FilePath 二选一</p>
	FileId *string `json:"FileId,omitnil,omitempty" name:"FileId"`

	// <p>文件类型。取值：FILE（普通文件/脚本）、NOTEBOOK_FILE（Notebook）、SQL_FILE（SQL文件）。对应 common/domain/entity.proto EntityType</p>
	FileType *string `json:"FileType,omitnil,omitempty" name:"FileType"`

	// <p>是否返回文件内容。true 时 Storage.Content 返回 base64 内容，默认 false</p>
	IncludeContent *bool `json:"IncludeContent,omitnil,omitempty" name:"IncludeContent"`

	// <p>文件版本 ID。来源：ListCodeFileVersions 接口返回的 VersionId。不传则读取最新版本</p>
	VersionId *string `json:"VersionId,omitnil,omitempty" name:"VersionId"`

	// <p>文件完整路径，以 / 开头，如 /etl/daily/demo.ipynb。与 FileId 二选一</p>
	FilePath *string `json:"FilePath,omitnil,omitempty" name:"FilePath"`
}

func (r *GetFileRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetFileRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "WorkspaceId")
	delete(f, "FileId")
	delete(f, "FileType")
	delete(f, "IncludeContent")
	delete(f, "VersionId")
	delete(f, "FilePath")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetFileRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetFileResponseParams struct {
	// <p>返回结果</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Data *FileInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetFileResponse struct {
	*tchttp.BaseResponse
	Response *GetFileResponseParams `json:"Response"`
}

func (r *GetFileResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetFileResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetFolderRequestParams struct {
	// <p>工作空间id</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>文件夹定位</p>
	Folder *FolderLocator `json:"Folder,omitnil,omitempty" name:"Folder"`
}

type GetFolderRequest struct {
	*tchttp.BaseRequest
	
	// <p>工作空间id</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>文件夹定位</p>
	Folder *FolderLocator `json:"Folder,omitnil,omitempty" name:"Folder"`
}

func (r *GetFolderRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetFolderRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "WorkspaceId")
	delete(f, "Folder")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetFolderRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetFolderResponseParams struct {
	// <p>文件夹详情结果</p>
	Data *GetFolderRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetFolderResponse struct {
	*tchttp.BaseResponse
	Response *GetFolderResponseParams `json:"Response"`
}

func (r *GetFolderResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetFolderResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GetFolderRsp struct {
	// <p>文件夹信息</p>
	Folder *FileNode `json:"Folder,omitnil,omitempty" name:"Folder"`
}

// Predefined struct for user
type GetLocationRequestParams struct {
	// 存储位置名，必填
	LocationName *string `json:"LocationName,omitnil,omitempty" name:"LocationName"`

	// 调用时所在workspace唯一id，必填
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`
}

type GetLocationRequest struct {
	*tchttp.BaseRequest
	
	// 存储位置名，必填
	LocationName *string `json:"LocationName,omitnil,omitempty" name:"LocationName"`

	// 调用时所在workspace唯一id，必填
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`
}

func (r *GetLocationRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetLocationRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "LocationName")
	delete(f, "WorkspaceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetLocationRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetLocationResponseParams struct {
	// 返回结果
	Data *GetLocationRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetLocationResponse struct {
	*tchttp.BaseResponse
	Response *GetLocationResponseParams `json:"Response"`
}

func (r *GetLocationResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetLocationResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GetLocationRsp struct {
	// 存储位置详情
	Location *LocationInfo `json:"Location,omitnil,omitempty" name:"Location"`

	// COS 文件事件订阅明细（未订阅时为空）
	FileEventSubscription *CosEventSubscription `json:"FileEventSubscription,omitnil,omitempty" name:"FileEventSubscription"`
}

// Predefined struct for user
type GetModelRequestParams struct {
	// <p>数据目录名称</p>
	CatalogName *string `json:"CatalogName,omitnil,omitempty" name:"CatalogName"`

	// <p>schema名称</p>
	SchemaName *string `json:"SchemaName,omitnil,omitempty" name:"SchemaName"`

	// <p>模型名称</p>
	ModelName *string `json:"ModelName,omitnil,omitempty" name:"ModelName"`

	// <p>调用时所在workspace唯一id</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>数据获取选项，可选，控制是否返回权限信息及按权限过滤</p>
	FetchOption *FetchOption `json:"FetchOption,omitnil,omitempty" name:"FetchOption"`
}

type GetModelRequest struct {
	*tchttp.BaseRequest
	
	// <p>数据目录名称</p>
	CatalogName *string `json:"CatalogName,omitnil,omitempty" name:"CatalogName"`

	// <p>schema名称</p>
	SchemaName *string `json:"SchemaName,omitnil,omitempty" name:"SchemaName"`

	// <p>模型名称</p>
	ModelName *string `json:"ModelName,omitnil,omitempty" name:"ModelName"`

	// <p>调用时所在workspace唯一id</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>数据获取选项，可选，控制是否返回权限信息及按权限过滤</p>
	FetchOption *FetchOption `json:"FetchOption,omitnil,omitempty" name:"FetchOption"`
}

func (r *GetModelRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetModelRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "CatalogName")
	delete(f, "SchemaName")
	delete(f, "ModelName")
	delete(f, "WorkspaceId")
	delete(f, "FetchOption")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetModelRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetModelResponseParams struct {
	// <p>获取模型结果</p>
	Data *GetModelRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetModelResponse struct {
	*tchttp.BaseResponse
	Response *GetModelResponseParams `json:"Response"`
}

func (r *GetModelResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetModelResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GetModelRsp struct {
	// 模型详情
	Model *ModelInfo `json:"Model,omitnil,omitempty" name:"Model"`
}

// Predefined struct for user
type GetModelVersionRequestParams struct {
	// <p>数据目录名称</p>
	CatalogName *string `json:"CatalogName,omitnil,omitempty" name:"CatalogName"`

	// <p>schema名称</p>
	SchemaName *string `json:"SchemaName,omitnil,omitempty" name:"SchemaName"`

	// <p>模型名称</p>
	ModelName *string `json:"ModelName,omitnil,omitempty" name:"ModelName"`

	// <p>模型版本号</p>
	ModelVersion *int64 `json:"ModelVersion,omitnil,omitempty" name:"ModelVersion"`

	// <p>调用时所在workspace唯一id</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`
}

type GetModelVersionRequest struct {
	*tchttp.BaseRequest
	
	// <p>数据目录名称</p>
	CatalogName *string `json:"CatalogName,omitnil,omitempty" name:"CatalogName"`

	// <p>schema名称</p>
	SchemaName *string `json:"SchemaName,omitnil,omitempty" name:"SchemaName"`

	// <p>模型名称</p>
	ModelName *string `json:"ModelName,omitnil,omitempty" name:"ModelName"`

	// <p>模型版本号</p>
	ModelVersion *int64 `json:"ModelVersion,omitnil,omitempty" name:"ModelVersion"`

	// <p>调用时所在workspace唯一id</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`
}

func (r *GetModelVersionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetModelVersionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "CatalogName")
	delete(f, "SchemaName")
	delete(f, "ModelName")
	delete(f, "ModelVersion")
	delete(f, "WorkspaceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetModelVersionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetModelVersionResponseParams struct {
	// <p>获取模型结果</p>
	Data *GetModelVersionRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetModelVersionResponse struct {
	*tchttp.BaseResponse
	Response *GetModelVersionResponseParams `json:"Response"`
}

func (r *GetModelVersionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetModelVersionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GetModelVersionRsp struct {
	// 模型详情
	ModelVersion *ModelVersionInfo `json:"ModelVersion,omitnil,omitempty" name:"ModelVersion"`
}

// Predefined struct for user
type GetQueryRequestParams struct {
	// <p>工作空间ID，必填</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>是否返回SQL脚本内容，true：返回，false：不返回，默认false</p>
	IncludeContent *bool `json:"IncludeContent,omitnil,omitempty" name:"IncludeContent"`

	// <p>SQL脚本ID，与QueryPath二选一。来源CreateQuery / ListQueryRuns 接口返回的 QueryId</p>
	QueryId *string `json:"QueryId,omitnil,omitempty" name:"QueryId"`

	// <p>SQL脚本路径，与QueryId入参二选一</p>
	QueryPath *string `json:"QueryPath,omitnil,omitempty" name:"QueryPath"`

	// <p>版本id（不带就读当前版本）来源：ListCodeFileVersions 接口返回的 VersionId。不传则读取最新版本</p>
	VersionId *string `json:"VersionId,omitnil,omitempty" name:"VersionId"`
}

type GetQueryRequest struct {
	*tchttp.BaseRequest
	
	// <p>工作空间ID，必填</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>是否返回SQL脚本内容，true：返回，false：不返回，默认false</p>
	IncludeContent *bool `json:"IncludeContent,omitnil,omitempty" name:"IncludeContent"`

	// <p>SQL脚本ID，与QueryPath二选一。来源CreateQuery / ListQueryRuns 接口返回的 QueryId</p>
	QueryId *string `json:"QueryId,omitnil,omitempty" name:"QueryId"`

	// <p>SQL脚本路径，与QueryId入参二选一</p>
	QueryPath *string `json:"QueryPath,omitnil,omitempty" name:"QueryPath"`

	// <p>版本id（不带就读当前版本）来源：ListCodeFileVersions 接口返回的 VersionId。不传则读取最新版本</p>
	VersionId *string `json:"VersionId,omitnil,omitempty" name:"VersionId"`
}

func (r *GetQueryRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetQueryRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "WorkspaceId")
	delete(f, "IncludeContent")
	delete(f, "QueryId")
	delete(f, "QueryPath")
	delete(f, "VersionId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetQueryRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetQueryResponseParams struct {
	// <p>SQL脚本详情返回</p>
	Data *QueryRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetQueryResponse struct {
	*tchttp.BaseResponse
	Response *GetQueryResponseParams `json:"Response"`
}

func (r *GetQueryResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetQueryResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetQueryRunRequestParams struct {
	// <p>子查询执行ID（对应底层 JobExecutionId），必填。来源：ListQueryRuns 接口返回的 ExecutionId</p>
	ExecutionId *string `json:"ExecutionId,omitnil,omitempty" name:"ExecutionId"`

	// <p>运行记录ID（对应底层 JobId），必填。来源：ListQueryRuns 接口返回的 RunId</p>
	RunId *string `json:"RunId,omitnil,omitempty" name:"RunId"`

	// <p>工作空间ID，必填</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`
}

type GetQueryRunRequest struct {
	*tchttp.BaseRequest
	
	// <p>子查询执行ID（对应底层 JobExecutionId），必填。来源：ListQueryRuns 接口返回的 ExecutionId</p>
	ExecutionId *string `json:"ExecutionId,omitnil,omitempty" name:"ExecutionId"`

	// <p>运行记录ID（对应底层 JobId），必填。来源：ListQueryRuns 接口返回的 RunId</p>
	RunId *string `json:"RunId,omitnil,omitempty" name:"RunId"`

	// <p>工作空间ID，必填</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`
}

func (r *GetQueryRunRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetQueryRunRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ExecutionId")
	delete(f, "RunId")
	delete(f, "WorkspaceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetQueryRunRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetQueryRunResponseParams struct {
	// <p>获取SQL脚本运行记录结果返回</p>
	Data *GetQueryRunRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetQueryRunResponse struct {
	*tchttp.BaseResponse
	Response *GetQueryRunResponseParams `json:"Response"`
}

func (r *GetQueryRunResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetQueryRunResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GetQueryRunRsp struct {
	// <p>执行内容</p>
	Content *string `json:"Content,omitnil,omitempty" name:"Content"`

	// <p>执行耗时(毫秒)</p>
	CostTime *string `json:"CostTime,omitnil,omitempty" name:"CostTime"`

	// <p>执行开始时间</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>结果数据</p>
	Data *string `json:"Data,omitnil,omitempty" name:"Data"`

	// <p>结果文件路径</p>
	ResultFilePath *string `json:"ResultFilePath,omitnil,omitempty" name:"ResultFilePath"`

	// <p>结果字段列表</p>
	ResultSchema []*QueryResultColumn `json:"ResultSchema,omitnil,omitempty" name:"ResultSchema"`

	// <p>结果总行数</p>
	TotalCount *string `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>Dashboard 配置</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DashboardConf *string `json:"DashboardConf,omitnil,omitempty" name:"DashboardConf"`
}

// Predefined struct for user
type GetSchemaRequestParams struct {
	// <p>数据目录名</p>
	CatalogName *string `json:"CatalogName,omitnil,omitempty" name:"CatalogName"`

	// <p>数据库名</p>
	SchemaName *string `json:"SchemaName,omitnil,omitempty" name:"SchemaName"`

	// <p>调用时所在workspace唯一id</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>数据获取选项，可选，控制是否返回权限信息及按权限过滤</p>
	FetchOption *FetchOption `json:"FetchOption,omitnil,omitempty" name:"FetchOption"`

	// <p>数据源连接ID，可选（融合版新增字段）。非空→走分析版路径，空/缺省→走专业版TcLake路径。通过ListConnections接口获取</p>
	ConnectionId *string `json:"ConnectionId,omitnil,omitempty" name:"ConnectionId"`

	// <p>数据目录来源，可选（Setats融合新增字段）。取值：METALAKE（专业版tclake）/ CONNECTION（分析版Linked Catalog）/ SETATS（Setats元数据）。路由优先级：显式非空CatalogSource &gt; 非空ConnectionId（视为CONNECTION）&gt; 默认METALAKE；CatalogSource非空时ConnectionId将被忽略。</p>
	CatalogSource *string `json:"CatalogSource,omitnil,omitempty" name:"CatalogSource"`
}

type GetSchemaRequest struct {
	*tchttp.BaseRequest
	
	// <p>数据目录名</p>
	CatalogName *string `json:"CatalogName,omitnil,omitempty" name:"CatalogName"`

	// <p>数据库名</p>
	SchemaName *string `json:"SchemaName,omitnil,omitempty" name:"SchemaName"`

	// <p>调用时所在workspace唯一id</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>数据获取选项，可选，控制是否返回权限信息及按权限过滤</p>
	FetchOption *FetchOption `json:"FetchOption,omitnil,omitempty" name:"FetchOption"`

	// <p>数据源连接ID，可选（融合版新增字段）。非空→走分析版路径，空/缺省→走专业版TcLake路径。通过ListConnections接口获取</p>
	ConnectionId *string `json:"ConnectionId,omitnil,omitempty" name:"ConnectionId"`

	// <p>数据目录来源，可选（Setats融合新增字段）。取值：METALAKE（专业版tclake）/ CONNECTION（分析版Linked Catalog）/ SETATS（Setats元数据）。路由优先级：显式非空CatalogSource &gt; 非空ConnectionId（视为CONNECTION）&gt; 默认METALAKE；CatalogSource非空时ConnectionId将被忽略。</p>
	CatalogSource *string `json:"CatalogSource,omitnil,omitempty" name:"CatalogSource"`
}

func (r *GetSchemaRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetSchemaRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "CatalogName")
	delete(f, "SchemaName")
	delete(f, "WorkspaceId")
	delete(f, "FetchOption")
	delete(f, "ConnectionId")
	delete(f, "CatalogSource")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetSchemaRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetSchemaResponseParams struct {
	// <p>schema详情</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Data *GetSchemaRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetSchemaResponse struct {
	*tchttp.BaseResponse
	Response *GetSchemaResponseParams `json:"Response"`
}

func (r *GetSchemaResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetSchemaResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GetSchemaRsp struct {
	// schema详情
	// 注意：此字段可能返回 null，表示取不到有效值。
	Schema *Schema `json:"Schema,omitnil,omitempty" name:"Schema"`
}

// Predefined struct for user
type GetSemanticModelRequestParams struct {
	// <p>工作空间ID</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>模型ID，可通过ListSemanticModel接口获取</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>模型名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`
}

type GetSemanticModelRequest struct {
	*tchttp.BaseRequest
	
	// <p>工作空间ID</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>模型ID，可通过ListSemanticModel接口获取</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>模型名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`
}

func (r *GetSemanticModelRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetSemanticModelRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "WorkspaceId")
	delete(f, "Id")
	delete(f, "Name")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetSemanticModelRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetSemanticModelResponseParams struct {
	// <p>返回结果</p>
	Data *GetSemanticModelRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetSemanticModelResponse struct {
	*tchttp.BaseResponse
	Response *GetSemanticModelResponseParams `json:"Response"`
}

func (r *GetSemanticModelResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetSemanticModelResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GetSemanticModelRsp struct {
	// 语义模型详情
	// 注意：此字段可能返回 null，表示取不到有效值。
	Model *SemanticModelVO `json:"Model,omitnil,omitempty" name:"Model"`
}

// Predefined struct for user
type GetSessionStatusRequestParams struct {
	// <p>工作空间 ID</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>待查询的会话列表（支持传多个，传一条即单条查询）</p>
	Items []*SessionStatusQueryItem `json:"Items,omitnil,omitempty" name:"Items"`
}

type GetSessionStatusRequest struct {
	*tchttp.BaseRequest
	
	// <p>工作空间 ID</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>待查询的会话列表（支持传多个，传一条即单条查询）</p>
	Items []*SessionStatusQueryItem `json:"Items,omitnil,omitempty" name:"Items"`
}

func (r *GetSessionStatusRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetSessionStatusRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "WorkspaceId")
	delete(f, "Items")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetSessionStatusRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetSessionStatusResponseParams struct {
	// <p>返回结果</p>
	Data *GetSessionStatusRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetSessionStatusResponse struct {
	*tchttp.BaseResponse
	Response *GetSessionStatusResponseParams `json:"Response"`
}

func (r *GetSessionStatusResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetSessionStatusResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GetSessionStatusRsp struct {
	// 结果列表，与请求 Items 顺序一致
	Items []*SessionStatusItem `json:"Items,omitnil,omitempty" name:"Items"`
}

// Predefined struct for user
type GetTableRequestParams struct {
	// <p>数据目录名</p>
	CatalogName *string `json:"CatalogName,omitnil,omitempty" name:"CatalogName"`

	// <p>数据库名</p>
	SchemaName *string `json:"SchemaName,omitnil,omitempty" name:"SchemaName"`

	// <p>表名</p>
	TableName *string `json:"TableName,omitnil,omitempty" name:"TableName"`

	// <p>调用时所在workspace唯一id</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>数据获取选项，可选，控制是否返回权限信息及按权限过滤</p>
	FetchOption *FetchOption `json:"FetchOption,omitnil,omitempty" name:"FetchOption"`

	// <p>数据源连接ID，可选（融合版新增字段）。非空→走分析版路径，空/缺省→走专业版TcLake路径。通过ListConnections接口获取</p>
	ConnectionId *string `json:"ConnectionId,omitnil,omitempty" name:"ConnectionId"`

	// <p>数据目录来源，可选（Setats融合新增字段）。取值：METALAKE（专业版tclake）/ CONNECTION（分析版Linked Catalog）/ SETATS（Setats元数据）。路由优先级：显式非空CatalogSource &gt; 非空ConnectionId（视为CONNECTION）&gt; 默认METALAKE；CatalogSource非空时ConnectionId将被忽略。</p>
	CatalogSource *string `json:"CatalogSource,omitnil,omitempty" name:"CatalogSource"`
}

type GetTableRequest struct {
	*tchttp.BaseRequest
	
	// <p>数据目录名</p>
	CatalogName *string `json:"CatalogName,omitnil,omitempty" name:"CatalogName"`

	// <p>数据库名</p>
	SchemaName *string `json:"SchemaName,omitnil,omitempty" name:"SchemaName"`

	// <p>表名</p>
	TableName *string `json:"TableName,omitnil,omitempty" name:"TableName"`

	// <p>调用时所在workspace唯一id</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>数据获取选项，可选，控制是否返回权限信息及按权限过滤</p>
	FetchOption *FetchOption `json:"FetchOption,omitnil,omitempty" name:"FetchOption"`

	// <p>数据源连接ID，可选（融合版新增字段）。非空→走分析版路径，空/缺省→走专业版TcLake路径。通过ListConnections接口获取</p>
	ConnectionId *string `json:"ConnectionId,omitnil,omitempty" name:"ConnectionId"`

	// <p>数据目录来源，可选（Setats融合新增字段）。取值：METALAKE（专业版tclake）/ CONNECTION（分析版Linked Catalog）/ SETATS（Setats元数据）。路由优先级：显式非空CatalogSource &gt; 非空ConnectionId（视为CONNECTION）&gt; 默认METALAKE；CatalogSource非空时ConnectionId将被忽略。</p>
	CatalogSource *string `json:"CatalogSource,omitnil,omitempty" name:"CatalogSource"`
}

func (r *GetTableRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetTableRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "CatalogName")
	delete(f, "SchemaName")
	delete(f, "TableName")
	delete(f, "WorkspaceId")
	delete(f, "FetchOption")
	delete(f, "ConnectionId")
	delete(f, "CatalogSource")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetTableRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetTableResponseParams struct {
	// <p>表信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Data *GetTableRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetTableResponse struct {
	*tchttp.BaseResponse
	Response *GetTableResponseParams `json:"Response"`
}

func (r *GetTableResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetTableResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GetTableRsp struct {
	// table详情
	// 注意：此字段可能返回 null，表示取不到有效值。
	Table *TableInfo `json:"Table,omitnil,omitempty" name:"Table"`
}

// Predefined struct for user
type GetTablesRequestParams struct {
	// <p>调用时所在workspace唯一id，必填</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>表的全名列表，格式为 catalogName.schemaName.tableName，必填，至少1条，最大20条</p>
	FullNames []*string `json:"FullNames,omitnil,omitempty" name:"FullNames"`

	// <p>数据获取选项，可选，控制是否返回权限信息及按权限过滤</p>
	FetchOption *FetchOption `json:"FetchOption,omitnil,omitempty" name:"FetchOption"`

	// <p>数据源连接ID，可选（融合版新增字段）。非空→走分析版路径，要求所有FullNames属于同一catalog（分析版额外约束）；空/缺省→走专业版TcLake路径。通过ListConnections接口获取</p>
	ConnectionId *string `json:"ConnectionId,omitnil,omitempty" name:"ConnectionId"`

	// <p>数据目录来源，可选（Setats融合新增字段）。取值：METALAKE（专业版tclake）/ CONNECTION（分析版Linked Catalog）/ SETATS（Setats元数据）。路由优先级：显式非空CatalogSource &gt; 非空ConnectionId（视为CONNECTION）&gt; 默认METALAKE；CatalogSource非空时ConnectionId将被忽略。</p>
	CatalogSource *string `json:"CatalogSource,omitnil,omitempty" name:"CatalogSource"`
}

type GetTablesRequest struct {
	*tchttp.BaseRequest
	
	// <p>调用时所在workspace唯一id，必填</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>表的全名列表，格式为 catalogName.schemaName.tableName，必填，至少1条，最大20条</p>
	FullNames []*string `json:"FullNames,omitnil,omitempty" name:"FullNames"`

	// <p>数据获取选项，可选，控制是否返回权限信息及按权限过滤</p>
	FetchOption *FetchOption `json:"FetchOption,omitnil,omitempty" name:"FetchOption"`

	// <p>数据源连接ID，可选（融合版新增字段）。非空→走分析版路径，要求所有FullNames属于同一catalog（分析版额外约束）；空/缺省→走专业版TcLake路径。通过ListConnections接口获取</p>
	ConnectionId *string `json:"ConnectionId,omitnil,omitempty" name:"ConnectionId"`

	// <p>数据目录来源，可选（Setats融合新增字段）。取值：METALAKE（专业版tclake）/ CONNECTION（分析版Linked Catalog）/ SETATS（Setats元数据）。路由优先级：显式非空CatalogSource &gt; 非空ConnectionId（视为CONNECTION）&gt; 默认METALAKE；CatalogSource非空时ConnectionId将被忽略。</p>
	CatalogSource *string `json:"CatalogSource,omitnil,omitempty" name:"CatalogSource"`
}

func (r *GetTablesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetTablesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "WorkspaceId")
	delete(f, "FullNames")
	delete(f, "FetchOption")
	delete(f, "ConnectionId")
	delete(f, "CatalogSource")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetTablesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetTablesResponseParams struct {
	// <p>返回结果</p>
	Data *GetTablesRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetTablesResponse struct {
	*tchttp.BaseResponse
	Response *GetTablesResponseParams `json:"Response"`
}

func (r *GetTablesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetTablesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GetTablesRsp struct {
	// 表信息列表。注意：仅返回当前workspace有权限的catalog下的表，无权限的表会被静默跳过
	// 注意：此字段可能返回 null，表示取不到有效值。
	Items []*TableInfo `json:"Items,omitnil,omitempty" name:"Items"`
}

// Predefined struct for user
type GetTagsRequestParams struct {
	// <p>工作空间ID（必填）</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>查询项列表（必填），每项指定 TagId 和 TagValueIds 的对应关系；来源：ListTags 返回的 Items[].TagId 和 Items[].TagValues[].TagValueId</p>
	QueryItems []*TagValueQueryItem `json:"QueryItems,omitnil,omitempty" name:"QueryItems"`
}

type GetTagsRequest struct {
	*tchttp.BaseRequest
	
	// <p>工作空间ID（必填）</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>查询项列表（必填），每项指定 TagId 和 TagValueIds 的对应关系；来源：ListTags 返回的 Items[].TagId 和 Items[].TagValues[].TagValueId</p>
	QueryItems []*TagValueQueryItem `json:"QueryItems,omitnil,omitempty" name:"QueryItems"`
}

func (r *GetTagsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetTagsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "WorkspaceId")
	delete(f, "QueryItems")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetTagsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetTagsResponseParams struct {
	// <p>返回结果</p>
	Data *GetTagsRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetTagsResponse struct {
	*tchttp.BaseResponse
	Response *GetTagsResponseParams `json:"Response"`
}

func (r *GetTagsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetTagsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GetTagsRsp struct {
	// 响应消息
	Message *string `json:"Message,omitnil,omitempty" name:"Message"`

	// 标签信息结果列表，与请求 QueryItems 保持顺序对应
	Items []*TagInfoResult `json:"Items,omitnil,omitempty" name:"Items"`
}

// Predefined struct for user
type GetViewRequestParams struct {
	// <p>数据目录名</p>
	CatalogName *string `json:"CatalogName,omitnil,omitempty" name:"CatalogName"`

	// <p>数据库名</p>
	SchemaName *string `json:"SchemaName,omitnil,omitempty" name:"SchemaName"`

	// <p>View名称</p>
	ViewName *string `json:"ViewName,omitnil,omitempty" name:"ViewName"`

	// <p>调用时所在workspace唯一id</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>数据获取选项，可选，控制是否返回权限信息及按权限过滤</p>
	FetchOption *FetchOption `json:"FetchOption,omitnil,omitempty" name:"FetchOption"`

	// 数据源连接ID，可选（融合版新增字段）；非空 → 走分析版路径（CONNECTION），从直连数据源实时查询 view 详情；空 / 缺省 → 由 CatalogSource 决定路由，未传 CatalogSource 时默认走专业版 TCLake（METALAKE）路径
	ConnectionId *string `json:"ConnectionId,omitnil,omitempty" name:"ConnectionId"`

	// 数据目录来源，可选（Setats 融合新增字段）；取值参考 CatalogSourceEnum：METALAKE / CONNECTION / SETATS；路由优先级：显式非空 CatalogSource > 非空 ConnectionId（视为 CONNECTION）> 默认 METALAKE；说明：CatalogSource 非空时，ConnectionId 将被忽略，仅当 CatalogSource 为空且 ConnectionId 非空时才按 CONNECTION 兜底路由。
	CatalogSource *string `json:"CatalogSource,omitnil,omitempty" name:"CatalogSource"`
}

type GetViewRequest struct {
	*tchttp.BaseRequest
	
	// <p>数据目录名</p>
	CatalogName *string `json:"CatalogName,omitnil,omitempty" name:"CatalogName"`

	// <p>数据库名</p>
	SchemaName *string `json:"SchemaName,omitnil,omitempty" name:"SchemaName"`

	// <p>View名称</p>
	ViewName *string `json:"ViewName,omitnil,omitempty" name:"ViewName"`

	// <p>调用时所在workspace唯一id</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>数据获取选项，可选，控制是否返回权限信息及按权限过滤</p>
	FetchOption *FetchOption `json:"FetchOption,omitnil,omitempty" name:"FetchOption"`

	// 数据源连接ID，可选（融合版新增字段）；非空 → 走分析版路径（CONNECTION），从直连数据源实时查询 view 详情；空 / 缺省 → 由 CatalogSource 决定路由，未传 CatalogSource 时默认走专业版 TCLake（METALAKE）路径
	ConnectionId *string `json:"ConnectionId,omitnil,omitempty" name:"ConnectionId"`

	// 数据目录来源，可选（Setats 融合新增字段）；取值参考 CatalogSourceEnum：METALAKE / CONNECTION / SETATS；路由优先级：显式非空 CatalogSource > 非空 ConnectionId（视为 CONNECTION）> 默认 METALAKE；说明：CatalogSource 非空时，ConnectionId 将被忽略，仅当 CatalogSource 为空且 ConnectionId 非空时才按 CONNECTION 兜底路由。
	CatalogSource *string `json:"CatalogSource,omitnil,omitempty" name:"CatalogSource"`
}

func (r *GetViewRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetViewRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "CatalogName")
	delete(f, "SchemaName")
	delete(f, "ViewName")
	delete(f, "WorkspaceId")
	delete(f, "FetchOption")
	delete(f, "ConnectionId")
	delete(f, "CatalogSource")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetViewRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetViewResponseParams struct {
	// <p>view详情</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Data *GetViewRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetViewResponse struct {
	*tchttp.BaseResponse
	Response *GetViewResponseParams `json:"Response"`
}

func (r *GetViewResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetViewResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GetViewRsp struct {
	// view详情
	// 注意：此字段可能返回 null，表示取不到有效值。
	View *ViewInfo `json:"View,omitnil,omitempty" name:"View"`
}

// Predefined struct for user
type GetVolumeRequestParams struct {
	// <p>数据目录名称</p>
	CatalogName *string `json:"CatalogName,omitnil,omitempty" name:"CatalogName"`

	// <p>schema名称</p>
	SchemaName *string `json:"SchemaName,omitnil,omitempty" name:"SchemaName"`

	// <p>数据卷名称</p>
	VolumeName *string `json:"VolumeName,omitnil,omitempty" name:"VolumeName"`

	// <p>调用时所在workspace唯一id</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>数据获取选项，可选，控制是否返回权限信息及按权限过滤</p>
	FetchOption *FetchOption `json:"FetchOption,omitnil,omitempty" name:"FetchOption"`
}

type GetVolumeRequest struct {
	*tchttp.BaseRequest
	
	// <p>数据目录名称</p>
	CatalogName *string `json:"CatalogName,omitnil,omitempty" name:"CatalogName"`

	// <p>schema名称</p>
	SchemaName *string `json:"SchemaName,omitnil,omitempty" name:"SchemaName"`

	// <p>数据卷名称</p>
	VolumeName *string `json:"VolumeName,omitnil,omitempty" name:"VolumeName"`

	// <p>调用时所在workspace唯一id</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>数据获取选项，可选，控制是否返回权限信息及按权限过滤</p>
	FetchOption *FetchOption `json:"FetchOption,omitnil,omitempty" name:"FetchOption"`
}

func (r *GetVolumeRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetVolumeRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "CatalogName")
	delete(f, "SchemaName")
	delete(f, "VolumeName")
	delete(f, "WorkspaceId")
	delete(f, "FetchOption")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetVolumeRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetVolumeResponseParams struct {
	// <p>获取volume详情</p>
	Data *GetVolumeRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetVolumeResponse struct {
	*tchttp.BaseResponse
	Response *GetVolumeResponseParams `json:"Response"`
}

func (r *GetVolumeResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetVolumeResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GetVolumeRsp struct {
	// volume详情
	Volume *Volume `json:"Volume,omitnil,omitempty" name:"Volume"`
}

// Predefined struct for user
type GetWorkflowRequestParams struct {
	// <p>工作空间ID，可通过 ListWorkspaces 获取。必填</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>工作流ID，可通过 ListWorkflows 获取。必填</p>
	WorkflowId *string `json:"WorkflowId,omitnil,omitempty" name:"WorkflowId"`
}

type GetWorkflowRequest struct {
	*tchttp.BaseRequest
	
	// <p>工作空间ID，可通过 ListWorkspaces 获取。必填</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>工作流ID，可通过 ListWorkflows 获取。必填</p>
	WorkflowId *string `json:"WorkflowId,omitnil,omitempty" name:"WorkflowId"`
}

func (r *GetWorkflowRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetWorkflowRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "WorkspaceId")
	delete(f, "WorkflowId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetWorkflowRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetWorkflowResponseParams struct {
	// <p>获取工作流详细信息响应内容</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Data *GetWorkflowRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetWorkflowResponse struct {
	*tchttp.BaseResponse
	Response *GetWorkflowResponseParams `json:"Response"`
}

func (r *GetWorkflowResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetWorkflowResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GetWorkflowRsp struct {
	// <p>工作空间ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>工作流基本信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BaseInfo *WorkflowBaseInfoDetail `json:"BaseInfo,omitnil,omitempty" name:"BaseInfo"`

	// <p>工作流调度配置</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Trigger []*WorkflowTriggerConfiguration `json:"Trigger,omitnil,omitempty" name:"Trigger"`

	// <p>工作流参数列表 参数名必填且只能包含数字、大小写字母、空格、.$@#!%^&amp;*()-_+=&gt;</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ParamList []*ParamInfo `json:"ParamList,omitnil,omitempty" name:"ParamList"`

	// <p>标签 标签名必填且只能包含数字、大小写字母、空格、.$@#!%^&amp;*()-_+=&gt;</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	LabelList []*LabelBrief `json:"LabelList,omitnil,omitempty" name:"LabelList"`

	// <p>工作流告警配置</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Alarm *AlarmBrief `json:"Alarm,omitnil,omitempty" name:"Alarm"`

	// <p>监控指标配置</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	MonitorMetric *MonitorMetricBrief `json:"MonitorMetric,omitnil,omitempty" name:"MonitorMetric"`

	// <p>工作流高级设置</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AdvanceConfig *WorkflowAdvanceConfig `json:"AdvanceConfig,omitnil,omitempty" name:"AdvanceConfig"`

	// <p>工作流任务列表</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TaskList []*WorkflowTask `json:"TaskList,omitnil,omitempty" name:"TaskList"`

	// <p>工作流绑定的 Bundle唯一标识，未绑定时为空</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BundleId *string `json:"BundleId,omitnil,omitempty" name:"BundleId"`

	// <p>Bundle信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BundleInfo *string `json:"BundleInfo,omitnil,omitempty" name:"BundleInfo"`

	// <p>Git配置ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	GitConfigId *string `json:"GitConfigId,omitnil,omitempty" name:"GitConfigId"`

	// <p>Git分支信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	GitBranch *string `json:"GitBranch,omitnil,omitempty" name:"GitBranch"`
}

// Predefined struct for user
type GetWorkflowRunRequestParams struct {
	// <p>工作空间ID，可通过 ListWorkspaces 获取。必填</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>工作流运行ID，可通过 ListWorkflowRuns 获取。必填</p>
	WorkflowRunId *string `json:"WorkflowRunId,omitnil,omitempty" name:"WorkflowRunId"`
}

type GetWorkflowRunRequest struct {
	*tchttp.BaseRequest
	
	// <p>工作空间ID，可通过 ListWorkspaces 获取。必填</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>工作流运行ID，可通过 ListWorkflowRuns 获取。必填</p>
	WorkflowRunId *string `json:"WorkflowRunId,omitnil,omitempty" name:"WorkflowRunId"`
}

func (r *GetWorkflowRunRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetWorkflowRunRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "WorkspaceId")
	delete(f, "WorkflowRunId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetWorkflowRunRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetWorkflowRunResponseParams struct {
	// <p>查询工作流运行详情响应内容</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Data *GetWorkflowRunRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetWorkflowRunResponse struct {
	*tchttp.BaseResponse
	Response *GetWorkflowRunResponseParams `json:"Response"`
}

func (r *GetWorkflowRunResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetWorkflowRunResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GetWorkflowRunRsp struct {
	// 工作流运行信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	WorkflowRun *WorkflowRun `json:"WorkflowRun,omitnil,omitempty" name:"WorkflowRun"`
}

// Predefined struct for user
type GetWorkflowTaskRunRequestParams struct {
	// <p>工作空间ID，可通过 ListWorkspaces 获取。必填</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>任务运行ID，可通过 ListWorkflowTaskRuns 获取。必填</p>
	WorkflowTaskRunId *string `json:"WorkflowTaskRunId,omitnil,omitempty" name:"WorkflowTaskRunId"`

	// <p>内嵌工作流任务运行列表选项（仅限 FOR_EACH 任务使用）。非必填</p>
	InnerWorkflowTaskRunListOption *InnerWorkflowTaskRunListOption `json:"InnerWorkflowTaskRunListOption,omitnil,omitempty" name:"InnerWorkflowTaskRunListOption"`
}

type GetWorkflowTaskRunRequest struct {
	*tchttp.BaseRequest
	
	// <p>工作空间ID，可通过 ListWorkspaces 获取。必填</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>任务运行ID，可通过 ListWorkflowTaskRuns 获取。必填</p>
	WorkflowTaskRunId *string `json:"WorkflowTaskRunId,omitnil,omitempty" name:"WorkflowTaskRunId"`

	// <p>内嵌工作流任务运行列表选项（仅限 FOR_EACH 任务使用）。非必填</p>
	InnerWorkflowTaskRunListOption *InnerWorkflowTaskRunListOption `json:"InnerWorkflowTaskRunListOption,omitnil,omitempty" name:"InnerWorkflowTaskRunListOption"`
}

func (r *GetWorkflowTaskRunRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetWorkflowTaskRunRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "WorkspaceId")
	delete(f, "WorkflowTaskRunId")
	delete(f, "InnerWorkflowTaskRunListOption")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetWorkflowTaskRunRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetWorkflowTaskRunResponseParams struct {
	// <p>查询任务运行详情响应内容</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Data *GetWorkflowTaskRunRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetWorkflowTaskRunResponse struct {
	*tchttp.BaseResponse
	Response *GetWorkflowTaskRunResponseParams `json:"Response"`
}

func (r *GetWorkflowTaskRunResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetWorkflowTaskRunResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GetWorkflowTaskRunRsp struct {
	// <p>任务名称</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TaskName *string `json:"TaskName,omitnil,omitempty" name:"TaskName"`

	// <p>任务运行ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	WorkflowTaskRunId *string `json:"WorkflowTaskRunId,omitnil,omitempty" name:"WorkflowTaskRunId"`

	// <p>运行状态。取值参考工作流任务运行状态枚举，如 Pending / Running / Succeeded / Failed / Killed</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RunState *string `json:"RunState,omitnil,omitempty" name:"RunState"`

	// <p>工作空间ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>工作流ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	WorkflowId *string `json:"WorkflowId,omitnil,omitempty" name:"WorkflowId"`

	// <p>工作流运行ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	WorkflowRunId *string `json:"WorkflowRunId,omitnil,omitempty" name:"WorkflowRunId"`

	// <p>任务ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>任务类型名称，请参考数据结构TaskType中TaskTypeName字段描述</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TaskTypeName *string `json:"TaskTypeName,omitnil,omitempty" name:"TaskTypeName"`

	// <p>任务版本ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TaskVersionId *string `json:"TaskVersionId,omitnil,omitempty" name:"TaskVersionId"`

	// <p>触发类型</p><p>枚举值：</p><ul><li>Scheduler： 调度触发</li><li>Manual： 手动触发</li></ul>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TriggerType *string `json:"TriggerType,omitnil,omitempty" name:"TriggerType"`

	// <p>所属资源组ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// <p>错误码</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ErrorCodeString *string `json:"ErrorCodeString,omitnil,omitempty" name:"ErrorCodeString"`

	// <p>运行用户UIN</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RunUserUin *string `json:"RunUserUin,omitnil,omitempty" name:"RunUserUin"`

	// <p>运行用户名称</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RunUserName *string `json:"RunUserName,omitnil,omitempty" name:"RunUserName"`

	// <p>创建人UIN</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreateUserUin *string `json:"CreateUserUin,omitnil,omitempty" name:"CreateUserUin"`

	// <p>执行平台执行ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	JobId *string `json:"JobId,omitnil,omitempty" name:"JobId"`

	// <p>创建时间，单位：毫秒时间戳</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>更新时间，单位：毫秒时间戳</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// <p>依赖任务完成时间，单位：毫秒时间戳</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DependenceFinishedTime *string `json:"DependenceFinishedTime,omitnil,omitempty" name:"DependenceFinishedTime"`

	// <p>运行开始时间，单位：毫秒时间戳</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RunStartTime *string `json:"RunStartTime,omitnil,omitempty" name:"RunStartTime"`

	// <p>运行结束时间，单位：毫秒时间戳</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RunEndTime *string `json:"RunEndTime,omitnil,omitempty" name:"RunEndTime"`

	// <p>运行时长，单位：秒</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RunCostTime *string `json:"RunCostTime,omitnil,omitempty" name:"RunCostTime"`

	// <p>等待时长（依赖就绪到开始运行的等待耗时），单位：秒</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	WaitTime *string `json:"WaitTime,omitnil,omitempty" name:"WaitTime"`

	// <p>下发执行平台时间，单位：毫秒时间戳</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IssueTime *string `json:"IssueTime,omitnil,omitempty" name:"IssueTime"`

	// <p>时区</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TimeZone *string `json:"TimeZone,omitnil,omitempty" name:"TimeZone"`

	// <p>依赖上游任务ID列表。保留字段，暂时返回为[]</p><p>保留字段，暂时返回为[]</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DependOnList []*string `json:"DependOnList,omitnil,omitempty" name:"DependOnList"`

	// <p>运行参数</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RunParams *string `json:"RunParams,omitnil,omitempty" name:"RunParams"`

	// <p>任务扩展信息，包含脚本路径</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TaskTypeExtensions *string `json:"TaskTypeExtensions,omitnil,omitempty" name:"TaskTypeExtensions"`

	// <p>任务X坐标</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	LeftCoordinate *float64 `json:"LeftCoordinate,omitnil,omitempty" name:"LeftCoordinate"`

	// <p>任务Y坐标</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TopCoordinate *float64 `json:"TopCoordinate,omitnil,omitempty" name:"TopCoordinate"`

	// <p>重试次数</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RetryTimes *int64 `json:"RetryTimes,omitnil,omitempty" name:"RetryTimes"`

	// <p>工作流名称</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	WorkflowName *string `json:"WorkflowName,omitnil,omitempty" name:"WorkflowName"`

	// <p>重跑次数</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RerunTimes *int64 `json:"RerunTimes,omitnil,omitempty" name:"RerunTimes"`

	// <p>是否最新一次运行</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IsLatestRun *bool `json:"IsLatestRun,omitnil,omitempty" name:"IsLatestRun"`

	// <p>资源组信息列表</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ResourceGroupInfoList []*ResourceGroupInfo `json:"ResourceGroupInfoList,omitnil,omitempty" name:"ResourceGroupInfoList"`

	// <p>错误消息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ErrorMessage *string `json:"ErrorMessage,omitnil,omitempty" name:"ErrorMessage"`

	// <p>运行结果</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RunResult *string `json:"RunResult,omitnil,omitempty" name:"RunResult"`

	// <p>内嵌工作流任务运行详情（仅限 FOR_EACH 任务，其他任务类型不返回该字段）</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	InnerWorkflowTaskRun *InnerWorkflowTaskRun `json:"InnerWorkflowTaskRun,omitnil,omitempty" name:"InnerWorkflowTaskRun"`

	// <p>计划调度时间</p><p>参数格式：毫秒时间戳（UTC）</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ScheduledTime *string `json:"ScheduledTime,omitnil,omitempty" name:"ScheduledTime"`

	// <p>工作流调度文件到达方式配置</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	FileArrivalConfig *FileArrivalConfig `json:"FileArrivalConfig,omitnil,omitempty" name:"FileArrivalConfig"`

	// <p>任务输出参数（JSON 字符串）。物理任务来自执行平台 BatchDescribeJobMetaData 的 ParamJson，质量任务取 RunResult。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	OutputParams *string `json:"OutputParams,omitnil,omitempty" name:"OutputParams"`
}

// Predefined struct for user
type GetWorkspaceRequestParams struct {
	// <p>工作空间ID</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`
}

type GetWorkspaceRequest struct {
	*tchttp.BaseRequest
	
	// <p>工作空间ID</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`
}

func (r *GetWorkspaceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetWorkspaceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "WorkspaceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetWorkspaceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetWorkspaceResponseParams struct {
	// <p>工作空间详情</p>
	Data *GetWorkspaceRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetWorkspaceResponse struct {
	*tchttp.BaseResponse
	Response *GetWorkspaceResponseParams `json:"Response"`
}

func (r *GetWorkspaceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetWorkspaceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GetWorkspaceRsp struct {
	// 工作空间详情
	WorkspaceInfo *WorkspaceInfo `json:"WorkspaceInfo,omitnil,omitempty" name:"WorkspaceInfo"`
}

type GitRepoConfig struct {
	// <p>检出规则</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SparseCheckout *SparseCheckoutConfig `json:"SparseCheckout,omitnil,omitempty" name:"SparseCheckout"`

	// <p>Git 仓库地址</p>
	RepoUrl *string `json:"RepoUrl,omitnil,omitempty" name:"RepoUrl"`

	// <p>分支名</p>
	Branch *string `json:"Branch,omitnil,omitempty" name:"Branch"`

	// <p>关联的 gitAuth 配置名称</p>
	AuthConfigName *string `json:"AuthConfigName,omitnil,omitempty" name:"AuthConfigName"`
}

// Predefined struct for user
type GrantEntityPermissionRequestParams struct {
	// <p>工作空间ID</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>授权列表，最多100条</p>
	Grants []*PermissionGrantItem `json:"Grants,omitnil,omitempty" name:"Grants"`
}

type GrantEntityPermissionRequest struct {
	*tchttp.BaseRequest
	
	// <p>工作空间ID</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>授权列表，最多100条</p>
	Grants []*PermissionGrantItem `json:"Grants,omitnil,omitempty" name:"Grants"`
}

func (r *GrantEntityPermissionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GrantEntityPermissionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "WorkspaceId")
	delete(f, "Grants")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GrantEntityPermissionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GrantEntityPermissionResponseParams struct {
	// <p>响应数据</p>
	Data *GrantEntityPermissionRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GrantEntityPermissionResponse struct {
	*tchttp.BaseResponse
	Response *GrantEntityPermissionResponseParams `json:"Response"`
}

func (r *GrantEntityPermissionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GrantEntityPermissionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GrantEntityPermissionRsp struct {
	// 授权是否全部成功
	AllSuccess *bool `json:"AllSuccess,omitnil,omitempty" name:"AllSuccess"`

	// 授权失败的项
	FailedItems []*PermissionFailItem `json:"FailedItems,omitnil,omitempty" name:"FailedItems"`
}

type GroupUserInfo struct {
	// <p>用户UIN</p>
	UserUin *string `json:"UserUin,omitnil,omitempty" name:"UserUin"`

	// <p>用户名</p>
	UserName *string `json:"UserName,omitnil,omitempty" name:"UserName"`

	// <p>昵称</p>
	Nickname *string `json:"Nickname,omitnil,omitempty" name:"Nickname"`

	// <p>创建时间</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>更新时间</p>
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`
}

type Highlighting struct {
	// 名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 描述
	Comment *string `json:"Comment,omitnil,omitempty" name:"Comment"`

	// 片段
	TextFragments []*Fragment `json:"TextFragments,omitnil,omitempty" name:"TextFragments"`
}

type HighlightingInfo struct {
	// <p>资产名称</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AssetName *string `json:"AssetName,omitnil,omitempty" name:"AssetName"`

	// <p>资产全名</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	FullName *string `json:"FullName,omitnil,omitempty" name:"FullName"`

	// <p>描述</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Comment *string `json:"Comment,omitnil,omitempty" name:"Comment"`

	// <p>代码片段</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CodeFragments []*Fragment `json:"CodeFragments,omitnil,omitempty" name:"CodeFragments"`

	// <p>文本片段</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TextFragments []*Fragment `json:"TextFragments,omitnil,omitempty" name:"TextFragments"`

	// <p>标签(废弃)</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Tags []*TagInfo `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>标签</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TagFragments []*TagInfo `json:"TagFragments,omitnil,omitempty" name:"TagFragments"`

	// <p>别名高亮片段列表。使用场景：资产别名命中关键词时，返回带 <em></em> 标签的高亮片段供前端渲染</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AliasFragments []*string `json:"AliasFragments,omitnil,omitempty" name:"AliasFragments"`
}

type Index struct {
	// 字段键值类型
	// 注意：此字段可能返回 null，表示取不到有效值。
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 名称
	// 注意：此字段可能返回 null，表示取不到有效值。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 字段名称
	// 注意：此字段可能返回 null，表示取不到有效值。
	FieldNames []*string `json:"FieldNames,omitnil,omitempty" name:"FieldNames"`

	// 字段键值类型
	// 注意：此字段可能返回 null，表示取不到有效值。
	IndexType *string `json:"IndexType,omitnil,omitempty" name:"IndexType"`
}

type InnerWorkflowTaskBrief struct {
	// 任务ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 任务名称
	// 注意：此字段可能返回 null，表示取不到有效值。
	TaskName *string `json:"TaskName,omitnil,omitempty" name:"TaskName"`

	// 任务类型名称，请参考数据结构TaskType中TaskTypeName字段描述
	// 注意：此字段可能返回 null，表示取不到有效值。
	TaskTypeName *string `json:"TaskTypeName,omitnil,omitempty" name:"TaskTypeName"`
}

type InnerWorkflowTaskRun struct {
	// 当前页码
	// 注意：此字段可能返回 null，表示取不到有效值。
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// 每页大小
	// 注意：此字段可能返回 null，表示取不到有效值。
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// 总记录数
	// 注意：此字段可能返回 null，表示取不到有效值。
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 总页数
	// 注意：此字段可能返回 null，表示取不到有效值。
	TotalPageNumber *int64 `json:"TotalPageNumber,omitnil,omitempty" name:"TotalPageNumber"`

	// 迭代运行列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	Items []*InnerWorkflowTaskRunIteration `json:"Items,omitnil,omitempty" name:"Items"`

	// 迭代次数
	// 注意：此字段可能返回 null，表示取不到有效值。
	IterationCount *int64 `json:"IterationCount,omitnil,omitempty" name:"IterationCount"`

	// 失败次数
	// 注意：此字段可能返回 null，表示取不到有效值。
	FailureCount *int64 `json:"FailureCount,omitnil,omitempty" name:"FailureCount"`

	// 成功次数
	// 注意：此字段可能返回 null，表示取不到有效值。
	SuccessCount *int64 `json:"SuccessCount,omitnil,omitempty" name:"SuccessCount"`

	// 内嵌工作流ID，可通过 ListWorkflows 获取
	// 注意：此字段可能返回 null，表示取不到有效值。
	InnerWorkflowId *string `json:"InnerWorkflowId,omitnil,omitempty" name:"InnerWorkflowId"`

	// 内嵌任务ID，可通过 ListWorkflowTasks 获取
	// 注意：此字段可能返回 null，表示取不到有效值。
	InnerTaskId *string `json:"InnerTaskId,omitnil,omitempty" name:"InnerTaskId"`

	// 内嵌任务运行状态数量统计（实例业务枚举键值对列表）
	// 注意：此字段可能返回 null，表示取不到有效值。
	InnerTaskRunBizEnumInfos []*ScheduleBizEnumBrief `json:"InnerTaskRunBizEnumInfos,omitnil,omitempty" name:"InnerTaskRunBizEnumInfos"`
}

type InnerWorkflowTaskRunIteration struct {
	// <p>内嵌工作流运行ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	WorkflowRunId *string `json:"WorkflowRunId,omitnil,omitempty" name:"WorkflowRunId"`

	// <p>迭代序号</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IterationIndex *string `json:"IterationIndex,omitnil,omitempty" name:"IterationIndex"`

	// <p>运行开始时间，单位：毫秒时间戳</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RunStartTime *string `json:"RunStartTime,omitnil,omitempty" name:"RunStartTime"`

	// <p>运行结束时间，单位：毫秒时间戳</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RunEndTime *string `json:"RunEndTime,omitnil,omitempty" name:"RunEndTime"`

	// <p>运行状态（参考工作流运行状态枚举）</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RunState *string `json:"RunState,omitnil,omitempty" name:"RunState"`

	// <p>运行时长，单位：秒</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RunCostTime *string `json:"RunCostTime,omitnil,omitempty" name:"RunCostTime"`

	// <p>运行参数</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	WorkflowParams *string `json:"WorkflowParams,omitnil,omitempty" name:"WorkflowParams"`

	// <p>错误码</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ErrorCodeString *string `json:"ErrorCodeString,omitnil,omitempty" name:"ErrorCodeString"`

	// <p>内嵌工作流内部的任务运行</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	InnerTaskRun *InnerWorkflowTaskRunIterationBrief `json:"InnerTaskRun,omitnil,omitempty" name:"InnerTaskRun"`
}

type InnerWorkflowTaskRunIterationBrief struct {
	// <p>任务运行ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	WorkflowTaskRunId *string `json:"WorkflowTaskRunId,omitnil,omitempty" name:"WorkflowTaskRunId"`

	// <p>迭代序号</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IterationIndex *string `json:"IterationIndex,omitnil,omitempty" name:"IterationIndex"`

	// <p>运行开始时间，单位：毫秒时间戳</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RunStartTime *string `json:"RunStartTime,omitnil,omitempty" name:"RunStartTime"`

	// <p>运行结束时间，单位：毫秒时间戳</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RunEndTime *string `json:"RunEndTime,omitnil,omitempty" name:"RunEndTime"`

	// <p>运行状态</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RunState *string `json:"RunState,omitnil,omitempty" name:"RunState"`

	// <p>运行时长，单位：秒</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RunCostTime *string `json:"RunCostTime,omitnil,omitempty" name:"RunCostTime"`

	// <p>运行参数</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TaskParams *string `json:"TaskParams,omitnil,omitempty" name:"TaskParams"`

	// <p>错误码</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ErrorCodeString *string `json:"ErrorCodeString,omitnil,omitempty" name:"ErrorCodeString"`
}

type InnerWorkflowTaskRunListOption struct {
	// <p>分页页码，从 1 开始。非必填，默认 1</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// <p>每页大小。非必填，默认 10，取值范围 [10, 200]</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// <p>迭代运行状态，精确匹配。非必填，多选（多个值之间为 OR 关系）。</p><p>可填 SUCCESS / FAILED 等，具体参考本接口出参 InnerWorkflowTaskRunIteration.RunState 字段返回值。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RunStates []*string `json:"RunStates,omitnil,omitempty" name:"RunStates"`
}

type KVPair struct {
	// 键
	// 注意：此字段可能返回 null，表示取不到有效值。
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 值
	// 注意：此字段可能返回 null，表示取不到有效值。
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

// Predefined struct for user
type KillWorkflowRunRequestParams struct {
	// <p>工作空间ID，可通过 ListWorkspaces 获取。必填</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>工作流ID，可通过 ListWorkflows 获取。必填</p>
	WorkflowId *string `json:"WorkflowId,omitnil,omitempty" name:"WorkflowId"`

	// <p>待终止的工作流运行ID列表，可通过 ListWorkflowRuns 获取</p>
	WorkflowRunIds []*string `json:"WorkflowRunIds,omitnil,omitempty" name:"WorkflowRunIds"`

	// <p>是否终止该工作流下所有未进入终态的运行。非必填，默认 false</p>
	KillAllRuns *bool `json:"KillAllRuns,omitnil,omitempty" name:"KillAllRuns"`

	// <p>是否只终止处于准备中（Pending）状态的运行，即已获得并发、任务尚未开始下发的运行；不包含排队等待并发中的运行。非必填，默认 false。仅在未指定 WorkflowRunIds 且 KillAllRuns未指定 或为 false 时生效</p>
	OnlyKillPendingRuns *bool `json:"OnlyKillPendingRuns,omitnil,omitempty" name:"OnlyKillPendingRuns"`
}

type KillWorkflowRunRequest struct {
	*tchttp.BaseRequest
	
	// <p>工作空间ID，可通过 ListWorkspaces 获取。必填</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>工作流ID，可通过 ListWorkflows 获取。必填</p>
	WorkflowId *string `json:"WorkflowId,omitnil,omitempty" name:"WorkflowId"`

	// <p>待终止的工作流运行ID列表，可通过 ListWorkflowRuns 获取</p>
	WorkflowRunIds []*string `json:"WorkflowRunIds,omitnil,omitempty" name:"WorkflowRunIds"`

	// <p>是否终止该工作流下所有未进入终态的运行。非必填，默认 false</p>
	KillAllRuns *bool `json:"KillAllRuns,omitnil,omitempty" name:"KillAllRuns"`

	// <p>是否只终止处于准备中（Pending）状态的运行，即已获得并发、任务尚未开始下发的运行；不包含排队等待并发中的运行。非必填，默认 false。仅在未指定 WorkflowRunIds 且 KillAllRuns未指定 或为 false 时生效</p>
	OnlyKillPendingRuns *bool `json:"OnlyKillPendingRuns,omitnil,omitempty" name:"OnlyKillPendingRuns"`
}

func (r *KillWorkflowRunRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *KillWorkflowRunRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "WorkspaceId")
	delete(f, "WorkflowId")
	delete(f, "WorkflowRunIds")
	delete(f, "KillAllRuns")
	delete(f, "OnlyKillPendingRuns")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "KillWorkflowRunRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type KillWorkflowRunResponseParams struct {
	// <p>终止工作流的运行响应内容</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Data *AsyncActionRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type KillWorkflowRunResponse struct {
	*tchttp.BaseResponse
	Response *KillWorkflowRunResponseParams `json:"Response"`
}

func (r *KillWorkflowRunResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *KillWorkflowRunResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type Label struct {
	// 列名，可通过 GetTable 接口获取（返回 Table.Columns[].Name）
	ColumnName *string `json:"ColumnName,omitnil,omitempty" name:"ColumnName"`

	// 缺失值填充
	MissingValueImputation *string `json:"MissingValueImputation,omitnil,omitempty" name:"MissingValueImputation"`

	// 数据格式
	Format *string `json:"Format,omitnil,omitempty" name:"Format"`
}

type LabelBrief struct {
	// 标签名称
	// 注意：此字段可能返回 null，表示取不到有效值。
	LabelKey *string `json:"LabelKey,omitnil,omitempty" name:"LabelKey"`

	// 标签值
	// 注意：此字段可能返回 null，表示取不到有效值。
	LabelValue *string `json:"LabelValue,omitnil,omitempty" name:"LabelValue"`

	// 标签名称ID，可通过标签相关接口获取
	// 注意：此字段可能返回 null，表示取不到有效值。
	LabelKeyId *string `json:"LabelKeyId,omitnil,omitempty" name:"LabelKeyId"`

	// 标签值ID，可通过标签相关接口获取
	// 注意：此字段可能返回 null，表示取不到有效值。
	LabelValueId *string `json:"LabelValueId,omitnil,omitempty" name:"LabelValueId"`
}

// Predefined struct for user
type ListAnalysisSpacesRequestParams struct {
	// <p>工作空间 ID。可从当前 DataBuddy 工作空间上下文获取。</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>分析空间类型过滤，枚举值：1=普通空间（默认），2=临时分析空间；null/0 视为 1</p>
	SpaceType *int64 `json:"SpaceType,omitnil,omitempty" name:"SpaceType"`

	// <p>页码，从 1 开始；未传默认 1，显式传入必须大于等于 1。</p>
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// <p>每页数量；未传默认 10，显式传入必须在 10 到 200 之间。</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// <p>名称关键字</p>
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`

	// <p>分析空间id列表（通过listAnalysisSpace接口获取）</p>
	AnalysisSpaceIds []*string `json:"AnalysisSpaceIds,omitnil,omitempty" name:"AnalysisSpaceIds"`

	// <p>起始更新时间，毫秒时间戳</p>
	StartUpdateTime *int64 `json:"StartUpdateTime,omitnil,omitempty" name:"StartUpdateTime"`
}

type ListAnalysisSpacesRequest struct {
	*tchttp.BaseRequest
	
	// <p>工作空间 ID。可从当前 DataBuddy 工作空间上下文获取。</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>分析空间类型过滤，枚举值：1=普通空间（默认），2=临时分析空间；null/0 视为 1</p>
	SpaceType *int64 `json:"SpaceType,omitnil,omitempty" name:"SpaceType"`

	// <p>页码，从 1 开始；未传默认 1，显式传入必须大于等于 1。</p>
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// <p>每页数量；未传默认 10，显式传入必须在 10 到 200 之间。</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// <p>名称关键字</p>
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`

	// <p>分析空间id列表（通过listAnalysisSpace接口获取）</p>
	AnalysisSpaceIds []*string `json:"AnalysisSpaceIds,omitnil,omitempty" name:"AnalysisSpaceIds"`

	// <p>起始更新时间，毫秒时间戳</p>
	StartUpdateTime *int64 `json:"StartUpdateTime,omitnil,omitempty" name:"StartUpdateTime"`
}

func (r *ListAnalysisSpacesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListAnalysisSpacesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "WorkspaceId")
	delete(f, "SpaceType")
	delete(f, "PageNumber")
	delete(f, "PageSize")
	delete(f, "Keyword")
	delete(f, "AnalysisSpaceIds")
	delete(f, "StartUpdateTime")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ListAnalysisSpacesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ListAnalysisSpacesResponseParams struct {
	// <p>返回结果</p>
	Data *ListAnalysisSpacesRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ListAnalysisSpacesResponse struct {
	*tchttp.BaseResponse
	Response *ListAnalysisSpacesResponseParams `json:"Response"`
}

func (r *ListAnalysisSpacesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListAnalysisSpacesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ListAnalysisSpacesRsp struct {
	// 当前页码
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// 当前页大小
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// 满足条件的总条数
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 总页数
	TotalPageNumber *int64 `json:"TotalPageNumber,omitnil,omitempty" name:"TotalPageNumber"`

	// 分析空间列表
	Items []*AnalysisSpaceListItem `json:"Items,omitnil,omitempty" name:"Items"`
}

// Predefined struct for user
type ListCatalogNamesRequestParams struct {
	// <p>workspace唯一id，必填</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>最大结果条数，可选，默认10</p>
	MaxResults *string `json:"MaxResults,omitnil,omitempty" name:"MaxResults"`

	// <p>分页token信息(base64编码，包含offset、snapshotId等)</p>
	PageToken *string `json:"PageToken,omitnil,omitempty" name:"PageToken"`

	// <p>catalog类型，参考CatalogType(当前支持：TABLE、MODEL、VOLUME)，可选，不填默认查询所有类型</p>
	Types []*string `json:"Types,omitnil,omitempty" name:"Types"`

	// <p>数据目录来源筛选，取值参考CatalogSourceEnum(METALAKE/CONNECTION/SETATS)</p>
	CatalogSources []*string `json:"CatalogSources,omitnil,omitempty" name:"CatalogSources"`

	// 数据源连接ID，可选。传入后仅返回该数据源下的 catalog/database；不传则不做过滤，返回全部数据。
	ConnectionId *string `json:"ConnectionId,omitnil,omitempty" name:"ConnectionId"`
}

type ListCatalogNamesRequest struct {
	*tchttp.BaseRequest
	
	// <p>workspace唯一id，必填</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>最大结果条数，可选，默认10</p>
	MaxResults *string `json:"MaxResults,omitnil,omitempty" name:"MaxResults"`

	// <p>分页token信息(base64编码，包含offset、snapshotId等)</p>
	PageToken *string `json:"PageToken,omitnil,omitempty" name:"PageToken"`

	// <p>catalog类型，参考CatalogType(当前支持：TABLE、MODEL、VOLUME)，可选，不填默认查询所有类型</p>
	Types []*string `json:"Types,omitnil,omitempty" name:"Types"`

	// <p>数据目录来源筛选，取值参考CatalogSourceEnum(METALAKE/CONNECTION/SETATS)</p>
	CatalogSources []*string `json:"CatalogSources,omitnil,omitempty" name:"CatalogSources"`

	// 数据源连接ID，可选。传入后仅返回该数据源下的 catalog/database；不传则不做过滤，返回全部数据。
	ConnectionId *string `json:"ConnectionId,omitnil,omitempty" name:"ConnectionId"`
}

func (r *ListCatalogNamesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListCatalogNamesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "WorkspaceId")
	delete(f, "MaxResults")
	delete(f, "PageToken")
	delete(f, "Types")
	delete(f, "CatalogSources")
	delete(f, "ConnectionId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ListCatalogNamesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ListCatalogNamesResponseParams struct {
	// <p>返回结果</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Data *ListCatalogNamesRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ListCatalogNamesResponse struct {
	*tchttp.BaseResponse
	Response *ListCatalogNamesResponseParams `json:"Response"`
}

func (r *ListCatalogNamesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListCatalogNamesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ListCatalogNamesRsp struct {
	// 数据目录名列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	Items []*NameIdentifier `json:"Items,omitnil,omitempty" name:"Items"`

	// 下页分页token信息(base64编码，包含offset、snapshotId等)
	// 注意：此字段可能返回 null，表示取不到有效值。
	NextPageToken *string `json:"NextPageToken,omitnil,omitempty" name:"NextPageToken"`
}

// Predefined struct for user
type ListCatalogsRequestParams struct {
	// <p>工作空间唯一id</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>最大结果条数</p>
	MaxResults *int64 `json:"MaxResults,omitnil,omitempty" name:"MaxResults"`

	// <p>分页token</p>
	PageToken *string `json:"PageToken,omitnil,omitempty" name:"PageToken"`

	// <p>catalog类型，可填：TABLE、MODEL、VOLUME</p>
	Types []*string `json:"Types,omitnil,omitempty" name:"Types"`

	// <p>是否只返回当前工作空间有权限的，false时会额外返回当前用户有权限管理的catalog</p>
	CurrentWorkspaceOnly *bool `json:"CurrentWorkspaceOnly,omitnil,omitempty" name:"CurrentWorkspaceOnly"`

	// <p>数据获取选项，可选，控制是否返回权限信息及按权限过滤</p>
	FetchOption *FetchOption `json:"FetchOption,omitnil,omitempty" name:"FetchOption"`

	// 数据目录来源筛选（融合版新增字段），取值参考 CatalogSourceEnum。空数组或不传→只查tclake；["METALAKE"]→只查tclake；["CONNECTION"]→只查分析版ana_catalog；["METALAKE","CONNECTION"]→合并返回
	CatalogSources []*string `json:"CatalogSources,omitnil,omitempty" name:"CatalogSources"`

	// 数据源连接ID，可选。传入后仅返回该数据源下的 catalog/database；不传则不做过滤，返回全部数据。
	ConnectionId *string `json:"ConnectionId,omitnil,omitempty" name:"ConnectionId"`
}

type ListCatalogsRequest struct {
	*tchttp.BaseRequest
	
	// <p>工作空间唯一id</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>最大结果条数</p>
	MaxResults *int64 `json:"MaxResults,omitnil,omitempty" name:"MaxResults"`

	// <p>分页token</p>
	PageToken *string `json:"PageToken,omitnil,omitempty" name:"PageToken"`

	// <p>catalog类型，可填：TABLE、MODEL、VOLUME</p>
	Types []*string `json:"Types,omitnil,omitempty" name:"Types"`

	// <p>是否只返回当前工作空间有权限的，false时会额外返回当前用户有权限管理的catalog</p>
	CurrentWorkspaceOnly *bool `json:"CurrentWorkspaceOnly,omitnil,omitempty" name:"CurrentWorkspaceOnly"`

	// <p>数据获取选项，可选，控制是否返回权限信息及按权限过滤</p>
	FetchOption *FetchOption `json:"FetchOption,omitnil,omitempty" name:"FetchOption"`

	// 数据目录来源筛选（融合版新增字段），取值参考 CatalogSourceEnum。空数组或不传→只查tclake；["METALAKE"]→只查tclake；["CONNECTION"]→只查分析版ana_catalog；["METALAKE","CONNECTION"]→合并返回
	CatalogSources []*string `json:"CatalogSources,omitnil,omitempty" name:"CatalogSources"`

	// 数据源连接ID，可选。传入后仅返回该数据源下的 catalog/database；不传则不做过滤，返回全部数据。
	ConnectionId *string `json:"ConnectionId,omitnil,omitempty" name:"ConnectionId"`
}

func (r *ListCatalogsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListCatalogsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "WorkspaceId")
	delete(f, "MaxResults")
	delete(f, "PageToken")
	delete(f, "Types")
	delete(f, "CurrentWorkspaceOnly")
	delete(f, "FetchOption")
	delete(f, "CatalogSources")
	delete(f, "ConnectionId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ListCatalogsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ListCatalogsResponseParams struct {
	// <p>操作结果</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Data *ListCatalogsRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ListCatalogsResponse struct {
	*tchttp.BaseResponse
	Response *ListCatalogsResponseParams `json:"Response"`
}

func (r *ListCatalogsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListCatalogsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ListCatalogsRsp struct {
	// 数据目录列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	Items []*Catalog `json:"Items,omitnil,omitempty" name:"Items"`

	// 下页分页token
	// 注意：此字段可能返回 null，表示取不到有效值。
	NextPageToken *string `json:"NextPageToken,omitnil,omitempty" name:"NextPageToken"`
}

// Predefined struct for user
type ListConsoleGroupUsersRequestParams struct {
	// <p>用户组 ID，可通过 ListConsoleGroups 接口获取</p>
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// <p>用户名称或 UIN 模糊匹配</p>
	UserKeyword *string `json:"UserKeyword,omitnil,omitempty" name:"UserKeyword"`

	// <p>通过 UIN 批量查询用户信息</p>
	UserUins []*string `json:"UserUins,omitnil,omitempty" name:"UserUins"`

	// <p>多字段排序，如 [{Name: &#39;CreateTime&#39;, Direction: &#39;Desc&#39;}, {Name: &#39;UserName&#39;, Direction: &#39;Asc&#39;}]，默认按创建时间降序</p>
	OrderBys []*OrderBy `json:"OrderBys,omitnil,omitempty" name:"OrderBys"`

	// <p>页码，从1开始，默认1</p>
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// <p>每页大小，默认10，最小10，最大100</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`
}

type ListConsoleGroupUsersRequest struct {
	*tchttp.BaseRequest
	
	// <p>用户组 ID，可通过 ListConsoleGroups 接口获取</p>
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// <p>用户名称或 UIN 模糊匹配</p>
	UserKeyword *string `json:"UserKeyword,omitnil,omitempty" name:"UserKeyword"`

	// <p>通过 UIN 批量查询用户信息</p>
	UserUins []*string `json:"UserUins,omitnil,omitempty" name:"UserUins"`

	// <p>多字段排序，如 [{Name: &#39;CreateTime&#39;, Direction: &#39;Desc&#39;}, {Name: &#39;UserName&#39;, Direction: &#39;Asc&#39;}]，默认按创建时间降序</p>
	OrderBys []*OrderBy `json:"OrderBys,omitnil,omitempty" name:"OrderBys"`

	// <p>页码，从1开始，默认1</p>
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// <p>每页大小，默认10，最小10，最大100</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`
}

func (r *ListConsoleGroupUsersRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListConsoleGroupUsersRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GroupId")
	delete(f, "UserKeyword")
	delete(f, "UserUins")
	delete(f, "OrderBys")
	delete(f, "PageNumber")
	delete(f, "PageSize")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ListConsoleGroupUsersRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ListConsoleGroupUsersResponseParams struct {
	// <p>返回结果</p>
	Data *ListConsoleGroupUsersRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ListConsoleGroupUsersResponse struct {
	*tchttp.BaseResponse
	Response *ListConsoleGroupUsersResponseParams `json:"Response"`
}

func (r *ListConsoleGroupUsersResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListConsoleGroupUsersResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ListConsoleGroupUsersRsp struct {
	// 用户组成员列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	Items []*ConsoleGroupUserInfo `json:"Items,omitnil,omitempty" name:"Items"`

	// 当前页码
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// 每页大小
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// 总记录数
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 总页数
	TotalPageNumber *int64 `json:"TotalPageNumber,omitnil,omitempty" name:"TotalPageNumber"`
}

// Predefined struct for user
type ListConsoleGroupsRequestParams struct {
	// <p>页码，从1开始，默认1</p>
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// <p>每页大小，默认10，最小10，最大100</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// <p>通过用户组ID批量查询；用户组ID可通过 ListConsoleGroups 接口获取</p>
	GroupIds []*string `json:"GroupIds,omitnil,omitempty" name:"GroupIds"`

	// <p>用户组名称模糊匹配</p>
	GroupKeyword *string `json:"GroupKeyword,omitnil,omitempty" name:"GroupKeyword"`

	// <p>多字段排序，如 [{Name: &#39;CreateTime&#39;, Direction: &#39;Desc&#39;}, {Name: &#39;UserName&#39;, Direction: &#39;Asc&#39;}]，默认按创建时间降序</p>
	OrderBys []*OrderBy `json:"OrderBys,omitnil,omitempty" name:"OrderBys"`
}

type ListConsoleGroupsRequest struct {
	*tchttp.BaseRequest
	
	// <p>页码，从1开始，默认1</p>
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// <p>每页大小，默认10，最小10，最大100</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// <p>通过用户组ID批量查询；用户组ID可通过 ListConsoleGroups 接口获取</p>
	GroupIds []*string `json:"GroupIds,omitnil,omitempty" name:"GroupIds"`

	// <p>用户组名称模糊匹配</p>
	GroupKeyword *string `json:"GroupKeyword,omitnil,omitempty" name:"GroupKeyword"`

	// <p>多字段排序，如 [{Name: &#39;CreateTime&#39;, Direction: &#39;Desc&#39;}, {Name: &#39;UserName&#39;, Direction: &#39;Asc&#39;}]，默认按创建时间降序</p>
	OrderBys []*OrderBy `json:"OrderBys,omitnil,omitempty" name:"OrderBys"`
}

func (r *ListConsoleGroupsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListConsoleGroupsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "PageNumber")
	delete(f, "PageSize")
	delete(f, "GroupIds")
	delete(f, "GroupKeyword")
	delete(f, "OrderBys")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ListConsoleGroupsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ListConsoleGroupsResponseParams struct {
	// <p>返回结果</p>
	Data *ListConsoleGroupsRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ListConsoleGroupsResponse struct {
	*tchttp.BaseResponse
	Response *ListConsoleGroupsResponseParams `json:"Response"`
}

func (r *ListConsoleGroupsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListConsoleGroupsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ListConsoleGroupsRsp struct {
	// 用户组列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	Items []*ConsoleGroupInfo `json:"Items,omitnil,omitempty" name:"Items"`

	// 当前页码
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// 每页大小
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// 总记录数
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 总页数
	TotalPageNumber *int64 `json:"TotalPageNumber,omitnil,omitempty" name:"TotalPageNumber"`
}

// Predefined struct for user
type ListConsoleRolesRequestParams struct {
	// <p>页码，从1开始，默认1</p>
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// <p>每页大小，默认10，最小10，最大100</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// <p>角色名称或描述模糊匹配</p>
	RoleKeyword *string `json:"RoleKeyword,omitnil,omitempty" name:"RoleKeyword"`
}

type ListConsoleRolesRequest struct {
	*tchttp.BaseRequest
	
	// <p>页码，从1开始，默认1</p>
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// <p>每页大小，默认10，最小10，最大100</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// <p>角色名称或描述模糊匹配</p>
	RoleKeyword *string `json:"RoleKeyword,omitnil,omitempty" name:"RoleKeyword"`
}

func (r *ListConsoleRolesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListConsoleRolesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "PageNumber")
	delete(f, "PageSize")
	delete(f, "RoleKeyword")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ListConsoleRolesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ListConsoleRolesResponseParams struct {
	// <p>返回结果</p>
	Data *ListConsoleRolesRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ListConsoleRolesResponse struct {
	*tchttp.BaseResponse
	Response *ListConsoleRolesResponseParams `json:"Response"`
}

func (r *ListConsoleRolesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListConsoleRolesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ListConsoleRolesRsp struct {
	// 角色列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	Items []*ConsoleRoleInfo `json:"Items,omitnil,omitempty" name:"Items"`

	// 当前页码
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// 每页大小
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// 总记录数
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 总页数
	TotalPageNumber *int64 `json:"TotalPageNumber,omitnil,omitempty" name:"TotalPageNumber"`
}

// Predefined struct for user
type ListConsoleUsersRequestParams struct {
	// <p>页码，从1开始，默认1</p>
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// <p>每页大小，默认10，最小10，最大100</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// <p>用户名称与 UIN 模糊匹配</p>
	UserKeyword *string `json:"UserKeyword,omitnil,omitempty" name:"UserKeyword"`

	// <p>用于过滤角色关联的用户</p><p>枚举值：</p><ul><li>2001： 控制台管理员</li><li>2002： 控制台成员</li></ul><p>可通过 ListConsoleRoles 接口获取</p>
	RoleIds []*string `json:"RoleIds,omitnil,omitempty" name:"RoleIds"`

	// <p>多字段排序，如 [{Name: &#39;CreateTime&#39;, Direction: &#39;Desc&#39;}, {Name: &#39;UserName&#39;, Direction: &#39;Asc&#39;}]，默认按创建时间降序</p>
	OrderBys []*OrderBy `json:"OrderBys,omitnil,omitempty" name:"OrderBys"`
}

type ListConsoleUsersRequest struct {
	*tchttp.BaseRequest
	
	// <p>页码，从1开始，默认1</p>
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// <p>每页大小，默认10，最小10，最大100</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// <p>用户名称与 UIN 模糊匹配</p>
	UserKeyword *string `json:"UserKeyword,omitnil,omitempty" name:"UserKeyword"`

	// <p>用于过滤角色关联的用户</p><p>枚举值：</p><ul><li>2001： 控制台管理员</li><li>2002： 控制台成员</li></ul><p>可通过 ListConsoleRoles 接口获取</p>
	RoleIds []*string `json:"RoleIds,omitnil,omitempty" name:"RoleIds"`

	// <p>多字段排序，如 [{Name: &#39;CreateTime&#39;, Direction: &#39;Desc&#39;}, {Name: &#39;UserName&#39;, Direction: &#39;Asc&#39;}]，默认按创建时间降序</p>
	OrderBys []*OrderBy `json:"OrderBys,omitnil,omitempty" name:"OrderBys"`
}

func (r *ListConsoleUsersRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListConsoleUsersRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "PageNumber")
	delete(f, "PageSize")
	delete(f, "UserKeyword")
	delete(f, "RoleIds")
	delete(f, "OrderBys")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ListConsoleUsersRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ListConsoleUsersResponseParams struct {
	// <p>控制台用户列表</p>
	Data *ListConsoleUsersRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ListConsoleUsersResponse struct {
	*tchttp.BaseResponse
	Response *ListConsoleUsersResponseParams `json:"Response"`
}

func (r *ListConsoleUsersResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListConsoleUsersResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ListConsoleUsersRsp struct {
	// 用户列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	Items []*ConsoleUserInfo `json:"Items,omitnil,omitempty" name:"Items"`

	// 当前页码
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// 每页大小
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// 总记录数
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 总页数
	TotalPageNumber *int64 `json:"TotalPageNumber,omitnil,omitempty" name:"TotalPageNumber"`
}

// Predefined struct for user
type ListEntityPermissionScopesRequestParams struct {
	// <p>实体类型</p><p>枚举值：</p><ul><li>WORKFLOW： 工作流</li><li>FOLDER： 文件夹</li><li>FILE： 文件</li><li>DASHBOARD： 仪表盘</li><li>COMPUTE_RESOURCE： 计算资源</li><li>NOTEBOOK_FILE： Notebook</li><li>SQL_FILE： SQL</li><li>JOB： 离线接入</li><li>CONNECTION： 数据连接</li><li>SCIENCE_EXPERIENCE： 模型实验</li><li>SCIENCE_ML_SERVER： 模型服务</li><li>CHAT_BI： 智能分析空间</li><li>STREAM_TASK： 实时接入</li><li>METRIC： 指标</li><li>AGENT： 智能体</li><li>DATABUDDY_BUSINESS_SPACE： Databuddy业务空间</li><li>SEMANTIC_MODEL： 语义模型</li><li>KNOWLEDGE_BASE： 知识库</li></ul>
	EntityType *string `json:"EntityType,omitnil,omitempty" name:"EntityType"`

	// <p>工作空间ID(建议传)</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`
}

type ListEntityPermissionScopesRequest struct {
	*tchttp.BaseRequest
	
	// <p>实体类型</p><p>枚举值：</p><ul><li>WORKFLOW： 工作流</li><li>FOLDER： 文件夹</li><li>FILE： 文件</li><li>DASHBOARD： 仪表盘</li><li>COMPUTE_RESOURCE： 计算资源</li><li>NOTEBOOK_FILE： Notebook</li><li>SQL_FILE： SQL</li><li>JOB： 离线接入</li><li>CONNECTION： 数据连接</li><li>SCIENCE_EXPERIENCE： 模型实验</li><li>SCIENCE_ML_SERVER： 模型服务</li><li>CHAT_BI： 智能分析空间</li><li>STREAM_TASK： 实时接入</li><li>METRIC： 指标</li><li>AGENT： 智能体</li><li>DATABUDDY_BUSINESS_SPACE： Databuddy业务空间</li><li>SEMANTIC_MODEL： 语义模型</li><li>KNOWLEDGE_BASE： 知识库</li></ul>
	EntityType *string `json:"EntityType,omitnil,omitempty" name:"EntityType"`

	// <p>工作空间ID(建议传)</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`
}

func (r *ListEntityPermissionScopesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListEntityPermissionScopesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "EntityType")
	delete(f, "WorkspaceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ListEntityPermissionScopesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ListEntityPermissionScopesResponseParams struct {
	// <p>返回结果</p>
	Data *ListEntityPermissionScopesRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ListEntityPermissionScopesResponse struct {
	*tchttp.BaseResponse
	Response *ListEntityPermissionScopesResponseParams `json:"Response"`
}

func (r *ListEntityPermissionScopesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListEntityPermissionScopesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ListEntityPermissionScopesRsp struct {
	// 可授权的权限类型列表
	Permissions []*string `json:"Permissions,omitnil,omitempty" name:"Permissions"`
}

// Predefined struct for user
type ListEntityPermissionsRequestParams struct {
	// <p>工作空间ID</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>实体ID，目标资源的唯一标识，与 EntityType 对应；可通过对应资源类型的列表接口获取，如工作流可通过 ListWorkflows、文件/文件夹可通过 ListFiles、数据连接可通过 ListConnections、仪表盘可通过 ListDashboards、计算资源可通过 ListComputes、离线接入任务可通过 ListBatchIngestionTasks 获取。</p>
	EntityId *string `json:"EntityId,omitnil,omitempty" name:"EntityId"`

	// <p>实体类型。取值范围可通过 ListEntityTypeMetas 接口查询（返回当前工作空间支持的全部实体类型），常见取值如 WORKFLOW（工作流）、FOLDER（文件夹）、FILE（文件）、DASHBOARD（仪表盘）等。</p><p>传入取值范围外的类型时，接口返回空列表而非报错。</p>
	EntityType *string `json:"EntityType,omitnil,omitempty" name:"EntityType"`

	// <p>页码，默认1，小于1时按1处理</p>
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// <p>每页数量，默认10，取值范围为 [10,200]，越界时自动收敛到边界值</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`
}

type ListEntityPermissionsRequest struct {
	*tchttp.BaseRequest
	
	// <p>工作空间ID</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>实体ID，目标资源的唯一标识，与 EntityType 对应；可通过对应资源类型的列表接口获取，如工作流可通过 ListWorkflows、文件/文件夹可通过 ListFiles、数据连接可通过 ListConnections、仪表盘可通过 ListDashboards、计算资源可通过 ListComputes、离线接入任务可通过 ListBatchIngestionTasks 获取。</p>
	EntityId *string `json:"EntityId,omitnil,omitempty" name:"EntityId"`

	// <p>实体类型。取值范围可通过 ListEntityTypeMetas 接口查询（返回当前工作空间支持的全部实体类型），常见取值如 WORKFLOW（工作流）、FOLDER（文件夹）、FILE（文件）、DASHBOARD（仪表盘）等。</p><p>传入取值范围外的类型时，接口返回空列表而非报错。</p>
	EntityType *string `json:"EntityType,omitnil,omitempty" name:"EntityType"`

	// <p>页码，默认1，小于1时按1处理</p>
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// <p>每页数量，默认10，取值范围为 [10,200]，越界时自动收敛到边界值</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`
}

func (r *ListEntityPermissionsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListEntityPermissionsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "WorkspaceId")
	delete(f, "EntityId")
	delete(f, "EntityType")
	delete(f, "PageNumber")
	delete(f, "PageSize")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ListEntityPermissionsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ListEntityPermissionsResponseParams struct {
	// <p>查询实体已授权列表返回结果</p>
	Data *ListEntityPermissionsRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ListEntityPermissionsResponse struct {
	*tchttp.BaseResponse
	Response *ListEntityPermissionsResponseParams `json:"Response"`
}

func (r *ListEntityPermissionsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListEntityPermissionsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ListEntityPermissionsRsp struct {
	// 权限授予列表
	Items []*PermissionGrant `json:"Items,omitnil,omitempty" name:"Items"`

	// 当前页码
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// 每页条数
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// 总条数
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 总页数
	TotalPageNumber *int64 `json:"TotalPageNumber,omitnil,omitempty" name:"TotalPageNumber"`
}

// Predefined struct for user
type ListEntityTypeMetasRequestParams struct {
	// <p>工作空间ID</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>场景类型</p><p>枚举值：</p><ul><li>0： 未指定（默认，返回空）</li><li>1： 文件系统场景</li><li>2： 最近使用场景</li><li>3： 搜索场景</li><li>4： 收藏场景</li></ul>
	SceneType *int64 `json:"SceneType,omitnil,omitempty" name:"SceneType"`
}

type ListEntityTypeMetasRequest struct {
	*tchttp.BaseRequest
	
	// <p>工作空间ID</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>场景类型</p><p>枚举值：</p><ul><li>0： 未指定（默认，返回空）</li><li>1： 文件系统场景</li><li>2： 最近使用场景</li><li>3： 搜索场景</li><li>4： 收藏场景</li></ul>
	SceneType *int64 `json:"SceneType,omitnil,omitempty" name:"SceneType"`
}

func (r *ListEntityTypeMetasRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListEntityTypeMetasRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "WorkspaceId")
	delete(f, "SceneType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ListEntityTypeMetasRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ListEntityTypeMetasResponseParams struct {
	// <p>查询实体类型元数据返回结果</p>
	Data *ListEntityTypeMetasRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ListEntityTypeMetasResponse struct {
	*tchttp.BaseResponse
	Response *ListEntityTypeMetasResponseParams `json:"Response"`
}

func (r *ListEntityTypeMetasResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListEntityTypeMetasResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ListEntityTypeMetasRsp struct {
	// 实体类型元数据列表
	Items []*EntityTypeMeta `json:"Items,omitnil,omitempty" name:"Items"`
}

type ListFeatureTableResp struct {
	// 总数
	// 注意：此字段可能返回 null，表示取不到有效值。
	TotalCount *string `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 返回列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	Items []*FeatureTable `json:"Items,omitnil,omitempty" name:"Items"`

	// 下一页token，为空表示没有更多数据
	// 注意：此字段可能返回 null，表示取不到有效值。
	NextPageToken *string `json:"NextPageToken,omitnil,omitempty" name:"NextPageToken"`
}

// Predefined struct for user
type ListFeatureTablesRequestParams struct {
	// <p>工作空间ID</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>关键字</p>
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`

	// <p>Catalog目录列表</p>
	CatalogNames []*string `json:"CatalogNames,omitnil,omitempty" name:"CatalogNames"`

	// <p>标签列表</p>
	Tags []*string `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>我负责的</p>
	OwnerMe *bool `json:"OwnerMe,omitnil,omitempty" name:"OwnerMe"`

	// <p>最大结果条数，可选，取值1～50</p>
	MaxResults *int64 `json:"MaxResults,omitnil,omitempty" name:"MaxResults"`

	// <p>分页token信息(base64编码)，可选</p>
	PageToken *string `json:"PageToken,omitnil,omitempty" name:"PageToken"`

	// <p>排序，Name(CreateTime/ModifiedTime), Direction(Desc/Asc)</p>
	OrderBys []*OrderBy `json:"OrderBys,omitnil,omitempty" name:"OrderBys"`
}

type ListFeatureTablesRequest struct {
	*tchttp.BaseRequest
	
	// <p>工作空间ID</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>关键字</p>
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`

	// <p>Catalog目录列表</p>
	CatalogNames []*string `json:"CatalogNames,omitnil,omitempty" name:"CatalogNames"`

	// <p>标签列表</p>
	Tags []*string `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>我负责的</p>
	OwnerMe *bool `json:"OwnerMe,omitnil,omitempty" name:"OwnerMe"`

	// <p>最大结果条数，可选，取值1～50</p>
	MaxResults *int64 `json:"MaxResults,omitnil,omitempty" name:"MaxResults"`

	// <p>分页token信息(base64编码)，可选</p>
	PageToken *string `json:"PageToken,omitnil,omitempty" name:"PageToken"`

	// <p>排序，Name(CreateTime/ModifiedTime), Direction(Desc/Asc)</p>
	OrderBys []*OrderBy `json:"OrderBys,omitnil,omitempty" name:"OrderBys"`
}

func (r *ListFeatureTablesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListFeatureTablesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "WorkspaceId")
	delete(f, "Keyword")
	delete(f, "CatalogNames")
	delete(f, "Tags")
	delete(f, "OwnerMe")
	delete(f, "MaxResults")
	delete(f, "PageToken")
	delete(f, "OrderBys")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ListFeatureTablesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ListFeatureTablesResponseParams struct {
	// <p>返回信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Data *ListFeatureTableResp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ListFeatureTablesResponse struct {
	*tchttp.BaseResponse
	Response *ListFeatureTablesResponseParams `json:"Response"`
}

func (r *ListFeatureTablesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListFeatureTablesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ListFilesRequestParams struct {
	// <p>工作空间id</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>父目录，不填默认查询根节点</p>
	Parent *FolderLocator `json:"Parent,omitnil,omitempty" name:"Parent"`

	// <p>按文件类型过滤</p>
	FileTypes []*string `json:"FileTypes,omitnil,omitempty" name:"FileTypes"`

	// <p>文件名模糊匹配</p>
	NameKeyword *string `json:"NameKeyword,omitnil,omitempty" name:"NameKeyword"`

	// <p>按所有者UIN过滤，多值为或关系</p>
	OwnerUserUins []*string `json:"OwnerUserUins,omitnil,omitempty" name:"OwnerUserUins"`

	// <p>是否只列出文件夹，默认 false</p>
	OnlyFolder *bool `json:"OnlyFolder,omitnil,omitempty" name:"OnlyFolder"`

	// <p>排序字段列表，如创建时间 [{Name: &#39;CreateTime&#39;, Direction: &#39;DESC&#39;}]，文件名称 [{Name: &#39;Name&#39;, Direction: &#39;ASC&#39;}]</p>
	OrderBys []*OrderBy `json:"OrderBys,omitnil,omitempty" name:"OrderBys"`

	// <p>页码，默认1，最小值1</p>
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// <p>每页条数，默认10，最小值10，最大值100</p><p>取值范围：[10, 100]</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`
}

type ListFilesRequest struct {
	*tchttp.BaseRequest
	
	// <p>工作空间id</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>父目录，不填默认查询根节点</p>
	Parent *FolderLocator `json:"Parent,omitnil,omitempty" name:"Parent"`

	// <p>按文件类型过滤</p>
	FileTypes []*string `json:"FileTypes,omitnil,omitempty" name:"FileTypes"`

	// <p>文件名模糊匹配</p>
	NameKeyword *string `json:"NameKeyword,omitnil,omitempty" name:"NameKeyword"`

	// <p>按所有者UIN过滤，多值为或关系</p>
	OwnerUserUins []*string `json:"OwnerUserUins,omitnil,omitempty" name:"OwnerUserUins"`

	// <p>是否只列出文件夹，默认 false</p>
	OnlyFolder *bool `json:"OnlyFolder,omitnil,omitempty" name:"OnlyFolder"`

	// <p>排序字段列表，如创建时间 [{Name: &#39;CreateTime&#39;, Direction: &#39;DESC&#39;}]，文件名称 [{Name: &#39;Name&#39;, Direction: &#39;ASC&#39;}]</p>
	OrderBys []*OrderBy `json:"OrderBys,omitnil,omitempty" name:"OrderBys"`

	// <p>页码，默认1，最小值1</p>
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// <p>每页条数，默认10，最小值10，最大值100</p><p>取值范围：[10, 100]</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`
}

func (r *ListFilesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListFilesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "WorkspaceId")
	delete(f, "Parent")
	delete(f, "FileTypes")
	delete(f, "NameKeyword")
	delete(f, "OwnerUserUins")
	delete(f, "OnlyFolder")
	delete(f, "OrderBys")
	delete(f, "PageNumber")
	delete(f, "PageSize")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ListFilesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ListFilesResponseParams struct {
	// <p>文件列表结果</p>
	Data *ListFilesRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ListFilesResponse struct {
	*tchttp.BaseResponse
	Response *ListFilesResponseParams `json:"Response"`
}

func (r *ListFilesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListFilesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ListFilesRsp struct {
	// <p>文件/文件夹节点列表</p>
	Items []*FileNode `json:"Items,omitnil,omitempty" name:"Items"`

	// <p>当前页码</p>
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// <p>每页条数</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// <p>总条数</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>总页数</p>
	TotalPageNumber *int64 `json:"TotalPageNumber,omitnil,omitempty" name:"TotalPageNumber"`
}

type ListLocationItem struct {
	// 存储位置详情
	Location *LocationInfo `json:"Location,omitnil,omitempty" name:"Location"`

	// COS 文件事件订阅明细（未订阅时为空，非空即已订阅）
	FileEventSubscription *CosEventSubscription `json:"FileEventSubscription,omitnil,omitempty" name:"FileEventSubscription"`
}

// Predefined struct for user
type ListLocationsRequestParams struct {
	// <p>调用时所在workspace唯一id，必填</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>存储位置名匹配模式，支持SQL LIKE语法</p>
	LocationNamePattern *string `json:"LocationNamePattern,omitnil,omitempty" name:"LocationNamePattern"`

	// <p>是否基于快照分页</p>
	SnapshotBased *bool `json:"SnapshotBased,omitnil,omitempty" name:"SnapshotBased"`

	// <p>快照ID，首次查询时不传，后续传入上一次 ListLocations 响应返回的 SnapshotId</p>
	SnapshotId *string `json:"SnapshotId,omitnil,omitempty" name:"SnapshotId"`

	// <p>页码，从1开始，可选，默认1</p>
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// <p>每页大小，默认10，取值范围 1~500</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`
}

type ListLocationsRequest struct {
	*tchttp.BaseRequest
	
	// <p>调用时所在workspace唯一id，必填</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>存储位置名匹配模式，支持SQL LIKE语法</p>
	LocationNamePattern *string `json:"LocationNamePattern,omitnil,omitempty" name:"LocationNamePattern"`

	// <p>是否基于快照分页</p>
	SnapshotBased *bool `json:"SnapshotBased,omitnil,omitempty" name:"SnapshotBased"`

	// <p>快照ID，首次查询时不传，后续传入上一次 ListLocations 响应返回的 SnapshotId</p>
	SnapshotId *string `json:"SnapshotId,omitnil,omitempty" name:"SnapshotId"`

	// <p>页码，从1开始，可选，默认1</p>
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// <p>每页大小，默认10，取值范围 1~500</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`
}

func (r *ListLocationsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListLocationsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "WorkspaceId")
	delete(f, "LocationNamePattern")
	delete(f, "SnapshotBased")
	delete(f, "SnapshotId")
	delete(f, "PageNumber")
	delete(f, "PageSize")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ListLocationsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ListLocationsResponseParams struct {
	// <p>返回结果</p>
	Data *ListLocationsRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ListLocationsResponse struct {
	*tchttp.BaseResponse
	Response *ListLocationsResponseParams `json:"Response"`
}

func (r *ListLocationsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListLocationsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ListLocationsRsp struct {
	// 存储位置详情列表（Deprecated: 请使用 Items，平铺含订阅状态；前端切换完成后移除）
	Locations []*LocationInfo `json:"Locations,omitnil,omitempty" name:"Locations"`

	// 结果总条数
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 快照ID
	SnapshotId *string `json:"SnapshotId,omitnil,omitempty" name:"SnapshotId"`

	// 存储位置 + 订阅平铺列表（与 Locations 同序同长，前端优先使用本字段）；订阅状态判断：FileEventSubscription 非空即已开启
	Items []*ListLocationItem `json:"Items,omitnil,omitempty" name:"Items"`

	// 当前页码，与请求 PageNumber 一致，从1开始；请求未设置时回填默认值1
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// 当前页大小，与请求 PageSize 一致；请求未设置时回填默认值10
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`
}

// Predefined struct for user
type ListModelsRequestParams struct {
	// <p>数据目录名称</p>
	CatalogName *string `json:"CatalogName,omitnil,omitempty" name:"CatalogName"`

	// <p>schema名称</p>
	SchemaName *string `json:"SchemaName,omitnil,omitempty" name:"SchemaName"`

	// <p>最大结果条数，默认10，取值1~10000</p>
	MaxResults *int64 `json:"MaxResults,omitnil,omitempty" name:"MaxResults"`

	// <p>调用时所在workspace唯一id</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>分页信息</p>
	PageToken *string `json:"PageToken,omitnil,omitempty" name:"PageToken"`

	// <p>数据获取选项，可选，控制是否返回权限信息及按权限过滤</p>
	FetchOption *FetchOption `json:"FetchOption,omitnil,omitempty" name:"FetchOption"`
}

type ListModelsRequest struct {
	*tchttp.BaseRequest
	
	// <p>数据目录名称</p>
	CatalogName *string `json:"CatalogName,omitnil,omitempty" name:"CatalogName"`

	// <p>schema名称</p>
	SchemaName *string `json:"SchemaName,omitnil,omitempty" name:"SchemaName"`

	// <p>最大结果条数，默认10，取值1~10000</p>
	MaxResults *int64 `json:"MaxResults,omitnil,omitempty" name:"MaxResults"`

	// <p>调用时所在workspace唯一id</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>分页信息</p>
	PageToken *string `json:"PageToken,omitnil,omitempty" name:"PageToken"`

	// <p>数据获取选项，可选，控制是否返回权限信息及按权限过滤</p>
	FetchOption *FetchOption `json:"FetchOption,omitnil,omitempty" name:"FetchOption"`
}

func (r *ListModelsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListModelsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "CatalogName")
	delete(f, "SchemaName")
	delete(f, "MaxResults")
	delete(f, "WorkspaceId")
	delete(f, "PageToken")
	delete(f, "FetchOption")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ListModelsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ListModelsResponseParams struct {
	// <p>返回信息</p>
	Data *ListModelsRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ListModelsResponse struct {
	*tchttp.BaseResponse
	Response *ListModelsResponseParams `json:"Response"`
}

func (r *ListModelsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListModelsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ListModelsRsp struct {
	// 模型列表
	Items []*ModelInfo `json:"Items,omitnil,omitempty" name:"Items"`

	// 总数量
	TotalCount *string `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 分页令牌
	NextPageToken *string `json:"NextPageToken,omitnil,omitempty" name:"NextPageToken"`
}

type ListPartition struct {
	// 分区名
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 分区列表
	List []*Literal `json:"List,omitnil,omitempty" name:"List"`

	// 属性
	Properties []*KVPair `json:"Properties,omitnil,omitempty" name:"Properties"`
}

type ListPartitioning struct {
	// 分区字段
	FiledNames []*string `json:"FiledNames,omitnil,omitempty" name:"FiledNames"`

	// 分区
	Assignments []*ListPartition `json:"Assignments,omitnil,omitempty" name:"Assignments"`
}

// Predefined struct for user
type ListQueriesRequestParams struct {
	// <p>工作空间ID，必填</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>请求的数据页数，默认值为1，取值大于等于1</p>
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// <p>每页显示的数据条数，默认值为10，最小值为10，最大值为200</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// <p>要查询的起始更新时间戳(毫秒)，可选</p>
	StartUpdateTime *int64 `json:"StartUpdateTime,omitnil,omitempty" name:"StartUpdateTime"`
}

type ListQueriesRequest struct {
	*tchttp.BaseRequest
	
	// <p>工作空间ID，必填</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>请求的数据页数，默认值为1，取值大于等于1</p>
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// <p>每页显示的数据条数，默认值为10，最小值为10，最大值为200</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// <p>要查询的起始更新时间戳(毫秒)，可选</p>
	StartUpdateTime *int64 `json:"StartUpdateTime,omitnil,omitempty" name:"StartUpdateTime"`
}

func (r *ListQueriesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListQueriesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "WorkspaceId")
	delete(f, "PageNumber")
	delete(f, "PageSize")
	delete(f, "StartUpdateTime")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ListQueriesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ListQueriesResponseParams struct {
	// <p>获取SQL脚本列表返回结果</p>
	Data *ListQueriesRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ListQueriesResponse struct {
	*tchttp.BaseResponse
	Response *ListQueriesResponseParams `json:"Response"`
}

func (r *ListQueriesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListQueriesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ListQueriesRsp struct {
	// SQL脚本列表
	Items []*QueryBrief `json:"Items,omitnil,omitempty" name:"Items"`

	// 分页页码
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// 分页大小
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// 总个数
	TotalCount *string `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 总分页页码
	TotalPageNumber *string `json:"TotalPageNumber,omitnil,omitempty" name:"TotalPageNumber"`
}

// Predefined struct for user
type ListQueryRunsRequestParams struct {
	// <p>SQL脚本ID，必填。来源：CreateQuery / ListQueries 接口返回的 QueryId</p>
	QueryId *string `json:"QueryId,omitnil,omitempty" name:"QueryId"`

	// <p>工作空间ID，必填</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>结束时间戳(毫秒)，可选</p>
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>请求的数据页数，默认值为1，取值大于等于1</p>
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// <p>每页显示的数据条数，默认值为10，最小值为10，最大值为200</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// <p>运行记录ID列表，可选（不传返回全部）来源：ListQueryRuns 接口返回的 RunId</p>
	RunIds []*string `json:"RunIds,omitnil,omitempty" name:"RunIds"`

	// <p>起始时间戳(毫秒)，可选，默认查询近30天</p>
	StartTime *int64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>SQL脚本版本ID，获取指定版本下的运行记录，可选。来源：ListCodeFileVersions 接口返回的 VersionId。不传则读取最新版本</p>
	VersionId *string `json:"VersionId,omitnil,omitempty" name:"VersionId"`
}

type ListQueryRunsRequest struct {
	*tchttp.BaseRequest
	
	// <p>SQL脚本ID，必填。来源：CreateQuery / ListQueries 接口返回的 QueryId</p>
	QueryId *string `json:"QueryId,omitnil,omitempty" name:"QueryId"`

	// <p>工作空间ID，必填</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>结束时间戳(毫秒)，可选</p>
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>请求的数据页数，默认值为1，取值大于等于1</p>
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// <p>每页显示的数据条数，默认值为10，最小值为10，最大值为200</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// <p>运行记录ID列表，可选（不传返回全部）来源：ListQueryRuns 接口返回的 RunId</p>
	RunIds []*string `json:"RunIds,omitnil,omitempty" name:"RunIds"`

	// <p>起始时间戳(毫秒)，可选，默认查询近30天</p>
	StartTime *int64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>SQL脚本版本ID，获取指定版本下的运行记录，可选。来源：ListCodeFileVersions 接口返回的 VersionId。不传则读取最新版本</p>
	VersionId *string `json:"VersionId,omitnil,omitempty" name:"VersionId"`
}

func (r *ListQueryRunsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListQueryRunsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "QueryId")
	delete(f, "WorkspaceId")
	delete(f, "EndTime")
	delete(f, "PageNumber")
	delete(f, "PageSize")
	delete(f, "RunIds")
	delete(f, "StartTime")
	delete(f, "VersionId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ListQueryRunsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ListQueryRunsResponseParams struct {
	// <p>获取SQL脚本运行记录列表返回结果</p>
	Data *ListQueryRunsRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ListQueryRunsResponse struct {
	*tchttp.BaseResponse
	Response *ListQueryRunsResponseParams `json:"Response"`
}

func (r *ListQueryRunsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListQueryRunsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ListQueryRunsRsp struct {
	// 运行记录列表
	Items []*QueryRun `json:"Items,omitnil,omitempty" name:"Items"`

	// 分页页码
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// 分页大小
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// 总个数
	TotalCount *string `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 总分页页码
	TotalPageNumber *string `json:"TotalPageNumber,omitnil,omitempty" name:"TotalPageNumber"`
}

// Predefined struct for user
type ListReleasedQueriesRequestParams struct {
	// <p>工作空间ID，必填</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>请求的数据页数，默认值为1，取值大于等于1</p>
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// <p>每页显示的数据条数，默认值为10，最小值为10，最大值为200</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// <p>SQL脚本名称，模糊搜索，可选</p>
	QueryName *string `json:"QueryName,omitnil,omitempty" name:"QueryName"`
}

type ListReleasedQueriesRequest struct {
	*tchttp.BaseRequest
	
	// <p>工作空间ID，必填</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>请求的数据页数，默认值为1，取值大于等于1</p>
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// <p>每页显示的数据条数，默认值为10，最小值为10，最大值为200</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// <p>SQL脚本名称，模糊搜索，可选</p>
	QueryName *string `json:"QueryName,omitnil,omitempty" name:"QueryName"`
}

func (r *ListReleasedQueriesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListReleasedQueriesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "WorkspaceId")
	delete(f, "PageNumber")
	delete(f, "PageSize")
	delete(f, "QueryName")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ListReleasedQueriesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ListReleasedQueriesResponseParams struct {
	// <p>获取已发布SQL脚本列表返回结果</p>
	Data *ListReleasedQueriesRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ListReleasedQueriesResponse struct {
	*tchttp.BaseResponse
	Response *ListReleasedQueriesResponseParams `json:"Response"`
}

func (r *ListReleasedQueriesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListReleasedQueriesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ListReleasedQueriesRsp struct {
	// 已发布SQL脚本列表
	Items []*ReleasedQuery `json:"Items,omitnil,omitempty" name:"Items"`

	// 分页页码
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// 分页大小
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// 总个数
	TotalCount *string `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 总分页页码
	TotalPageNumber *string `json:"TotalPageNumber,omitnil,omitempty" name:"TotalPageNumber"`
}

// Predefined struct for user
type ListScheduledTaskLogsRequestParams struct {

}

type ListScheduledTaskLogsRequest struct {
	*tchttp.BaseRequest
	
}

func (r *ListScheduledTaskLogsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListScheduledTaskLogsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ListScheduledTaskLogsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ListScheduledTaskLogsResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ListScheduledTaskLogsResponse struct {
	*tchttp.BaseResponse
	Response *ListScheduledTaskLogsResponseParams `json:"Response"`
}

func (r *ListScheduledTaskLogsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListScheduledTaskLogsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ListScheduledTasksRequestParams struct {
	// <p>工作空间 ID</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`
}

type ListScheduledTasksRequest struct {
	*tchttp.BaseRequest
	
	// <p>工作空间 ID</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`
}

func (r *ListScheduledTasksRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListScheduledTasksRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "WorkspaceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ListScheduledTasksRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ListScheduledTasksResponseParams struct {
	// 定时任务列表分页结果
	// 注意：此字段可能返回 null，表示取不到有效值。
	Data *ListScheduledTasksRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ListScheduledTasksResponse struct {
	*tchttp.BaseResponse
	Response *ListScheduledTasksResponseParams `json:"Response"`
}

func (r *ListScheduledTasksResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListScheduledTasksResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ListScheduledTasksRsp struct {
	// <p>当前页任务列表</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Tasks []*ScheduledTaskDetail `json:"Tasks,omitnil,omitempty" name:"Tasks"`

	// <p>符合筛选条件的任务总数</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Total *int64 `json:"Total,omitnil,omitempty" name:"Total"`

	// <p>当前页码（从 1 开始）</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Page *int64 `json:"Page,omitnil,omitempty" name:"Page"`

	// <p>实际生效的每页数量</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`
}

// Predefined struct for user
type ListSchemaNamesRequestParams struct {
	// <p>数据目录名，必填</p>
	CatalogName *string `json:"CatalogName,omitnil,omitempty" name:"CatalogName"`

	// <p>调用时所在workspace唯一id，必填</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>最大结果条数，可选，默认10</p>
	MaxResults *string `json:"MaxResults,omitnil,omitempty" name:"MaxResults"`

	// <p>分页token信息(base64编码，包含offset、snapshotId等)</p>
	PageToken *string `json:"PageToken,omitnil,omitempty" name:"PageToken"`

	// <p>数据源连接ID，可选（融合版新增字段）</p>
	ConnectionId *string `json:"ConnectionId,omitnil,omitempty" name:"ConnectionId"`

	// <p>数据目录来源，取值参考CatalogSourceEnum：METALAKE/CONNECTION/SETATS</p>
	CatalogSource *string `json:"CatalogSource,omitnil,omitempty" name:"CatalogSource"`
}

type ListSchemaNamesRequest struct {
	*tchttp.BaseRequest
	
	// <p>数据目录名，必填</p>
	CatalogName *string `json:"CatalogName,omitnil,omitempty" name:"CatalogName"`

	// <p>调用时所在workspace唯一id，必填</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>最大结果条数，可选，默认10</p>
	MaxResults *string `json:"MaxResults,omitnil,omitempty" name:"MaxResults"`

	// <p>分页token信息(base64编码，包含offset、snapshotId等)</p>
	PageToken *string `json:"PageToken,omitnil,omitempty" name:"PageToken"`

	// <p>数据源连接ID，可选（融合版新增字段）</p>
	ConnectionId *string `json:"ConnectionId,omitnil,omitempty" name:"ConnectionId"`

	// <p>数据目录来源，取值参考CatalogSourceEnum：METALAKE/CONNECTION/SETATS</p>
	CatalogSource *string `json:"CatalogSource,omitnil,omitempty" name:"CatalogSource"`
}

func (r *ListSchemaNamesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListSchemaNamesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "CatalogName")
	delete(f, "WorkspaceId")
	delete(f, "MaxResults")
	delete(f, "PageToken")
	delete(f, "ConnectionId")
	delete(f, "CatalogSource")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ListSchemaNamesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ListSchemaNamesResponseParams struct {
	// <p>返回结果</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Data *ListSchemaNamesRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ListSchemaNamesResponse struct {
	*tchttp.BaseResponse
	Response *ListSchemaNamesResponseParams `json:"Response"`
}

func (r *ListSchemaNamesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListSchemaNamesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ListSchemaNamesRsp struct {
	// 数据库名列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	Items []*NameIdentifier `json:"Items,omitnil,omitempty" name:"Items"`

	// 下页分页token信息(base64编码，包含offset、snapshotId等)
	// 注意：此字段可能返回 null，表示取不到有效值。
	NextPageToken *string `json:"NextPageToken,omitnil,omitempty" name:"NextPageToken"`
}

// Predefined struct for user
type ListSchemasRequestParams struct {
	// <p>数据目录名</p>
	CatalogName *string `json:"CatalogName,omitnil,omitempty" name:"CatalogName"`

	// <p>调用时所在workspace唯一id</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>最大结果条数</p>
	MaxResults *int64 `json:"MaxResults,omitnil,omitempty" name:"MaxResults"`

	// <p>分页token</p>
	PageToken *string `json:"PageToken,omitnil,omitempty" name:"PageToken"`

	// <p>数据获取选项，可选，控制是否返回权限信息及按权限过滤</p>
	FetchOption *FetchOption `json:"FetchOption,omitnil,omitempty" name:"FetchOption"`

	// 数据源连接ID，可选（融合版新增字段）。非空→走分析版路径，空/缺省→走专业版TcLake路径
	ConnectionId *string `json:"ConnectionId,omitnil,omitempty" name:"ConnectionId"`

	// 数据目录来源，可选（Setats融合新增字段）。取值：METALAKE（专业版tclake）/ CONNECTION（分析版Linked Catalog）/ SETATS（Setats元数据）。路由优先级：显式非空CatalogSource > 非空ConnectionId（视为CONNECTION）> 默认METALAKE；CatalogSource非空时ConnectionId将被忽略。
	CatalogSource *string `json:"CatalogSource,omitnil,omitempty" name:"CatalogSource"`
}

type ListSchemasRequest struct {
	*tchttp.BaseRequest
	
	// <p>数据目录名</p>
	CatalogName *string `json:"CatalogName,omitnil,omitempty" name:"CatalogName"`

	// <p>调用时所在workspace唯一id</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>最大结果条数</p>
	MaxResults *int64 `json:"MaxResults,omitnil,omitempty" name:"MaxResults"`

	// <p>分页token</p>
	PageToken *string `json:"PageToken,omitnil,omitempty" name:"PageToken"`

	// <p>数据获取选项，可选，控制是否返回权限信息及按权限过滤</p>
	FetchOption *FetchOption `json:"FetchOption,omitnil,omitempty" name:"FetchOption"`

	// 数据源连接ID，可选（融合版新增字段）。非空→走分析版路径，空/缺省→走专业版TcLake路径
	ConnectionId *string `json:"ConnectionId,omitnil,omitempty" name:"ConnectionId"`

	// 数据目录来源，可选（Setats融合新增字段）。取值：METALAKE（专业版tclake）/ CONNECTION（分析版Linked Catalog）/ SETATS（Setats元数据）。路由优先级：显式非空CatalogSource > 非空ConnectionId（视为CONNECTION）> 默认METALAKE；CatalogSource非空时ConnectionId将被忽略。
	CatalogSource *string `json:"CatalogSource,omitnil,omitempty" name:"CatalogSource"`
}

func (r *ListSchemasRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListSchemasRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "CatalogName")
	delete(f, "WorkspaceId")
	delete(f, "MaxResults")
	delete(f, "PageToken")
	delete(f, "FetchOption")
	delete(f, "ConnectionId")
	delete(f, "CatalogSource")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ListSchemasRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ListSchemasResponseParams struct {
	// <p>操作结果</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Data *ListSchemasRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ListSchemasResponse struct {
	*tchttp.BaseResponse
	Response *ListSchemasResponseParams `json:"Response"`
}

func (r *ListSchemasResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListSchemasResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ListSchemasRsp struct {
	// schema列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	Items []*Schema `json:"Items,omitnil,omitempty" name:"Items"`

	// 下页分页token
	// 注意：此字段可能返回 null，表示取不到有效值。
	NextPageToken *string `json:"NextPageToken,omitnil,omitempty" name:"NextPageToken"`
}

// Predefined struct for user
type ListSemanticModelsRequestParams struct {
	// <p>工作空间ID</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>模型ID列表，通过ListSemanticModels接口获取</p>
	IdList []*string `json:"IdList,omitnil,omitempty" name:"IdList"`

	// <p>【已废弃，请改用 Keyword】为兼容存量调用方保留，与 Keyword 同时传时以 Keyword 为准</p><p>关键词</p>
	//
	// Deprecated: KeyWord is deprecated.
	KeyWord *string `json:"KeyWord,omitnil,omitempty" name:"KeyWord"`

	// <p>关键词</p><p>规范拼写，替代 KeyWord；与 KeyWord 同时传时以本字段为准</p>
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`

	// <p>负责人列表</p>
	OwnerList []*string `json:"OwnerList,omitnil,omitempty" name:"OwnerList"`

	// <p>更新人列表</p>
	UpdateUserList []*string `json:"UpdateUserList,omitnil,omitempty" name:"UpdateUserList"`

	// <p>开始更新时间</p>
	StartUpdateTime *string `json:"StartUpdateTime,omitnil,omitempty" name:"StartUpdateTime"`

	// <p>结束更新时间</p>
	EndUpdateTime *string `json:"EndUpdateTime,omitnil,omitempty" name:"EndUpdateTime"`

	// <p>元数据状态列表</p>
	MetadataStatusList []*int64 `json:"MetadataStatusList,omitnil,omitempty" name:"MetadataStatusList"`

	// <p>排序方式</p>
	OrderByUpdateTime *string `json:"OrderByUpdateTime,omitnil,omitempty" name:"OrderByUpdateTime"`

	// <p>页码</p><p>页码，从 1 开始</p>
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// <p>每页大小</p><p>每页返回条数，取值范围 [10, 200]，默认 10</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// <p>数据源 ID 筛选，关联 t_source.datasource_id（不传=不参与筛选），可通过ListConnections接口获取</p>
	DatasourceId *string `json:"DatasourceId,omitnil,omitempty" name:"DatasourceId"`

	// <p>筛选未关联任何数据源的语义模型（DatasourceId 为空且 FilterNullDatasource=true 时生效）</p>
	FilterNullDatasource *bool `json:"FilterNullDatasource,omitnil,omitempty" name:"FilterNullDatasource"`

	// <p>目录来源筛选，可选，取值: METALAKE / SETATS（非法取值报 InvalidParameterValue）。按语义模型主表（main_source_id 对应 t_source 行）的 table_type 过滤，与 SemanticModelVO.CatalogSource 归一规则一致：SETATS 仅匹配主表非直连且 table_type = 'SETATS' 的模型；METALAKE 匹配主表非直连且 table_type 非 'SETATS'（含存量空/脏 table_type 兜底）的模型；直连主表 / 无主表（含主表为逻辑视图）的模型不匹配任何 CatalogSource 筛选值。不传或空串表示不参与筛选</p>
	CatalogSource *string `json:"CatalogSource,omitnil,omitempty" name:"CatalogSource"`

	// <p>仅筛选未关联任何业务域的语义模型，默认 false。模型标签未命中任何存活业务域标签。true 时忽略 DomainIdList（两者互斥）</p>
	OrphanOnly *bool `json:"OrphanOnly,omitnil,omitempty" name:"OrphanOnly"`

	// <p>业务域 ID 列表，按业务域筛选。传入后通过业务域关联的标签反查命中的语义模型 ID 集合，与入参的 IdList 取并集进行查询。业务域 ID 可通过 wedata 云 API 的 ListOntologyDomains 接口获取</p>
	DomainIdList []*int64 `json:"DomainIdList,omitnil,omitempty" name:"DomainIdList"`

	// <p>多字段排序参数列表，数组顺序即排序优先级，同一个 Name 不得重复。Name 当前仅支持 UpdateTime-按更新时间排序；Direction 取值：Asc-升序，Desc-降序。与 OrderByUpdateTime 同时传入时以 OrderBys 为准</p>
	OrderBys []*OrderBy `json:"OrderBys,omitnil,omitempty" name:"OrderBys"`
}

type ListSemanticModelsRequest struct {
	*tchttp.BaseRequest
	
	// <p>工作空间ID</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>模型ID列表，通过ListSemanticModels接口获取</p>
	IdList []*string `json:"IdList,omitnil,omitempty" name:"IdList"`

	// <p>【已废弃，请改用 Keyword】为兼容存量调用方保留，与 Keyword 同时传时以 Keyword 为准</p><p>关键词</p>
	KeyWord *string `json:"KeyWord,omitnil,omitempty" name:"KeyWord"`

	// <p>关键词</p><p>规范拼写，替代 KeyWord；与 KeyWord 同时传时以本字段为准</p>
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`

	// <p>负责人列表</p>
	OwnerList []*string `json:"OwnerList,omitnil,omitempty" name:"OwnerList"`

	// <p>更新人列表</p>
	UpdateUserList []*string `json:"UpdateUserList,omitnil,omitempty" name:"UpdateUserList"`

	// <p>开始更新时间</p>
	StartUpdateTime *string `json:"StartUpdateTime,omitnil,omitempty" name:"StartUpdateTime"`

	// <p>结束更新时间</p>
	EndUpdateTime *string `json:"EndUpdateTime,omitnil,omitempty" name:"EndUpdateTime"`

	// <p>元数据状态列表</p>
	MetadataStatusList []*int64 `json:"MetadataStatusList,omitnil,omitempty" name:"MetadataStatusList"`

	// <p>排序方式</p>
	OrderByUpdateTime *string `json:"OrderByUpdateTime,omitnil,omitempty" name:"OrderByUpdateTime"`

	// <p>页码</p><p>页码，从 1 开始</p>
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// <p>每页大小</p><p>每页返回条数，取值范围 [10, 200]，默认 10</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// <p>数据源 ID 筛选，关联 t_source.datasource_id（不传=不参与筛选），可通过ListConnections接口获取</p>
	DatasourceId *string `json:"DatasourceId,omitnil,omitempty" name:"DatasourceId"`

	// <p>筛选未关联任何数据源的语义模型（DatasourceId 为空且 FilterNullDatasource=true 时生效）</p>
	FilterNullDatasource *bool `json:"FilterNullDatasource,omitnil,omitempty" name:"FilterNullDatasource"`

	// <p>目录来源筛选，可选，取值: METALAKE / SETATS（非法取值报 InvalidParameterValue）。按语义模型主表（main_source_id 对应 t_source 行）的 table_type 过滤，与 SemanticModelVO.CatalogSource 归一规则一致：SETATS 仅匹配主表非直连且 table_type = 'SETATS' 的模型；METALAKE 匹配主表非直连且 table_type 非 'SETATS'（含存量空/脏 table_type 兜底）的模型；直连主表 / 无主表（含主表为逻辑视图）的模型不匹配任何 CatalogSource 筛选值。不传或空串表示不参与筛选</p>
	CatalogSource *string `json:"CatalogSource,omitnil,omitempty" name:"CatalogSource"`

	// <p>仅筛选未关联任何业务域的语义模型，默认 false。模型标签未命中任何存活业务域标签。true 时忽略 DomainIdList（两者互斥）</p>
	OrphanOnly *bool `json:"OrphanOnly,omitnil,omitempty" name:"OrphanOnly"`

	// <p>业务域 ID 列表，按业务域筛选。传入后通过业务域关联的标签反查命中的语义模型 ID 集合，与入参的 IdList 取并集进行查询。业务域 ID 可通过 wedata 云 API 的 ListOntologyDomains 接口获取</p>
	DomainIdList []*int64 `json:"DomainIdList,omitnil,omitempty" name:"DomainIdList"`

	// <p>多字段排序参数列表，数组顺序即排序优先级，同一个 Name 不得重复。Name 当前仅支持 UpdateTime-按更新时间排序；Direction 取值：Asc-升序，Desc-降序。与 OrderByUpdateTime 同时传入时以 OrderBys 为准</p>
	OrderBys []*OrderBy `json:"OrderBys,omitnil,omitempty" name:"OrderBys"`
}

func (r *ListSemanticModelsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListSemanticModelsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "WorkspaceId")
	delete(f, "IdList")
	delete(f, "KeyWord")
	delete(f, "Keyword")
	delete(f, "OwnerList")
	delete(f, "UpdateUserList")
	delete(f, "StartUpdateTime")
	delete(f, "EndUpdateTime")
	delete(f, "MetadataStatusList")
	delete(f, "OrderByUpdateTime")
	delete(f, "PageNumber")
	delete(f, "PageSize")
	delete(f, "DatasourceId")
	delete(f, "FilterNullDatasource")
	delete(f, "CatalogSource")
	delete(f, "OrphanOnly")
	delete(f, "DomainIdList")
	delete(f, "OrderBys")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ListSemanticModelsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ListSemanticModelsResponseParams struct {
	// <p>返回结果</p>
	Data *ListSemanticModelsRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ListSemanticModelsResponse struct {
	*tchttp.BaseResponse
	Response *ListSemanticModelsResponseParams `json:"Response"`
}

func (r *ListSemanticModelsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListSemanticModelsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ListSemanticModelsRsp struct {
	// 模型列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	Models []*SemanticModelVO `json:"Models,omitnil,omitempty" name:"Models"`

	// 总数
	// 注意：此字段可能返回 null，表示取不到有效值。
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 页码
	// 注意：此字段可能返回 null，表示取不到有效值。
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// 每页大小
	// 注意：此字段可能返回 null，表示取不到有效值。
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// 已发布总数
	// 注意：此字段可能返回 null，表示取不到有效值。
	PublishTotalCount *int64 `json:"PublishTotalCount,omitnil,omitempty" name:"PublishTotalCount"`

	// 已下线总数
	// 注意：此字段可能返回 null，表示取不到有效值。
	DisableTotalCount *int64 `json:"DisableTotalCount,omitnil,omitempty" name:"DisableTotalCount"`

	// 满足查询条件的数据总页数
	// 注意：此字段可能返回 null，表示取不到有效值。
	TotalPageNumber *int64 `json:"TotalPageNumber,omitnil,omitempty" name:"TotalPageNumber"`

	// 模型列表，与 Models 字段内容相同
	// 注意：此字段可能返回 null，表示取不到有效值。
	Items []*SemanticModelVO `json:"Items,omitnil,omitempty" name:"Items"`
}

// Predefined struct for user
type ListTableNamesRequestParams struct {
	// <p>数据目录名，必填</p>
	CatalogName *string `json:"CatalogName,omitnil,omitempty" name:"CatalogName"`

	// <p>数据库名，必填</p>
	SchemaName *string `json:"SchemaName,omitnil,omitempty" name:"SchemaName"`

	// <p>调用时所在workspace唯一id，必填</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>最大结果条数，可选，默认10</p>
	MaxResults *string `json:"MaxResults,omitnil,omitempty" name:"MaxResults"`

	// <p>分页token信息(base64编码，包含offset、snapshotId等)</p>
	PageToken *string `json:"PageToken,omitnil,omitempty" name:"PageToken"`

	// <p>数据源连接ID，可选（融合版新增字段）</p>
	ConnectionId *string `json:"ConnectionId,omitnil,omitempty" name:"ConnectionId"`

	// <p>数据目录来源，取值参考CatalogSourceEnum：METALAKE/CONNECTION/SETATS</p>
	CatalogSource *string `json:"CatalogSource,omitnil,omitempty" name:"CatalogSource"`
}

type ListTableNamesRequest struct {
	*tchttp.BaseRequest
	
	// <p>数据目录名，必填</p>
	CatalogName *string `json:"CatalogName,omitnil,omitempty" name:"CatalogName"`

	// <p>数据库名，必填</p>
	SchemaName *string `json:"SchemaName,omitnil,omitempty" name:"SchemaName"`

	// <p>调用时所在workspace唯一id，必填</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>最大结果条数，可选，默认10</p>
	MaxResults *string `json:"MaxResults,omitnil,omitempty" name:"MaxResults"`

	// <p>分页token信息(base64编码，包含offset、snapshotId等)</p>
	PageToken *string `json:"PageToken,omitnil,omitempty" name:"PageToken"`

	// <p>数据源连接ID，可选（融合版新增字段）</p>
	ConnectionId *string `json:"ConnectionId,omitnil,omitempty" name:"ConnectionId"`

	// <p>数据目录来源，取值参考CatalogSourceEnum：METALAKE/CONNECTION/SETATS</p>
	CatalogSource *string `json:"CatalogSource,omitnil,omitempty" name:"CatalogSource"`
}

func (r *ListTableNamesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListTableNamesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "CatalogName")
	delete(f, "SchemaName")
	delete(f, "WorkspaceId")
	delete(f, "MaxResults")
	delete(f, "PageToken")
	delete(f, "ConnectionId")
	delete(f, "CatalogSource")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ListTableNamesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ListTableNamesResponseParams struct {
	// <p>返回结果</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Data *ListTableNamesRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ListTableNamesResponse struct {
	*tchttp.BaseResponse
	Response *ListTableNamesResponseParams `json:"Response"`
}

func (r *ListTableNamesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListTableNamesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ListTableNamesRsp struct {
	// 数据表名数组
	// 注意：此字段可能返回 null，表示取不到有效值。
	Items []*NameIdentifier `json:"Items,omitnil,omitempty" name:"Items"`

	// 下页分页token信息(base64编码，包含offset、snapshotId等)
	// 注意：此字段可能返回 null，表示取不到有效值。
	NextPageToken *string `json:"NextPageToken,omitnil,omitempty" name:"NextPageToken"`
}

// Predefined struct for user
type ListTablesRequestParams struct {
	// <p>数据目录名</p>
	CatalogName *string `json:"CatalogName,omitnil,omitempty" name:"CatalogName"`

	// <p>数据库名</p>
	SchemaName *string `json:"SchemaName,omitnil,omitempty" name:"SchemaName"`

	// <p>调用时所在workspace唯一id</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>最大结果条数</p>
	MaxResults *int64 `json:"MaxResults,omitnil,omitempty" name:"MaxResults"`

	// <p>分页token</p>
	PageToken *string `json:"PageToken,omitnil,omitempty" name:"PageToken"`

	// <p>数据获取选项，可选，控制是否返回权限信息及按权限过滤</p>
	FetchOption *FetchOption `json:"FetchOption,omitnil,omitempty" name:"FetchOption"`

	// <p>数据源连接ID，可选（融合版新增字段）。非空→走分析版路径，空/缺省→走专业版TcLake路径。通过ListConnections接口获取</p>
	ConnectionId *string `json:"ConnectionId,omitnil,omitempty" name:"ConnectionId"`

	// <p>数据目录来源，可选（Setats融合新增字段）。取值：METALAKE（专业版tclake）/ CONNECTION（分析版Linked Catalog）/ SETATS（Setats元数据）。路由优先级：显式非空CatalogSource &gt; 非空ConnectionId（视为CONNECTION）&gt; 默认METALAKE；CatalogSource非空时ConnectionId将被忽略。</p>
	CatalogSource *string `json:"CatalogSource,omitnil,omitempty" name:"CatalogSource"`
}

type ListTablesRequest struct {
	*tchttp.BaseRequest
	
	// <p>数据目录名</p>
	CatalogName *string `json:"CatalogName,omitnil,omitempty" name:"CatalogName"`

	// <p>数据库名</p>
	SchemaName *string `json:"SchemaName,omitnil,omitempty" name:"SchemaName"`

	// <p>调用时所在workspace唯一id</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>最大结果条数</p>
	MaxResults *int64 `json:"MaxResults,omitnil,omitempty" name:"MaxResults"`

	// <p>分页token</p>
	PageToken *string `json:"PageToken,omitnil,omitempty" name:"PageToken"`

	// <p>数据获取选项，可选，控制是否返回权限信息及按权限过滤</p>
	FetchOption *FetchOption `json:"FetchOption,omitnil,omitempty" name:"FetchOption"`

	// <p>数据源连接ID，可选（融合版新增字段）。非空→走分析版路径，空/缺省→走专业版TcLake路径。通过ListConnections接口获取</p>
	ConnectionId *string `json:"ConnectionId,omitnil,omitempty" name:"ConnectionId"`

	// <p>数据目录来源，可选（Setats融合新增字段）。取值：METALAKE（专业版tclake）/ CONNECTION（分析版Linked Catalog）/ SETATS（Setats元数据）。路由优先级：显式非空CatalogSource &gt; 非空ConnectionId（视为CONNECTION）&gt; 默认METALAKE；CatalogSource非空时ConnectionId将被忽略。</p>
	CatalogSource *string `json:"CatalogSource,omitnil,omitempty" name:"CatalogSource"`
}

func (r *ListTablesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListTablesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "CatalogName")
	delete(f, "SchemaName")
	delete(f, "WorkspaceId")
	delete(f, "MaxResults")
	delete(f, "PageToken")
	delete(f, "FetchOption")
	delete(f, "ConnectionId")
	delete(f, "CatalogSource")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ListTablesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ListTablesResponseParams struct {
	// <p>操作结果</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Data *ListTablesRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ListTablesResponse struct {
	*tchttp.BaseResponse
	Response *ListTablesResponseParams `json:"Response"`
}

func (r *ListTablesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListTablesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ListTablesRsp struct {
	// tabl列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	Items []*TableInfo `json:"Items,omitnil,omitempty" name:"Items"`

	// 下页分页token
	// 注意：此字段可能返回 null，表示取不到有效值。
	NextPageToken *string `json:"NextPageToken,omitnil,omitempty" name:"NextPageToken"`
}

// Predefined struct for user
type ListTagsRequestParams struct {
	// <p>工作空间ID（必填）</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>标签ID列表（可选，精确过滤，多个ID用数组传入）<br>来源：ListTags 返回的 Items[].TagId 或 CreateTags 返回的 TagIds[]</p>
	TagIds []*string `json:"TagIds,omitnil,omitempty" name:"TagIds"`

	// <p>标签名称列表（可选，精确查询，多个名称用数组传入；KeyWord 优先级更高）</p>
	TagNames []*string `json:"TagNames,omitnil,omitempty" name:"TagNames"`

	// <p>管控状态过滤（可选，不传则不过滤）</p><p>枚举值：</p><ul><li>1：UNCONTROLLED：未管控</li><li>2：SYSTEM_CONTROLLED：系统定义已管控</li><li>3：CUSTOMER_CONTROLLED：用户自定义已管控</li></ul>
	Control *int64 `json:"Control,omitnil,omitempty" name:"Control"`

	// <p>标签类型列表（可选，多选，不传默认查询类型1和2）</p><p>枚举值：</p><ul><li>1：GOVERNANCE_LABEL：治理标签</li><li>2：CUSTOM_LABEL：自定义标签</li><li>3：PROPERTY_LABEL：属性标签</li><li>4：DESENSITIZATION_LABEL：脱敏标签</li></ul>
	Types []*int64 `json:"Types,omitnil,omitempty" name:"Types"`

	// <p>排序方式列表（可选），不传默认按 ID 降序；每项格式为 "字段名 方向"</p><p>支持字段：</p><ul><li>CreateTime：创建时间</li><li>Id：标签ID</li></ul><p>支持方向：asc（升序）、desc（降序），不区分大小写</p><p>⚠️ 字段名或方向非法时返回参数错误</p>
	OrderBy []*string `json:"OrderBy,omitnil,omitempty" name:"OrderBy"`

	// <p>来源类型筛选（可选，不传不过滤）</p><p>枚举值：</p><ul><li>1：系统标签（由系统初始化注入）</li><li>2：自定义标签（用户创建）</li></ul>
	SourceTypes []*int64 `json:"SourceTypes,omitnil,omitempty" name:"SourceTypes"`

	// <p>安全规范筛选（可选，仅对 Type=4 脱敏标签有效，不传不过滤，大小写敏感）</p><p>枚举值：</p><ul><li>PII：个人身份信息</li><li>GDPR：欧盟通用数据保护条例</li><li>HIPAA：美国健康保险可携性和责任法案</li><li>PCI-DSS：支付卡行业数据安全标准</li><li>CCPA：加州消费者隐私法案</li><li>PDPA：个人数据保护法</li></ul>
	SecurityTypes []*string `json:"SecurityTypes,omitnil,omitempty" name:"SecurityTypes"`

	// <p>策略关联状态筛选（可选，仅对 Type=4 脱敏标签有效）</p><p>枚举值：</p><ul><li>0：不过滤（默认）</li><li>1：已关联脱敏策略</li><li>2：未关联脱敏策略</li></ul>
	PolicyBindStatus *int64 `json:"PolicyBindStatus,omitnil,omitempty" name:"PolicyBindStatus"`

	// <p>是否查询租户共享标签（可选）：true-跨工作空间共享标签，false-当前工作空间标签</p>
	Shared *bool `json:"Shared,omitnil,omitempty" name:"Shared"`

	// <p>页码（可选），从1开始，默认为1</p>
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// <p>每页返回数量（可选），默认10，最小10，最大200</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// <p>关键词（可选，模糊查询标签名称，优先级高于TagNames）</p>
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`
}

type ListTagsRequest struct {
	*tchttp.BaseRequest
	
	// <p>工作空间ID（必填）</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>标签ID列表（可选，精确过滤，多个ID用数组传入）<br>来源：ListTags 返回的 Items[].TagId 或 CreateTags 返回的 TagIds[]</p>
	TagIds []*string `json:"TagIds,omitnil,omitempty" name:"TagIds"`

	// <p>标签名称列表（可选，精确查询，多个名称用数组传入；KeyWord 优先级更高）</p>
	TagNames []*string `json:"TagNames,omitnil,omitempty" name:"TagNames"`

	// <p>管控状态过滤（可选，不传则不过滤）</p><p>枚举值：</p><ul><li>1：UNCONTROLLED：未管控</li><li>2：SYSTEM_CONTROLLED：系统定义已管控</li><li>3：CUSTOMER_CONTROLLED：用户自定义已管控</li></ul>
	Control *int64 `json:"Control,omitnil,omitempty" name:"Control"`

	// <p>标签类型列表（可选，多选，不传默认查询类型1和2）</p><p>枚举值：</p><ul><li>1：GOVERNANCE_LABEL：治理标签</li><li>2：CUSTOM_LABEL：自定义标签</li><li>3：PROPERTY_LABEL：属性标签</li><li>4：DESENSITIZATION_LABEL：脱敏标签</li></ul>
	Types []*int64 `json:"Types,omitnil,omitempty" name:"Types"`

	// <p>排序方式列表（可选），不传默认按 ID 降序；每项格式为 "字段名 方向"</p><p>支持字段：</p><ul><li>CreateTime：创建时间</li><li>Id：标签ID</li></ul><p>支持方向：asc（升序）、desc（降序），不区分大小写</p><p>⚠️ 字段名或方向非法时返回参数错误</p>
	OrderBy []*string `json:"OrderBy,omitnil,omitempty" name:"OrderBy"`

	// <p>来源类型筛选（可选，不传不过滤）</p><p>枚举值：</p><ul><li>1：系统标签（由系统初始化注入）</li><li>2：自定义标签（用户创建）</li></ul>
	SourceTypes []*int64 `json:"SourceTypes,omitnil,omitempty" name:"SourceTypes"`

	// <p>安全规范筛选（可选，仅对 Type=4 脱敏标签有效，不传不过滤，大小写敏感）</p><p>枚举值：</p><ul><li>PII：个人身份信息</li><li>GDPR：欧盟通用数据保护条例</li><li>HIPAA：美国健康保险可携性和责任法案</li><li>PCI-DSS：支付卡行业数据安全标准</li><li>CCPA：加州消费者隐私法案</li><li>PDPA：个人数据保护法</li></ul>
	SecurityTypes []*string `json:"SecurityTypes,omitnil,omitempty" name:"SecurityTypes"`

	// <p>策略关联状态筛选（可选，仅对 Type=4 脱敏标签有效）</p><p>枚举值：</p><ul><li>0：不过滤（默认）</li><li>1：已关联脱敏策略</li><li>2：未关联脱敏策略</li></ul>
	PolicyBindStatus *int64 `json:"PolicyBindStatus,omitnil,omitempty" name:"PolicyBindStatus"`

	// <p>是否查询租户共享标签（可选）：true-跨工作空间共享标签，false-当前工作空间标签</p>
	Shared *bool `json:"Shared,omitnil,omitempty" name:"Shared"`

	// <p>页码（可选），从1开始，默认为1</p>
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// <p>每页返回数量（可选），默认10，最小10，最大200</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// <p>关键词（可选，模糊查询标签名称，优先级高于TagNames）</p>
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`
}

func (r *ListTagsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListTagsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "WorkspaceId")
	delete(f, "TagIds")
	delete(f, "TagNames")
	delete(f, "Control")
	delete(f, "Types")
	delete(f, "OrderBy")
	delete(f, "SourceTypes")
	delete(f, "SecurityTypes")
	delete(f, "PolicyBindStatus")
	delete(f, "Shared")
	delete(f, "PageNumber")
	delete(f, "PageSize")
	delete(f, "Keyword")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ListTagsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ListTagsResponseParams struct {
	// <p>返回结果</p>
	Data *ListTagsRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ListTagsResponse struct {
	*tchttp.BaseResponse
	Response *ListTagsResponseParams `json:"Response"`
}

func (r *ListTagsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListTagsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ListTagsRsp struct {
	// 响应消息
	Message *string `json:"Message,omitnil,omitempty" name:"Message"`

	// 标签列表
	Items []*TagItem `json:"Items,omitnil,omitempty" name:"Items"`

	// 满足查询条件的数据总条数
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 当前请求的数据页数
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// 当前请求的数据页条数
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// 满足查询条件的数据总页数
	TotalPageNumber *int64 `json:"TotalPageNumber,omitnil,omitempty" name:"TotalPageNumber"`
}

// Predefined struct for user
type ListViewNamesRequestParams struct {
	// <p>数据目录名，必填</p>
	CatalogName *string `json:"CatalogName,omitnil,omitempty" name:"CatalogName"`

	// <p>数据库名，必填</p>
	SchemaName *string `json:"SchemaName,omitnil,omitempty" name:"SchemaName"`

	// <p>调用时所在workspace唯一id，必填</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>最大结果条数，可选，默认10</p>
	MaxResults *string `json:"MaxResults,omitnil,omitempty" name:"MaxResults"`

	// <p>分页token信息(base64编码，包含offset、snapshotId等)</p>
	PageToken *string `json:"PageToken,omitnil,omitempty" name:"PageToken"`

	// <p>数据源连接ID，可选（融合版新增字段）</p>
	ConnectionId *string `json:"ConnectionId,omitnil,omitempty" name:"ConnectionId"`

	// <p>数据目录来源，取值参考CatalogSourceEnum：METALAKE/CONNECTION/SETATS</p>
	CatalogSource *string `json:"CatalogSource,omitnil,omitempty" name:"CatalogSource"`
}

type ListViewNamesRequest struct {
	*tchttp.BaseRequest
	
	// <p>数据目录名，必填</p>
	CatalogName *string `json:"CatalogName,omitnil,omitempty" name:"CatalogName"`

	// <p>数据库名，必填</p>
	SchemaName *string `json:"SchemaName,omitnil,omitempty" name:"SchemaName"`

	// <p>调用时所在workspace唯一id，必填</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>最大结果条数，可选，默认10</p>
	MaxResults *string `json:"MaxResults,omitnil,omitempty" name:"MaxResults"`

	// <p>分页token信息(base64编码，包含offset、snapshotId等)</p>
	PageToken *string `json:"PageToken,omitnil,omitempty" name:"PageToken"`

	// <p>数据源连接ID，可选（融合版新增字段）</p>
	ConnectionId *string `json:"ConnectionId,omitnil,omitempty" name:"ConnectionId"`

	// <p>数据目录来源，取值参考CatalogSourceEnum：METALAKE/CONNECTION/SETATS</p>
	CatalogSource *string `json:"CatalogSource,omitnil,omitempty" name:"CatalogSource"`
}

func (r *ListViewNamesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListViewNamesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "CatalogName")
	delete(f, "SchemaName")
	delete(f, "WorkspaceId")
	delete(f, "MaxResults")
	delete(f, "PageToken")
	delete(f, "ConnectionId")
	delete(f, "CatalogSource")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ListViewNamesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ListViewNamesResponseParams struct {
	// <p>返回结果</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Data *ListViewNamesRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ListViewNamesResponse struct {
	*tchttp.BaseResponse
	Response *ListViewNamesResponseParams `json:"Response"`
}

func (r *ListViewNamesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListViewNamesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ListViewNamesRsp struct {
	// 视图名数组
	// 注意：此字段可能返回 null，表示取不到有效值。
	Items []*NameIdentifier `json:"Items,omitnil,omitempty" name:"Items"`

	// 下页分页token信息(base64编码，包含offset、snapshotId等)
	// 注意：此字段可能返回 null，表示取不到有效值。
	NextPageToken *string `json:"NextPageToken,omitnil,omitempty" name:"NextPageToken"`
}

// Predefined struct for user
type ListViewsRequestParams struct {
	// <p>数据目录名</p>
	CatalogName *string `json:"CatalogName,omitnil,omitempty" name:"CatalogName"`

	// <p>数据库名</p>
	SchemaName *string `json:"SchemaName,omitnil,omitempty" name:"SchemaName"`

	// <p>调用时所在workspace唯一id</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>最大结果条数，默认10</p>
	MaxResults *int64 `json:"MaxResults,omitnil,omitempty" name:"MaxResults"`

	// <p>分页token</p>
	PageToken *string `json:"PageToken,omitnil,omitempty" name:"PageToken"`

	// <p>数据获取选项，可选，控制是否返回权限信息及按权限过滤</p>
	FetchOption *FetchOption `json:"FetchOption,omitnil,omitempty" name:"FetchOption"`

	// <p>数据源连接ID，可选（融合版新增字段）。非空→走分析版路径，空/缺省→走专业版TcLake路径。可通过 ListConnections 获取</p>
	ConnectionId *string `json:"ConnectionId,omitnil,omitempty" name:"ConnectionId"`

	// <p>数据目录来源，可选（Setats融合新增字段）。取值：METALAKE（专业版tclake）/ CONNECTION（分析版Linked Catalog）/ SETATS（Setats元数据）。路由优先级：显式非空CatalogSource &gt; 非空ConnectionId（视为CONNECTION）&gt; 默认METALAKE；CatalogSource非空时ConnectionId将被忽略。</p>
	CatalogSource *string `json:"CatalogSource,omitnil,omitempty" name:"CatalogSource"`
}

type ListViewsRequest struct {
	*tchttp.BaseRequest
	
	// <p>数据目录名</p>
	CatalogName *string `json:"CatalogName,omitnil,omitempty" name:"CatalogName"`

	// <p>数据库名</p>
	SchemaName *string `json:"SchemaName,omitnil,omitempty" name:"SchemaName"`

	// <p>调用时所在workspace唯一id</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>最大结果条数，默认10</p>
	MaxResults *int64 `json:"MaxResults,omitnil,omitempty" name:"MaxResults"`

	// <p>分页token</p>
	PageToken *string `json:"PageToken,omitnil,omitempty" name:"PageToken"`

	// <p>数据获取选项，可选，控制是否返回权限信息及按权限过滤</p>
	FetchOption *FetchOption `json:"FetchOption,omitnil,omitempty" name:"FetchOption"`

	// <p>数据源连接ID，可选（融合版新增字段）。非空→走分析版路径，空/缺省→走专业版TcLake路径。可通过 ListConnections 获取</p>
	ConnectionId *string `json:"ConnectionId,omitnil,omitempty" name:"ConnectionId"`

	// <p>数据目录来源，可选（Setats融合新增字段）。取值：METALAKE（专业版tclake）/ CONNECTION（分析版Linked Catalog）/ SETATS（Setats元数据）。路由优先级：显式非空CatalogSource &gt; 非空ConnectionId（视为CONNECTION）&gt; 默认METALAKE；CatalogSource非空时ConnectionId将被忽略。</p>
	CatalogSource *string `json:"CatalogSource,omitnil,omitempty" name:"CatalogSource"`
}

func (r *ListViewsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListViewsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "CatalogName")
	delete(f, "SchemaName")
	delete(f, "WorkspaceId")
	delete(f, "MaxResults")
	delete(f, "PageToken")
	delete(f, "FetchOption")
	delete(f, "ConnectionId")
	delete(f, "CatalogSource")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ListViewsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ListViewsResponseParams struct {
	// <p>操作结果</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Data *ListViewsRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ListViewsResponse struct {
	*tchttp.BaseResponse
	Response *ListViewsResponseParams `json:"Response"`
}

func (r *ListViewsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListViewsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ListViewsRsp struct {
	// view列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	Items []*ViewInfo `json:"Items,omitnil,omitempty" name:"Items"`

	// 下页分页token
	// 注意：此字段可能返回 null，表示取不到有效值。
	NextPageToken *string `json:"NextPageToken,omitnil,omitempty" name:"NextPageToken"`
}

// Predefined struct for user
type ListVolumesRequestParams struct {
	// <p>数据目录名称</p>
	CatalogName *string `json:"CatalogName,omitnil,omitempty" name:"CatalogName"`

	// <p>schema名称</p>
	SchemaName *string `json:"SchemaName,omitnil,omitempty" name:"SchemaName"`

	// <p>获取数量</p>
	MaxResults *int64 `json:"MaxResults,omitnil,omitempty" name:"MaxResults"`

	// <p>调用时所在workspace唯一id</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>分页信息</p>
	PageToken *string `json:"PageToken,omitnil,omitempty" name:"PageToken"`

	// <p>数据获取选项，可选，控制是否返回权限信息及按权限过滤</p>
	FetchOption *FetchOption `json:"FetchOption,omitnil,omitempty" name:"FetchOption"`
}

type ListVolumesRequest struct {
	*tchttp.BaseRequest
	
	// <p>数据目录名称</p>
	CatalogName *string `json:"CatalogName,omitnil,omitempty" name:"CatalogName"`

	// <p>schema名称</p>
	SchemaName *string `json:"SchemaName,omitnil,omitempty" name:"SchemaName"`

	// <p>获取数量</p>
	MaxResults *int64 `json:"MaxResults,omitnil,omitempty" name:"MaxResults"`

	// <p>调用时所在workspace唯一id</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>分页信息</p>
	PageToken *string `json:"PageToken,omitnil,omitempty" name:"PageToken"`

	// <p>数据获取选项，可选，控制是否返回权限信息及按权限过滤</p>
	FetchOption *FetchOption `json:"FetchOption,omitnil,omitempty" name:"FetchOption"`
}

func (r *ListVolumesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListVolumesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "CatalogName")
	delete(f, "SchemaName")
	delete(f, "MaxResults")
	delete(f, "WorkspaceId")
	delete(f, "PageToken")
	delete(f, "FetchOption")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ListVolumesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ListVolumesResponseParams struct {
	// <p>接口返回信息</p>
	Data *ListVolumesRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ListVolumesResponse struct {
	*tchttp.BaseResponse
	Response *ListVolumesResponseParams `json:"Response"`
}

func (r *ListVolumesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListVolumesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ListVolumesRsp struct {
	// 数据卷信息
	Items []*Volume `json:"Items,omitnil,omitempty" name:"Items"`

	// 总数据卷数量
	TotalCount *string `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 分页信息
	NextPageToken *string `json:"NextPageToken,omitnil,omitempty" name:"NextPageToken"`
}

// Predefined struct for user
type ListWorkflowRunsRequestParams struct {
	// <p>工作空间ID，可通过 ListWorkspaces 获取。必填</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>分页页码，从 1 开始。非必填，默认 1</p>
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// <p>每页大小。非必填，默认 10，取值范围 [10, 200]</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// <p>工作流ID，精确匹配。非必填，单值</p><p>取值参考：<a href="https://cloud.tencent.com/document/api/1835/138002">ListWorkflows</a> 返回值 <code>Data</code></p>
	WorkflowId *string `json:"WorkflowId,omitnil,omitempty" name:"WorkflowId"`

	// <p>工作流名称关键字，对 WorkflowName 做模糊匹配。非必填，单值</p>
	WorkflowNameKeyword *string `json:"WorkflowNameKeyword,omitnil,omitempty" name:"WorkflowNameKeyword"`

	// <p>运行创建时间下界，范围匹配（CreateTime &gt;= 本值），单位：毫秒时间戳。<br>非必填，单值，对应出参 WorkflowRun.CreateTime</p>
	CreateStartTime *string `json:"CreateStartTime,omitnil,omitempty" name:"CreateStartTime"`

	// <p>运行创建时间上界，范围匹配（CreateTime &lt;= 本值），单位：毫秒时间戳。<br>非必填，单值，对应出参 WorkflowRun.CreateTime</p>
	CreateEndTime *string `json:"CreateEndTime,omitnil,omitempty" name:"CreateEndTime"`

	// <p>运行状态，精确匹配。非必填，多选（多个值之间为 OR 关系）。运行状态。CREATE(&quot;初始化&quot;), QUEUED(&quot;等待中&quot;), PENDING(&quot;准备中&quot;), RUNNING(&quot;运行中&quot;), SKIPPED(&quot;跳过运行&quot;), SUCCESS(&quot;成功&quot;), FAILED(&quot;失败&quot;), TERMINATING(&quot;终止中&quot;), TERMINATED(&quot;终止&quot;), CANCELLED(&quot;被手动终止&quot;)等</p>
	RunStates []*string `json:"RunStates,omitnil,omitempty" name:"RunStates"`

	// <p>错误码，精确匹配。非必填，多选（多个值之间为 OR 关系）</p>
	ErrorCodeStrings []*string `json:"ErrorCodeStrings,omitnil,omitempty" name:"ErrorCodeStrings"`

	// <p>运行人UIN，精确匹配。非必填，多选（多个值之间为 OR 关系）</p>
	RunUserUins []*string `json:"RunUserUins,omitnil,omitempty" name:"RunUserUins"`

	// <p>标签名称ID，精确匹配，可通过标签相关接口获取。非必填，多选（多个值之间为 OR 关系）</p>
	LabelKeyIds []*string `json:"LabelKeyIds,omitnil,omitempty" name:"LabelKeyIds"`

	// <p>标签值ID，精确匹配，可通过标签相关接口获取。非必填，多选（多个值之间为 OR 关系）</p>
	LabelValueIds []*string `json:"LabelValueIds,omitnil,omitempty" name:"LabelValueIds"`

	// <p>排序条件，多个之间按数组顺序表示优先级。非必填，默认按 CreateTime Desc。<br>可排序字段白名单：CreateTime、EndTime、RunCostTime</p>
	OrderBys []*OrderBy `json:"OrderBys,omitnil,omitempty" name:"OrderBys"`
}

type ListWorkflowRunsRequest struct {
	*tchttp.BaseRequest
	
	// <p>工作空间ID，可通过 ListWorkspaces 获取。必填</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>分页页码，从 1 开始。非必填，默认 1</p>
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// <p>每页大小。非必填，默认 10，取值范围 [10, 200]</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// <p>工作流ID，精确匹配。非必填，单值</p><p>取值参考：<a href="https://cloud.tencent.com/document/api/1835/138002">ListWorkflows</a> 返回值 <code>Data</code></p>
	WorkflowId *string `json:"WorkflowId,omitnil,omitempty" name:"WorkflowId"`

	// <p>工作流名称关键字，对 WorkflowName 做模糊匹配。非必填，单值</p>
	WorkflowNameKeyword *string `json:"WorkflowNameKeyword,omitnil,omitempty" name:"WorkflowNameKeyword"`

	// <p>运行创建时间下界，范围匹配（CreateTime &gt;= 本值），单位：毫秒时间戳。<br>非必填，单值，对应出参 WorkflowRun.CreateTime</p>
	CreateStartTime *string `json:"CreateStartTime,omitnil,omitempty" name:"CreateStartTime"`

	// <p>运行创建时间上界，范围匹配（CreateTime &lt;= 本值），单位：毫秒时间戳。<br>非必填，单值，对应出参 WorkflowRun.CreateTime</p>
	CreateEndTime *string `json:"CreateEndTime,omitnil,omitempty" name:"CreateEndTime"`

	// <p>运行状态，精确匹配。非必填，多选（多个值之间为 OR 关系）。运行状态。CREATE(&quot;初始化&quot;), QUEUED(&quot;等待中&quot;), PENDING(&quot;准备中&quot;), RUNNING(&quot;运行中&quot;), SKIPPED(&quot;跳过运行&quot;), SUCCESS(&quot;成功&quot;), FAILED(&quot;失败&quot;), TERMINATING(&quot;终止中&quot;), TERMINATED(&quot;终止&quot;), CANCELLED(&quot;被手动终止&quot;)等</p>
	RunStates []*string `json:"RunStates,omitnil,omitempty" name:"RunStates"`

	// <p>错误码，精确匹配。非必填，多选（多个值之间为 OR 关系）</p>
	ErrorCodeStrings []*string `json:"ErrorCodeStrings,omitnil,omitempty" name:"ErrorCodeStrings"`

	// <p>运行人UIN，精确匹配。非必填，多选（多个值之间为 OR 关系）</p>
	RunUserUins []*string `json:"RunUserUins,omitnil,omitempty" name:"RunUserUins"`

	// <p>标签名称ID，精确匹配，可通过标签相关接口获取。非必填，多选（多个值之间为 OR 关系）</p>
	LabelKeyIds []*string `json:"LabelKeyIds,omitnil,omitempty" name:"LabelKeyIds"`

	// <p>标签值ID，精确匹配，可通过标签相关接口获取。非必填，多选（多个值之间为 OR 关系）</p>
	LabelValueIds []*string `json:"LabelValueIds,omitnil,omitempty" name:"LabelValueIds"`

	// <p>排序条件，多个之间按数组顺序表示优先级。非必填，默认按 CreateTime Desc。<br>可排序字段白名单：CreateTime、EndTime、RunCostTime</p>
	OrderBys []*OrderBy `json:"OrderBys,omitnil,omitempty" name:"OrderBys"`
}

func (r *ListWorkflowRunsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListWorkflowRunsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "WorkspaceId")
	delete(f, "PageNumber")
	delete(f, "PageSize")
	delete(f, "WorkflowId")
	delete(f, "WorkflowNameKeyword")
	delete(f, "CreateStartTime")
	delete(f, "CreateEndTime")
	delete(f, "RunStates")
	delete(f, "ErrorCodeStrings")
	delete(f, "RunUserUins")
	delete(f, "LabelKeyIds")
	delete(f, "LabelValueIds")
	delete(f, "OrderBys")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ListWorkflowRunsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ListWorkflowRunsResponseParams struct {
	// <p>工作流运行列表响应内容</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Data *ListWorkflowRunsRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ListWorkflowRunsResponse struct {
	*tchttp.BaseResponse
	Response *ListWorkflowRunsResponseParams `json:"Response"`
}

func (r *ListWorkflowRunsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListWorkflowRunsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ListWorkflowRunsRsp struct {
	// 当前页码
	// 注意：此字段可能返回 null，表示取不到有效值。
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// 每页大小
	// 注意：此字段可能返回 null，表示取不到有效值。
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// 总记录数
	// 注意：此字段可能返回 null，表示取不到有效值。
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 总页数
	// 注意：此字段可能返回 null，表示取不到有效值。
	TotalPageNumber *int64 `json:"TotalPageNumber,omitnil,omitempty" name:"TotalPageNumber"`

	// 工作流运行列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	Items []*WorkflowRun `json:"Items,omitnil,omitempty" name:"Items"`

	// 工作流运行状态数量统计。
	// 统计口径为当前筛选条件下的全量数据，不受 PageNumber / PageSize 影响
	// 注意：此字段可能返回 null，表示取不到有效值。
	BizStateEnumInfos []*ScheduleBizEnumBrief `json:"BizStateEnumInfos,omitnil,omitempty" name:"BizStateEnumInfos"`

	// 工作流运行错误码数量统计。
	// 统计口径为当前筛选条件下的全量数据，不受 PageNumber / PageSize 影响
	// 注意：此字段可能返回 null，表示取不到有效值。
	BizErrorCodeEnumInfos []*ScheduleBizEnumBrief `json:"BizErrorCodeEnumInfos,omitnil,omitempty" name:"BizErrorCodeEnumInfos"`
}

// Predefined struct for user
type ListWorkflowTaskRunsRequestParams struct {
	// <p>工作空间ID，可通过 ListWorkspaces 获取。必填</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>任务ID，可通过 ListWorkflowTasks 获取。非必填，精确匹配。与 WorkflowRunId 至少传一个：仅传 TaskId 时查询该任务的全部运行历史。</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>工作流运行ID，可通过 ListWorkflowRuns 获取。非必填，精确匹配。与 TaskId 至少传一个：仅传 WorkflowRunId 时查询该次工作流运行下的全部任务运行。</p>
	WorkflowRunId *string `json:"WorkflowRunId,omitnil,omitempty" name:"WorkflowRunId"`

	// <p>分页页码，从 1 开始。非必填，默认 1</p>
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// <p>每页大小。非必填，默认 10，取值范围 [10, 200]</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`
}

type ListWorkflowTaskRunsRequest struct {
	*tchttp.BaseRequest
	
	// <p>工作空间ID，可通过 ListWorkspaces 获取。必填</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>任务ID，可通过 ListWorkflowTasks 获取。非必填，精确匹配。与 WorkflowRunId 至少传一个：仅传 TaskId 时查询该任务的全部运行历史。</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>工作流运行ID，可通过 ListWorkflowRuns 获取。非必填，精确匹配。与 TaskId 至少传一个：仅传 WorkflowRunId 时查询该次工作流运行下的全部任务运行。</p>
	WorkflowRunId *string `json:"WorkflowRunId,omitnil,omitempty" name:"WorkflowRunId"`

	// <p>分页页码，从 1 开始。非必填，默认 1</p>
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// <p>每页大小。非必填，默认 10，取值范围 [10, 200]</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`
}

func (r *ListWorkflowTaskRunsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListWorkflowTaskRunsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "WorkspaceId")
	delete(f, "TaskId")
	delete(f, "WorkflowRunId")
	delete(f, "PageNumber")
	delete(f, "PageSize")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ListWorkflowTaskRunsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ListWorkflowTaskRunsResponseParams struct {
	// <p>查询工作流任务历史运行列表响应内容</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Data *ListWorkflowTaskRunsRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ListWorkflowTaskRunsResponse struct {
	*tchttp.BaseResponse
	Response *ListWorkflowTaskRunsResponseParams `json:"Response"`
}

func (r *ListWorkflowTaskRunsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListWorkflowTaskRunsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ListWorkflowTaskRunsRsp struct {
	// 当前页码
	// 注意：此字段可能返回 null，表示取不到有效值。
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// 每页大小
	// 注意：此字段可能返回 null，表示取不到有效值。
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// 总记录数
	// 注意：此字段可能返回 null，表示取不到有效值。
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 总页数
	// 注意：此字段可能返回 null，表示取不到有效值。
	TotalPageNumber *int64 `json:"TotalPageNumber,omitnil,omitempty" name:"TotalPageNumber"`

	// 任务运行历史列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	Items []*WorkflowTaskRun `json:"Items,omitnil,omitempty" name:"Items"`
}

// Predefined struct for user
type ListWorkflowsRequestParams struct {
	// <p>工作空间ID，可通过 ListWorkspaces 获取。必填</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>分页页码，从 1 开始。非必填，默认 1</p>
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// <p>每页大小。非必填，默认 10，取值范围 [10, 200]</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// <p>工作流名称关键字，对 WorkflowName 做模糊匹配。非必填，单值</p>
	WorkflowNameKeyword *string `json:"WorkflowNameKeyword,omitnil,omitempty" name:"WorkflowNameKeyword"`

	// <p>工作流名称，精确匹配。非必填，多选（多个值之间为 OR 关系）</p>
	WorkflowNames []*string `json:"WorkflowNames,omitnil,omitempty" name:"WorkflowNames"`

	// <p>工作流ID，精确匹配。非必填，多选（多个值之间为 OR 关系）</p><p>取值参考：<a href="https://cloud.tencent.com/document/api/1835/138002">ListWorkflows</a> 返回值 <code>Data</code></p>
	WorkflowIds []*string `json:"WorkflowIds,omitnil,omitempty" name:"WorkflowIds"`

	// <p>工作流运行人UIN，精确匹配。非必填，多选（多个值之间为 OR 关系）</p>
	RunUserUins []*string `json:"RunUserUins,omitnil,omitempty" name:"RunUserUins"`

	// <p>标签名称ID，精确匹配，可通过标签相关接口获取。非必填，多选（多个值之间为 OR 关系）</p>
	LabelKeyIds []*string `json:"LabelKeyIds,omitnil,omitempty" name:"LabelKeyIds"`

	// <p>标签值ID，精确匹配，可通过标签相关接口获取。非必填，多选（多个值之间为 OR 关系）</p>
	LabelValueIds []*string `json:"LabelValueIds,omitnil,omitempty" name:"LabelValueIds"`

	// <p>快速筛选类型。非必填，单值，当前仅支持 MY_FAVORITE（我收藏的）</p>
	QuickSelectionType *string `json:"QuickSelectionType,omitnil,omitempty" name:"QuickSelectionType"`

	// <p>排序条件，多个之间按数组顺序表示优先级。非必填。可排序字段白名单：CreateTime</p>
	OrderBys []*OrderBy `json:"OrderBys,omitnil,omitempty" name:"OrderBys"`
}

type ListWorkflowsRequest struct {
	*tchttp.BaseRequest
	
	// <p>工作空间ID，可通过 ListWorkspaces 获取。必填</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>分页页码，从 1 开始。非必填，默认 1</p>
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// <p>每页大小。非必填，默认 10，取值范围 [10, 200]</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// <p>工作流名称关键字，对 WorkflowName 做模糊匹配。非必填，单值</p>
	WorkflowNameKeyword *string `json:"WorkflowNameKeyword,omitnil,omitempty" name:"WorkflowNameKeyword"`

	// <p>工作流名称，精确匹配。非必填，多选（多个值之间为 OR 关系）</p>
	WorkflowNames []*string `json:"WorkflowNames,omitnil,omitempty" name:"WorkflowNames"`

	// <p>工作流ID，精确匹配。非必填，多选（多个值之间为 OR 关系）</p><p>取值参考：<a href="https://cloud.tencent.com/document/api/1835/138002">ListWorkflows</a> 返回值 <code>Data</code></p>
	WorkflowIds []*string `json:"WorkflowIds,omitnil,omitempty" name:"WorkflowIds"`

	// <p>工作流运行人UIN，精确匹配。非必填，多选（多个值之间为 OR 关系）</p>
	RunUserUins []*string `json:"RunUserUins,omitnil,omitempty" name:"RunUserUins"`

	// <p>标签名称ID，精确匹配，可通过标签相关接口获取。非必填，多选（多个值之间为 OR 关系）</p>
	LabelKeyIds []*string `json:"LabelKeyIds,omitnil,omitempty" name:"LabelKeyIds"`

	// <p>标签值ID，精确匹配，可通过标签相关接口获取。非必填，多选（多个值之间为 OR 关系）</p>
	LabelValueIds []*string `json:"LabelValueIds,omitnil,omitempty" name:"LabelValueIds"`

	// <p>快速筛选类型。非必填，单值，当前仅支持 MY_FAVORITE（我收藏的）</p>
	QuickSelectionType *string `json:"QuickSelectionType,omitnil,omitempty" name:"QuickSelectionType"`

	// <p>排序条件，多个之间按数组顺序表示优先级。非必填。可排序字段白名单：CreateTime</p>
	OrderBys []*OrderBy `json:"OrderBys,omitnil,omitempty" name:"OrderBys"`
}

func (r *ListWorkflowsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListWorkflowsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "WorkspaceId")
	delete(f, "PageNumber")
	delete(f, "PageSize")
	delete(f, "WorkflowNameKeyword")
	delete(f, "WorkflowNames")
	delete(f, "WorkflowIds")
	delete(f, "RunUserUins")
	delete(f, "LabelKeyIds")
	delete(f, "LabelValueIds")
	delete(f, "QuickSelectionType")
	delete(f, "OrderBys")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ListWorkflowsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ListWorkflowsResponseParams struct {
	// <p>查询工作流列表响应内容</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Data *ListWorkflowsRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ListWorkflowsResponse struct {
	*tchttp.BaseResponse
	Response *ListWorkflowsResponseParams `json:"Response"`
}

func (r *ListWorkflowsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListWorkflowsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ListWorkflowsRsp struct {
	// 当前页码
	// 注意：此字段可能返回 null，表示取不到有效值。
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// 每页大小
	// 注意：此字段可能返回 null，表示取不到有效值。
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// 总记录数
	// 注意：此字段可能返回 null，表示取不到有效值。
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 总页数
	// 注意：此字段可能返回 null，表示取不到有效值。
	TotalPageNumber *int64 `json:"TotalPageNumber,omitnil,omitempty" name:"TotalPageNumber"`

	// 工作流列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	Items []*WorkflowBrief `json:"Items,omitnil,omitempty" name:"Items"`
}

// Predefined struct for user
type ListWorkspaceGroupUsersRequestParams struct {
	// <p>工作空间id</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>用户组ID，可通过 ListWorkspaceGroups 接口获取</p>
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// <p>关键字，支持按用户名模糊搜索</p>
	NameKeywords *string `json:"NameKeywords,omitnil,omitempty" name:"NameKeywords"`

	// <p>用户UIN列表，按UIN精确筛选</p>
	UserUins []*string `json:"UserUins,omitnil,omitempty" name:"UserUins"`

	// <p>&quot;OrderBys&quot;: [{&quot;Name&quot;: &quot;CreateTime&quot;, &quot;Direction&quot;: &quot;DESC&quot; }]</p>
	OrderBys []*OrderBy `json:"OrderBys,omitnil,omitempty" name:"OrderBys"`

	// <p>页码，从1开始，默认1</p>
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// <p>每页大小</p><p>取值范围：[1, 100]</p><p>默认值：10</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`
}

type ListWorkspaceGroupUsersRequest struct {
	*tchttp.BaseRequest
	
	// <p>工作空间id</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>用户组ID，可通过 ListWorkspaceGroups 接口获取</p>
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// <p>关键字，支持按用户名模糊搜索</p>
	NameKeywords *string `json:"NameKeywords,omitnil,omitempty" name:"NameKeywords"`

	// <p>用户UIN列表，按UIN精确筛选</p>
	UserUins []*string `json:"UserUins,omitnil,omitempty" name:"UserUins"`

	// <p>&quot;OrderBys&quot;: [{&quot;Name&quot;: &quot;CreateTime&quot;, &quot;Direction&quot;: &quot;DESC&quot; }]</p>
	OrderBys []*OrderBy `json:"OrderBys,omitnil,omitempty" name:"OrderBys"`

	// <p>页码，从1开始，默认1</p>
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// <p>每页大小</p><p>取值范围：[1, 100]</p><p>默认值：10</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`
}

func (r *ListWorkspaceGroupUsersRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListWorkspaceGroupUsersRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "WorkspaceId")
	delete(f, "GroupId")
	delete(f, "NameKeywords")
	delete(f, "UserUins")
	delete(f, "OrderBys")
	delete(f, "PageNumber")
	delete(f, "PageSize")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ListWorkspaceGroupUsersRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ListWorkspaceGroupUsersResponseParams struct {
	// <p>返回结果</p>
	Data *ListWorkspaceGroupUsersRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ListWorkspaceGroupUsersResponse struct {
	*tchttp.BaseResponse
	Response *ListWorkspaceGroupUsersResponseParams `json:"Response"`
}

func (r *ListWorkspaceGroupUsersResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListWorkspaceGroupUsersResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ListWorkspaceGroupUsersRsp struct {
	// <p>用户列表</p>
	Items []*GroupUserInfo `json:"Items,omitnil,omitempty" name:"Items"`

	// <p>当前页码</p><p>默认值：1</p>
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// <p>每页大小</p><p>默认值：10</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// <p>总记录数</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>总页数</p>
	TotalPageNumber *int64 `json:"TotalPageNumber,omitnil,omitempty" name:"TotalPageNumber"`
}

// Predefined struct for user
type ListWorkspaceGroupsRequestParams struct {
	// <p>工作空间ID</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>通过用户组ID批量查询；用户组ID可通过 ListWorkspaceGroups 接口获取</p>
	GroupIds []*string `json:"GroupIds,omitnil,omitempty" name:"GroupIds"`

	// <p>用户组名称模糊匹配</p>
	GroupKeyword *string `json:"GroupKeyword,omitnil,omitempty" name:"GroupKeyword"`

	// <p>用于过滤角色关联的用户组；可通过 ListWorkspaceRoles 接口获取</p>
	RoleIds []*string `json:"RoleIds,omitnil,omitempty" name:"RoleIds"`

	// <p>多字段排序，如 [{Name: 'CreateTime', Direction: 'Desc'}]；传入单个即单字段排序，默认按创建时间降序</p>
	OrderBys []*OrderBy `json:"OrderBys,omitnil,omitempty" name:"OrderBys"`

	// <p>页码，从1开始，默认1；小于1时按1处理</p>
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// <p>每页大小，默认10，取值范围为 [1,100]，越界时自动收敛到边界值</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// <p>用户组类型筛选。取值为枚举数值的字符串形式："0"=控制台系统类型（包含全部user）、"1"=控制台自定义类型、"2"=工作空间系统类型（包含工作空间全部user）、"3"=工作空间自定义类型</p>
	GroupType *string `json:"GroupType,omitnil,omitempty" name:"GroupType"`
}

type ListWorkspaceGroupsRequest struct {
	*tchttp.BaseRequest
	
	// <p>工作空间ID</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>通过用户组ID批量查询；用户组ID可通过 ListWorkspaceGroups 接口获取</p>
	GroupIds []*string `json:"GroupIds,omitnil,omitempty" name:"GroupIds"`

	// <p>用户组名称模糊匹配</p>
	GroupKeyword *string `json:"GroupKeyword,omitnil,omitempty" name:"GroupKeyword"`

	// <p>用于过滤角色关联的用户组；可通过 ListWorkspaceRoles 接口获取</p>
	RoleIds []*string `json:"RoleIds,omitnil,omitempty" name:"RoleIds"`

	// <p>多字段排序，如 [{Name: 'CreateTime', Direction: 'Desc'}]；传入单个即单字段排序，默认按创建时间降序</p>
	OrderBys []*OrderBy `json:"OrderBys,omitnil,omitempty" name:"OrderBys"`

	// <p>页码，从1开始，默认1；小于1时按1处理</p>
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// <p>每页大小，默认10，取值范围为 [1,100]，越界时自动收敛到边界值</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// <p>用户组类型筛选。取值为枚举数值的字符串形式："0"=控制台系统类型（包含全部user）、"1"=控制台自定义类型、"2"=工作空间系统类型（包含工作空间全部user）、"3"=工作空间自定义类型</p>
	GroupType *string `json:"GroupType,omitnil,omitempty" name:"GroupType"`
}

func (r *ListWorkspaceGroupsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListWorkspaceGroupsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "WorkspaceId")
	delete(f, "GroupIds")
	delete(f, "GroupKeyword")
	delete(f, "RoleIds")
	delete(f, "OrderBys")
	delete(f, "PageNumber")
	delete(f, "PageSize")
	delete(f, "GroupType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ListWorkspaceGroupsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ListWorkspaceGroupsResponseParams struct {
	// <p>工作空间用户组列表</p>
	Data *ListWorkspaceGroupsRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ListWorkspaceGroupsResponse struct {
	*tchttp.BaseResponse
	Response *ListWorkspaceGroupsResponseParams `json:"Response"`
}

func (r *ListWorkspaceGroupsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListWorkspaceGroupsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ListWorkspaceGroupsRsp struct {
	// 用户组列表
	Items []*WorkspaceGroupInfo `json:"Items,omitnil,omitempty" name:"Items"`

	// 当前页码
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// 每页大小
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// 总记录数
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 总页数
	TotalPageNumber *int64 `json:"TotalPageNumber,omitnil,omitempty" name:"TotalPageNumber"`
}

// Predefined struct for user
type ListWorkspaceRolesRequestParams struct {
	// <p>工作空间ID</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>关键字，支持按角色名称模糊搜索</p>
	NameKeyword *string `json:"NameKeyword,omitnil,omitempty" name:"NameKeyword"`

	// <p>页码，从1开始，默认1</p><p>默认值：1</p>
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// <p>每页大小，默认10，取值范围为 [1,100]，越界时自动收敛到边界值</p><p>默认值：10</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`
}

type ListWorkspaceRolesRequest struct {
	*tchttp.BaseRequest
	
	// <p>工作空间ID</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>关键字，支持按角色名称模糊搜索</p>
	NameKeyword *string `json:"NameKeyword,omitnil,omitempty" name:"NameKeyword"`

	// <p>页码，从1开始，默认1</p><p>默认值：1</p>
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// <p>每页大小，默认10，取值范围为 [1,100]，越界时自动收敛到边界值</p><p>默认值：10</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`
}

func (r *ListWorkspaceRolesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListWorkspaceRolesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "WorkspaceId")
	delete(f, "NameKeyword")
	delete(f, "PageNumber")
	delete(f, "PageSize")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ListWorkspaceRolesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ListWorkspaceRolesResponseParams struct {
	// <p>工作空间角色结果</p>
	Data *ListWorkspaceRolesRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ListWorkspaceRolesResponse struct {
	*tchttp.BaseResponse
	Response *ListWorkspaceRolesResponseParams `json:"Response"`
}

func (r *ListWorkspaceRolesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListWorkspaceRolesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ListWorkspaceRolesRsp struct {
	// <p>角色列表</p>
	Items []*Role `json:"Items,omitnil,omitempty" name:"Items"`

	// <p>当前页码</p>
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// <p>每页大小</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// <p>总记录数</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>总页数</p>
	TotalPageNumber *int64 `json:"TotalPageNumber,omitnil,omitempty" name:"TotalPageNumber"`
}

// Predefined struct for user
type ListWorkspaceUsersRequestParams struct {
	// <p>工作空间ID</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>用户名称或 UIN 模糊匹配</p>
	UserKeyword *string `json:"UserKeyword,omitnil,omitempty" name:"UserKeyword"`

	// <p>角色ID列表，过滤角色关联的用户；可通过 ListWorkspaceRoles 接口获取</p>
	RoleIds []*string `json:"RoleIds,omitnil,omitempty" name:"RoleIds"`

	// <p>用户UIN列表，按UIN精确筛选</p>
	UserUins []*string `json:"UserUins,omitnil,omitempty" name:"UserUins"`

	// <p>排序字段列表，如 [{Name: CreateTime, Direction: DESC}]；传入单个即单字段排序，默认按创建时间降序</p>
	OrderBys []*OrderBy `json:"OrderBys,omitnil,omitempty" name:"OrderBys"`

	// <p>页码，默认1，从1开始；小于1时按1处理</p>
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// <p>每页条数，默认10，取值范围为 [1,100]，越界时自动收敛到边界值</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// <p>扩展信息（首次请求为空，翻页请求带响应中的ExtendInfo。连续翻页且item涉及权限过滤等场景，用于定位下次offset）</p>
	ExtendInfo *string `json:"ExtendInfo,omitnil,omitempty" name:"ExtendInfo"`
}

type ListWorkspaceUsersRequest struct {
	*tchttp.BaseRequest
	
	// <p>工作空间ID</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>用户名称或 UIN 模糊匹配</p>
	UserKeyword *string `json:"UserKeyword,omitnil,omitempty" name:"UserKeyword"`

	// <p>角色ID列表，过滤角色关联的用户；可通过 ListWorkspaceRoles 接口获取</p>
	RoleIds []*string `json:"RoleIds,omitnil,omitempty" name:"RoleIds"`

	// <p>用户UIN列表，按UIN精确筛选</p>
	UserUins []*string `json:"UserUins,omitnil,omitempty" name:"UserUins"`

	// <p>排序字段列表，如 [{Name: CreateTime, Direction: DESC}]；传入单个即单字段排序，默认按创建时间降序</p>
	OrderBys []*OrderBy `json:"OrderBys,omitnil,omitempty" name:"OrderBys"`

	// <p>页码，默认1，从1开始；小于1时按1处理</p>
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// <p>每页条数，默认10，取值范围为 [1,100]，越界时自动收敛到边界值</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// <p>扩展信息（首次请求为空，翻页请求带响应中的ExtendInfo。连续翻页且item涉及权限过滤等场景，用于定位下次offset）</p>
	ExtendInfo *string `json:"ExtendInfo,omitnil,omitempty" name:"ExtendInfo"`
}

func (r *ListWorkspaceUsersRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListWorkspaceUsersRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "WorkspaceId")
	delete(f, "UserKeyword")
	delete(f, "RoleIds")
	delete(f, "UserUins")
	delete(f, "OrderBys")
	delete(f, "PageNumber")
	delete(f, "PageSize")
	delete(f, "ExtendInfo")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ListWorkspaceUsersRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ListWorkspaceUsersResponseParams struct {
	// <p>查询工作空间用户列表响应</p>
	Data *ListWorkspaceUsersRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ListWorkspaceUsersResponse struct {
	*tchttp.BaseResponse
	Response *ListWorkspaceUsersResponseParams `json:"Response"`
}

func (r *ListWorkspaceUsersResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListWorkspaceUsersResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ListWorkspaceUsersRsp struct {
	// 用户列表
	Items []*WorkspaceUserInfo `json:"Items,omitnil,omitempty" name:"Items"`

	// 当前页码
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// 每页大小
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// 总记录数
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 总页数
	TotalPageNumber *int64 `json:"TotalPageNumber,omitnil,omitempty" name:"TotalPageNumber"`

	// 扩展信息（连续翻页场景由服务端返回，下次翻页请求原样带上）
	ExtendInfo *string `json:"ExtendInfo,omitnil,omitempty" name:"ExtendInfo"`
}

// Predefined struct for user
type ListWorkspacesRequestParams struct {
	// <p>工作空间ID精确匹配</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>工作空间名称模糊匹配</p>
	WorkspaceKeyword *string `json:"WorkspaceKeyword,omitnil,omitempty" name:"WorkspaceKeyword"`

	// <p>工作空间状态过滤（多选）：0=未指定 1=创建中 2=创建失败 3=正常运行中 4=已删除</p>
	StatusList []*int64 `json:"StatusList,omitnil,omitempty" name:"StatusList"`

	// <p>多字段排序，如 [{Name: 'CreateTime', Direction: 'Desc'}]；传入单个即单字段排序，默认按创建时间降序</p>
	OrderBys []*OrderBy `json:"OrderBys,omitnil,omitempty" name:"OrderBys"`

	// <p>页码，从1开始，默认1</p>
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// <p>每页大小，默认10，最小10，最大100</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// <p>工作空间地域过滤（多选），如 ap-guangzhou</p>
	WorkspaceRegion []*string `json:"WorkspaceRegion,omitnil,omitempty" name:"WorkspaceRegion"`

	// <p>创建者UIN过滤（多选）</p>
	Creator []*string `json:"Creator,omitnil,omitempty" name:"Creator"`
}

type ListWorkspacesRequest struct {
	*tchttp.BaseRequest
	
	// <p>工作空间ID精确匹配</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>工作空间名称模糊匹配</p>
	WorkspaceKeyword *string `json:"WorkspaceKeyword,omitnil,omitempty" name:"WorkspaceKeyword"`

	// <p>工作空间状态过滤（多选）：0=未指定 1=创建中 2=创建失败 3=正常运行中 4=已删除</p>
	StatusList []*int64 `json:"StatusList,omitnil,omitempty" name:"StatusList"`

	// <p>多字段排序，如 [{Name: 'CreateTime', Direction: 'Desc'}]；传入单个即单字段排序，默认按创建时间降序</p>
	OrderBys []*OrderBy `json:"OrderBys,omitnil,omitempty" name:"OrderBys"`

	// <p>页码，从1开始，默认1</p>
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// <p>每页大小，默认10，最小10，最大100</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// <p>工作空间地域过滤（多选），如 ap-guangzhou</p>
	WorkspaceRegion []*string `json:"WorkspaceRegion,omitnil,omitempty" name:"WorkspaceRegion"`

	// <p>创建者UIN过滤（多选）</p>
	Creator []*string `json:"Creator,omitnil,omitempty" name:"Creator"`
}

func (r *ListWorkspacesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListWorkspacesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "WorkspaceId")
	delete(f, "WorkspaceKeyword")
	delete(f, "StatusList")
	delete(f, "OrderBys")
	delete(f, "PageNumber")
	delete(f, "PageSize")
	delete(f, "WorkspaceRegion")
	delete(f, "Creator")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ListWorkspacesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ListWorkspacesResponseParams struct {
	// <p>工作空间列表</p>
	Data *ListWorkspacesRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ListWorkspacesResponse struct {
	*tchttp.BaseResponse
	Response *ListWorkspacesResponseParams `json:"Response"`
}

func (r *ListWorkspacesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListWorkspacesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ListWorkspacesRsp struct {
	// <p>工作空间列表</p>
	Items []*WorkspaceInfo `json:"Items,omitnil,omitempty" name:"Items"`

	// <p>当前页码</p>
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// <p>每页大小</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// <p>总记录数</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>总页数</p>
	TotalPageNumber *int64 `json:"TotalPageNumber,omitnil,omitempty" name:"TotalPageNumber"`

	// <p>是否控制台管理员</p>
	IsConsoleAdmin *bool `json:"IsConsoleAdmin,omitnil,omitempty" name:"IsConsoleAdmin"`
}

type Literal struct {
	// 数值
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`

	// 类型
	DataType *string `json:"DataType,omitnil,omitempty" name:"DataType"`
}

type LocationInfo struct {
	// 存储位置名
	LocationName *string `json:"LocationName,omitnil,omitempty" name:"LocationName"`

	// 存储位置URI
	LocationUri *string `json:"LocationUri,omitnil,omitempty" name:"LocationUri"`

	// 存储位置描述
	Comment *string `json:"Comment,omitnil,omitempty" name:"Comment"`

	// 存储位置属性
	Properties []*KVPair `json:"Properties,omitnil,omitempty" name:"Properties"`

	// 审计信息
	Audit *Audit `json:"Audit,omitnil,omitempty" name:"Audit"`
}

type LocationUpdate struct {
	// 更新类型，取值：modify_location_name、modify_location_comment、modify_location_properties、modify_file_event_subscription（操作COS文件事件订阅，WeData侧联动不透传TCLake；配合请求顶层FileEventSubscription字段：有值=开启/编辑订阅，未设置=关闭订阅）
	UpdateType *string `json:"UpdateType,omitnil,omitempty" name:"UpdateType"`

	// 新的备注，可选，UpdateType 为 modify_location_comment 时使用
	NewComment *string `json:"NewComment,omitnil,omitempty" name:"NewComment"`

	// 新增/修改的属性键值对列表，可选，UpdateType 为 modify_location_properties 时使用
	SetProperties []*KVPair `json:"SetProperties,omitnil,omitempty" name:"SetProperties"`

	// 要移除的属性key列表，可选，UpdateType 为 modify_location_properties 时使用
	RemoveProperties []*string `json:"RemoveProperties,omitnil,omitempty" name:"RemoveProperties"`

	// 新的名称，可选，UpdateType 为 modify_location_name 时使用
	NewName *string `json:"NewName,omitnil,omitempty" name:"NewName"`
}

type MetaCollectTriggerConfig struct {
	// <p>周期类型，必填。取值：</p><ul><li>ONE_TIME_CYCLE：一次性（不周期触发，创建时立即运行一次，CrontabExpression 不填）</li><li>HOUR_CYCLE：每小时，CrontabExpression 形如 0 30 * * * ?</li><li>DAY_CYCLE：每天，CrontabExpression 形如 0 0 2 * * ?</li><li>WEEK_CYCLE：每周，CrontabExpression 形如 0 0 2 ? * MON,THU</li><li>MONTH_CYCLE：每月，CrontabExpression 形如 0 0 2 1,15,L * ?</li></ul><p>不支持分钟级、年级周期；最小触发间隔 1 小时</p>
	CycleType *string `json:"CycleType,omitnil,omitempty" name:"CycleType"`

	// <p>配置方式，选填。仅支持 COMMON（常规，按 CycleType 配置周期），不填默认 COMMON</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ConfigMode *string `json:"ConfigMode,omitnil,omitempty" name:"ConfigMode"`

	// <p>Cron 表达式（Quartz 6 段：秒 分 时 日 月 周），CycleType 非 ONE_TIME_CYCLE 时必填；须与 CycleType 及 Minute / Hour / WeekDays / MonthDays 明细一致</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CrontabExpression *string `json:"CrontabExpression,omitnil,omitempty" name:"CrontabExpression"`

	// <p>调度时区（IANA 时区名），选填，如 Asia/Shanghai、UTC；不填默认 Asia/Shanghai</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SchedulerTimeZone *string `json:"SchedulerTimeZone,omitnil,omitempty" name:"SchedulerTimeZone"`

	// <p>调度生效起始时间（毫秒时间戳），选填，0 表示不限</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>调度生效截止时间（毫秒时间戳），选填，0 表示不限；非 0 时必须大于 StartTime</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>周期明细-分钟（0~59），选填；HOUR_CYCLE 时用于前端回显，须与 CrontabExpression 分钟位一致</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Minute *int64 `json:"Minute,omitnil,omitempty" name:"Minute"`

	// <p>周期明细-小时（0~23），选填；DAY_CYCLE / WEEK_CYCLE / MONTH_CYCLE 时用于前端回显，须与 CrontabExpression 小时位一致</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Hour *int64 `json:"Hour,omitnil,omitempty" name:"Hour"`

	// <p>周期明细-星期，选填；WEEK_CYCLE 时用于前端回显。取值 1~7（1=周一 … 7=周日），须与 CrontabExpression 星期位一致</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	WeekDays []*int64 `json:"WeekDays,omitnil,omitempty" name:"WeekDays"`

	// <p>周期明细-日期，选填；MONTH_CYCLE 时用于前端回显。取值 1~31，-1 表示月末（Cron 中的 L），须与 CrontabExpression 日期位一致</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	MonthDays []*int64 `json:"MonthDays,omitnil,omitempty" name:"MonthDays"`
}

type MetaOwner struct {
	// 元数据名称（全名）:catalog.schema.table
	// 注意：此字段可能返回 null，表示取不到有效值。
	FullName *string `json:"FullName,omitnil,omitempty" name:"FullName"`

	// 所有者类型:User
	// 注意：此字段可能返回 null，表示取不到有效值。
	OwnerType *string `json:"OwnerType,omitnil,omitempty" name:"OwnerType"`

	// 所有者:唯一标识(uin)
	// 注意：此字段可能返回 null，表示取不到有效值。
	Owner *string `json:"Owner,omitnil,omitempty" name:"Owner"`

	// 所有者名称
	// 注意：此字段可能返回 null，表示取不到有效值。
	OwnerName *string `json:"OwnerName,omitnil,omitempty" name:"OwnerName"`

	// 数据目录来源，取值参考 CatalogSourceEnum：METALAKE / CONNECTION / SETATS。ListMetaOwners 走新参数 Catalogs 查询时，按入参回填；走旧参数 FullNames 查询时，按请求顶层 CatalogSource 回填（默认 METALAKE）
	// 注意：此字段可能返回 null，表示取不到有效值。
	CatalogSource *string `json:"CatalogSource,omitnil,omitempty" name:"CatalogSource"`

	// 数据源连接ID，与入参 Catalogs[].ConnectionId 对应。CatalogSource=CONNECTION 时返回该连接ID，用于区分同名目录的归属；METALAKE / SETATS 来源为空。
	// 注意：此字段可能返回 null，表示取不到有效值。
	ConnectionId *string `json:"ConnectionId,omitnil,omitempty" name:"ConnectionId"`
}

type ModelInfo struct {
	// <p>模型名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>catalog信息</p>
	CatalogName *string `json:"CatalogName,omitnil,omitempty" name:"CatalogName"`

	// <p>schema 信息</p>
	SchemaName *string `json:"SchemaName,omitnil,omitempty" name:"SchemaName"`

	// <p>模型描述</p>
	Comment *string `json:"Comment,omitnil,omitempty" name:"Comment"`

	// <p>最新版本号</p>
	LatestVersion *string `json:"LatestVersion,omitnil,omitempty" name:"LatestVersion"`

	// <p>扩展数据</p>
	Properties []*KVPair `json:"Properties,omitnil,omitempty" name:"Properties"`

	// <p>审计数据</p>
	Audit *Audit `json:"Audit,omitnil,omitempty" name:"Audit"`

	// <p>责任人信息</p>
	MetaOwner *MetaOwner `json:"MetaOwner,omitnil,omitempty" name:"MetaOwner"`

	// <p>id</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>资产全局唯一ID</p>
	AssetGuid *string `json:"AssetGuid,omitnil,omitempty" name:"AssetGuid"`

	// <p>当前用户对该实体的权限信息</p>
	PermissionDetail *PermissionDetail `json:"PermissionDetail,omitnil,omitempty" name:"PermissionDetail"`

	// <p>标签信息列表。注意：仅当请求中 FetchTags=true 时返回，默认不返回</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Tags []*CommonTagInfo `json:"Tags,omitnil,omitempty" name:"Tags"`
}

type ModelVersionInfo struct {
	// <p>版本号</p>
	Version *string `json:"Version,omitnil,omitempty" name:"Version"`

	// <p>模型版本uri</p>
	Uri *string `json:"Uri,omitnil,omitempty" name:"Uri"`

	// <p>描述信息</p>
	Comment *string `json:"Comment,omitnil,omitempty" name:"Comment"`

	// <p>扩展参数</p>
	Properties []*KVPair `json:"Properties,omitnil,omitempty" name:"Properties"`

	// <p>别名</p>
	Aliases []*string `json:"Aliases,omitnil,omitempty" name:"Aliases"`

	// <p>审计信息</p>
	Audit *Audit `json:"Audit,omitnil,omitempty" name:"Audit"`

	// <p>数据目录名</p>
	CatalogName *string `json:"CatalogName,omitnil,omitempty" name:"CatalogName"`

	// <p>Schema名</p>
	SchemaName *string `json:"SchemaName,omitnil,omitempty" name:"SchemaName"`

	// <p>模型名字</p>
	ModelName *string `json:"ModelName,omitnil,omitempty" name:"ModelName"`

	// <p>标签列表</p>
	Tags []*AssetTagVote `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>资产全局唯一ID</p>
	AssetGuid *string `json:"AssetGuid,omitnil,omitempty" name:"AssetGuid"`
}

type MonitorMetricBrief struct {
	// 监控指标 ID，创建时无需传入，由服务端生成
	// 注意：此字段可能返回 null，表示取不到有效值。
	MonitorMetricId *string `json:"MonitorMetricId,omitnil,omitempty" name:"MonitorMetricId"`

	// 告警的监控对象类型，如工作流、任务等，当前支持 1. WORKFLOW 2. TASK
	// 注意：此字段可能返回 null，表示取不到有效值。
	AlarmMonitorType *string `json:"AlarmMonitorType,omitnil,omitempty" name:"AlarmMonitorType"`

	// 监控指标列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	Metrics []*MonitorMetricItem `json:"Metrics,omitnil,omitempty" name:"Metrics"`
}

type MonitorMetricItem struct {
	// 监控指标类型,有三种类型：1. RUN_DURATION（运行时长）2. WAIT_DURATION（等待时长）3. COMPLETION_TIME（完成时间）
	// 注意：此字段可能返回 null，表示取不到有效值。
	MetricType *string `json:"MetricType,omitnil,omitempty" name:"MetricType"`

	// 警告阈值，单位为毫秒级别，对于COMPLETION_TIME:从当日时间点00:00起算
	// 注意：此字段可能返回 null，表示取不到有效值。
	WarningThreshold *string `json:"WarningThreshold,omitnil,omitempty" name:"WarningThreshold"`

	// 超时阈值，单位为毫秒级别，对于COMPLETION_TIME:从当日时间点00:00起算
	// 注意：此字段可能返回 null，表示取不到有效值。
	TimeoutThreshold *string `json:"TimeoutThreshold,omitnil,omitempty" name:"TimeoutThreshold"`
}

type NameIdentifier struct {
	// <p>名称</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>命名空间</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Namespace []*string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// <p>元数据来源，取值：METALAKE（专业版tclake）/ CONNECTION（分析版Linked Catalog）/ SETATS（Setats元数据）。响应体始终返回具体来源值，不会返回CATALOG_SOURCE_ALL。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CatalogSource *string `json:"CatalogSource,omitnil,omitempty" name:"CatalogSource"`

	// <p>TCLAKE Catalog取值：（注册中0，待测试1，连接成功2，连接失败3，删除中4，已删除5）<br>SETATS Catalog取值：（Creating=30, Available=31, Deleted=32, Scaling=33, Isolated=34, Failed=35，未知=0）</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>数据源连接ID（仅 CONNECTION 来源时返回）</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ConnectionId *string `json:"ConnectionId,omitnil,omitempty" name:"ConnectionId"`

	// <p>数据源连接名称（仅CatalogSource=CONNECTION）</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ConnectionName *string `json:"ConnectionName,omitnil,omitempty" name:"ConnectionName"`

	// <p>数据源类型（仅 CONNECTION 来源时返回）</p>
	ConnectionType *string `json:"ConnectionType,omitnil,omitempty" name:"ConnectionType"`
}

type NodeDataVO struct {
	// 数据源ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	DatasourceId *string `json:"DatasourceId,omitnil,omitempty" name:"DatasourceId"`

	// 数据源名称
	// 注意：此字段可能返回 null，表示取不到有效值。
	DatasourceName *string `json:"DatasourceName,omitnil,omitempty" name:"DatasourceName"`

	// 数据目录名称
	// 注意：此字段可能返回 null，表示取不到有效值。
	CatalogName *string `json:"CatalogName,omitnil,omitempty" name:"CatalogName"`

	// 库ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	DatabaseId *string `json:"DatabaseId,omitnil,omitempty" name:"DatabaseId"`

	// 库名称
	// 注意：此字段可能返回 null，表示取不到有效值。
	DatabaseName *string `json:"DatabaseName,omitnil,omitempty" name:"DatabaseName"`

	// 表ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	TableId *string `json:"TableId,omitnil,omitempty" name:"TableId"`

	// 表名
	// 注意：此字段可能返回 null，表示取不到有效值。
	TableName *string `json:"TableName,omitnil,omitempty" name:"TableName"`

	// 表中文名
	// 注意：此字段可能返回 null，表示取不到有效值。
	TableNameCn *string `json:"TableNameCn,omitnil,omitempty" name:"TableNameCn"`

	// 表描述
	// 注意：此字段可能返回 null，表示取不到有效值。
	TableDesc *string `json:"TableDesc,omitnil,omitempty" name:"TableDesc"`

	// 表类型
	// 注意：此字段可能返回 null，表示取不到有效值。
	TableType *string `json:"TableType,omitnil,omitempty" name:"TableType"`

	// 是否主表
	// 注意：此字段可能返回 null，表示取不到有效值。
	MainNode *bool `json:"MainNode,omitnil,omitempty" name:"MainNode"`

	// 字段列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	ColList []*ColVO `json:"ColList,omitnil,omitempty" name:"ColList"`

	// 表达式列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	ExpressionList []*ExpressionVO `json:"ExpressionList,omitnil,omitempty" name:"ExpressionList"`

	// 接入类型: 0-PLATFORM
	// 注意：此字段可能返回 null，表示取不到有效值。
	AccessType *int64 `json:"AccessType,omitnil,omitempty" name:"AccessType"`

	// 来源类型: 0-数据表 1-逻辑视图
	// 注意：此字段可能返回 null，表示取不到有效值。
	SourceCategory *int64 `json:"SourceCategory,omitnil,omitempty" name:"SourceCategory"`

	// 逻辑视图ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	LogicalViewId *string `json:"LogicalViewId,omitnil,omitempty" name:"LogicalViewId"`
}

type NodeTreeVO struct {
	// 节点列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	NodeList []*NodeVO `json:"NodeList,omitnil,omitempty" name:"NodeList"`

	// 连接列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	EdgeList []*EdgeVO `json:"EdgeList,omitnil,omitempty" name:"EdgeList"`
}

type NodeVO struct {
	// 节点ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	NodeId *string `json:"NodeId,omitnil,omitempty" name:"NodeId"`

	// 节点类型
	// 注意：此字段可能返回 null，表示取不到有效值。
	NodeType *string `json:"NodeType,omitnil,omitempty" name:"NodeType"`

	// 节点坐标
	// 注意：此字段可能返回 null，表示取不到有效值。
	Position *string `json:"Position,omitnil,omitempty" name:"Position"`

	// 节点数据
	// 注意：此字段可能返回 null，表示取不到有效值。
	NodeData *NodeDataVO `json:"NodeData,omitnil,omitempty" name:"NodeData"`
}

type OffsetWindowVO struct {
	// 偏移窗口值
	// 注意：此字段可能返回 null，表示取不到有效值。
	OffsetWindowValue *string `json:"OffsetWindowValue,omitnil,omitempty" name:"OffsetWindowValue"`

	// 时间单位: 1-NANOSECOND 2-MICROSECOND 3-MILLISECOND 4-SECOND 5-MINUTE 6-HOUR 7-DAY 8-WEEK 9-MONTH 10-QUARTER 11-YEAR -999-UNKNOW
	// 注意：此字段可能返回 null，表示取不到有效值。
	OffsetWindowUnit *int64 `json:"OffsetWindowUnit,omitnil,omitempty" name:"OffsetWindowUnit"`
}

type OrderBy struct {
	// 排序方向，Asc（升序）或 Desc（降序），大小写不敏感
	Direction *string `json:"Direction,omitnil,omitempty" name:"Direction"`

	// 排序字段名
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`
}

type Owner struct {
	// 用户ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	UserId *string `json:"UserId,omitnil,omitempty" name:"UserId"`

	// 用户名称
	// 注意：此字段可能返回 null，表示取不到有效值。
	UserName *string `json:"UserName,omitnil,omitempty" name:"UserName"`

	//  0:USER, 1:GROUP
	Type *int64 `json:"Type,omitnil,omitempty" name:"Type"`
}

type ParamInfo struct {
	// 参数ID，创建时无需传入，由服务端生成
	// 注意：此字段可能返回 null，表示取不到有效值。
	ParamId *string `json:"ParamId,omitnil,omitempty" name:"ParamId"`

	// 参数名
	// 注意：此字段可能返回 null，表示取不到有效值。
	ParamKey *string `json:"ParamKey,omitnil,omitempty" name:"ParamKey"`

	// 参数值
	// 注意：此字段可能返回 null，表示取不到有效值。
	ParamValue *string `json:"ParamValue,omitnil,omitempty" name:"ParamValue"`
}

type Partitioning struct {
	// 转换策略
	Strategy *string `json:"Strategy,omitnil,omitempty" name:"Strategy"`

	// 分桶策略参数
	NumBuckets *int64 `json:"NumBuckets,omitnil,omitempty" name:"NumBuckets"`

	// 字段名称
	FieldNames []*string `json:"FieldNames,omitnil,omitempty" name:"FieldNames"`

	// 策略参数
	Width *int64 `json:"Width,omitnil,omitempty" name:"Width"`

	// 字段名称
	FieldName []*string `json:"FieldName,omitnil,omitempty" name:"FieldName"`

	// 按年分区策略
	YearPartitioning *SingleFieldPartitioning `json:"YearPartitioning,omitnil,omitempty" name:"YearPartitioning"`

	// 按月分区策略
	MonthPartitioning *SingleFieldPartitioning `json:"MonthPartitioning,omitnil,omitempty" name:"MonthPartitioning"`

	// 按天分区策略
	DayPartitioning *SingleFieldPartitioning `json:"DayPartitioning,omitnil,omitempty" name:"DayPartitioning"`

	// 按小时分区策略
	HourPartitioning *SingleFieldPartitioning `json:"HourPartitioning,omitnil,omitempty" name:"HourPartitioning"`

	// 按字段分区策略
	IdentityPartitioning *SingleFieldPartitioning `json:"IdentityPartitioning,omitnil,omitempty" name:"IdentityPartitioning"`

	// 列表分区策略
	ListPartitioning *ListPartitioning `json:"ListPartitioning,omitnil,omitempty" name:"ListPartitioning"`

	// 范围分区策略
	RangePartitioning *RangePartitioning `json:"RangePartitioning,omitnil,omitempty" name:"RangePartitioning"`

	// 分桶分区策略
	BucketPartitioning *BucketPartitioning `json:"BucketPartitioning,omitnil,omitempty" name:"BucketPartitioning"`

	// 截断分区策略
	TruncatePartitioning *TruncatePartitioning `json:"TruncatePartitioning,omitnil,omitempty" name:"TruncatePartitioning"`
}

type PayInfoOpenAPI struct {
	// 自动续费。枚举值：0-手动续费（默认）、1-自动续费、2-明确不续费；后付费无需续费，固定 0
	AutoRenew *int64 `json:"AutoRenew,omitnil,omitempty" name:"AutoRenew"`

	// 购买/续费时长，包年包月必填，最少 1，最长 120
	TimeSpan *int64 `json:"TimeSpan,omitnil,omitempty" name:"TimeSpan"`

	// 时长单位。枚举值：m（月，默认）、y（年）；实时集群包年包月仅接受 m 或 y
	TimeUnit *string `json:"TimeUnit,omitnil,omitempty" name:"TimeUnit"`
}

type PermissionDetail struct {
	// 当前用户对该实体拥有的权限列表
	Permissions []*string `json:"Permissions,omitnil,omitempty" name:"Permissions"`

	// catalog在工作空间上的权限信息（可选）。取值：WORKSPACE_READONLY（只读）或WORKSPACE_READWRITE（读写）
	CatalogWorkspacePrivilege *string `json:"CatalogWorkspacePrivilege,omitnil,omitempty" name:"CatalogWorkspacePrivilege"`

	// deny权限总列表（用户deny ∪ 角色deny ∪ 继承deny，已去重，已从Permissions中排除）
	DenyPrivilegeList []*string `json:"DenyPrivilegeList,omitnil,omitempty" name:"DenyPrivilegeList"`
}

type PermissionFailItem struct {
	// 失败的授权项
	Grant *PermissionGrantItem `json:"Grant,omitnil,omitempty" name:"Grant"`

	// 失败原因
	FailReason *string `json:"FailReason,omitnil,omitempty" name:"FailReason"`
}

type PermissionGrant struct {
	// 用户UIN或用户组ID
	PrincipalUin *string `json:"PrincipalUin,omitnil,omitempty" name:"PrincipalUin"`

	// 参考 web_standard_enum.proto -> PrincipalType（User / Group / Owner）
	PrincipalType *string `json:"PrincipalType,omitnil,omitempty" name:"PrincipalType"`

	// 用户名或用户组名
	PrincipalName *string `json:"PrincipalName,omitnil,omitempty" name:"PrincipalName"`

	// 参考 web_standard_enum.proto -> PermissionType（MANAGE / EDIT / RUN / VIEW / USE）
	Permission *string `json:"Permission,omitnil,omitempty" name:"Permission"`

	// 是否继承自父级
	IsInherit *bool `json:"IsInherit,omitnil,omitempty" name:"IsInherit"`

	// 是否是实体拥有者
	IsOwner *bool `json:"IsOwner,omitnil,omitempty" name:"IsOwner"`

	// 是否是系统管理员
	IsAdmin *bool `json:"IsAdmin,omitnil,omitempty" name:"IsAdmin"`
}

type PermissionGrantItem struct {
	// 必填，用户UIN或用户组ID，max_len=64
	PrincipalUin *string `json:"PrincipalUin,omitnil,omitempty" name:"PrincipalUin"`

	// 必填，参考 web_standard_enum.proto -> PrincipalType（User / Group / Owner）
	PrincipalType *string `json:"PrincipalType,omitnil,omitempty" name:"PrincipalType"`

	// 必填，实体ID，max_len=128
	EntityId *string `json:"EntityId,omitnil,omitempty" name:"EntityId"`

	// 必填，实体类型，参考 ListEntityTypeMetas 返回值为准
	EntityType *string `json:"EntityType,omitnil,omitempty" name:"EntityType"`

	// 必填，参考 web_standard_enum.proto -> PermissionType（MANAGE / EDIT / RUN / VIEW / USE）
	Permission *string `json:"Permission,omitnil,omitempty" name:"Permission"`
}

type PlatformStatusRsp struct {
	// 通用返回
	// 注意：此字段可能返回 null，表示取不到有效值。
	Status *bool `json:"Status,omitnil,omitempty" name:"Status"`
}

// Predefined struct for user
type PublishQueryRequestParams struct {
	// <p>SQL脚本ID，必填。来源：CreateQuery / ListQueries 接口返回的 QueryId</p>
	QueryId *string `json:"QueryId,omitnil,omitempty" name:"QueryId"`

	// <p>工作空间ID，必填</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>SQL脚本配置，可选</p>
	QueryConfig *QueryConfig `json:"QueryConfig,omitnil,omitempty" name:"QueryConfig"`

	// <p>SQL脚本存储信息（含脚本内容），可选</p>
	Storage *QueryStorage `json:"Storage,omitnil,omitempty" name:"Storage"`
}

type PublishQueryRequest struct {
	*tchttp.BaseRequest
	
	// <p>SQL脚本ID，必填。来源：CreateQuery / ListQueries 接口返回的 QueryId</p>
	QueryId *string `json:"QueryId,omitnil,omitempty" name:"QueryId"`

	// <p>工作空间ID，必填</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>SQL脚本配置，可选</p>
	QueryConfig *QueryConfig `json:"QueryConfig,omitnil,omitempty" name:"QueryConfig"`

	// <p>SQL脚本存储信息（含脚本内容），可选</p>
	Storage *QueryStorage `json:"Storage,omitnil,omitempty" name:"Storage"`
}

func (r *PublishQueryRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *PublishQueryRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "QueryId")
	delete(f, "WorkspaceId")
	delete(f, "QueryConfig")
	delete(f, "Storage")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "PublishQueryRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type PublishQueryResponseParams struct {
	// <p>发布SQL脚本返回</p>
	Data *PublishQueryRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type PublishQueryResponse struct {
	*tchttp.BaseResponse
	Response *PublishQueryResponseParams `json:"Response"`
}

func (r *PublishQueryResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *PublishQueryResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type PublishQueryRsp struct {
	// 发布结果：true(成功) 或 false(失败)
	Status *bool `json:"Status,omitnil,omitempty" name:"Status"`
}

type QueryBrief struct {
	// SQL脚本ID
	QueryId *string `json:"QueryId,omitnil,omitempty" name:"QueryId"`

	// 更新时间戳(毫秒)
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`
}

type QueryConfig struct {
	// <p>SQL脚本高级配置，base64</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AdvanceConfig *string `json:"AdvanceConfig,omitnil,omitempty" name:"AdvanceConfig"`

	// <p>SQL脚本默认catalog</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DefaultCatalog *string `json:"DefaultCatalog,omitnil,omitempty" name:"DefaultCatalog"`

	// <p>SQL脚本默认schema</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DefaultSchema *string `json:"DefaultSchema,omitnil,omitempty" name:"DefaultSchema"`

	// <p>SQL脚本额外参数，json字符串</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ExtraParams *string `json:"ExtraParams,omitnil,omitempty" name:"ExtraParams"`

	// <p>SQL脚本参数信息，json字符串</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Params *string `json:"Params,omitnil,omitempty" name:"Params"`

	// <p>SQL脚本绑定的资源组ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>SQL脚本语法标记</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SqlSyntax *string `json:"SqlSyntax,omitnil,omitempty" name:"SqlSyntax"`

	// <p>平台集群id</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`

	// <p>默认 Catalog 的来源类型，用于区分默认 Catalog 属于哪一套 Catalog 体系，可选。长度上限 32。取值：METALAKE - TC Catalog（元数据湖 Catalog）；SETATS - Setats Catalog。空值/非法值时后端读取兜底为 METALAKE。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DefaultCatalogSource *string `json:"DefaultCatalogSource,omitnil,omitempty" name:"DefaultCatalogSource"`
}

type QueryResultColumn struct {
	// 字段名称
	ColumnName *string `json:"ColumnName,omitnil,omitempty" name:"ColumnName"`

	// 字段类型
	ColumnType *string `json:"ColumnType,omitnil,omitempty" name:"ColumnType"`

	// 字段注释（可选）
	Comment *string `json:"Comment,omitnil,omitempty" name:"Comment"`
}

type QueryRsp struct {
	// <p>应用ID</p>
	AppId *string `json:"AppId,omitnil,omitempty" name:"AppId"`

	// <p>创建时间戳(毫秒)</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>SQL脚本创建人UIN</p>
	CreateUserUin *string `json:"CreateUserUin,omitnil,omitempty" name:"CreateUserUin"`

	// <p>SQL脚本负责人UIN</p>
	InchargeUserUin *string `json:"InchargeUserUin,omitnil,omitempty" name:"InchargeUserUin"`

	// <p>父文件夹ID，根目录为空</p>
	ParentFolderId *string `json:"ParentFolderId,omitnil,omitempty" name:"ParentFolderId"`

	// <p>节点全路径，由各节点名称组成，如 /aaa/bbb/ccc.sql</p>
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`

	// <p>权限信息</p>
	Permissions *string `json:"Permissions,omitnil,omitempty" name:"Permissions"`

	// <p>SQL脚本配置</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	QueryConfig *QueryConfig `json:"QueryConfig,omitnil,omitempty" name:"QueryConfig"`

	// <p>SQL脚本ID</p>
	QueryId *string `json:"QueryId,omitnil,omitempty" name:"QueryId"`

	// <p>SQL脚本名称</p>
	QueryName *string `json:"QueryName,omitnil,omitempty" name:"QueryName"`

	// <p>是否已发布</p>
	ReleaseStatus *bool `json:"ReleaseStatus,omitnil,omitempty" name:"ReleaseStatus"`

	// <p>状态：active(活跃) 或 deleted(已删除)</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>SQL脚本存储信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Storage *QueryStorage `json:"Storage,omitnil,omitempty" name:"Storage"`

	// <p>更新时间戳(毫秒)</p>
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// <p>SQL脚本最近一次操作人UIN</p>
	UpdateUserUin *string `json:"UpdateUserUin,omitnil,omitempty" name:"UpdateUserUin"`

	// <p>工作空间ID</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`
}

type QueryRun struct {
	// <p>结束时间戳(毫秒)</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>运行失败的错误信息</p>
	ErrorMessage *string `json:"ErrorMessage,omitnil,omitempty" name:"ErrorMessage"`

	// <p>子查询执行记录</p>
	Executions []*QueryRunExecution `json:"Executions,omitnil,omitempty" name:"Executions"`

	// <p>SQL脚本ID</p>
	QueryId *string `json:"QueryId,omitnil,omitempty" name:"QueryId"`

	// <p>运行记录ID</p>
	RunId *string `json:"RunId,omitnil,omitempty" name:"RunId"`

	// <p>运行记录名称</p>
	RunName *string `json:"RunName,omitnil,omitempty" name:"RunName"`

	// <p>开始时间戳(毫秒)</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>运行状态</p><p>枚举值：</p><ul><li>FAILED： 运行失败</li><li>RUNNING： 运行中</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>执行耗时(毫秒)</p>
	TimeCost *string `json:"TimeCost,omitnil,omitempty" name:"TimeCost"`

	// <p>SQL语法标记快照：SPARK_SQL-Spark SQL语法(默认)，DORIS_SQL-Doris SQL语法</p><p>枚举值：</p><ul><li>SPARK_SQL： Spark SQL语法</li><li>DORIS_SQL： Doris SQL语法</li></ul>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SqlSyntax *string `json:"SqlSyntax,omitnil,omitempty" name:"SqlSyntax"`
}

type QueryRunExecution struct {
	// <p>子查询执行内容</p>
	Content *string `json:"Content,omitnil,omitempty" name:"Content"`

	// <p>结束执行时间(秒)</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>执行失败的错误信息</p>
	ErrorMessage *string `json:"ErrorMessage,omitnil,omitempty" name:"ErrorMessage"`

	// <p>子查询执行ID</p>
	ExecutionId *string `json:"ExecutionId,omitnil,omitempty" name:"ExecutionId"`

	// <p>子查询名称</p>
	ExecutionName *string `json:"ExecutionName,omitnil,omitempty" name:"ExecutionName"`

	// <p>开始执行时间(秒)</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>子查询状态</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>执行耗时(毫秒)</p>
	TimeCost *string `json:"TimeCost,omitnil,omitempty" name:"TimeCost"`
}

type QueryStorage struct {
	// <p>SQL脚本内容，Content 必须改传 base64</p>
	Content *string `json:"Content,omitnil,omitempty" name:"Content"`

	// <p>存储path</p>
	StoragePath *string `json:"StoragePath,omitnil,omitempty" name:"StoragePath"`

	// <p>存储类型，参考 platform_business.Workspace.StorageType</p><p>枚举值：</p><ul><li>1： 读/写请求中携带文件内容</li><li>2： 存储是cos</li></ul>
	StorageType *int64 `json:"StorageType,omitnil,omitempty" name:"StorageType"`
}

type RangePartition struct {
	// 分区名
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 下界
	Lower *Literal `json:"Lower,omitnil,omitempty" name:"Lower"`

	// 上界
	Upper *Literal `json:"Upper,omitnil,omitempty" name:"Upper"`

	// 属性
	Properties []*KVPair `json:"Properties,omitnil,omitempty" name:"Properties"`
}

type RangePartitioning struct {
	// 分区字段
	FieldName *string `json:"FieldName,omitnil,omitempty" name:"FieldName"`

	// 分区
	Assignments []*RangePartition `json:"Assignments,omitnil,omitempty" name:"Assignments"`
}

// Predefined struct for user
type ReadProductJsonRequestParams struct {
	// <p>工作空间ID</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>沙盒runtimeId</p>
	RuntimeId *string `json:"RuntimeId,omitnil,omitempty" name:"RuntimeId"`

	// <p>沙盒sessionId</p>
	SessionId *string `json:"SessionId,omitnil,omitempty" name:"SessionId"`
}

type ReadProductJsonRequest struct {
	*tchttp.BaseRequest
	
	// <p>工作空间ID</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>沙盒runtimeId</p>
	RuntimeId *string `json:"RuntimeId,omitnil,omitempty" name:"RuntimeId"`

	// <p>沙盒sessionId</p>
	SessionId *string `json:"SessionId,omitnil,omitempty" name:"SessionId"`
}

func (r *ReadProductJsonRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ReadProductJsonRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "WorkspaceId")
	delete(f, "RuntimeId")
	delete(f, "SessionId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ReadProductJsonRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ReadProductJsonResponseParams struct {
	// <p>返回对象实体</p>
	Data *ReadProductJsonRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ReadProductJsonResponse struct {
	*tchttp.BaseResponse
	Response *ReadProductJsonResponseParams `json:"Response"`
}

func (r *ReadProductJsonResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ReadProductJsonResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ReadProductJsonRsp struct {
	// <p>文件路径</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`

	// <p>文件大小</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Size *string `json:"Size,omitnil,omitempty" name:"Size"`

	// <p>文件内容</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Content *string `json:"Content,omitnil,omitempty" name:"Content"`

	// <p>请求状态码 0-成功，其他-异常</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ResultCode *int64 `json:"ResultCode,omitnil,omitempty" name:"ResultCode"`

	// <p>返回结果提示信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Message *string `json:"Message,omitnil,omitempty" name:"Message"`
}

type ReleasedQuery struct {
	// 节点路径，用/分隔
	NodePath *string `json:"NodePath,omitnil,omitempty" name:"NodePath"`

	// SQL脚本配置
	// 注意：此字段可能返回 null，表示取不到有效值。
	QueryConfig *QueryConfig `json:"QueryConfig,omitnil,omitempty" name:"QueryConfig"`

	// SQL脚本ID
	QueryId *string `json:"QueryId,omitnil,omitempty" name:"QueryId"`

	// SQL脚本名称
	QueryName *string `json:"QueryName,omitnil,omitempty" name:"QueryName"`

	// 发布版本ID
	VersionId *string `json:"VersionId,omitnil,omitempty" name:"VersionId"`
}

// Predefined struct for user
type RemoveConsoleUsersRequestParams struct {
	// <p>必填，待移除的用户 UIN 列表，单次最多10个</p>
	UserUins []*string `json:"UserUins,omitnil,omitempty" name:"UserUins"`
}

type RemoveConsoleUsersRequest struct {
	*tchttp.BaseRequest
	
	// <p>必填，待移除的用户 UIN 列表，单次最多10个</p>
	UserUins []*string `json:"UserUins,omitnil,omitempty" name:"UserUins"`
}

func (r *RemoveConsoleUsersRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RemoveConsoleUsersRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "UserUins")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "RemoveConsoleUsersRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RemoveConsoleUsersResponseParams struct {
	// <p>批量移除控制台用户结果</p>
	Data *RemoveConsoleUsersRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type RemoveConsoleUsersResponse struct {
	*tchttp.BaseResponse
	Response *RemoveConsoleUsersResponseParams `json:"Response"`
}

func (r *RemoveConsoleUsersResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RemoveConsoleUsersResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type RemoveConsoleUsersRsp struct {
	// <p>请求已完成处理；即使部分失败也为 true，逐个结果以 SuccessUins/FailItems 为准</p>
	Status *bool `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>删除成功的用户 UIN 列表</p>
	SuccessUins []*string `json:"SuccessUins,omitnil,omitempty" name:"SuccessUins"`

	// <p>失败项列表（Item 为用户 UIN，FailReason 为失败原因）</p>
	FailItems []*CommonFailItem `json:"FailItems,omitnil,omitempty" name:"FailItems"`
}

// Predefined struct for user
type RemoveWorkspaceGroupsRequestParams struct {
	// <p>用户组ID列表，可通过 ListWorkspaceGroups 接口获取</p>
	GroupIds []*string `json:"GroupIds,omitnil,omitempty" name:"GroupIds"`

	// <p>工作空间ID</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`
}

type RemoveWorkspaceGroupsRequest struct {
	*tchttp.BaseRequest
	
	// <p>用户组ID列表，可通过 ListWorkspaceGroups 接口获取</p>
	GroupIds []*string `json:"GroupIds,omitnil,omitempty" name:"GroupIds"`

	// <p>工作空间ID</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`
}

func (r *RemoveWorkspaceGroupsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RemoveWorkspaceGroupsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GroupIds")
	delete(f, "WorkspaceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "RemoveWorkspaceGroupsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RemoveWorkspaceGroupsResponseParams struct {
	// <p>移除工作空间用户组是否成功</p>
	Data *PlatformStatusRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type RemoveWorkspaceGroupsResponse struct {
	*tchttp.BaseResponse
	Response *RemoveWorkspaceGroupsResponseParams `json:"Response"`
}

func (r *RemoveWorkspaceGroupsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RemoveWorkspaceGroupsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RemoveWorkspaceUsersRequestParams struct {
	// <p>必填，待移除的用户 UIN 列表，用户 UIN 可通过 ListWorkspaceUsers 接口获取，单次最多10个</p>
	UserUins []*string `json:"UserUins,omitnil,omitempty" name:"UserUins"`

	// <p>工作空间ID</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`
}

type RemoveWorkspaceUsersRequest struct {
	*tchttp.BaseRequest
	
	// <p>必填，待移除的用户 UIN 列表，用户 UIN 可通过 ListWorkspaceUsers 接口获取，单次最多10个</p>
	UserUins []*string `json:"UserUins,omitnil,omitempty" name:"UserUins"`

	// <p>工作空间ID</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`
}

func (r *RemoveWorkspaceUsersRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RemoveWorkspaceUsersRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "UserUins")
	delete(f, "WorkspaceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "RemoveWorkspaceUsersRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RemoveWorkspaceUsersResponseParams struct {
	// <p>批量移除工作空间用户结果</p>
	Data *RemoveWorkspaceUsersRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type RemoveWorkspaceUsersResponse struct {
	*tchttp.BaseResponse
	Response *RemoveWorkspaceUsersResponseParams `json:"Response"`
}

func (r *RemoveWorkspaceUsersResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RemoveWorkspaceUsersResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type RemoveWorkspaceUsersRsp struct {
	// <p>请求已完成处理；即使部分失败也为 true，逐个结果以 SuccessUins/FailItems 为准</p>
	Status *bool `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>移除成功的用户 UIN 列表</p>
	SuccessUins []*string `json:"SuccessUins,omitnil,omitempty" name:"SuccessUins"`

	// <p>失败项列表（Item 为用户 UIN，FailReason 为失败原因）</p>
	FailItems []*CommonFailItem `json:"FailItems,omitnil,omitempty" name:"FailItems"`
}

// Predefined struct for user
type RerunWorkflowRunRequestParams struct {
	// <p>工作空间ID，可通过 ListWorkspaces 获取。必填</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>工作流ID，可通过 ListWorkflows 获取。必填</p>
	WorkflowId *string `json:"WorkflowId,omitnil,omitempty" name:"WorkflowId"`

	// <p>工作流运行ID，可通过 ListWorkflowRuns 获取。必填</p>
	WorkflowRunId *string `json:"WorkflowRunId,omitnil,omitempty" name:"WorkflowRunId"`

	// <p>运行类型。必填。取值：1 普通运行，2 高级运行</p>
	RunType *int64 `json:"RunType,omitnil,omitempty" name:"RunType"`

	// <p>运行类型为高级运行时填写的自定义运行参数</p>
	AdvancedParams []*TaskSchedulingParameterBrief `json:"AdvancedParams,omitnil,omitempty" name:"AdvancedParams"`

	// <p>本次需要重跑指定的任务ID集合，可通过 ListWorkflowTasks 获取，不传默认重跑该工作流下所有任务</p>
	TaskIds []*string `json:"TaskIds,omitnil,omitempty" name:"TaskIds"`

	// <p>计划调度时间列表配置</p>
	ScheduledTimeConfig *ScheduledTimeConfig `json:"ScheduledTimeConfig,omitnil,omitempty" name:"ScheduledTimeConfig"`
}

type RerunWorkflowRunRequest struct {
	*tchttp.BaseRequest
	
	// <p>工作空间ID，可通过 ListWorkspaces 获取。必填</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>工作流ID，可通过 ListWorkflows 获取。必填</p>
	WorkflowId *string `json:"WorkflowId,omitnil,omitempty" name:"WorkflowId"`

	// <p>工作流运行ID，可通过 ListWorkflowRuns 获取。必填</p>
	WorkflowRunId *string `json:"WorkflowRunId,omitnil,omitempty" name:"WorkflowRunId"`

	// <p>运行类型。必填。取值：1 普通运行，2 高级运行</p>
	RunType *int64 `json:"RunType,omitnil,omitempty" name:"RunType"`

	// <p>运行类型为高级运行时填写的自定义运行参数</p>
	AdvancedParams []*TaskSchedulingParameterBrief `json:"AdvancedParams,omitnil,omitempty" name:"AdvancedParams"`

	// <p>本次需要重跑指定的任务ID集合，可通过 ListWorkflowTasks 获取，不传默认重跑该工作流下所有任务</p>
	TaskIds []*string `json:"TaskIds,omitnil,omitempty" name:"TaskIds"`

	// <p>计划调度时间列表配置</p>
	ScheduledTimeConfig *ScheduledTimeConfig `json:"ScheduledTimeConfig,omitnil,omitempty" name:"ScheduledTimeConfig"`
}

func (r *RerunWorkflowRunRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RerunWorkflowRunRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "WorkspaceId")
	delete(f, "WorkflowId")
	delete(f, "WorkflowRunId")
	delete(f, "RunType")
	delete(f, "AdvancedParams")
	delete(f, "TaskIds")
	delete(f, "ScheduledTimeConfig")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "RerunWorkflowRunRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RerunWorkflowRunResponseParams struct {
	// <p>重跑工作流响应内容</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Data *AsyncActionRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type RerunWorkflowRunResponse struct {
	*tchttp.BaseResponse
	Response *RerunWorkflowRunResponseParams `json:"Response"`
}

func (r *RerunWorkflowRunResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RerunWorkflowRunResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ResourceGroupInfo struct {
	// <p>资源组ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// <p>资源组名称</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ResourceGroupName *string `json:"ResourceGroupName,omitnil,omitempty" name:"ResourceGroupName"`

	// <p>资源组状态</p><p>参数格式：0 // 未指定 1 // 待创建 2 // 创建中 3 // 运行中 4 // 已停止 5 // 停止中 6 // 启动中 7 // 更新中 8 // 删除中 9 // 已删除 10 // 用户主动启动 / 自动启动（有任务提交且自动启停开启） 11 // 可用: 仅存在于数据计算型 12 // 不可用: 仅存在于数据计算型 13 // 失败</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ResourceGroupStatus *string `json:"ResourceGroupStatus,omitnil,omitempty" name:"ResourceGroupStatus"`
}

// Predefined struct for user
type RevokeEntityPermissionRequestParams struct {
	// <p>工作空间ID</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>回收列表，最多100条</p>
	Grants []*PermissionGrantItem `json:"Grants,omitnil,omitempty" name:"Grants"`
}

type RevokeEntityPermissionRequest struct {
	*tchttp.BaseRequest
	
	// <p>工作空间ID</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>回收列表，最多100条</p>
	Grants []*PermissionGrantItem `json:"Grants,omitnil,omitempty" name:"Grants"`
}

func (r *RevokeEntityPermissionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RevokeEntityPermissionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "WorkspaceId")
	delete(f, "Grants")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "RevokeEntityPermissionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RevokeEntityPermissionResponseParams struct {
	// <p>响应数据</p>
	Data *RevokeEntityPermissionRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type RevokeEntityPermissionResponse struct {
	*tchttp.BaseResponse
	Response *RevokeEntityPermissionResponseParams `json:"Response"`
}

func (r *RevokeEntityPermissionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RevokeEntityPermissionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type RevokeEntityPermissionRsp struct {
	// 是否全部成功回收
	AllSuccess *bool `json:"AllSuccess,omitnil,omitempty" name:"AllSuccess"`

	// 回收失败的项
	FailedItems []*PermissionFailItem `json:"FailedItems,omitnil,omitempty" name:"FailedItems"`
}

type Role struct {
	// <p>角色基本信息</p>
	BasicInfo *RoleBasicInfo `json:"BasicInfo,omitnil,omitempty" name:"BasicInfo"`

	// <p>角色权限</p>
	Permissions []*RolePermission `json:"Permissions,omitnil,omitempty" name:"Permissions"`
}

type RoleBasicInfo struct {
	// <p>角色ID，可通过 ListWorkspaceRoles / ListConsoleRoles 接口获取；创建/更新角色时无需填写（由系统自动生成，创建成功后从响应 Data.RoleId 获取）</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>角色名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>角色描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>显示名称</p>
	DisplayName *string `json:"DisplayName,omitnil,omitempty" name:"DisplayName"`

	// <p>角色类型：workspace=工作空间系统角色，workspace_custom=工作空间自定义角色，console=控制台角色；查询时返回，创建时无需填写（系统固定创建自定义角色）</p>
	RoleType *string `json:"RoleType,omitnil,omitempty" name:"RoleType"`

	// <p>角色来源（查询侧字段，创建时无需填写）：0=未指定，1=用户直绑，2=用户组继承，3=两者都有</p>
	Source *int64 `json:"Source,omitnil,omitempty" name:"Source"`

	// <p>继承来源的用户组名称列表（查询侧字段，创建时无需填写），Source=1 时为空</p>
	GroupNames []*string `json:"GroupNames,omitnil,omitempty" name:"GroupNames"`
}

type RoleMetaData struct {
	// 创建者
	Creator *string `json:"Creator,omitnil,omitempty" name:"Creator"`

	// 创建时间
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 更新者
	Updater *string `json:"Updater,omitnil,omitempty" name:"Updater"`

	// 更新时间
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`
}

type RolePermission struct {
	// <p>模块ID，须为当前租户已开通的功能模块（叶子节点）的模块ID（层级编码字符串，如 101=快速开始、109=工作流、116101103=工作空间管理_角色权限），非法值返回 InvalidParameterValue。模块清单获取方式：调用 ListWorkspaceModules 接口查询工作空间模块列表，取返回 Items[].ModuleId 字段（IsLeaf 为 true 的叶子节点）；也可通过控制台「工作空间设置-角色权限」页面查看</p>
	ModuleId *string `json:"ModuleId,omitnil,omitempty" name:"ModuleId"`

	// <p>模块访问权限，单值：R=只读，RW=读写，RWD=读写删除，N=无权限</p>
	Permissions *string `json:"Permissions,omitnil,omitempty" name:"Permissions"`
}

type RunActionBrief struct {
	// 工作流ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	WorkflowId *string `json:"WorkflowId,omitnil,omitempty" name:"WorkflowId"`

	// 工作流名称
	// 注意：此字段可能返回 null，表示取不到有效值。
	WorkflowName *string `json:"WorkflowName,omitnil,omitempty" name:"WorkflowName"`

	// 操作动作ID，用于追踪具体的执行动作
	// 注意：此字段可能返回 null，表示取不到有效值。
	RunActionId *string `json:"RunActionId,omitnil,omitempty" name:"RunActionId"`

	// 失败错误信息，操作失败时返回具体的错误描述
	// 注意：此字段可能返回 null，表示取不到有效值。
	ErrorMessage *string `json:"ErrorMessage,omitnil,omitempty" name:"ErrorMessage"`

	// 操作状态，true 表示成功，false 表示失败
	// 注意：此字段可能返回 null，表示取不到有效值。
	OpStatus *bool `json:"OpStatus,omitnil,omitempty" name:"OpStatus"`

	// 工作流运行ID。运行工作流场景为本次新创建的运行ID；重跑 / 终止场景为被操作的运行ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	WorkflowRunId *string `json:"WorkflowRunId,omitnil,omitempty" name:"WorkflowRunId"`
}

// Predefined struct for user
type RunWorkflowRequestParams struct {
	// <p>工作空间ID，可通过 ListWorkspaces 获取。必填</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>工作流ID，可通过 ListWorkflows 获取。必填</p>
	WorkflowId *string `json:"WorkflowId,omitnil,omitempty" name:"WorkflowId"`

	// <p>运行类型。必填。取值：1 普通运行，2 高级运行</p>
	RunType *int64 `json:"RunType,omitnil,omitempty" name:"RunType"`

	// <p>运行类型为高级运行时填写的自定义运行参数</p>
	AdvancedParams []*TaskSchedulingParameterBrief `json:"AdvancedParams,omitnil,omitempty" name:"AdvancedParams"`

	// <p>本次需要运行指定的任务ID集合，可通过 ListWorkflowTasks 获取，不传默认运行该工作流下所有任务</p>
	TaskIds []*string `json:"TaskIds,omitnil,omitempty" name:"TaskIds"`

	// <p>幂等令牌。非必填，相同令牌的重复请求只会触发一次运行</p>
	IdempotencyToken *string `json:"IdempotencyToken,omitnil,omitempty" name:"IdempotencyToken"`

	// <p>计划调度时间列表配置</p>
	ScheduledTimeConfig *ScheduledTimeConfig `json:"ScheduledTimeConfig,omitnil,omitempty" name:"ScheduledTimeConfig"`
}

type RunWorkflowRequest struct {
	*tchttp.BaseRequest
	
	// <p>工作空间ID，可通过 ListWorkspaces 获取。必填</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>工作流ID，可通过 ListWorkflows 获取。必填</p>
	WorkflowId *string `json:"WorkflowId,omitnil,omitempty" name:"WorkflowId"`

	// <p>运行类型。必填。取值：1 普通运行，2 高级运行</p>
	RunType *int64 `json:"RunType,omitnil,omitempty" name:"RunType"`

	// <p>运行类型为高级运行时填写的自定义运行参数</p>
	AdvancedParams []*TaskSchedulingParameterBrief `json:"AdvancedParams,omitnil,omitempty" name:"AdvancedParams"`

	// <p>本次需要运行指定的任务ID集合，可通过 ListWorkflowTasks 获取，不传默认运行该工作流下所有任务</p>
	TaskIds []*string `json:"TaskIds,omitnil,omitempty" name:"TaskIds"`

	// <p>幂等令牌。非必填，相同令牌的重复请求只会触发一次运行</p>
	IdempotencyToken *string `json:"IdempotencyToken,omitnil,omitempty" name:"IdempotencyToken"`

	// <p>计划调度时间列表配置</p>
	ScheduledTimeConfig *ScheduledTimeConfig `json:"ScheduledTimeConfig,omitnil,omitempty" name:"ScheduledTimeConfig"`
}

func (r *RunWorkflowRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RunWorkflowRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "WorkspaceId")
	delete(f, "WorkflowId")
	delete(f, "RunType")
	delete(f, "AdvancedParams")
	delete(f, "TaskIds")
	delete(f, "IdempotencyToken")
	delete(f, "ScheduledTimeConfig")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "RunWorkflowRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RunWorkflowResponseParams struct {
	// <p>运行工作流响应内容</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Data *AsyncActionRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type RunWorkflowResponse struct {
	*tchttp.BaseResponse
	Response *RunWorkflowResponseParams `json:"Response"`
}

func (r *RunWorkflowResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RunWorkflowResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ScheduleBizEnumBrief struct {
	// 枚举标签键
	// 注意：此字段可能返回 null，表示取不到有效值。
	LabelKey *string `json:"LabelKey,omitnil,omitempty" name:"LabelKey"`

	// 枚举标签值
	// 注意：此字段可能返回 null，表示取不到有效值。
	LabelValue *string `json:"LabelValue,omitnil,omitempty" name:"LabelValue"`

	// 枚举项统计数量
	// 注意：此字段可能返回 null，表示取不到有效值。
	Count *int64 `json:"Count,omitnil,omitempty" name:"Count"`
}

type ScheduledTaskDetail struct {
	// <p>定时任务唯一标识</p>
	ScheduledTaskId *string `json:"ScheduledTaskId,omitnil,omitempty" name:"ScheduledTaskId"`

	// <p>任务名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>任务提示词</p>
	Prompt *string `json:"Prompt,omitnil,omitempty" name:"Prompt"`

	// <p>六段 cron 表达式</p>
	Schedule *string `json:"Schedule,omitnil,omitempty" name:"Schedule"`

	// <p>任务状态：1=ACTIVE，2=PAUSED</p>
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>会话类型：1=数据分析，2=数据工程</p>
	SessionType *int64 `json:"SessionType,omitnil,omitempty" name:"SessionType"`

	// <p>分析空间 ID</p>
	AnalysisSpaceId *string `json:"AnalysisSpaceId,omitnil,omitempty" name:"AnalysisSpaceId"`

	// <p>工作空间 ID</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>创建人 UIN</p>
	CreateUserUin *string `json:"CreateUserUin,omitnil,omitempty" name:"CreateUserUin"`

	// <p>创建时间，毫秒级 Unix 时间戳字符串</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>最近修改时间，毫秒级 Unix 时间戳字符串</p>
	ModifyTime *string `json:"ModifyTime,omitnil,omitempty" name:"ModifyTime"`

	// <p>生效开始时间，上海时区本地零点的毫秒时间戳字符串；0 表示不传</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>生效结束时间，上海时区本地零点的毫秒时间戳字符串；0 表示不传</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>技能 ID 列表</p>
	SkillIds *string `json:"SkillIds,omitnil,omitempty" name:"SkillIds"`

	// <p>模型 ID</p>
	ModelId *string `json:"ModelId,omitnil,omitempty" name:"ModelId"`

	// <p>调度类型：1=每天，2=间隔，3=单次</p>
	ScheduleType *int64 `json:"ScheduleType,omitnil,omitempty" name:"ScheduleType"`

	// <p>最近修改人 UIN</p>
	UpdateUserUin *string `json:"UpdateUserUin,omitnil,omitempty" name:"UpdateUserUin"`

	// <p>mcpId列表（逗号分隔）</p>
	MCPIds *string `json:"MCPIds,omitnil,omitempty" name:"MCPIds"`

	// <p>标准时区</p>
	//
	// Deprecated: Timezone is deprecated.
	Timezone *string `json:"Timezone,omitnil,omitempty" name:"Timezone"`

	// <p>失败告警开关</p>
	AlarmEnabled *bool `json:"AlarmEnabled,omitnil,omitempty" name:"AlarmEnabled"`

	// <p>告警渠道</p><p>参数格式：合法 JSON 数组（元素含 <code>notificationId</code>），≤512 字符</p>
	AlarmChannels *string `json:"AlarmChannels,omitnil,omitempty" name:"AlarmChannels"`

	// 结构化提示词块（块模式返回原始存储态：resource_link/image 块 Uri 为空、展示靠 Name/MimeType/MetaJson；外链块 Uri 为原值；string 模式不返回）
	Prompts []*ScheduledTaskPromptBlock `json:"Prompts,omitnil,omitempty" name:"Prompts"`

	// <p>任务标签，英文逗号分隔；无标签时为空。</p>
	Tags *string `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>实际生效的调度时区（IANA，如 Asia/Shanghai）。兼容期内与 Timezone 返回同值。</p>
	TimeZone *string `json:"TimeZone,omitnil,omitempty" name:"TimeZone"`
}

type ScheduledTaskFile struct {
	// <p>文件标识，与 Prompt 中占位符 [file:FileId/Name] 的 FileId 一致；仅支持 [A-Za-z0-9._-]</p>
	FileId *string `json:"FileId,omitnil,omitempty" name:"FileId"`

	// <p>文件名，与 Prompt 中占位符 [file:FileId/Name] 的 Name 一致</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>可下载的 COS 地址（允许携带签名），仅用于一次性写入沙箱</p>
	CosUrl *string `json:"CosUrl,omitnil,omitempty" name:"CosUrl"`
}

type ScheduledTaskPromptBlock struct {
	// 块类型：text / resource_link / image / resource（与对话 ChatDataClaw 一致；选表/选指标块暂不支持）
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 文本内容（type=text 时必填非空）
	Text *string `json:"Text,omitnil,omitempty" name:"Text"`

	// 资源 URI（resource_link 块必填；为临时签名 URL，后端按 Name 与 Files 匹配转存稳定引用、执行时现签；纯外链原样存储，失效风险由调用方自担）
	Uri *string `json:"Uri,omitnil,omitempty" name:"Uri"`

	// 资源名（原始文件名；resource_link/image 块与 Files.Name 匹配的关键键）
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 展示标题（可空）
	Title *string `json:"Title,omitnil,omitempty" name:"Title"`

	// MIME 类型
	MimeType *string `json:"MimeType,omitnil,omitempty" name:"MimeType"`

	// 前端 _meta 扁平结构的 JSON 字符串透传（含 base64 内嵌图片等；后端不解析、原样存储与回放）
	MetaJson *string `json:"MetaJson,omitnil,omitempty" name:"MetaJson"`

	// <p>选表块服务端字段：Catalog 来源（仅 uri=databuddy://table/... 有意义；仅供后端绑定分析空间，不透传 ACP）</p>
	CatalogSource *string `json:"CatalogSource,omitnil,omitempty" name:"CatalogSource"`

	// <p>选表块服务端字段：直连数据源连接 ID（与 CatalogSource 配套；仅供后端绑定分析空间，不透传 ACP）</p>
	ConnectionId *string `json:"ConnectionId,omitnil,omitempty" name:"ConnectionId"`

	// <p>选指标块服务端字段：指标模型 ID（非表 uri 的 resource_link 块；仅供后端写入分析空间，不透传 ACP）</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`
}

type ScheduledTimeConfig struct {
	// <p>调度时区，IANA 时区 ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ScheduledTimeZone *string `json:"ScheduledTimeZone,omitnil,omitempty" name:"ScheduledTimeZone"`

	// <p>调度生效开始时间</p><p>参数格式：毫秒时间戳（UTC）</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>调度生效结束时间</p><p>参数格式：毫秒时间戳（UTC）</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>周期类型</p><p>枚举值：</p><ul><li>DAY_CYCLE： 天</li><li>HOUR_CYCLE： 小时</li><li>MINUTE_CYCLE： 分钟</li><li>WEEK_CYCLE： 周</li></ul>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CycleType *string `json:"CycleType,omitnil,omitempty" name:"CycleType"`

	// <p>周期步长</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CycleNum *int64 `json:"CycleNum,omitnil,omitempty" name:"CycleNum"`
}

type Schema struct {
	// <p>schema名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>描述。注意：此字段可能返回null，表示取不到有效值</p>
	Comment *string `json:"Comment,omitnil,omitempty" name:"Comment"`

	// <p>属性。注意：此字段可能返回null，表示取不到有效值</p>
	Properties []*KVPair `json:"Properties,omitnil,omitempty" name:"Properties"`

	// <p>审计信息。注意：此字段可能返回null，表示取不到有效值</p>
	Audit *Audit `json:"Audit,omitnil,omitempty" name:"Audit"`

	// <p>owner信息</p>
	MetaOwner *MetaOwner `json:"MetaOwner,omitnil,omitempty" name:"MetaOwner"`

	// <p>资产全局唯一ID，通过WedataAssetUIDUtils.generateUID生成</p>
	AssetGuid *string `json:"AssetGuid,omitnil,omitempty" name:"AssetGuid"`

	// <p>当前用户对该schema的权限信息。注意：此字段可能返回null，请求中未开启FetchPermissions时不返回</p>
	PermissionDetail *PermissionDetail `json:"PermissionDetail,omitnil,omitempty" name:"PermissionDetail"`

	// <p>标签信息列表。注意：此字段可能返回null，请求中未开启FetchTags时不返回</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Tags []*CommonTagInfo `json:"Tags,omitnil,omitempty" name:"Tags"`
}

// Predefined struct for user
type SearchAssetRequestParams struct {
	// <p>工作空间ID</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>最大结果条数，默认30，可选30～50</p>
	MaxResults *int64 `json:"MaxResults,omitnil,omitempty" name:"MaxResults"`

	// <p>关键字</p>
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`

	// <p>资产类型列表，类型参见ListEntityTypeMetas的返回</p>
	AssetTypes []*string `json:"AssetTypes,omitnil,omitempty" name:"AssetTypes"`

	// <p>分页token信息，取上一页返回NextPageToken</p>
	PageToken *string `json:"PageToken,omitnil,omitempty" name:"PageToken"`

	// <p>按资产负责人检索</p><ul><li>my 我负责的(包含my时其他uin不生效)</li><li>uin 指定用户uin</li></ul>
	Owner []*string `json:"Owner,omitnil,omitempty" name:"Owner"`

	// <p>标签IDs，可通过 ListTags 获取</p>
	TagIds []*int64 `json:"TagIds,omitnil,omitempty" name:"TagIds"`

	// <p>标签值IDs，可通过 ListTags 获取</p>
	TagValueIds []*int64 `json:"TagValueIds,omitnil,omitempty" name:"TagValueIds"`

	// <p>更新时间，13位时间戳</p>
	ModifiedTime *string `json:"ModifiedTime,omitnil,omitempty" name:"ModifiedTime"`

	// <p>数据目录列表</p>
	CatalogNames []*string `json:"CatalogNames,omitnil,omitempty" name:"CatalogNames"`

	// <p>工作空间路径筛选(非catalog类资产)</p>
	WorkspacePaths []*string `json:"WorkspacePaths,omitnil,omitempty" name:"WorkspacePaths"`

	// <p>是否开启混合搜索</p>
	EnableHybridSearch *bool `json:"EnableHybridSearch,omitnil,omitempty" name:"EnableHybridSearch"`

	// <p>字段标签ID列表（可选）。使用场景：根据字段上打的标签检索资产（表），返回包含该字段标签的资产。与 TagIds 的区别：TagIds 是表级标签过滤，FieldTagIds 是字段级标签过滤。规格要求：int64 数组，最多支持 20 个标签 ID 同时过滤。可通过 ListTags 获取</p>
	FieldTagIds []*int64 `json:"FieldTagIds,omitnil,omitempty" name:"FieldTagIds"`

	// <p>排序，为空时默认按相关度倒排序</p><p>Name:<br>PopularityQuantity 热度</p><p>Direction:<br>Desc 降序<br>Asc 升序</p>
	OrderBys []*OrderBy `json:"OrderBys,omitnil,omitempty" name:"OrderBys"`
}

type SearchAssetRequest struct {
	*tchttp.BaseRequest
	
	// <p>工作空间ID</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>最大结果条数，默认30，可选30～50</p>
	MaxResults *int64 `json:"MaxResults,omitnil,omitempty" name:"MaxResults"`

	// <p>关键字</p>
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`

	// <p>资产类型列表，类型参见ListEntityTypeMetas的返回</p>
	AssetTypes []*string `json:"AssetTypes,omitnil,omitempty" name:"AssetTypes"`

	// <p>分页token信息，取上一页返回NextPageToken</p>
	PageToken *string `json:"PageToken,omitnil,omitempty" name:"PageToken"`

	// <p>按资产负责人检索</p><ul><li>my 我负责的(包含my时其他uin不生效)</li><li>uin 指定用户uin</li></ul>
	Owner []*string `json:"Owner,omitnil,omitempty" name:"Owner"`

	// <p>标签IDs，可通过 ListTags 获取</p>
	TagIds []*int64 `json:"TagIds,omitnil,omitempty" name:"TagIds"`

	// <p>标签值IDs，可通过 ListTags 获取</p>
	TagValueIds []*int64 `json:"TagValueIds,omitnil,omitempty" name:"TagValueIds"`

	// <p>更新时间，13位时间戳</p>
	ModifiedTime *string `json:"ModifiedTime,omitnil,omitempty" name:"ModifiedTime"`

	// <p>数据目录列表</p>
	CatalogNames []*string `json:"CatalogNames,omitnil,omitempty" name:"CatalogNames"`

	// <p>工作空间路径筛选(非catalog类资产)</p>
	WorkspacePaths []*string `json:"WorkspacePaths,omitnil,omitempty" name:"WorkspacePaths"`

	// <p>是否开启混合搜索</p>
	EnableHybridSearch *bool `json:"EnableHybridSearch,omitnil,omitempty" name:"EnableHybridSearch"`

	// <p>字段标签ID列表（可选）。使用场景：根据字段上打的标签检索资产（表），返回包含该字段标签的资产。与 TagIds 的区别：TagIds 是表级标签过滤，FieldTagIds 是字段级标签过滤。规格要求：int64 数组，最多支持 20 个标签 ID 同时过滤。可通过 ListTags 获取</p>
	FieldTagIds []*int64 `json:"FieldTagIds,omitnil,omitempty" name:"FieldTagIds"`

	// <p>排序，为空时默认按相关度倒排序</p><p>Name:<br>PopularityQuantity 热度</p><p>Direction:<br>Desc 降序<br>Asc 升序</p>
	OrderBys []*OrderBy `json:"OrderBys,omitnil,omitempty" name:"OrderBys"`
}

func (r *SearchAssetRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *SearchAssetRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "WorkspaceId")
	delete(f, "MaxResults")
	delete(f, "Keyword")
	delete(f, "AssetTypes")
	delete(f, "PageToken")
	delete(f, "Owner")
	delete(f, "TagIds")
	delete(f, "TagValueIds")
	delete(f, "ModifiedTime")
	delete(f, "CatalogNames")
	delete(f, "WorkspacePaths")
	delete(f, "EnableHybridSearch")
	delete(f, "FieldTagIds")
	delete(f, "OrderBys")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "SearchAssetRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type SearchAssetResponseParams struct {
	// <p>返回信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Data *SearchAssetRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type SearchAssetResponse struct {
	*tchttp.BaseResponse
	Response *SearchAssetResponseParams `json:"Response"`
}

func (r *SearchAssetResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *SearchAssetResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type SearchAssetRsp struct {
	// 结果列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	Items []*SearchResult `json:"Items,omitnil,omitempty" name:"Items"`

	// 分页token，不为空时表示还有下一页数据，作为参数PageToken传递
	// 注意：此字段可能返回 null，表示取不到有效值。
	NextPageToken *string `json:"NextPageToken,omitnil,omitempty" name:"NextPageToken"`
}

type SearchResult struct {
	// <p>资产全名</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	FullName *string `json:"FullName,omitnil,omitempty" name:"FullName"`

	// <p>资产全局ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AssetGuid *string `json:"AssetGuid,omitnil,omitempty" name:"AssetGuid"`

	// <p>各资产类别下的唯一ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AssetId *string `json:"AssetId,omitnil,omitempty" name:"AssetId"`

	// <p>资产名称</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AssetName *string `json:"AssetName,omitnil,omitempty" name:"AssetName"`

	// <p>资产类型，参见ListEntityTypeMetas返回的EntityType</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AssetType *string `json:"AssetType,omitnil,omitempty" name:"AssetType"`

	// <p>用户活动</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	UserActivityInfo *UserActivityInfo `json:"UserActivityInfo,omitnil,omitempty" name:"UserActivityInfo"`

	// <p>热度，值范围：[1,2,3,4]</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Popularity *string `json:"Popularity,omitnil,omitempty" name:"Popularity"`

	// <p>资产标签</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Tags []*TagInfo `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>责任人</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Owner *Owner `json:"Owner,omitnil,omitempty" name:"Owner"`

	// <p>最近更新时间，毫秒时间戳</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ModifiedTime *string `json:"ModifiedTime,omitnil,omitempty" name:"ModifiedTime"`

	// <p>描述</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Comment *string `json:"Comment,omitnil,omitempty" name:"Comment"`

	// <p>工作空间ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>工作空间文件夹路径（废弃）</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	WorkspaceFolderPath *string `json:"WorkspaceFolderPath,omitnil,omitempty" name:"WorkspaceFolderPath"`

	// <p>高亮(废弃)</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Highlighting []*Highlighting `json:"Highlighting,omitnil,omitempty" name:"Highlighting"`

	// <p>各类资产扩展信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Properties []*KVPair `json:"Properties,omitnil,omitempty" name:"Properties"`

	// <p>工作空间文件夹路径</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	WorkspacePath *string `json:"WorkspacePath,omitnil,omitempty" name:"WorkspacePath"`

	// <p>字段信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	FieldInfo []*FieldInfo `json:"FieldInfo,omitnil,omitempty" name:"FieldInfo"`

	// <p>废弃</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SignalLevel *string `json:"SignalLevel,omitnil,omitempty" name:"SignalLevel"`

	// <p>热度值</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	PopularityQuantity *string `json:"PopularityQuantity,omitnil,omitempty" name:"PopularityQuantity"`

	// <p>高亮</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	HighlightingInfo *HighlightingInfo `json:"HighlightingInfo,omitnil,omitempty" name:"HighlightingInfo"`

	// <p>字段标签列表，返回资产下所有字段上打的标签信息，用于展示字段级标签；每项包含 LabelId、LabelName、LabelType、FieldName、FieldType</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	FieldTags []*FieldTagInfo `json:"FieldTags,omitnil,omitempty" name:"FieldTags"`

	// <p>资产别名列表。使用场景：仅指标、语义模型等业务资产支持多别名，其他资产类型返回空列表。前端可选择在资产名后面以【别名1、别名2】的形式展示</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Aliases []*string `json:"Aliases,omitnil,omitempty" name:"Aliases"`

	// <p>资产元数据来源。取值：METALAKE（专业版tclake）/ CONNECTION（分析版Linked Catalog）/ SETATS（Setats元数据）。仅catalog类资产（CATALOG/SCHEMA/TABLE/VIEW/MODEL/VOLUME/FUNCTION/TABLE_COLUMN）返回该字段，非catalog类资产该字段为空字符串。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CatalogSource *string `json:"CatalogSource,omitnil,omitempty" name:"CatalogSource"`
}

type SemanticModelVO struct {
	// ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// 标识
	// 注意：此字段可能返回 null，表示取不到有效值。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 描述
	// 注意：此字段可能返回 null，表示取不到有效值。
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 名称
	// 注意：此字段可能返回 null，表示取不到有效值。
	Label *string `json:"Label,omitnil,omitempty" name:"Label"`

	// 元数据状态: 3-草稿 1-已发布 2-已下线
	// 注意：此字段可能返回 null，表示取不到有效值。
	MetadataStatus *int64 `json:"MetadataStatus,omitnil,omitempty" name:"MetadataStatus"`

	// 负责人ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	OwnerId *string `json:"OwnerId,omitnil,omitempty" name:"OwnerId"`

	// 负责人
	// 注意：此字段可能返回 null，表示取不到有效值。
	OwnerName *string `json:"OwnerName,omitnil,omitempty" name:"OwnerName"`

	// 关联指标ID列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	RelatedMetricIdList []*string `json:"RelatedMetricIdList,omitnil,omitempty" name:"RelatedMetricIdList"`

	// 关联指标列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	RelatedMetricList []*SimpleMetricVO `json:"RelatedMetricList,omitnil,omitempty" name:"RelatedMetricList"`

	// 主节点
	// 注意：此字段可能返回 null，表示取不到有效值。
	MainNode *SourceVO `json:"MainNode,omitnil,omitempty" name:"MainNode"`

	// 节点树
	// 注意：此字段可能返回 null，表示取不到有效值。
	NodeTree *NodeTreeVO `json:"NodeTree,omitnil,omitempty" name:"NodeTree"`

	// 发布人ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	PublishUserId *string `json:"PublishUserId,omitnil,omitempty" name:"PublishUserId"`

	// 发布人
	// 注意：此字段可能返回 null，表示取不到有效值。
	PublishUserName *string `json:"PublishUserName,omitnil,omitempty" name:"PublishUserName"`

	// 发布时间（毫秒时间戳）
	// 注意：此字段可能返回 null，表示取不到有效值。
	PublishTime *string `json:"PublishTime,omitnil,omitempty" name:"PublishTime"`

	// 应用ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	TenantId *string `json:"TenantId,omitnil,omitempty" name:"TenantId"`

	// 主账号ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	OwnerUserId *string `json:"OwnerUserId,omitnil,omitempty" name:"OwnerUserId"`

	// 子账号ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	UserId *string `json:"UserId,omitnil,omitempty" name:"UserId"`

	// 唯一ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	UniqueId *string `json:"UniqueId,omitnil,omitempty" name:"UniqueId"`

	// 读写权限: 0-只读 1-可读写
	// 注意：此字段可能返回 null，表示取不到有效值。
	PermissionStatus *int64 `json:"PermissionStatus,omitnil,omitempty" name:"PermissionStatus"`

	// 表列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	TableList []*SourceVO `json:"TableList,omitnil,omitempty" name:"TableList"`

	// YAML ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	YamlId *string `json:"YamlId,omitnil,omitempty" name:"YamlId"`

	// 创建来源类型: 0-表单创建 1-YAML创建
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreateSourceType *int64 `json:"CreateSourceType,omitnil,omitempty" name:"CreateSourceType"`

	// 创建人ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreateUserId *string `json:"CreateUserId,omitnil,omitempty" name:"CreateUserId"`

	// 创建人
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreateUserName *string `json:"CreateUserName,omitnil,omitempty" name:"CreateUserName"`

	// 创建时间（毫秒时间戳）
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 更新人ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	UpdateUserId *string `json:"UpdateUserId,omitnil,omitempty" name:"UpdateUserId"`

	// 更新人
	// 注意：此字段可能返回 null，表示取不到有效值。
	UpdateUserName *string `json:"UpdateUserName,omitnil,omitempty" name:"UpdateUserName"`

	// 更新时间（毫秒时间戳）
	// 注意：此字段可能返回 null，表示取不到有效值。
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// 工作空间ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// 工作空间名
	// 注意：此字段可能返回 null，表示取不到有效值。
	WorkspaceName *string `json:"WorkspaceName,omitnil,omitempty" name:"WorkspaceName"`

	// 目录ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	CatalogId *string `json:"CatalogId,omitnil,omitempty" name:"CatalogId"`

	// 目录名
	// 注意：此字段可能返回 null，表示取不到有效值。
	CatalogName *string `json:"CatalogName,omitnil,omitempty" name:"CatalogName"`

	// 权限点列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	PermissionPoints []*int64 `json:"PermissionPoints,omitnil,omitempty" name:"PermissionPoints"`

	// 关联维度列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	RelatedDimensionList []*SimpleDimensionVO `json:"RelatedDimensionList,omitnil,omitempty" name:"RelatedDimensionList"`

	// 标签列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	Tags []*TagRefVO `json:"Tags,omitnil,omitempty" name:"Tags"`

	// 逻辑视图列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	LogicalViewList []*SimpleLogicalViewVO `json:"LogicalViewList,omitnil,omitempty" name:"LogicalViewList"`

	// <p>目录来源：TCC / SETATS；直连场景为空串</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CatalogSource *string `json:"CatalogSource,omitnil,omitempty" name:"CatalogSource"`

	// 主表数据源类型：主表直连时为主表数据源类型（如 MYSQL / DORIS）；主表为逻辑视图时取主逻辑视图的数据源类型；平台接入（METALAKE / SETATS）或无主表时为空串
	// 注意：此字段可能返回 null，表示取不到有效值。
	DatasourceType *string `json:"DatasourceType,omitnil,omitempty" name:"DatasourceType"`
}

type SemanticSkippedOfflineItem struct {
	// <p>对象类型：METRIC / MODEL / DIMENSION / ENTITY</p>
	ItemType *string `json:"ItemType,omitnil,omitempty" name:"ItemType"`

	// <p>对象ID</p>
	ItemId *int64 `json:"ItemId,omitnil,omitempty" name:"ItemId"`

	// <p>对象名称（label优先，name兜底），用于前端展示</p>
	ItemName *string `json:"ItemName,omitnil,omitempty" name:"ItemName"`

	// <p>跳过原因（如「当前用户没有该指标的Manage权限，已跳过下线」），面向前端提示的可读文案</p>
	Reason *string `json:"Reason,omitnil,omitempty" name:"Reason"`
}

type SessionStatusItem struct {
	// 对话 Session ID
	SessionId *string `json:"SessionId,omitnil,omitempty" name:"SessionId"`

	// 沙箱 Runtime ID
	RuntimeId *string `json:"RuntimeId,omitnil,omitempty" name:"RuntimeId"`

	// 任务运行状态: planning/working/pending/completed/failed
	TaskStatus *string `json:"TaskStatus,omitnil,omitempty" name:"TaskStatus"`
}

type SessionStatusQueryItem struct {
	// 沙箱 Runtime ID
	RuntimeId *string `json:"RuntimeId,omitnil,omitempty" name:"RuntimeId"`

	// 对话 Session ID
	SessionId *string `json:"SessionId,omitnil,omitempty" name:"SessionId"`
}

type SimpleDimensionVO struct {
	// <p>维度ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>维度标识</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>维度标签</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Label *string `json:"Label,omitnil,omitempty" name:"Label"`

	// <p>维度类型: 0-普通维度 1-时间维度 2-字典维度</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Type *int64 `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>维度描述</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>维度字段名</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ColName *string `json:"ColName,omitnil,omitempty" name:"ColName"`

	// <p>维度参数JSON</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TypeParam *DimensionTypeParamVO `json:"TypeParam,omitnil,omitempty" name:"TypeParam"`

	// <p>字典编码ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DictCodeId *string `json:"DictCodeId,omitnil,omitempty" name:"DictCodeId"`

	// <p>来源ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SourceId *string `json:"SourceId,omitnil,omitempty" name:"SourceId"`

	// <p>来源表信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Source *SourceVO `json:"Source,omitnil,omitempty" name:"Source"`

	// <p>负责人ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	OwnerId *string `json:"OwnerId,omitnil,omitempty" name:"OwnerId"`

	// <p>负责人名称</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Owner *string `json:"Owner,omitnil,omitempty" name:"Owner"`

	// <p>更新时间（毫秒时间戳）</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// <p>逻辑视图ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	LogicalViewId *string `json:"LogicalViewId,omitnil,omitempty" name:"LogicalViewId"`

	// <p>逻辑视图名</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	LogicalViewName *string `json:"LogicalViewName,omitnil,omitempty" name:"LogicalViewName"`

	// <p>来源类型: 0-数据表 1-逻辑视图</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SourceCategory *int64 `json:"SourceCategory,omitnil,omitempty" name:"SourceCategory"`

	// <p>是否有该维度的查询权限</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	HasColumnPermission *bool `json:"HasColumnPermission,omitnil,omitempty" name:"HasColumnPermission"`

	// 维度关联的全部来源字段（指标详情/模型详情的维度展示用），物理表和逻辑视图均支持多个、可混合
	// 注意：此字段可能返回 null，表示取不到有效值。
	SourceList []*DimensionSourceVO `json:"SourceList,omitnil,omitempty" name:"SourceList"`

	// 关联来源数量（= SourceList 长度，单来源维度为 1）
	// 注意：此字段可能返回 null，表示取不到有效值。
	SourceCount *int64 `json:"SourceCount,omitnil,omitempty" name:"SourceCount"`
}

type SimpleLogicalViewVO struct {
	// <p>逻辑视图ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>逻辑视图名称</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>逻辑视图描述</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`
}

type SimpleMetricVO struct {
	// 指标ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// 指标英文名
	// 注意：此字段可能返回 null，表示取不到有效值。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 指标标签
	// 注意：此字段可能返回 null，表示取不到有效值。
	Label *string `json:"Label,omitnil,omitempty" name:"Label"`

	// 指标业务口径
	// 注意：此字段可能返回 null，表示取不到有效值。
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 指标技术口径
	// 注意：此字段可能返回 null，表示取不到有效值。
	CalculateDescription *string `json:"CalculateDescription,omitnil,omitempty" name:"CalculateDescription"`

	// 指标备注
	// 注意：此字段可能返回 null，表示取不到有效值。
	Note *string `json:"Note,omitnil,omitempty" name:"Note"`

	// 指标等级: 0-未定义 1-T1 2-T2 3-T3
	// 注意：此字段可能返回 null，表示取不到有效值。
	MetricLevel *int64 `json:"MetricLevel,omitnil,omitempty" name:"MetricLevel"`

	// 指标类型: 0-简单指标 1-派生指标 2-转化指标 3-比例指标 4-累积指标等
	// 注意：此字段可能返回 null，表示取不到有效值。
	Type *int64 `json:"Type,omitnil,omitempty" name:"Type"`

	// 技术负责人ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	DevelopOwnerId *string `json:"DevelopOwnerId,omitnil,omitempty" name:"DevelopOwnerId"`

	// 技术负责人名称
	// 注意：此字段可能返回 null，表示取不到有效值。
	DevelopOwnerName *string `json:"DevelopOwnerName,omitnil,omitempty" name:"DevelopOwnerName"`

	// 业务负责人ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	BusinessOwnerId *string `json:"BusinessOwnerId,omitnil,omitempty" name:"BusinessOwnerId"`

	// 业务负责人名称
	// 注意：此字段可能返回 null，表示取不到有效值。
	BusinessOwnerName *string `json:"BusinessOwnerName,omitnil,omitempty" name:"BusinessOwnerName"`

	// 元数据状态: 3-草稿 1-已发布 2-已下线
	// 注意：此字段可能返回 null，表示取不到有效值。
	MetadataStatus *int64 `json:"MetadataStatus,omitnil,omitempty" name:"MetadataStatus"`

	// 指标首字母索引
	// 注意：此字段可能返回 null，表示取不到有效值。
	Index *string `json:"Index,omitnil,omitempty" name:"Index"`

	// 偏移窗口
	// 注意：此字段可能返回 null，表示取不到有效值。
	OffsetWindow *OffsetWindowVO `json:"OffsetWindow,omitnil,omitempty" name:"OffsetWindow"`

	// 指标过滤条件
	// 注意：此字段可能返回 null，表示取不到有效值。
	Filter *string `json:"Filter,omitnil,omitempty" name:"Filter"`

	// 来源ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	SourceId *string `json:"SourceId,omitnil,omitempty" name:"SourceId"`

	// 依赖指标SourceId列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	RelatedSourceIdList []*string `json:"RelatedSourceIdList,omitnil,omitempty" name:"RelatedSourceIdList"`

	// <p>逻辑视图 ID（与 SourceId 二选一，SourceCategory=1 时有值）</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	LogicalViewId *string `json:"LogicalViewId,omitnil,omitempty" name:"LogicalViewId"`

	// <p>来源类型：0-数据源表 1-逻辑视图</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SourceCategory *int64 `json:"SourceCategory,omitnil,omitempty" name:"SourceCategory"`

	// <p>依赖的简单指标的 LogicalViewId 列表（仅衍生指标有值，与 RelatedSourceIdList 互补：衍生指标可同时依赖数据表指标和逻辑视图指标，前端需两个列表都读取才能拿到完整的依赖来源集合）</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RelatedLogicalViewIdList []*string `json:"RelatedLogicalViewIdList,omitnil,omitempty" name:"RelatedLogicalViewIdList"`
}

type SingleFieldPartitioning struct {
	// 分区字段
	FieldName *string `json:"FieldName,omitnil,omitempty" name:"FieldName"`
}

type SourceVO struct {
	// <p>ID</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>目录名</p>
	CatalogName *string `json:"CatalogName,omitnil,omitempty" name:"CatalogName"`

	// <p>库名</p>
	DatabaseName *string `json:"DatabaseName,omitnil,omitempty" name:"DatabaseName"`

	// <p>表名</p>
	TableName *string `json:"TableName,omitnil,omitempty" name:"TableName"`

	// <p>数据源 ID</p>
	DatasourceId *string `json:"DatasourceId,omitnil,omitempty" name:"DatasourceId"`

	// <p>表类型。直连（AccessType=1）：数据源 ConnectionType（MYSQL / DORIS / ...）；非直连（AccessType=2）：TCC / SETATS</p>
	TableType *string `json:"TableType,omitnil,omitempty" name:"TableType"`

	// <p>接入类型：1=DIRECT（直连数据源）2=PLATFORM（非直连 / 平台接入）</p>
	AccessType *int64 `json:"AccessType,omitnil,omitempty" name:"AccessType"`

	// <p>数据源名称</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DatasourceName *string `json:"DatasourceName,omitnil,omitempty" name:"DatasourceName"`
}

type SparseCheckoutConfig struct {
	// <p>是否启用稀疏检出</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Enabled *bool `json:"Enabled,omitnil,omitempty" name:"Enabled"`

	// <p>是否使用 cone 模式（推荐 true，按目录匹配更高效）</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ConeMode *bool `json:"ConeMode,omitnil,omitempty" name:"ConeMode"`

	// <p>稀疏检出路径列表（如 [&quot;src/module-a/&quot;, &quot;docs/&quot;]）</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Patterns []*string `json:"Patterns,omitnil,omitempty" name:"Patterns"`
}

type StandardUserInfo struct {
	// 用户UIN
	UserUin *string `json:"UserUin,omitnil,omitempty" name:"UserUin"`

	// 用户名
	UserName *string `json:"UserName,omitnil,omitempty" name:"UserName"`

	// 昵称
	Nickname *string `json:"Nickname,omitnil,omitempty" name:"Nickname"`

	// 0: 普通用户 1: entraId用户
	UserTag *string `json:"UserTag,omitnil,omitempty" name:"UserTag"`
}

// Predefined struct for user
type StartComputeRequestParams struct {
	// 工作空间 ID
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// 计算资源 ID，可通过 ListComputes 接口获取（返回字段 Items[].BasicInfo.ResourceId）。替代已废弃的 ResourceId；过渡期 ComputeResourceId 与 ResourceId 至少传一个，同时传时必须一致
	ComputeResourceId *string `json:"ComputeResourceId,omitnil,omitempty" name:"ComputeResourceId"`
}

type StartComputeRequest struct {
	*tchttp.BaseRequest
	
	// 工作空间 ID
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// 计算资源 ID，可通过 ListComputes 接口获取（返回字段 Items[].BasicInfo.ResourceId）。替代已废弃的 ResourceId；过渡期 ComputeResourceId 与 ResourceId 至少传一个，同时传时必须一致
	ComputeResourceId *string `json:"ComputeResourceId,omitnil,omitempty" name:"ComputeResourceId"`
}

func (r *StartComputeRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *StartComputeRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "WorkspaceId")
	delete(f, "ComputeResourceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "StartComputeRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type StartComputeResponseParams struct {
	// 启动计算资源返回结果
	Data *StartComputeRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type StartComputeResponse struct {
	*tchttp.BaseResponse
	Response *StartComputeResponseParams `json:"Response"`
}

func (r *StartComputeResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *StartComputeResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type StartComputeRsp struct {
	// 操作是否成功
	Status *bool `json:"Status,omitnil,omitempty" name:"Status"`
}

// Predefined struct for user
type StopComputeRequestParams struct {
	// 工作空间 ID
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// 计算资源 ID，可通过 ListComputes 接口获取（返回字段 Items[].BasicInfo.ResourceId）。替代已废弃的 ResourceId；过渡期 ComputeResourceId 与 ResourceId 至少传一个，同时传时必须一致
	ComputeResourceId *string `json:"ComputeResourceId,omitnil,omitempty" name:"ComputeResourceId"`
}

type StopComputeRequest struct {
	*tchttp.BaseRequest
	
	// 工作空间 ID
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// 计算资源 ID，可通过 ListComputes 接口获取（返回字段 Items[].BasicInfo.ResourceId）。替代已废弃的 ResourceId；过渡期 ComputeResourceId 与 ResourceId 至少传一个，同时传时必须一致
	ComputeResourceId *string `json:"ComputeResourceId,omitnil,omitempty" name:"ComputeResourceId"`
}

func (r *StopComputeRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *StopComputeRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "WorkspaceId")
	delete(f, "ComputeResourceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "StopComputeRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type StopComputeResponseParams struct {
	// 停止计算资源返回结果
	Data *StopComputeRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type StopComputeResponse struct {
	*tchttp.BaseResponse
	Response *StopComputeResponseParams `json:"Response"`
}

func (r *StopComputeResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *StopComputeResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type StopComputeRsp struct {
	// 操作是否成功
	Status *bool `json:"Status,omitnil,omitempty" name:"Status"`
}

type TableInfo struct {
	// 表名称
	// 注意：此字段可能返回 null，表示取不到有效值。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 描述
	// 注意：此字段可能返回 null，表示取不到有效值。
	Comment *string `json:"Comment,omitnil,omitempty" name:"Comment"`

	// 字段信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	Columns []*ColumnInfo `json:"Columns,omitnil,omitempty" name:"Columns"`

	// 属性值
	// 注意：此字段可能返回 null，表示取不到有效值。
	Properties []*KVPair `json:"Properties,omitnil,omitempty" name:"Properties"`

	// 分区
	// 注意：此字段可能返回 null，表示取不到有效值。
	Partitioning []*Partitioning `json:"Partitioning,omitnil,omitempty" name:"Partitioning"`

	// 索引
	// 注意：此字段可能返回 null，表示取不到有效值。
	Indexes []*Index `json:"Indexes,omitnil,omitempty" name:"Indexes"`

	// 编辑者
	// 注意：此字段可能返回 null，表示取不到有效值。
	Audit *Audit `json:"Audit,omitnil,omitempty" name:"Audit"`

	// 表版本
	// 注意：此字段可能返回 null，表示取不到有效值。
	TableFormat *string `json:"TableFormat,omitnil,omitempty" name:"TableFormat"`

	// owner信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	MetaOwner *MetaOwner `json:"MetaOwner,omitnil,omitempty" name:"MetaOwner"`

	// 资产全局唯一ID
	AssetGuid *string `json:"AssetGuid,omitnil,omitempty" name:"AssetGuid"`

	// 总文件数
	// 注意：此字段可能返回 null，表示取不到有效值。
	FilesCount *string `json:"FilesCount,omitnil,omitempty" name:"FilesCount"`

	// 总数据量大小
	// 注意：此字段可能返回 null，表示取不到有效值。
	FilesSize *string `json:"FilesSize,omitnil,omitempty" name:"FilesSize"`

	// 表类型
	// 
	// - Managed 内部
	// - External 外部
	// 注意：此字段可能返回 null，表示取不到有效值。
	TableType *string `json:"TableType,omitnil,omitempty" name:"TableType"`

	// 特征表类型：Online-在线表 Offline-离线表 空字符串-非特征表
	FeatureTableType *string `json:"FeatureTableType,omitnil,omitempty" name:"FeatureTableType"`

	// 特征表详细信息，仅当FeatureTableType不为空时有值
	FeatureTableDetail *FeatureTableDetail `json:"FeatureTableDetail,omitnil,omitempty" name:"FeatureTableDetail"`

	// 当前用户对该实体的权限信息
	PermissionDetail *PermissionDetail `json:"PermissionDetail,omitnil,omitempty" name:"PermissionDetail"`

	// 表级标签列表，仅当请求中FetchOption.FetchTags=true时返回，默认不返回
	// 注意：此字段可能返回 null，表示取不到有效值。
	Tags []*CommonTagInfo `json:"Tags,omitnil,omitempty" name:"Tags"`
}

type Tag struct {
	// 名称
	// 注意：此字段可能返回 null，表示取不到有效值。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 值
	// 注意：此字段可能返回 null，表示取不到有效值。
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`

	// 标签类型，参考 LabelType 枚举：0=未知，1=治理标签，2=自定义标签，3=属性标签，4=脱敏标签
	// 注意：此字段可能返回 null，表示取不到有效值。
	Type *int64 `json:"Type,omitnil,omitempty" name:"Type"`
}

type TagIdRelation struct {
	// 创建的标签ID
	TagId *string `json:"TagId,omitnil,omitempty" name:"TagId"`

	// 该标签下创建的标签值ID列表
	TagValueIds []*string `json:"TagValueIds,omitnil,omitempty" name:"TagValueIds"`
}

type TagInfo struct {
	// 标签ID（入参必填）
	LabelId *string `json:"LabelId,omitnil,omitempty" name:"LabelId"`

	// 标签名称（入参必填）
	LabelName *string `json:"LabelName,omitnil,omitempty" name:"LabelName"`

	// <p>标签类型（入参必填）</p><p>枚举值：</p><ul><li>1：GOVERNANCE_LABEL：治理标签（标签管理页手动创建）</li><li>2：CUSTOM_LABEL：自定义标签（打标时自动创建）</li><li>3：PROPERTY_LABEL：属性标签（Key-Value键值对）</li><li>4：DESENSITIZATION_LABEL：脱敏标签（与脱敏策略绑定）</li></ul>
	Type *int64 `json:"Type,omitnil,omitempty" name:"Type"`

	// 标签值ID（可选）；属性标签可为0；LabelType=4（脱敏标签）时非必填
	LabelValueId *string `json:"LabelValueId,omitnil,omitempty" name:"LabelValueId"`

	// 标签值（可选）；LabelType=4（脱敏标签）时非必填
	LabelValue *string `json:"LabelValue,omitnil,omitempty" name:"LabelValue"`

	// 【仅出参，入参无需填写】标签是否已被物理删除（true=已删除）
	IsDeleted *bool `json:"IsDeleted,omitnil,omitempty" name:"IsDeleted"`

	// 【仅入参，出参不返回】是否自动创建自定义标签（可选，默认 false）；true=当 LabelName 非空且标签不存在时，自动创建 LabelType=2（CUSTOM_LABEL）的自定义标签；false=仅使用已有标签打标，标签不存在时报错
	CreateCustomLabel *bool `json:"CreateCustomLabel,omitnil,omitempty" name:"CreateCustomLabel"`
}

type TagInfoResult struct {
	// 标签ID；对应 ListTags 返回的 Items[].TagId
	TagId *string `json:"TagId,omitnil,omitempty" name:"TagId"`

	// 标签名称；对应 ListTags 返回的 Items[].TagName
	TagName *string `json:"TagName,omitnil,omitempty" name:"TagName"`

	// 该标签下的标签值结果列表；请求时传了 TagValueIds 则仅返回对应值，未传则返回空列表
	TagValues []*TagValueResultItem `json:"TagValues,omitnil,omitempty" name:"TagValues"`
}

type TagItem struct {
	// 标签主键ID
	TagId *string `json:"TagId,omitnil,omitempty" name:"TagId"`

	// 标签名称
	TagName *string `json:"TagName,omitnil,omitempty" name:"TagName"`

	// 标签描述
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 工作空间：all-跨工作空间，其他值-工作空间隔离
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// 管控状态；枚举值：1-UNCONTROLLED:未管控，2-SYSTEM_CONTROLLED:系统定义已管控，3-CUSTOMER_CONTROLLED:用户自定义已管控
	Control *int64 `json:"Control,omitnil,omitempty" name:"Control"`

	// 创建人腾讯云子账号UIN
	CreateUserUin *string `json:"CreateUserUin,omitnil,omitempty" name:"CreateUserUin"`

	// 最后修改人腾讯云子账号UIN
	UpdateUserUin *string `json:"UpdateUserUin,omitnil,omitempty" name:"UpdateUserUin"`

	// 创建时间（毫秒时间戳）
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 更新时间（毫秒时间戳）
	ModifyTime *string `json:"ModifyTime,omitnil,omitempty" name:"ModifyTime"`

	// 标签值列表；TagType=4（脱敏标签）时可为空
	TagValues []*TagValueItem `json:"TagValues,omitnil,omitempty" name:"TagValues"`

	// 标签类型；枚举值：1-GOVERNANCE_LABEL:治理标签，2-CUSTOM_LABEL:自定义标签，3-PROPERTY_LABEL:属性标签，4-DESENSITIZATION_LABEL:脱敏标签
	Type *int64 `json:"Type,omitnil,omitempty" name:"Type"`

	// 标签来源类型：1-系统，2-自定义
	SourceType *int64 `json:"SourceType,omitnil,omitempty" name:"SourceType"`

	// 安全规范类型（仅Type=4有效）；枚举值：PII/GDPR/HIPAA/PCI-DSS/CCPA/PDPA
	SecurityTypes []*string `json:"SecurityTypes,omitnil,omitempty" name:"SecurityTypes"`

	// 关联的脱敏策略简要信息（仅Type=4时回填）
	MaskPolicy *TagMaskPolicyBrief `json:"MaskPolicy,omitnil,omitempty" name:"MaskPolicy"`

	// 是否已软删进回收站（v3.5 新增）；ListTags 恒返回 false（回收站不通过 OpenAPI 暴露）
	IsDeleted *bool `json:"IsDeleted,omitnil,omitempty" name:"IsDeleted"`

	// 删除人 UIN（仅 IsDeleted=true 时有值）
	DeletedBy *string `json:"DeletedBy,omitnil,omitempty" name:"DeletedBy"`

	// 删除时间（13 位毫秒时间戳，仅 IsDeleted=true 时有值；0 表示未知）
	DeletedTime *string `json:"DeletedTime,omitnil,omitempty" name:"DeletedTime"`
}

type TagMaskPolicyBrief struct {
	// 脱敏策略 ID（前端用于跳转脱敏策略详情页）
	PolicyId *string `json:"PolicyId,omitnil,omitempty" name:"PolicyId"`

	// 脱敏策略名称
	PolicyName *string `json:"PolicyName,omitnil,omitempty" name:"PolicyName"`

	// 关联建立时间（13位时间戳）
	BindTime *string `json:"BindTime,omitnil,omitempty" name:"BindTime"`
}

type TagRefVO struct {
	// 标签ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	LabelId *string `json:"LabelId,omitnil,omitempty" name:"LabelId"`

	// 标签值ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	LabelValueId *string `json:"LabelValueId,omitnil,omitempty" name:"LabelValueId"`

	// 标签名称
	// 注意：此字段可能返回 null，表示取不到有效值。
	LabelName *string `json:"LabelName,omitnil,omitempty" name:"LabelName"`

	// 标签值
	// 注意：此字段可能返回 null，表示取不到有效值。
	LabelValue *string `json:"LabelValue,omitnil,omitempty" name:"LabelValue"`

	// 是否已失效
	// 注意：此字段可能返回 null，表示取不到有效值。
	Stale *bool `json:"Stale,omitnil,omitempty" name:"Stale"`
}

type TagValueInfo struct {
	// <p>标签值ID。ID 模式写接口（UpdateWorkspaceUsersTags / UpdateWorkspaceGroupsTags）中必填，可通过 ListTags 接口出参 Items[].TagValues[].TagValueId 获取，也可通过 CreateTagValues 创建后获取；按名称模式接口（AttachWorkspaceUserTags / DetachWorkspaceUserTags）中无需传入；查询接口出参中回填。ID 不存在或已删除时接口报错 TagValueNotExist</p>
	TagValueId *string `json:"TagValueId,omitnil,omitempty" name:"TagValueId"`

	// <p>标签值内容。按名称模式接口（AttachWorkspaceUserTags / DetachWorkspaceUserTags）中必填；ID 模式写接口（UpdateWorkspaceUsersTags / UpdateWorkspaceGroupsTags）中无需传入，服务端忽略；查询接口出参中回填</p>
	TagValue *string `json:"TagValue,omitnil,omitempty" name:"TagValue"`

	// <p>标签来源，枚举值：0=未指定 1=用户直绑 2=用户组继承 3=两者都有。仅查询接口出参中返回；所有写接口均无需传入，服务端忽略</p>
	Source *int64 `json:"Source,omitnil,omitempty" name:"Source"`

	// <p>继承来源的用户组名称列表（标签来源 Source=1 用户直绑时为空）。仅查询接口出参中返回；所有写接口均无需传入，服务端忽略</p>
	GroupNames []*string `json:"GroupNames,omitnil,omitempty" name:"GroupNames"`
}

type TagValueItem struct {
	// 标签值主键ID
	TagValueId *string `json:"TagValueId,omitnil,omitempty" name:"TagValueId"`

	// 所属标签ID
	TagId *string `json:"TagId,omitnil,omitempty" name:"TagId"`

	// 标签值内容
	TagValue *string `json:"TagValue,omitnil,omitempty" name:"TagValue"`

	// 标签值权重，正整数；值越小排序越靠前，默认为1
	Weight *int64 `json:"Weight,omitnil,omitempty" name:"Weight"`

	// 创建人腾讯云子账号UIN
	CreateUserUin *string `json:"CreateUserUin,omitnil,omitempty" name:"CreateUserUin"`

	// 最后修改人腾讯云子账号UIN
	UpdateUserUin *string `json:"UpdateUserUin,omitnil,omitempty" name:"UpdateUserUin"`

	// 创建时间（毫秒时间戳）
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 更新时间（毫秒时间戳）
	ModifyTime *string `json:"ModifyTime,omitnil,omitempty" name:"ModifyTime"`
}

type TagValueQueryItem struct {
	// 标签ID（必填）；来源：ListTags 返回的 Items[].TagId
	TagId *string `json:"TagId,omitnil,omitempty" name:"TagId"`

	// 该标签下要查询的标签值ID列表（可选，不传则返回 TagValues 为空列表）；来源：ListTags 返回的 Items[].TagValues[].TagValueId
	TagValueIds []*string `json:"TagValueIds,omitnil,omitempty" name:"TagValueIds"`
}

type TagValueResultItem struct {
	// 标签值ID；对应 ListTags 返回的 Items[].TagValues[].TagValueId
	TagValueId *string `json:"TagValueId,omitnil,omitempty" name:"TagValueId"`

	// 标签值内容；对应 ListTags 返回的 Items[].TagValues[].TagValue
	TagValue *string `json:"TagValue,omitnil,omitempty" name:"TagValue"`
}

type TaskRetryStrategy struct {
	// 最多重试次数，默认3
	// 注意：此字段可能返回 null，表示取不到有效值。
	MaxRetryTimes *int64 `json:"MaxRetryTimes,omitnil,omitempty" name:"MaxRetryTimes"`

	// 重试之间等待时间，默认5
	// 注意：此字段可能返回 null，表示取不到有效值。
	RetryBetweenWaitTime *int64 `json:"RetryBetweenWaitTime,omitnil,omitempty" name:"RetryBetweenWaitTime"`

	// 重试之间等待时间单位
	// 毫秒：MILLISECOND秒：SECOND分钟（默认）：MINUTE小时：HOUR
	// 注意：此字段可能返回 null，表示取不到有效值。
	RetryBetweenWaitTimeUnit *string `json:"RetryBetweenWaitTimeUnit,omitnil,omitempty" name:"RetryBetweenWaitTimeUnit"`

	// 任务运行失败时重试开关，默认为true
	// 注意：此字段可能返回 null，表示取不到有效值。
	TaskRunFailureRetrySwitch *bool `json:"TaskRunFailureRetrySwitch,omitnil,omitempty" name:"TaskRunFailureRetrySwitch"`

	// 任务运行超时时重试开关，默认为false
	// 注意：此字段可能返回 null，表示取不到有效值。
	TaskRunTimeoutRetrySwitch *bool `json:"TaskRunTimeoutRetrySwitch,omitnil,omitempty" name:"TaskRunTimeoutRetrySwitch"`
}

type TaskRunConditionRule struct {
	// <p>上游任务ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	UpstreamTaskId *string `json:"UpstreamTaskId,omitnil,omitempty" name:"UpstreamTaskId"`

	// <p>上游任务名称</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	UpstreamTaskName *string `json:"UpstreamTaskName,omitnil,omitempty" name:"UpstreamTaskName"`

	// <p>任务可运行条件<br>支持的状态值： - SUCCESS: 成功 - FAILED: 失败 - UPSTREAM_FAILED: 上游失败 - EXCLUDED: 排除运行</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AllowedStates []*string `json:"AllowedStates,omitnil,omitempty" name:"AllowedStates"`
}

type TaskSchedulingParameterBrief struct {
	// 参数名
	// 注意：此字段可能返回 null，表示取不到有效值。
	ParamKey *string `json:"ParamKey,omitnil,omitempty" name:"ParamKey"`

	// 参数值
	// 注意：此字段可能返回 null，表示取不到有效值。
	ParamValue *string `json:"ParamValue,omitnil,omitempty" name:"ParamValue"`
}

type TaskType struct {
	// <p>任务类型：SQL：用于执行SQL查询和数据处理操作；DATA_INTEGRATION：用于离线数据接入操作；NOTEBOOK：用于运行Notebook脚本；RUN_WORKFLOW：用于执行嵌套工作流；PYTHON：用于运行Python脚本；RAY_JOB：用于运行Ray作业；DATA_QUALITY：用于数据质量监控；IF_ELSE：用于条件分支判断；FOR_EACH：用于循环遍历执行；</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TaskTypeName *string `json:"TaskTypeName,omitnil,omitempty" name:"TaskTypeName"`

	// <p>Notebook 类型扩展信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	//
	// Deprecated: Notebook is deprecated.
	Notebook *TaskTypeNotebookExt `json:"Notebook,omitnil,omitempty" name:"Notebook"`

	// <p>任务扩展属性列表，具体填写参考TaskType.TaskPropertyList描述</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TaskTypePropertyList []*TaskTypeProperty `json:"TaskTypePropertyList,omitnil,omitempty" name:"TaskTypePropertyList"`

	// <p>运行时属性列表，具体填写参考TaskType.RuntimePropertyList描述</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RuntimePropertyList []*TaskTypeProperty `json:"RuntimePropertyList,omitnil,omitempty" name:"RuntimePropertyList"`
}

type TaskTypeNotebookExt struct {
	// <p>脚本来源。取值：SCRIPT_SOURCE_LOCAL（本地）/ SCRIPT_SOURCE_GIT（Git 仓库）/<br>SCRIPT_SOURCE_CFS（CFS 文件系统）/ SCRIPT_SOURCE_COS（COS 对象存储）/<br>SCRIPT_SOURCE_WORKSPACE（工作空间）</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	//
	// Deprecated: Source is deprecated.
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`

	// <p>前端显示使用，对执行平台无意义</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	//
	// Deprecated: DisplayPath is deprecated.
	DisplayPath *string `json:"DisplayPath,omitnil,omitempty" name:"DisplayPath"`

	// <p>Notebook 相对路径</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	//
	// Deprecated: NotebookPath is deprecated.
	NotebookPath *string `json:"NotebookPath,omitnil,omitempty" name:"NotebookPath"`

	// <p>Notebook 绝对路径</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	//
	// Deprecated: NotebookAbsolutePath is deprecated.
	NotebookAbsolutePath *string `json:"NotebookAbsolutePath,omitnil,omitempty" name:"NotebookAbsolutePath"`
}

type TaskTypeProperty struct {
	// <p>属性键名。用于TaskType内的入参时，若不传或为空，该属性项被服务端静默忽略（不报错），等同于该属性未配置。合法 PropertyKey 清单请参考TaskType中描述。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	PropertyKey *string `json:"PropertyKey,omitnil,omitempty" name:"PropertyKey"`

	// <p>属性值</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	PropertyValue *string `json:"PropertyValue,omitnil,omitempty" name:"PropertyValue"`
}

type TrainingData struct {
	// Catalog名称（必填，三段式第一部分），可通过 ListCatalogs 接口获取（返回 Items[].Name）
	Catalog *string `json:"Catalog,omitnil,omitempty" name:"Catalog"`

	// Schema名称（必填，三段式第二部分），可通过 ListSchemas 接口获取（返回 Items[].Name）
	Schema *string `json:"Schema,omitnil,omitempty" name:"Schema"`

	// Table名称（必填，三段式第三部分），可通过 ListTables 接口获取（返回 Items[].Name）
	Table *string `json:"Table,omitnil,omitempty" name:"Table"`

	// 目标标签列（必填），列名可通过 GetTable 接口获取（返回 Table.Columns[].Name）；分类为结果列、回归为标签列、时序预测为预测目标列
	TargetLabel *Label `json:"TargetLabel,omitnil,omitempty" name:"TargetLabel"`

	// 忽略的列（可选），列名可通过 GetTable 接口获取（返回 Table.Columns[].Name）
	DiscardedLabels []*Label `json:"DiscardedLabels,omitnil,omitempty" name:"DiscardedLabels"`

	// 时序预测 时间列（可选，仅预测类型需要），列名可通过 GetTable 接口获取（返回 Table.Columns[].Name）
	PredictionLabel *Label `json:"PredictionLabel,omitnil,omitempty" name:"PredictionLabel"`

	// 时间间隔单位
	EvaluationInterval *string `json:"EvaluationInterval,omitnil,omitempty" name:"EvaluationInterval"`

	// 时序步长
	ForecastHorizon *int64 `json:"ForecastHorizon,omitnil,omitempty" name:"ForecastHorizon"`

	// 结果集Catalog名称（可选，三段式第一部分），可通过 ListCatalogs 接口获取（返回 Items[].Name）
	StorageCatalog *string `json:"StorageCatalog,omitnil,omitempty" name:"StorageCatalog"`

	// 结果集Schema名称（可选，三段式第二部分），可通过 ListSchemas 接口获取（返回 Items[].Name）
	StorageSchema *string `json:"StorageSchema,omitnil,omitempty" name:"StorageSchema"`

	// 结果集Table名称（可选，三段式第三部分），可通过 ListTables 接口获取（返回 Items[].Name）
	StorageTable *string `json:"StorageTable,omitnil,omitempty" name:"StorageTable"`

	// 选中的列（可选），列名可通过 GetTable 接口获取（返回 Table.Columns[].Name）
	SelectedLabels []*Label `json:"SelectedLabels,omitnil,omitempty" name:"SelectedLabels"`

	// 特征查找配置
	FeatureLookup []*FeatureLookup `json:"FeatureLookup,omitnil,omitempty" name:"FeatureLookup"`
}

type TruncatePartitioning struct {
	// 字段名
	FiledName *string `json:"FiledName,omitnil,omitempty" name:"FiledName"`

	// 截取长度
	Width *string `json:"Width,omitnil,omitempty" name:"Width"`
}

// Predefined struct for user
type UnbindWorkflowBundleRequestParams struct {
	// <p>工作空间ID，可通过 ListWorkspaces 获取。必填</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>工作流ID，可通过 ListWorkflows 获取。必填</p>
	WorkflowId *string `json:"WorkflowId,omitnil,omitempty" name:"WorkflowId"`
}

type UnbindWorkflowBundleRequest struct {
	*tchttp.BaseRequest
	
	// <p>工作空间ID，可通过 ListWorkspaces 获取。必填</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>工作流ID，可通过 ListWorkflows 获取。必填</p>
	WorkflowId *string `json:"WorkflowId,omitnil,omitempty" name:"WorkflowId"`
}

func (r *UnbindWorkflowBundleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UnbindWorkflowBundleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "WorkspaceId")
	delete(f, "WorkflowId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UnbindWorkflowBundleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UnbindWorkflowBundleResponseParams struct {
	// <p>解绑工作流Bundle信息响应内容</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Data *UnbindWorkflowBundleRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UnbindWorkflowBundleResponse struct {
	*tchttp.BaseResponse
	Response *UnbindWorkflowBundleResponseParams `json:"Response"`
}

func (r *UnbindWorkflowBundleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UnbindWorkflowBundleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type UnbindWorkflowBundleRsp struct {
	// 操作状态，true 表示成功
	// 注意：此字段可能返回 null，表示取不到有效值。
	Status *bool `json:"Status,omitnil,omitempty" name:"Status"`
}

// Predefined struct for user
type UpdateAnalysisSpaceRequestParams struct {
	// <p>分析空间唯一标识。可通过 CreateAnalysisSpace 的返回值、ListAnalysisSpaces 列表项或 GetAnalysisSpace 返回值获取。</p>
	AnalysisSpaceId *string `json:"AnalysisSpaceId,omitnil,omitempty" name:"AnalysisSpaceId"`

	// <p>工作空间 ID。可从当前 DataBuddy 工作空间上下文获取。</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>示例问题列表（必填，采用全量覆盖语义）。调用方必须完整回传当前列表；传空数组 [] 表示清空。最多 20 条，单条长度不超过 500 字符。</p>
	ExampleQuestions []*string `json:"ExampleQuestions,omitnil,omitempty" name:"ExampleQuestions"`

	// <p>分析空间名称（可选；传入则更新；1.UTF-8 不超过255字节（大约85个汉字。2.不含/或\。3.ASCII 控制字符范围（0-31和 127）。4.去掉首尾空格后不能是.或..））</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>分析空间描述（可选；传入则更新）</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>分析空间计算资源id（通过listComputeResources接口获取）</p>
	ComputeResourceId *string `json:"ComputeResourceId,omitnil,omitempty" name:"ComputeResourceId"`

	// <p>计算资源类型标签（SPARK/DORIS）（通过listComputeResources接口获取）</p>
	ClusterType *string `json:"ClusterType,omitnil,omitempty" name:"ClusterType"`

	// <p>嵌出页首页图片 URL（可选；华莱士嵌出界面优化需求）。proto3 optional PATCH 三态：未传→不修改（保留原值）；显式传空串→清空首页图片（回到未上传态）；显式传非空→更新首页图片 URL。</p>
	HomepageImage *string `json:"HomepageImage,omitnil,omitempty" name:"HomepageImage"`

	// <p>嵌出页首页欢迎语（可选；华莱士嵌出界面优化需求）。proto3 optional PATCH 三态（语义同 HomepageImage）；建议 ≤ 30 字。</p>
	WelcomeMessage *string `json:"WelcomeMessage,omitnil,omitempty" name:"WelcomeMessage"`

	// <p>是否展示sql（0-不展示，1-展示），默认1</p>
	ShowSql *int64 `json:"ShowSql,omitnil,omitempty" name:"ShowSql"`

	// <p>用户头像（只接受cos白名单cos.wedata3.hos以及随机头像CDN：cloudcache.tencent-cloud.com/qcloud/ui/static/We_Data/*.png）</p>
	Avatar *string `json:"Avatar,omitnil,omitempty" name:"Avatar"`

	// <p>分析报告偏好（可选）：TRACEABLE=分析溯源，PRESENTATION=汇报与分享；未传表示不修改。</p>
	ReportStyle *string `json:"ReportStyle,omitnil,omitempty" name:"ReportStyle"`

	// <p>未传不修改模型策略。提交时须携带版本及至少一项变更。</p>
	ModelPolicyPatch *AnalysisAgentModelPolicyPatch `json:"ModelPolicyPatch,omitnil,omitempty" name:"ModelPolicyPatch"`
}

type UpdateAnalysisSpaceRequest struct {
	*tchttp.BaseRequest
	
	// <p>分析空间唯一标识。可通过 CreateAnalysisSpace 的返回值、ListAnalysisSpaces 列表项或 GetAnalysisSpace 返回值获取。</p>
	AnalysisSpaceId *string `json:"AnalysisSpaceId,omitnil,omitempty" name:"AnalysisSpaceId"`

	// <p>工作空间 ID。可从当前 DataBuddy 工作空间上下文获取。</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>示例问题列表（必填，采用全量覆盖语义）。调用方必须完整回传当前列表；传空数组 [] 表示清空。最多 20 条，单条长度不超过 500 字符。</p>
	ExampleQuestions []*string `json:"ExampleQuestions,omitnil,omitempty" name:"ExampleQuestions"`

	// <p>分析空间名称（可选；传入则更新；1.UTF-8 不超过255字节（大约85个汉字。2.不含/或\。3.ASCII 控制字符范围（0-31和 127）。4.去掉首尾空格后不能是.或..））</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>分析空间描述（可选；传入则更新）</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>分析空间计算资源id（通过listComputeResources接口获取）</p>
	ComputeResourceId *string `json:"ComputeResourceId,omitnil,omitempty" name:"ComputeResourceId"`

	// <p>计算资源类型标签（SPARK/DORIS）（通过listComputeResources接口获取）</p>
	ClusterType *string `json:"ClusterType,omitnil,omitempty" name:"ClusterType"`

	// <p>嵌出页首页图片 URL（可选；华莱士嵌出界面优化需求）。proto3 optional PATCH 三态：未传→不修改（保留原值）；显式传空串→清空首页图片（回到未上传态）；显式传非空→更新首页图片 URL。</p>
	HomepageImage *string `json:"HomepageImage,omitnil,omitempty" name:"HomepageImage"`

	// <p>嵌出页首页欢迎语（可选；华莱士嵌出界面优化需求）。proto3 optional PATCH 三态（语义同 HomepageImage）；建议 ≤ 30 字。</p>
	WelcomeMessage *string `json:"WelcomeMessage,omitnil,omitempty" name:"WelcomeMessage"`

	// <p>是否展示sql（0-不展示，1-展示），默认1</p>
	ShowSql *int64 `json:"ShowSql,omitnil,omitempty" name:"ShowSql"`

	// <p>用户头像（只接受cos白名单cos.wedata3.hos以及随机头像CDN：cloudcache.tencent-cloud.com/qcloud/ui/static/We_Data/*.png）</p>
	Avatar *string `json:"Avatar,omitnil,omitempty" name:"Avatar"`

	// <p>分析报告偏好（可选）：TRACEABLE=分析溯源，PRESENTATION=汇报与分享；未传表示不修改。</p>
	ReportStyle *string `json:"ReportStyle,omitnil,omitempty" name:"ReportStyle"`

	// <p>未传不修改模型策略。提交时须携带版本及至少一项变更。</p>
	ModelPolicyPatch *AnalysisAgentModelPolicyPatch `json:"ModelPolicyPatch,omitnil,omitempty" name:"ModelPolicyPatch"`
}

func (r *UpdateAnalysisSpaceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateAnalysisSpaceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "AnalysisSpaceId")
	delete(f, "WorkspaceId")
	delete(f, "ExampleQuestions")
	delete(f, "Name")
	delete(f, "Description")
	delete(f, "ComputeResourceId")
	delete(f, "ClusterType")
	delete(f, "HomepageImage")
	delete(f, "WelcomeMessage")
	delete(f, "ShowSql")
	delete(f, "Avatar")
	delete(f, "ReportStyle")
	delete(f, "ModelPolicyPatch")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateAnalysisSpaceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateAnalysisSpaceResponseParams struct {
	// <p>返回结果</p>
	Data *UpdateAnalysisSpaceRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateAnalysisSpaceResponse struct {
	*tchttp.BaseResponse
	Response *UpdateAnalysisSpaceResponseParams `json:"Response"`
}

func (r *UpdateAnalysisSpaceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateAnalysisSpaceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type UpdateAnalysisSpaceRsp struct {
	// 已更新的分析空间唯一标识，与请求中的 AnalysisSpaceId 一致。
	AnalysisSpaceId *string `json:"AnalysisSpaceId,omitnil,omitempty" name:"AnalysisSpaceId"`

	// 仅提交模型策略时返回更新后的版本。
	// 注意：此字段可能返回 null，表示取不到有效值。
	PolicyRevision *string `json:"PolicyRevision,omitnil,omitempty" name:"PolicyRevision"`
}

// Predefined struct for user
type UpdateCatalogRequestParams struct {
	// <p>数据目录名称，必填</p>
	CatalogName *string `json:"CatalogName,omitnil,omitempty" name:"CatalogName"`

	// <p>调用时所在workspace唯一id，必填</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>新描述，可选，为空表示不修改注释</p>
	NewComment *string `json:"NewComment,omitnil,omitempty" name:"NewComment"`

	// <p>数据源连接ID，可选。分析版catalog不支持写操作，传入非空时返回错误。</p>
	ConnectionId *string `json:"ConnectionId,omitnil,omitempty" name:"ConnectionId"`

	// <p>数据目录来源，可选（Setats融合新增字段）。取值：METALAKE（专业版tclake）/ CONNECTION（分析版Linked Catalog）/ SETATS（Setats元数据）。路由优先级：显式非空CatalogSource &gt; 非空ConnectionId（视为CONNECTION）&gt; 默认METALAKE；CatalogSource非空时ConnectionId将被忽略。</p>
	CatalogSource *string `json:"CatalogSource,omitnil,omitempty" name:"CatalogSource"`
}

type UpdateCatalogRequest struct {
	*tchttp.BaseRequest
	
	// <p>数据目录名称，必填</p>
	CatalogName *string `json:"CatalogName,omitnil,omitempty" name:"CatalogName"`

	// <p>调用时所在workspace唯一id，必填</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>新描述，可选，为空表示不修改注释</p>
	NewComment *string `json:"NewComment,omitnil,omitempty" name:"NewComment"`

	// <p>数据源连接ID，可选。分析版catalog不支持写操作，传入非空时返回错误。</p>
	ConnectionId *string `json:"ConnectionId,omitnil,omitempty" name:"ConnectionId"`

	// <p>数据目录来源，可选（Setats融合新增字段）。取值：METALAKE（专业版tclake）/ CONNECTION（分析版Linked Catalog）/ SETATS（Setats元数据）。路由优先级：显式非空CatalogSource &gt; 非空ConnectionId（视为CONNECTION）&gt; 默认METALAKE；CatalogSource非空时ConnectionId将被忽略。</p>
	CatalogSource *string `json:"CatalogSource,omitnil,omitempty" name:"CatalogSource"`
}

func (r *UpdateCatalogRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateCatalogRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "CatalogName")
	delete(f, "WorkspaceId")
	delete(f, "NewComment")
	delete(f, "ConnectionId")
	delete(f, "CatalogSource")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateCatalogRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateCatalogResponseParams struct {
	// <p>返回结果</p>
	Data *UpdateCatalogRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateCatalogResponse struct {
	*tchttp.BaseResponse
	Response *UpdateCatalogResponseParams `json:"Response"`
}

func (r *UpdateCatalogResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateCatalogResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type UpdateCatalogRsp struct {
	// 是否成功
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`
}

// Predefined struct for user
type UpdateComputeRequestParams struct {
	// <p>工作空间 ID</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// 计算资源 ID，可通过 ListComputes 接口获取（返回字段 Items[].BasicInfo.ResourceId）。替代已废弃的 ResourceId；过渡期 ComputeResourceId 与 ResourceId 至少传一个，同时传时必须一致
	ComputeResourceId *string `json:"ComputeResourceId,omitnil,omitempty" name:"ComputeResourceId"`

	// <p>资源配置信息</p>
	Config *ComputeConfig `json:"Config,omitnil,omitempty" name:"Config"`

	// <p>描述信息</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>计算资源名称</p>
	ResourceName *string `json:"ResourceName,omitnil,omitempty" name:"ResourceName"`

	// <p>更新字段掩码，空列表表示全量更新，包含 &quot;Config&quot; 触发引擎变配</p>
	UpdateFields []*string `json:"UpdateFields,omitnil,omitempty" name:"UpdateFields"`
}

type UpdateComputeRequest struct {
	*tchttp.BaseRequest
	
	// <p>工作空间 ID</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// 计算资源 ID，可通过 ListComputes 接口获取（返回字段 Items[].BasicInfo.ResourceId）。替代已废弃的 ResourceId；过渡期 ComputeResourceId 与 ResourceId 至少传一个，同时传时必须一致
	ComputeResourceId *string `json:"ComputeResourceId,omitnil,omitempty" name:"ComputeResourceId"`

	// <p>资源配置信息</p>
	Config *ComputeConfig `json:"Config,omitnil,omitempty" name:"Config"`

	// <p>描述信息</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>计算资源名称</p>
	ResourceName *string `json:"ResourceName,omitnil,omitempty" name:"ResourceName"`

	// <p>更新字段掩码，空列表表示全量更新，包含 &quot;Config&quot; 触发引擎变配</p>
	UpdateFields []*string `json:"UpdateFields,omitnil,omitempty" name:"UpdateFields"`
}

func (r *UpdateComputeRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateComputeRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "WorkspaceId")
	delete(f, "ComputeResourceId")
	delete(f, "Config")
	delete(f, "Description")
	delete(f, "ResourceName")
	delete(f, "UpdateFields")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateComputeRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateComputeResponseParams struct {
	// <p>更新计算资源返回结果</p>
	Data *UpdateComputeRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateComputeResponse struct {
	*tchttp.BaseResponse
	Response *UpdateComputeResponseParams `json:"Response"`
}

func (r *UpdateComputeResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateComputeResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type UpdateComputeRsp struct {
	// 操作是否成功
	Status *bool `json:"Status,omitnil,omitempty" name:"Status"`
}

// Predefined struct for user
type UpdateConsoleGroupRequestParams struct {
	// <p>用户组 ID，可通过 ListConsoleGroups 接口获取</p>
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// <p>修改标识：USER_GROUP_OPER_TYPE_ADD_USER(1)=添加成员、USER_GROUP_OPER_TYPE_DELETE_USER(2)=删除成员、USER_GROUP_OPER_TYPE_BASIC_INFO(3)=基础信息（别名和描述）</p>
	OperType *int64 `json:"OperType,omitnil,omitempty" name:"OperType"`

	// <p>用户组名称</p>
	GroupName *string `json:"GroupName,omitnil,omitempty" name:"GroupName"`

	// <p>用户组别名</p>
	GroupNickname *string `json:"GroupNickname,omitnil,omitempty" name:"GroupNickname"`

	// <p>用户组描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>成员 UIN 列表（OperType 为添加/删除成员时使用），单次最多100个</p>
	UserUins []*string `json:"UserUins,omitnil,omitempty" name:"UserUins"`
}

type UpdateConsoleGroupRequest struct {
	*tchttp.BaseRequest
	
	// <p>用户组 ID，可通过 ListConsoleGroups 接口获取</p>
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// <p>修改标识：USER_GROUP_OPER_TYPE_ADD_USER(1)=添加成员、USER_GROUP_OPER_TYPE_DELETE_USER(2)=删除成员、USER_GROUP_OPER_TYPE_BASIC_INFO(3)=基础信息（别名和描述）</p>
	OperType *int64 `json:"OperType,omitnil,omitempty" name:"OperType"`

	// <p>用户组名称</p>
	GroupName *string `json:"GroupName,omitnil,omitempty" name:"GroupName"`

	// <p>用户组别名</p>
	GroupNickname *string `json:"GroupNickname,omitnil,omitempty" name:"GroupNickname"`

	// <p>用户组描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>成员 UIN 列表（OperType 为添加/删除成员时使用），单次最多100个</p>
	UserUins []*string `json:"UserUins,omitnil,omitempty" name:"UserUins"`
}

func (r *UpdateConsoleGroupRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateConsoleGroupRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GroupId")
	delete(f, "OperType")
	delete(f, "GroupName")
	delete(f, "GroupNickname")
	delete(f, "Description")
	delete(f, "UserUins")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateConsoleGroupRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateConsoleGroupResponseParams struct {
	// <p>返回结果</p>
	Data *UpdateConsoleGroupRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateConsoleGroupResponse struct {
	*tchttp.BaseResponse
	Response *UpdateConsoleGroupResponseParams `json:"Response"`
}

func (r *UpdateConsoleGroupResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateConsoleGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type UpdateConsoleGroupRsp struct {
	// 操作是否成功
	Status *bool `json:"Status,omitnil,omitempty" name:"Status"`
}

// Predefined struct for user
type UpdateConsoleUsersRequestParams struct {
	// <p>用户 UIN 列表，单次最多100个</p>
	UserUins []*string `json:"UserUins,omitnil,omitempty" name:"UserUins"`

	// <p>角色 ID 列表</p><p>枚举值：</p><ul><li>2001： 控制台管理员</li><li>2002： 控制台成员</li></ul><p>可通过 ListConsoleRoles 接口获取</p>
	RoleIds []*string `json:"RoleIds,omitnil,omitempty" name:"RoleIds"`
}

type UpdateConsoleUsersRequest struct {
	*tchttp.BaseRequest
	
	// <p>用户 UIN 列表，单次最多100个</p>
	UserUins []*string `json:"UserUins,omitnil,omitempty" name:"UserUins"`

	// <p>角色 ID 列表</p><p>枚举值：</p><ul><li>2001： 控制台管理员</li><li>2002： 控制台成员</li></ul><p>可通过 ListConsoleRoles 接口获取</p>
	RoleIds []*string `json:"RoleIds,omitnil,omitempty" name:"RoleIds"`
}

func (r *UpdateConsoleUsersRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateConsoleUsersRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "UserUins")
	delete(f, "RoleIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateConsoleUsersRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateConsoleUsersResponseParams struct {
	// <p>返回结果</p>
	Data *UpdateConsoleUsersRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateConsoleUsersResponse struct {
	*tchttp.BaseResponse
	Response *UpdateConsoleUsersResponseParams `json:"Response"`
}

func (r *UpdateConsoleUsersResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateConsoleUsersResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type UpdateConsoleUsersRsp struct {
	// 操作是否成功
	Status *bool `json:"Status,omitnil,omitempty" name:"Status"`
}

// Predefined struct for user
type UpdateEntityPermissionRequestParams struct {
	// <p>工作空间ID</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>更新列表，最多100条</p>
	Grants []*PermissionGrantItem `json:"Grants,omitnil,omitempty" name:"Grants"`
}

type UpdateEntityPermissionRequest struct {
	*tchttp.BaseRequest
	
	// <p>工作空间ID</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>更新列表，最多100条</p>
	Grants []*PermissionGrantItem `json:"Grants,omitnil,omitempty" name:"Grants"`
}

func (r *UpdateEntityPermissionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateEntityPermissionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "WorkspaceId")
	delete(f, "Grants")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateEntityPermissionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateEntityPermissionResponseParams struct {
	// <p>响应数据</p>
	Data *UpdateEntityPermissionRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateEntityPermissionResponse struct {
	*tchttp.BaseResponse
	Response *UpdateEntityPermissionResponseParams `json:"Response"`
}

func (r *UpdateEntityPermissionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateEntityPermissionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type UpdateEntityPermissionRsp struct {
	// 是否全部成功
	AllSuccess *bool `json:"AllSuccess,omitnil,omitempty" name:"AllSuccess"`

	// 失败的项
	FailedItems []*PermissionFailItem `json:"FailedItems,omitnil,omitempty" name:"FailedItems"`
}

// Predefined struct for user
type UpdateFileRequestParams struct {
	// <p>工作空间 ID。来源：ListWorkspaces 接口返回的 WorkspaceId</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>文件 ID。来源：CreateFile / ListFiles / GetFile 接口返回的 FileId</p>
	FileId *string `json:"FileId,omitnil,omitempty" name:"FileId"`

	// <p>文件运行配置。不传则不更新配置</p>
	FileConfig *FileConfig `json:"FileConfig,omitnil,omitempty" name:"FileConfig"`

	// <p>文件类型。取值：FILE（普通文件/脚本）、NOTEBOOK_FILE（Notebook）、SQL_FILE（SQL文件）。对应 common/domain/entity.proto EntityType</p>
	FileType *string `json:"FileType,omitnil,omitempty" name:"FileType"`

	// <p>绑定的 BundleId。来源：ListBundles 接口返回的 BundleId</p>
	BundleId *string `json:"BundleId,omitnil,omitempty" name:"BundleId"`

	// <p>绑定的 BundleInfo，JSON 字符串</p>
	BundleInfo *string `json:"BundleInfo,omitnil,omitempty" name:"BundleInfo"`

	// <p>文件内容。不传则不更新内容</p>
	Storage *FileStorage `json:"Storage,omitnil,omitempty" name:"Storage"`

	// <p>目标文件名，非空且与当前文件名不同时执行 rename 动作。长度不超过 SCRIPT_NAME_MAX_LENGTH，禁止以 . 或 .. 开头/结尾，禁止空格、双点、控制字符及 Linux 保留名（参考 docs/linux_filename_rules.md）。与 ExtensionType 一起校验后缀合法性</p>
	FileName *string `json:"FileName,omitnil,omitempty" name:"FileName"`

	// <p>目标父目录路径，非空时执行 move 动作。根目录传 /；与 FileName 可同时出现，语义为「移动+重命名」。与 CreateFile 的 ParentFolderPath 保持一致</p>
	ParentFolderPath *string `json:"ParentFolderPath,omitnil,omitempty" name:"ParentFolderPath"`

	// <p>目标父目录的 FileType。取值：FOLDER、GIT_FOLDER。仅当 ParentFolderPath 非空时使用；缺省时按解析出的父目录实际类型处理</p>
	TargetFileType *string `json:"TargetFileType,omitnil,omitempty" name:"TargetFileType"`

	// <p>动作类型（选填，默认取值1，未来版本会强制校验）。取值：1 = UPDATE_CONTENT（仅更新 FileConfig / Storage / Bundle*，禁止传 FileName / ParentFolderPath / TargetFileType）；2 = RENAME（仅重命名，必须传 FileName，禁止传 ParentFolderPath / FileConfig / Storage / Bundle*）；3 = MOVE（仅移动，必须传 ParentFolderPath，禁止传 FileName / FileConfig / Storage / Bundle*）。参数互斥校验失败会返回 ParamIllegal 错误</p>
	UpdateAction *int64 `json:"UpdateAction,omitnil,omitempty" name:"UpdateAction"`
}

type UpdateFileRequest struct {
	*tchttp.BaseRequest
	
	// <p>工作空间 ID。来源：ListWorkspaces 接口返回的 WorkspaceId</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>文件 ID。来源：CreateFile / ListFiles / GetFile 接口返回的 FileId</p>
	FileId *string `json:"FileId,omitnil,omitempty" name:"FileId"`

	// <p>文件运行配置。不传则不更新配置</p>
	FileConfig *FileConfig `json:"FileConfig,omitnil,omitempty" name:"FileConfig"`

	// <p>文件类型。取值：FILE（普通文件/脚本）、NOTEBOOK_FILE（Notebook）、SQL_FILE（SQL文件）。对应 common/domain/entity.proto EntityType</p>
	FileType *string `json:"FileType,omitnil,omitempty" name:"FileType"`

	// <p>绑定的 BundleId。来源：ListBundles 接口返回的 BundleId</p>
	BundleId *string `json:"BundleId,omitnil,omitempty" name:"BundleId"`

	// <p>绑定的 BundleInfo，JSON 字符串</p>
	BundleInfo *string `json:"BundleInfo,omitnil,omitempty" name:"BundleInfo"`

	// <p>文件内容。不传则不更新内容</p>
	Storage *FileStorage `json:"Storage,omitnil,omitempty" name:"Storage"`

	// <p>目标文件名，非空且与当前文件名不同时执行 rename 动作。长度不超过 SCRIPT_NAME_MAX_LENGTH，禁止以 . 或 .. 开头/结尾，禁止空格、双点、控制字符及 Linux 保留名（参考 docs/linux_filename_rules.md）。与 ExtensionType 一起校验后缀合法性</p>
	FileName *string `json:"FileName,omitnil,omitempty" name:"FileName"`

	// <p>目标父目录路径，非空时执行 move 动作。根目录传 /；与 FileName 可同时出现，语义为「移动+重命名」。与 CreateFile 的 ParentFolderPath 保持一致</p>
	ParentFolderPath *string `json:"ParentFolderPath,omitnil,omitempty" name:"ParentFolderPath"`

	// <p>目标父目录的 FileType。取值：FOLDER、GIT_FOLDER。仅当 ParentFolderPath 非空时使用；缺省时按解析出的父目录实际类型处理</p>
	TargetFileType *string `json:"TargetFileType,omitnil,omitempty" name:"TargetFileType"`

	// <p>动作类型（选填，默认取值1，未来版本会强制校验）。取值：1 = UPDATE_CONTENT（仅更新 FileConfig / Storage / Bundle*，禁止传 FileName / ParentFolderPath / TargetFileType）；2 = RENAME（仅重命名，必须传 FileName，禁止传 ParentFolderPath / FileConfig / Storage / Bundle*）；3 = MOVE（仅移动，必须传 ParentFolderPath，禁止传 FileName / FileConfig / Storage / Bundle*）。参数互斥校验失败会返回 ParamIllegal 错误</p>
	UpdateAction *int64 `json:"UpdateAction,omitnil,omitempty" name:"UpdateAction"`
}

func (r *UpdateFileRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateFileRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "WorkspaceId")
	delete(f, "FileId")
	delete(f, "FileConfig")
	delete(f, "FileType")
	delete(f, "BundleId")
	delete(f, "BundleInfo")
	delete(f, "Storage")
	delete(f, "FileName")
	delete(f, "ParentFolderPath")
	delete(f, "TargetFileType")
	delete(f, "UpdateAction")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateFileRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateFileResponseParams struct {
	// <p>返回结果</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Data *FileInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateFileResponse struct {
	*tchttp.BaseResponse
	Response *UpdateFileResponseParams `json:"Response"`
}

func (r *UpdateFileResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateFileResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateFolderRequestParams struct {
	// <p>工作空间ID</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>待更新文件夹</p>
	Folder *FolderLocator `json:"Folder,omitnil,omitempty" name:"Folder"`

	// <p>操作类型</p><p>枚举值：</p><ul><li>1： 重命名</li><li>2： 移动</li></ul>
	OperationType *string `json:"OperationType,omitnil,omitempty" name:"OperationType"`

	// <p>重命名后的文件名，OperationType = 1时生效</p>
	FolderName *string `json:"FolderName,omitnil,omitempty" name:"FolderName"`

	// <p>移动的目的文件夹，OperationType = 2时生效</p>
	TargetParent *FolderLocator `json:"TargetParent,omitnil,omitempty" name:"TargetParent"`
}

type UpdateFolderRequest struct {
	*tchttp.BaseRequest
	
	// <p>工作空间ID</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>待更新文件夹</p>
	Folder *FolderLocator `json:"Folder,omitnil,omitempty" name:"Folder"`

	// <p>操作类型</p><p>枚举值：</p><ul><li>1： 重命名</li><li>2： 移动</li></ul>
	OperationType *string `json:"OperationType,omitnil,omitempty" name:"OperationType"`

	// <p>重命名后的文件名，OperationType = 1时生效</p>
	FolderName *string `json:"FolderName,omitnil,omitempty" name:"FolderName"`

	// <p>移动的目的文件夹，OperationType = 2时生效</p>
	TargetParent *FolderLocator `json:"TargetParent,omitnil,omitempty" name:"TargetParent"`
}

func (r *UpdateFolderRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateFolderRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "WorkspaceId")
	delete(f, "Folder")
	delete(f, "OperationType")
	delete(f, "FolderName")
	delete(f, "TargetParent")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateFolderRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateFolderResponseParams struct {
	// <p>更新文件夹结果</p>
	Data *UpdateFolderRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateFolderResponse struct {
	*tchttp.BaseResponse
	Response *UpdateFolderResponseParams `json:"Response"`
}

func (r *UpdateFolderResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateFolderResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type UpdateFolderRsp struct {
	// <p>更新文件夹结果，true为成功</p>
	Status *bool `json:"Status,omitnil,omitempty" name:"Status"`
}

// Predefined struct for user
type UpdateFunctionRequestParams struct {
	// 数据目录名称，必填
	CatalogName *string `json:"CatalogName,omitnil,omitempty" name:"CatalogName"`

	// schema名称，必填
	SchemaName *string `json:"SchemaName,omitnil,omitempty" name:"SchemaName"`

	// 函数名称，必填
	FunctionName *string `json:"FunctionName,omitnil,omitempty" name:"FunctionName"`

	// 调用时所在workspace唯一id，必填
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// 新描述，可选，为空表示不修改注释
	NewComment *string `json:"NewComment,omitnil,omitempty" name:"NewComment"`
}

type UpdateFunctionRequest struct {
	*tchttp.BaseRequest
	
	// 数据目录名称，必填
	CatalogName *string `json:"CatalogName,omitnil,omitempty" name:"CatalogName"`

	// schema名称，必填
	SchemaName *string `json:"SchemaName,omitnil,omitempty" name:"SchemaName"`

	// 函数名称，必填
	FunctionName *string `json:"FunctionName,omitnil,omitempty" name:"FunctionName"`

	// 调用时所在workspace唯一id，必填
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// 新描述，可选，为空表示不修改注释
	NewComment *string `json:"NewComment,omitnil,omitempty" name:"NewComment"`
}

func (r *UpdateFunctionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateFunctionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "CatalogName")
	delete(f, "SchemaName")
	delete(f, "FunctionName")
	delete(f, "WorkspaceId")
	delete(f, "NewComment")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateFunctionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateFunctionResponseParams struct {
	// 返回结果
	Data *UpdateFunctionRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateFunctionResponse struct {
	*tchttp.BaseResponse
	Response *UpdateFunctionResponseParams `json:"Response"`
}

func (r *UpdateFunctionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateFunctionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type UpdateFunctionRsp struct {
	// 更新后的函数信息
	Function *FunctionInfo `json:"Function,omitnil,omitempty" name:"Function"`
}

// Predefined struct for user
type UpdateLocationRequestParams struct {
	// 存储位置名，必填
	LocationName *string `json:"LocationName,omitnil,omitempty" name:"LocationName"`

	// 更新location的操作列表，必填。通过 UpdateType 指定操作类型，支持的 UpdateType：modify_location_name（修改名称）、modify_location_comment（修改描述）、modify_location_properties（修改属性）、modify_file_event_subscription（操作COS文件事件订阅开关）
	Updates []*LocationUpdate `json:"Updates,omitnil,omitempty" name:"Updates"`

	// 调用时所在workspace唯一id，必填
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// COS 文件事件订阅配置，可选；不设置时不改动现有订阅（仅 COS 类型 Location 生效）。设置时：先按新配置重新订阅（同桶覆盖写，幂等），再修改 Location 元数据。与 Updates 中的 modify_file_event_subscription 配合表达开关操作：Updates 含该类型且本字段有值=开启/编辑订阅；Updates 含该类型且本字段未设置=关闭订阅；Updates 不含该类型时维持默认语义（不设置不动、设置覆盖）
	FileEventSubscription *CosEventSubscription `json:"FileEventSubscription,omitnil,omitempty" name:"FileEventSubscription"`
}

type UpdateLocationRequest struct {
	*tchttp.BaseRequest
	
	// 存储位置名，必填
	LocationName *string `json:"LocationName,omitnil,omitempty" name:"LocationName"`

	// 更新location的操作列表，必填。通过 UpdateType 指定操作类型，支持的 UpdateType：modify_location_name（修改名称）、modify_location_comment（修改描述）、modify_location_properties（修改属性）、modify_file_event_subscription（操作COS文件事件订阅开关）
	Updates []*LocationUpdate `json:"Updates,omitnil,omitempty" name:"Updates"`

	// 调用时所在workspace唯一id，必填
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// COS 文件事件订阅配置，可选；不设置时不改动现有订阅（仅 COS 类型 Location 生效）。设置时：先按新配置重新订阅（同桶覆盖写，幂等），再修改 Location 元数据。与 Updates 中的 modify_file_event_subscription 配合表达开关操作：Updates 含该类型且本字段有值=开启/编辑订阅；Updates 含该类型且本字段未设置=关闭订阅；Updates 不含该类型时维持默认语义（不设置不动、设置覆盖）
	FileEventSubscription *CosEventSubscription `json:"FileEventSubscription,omitnil,omitempty" name:"FileEventSubscription"`
}

func (r *UpdateLocationRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateLocationRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "LocationName")
	delete(f, "Updates")
	delete(f, "WorkspaceId")
	delete(f, "FileEventSubscription")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateLocationRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateLocationResponseParams struct {
	// 返回结果
	Data *UpdateLocationRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateLocationResponse struct {
	*tchttp.BaseResponse
	Response *UpdateLocationResponseParams `json:"Response"`
}

func (r *UpdateLocationResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateLocationResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type UpdateLocationRsp struct {
	// 修改后的存储位置详情
	Location *LocationInfo `json:"Location,omitnil,omitempty" name:"Location"`

	// COS 文件事件订阅明细（未订阅时为空）
	FileEventSubscription *CosEventSubscription `json:"FileEventSubscription,omitnil,omitempty" name:"FileEventSubscription"`
}

// Predefined struct for user
type UpdateModelRequestParams struct {
	// 目录名称，必填
	CatalogName *string `json:"CatalogName,omitnil,omitempty" name:"CatalogName"`

	// 模式名称，必填
	SchemaName *string `json:"SchemaName,omitnil,omitempty" name:"SchemaName"`

	// 模型名称，必填
	ModelName *string `json:"ModelName,omitnil,omitempty" name:"ModelName"`

	// 调用时所在workspace唯一id，必填
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// 新名称，可选，为空表示不修改名称
	NewName *string `json:"NewName,omitnil,omitempty" name:"NewName"`

	// 新注释，可选，为空表示不修改注释
	NewComment *string `json:"NewComment,omitnil,omitempty" name:"NewComment"`
}

type UpdateModelRequest struct {
	*tchttp.BaseRequest
	
	// 目录名称，必填
	CatalogName *string `json:"CatalogName,omitnil,omitempty" name:"CatalogName"`

	// 模式名称，必填
	SchemaName *string `json:"SchemaName,omitnil,omitempty" name:"SchemaName"`

	// 模型名称，必填
	ModelName *string `json:"ModelName,omitnil,omitempty" name:"ModelName"`

	// 调用时所在workspace唯一id，必填
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// 新名称，可选，为空表示不修改名称
	NewName *string `json:"NewName,omitnil,omitempty" name:"NewName"`

	// 新注释，可选，为空表示不修改注释
	NewComment *string `json:"NewComment,omitnil,omitempty" name:"NewComment"`
}

func (r *UpdateModelRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateModelRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "CatalogName")
	delete(f, "SchemaName")
	delete(f, "ModelName")
	delete(f, "WorkspaceId")
	delete(f, "NewName")
	delete(f, "NewComment")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateModelRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateModelResponseParams struct {
	// 返回结果
	Data *UpdateModelRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateModelResponse struct {
	*tchttp.BaseResponse
	Response *UpdateModelResponseParams `json:"Response"`
}

func (r *UpdateModelResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateModelResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type UpdateModelRsp struct {
	// 更新后的模型信息
	Model *ModelInfo `json:"Model,omitnil,omitempty" name:"Model"`
}

// Predefined struct for user
type UpdateModelVersionRequestParams struct {
	// <p>目录名称，必填</p>
	CatalogName *string `json:"CatalogName,omitnil,omitempty" name:"CatalogName"`

	// <p>模式名称，必填</p>
	SchemaName *string `json:"SchemaName,omitnil,omitempty" name:"SchemaName"`

	// <p>模型名称，必填</p>
	ModelName *string `json:"ModelName,omitnil,omitempty" name:"ModelName"`

	// <p>模型版本号，必填</p>
	ModelVersion *int64 `json:"ModelVersion,omitnil,omitempty" name:"ModelVersion"`

	// <p>调用时所在workspace唯一id，必填</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>要添加的别名，可选</p>
	AddedAliases []*string `json:"AddedAliases,omitnil,omitempty" name:"AddedAliases"`

	// <p>要移除的别名，可选</p>
	RemovedAliases []*string `json:"RemovedAliases,omitnil,omitempty" name:"RemovedAliases"`

	// <p>新注释，可选，为空表示不修改注释</p>
	NewComment *string `json:"NewComment,omitnil,omitempty" name:"NewComment"`
}

type UpdateModelVersionRequest struct {
	*tchttp.BaseRequest
	
	// <p>目录名称，必填</p>
	CatalogName *string `json:"CatalogName,omitnil,omitempty" name:"CatalogName"`

	// <p>模式名称，必填</p>
	SchemaName *string `json:"SchemaName,omitnil,omitempty" name:"SchemaName"`

	// <p>模型名称，必填</p>
	ModelName *string `json:"ModelName,omitnil,omitempty" name:"ModelName"`

	// <p>模型版本号，必填</p>
	ModelVersion *int64 `json:"ModelVersion,omitnil,omitempty" name:"ModelVersion"`

	// <p>调用时所在workspace唯一id，必填</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>要添加的别名，可选</p>
	AddedAliases []*string `json:"AddedAliases,omitnil,omitempty" name:"AddedAliases"`

	// <p>要移除的别名，可选</p>
	RemovedAliases []*string `json:"RemovedAliases,omitnil,omitempty" name:"RemovedAliases"`

	// <p>新注释，可选，为空表示不修改注释</p>
	NewComment *string `json:"NewComment,omitnil,omitempty" name:"NewComment"`
}

func (r *UpdateModelVersionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateModelVersionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "CatalogName")
	delete(f, "SchemaName")
	delete(f, "ModelName")
	delete(f, "ModelVersion")
	delete(f, "WorkspaceId")
	delete(f, "AddedAliases")
	delete(f, "RemovedAliases")
	delete(f, "NewComment")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateModelVersionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateModelVersionResponseParams struct {
	// <p>返回结果</p>
	Data *UpdateModelVersionRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateModelVersionResponse struct {
	*tchttp.BaseResponse
	Response *UpdateModelVersionResponseParams `json:"Response"`
}

func (r *UpdateModelVersionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateModelVersionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type UpdateModelVersionRsp struct {
	// 更新后的模型版本信息
	ModelVersion *ModelVersionInfo `json:"ModelVersion,omitnil,omitempty" name:"ModelVersion"`
}

type UpdatePolicyAttaching struct {
	// 目标策略 ID；非空=关联/更换，空字符串=解绑；来源：ListDataMaskPolicies 返回的 Items[].PolicyId；一个脱敏标签同一时刻只能关联 1 个脱敏策略
	PolicyId *string `json:"PolicyId,omitnil,omitempty" name:"PolicyId"`

	// 关联调用方的工作空间 ID；关联/更换场景必填且禁止传 all；解绑场景可选
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`
}

// Predefined struct for user
type UpdateQueryRequestParams struct {
	// <p>SQL脚本ID，必填 来源CreateQuery / ListQueryRuns 接口返回的 QueryId</p>
	QueryId *string `json:"QueryId,omitnil,omitempty" name:"QueryId"`

	// <p>工作空间ID，必填</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>SQL脚本配置</p>
	QueryConfig *QueryConfig `json:"QueryConfig,omitnil,omitempty" name:"QueryConfig"`

	// <p>SQL脚本存储信息</p>
	Storage *QueryStorage `json:"Storage,omitnil,omitempty" name:"Storage"`
}

type UpdateQueryRequest struct {
	*tchttp.BaseRequest
	
	// <p>SQL脚本ID，必填 来源CreateQuery / ListQueryRuns 接口返回的 QueryId</p>
	QueryId *string `json:"QueryId,omitnil,omitempty" name:"QueryId"`

	// <p>工作空间ID，必填</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>SQL脚本配置</p>
	QueryConfig *QueryConfig `json:"QueryConfig,omitnil,omitempty" name:"QueryConfig"`

	// <p>SQL脚本存储信息</p>
	Storage *QueryStorage `json:"Storage,omitnil,omitempty" name:"Storage"`
}

func (r *UpdateQueryRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateQueryRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "QueryId")
	delete(f, "WorkspaceId")
	delete(f, "QueryConfig")
	delete(f, "Storage")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateQueryRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateQueryResponseParams struct {
	// <p>SQL脚本详情返回</p>
	Data *QueryRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateQueryResponse struct {
	*tchttp.BaseResponse
	Response *UpdateQueryResponseParams `json:"Response"`
}

func (r *UpdateQueryResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateQueryResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateScheduledTaskRequestParams struct {
	// <p>工作空间 ID</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>定时任务唯一标识</p>
	ScheduledTaskId *string `json:"ScheduledTaskId,omitnil,omitempty" name:"ScheduledTaskId"`

	// <p>本次编辑新上传的文件列表，在 Prompt 中通过占位符 [file:FileId/Name] 引用；只需传本次新增的文件，历史文件已在沙箱中无需重传。</p>
	Files []*ScheduledTaskFile `json:"Files,omitnil,omitempty" name:"Files"`

	// <p>标准时区</p>
	//
	// Deprecated: Timezone is deprecated.
	Timezone *string `json:"Timezone,omitnil,omitempty" name:"Timezone"`

	// <p>失败告警开关</p>
	AlarmEnabled *bool `json:"AlarmEnabled,omitnil,omitempty" name:"AlarmEnabled"`

	// <p>告警渠道</p>
	AlarmChannels *string `json:"AlarmChannels,omitnil,omitempty" name:"AlarmChannels"`

	// <p>结构化提示词块（PATCH：非空数组=块模式全量替换并按块引用重算附件；空/未传=不更新；与 Prompt 互斥）</p>
	Prompts []*ScheduledTaskPromptBlock `json:"Prompts,omitnil,omitempty" name:"Prompts"`

	// <p>分析空间 ID（不传=保持原值；传空串=解除绑定，数据分析任务解除后执行时默认使用隐藏智能体；非空=改为该分析空间，须为当前工作空间下存在的分析空间）</p>
	AnalysisSpaceId *string `json:"AnalysisSpaceId,omitnil,omitempty" name:"AnalysisSpaceId"`

	// <p>调度时区（IANA，如 Asia/Shanghai）。不传保持原值，空串恢复部署地域默认时区；与 Timezone 同传时必须同值。</p>
	TimeZone *string `json:"TimeZone,omitnil,omitempty" name:"TimeZone"`

	// <p>任务标签（英文逗号分隔，最多 256 字符，不含控制字符；不传保留，空串清空，非空覆盖）。</p>
	Tags *string `json:"Tags,omitnil,omitempty" name:"Tags"`
}

type UpdateScheduledTaskRequest struct {
	*tchttp.BaseRequest
	
	// <p>工作空间 ID</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>定时任务唯一标识</p>
	ScheduledTaskId *string `json:"ScheduledTaskId,omitnil,omitempty" name:"ScheduledTaskId"`

	// <p>本次编辑新上传的文件列表，在 Prompt 中通过占位符 [file:FileId/Name] 引用；只需传本次新增的文件，历史文件已在沙箱中无需重传。</p>
	Files []*ScheduledTaskFile `json:"Files,omitnil,omitempty" name:"Files"`

	// <p>标准时区</p>
	Timezone *string `json:"Timezone,omitnil,omitempty" name:"Timezone"`

	// <p>失败告警开关</p>
	AlarmEnabled *bool `json:"AlarmEnabled,omitnil,omitempty" name:"AlarmEnabled"`

	// <p>告警渠道</p>
	AlarmChannels *string `json:"AlarmChannels,omitnil,omitempty" name:"AlarmChannels"`

	// <p>结构化提示词块（PATCH：非空数组=块模式全量替换并按块引用重算附件；空/未传=不更新；与 Prompt 互斥）</p>
	Prompts []*ScheduledTaskPromptBlock `json:"Prompts,omitnil,omitempty" name:"Prompts"`

	// <p>分析空间 ID（不传=保持原值；传空串=解除绑定，数据分析任务解除后执行时默认使用隐藏智能体；非空=改为该分析空间，须为当前工作空间下存在的分析空间）</p>
	AnalysisSpaceId *string `json:"AnalysisSpaceId,omitnil,omitempty" name:"AnalysisSpaceId"`

	// <p>调度时区（IANA，如 Asia/Shanghai）。不传保持原值，空串恢复部署地域默认时区；与 Timezone 同传时必须同值。</p>
	TimeZone *string `json:"TimeZone,omitnil,omitempty" name:"TimeZone"`

	// <p>任务标签（英文逗号分隔，最多 256 字符，不含控制字符；不传保留，空串清空，非空覆盖）。</p>
	Tags *string `json:"Tags,omitnil,omitempty" name:"Tags"`
}

func (r *UpdateScheduledTaskRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateScheduledTaskRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "WorkspaceId")
	delete(f, "ScheduledTaskId")
	delete(f, "Files")
	delete(f, "Timezone")
	delete(f, "AlarmEnabled")
	delete(f, "AlarmChannels")
	delete(f, "Prompts")
	delete(f, "AnalysisSpaceId")
	delete(f, "TimeZone")
	delete(f, "Tags")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateScheduledTaskRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateScheduledTaskResponseParams struct {
	// <p>更新后的定时任务详情</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Data *UpdateScheduledTaskRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateScheduledTaskResponse struct {
	*tchttp.BaseResponse
	Response *UpdateScheduledTaskResponseParams `json:"Response"`
}

func (r *UpdateScheduledTaskResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateScheduledTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type UpdateScheduledTaskRsp struct {
	// <p>定时任务</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Task *ScheduledTaskDetail `json:"Task,omitnil,omitempty" name:"Task"`
}

// Predefined struct for user
type UpdateSchemaRequestParams struct {
	// <p>数据目录名称，必填</p>
	CatalogName *string `json:"CatalogName,omitnil,omitempty" name:"CatalogName"`

	// <p>schema名称，必填</p>
	SchemaName *string `json:"SchemaName,omitnil,omitempty" name:"SchemaName"`

	// <p>调用时所在workspace唯一id，必填</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>新描述，可选，为空表示不修改注释</p>
	NewComment *string `json:"NewComment,omitnil,omitempty" name:"NewComment"`

	// <p>数据源连接ID，可选。分析版catalog不支持写操作，传入非空时返回错误。可通过 ListConnections 获取</p>
	ConnectionId *string `json:"ConnectionId,omitnil,omitempty" name:"ConnectionId"`

	// <p>数据目录来源，可选（Setats融合新增字段）。取值：METALAKE（专业版tclake）/ CONNECTION（分析版Linked Catalog）/ SETATS（Setats元数据）。路由优先级：显式非空CatalogSource &gt; 非空ConnectionId（视为CONNECTION）&gt; 默认METALAKE；CatalogSource非空时ConnectionId将被忽略。</p>
	CatalogSource *string `json:"CatalogSource,omitnil,omitempty" name:"CatalogSource"`
}

type UpdateSchemaRequest struct {
	*tchttp.BaseRequest
	
	// <p>数据目录名称，必填</p>
	CatalogName *string `json:"CatalogName,omitnil,omitempty" name:"CatalogName"`

	// <p>schema名称，必填</p>
	SchemaName *string `json:"SchemaName,omitnil,omitempty" name:"SchemaName"`

	// <p>调用时所在workspace唯一id，必填</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>新描述，可选，为空表示不修改注释</p>
	NewComment *string `json:"NewComment,omitnil,omitempty" name:"NewComment"`

	// <p>数据源连接ID，可选。分析版catalog不支持写操作，传入非空时返回错误。可通过 ListConnections 获取</p>
	ConnectionId *string `json:"ConnectionId,omitnil,omitempty" name:"ConnectionId"`

	// <p>数据目录来源，可选（Setats融合新增字段）。取值：METALAKE（专业版tclake）/ CONNECTION（分析版Linked Catalog）/ SETATS（Setats元数据）。路由优先级：显式非空CatalogSource &gt; 非空ConnectionId（视为CONNECTION）&gt; 默认METALAKE；CatalogSource非空时ConnectionId将被忽略。</p>
	CatalogSource *string `json:"CatalogSource,omitnil,omitempty" name:"CatalogSource"`
}

func (r *UpdateSchemaRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateSchemaRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "CatalogName")
	delete(f, "SchemaName")
	delete(f, "WorkspaceId")
	delete(f, "NewComment")
	delete(f, "ConnectionId")
	delete(f, "CatalogSource")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateSchemaRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateSchemaResponseParams struct {
	// <p>返回结果</p>
	Data *UpdateSchemaRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateSchemaResponse struct {
	*tchttp.BaseResponse
	Response *UpdateSchemaResponseParams `json:"Response"`
}

func (r *UpdateSchemaResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateSchemaResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type UpdateSchemaRsp struct {
	// <p>更新后的 schema 信息</p>
	Schema *Schema `json:"Schema,omitnil,omitempty" name:"Schema"`
}

type UpdateSecurityTypes struct {
	// 安全规范列表（覆盖更新；空数组 = 显式清空）；取值范围：PII / GDPR / HIPAA / PCI-DSS / CCPA / PDPA
	SecurityTypes []*string `json:"SecurityTypes,omitnil,omitempty" name:"SecurityTypes"`
}

// Predefined struct for user
type UpdateSemanticModelRequestParams struct {
	// <p>YAML</p>
	YamlContent *string `json:"YamlContent,omitnil,omitempty" name:"YamlContent"`

	// <p>工作空间ID</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>异步开关,缺省false保持同步</p>
	Async *bool `json:"Async,omitnil,omitempty" name:"Async"`

	// <p>强制下线开关,缺省false保持存量校验;Async+Force可组合</p>
	Force *bool `json:"Force,omitnil,omitempty" name:"Force"`
}

type UpdateSemanticModelRequest struct {
	*tchttp.BaseRequest
	
	// <p>YAML</p>
	YamlContent *string `json:"YamlContent,omitnil,omitempty" name:"YamlContent"`

	// <p>工作空间ID</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>异步开关,缺省false保持同步</p>
	Async *bool `json:"Async,omitnil,omitempty" name:"Async"`

	// <p>强制下线开关,缺省false保持存量校验;Async+Force可组合</p>
	Force *bool `json:"Force,omitnil,omitempty" name:"Force"`
}

func (r *UpdateSemanticModelRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateSemanticModelRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "YamlContent")
	delete(f, "WorkspaceId")
	delete(f, "Async")
	delete(f, "Force")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateSemanticModelRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateSemanticModelResponseParams struct {
	// <p>返回结果</p>
	Data *YamlOpRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateSemanticModelResponse struct {
	*tchttp.BaseResponse
	Response *UpdateSemanticModelResponseParams `json:"Response"`
}

func (r *UpdateSemanticModelResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateSemanticModelResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateTableColumnRequestParams struct {
	// <p>数据目录名称，必填</p>
	CatalogName *string `json:"CatalogName,omitnil,omitempty" name:"CatalogName"`

	// <p>数据库名称，必填</p>
	SchemaName *string `json:"SchemaName,omitnil,omitempty" name:"SchemaName"`

	// <p>表名，必填</p>
	TableName *string `json:"TableName,omitnil,omitempty" name:"TableName"`

	// <p>调用时所在workspace唯一id，必填</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>字段描述列表，必填</p>
	Columns []*ColumnBrief `json:"Columns,omitnil,omitempty" name:"Columns"`

	// <p>数据源连接ID，可选。分析版catalog不支持写操作，传入非空时返回错误。可通过 ListConnections 获取</p>
	ConnectionId *string `json:"ConnectionId,omitnil,omitempty" name:"ConnectionId"`

	// <p>数据目录来源，可选（Setats融合新增字段）。取值：METALAKE（专业版tclake）/ CONNECTION（分析版Linked Catalog）/ SETATS（Setats元数据）。路由优先级：显式非空CatalogSource &gt; 非空ConnectionId（视为CONNECTION）&gt; 默认METALAKE；CatalogSource非空时ConnectionId将被忽略。</p>
	CatalogSource *string `json:"CatalogSource,omitnil,omitempty" name:"CatalogSource"`
}

type UpdateTableColumnRequest struct {
	*tchttp.BaseRequest
	
	// <p>数据目录名称，必填</p>
	CatalogName *string `json:"CatalogName,omitnil,omitempty" name:"CatalogName"`

	// <p>数据库名称，必填</p>
	SchemaName *string `json:"SchemaName,omitnil,omitempty" name:"SchemaName"`

	// <p>表名，必填</p>
	TableName *string `json:"TableName,omitnil,omitempty" name:"TableName"`

	// <p>调用时所在workspace唯一id，必填</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>字段描述列表，必填</p>
	Columns []*ColumnBrief `json:"Columns,omitnil,omitempty" name:"Columns"`

	// <p>数据源连接ID，可选。分析版catalog不支持写操作，传入非空时返回错误。可通过 ListConnections 获取</p>
	ConnectionId *string `json:"ConnectionId,omitnil,omitempty" name:"ConnectionId"`

	// <p>数据目录来源，可选（Setats融合新增字段）。取值：METALAKE（专业版tclake）/ CONNECTION（分析版Linked Catalog）/ SETATS（Setats元数据）。路由优先级：显式非空CatalogSource &gt; 非空ConnectionId（视为CONNECTION）&gt; 默认METALAKE；CatalogSource非空时ConnectionId将被忽略。</p>
	CatalogSource *string `json:"CatalogSource,omitnil,omitempty" name:"CatalogSource"`
}

func (r *UpdateTableColumnRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateTableColumnRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "CatalogName")
	delete(f, "SchemaName")
	delete(f, "TableName")
	delete(f, "WorkspaceId")
	delete(f, "Columns")
	delete(f, "ConnectionId")
	delete(f, "CatalogSource")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateTableColumnRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateTableColumnResponseParams struct {
	// <p>返回结果</p>
	Data *UpdateTableColumnRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateTableColumnResponse struct {
	*tchttp.BaseResponse
	Response *UpdateTableColumnResponseParams `json:"Response"`
}

func (r *UpdateTableColumnResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateTableColumnResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type UpdateTableColumnRsp struct {
	// 整体结果，true表示全部成功
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// 失败的字段列表（部分成功场景），全部成功时为空
	FailedColumns []*ColumnErrorMessages `json:"FailedColumns,omitnil,omitempty" name:"FailedColumns"`
}

// Predefined struct for user
type UpdateTableRequestParams struct {
	// <p>数据目录名称，必填</p>
	CatalogName *string `json:"CatalogName,omitnil,omitempty" name:"CatalogName"`

	// <p>数据库名称，必填</p>
	SchemaName *string `json:"SchemaName,omitnil,omitempty" name:"SchemaName"`

	// <p>表名，必填</p>
	TableName *string `json:"TableName,omitnil,omitempty" name:"TableName"`

	// <p>调用时所在workspace唯一id，必填</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>新名称，可选，为空表示不修改名称</p>
	NewName *string `json:"NewName,omitnil,omitempty" name:"NewName"`

	// <p>新描述，可选，为空表示不修改注释</p>
	NewComment *string `json:"NewComment,omitnil,omitempty" name:"NewComment"`

	// <p>数据源连接ID，可选。分析版catalog不支持写操作，传入非空时返回错误。可通过 ListConnections 获取</p>
	ConnectionId *string `json:"ConnectionId,omitnil,omitempty" name:"ConnectionId"`

	// <p>数据目录来源，可选（Setats融合新增字段）。取值：METALAKE（专业版tclake）/ CONNECTION（分析版Linked Catalog）/ SETATS（Setats元数据）。路由优先级：显式非空CatalogSource &gt; 非空ConnectionId（视为CONNECTION）&gt; 默认METALAKE；CatalogSource非空时ConnectionId将被忽略。</p>
	CatalogSource *string `json:"CatalogSource,omitnil,omitempty" name:"CatalogSource"`
}

type UpdateTableRequest struct {
	*tchttp.BaseRequest
	
	// <p>数据目录名称，必填</p>
	CatalogName *string `json:"CatalogName,omitnil,omitempty" name:"CatalogName"`

	// <p>数据库名称，必填</p>
	SchemaName *string `json:"SchemaName,omitnil,omitempty" name:"SchemaName"`

	// <p>表名，必填</p>
	TableName *string `json:"TableName,omitnil,omitempty" name:"TableName"`

	// <p>调用时所在workspace唯一id，必填</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>新名称，可选，为空表示不修改名称</p>
	NewName *string `json:"NewName,omitnil,omitempty" name:"NewName"`

	// <p>新描述，可选，为空表示不修改注释</p>
	NewComment *string `json:"NewComment,omitnil,omitempty" name:"NewComment"`

	// <p>数据源连接ID，可选。分析版catalog不支持写操作，传入非空时返回错误。可通过 ListConnections 获取</p>
	ConnectionId *string `json:"ConnectionId,omitnil,omitempty" name:"ConnectionId"`

	// <p>数据目录来源，可选（Setats融合新增字段）。取值：METALAKE（专业版tclake）/ CONNECTION（分析版Linked Catalog）/ SETATS（Setats元数据）。路由优先级：显式非空CatalogSource &gt; 非空ConnectionId（视为CONNECTION）&gt; 默认METALAKE；CatalogSource非空时ConnectionId将被忽略。</p>
	CatalogSource *string `json:"CatalogSource,omitnil,omitempty" name:"CatalogSource"`
}

func (r *UpdateTableRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateTableRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "CatalogName")
	delete(f, "SchemaName")
	delete(f, "TableName")
	delete(f, "WorkspaceId")
	delete(f, "NewName")
	delete(f, "NewComment")
	delete(f, "ConnectionId")
	delete(f, "CatalogSource")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateTableRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateTableResponseParams struct {
	// <p>返回结果</p>
	Data *UpdateTableRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateTableResponse struct {
	*tchttp.BaseResponse
	Response *UpdateTableResponseParams `json:"Response"`
}

func (r *UpdateTableResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateTableResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type UpdateTableRsp struct {
	// 更新后的表信息
	Table *TableInfo `json:"Table,omitnil,omitempty" name:"Table"`
}

type UpdateTagInfo struct {
	// 标签ID（必填）；来源：ListTags 返回的 Items[].TagId 或 CreateTags 返回的 TagIds[]
	TagId *int64 `json:"TagId,omitnil,omitempty" name:"TagId"`

	// 标签名称（可选；系统标签 SourceType=1 不可改）
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 标签描述（可选）
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 管控状态（可选，不传则保持原值不变）；枚举值：1-UNCONTROLLED，2-SYSTEM_CONTROLLED，3-CUSTOMER_CONTROLLED
	Control *int64 `json:"Control,omitnil,omitempty" name:"Control"`

	// 标签值列表（可选；系统标签 SourceType=1 不可改）；TagValues[].TagValueId 来源：ListTags 返回的 Items[].TagValues[].TagValueId（0 表示新增）
	TagValues []*UpdateTagValueInfo `json:"TagValues,omitnil,omitempty" name:"TagValues"`

	// 安全规范变更（仅 Type=4 脱敏标签有效）；不传=保持原值；传 SecurityTypes.Values=[]（空数组）=显式清空；传非空=覆盖更新；枚举值：PII/GDPR/HIPAA/PCI-DSS/CCPA/PDPA
	SecurityTypes *UpdateSecurityTypes `json:"SecurityTypes,omitnil,omitempty" name:"SecurityTypes"`

	// 脱敏策略关联变更（仅 Type=4 脱敏标签有效）；不传=保持原关联不动；PolicyId 非空=关联/更换；PolicyId 空字符串=解绑；⚠️ 一个脱敏标签同一时刻只能关联 1 个脱敏策略
	Policy *UpdatePolicyAttaching `json:"Policy,omitnil,omitempty" name:"Policy"`
}

type UpdateTagValueInfo struct {
	// 标签值ID（必填）；0 表示新增；来源：ListTags 返回的 Items[].TagValues[].TagValueId
	TagValueId *int64 `json:"TagValueId,omitnil,omitempty" name:"TagValueId"`

	// 标签值内容（可选，不传则保持原值）
	TagValue *string `json:"TagValue,omitnil,omitempty" name:"TagValue"`

	// 标签值权重（可选，不传则保持原值）
	Weight *int64 `json:"Weight,omitnil,omitempty" name:"Weight"`

	// 删除标志：true-删除该标签值，false-保留
	DeleteFlag *bool `json:"DeleteFlag,omitnil,omitempty" name:"DeleteFlag"`
}

// Predefined struct for user
type UpdateTagsRequestParams struct {
	// <p>工作空间ID（必填）</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>要修改的标签列表（必填）</p>
	Tags []*UpdateTagInfo `json:"Tags,omitnil,omitempty" name:"Tags"`
}

type UpdateTagsRequest struct {
	*tchttp.BaseRequest
	
	// <p>工作空间ID（必填）</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>要修改的标签列表（必填）</p>
	Tags []*UpdateTagInfo `json:"Tags,omitnil,omitempty" name:"Tags"`
}

func (r *UpdateTagsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateTagsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "WorkspaceId")
	delete(f, "Tags")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateTagsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateTagsResponseParams struct {
	// <p>返回结果</p>
	Data *UpdateTagsRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateTagsResponse struct {
	*tchttp.BaseResponse
	Response *UpdateTagsResponseParams `json:"Response"`
}

func (r *UpdateTagsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateTagsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type UpdateTagsRsp struct {
	// 响应消息
	Message *string `json:"Message,omitnil,omitempty" name:"Message"`

	// 受影响的标签ID列表
	TagIds []*string `json:"TagIds,omitnil,omitempty" name:"TagIds"`
}

// Predefined struct for user
type UpdateViewRequestParams struct {
	// 数据目录名称，必填
	CatalogName *string `json:"CatalogName,omitnil,omitempty" name:"CatalogName"`

	// 数据库名称，必填
	SchemaName *string `json:"SchemaName,omitnil,omitempty" name:"SchemaName"`

	// View名，必填
	ViewName *string `json:"ViewName,omitnil,omitempty" name:"ViewName"`

	// 调用时所在workspace唯一id，必填
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// 新名称，可选，为空表示不修改名称
	NewName *string `json:"NewName,omitnil,omitempty" name:"NewName"`

	// 新描述，可选，为空表示不修改注释
	NewComment *string `json:"NewComment,omitnil,omitempty" name:"NewComment"`

	// 数据源连接ID，可选（融合版新增字段）
	ConnectionId *string `json:"ConnectionId,omitnil,omitempty" name:"ConnectionId"`

	// 数据目录来源，可选（Setats 融合新增字段）；取值参考 CatalogSourceEnum：METALAKE / CONNECTION / SETATS；路由优先级：显式非空 CatalogSource > 非空 ConnectionId（视为 CONNECTION）> 默认 METALAKE；行为说明：METALAKE 下发 tcLake 引擎（支持改视图名+描述）；CONNECTION 外接直连数据源不支持修改视图，一律返回 CATALOG_SOURCE_NOT_SUPPORTED；SETATS 待支持。
	CatalogSource *string `json:"CatalogSource,omitnil,omitempty" name:"CatalogSource"`
}

type UpdateViewRequest struct {
	*tchttp.BaseRequest
	
	// 数据目录名称，必填
	CatalogName *string `json:"CatalogName,omitnil,omitempty" name:"CatalogName"`

	// 数据库名称，必填
	SchemaName *string `json:"SchemaName,omitnil,omitempty" name:"SchemaName"`

	// View名，必填
	ViewName *string `json:"ViewName,omitnil,omitempty" name:"ViewName"`

	// 调用时所在workspace唯一id，必填
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// 新名称，可选，为空表示不修改名称
	NewName *string `json:"NewName,omitnil,omitempty" name:"NewName"`

	// 新描述，可选，为空表示不修改注释
	NewComment *string `json:"NewComment,omitnil,omitempty" name:"NewComment"`

	// 数据源连接ID，可选（融合版新增字段）
	ConnectionId *string `json:"ConnectionId,omitnil,omitempty" name:"ConnectionId"`

	// 数据目录来源，可选（Setats 融合新增字段）；取值参考 CatalogSourceEnum：METALAKE / CONNECTION / SETATS；路由优先级：显式非空 CatalogSource > 非空 ConnectionId（视为 CONNECTION）> 默认 METALAKE；行为说明：METALAKE 下发 tcLake 引擎（支持改视图名+描述）；CONNECTION 外接直连数据源不支持修改视图，一律返回 CATALOG_SOURCE_NOT_SUPPORTED；SETATS 待支持。
	CatalogSource *string `json:"CatalogSource,omitnil,omitempty" name:"CatalogSource"`
}

func (r *UpdateViewRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateViewRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "CatalogName")
	delete(f, "SchemaName")
	delete(f, "ViewName")
	delete(f, "WorkspaceId")
	delete(f, "NewName")
	delete(f, "NewComment")
	delete(f, "ConnectionId")
	delete(f, "CatalogSource")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateViewRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateViewResponseParams struct {
	// 返回结果
	Data *UpdateViewRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateViewResponse struct {
	*tchttp.BaseResponse
	Response *UpdateViewResponseParams `json:"Response"`
}

func (r *UpdateViewResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateViewResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type UpdateViewRsp struct {
	// 更新后的视图信息
	View *ViewInfo `json:"View,omitnil,omitempty" name:"View"`
}

// Predefined struct for user
type UpdateVolumeRequestParams struct {
	// 目录名称，必填
	CatalogName *string `json:"CatalogName,omitnil,omitempty" name:"CatalogName"`

	// 模式名称，必填
	SchemaName *string `json:"SchemaName,omitnil,omitempty" name:"SchemaName"`

	// 数据卷名称，必填
	VolumeName *string `json:"VolumeName,omitnil,omitempty" name:"VolumeName"`

	// 调用时所在workspace唯一id，必填
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// 新名称，可选，为空表示不修改名称
	NewName *string `json:"NewName,omitnil,omitempty" name:"NewName"`

	// 新注释，可选，为空表示不修改注释
	NewComment *string `json:"NewComment,omitnil,omitempty" name:"NewComment"`
}

type UpdateVolumeRequest struct {
	*tchttp.BaseRequest
	
	// 目录名称，必填
	CatalogName *string `json:"CatalogName,omitnil,omitempty" name:"CatalogName"`

	// 模式名称，必填
	SchemaName *string `json:"SchemaName,omitnil,omitempty" name:"SchemaName"`

	// 数据卷名称，必填
	VolumeName *string `json:"VolumeName,omitnil,omitempty" name:"VolumeName"`

	// 调用时所在workspace唯一id，必填
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// 新名称，可选，为空表示不修改名称
	NewName *string `json:"NewName,omitnil,omitempty" name:"NewName"`

	// 新注释，可选，为空表示不修改注释
	NewComment *string `json:"NewComment,omitnil,omitempty" name:"NewComment"`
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
	delete(f, "CatalogName")
	delete(f, "SchemaName")
	delete(f, "VolumeName")
	delete(f, "WorkspaceId")
	delete(f, "NewName")
	delete(f, "NewComment")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateVolumeRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateVolumeResponseParams struct {
	// 返回结果
	Data *UpdateVolumeRsp `json:"Data,omitnil,omitempty" name:"Data"`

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

type UpdateVolumeRsp struct {
	// 更新后的数据卷信息
	Volume *Volume `json:"Volume,omitnil,omitempty" name:"Volume"`
}

// Predefined struct for user
type UpdateWorkflowRequestParams struct {
	// <p>工作空间ID，可通过 ListWorkspaces 获取。必填</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>待更新的工作流ID，可通过 ListWorkflows 获取。必填</p>
	WorkflowId *string `json:"WorkflowId,omitnil,omitempty" name:"WorkflowId"`

	// <p>需要清空的字段名列表，用于将指定字段重置为空。每项为斜杠分隔的字段路径（如 /BaseInfo/Description、/ParamList:[参数ID]），路径段与 NewSetting 字段名一致；列表字段用 字段名:[主键值] 定位单个元素、不带 [] 表示清空整个列表；workflowId、workspaceId、baseInfo 等标识类受保护字段不可删除，路径无效或未命中将返回 InvalidParameterValue 报错。</p>
	FieldToRemoveList []*string `json:"FieldToRemoveList,omitnil,omitempty" name:"FieldToRemoveList"`

	// <p>更新后的工作流配置，仅传入需要变更的部分即可</p>
	NewSetting *Workflow `json:"NewSetting,omitnil,omitempty" name:"NewSetting"`
}

type UpdateWorkflowRequest struct {
	*tchttp.BaseRequest
	
	// <p>工作空间ID，可通过 ListWorkspaces 获取。必填</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>待更新的工作流ID，可通过 ListWorkflows 获取。必填</p>
	WorkflowId *string `json:"WorkflowId,omitnil,omitempty" name:"WorkflowId"`

	// <p>需要清空的字段名列表，用于将指定字段重置为空。每项为斜杠分隔的字段路径（如 /BaseInfo/Description、/ParamList:[参数ID]），路径段与 NewSetting 字段名一致；列表字段用 字段名:[主键值] 定位单个元素、不带 [] 表示清空整个列表；workflowId、workspaceId、baseInfo 等标识类受保护字段不可删除，路径无效或未命中将返回 InvalidParameterValue 报错。</p>
	FieldToRemoveList []*string `json:"FieldToRemoveList,omitnil,omitempty" name:"FieldToRemoveList"`

	// <p>更新后的工作流配置，仅传入需要变更的部分即可</p>
	NewSetting *Workflow `json:"NewSetting,omitnil,omitempty" name:"NewSetting"`
}

func (r *UpdateWorkflowRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateWorkflowRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "WorkspaceId")
	delete(f, "WorkflowId")
	delete(f, "FieldToRemoveList")
	delete(f, "NewSetting")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateWorkflowRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateWorkflowResponseParams struct {
	// <p>更新工作流响应内容</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Data *UpdateWorkflowRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateWorkflowResponse struct {
	*tchttp.BaseResponse
	Response *UpdateWorkflowResponseParams `json:"Response"`
}

func (r *UpdateWorkflowResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateWorkflowResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type UpdateWorkflowRsp struct {
	// 更新状态，true 表示成功
	// 注意：此字段可能返回 null，表示取不到有效值。
	Status *bool `json:"Status,omitnil,omitempty" name:"Status"`
}

// Predefined struct for user
type UpdateWorkspaceGroupsRolesRequestParams struct {
	// 用户组ID，可通过 ListWorkspaceGroups 接口获取
	GroupIds []*string `json:"GroupIds,omitnil,omitempty" name:"GroupIds"`

	// 工作空间ID
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// 角色ID，可通过 ListWorkspaceRoles 接口获取
	RoleIds []*string `json:"RoleIds,omitnil,omitempty" name:"RoleIds"`
}

type UpdateWorkspaceGroupsRolesRequest struct {
	*tchttp.BaseRequest
	
	// 用户组ID，可通过 ListWorkspaceGroups 接口获取
	GroupIds []*string `json:"GroupIds,omitnil,omitempty" name:"GroupIds"`

	// 工作空间ID
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// 角色ID，可通过 ListWorkspaceRoles 接口获取
	RoleIds []*string `json:"RoleIds,omitnil,omitempty" name:"RoleIds"`
}

func (r *UpdateWorkspaceGroupsRolesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateWorkspaceGroupsRolesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GroupIds")
	delete(f, "WorkspaceId")
	delete(f, "RoleIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateWorkspaceGroupsRolesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateWorkspaceGroupsRolesResponseParams struct {
	// 修改工作空间用户组角色是否成功
	Data *PlatformStatusRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateWorkspaceGroupsRolesResponse struct {
	*tchttp.BaseResponse
	Response *UpdateWorkspaceGroupsRolesResponseParams `json:"Response"`
}

func (r *UpdateWorkspaceGroupsRolesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateWorkspaceGroupsRolesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateWorkspaceGroupsTagsRequestParams struct {
	// <p>必填，用户组ID列表，单次最多100个；可通过 ListWorkspaceGroups 接口获取</p>
	GroupIds []*string `json:"GroupIds,omitnil,omitempty" name:"GroupIds"`

	// <p>必填，工作空间ID</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>标签列表，覆盖写用户组的标签；传即覆盖更新，不传或为空则清除全部标签</p>
	Tags []*UserTagInfo `json:"Tags,omitnil,omitempty" name:"Tags"`
}

type UpdateWorkspaceGroupsTagsRequest struct {
	*tchttp.BaseRequest
	
	// <p>必填，用户组ID列表，单次最多100个；可通过 ListWorkspaceGroups 接口获取</p>
	GroupIds []*string `json:"GroupIds,omitnil,omitempty" name:"GroupIds"`

	// <p>必填，工作空间ID</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>标签列表，覆盖写用户组的标签；传即覆盖更新，不传或为空则清除全部标签</p>
	Tags []*UserTagInfo `json:"Tags,omitnil,omitempty" name:"Tags"`
}

func (r *UpdateWorkspaceGroupsTagsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateWorkspaceGroupsTagsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GroupIds")
	delete(f, "WorkspaceId")
	delete(f, "Tags")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateWorkspaceGroupsTagsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateWorkspaceGroupsTagsResponseParams struct {
	// <p>修改工作空间用户组标签响应</p>
	Data *UpdateWorkspaceGroupsTagsRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateWorkspaceGroupsTagsResponse struct {
	*tchttp.BaseResponse
	Response *UpdateWorkspaceGroupsTagsResponseParams `json:"Response"`
}

func (r *UpdateWorkspaceGroupsTagsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateWorkspaceGroupsTagsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type UpdateWorkspaceGroupsTagsRsp struct {
	// 操作是否成功
	Status *bool `json:"Status,omitnil,omitempty" name:"Status"`
}

// Predefined struct for user
type UpdateWorkspaceRequestParams struct {
	// <p>工作空间ID</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>工作空间名称，max_len=128</p>
	WorkspaceName *string `json:"WorkspaceName,omitnil,omitempty" name:"WorkspaceName"`

	// <p>工作空间描述，max_len=300</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`
}

type UpdateWorkspaceRequest struct {
	*tchttp.BaseRequest
	
	// <p>工作空间ID</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>工作空间名称，max_len=128</p>
	WorkspaceName *string `json:"WorkspaceName,omitnil,omitempty" name:"WorkspaceName"`

	// <p>工作空间描述，max_len=300</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`
}

func (r *UpdateWorkspaceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateWorkspaceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "WorkspaceId")
	delete(f, "WorkspaceName")
	delete(f, "Description")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateWorkspaceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateWorkspaceResponseParams struct {
	// <p>操作结果</p>
	Data *UpdateWorkspaceRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateWorkspaceResponse struct {
	*tchttp.BaseResponse
	Response *UpdateWorkspaceResponseParams `json:"Response"`
}

func (r *UpdateWorkspaceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateWorkspaceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateWorkspaceRoleRequestParams struct {
	// 工作空间ID
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// 角色信息
	BasicInfo *RoleBasicInfo `json:"BasicInfo,omitnil,omitempty" name:"BasicInfo"`

	// 功能点权限
	Permissions []*RolePermission `json:"Permissions,omitnil,omitempty" name:"Permissions"`
}

type UpdateWorkspaceRoleRequest struct {
	*tchttp.BaseRequest
	
	// 工作空间ID
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// 角色信息
	BasicInfo *RoleBasicInfo `json:"BasicInfo,omitnil,omitempty" name:"BasicInfo"`

	// 功能点权限
	Permissions []*RolePermission `json:"Permissions,omitnil,omitempty" name:"Permissions"`
}

func (r *UpdateWorkspaceRoleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateWorkspaceRoleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "WorkspaceId")
	delete(f, "BasicInfo")
	delete(f, "Permissions")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateWorkspaceRoleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateWorkspaceRoleResponseParams struct {
	// 更新工作空间角色结果
	Data *UpdateWorkspaceRoleResult `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateWorkspaceRoleResponse struct {
	*tchttp.BaseResponse
	Response *UpdateWorkspaceRoleResponseParams `json:"Response"`
}

func (r *UpdateWorkspaceRoleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateWorkspaceRoleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type UpdateWorkspaceRoleResult struct {
	// 更新工作空间角色是否成功
	Status *bool `json:"Status,omitnil,omitempty" name:"Status"`
}

type UpdateWorkspaceRsp struct {
	// 操作是否成功
	Status *bool `json:"Status,omitnil,omitempty" name:"Status"`
}

// Predefined struct for user
type UpdateWorkspaceUsersRolesRequestParams struct {
	// <p>用户ID</p>
	UserUins []*string `json:"UserUins,omitnil,omitempty" name:"UserUins"`

	// <p>工作空间ID</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>角色ID，可通过 ListWorkspaceRoles 接口获取</p>
	RoleIds []*string `json:"RoleIds,omitnil,omitempty" name:"RoleIds"`
}

type UpdateWorkspaceUsersRolesRequest struct {
	*tchttp.BaseRequest
	
	// <p>用户ID</p>
	UserUins []*string `json:"UserUins,omitnil,omitempty" name:"UserUins"`

	// <p>工作空间ID</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>角色ID，可通过 ListWorkspaceRoles 接口获取</p>
	RoleIds []*string `json:"RoleIds,omitnil,omitempty" name:"RoleIds"`
}

func (r *UpdateWorkspaceUsersRolesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateWorkspaceUsersRolesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "UserUins")
	delete(f, "WorkspaceId")
	delete(f, "RoleIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateWorkspaceUsersRolesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateWorkspaceUsersRolesResponseParams struct {
	// <p>结果</p>
	Data *PlatformStatusRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateWorkspaceUsersRolesResponse struct {
	*tchttp.BaseResponse
	Response *UpdateWorkspaceUsersRolesResponseParams `json:"Response"`
}

func (r *UpdateWorkspaceUsersRolesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateWorkspaceUsersRolesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateWorkspaceUsersTagsRequestParams struct {
	// <p>必填，用户UIN列表，单次最多100个</p>
	UserUins []*string `json:"UserUins,omitnil,omitempty" name:"UserUins"`

	// <p>必填，工作空间ID</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>待更新的标签集合（标签维度及标签值通过 ID 指定），覆盖更新语义：传入后将被覆盖为目标用户的全部直绑标签，不传或传空数组则清空目标用户的所有直绑标签。每个元素中 TagId 必填，Values[].TagValueId 必填；传入的 TagValue、Source、GroupNames 服务端不读取，无需传入。标签维度与标签值可先通过 CreateTags / CreateTagValues 创建，再通过 ListTags 获取 ID（TagId 取 Items[].TagId，TagValueId 取 Items[].TagValues[].TagValueId）。</p>
	Tags []*UserTagInfo `json:"Tags,omitnil,omitempty" name:"Tags"`
}

type UpdateWorkspaceUsersTagsRequest struct {
	*tchttp.BaseRequest
	
	// <p>必填，用户UIN列表，单次最多100个</p>
	UserUins []*string `json:"UserUins,omitnil,omitempty" name:"UserUins"`

	// <p>必填，工作空间ID</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>待更新的标签集合（标签维度及标签值通过 ID 指定），覆盖更新语义：传入后将被覆盖为目标用户的全部直绑标签，不传或传空数组则清空目标用户的所有直绑标签。每个元素中 TagId 必填，Values[].TagValueId 必填；传入的 TagValue、Source、GroupNames 服务端不读取，无需传入。标签维度与标签值可先通过 CreateTags / CreateTagValues 创建，再通过 ListTags 获取 ID（TagId 取 Items[].TagId，TagValueId 取 Items[].TagValues[].TagValueId）。</p>
	Tags []*UserTagInfo `json:"Tags,omitnil,omitempty" name:"Tags"`
}

func (r *UpdateWorkspaceUsersTagsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateWorkspaceUsersTagsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "UserUins")
	delete(f, "WorkspaceId")
	delete(f, "Tags")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateWorkspaceUsersTagsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateWorkspaceUsersTagsResponseParams struct {
	// <p>修改工作空间用户标签响应</p>
	Data *UpdateWorkspaceUsersTagsRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateWorkspaceUsersTagsResponse struct {
	*tchttp.BaseResponse
	Response *UpdateWorkspaceUsersTagsResponseParams `json:"Response"`
}

func (r *UpdateWorkspaceUsersTagsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateWorkspaceUsersTagsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type UpdateWorkspaceUsersTagsRsp struct {
	// 操作是否成功
	Status *bool `json:"Status,omitnil,omitempty" name:"Status"`
}

type UserActivityInfo struct {
	// 是否收藏
	// - true  是
	// - false 否
	IsFavorite *bool `json:"IsFavorite,omitnil,omitempty" name:"IsFavorite"`

	// 上次查看时间
	LastViewTime *string `json:"LastViewTime,omitnil,omitempty" name:"LastViewTime"`
}

type UserInfo struct {
	// <p>uin</p>
	UserUin *string `json:"UserUin,omitnil,omitempty" name:"UserUin"`

	// <p>子用户名称</p>
	UserName *string `json:"UserName,omitnil,omitempty" name:"UserName"`

	// <p>子用户昵称</p>
	Nickname *string `json:"Nickname,omitnil,omitempty" name:"Nickname"`

	// <p>0: 普通用户 1: entraId用户</p>
	UserTag *string `json:"UserTag,omitnil,omitempty" name:"UserTag"`
}

type UserTagInfo struct {
	// <p>标签维度ID。ID 模式写接口（UpdateWorkspaceUsersTags / UpdateWorkspaceGroupsTags）中必填，可通过 ListTags 接口出参 Items[].TagId 获取，也可通过 CreateTags 创建后获取；按名称模式接口（AttachWorkspaceUserTags / DetachWorkspaceUserTags）中无需传入；查询接口出参中回填。ID 不存在或已删除时接口报错 TagNotExist</p>
	TagId *string `json:"TagId,omitnil,omitempty" name:"TagId"`

	// <p>标签名称。按名称模式接口（AttachWorkspaceUserTags / DetachWorkspaceUserTags）中必填；ID 模式写接口（UpdateWorkspaceUsersTags / UpdateWorkspaceGroupsTags）中无需传入，服务端忽略；查询接口出参中回填</p>
	TagName *string `json:"TagName,omitnil,omitempty" name:"TagName"`

	// <p>该标签维度下绑定的标签值集合，元素结构见 TagValueInfo。ID 模式写接口中元素 TagValueId 必填；按名称模式接口中元素 TagValue 必填；查询接口出参中回填</p>
	Values []*TagValueInfo `json:"Values,omitnil,omitempty" name:"Values"`
}

type ViewInfo struct {
	// 表名称
	// 注意：此字段可能返回 null，表示取不到有效值。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 描述
	// 注意：此字段可能返回 null，表示取不到有效值。
	Comment *string `json:"Comment,omitnil,omitempty" name:"Comment"`

	// 字段信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	Columns []*ColumnInfo `json:"Columns,omitnil,omitempty" name:"Columns"`

	// 属性值
	// 注意：此字段可能返回 null，表示取不到有效值。
	Properties []*KVPair `json:"Properties,omitnil,omitempty" name:"Properties"`

	// 编辑者
	// 注意：此字段可能返回 null，表示取不到有效值。
	Audit *Audit `json:"Audit,omitnil,omitempty" name:"Audit"`

	// owner信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	MetaOwner *MetaOwner `json:"MetaOwner,omitnil,omitempty" name:"MetaOwner"`

	// 资产全局唯一ID
	AssetGuid *string `json:"AssetGuid,omitnil,omitempty" name:"AssetGuid"`

	// 当前用户对该实体的权限信息
	PermissionDetail *PermissionDetail `json:"PermissionDetail,omitnil,omitempty" name:"PermissionDetail"`

	// 标签信息列表。注意：仅当请求中 FetchTags=true 时返回，默认不返回
	// 注意：此字段可能返回 null，表示取不到有效值。
	Tags []*CommonTagInfo `json:"Tags,omitnil,omitempty" name:"Tags"`
}

type Volume struct {
	// <p>名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>catalog信息</p>
	CatalogName *string `json:"CatalogName,omitnil,omitempty" name:"CatalogName"`

	// <p>schema 信息</p>
	SchemaName *string `json:"SchemaName,omitnil,omitempty" name:"SchemaName"`

	// <p>模型描述</p>
	Comment *string `json:"Comment,omitnil,omitempty" name:"Comment"`

	// <p>存储位置</p>
	StorageLocation *string `json:"StorageLocation,omitnil,omitempty" name:"StorageLocation"`

	// <p>扩展数据</p>
	Properties []*KVPair `json:"Properties,omitnil,omitempty" name:"Properties"`

	// <p>审计数据</p>
	Audit *Audit `json:"Audit,omitnil,omitempty" name:"Audit"`

	// 数据卷类型，取值：MANAGED(内部管理)、EXTERNAL(外部存储)
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>责任人信息</p>
	MetaOwner *MetaOwner `json:"MetaOwner,omitnil,omitempty" name:"MetaOwner"`

	// <p>资产全局唯一ID</p>
	AssetGuid *string `json:"AssetGuid,omitnil,omitempty" name:"AssetGuid"`

	// <p>当前用户对该实体的权限信息</p>
	PermissionDetail *PermissionDetail `json:"PermissionDetail,omitnil,omitempty" name:"PermissionDetail"`

	// <p>标签信息列表。注意：仅当请求中 FetchTags=true 时返回，默认不返回</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Tags []*CommonTagInfo `json:"Tags,omitnil,omitempty" name:"Tags"`
}

type Workflow struct {
	// <p>工作空间ID，可通过 ListWorkspaces 获取</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>工作流基本信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BaseInfo *WorkflowBaseInfo `json:"BaseInfo,omitnil,omitempty" name:"BaseInfo"`

	// <p>工作流调度配置</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Trigger []*WorkflowTriggerConfiguration `json:"Trigger,omitnil,omitempty" name:"Trigger"`

	// <p>工作流参数列表 参数名必填且只能包含数字、大小写字母、空格、.$@#!%^&amp;*()-_+=&gt; 最长128个字符</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ParamList []*ParamInfo `json:"ParamList,omitnil,omitempty" name:"ParamList"`

	// <p>标签 标签名必填且只能包含数字、大小写字母、空格、.$@#!%^&amp;*()-_+=&gt;'，最长128个字符</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	LabelList []*LabelBrief `json:"LabelList,omitnil,omitempty" name:"LabelList"`

	// <p>工作流告警配置</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Alarm *AlarmBrief `json:"Alarm,omitnil,omitempty" name:"Alarm"`

	// <p>监控指标配置</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	MonitorMetric *MonitorMetricBrief `json:"MonitorMetric,omitnil,omitempty" name:"MonitorMetric"`

	// <p>工作流高级设置</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AdvanceConfig *WorkflowAdvanceConfig `json:"AdvanceConfig,omitnil,omitempty" name:"AdvanceConfig"`

	// <p>工作流任务列表</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TaskList []*WorkflowTask `json:"TaskList,omitnil,omitempty" name:"TaskList"`

	// <p>BundleId，可通过 Bundle 相关接口获取</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BundleId *string `json:"BundleId,omitnil,omitempty" name:"BundleId"`

	// <p>Bundle信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BundleInfo *string `json:"BundleInfo,omitnil,omitempty" name:"BundleInfo"`

	// <p>GIT配置ID，对应GetWorkspaceConfig接口中的ConfigKey</p>    -
	// 注意：此字段可能返回 null，表示取不到有效值。
	GitConfigId *string `json:"GitConfigId,omitnil,omitempty" name:"GitConfigId"`

	// <p>Git分支信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	GitBranch *string `json:"GitBranch,omitnil,omitempty" name:"GitBranch"`
}

type WorkflowAdvanceConfig struct {
	// 排队模式，决定运行数达到最大并发数上限时的处理方式。ON：排队等待，最长等待 48 小时，超时后自动跳过；OFF：直接跳过本次运行。取值：ON、OFF。非必填，默认 OFF
	// 注意：此字段可能返回 null，表示取不到有效值。
	QueuingMode *string `json:"QueuingMode,omitnil,omitempty" name:"QueuingMode"`

	// 同一工作流同时运行的实例数上限。默认值为 1，只能输入大于 0 的整数，输入非法值自动转换为 1。排队模式为 ON 或 OFF 时均生效
	// 注意：此字段可能返回 null，表示取不到有效值。
	MaxConcurrentNum *int64 `json:"MaxConcurrentNum,omitnil,omitempty" name:"MaxConcurrentNum"`
}

type WorkflowBaseInfo struct {
	// 工作流名称，长度不超过 1024
	// 注意：此字段可能返回 null，表示取不到有效值。
	WorkflowName *string `json:"WorkflowName,omitnil,omitempty" name:"WorkflowName"`

	// 工作流ID，创建时无需传入，由服务端生成
	// 注意：此字段可能返回 null，表示取不到有效值。
	WorkflowId *string `json:"WorkflowId,omitnil,omitempty" name:"WorkflowId"`

	// 工作流运行人UIN
	// 注意：此字段可能返回 null，表示取不到有效值。
	RunUserUin *string `json:"RunUserUin,omitnil,omitempty" name:"RunUserUin"`

	// 描述
	// 注意：此字段可能返回 null，表示取不到有效值。
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 工作流负责人用户名
	// 注意：此字段可能返回 null，表示取不到有效值。
	OwnerUserName *string `json:"OwnerUserName,omitnil,omitempty" name:"OwnerUserName"`

	// <p>创建人UIN。系统生成字段，仅出参返回，入参无需传入（传入不生效，服务端忽略且不报错）</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	//
	// Deprecated: CreateUserUin is deprecated.
	CreateUserUin *string `json:"CreateUserUin,omitnil,omitempty" name:"CreateUserUin"`
}

type WorkflowBaseInfoDetail struct {
	// 工作流名称
	// 注意：此字段可能返回 null，表示取不到有效值。
	WorkflowName *string `json:"WorkflowName,omitnil,omitempty" name:"WorkflowName"`

	// 工作流ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	WorkflowId *string `json:"WorkflowId,omitnil,omitempty" name:"WorkflowId"`

	// 创建人UIN
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreateUserUin *string `json:"CreateUserUin,omitnil,omitempty" name:"CreateUserUin"`

	// 工作流运行人UIN
	// 注意：此字段可能返回 null，表示取不到有效值。
	RunUserUin *string `json:"RunUserUin,omitnil,omitempty" name:"RunUserUin"`

	// 描述
	// 注意：此字段可能返回 null，表示取不到有效值。
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 工作流负责人用户名
	// 注意：此字段可能返回 null，表示取不到有效值。
	OwnerUserName *string `json:"OwnerUserName,omitnil,omitempty" name:"OwnerUserName"`

	// 工作流负责人UIN
	// 注意：此字段可能返回 null，表示取不到有效值。
	OwnerUserUin *string `json:"OwnerUserUin,omitnil,omitempty" name:"OwnerUserUin"`

	// 工作流负责人展示名
	// 注意：此字段可能返回 null，表示取不到有效值。
	OwnerDisplayName *string `json:"OwnerDisplayName,omitnil,omitempty" name:"OwnerDisplayName"`

	// 创建时间，单位：毫秒时间戳
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 更新时间，单位：毫秒时间戳
	// 注意：此字段可能返回 null，表示取不到有效值。
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`
}

type WorkflowBrief struct {
	// <p>工作流名称</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	WorkflowName *string `json:"WorkflowName,omitnil,omitempty" name:"WorkflowName"`

	// <p>工作流ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	WorkflowId *string `json:"WorkflowId,omitnil,omitempty" name:"WorkflowId"`

	// <p>描述</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>创建人UIN</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreateUserUin *string `json:"CreateUserUin,omitnil,omitempty" name:"CreateUserUin"`

	// <p>工作流负责人用户名</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	OwnerUserName *string `json:"OwnerUserName,omitnil,omitempty" name:"OwnerUserName"`

	// <p>工作流负责人UIN</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	OwnerUserUin *string `json:"OwnerUserUin,omitnil,omitempty" name:"OwnerUserUin"`

	// <p>工作流负责人展示名</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	OwnerDisplayName *string `json:"OwnerDisplayName,omitnil,omitempty" name:"OwnerDisplayName"`

	// <p>创建时间，单位：毫秒时间戳</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>更新时间，单位：毫秒时间戳</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// <p>标签列表</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	LabelList []*LabelBrief `json:"LabelList,omitnil,omitempty" name:"LabelList"`

	// <p>工作流调度配置</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Trigger []*WorkflowTriggerConfiguration `json:"Trigger,omitnil,omitempty" name:"Trigger"`

	// <p>工作流运行人UIN</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RunUserUin *string `json:"RunUserUin,omitnil,omitempty" name:"RunUserUin"`

	// <p>工作流运行人用户名</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RunUserName *string `json:"RunUserName,omitnil,omitempty" name:"RunUserName"`

	// <p>工作流任务节点列表</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TaskList []*WorkflowTaskNodeBrief `json:"TaskList,omitnil,omitempty" name:"TaskList"`

	// <p>工作流运行情况列表</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	WorkflowRunList []*WorkflowRunBrief `json:"WorkflowRunList,omitnil,omitempty" name:"WorkflowRunList"`

	// <p>资源组信息列表</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ResourceGroupInfoList []*ResourceGroupInfo `json:"ResourceGroupInfoList,omitnil,omitempty" name:"ResourceGroupInfoList"`

	// <p>授权权限类型<br>PERMISSION_TYPE_UNSPECIFIED：未指定权限<br>MANAGE : 管理权限：包含所有操作权限<br>RUN : 运行权限：可执行实体<br>VIEW : 查看权限：可查看实体内容</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Permission *string `json:"Permission,omitnil,omitempty" name:"Permission"`

	// <p>工作流绑定的 Bundle 唯一标识，未绑定时为空</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BundleId *string `json:"BundleId,omitnil,omitempty" name:"BundleId"`

	// <p>Bundle信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BundleInfo *string `json:"BundleInfo,omitnil,omitempty" name:"BundleInfo"`

	// <p>Git配置ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	GitConfigId *string `json:"GitConfigId,omitnil,omitempty" name:"GitConfigId"`

	// <p>Git分支信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	GitBranch *string `json:"GitBranch,omitnil,omitempty" name:"GitBranch"`
}

type WorkflowRun struct {
	// <p>主账号ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AppId *string `json:"AppId,omitnil,omitempty" name:"AppId"`

	// <p>工作流名称</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	WorkflowName *string `json:"WorkflowName,omitnil,omitempty" name:"WorkflowName"`

	// <p>工作流ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	WorkflowId *string `json:"WorkflowId,omitnil,omitempty" name:"WorkflowId"`

	// <p>工作流运行ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	WorkflowRunId *string `json:"WorkflowRunId,omitnil,omitempty" name:"WorkflowRunId"`

	// <p>工作空间ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>触发方式，Scheduler、ManualTrigger、Event (参考SchedulerTriggerType)</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TriggerType *string `json:"TriggerType,omitnil,omitempty" name:"TriggerType"`

	// <p>运行开始时间，单位：毫秒时间戳</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RunStartTime *string `json:"RunStartTime,omitnil,omitempty" name:"RunStartTime"`

	// <p>pending 状态开始时间，单位：毫秒时间戳</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	PendingStartTime *string `json:"PendingStartTime,omitnil,omitempty" name:"PendingStartTime"`

	// <p>queue 状态开始时间，单位：毫秒时间戳</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	QueueStartTime *string `json:"QueueStartTime,omitnil,omitempty" name:"QueueStartTime"`

	// <p>运行结束时间，单位：毫秒时间戳</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RunEndTime *string `json:"RunEndTime,omitnil,omitempty" name:"RunEndTime"`

	// <p>终态时间，运行进入终态时都有值，单位：毫秒时间戳</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>运行时长，单位：秒</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RunCostTime *string `json:"RunCostTime,omitnil,omitempty" name:"RunCostTime"`

	// <p>并发排队花费时间，单位：秒</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	QueueCostTime *string `json:"QueueCostTime,omitnil,omitempty" name:"QueueCostTime"`

	// <p>等待资源花费时间，单位：秒</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	PendingCostTime *string `json:"PendingCostTime,omitnil,omitempty" name:"PendingCostTime"`

	// <p>运行状态。CREATE(&quot;初始化&quot;),     QUEUED(&quot;等待中&quot;),     PENDING(&quot;准备中&quot;),     RUNNING(&quot;运行中&quot;),     SKIPPED(&quot;跳过运行&quot;),     SUCCESS(&quot;成功&quot;),     FAILED(&quot;失败&quot;),     TERMINATING(&quot;终止中&quot;),     TERMINATED(&quot;终止&quot;),     CANCELLED(&quot;被手动终止&quot;)等</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RunState *string `json:"RunState,omitnil,omitempty" name:"RunState"`

	// <p>计算资源（任务的资源组ID集合）</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ResourceGroupIds []*string `json:"ResourceGroupIds,omitnil,omitempty" name:"ResourceGroupIds"`

	// <p>运行用户UIN</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RunUserUin *string `json:"RunUserUin,omitnil,omitempty" name:"RunUserUin"`

	// <p>运行用户名称</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RunUserName *string `json:"RunUserName,omitnil,omitempty" name:"RunUserName"`

	// <p>错误码</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ErrorCodeString *string `json:"ErrorCodeString,omitnil,omitempty" name:"ErrorCodeString"`

	// <p>运行参数</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	WorkflowParams *string `json:"WorkflowParams,omitnil,omitempty" name:"WorkflowParams"`

	// <p>工作流版本ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	WorkflowVersionId *string `json:"WorkflowVersionId,omitnil,omitempty" name:"WorkflowVersionId"`

	// <p>当前工作流是否支持重跑</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SupportRerun *bool `json:"SupportRerun,omitnil,omitempty" name:"SupportRerun"`

	// <p>工作流运行创建时间，单位：毫秒时间戳</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>重跑次数</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RerunTimes *int64 `json:"RerunTimes,omitnil,omitempty" name:"RerunTimes"`

	// <p>运行的任务范围，任务ID列表</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SelectedTaskIds []*string `json:"SelectedTaskIds,omitnil,omitempty" name:"SelectedTaskIds"`

	// <p>资源组信息列表</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ResourceGroupInfoList []*ResourceGroupInfo `json:"ResourceGroupInfoList,omitnil,omitempty" name:"ResourceGroupInfoList"`

	// <p>标签列表</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	LabelList []*LabelBrief `json:"LabelList,omitnil,omitempty" name:"LabelList"`

	// <p>父工作流运行ID 【由嵌套工作流触发独有】</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ParentWorkflowRunId *string `json:"ParentWorkflowRunId,omitnil,omitempty" name:"ParentWorkflowRunId"`

	// <p>父工作流任务运行ID 【由嵌套工作流触发独有】</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ParentWorkflowTaskRunId *string `json:"ParentWorkflowTaskRunId,omitnil,omitempty" name:"ParentWorkflowTaskRunId"`

	// <p>父工作流任务运行名称 【由嵌套工作流触发独有】</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ParentWorkflowTaskRunName *string `json:"ParentWorkflowTaskRunName,omitnil,omitempty" name:"ParentWorkflowTaskRunName"`

	// <p>授权权限类型<br>PERMISSION_TYPE_UNSPECIFIED：未指定权限<br>MANAGE : 管理权限：包含所有操作权限<br>RUN : 运行权限：可执行实体<br>VIEW : 查看权限：可查看实体内容</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Permission *string `json:"Permission,omitnil,omitempty" name:"Permission"`

	// <p>工作流高级运行时用户填入的参数</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AdvancedParameters []*AdvancedParameter `json:"AdvancedParameters,omitnil,omitempty" name:"AdvancedParameters"`

	// <p>计划调度时间</p><p>参数格式：毫秒时间戳（UTC）</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ScheduledTime *string `json:"ScheduledTime,omitnil,omitempty" name:"ScheduledTime"`

	// <p>工作流调度文件到达方式配置</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	FileArrivalConfig *FileArrivalConfig `json:"FileArrivalConfig,omitnil,omitempty" name:"FileArrivalConfig"`
}

type WorkflowRunBrief struct {
	// 工作流运行ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	WorkflowRunId *string `json:"WorkflowRunId,omitnil,omitempty" name:"WorkflowRunId"`

	// 运行开始时间，单位：毫秒时间戳
	// 注意：此字段可能返回 null，表示取不到有效值。
	RunStartTime *string `json:"RunStartTime,omitnil,omitempty" name:"RunStartTime"`

	// <p>运行状态。CREATE(&quot;初始化&quot;),     QUEUED(&quot;等待中&quot;),     PENDING(&quot;准备中&quot;),     RUNNING(&quot;运行中&quot;),     SKIPPED(&quot;跳过运行&quot;),     SUCCESS(&quot;成功&quot;),     FAILED(&quot;失败&quot;),     TERMINATING(&quot;终止中&quot;),     TERMINATED(&quot;终止&quot;),     CANCELLED(&quot;被手动终止&quot;)等</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RunState *string `json:"RunState,omitnil,omitempty" name:"RunState"`

	// 运行错误码
	// 注意：此字段可能返回 null，表示取不到有效值。
	ErrorCodeString *string `json:"ErrorCodeString,omitnil,omitempty" name:"ErrorCodeString"`
}

type WorkflowTask struct {
	// <p>任务参数</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ParamList []*ParamInfo `json:"ParamList,omitnil,omitempty" name:"ParamList"`

	// <p>任务依赖</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DependOnList []*DependOnBrief `json:"DependOnList,omitnil,omitempty" name:"DependOnList"`

	// <p>任务ID，创建时无需传入，由服务端生成</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>任务名称</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TaskName *string `json:"TaskName,omitnil,omitempty" name:"TaskName"`

	// <p>任务类型</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TaskType *TaskType `json:"TaskType,omitnil,omitempty" name:"TaskType"`

	// <p>计算资源组ID，计算资源取值通过 ListComputeResourceOptions 接口获取，入参 ResourceTypes 需按任务类型传值：DATA_INTEGRATION 传 [1]（平台集群），PYTHON/NOTEBOOK/RAY_JOB/DATA_QUALITY/IF_ELSE 传 [2]（作业集群），SQL 传 [2,3]（交互式+作业集群），其余任务类型无需填写本字段。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// <p>任务描述</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>任务告警</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Alarm *AlarmBrief `json:"Alarm,omitnil,omitempty" name:"Alarm"`

	// <p>监控指标</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	MonitorMetric *MonitorMetricBrief `json:"MonitorMetric,omitnil,omitempty" name:"MonitorMetric"`

	// <p>任务重试策略</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TaskRetryStrategy *TaskRetryStrategy `json:"TaskRetryStrategy,omitnil,omitempty" name:"TaskRetryStrategy"`

	// <p>任依赖运行条件</p><ul><li>ALL_SUCCESS: 全部成功：所有上游依赖任务均已执行并成功</li><li>ONE_SUCCESS: 至少一个成功：至少有一个上游依赖任务成功</li><li>NONE_FAILED: 目前没有失败：没有依赖任务失败，并且至少有一个依赖任务在运行中</li><li>ALL_DONE: 全部完成：所有上游依赖任务均已执行并完成（无论成功或失败</li><li>ONE_FAILED: 至少一个失败：至少有一个上游依赖任务失败</li><li>ALL_FAILED: 全部失败：所有上游依赖任务都失败</li><li>ALL_DONE_AT_LEAST_ONE_SUCCESS：上游全部完成至少一个成功: 所有上游依赖任务都达到终态时，进行依赖判断，至少有一个成功，则依赖判断成功，否则就是跳过运行</li><li>ALL_SKIPPED：上游全部完成，没有跳过运行: 所有上游依赖任务都达到终态时，进行依赖判断, 如果上游状态全部都是成功、失败、上游失败状态，则依赖判断成功，否则为跳过运行</li><li>ONE_DONE：至少一个完成：上游只要有一个完成了，就进行依赖判断，且依赖判断成功，否则还是等待上游</li><li>ALL_DONE_NONE_FAILED_AT_LEAST_ONE_SUCCESS：上游全部完成，没有失败，至少有一个成功: 所有上游依赖任务都达到终态时，进行依赖判断，上游没有一个失败且至少有一个成功的情况下，依赖判断成功，否则就是跳过运行</li><li>NONE_SKIPPED：上游全部完成，没有跳过运行: 所有上游依赖任务都达到终态时，进行依赖判断, 如果上游状态全部都是成功、失败、上游失败状态，则依赖判断成功，否则为跳过运行</li><li>ALL_DONE_AT_LEAST_ONE_FAILED：上游全部完成至少一个失败: 所有上游依赖任务都达到终态时，进行依赖判断，至少有一个失败，则依赖判断成功，否则就是跳过运行</li><li>ADVANCED:运行条件为高级模式时配置</li></ul>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DependOnRunCondition *string `json:"DependOnRunCondition,omitnil,omitempty" name:"DependOnRunCondition"`

	// <p>任务X坐标</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	LeftCoordinate *float64 `json:"LeftCoordinate,omitnil,omitempty" name:"LeftCoordinate"`

	// <p>任务Y坐标</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TopCoordinate *float64 `json:"TopCoordinate,omitnil,omitempty" name:"TopCoordinate"`

	// <p>任务高级运行参数，当DependOnRunCondition为ADVANCED时配置</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AdvancedDependencyConfig *AdvancedDependencyConfig `json:"AdvancedDependencyConfig,omitnil,omitempty" name:"AdvancedDependencyConfig"`

	// <p>内嵌任务（FOR_EACH任务的子任务）</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	InnerTask *WorkflowTask `json:"InnerTask,omitnil,omitempty" name:"InnerTask"`

	// <p>创建时间，单位：毫秒时间戳。系统生成字段，仅出参返回，入参无需传入（传入不生效，服务端忽略且不报错）</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>更新时间，单位：毫秒时间戳。系统生成字段，仅出参返回，入参无需传入（传入不生效，服务端忽略且不报错）</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// <p>创建人UIN。系统生成字段，仅出参返回，入参无需传入（传入不生效，服务端忽略且不报错）</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreateUserUin *string `json:"CreateUserUin,omitnil,omitempty" name:"CreateUserUin"`
}

type WorkflowTaskNodeBrief struct {
	// <p>工作流ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	WorkflowId *string `json:"WorkflowId,omitnil,omitempty" name:"WorkflowId"`

	// <p>任务ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>任务名称</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TaskName *string `json:"TaskName,omitnil,omitempty" name:"TaskName"`

	// <p>任务类型名称，请参考数据结构TaskType中TaskTypeName字段描述</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TaskTypeName *string `json:"TaskTypeName,omitnil,omitempty" name:"TaskTypeName"`

	// <p>任务依赖列表</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DependOnList []*DependOnBrief `json:"DependOnList,omitnil,omitempty" name:"DependOnList"`

	// <p>任务资源组ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// <p>任务资源组名称</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ResourceGroupName *string `json:"ResourceGroupName,omitnil,omitempty" name:"ResourceGroupName"`

	// <p>任务X坐标</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	LeftCoordinate *float64 `json:"LeftCoordinate,omitnil,omitempty" name:"LeftCoordinate"`

	// <p>任务Y坐标</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TopCoordinate *float64 `json:"TopCoordinate,omitnil,omitempty" name:"TopCoordinate"`

	// <p>任务重试策略</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TaskRetryStrategy *TaskRetryStrategy `json:"TaskRetryStrategy,omitnil,omitempty" name:"TaskRetryStrategy"`

	// <p>任务依赖运行条件</p><p>ALL_SUCCESS: 全部成功：所有上游依赖任务均已执行并成功<br>ONE_SUCCESS: 至少一个成功：至少有一个上游依赖任务成功<br>NONE_FAILED: 目前没有失败：没有依赖任务失败，并且至少有一个依赖任务在运行中<br>ALL_DONE: 全部完成：所有上游依赖任务均已执行并完成（无论成功或失败<br>ONE_FAILED: 至少一个失败：至少有一个上游依赖任务失败<br>ALL_FAILED: 全部失败：所有上游依赖任务都失败<br>ALL_DONE_AT_LEAST_ONE_SUCCESS：上游全部完成至少一个成功: 所有上游依赖任务都达到终态时，进行依赖判断，至少有一个成功，则依赖判断成功，否则就是跳过运行<br>ALL_SKIPPED：上游全部完成，没有跳过运行: 所有上游依赖任务都达到终态时，进行依赖判断, 如果上游状态全部都是成功、失败、上游失败状态，则依赖判断成功，否则为跳过运行<br>ONE_DONE：至少一个完成：上游只要有一个完成了，就进行依赖判断，且依赖判断成功，否则还是等待上游<br>ALL_DONE_NONE_FAILED_AT_LEAST_ONE_SUCCESS：上游全部完成，没有失败，至少有一个成功: 所有上游依赖任务都达到终态时，进行依赖判断，上游没有一个失败且至少有一个成功的情况下，依赖判断成功，否则就是跳过运行<br>NONE_SKIPPED：上游全部完成，没有跳过运行: 所有上游依赖任务都达到终态时，进行依赖判断, 如果上游状态全部都是成功、失败、上游失败状态，则依赖判断成功，否则为跳过运行<br>ALL_DONE_AT_LEAST_ONE_FAILED：上游全部完成至少一个失败: 所有上游依赖任务都达到终态时，进行依赖判断，至少有一个失败，则依赖判断成功，否则就是跳过运行<br>ADVANCED:运行条件为高级模式时配置</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DependOnRunCondition *string `json:"DependOnRunCondition,omitnil,omitempty" name:"DependOnRunCondition"`

	// <p>高级依赖配置</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AdvancedDependencyConfig *AdvancedDependencyConfig `json:"AdvancedDependencyConfig,omitnil,omitempty" name:"AdvancedDependencyConfig"`

	// <p>内嵌工作流任务节点</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	InnerTask *WorkflowTaskNodeBrief `json:"InnerTask,omitnil,omitempty" name:"InnerTask"`
}

type WorkflowTaskRun struct {
	// <p>任务名称</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TaskName *string `json:"TaskName,omitnil,omitempty" name:"TaskName"`

	// <p>任务运行ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	WorkflowTaskRunId *string `json:"WorkflowTaskRunId,omitnil,omitempty" name:"WorkflowTaskRunId"`

	// <p>运行状态。如CREATE("初始化"), QUEUED("等待中"), PENDING("准备中"), RUNNING("运行中"), SKIPPED("跳过运行"), SUCCESS("成功"), FAILED("失败"), TERMINATING("终止中"), TERMINATED("终止"), CANCELLED("被手动终止")等</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RunState *string `json:"RunState,omitnil,omitempty" name:"RunState"`

	// <p>工作空间ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>工作流ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	WorkflowId *string `json:"WorkflowId,omitnil,omitempty" name:"WorkflowId"`

	// <p>工作流运行ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	WorkflowRunId *string `json:"WorkflowRunId,omitnil,omitempty" name:"WorkflowRunId"`

	// <p>任务ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>任务类型名称，请参考数据结构TaskType中TaskTypeName字段描述</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TaskTypeName *string `json:"TaskTypeName,omitnil,omitempty" name:"TaskTypeName"`

	// <p>任务版本ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TaskVersionId *string `json:"TaskVersionId,omitnil,omitempty" name:"TaskVersionId"`

	// <p>触发类型</p><p>枚举值：</p><ul><li>Manual： 手动触发</li><li>Scheduler： 调度触发</li></ul>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TriggerType *string `json:"TriggerType,omitnil,omitempty" name:"TriggerType"`

	// <p>所属资源组ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// <p>错误码</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ErrorCodeString *string `json:"ErrorCodeString,omitnil,omitempty" name:"ErrorCodeString"`

	// <p>运行用户UIN</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RunUserUin *string `json:"RunUserUin,omitnil,omitempty" name:"RunUserUin"`

	// <p>运行用户名称</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RunUserName *string `json:"RunUserName,omitnil,omitempty" name:"RunUserName"`

	// <p>创建人UIN</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreateUserUin *string `json:"CreateUserUin,omitnil,omitempty" name:"CreateUserUin"`

	// <p>执行平台执行ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	JobId *string `json:"JobId,omitnil,omitempty" name:"JobId"`

	// <p>创建时间，单位：毫秒时间戳</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>更新时间，单位：毫秒时间戳</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// <p>依赖任务完成时间，单位：毫秒时间戳</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DependenceFinishedTime *string `json:"DependenceFinishedTime,omitnil,omitempty" name:"DependenceFinishedTime"`

	// <p>运行开始时间，单位：毫秒时间戳</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RunStartTime *string `json:"RunStartTime,omitnil,omitempty" name:"RunStartTime"`

	// <p>运行结束时间，单位：毫秒时间戳</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RunEndTime *string `json:"RunEndTime,omitnil,omitempty" name:"RunEndTime"`

	// <p>运行时长，单位：秒</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RunCostTime *string `json:"RunCostTime,omitnil,omitempty" name:"RunCostTime"`

	// <p>等待时长（依赖就绪到开始运行的等待耗时），单位：秒</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	WaitTime *string `json:"WaitTime,omitnil,omitempty" name:"WaitTime"`

	// <p>下发执行平台时间，单位：毫秒时间戳</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IssueTime *string `json:"IssueTime,omitnil,omitempty" name:"IssueTime"`

	// <p>时区</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TimeZone *string `json:"TimeZone,omitnil,omitempty" name:"TimeZone"`

	// <p>依赖上游任务ID列表。保留字段，暂时返回为[]</p><p>保留字段，暂时返回为[]</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DependOnList []*string `json:"DependOnList,omitnil,omitempty" name:"DependOnList"`

	// <p>运行参数</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RunParams *string `json:"RunParams,omitnil,omitempty" name:"RunParams"`

	// <p>任务扩展信息，包含脚本路径</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TaskTypeExtensions *string `json:"TaskTypeExtensions,omitnil,omitempty" name:"TaskTypeExtensions"`

	// <p>任务X坐标</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	LeftCoordinate *float64 `json:"LeftCoordinate,omitnil,omitempty" name:"LeftCoordinate"`

	// <p>任务Y坐标</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TopCoordinate *float64 `json:"TopCoordinate,omitnil,omitempty" name:"TopCoordinate"`

	// <p>重试次数，为 0 则表示首次运行</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RetryTimes *int64 `json:"RetryTimes,omitnil,omitempty" name:"RetryTimes"`

	// <p>工作流名称</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	WorkflowName *string `json:"WorkflowName,omitnil,omitempty" name:"WorkflowName"`

	// <p>重跑次数</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RerunTimes *int64 `json:"RerunTimes,omitnil,omitempty" name:"RerunTimes"`

	// <p>是否最新一次运行</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IsLatestRun *bool `json:"IsLatestRun,omitnil,omitempty" name:"IsLatestRun"`

	// <p>资源组信息列表</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ResourceGroupInfoList []*ResourceGroupInfo `json:"ResourceGroupInfoList,omitnil,omitempty" name:"ResourceGroupInfoList"`

	// <p>运行结果</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RunResult *string `json:"RunResult,omitnil,omitempty" name:"RunResult"`

	// <p>任务依赖运行条件</p><p>ALL_SUCCESS: 全部成功：所有上游依赖任务均已执行并成功<br>ONE_SUCCESS: 至少一个成功：至少有一个上游依赖任务成功<br>NONE_FAILED: 目前没有失败：没有依赖任务失败，并且至少有一个依赖任务在运行中<br>ALL_DONE: 全部完成：所有上游依赖任务均已执行并完成（无论成功或失败<br>ONE_FAILED: 至少一个失败：至少有一个上游依赖任务失败<br>ALL_FAILED: 全部失败：所有上游依赖任务都失败<br>ALL_DONE_AT_LEAST_ONE_SUCCESS：上游全部完成至少一个成功: 所有上游依赖任务都达到终态时，进行依赖判断，至少有一个成功，则依赖判断成功，否则就是跳过运行<br>ALL_SKIPPED：上游全部完成，没有跳过运行: 所有上游依赖任务都达到终态时，进行依赖判断, 如果上游状态全部都是成功、失败、上游失败状态，则依赖判断成功，否则为跳过运行<br>ONE_DONE：至少一个完成：上游只要有一个完成了，就进行依赖判断，且依赖判断成功，否则还是等待上游<br>ALL_DONE_NONE_FAILED_AT_LEAST_ONE_SUCCESS：上游全部完成，没有失败，至少有一个成功: 所有上游依赖任务都达到终态时，进行依赖判断，上游没有一个失败且至少有一个成功的情况下，依赖判断成功，否则就是跳过运行<br>NONE_SKIPPED：上游全部完成，没有跳过运行: 所有上游依赖任务都达到终态时，进行依赖判断, 如果上游状态全部都是成功、失败、上游失败状态，则依赖判断成功，否则为跳过运行<br>ALL_DONE_AT_LEAST_ONE_FAILED：上游全部完成至少一个失败: 所有上游依赖任务都达到终态时，进行依赖判断，至少有一个失败，则依赖判断成功，否则就是跳过运行<br>ADVANCED:运行条件为高级模式时配置</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DependOnRunCondition *string `json:"DependOnRunCondition,omitnil,omitempty" name:"DependOnRunCondition"`

	// <p>高级依赖配置</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AdvancedDependencyConfig *AdvancedDependencyConfig `json:"AdvancedDependencyConfig,omitnil,omitempty" name:"AdvancedDependencyConfig"`

	// <p>内嵌工作流任务信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	InnerTask *InnerWorkflowTaskBrief `json:"InnerTask,omitnil,omitempty" name:"InnerTask"`

	// <p>计划调度时间</p><p>参数格式：毫秒时间戳，UTC</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ScheduledTime *string `json:"ScheduledTime,omitnil,omitempty" name:"ScheduledTime"`

	// <p>工作流调度文件到达方式配置</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	FileArrivalConfig *FileArrivalConfig `json:"FileArrivalConfig,omitnil,omitempty" name:"FileArrivalConfig"`

	// <p>任务输出参数（JSON 字符串）</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	OutputParams *string `json:"OutputParams,omitnil,omitempty" name:"OutputParams"`
}

type WorkflowTriggerAdvancedConfiguration struct {
	// <p>&lt;p&gt;该工作流下的所有任务重试模式，仅当TriggerMode为CONTINUE_RUN时有效。</p><p>枚举值：</p><ul><li>onFailure： 失败时自动重试</li><li>never： 从不重试</li></ul>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TaskRetryMode *string `json:"TaskRetryMode,omitnil,omitempty" name:"TaskRetryMode"`
}

type WorkflowTriggerConfiguration struct {
	// <p>调度配置ID，创建时无需传入，由服务端生成</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TriggerId *string `json:"TriggerId,omitnil,omitempty" name:"TriggerId"`

	// <p>调度状态 启动：START，暂停：PAUSE</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SchedulerStatus *string `json:"SchedulerStatus,omitnil,omitempty" name:"SchedulerStatus"`

	// <p>触发方式，</p><ul><li>定时触发：TIME_TRIGGER</li><li>持续运行：CONTINUE_RUN</li></ul><p>注意：</p><ul><li>TIME_TRIGGER 模式下，SchedulerStatus、SchedulerTimeZone、StartTime、EndTime、ConfigMode、CycleType、CrontabExpression 必填；</li><li>CONTINUE_RUN 模式下，AdvancedConfig必填；</li></ul>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TriggerMode *string `json:"TriggerMode,omitnil,omitempty" name:"TriggerMode"`

	// <p>调度时区</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SchedulerTimeZone *string `json:"SchedulerTimeZone,omitnil,omitempty" name:"SchedulerTimeZone"`

	// <p>调度生效时间，单位：毫秒时间戳。必须小于 EndTime</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>调度结束时间，单位：毫秒时间戳。必须大于 StartTime</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>配置方式，常规：COMMON，CRON表达式：CRON_EXPRESSION</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ConfigMode *string `json:"ConfigMode,omitnil,omitempty" name:"ConfigMode"`

	// <p>周期类型：支持的类型为 ONEOFF_CYCLE: 一次性 YEAR_CYCLE: 年 MONTH_CYCLE: 月 WEEK_CYCLE: 周 DAY_CYCLE: 天<br>HOUR_CYCLE: 小时 MINUTE_CYCLE: 分钟 CRONTAB_CYCLE: crontab表达式类型</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CycleType *string `json:"CycleType,omitnil,omitempty" name:"CycleType"`

	// <p>cron表达式</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CrontabExpression *string `json:"CrontabExpression,omitnil,omitempty" name:"CrontabExpression"`

	// <p>Json格式，对账使用</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ExtraInfo *string `json:"ExtraInfo,omitnil,omitempty" name:"ExtraInfo"`

	// <p>高级配置</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AdvancedConfig *WorkflowTriggerAdvancedConfiguration `json:"AdvancedConfig,omitnil,omitempty" name:"AdvancedConfig"`

	// <p>工作流调度文件到达方式配置</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	FileArrivalConfig *FileArrivalConfig `json:"FileArrivalConfig,omitnil,omitempty" name:"FileArrivalConfig"`
}

type WorkspaceGroupInfo struct {
	// <p>用户组ID</p>
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// <p>用户组名称</p>
	GroupName *string `json:"GroupName,omitnil,omitempty" name:"GroupName"`

	// <p>角色列表</p>
	Roles []*RoleBasicInfo `json:"Roles,omitnil,omitempty" name:"Roles"`

	// <p>创建时间，毫秒时间戳</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>更新时间，毫秒时间戳</p>
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// <p>用户组下用户数量</p>
	UserCount *int64 `json:"UserCount,omitnil,omitempty" name:"UserCount"`

	// <p>用户组类型。取值为枚举数值的字符串形式：&quot;0&quot;=控制台系统类型（包含全部user）、&quot;1&quot;=控制台自定义类型、&quot;2&quot;=工作空间系统类型（包含工作空间全部user）、&quot;3&quot;=工作空间自定义类型</p>
	GroupType *string `json:"GroupType,omitnil,omitempty" name:"GroupType"`

	// <p>该组直接绑定的标签（不含继承）</p>
	Tags []*UserTagInfo `json:"Tags,omitnil,omitempty" name:"Tags"`
}

type WorkspaceInfo struct {
	// 工作空间ID
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// 工作空间名称
	WorkspaceName *string `json:"WorkspaceName,omitnil,omitempty" name:"WorkspaceName"`

	// 工作空间描述
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 工作空间地域（如 ap-guangzhou）
	WorkspaceRegion *string `json:"WorkspaceRegion,omitnil,omitempty" name:"WorkspaceRegion"`

	// 工作空间状态：0=未指定 1=创建中 2=创建失败 3=正常运行中 4=已删除
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 失败原因（Status=2 创建失败时有值）
	ErrorReason *string `json:"ErrorReason,omitnil,omitempty" name:"ErrorReason"`

	// 创建者信息
	Creator *StandardUserInfo `json:"Creator,omitnil,omitempty" name:"Creator"`

	// 创建时间，毫秒时间戳
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 更新时间，毫秒时间戳
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// 当前用户是否拥有该工作空间的访问权限
	HasAccess *bool `json:"HasAccess,omitnil,omitempty" name:"HasAccess"`
}

type WorkspaceUserInfo struct {
	// <p>用户UIN</p>
	UserUin *string `json:"UserUin,omitnil,omitempty" name:"UserUin"`

	// <p>用户名</p>
	UserName *string `json:"UserName,omitnil,omitempty" name:"UserName"`

	// <p>昵称</p>
	Nickname *string `json:"Nickname,omitnil,omitempty" name:"Nickname"`

	// <p>角色列表</p>
	Roles []*RoleBasicInfo `json:"Roles,omitnil,omitempty" name:"Roles"`

	// <p>用户来源，group：用户组、user：用户</p>
	UserSource *string `json:"UserSource,omitnil,omitempty" name:"UserSource"`

	// <p>创建时间，毫秒时间戳</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>更新时间，毫秒时间戳</p>
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// <p>是否主账号</p>
	IsOwner *bool `json:"IsOwner,omitnil,omitempty" name:"IsOwner"`

	// <p>0: 普通用户 1: entraId用户</p>
	UserTag *int64 `json:"UserTag,omitnil,omitempty" name:"UserTag"`

	// <p>是否具有 admin 权限的子账号</p>
	IsAdmin *bool `json:"IsAdmin,omitnil,omitempty" name:"IsAdmin"`

	// <p>合并后标签（用户直绑 + 用户组继承）</p>
	Tags []*UserTagInfo `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>CAM用户绑定的手机号</p>
	PhoneNum *string `json:"PhoneNum,omitnil,omitempty" name:"PhoneNum"`

	// <p>CAM用户绑定的邮箱地址</p>
	Email *string `json:"Email,omitnil,omitempty" name:"Email"`
}

type YamlDetail struct {
	// 名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 类型
	ItemType *string `json:"ItemType,omitnil,omitempty" name:"ItemType"`

	// 操作
	OperationType *string `json:"OperationType,omitnil,omitempty" name:"OperationType"`

	// 成功
	Success *bool `json:"Success,omitnil,omitempty" name:"Success"`

	// 错误
	ErrorMessage *string `json:"ErrorMessage,omitnil,omitempty" name:"ErrorMessage"`

	// ID
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`
}

type YamlOpRsp struct {
	// <p>成功</p>
	Success *bool `json:"Success,omitnil,omitempty" name:"Success"`

	// <p>消息</p>
	Message *string `json:"Message,omitnil,omitempty" name:"Message"`

	// <p>汇总</p>
	Summary *YamlSummary `json:"Summary,omitnil,omitempty" name:"Summary"`

	// <p>模型</p>
	Model *YamlDetail `json:"Model,omitnil,omitempty" name:"Model"`

	// <p>维度</p>
	Dimensions []*YamlDetail `json:"Dimensions,omitnil,omitempty" name:"Dimensions"`

	// <p>指标</p>
	Metrics []*YamlDetail `json:"Metrics,omitnil,omitempty" name:"Metrics"`

	// <p>模型操作结果列表（YAML 用 models 数组写法时回填；YAML 用 model 单数写法时该字段为空，请读 Model）。model 与 models 在同一 YAML 内互斥；多 models 允许同时携带 metrics（通过 model_ref 归属）/ dimensions（与 model 解耦）</p>
	Models []*YamlDetail `json:"Models,omitnil,omitempty" name:"Models"`

	// <p>实体操作结果列表（YAML 用 entities 数组写法时回填；YAML 用 entity 单数写法时该字段为空）。entity 与 entities 在同一 YAML 内互斥，不会同时出现</p>
	Entities []*YamlDetail `json:"Entities,omitnil,omitempty" name:"Entities"`

	// <p>异步任务ID(Async=true时返回,同步为0)</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>任务状态 PENDING/RUNNING/SUCCESS/FAILED</p>
	TaskStatus *string `json:"TaskStatus,omitnil,omitempty" name:"TaskStatus"`

	// <p>错误摘要(仅FAILED时非空)</p>
	ErrorMessage *string `json:"ErrorMessage,omitnil,omitempty" name:"ErrorMessage"`

	// <p>Force级联下线时因无权限等原因被跳过下线的对象明细（design §3.6）。整体仍Success，这些对象未下线并在此逐项列出（含可读Reason）。同步/预算内异步等价响应均回填此字段。</p>
	SkippedOfflineItems []*SemanticSkippedOfflineItem `json:"SkippedOfflineItems,omitnil,omitempty" name:"SkippedOfflineItems"`
}

type YamlSummary struct {
	// 总数
	TotalItems *int64 `json:"TotalItems,omitnil,omitempty" name:"TotalItems"`

	// 成功
	SuccessCount *int64 `json:"SuccessCount,omitnil,omitempty" name:"SuccessCount"`

	// 失败
	FailedCount *int64 `json:"FailedCount,omitnil,omitempty" name:"FailedCount"`

	// 操作类型
	OperationType *string `json:"OperationType,omitnil,omitempty" name:"OperationType"`
}