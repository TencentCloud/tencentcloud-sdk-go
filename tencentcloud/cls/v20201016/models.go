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

package v20201016

import (
    tcerr "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/errors"
    tchttp "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/http"
    "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/json"
)

type AIAnalysis struct {
	// <p>是否开启告警AI诊断</p><p>默认值：false</p>
	Enable *bool `json:"Enable,omitnil,omitempty" name:"Enable"`

	// <p>是否显示诊断过程</p><p>默认值：false</p>
	HideProcess *bool `json:"HideProcess,omitnil,omitempty" name:"HideProcess"`

	// <p>AI诊断告警时给AI的提示词</p><p>参数格式：请详细诊断根因</p>
	UserPrompt *string `json:"UserPrompt,omitnil,omitempty" name:"UserPrompt"`

	// <p>AI 分析的数据范围</p>
	AnalysisDataScope []*AIAnalysisDataScope `json:"AnalysisDataScope,omitnil,omitempty" name:"AnalysisDataScope"`
}

type AIAnalysisDataScope struct {
	// <p>告警AI诊断时查询的数据范围（查询哪些日志主题）</p>
	DataScopeEntry []*AIAnalysisDataScopeEntry `json:"DataScopeEntry,omitnil,omitempty" name:"DataScopeEntry"`

	// <p>告警AI诊断的数据范围类型</p><p>枚举值：</p><ul><li>CLSLogTopic： 日志主题</li></ul><p>默认值：CLSLogTopic</p>
	DataScopeType *string `json:"DataScopeType,omitnil,omitempty" name:"DataScopeType"`
}

type AIAnalysisDataScopeEntry struct {
	// <p>值类型</p><p>枚举值：</p><ul><li>TopicId： 日志主题ID</li><li>Region： 地域</li></ul>
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// <p>Key如果设置为TopicId，Value是对应日志主题topic_id 在https://cloud.tencent.com/document/product/614/56454 查询，Key如果设置为Region，Value是地域的英文名，在https://cloud.tencent.com/document/product/614/18940查询。</p>
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

type AccessControlRule struct {
	// <p>网段或IP，支持IPv4或IPv6。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CidrBlocks []*string `json:"CidrBlocks,omitnil,omitempty" name:"CidrBlocks"`

	// <p>ACCEPT 或 DROP。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Action *string `json:"Action,omitnil,omitempty" name:"Action"`

	// <p>访问方式：public - 公网，internal - 内网</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AccessMode *string `json:"AccessMode,omitnil,omitempty" name:"AccessMode"`
}

// Predefined struct for user
type AddMachineGroupInfoRequestParams struct {
	// 机器组Id
	// - 通过[获取机器组列表](https://cloud.tencent.com/document/product/614/56438)获取机器组Id。
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// 机器组类型
	// 目前type支持 ip 和 label
	MachineGroupType *MachineGroupTypeInfo `json:"MachineGroupType,omitnil,omitempty" name:"MachineGroupType"`
}

type AddMachineGroupInfoRequest struct {
	*tchttp.BaseRequest
	
	// 机器组Id
	// - 通过[获取机器组列表](https://cloud.tencent.com/document/product/614/56438)获取机器组Id。
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// 机器组类型
	// 目前type支持 ip 和 label
	MachineGroupType *MachineGroupTypeInfo `json:"MachineGroupType,omitnil,omitempty" name:"MachineGroupType"`
}

func (r *AddMachineGroupInfoRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddMachineGroupInfoRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GroupId")
	delete(f, "MachineGroupType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "AddMachineGroupInfoRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AddMachineGroupInfoResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type AddMachineGroupInfoResponse struct {
	*tchttp.BaseResponse
	Response *AddMachineGroupInfoResponseParams `json:"Response"`
}

func (r *AddMachineGroupInfoResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddMachineGroupInfoResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type AdvanceFilterRuleInfo struct {
	// 用于过滤日志的字段名。自建 Kubernetes 采集配置中不能为空，且仅允许字母、数字及 _、.、/、@、-。
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 过滤规则：0 表示等于，1 表示字段存在，2 表示字段不存在。自建 Kubernetes 采集配置还支持 3，表示不等于。
	Rule *uint64 `json:"Rule,omitnil,omitempty" name:"Rule"`

	// 过滤匹配值。自建 Kubernetes 采集配置中，Rule 为 0（等于）或 3（不等于）时按此值匹配，允许空字符串；Rule 为 1 或 2 时按字段是否存在过滤，无需传入 Value。
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

type AdvancedConsumerConfiguration struct {
	// Ckafka分区hash状态。 默认 false
	// 
	// - true：开启根据字段 Hash 值结果相等的信息投递到统一 ckafka 分区
	// - false：关闭根据字段 Hash 值结果相等的信息投递到统一 ckafka 分区
	PartitionHashStatus *bool `json:"PartitionHashStatus,omitnil,omitempty" name:"PartitionHashStatus"`

	// 需要计算 hash 的字段列表。最大支持5个字段。
	PartitionFields []*string `json:"PartitionFields,omitnil,omitempty" name:"PartitionFields"`
}

type AgentApplicationInfo struct {
	// <p>应用id</p>
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// <p>应用名称</p>
	ApplicationName *string `json:"ApplicationName,omitnil,omitempty" name:"ApplicationName"`

	// <p>接入类型</p><p>枚举值：</p><ul><li>Langfuse：  Langfuse 是一款开源的 LLM（大语言模型）工程与可观测性平台（LLMOps Tool）</li></ul>
	AccessType *string `json:"AccessType,omitnil,omitempty" name:"AccessType"`

	// <p>应用下资源所属地域</p><p>例如：ap-guangzhou</p>
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// <p>日志主题列表</p>
	LogTopics []*AgentTopicInfo `json:"LogTopics,omitnil,omitempty" name:"LogTopics"`

	// <p>指标主题列表</p>
	MetricsTopics []*AgentTopicInfo `json:"MetricsTopics,omitnil,omitempty" name:"MetricsTopics"`

	// <p>创建时间</p><p>单位：秒</p><p>秒级时间戳</p>
	CreateTime *uint64 `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>更新时间</p><p>单位：秒</p><p>秒级时间戳</p>
	UpdateTime *uint64 `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// <p>日志集id</p>
	LogsetId *string `json:"LogsetId,omitnil,omitempty" name:"LogsetId"`

	// <p>服务方名称</p>
	AssumerName *string `json:"AssumerName,omitnil,omitempty" name:"AssumerName"`

	// <p>服务方子名称</p>
	SubAssumerName *string `json:"SubAssumerName,omitnil,omitempty" name:"SubAssumerName"`

	// <p>服务方Uin</p>
	AssumerUin *uint64 `json:"AssumerUin,omitnil,omitempty" name:"AssumerUin"`

	// <p>服务方使用的角色</p>
	RoleName *string `json:"RoleName,omitnil,omitempty" name:"RoleName"`
}

type AgentTopicInfo struct {
	// <p>日志主题id</p>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>主题对应的标识</p><p>Langfuse类型对应一个trace标识的日志主题</p>
	Flag *string `json:"Flag,omitnil,omitempty" name:"Flag"`
}

type AlarmAnalysisConfig struct {
	// 键。支持以下key：
	// SyntaxRule：语法规则，value支持 0：Lucene语法；1： CQL语法。
	// QueryIndex：执行语句序号。value支持  -1：自定义； 1：执行语句1； 2：执行语句2。
	// CustomQuery：检索语句。 QueryIndex为-1时有效且必填，value示例： "* | select count(*) as count"。
	// Fields：字段。value支持 __SOURCE__；__FILENAME__；__HOSTNAME__；__TIMESTAMP__；__INDEX_STATUS__；__PKG_LOGID__；__TOPIC__。
	// Format：显示形式。value支持 1：每条日志一行；2：每条日志每个字段一行。
	// Limit：最大日志条数。 value示例： 5。
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 值。
	// 键对应值如下：
	// SyntaxRule：语法规则，value支持 0：Lucene语法；1： CQL语法。
	// QueryIndex：执行语句序号。value支持  -1：自定义； 1：执行语句1； 2：执行语句2。
	// CustomQuery：检索语句。 QueryIndex为-1时有效且必填，value示例： "* | select count(*) as count"。
	// Fields：字段。value支持 __SOURCE__；__FILENAME__；__HOSTNAME__；__TIMESTAMP__；__INDEX_STATUS__；__PKG_LOGID__；__TOPIC__。
	// Format：显示形式。value支持 1：每条日志一行；2：每条日志每个字段一行。
	// Limit：最大日志条数。 value示例： 5。
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

type AlarmClassification struct {
	// 分类键
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 分类值
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

type AlarmInfo struct {
	// <p>告警策略名称。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>监控对象列表。</p>
	AlarmTargets []*AlarmTargetInfo `json:"AlarmTargets,omitnil,omitempty" name:"AlarmTargets"`

	// <p>监控任务运行时间点。</p>
	MonitorTime *MonitorTime `json:"MonitorTime,omitnil,omitempty" name:"MonitorTime"`

	// <p>是否触发告警的单触发条件。与MultiConditions参数互斥。</p>
	Condition *string `json:"Condition,omitnil,omitempty" name:"Condition"`

	// <p>持续周期。持续满足触发条件TriggerCount个周期后，再进行告警；最小值为1，最大值为10。</p>
	TriggerCount *int64 `json:"TriggerCount,omitnil,omitempty" name:"TriggerCount"`

	// <p>告警重复的周期。单位是min。取值范围是0~1440。</p>
	AlarmPeriod *int64 `json:"AlarmPeriod,omitnil,omitempty" name:"AlarmPeriod"`

	// <p>关联的告警通知渠道组列表。-通过<a href="https://cloud.tencent.com/document/product/614/56462">获取通知渠道组列表</a>获取关联的告警通知渠道组列表，和MonitorNotice互斥</p>
	AlarmNoticeIds []*string `json:"AlarmNoticeIds,omitnil,omitempty" name:"AlarmNoticeIds"`

	// <p>开启状态。</p>
	Status *bool `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>告警策略ID。</p>
	AlarmId *string `json:"AlarmId,omitnil,omitempty" name:"AlarmId"`

	// <p>创建时间。格式： YYYY-MM-DD HH:MM:SS</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>最近更新时间。格式： YYYY-MM-DD HH:MM:SS</p>
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// <p>自定义通知模板</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	MessageTemplate *string `json:"MessageTemplate,omitnil,omitempty" name:"MessageTemplate"`

	// <p>自定义回调模板</p>
	CallBack *CallBackInfo `json:"CallBack,omitnil,omitempty" name:"CallBack"`

	// <p>多维分析设置</p>
	Analysis []*AnalysisDimensional `json:"Analysis,omitnil,omitempty" name:"Analysis"`

	// <p>分组触发状态。true：开启，false：关闭（默认）</p>
	GroupTriggerStatus *bool `json:"GroupTriggerStatus,omitnil,omitempty" name:"GroupTriggerStatus"`

	// <p>分组触发条件。</p>
	GroupTriggerCondition []*string `json:"GroupTriggerCondition,omitnil,omitempty" name:"GroupTriggerCondition"`

	// <p>告警策略绑定的标签信息。</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>监控对象类型。0:执行语句共用监控对象;1:每个执行语句单独选择监控对象。</p>
	MonitorObjectType *uint64 `json:"MonitorObjectType,omitnil,omitempty" name:"MonitorObjectType"`

	// <p>告警级别。0:警告(Warn);1:提醒(Info);2:紧急 (Critical)。</p>
	AlarmLevel *uint64 `json:"AlarmLevel,omitnil,omitempty" name:"AlarmLevel"`

	// <p>告警附加分类字段。</p>
	Classifications []*AlarmClassification `json:"Classifications,omitnil,omitempty" name:"Classifications"`

	// <p>多触发条件。与<br>Condition互斥。</p>
	MultiConditions []*MultiCondition `json:"MultiConditions,omitnil,omitempty" name:"MultiConditions"`

	// <p>腾讯云可观测平台通知渠道相关信息，和AlarmNoticeIds互斥</p>
	MonitorNotice *MonitorNotice `json:"MonitorNotice,omitnil,omitempty" name:"MonitorNotice"`

	// <p>AI分析内容</p>
	AIAnalysis *AIAnalysis `json:"AIAnalysis,omitnil,omitempty" name:"AIAnalysis"`

	// <p>最后修改人的uin信息</p>
	SubUin *uint64 `json:"SubUin,omitnil,omitempty" name:"SubUin"`
}

type AlarmNotice struct {
	// <p>告警通知渠道组名称。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>告警通知渠道组绑定的标签信息。</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>告警模板的类型。可选值：<br><br><li> Trigger - 告警触发</li><br><br><li> Recovery - 告警恢复</li><br><br><li> All - 告警触发和告警恢复</li></p>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>告警通知模板接收者信息。</p>
	NoticeReceivers []*NoticeReceiver `json:"NoticeReceivers,omitnil,omitempty" name:"NoticeReceivers"`

	// <p>告警通知模板回调信息。</p>
	WebCallbacks []*WebCallback `json:"WebCallbacks,omitnil,omitempty" name:"WebCallbacks"`

	// <p>告警通知模板ID。</p>
	AlarmNoticeId *string `json:"AlarmNoticeId,omitnil,omitempty" name:"AlarmNoticeId"`

	// <p>通知规则。</p>
	NoticeRules []*NoticeRule `json:"NoticeRules,omitnil,omitempty" name:"NoticeRules"`

	// <p>免登录操作告警开关。<br>参数值： 1：关闭 2：开启（默认开启）</p>
	AlarmShieldStatus *uint64 `json:"AlarmShieldStatus,omitnil,omitempty" name:"AlarmShieldStatus"`

	// <p>告警详情需要安全认证登录开关，未传时默认&quot;关闭&quot;</p><p>枚举值：</p><ul><li>1： 关闭（默认值）</li><li>2： 开启</li></ul>
	SecureDetailStatus *uint64 `json:"SecureDetailStatus,omitnil,omitempty" name:"SecureDetailStatus"`

	// <p>调用链接域名。http:// 或者 https:// 开头，不能/结尾</p>
	JumpDomain *string `json:"JumpDomain,omitnil,omitempty" name:"JumpDomain"`

	// <p>投递相关信息。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AlarmNoticeDeliverConfig *AlarmNoticeDeliverConfig `json:"AlarmNoticeDeliverConfig,omitnil,omitempty" name:"AlarmNoticeDeliverConfig"`

	// <p>创建时间。格式： YYYY-MM-DD HH:MM:SS</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>最近更新时间。格式： YYYY-MM-DD HH:MM:SS</p>
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// <p>投递日志开关。</p><p>参数值：</p><p>1：关闭</p><p>2：开启</p>
	DeliverStatus *uint64 `json:"DeliverStatus,omitnil,omitempty" name:"DeliverStatus"`

	// <p>投递日志标识。</p><p>参数值：</p><p>1：未启用</p><p>2：已启用</p><p>3：投递异常</p>
	DeliverFlag *uint64 `json:"DeliverFlag,omitnil,omitempty" name:"DeliverFlag"`

	// <p>通知渠道组配置的告警屏蔽统计状态数量信息。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AlarmShieldCount *AlarmShieldCount `json:"AlarmShieldCount,omitnil,omitempty" name:"AlarmShieldCount"`

	// <p>统一设定自定义回调参数。</p><ul><li>true: 使用通知内容模板中的自定义回调参数覆盖告警策略中单独配置的请求头及请求内容。</li><li>false:优先使用告警策略中单独配置的请求头及请求内容。</li></ul>
	CallbackPrioritize *bool `json:"CallbackPrioritize,omitnil,omitempty" name:"CallbackPrioritize"`
}

type AlarmNoticeDeliverConfig struct {
	// 通知渠道投递日志配置信息。
	DeliverConfig *DeliverConfig `json:"DeliverConfig,omitnil,omitempty" name:"DeliverConfig"`

	// 投递失败原因。
	ErrMsg *string `json:"ErrMsg,omitnil,omitempty" name:"ErrMsg"`
}

type AlarmShieldCount struct {
	// 符合检索条件的告警屏蔽总数量
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 告警屏蔽未生效数量
	InvalidCount *uint64 `json:"InvalidCount,omitnil,omitempty" name:"InvalidCount"`

	// 告警屏蔽生效中数量
	ValidCount *uint64 `json:"ValidCount,omitnil,omitempty" name:"ValidCount"`

	// 告警屏蔽已过期数量
	ExpireCount *uint64 `json:"ExpireCount,omitnil,omitempty" name:"ExpireCount"`
}

type AlarmShieldInfo struct {
	// 通知渠道组Id
	AlarmNoticeId *string `json:"AlarmNoticeId,omitnil,omitempty" name:"AlarmNoticeId"`

	// 屏蔽规则id
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 屏蔽开始时间（秒级时间戳）。
	StartTime *uint64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 屏蔽结束时间（秒级时间戳）。
	EndTime *uint64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 屏蔽类型。1：屏蔽所有通知，2：按照Rule参数屏蔽匹配规则的通知。
	Type *uint64 `json:"Type,omitnil,omitempty" name:"Type"`

	// 屏蔽规则，当Type为2时必填。规则填写方式详见[产品文档](https://cloud.tencent.com/document/product/614/103178#rule)。
	Rule *string `json:"Rule,omitnil,omitempty" name:"Rule"`

	// 屏蔽原因。
	Reason *string `json:"Reason,omitnil,omitempty" name:"Reason"`

	// 规则创建来源。
	// 1. 控制台，2.api，3.告警通知
	Source *uint64 `json:"Source,omitnil,omitempty" name:"Source"`

	// 操作者。
	Operator *string `json:"Operator,omitnil,omitempty" name:"Operator"`

	// 规则状态。
	// 0：暂未生效，1：生效中，2：已失效
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 规则创建时间。秒级时间戳(s)
	CreateTime *uint64 `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 规则更新时间。秒级时间戳(s)
	UpdateTime *uint64 `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`
}

type AlarmTarget struct {
	// 日志主题ID。-通过[获取日志主题列表](https://cloud.tencent.com/document/product/614/56454)获取日志主题ID
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 查询语句。
	Query *string `json:"Query,omitnil,omitempty" name:"Query"`

	// 告警对象序号；从1开始递增。
	Number *int64 `json:"Number,omitnil,omitempty" name:"Number"`

	// 查询范围起始时间相对于告警执行时间的偏移，单位为分钟，取值为非正，最大值为0，最小值为-1440。
	StartTimeOffset *int64 `json:"StartTimeOffset,omitnil,omitempty" name:"StartTimeOffset"`

	// 查询范围终止时间相对于告警执行时间的偏移，单位为分钟，取值为非正，须大于StartTimeOffset，最大值为0，最小值为-1440。
	EndTimeOffset *int64 `json:"EndTimeOffset,omitnil,omitempty" name:"EndTimeOffset"`

	// 日志集ID。通过[获取日志主题列表](https://cloud.tencent.com/document/product/614/56454)获取日志集ID
	LogsetId *string `json:"LogsetId,omitnil,omitempty" name:"LogsetId"`

	// 检索语法规则，默认值为0。
	// 0：Lucene语法，1：CQL语法。
	// 详细说明参见<a href="https://cloud.tencent.com/document/product/614/47044#RetrievesConditionalRules" target="_blank">检索条件语法规则</a>
	SyntaxRule *uint64 `json:"SyntaxRule,omitnil,omitempty" name:"SyntaxRule"`
}

type AlarmTargetInfo struct {
	// 日志集ID。
	LogsetId *string `json:"LogsetId,omitnil,omitempty" name:"LogsetId"`

	// 日志集名称。
	LogsetName *string `json:"LogsetName,omitnil,omitempty" name:"LogsetName"`

	// 日志主题ID。
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 日志主题名称。
	TopicName *string `json:"TopicName,omitnil,omitempty" name:"TopicName"`

	// 查询语句。
	Query *string `json:"Query,omitnil,omitempty" name:"Query"`

	// 告警对象序号。
	Number *int64 `json:"Number,omitnil,omitempty" name:"Number"`

	// 查询范围起始时间相对于告警执行时间的偏移，单位为分钟，取值为非正，最大值为0，最小值为-1440。
	StartTimeOffset *int64 `json:"StartTimeOffset,omitnil,omitempty" name:"StartTimeOffset"`

	// 查询范围终止时间相对于告警执行时间的偏移，单位为分钟，取值为非正，须大于StartTimeOffset，最大值为0，最小值为-1440。
	EndTimeOffset *int64 `json:"EndTimeOffset,omitnil,omitempty" name:"EndTimeOffset"`

	// 检索语法规则，默认值为0。
	// 0：Lucene语法，1：CQL语法。
	// 详细说明参见<a href="https://cloud.tencent.com/document/product/614/47044#RetrievesConditionalRules" target="_blank">检索条件语法规则</a>
	SyntaxRule *uint64 `json:"SyntaxRule,omitnil,omitempty" name:"SyntaxRule"`

	// 主题类型。
	// 0: 日志主题，1: 指标主题
	BizType *uint64 `json:"BizType,omitnil,omitempty" name:"BizType"`
}

type AlertHistoryNotice struct {
	// 通知渠道组名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 通知渠道组ID
	AlarmNoticeId *string `json:"AlarmNoticeId,omitnil,omitempty" name:"AlarmNoticeId"`
}

type AlertHistoryRecord struct {
	// 告警历史ID
	RecordId *string `json:"RecordId,omitnil,omitempty" name:"RecordId"`

	// 告警策略ID
	AlarmId *string `json:"AlarmId,omitnil,omitempty" name:"AlarmId"`

	// 告警策略名称
	AlarmName *string `json:"AlarmName,omitnil,omitempty" name:"AlarmName"`

	// 监控对象ID
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 监控对象名称
	TopicName *string `json:"TopicName,omitnil,omitempty" name:"TopicName"`

	// 监控对象所属地域
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// 触发条件
	Trigger *string `json:"Trigger,omitnil,omitempty" name:"Trigger"`

	// 持续周期，持续满足触发条件TriggerCount个周期后，再进行告警
	TriggerCount *int64 `json:"TriggerCount,omitnil,omitempty" name:"TriggerCount"`

	// 告警通知发送频率，单位为分钟(min)
	AlarmPeriod *int64 `json:"AlarmPeriod,omitnil,omitempty" name:"AlarmPeriod"`

	// 通知渠道组
	Notices []*AlertHistoryNotice `json:"Notices,omitnil,omitempty" name:"Notices"`

	// 告警持续时间，单位为分钟(min)
	Duration *int64 `json:"Duration,omitnil,omitempty" name:"Duration"`

	// 告警状态，0代表未恢复，1代表已恢复，2代表已失效
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 告警发生时间，毫秒级Unix时间戳(ms)
	CreateTime *uint64 `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 告警分组触发时对应的分组信息
	GroupTriggerCondition []*GroupTriggerConditionInfo `json:"GroupTriggerCondition,omitnil,omitempty" name:"GroupTriggerCondition"`

	// 告警级别，0代表警告(Warn)，1代表提醒(Info)，2代表紧急 (Critical)
	AlarmLevel *uint64 `json:"AlarmLevel,omitnil,omitempty" name:"AlarmLevel"`

	// 监控对象类型。
	// 0:执行语句共用监控对象; 1:每个执行语句单独选择监控对象。 
	MonitorObjectType *uint64 `json:"MonitorObjectType,omitnil,omitempty" name:"MonitorObjectType"`

	// 通知渠道类型，0默认代表cls内部通知渠道，1代表腾讯云可观测平台通知渠道
	SendType *uint64 `json:"SendType,omitnil,omitempty" name:"SendType"`
}

type AnalysisDimensional struct {
	// 分析名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 分析类型：query(自定义检索分析)，field(字段TOP5及占比统计) ，original(相关原始日志)
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 分析内容
	Content *string `json:"Content,omitnil,omitempty" name:"Content"`

	// 多维分析配置。
	// 
	// 当Analysis的Type字段为query（自定义）时，支持
	// {
	// "Key": "SyntaxRule",  // 语法规则
	// "Value": "1"  //0：Lucene语法 ，1： CQL语法
	// }
	// 
	// 当Analysis的Type字段为field（top5）时,  支持
	//  {
	//     "Key": "QueryIndex",
	//     "Value": "-1" //  -1：自定义， 1：执行语句1， 2：执行语句2
	// },{
	//     "Key": "CustomQuery", //检索语句。 QueryIndex为-1时有效且必填
	//     "Value": "* | select count(*) as count"
	// },{
	//     "Key": "SyntaxRule", // 查不到这个字段也是老语法（Lucene）
	//     "Value": "0"//0:Lucene, 1:CQL
	// }       
	// 
	// 当Analysis的Type字段为original（原始日志）时,  支持
	// {
	//     "Key": "Fields",
	//     "Value": "__SOURCE__,__HOSTNAME__,__TIMESTAMP__,__PKG_LOGID__,__TAG__.pod_ip"
	// }, {
	//     "Key": "QueryIndex",
	//     "Value": "-1" //  -1：自定义， 1：执行语句1， 2：执行语句2
	// },{
	//     "Key": "CustomQuery", //  //检索语句。 QueryIndex为-1时有效且必填
	//     "Value": "* | select count(*) as count"
	// },{
	//     "Key": "Format", //显示形式。1：每条日志一行，2：每条日志每个字段一行
	//     "Value": "2"
	// },
	// {
	//     "Key": "Limit", //最大日志条数
	//     "Value": "5"
	// },{
	//     "Key": "SyntaxRule", // 查不到这个字段也是老语法
	//     "Value": "0"//0:Lucene, 1:CQL
	// }
	ConfigInfo []*AlarmAnalysisConfig `json:"ConfigInfo,omitnil,omitempty" name:"ConfigInfo"`
}

type AnonymousInfo struct {
	// 操作列表，支持trackLog(JS/HTTP上传日志  )和realtimeProducer(kafka协议上传日志)
	Operations []*string `json:"Operations,omitnil,omitempty" name:"Operations"`

	// 条件列表
	Conditions []*ConditionInfo `json:"Conditions,omitnil,omitempty" name:"Conditions"`
}

type AnonymousLoginInfo struct {
	// <p>匿名登录账号secretId</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SecretId *string `json:"SecretId,omitnil,omitempty" name:"SecretId"`

	// <p>匿名登录账号secretKey</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SecretKey *string `json:"SecretKey,omitnil,omitempty" name:"SecretKey"`

	// <p>角色的资源描述，可在<a href="https://console.cloud.tencent.com/cam/role">访问管理</a>，点击角色名获取。<br>普通角色：<br>qcs::cam::uin/12345678:role/4611686018427397919、qcs::cam::uin/12345678:roleName/testRoleName<br>服务角色：<br>qcs::cam::uin/12345678:role/tencentcloudServiceRole/4611686018427397920、qcs::cam::uin/12345678:role/tencentcloudServiceRoleName/testServiceRoleName</p><p>DataSight将扮演此角色，使用此角色的临时密钥来发起API请求。</p>
	RoleArn *string `json:"RoleArn,omitnil,omitempty" name:"RoleArn"`
}

type ApiKeyListItem struct {
	// <p>API Key ID</p>
	ApiKeyId *string `json:"ApiKeyId,omitnil,omitempty" name:"ApiKeyId"`

	// <p>应用ID</p>
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// <p>API Key名称</p>
	ApiKeyName *string `json:"ApiKeyName,omitnil,omitempty" name:"ApiKeyName"`

	// <p>状态：1启用，0禁用</p>
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>API Key掩码</p>
	ApiKey *string `json:"ApiKey,omitnil,omitempty" name:"ApiKey"`

	// <p>创建者子账号Uin</p>
	SubUin *uint64 `json:"SubUin,omitnil,omitempty" name:"SubUin"`

	// <p>地域</p>
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// <p>最近使用时间（Unix时间戳）</p>
	LastUsedTime *uint64 `json:"LastUsedTime,omitnil,omitempty" name:"LastUsedTime"`

	// <p>创建时间（Unix时间戳）</p>
	CreateTime *uint64 `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>更新时间（Unix时间戳）</p>
	UpdateTime *uint64 `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`
}

type AppendFieldConfigInfo struct {
	// <p>系统来源字段，系统自动获取对应值。可选值：uin、region、topic_id、logset_id</p>
	SourceFields []*string `json:"SourceFields,omitnil,omitempty" name:"SourceFields"`

	// <p>自定义字段键值对。</p><p>入参限制：最多可以创建5个自定义字段键值对；自定义字段名非空、同一任务内不重复、不得与已选来源字段 Key 重复。</p>
	CustomFields []*CustomField `json:"CustomFields,omitnil,omitempty" name:"CustomFields"`
}

// Predefined struct for user
type ApplyConfigToMachineGroupRequestParams struct {
	// 采集配置ID
	//  - 通过[获取采集规则配置](https://cloud.tencent.com/document/product/614/58616)获取采集配置Id。
	ConfigId *string `json:"ConfigId,omitnil,omitempty" name:"ConfigId"`

	// 机器组ID
	// - 通过[获取机器组列表](https://cloud.tencent.com/document/api/614/56438)获取机器组Id。
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`
}

type ApplyConfigToMachineGroupRequest struct {
	*tchttp.BaseRequest
	
	// 采集配置ID
	//  - 通过[获取采集规则配置](https://cloud.tencent.com/document/product/614/58616)获取采集配置Id。
	ConfigId *string `json:"ConfigId,omitnil,omitempty" name:"ConfigId"`

	// 机器组ID
	// - 通过[获取机器组列表](https://cloud.tencent.com/document/api/614/56438)获取机器组Id。
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`
}

func (r *ApplyConfigToMachineGroupRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ApplyConfigToMachineGroupRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ConfigId")
	delete(f, "GroupId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ApplyConfigToMachineGroupRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ApplyConfigToMachineGroupResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ApplyConfigToMachineGroupResponse struct {
	*tchttp.BaseResponse
	Response *ApplyConfigToMachineGroupResponseParams `json:"Response"`
}

func (r *ApplyConfigToMachineGroupResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ApplyConfigToMachineGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type AppointLabel struct {
	// 指定标签类型。
	// 
	// - 0：所有Pod label，Keys字段无效
	// - 1：指定Pod label，Keys字段不能为空
	// 注意：此字段可能返回 null，表示取不到有效值。
	Type *uint64 `json:"Type,omitnil,omitempty" name:"Type"`

	// 元数据Pod标签的键。有效标签键有两个部分：可选前缀和名称，以斜杠 (/) 分隔。名称部分是必需的，并且必须不超过 63 个字符，以字母数字字符 ([a-z0-9A-Z]) 开头和结尾，中间有破折号(-)、下划线(_)、点(.) 和字母数字。前缀是可选的。如果指定，前缀必须是 DNS 子域：一系列以点 (.) 分隔的 DNS 标签，总长度不超过 253 个字符，后跟斜杠 ( /)。
	// 
	// -  prefix 格式  `[a-z0-9]([-a-z0-9]*[a-z0-9])?(\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)*`
	// -  name 格式 `([A-Za-z0-9][-A-Za-z0-9_.]*)?[A-Za-z0-9]`
	// - key不能重复
	// 注意：此字段可能返回 null，表示取不到有效值。
	Keys []*string `json:"Keys,omitnil,omitempty" name:"Keys"`
}

type AuthRoleInfo struct {
	// <p>Auth角色名称</p>
	RoleName *string `json:"RoleName,omitnil,omitempty" name:"RoleName"`

	// <p>Auth角色对应权限SecretId</p>
	SecretId *string `json:"SecretId,omitnil,omitempty" name:"SecretId"`

	// <p>Auth角色对应权限SecretKey</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SecretKey *string `json:"SecretKey,omitnil,omitempty" name:"SecretKey"`

	// <p>角色的资源描述，可在<a href="https://console.cloud.tencent.com/cam/role">访问管理</a>，点击角色名获取。<br>普通角色：<br>qcs::cam::uin/12345678:role/4611686018427397919、qcs::cam::uin/12345678:roleName/testRoleName<br>服务角色：<br>qcs::cam::uin/12345678:role/tencentcloudServiceRole/4611686018427397920、qcs::cam::uin/12345678:role/tencentcloudServiceRoleName/testServiceRoleName</p><p>DataSight将扮演此角色，使用此角色的临时密钥来发起API请求。</p>
	RoleArn *string `json:"RoleArn,omitnil,omitempty" name:"RoleArn"`
}

type BaseMetricCollectConfig struct {
	// 机器组id
	// 注意：此字段可能返回 null，表示取不到有效值。
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// 基础监控采集配置信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	Configs []*MetricCollectConfig `json:"Configs,omitnil,omitempty" name:"Configs"`
}

type CLSDeliverTaskInfo struct {
	// <p>任务id</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>任务名称</p>
	TaskName *string `json:"TaskName,omitnil,omitempty" name:"TaskName"`

	// <p>主账号id</p>
	Uin *uint64 `json:"Uin,omitnil,omitempty" name:"Uin"`

	// <p>源主题信息</p>
	SourceTopicConfig *SourceTopicConfig `json:"SourceTopicConfig,omitnil,omitempty" name:"SourceTopicConfig"`

	// <p>目标主题信息</p>
	TargetTopicConfig *TargetTopicConfig `json:"TargetTopicConfig,omitnil,omitempty" name:"TargetTopicConfig"`

	// <p>投递规则</p>
	DeliverRule *DeliverRule `json:"DeliverRule,omitnil,omitempty" name:"DeliverRule"`

	// <p>合规承诺</p>
	Compliance *uint64 `json:"Compliance,omitnil,omitempty" name:"Compliance"`

	// <p>任务状态。</p><p>枚举值：</p><ul><li>0： 运行中</li><li>1： 已暂停</li><li>2： 已完成</li><li>3： 异常</li></ul>
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>状态 </p><p>枚举值：</p><ul><li>0： 运行</li><li>1： 暂停</li></ul>
	Enable *uint64 `json:"Enable,omitnil,omitempty" name:"Enable"`

	// <p>任务进度百分比</p>
	Progress *uint64 `json:"Progress,omitnil,omitempty" name:"Progress"`

	// <p>是否开启投递服务日志。</p><p>枚举值：</p><ul><li>1： 关闭</li><li>2： 开启</li></ul>
	HasServicesLog *uint64 `json:"HasServicesLog,omitnil,omitempty" name:"HasServicesLog"`

	// <p>创建时间。</p><p>单位：秒级时间戳</p>
	CreateTime *uint64 `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>更新时间</p><p>单位：秒级时间戳</p>
	UpdateTime *uint64 `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// <p>日志附加信息配置</p>
	AppendFieldConfig *AppendFieldConfigInfo `json:"AppendFieldConfig,omitnil,omitempty" name:"AppendFieldConfig"`
}

type CallBackInfo struct {
	// 回调时的Body。
	// 可将各类告警变量放在请求内容中，详见[帮助文档](https://cloud.tencent.com/document/product/614/74718)。
	// 如下示例：
	// 
	// ```
	// {
	// "TopicId": "{{ .QueryLog[0][0].topicId }}",
	// "key": "{{.Alarm}}",
	// "time": "{{ .QueryLog[0][0].time }}",
	// "log": "{{ .QueryLog[0][0].content.__CONTENT__ }}",
	// "namespace": "{{ .QueryLog[0][0].content.__TAG__.namespace }}"
	// }
	// ```
	Body *string `json:"Body,omitnil,omitempty" name:"Body"`

	// 回调时的HTTP请求头部字段。
	// 例如：下面请求头部字段来告知服务器请求主体的内容类型为JSON。
	// ```
	// "Content-Type: application/json"
	// ```
	Headers []*string `json:"Headers,omitnil,omitempty" name:"Headers"`
}

// Predefined struct for user
type CancelRebuildIndexTaskRequestParams struct {
	// <p>日志主题ID</p><p>取值参考：<a href="https://cloud.tencent.com/document/api/614/56454">DescribeTopics</a></p>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>索引重建任务ID</p><p>取值参考：<a href="https://cloud.tencent.com/document/api/614/127535">DescribeRebuildIndexTasks</a></p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`
}

type CancelRebuildIndexTaskRequest struct {
	*tchttp.BaseRequest
	
	// <p>日志主题ID</p><p>取值参考：<a href="https://cloud.tencent.com/document/api/614/56454">DescribeTopics</a></p>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>索引重建任务ID</p><p>取值参考：<a href="https://cloud.tencent.com/document/api/614/127535">DescribeRebuildIndexTasks</a></p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`
}

func (r *CancelRebuildIndexTaskRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CancelRebuildIndexTaskRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TopicId")
	delete(f, "TaskId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CancelRebuildIndexTaskRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CancelRebuildIndexTaskResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CancelRebuildIndexTaskResponse struct {
	*tchttp.BaseResponse
	Response *CancelRebuildIndexTaskResponseParams `json:"Response"`
}

func (r *CancelRebuildIndexTaskResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CancelRebuildIndexTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ChatCompletionsRequestParams struct {
	// <p>功能名称</p><p>枚举值：</p><ul><li>text2sql： 智能生成检索分析语句</li><li>text2insight： 智能分析日志洞察问题根因</li></ul>
	Model *string `json:"Model,omitnil,omitempty" name:"Model"`

	// <p>聊天上下文信息。<br>说明：</p><ol><li>长度最多为 11 (5轮历史会话 + user新提问) ，按对话时间从旧到新在数组中排列。超出此长度会丢弃旧会话数据。</li><li>Message.Role 可选值：user、assistant。<br>user 和 assistant 需交替出现，以 user 提问开始，user 提问结束，Content 不能为空。Role 的顺序示例：[user assistant user assistant user ...]。</li></ol>
	Messages []*Message `json:"Messages,omitnil,omitempty" name:"Messages"`

	// <p>流式调用开关。<br>说明：</p><ol><li>未传值时默认为非流式调用（false）。</li><li>流式调用时以 SSE 协议增量返回结果（返回值取 Choices[n].Delta 中的值，需要拼接增量数据才能获得完整结果）。</li><li>非流式调用时：<br>调用方式与普通 HTTP 请求无异。<br>接口响应耗时较长，如需更低时延建议设置为 true。<br>只返回一次最终结果（返回值取 Choices[n].Message 中的值）。</li></ol><p>注意：</p><ol><li>通过 SDK 调用时，流式和非流式调用需用不同的方式获取返回值，具体参考 SDK 中的注释或示例（在各语言 SDK 代码仓库的 examples/cls/v20201016/ 目录中）。</li><li>可能会出现部分内容已输出，但中间某一段响应中的 FinishReason 值为 sensitive，此时说明安全审核未通过。如果业务场景有实时文字上屏的需求，需要自行撤回已上屏的内容，并建议自定义替换为一条提示语，如 “这个问题我不方便回答，不如我们换个话题试试”，以保障终端体验。</li></ol>
	Stream *bool `json:"Stream,omitnil,omitempty" name:"Stream"`

	// <p>额外元数据信息。例如：[{&quot;Key&quot;:&quot;topic_id&quot;,&quot;Value&quot;:&quot;xxxxxxxx-xxxx&quot;},{&quot;Key&quot;:&quot;topic_region&quot;,&quot;Value&quot;:&quot;ap-guangzhou&quot;}]</p><p>建议按照示例传递元数据信息，否则可能造成结果不准确。例如 text2sql 和 text2insight，不传 topic_id, topic_region，将导致无法根据日志主题索引生成准确的检索语句。</p>
	Metadata []*MetadataItem `json:"Metadata,omitnil,omitempty" name:"Metadata"`
}

type ChatCompletionsRequest struct {
	*tchttp.BaseRequest
	
	// <p>功能名称</p><p>枚举值：</p><ul><li>text2sql： 智能生成检索分析语句</li><li>text2insight： 智能分析日志洞察问题根因</li></ul>
	Model *string `json:"Model,omitnil,omitempty" name:"Model"`

	// <p>聊天上下文信息。<br>说明：</p><ol><li>长度最多为 11 (5轮历史会话 + user新提问) ，按对话时间从旧到新在数组中排列。超出此长度会丢弃旧会话数据。</li><li>Message.Role 可选值：user、assistant。<br>user 和 assistant 需交替出现，以 user 提问开始，user 提问结束，Content 不能为空。Role 的顺序示例：[user assistant user assistant user ...]。</li></ol>
	Messages []*Message `json:"Messages,omitnil,omitempty" name:"Messages"`

	// <p>流式调用开关。<br>说明：</p><ol><li>未传值时默认为非流式调用（false）。</li><li>流式调用时以 SSE 协议增量返回结果（返回值取 Choices[n].Delta 中的值，需要拼接增量数据才能获得完整结果）。</li><li>非流式调用时：<br>调用方式与普通 HTTP 请求无异。<br>接口响应耗时较长，如需更低时延建议设置为 true。<br>只返回一次最终结果（返回值取 Choices[n].Message 中的值）。</li></ol><p>注意：</p><ol><li>通过 SDK 调用时，流式和非流式调用需用不同的方式获取返回值，具体参考 SDK 中的注释或示例（在各语言 SDK 代码仓库的 examples/cls/v20201016/ 目录中）。</li><li>可能会出现部分内容已输出，但中间某一段响应中的 FinishReason 值为 sensitive，此时说明安全审核未通过。如果业务场景有实时文字上屏的需求，需要自行撤回已上屏的内容，并建议自定义替换为一条提示语，如 “这个问题我不方便回答，不如我们换个话题试试”，以保障终端体验。</li></ol>
	Stream *bool `json:"Stream,omitnil,omitempty" name:"Stream"`

	// <p>额外元数据信息。例如：[{&quot;Key&quot;:&quot;topic_id&quot;,&quot;Value&quot;:&quot;xxxxxxxx-xxxx&quot;},{&quot;Key&quot;:&quot;topic_region&quot;,&quot;Value&quot;:&quot;ap-guangzhou&quot;}]</p><p>建议按照示例传递元数据信息，否则可能造成结果不准确。例如 text2sql 和 text2insight，不传 topic_id, topic_region，将导致无法根据日志主题索引生成准确的检索语句。</p>
	Metadata []*MetadataItem `json:"Metadata,omitnil,omitempty" name:"Metadata"`
}

func (r *ChatCompletionsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ChatCompletionsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Model")
	delete(f, "Messages")
	delete(f, "Stream")
	delete(f, "Metadata")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ChatCompletionsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ChatCompletionsResponseParams struct {
	// <p>Unix 时间戳，单位为秒。</p>
	Created *uint64 `json:"Created,omitnil,omitempty" name:"Created"`

	// <p>Token 统计信息。</p>
	Usage *ChatUsage `json:"Usage,omitnil,omitempty" name:"Usage"`

	// <p>本次请求的 Id。</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>回复内容。</p>
	Choices []*Choice `json:"Choices,omitnil,omitempty" name:"Choices"`

	// <p>功能名称</p><p>枚举值：</p><ul><li>text2sql： 智能生成检索分析语句</li><li>text2insight： 智能分析日志洞察问题根因</li></ul>
	Model *string `json:"Model,omitnil,omitempty" name:"Model"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。本接口为流式响应接口，当请求成功时，RequestId 会被放在 HTTP 响应的 Header "X-TC-RequestId" 中。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ChatCompletionsResponse struct {
	tchttp.BaseSSEResponse `json:"-"`
	Response *ChatCompletionsResponseParams `json:"Response"`
}

func (r *ChatCompletionsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ChatCompletionsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ChatUsage struct {
	// 输入token数
	PromptTokens *int64 `json:"PromptTokens,omitnil,omitempty" name:"PromptTokens"`

	// 输出token数
	CompletionTokens *int64 `json:"CompletionTokens,omitnil,omitempty" name:"CompletionTokens"`

	// 总token数
	TotalTokens *int64 `json:"TotalTokens,omitnil,omitempty" name:"TotalTokens"`
}

// Predefined struct for user
type CheckFunctionRequestParams struct {
	// 加工语句。 当FuncType为2时，EtlContent必须使用[log_auto_output](https://cloud.tencent.com/document/product/614/70733#b3c58797-4825-4807-bef4-68106e25024f) 
	// 
	// 其他参考文档：
	// 
	// - [创建加工任务](https://cloud.tencent.com/document/product/614/63940) 
	// -  [函数总览](https://cloud.tencent.com/document/product/614/70395)
	EtlContent *string `json:"EtlContent,omitnil,omitempty" name:"EtlContent"`

	// 加工任务目标topic_id以及别名，当 FuncType 为 1 时，必填。
	// 目标日志主题ID通过[获取日志主题列表](https://cloud.tencent.com/document/product/614/56454)获取日志主题Id。
	DstResources []*DataTransformResouceInfo `json:"DstResources,omitnil,omitempty" name:"DstResources"`

	// 数据加工目标主题的类型. 1 固定主题 2动态创建
	FuncType *int64 `json:"FuncType,omitnil,omitempty" name:"FuncType"`
}

type CheckFunctionRequest struct {
	*tchttp.BaseRequest
	
	// 加工语句。 当FuncType为2时，EtlContent必须使用[log_auto_output](https://cloud.tencent.com/document/product/614/70733#b3c58797-4825-4807-bef4-68106e25024f) 
	// 
	// 其他参考文档：
	// 
	// - [创建加工任务](https://cloud.tencent.com/document/product/614/63940) 
	// -  [函数总览](https://cloud.tencent.com/document/product/614/70395)
	EtlContent *string `json:"EtlContent,omitnil,omitempty" name:"EtlContent"`

	// 加工任务目标topic_id以及别名，当 FuncType 为 1 时，必填。
	// 目标日志主题ID通过[获取日志主题列表](https://cloud.tencent.com/document/product/614/56454)获取日志主题Id。
	DstResources []*DataTransformResouceInfo `json:"DstResources,omitnil,omitempty" name:"DstResources"`

	// 数据加工目标主题的类型. 1 固定主题 2动态创建
	FuncType *int64 `json:"FuncType,omitnil,omitempty" name:"FuncType"`
}

func (r *CheckFunctionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CheckFunctionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "EtlContent")
	delete(f, "DstResources")
	delete(f, "FuncType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CheckFunctionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CheckFunctionResponseParams struct {
	// 失败错误码
	ErrorCode *int64 `json:"ErrorCode,omitnil,omitempty" name:"ErrorCode"`

	// 失败错误信息
	ErrorMsg *string `json:"ErrorMsg,omitnil,omitempty" name:"ErrorMsg"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CheckFunctionResponse struct {
	*tchttp.BaseResponse
	Response *CheckFunctionResponseParams `json:"Response"`
}

func (r *CheckFunctionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CheckFunctionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CheckRechargeKafkaServerRequestParams struct {
	// <p>导入Kafka类型，0: 腾讯云CKafka；1: 用户自建Kafka。</p>
	KafkaType *uint64 `json:"KafkaType,omitnil,omitempty" name:"KafkaType"`

	// <p>腾讯云CKafka实例ID。<br>KafkaType为0时，KafkaInstance必填</p><ul><li>通过 <a href="https://cloud.tencent.com/document/product/597/40835">获取实例列表信息</a> 获取实例id。</li></ul>
	KafkaInstance *string `json:"KafkaInstance,omitnil,omitempty" name:"KafkaInstance"`

	// <p>服务地址。<br>KafkaType为1时，ServerAddr必填</p>
	ServerAddr *string `json:"ServerAddr,omitnil,omitempty" name:"ServerAddr"`

	// <p>ServerAddr是否为加密连接，默认值false。当KafkaType为1用户自建kafka时生效。</p>
	IsEncryptionAddr *bool `json:"IsEncryptionAddr,omitnil,omitempty" name:"IsEncryptionAddr"`

	// <p>加密访问协议。KafkaType参数为1并且IsEncryptionAddr参数为true时必填。</p>
	Protocol *KafkaProtocolInfo `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// <p>网络信息参数</p>
	NetworkInfo *NetworkInfo `json:"NetworkInfo,omitnil,omitempty" name:"NetworkInfo"`

	// <p>用户kafka拓展信息</p>
	UserKafkaMeta *UserKafkaMeta `json:"UserKafkaMeta,omitnil,omitempty" name:"UserKafkaMeta"`
}

type CheckRechargeKafkaServerRequest struct {
	*tchttp.BaseRequest
	
	// <p>导入Kafka类型，0: 腾讯云CKafka；1: 用户自建Kafka。</p>
	KafkaType *uint64 `json:"KafkaType,omitnil,omitempty" name:"KafkaType"`

	// <p>腾讯云CKafka实例ID。<br>KafkaType为0时，KafkaInstance必填</p><ul><li>通过 <a href="https://cloud.tencent.com/document/product/597/40835">获取实例列表信息</a> 获取实例id。</li></ul>
	KafkaInstance *string `json:"KafkaInstance,omitnil,omitempty" name:"KafkaInstance"`

	// <p>服务地址。<br>KafkaType为1时，ServerAddr必填</p>
	ServerAddr *string `json:"ServerAddr,omitnil,omitempty" name:"ServerAddr"`

	// <p>ServerAddr是否为加密连接，默认值false。当KafkaType为1用户自建kafka时生效。</p>
	IsEncryptionAddr *bool `json:"IsEncryptionAddr,omitnil,omitempty" name:"IsEncryptionAddr"`

	// <p>加密访问协议。KafkaType参数为1并且IsEncryptionAddr参数为true时必填。</p>
	Protocol *KafkaProtocolInfo `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// <p>网络信息参数</p>
	NetworkInfo *NetworkInfo `json:"NetworkInfo,omitnil,omitempty" name:"NetworkInfo"`

	// <p>用户kafka拓展信息</p>
	UserKafkaMeta *UserKafkaMeta `json:"UserKafkaMeta,omitnil,omitempty" name:"UserKafkaMeta"`
}

func (r *CheckRechargeKafkaServerRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CheckRechargeKafkaServerRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "KafkaType")
	delete(f, "KafkaInstance")
	delete(f, "ServerAddr")
	delete(f, "IsEncryptionAddr")
	delete(f, "Protocol")
	delete(f, "NetworkInfo")
	delete(f, "UserKafkaMeta")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CheckRechargeKafkaServerRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CheckRechargeKafkaServerResponseParams struct {
	// <p>Kafka集群可访问状态。</p><ul><li>0：可正常访问 </li><li>-1：broker 连接失败</li><li>-2：sasl 鉴权失败</li><li>-3：ckafka 角色未授权</li><li>-4：topic 列表不存在</li><li>-5：topic 内暂无数据</li><li>-6：用户没有 ckafka 权限</li><li>-7：消费组已经存在</li><li>-8：kafka 实例不存在或已销毁</li><li>-9：Broker 列表为空</li><li>-10：Broker 地址格式不正确</li><li>-11：Broker 端口非整型</li></ul>
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CheckRechargeKafkaServerResponse struct {
	*tchttp.BaseResponse
	Response *CheckRechargeKafkaServerResponseParams `json:"Response"`
}

func (r *CheckRechargeKafkaServerResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CheckRechargeKafkaServerResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type Choice struct {
	// <p>结束标志位，可能为 stop、 sensitive或者tool_calls。<br>stop 表示输出正常结束。<br>sensitive 表示安全审核未通过。<br>tool_calls 标识函数调用。</p><p>注意：<br>可能会出现部分内容已输出，但中间某一段响应中的 FinishReason 值为 sensitive，此时说明安全审核未通过。如果业务场景有实时文字上屏的需求，需要自行撤回已上屏的内容，并建议自定义替换为一条提示语，如 “这个问题我不方便回答，不如我们换个话题试试”，以保障终端体验。</p>
	FinishReason *string `json:"FinishReason,omitnil,omitempty" name:"FinishReason"`

	// <p>增量返回值，流式调用时使用该字段。</p>
	Delta *Delta `json:"Delta,omitnil,omitempty" name:"Delta"`

	// <p>返回值，非流式调用时使用该字段。</p>
	Message *Message `json:"Message,omitnil,omitempty" name:"Message"`

	// <p>索引值，流式调用时使用该字段。</p>
	Index *int64 `json:"Index,omitnil,omitempty" name:"Index"`
}

type Ckafka struct {
	// Ckafka 的 InstanceId。
	// - 通过 [获取实例列表信息](https://cloud.tencent.com/document/product/597/40835) 获取实例id。
	// - 通过 [创建实例](https://cloud.tencent.com/document/product/597/53207) 获取实例id。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// Ckafka 的 TopicName。
	// - 通过 [创建 Topic](https://cloud.tencent.com/document/product/597/73566) 获得TopicName。
	// - 通过 [获取主题列表](https://cloud.tencent.com/document/product/597/40847) 获得TopicName。
	TopicName *string `json:"TopicName,omitnil,omitempty" name:"TopicName"`

	// Ckafka 的 Vip。
	// - 通过 [获取实例属性 ](https://cloud.tencent.com/document/product/597/40836) 获取vip信息。
	// - 如果是通过 角色ARN 方式创建投递任务，则Vip字段可为空。
	Vip *string `json:"Vip,omitnil,omitempty" name:"Vip"`

	// Ckafka 的 Vport。
	// - 通过 [获取实例属性 ](https://cloud.tencent.com/document/product/597/40836) 获取vip port信息。
	// - 如果是通过 角色ARN 方式创建投递任务，则Vport字段可为空。
	Vport *string `json:"Vport,omitnil,omitempty" name:"Vport"`

	// Ckafka 的 InstanceName。
	// - 通过 [获取实例列表信息](https://cloud.tencent.com/document/product/597/40835) 获取InstanceName。
	// - 通过 [创建实例](https://cloud.tencent.com/document/product/597/53207) 获取InstanceName。
	// - 如果是通过 角色ARN 方式创建投递任务，则InstanceName字段可为空。
	InstanceName *string `json:"InstanceName,omitnil,omitempty" name:"InstanceName"`

	// Ckafka 的 TopicId。
	// - 通过 [创建 Topic](https://cloud.tencent.com/document/product/597/73566) 获得TopicId。
	// - 通过 [获取主题列表](https://cloud.tencent.com/document/product/597/40847) 获得TopicId。
	// - 如果是通过 角色ARN 方式创建投递任务，则TopicId字段可为空。
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`
}

// Predefined struct for user
type CloseKafkaConsumerRequestParams struct {
	// 日志主题Id。
	// - 通过 [获取日志主题列表](https://cloud.tencent.com/document/product/614/56454) 获取日志主题Id。
	// - 通过 [创建日志主题](https://cloud.tencent.com/document/product/614/56456) 获取日志主题Id。
	FromTopicId *string `json:"FromTopicId,omitnil,omitempty" name:"FromTopicId"`
}

type CloseKafkaConsumerRequest struct {
	*tchttp.BaseRequest
	
	// 日志主题Id。
	// - 通过 [获取日志主题列表](https://cloud.tencent.com/document/product/614/56454) 获取日志主题Id。
	// - 通过 [创建日志主题](https://cloud.tencent.com/document/product/614/56456) 获取日志主题Id。
	FromTopicId *string `json:"FromTopicId,omitnil,omitempty" name:"FromTopicId"`
}

func (r *CloseKafkaConsumerRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CloseKafkaConsumerRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "FromTopicId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CloseKafkaConsumerRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CloseKafkaConsumerResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CloseKafkaConsumerResponse struct {
	*tchttp.BaseResponse
	Response *CloseKafkaConsumerResponseParams `json:"Response"`
}

func (r *CloseKafkaConsumerResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CloseKafkaConsumerResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CloudProductLogTaskInfo struct {
	// <p>日志服务地域</p>
	ClsRegion *string `json:"ClsRegion,omitnil,omitempty" name:"ClsRegion"`

	// <p>实例ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>日志集ID</p>
	LogsetId *string `json:"LogsetId,omitnil,omitempty" name:"LogsetId"`

	// <p>日志主题ID</p>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>日志配置拓展信息， 一般用于存储额外的日志投递配置</p>
	Extend *string `json:"Extend,omitnil,omitempty" name:"Extend"`

	// <p>日志类型，支持枚举：CDS-AUDIT、CDS-RISK、CDB-AUDIT、TDSQL-C-AUDIT、MongoDB-AUDIT、MongoDB-SlowLog、MongoDB-ErrorLog、TDMYSQL-SLOW、DCDB-AUDIT、DCDB-SLOW、DCDB-ERROR、MariaDB-AUDIT、MariaDB-SLOW、MariaDB-ERROR、PostgreSQL-SLOW、PostgreSQL-ERROR、PostgreSQL-AUDIT、BH-FILELOG、BH-COMMANDLOG、APIS-ACCESS</p>
	LogType *string `json:"LogType,omitnil,omitempty" name:"LogType"`

	// <p>任务状态， 0创建中 1创建完成 2 删除中</p>
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>投递任务关联topic的标签信息</p>
	TopicTags []*Tag `json:"TopicTags,omitnil,omitempty" name:"TopicTags"`

	// <p>投递任务关联logset的标签信息</p>
	LogsetTags []*Tag `json:"LogsetTags,omitnil,omitempty" name:"LogsetTags"`

	// <p>应用id</p>
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`
}

type CloudProductTopicConfig struct {
	// <p>加密相关参数。 支持加密地域并且开白用户可以传此参数，其他场景不能传递该参数。</p><p>枚举值：</p><ul><li>0： 不加密</li><li>1： kms-cls 云产品密钥加密</li></ul><p>默认值：0</p>
	Encryption *uint64 `json:"Encryption,omitnil,omitempty" name:"Encryption"`

	// <p>主题分区个数。默认创建1个，最大支持创建10个分区。</p>
	PartitionCount *int64 `json:"PartitionCount,omitnil,omitempty" name:"PartitionCount"`

	// <p>是否开启自动分裂，默认值为true</p>
	AutoSplit *bool `json:"AutoSplit,omitnil,omitempty" name:"AutoSplit"`

	// <p>开启自动分裂后，每个主题能够允许的最大分区数</p><p>默认值：50</p>
	MaxSplitPartitions *int64 `json:"MaxSplitPartitions,omitnil,omitempty" name:"MaxSplitPartitions"`

	// <p>日志主题的存储类型，可选值 hot（标准存储），cold（低频存储）。指标主题不支持该配置。</p><p>默认值：hot</p>
	StorageType *string `json:"StorageType,omitnil,omitempty" name:"StorageType"`

	// <p>存储时间，单位天。</p><ul><li>日志主题：日志接入标准存储时，支持1至3600天，值为3640时代表永久保存。</li><li>日志主题：日志接入低频存储时，支持7至3600天，值为3640时代表永久保存。</li><li>指标主题：支持1至3600天，值为3640时代表永久保存。</li></ul>
	Period *int64 `json:"Period,omitnil,omitempty" name:"Period"`

	// <p>0：日志主题关闭日志沉降。<br>非0：日志主题开启日志沉降后标准存储的天数，HotPeriod需要大于等于7，且小于Period。<br>仅在StorageType为 hot 时生效，指标主题不支持该配置。</p>
	HotPeriod *uint64 `json:"HotPeriod,omitnil,omitempty" name:"HotPeriod"`

	// <p>计费模式</p><p>枚举值：</p><ul><li>0： 按使用功能计费</li><li>1： 按原始日志量计费（目前仅面向少部分客户支持）</li></ul>
	BillingMode *uint64 `json:"BillingMode,omitnil,omitempty" name:"BillingMode"`

	// <p>主题描述</p>
	Describes *string `json:"Describes,omitnil,omitempty" name:"Describes"`

	// <p>开启记录公网来源ip和服务端接收时间</p>
	IsSourceFrom *bool `json:"IsSourceFrom,omitnil,omitempty" name:"IsSourceFrom"`

	// <p>免鉴权开关。 false：关闭； true：开启。默认为false。 开启后将支持指定操作匿名访问该日志主题。</p>
	IsWebTracking *bool `json:"IsWebTracking,omitnil,omitempty" name:"IsWebTracking"`

	// <p>用户自定义 KMS 密钥信息；为空则使用默认密钥（别名 KMS-CLS）<br>当参数 Encryption为 1 时有效。</p>
	CustomKmsInfo *CustomKmsInfo `json:"CustomKmsInfo,omitnil,omitempty" name:"CustomKmsInfo"`

	// <p>主题自定义ID，格式为：用户自定义部分-用户APPID。未填写该参数时将自动生成ID。</p><ul><li>用户自定义部分仅支持小写字母、数字和-，且不能以-开头和结尾，长度为3至40字符</li><li>尾部需要使用-拼接用户APPID，APPID可在https://console.cloud.tencent.com/developer页面查询。</li><li>如果指定该字段，需保证全地域唯一</li></ul>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>主题扩展信息</p>
	Extends *TopicExtendInfo `json:"Extends,omitnil,omitempty" name:"Extends"`
}

type CollectConfig struct {
	// 采集项名称，不能为空。
	// - Type=0：Pod 元数据名称，如 container_id、container_name、image_name、namespace、pod_uid、pod_name、pod_ip、cluster_id。
	// - Type=1：Pod Label Key。
	// - Type=2：节点元数据名称，仅支持 node_zone（可用区）、node_region（地域）、node_instance_type（实例机型）。
	// - Type=3：Node Label Key，例如 topology.kubernetes.io/zone。格式为 name 或 prefix/name；可选的 DNS 子域名前缀最长 253 个字符，名称为 1～63 个字符。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`
}

type CollectInfo struct {
	// 采集类型，必填。同一采集配置中每种类型最多出现一次。0：Pod 元数据；1：Pod Label；2：节点元数据；3：指定 Node Label。2 和 3 仅适用于容器标准输出（container_stdout）和容器文件（container_file）采集，不支持主机文件（host_file）采集。
	Type *uint64 `json:"Type,omitnil,omitempty" name:"Type"`

	// 该类型要采集的配置项，同一类型中的 Name 不可重复。
	// - Type=0：指定 Pod 元数据，列表不能为空。
	// - Type=1：空列表表示选择所有 Pod Label；按名称指定时最多 10 个。
	// - Type=2：选择 1～3 项节点元数据。
	// - Type=3：指定 1～30 个 Node Label Key，不支持以空列表表示选择全部。
	CollectConfigs []*CollectConfig `json:"CollectConfigs,omitnil,omitempty" name:"CollectConfigs"`
}

type Column struct {
	// 列的名字
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 列的属性
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`
}

// Predefined struct for user
type CommitConsumerOffsetsRequestParams struct {
	// 消费组标识
	ConsumerGroup *string `json:"ConsumerGroup,omitnil,omitempty" name:"ConsumerGroup"`

	// 消费机器名称
	Consumer *string `json:"Consumer,omitnil,omitempty" name:"Consumer"`

	// 日志集id
	LogsetId *string `json:"LogsetId,omitnil,omitempty" name:"LogsetId"`

	// topic分区点位信息
	TopicPartitionOffsetsInfo []*TopicPartitionOffsetInfo `json:"TopicPartitionOffsetsInfo,omitnil,omitempty" name:"TopicPartitionOffsetsInfo"`
}

type CommitConsumerOffsetsRequest struct {
	*tchttp.BaseRequest
	
	// 消费组标识
	ConsumerGroup *string `json:"ConsumerGroup,omitnil,omitempty" name:"ConsumerGroup"`

	// 消费机器名称
	Consumer *string `json:"Consumer,omitnil,omitempty" name:"Consumer"`

	// 日志集id
	LogsetId *string `json:"LogsetId,omitnil,omitempty" name:"LogsetId"`

	// topic分区点位信息
	TopicPartitionOffsetsInfo []*TopicPartitionOffsetInfo `json:"TopicPartitionOffsetsInfo,omitnil,omitempty" name:"TopicPartitionOffsetsInfo"`
}

func (r *CommitConsumerOffsetsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CommitConsumerOffsetsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ConsumerGroup")
	delete(f, "Consumer")
	delete(f, "LogsetId")
	delete(f, "TopicPartitionOffsetsInfo")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CommitConsumerOffsetsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CommitConsumerOffsetsResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CommitConsumerOffsetsResponse struct {
	*tchttp.BaseResponse
	Response *CommitConsumerOffsetsResponseParams `json:"Response"`
}

func (r *CommitConsumerOffsetsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CommitConsumerOffsetsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CompressInfo struct {
	// 压缩格式，支持gzip、lzop、snappy和none不压缩
	Format *string `json:"Format,omitnil,omitempty" name:"Format"`
}

type ConditionInfo struct {
	// 条件属性，目前只支持VpcID
	Attributes *string `json:"Attributes,omitnil,omitempty" name:"Attributes"`

	// 条件规则，1:等于，2:不等于
	Rule *uint64 `json:"Rule,omitnil,omitempty" name:"Rule"`

	// 对应条件属性的值
	ConditionValue *string `json:"ConditionValue,omitnil,omitempty" name:"ConditionValue"`
}

type ConfigExtraInfo struct {
	// 采集规则扩展配置ID
	ConfigExtraId *string `json:"ConfigExtraId,omitnil,omitempty" name:"ConfigExtraId"`

	// 采集规则名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 日志主题ID
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 自建k8s集群日志采集类型，支持
	// - container_stdout 标准输出
	// - container_file 标准文件
	// - host_file 节点文件
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 节点文件配置信息
	HostFile *HostFileInfo `json:"HostFile,omitnil,omitempty" name:"HostFile"`

	// 容器文件路径信息
	ContainerFile *ContainerFileInfo `json:"ContainerFile,omitnil,omitempty" name:"ContainerFile"`

	// 容器标准输出信息
	ContainerStdout *ContainerStdoutInfo `json:"ContainerStdout,omitnil,omitempty" name:"ContainerStdout"`

	// 日志格式化方式
	LogFormat *string `json:"LogFormat,omitnil,omitempty" name:"LogFormat"`

	// 采集的日志类型，json_log代表json格式日志，delimiter_log代表分隔符格式日志，minimalist_log代表极简日志，multiline_log代表多行日志，fullregex_log代表完整正则，默认为minimalist_log
	LogType *string `json:"LogType,omitnil,omitempty" name:"LogType"`

	// 提取规则，如果设置了ExtractRule，则必须设置LogType
	ExtractRule *ExtractRuleInfo `json:"ExtractRule,omitnil,omitempty" name:"ExtractRule"`

	// 采集黑名单路径列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	ExcludePaths []*ExcludePathInfo `json:"ExcludePaths,omitnil,omitempty" name:"ExcludePaths"`

	// 更新时间
	// - 时间格式：yyyy-MM-dd HH:mm:ss
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// 创建时间
	// - 时间格式：yyyy-MM-dd HH:mm:ss
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 用户自定义解析字符串
	UserDefineRule *string `json:"UserDefineRule,omitnil,omitempty" name:"UserDefineRule"`

	// 机器组ID
	// - 通过[获取机器组列表](https://cloud.tencent.com/document/api/614/56438)获取机器组Id。
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// 自建采集配置标
	ConfigFlag *string `json:"ConfigFlag,omitnil,omitempty" name:"ConfigFlag"`

	// 日志集ID
	// - 通过[获取日志集列表](https://cloud.tencent.com/document/api/614/58624)获取日志集Id。
	LogsetId *string `json:"LogsetId,omitnil,omitempty" name:"LogsetId"`

	// 日志集name
	LogsetName *string `json:"LogsetName,omitnil,omitempty" name:"LogsetName"`

	// 日志主题name
	TopicName *string `json:"TopicName,omitnil,omitempty" name:"TopicName"`

	// 采集相关配置信息。详情见 CollectInfo复杂类型配置。
	CollectInfos []*CollectInfo `json:"CollectInfos,omitnil,omitempty" name:"CollectInfos"`

	// 高级采集配置。 Json字符串， Key/Value定义为如下：
	// - ClsAgentFileTimeout(超时属性), 取值范围: 大于等于0的整数， 0为不超时
	// - ClsAgentMaxDepth(最大目录深度)，取值范围: 大于等于0的整数
	// - ClsAgentParseFailMerge(合并解析失败日志)，取值范围: true或false
	// 样例：{"ClsAgentFileTimeout":0,"ClsAgentMaxDepth":10,"ClsAgentParseFailMerge":true}
	AdvancedConfig *string `json:"AdvancedConfig,omitnil,omitempty" name:"AdvancedConfig"`
}

type ConfigInfo struct {
	// 采集规则配置ID
	ConfigId *string `json:"ConfigId,omitnil,omitempty" name:"ConfigId"`

	// 采集规则配置名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 日志格式化方式
	LogFormat *string `json:"LogFormat,omitnil,omitempty" name:"LogFormat"`

	// 日志采集路径
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`

	// 采集的日志类型。
	// - json_log代表：JSON-文件日志（详见[使用 JSON 提取模式采集日志](https://cloud.tencent.com/document/product/614/17419)）；
	// - delimiter_log代表：分隔符-文件日志（详见[使用分隔符提取模式采集日志](https://cloud.tencent.com/document/product/614/17420)）；
	// - minimalist_log代表：单行全文-文件日志（详见[使用单行全文提取模式采集日志](https://cloud.tencent.com/document/product/614/17421)）；
	// - fullregex_log代表：单行完全正则-文件日志（详见[使用单行-完全正则提取模式采集日志](https://cloud.tencent.com/document/product/614/52365)）；
	// - multiline_log代表：多行全文-文件日志（详见[使用多行全文提取模式采集日志](https://cloud.tencent.com/document/product/614/17422)）；
	// - multiline_fullregex_log代表：多行完全正则-文件日志（详见[使用多行-完全正则提取模式采集日志](https://cloud.tencent.com/document/product/614/52366)）；
	// - user_define_log代表：组合解析（适用于多格式嵌套的日志，详见[使用组合解析提取模式采集日志](https://cloud.tencent.com/document/product/614/61310)）；
	// - service_syslog代表：syslog 采集（详见[采集 Syslog](https://cloud.tencent.com/document/product/614/81454)）；
	// - windows_event_log代表：Windows事件日志（详见[采集 Windows 事件日志](https://cloud.tencent.com/document/product/614/96678)）。
	LogType *string `json:"LogType,omitnil,omitempty" name:"LogType"`

	// 提取规则，如果设置了ExtractRule，则必须设置LogType
	ExtractRule *ExtractRuleInfo `json:"ExtractRule,omitnil,omitempty" name:"ExtractRule"`

	// 采集黑名单路径列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	ExcludePaths []*ExcludePathInfo `json:"ExcludePaths,omitnil,omitempty" name:"ExcludePaths"`

	// 采集配置所属日志主题ID即TopicId
	Output *string `json:"Output,omitnil,omitempty" name:"Output"`

	// 更新时间
	// - 时间格式：yyyy-MM-dd HH:mm:ss
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// 创建时间
	// - 时间格式：yyyy-MM-dd HH:mm:ss
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 用户自定义解析字符串，详见[使用组合解析提取模式采集日志](https://cloud.tencent.com/document/product/614/61310)。
	UserDefineRule *string `json:"UserDefineRule,omitnil,omitempty" name:"UserDefineRule"`

	// 高级采集配置。 Json字符串， Key/Value定义为如下：
	// - ClsAgentFileTimeout(超时属性), 取值范围: 大于等于0的整数， 0为不超时
	// - ClsAgentMaxDepth(最大目录深度)，取值范围: 大于等于0的整数
	// - ClsAgentParseFailMerge(合并解析失败日志)，取值范围: true或false
	// 样例：
	// `{\"ClsAgentFileTimeout\":0,\"ClsAgentMaxDepth\":10,\"ClsAgentParseFailMerge\":true}`
	// 
	// 控制台默认占位值：`{\"ClsAgentDefault\":0}`
	AdvancedConfig *string `json:"AdvancedConfig,omitnil,omitempty" name:"AdvancedConfig"`

	// 日志输入类型（<span style="color:red; font-weight:bold">注：windows场景必填且仅支持file和windows_event类型</span>）
	// - file: 文件类型采集
	// - windows_event：windows事件采集
	// - syslog：系统日志采集
	InputType *string `json:"InputType,omitnil,omitempty" name:"InputType"`
}

type Console struct {
	// <p>DataSight控制台Id</p>
	ConsoleId *string `json:"ConsoleId,omitnil,omitempty" name:"ConsoleId"`

	// <p>访问方式：public-公网，internal-内网</p>
	AccessMode []*string `json:"AccessMode,omitnil,omitempty" name:"AccessMode"`

	// <p>登录方式：0-账号密码鉴权，1-匿名登录，2-第三方认证登录</p>
	LoginMode *uint64 `json:"LoginMode,omitnil,omitempty" name:"LoginMode"`

	// <p>自定义域名前缀</p>
	DomainPrefix *string `json:"DomainPrefix,omitnil,omitempty" name:"DomainPrefix"`

	// <p>用户账号信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Accounts []*ConsoleAccount `json:"Accounts,omitnil,omitempty" name:"Accounts"`

	// <p>内网类型，默认为0</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IntranetType *uint64 `json:"IntranetType,omitnil,omitempty" name:"IntranetType"`

	// <p>内网地域</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IntranetRegion *string `json:"IntranetRegion,omitnil,omitempty" name:"IntranetRegion"`

	// <p>内网私有网络VpcId</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// <p>内网子网SubnetId</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`

	// <p>匿名登录账号信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AnonymousLogin *AnonymousLoginInfo `json:"AnonymousLogin,omitnil,omitempty" name:"AnonymousLogin"`

	// <p>auth用户角色信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AuthRoles []*AuthRoleInfo `json:"AuthRoles,omitnil,omitempty" name:"AuthRoles"`

	// <p>绑定的标签信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>自定义隐藏参数</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	HideParams []*string `json:"HideParams,omitnil,omitempty" name:"HideParams"`

	// <p>访问控制规则</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AccessControlRules []*AccessControlRule `json:"AccessControlRules,omitnil,omitempty" name:"AccessControlRules"`

	// <p>备注</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Remarks *string `json:"Remarks,omitnil,omitempty" name:"Remarks"`

	// <p>自定义显示菜单</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Menus []*string `json:"Menus,omitnil,omitempty" name:"Menus"`

	// <p>公网访问域名</p>
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// <p>内网访问域名</p>
	IntranetDomain *string `json:"IntranetDomain,omitnil,omitempty" name:"IntranetDomain"`
}

type ConsoleAccount struct {
	// <p>用户名</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	UserName *string `json:"UserName,omitnil,omitempty" name:"UserName"`

	// <p>用户密码</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Password *string `json:"Password,omitnil,omitempty" name:"Password"`

	// <p>腾讯云账号SecretId</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SecretId *string `json:"SecretId,omitnil,omitempty" name:"SecretId"`

	// <p>腾讯云账号SecretKey</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SecretKey *string `json:"SecretKey,omitnil,omitempty" name:"SecretKey"`

	// <p>电子邮箱，用于发送验证码</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Email *string `json:"Email,omitnil,omitempty" name:"Email"`

	// <p>角色的资源描述，可在<a href="https://console.cloud.tencent.com/cam/role">访问管理</a>，点击角色名获取。<br>普通角色：<br>qcs::cam::uin/12345678:role/4611686018427397919、qcs::cam::uin/12345678:roleName/testRoleName<br>服务角色：<br>qcs::cam::uin/12345678:role/tencentcloudServiceRole/4611686018427397920、qcs::cam::uin/12345678:role/tencentcloudServiceRoleName/testServiceRoleName</p><p>DataSight将扮演此角色，使用此角色的临时密钥来发起API请求。</p>
	RoleArn *string `json:"RoleArn,omitnil,omitempty" name:"RoleArn"`
}

type ConsoleSharingConfig struct {
	// 分享链接名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 仪表盘: 1; 检索页:2
	Type *uint64 `json:"Type,omitnil,omitempty" name:"Type"`

	// 分享链接有效期，单位：毫秒，最长支持30天
	DurationMilliseconds *uint64 `json:"DurationMilliseconds,omitnil,omitempty" name:"DurationMilliseconds"`

	// 允许访问的资源列表，目前仅支持一个Resource
	Resources []*string `json:"Resources,omitnil,omitempty" name:"Resources"`

	// 分享链接域名，可选范围
	// - 公网匿名分享：填写clsshare.com
	// - datasight内网匿名分享(若开启)：datasight内网域名
	// 注意：此字段可能返回 null，表示取不到有效值。
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 分享链接加密访问验证码。支持0-9和a-z(不区分大小写)在内的6个字符，可为空，代表免验证码访问
	// 注意：此字段可能返回 null，表示取不到有效值。
	VerifyCode *string `json:"VerifyCode,omitnil,omitempty" name:"VerifyCode"`

	// 默认查询范围的开始时间点，支持绝对时间(13位Unix时间戳)或相对时间表达式
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 默认查询范围的结束时间点，支持绝对时间(13位Unix时间戳)或相对时间表达式。注意，结束时间点要大于开始时间点
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 仅当StartTime/EndTime为相对时间时使用，基于NowTime计算绝对时间，默认为创建时间
	// 注意：此字段可能返回 null，表示取不到有效值。
	NowTime *uint64 `json:"NowTime,omitnil,omitempty" name:"NowTime"`

	// 默认的检索分析语句，仅当Type为2时使用
	// 注意：此字段可能返回 null，表示取不到有效值。
	Params []*ConsoleSharingParam `json:"Params,omitnil,omitempty" name:"Params"`

	// 是否允许访问者自行修改检索分析时间范围。默认不锁定（false）
	IsLockTimeRange *bool `json:"IsLockTimeRange,omitnil,omitempty" name:"IsLockTimeRange"`

	// 是否允许访问者自行修改日志检索语句。在检索页分享中表示检索语句锁定状态；在仪表盘中表示过滤变量锁定状态。默认不锁定（false）
	IsLockQuery *bool `json:"IsLockQuery,omitnil,omitempty" name:"IsLockQuery"`

	// 检索页分享是否允许访问者下载日志，默认不允许（false）
	// 注意：此字段可能返回 null，表示取不到有效值。
	IsSupportLogExport *bool `json:"IsSupportLogExport,omitnil,omitempty" name:"IsSupportLogExport"`
}

type ConsoleSharingInfo struct {
	// 分享ID
	SharingId *string `json:"SharingId,omitnil,omitempty" name:"SharingId"`

	// 分享链接
	// 注意：此字段可能返回 null，表示取不到有效值。
	SharingUrl *string `json:"SharingUrl,omitnil,omitempty" name:"SharingUrl"`

	// 匿名分享配置信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	SharingConfig *ConsoleSharingConfig `json:"SharingConfig,omitnil,omitempty" name:"SharingConfig"`

	// 过期时间
	// 注意：此字段可能返回 null，表示取不到有效值。
	ExpiredTime *uint64 `json:"ExpiredTime,omitnil,omitempty" name:"ExpiredTime"`

	// 创建时间
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreateTime *uint64 `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 修改时间
	// 注意：此字段可能返回 null，表示取不到有效值。
	UpdateTime *uint64 `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// 分享链接状态
	// 1: 正常 
	// -1: 因内容安全审查异常导致被封禁(存在于使用公网域名分享时)
	// 注意：此字段可能返回 null，表示取不到有效值。
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 10001-广告 20001-政治 20002-色情 20004-社会事件 20011-暴力 20012-低俗 20006-违法犯罪 20007-谩骂 20008-欺诈 20013-版权 20104-谣言 21000-其他, 10086-聚合, 24001-暴恐（天御独有恶意类型），20472-违法，
	// 24005-社会
	// 注意：此字段可能返回 null，表示取不到有效值。
	ContentSafetyCode *uint64 `json:"ContentSafetyCode,omitnil,omitempty" name:"ContentSafetyCode"`
}

type ConsoleSharingParam struct {
	// 名称
	// 注意：此字段可能返回 null，表示取不到有效值。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 值
	// 注意：此字段可能返回 null，表示取不到有效值。
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

type ConsumerContent struct {
	// <p>是否投递 TAG 信息。<br>当EnableTag为true时，表示投递TAG元信息。</p>
	EnableTag *bool `json:"EnableTag,omitnil,omitempty" name:"EnableTag"`

	// <p>需要投递的元数据列表，目前仅支持：__SOURCE__，__FILENAME__，__TIMESTAMP__，__HOSTNAME__和__PKGID__</p>
	MetaFields []*string `json:"MetaFields,omitnil,omitempty" name:"MetaFields"`

	// <p>当EnableTag为true时，必须填写TagJsonNotTiled字段。<br>TagJsonNotTiled用于标识tag信息是否json平铺。</p><p>TagJsonNotTiled为true时不平铺，示例：<br>TAG信息：<code>{&quot;__TAG__&quot;:{&quot;fieldA&quot;:200,&quot;fieldB&quot;:&quot;text&quot;}}</code><br>不平铺：<code>{&quot;__TAG__&quot;:{&quot;fieldA&quot;:200,&quot;fieldB&quot;:&quot;text&quot;}}</code></p><p>TagJsonNotTiled为false时平铺，示例：<br>TAG信息：<code>{&quot;__TAG__&quot;:{&quot;fieldA&quot;:200,&quot;fieldB&quot;:&quot;text&quot;}}</code><br>平铺：<code>{&quot;__TAG__.fieldA&quot;:200,&quot;__TAG__.fieldB&quot;:&quot;text&quot;}</code></p>
	TagJsonNotTiled *bool `json:"TagJsonNotTiled,omitnil,omitempty" name:"TagJsonNotTiled"`

	// <p>投递时间戳精度，可选项 [1：秒；2：毫秒] ，默认是1。</p>
	TimestampAccuracy *int64 `json:"TimestampAccuracy,omitnil,omitempty" name:"TimestampAccuracy"`

	// <p>投递Json格式。</p><p>枚举值：</p><ul><li>0： 转义。示例：<br>日志原文：<code>{&quot;a&quot;:&quot;aa&quot;, &quot;b&quot;:{&quot;b1&quot;:&quot;b1b1&quot;, &quot;c1&quot;:&quot;c1c1&quot;}}</code><br>投递到Ckafka：<code>{&quot;a&quot;:&quot;aa&quot;,&quot;b&quot;:&quot;{\&quot;b1\&quot;:\&quot;b1b1\&quot;, \&quot;c1\&quot;:\&quot;c1c1\&quot;}&quot;}</code></li><li>1： 和原始日志一致，不转义。示例：<br>日志原文：<code>{&quot;a&quot;:&quot;aa&quot;, &quot;b&quot;:{&quot;b1&quot;:&quot;b1b1&quot;, &quot;c1&quot;:&quot;c1c1&quot;}}</code><br>投递到Ckafka：<code>{&quot;a&quot;:&quot;aa&quot;, &quot;b&quot;:{&quot;b1&quot;:&quot;b1b1&quot;, &quot;c1&quot;:&quot;c1c1&quot;}}</code></li></ul>
	JsonType *int64 `json:"JsonType,omitnil,omitempty" name:"JsonType"`

	// <p>数值类型自动转换开关</p><p>枚举值：</p><ul><li>true： JSON 结构中第一层级的 value 中的数字字符串（如 &quot;123&quot; ）会被自动转换为数值类型（int / float）。</li><li>false： JSON 结构中第一层级的 value 中的数字字符串（如 &quot;123&quot; ）为字符串。</li></ul><p>默认值：false</p>
	AutoConvertNumber *bool `json:"AutoConvertNumber,omitnil,omitempty" name:"AutoConvertNumber"`
}

type ConsumerGroup struct {
	// 消费组名称
	Group *string `json:"Group,omitnil,omitempty" name:"Group"`

	// 状态。
	// 
	// - Empty：组内没有成员，但存在已提交的偏移量。所有消费者都离开但保留了偏移量
	// - Dead：组内没有成员，且没有已提交的偏移量。组被删除或长时间无活动
	// - Stable：组内成员正常消费，分区分配平衡。正常运行状态
	// - PreparingRebalance：组正在准备重新平衡。有新成员加入或现有成员离开
	// - CompletingRebalance：组正在准备重新平衡。有新成员加入或现有成员离开
	State *string `json:"State,omitnil,omitempty" name:"State"`

	// 分区分配策略均衡算法名称。
	// 
	// - 常见均衡算法如下：
	//     - range:按分区范围分配
	//     - roundrobin:轮询式分配
	//     - sticky:粘性分配（避免不必要的重平衡）
	ProtocolName *string `json:"ProtocolName,omitnil,omitempty" name:"ProtocolName"`
}

type ConsumerGroupInfo struct {
	// 消费组标识
	ConsumerGroup *string `json:"ConsumerGroup,omitnil,omitempty" name:"ConsumerGroup"`

	// 消费者心跳超时时间（秒）
	Timeout *uint64 `json:"Timeout,omitnil,omitempty" name:"Timeout"`

	// topic列表
	Topics []*string `json:"Topics,omitnil,omitempty" name:"Topics"`
}

type ConsumerInfo struct {
	// <p>投递规则ID</p>
	ConsumerId *string `json:"ConsumerId,omitnil,omitempty" name:"ConsumerId"`

	// <p>日志主题ID</p>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>投递任务是否生效</p>
	Effective *bool `json:"Effective,omitnil,omitempty" name:"Effective"`

	// <p>CKafka的描述</p>
	Ckafka *Ckafka `json:"Ckafka,omitnil,omitempty" name:"Ckafka"`

	// <p>是否投递日志的元数据信息</p>
	NeedContent *bool `json:"NeedContent,omitnil,omitempty" name:"NeedContent"`

	// <p>如果需要投递元数据信息，元数据信息的描述</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Content *ConsumerContent `json:"Content,omitnil,omitempty" name:"Content"`

	// <p>压缩方式[0:NONE；2:SNAPPY；3:LZ4]</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Compression *int64 `json:"Compression,omitnil,omitempty" name:"Compression"`

	// <p>投递任务创建毫秒时间戳</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreateTime *uint64 `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>角色访问描述名 <a href="https://cloud.tencent.com/document/product/598/19381">创建角色</a></p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RoleArn *string `json:"RoleArn,omitnil,omitempty" name:"RoleArn"`

	// <p>外部ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ExternalId *string `json:"ExternalId,omitnil,omitempty" name:"ExternalId"`

	// <p>任务运行状态。支持<code>0</code>,<code>1</code>,<code>2</code> - <code>0</code>: 停止 - <code>1</code>: 运行中 - <code>2</code>: 异常</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TaskStatus *uint64 `json:"TaskStatus,omitnil,omitempty" name:"TaskStatus"`

	// <p>高级配置</p>
	AdvancedConfig *AdvancedConsumerConfiguration `json:"AdvancedConfig,omitnil,omitempty" name:"AdvancedConfig"`

	// <p>日志预过滤-数据写入 ckafka 的原始数据进行预过滤处理</p>
	DSLFilter *string `json:"DSLFilter,omitnil,omitempty" name:"DSLFilter"`
}

type ContainerFileInfo struct {
	// namespace可以多个，用分隔号分割,例如A,B
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// 容器名称
	Container *string `json:"Container,omitnil,omitempty" name:"Container"`

	// 日志文件夹
	LogPath *string `json:"LogPath,omitnil,omitempty" name:"LogPath"`

	// 日志名称
	FilePattern *string `json:"FilePattern,omitnil,omitempty" name:"FilePattern"`

	// 日志文件信息
	FilePaths []*FilePathInfo `json:"FilePaths,omitnil,omitempty" name:"FilePaths"`

	// pod标签信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	IncludeLabels []*string `json:"IncludeLabels,omitnil,omitempty" name:"IncludeLabels"`

	// 工作负载信息
	WorkLoad *ContainerWorkLoadInfo `json:"WorkLoad,omitnil,omitempty" name:"WorkLoad"`

	// 需要排除的namespace可以多个，用分隔号分割,例如A,B
	ExcludeNamespace *string `json:"ExcludeNamespace,omitnil,omitempty" name:"ExcludeNamespace"`

	// 需要排除的pod标签信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	ExcludeLabels []*string `json:"ExcludeLabels,omitnil,omitempty" name:"ExcludeLabels"`

	// metadata信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	CustomLabels []*string `json:"CustomLabels,omitnil,omitempty" name:"CustomLabels"`
}

type ContainerStdoutInfo struct {
	// 是否所有容器
	AllContainers *bool `json:"AllContainers,omitnil,omitempty" name:"AllContainers"`

	// 选择采集的容器标准流，仅在采集配置 Type 为 container_stdout 时可设置。all：同时采集标准输出和标准错误；stdout：仅采集标准输出；stderr：仅采集标准错误。未配置时按 all 采集，查询时不返回此字段。
	ContainerSource *string `json:"ContainerSource,omitnil,omitempty" name:"ContainerSource"`

	// container为空表所有的，不为空采集指定的容器
	Container *string `json:"Container,omitnil,omitempty" name:"Container"`

	// namespace可以多个，用分隔号分割,例如A,B；为空或者没有这个字段，表示所有namespace
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// pod标签信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	IncludeLabels []*string `json:"IncludeLabels,omitnil,omitempty" name:"IncludeLabels"`

	// 工作负载信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	WorkLoads []*ContainerWorkLoadInfo `json:"WorkLoads,omitnil,omitempty" name:"WorkLoads"`

	// 需要排除的namespace可以多个，用分隔号分割,例如A,B
	ExcludeNamespace *string `json:"ExcludeNamespace,omitnil,omitempty" name:"ExcludeNamespace"`

	// 需要排除的pod标签信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	ExcludeLabels []*string `json:"ExcludeLabels,omitnil,omitempty" name:"ExcludeLabels"`

	// metadata信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	CustomLabels []*string `json:"CustomLabels,omitnil,omitempty" name:"CustomLabels"`
}

type ContainerWorkLoadInfo struct {
	// 工作负载的类型，支持的取值如下：
	// - deployment：无状态应用部署控制器。可管理无状态应用的多副本 Pod；支持滚动更新和回滚，实现无缝发布；通过 ReplicaSet 确保指定数量的 Pod 副本持续运行。适合 Web 服务、API 服务、微服务等不需要持久化存储或唯一标识的应用。
	// 
	// - statefulset：用于管理有状态应用的控制器。可以为每个 Pod 提供稳定的、唯一的标识（有序的主机名和网络标识）；能提供稳定的持久化存储（PVC 随 Pod 的迁移而保留）；Pod 的创建、扩展、删除和更新都遵循确定的顺序。适合数据库（MySQL、MongoDB）、消息队列（Kafka、RabbitMQ）、集群应用等需要稳定网络标识和持久化存储的应用。
	// 
	// - daemonset：确保所有（或特定）节点上都运行一个 Pod 副本的控制器。会在每个符合条件的 Node 上自动部署并运行一个 Pod；当新节点加入集群时，会自动在新节点上创建 Pod；适合运行节点级别的后台任务或服务，例如日志收集（Fluentd、Filebeat）、节点监控（Node Exporter）、网络插件（Calico、Weave Net）等场景。
	// 
	// - job：用于运行一次性任务的控制器。可创建一个或多个 Pod 来执行任务，直到成功完成；当任务完成后，Pod 不会重启（除非配置了重启策略）；可以指定任务的并行度和重试次数。适合数据处理、批量任务、数据库迁移、离线计算等一次性执行完成后就退出的任务。
	// 
	// - cronjob：基于时间调度的 Job 控制器。类似于 Linux 的 cron，按照预定的时间表周期性地创建并运行 Job。每个调度周期都会创建一个新的 Job 来执行任务。适合定期备份、发送报告、数据清理、定时同步等需要周期性执行的任务。
	Kind *string `json:"Kind,omitnil,omitempty" name:"Kind"`

	// 工作负载的名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 容器名
	Container *string `json:"Container,omitnil,omitempty" name:"Container"`

	// 命名空间
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`
}

type ContentInfo struct {
	// 内容格式，支持json，csv，parquet
	Format *string `json:"Format,omitnil,omitempty" name:"Format"`

	// csv格式内容描述
	// 注意：此字段可能返回 null，表示取不到有效值。
	Csv *CsvInfo `json:"Csv,omitnil,omitempty" name:"Csv"`

	// json格式内容描述
	// 注意：此字段可能返回 null，表示取不到有效值。
	Json *JsonInfo `json:"Json,omitnil,omitempty" name:"Json"`

	// parquet格式内容描述
	// 注意：此字段可能返回 null，表示取不到有效值。
	Parquet *ParquetInfo `json:"Parquet,omitnil,omitempty" name:"Parquet"`
}

type CosRechargeInfo struct {
	// COS导入配置ID
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// 日志主题ID
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 日志集ID
	LogsetId *string `json:"LogsetId,omitnil,omitempty" name:"LogsetId"`

	// COS导入任务名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// COS存储桶
	Bucket *string `json:"Bucket,omitnil,omitempty" name:"Bucket"`

	// COS存储桶所在地域。
	// 
	// - 通过[地域和访问域名](https://cloud.tencent.com/document/product/436/6224)获取地域信息。
	BucketRegion *string `json:"BucketRegion,omitnil,omitempty" name:"BucketRegion"`

	// COS文件所在文件夹的前缀
	Prefix *string `json:"Prefix,omitnil,omitempty" name:"Prefix"`

	// 采集的日志类型，json_log代表json格式日志，delimiter_log代表分隔符格式日志，minimalist_log代表单行全文；
	// 默认为minimalist_log
	LogType *string `json:"LogType,omitnil,omitempty" name:"LogType"`

	// 状态   status 0: 已创建, 1: 运行中, 2: 已停止, 3: 已完成, 4: 运行失败。
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 是否启用:   0： 未启用  ， 1：启用
	Enable *uint64 `json:"Enable,omitnil,omitempty" name:"Enable"`

	// 创建时间。时间格式：YYYY-MM-DD HH:mm:ss
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 更新时间。时间格式：YYYY-MM-DD HH:mm:ss
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// 进度条百分值
	Progress *uint64 `json:"Progress,omitnil,omitempty" name:"Progress"`

	// 压缩方式supported: "", "gzip", "lzop", "snappy”;  默认空不压缩
	Compress *string `json:"Compress,omitnil,omitempty" name:"Compress"`

	// 见： ExtractRuleInfo 结构描述
	ExtractRuleInfo *ExtractRuleInfo `json:"ExtractRuleInfo,omitnil,omitempty" name:"ExtractRuleInfo"`

	// COS导入任务类型。1：一次性导入任务；2：持续性导入任务。
	TaskType *uint64 `json:"TaskType,omitnil,omitempty" name:"TaskType"`

	// 元数据。支持 bucket，object。
	Metadata []*string `json:"Metadata,omitnil,omitempty" name:"Metadata"`
}

// Predefined struct for user
type CreateAgentApplicationRequestParams struct {
	// <p>应用名称</p><p>入参限制：</p><ul><li>不能为空字符串</li><li>不能包含字符<code>|</code></li><li>不能超过64字符</li></ul>
	ApplicationName *string `json:"ApplicationName,omitnil,omitempty" name:"ApplicationName"`

	// <p>接入类型</p><p>枚举值：</p><ul><li>Langfuse： Langfuse 是一款开源的 LLM（大语言模型）工程与可观测性平台（LLMOps Tool）</li><li>Agent： 用户创建 Agent 应用时，系统按统一规范自动创建对应的 CLS 主题（Topic），并为主题打上统一标签，便于后续在 Agent 可观测场景下做统一管理与检索。</li></ul>
	AccessType *string `json:"AccessType,omitnil,omitempty" name:"AccessType"`

	// <p>日志集Id。通过 <a href="https://cloud.tencent.com/document/product/614/58624">获取日志集列表</a>获取日志集Id。</p>
	LogsetId *string `json:"LogsetId,omitnil,omitempty" name:"LogsetId"`

	// <p>标签描述列表，通过指定该参数可以同时绑定标签到应用创建的主题和日志集。</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`
}

type CreateAgentApplicationRequest struct {
	*tchttp.BaseRequest
	
	// <p>应用名称</p><p>入参限制：</p><ul><li>不能为空字符串</li><li>不能包含字符<code>|</code></li><li>不能超过64字符</li></ul>
	ApplicationName *string `json:"ApplicationName,omitnil,omitempty" name:"ApplicationName"`

	// <p>接入类型</p><p>枚举值：</p><ul><li>Langfuse： Langfuse 是一款开源的 LLM（大语言模型）工程与可观测性平台（LLMOps Tool）</li><li>Agent： 用户创建 Agent 应用时，系统按统一规范自动创建对应的 CLS 主题（Topic），并为主题打上统一标签，便于后续在 Agent 可观测场景下做统一管理与检索。</li></ul>
	AccessType *string `json:"AccessType,omitnil,omitempty" name:"AccessType"`

	// <p>日志集Id。通过 <a href="https://cloud.tencent.com/document/product/614/58624">获取日志集列表</a>获取日志集Id。</p>
	LogsetId *string `json:"LogsetId,omitnil,omitempty" name:"LogsetId"`

	// <p>标签描述列表，通过指定该参数可以同时绑定标签到应用创建的主题和日志集。</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`
}

func (r *CreateAgentApplicationRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateAgentApplicationRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ApplicationName")
	delete(f, "AccessType")
	delete(f, "LogsetId")
	delete(f, "Tags")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateAgentApplicationRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateAgentApplicationResponseParams struct {
	// <p>应用id</p>
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// <p>日志主题列表</p>
	LogTopics []*AgentTopicInfo `json:"LogTopics,omitnil,omitempty" name:"LogTopics"`

	// <p>指标主题列表</p>
	MetricsTopics []*AgentTopicInfo `json:"MetricsTopics,omitnil,omitempty" name:"MetricsTopics"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateAgentApplicationResponse struct {
	*tchttp.BaseResponse
	Response *CreateAgentApplicationResponseParams `json:"Response"`
}

func (r *CreateAgentApplicationResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateAgentApplicationResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateAlarmNoticeRequestParams struct {
	// <p>通知渠道组名称。最大支持255个字节。 不支持 &#39;|&#39;。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>标签描述列表，通过指定该参数可以同时绑定标签到相应的通知渠道组。最大支持50个标签键值对，并且不能有重复的键值对。</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>【简易模式】（简易模式/告警模式二选一，分别配置相应参数）<br>需要发送通知的告警类型。可选值：</p><ul><li>Trigger - 告警触发</li><li>Recovery - 告警恢复</li><li>All - 告警触发和告警恢复</li></ul>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>【简易模式】（简易模式/告警模式二选一，分别配置相应参数）<br>通知接收对象。</p>
	NoticeReceivers []*NoticeReceiver `json:"NoticeReceivers,omitnil,omitempty" name:"NoticeReceivers"`

	// <p>【简易模式】（简易模式/告警模式二选一，分别配置相应参数）<br>接口回调信息（包括企业微信、钉钉、飞书）。</p>
	WebCallbacks []*WebCallback `json:"WebCallbacks,omitnil,omitempty" name:"WebCallbacks"`

	// <p>【高级模式】（简易模式/告警模式二选一，分别配置相应参数）<br>通知规则。</p>
	NoticeRules []*NoticeRule `json:"NoticeRules,omitnil,omitempty" name:"NoticeRules"`

	// <p>查询数据链接。http:// 或者 https:// 开头，不能/结尾</p>
	JumpDomain *string `json:"JumpDomain,omitnil,omitempty" name:"JumpDomain"`

	// <p>投递日志开关。可取值如下：<br>1：关闭（默认值）；<br>2：开启<br>投递日志开关开启时， DeliverConfig参数必填。</p>
	DeliverStatus *uint64 `json:"DeliverStatus,omitnil,omitempty" name:"DeliverStatus"`

	// <p>投递日志配置参数。当DeliverStatus开启时，必填。</p>
	DeliverConfig *DeliverConfig `json:"DeliverConfig,omitnil,omitempty" name:"DeliverConfig"`

	// <p>免登录操作告警开关。可取值如下：</p><ul><li>1：关闭</li><li>2：开启（默认值）</li></ul>
	AlarmShieldStatus *uint64 `json:"AlarmShieldStatus,omitnil,omitempty" name:"AlarmShieldStatus"`

	// <p>告警详情安全认证跳转开关，未传时默认&quot;关闭&quot;</p><p>枚举值：</p><ul><li>1： 关闭（默认值）</li><li>2： 开启</li></ul>
	SecureDetailStatus *uint64 `json:"SecureDetailStatus,omitnil,omitempty" name:"SecureDetailStatus"`

	// <p>统一设定自定义回调参数。</p><ul><li>true: 使用通知内容模板中的自定义回调参数覆盖告警策略中单独配置的请求头及请求内容。</li><li>false:优先使用告警策略中单独配置的请求头及请求内容。</li></ul>
	CallbackPrioritize *bool `json:"CallbackPrioritize,omitnil,omitempty" name:"CallbackPrioritize"`
}

type CreateAlarmNoticeRequest struct {
	*tchttp.BaseRequest
	
	// <p>通知渠道组名称。最大支持255个字节。 不支持 &#39;|&#39;。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>标签描述列表，通过指定该参数可以同时绑定标签到相应的通知渠道组。最大支持50个标签键值对，并且不能有重复的键值对。</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>【简易模式】（简易模式/告警模式二选一，分别配置相应参数）<br>需要发送通知的告警类型。可选值：</p><ul><li>Trigger - 告警触发</li><li>Recovery - 告警恢复</li><li>All - 告警触发和告警恢复</li></ul>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>【简易模式】（简易模式/告警模式二选一，分别配置相应参数）<br>通知接收对象。</p>
	NoticeReceivers []*NoticeReceiver `json:"NoticeReceivers,omitnil,omitempty" name:"NoticeReceivers"`

	// <p>【简易模式】（简易模式/告警模式二选一，分别配置相应参数）<br>接口回调信息（包括企业微信、钉钉、飞书）。</p>
	WebCallbacks []*WebCallback `json:"WebCallbacks,omitnil,omitempty" name:"WebCallbacks"`

	// <p>【高级模式】（简易模式/告警模式二选一，分别配置相应参数）<br>通知规则。</p>
	NoticeRules []*NoticeRule `json:"NoticeRules,omitnil,omitempty" name:"NoticeRules"`

	// <p>查询数据链接。http:// 或者 https:// 开头，不能/结尾</p>
	JumpDomain *string `json:"JumpDomain,omitnil,omitempty" name:"JumpDomain"`

	// <p>投递日志开关。可取值如下：<br>1：关闭（默认值）；<br>2：开启<br>投递日志开关开启时， DeliverConfig参数必填。</p>
	DeliverStatus *uint64 `json:"DeliverStatus,omitnil,omitempty" name:"DeliverStatus"`

	// <p>投递日志配置参数。当DeliverStatus开启时，必填。</p>
	DeliverConfig *DeliverConfig `json:"DeliverConfig,omitnil,omitempty" name:"DeliverConfig"`

	// <p>免登录操作告警开关。可取值如下：</p><ul><li>1：关闭</li><li>2：开启（默认值）</li></ul>
	AlarmShieldStatus *uint64 `json:"AlarmShieldStatus,omitnil,omitempty" name:"AlarmShieldStatus"`

	// <p>告警详情安全认证跳转开关，未传时默认&quot;关闭&quot;</p><p>枚举值：</p><ul><li>1： 关闭（默认值）</li><li>2： 开启</li></ul>
	SecureDetailStatus *uint64 `json:"SecureDetailStatus,omitnil,omitempty" name:"SecureDetailStatus"`

	// <p>统一设定自定义回调参数。</p><ul><li>true: 使用通知内容模板中的自定义回调参数覆盖告警策略中单独配置的请求头及请求内容。</li><li>false:优先使用告警策略中单独配置的请求头及请求内容。</li></ul>
	CallbackPrioritize *bool `json:"CallbackPrioritize,omitnil,omitempty" name:"CallbackPrioritize"`
}

func (r *CreateAlarmNoticeRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateAlarmNoticeRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Name")
	delete(f, "Tags")
	delete(f, "Type")
	delete(f, "NoticeReceivers")
	delete(f, "WebCallbacks")
	delete(f, "NoticeRules")
	delete(f, "JumpDomain")
	delete(f, "DeliverStatus")
	delete(f, "DeliverConfig")
	delete(f, "AlarmShieldStatus")
	delete(f, "SecureDetailStatus")
	delete(f, "CallbackPrioritize")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateAlarmNoticeRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateAlarmNoticeResponseParams struct {
	// <p>告警模板ID</p>
	AlarmNoticeId *string `json:"AlarmNoticeId,omitnil,omitempty" name:"AlarmNoticeId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateAlarmNoticeResponse struct {
	*tchttp.BaseResponse
	Response *CreateAlarmNoticeResponseParams `json:"Response"`
}

func (r *CreateAlarmNoticeResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateAlarmNoticeResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateAlarmRequestParams struct {
	// <p>告警策略名称。最大支持255个字节。 不支持 &#39;|&#39;。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>监控对象列表。</p>
	AlarmTargets []*AlarmTarget `json:"AlarmTargets,omitnil,omitempty" name:"AlarmTargets"`

	// <p>监控任务运行时间点。</p>
	MonitorTime *MonitorTime `json:"MonitorTime,omitnil,omitempty" name:"MonitorTime"`

	// <p>持续周期。持续满足触发条件TriggerCount个周期后，再进行告警；最小值为1，最大值为2000。</p>
	TriggerCount *int64 `json:"TriggerCount,omitnil,omitempty" name:"TriggerCount"`

	// <p>告警重复的周期，单位是分钟。取值范围是0~1440。</p>
	AlarmPeriod *int64 `json:"AlarmPeriod,omitnil,omitempty" name:"AlarmPeriod"`

	// <p>告警发送通知的触发条件<br> 注意:  </p><ul><li>Condition和AlarmLevel是一组配置，MultiConditions是另一组配置，2组配置互斥。</li></ul>
	Condition *string `json:"Condition,omitnil,omitempty" name:"Condition"`

	// <p>告警级别<br>0:警告(Warn); 1:提醒(Info); 2:紧急 (Critical)。<br>注意:  </p><ul><li>不填则默认为0。</li><li>Condition和AlarmLevel是一组配置，MultiConditions是另一组配置，2组配置互斥。</li></ul>
	AlarmLevel *uint64 `json:"AlarmLevel,omitnil,omitempty" name:"AlarmLevel"`

	// <p>多触发条件<br> 注意:  </p><ul><li>Condition和AlarmLevel是一组配置，MultiConditions是另一组配置，2组配置互斥。</li></ul>
	MultiConditions []*MultiCondition `json:"MultiConditions,omitnil,omitempty" name:"MultiConditions"`

	// <p>是否开启告警策略。<br>默认值为true</p>
	Status *bool `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>请使用Status参数控制是否开启告警策略。</p>
	//
	// Deprecated: Enable is deprecated.
	Enable *bool `json:"Enable,omitnil,omitempty" name:"Enable"`

	// <p>用户自定义告警内容</p>
	MessageTemplate *string `json:"MessageTemplate,omitnil,omitempty" name:"MessageTemplate"`

	// <p>用户自定义回调</p>
	CallBack *CallBackInfo `json:"CallBack,omitnil,omitempty" name:"CallBack"`

	// <p>多维分析</p>
	Analysis []*AnalysisDimensional `json:"Analysis,omitnil,omitempty" name:"Analysis"`

	// <p>分组触发状态。<br>默认值false</p>
	GroupTriggerStatus *bool `json:"GroupTriggerStatus,omitnil,omitempty" name:"GroupTriggerStatus"`

	// <p>分组触发条件。</p>
	GroupTriggerCondition []*string `json:"GroupTriggerCondition,omitnil,omitempty" name:"GroupTriggerCondition"`

	// <p>标签描述列表，通过指定该参数可以同时绑定标签到相应的告警策略。</p><p>最大支持10个标签键值对，并且不能有重复的键值对。</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>监控对象类型。0:执行语句共用监控对象; 1:每个执行语句单独选择监控对象。<br>不填则默认为0。<br>当值为1时，AlarmTargets元素个数不能超过10个，AlarmTargets中的Number必须是从1开始的连续正整数，不能重复。</p>
	MonitorObjectType *uint64 `json:"MonitorObjectType,omitnil,omitempty" name:"MonitorObjectType"`

	// <p>告警附加分类信息列表。<br>Classifications元素个数不能超过20个。<br>Classifications元素的Key不能为空，不能重复，长度不能超过50个字符，符合正则 <code>^[a-z]([a-z0-9_]{0,49})$</code>。<br>Classifications元素的Value长度不能超过200个字符。</p>
	Classifications []*AlarmClassification `json:"Classifications,omitnil,omitempty" name:"Classifications"`

	// <p>关联的日志服务告警通知渠道组列表。-通过<a href="https://cloud.tencent.com/document/product/614/56462">获取通知渠道组列表</a>获取关联的告警通知渠道组列表，和MonitorNotice互斥</p>
	AlarmNoticeIds []*string `json:"AlarmNoticeIds,omitnil,omitempty" name:"AlarmNoticeIds"`

	// <p>关联的可观测平台通知模板，与 AlarmNoticeIds 参数互斥，不能同时使用</p>
	MonitorNotice *MonitorNotice `json:"MonitorNotice,omitnil,omitempty" name:"MonitorNotice"`
}

type CreateAlarmRequest struct {
	*tchttp.BaseRequest
	
	// <p>告警策略名称。最大支持255个字节。 不支持 &#39;|&#39;。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>监控对象列表。</p>
	AlarmTargets []*AlarmTarget `json:"AlarmTargets,omitnil,omitempty" name:"AlarmTargets"`

	// <p>监控任务运行时间点。</p>
	MonitorTime *MonitorTime `json:"MonitorTime,omitnil,omitempty" name:"MonitorTime"`

	// <p>持续周期。持续满足触发条件TriggerCount个周期后，再进行告警；最小值为1，最大值为2000。</p>
	TriggerCount *int64 `json:"TriggerCount,omitnil,omitempty" name:"TriggerCount"`

	// <p>告警重复的周期，单位是分钟。取值范围是0~1440。</p>
	AlarmPeriod *int64 `json:"AlarmPeriod,omitnil,omitempty" name:"AlarmPeriod"`

	// <p>告警发送通知的触发条件<br> 注意:  </p><ul><li>Condition和AlarmLevel是一组配置，MultiConditions是另一组配置，2组配置互斥。</li></ul>
	Condition *string `json:"Condition,omitnil,omitempty" name:"Condition"`

	// <p>告警级别<br>0:警告(Warn); 1:提醒(Info); 2:紧急 (Critical)。<br>注意:  </p><ul><li>不填则默认为0。</li><li>Condition和AlarmLevel是一组配置，MultiConditions是另一组配置，2组配置互斥。</li></ul>
	AlarmLevel *uint64 `json:"AlarmLevel,omitnil,omitempty" name:"AlarmLevel"`

	// <p>多触发条件<br> 注意:  </p><ul><li>Condition和AlarmLevel是一组配置，MultiConditions是另一组配置，2组配置互斥。</li></ul>
	MultiConditions []*MultiCondition `json:"MultiConditions,omitnil,omitempty" name:"MultiConditions"`

	// <p>是否开启告警策略。<br>默认值为true</p>
	Status *bool `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>请使用Status参数控制是否开启告警策略。</p>
	Enable *bool `json:"Enable,omitnil,omitempty" name:"Enable"`

	// <p>用户自定义告警内容</p>
	MessageTemplate *string `json:"MessageTemplate,omitnil,omitempty" name:"MessageTemplate"`

	// <p>用户自定义回调</p>
	CallBack *CallBackInfo `json:"CallBack,omitnil,omitempty" name:"CallBack"`

	// <p>多维分析</p>
	Analysis []*AnalysisDimensional `json:"Analysis,omitnil,omitempty" name:"Analysis"`

	// <p>分组触发状态。<br>默认值false</p>
	GroupTriggerStatus *bool `json:"GroupTriggerStatus,omitnil,omitempty" name:"GroupTriggerStatus"`

	// <p>分组触发条件。</p>
	GroupTriggerCondition []*string `json:"GroupTriggerCondition,omitnil,omitempty" name:"GroupTriggerCondition"`

	// <p>标签描述列表，通过指定该参数可以同时绑定标签到相应的告警策略。</p><p>最大支持10个标签键值对，并且不能有重复的键值对。</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>监控对象类型。0:执行语句共用监控对象; 1:每个执行语句单独选择监控对象。<br>不填则默认为0。<br>当值为1时，AlarmTargets元素个数不能超过10个，AlarmTargets中的Number必须是从1开始的连续正整数，不能重复。</p>
	MonitorObjectType *uint64 `json:"MonitorObjectType,omitnil,omitempty" name:"MonitorObjectType"`

	// <p>告警附加分类信息列表。<br>Classifications元素个数不能超过20个。<br>Classifications元素的Key不能为空，不能重复，长度不能超过50个字符，符合正则 <code>^[a-z]([a-z0-9_]{0,49})$</code>。<br>Classifications元素的Value长度不能超过200个字符。</p>
	Classifications []*AlarmClassification `json:"Classifications,omitnil,omitempty" name:"Classifications"`

	// <p>关联的日志服务告警通知渠道组列表。-通过<a href="https://cloud.tencent.com/document/product/614/56462">获取通知渠道组列表</a>获取关联的告警通知渠道组列表，和MonitorNotice互斥</p>
	AlarmNoticeIds []*string `json:"AlarmNoticeIds,omitnil,omitempty" name:"AlarmNoticeIds"`

	// <p>关联的可观测平台通知模板，与 AlarmNoticeIds 参数互斥，不能同时使用</p>
	MonitorNotice *MonitorNotice `json:"MonitorNotice,omitnil,omitempty" name:"MonitorNotice"`
}

func (r *CreateAlarmRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateAlarmRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Name")
	delete(f, "AlarmTargets")
	delete(f, "MonitorTime")
	delete(f, "TriggerCount")
	delete(f, "AlarmPeriod")
	delete(f, "Condition")
	delete(f, "AlarmLevel")
	delete(f, "MultiConditions")
	delete(f, "Status")
	delete(f, "Enable")
	delete(f, "MessageTemplate")
	delete(f, "CallBack")
	delete(f, "Analysis")
	delete(f, "GroupTriggerStatus")
	delete(f, "GroupTriggerCondition")
	delete(f, "Tags")
	delete(f, "MonitorObjectType")
	delete(f, "Classifications")
	delete(f, "AlarmNoticeIds")
	delete(f, "MonitorNotice")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateAlarmRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateAlarmResponseParams struct {
	// <p>告警策略ID。</p>
	AlarmId *string `json:"AlarmId,omitnil,omitempty" name:"AlarmId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateAlarmResponse struct {
	*tchttp.BaseResponse
	Response *CreateAlarmResponseParams `json:"Response"`
}

func (r *CreateAlarmResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateAlarmResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateAlarmShieldRequestParams struct {
	// 通知渠道组id。-通过[获取通知渠道组列表](https://cloud.tencent.com/document/product/614/56462)获取通知渠道组id
	AlarmNoticeId *string `json:"AlarmNoticeId,omitnil,omitempty" name:"AlarmNoticeId"`

	// 屏蔽规则开始时间，秒级(s)时间戳。
	StartTime *uint64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 屏蔽规则结束时间，秒级(s)时间戳。结束时间需要大于当前时间
	EndTime *uint64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 屏蔽类型。1：屏蔽所有通知，2：按照Rule参数屏蔽匹配规则的通知。
	Type *uint64 `json:"Type,omitnil,omitempty" name:"Type"`

	// 屏蔽原因。
	Reason *string `json:"Reason,omitnil,omitempty" name:"Reason"`

	// 屏蔽规则，当Type为2时必填。规则填写方式详见[产品文档](https://cloud.tencent.com/document/product/614/103178#rule)。
	Rule *string `json:"Rule,omitnil,omitempty" name:"Rule"`
}

type CreateAlarmShieldRequest struct {
	*tchttp.BaseRequest
	
	// 通知渠道组id。-通过[获取通知渠道组列表](https://cloud.tencent.com/document/product/614/56462)获取通知渠道组id
	AlarmNoticeId *string `json:"AlarmNoticeId,omitnil,omitempty" name:"AlarmNoticeId"`

	// 屏蔽规则开始时间，秒级(s)时间戳。
	StartTime *uint64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 屏蔽规则结束时间，秒级(s)时间戳。结束时间需要大于当前时间
	EndTime *uint64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 屏蔽类型。1：屏蔽所有通知，2：按照Rule参数屏蔽匹配规则的通知。
	Type *uint64 `json:"Type,omitnil,omitempty" name:"Type"`

	// 屏蔽原因。
	Reason *string `json:"Reason,omitnil,omitempty" name:"Reason"`

	// 屏蔽规则，当Type为2时必填。规则填写方式详见[产品文档](https://cloud.tencent.com/document/product/614/103178#rule)。
	Rule *string `json:"Rule,omitnil,omitempty" name:"Rule"`
}

func (r *CreateAlarmShieldRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateAlarmShieldRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "AlarmNoticeId")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "Type")
	delete(f, "Reason")
	delete(f, "Rule")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateAlarmShieldRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateAlarmShieldResponseParams struct {
	// 屏蔽规则ID。
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateAlarmShieldResponse struct {
	*tchttp.BaseResponse
	Response *CreateAlarmShieldResponseParams `json:"Response"`
}

func (r *CreateAlarmShieldResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateAlarmShieldResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateApiKeyRequestParams struct {
	// <p>应用ID</p>
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// <p>API Key名称，可选，最长128字符</p>
	ApiKeyName *string `json:"ApiKeyName,omitnil,omitempty" name:"ApiKeyName"`
}

type CreateApiKeyRequest struct {
	*tchttp.BaseRequest
	
	// <p>应用ID</p>
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// <p>API Key名称，可选，最长128字符</p>
	ApiKeyName *string `json:"ApiKeyName,omitnil,omitempty" name:"ApiKeyName"`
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
	delete(f, "ApplicationId")
	delete(f, "ApiKeyName")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateApiKeyRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateApiKeyResponseParams struct {
	// <p>创建的API Key值</p>
	ApiKey *string `json:"ApiKey,omitnil,omitempty" name:"ApiKey"`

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

// Predefined struct for user
type CreateCLSDeliverTaskRequestParams struct {
	// <p>任务名称</p><p>参数格式：<code>^[a-zA-Z0-9_-]{1,64}$</code></p>
	TaskName *string `json:"TaskName,omitnil,omitempty" name:"TaskName"`

	// <p>源主题信息</p>
	SourceTopicConfig *SourceTopicConfig `json:"SourceTopicConfig,omitnil,omitempty" name:"SourceTopicConfig"`

	// <p>目标主题信息</p>
	TargetTopicConfig *TargetTopicConfig `json:"TargetTopicConfig,omitnil,omitempty" name:"TargetTopicConfig"`

	// <p>投递规则</p>
	DeliverRule *DeliverRule `json:"DeliverRule,omitnil,omitempty" name:"DeliverRule"`

	// <p>合规承诺。</p><p>枚举值：</p><ul><li>1： 同意数据跨域传输条款</li></ul>
	Compliance *uint64 `json:"Compliance,omitnil,omitempty" name:"Compliance"`

	// <p>是否开启投递服务日志。</p><p>枚举值：</p><ul><li>1： 关闭</li><li>2： 开启</li></ul><p>默认值：2</p>
	HasServicesLog *uint64 `json:"HasServicesLog,omitnil,omitempty" name:"HasServicesLog"`

	// <p>日志附加信息配置</p>
	AppendFieldConfig *AppendFieldConfigInfo `json:"AppendFieldConfig,omitnil,omitempty" name:"AppendFieldConfig"`
}

type CreateCLSDeliverTaskRequest struct {
	*tchttp.BaseRequest
	
	// <p>任务名称</p><p>参数格式：<code>^[a-zA-Z0-9_-]{1,64}$</code></p>
	TaskName *string `json:"TaskName,omitnil,omitempty" name:"TaskName"`

	// <p>源主题信息</p>
	SourceTopicConfig *SourceTopicConfig `json:"SourceTopicConfig,omitnil,omitempty" name:"SourceTopicConfig"`

	// <p>目标主题信息</p>
	TargetTopicConfig *TargetTopicConfig `json:"TargetTopicConfig,omitnil,omitempty" name:"TargetTopicConfig"`

	// <p>投递规则</p>
	DeliverRule *DeliverRule `json:"DeliverRule,omitnil,omitempty" name:"DeliverRule"`

	// <p>合规承诺。</p><p>枚举值：</p><ul><li>1： 同意数据跨域传输条款</li></ul>
	Compliance *uint64 `json:"Compliance,omitnil,omitempty" name:"Compliance"`

	// <p>是否开启投递服务日志。</p><p>枚举值：</p><ul><li>1： 关闭</li><li>2： 开启</li></ul><p>默认值：2</p>
	HasServicesLog *uint64 `json:"HasServicesLog,omitnil,omitempty" name:"HasServicesLog"`

	// <p>日志附加信息配置</p>
	AppendFieldConfig *AppendFieldConfigInfo `json:"AppendFieldConfig,omitnil,omitempty" name:"AppendFieldConfig"`
}

func (r *CreateCLSDeliverTaskRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateCLSDeliverTaskRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TaskName")
	delete(f, "SourceTopicConfig")
	delete(f, "TargetTopicConfig")
	delete(f, "DeliverRule")
	delete(f, "Compliance")
	delete(f, "HasServicesLog")
	delete(f, "AppendFieldConfig")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateCLSDeliverTaskRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateCLSDeliverTaskResponseParams struct {
	// <p>任务id</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateCLSDeliverTaskResponse struct {
	*tchttp.BaseResponse
	Response *CreateCLSDeliverTaskResponseParams `json:"Response"`
}

func (r *CreateCLSDeliverTaskResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateCLSDeliverTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateCloudProductLogCollectionRequestParams struct {
	// <p>实例ID</p><ul><li>通过各个接入云产品官方文档获取</li></ul>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>云产品标识。支持以下产品</p><ul><li>APIS</li><li>BH</li><li>CDB</li><li>CDS</li><li>CFS</li><li>CLB</li><li>CSIP</li><li>CWP</li><li>DCDB</li><li>DNSPod</li><li>EMR</li><li>HTTPDNS</li><li>KHL</li><li>llmsgw</li><li>MariaDB</li><li>MDP</li><li>MongoDB</li><li>PostgreSQL</li><li>TCSS</li><li>TDSQL-C</li><li>TDStore</li><li>TencentDB-Redis</li><li>TEO</li><li>TokenHub</li><li>TSE</li></ul>
	AssumerName *string `json:"AssumerName,omitnil,omitempty" name:"AssumerName"`

	// <p>各云产品支持的日志类型如下：</p><table><thead><tr><th>assumer_name</th><th>支持的 log_type</th></tr></thead><tbody><tr><td>APIS</td><td>APIS-ACCESS</td></tr><tr><td>BH</td><td>BH-COMMANDLOG, BH-FILELOG</td></tr><tr><td>CDB</td><td>CDB-AUDIT</td></tr><tr><td>CDS</td><td>CDS-AUDIT, CDS-RISK</td></tr><tr><td>CFS</td><td>CFS-AUDIT</td></tr><tr><td>CLB</td><td>CMR-SPEND</td></tr><tr><td>CSIP</td><td>CSIP</td></tr><tr><td>CWP</td><td>CWP</td></tr><tr><td>DCDB</td><td>DCDB-AUDIT, DCDB-ERROR, DCDB-SLOW</td></tr><tr><td>DNSPod</td><td>DNSPod-RESOLVELOG</td></tr><tr><td>EMR</td><td>EMR-OPERATION</td></tr><tr><td>HTTPDNS</td><td>HTTPDNS-RESOLVELOG</td></tr><tr><td>MariaDB</td><td>MariaDB-AUDIT, MariaDB-ERROR, MariaDB-SLOW</td></tr><tr><td>MDP</td><td>MDP-SSAI</td></tr><tr><td>MongoDB</td><td>MongoDB-AUDIT, MongoDB-ErrorLog, MongoDB-OperationLog, MongoDB-SlowLog</td></tr><tr><td>PostgreSQL</td><td>PostgreSQL-AUDIT, PostgreSQL-ERROR, PostgreSQL-SLOW</td></tr><tr><td>TCSS</td><td>TCSS</td></tr><tr><td>TDSQL-C</td><td>TDSQL-C-AUDIT</td></tr><tr><td>TDStore</td><td>TDMYSQL-SLOW</td></tr><tr><td>TencentDB-Redis</td><td>Redis-AUDIT, Redis-ERROR, Redis-SLOW</td></tr><tr><td>TEO</td><td>TEO-INEFERENCE</td></tr><tr><td>llmsgw</td><td>llmsgw-mcp-security-alarm</td></tr></tbody></table>
	LogType *string `json:"LogType,omitnil,omitempty" name:"LogType"`

	// <p>云产品地域。不同 LogType 入参格式存在差异：</p><p><strong>格式 A：短 region 码</strong>（gz / sh / bj …）</p><ul><li>APIS 全部日志类型：如 <code>gz</code></li><li>CDB-AUDIT</li><li>TDSQL-C-AUDIT</li><li>TDMYSQL-SLOW</li><li>DCDB 全部日志类型</li><li>MariaDB 全部日志类型</li><li>PostgreSQL 全部日志类型</li><li>MongoDB-AUDIT（<strong>注意与 SlowLog/ErrorLog/OperationLog 不同</strong>）</li><li>TencentDB-Redis 全部日志类型</li><li>EMR-OPERATION</li></ul><p><strong>格式 B：长 region 码</strong>（ap-guangzhou / ap-shanghai / ap-singapore …）</p><ul><li>CDS 全部日志类型：如 <code>ap-guangzhou</code></li><li>MongoDB-SlowLog / MongoDB-ErrorLog / MongoDB-OperationLog</li><li>DNSPod-RESOLVELOG</li><li>HTTPDNS-RESOLVELOG</li><li>MDP-SSAI</li><li>CFS-AUDIT</li><li>TEO-INEFERENCE</li><li>TokenHub-ActivityLog / TokenHub-AuditLog</li><li>llmsgw-mcp-security-alarm</li><li>CSIP / TCSS / TSE / CWP / KHL 等</li></ul><p><strong>格式 C：BH 专用 Polaris 名</strong></p><ul><li>BH 全部日志类型：<code>overseas-polaris</code>（中国香港及其他海外）/ <code>fsi-polaris</code>（金融区）/ <code>general-polaris</code>（普通区）/ <code>intl-sg-prod</code>（国际站）</li></ul>
	CloudProductRegion *string `json:"CloudProductRegion,omitnil,omitempty" name:"CloudProductRegion"`

	// <p>CLS目标地域</p><ul><li>支持地域参考  <a href="https://cloud.tencent.com/document/api/614/56474#.E5.9C.B0.E5.9F.9F.E5.88.97.E8.A1.A8">地域列表</a> 文档</li></ul>
	ClsRegion *string `json:"ClsRegion,omitnil,omitempty" name:"ClsRegion"`

	// <p>日志集名称，未填LogsetId时必填。若日志集不存在, 将自动创建</p>
	LogsetName *string `json:"LogsetName,omitnil,omitempty" name:"LogsetName"`

	// <p>日志主题名称，在未填TopicId时必填。 若日志主题不存在，将自动创建</p>
	TopicName *string `json:"TopicName,omitnil,omitempty" name:"TopicName"`

	// <p>日志配置扩展信息， 一般用于存储额外的日志投递配置</p>
	Extend *string `json:"Extend,omitnil,omitempty" name:"Extend"`

	// <p>日志集id</p><ul><li>通过<a href="https://cloud.tencent.com/document/api/614/58624">获取日志集列表</a>获取日志集Id。</li></ul>
	LogsetId *string `json:"LogsetId,omitnil,omitempty" name:"LogsetId"`

	// <p>日志主题id</p><ul><li>通过<a href="https://cloud.tencent.com/document/product/614/56454">获取日志主题列表</a>获取日志主题Id。</li></ul>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>标签描述列表，通过指定该参数可以同时绑定标签到相应的主题。最大支持10个标签键值对，同一个资源只能绑定到同一个标签键下。</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>日志主题信息。当创建云产品投递任务并传递TopicName时，会创建具备这些属性的日志主题。</p>
	TopicConfig *CloudProductTopicConfig `json:"TopicConfig,omitnil,omitempty" name:"TopicConfig"`
}

type CreateCloudProductLogCollectionRequest struct {
	*tchttp.BaseRequest
	
	// <p>实例ID</p><ul><li>通过各个接入云产品官方文档获取</li></ul>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>云产品标识。支持以下产品</p><ul><li>APIS</li><li>BH</li><li>CDB</li><li>CDS</li><li>CFS</li><li>CLB</li><li>CSIP</li><li>CWP</li><li>DCDB</li><li>DNSPod</li><li>EMR</li><li>HTTPDNS</li><li>KHL</li><li>llmsgw</li><li>MariaDB</li><li>MDP</li><li>MongoDB</li><li>PostgreSQL</li><li>TCSS</li><li>TDSQL-C</li><li>TDStore</li><li>TencentDB-Redis</li><li>TEO</li><li>TokenHub</li><li>TSE</li></ul>
	AssumerName *string `json:"AssumerName,omitnil,omitempty" name:"AssumerName"`

	// <p>各云产品支持的日志类型如下：</p><table><thead><tr><th>assumer_name</th><th>支持的 log_type</th></tr></thead><tbody><tr><td>APIS</td><td>APIS-ACCESS</td></tr><tr><td>BH</td><td>BH-COMMANDLOG, BH-FILELOG</td></tr><tr><td>CDB</td><td>CDB-AUDIT</td></tr><tr><td>CDS</td><td>CDS-AUDIT, CDS-RISK</td></tr><tr><td>CFS</td><td>CFS-AUDIT</td></tr><tr><td>CLB</td><td>CMR-SPEND</td></tr><tr><td>CSIP</td><td>CSIP</td></tr><tr><td>CWP</td><td>CWP</td></tr><tr><td>DCDB</td><td>DCDB-AUDIT, DCDB-ERROR, DCDB-SLOW</td></tr><tr><td>DNSPod</td><td>DNSPod-RESOLVELOG</td></tr><tr><td>EMR</td><td>EMR-OPERATION</td></tr><tr><td>HTTPDNS</td><td>HTTPDNS-RESOLVELOG</td></tr><tr><td>MariaDB</td><td>MariaDB-AUDIT, MariaDB-ERROR, MariaDB-SLOW</td></tr><tr><td>MDP</td><td>MDP-SSAI</td></tr><tr><td>MongoDB</td><td>MongoDB-AUDIT, MongoDB-ErrorLog, MongoDB-OperationLog, MongoDB-SlowLog</td></tr><tr><td>PostgreSQL</td><td>PostgreSQL-AUDIT, PostgreSQL-ERROR, PostgreSQL-SLOW</td></tr><tr><td>TCSS</td><td>TCSS</td></tr><tr><td>TDSQL-C</td><td>TDSQL-C-AUDIT</td></tr><tr><td>TDStore</td><td>TDMYSQL-SLOW</td></tr><tr><td>TencentDB-Redis</td><td>Redis-AUDIT, Redis-ERROR, Redis-SLOW</td></tr><tr><td>TEO</td><td>TEO-INEFERENCE</td></tr><tr><td>llmsgw</td><td>llmsgw-mcp-security-alarm</td></tr></tbody></table>
	LogType *string `json:"LogType,omitnil,omitempty" name:"LogType"`

	// <p>云产品地域。不同 LogType 入参格式存在差异：</p><p><strong>格式 A：短 region 码</strong>（gz / sh / bj …）</p><ul><li>APIS 全部日志类型：如 <code>gz</code></li><li>CDB-AUDIT</li><li>TDSQL-C-AUDIT</li><li>TDMYSQL-SLOW</li><li>DCDB 全部日志类型</li><li>MariaDB 全部日志类型</li><li>PostgreSQL 全部日志类型</li><li>MongoDB-AUDIT（<strong>注意与 SlowLog/ErrorLog/OperationLog 不同</strong>）</li><li>TencentDB-Redis 全部日志类型</li><li>EMR-OPERATION</li></ul><p><strong>格式 B：长 region 码</strong>（ap-guangzhou / ap-shanghai / ap-singapore …）</p><ul><li>CDS 全部日志类型：如 <code>ap-guangzhou</code></li><li>MongoDB-SlowLog / MongoDB-ErrorLog / MongoDB-OperationLog</li><li>DNSPod-RESOLVELOG</li><li>HTTPDNS-RESOLVELOG</li><li>MDP-SSAI</li><li>CFS-AUDIT</li><li>TEO-INEFERENCE</li><li>TokenHub-ActivityLog / TokenHub-AuditLog</li><li>llmsgw-mcp-security-alarm</li><li>CSIP / TCSS / TSE / CWP / KHL 等</li></ul><p><strong>格式 C：BH 专用 Polaris 名</strong></p><ul><li>BH 全部日志类型：<code>overseas-polaris</code>（中国香港及其他海外）/ <code>fsi-polaris</code>（金融区）/ <code>general-polaris</code>（普通区）/ <code>intl-sg-prod</code>（国际站）</li></ul>
	CloudProductRegion *string `json:"CloudProductRegion,omitnil,omitempty" name:"CloudProductRegion"`

	// <p>CLS目标地域</p><ul><li>支持地域参考  <a href="https://cloud.tencent.com/document/api/614/56474#.E5.9C.B0.E5.9F.9F.E5.88.97.E8.A1.A8">地域列表</a> 文档</li></ul>
	ClsRegion *string `json:"ClsRegion,omitnil,omitempty" name:"ClsRegion"`

	// <p>日志集名称，未填LogsetId时必填。若日志集不存在, 将自动创建</p>
	LogsetName *string `json:"LogsetName,omitnil,omitempty" name:"LogsetName"`

	// <p>日志主题名称，在未填TopicId时必填。 若日志主题不存在，将自动创建</p>
	TopicName *string `json:"TopicName,omitnil,omitempty" name:"TopicName"`

	// <p>日志配置扩展信息， 一般用于存储额外的日志投递配置</p>
	Extend *string `json:"Extend,omitnil,omitempty" name:"Extend"`

	// <p>日志集id</p><ul><li>通过<a href="https://cloud.tencent.com/document/api/614/58624">获取日志集列表</a>获取日志集Id。</li></ul>
	LogsetId *string `json:"LogsetId,omitnil,omitempty" name:"LogsetId"`

	// <p>日志主题id</p><ul><li>通过<a href="https://cloud.tencent.com/document/product/614/56454">获取日志主题列表</a>获取日志主题Id。</li></ul>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>标签描述列表，通过指定该参数可以同时绑定标签到相应的主题。最大支持10个标签键值对，同一个资源只能绑定到同一个标签键下。</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>日志主题信息。当创建云产品投递任务并传递TopicName时，会创建具备这些属性的日志主题。</p>
	TopicConfig *CloudProductTopicConfig `json:"TopicConfig,omitnil,omitempty" name:"TopicConfig"`
}

func (r *CreateCloudProductLogCollectionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateCloudProductLogCollectionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "AssumerName")
	delete(f, "LogType")
	delete(f, "CloudProductRegion")
	delete(f, "ClsRegion")
	delete(f, "LogsetName")
	delete(f, "TopicName")
	delete(f, "Extend")
	delete(f, "LogsetId")
	delete(f, "TopicId")
	delete(f, "Tags")
	delete(f, "TopicConfig")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateCloudProductLogCollectionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateCloudProductLogCollectionResponseParams struct {
	// <p>日志主题ID</p>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>日志主题名称</p>
	TopicName *string `json:"TopicName,omitnil,omitempty" name:"TopicName"`

	// <p>日志集ID</p>
	LogsetId *string `json:"LogsetId,omitnil,omitempty" name:"LogsetId"`

	// <p>日志集名称</p>
	LogsetName *string `json:"LogsetName,omitnil,omitempty" name:"LogsetName"`

	// <p>-1 创建中，1创建完成</p>
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateCloudProductLogCollectionResponse struct {
	*tchttp.BaseResponse
	Response *CreateCloudProductLogCollectionResponseParams `json:"Response"`
}

func (r *CreateCloudProductLogCollectionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateCloudProductLogCollectionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateConfigExtraRequestParams struct {
	// 采集配置规程名称，最长63个字符，只能包含小写字符、数字及分隔符（“-”），且必须以小写字符开头，数字或小写字符结尾
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 日志主题id
	// - 通过[获取日志主题列表](https://cloud.tencent.com/document/product/614/56454)获取日志主题Id。
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 日志源类型。支持 container_stdout：容器标准输出；container_file：容器文件路径；host_file：节点文件路径。
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 采集的日志类型，默认为minimalist_log。支持以下类型：
	// - json_log代表：JSON-文件日志（详见[使用 JSON 提取模式采集日志](https://cloud.tencent.com/document/product/614/17419)）；
	// - delimiter_log代表：分隔符-文件日志（详见[使用分隔符提取模式采集日志](https://cloud.tencent.com/document/product/614/17420)）；
	// - minimalist_log代表：单行全文-文件日志（详见[使用单行全文提取模式采集日志](https://cloud.tencent.com/document/product/614/17421)）；
	// - fullregex_log代表：单行完全正则-文件日志（详见[使用单行-完全正则提取模式采集日志](https://cloud.tencent.com/document/product/614/52365)）；
	// - multiline_log代表：多行全文-文件日志（详见[使用多行全文提取模式采集日志](https://cloud.tencent.com/document/product/614/17422)）；
	// - multiline_fullregex_log代表：多行完全正则-文件日志（详见[使用多行-完全正则提取模式采集日志](https://cloud.tencent.com/document/product/614/52366)）；
	// - user_define_log代表：组合解析（适用于多格式嵌套的日志，详见[使用组合解析提取模式采集日志](https://cloud.tencent.com/document/product/614/61310)）。
	LogType *string `json:"LogType,omitnil,omitempty" name:"LogType"`

	// 采集配置标记。
	// - 目前只支持label_k8s，用于标记自建k8s集群使用的采集配置
	ConfigFlag *string `json:"ConfigFlag,omitnil,omitempty" name:"ConfigFlag"`

	// 日志集id
	// - 通过[获取日志集列表](https://cloud.tencent.com/document/api/614/58624)获取日志集Id。
	LogsetId *string `json:"LogsetId,omitnil,omitempty" name:"LogsetId"`

	// 日志集名称
	// - 通过[获取日志集列表](https://cloud.tencent.com/document/api/614/58624)获取日志集名称。
	LogsetName *string `json:"LogsetName,omitnil,omitempty" name:"LogsetName"`

	// 日志主题名称
	// - 通过[获取日志主题列表](https://cloud.tencent.com/document/product/614/56454)获取日志主题名称。
	TopicName *string `json:"TopicName,omitnil,omitempty" name:"TopicName"`

	// 自建k8s-节点文件配置信息,包括文件路径、名称及元数据相关信息。
	// 
	// - 详细参考 [HostFileInfo](https://cloud.tencent.com/document/api/614/56471#HostFileInfo) 信息。
	HostFile *HostFileInfo `json:"HostFile,omitnil,omitempty" name:"HostFile"`

	// 容器文件路径类型配置。
	ContainerFile *ContainerFileInfo `json:"ContainerFile,omitnil,omitempty" name:"ContainerFile"`

	// 自建k8s-容器标准输出信息，包括容器、命名空间等。
	// 
	// - 详细参考 [ContainerStdoutInfo](https://cloud.tencent.com/document/api/614/56471#ContainerStdoutInfo) 信息。
	ContainerStdout *ContainerStdoutInfo `json:"ContainerStdout,omitnil,omitempty" name:"ContainerStdout"`

	// 日志格式化方式，用于容器采集场景。
	// - stdout-docker-json：用于docker容器采集场景
	// - stdout-containerd：用于containerd容器采集场景
	//
	// Deprecated: LogFormat is deprecated.
	LogFormat *string `json:"LogFormat,omitnil,omitempty" name:"LogFormat"`

	// 提取规则，如果设置了ExtractRule，则必须设置LogType
	ExtractRule *ExtractRuleInfo `json:"ExtractRule,omitnil,omitempty" name:"ExtractRule"`

	// 采集黑名单路径列表
	ExcludePaths []*ExcludePathInfo `json:"ExcludePaths,omitnil,omitempty" name:"ExcludePaths"`

	// 组合解析采集规则，用于复杂场景下的日志采集。
	// - 取值参考：[使用组合解析提取模式采集日志
	// ](https://cloud.tencent.com/document/product/614/61310)
	UserDefineRule *string `json:"UserDefineRule,omitnil,omitempty" name:"UserDefineRule"`

	// 绑定的机器组ID
	// - 通过[获取机器组列表](https://cloud.tencent.com/document/api/614/56438)获取机器组Id。
	// - GroupId 与 GroupIds 选择其一即可，不可同时为空。
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// 绑定的机器组ID列表
	// - 通过[获取机器组列表](https://cloud.tencent.com/document/api/614/56438)获取机器组Id信息。
	// - GroupId 与 GroupIds 选择其一即可，不可同时为空。
	GroupIds []*string `json:"GroupIds,omitnil,omitempty" name:"GroupIds"`

	// 采集相关配置信息。详细参考 [CollectInfo](https://cloud.tencent.com/document/api/614/56471#CollectInfo) 信息。
	CollectInfos []*CollectInfo `json:"CollectInfos,omitnil,omitempty" name:"CollectInfos"`

	// 高级采集配置。 Json字符串， Key/Value定义为如下：
	// - ClsAgentFileTimeout(超时属性), 取值范围: 大于等于0的整数， 0为不超时
	// - ClsAgentMaxDepth(最大目录深度)，取值范围: 大于等于0的整数
	// - ClsAgentParseFailMerge(合并解析失败日志)，取值范围: true或false
	// - ClsAgentDefault(自定义默认值，无特殊含义，用于清空其他选项)，建议取值0
	AdvancedConfig *string `json:"AdvancedConfig,omitnil,omitempty" name:"AdvancedConfig"`
}

type CreateConfigExtraRequest struct {
	*tchttp.BaseRequest
	
	// 采集配置规程名称，最长63个字符，只能包含小写字符、数字及分隔符（“-”），且必须以小写字符开头，数字或小写字符结尾
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 日志主题id
	// - 通过[获取日志主题列表](https://cloud.tencent.com/document/product/614/56454)获取日志主题Id。
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 日志源类型。支持 container_stdout：容器标准输出；container_file：容器文件路径；host_file：节点文件路径。
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 采集的日志类型，默认为minimalist_log。支持以下类型：
	// - json_log代表：JSON-文件日志（详见[使用 JSON 提取模式采集日志](https://cloud.tencent.com/document/product/614/17419)）；
	// - delimiter_log代表：分隔符-文件日志（详见[使用分隔符提取模式采集日志](https://cloud.tencent.com/document/product/614/17420)）；
	// - minimalist_log代表：单行全文-文件日志（详见[使用单行全文提取模式采集日志](https://cloud.tencent.com/document/product/614/17421)）；
	// - fullregex_log代表：单行完全正则-文件日志（详见[使用单行-完全正则提取模式采集日志](https://cloud.tencent.com/document/product/614/52365)）；
	// - multiline_log代表：多行全文-文件日志（详见[使用多行全文提取模式采集日志](https://cloud.tencent.com/document/product/614/17422)）；
	// - multiline_fullregex_log代表：多行完全正则-文件日志（详见[使用多行-完全正则提取模式采集日志](https://cloud.tencent.com/document/product/614/52366)）；
	// - user_define_log代表：组合解析（适用于多格式嵌套的日志，详见[使用组合解析提取模式采集日志](https://cloud.tencent.com/document/product/614/61310)）。
	LogType *string `json:"LogType,omitnil,omitempty" name:"LogType"`

	// 采集配置标记。
	// - 目前只支持label_k8s，用于标记自建k8s集群使用的采集配置
	ConfigFlag *string `json:"ConfigFlag,omitnil,omitempty" name:"ConfigFlag"`

	// 日志集id
	// - 通过[获取日志集列表](https://cloud.tencent.com/document/api/614/58624)获取日志集Id。
	LogsetId *string `json:"LogsetId,omitnil,omitempty" name:"LogsetId"`

	// 日志集名称
	// - 通过[获取日志集列表](https://cloud.tencent.com/document/api/614/58624)获取日志集名称。
	LogsetName *string `json:"LogsetName,omitnil,omitempty" name:"LogsetName"`

	// 日志主题名称
	// - 通过[获取日志主题列表](https://cloud.tencent.com/document/product/614/56454)获取日志主题名称。
	TopicName *string `json:"TopicName,omitnil,omitempty" name:"TopicName"`

	// 自建k8s-节点文件配置信息,包括文件路径、名称及元数据相关信息。
	// 
	// - 详细参考 [HostFileInfo](https://cloud.tencent.com/document/api/614/56471#HostFileInfo) 信息。
	HostFile *HostFileInfo `json:"HostFile,omitnil,omitempty" name:"HostFile"`

	// 容器文件路径类型配置。
	ContainerFile *ContainerFileInfo `json:"ContainerFile,omitnil,omitempty" name:"ContainerFile"`

	// 自建k8s-容器标准输出信息，包括容器、命名空间等。
	// 
	// - 详细参考 [ContainerStdoutInfo](https://cloud.tencent.com/document/api/614/56471#ContainerStdoutInfo) 信息。
	ContainerStdout *ContainerStdoutInfo `json:"ContainerStdout,omitnil,omitempty" name:"ContainerStdout"`

	// 日志格式化方式，用于容器采集场景。
	// - stdout-docker-json：用于docker容器采集场景
	// - stdout-containerd：用于containerd容器采集场景
	LogFormat *string `json:"LogFormat,omitnil,omitempty" name:"LogFormat"`

	// 提取规则，如果设置了ExtractRule，则必须设置LogType
	ExtractRule *ExtractRuleInfo `json:"ExtractRule,omitnil,omitempty" name:"ExtractRule"`

	// 采集黑名单路径列表
	ExcludePaths []*ExcludePathInfo `json:"ExcludePaths,omitnil,omitempty" name:"ExcludePaths"`

	// 组合解析采集规则，用于复杂场景下的日志采集。
	// - 取值参考：[使用组合解析提取模式采集日志
	// ](https://cloud.tencent.com/document/product/614/61310)
	UserDefineRule *string `json:"UserDefineRule,omitnil,omitempty" name:"UserDefineRule"`

	// 绑定的机器组ID
	// - 通过[获取机器组列表](https://cloud.tencent.com/document/api/614/56438)获取机器组Id。
	// - GroupId 与 GroupIds 选择其一即可，不可同时为空。
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// 绑定的机器组ID列表
	// - 通过[获取机器组列表](https://cloud.tencent.com/document/api/614/56438)获取机器组Id信息。
	// - GroupId 与 GroupIds 选择其一即可，不可同时为空。
	GroupIds []*string `json:"GroupIds,omitnil,omitempty" name:"GroupIds"`

	// 采集相关配置信息。详细参考 [CollectInfo](https://cloud.tencent.com/document/api/614/56471#CollectInfo) 信息。
	CollectInfos []*CollectInfo `json:"CollectInfos,omitnil,omitempty" name:"CollectInfos"`

	// 高级采集配置。 Json字符串， Key/Value定义为如下：
	// - ClsAgentFileTimeout(超时属性), 取值范围: 大于等于0的整数， 0为不超时
	// - ClsAgentMaxDepth(最大目录深度)，取值范围: 大于等于0的整数
	// - ClsAgentParseFailMerge(合并解析失败日志)，取值范围: true或false
	// - ClsAgentDefault(自定义默认值，无特殊含义，用于清空其他选项)，建议取值0
	AdvancedConfig *string `json:"AdvancedConfig,omitnil,omitempty" name:"AdvancedConfig"`
}

func (r *CreateConfigExtraRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateConfigExtraRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Name")
	delete(f, "TopicId")
	delete(f, "Type")
	delete(f, "LogType")
	delete(f, "ConfigFlag")
	delete(f, "LogsetId")
	delete(f, "LogsetName")
	delete(f, "TopicName")
	delete(f, "HostFile")
	delete(f, "ContainerFile")
	delete(f, "ContainerStdout")
	delete(f, "LogFormat")
	delete(f, "ExtractRule")
	delete(f, "ExcludePaths")
	delete(f, "UserDefineRule")
	delete(f, "GroupId")
	delete(f, "GroupIds")
	delete(f, "CollectInfos")
	delete(f, "AdvancedConfig")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateConfigExtraRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateConfigExtraResponseParams struct {
	// 采集配置扩展信息ID
	ConfigExtraId *string `json:"ConfigExtraId,omitnil,omitempty" name:"ConfigExtraId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateConfigExtraResponse struct {
	*tchttp.BaseResponse
	Response *CreateConfigExtraResponseParams `json:"Response"`
}

func (r *CreateConfigExtraResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateConfigExtraResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateConfigRequestParams struct {
	// <p>采集配置名称- 名称中不得包含特殊字符&quot;|&quot;</p><p>名称最长255字符，超过截断</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>采集配置所属日志主题ID即TopicId</p><ul><li>通过<a href="https://cloud.tencent.com/document/product/614/56454">获取日志主题列表</a>获取日志主题Id。</li></ul>
	Output *string `json:"Output,omitnil,omitempty" name:"Output"`

	// <p>日志采集路径，包含文件名，支持多个路径，多个路径之间英文逗号分隔，文件采集情况下必填</p>
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`

	// <p>采集的日志类型，默认为minimalist_log。支持以下类型：</p><ul><li>json_log代表：JSON-文件日志（详见<a href="https://cloud.tencent.com/document/product/614/17419">使用 JSON 提取模式采集日志</a>）；</li><li>delimiter_log代表：分隔符-文件日志（详见<a href="https://cloud.tencent.com/document/product/614/17420">使用分隔符提取模式采集日志</a>）；</li><li>minimalist_log代表：单行全文-文件日志（详见<a href="https://cloud.tencent.com/document/product/614/17421">使用单行全文提取模式采集日志</a>）；</li><li>fullregex_log代表：单行完全正则-文件日志（详见<a href="https://cloud.tencent.com/document/product/614/52365">使用单行-完全正则提取模式采集日志</a>）；</li><li>multiline_log代表：多行全文-文件日志（详见<a href="https://cloud.tencent.com/document/product/614/17422">使用多行全文提取模式采集日志</a>）；</li><li>multiline_fullregex_log代表：多行完全正则-文件日志（详见<a href="https://cloud.tencent.com/document/product/614/52366">使用多行-完全正则提取模式采集日志</a>）；</li><li>user_define_log代表：组合解析（适用于多格式嵌套的日志，详见<a href="https://cloud.tencent.com/document/product/614/61310">使用组合解析提取模式采集日志</a>）；</li><li>service_syslog代表：syslog 采集（详见<a href="https://cloud.tencent.com/document/product/614/81454">采集 Syslog</a>）；</li><li>windows_event_log代表：Windows事件日志（详见<a href="https://cloud.tencent.com/document/product/614/96678">采集 Windows 事件日志</a>）。</li><li>journal_log代表：journal日志采集</li></ul>
	LogType *string `json:"LogType,omitnil,omitempty" name:"LogType"`

	// <p>提取规则，如果设置了ExtractRule，则必须设置LogType</p>
	ExtractRule *ExtractRuleInfo `json:"ExtractRule,omitnil,omitempty" name:"ExtractRule"`

	// <p>采集黑名单路径列表</p>
	ExcludePaths []*ExcludePathInfo `json:"ExcludePaths,omitnil,omitempty" name:"ExcludePaths"`

	// <p>用户自定义采集规则，Json格式序列化的字符串。当LogType为user_define_log时，必填。</p>
	UserDefineRule *string `json:"UserDefineRule,omitnil,omitempty" name:"UserDefineRule"`

	// <p>高级采集配置。 Json字符串， Key/Value定义为如下：</p><ul><li>ClsAgentFileTimeout(超时属性), 取值范围: 大于等于0的整数， 0为不超时</li><li>ClsAgentMaxDepth(最大目录深度)，取值范围: 大于等于0的整数</li><li>ClsAgentParseFailMerge(合并解析失败日志)，取值范围: true或false<br>样例：<br><code>{\&quot;ClsAgentFileTimeout\&quot;:0,\&quot;ClsAgentMaxDepth\&quot;:10,\&quot;ClsAgentParseFailMerge\&quot;:true}</code></li></ul><p>控制台默认占位值：<code>{\&quot;ClsAgentDefault\&quot;:0}</code></p>
	AdvancedConfig *string `json:"AdvancedConfig,omitnil,omitempty" name:"AdvancedConfig"`

	// <p>日志输入类型（<span style="color:red; font-weight:bold">注：windows场景必填且仅支持file和windows_event类型</span>）</p><ul><li>file: 文件类型采集</li><li>windows_event：windows事件采集</li><li>syslog：系统日志采集</li></ul>
	InputType *string `json:"InputType,omitnil,omitempty" name:"InputType"`
}

type CreateConfigRequest struct {
	*tchttp.BaseRequest
	
	// <p>采集配置名称- 名称中不得包含特殊字符&quot;|&quot;</p><p>名称最长255字符，超过截断</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>采集配置所属日志主题ID即TopicId</p><ul><li>通过<a href="https://cloud.tencent.com/document/product/614/56454">获取日志主题列表</a>获取日志主题Id。</li></ul>
	Output *string `json:"Output,omitnil,omitempty" name:"Output"`

	// <p>日志采集路径，包含文件名，支持多个路径，多个路径之间英文逗号分隔，文件采集情况下必填</p>
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`

	// <p>采集的日志类型，默认为minimalist_log。支持以下类型：</p><ul><li>json_log代表：JSON-文件日志（详见<a href="https://cloud.tencent.com/document/product/614/17419">使用 JSON 提取模式采集日志</a>）；</li><li>delimiter_log代表：分隔符-文件日志（详见<a href="https://cloud.tencent.com/document/product/614/17420">使用分隔符提取模式采集日志</a>）；</li><li>minimalist_log代表：单行全文-文件日志（详见<a href="https://cloud.tencent.com/document/product/614/17421">使用单行全文提取模式采集日志</a>）；</li><li>fullregex_log代表：单行完全正则-文件日志（详见<a href="https://cloud.tencent.com/document/product/614/52365">使用单行-完全正则提取模式采集日志</a>）；</li><li>multiline_log代表：多行全文-文件日志（详见<a href="https://cloud.tencent.com/document/product/614/17422">使用多行全文提取模式采集日志</a>）；</li><li>multiline_fullregex_log代表：多行完全正则-文件日志（详见<a href="https://cloud.tencent.com/document/product/614/52366">使用多行-完全正则提取模式采集日志</a>）；</li><li>user_define_log代表：组合解析（适用于多格式嵌套的日志，详见<a href="https://cloud.tencent.com/document/product/614/61310">使用组合解析提取模式采集日志</a>）；</li><li>service_syslog代表：syslog 采集（详见<a href="https://cloud.tencent.com/document/product/614/81454">采集 Syslog</a>）；</li><li>windows_event_log代表：Windows事件日志（详见<a href="https://cloud.tencent.com/document/product/614/96678">采集 Windows 事件日志</a>）。</li><li>journal_log代表：journal日志采集</li></ul>
	LogType *string `json:"LogType,omitnil,omitempty" name:"LogType"`

	// <p>提取规则，如果设置了ExtractRule，则必须设置LogType</p>
	ExtractRule *ExtractRuleInfo `json:"ExtractRule,omitnil,omitempty" name:"ExtractRule"`

	// <p>采集黑名单路径列表</p>
	ExcludePaths []*ExcludePathInfo `json:"ExcludePaths,omitnil,omitempty" name:"ExcludePaths"`

	// <p>用户自定义采集规则，Json格式序列化的字符串。当LogType为user_define_log时，必填。</p>
	UserDefineRule *string `json:"UserDefineRule,omitnil,omitempty" name:"UserDefineRule"`

	// <p>高级采集配置。 Json字符串， Key/Value定义为如下：</p><ul><li>ClsAgentFileTimeout(超时属性), 取值范围: 大于等于0的整数， 0为不超时</li><li>ClsAgentMaxDepth(最大目录深度)，取值范围: 大于等于0的整数</li><li>ClsAgentParseFailMerge(合并解析失败日志)，取值范围: true或false<br>样例：<br><code>{\&quot;ClsAgentFileTimeout\&quot;:0,\&quot;ClsAgentMaxDepth\&quot;:10,\&quot;ClsAgentParseFailMerge\&quot;:true}</code></li></ul><p>控制台默认占位值：<code>{\&quot;ClsAgentDefault\&quot;:0}</code></p>
	AdvancedConfig *string `json:"AdvancedConfig,omitnil,omitempty" name:"AdvancedConfig"`

	// <p>日志输入类型（<span style="color:red; font-weight:bold">注：windows场景必填且仅支持file和windows_event类型</span>）</p><ul><li>file: 文件类型采集</li><li>windows_event：windows事件采集</li><li>syslog：系统日志采集</li></ul>
	InputType *string `json:"InputType,omitnil,omitempty" name:"InputType"`
}

func (r *CreateConfigRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateConfigRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Name")
	delete(f, "Output")
	delete(f, "Path")
	delete(f, "LogType")
	delete(f, "ExtractRule")
	delete(f, "ExcludePaths")
	delete(f, "UserDefineRule")
	delete(f, "AdvancedConfig")
	delete(f, "InputType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateConfigRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateConfigResponseParams struct {
	// <p>采集配置ID</p>
	ConfigId *string `json:"ConfigId,omitnil,omitempty" name:"ConfigId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateConfigResponse struct {
	*tchttp.BaseResponse
	Response *CreateConfigResponseParams `json:"Response"`
}

func (r *CreateConfigResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateConfigResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateConsoleRequestParams struct {
	// <p>访问方式：public - 公网，internal - 内网</p>
	AccessMode []*string `json:"AccessMode,omitnil,omitempty" name:"AccessMode"`

	// <p>登录方式</p><p>枚举值：</p><ul><li>0： 账号密码鉴权</li><li>1： 匿名登录</li><li>2： 第三方认证登录</li></ul>
	LoginMode *uint64 `json:"LoginMode,omitnil,omitempty" name:"LoginMode"`

	// <p>自定义域名前缀</p>
	DomainPrefix *string `json:"DomainPrefix,omitnil,omitempty" name:"DomainPrefix"`

	// <p>用户账号信息</p><p>“账号密码鉴权”登录方式必传。<br>SecretId + SecretKey 或 RoleArn需要传其中一种。</p>
	Accounts []*ConsoleAccount `json:"Accounts,omitnil,omitempty" name:"Accounts"`

	// <p>匿名登录账号信息</p><p>“匿名登录”登录方式必传。<br>SecretId + SecretKey 或 RoleArn需要传其中一种。</p>
	AnonymousLogin *AnonymousLoginInfo `json:"AnonymousLogin,omitnil,omitempty" name:"AnonymousLogin"`

	// <p>内网类型，默认为0</p>
	IntranetType *uint64 `json:"IntranetType,omitnil,omitempty" name:"IntranetType"`

	// <p>内网地域</p>
	IntranetRegion *string `json:"IntranetRegion,omitnil,omitempty" name:"IntranetRegion"`

	// <p>内网私有网络VpcId</p>
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// <p>内网子网SubnetId</p>
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`

	// <p>Auth角色信息</p><p>“第三方认证登录”登录方式必传。<br>SecretId + SecretKey 或 RoleArn需要传其中一种。</p>
	AuthRoles []*AuthRoleInfo `json:"AuthRoles,omitnil,omitempty" name:"AuthRoles"`

	// <p>标签描述列表，通过指定该参数可以同时绑定标签到相应的日志主题。最大支持10个标签键值对，同一个资源只能绑定到同一个标签键下。</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>自定义隐藏参数</p>
	HideParams []*string `json:"HideParams,omitnil,omitempty" name:"HideParams"`

	// <p>访问控制规则</p><p>“第三方认证登录”登录方式必传 AccessMode: internal &amp;&amp; Action: ACCEPT 规则</p>
	AccessControlRules []*AccessControlRule `json:"AccessControlRules,omitnil,omitempty" name:"AccessControlRules"`

	// <p>备注</p>
	Remarks *string `json:"Remarks,omitnil,omitempty" name:"Remarks"`

	// <p>自定义显示菜单</p>
	Menus []*string `json:"Menus,omitnil,omitempty" name:"Menus"`
}

type CreateConsoleRequest struct {
	*tchttp.BaseRequest
	
	// <p>访问方式：public - 公网，internal - 内网</p>
	AccessMode []*string `json:"AccessMode,omitnil,omitempty" name:"AccessMode"`

	// <p>登录方式</p><p>枚举值：</p><ul><li>0： 账号密码鉴权</li><li>1： 匿名登录</li><li>2： 第三方认证登录</li></ul>
	LoginMode *uint64 `json:"LoginMode,omitnil,omitempty" name:"LoginMode"`

	// <p>自定义域名前缀</p>
	DomainPrefix *string `json:"DomainPrefix,omitnil,omitempty" name:"DomainPrefix"`

	// <p>用户账号信息</p><p>“账号密码鉴权”登录方式必传。<br>SecretId + SecretKey 或 RoleArn需要传其中一种。</p>
	Accounts []*ConsoleAccount `json:"Accounts,omitnil,omitempty" name:"Accounts"`

	// <p>匿名登录账号信息</p><p>“匿名登录”登录方式必传。<br>SecretId + SecretKey 或 RoleArn需要传其中一种。</p>
	AnonymousLogin *AnonymousLoginInfo `json:"AnonymousLogin,omitnil,omitempty" name:"AnonymousLogin"`

	// <p>内网类型，默认为0</p>
	IntranetType *uint64 `json:"IntranetType,omitnil,omitempty" name:"IntranetType"`

	// <p>内网地域</p>
	IntranetRegion *string `json:"IntranetRegion,omitnil,omitempty" name:"IntranetRegion"`

	// <p>内网私有网络VpcId</p>
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// <p>内网子网SubnetId</p>
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`

	// <p>Auth角色信息</p><p>“第三方认证登录”登录方式必传。<br>SecretId + SecretKey 或 RoleArn需要传其中一种。</p>
	AuthRoles []*AuthRoleInfo `json:"AuthRoles,omitnil,omitempty" name:"AuthRoles"`

	// <p>标签描述列表，通过指定该参数可以同时绑定标签到相应的日志主题。最大支持10个标签键值对，同一个资源只能绑定到同一个标签键下。</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>自定义隐藏参数</p>
	HideParams []*string `json:"HideParams,omitnil,omitempty" name:"HideParams"`

	// <p>访问控制规则</p><p>“第三方认证登录”登录方式必传 AccessMode: internal &amp;&amp; Action: ACCEPT 规则</p>
	AccessControlRules []*AccessControlRule `json:"AccessControlRules,omitnil,omitempty" name:"AccessControlRules"`

	// <p>备注</p>
	Remarks *string `json:"Remarks,omitnil,omitempty" name:"Remarks"`

	// <p>自定义显示菜单</p>
	Menus []*string `json:"Menus,omitnil,omitempty" name:"Menus"`
}

func (r *CreateConsoleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateConsoleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "AccessMode")
	delete(f, "LoginMode")
	delete(f, "DomainPrefix")
	delete(f, "Accounts")
	delete(f, "AnonymousLogin")
	delete(f, "IntranetType")
	delete(f, "IntranetRegion")
	delete(f, "VpcId")
	delete(f, "SubnetId")
	delete(f, "AuthRoles")
	delete(f, "Tags")
	delete(f, "HideParams")
	delete(f, "AccessControlRules")
	delete(f, "Remarks")
	delete(f, "Menus")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateConsoleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateConsoleResponseParams struct {
	// <p>DataSight控制台Id</p>
	ConsoleId *string `json:"ConsoleId,omitnil,omitempty" name:"ConsoleId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateConsoleResponse struct {
	*tchttp.BaseResponse
	Response *CreateConsoleResponseParams `json:"Response"`
}

func (r *CreateConsoleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateConsoleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateConsoleSharingRequestParams struct {
	// 免密分享配置
	SharingConfig *ConsoleSharingConfig `json:"SharingConfig,omitnil,omitempty" name:"SharingConfig"`
}

type CreateConsoleSharingRequest struct {
	*tchttp.BaseRequest
	
	// 免密分享配置
	SharingConfig *ConsoleSharingConfig `json:"SharingConfig,omitnil,omitempty" name:"SharingConfig"`
}

func (r *CreateConsoleSharingRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateConsoleSharingRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "SharingConfig")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateConsoleSharingRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateConsoleSharingResponseParams struct {
	// 免密分享链接
	SharingUrl *string `json:"SharingUrl,omitnil,omitempty" name:"SharingUrl"`

	// 免密分享链接ID
	SharingId *string `json:"SharingId,omitnil,omitempty" name:"SharingId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateConsoleSharingResponse struct {
	*tchttp.BaseResponse
	Response *CreateConsoleSharingResponseParams `json:"Response"`
}

func (r *CreateConsoleSharingResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateConsoleSharingResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateConsumerGroupRequestParams struct {
	// 创建的消费者组标识
	// 限制： 字母数字下划线，不允许数字开头，长度限制256
	ConsumerGroup *string `json:"ConsumerGroup,omitnil,omitempty" name:"ConsumerGroup"`

	// 消费者心跳超时时间（秒）
	Timeout *uint64 `json:"Timeout,omitnil,omitempty" name:"Timeout"`

	// 创建的消费者组包含的日志主题列表
	Topics []*string `json:"Topics,omitnil,omitempty" name:"Topics"`

	// 日志集Id（日志主题所属的日志集）
	LogsetId *string `json:"LogsetId,omitnil,omitempty" name:"LogsetId"`
}

type CreateConsumerGroupRequest struct {
	*tchttp.BaseRequest
	
	// 创建的消费者组标识
	// 限制： 字母数字下划线，不允许数字开头，长度限制256
	ConsumerGroup *string `json:"ConsumerGroup,omitnil,omitempty" name:"ConsumerGroup"`

	// 消费者心跳超时时间（秒）
	Timeout *uint64 `json:"Timeout,omitnil,omitempty" name:"Timeout"`

	// 创建的消费者组包含的日志主题列表
	Topics []*string `json:"Topics,omitnil,omitempty" name:"Topics"`

	// 日志集Id（日志主题所属的日志集）
	LogsetId *string `json:"LogsetId,omitnil,omitempty" name:"LogsetId"`
}

func (r *CreateConsumerGroupRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateConsumerGroupRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ConsumerGroup")
	delete(f, "Timeout")
	delete(f, "Topics")
	delete(f, "LogsetId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateConsumerGroupRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateConsumerGroupResponseParams struct {
	// 消费组标识
	ConsumerGroup *string `json:"ConsumerGroup,omitnil,omitempty" name:"ConsumerGroup"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateConsumerGroupResponse struct {
	*tchttp.BaseResponse
	Response *CreateConsumerGroupResponseParams `json:"Response"`
}

func (r *CreateConsumerGroupResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateConsumerGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateConsumerRequestParams struct {
	// <p>投递任务绑定的日志主题Id。</p><ul><li>通过 <a href="https://cloud.tencent.com/document/product/614/56454">获取日志主题列表</a> 获取日志主题Id。</li><li>通过 <a href="https://cloud.tencent.com/document/product/614/56456">创建日志主题</a> 获取日志主题Id。</li></ul>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>是否投递日志的元数据信息，默认为 true。<br>当NeedContent为true时：字段Content有效。<br>当NeedContent为false时：字段Content无效。</p>
	NeedContent *bool `json:"NeedContent,omitnil,omitempty" name:"NeedContent"`

	// <p>如果需要投递元数据信息，元数据信息的描述</p>
	Content *ConsumerContent `json:"Content,omitnil,omitempty" name:"Content"`

	// <p>CKafka的描述</p>
	Ckafka *Ckafka `json:"Ckafka,omitnil,omitempty" name:"Ckafka"`

	// <p>投递时压缩方式，取值0，2，3。[0：NONE；2：SNAPPY；3：LZ4]</p>
	Compression *int64 `json:"Compression,omitnil,omitempty" name:"Compression"`

	// <p>角色访问描述名 <a href="https://cloud.tencent.com/document/product/598/19381">创建角色</a></p>
	RoleArn *string `json:"RoleArn,omitnil,omitempty" name:"RoleArn"`

	// <p>外部ID</p>
	ExternalId *string `json:"ExternalId,omitnil,omitempty" name:"ExternalId"`

	// <p>高级配置项</p>
	AdvancedConfig *AdvancedConsumerConfiguration `json:"AdvancedConfig,omitnil,omitempty" name:"AdvancedConfig"`

	// <p>日志预过滤-数据写入 ckafka 的原始数据进行预过滤处理</p>
	DSLFilter *string `json:"DSLFilter,omitnil,omitempty" name:"DSLFilter"`
}

type CreateConsumerRequest struct {
	*tchttp.BaseRequest
	
	// <p>投递任务绑定的日志主题Id。</p><ul><li>通过 <a href="https://cloud.tencent.com/document/product/614/56454">获取日志主题列表</a> 获取日志主题Id。</li><li>通过 <a href="https://cloud.tencent.com/document/product/614/56456">创建日志主题</a> 获取日志主题Id。</li></ul>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>是否投递日志的元数据信息，默认为 true。<br>当NeedContent为true时：字段Content有效。<br>当NeedContent为false时：字段Content无效。</p>
	NeedContent *bool `json:"NeedContent,omitnil,omitempty" name:"NeedContent"`

	// <p>如果需要投递元数据信息，元数据信息的描述</p>
	Content *ConsumerContent `json:"Content,omitnil,omitempty" name:"Content"`

	// <p>CKafka的描述</p>
	Ckafka *Ckafka `json:"Ckafka,omitnil,omitempty" name:"Ckafka"`

	// <p>投递时压缩方式，取值0，2，3。[0：NONE；2：SNAPPY；3：LZ4]</p>
	Compression *int64 `json:"Compression,omitnil,omitempty" name:"Compression"`

	// <p>角色访问描述名 <a href="https://cloud.tencent.com/document/product/598/19381">创建角色</a></p>
	RoleArn *string `json:"RoleArn,omitnil,omitempty" name:"RoleArn"`

	// <p>外部ID</p>
	ExternalId *string `json:"ExternalId,omitnil,omitempty" name:"ExternalId"`

	// <p>高级配置项</p>
	AdvancedConfig *AdvancedConsumerConfiguration `json:"AdvancedConfig,omitnil,omitempty" name:"AdvancedConfig"`

	// <p>日志预过滤-数据写入 ckafka 的原始数据进行预过滤处理</p>
	DSLFilter *string `json:"DSLFilter,omitnil,omitempty" name:"DSLFilter"`
}

func (r *CreateConsumerRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateConsumerRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TopicId")
	delete(f, "NeedContent")
	delete(f, "Content")
	delete(f, "Ckafka")
	delete(f, "Compression")
	delete(f, "RoleArn")
	delete(f, "ExternalId")
	delete(f, "AdvancedConfig")
	delete(f, "DSLFilter")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateConsumerRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateConsumerResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateConsumerResponse struct {
	*tchttp.BaseResponse
	Response *CreateConsumerResponseParams `json:"Response"`
}

func (r *CreateConsumerResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateConsumerResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateCosRechargeRequestParams struct {
	// 日志主题Id。
	// 
	// - 通过[获取日志主题列表](https://cloud.tencent.com/document/product/614/56454)获取日志主题Id。
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 日志集Id。
	// 
	// - 通过[获取日志集列表](https://cloud.tencent.com/document/product/614/58624)获取日志集Id。
	LogsetId *string `json:"LogsetId,omitnil,omitempty" name:"LogsetId"`

	// COS导入任务名称,最大支持128个字节。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// COS存储桶，详见产品支持的[存储桶命名规范](https://cloud.tencent.com/document/product/436/13312)。	
	// 
	// - 通过[GET Service（List Buckets）](https://cloud.tencent.com/document/product/436/8291)获取COS存储桶。
	Bucket *string `json:"Bucket,omitnil,omitempty" name:"Bucket"`

	// COS存储桶所在地域，详见产品支持的[地域列表](https://cloud.tencent.com/document/product/436/6224)。
	BucketRegion *string `json:"BucketRegion,omitnil,omitempty" name:"BucketRegion"`

	// 采集的日志类型，json_log代表json格式日志，delimiter_log代表分隔符格式日志，minimalist_log代表单行全文；
	// 默认为minimalist_log
	LogType *string `json:"LogType,omitnil,omitempty" name:"LogType"`

	// COS文件所在文件夹的前缀。默认为空，投递存储桶下所有的文件。
	Prefix *string `json:"Prefix,omitnil,omitempty" name:"Prefix"`

	// supported: "", "gzip", "lzop", "snappy"。默认空，不压缩。
	Compress *string `json:"Compress,omitnil,omitempty" name:"Compress"`

	// 提取规则，如果设置了ExtractRule，则必须设置LogType
	ExtractRuleInfo *ExtractRuleInfo `json:"ExtractRuleInfo,omitnil,omitempty" name:"ExtractRuleInfo"`

	// COS导入任务类型。1：一次性导入任务；2：持续性导入任务。默认为1：一次性导入任务
	TaskType *uint64 `json:"TaskType,omitnil,omitempty" name:"TaskType"`

	// 元数据。
	Metadata []*string `json:"Metadata,omitnil,omitempty" name:"Metadata"`
}

type CreateCosRechargeRequest struct {
	*tchttp.BaseRequest
	
	// 日志主题Id。
	// 
	// - 通过[获取日志主题列表](https://cloud.tencent.com/document/product/614/56454)获取日志主题Id。
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 日志集Id。
	// 
	// - 通过[获取日志集列表](https://cloud.tencent.com/document/product/614/58624)获取日志集Id。
	LogsetId *string `json:"LogsetId,omitnil,omitempty" name:"LogsetId"`

	// COS导入任务名称,最大支持128个字节。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// COS存储桶，详见产品支持的[存储桶命名规范](https://cloud.tencent.com/document/product/436/13312)。	
	// 
	// - 通过[GET Service（List Buckets）](https://cloud.tencent.com/document/product/436/8291)获取COS存储桶。
	Bucket *string `json:"Bucket,omitnil,omitempty" name:"Bucket"`

	// COS存储桶所在地域，详见产品支持的[地域列表](https://cloud.tencent.com/document/product/436/6224)。
	BucketRegion *string `json:"BucketRegion,omitnil,omitempty" name:"BucketRegion"`

	// 采集的日志类型，json_log代表json格式日志，delimiter_log代表分隔符格式日志，minimalist_log代表单行全文；
	// 默认为minimalist_log
	LogType *string `json:"LogType,omitnil,omitempty" name:"LogType"`

	// COS文件所在文件夹的前缀。默认为空，投递存储桶下所有的文件。
	Prefix *string `json:"Prefix,omitnil,omitempty" name:"Prefix"`

	// supported: "", "gzip", "lzop", "snappy"。默认空，不压缩。
	Compress *string `json:"Compress,omitnil,omitempty" name:"Compress"`

	// 提取规则，如果设置了ExtractRule，则必须设置LogType
	ExtractRuleInfo *ExtractRuleInfo `json:"ExtractRuleInfo,omitnil,omitempty" name:"ExtractRuleInfo"`

	// COS导入任务类型。1：一次性导入任务；2：持续性导入任务。默认为1：一次性导入任务
	TaskType *uint64 `json:"TaskType,omitnil,omitempty" name:"TaskType"`

	// 元数据。
	Metadata []*string `json:"Metadata,omitnil,omitempty" name:"Metadata"`
}

func (r *CreateCosRechargeRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateCosRechargeRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TopicId")
	delete(f, "LogsetId")
	delete(f, "Name")
	delete(f, "Bucket")
	delete(f, "BucketRegion")
	delete(f, "LogType")
	delete(f, "Prefix")
	delete(f, "Compress")
	delete(f, "ExtractRuleInfo")
	delete(f, "TaskType")
	delete(f, "Metadata")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateCosRechargeRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateCosRechargeResponseParams struct {
	// COS导入任务id
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateCosRechargeResponse struct {
	*tchttp.BaseResponse
	Response *CreateCosRechargeResponseParams `json:"Response"`
}

func (r *CreateCosRechargeResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateCosRechargeResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateDashboardRequestParams struct {
	// 仪表盘名称
	DashboardName *string `json:"DashboardName,omitnil,omitempty" name:"DashboardName"`

	// 仪表盘配置数据
	Data *string `json:"Data,omitnil,omitempty" name:"Data"`

	// 标签描述列表，通过指定该参数可以同时绑定标签到相应的日志主题。最大支持10个标签键值对，同一个资源只能绑定到同一个标签键下。
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`
}

type CreateDashboardRequest struct {
	*tchttp.BaseRequest
	
	// 仪表盘名称
	DashboardName *string `json:"DashboardName,omitnil,omitempty" name:"DashboardName"`

	// 仪表盘配置数据
	Data *string `json:"Data,omitnil,omitempty" name:"Data"`

	// 标签描述列表，通过指定该参数可以同时绑定标签到相应的日志主题。最大支持10个标签键值对，同一个资源只能绑定到同一个标签键下。
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`
}

func (r *CreateDashboardRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateDashboardRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DashboardName")
	delete(f, "Data")
	delete(f, "Tags")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateDashboardRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateDashboardResponseParams struct {
	// 仪表盘id
	DashboardId *string `json:"DashboardId,omitnil,omitempty" name:"DashboardId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateDashboardResponse struct {
	*tchttp.BaseResponse
	Response *CreateDashboardResponseParams `json:"Response"`
}

func (r *CreateDashboardResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateDashboardResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateDashboardSubscribeRequestParams struct {
	// 仪表盘订阅名称。
	// 输入限制：
	// - 不能为空
	// - 长度不能超过128字节
	// - 不能包含字符'|'
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 仪表盘Id。
	// - 通过[获取仪表盘](https://cloud.tencent.com/document/product/614/95636)获取仪表盘Id。
	DashboardId *string `json:"DashboardId,omitnil,omitempty" name:"DashboardId"`

	// 订阅时间cron表达式，格式为：{秒数} {分钟} {小时} {日期} {月份} {星期}；（有效数据为：{分钟} {小时} {日期} {月份} {星期}）。
	// - {秒数} 取值范围： 0 ~ 59 
	// - {分钟} 取值范围： 0 ~ 59 
	// - {小时} 取值范围： 0 ~ 23 
	// - {日期} 取值范围： 1 ~ 31 AND (dayOfMonth最后一天： L) 
	// - {月份} 取值范围： 1 ~ 12 
	// - {星期} 取值范围： 0 ~ 6 【0:星期日， 6星期六】
	Cron *string `json:"Cron,omitnil,omitempty" name:"Cron"`

	// 仪表盘订阅数据。
	SubscribeData *DashboardSubscribeData `json:"SubscribeData,omitnil,omitempty" name:"SubscribeData"`
}

type CreateDashboardSubscribeRequest struct {
	*tchttp.BaseRequest
	
	// 仪表盘订阅名称。
	// 输入限制：
	// - 不能为空
	// - 长度不能超过128字节
	// - 不能包含字符'|'
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 仪表盘Id。
	// - 通过[获取仪表盘](https://cloud.tencent.com/document/product/614/95636)获取仪表盘Id。
	DashboardId *string `json:"DashboardId,omitnil,omitempty" name:"DashboardId"`

	// 订阅时间cron表达式，格式为：{秒数} {分钟} {小时} {日期} {月份} {星期}；（有效数据为：{分钟} {小时} {日期} {月份} {星期}）。
	// - {秒数} 取值范围： 0 ~ 59 
	// - {分钟} 取值范围： 0 ~ 59 
	// - {小时} 取值范围： 0 ~ 23 
	// - {日期} 取值范围： 1 ~ 31 AND (dayOfMonth最后一天： L) 
	// - {月份} 取值范围： 1 ~ 12 
	// - {星期} 取值范围： 0 ~ 6 【0:星期日， 6星期六】
	Cron *string `json:"Cron,omitnil,omitempty" name:"Cron"`

	// 仪表盘订阅数据。
	SubscribeData *DashboardSubscribeData `json:"SubscribeData,omitnil,omitempty" name:"SubscribeData"`
}

func (r *CreateDashboardSubscribeRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateDashboardSubscribeRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Name")
	delete(f, "DashboardId")
	delete(f, "Cron")
	delete(f, "SubscribeData")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateDashboardSubscribeRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateDashboardSubscribeResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateDashboardSubscribeResponse struct {
	*tchttp.BaseResponse
	Response *CreateDashboardSubscribeResponseParams `json:"Response"`
}

func (r *CreateDashboardSubscribeResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateDashboardSubscribeResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateDataTransformRequestParams struct {
	// 任务类型. 1: 指定主题；2:动态创建。详情请参考[创建加工任务文档](https://cloud.tencent.com/document/product/614/63940)。
	FuncType *int64 `json:"FuncType,omitnil,omitempty" name:"FuncType"`

	// 日志主题ID
	// - 通过[获取日志主题列表](https://cloud.tencent.com/document/product/614/56454)获取日志主题Id。
	SrcTopicId *string `json:"SrcTopicId,omitnil,omitempty" name:"SrcTopicId"`

	// 加工任务名称
	// 名称限制
	// - 不能为空字符串
	// - 不能包含字符'|'
	// - 最长128 个字符
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 加工语句。 当FuncType为2时，EtlContent必须使用[log_auto_output](https://cloud.tencent.com/document/product/614/70733#b3c58797-4825-4807-bef4-68106e25024f) 
	// 
	// 其他参考文档：
	// 
	// - [创建加工任务](https://cloud.tencent.com/document/product/614/63940) 
	// -  [函数总览](https://cloud.tencent.com/document/product/614/70395)
	EtlContent *string `json:"EtlContent,omitnil,omitempty" name:"EtlContent"`

	// 加工类型。
	// 1：使用源日志主题中的随机数据，进行加工预览；2：使用用户自定义测试数据，进行加工预览；3：创建真实加工任务。
	TaskType *int64 `json:"TaskType,omitnil,omitempty" name:"TaskType"`

	// 加工任务目标topic_id以及别名,当FuncType=1时，该参数必填，当FuncType=2时，无需填写。
	// 目标topic_id，通过[获取日志主题列表](https://cloud.tencent.com/document/product/614/56454)获取日志主题Id。
	// 别名限制 1.不能为空字符串，2. 不能包含字符'|'。
	DstResources []*DataTransformResouceInfo `json:"DstResources,omitnil,omitempty" name:"DstResources"`

	// 任务启动状态.   默认为1:开启,  2:关闭
	EnableFlag *int64 `json:"EnableFlag,omitnil,omitempty" name:"EnableFlag"`

	// 用于预览加工结果的测试数据
	// 目标日志主题ID通过[获取日志主题列表](https://cloud.tencent.com/document/product/614/56454)获取日志主题Id。
	PreviewLogStatistics []*PreviewLogStatistic `json:"PreviewLogStatistics,omitnil,omitempty" name:"PreviewLogStatistics"`

	// 当FuncType为2时，动态创建的日志集、日志主题的个数超出产品规格限制是否丢弃数据， 默认为false。
	// 
	// false：创建兜底日志集、日志主题并将日志写入兜底主题；
	// true：丢弃日志数据。
	BackupGiveUpData *bool `json:"BackupGiveUpData,omitnil,omitempty" name:"BackupGiveUpData"`

	// 是否开启投递服务日志。1：关闭，2：开启。
	HasServicesLog *uint64 `json:"HasServicesLog,omitnil,omitempty" name:"HasServicesLog"`

	// 数据加工类型。0：标准加工任务； 1：前置加工任务。前置加工任务将采集的日志处理完成后，再写入日志主题。
	DataTransformType *uint64 `json:"DataTransformType,omitnil,omitempty" name:"DataTransformType"`

	// 保留失败日志状态，1:不保留(默认)，2:保留。
	KeepFailureLog *uint64 `json:"KeepFailureLog,omitnil,omitempty" name:"KeepFailureLog"`

	// 失败日志的字段名称
	FailureLogKey *string `json:"FailureLogKey,omitnil,omitempty" name:"FailureLogKey"`

	// 指定加工数据的开始时间, 秒级时间戳。
	//  - 日志主题生命周期内的任意时间范围，如果超出了生命周期,只处理生命周期内有数据的部分。
	ProcessFromTimestamp *uint64 `json:"ProcessFromTimestamp,omitnil,omitempty" name:"ProcessFromTimestamp"`

	// 指定加工数据的结束时间，秒级时间戳。
	// 
	// -  不可指定未来的时间
	// -  不填则表示持续执行
	ProcessToTimestamp *uint64 `json:"ProcessToTimestamp,omitnil,omitempty" name:"ProcessToTimestamp"`

	// 对已经创建的并且使用了关联外部数据库能力的任务预览（TaskType 为 1 或 2）时，该值必传
	// 数据加工任务ID- 通过[获取数据加工任务列表基本信息](https://cloud.tencent.com/document/product/614/72182)获取数据加工任务Id。
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 关联的数据源信息
	DataTransformSqlDataSources []*DataTransformSqlDataSource `json:"DataTransformSqlDataSources,omitnil,omitempty" name:"DataTransformSqlDataSources"`

	// 设置的环境变量
	EnvInfos []*EnvInfo `json:"EnvInfos,omitnil,omitempty" name:"EnvInfos"`
}

type CreateDataTransformRequest struct {
	*tchttp.BaseRequest
	
	// 任务类型. 1: 指定主题；2:动态创建。详情请参考[创建加工任务文档](https://cloud.tencent.com/document/product/614/63940)。
	FuncType *int64 `json:"FuncType,omitnil,omitempty" name:"FuncType"`

	// 日志主题ID
	// - 通过[获取日志主题列表](https://cloud.tencent.com/document/product/614/56454)获取日志主题Id。
	SrcTopicId *string `json:"SrcTopicId,omitnil,omitempty" name:"SrcTopicId"`

	// 加工任务名称
	// 名称限制
	// - 不能为空字符串
	// - 不能包含字符'|'
	// - 最长128 个字符
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 加工语句。 当FuncType为2时，EtlContent必须使用[log_auto_output](https://cloud.tencent.com/document/product/614/70733#b3c58797-4825-4807-bef4-68106e25024f) 
	// 
	// 其他参考文档：
	// 
	// - [创建加工任务](https://cloud.tencent.com/document/product/614/63940) 
	// -  [函数总览](https://cloud.tencent.com/document/product/614/70395)
	EtlContent *string `json:"EtlContent,omitnil,omitempty" name:"EtlContent"`

	// 加工类型。
	// 1：使用源日志主题中的随机数据，进行加工预览；2：使用用户自定义测试数据，进行加工预览；3：创建真实加工任务。
	TaskType *int64 `json:"TaskType,omitnil,omitempty" name:"TaskType"`

	// 加工任务目标topic_id以及别名,当FuncType=1时，该参数必填，当FuncType=2时，无需填写。
	// 目标topic_id，通过[获取日志主题列表](https://cloud.tencent.com/document/product/614/56454)获取日志主题Id。
	// 别名限制 1.不能为空字符串，2. 不能包含字符'|'。
	DstResources []*DataTransformResouceInfo `json:"DstResources,omitnil,omitempty" name:"DstResources"`

	// 任务启动状态.   默认为1:开启,  2:关闭
	EnableFlag *int64 `json:"EnableFlag,omitnil,omitempty" name:"EnableFlag"`

	// 用于预览加工结果的测试数据
	// 目标日志主题ID通过[获取日志主题列表](https://cloud.tencent.com/document/product/614/56454)获取日志主题Id。
	PreviewLogStatistics []*PreviewLogStatistic `json:"PreviewLogStatistics,omitnil,omitempty" name:"PreviewLogStatistics"`

	// 当FuncType为2时，动态创建的日志集、日志主题的个数超出产品规格限制是否丢弃数据， 默认为false。
	// 
	// false：创建兜底日志集、日志主题并将日志写入兜底主题；
	// true：丢弃日志数据。
	BackupGiveUpData *bool `json:"BackupGiveUpData,omitnil,omitempty" name:"BackupGiveUpData"`

	// 是否开启投递服务日志。1：关闭，2：开启。
	HasServicesLog *uint64 `json:"HasServicesLog,omitnil,omitempty" name:"HasServicesLog"`

	// 数据加工类型。0：标准加工任务； 1：前置加工任务。前置加工任务将采集的日志处理完成后，再写入日志主题。
	DataTransformType *uint64 `json:"DataTransformType,omitnil,omitempty" name:"DataTransformType"`

	// 保留失败日志状态，1:不保留(默认)，2:保留。
	KeepFailureLog *uint64 `json:"KeepFailureLog,omitnil,omitempty" name:"KeepFailureLog"`

	// 失败日志的字段名称
	FailureLogKey *string `json:"FailureLogKey,omitnil,omitempty" name:"FailureLogKey"`

	// 指定加工数据的开始时间, 秒级时间戳。
	//  - 日志主题生命周期内的任意时间范围，如果超出了生命周期,只处理生命周期内有数据的部分。
	ProcessFromTimestamp *uint64 `json:"ProcessFromTimestamp,omitnil,omitempty" name:"ProcessFromTimestamp"`

	// 指定加工数据的结束时间，秒级时间戳。
	// 
	// -  不可指定未来的时间
	// -  不填则表示持续执行
	ProcessToTimestamp *uint64 `json:"ProcessToTimestamp,omitnil,omitempty" name:"ProcessToTimestamp"`

	// 对已经创建的并且使用了关联外部数据库能力的任务预览（TaskType 为 1 或 2）时，该值必传
	// 数据加工任务ID- 通过[获取数据加工任务列表基本信息](https://cloud.tencent.com/document/product/614/72182)获取数据加工任务Id。
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 关联的数据源信息
	DataTransformSqlDataSources []*DataTransformSqlDataSource `json:"DataTransformSqlDataSources,omitnil,omitempty" name:"DataTransformSqlDataSources"`

	// 设置的环境变量
	EnvInfos []*EnvInfo `json:"EnvInfos,omitnil,omitempty" name:"EnvInfos"`
}

func (r *CreateDataTransformRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateDataTransformRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "FuncType")
	delete(f, "SrcTopicId")
	delete(f, "Name")
	delete(f, "EtlContent")
	delete(f, "TaskType")
	delete(f, "DstResources")
	delete(f, "EnableFlag")
	delete(f, "PreviewLogStatistics")
	delete(f, "BackupGiveUpData")
	delete(f, "HasServicesLog")
	delete(f, "DataTransformType")
	delete(f, "KeepFailureLog")
	delete(f, "FailureLogKey")
	delete(f, "ProcessFromTimestamp")
	delete(f, "ProcessToTimestamp")
	delete(f, "TaskId")
	delete(f, "DataTransformSqlDataSources")
	delete(f, "EnvInfos")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateDataTransformRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateDataTransformResponseParams struct {
	// 任务id
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateDataTransformResponse struct {
	*tchttp.BaseResponse
	Response *CreateDataTransformResponseParams `json:"Response"`
}

func (r *CreateDataTransformResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateDataTransformResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateDeliverCloudFunctionRequestParams struct {
	// 投递规则属于的TopicId。
	// - 通过 [获取日志主题列表](https://cloud.tencent.com/document/product/614/56454) 获取日志主题Id。
	// - 通过 [创建日志主题](https://cloud.tencent.com/document/product/614/56456) 获取日志主题Id。
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 投递的云函数名字。仅支持[事件函数](https://cloud.tencent.com/document/product/583/9694#scf-.E4.BA.8B.E4.BB.B6.E5.87.BD.E6.95.B0) （[函数类型选型](https://cloud.tencent.com/document/product/583/73483)）
	// 通过 [获取函数列表](https://cloud.tencent.com/document/product/583/18582) 获取函数信息。
	FunctionName *string `json:"FunctionName,omitnil,omitempty" name:"FunctionName"`

	// 命名空间。参考 [命名空间管理](https://cloud.tencent.com/document/product/583/35913)
	// - 通过 [列出命名空间列表](https://cloud.tencent.com/document/product/583/37158) 获取Name。
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// 函数版本。
	// - 通过 [查询函数版本 ](https://cloud.tencent.com/document/product/583/37162) 获取函数版本。
	Qualifier *string `json:"Qualifier,omitnil,omitempty" name:"Qualifier"`

	// 投递最长等待时间，单位：秒。 默认：60
	Timeout *uint64 `json:"Timeout,omitnil,omitempty" name:"Timeout"`

	// 投递最大消息数。默认为100。支持范围[1,10000]
	MaxMsgNum *uint64 `json:"MaxMsgNum,omitnil,omitempty" name:"MaxMsgNum"`
}

type CreateDeliverCloudFunctionRequest struct {
	*tchttp.BaseRequest
	
	// 投递规则属于的TopicId。
	// - 通过 [获取日志主题列表](https://cloud.tencent.com/document/product/614/56454) 获取日志主题Id。
	// - 通过 [创建日志主题](https://cloud.tencent.com/document/product/614/56456) 获取日志主题Id。
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 投递的云函数名字。仅支持[事件函数](https://cloud.tencent.com/document/product/583/9694#scf-.E4.BA.8B.E4.BB.B6.E5.87.BD.E6.95.B0) （[函数类型选型](https://cloud.tencent.com/document/product/583/73483)）
	// 通过 [获取函数列表](https://cloud.tencent.com/document/product/583/18582) 获取函数信息。
	FunctionName *string `json:"FunctionName,omitnil,omitempty" name:"FunctionName"`

	// 命名空间。参考 [命名空间管理](https://cloud.tencent.com/document/product/583/35913)
	// - 通过 [列出命名空间列表](https://cloud.tencent.com/document/product/583/37158) 获取Name。
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// 函数版本。
	// - 通过 [查询函数版本 ](https://cloud.tencent.com/document/product/583/37162) 获取函数版本。
	Qualifier *string `json:"Qualifier,omitnil,omitempty" name:"Qualifier"`

	// 投递最长等待时间，单位：秒。 默认：60
	Timeout *uint64 `json:"Timeout,omitnil,omitempty" name:"Timeout"`

	// 投递最大消息数。默认为100。支持范围[1,10000]
	MaxMsgNum *uint64 `json:"MaxMsgNum,omitnil,omitempty" name:"MaxMsgNum"`
}

func (r *CreateDeliverCloudFunctionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateDeliverCloudFunctionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TopicId")
	delete(f, "FunctionName")
	delete(f, "Namespace")
	delete(f, "Qualifier")
	delete(f, "Timeout")
	delete(f, "MaxMsgNum")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateDeliverCloudFunctionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateDeliverCloudFunctionResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateDeliverCloudFunctionResponse struct {
	*tchttp.BaseResponse
	Response *CreateDeliverCloudFunctionResponseParams `json:"Response"`
}

func (r *CreateDeliverCloudFunctionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateDeliverCloudFunctionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateDlcDeliverRequestParams struct {
	// <p>日志主题id。</p><ul><li>通过<a href="https://cloud.tencent.com/document/product/614/56454">获取日志主题列表</a>获取日志主题Id。</li></ul>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>名称：长度不超过64字符，以字母开头，接受0-9,a-z,A-Z, _,-,中文字符。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>投递类型。0:批投递,1:实时投递</p>
	DeliverType *uint64 `json:"DeliverType,omitnil,omitempty" name:"DeliverType"`

	// <p>投递时间范围的开始时间</p>
	StartTime *uint64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>dlc配置信息</p>
	DlcInfo *DlcInfo `json:"DlcInfo,omitnil,omitempty" name:"DlcInfo"`

	// <p>投递文件大小,单位MB。 DeliverType=0时必填，范围 5&lt;= MaxSize &lt;= 256。</p>
	MaxSize *uint64 `json:"MaxSize,omitnil,omitempty" name:"MaxSize"`

	// <p>投递间隔，单位秒。 DeliverType=0时必填，范围 300&lt;= Interval &lt;=900。</p>
	Interval *uint64 `json:"Interval,omitnil,omitempty" name:"Interval"`

	// <p>投递时间范围的结束时间。 如果为空，则表示不限时。EndTime不为空时，需要大于StartTime。</p>
	EndTime *uint64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>是否开启投递服务日志。1关闭，2开启。默认开启</p>
	HasServicesLog *uint64 `json:"HasServicesLog,omitnil,omitempty" name:"HasServicesLog"`

	// <p>自动创建dlc字段</p><p>默认值：false</p><p>当您的日志中有新增字段时，系统自动将其投递至DLC</p>
	AutoCreateField *bool `json:"AutoCreateField,omitnil,omitempty" name:"AutoCreateField"`

	// <p>将投递失败的日志存储至DLC表</p>
	DlcFailHandle *DlcFailHandle `json:"DlcFailHandle,omitnil,omitempty" name:"DlcFailHandle"`

	// <p>日志预过滤-数据写入 Splunk 的原始数据进行预过滤处理</p>
	DSLFilter *string `json:"DSLFilter,omitnil,omitempty" name:"DSLFilter"`
}

type CreateDlcDeliverRequest struct {
	*tchttp.BaseRequest
	
	// <p>日志主题id。</p><ul><li>通过<a href="https://cloud.tencent.com/document/product/614/56454">获取日志主题列表</a>获取日志主题Id。</li></ul>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>名称：长度不超过64字符，以字母开头，接受0-9,a-z,A-Z, _,-,中文字符。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>投递类型。0:批投递,1:实时投递</p>
	DeliverType *uint64 `json:"DeliverType,omitnil,omitempty" name:"DeliverType"`

	// <p>投递时间范围的开始时间</p>
	StartTime *uint64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>dlc配置信息</p>
	DlcInfo *DlcInfo `json:"DlcInfo,omitnil,omitempty" name:"DlcInfo"`

	// <p>投递文件大小,单位MB。 DeliverType=0时必填，范围 5&lt;= MaxSize &lt;= 256。</p>
	MaxSize *uint64 `json:"MaxSize,omitnil,omitempty" name:"MaxSize"`

	// <p>投递间隔，单位秒。 DeliverType=0时必填，范围 300&lt;= Interval &lt;=900。</p>
	Interval *uint64 `json:"Interval,omitnil,omitempty" name:"Interval"`

	// <p>投递时间范围的结束时间。 如果为空，则表示不限时。EndTime不为空时，需要大于StartTime。</p>
	EndTime *uint64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>是否开启投递服务日志。1关闭，2开启。默认开启</p>
	HasServicesLog *uint64 `json:"HasServicesLog,omitnil,omitempty" name:"HasServicesLog"`

	// <p>自动创建dlc字段</p><p>默认值：false</p><p>当您的日志中有新增字段时，系统自动将其投递至DLC</p>
	AutoCreateField *bool `json:"AutoCreateField,omitnil,omitempty" name:"AutoCreateField"`

	// <p>将投递失败的日志存储至DLC表</p>
	DlcFailHandle *DlcFailHandle `json:"DlcFailHandle,omitnil,omitempty" name:"DlcFailHandle"`

	// <p>日志预过滤-数据写入 Splunk 的原始数据进行预过滤处理</p>
	DSLFilter *string `json:"DSLFilter,omitnil,omitempty" name:"DSLFilter"`
}

func (r *CreateDlcDeliverRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateDlcDeliverRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TopicId")
	delete(f, "Name")
	delete(f, "DeliverType")
	delete(f, "StartTime")
	delete(f, "DlcInfo")
	delete(f, "MaxSize")
	delete(f, "Interval")
	delete(f, "EndTime")
	delete(f, "HasServicesLog")
	delete(f, "AutoCreateField")
	delete(f, "DlcFailHandle")
	delete(f, "DSLFilter")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateDlcDeliverRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateDlcDeliverResponseParams struct {
	// <p>配置id</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateDlcDeliverResponse struct {
	*tchttp.BaseResponse
	Response *CreateDlcDeliverResponseParams `json:"Response"`
}

func (r *CreateDlcDeliverResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateDlcDeliverResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateEsRechargeRequestParams struct {
	// 日志主题id。
	// - 通过 [获取日志主题列表](https://cloud.tencent.com/document/product/614/56454) 获取日志主题Id。
	// - 通过 [创建日志主题](https://cloud.tencent.com/document/product/614/56456) 获取日志主题Id。
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 名称：长度不超过64字符。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 索引信息。不同索引可以通过英文逗号分隔，支持*通配符
	Index *string `json:"Index,omitnil,omitempty" name:"Index"`

	// es查询语句。
	Query *string `json:"Query,omitnil,omitempty" name:"Query"`

	// es集群配置信息。
	EsInfo *EsInfo `json:"EsInfo,omitnil,omitempty" name:"EsInfo"`

	// es导入信息。
	ImportInfo *EsImportInfo `json:"ImportInfo,omitnil,omitempty" name:"ImportInfo"`

	// es导入时间字段信息。
	TimeInfo *EsTimeInfo `json:"TimeInfo,omitnil,omitempty" name:"TimeInfo"`

	// 是否开启投递服务日志。1：关闭，2：开启。默认开启。
	HasServicesLog *uint64 `json:"HasServicesLog,omitnil,omitempty" name:"HasServicesLog"`
}

type CreateEsRechargeRequest struct {
	*tchttp.BaseRequest
	
	// 日志主题id。
	// - 通过 [获取日志主题列表](https://cloud.tencent.com/document/product/614/56454) 获取日志主题Id。
	// - 通过 [创建日志主题](https://cloud.tencent.com/document/product/614/56456) 获取日志主题Id。
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 名称：长度不超过64字符。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 索引信息。不同索引可以通过英文逗号分隔，支持*通配符
	Index *string `json:"Index,omitnil,omitempty" name:"Index"`

	// es查询语句。
	Query *string `json:"Query,omitnil,omitempty" name:"Query"`

	// es集群配置信息。
	EsInfo *EsInfo `json:"EsInfo,omitnil,omitempty" name:"EsInfo"`

	// es导入信息。
	ImportInfo *EsImportInfo `json:"ImportInfo,omitnil,omitempty" name:"ImportInfo"`

	// es导入时间字段信息。
	TimeInfo *EsTimeInfo `json:"TimeInfo,omitnil,omitempty" name:"TimeInfo"`

	// 是否开启投递服务日志。1：关闭，2：开启。默认开启。
	HasServicesLog *uint64 `json:"HasServicesLog,omitnil,omitempty" name:"HasServicesLog"`
}

func (r *CreateEsRechargeRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateEsRechargeRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TopicId")
	delete(f, "Name")
	delete(f, "Index")
	delete(f, "Query")
	delete(f, "EsInfo")
	delete(f, "ImportInfo")
	delete(f, "TimeInfo")
	delete(f, "HasServicesLog")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateEsRechargeRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateEsRechargeResponseParams struct {
	// 配置id
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateEsRechargeResponse struct {
	*tchttp.BaseResponse
	Response *CreateEsRechargeResponseParams `json:"Response"`
}

func (r *CreateEsRechargeResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateEsRechargeResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateExportRequestParams struct {
	// <p>日志主题Id</p><ul><li>通过<a href="https://cloud.tencent.com/document/product/614/56454">获取日志主题列表</a>获取日志主题Id。</li></ul>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>日志导出数量,  最大值5000万</p>
	Count *uint64 `json:"Count,omitnil,omitempty" name:"Count"`

	// <p>日志导出检索语句，不支持<a href="https://cloud.tencent.com/document/product/614/44061" target="_blank">[SQL语句]</a></p>
	Query *string `json:"Query,omitnil,omitempty" name:"Query"`

	// <p>日志导出起始时间，毫秒时间戳</p>
	From *int64 `json:"From,omitnil,omitempty" name:"From"`

	// <p>日志导出结束时间，毫秒时间戳</p>
	To *int64 `json:"To,omitnil,omitempty" name:"To"`

	// <p>日志导出时间排序。desc，asc，默认为desc</p>
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// <p>日志导出数据格式。json，csv，默认为json</p>
	Format *string `json:"Format,omitnil,omitempty" name:"Format"`

	// <p>检索语法规则，默认值为1，推荐使用1 。</p><ul><li>0：Lucene语法</li><li>1：CQL语法（CLS Query Language，日志服务专用检索语法）</li></ul><p>详细说明参见<a href="https://cloud.tencent.com/document/product/614/47044#RetrievesConditionalRules" target="_blank">检索条件语法规则</a>。</p>
	SyntaxRule *uint64 `json:"SyntaxRule,omitnil,omitempty" name:"SyntaxRule"`

	// <p>导出字段</p>
	DerivedFields []*string `json:"DerivedFields,omitnil,omitempty" name:"DerivedFields"`
}

type CreateExportRequest struct {
	*tchttp.BaseRequest
	
	// <p>日志主题Id</p><ul><li>通过<a href="https://cloud.tencent.com/document/product/614/56454">获取日志主题列表</a>获取日志主题Id。</li></ul>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>日志导出数量,  最大值5000万</p>
	Count *uint64 `json:"Count,omitnil,omitempty" name:"Count"`

	// <p>日志导出检索语句，不支持<a href="https://cloud.tencent.com/document/product/614/44061" target="_blank">[SQL语句]</a></p>
	Query *string `json:"Query,omitnil,omitempty" name:"Query"`

	// <p>日志导出起始时间，毫秒时间戳</p>
	From *int64 `json:"From,omitnil,omitempty" name:"From"`

	// <p>日志导出结束时间，毫秒时间戳</p>
	To *int64 `json:"To,omitnil,omitempty" name:"To"`

	// <p>日志导出时间排序。desc，asc，默认为desc</p>
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// <p>日志导出数据格式。json，csv，默认为json</p>
	Format *string `json:"Format,omitnil,omitempty" name:"Format"`

	// <p>检索语法规则，默认值为1，推荐使用1 。</p><ul><li>0：Lucene语法</li><li>1：CQL语法（CLS Query Language，日志服务专用检索语法）</li></ul><p>详细说明参见<a href="https://cloud.tencent.com/document/product/614/47044#RetrievesConditionalRules" target="_blank">检索条件语法规则</a>。</p>
	SyntaxRule *uint64 `json:"SyntaxRule,omitnil,omitempty" name:"SyntaxRule"`

	// <p>导出字段</p>
	DerivedFields []*string `json:"DerivedFields,omitnil,omitempty" name:"DerivedFields"`
}

func (r *CreateExportRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateExportRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TopicId")
	delete(f, "Count")
	delete(f, "Query")
	delete(f, "From")
	delete(f, "To")
	delete(f, "Order")
	delete(f, "Format")
	delete(f, "SyntaxRule")
	delete(f, "DerivedFields")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateExportRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateExportResponseParams struct {
	// <p>日志导出ID。</p>
	ExportId *string `json:"ExportId,omitnil,omitempty" name:"ExportId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateExportResponse struct {
	*tchttp.BaseResponse
	Response *CreateExportResponseParams `json:"Response"`
}

func (r *CreateExportResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateExportResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateHostMetricConfigRequestParams struct {
	// 指标日志主题id。
	// - 通过 [获取日志主题列表](https://cloud.tencent.com/document/product/614/56454) 获取日志主题Id。注意BizType 0:日志主题（默认值）， 1:指标主题
	// - 通过 [创建日志主题](https://cloud.tencent.com/document/product/614/56456) 获取日志主题Id。注意BizType 0:日志主题（默认值）， 1:指标主题
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 名称。
	// 
	// - 长度不超过 64字符。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 机器组id列表。最多支持100个机器组。
	MachineGroupIds []*string `json:"MachineGroupIds,omitnil,omitempty" name:"MachineGroupIds"`

	// 采集频率。单位:ms。 最小支持5000ms
	Interval *uint64 `json:"Interval,omitnil,omitempty" name:"Interval"`

	// 采集项。支持"cpu"，"mem"，"net"，"disk"，"system"。**目前仅支持:所有采集项都需配置**。
	// - cpu：CPU
	// - mem：内存
	// - net：网络
	// - disk：磁盘
	// - system：系统
	HostMetricItems []*HostMetricItem `json:"HostMetricItems,omitnil,omitempty" name:"HostMetricItems"`
}

type CreateHostMetricConfigRequest struct {
	*tchttp.BaseRequest
	
	// 指标日志主题id。
	// - 通过 [获取日志主题列表](https://cloud.tencent.com/document/product/614/56454) 获取日志主题Id。注意BizType 0:日志主题（默认值）， 1:指标主题
	// - 通过 [创建日志主题](https://cloud.tencent.com/document/product/614/56456) 获取日志主题Id。注意BizType 0:日志主题（默认值）， 1:指标主题
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 名称。
	// 
	// - 长度不超过 64字符。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 机器组id列表。最多支持100个机器组。
	MachineGroupIds []*string `json:"MachineGroupIds,omitnil,omitempty" name:"MachineGroupIds"`

	// 采集频率。单位:ms。 最小支持5000ms
	Interval *uint64 `json:"Interval,omitnil,omitempty" name:"Interval"`

	// 采集项。支持"cpu"，"mem"，"net"，"disk"，"system"。**目前仅支持:所有采集项都需配置**。
	// - cpu：CPU
	// - mem：内存
	// - net：网络
	// - disk：磁盘
	// - system：系统
	HostMetricItems []*HostMetricItem `json:"HostMetricItems,omitnil,omitempty" name:"HostMetricItems"`
}

func (r *CreateHostMetricConfigRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateHostMetricConfigRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TopicId")
	delete(f, "Name")
	delete(f, "MachineGroupIds")
	delete(f, "Interval")
	delete(f, "HostMetricItems")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateHostMetricConfigRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateHostMetricConfigResponseParams struct {
	// 主机指标采集配置id
	ConfigId *string `json:"ConfigId,omitnil,omitempty" name:"ConfigId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateHostMetricConfigResponse struct {
	*tchttp.BaseResponse
	Response *CreateHostMetricConfigResponseParams `json:"Response"`
}

func (r *CreateHostMetricConfigResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateHostMetricConfigResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateIndexRequestParams struct {
	// 日志主题Id。
	// - 通过[获取日志主题列表](https://cloud.tencent.com/document/product/614/56454)获取日志主题Id。
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 索引规则
	Rule *RuleInfo `json:"Rule,omitnil,omitempty" name:"Rule"`

	// 是否生效，默认为true
	Status *bool `json:"Status,omitnil,omitempty" name:"Status"`

	// 内置保留字段（`__FILENAME__`，`__HOSTNAME__`及`__SOURCE__`）是否包含至全文索引，默认为false，推荐设置为true
	// * false:不包含
	// * true:包含
	IncludeInternalFields *bool `json:"IncludeInternalFields,omitnil,omitempty" name:"IncludeInternalFields"`

	// 元数据字段（前缀为`__TAG__`的字段）是否包含至全文索引，默认为0，推荐设置为1
	// * 0:仅包含开启键值索引的元数据字段
	// * 1:包含所有元数据字段
	// * 2:不包含任何元数据字段
	MetadataFlag *uint64 `json:"MetadataFlag,omitnil,omitempty" name:"MetadataFlag"`

	// 自定义日志解析异常存储字段。
	CoverageField *string `json:"CoverageField,omitnil,omitempty" name:"CoverageField"`
}

type CreateIndexRequest struct {
	*tchttp.BaseRequest
	
	// 日志主题Id。
	// - 通过[获取日志主题列表](https://cloud.tencent.com/document/product/614/56454)获取日志主题Id。
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 索引规则
	Rule *RuleInfo `json:"Rule,omitnil,omitempty" name:"Rule"`

	// 是否生效，默认为true
	Status *bool `json:"Status,omitnil,omitempty" name:"Status"`

	// 内置保留字段（`__FILENAME__`，`__HOSTNAME__`及`__SOURCE__`）是否包含至全文索引，默认为false，推荐设置为true
	// * false:不包含
	// * true:包含
	IncludeInternalFields *bool `json:"IncludeInternalFields,omitnil,omitempty" name:"IncludeInternalFields"`

	// 元数据字段（前缀为`__TAG__`的字段）是否包含至全文索引，默认为0，推荐设置为1
	// * 0:仅包含开启键值索引的元数据字段
	// * 1:包含所有元数据字段
	// * 2:不包含任何元数据字段
	MetadataFlag *uint64 `json:"MetadataFlag,omitnil,omitempty" name:"MetadataFlag"`

	// 自定义日志解析异常存储字段。
	CoverageField *string `json:"CoverageField,omitnil,omitempty" name:"CoverageField"`
}

func (r *CreateIndexRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateIndexRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TopicId")
	delete(f, "Rule")
	delete(f, "Status")
	delete(f, "IncludeInternalFields")
	delete(f, "MetadataFlag")
	delete(f, "CoverageField")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateIndexRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateIndexResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateIndexResponse struct {
	*tchttp.BaseResponse
	Response *CreateIndexResponseParams `json:"Response"`
}

func (r *CreateIndexResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateIndexResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateKafkaRechargeRequestParams struct {
	// <p>导入CLS目标TopicId。</p><ul><li>通过 <a href="https://cloud.tencent.com/document/product/614/56454">获取日志主题列表</a> 获取日志主题Id。</li><li>通过 <a href="https://cloud.tencent.com/document/product/614/56456">创建日志主题</a> 获取日志主题Id。</li></ul>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>Kafka导入配置名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>导入Kafka类型，0: 腾讯云CKafka，1: 用户自建Kafka</p>
	KafkaType *uint64 `json:"KafkaType,omitnil,omitempty" name:"KafkaType"`

	// <p>用户需要导入的Kafka相关topic列表，多个topic之间使用半角逗号隔开</p>
	UserKafkaTopics *string `json:"UserKafkaTopics,omitnil,omitempty" name:"UserKafkaTopics"`

	// <p>导入数据位置，-2:最早（默认），-1：最晚</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>日志导入规则。</p>
	LogRechargeRule *LogRechargeRuleInfo `json:"LogRechargeRule,omitnil,omitempty" name:"LogRechargeRule"`

	// <p>腾讯云CKafka实例ID，KafkaType为0时必填。</p><ul><li>通过 <a href="https://cloud.tencent.com/document/product/597/40835">获取实例列表信息</a> 获取实例id。</li></ul>
	KafkaInstance *string `json:"KafkaInstance,omitnil,omitempty" name:"KafkaInstance"`

	// <p>服务地址，KafkaType为1时必填。</p>
	ServerAddr *string `json:"ServerAddr,omitnil,omitempty" name:"ServerAddr"`

	// <p>ServerAddr是否为加密连接，KafkaType为1时必填。</p>
	IsEncryptionAddr *bool `json:"IsEncryptionAddr,omitnil,omitempty" name:"IsEncryptionAddr"`

	// <p>加密访问协议。<br>KafkaType为1并且IsEncryptionAddr为true时Protocol必填。</p>
	Protocol *KafkaProtocolInfo `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// <p>用户Kafka消费组名称。</p><ul><li>消费组是 Kafka 提供的可扩展且具有容错性的消费者机制，一个消费组中存在多个消费者，组内的所有消费者共同消费订阅 Topic 中的消息。一个消费者可同时消费多个 Partition，但一个 Partition 只能被消费组内的一个消费者消费。</li></ul>
	ConsumerGroupName *string `json:"ConsumerGroupName,omitnil,omitempty" name:"ConsumerGroupName"`

	// <p>网络信息参数</p>
	NetworkInfo *NetworkInfo `json:"NetworkInfo,omitnil,omitempty" name:"NetworkInfo"`

	// <p>用户kafka拓展信息</p>
	UserKafkaMeta *UserKafkaMeta `json:"UserKafkaMeta,omitnil,omitempty" name:"UserKafkaMeta"`
}

type CreateKafkaRechargeRequest struct {
	*tchttp.BaseRequest
	
	// <p>导入CLS目标TopicId。</p><ul><li>通过 <a href="https://cloud.tencent.com/document/product/614/56454">获取日志主题列表</a> 获取日志主题Id。</li><li>通过 <a href="https://cloud.tencent.com/document/product/614/56456">创建日志主题</a> 获取日志主题Id。</li></ul>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>Kafka导入配置名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>导入Kafka类型，0: 腾讯云CKafka，1: 用户自建Kafka</p>
	KafkaType *uint64 `json:"KafkaType,omitnil,omitempty" name:"KafkaType"`

	// <p>用户需要导入的Kafka相关topic列表，多个topic之间使用半角逗号隔开</p>
	UserKafkaTopics *string `json:"UserKafkaTopics,omitnil,omitempty" name:"UserKafkaTopics"`

	// <p>导入数据位置，-2:最早（默认），-1：最晚</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>日志导入规则。</p>
	LogRechargeRule *LogRechargeRuleInfo `json:"LogRechargeRule,omitnil,omitempty" name:"LogRechargeRule"`

	// <p>腾讯云CKafka实例ID，KafkaType为0时必填。</p><ul><li>通过 <a href="https://cloud.tencent.com/document/product/597/40835">获取实例列表信息</a> 获取实例id。</li></ul>
	KafkaInstance *string `json:"KafkaInstance,omitnil,omitempty" name:"KafkaInstance"`

	// <p>服务地址，KafkaType为1时必填。</p>
	ServerAddr *string `json:"ServerAddr,omitnil,omitempty" name:"ServerAddr"`

	// <p>ServerAddr是否为加密连接，KafkaType为1时必填。</p>
	IsEncryptionAddr *bool `json:"IsEncryptionAddr,omitnil,omitempty" name:"IsEncryptionAddr"`

	// <p>加密访问协议。<br>KafkaType为1并且IsEncryptionAddr为true时Protocol必填。</p>
	Protocol *KafkaProtocolInfo `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// <p>用户Kafka消费组名称。</p><ul><li>消费组是 Kafka 提供的可扩展且具有容错性的消费者机制，一个消费组中存在多个消费者，组内的所有消费者共同消费订阅 Topic 中的消息。一个消费者可同时消费多个 Partition，但一个 Partition 只能被消费组内的一个消费者消费。</li></ul>
	ConsumerGroupName *string `json:"ConsumerGroupName,omitnil,omitempty" name:"ConsumerGroupName"`

	// <p>网络信息参数</p>
	NetworkInfo *NetworkInfo `json:"NetworkInfo,omitnil,omitempty" name:"NetworkInfo"`

	// <p>用户kafka拓展信息</p>
	UserKafkaMeta *UserKafkaMeta `json:"UserKafkaMeta,omitnil,omitempty" name:"UserKafkaMeta"`
}

func (r *CreateKafkaRechargeRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateKafkaRechargeRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TopicId")
	delete(f, "Name")
	delete(f, "KafkaType")
	delete(f, "UserKafkaTopics")
	delete(f, "Offset")
	delete(f, "LogRechargeRule")
	delete(f, "KafkaInstance")
	delete(f, "ServerAddr")
	delete(f, "IsEncryptionAddr")
	delete(f, "Protocol")
	delete(f, "ConsumerGroupName")
	delete(f, "NetworkInfo")
	delete(f, "UserKafkaMeta")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateKafkaRechargeRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateKafkaRechargeResponseParams struct {
	// <p>Kafka导入配置ID</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateKafkaRechargeResponse struct {
	*tchttp.BaseResponse
	Response *CreateKafkaRechargeResponseParams `json:"Response"`
}

func (r *CreateKafkaRechargeResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateKafkaRechargeResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateLogsetRequestParams struct {
	// <p>日志集名字。</p><ul><li>最大支持255个字符。不支持<code>|</code>字符。</li></ul>
	LogsetName *string `json:"LogsetName,omitnil,omitempty" name:"LogsetName"`

	// <p>标签描述列表。最大支持10个标签键值对，并且不能有重复的键值对</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>日志集ID，格式为：用户自定义部分-用户APPID。未填写该参数时将自动生成ID。</p><ul><li>用户自定义部分仅支持小写字母、数字和-，且不能以-开头和结尾，长度为3至40字符。</li><li>尾部需要使用-拼接用户APPID，APPID可在https://console.cloud.tencent.com/developer页面查询。</li><li>如果指定该字段，需保证全地域唯一</li></ul>
	LogsetId *string `json:"LogsetId,omitnil,omitempty" name:"LogsetId"`
}

type CreateLogsetRequest struct {
	*tchttp.BaseRequest
	
	// <p>日志集名字。</p><ul><li>最大支持255个字符。不支持<code>|</code>字符。</li></ul>
	LogsetName *string `json:"LogsetName,omitnil,omitempty" name:"LogsetName"`

	// <p>标签描述列表。最大支持10个标签键值对，并且不能有重复的键值对</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>日志集ID，格式为：用户自定义部分-用户APPID。未填写该参数时将自动生成ID。</p><ul><li>用户自定义部分仅支持小写字母、数字和-，且不能以-开头和结尾，长度为3至40字符。</li><li>尾部需要使用-拼接用户APPID，APPID可在https://console.cloud.tencent.com/developer页面查询。</li><li>如果指定该字段，需保证全地域唯一</li></ul>
	LogsetId *string `json:"LogsetId,omitnil,omitempty" name:"LogsetId"`
}

func (r *CreateLogsetRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateLogsetRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "LogsetName")
	delete(f, "Tags")
	delete(f, "LogsetId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateLogsetRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateLogsetResponseParams struct {
	// <p>日志集ID</p>
	LogsetId *string `json:"LogsetId,omitnil,omitempty" name:"LogsetId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateLogsetResponse struct {
	*tchttp.BaseResponse
	Response *CreateLogsetResponseParams `json:"Response"`
}

func (r *CreateLogsetResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateLogsetResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateMachineGroupRequestParams struct {
	// 机器组名字。
	// 输入限制：
	// - 最大支持255个字符，不能为空字符串
	// - 不能包含字符'|'
	GroupName *string `json:"GroupName,omitnil,omitempty" name:"GroupName"`

	// 创建机器组类型。取值如下：
	// - Type：ip，Values中为ip字符串列表创建机器组
	// - Type：label，Values中为标签字符串列表创建机器组
	MachineGroupType *MachineGroupTypeInfo `json:"MachineGroupType,omitnil,omitempty" name:"MachineGroupType"`

	// 标签描述列表，通过指定该参数可以同时绑定标签到相应的机器组。最大支持10个标签键值对，同一个资源只能绑定到同一个标签键下。
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// 是否开启机器组自动更新。默认false
	AutoUpdate *bool `json:"AutoUpdate,omitnil,omitempty" name:"AutoUpdate"`

	// 升级开始时间，建议业务低峰期升级LogListener
	// 时间格式：HH:mm:ss
	UpdateStartTime *string `json:"UpdateStartTime,omitnil,omitempty" name:"UpdateStartTime"`

	// 升级结束时间，建议业务低峰期升级LogListener
	// 时间格式：HH:mm:ss
	UpdateEndTime *string `json:"UpdateEndTime,omitnil,omitempty" name:"UpdateEndTime"`

	// 是否开启服务日志，用于记录因Loglistener 服务自身产生的log，开启后，会创建内部日志集cls_service_logging和日志主题loglistener_status,loglistener_alarm,loglistener_business，不产生计费。默认false
	ServiceLogging *bool `json:"ServiceLogging,omitnil,omitempty" name:"ServiceLogging"`

	// 机器组中机器离线清理时间。单位：天
	// 
	// - 大于0时生效。
	DelayCleanupTime *int64 `json:"DelayCleanupTime,omitnil,omitempty" name:"DelayCleanupTime"`

	// 机器组元数据信息列表
	MetaTags []*MetaTagInfo `json:"MetaTags,omitnil,omitempty" name:"MetaTags"`

	// 系统类型，取值如下：
	// - 0：Linux （默认值）
	// - 1：Windows
	OSType *uint64 `json:"OSType,omitnil,omitempty" name:"OSType"`
}

type CreateMachineGroupRequest struct {
	*tchttp.BaseRequest
	
	// 机器组名字。
	// 输入限制：
	// - 最大支持255个字符，不能为空字符串
	// - 不能包含字符'|'
	GroupName *string `json:"GroupName,omitnil,omitempty" name:"GroupName"`

	// 创建机器组类型。取值如下：
	// - Type：ip，Values中为ip字符串列表创建机器组
	// - Type：label，Values中为标签字符串列表创建机器组
	MachineGroupType *MachineGroupTypeInfo `json:"MachineGroupType,omitnil,omitempty" name:"MachineGroupType"`

	// 标签描述列表，通过指定该参数可以同时绑定标签到相应的机器组。最大支持10个标签键值对，同一个资源只能绑定到同一个标签键下。
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// 是否开启机器组自动更新。默认false
	AutoUpdate *bool `json:"AutoUpdate,omitnil,omitempty" name:"AutoUpdate"`

	// 升级开始时间，建议业务低峰期升级LogListener
	// 时间格式：HH:mm:ss
	UpdateStartTime *string `json:"UpdateStartTime,omitnil,omitempty" name:"UpdateStartTime"`

	// 升级结束时间，建议业务低峰期升级LogListener
	// 时间格式：HH:mm:ss
	UpdateEndTime *string `json:"UpdateEndTime,omitnil,omitempty" name:"UpdateEndTime"`

	// 是否开启服务日志，用于记录因Loglistener 服务自身产生的log，开启后，会创建内部日志集cls_service_logging和日志主题loglistener_status,loglistener_alarm,loglistener_business，不产生计费。默认false
	ServiceLogging *bool `json:"ServiceLogging,omitnil,omitempty" name:"ServiceLogging"`

	// 机器组中机器离线清理时间。单位：天
	// 
	// - 大于0时生效。
	DelayCleanupTime *int64 `json:"DelayCleanupTime,omitnil,omitempty" name:"DelayCleanupTime"`

	// 机器组元数据信息列表
	MetaTags []*MetaTagInfo `json:"MetaTags,omitnil,omitempty" name:"MetaTags"`

	// 系统类型，取值如下：
	// - 0：Linux （默认值）
	// - 1：Windows
	OSType *uint64 `json:"OSType,omitnil,omitempty" name:"OSType"`
}

func (r *CreateMachineGroupRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateMachineGroupRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GroupName")
	delete(f, "MachineGroupType")
	delete(f, "Tags")
	delete(f, "AutoUpdate")
	delete(f, "UpdateStartTime")
	delete(f, "UpdateEndTime")
	delete(f, "ServiceLogging")
	delete(f, "DelayCleanupTime")
	delete(f, "MetaTags")
	delete(f, "OSType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateMachineGroupRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateMachineGroupResponseParams struct {
	// 机器组ID
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateMachineGroupResponse struct {
	*tchttp.BaseResponse
	Response *CreateMachineGroupResponseParams `json:"Response"`
}

func (r *CreateMachineGroupResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateMachineGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateMetricConfigRequestParams struct {
	// 指标日志主题id。
	// - 通过 [获取日志主题列表](https://cloud.tencent.com/document/product/614/56454) 获取日志主题Id。注意BizType 0:日志主题（默认值）， 1:指标主题
	// - 通过 [创建日志主题](https://cloud.tencent.com/document/product/614/56456) 获取日志主题Id。注意BizType 0:日志主题（默认值）， 1:指标主题
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 采集配置来源。支持 ：`0`、`1`
	// - 0:自建k8s
	// - 1:TKE
	Source *uint64 `json:"Source,omitnil,omitempty" name:"Source"`

	// 机器组id。
	GroupIds []*string `json:"GroupIds,omitnil,omitempty" name:"GroupIds"`

	// 监控类型。支持 ：`0`、`1`，不支持修改
	// - 0:基础监控
	// - 1:自定义监控, 
	Type *uint64 `json:"Type,omitnil,omitempty" name:"Type"`

	// 采集配置方式。支持 ：`0`、`1`，不支持修改
	// - 0:普通配置方式，Type字段只能为：``1`
	// - 1:YAML导入方式， Type 可以是：`0`或者`1`
	Flag *uint64 `json:"Flag,omitnil,omitempty" name:"Flag"`

	// 名称：长度不超过253字符，校验格式  ` [a-z0-9]([-a-z0-9]*[a-z0-9])?(\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)*`。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 采集对象, Flag=0时生效
	Spec *MetricSpec `json:"Spec,omitnil,omitempty" name:"Spec"`

	// 标签处理, Flag=0时生效
	MetricRelabels []*Relabeling `json:"MetricRelabels,omitnil,omitempty" name:"MetricRelabels"`

	// 自定义元数据, Flag=0时生效
	MetricLabel *MetricConfigLabel `json:"MetricLabel,omitnil,omitempty" name:"MetricLabel"`

	// 通信协议 http、https; Flag=0时生效
	Scheme *string `json:"Scheme,omitnil,omitempty" name:"Scheme"`

	// 采集频率,  Flag=0时生效
	// - 校验格式：`^(((\d+)y)?((\d+)w)?((\d+)d)?((\d+)h)?((\d+)m)?((\d+)s)?((\d+)ms)?|0)$`
	// - 默认：60s
	ScrapeInterval *string `json:"ScrapeInterval,omitnil,omitempty" name:"ScrapeInterval"`

	// 采集超时时间， Flag=0时生效
	// - 校验格式：`^(((\d+)y)?((\d+)w)?((\d+)d)?((\d+)h)?((\d+)m)?((\d+)s)?((\d+)ms)?|0)$`
	// - 默认：30s
	ScrapeTimeout *string `json:"ScrapeTimeout,omitnil,omitempty" name:"ScrapeTimeout"`

	// Prometheus如何处理标签之间的冲突。当Flag=0时生效，支持`true`,`false`
	// - `false`:配置数据中冲突的标签重命名
	// - `true`:忽略冲突的服务器端标签
	HonorLabels *bool `json:"HonorLabels,omitnil,omitempty" name:"HonorLabels"`

	// 采集配置yaml格式字符串, Flag=1时必填
	YamlSpec *MetricYamlSpec `json:"YamlSpec,omitnil,omitempty" name:"YamlSpec"`
}

type CreateMetricConfigRequest struct {
	*tchttp.BaseRequest
	
	// 指标日志主题id。
	// - 通过 [获取日志主题列表](https://cloud.tencent.com/document/product/614/56454) 获取日志主题Id。注意BizType 0:日志主题（默认值）， 1:指标主题
	// - 通过 [创建日志主题](https://cloud.tencent.com/document/product/614/56456) 获取日志主题Id。注意BizType 0:日志主题（默认值）， 1:指标主题
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 采集配置来源。支持 ：`0`、`1`
	// - 0:自建k8s
	// - 1:TKE
	Source *uint64 `json:"Source,omitnil,omitempty" name:"Source"`

	// 机器组id。
	GroupIds []*string `json:"GroupIds,omitnil,omitempty" name:"GroupIds"`

	// 监控类型。支持 ：`0`、`1`，不支持修改
	// - 0:基础监控
	// - 1:自定义监控, 
	Type *uint64 `json:"Type,omitnil,omitempty" name:"Type"`

	// 采集配置方式。支持 ：`0`、`1`，不支持修改
	// - 0:普通配置方式，Type字段只能为：``1`
	// - 1:YAML导入方式， Type 可以是：`0`或者`1`
	Flag *uint64 `json:"Flag,omitnil,omitempty" name:"Flag"`

	// 名称：长度不超过253字符，校验格式  ` [a-z0-9]([-a-z0-9]*[a-z0-9])?(\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)*`。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 采集对象, Flag=0时生效
	Spec *MetricSpec `json:"Spec,omitnil,omitempty" name:"Spec"`

	// 标签处理, Flag=0时生效
	MetricRelabels []*Relabeling `json:"MetricRelabels,omitnil,omitempty" name:"MetricRelabels"`

	// 自定义元数据, Flag=0时生效
	MetricLabel *MetricConfigLabel `json:"MetricLabel,omitnil,omitempty" name:"MetricLabel"`

	// 通信协议 http、https; Flag=0时生效
	Scheme *string `json:"Scheme,omitnil,omitempty" name:"Scheme"`

	// 采集频率,  Flag=0时生效
	// - 校验格式：`^(((\d+)y)?((\d+)w)?((\d+)d)?((\d+)h)?((\d+)m)?((\d+)s)?((\d+)ms)?|0)$`
	// - 默认：60s
	ScrapeInterval *string `json:"ScrapeInterval,omitnil,omitempty" name:"ScrapeInterval"`

	// 采集超时时间， Flag=0时生效
	// - 校验格式：`^(((\d+)y)?((\d+)w)?((\d+)d)?((\d+)h)?((\d+)m)?((\d+)s)?((\d+)ms)?|0)$`
	// - 默认：30s
	ScrapeTimeout *string `json:"ScrapeTimeout,omitnil,omitempty" name:"ScrapeTimeout"`

	// Prometheus如何处理标签之间的冲突。当Flag=0时生效，支持`true`,`false`
	// - `false`:配置数据中冲突的标签重命名
	// - `true`:忽略冲突的服务器端标签
	HonorLabels *bool `json:"HonorLabels,omitnil,omitempty" name:"HonorLabels"`

	// 采集配置yaml格式字符串, Flag=1时必填
	YamlSpec *MetricYamlSpec `json:"YamlSpec,omitnil,omitempty" name:"YamlSpec"`
}

func (r *CreateMetricConfigRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateMetricConfigRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TopicId")
	delete(f, "Source")
	delete(f, "GroupIds")
	delete(f, "Type")
	delete(f, "Flag")
	delete(f, "Name")
	delete(f, "Spec")
	delete(f, "MetricRelabels")
	delete(f, "MetricLabel")
	delete(f, "Scheme")
	delete(f, "ScrapeInterval")
	delete(f, "ScrapeTimeout")
	delete(f, "HonorLabels")
	delete(f, "YamlSpec")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateMetricConfigRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateMetricConfigResponseParams struct {
	// 指标采集配置id列表。
	ConfigIds []*string `json:"ConfigIds,omitnil,omitempty" name:"ConfigIds"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateMetricConfigResponse struct {
	*tchttp.BaseResponse
	Response *CreateMetricConfigResponseParams `json:"Response"`
}

func (r *CreateMetricConfigResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateMetricConfigResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateMetricSubscribeRequestParams struct {
	// 名称：长度不超过64字符，以字母开头，接受0-9,a-z,A-Z, _,-,中文字符。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 日志主题id。
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 云产品命名空间。
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// 数据库配置信息。
	Metrics []*MetricConfig `json:"Metrics,omitnil,omitempty" name:"Metrics"`

	// 实例配置配置。
	InstanceInfo *InstanceConfig `json:"InstanceInfo,omitnil,omitempty" name:"InstanceInfo"`
}

type CreateMetricSubscribeRequest struct {
	*tchttp.BaseRequest
	
	// 名称：长度不超过64字符，以字母开头，接受0-9,a-z,A-Z, _,-,中文字符。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 日志主题id。
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 云产品命名空间。
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// 数据库配置信息。
	Metrics []*MetricConfig `json:"Metrics,omitnil,omitempty" name:"Metrics"`

	// 实例配置配置。
	InstanceInfo *InstanceConfig `json:"InstanceInfo,omitnil,omitempty" name:"InstanceInfo"`
}

func (r *CreateMetricSubscribeRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateMetricSubscribeRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Name")
	delete(f, "TopicId")
	delete(f, "Namespace")
	delete(f, "Metrics")
	delete(f, "InstanceInfo")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateMetricSubscribeRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateMetricSubscribeResponseParams struct {
	// 配置id
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateMetricSubscribeResponse struct {
	*tchttp.BaseResponse
	Response *CreateMetricSubscribeResponseParams `json:"Response"`
}

func (r *CreateMetricSubscribeResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateMetricSubscribeResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateNetworkApplicationRequestParams struct {
	// <p>网络应用名称：长度不超过64字符，名称不能重复。</p><ul><li>只能包含以下字符：<ul><li>英文字母（大小写）</li><li>数字</li><li>下划线</li><li>连字符（减号）</li><li>汉字</li></ul></li><li>至少包含一个字符</li><li>不能包含空格</li><li>不能包含其他特殊字符（如 @、#、$、% 等）</li></ul>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>日志集ID</p><ul><li>通过<a href="https://cloud.tencent.com/document/product/614/58624">获取日志集列表</a>获取日志集Id。</li></ul>
	LogsetId *string `json:"LogsetId,omitnil,omitempty" name:"LogsetId"`

	// <p>主题名称。名称限制如下：</p><ul><li>不能为空字符串</li><li>不能包含字符&#39;|&#39;</li><li>不能使用以下名称[&quot;cls_service_log&quot;,&quot;loglistener_status&quot;,&quot;loglistener_alarm&quot;,&quot;loglistener_business&quot;,&quot;cls_service_metric&quot;]</li></ul>
	TopicName *string `json:"TopicName,omitnil,omitempty" name:"TopicName"`
}

type CreateNetworkApplicationRequest struct {
	*tchttp.BaseRequest
	
	// <p>网络应用名称：长度不超过64字符，名称不能重复。</p><ul><li>只能包含以下字符：<ul><li>英文字母（大小写）</li><li>数字</li><li>下划线</li><li>连字符（减号）</li><li>汉字</li></ul></li><li>至少包含一个字符</li><li>不能包含空格</li><li>不能包含其他特殊字符（如 @、#、$、% 等）</li></ul>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>日志集ID</p><ul><li>通过<a href="https://cloud.tencent.com/document/product/614/58624">获取日志集列表</a>获取日志集Id。</li></ul>
	LogsetId *string `json:"LogsetId,omitnil,omitempty" name:"LogsetId"`

	// <p>主题名称。名称限制如下：</p><ul><li>不能为空字符串</li><li>不能包含字符&#39;|&#39;</li><li>不能使用以下名称[&quot;cls_service_log&quot;,&quot;loglistener_status&quot;,&quot;loglistener_alarm&quot;,&quot;loglistener_business&quot;,&quot;cls_service_metric&quot;]</li></ul>
	TopicName *string `json:"TopicName,omitnil,omitempty" name:"TopicName"`
}

func (r *CreateNetworkApplicationRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateNetworkApplicationRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Name")
	delete(f, "LogsetId")
	delete(f, "TopicName")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateNetworkApplicationRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateNetworkApplicationResponseParams struct {
	// <p>网络应用id</p>
	NetworkAppId *string `json:"NetworkAppId,omitnil,omitempty" name:"NetworkAppId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateNetworkApplicationResponse struct {
	*tchttp.BaseResponse
	Response *CreateNetworkApplicationResponseParams `json:"Response"`
}

func (r *CreateNetworkApplicationResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateNetworkApplicationResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateNoticeContentRequestParams struct {
	// 模板名称。最大支持255个字节
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 模板内容语言。0：中文1：英文
	Type *uint64 `json:"Type,omitnil,omitempty" name:"Type"`

	// 模板详细配置。
	NoticeContents []*NoticeContent `json:"NoticeContents,omitnil,omitempty" name:"NoticeContents"`
}

type CreateNoticeContentRequest struct {
	*tchttp.BaseRequest
	
	// 模板名称。最大支持255个字节
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 模板内容语言。0：中文1：英文
	Type *uint64 `json:"Type,omitnil,omitempty" name:"Type"`

	// 模板详细配置。
	NoticeContents []*NoticeContent `json:"NoticeContents,omitnil,omitempty" name:"NoticeContents"`
}

func (r *CreateNoticeContentRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateNoticeContentRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Name")
	delete(f, "Type")
	delete(f, "NoticeContents")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateNoticeContentRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateNoticeContentResponseParams struct {
	// 通知内容配置ID
	NoticeContentId *string `json:"NoticeContentId,omitnil,omitempty" name:"NoticeContentId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateNoticeContentResponse struct {
	*tchttp.BaseResponse
	Response *CreateNoticeContentResponseParams `json:"Response"`
}

func (r *CreateNoticeContentResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateNoticeContentResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateRebuildIndexTaskRequestParams struct {
	// 日志主题ID
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 重建起始时间戳，毫秒
	// 起始时间不允许超过日志生命周期
	StartTime *uint64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 重建结束时间戳，毫秒
	// 结束时间不晚于当前时间往前推15分钟
	// 注意：建议提前使用“预估重建索引任务(EstimateRebuildIndexTask)”接口评估该时间范围重建索引涉及到的数据量及耗时，避免因数据量过大导致费用成本过高或耗时过长
	EndTime *uint64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`
}

type CreateRebuildIndexTaskRequest struct {
	*tchttp.BaseRequest
	
	// 日志主题ID
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 重建起始时间戳，毫秒
	// 起始时间不允许超过日志生命周期
	StartTime *uint64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 重建结束时间戳，毫秒
	// 结束时间不晚于当前时间往前推15分钟
	// 注意：建议提前使用“预估重建索引任务(EstimateRebuildIndexTask)”接口评估该时间范围重建索引涉及到的数据量及耗时，避免因数据量过大导致费用成本过高或耗时过长
	EndTime *uint64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`
}

func (r *CreateRebuildIndexTaskRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateRebuildIndexTaskRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TopicId")
	delete(f, "StartTime")
	delete(f, "EndTime")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateRebuildIndexTaskRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateRebuildIndexTaskResponseParams struct {
	// 索引重建任务ID
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateRebuildIndexTaskResponse struct {
	*tchttp.BaseResponse
	Response *CreateRebuildIndexTaskResponseParams `json:"Response"`
}

func (r *CreateRebuildIndexTaskResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateRebuildIndexTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateRecordingRuleTaskRequestParams struct {
	// <p>源指标主题id</p><p>取值参考：</p><ul><li><a href="https://cloud.tencent.com/document/api/614/56454">DescribeTopics</a></li><li><a href="https://console.cloud.tencent.com/cls/metric">指标主题</a></li></ul>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>目标指标主题id，可与 TopicId 相同</p>
	DstTopicId *string `json:"DstTopicId,omitnil,omitempty" name:"DstTopicId"`

	// <p>预聚合任务名称</p><p>入参限制：仅支持字母、数字、及下划线，不允许下划线开头，小于256个字符</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>任务状态； 1:开启；2:关闭</p>
	EnableFlag *uint64 `json:"EnableFlag,omitnil,omitempty" name:"EnableFlag"`

	// <p>任务执行开始时间 ,Unix时间戳</p><p>单位：ms</p>
	ProcessStartTime *uint64 `json:"ProcessStartTime,omitnil,omitempty" name:"ProcessStartTime"`

	// <p>调度周期(分钟)，支持范围(0,1440]分钟。</p>
	ProcessPeriod *int64 `json:"ProcessPeriod,omitnil,omitempty" name:"ProcessPeriod"`

	// <p>执行延迟，建议设置为30秒，避免指标上报延迟导致预聚合任务计算结果不精确</p><p>单位：秒</p>
	ProcessDelay *int64 `json:"ProcessDelay,omitnil,omitempty" name:"ProcessDelay"`

	// <p>执行语句(PromQL)</p>
	RecordingRuleContent *string `json:"RecordingRuleContent,omitnil,omitempty" name:"RecordingRuleContent"`

	// <p>指标名称</p>
	MetricName *string `json:"MetricName,omitnil,omitempty" name:"MetricName"`

	// <p>指标自定义维度</p>
	CustomMetricLabels []*MetricLabel `json:"CustomMetricLabels,omitnil,omitempty" name:"CustomMetricLabels"`

	// <p>是否开启投递服务日志。1：关闭，2：开启。</p>
	HasServicesLog *uint64 `json:"HasServicesLog,omitnil,omitempty" name:"HasServicesLog"`
}

type CreateRecordingRuleTaskRequest struct {
	*tchttp.BaseRequest
	
	// <p>源指标主题id</p><p>取值参考：</p><ul><li><a href="https://cloud.tencent.com/document/api/614/56454">DescribeTopics</a></li><li><a href="https://console.cloud.tencent.com/cls/metric">指标主题</a></li></ul>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>目标指标主题id，可与 TopicId 相同</p>
	DstTopicId *string `json:"DstTopicId,omitnil,omitempty" name:"DstTopicId"`

	// <p>预聚合任务名称</p><p>入参限制：仅支持字母、数字、及下划线，不允许下划线开头，小于256个字符</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>任务状态； 1:开启；2:关闭</p>
	EnableFlag *uint64 `json:"EnableFlag,omitnil,omitempty" name:"EnableFlag"`

	// <p>任务执行开始时间 ,Unix时间戳</p><p>单位：ms</p>
	ProcessStartTime *uint64 `json:"ProcessStartTime,omitnil,omitempty" name:"ProcessStartTime"`

	// <p>调度周期(分钟)，支持范围(0,1440]分钟。</p>
	ProcessPeriod *int64 `json:"ProcessPeriod,omitnil,omitempty" name:"ProcessPeriod"`

	// <p>执行延迟，建议设置为30秒，避免指标上报延迟导致预聚合任务计算结果不精确</p><p>单位：秒</p>
	ProcessDelay *int64 `json:"ProcessDelay,omitnil,omitempty" name:"ProcessDelay"`

	// <p>执行语句(PromQL)</p>
	RecordingRuleContent *string `json:"RecordingRuleContent,omitnil,omitempty" name:"RecordingRuleContent"`

	// <p>指标名称</p>
	MetricName *string `json:"MetricName,omitnil,omitempty" name:"MetricName"`

	// <p>指标自定义维度</p>
	CustomMetricLabels []*MetricLabel `json:"CustomMetricLabels,omitnil,omitempty" name:"CustomMetricLabels"`

	// <p>是否开启投递服务日志。1：关闭，2：开启。</p>
	HasServicesLog *uint64 `json:"HasServicesLog,omitnil,omitempty" name:"HasServicesLog"`
}

func (r *CreateRecordingRuleTaskRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateRecordingRuleTaskRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TopicId")
	delete(f, "DstTopicId")
	delete(f, "Name")
	delete(f, "EnableFlag")
	delete(f, "ProcessStartTime")
	delete(f, "ProcessPeriod")
	delete(f, "ProcessDelay")
	delete(f, "RecordingRuleContent")
	delete(f, "MetricName")
	delete(f, "CustomMetricLabels")
	delete(f, "HasServicesLog")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateRecordingRuleTaskRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateRecordingRuleTaskResponseParams struct {
	// <p>任务id</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateRecordingRuleTaskResponse struct {
	*tchttp.BaseResponse
	Response *CreateRecordingRuleTaskResponseParams `json:"Response"`
}

func (r *CreateRecordingRuleTaskResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateRecordingRuleTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateRecordingRuleYamlTaskRequestParams struct {
	// <p>源指标主题id</p><p>取值参考：</p><ul><li><a href="https://cloud.tencent.com/document/api/614/56454">DescribeTopics</a></li><li><a href="https://console.cloud.tencent.com/cls/metric">指标主题</a></li></ul>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>目标指标主题id，可与 TopicId 相同</p>
	DstTopicId *string `json:"DstTopicId,omitnil,omitempty" name:"DstTopicId"`

	// <p>任务状态； 1:开启；2:关闭</p>
	EnableFlag *uint64 `json:"EnableFlag,omitnil,omitempty" name:"EnableFlag"`

	// <p>任务执行开始时间 ,Unix时间戳</p><p>单位：ms</p>
	ProcessStartTime *uint64 `json:"ProcessStartTime,omitnil,omitempty" name:"ProcessStartTime"`

	// <p>调度周期(分钟)，支持范围(0,1440]分钟。</p><p>单位：分钟</p><p>也可在YAML中使用 interval: duration 为每个group单独设置执行间隔</p>
	ProcessPeriod *int64 `json:"ProcessPeriod,omitnil,omitempty" name:"ProcessPeriod"`

	// <p>执行延迟，建议设置为30秒，避免指标上报延迟导致预聚合任务计算结果不精确</p><p>单位：秒</p>
	ProcessDelay *int64 `json:"ProcessDelay,omitnil,omitempty" name:"ProcessDelay"`

	// <p>yaml配置名称</p>
	YamlConfigName *string `json:"YamlConfigName,omitnil,omitempty" name:"YamlConfigName"`

	// <p>yaml配置内容</p><p>兼容 Prometheus Recording Rules 配置文件，API调用时请注意字符串中的换行与缩进。</p>
	YamlContent *string `json:"YamlContent,omitnil,omitempty" name:"YamlContent"`

	// <p>是否开启投递服务日志。1：关闭，2：开启。</p>
	HasServicesLog *uint64 `json:"HasServicesLog,omitnil,omitempty" name:"HasServicesLog"`
}

type CreateRecordingRuleYamlTaskRequest struct {
	*tchttp.BaseRequest
	
	// <p>源指标主题id</p><p>取值参考：</p><ul><li><a href="https://cloud.tencent.com/document/api/614/56454">DescribeTopics</a></li><li><a href="https://console.cloud.tencent.com/cls/metric">指标主题</a></li></ul>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>目标指标主题id，可与 TopicId 相同</p>
	DstTopicId *string `json:"DstTopicId,omitnil,omitempty" name:"DstTopicId"`

	// <p>任务状态； 1:开启；2:关闭</p>
	EnableFlag *uint64 `json:"EnableFlag,omitnil,omitempty" name:"EnableFlag"`

	// <p>任务执行开始时间 ,Unix时间戳</p><p>单位：ms</p>
	ProcessStartTime *uint64 `json:"ProcessStartTime,omitnil,omitempty" name:"ProcessStartTime"`

	// <p>调度周期(分钟)，支持范围(0,1440]分钟。</p><p>单位：分钟</p><p>也可在YAML中使用 interval: duration 为每个group单独设置执行间隔</p>
	ProcessPeriod *int64 `json:"ProcessPeriod,omitnil,omitempty" name:"ProcessPeriod"`

	// <p>执行延迟，建议设置为30秒，避免指标上报延迟导致预聚合任务计算结果不精确</p><p>单位：秒</p>
	ProcessDelay *int64 `json:"ProcessDelay,omitnil,omitempty" name:"ProcessDelay"`

	// <p>yaml配置名称</p>
	YamlConfigName *string `json:"YamlConfigName,omitnil,omitempty" name:"YamlConfigName"`

	// <p>yaml配置内容</p><p>兼容 Prometheus Recording Rules 配置文件，API调用时请注意字符串中的换行与缩进。</p>
	YamlContent *string `json:"YamlContent,omitnil,omitempty" name:"YamlContent"`

	// <p>是否开启投递服务日志。1：关闭，2：开启。</p>
	HasServicesLog *uint64 `json:"HasServicesLog,omitnil,omitempty" name:"HasServicesLog"`
}

func (r *CreateRecordingRuleYamlTaskRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateRecordingRuleYamlTaskRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TopicId")
	delete(f, "DstTopicId")
	delete(f, "EnableFlag")
	delete(f, "ProcessStartTime")
	delete(f, "ProcessPeriod")
	delete(f, "ProcessDelay")
	delete(f, "YamlConfigName")
	delete(f, "YamlContent")
	delete(f, "HasServicesLog")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateRecordingRuleYamlTaskRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateRecordingRuleYamlTaskResponseParams struct {
	// <p>Yaml配置id， 可以关联多子任务</p>
	YamlId *string `json:"YamlId,omitnil,omitempty" name:"YamlId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateRecordingRuleYamlTaskResponse struct {
	*tchttp.BaseResponse
	Response *CreateRecordingRuleYamlTaskResponseParams `json:"Response"`
}

func (r *CreateRecordingRuleYamlTaskResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateRecordingRuleYamlTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateRemoteWriteTaskRequestParams struct {
	// <p>日志主题 ID</p>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>任务名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>目标服务名称</p>
	Target *string `json:"Target,omitnil,omitempty" name:"Target"`

	// <p>目标地址</p>
	RemoteWriteURL *string `json:"RemoteWriteURL,omitnil,omitempty" name:"RemoteWriteURL"`

	// <p>鉴权类型<br>0: 无鉴权<br>1: basic_auth<br>2: token</p>
	AuthType *uint64 `json:"AuthType,omitnil,omitempty" name:"AuthType"`

	// <p>网络类型： 1 内网 2外网</p>
	NetType *uint64 `json:"NetType,omitnil,omitempty" name:"NetType"`

	// <p>私有网络id</p>
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// <p>鉴权信息</p>
	AuthInfo *RemoteWriteAuthInfo `json:"AuthInfo,omitnil,omitempty" name:"AuthInfo"`

	// <p>后端服务类型<br>0 CVM<br>1025 CLB</p>
	VirtualGatewayType *int64 `json:"VirtualGatewayType,omitnil,omitempty" name:"VirtualGatewayType"`

	// <p>云时序数据库实例ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>是否开启投递服务日志。1：关闭，2：开启。 默认值：2</p>
	HasServicesLog *uint64 `json:"HasServicesLog,omitnil,omitempty" name:"HasServicesLog"`
}

type CreateRemoteWriteTaskRequest struct {
	*tchttp.BaseRequest
	
	// <p>日志主题 ID</p>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>任务名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>目标服务名称</p>
	Target *string `json:"Target,omitnil,omitempty" name:"Target"`

	// <p>目标地址</p>
	RemoteWriteURL *string `json:"RemoteWriteURL,omitnil,omitempty" name:"RemoteWriteURL"`

	// <p>鉴权类型<br>0: 无鉴权<br>1: basic_auth<br>2: token</p>
	AuthType *uint64 `json:"AuthType,omitnil,omitempty" name:"AuthType"`

	// <p>网络类型： 1 内网 2外网</p>
	NetType *uint64 `json:"NetType,omitnil,omitempty" name:"NetType"`

	// <p>私有网络id</p>
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// <p>鉴权信息</p>
	AuthInfo *RemoteWriteAuthInfo `json:"AuthInfo,omitnil,omitempty" name:"AuthInfo"`

	// <p>后端服务类型<br>0 CVM<br>1025 CLB</p>
	VirtualGatewayType *int64 `json:"VirtualGatewayType,omitnil,omitempty" name:"VirtualGatewayType"`

	// <p>云时序数据库实例ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>是否开启投递服务日志。1：关闭，2：开启。 默认值：2</p>
	HasServicesLog *uint64 `json:"HasServicesLog,omitnil,omitempty" name:"HasServicesLog"`
}

func (r *CreateRemoteWriteTaskRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateRemoteWriteTaskRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TopicId")
	delete(f, "Name")
	delete(f, "Target")
	delete(f, "RemoteWriteURL")
	delete(f, "AuthType")
	delete(f, "NetType")
	delete(f, "VpcId")
	delete(f, "AuthInfo")
	delete(f, "VirtualGatewayType")
	delete(f, "InstanceId")
	delete(f, "HasServicesLog")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateRemoteWriteTaskRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateRemoteWriteTaskResponseParams struct {
	// <p>remoteWrite任务id</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateRemoteWriteTaskResponse struct {
	*tchttp.BaseResponse
	Response *CreateRemoteWriteTaskResponseParams `json:"Response"`
}

func (r *CreateRemoteWriteTaskResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateRemoteWriteTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateResourceGraphProductIngestTaskRequestParams struct {
	// <p>资源图谱id</p>
	ResourceGraphId *string `json:"ResourceGraphId,omitnil,omitempty" name:"ResourceGraphId"`

	// <p>接入任务名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>待接入的云产品；支持tke、cdb、mongodb、redis</p>
	CloudProduct *string `json:"CloudProduct,omitnil,omitempty" name:"CloudProduct"`

	// <p>实例选择方案</p><p>枚举值：</p><ul><li>0： 所有示例</li><li>1： 按标签选择</li><li>2： 手动选择</li></ul>
	SelectionMode *uint64 `json:"SelectionMode,omitnil,omitempty" name:"SelectionMode"`

	// <p>实例id。当选择方式使用“指定实例”时，需要填写</p>
	InstanceIds []*string `json:"InstanceIds,omitnil,omitempty" name:"InstanceIds"`

	// <p>eBPF 采集规则</p>
	EBPFCollectRule *EBPFCollectRule `json:"EBPFCollectRule,omitnil,omitempty" name:"EBPFCollectRule"`

	// <p>标签。当实例选择方案使用“按标签选择”时，需要填写</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`
}

type CreateResourceGraphProductIngestTaskRequest struct {
	*tchttp.BaseRequest
	
	// <p>资源图谱id</p>
	ResourceGraphId *string `json:"ResourceGraphId,omitnil,omitempty" name:"ResourceGraphId"`

	// <p>接入任务名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>待接入的云产品；支持tke、cdb、mongodb、redis</p>
	CloudProduct *string `json:"CloudProduct,omitnil,omitempty" name:"CloudProduct"`

	// <p>实例选择方案</p><p>枚举值：</p><ul><li>0： 所有示例</li><li>1： 按标签选择</li><li>2： 手动选择</li></ul>
	SelectionMode *uint64 `json:"SelectionMode,omitnil,omitempty" name:"SelectionMode"`

	// <p>实例id。当选择方式使用“指定实例”时，需要填写</p>
	InstanceIds []*string `json:"InstanceIds,omitnil,omitempty" name:"InstanceIds"`

	// <p>eBPF 采集规则</p>
	EBPFCollectRule *EBPFCollectRule `json:"EBPFCollectRule,omitnil,omitempty" name:"EBPFCollectRule"`

	// <p>标签。当实例选择方案使用“按标签选择”时，需要填写</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`
}

func (r *CreateResourceGraphProductIngestTaskRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateResourceGraphProductIngestTaskRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ResourceGraphId")
	delete(f, "Name")
	delete(f, "CloudProduct")
	delete(f, "SelectionMode")
	delete(f, "InstanceIds")
	delete(f, "EBPFCollectRule")
	delete(f, "Tags")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateResourceGraphProductIngestTaskRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateResourceGraphProductIngestTaskResponseParams struct {
	// <p>接入任务id</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>接入任务状态</p><p>枚举值：</p><ul><li>0： 初始化中</li><li>1： 正常</li><li>2： 接入失败</li><li>3： 删除中</li><li>4： 已删除</li><li>5： 删除失败</li><li>6： 修改中</li><li>7： 修改失败</li></ul>
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateResourceGraphProductIngestTaskResponse struct {
	*tchttp.BaseResponse
	Response *CreateResourceGraphProductIngestTaskResponseParams `json:"Response"`
}

func (r *CreateResourceGraphProductIngestTaskResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateResourceGraphProductIngestTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateResourceGraphRequestParams struct {
	// <p>资源图谱名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>资源图谱描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>标签描述列表，通过指定该参数可以同时绑定标签到相应的主题。最大支持10个标签键值对，同一个资源只能绑定到同一个标签键下。</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`
}

type CreateResourceGraphRequest struct {
	*tchttp.BaseRequest
	
	// <p>资源图谱名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>资源图谱描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>标签描述列表，通过指定该参数可以同时绑定标签到相应的主题。最大支持10个标签键值对，同一个资源只能绑定到同一个标签键下。</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`
}

func (r *CreateResourceGraphRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateResourceGraphRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Name")
	delete(f, "Description")
	delete(f, "Tags")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateResourceGraphRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateResourceGraphResponseParams struct {
	// <p>资源图谱id</p>
	ResourceGraphId *string `json:"ResourceGraphId,omitnil,omitempty" name:"ResourceGraphId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateResourceGraphResponse struct {
	*tchttp.BaseResponse
	Response *CreateResourceGraphResponseParams `json:"Response"`
}

func (r *CreateResourceGraphResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateResourceGraphResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateS3RechargeRequestParams struct {
	// <p>日志主题Id。</p><ul><li>通过<a href="https://cloud.tencent.com/document/product/614/56454">获取日志主题列表</a>获取日志主题Id。</li></ul>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>s3导入任务名称,最大支持128个字节。</p><p>同一个TopicId下的s3任务Name必须唯一</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>s3存储桶</p>
	Bucket *string `json:"Bucket,omitnil,omitempty" name:"Bucket"`

	// <p>地域</p>
	S3Region *string `json:"S3Region,omitnil,omitempty" name:"S3Region"`

	// <p>访问密钥 ID（Access Key ID）</p>
	AccessKeyId *string `json:"AccessKeyId,omitnil,omitempty" name:"AccessKeyId"`

	// <p>访问密钥Key（Secret Access Key）</p>
	SecretAccessKey *string `json:"SecretAccessKey,omitnil,omitempty" name:"SecretAccessKey"`

	// <p>采集的日志类型，json_log代表json格式日志，delimiter_log代表分隔符格式日志，minimalist_log代表单行全文；<br>默认为minimalist_log</p>
	LogType *string `json:"LogType,omitnil,omitempty" name:"LogType"`

	// <p>自定义端点</p>
	Endpoint *string `json:"Endpoint,omitnil,omitempty" name:"Endpoint"`

	// <p>s3文件所在文件夹的前缀。默认为空，投递存储桶下所有的文件。</p>
	Prefix *string `json:"Prefix,omitnil,omitempty" name:"Prefix"`

	// <p>压缩模式。支持: &quot;&quot;, &quot;gzip&quot;, &quot;lzop&quot;, &quot;snappy&quot;。</p><p>默认值：不压缩</p>
	Compress *string `json:"Compress,omitnil,omitempty" name:"Compress"`

	// <p>提取规则，如果设置了ExtractRule，则必须设置LogType</p>
	ExtractRuleInfo *ExtractRuleInfo `json:"ExtractRuleInfo,omitnil,omitempty" name:"ExtractRuleInfo"`

	// <p>s3导入任务类型.</p><p>枚举值：</p><ul><li>1： 一次性导入任务</li><li>2： 持续性导入任务</li></ul><p>默认值：1</p>
	TaskType *uint64 `json:"TaskType,omitnil,omitempty" name:"TaskType"`

	// <p>是否启用SQS。</p><p>默认值：false</p><p>仅允许 TaskType=2是为true。</p>
	SQSEnabled *bool `json:"SQSEnabled,omitnil,omitempty" name:"SQSEnabled"`

	// <p>SQS队列URL。SqsEnabled=true 时必填非空标准队列 URL；默认空字符串，不隐式开启 SQS，关闭时不生效。</p>
	SQSUrl *string `json:"SQSUrl,omitnil,omitempty" name:"SQSUrl"`
}

type CreateS3RechargeRequest struct {
	*tchttp.BaseRequest
	
	// <p>日志主题Id。</p><ul><li>通过<a href="https://cloud.tencent.com/document/product/614/56454">获取日志主题列表</a>获取日志主题Id。</li></ul>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>s3导入任务名称,最大支持128个字节。</p><p>同一个TopicId下的s3任务Name必须唯一</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>s3存储桶</p>
	Bucket *string `json:"Bucket,omitnil,omitempty" name:"Bucket"`

	// <p>地域</p>
	S3Region *string `json:"S3Region,omitnil,omitempty" name:"S3Region"`

	// <p>访问密钥 ID（Access Key ID）</p>
	AccessKeyId *string `json:"AccessKeyId,omitnil,omitempty" name:"AccessKeyId"`

	// <p>访问密钥Key（Secret Access Key）</p>
	SecretAccessKey *string `json:"SecretAccessKey,omitnil,omitempty" name:"SecretAccessKey"`

	// <p>采集的日志类型，json_log代表json格式日志，delimiter_log代表分隔符格式日志，minimalist_log代表单行全文；<br>默认为minimalist_log</p>
	LogType *string `json:"LogType,omitnil,omitempty" name:"LogType"`

	// <p>自定义端点</p>
	Endpoint *string `json:"Endpoint,omitnil,omitempty" name:"Endpoint"`

	// <p>s3文件所在文件夹的前缀。默认为空，投递存储桶下所有的文件。</p>
	Prefix *string `json:"Prefix,omitnil,omitempty" name:"Prefix"`

	// <p>压缩模式。支持: &quot;&quot;, &quot;gzip&quot;, &quot;lzop&quot;, &quot;snappy&quot;。</p><p>默认值：不压缩</p>
	Compress *string `json:"Compress,omitnil,omitempty" name:"Compress"`

	// <p>提取规则，如果设置了ExtractRule，则必须设置LogType</p>
	ExtractRuleInfo *ExtractRuleInfo `json:"ExtractRuleInfo,omitnil,omitempty" name:"ExtractRuleInfo"`

	// <p>s3导入任务类型.</p><p>枚举值：</p><ul><li>1： 一次性导入任务</li><li>2： 持续性导入任务</li></ul><p>默认值：1</p>
	TaskType *uint64 `json:"TaskType,omitnil,omitempty" name:"TaskType"`

	// <p>是否启用SQS。</p><p>默认值：false</p><p>仅允许 TaskType=2是为true。</p>
	SQSEnabled *bool `json:"SQSEnabled,omitnil,omitempty" name:"SQSEnabled"`

	// <p>SQS队列URL。SqsEnabled=true 时必填非空标准队列 URL；默认空字符串，不隐式开启 SQS，关闭时不生效。</p>
	SQSUrl *string `json:"SQSUrl,omitnil,omitempty" name:"SQSUrl"`
}

func (r *CreateS3RechargeRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateS3RechargeRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TopicId")
	delete(f, "Name")
	delete(f, "Bucket")
	delete(f, "S3Region")
	delete(f, "AccessKeyId")
	delete(f, "SecretAccessKey")
	delete(f, "LogType")
	delete(f, "Endpoint")
	delete(f, "Prefix")
	delete(f, "Compress")
	delete(f, "ExtractRuleInfo")
	delete(f, "TaskType")
	delete(f, "SQSEnabled")
	delete(f, "SQSUrl")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateS3RechargeRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateS3RechargeResponseParams struct {
	// <p>导入任务Id</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateS3RechargeResponse struct {
	*tchttp.BaseResponse
	Response *CreateS3RechargeResponseParams `json:"Response"`
}

func (r *CreateS3RechargeResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateS3RechargeResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateScheduledSqlRequestParams struct {
	// <p>源日志主题ID- 通过<a href="https://cloud.tencent.com/document/product/614/56454">获取日志主题列表</a>获取日志主题Id。</p>
	SrcTopicId *string `json:"SrcTopicId,omitnil,omitempty" name:"SrcTopicId"`

	// <p>任务名称，0~255字符</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>任务启动状态.  1开启,  2关闭</p>
	EnableFlag *int64 `json:"EnableFlag,omitnil,omitempty" name:"EnableFlag"`

	// <p>定时SQL分析目标日志主题</p>
	DstResource *ScheduledSqlResouceInfo `json:"DstResource,omitnil,omitempty" name:"DstResource"`

	// <p>查询语句</p>
	ScheduledSqlContent *string `json:"ScheduledSqlContent,omitnil,omitempty" name:"ScheduledSqlContent"`

	// <p>调度开始时间,Unix时间戳，单位ms</p>
	ProcessStartTime *uint64 `json:"ProcessStartTime,omitnil,omitempty" name:"ProcessStartTime"`

	// <p>调度类型，1:持续运行 2:指定时间范围</p>
	ProcessType *int64 `json:"ProcessType,omitnil,omitempty" name:"ProcessType"`

	// <p>调度周期(分钟)，1~1440分钟</p>
	ProcessPeriod *int64 `json:"ProcessPeriod,omitnil,omitempty" name:"ProcessPeriod"`

	// <p>单次查询的时间窗口,如果您的目标主题为指标主题，建议该参数的大小不超过30分钟，否则可能转指标失败。</p>
	ProcessTimeWindow *string `json:"ProcessTimeWindow,omitnil,omitempty" name:"ProcessTimeWindow"`

	// <p>执行延迟(秒)，0~120秒，默认60秒</p>
	ProcessDelay *int64 `json:"ProcessDelay,omitnil,omitempty" name:"ProcessDelay"`

	// <p>源topicId的地域信息,支持地域见 <a href="https://cloud.tencent.com/document/api/614/56474#.E5.9C.B0.E5.9F.9F.E5.88.97.E8.A1.A8">地域列表</a> 文档</p>
	SrcTopicRegion *string `json:"SrcTopicRegion,omitnil,omitempty" name:"SrcTopicRegion"`

	// <p>调度时间单位</p><p>取值范围：[1, 2]</p><p>默认值：1</p><p>默认值为1（分钟），其他值2（秒）</p>
	ProcessPeriodUnit *int64 `json:"ProcessPeriodUnit,omitnil,omitempty" name:"ProcessPeriodUnit"`

	// <p>调度结束时间，当ProcessType=2时为必传字段, Unix时间戳，单位ms</p>
	ProcessEndTime *uint64 `json:"ProcessEndTime,omitnil,omitempty" name:"ProcessEndTime"`

	// <p>查询语法规则。 默认值为0。0：Lucene语法，1：CQL语法</p>
	SyntaxRule *uint64 `json:"SyntaxRule,omitnil,omitempty" name:"SyntaxRule"`

	// <p>是否开启投递服务日志。1：关闭，2：开启。</p>
	HasServicesLog *uint64 `json:"HasServicesLog,omitnil,omitempty" name:"HasServicesLog"`

	// <p>全文检索标记。1：关闭，2：打开。默认：1</p>
	FullQuery *uint64 `json:"FullQuery,omitnil,omitempty" name:"FullQuery"`
}

type CreateScheduledSqlRequest struct {
	*tchttp.BaseRequest
	
	// <p>源日志主题ID- 通过<a href="https://cloud.tencent.com/document/product/614/56454">获取日志主题列表</a>获取日志主题Id。</p>
	SrcTopicId *string `json:"SrcTopicId,omitnil,omitempty" name:"SrcTopicId"`

	// <p>任务名称，0~255字符</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>任务启动状态.  1开启,  2关闭</p>
	EnableFlag *int64 `json:"EnableFlag,omitnil,omitempty" name:"EnableFlag"`

	// <p>定时SQL分析目标日志主题</p>
	DstResource *ScheduledSqlResouceInfo `json:"DstResource,omitnil,omitempty" name:"DstResource"`

	// <p>查询语句</p>
	ScheduledSqlContent *string `json:"ScheduledSqlContent,omitnil,omitempty" name:"ScheduledSqlContent"`

	// <p>调度开始时间,Unix时间戳，单位ms</p>
	ProcessStartTime *uint64 `json:"ProcessStartTime,omitnil,omitempty" name:"ProcessStartTime"`

	// <p>调度类型，1:持续运行 2:指定时间范围</p>
	ProcessType *int64 `json:"ProcessType,omitnil,omitempty" name:"ProcessType"`

	// <p>调度周期(分钟)，1~1440分钟</p>
	ProcessPeriod *int64 `json:"ProcessPeriod,omitnil,omitempty" name:"ProcessPeriod"`

	// <p>单次查询的时间窗口,如果您的目标主题为指标主题，建议该参数的大小不超过30分钟，否则可能转指标失败。</p>
	ProcessTimeWindow *string `json:"ProcessTimeWindow,omitnil,omitempty" name:"ProcessTimeWindow"`

	// <p>执行延迟(秒)，0~120秒，默认60秒</p>
	ProcessDelay *int64 `json:"ProcessDelay,omitnil,omitempty" name:"ProcessDelay"`

	// <p>源topicId的地域信息,支持地域见 <a href="https://cloud.tencent.com/document/api/614/56474#.E5.9C.B0.E5.9F.9F.E5.88.97.E8.A1.A8">地域列表</a> 文档</p>
	SrcTopicRegion *string `json:"SrcTopicRegion,omitnil,omitempty" name:"SrcTopicRegion"`

	// <p>调度时间单位</p><p>取值范围：[1, 2]</p><p>默认值：1</p><p>默认值为1（分钟），其他值2（秒）</p>
	ProcessPeriodUnit *int64 `json:"ProcessPeriodUnit,omitnil,omitempty" name:"ProcessPeriodUnit"`

	// <p>调度结束时间，当ProcessType=2时为必传字段, Unix时间戳，单位ms</p>
	ProcessEndTime *uint64 `json:"ProcessEndTime,omitnil,omitempty" name:"ProcessEndTime"`

	// <p>查询语法规则。 默认值为0。0：Lucene语法，1：CQL语法</p>
	SyntaxRule *uint64 `json:"SyntaxRule,omitnil,omitempty" name:"SyntaxRule"`

	// <p>是否开启投递服务日志。1：关闭，2：开启。</p>
	HasServicesLog *uint64 `json:"HasServicesLog,omitnil,omitempty" name:"HasServicesLog"`

	// <p>全文检索标记。1：关闭，2：打开。默认：1</p>
	FullQuery *uint64 `json:"FullQuery,omitnil,omitempty" name:"FullQuery"`
}

func (r *CreateScheduledSqlRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateScheduledSqlRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "SrcTopicId")
	delete(f, "Name")
	delete(f, "EnableFlag")
	delete(f, "DstResource")
	delete(f, "ScheduledSqlContent")
	delete(f, "ProcessStartTime")
	delete(f, "ProcessType")
	delete(f, "ProcessPeriod")
	delete(f, "ProcessTimeWindow")
	delete(f, "ProcessDelay")
	delete(f, "SrcTopicRegion")
	delete(f, "ProcessPeriodUnit")
	delete(f, "ProcessEndTime")
	delete(f, "SyntaxRule")
	delete(f, "HasServicesLog")
	delete(f, "FullQuery")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateScheduledSqlRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateScheduledSqlResponseParams struct {
	// <p>任务id</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateScheduledSqlResponse struct {
	*tchttp.BaseResponse
	Response *CreateScheduledSqlResponseParams `json:"Response"`
}

func (r *CreateScheduledSqlResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateScheduledSqlResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateSearchViewRequestParams struct {
	// <p>日志集id</p><p>查询视图所属的日志集，仅用于管理查询视图，查询视图中包含的主题可与该日志集无关</p>
	LogsetId *string `json:"LogsetId,omitnil,omitempty" name:"LogsetId"`

	// <p>日志集所属地域</p><p>参数格式：ap-guangzhou</p>
	LogsetRegion *string `json:"LogsetRegion,omitnil,omitempty" name:"LogsetRegion"`

	// <p>视图名称</p><p>入参限制：最大支持255字符，不能包含&quot;|&quot;字符。</p>
	ViewName *string `json:"ViewName,omitnil,omitempty" name:"ViewName"`

	// <p>视图类型</p><p>枚举值：</p><ul><li>log： 日志主题</li><li>metric： 指标主题</li></ul><p>Topics字段中配置的主题类型应该与ViewType类型匹配</p>
	ViewType *string `json:"ViewType,omitnil,omitempty" name:"ViewType"`

	// <p>查询视图中包含的主题，最大可包含10个主题</p><p>Topics字段中配置的主题信息应该与ViewType类型匹配</p>
	Topics []*ViewSearchTopic `json:"Topics,omitnil,omitempty" name:"Topics"`

	// <p>自定义查询视图id前缀</p><p>参数格式：<code>^[a-z0-9][a-z0-9_-]{1,61}[a-z0-9]$</code></p><p>创建成功的查询视图 ViewId 格式为 ${ViewIdPrefix}-view</p>
	ViewIdPrefix *string `json:"ViewIdPrefix,omitnil,omitempty" name:"ViewIdPrefix"`

	// <p>描述信息</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`
}

type CreateSearchViewRequest struct {
	*tchttp.BaseRequest
	
	// <p>日志集id</p><p>查询视图所属的日志集，仅用于管理查询视图，查询视图中包含的主题可与该日志集无关</p>
	LogsetId *string `json:"LogsetId,omitnil,omitempty" name:"LogsetId"`

	// <p>日志集所属地域</p><p>参数格式：ap-guangzhou</p>
	LogsetRegion *string `json:"LogsetRegion,omitnil,omitempty" name:"LogsetRegion"`

	// <p>视图名称</p><p>入参限制：最大支持255字符，不能包含&quot;|&quot;字符。</p>
	ViewName *string `json:"ViewName,omitnil,omitempty" name:"ViewName"`

	// <p>视图类型</p><p>枚举值：</p><ul><li>log： 日志主题</li><li>metric： 指标主题</li></ul><p>Topics字段中配置的主题类型应该与ViewType类型匹配</p>
	ViewType *string `json:"ViewType,omitnil,omitempty" name:"ViewType"`

	// <p>查询视图中包含的主题，最大可包含10个主题</p><p>Topics字段中配置的主题信息应该与ViewType类型匹配</p>
	Topics []*ViewSearchTopic `json:"Topics,omitnil,omitempty" name:"Topics"`

	// <p>自定义查询视图id前缀</p><p>参数格式：<code>^[a-z0-9][a-z0-9_-]{1,61}[a-z0-9]$</code></p><p>创建成功的查询视图 ViewId 格式为 ${ViewIdPrefix}-view</p>
	ViewIdPrefix *string `json:"ViewIdPrefix,omitnil,omitempty" name:"ViewIdPrefix"`

	// <p>描述信息</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`
}

func (r *CreateSearchViewRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateSearchViewRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "LogsetId")
	delete(f, "LogsetRegion")
	delete(f, "ViewName")
	delete(f, "ViewType")
	delete(f, "Topics")
	delete(f, "ViewIdPrefix")
	delete(f, "Description")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateSearchViewRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateSearchViewResponseParams struct {
	// <p>视图ID</p>
	ViewId *string `json:"ViewId,omitnil,omitempty" name:"ViewId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateSearchViewResponse struct {
	*tchttp.BaseResponse
	Response *CreateSearchViewResponseParams `json:"Response"`
}

func (r *CreateSearchViewResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateSearchViewResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateShipperRequestParams struct {
	// <p>创建的投递规则所属的日志主题Id。</p><ul><li>通过<a href="https://cloud.tencent.com/document/product/614/56454">获取日志主题列表</a>获取日志主题Id。</li></ul>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>COS存储桶，详见产品支持的<a href="https://cloud.tencent.com/document/product/436/13312">存储桶命名规范</a>。    </p><ul><li>通过<a href="https://cloud.tencent.com/document/product/436/8291">GET Service（List Buckets）</a>获取COS存储桶。</li></ul>
	Bucket *string `json:"Bucket,omitnil,omitempty" name:"Bucket"`

	// <p>投递规则投递的新的目录前缀。</p><ul><li>仅支持0-9A-Za-z-_/</li><li>最大支持256个字符</li></ul>
	Prefix *string `json:"Prefix,omitnil,omitempty" name:"Prefix"`

	// <p>投递规则的名字。最大支持255个字符</p>
	ShipperName *string `json:"ShipperName,omitnil,omitempty" name:"ShipperName"`

	// <p>投递的时间间隔，单位 秒，默认300，范围 300-900</p>
	Interval *uint64 `json:"Interval,omitnil,omitempty" name:"Interval"`

	// <p>投递的文件的最大值，单位 MB，默认256，范围 5-256</p>
	MaxSize *uint64 `json:"MaxSize,omitnil,omitempty" name:"MaxSize"`

	// <p>投递日志的过滤规则，匹配的日志进行投递，各rule之间是and关系，最多5个，数组为空则表示不过滤而全部投递</p>
	FilterRules []*FilterRuleInfo `json:"FilterRules,omitnil,omitempty" name:"FilterRules"`

	// <p>投递日志的分区规则，支持strftime的时间格式表示</p>
	Partition *string `json:"Partition,omitnil,omitempty" name:"Partition"`

	// <p>投递日志的压缩配置</p>
	Compress *CompressInfo `json:"Compress,omitnil,omitempty" name:"Compress"`

	// <p>投递日志的内容格式配置</p>
	Content *ContentInfo `json:"Content,omitnil,omitempty" name:"Content"`

	// <p>投递文件命名配置，0：随机数命名，1：投递时间命名，默认0（随机数命名）</p>
	FilenameMode *uint64 `json:"FilenameMode,omitnil,omitempty" name:"FilenameMode"`

	// <p>投递数据范围的开始时间点（秒级时间戳），不能超出日志主题的生命周期起点。<br>如果用户不填写，默认为用户新建投递任务的时间。</p>
	StartTime *int64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>投递数据范围的结束时间点（秒级时间戳），不能填写未来时间。<br>如果用户不填写，默认为持续投递，即无限。</p>
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>对象存储类型，默认值为 STANDARD。枚举值请参见<a href="https://cloud.tencent.com/document/product/436/33417"> 存储类型概述</a> 文档。<br>参考值有：</p><ul><li>STANDARD：标准存储</li><li>STANDARD_IA：低频存储</li><li>ARCHIVE：归档存储</li><li>DEEP_ARCHIVE：深度归档存储</li><li>MAZ_STANDARD：标准存储（多 AZ）</li><li>MAZ_STANDARD_IA：低频存储（多 AZ）</li><li>INTELLIGENT_TIERING：智能分层存储</li><li>MAZ_INTELLIGENT_TIERING：智能分层存储（多 AZ）</li></ul>
	StorageType *string `json:"StorageType,omitnil,omitempty" name:"StorageType"`

	// <p>角色访问描述名 <a href="https://cloud.tencent.com/document/product/598/19381">创建角色</a></p>
	RoleArn *string `json:"RoleArn,omitnil,omitempty" name:"RoleArn"`

	// <p>外部ID</p>
	ExternalId *string `json:"ExternalId,omitnil,omitempty" name:"ExternalId"`

	// <p>用于生成投递到COS 的文件路径中的时间变量</p><p>入参限制：支持下面时区列表</p><ul><li>GMT-12:00</li><li>GMT-11:00</li><li>GMT-10:00</li><li>GMT-09:30</li><li>GMT-09:00</li><li>GMT-08:00</li><li>GMT-07:00</li><li>GMT-06:00</li><li>GMT-05:00</li><li>GMT-04:00</li><li>GMT-03:30</li><li>GMT-03:00</li><li>GMT-02:00</li><li>GMT-01:00</li><li>GMT+00:00</li><li>GMT+01:00</li><li>GMT+02:00</li><li>GMT+03:30</li><li>GMT+04:00</li><li>GMT+04:30</li><li>GMT+05:00</li><li>GMT+05:30</li><li>GMT+05:45</li><li>GMT+06:00</li><li>GMT+06:30</li><li>GMT+07:00</li><li>GMT+08:00</li><li>GMT+09:00</li><li>GMT+09:30</li><li>GMT+10:00</li><li>GMT+10:30</li><li>GMT+11:00</li><li>GMT+11:30</li><li>GMT+12:00</li><li>GMT+12:45</li><li>GMT+13:00</li><li>GMT+14:00</li><li>UTC-11:00</li><li>UTC-10:00</li><li>UTC-09:00</li><li>UTC-08:00</li><li>UTC-12:00</li><li>UTC-07:00</li><li>UTC-06:00</li><li>UTC-05:00</li><li>UTC-04:30</li><li>UTC-04:00</li><li>UTC-03:30</li><li>UTC-03:00</li><li>UTC-02:00</li><li>UTC-01:00</li><li>UTC+00:00</li><li>UTC+01:00</li><li>UTC+02:00</li><li>UTC+03:00</li><li>UTC+03:30</li><li>UTC+04:00</li><li>UTC+04:30</li><li>UTC+05:00</li><li>UTC+05:45</li><li>UTC+06:00</li><li>UTC+06:30</li><li>UTC+07:00</li><li>UTC+08:00</li><li>UTC+09:00</li><li>UTC+09:30</li><li>UTC+10:00</li><li>UTC+11:00</li><li>UTC+12:00</li><li>UTC+13:00</li></ul>
	TimeZone *string `json:"TimeZone,omitnil,omitempty" name:"TimeZone"`

	// <p>预过滤处理-对写入COS原始数据进行预过滤处理</p>
	DSLFilter *string `json:"DSLFilter,omitnil,omitempty" name:"DSLFilter"`
}

type CreateShipperRequest struct {
	*tchttp.BaseRequest
	
	// <p>创建的投递规则所属的日志主题Id。</p><ul><li>通过<a href="https://cloud.tencent.com/document/product/614/56454">获取日志主题列表</a>获取日志主题Id。</li></ul>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>COS存储桶，详见产品支持的<a href="https://cloud.tencent.com/document/product/436/13312">存储桶命名规范</a>。    </p><ul><li>通过<a href="https://cloud.tencent.com/document/product/436/8291">GET Service（List Buckets）</a>获取COS存储桶。</li></ul>
	Bucket *string `json:"Bucket,omitnil,omitempty" name:"Bucket"`

	// <p>投递规则投递的新的目录前缀。</p><ul><li>仅支持0-9A-Za-z-_/</li><li>最大支持256个字符</li></ul>
	Prefix *string `json:"Prefix,omitnil,omitempty" name:"Prefix"`

	// <p>投递规则的名字。最大支持255个字符</p>
	ShipperName *string `json:"ShipperName,omitnil,omitempty" name:"ShipperName"`

	// <p>投递的时间间隔，单位 秒，默认300，范围 300-900</p>
	Interval *uint64 `json:"Interval,omitnil,omitempty" name:"Interval"`

	// <p>投递的文件的最大值，单位 MB，默认256，范围 5-256</p>
	MaxSize *uint64 `json:"MaxSize,omitnil,omitempty" name:"MaxSize"`

	// <p>投递日志的过滤规则，匹配的日志进行投递，各rule之间是and关系，最多5个，数组为空则表示不过滤而全部投递</p>
	FilterRules []*FilterRuleInfo `json:"FilterRules,omitnil,omitempty" name:"FilterRules"`

	// <p>投递日志的分区规则，支持strftime的时间格式表示</p>
	Partition *string `json:"Partition,omitnil,omitempty" name:"Partition"`

	// <p>投递日志的压缩配置</p>
	Compress *CompressInfo `json:"Compress,omitnil,omitempty" name:"Compress"`

	// <p>投递日志的内容格式配置</p>
	Content *ContentInfo `json:"Content,omitnil,omitempty" name:"Content"`

	// <p>投递文件命名配置，0：随机数命名，1：投递时间命名，默认0（随机数命名）</p>
	FilenameMode *uint64 `json:"FilenameMode,omitnil,omitempty" name:"FilenameMode"`

	// <p>投递数据范围的开始时间点（秒级时间戳），不能超出日志主题的生命周期起点。<br>如果用户不填写，默认为用户新建投递任务的时间。</p>
	StartTime *int64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>投递数据范围的结束时间点（秒级时间戳），不能填写未来时间。<br>如果用户不填写，默认为持续投递，即无限。</p>
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>对象存储类型，默认值为 STANDARD。枚举值请参见<a href="https://cloud.tencent.com/document/product/436/33417"> 存储类型概述</a> 文档。<br>参考值有：</p><ul><li>STANDARD：标准存储</li><li>STANDARD_IA：低频存储</li><li>ARCHIVE：归档存储</li><li>DEEP_ARCHIVE：深度归档存储</li><li>MAZ_STANDARD：标准存储（多 AZ）</li><li>MAZ_STANDARD_IA：低频存储（多 AZ）</li><li>INTELLIGENT_TIERING：智能分层存储</li><li>MAZ_INTELLIGENT_TIERING：智能分层存储（多 AZ）</li></ul>
	StorageType *string `json:"StorageType,omitnil,omitempty" name:"StorageType"`

	// <p>角色访问描述名 <a href="https://cloud.tencent.com/document/product/598/19381">创建角色</a></p>
	RoleArn *string `json:"RoleArn,omitnil,omitempty" name:"RoleArn"`

	// <p>外部ID</p>
	ExternalId *string `json:"ExternalId,omitnil,omitempty" name:"ExternalId"`

	// <p>用于生成投递到COS 的文件路径中的时间变量</p><p>入参限制：支持下面时区列表</p><ul><li>GMT-12:00</li><li>GMT-11:00</li><li>GMT-10:00</li><li>GMT-09:30</li><li>GMT-09:00</li><li>GMT-08:00</li><li>GMT-07:00</li><li>GMT-06:00</li><li>GMT-05:00</li><li>GMT-04:00</li><li>GMT-03:30</li><li>GMT-03:00</li><li>GMT-02:00</li><li>GMT-01:00</li><li>GMT+00:00</li><li>GMT+01:00</li><li>GMT+02:00</li><li>GMT+03:30</li><li>GMT+04:00</li><li>GMT+04:30</li><li>GMT+05:00</li><li>GMT+05:30</li><li>GMT+05:45</li><li>GMT+06:00</li><li>GMT+06:30</li><li>GMT+07:00</li><li>GMT+08:00</li><li>GMT+09:00</li><li>GMT+09:30</li><li>GMT+10:00</li><li>GMT+10:30</li><li>GMT+11:00</li><li>GMT+11:30</li><li>GMT+12:00</li><li>GMT+12:45</li><li>GMT+13:00</li><li>GMT+14:00</li><li>UTC-11:00</li><li>UTC-10:00</li><li>UTC-09:00</li><li>UTC-08:00</li><li>UTC-12:00</li><li>UTC-07:00</li><li>UTC-06:00</li><li>UTC-05:00</li><li>UTC-04:30</li><li>UTC-04:00</li><li>UTC-03:30</li><li>UTC-03:00</li><li>UTC-02:00</li><li>UTC-01:00</li><li>UTC+00:00</li><li>UTC+01:00</li><li>UTC+02:00</li><li>UTC+03:00</li><li>UTC+03:30</li><li>UTC+04:00</li><li>UTC+04:30</li><li>UTC+05:00</li><li>UTC+05:45</li><li>UTC+06:00</li><li>UTC+06:30</li><li>UTC+07:00</li><li>UTC+08:00</li><li>UTC+09:00</li><li>UTC+09:30</li><li>UTC+10:00</li><li>UTC+11:00</li><li>UTC+12:00</li><li>UTC+13:00</li></ul>
	TimeZone *string `json:"TimeZone,omitnil,omitempty" name:"TimeZone"`

	// <p>预过滤处理-对写入COS原始数据进行预过滤处理</p>
	DSLFilter *string `json:"DSLFilter,omitnil,omitempty" name:"DSLFilter"`
}

func (r *CreateShipperRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateShipperRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TopicId")
	delete(f, "Bucket")
	delete(f, "Prefix")
	delete(f, "ShipperName")
	delete(f, "Interval")
	delete(f, "MaxSize")
	delete(f, "FilterRules")
	delete(f, "Partition")
	delete(f, "Compress")
	delete(f, "Content")
	delete(f, "FilenameMode")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "StorageType")
	delete(f, "RoleArn")
	delete(f, "ExternalId")
	delete(f, "TimeZone")
	delete(f, "DSLFilter")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateShipperRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateShipperResponseParams struct {
	// <p>投递任务ID</p>
	ShipperId *string `json:"ShipperId,omitnil,omitempty" name:"ShipperId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateShipperResponse struct {
	*tchttp.BaseResponse
	Response *CreateShipperResponseParams `json:"Response"`
}

func (r *CreateShipperResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateShipperResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateSplunkDeliverRequestParams struct {
	// <p>日志主题id</p><ul><li>通过<a href="https://cloud.tencent.com/document/product/614/56454">获取日志主题列表</a>获取日志主题Id。</li></ul>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>splunk投递任务名称；name有如下限制：- 不能为空- 长度不大于256- 只能包含aA-zZ、下划线、-、0-9</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Splunk投递任务-目标配置-网络信息</p>
	NetInfo *NetInfo `json:"NetInfo,omitnil,omitempty" name:"NetInfo"`

	// <p>Splunk投递任务元信息</p>
	MetadataInfo *MetadataInfo `json:"MetadataInfo,omitnil,omitempty" name:"MetadataInfo"`

	// <p>是否开启服务日志 1:关闭；2:开启 ;默认开启</p>
	HasServiceLog *int64 `json:"HasServiceLog,omitnil,omitempty" name:"HasServiceLog"`

	// <p>高级配置-是否启用索引器；1-不启用；2-启用；<br>默认：1</p>
	IndexAck *int64 `json:"IndexAck,omitnil,omitempty" name:"IndexAck"`

	// <p>高级配置-数据来源；不超过64个字符</p>
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`

	// <p>高级配置-数据来源类型；不超过64个字符</p>
	SourceType *string `json:"SourceType,omitnil,omitempty" name:"SourceType"`

	// <p>高级配置-Splunk写入的索引；不超过64个字符</p>
	Index *string `json:"Index,omitnil,omitempty" name:"Index"`

	// <p>高级配置-通道<br>需满足限制：如果启用索引器，那么Channel必填</p>
	Channel *string `json:"Channel,omitnil,omitempty" name:"Channel"`

	// <p>日志预过滤-数据写入 Splunk 的原始数据进行预过滤处理</p>
	DSLFilter *string `json:"DSLFilter,omitnil,omitempty" name:"DSLFilter"`

	// <p>高级配置-跨账户投递用户角色授权信息</p><p>取值参考：<a href="https://console.cloud.tencent.com/cam/role/create?payloadType=account">新建自定义角色</a></p>
	ExternalRole *ExternalRole `json:"ExternalRole,omitnil,omitempty" name:"ExternalRole"`
}

type CreateSplunkDeliverRequest struct {
	*tchttp.BaseRequest
	
	// <p>日志主题id</p><ul><li>通过<a href="https://cloud.tencent.com/document/product/614/56454">获取日志主题列表</a>获取日志主题Id。</li></ul>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>splunk投递任务名称；name有如下限制：- 不能为空- 长度不大于256- 只能包含aA-zZ、下划线、-、0-9</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Splunk投递任务-目标配置-网络信息</p>
	NetInfo *NetInfo `json:"NetInfo,omitnil,omitempty" name:"NetInfo"`

	// <p>Splunk投递任务元信息</p>
	MetadataInfo *MetadataInfo `json:"MetadataInfo,omitnil,omitempty" name:"MetadataInfo"`

	// <p>是否开启服务日志 1:关闭；2:开启 ;默认开启</p>
	HasServiceLog *int64 `json:"HasServiceLog,omitnil,omitempty" name:"HasServiceLog"`

	// <p>高级配置-是否启用索引器；1-不启用；2-启用；<br>默认：1</p>
	IndexAck *int64 `json:"IndexAck,omitnil,omitempty" name:"IndexAck"`

	// <p>高级配置-数据来源；不超过64个字符</p>
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`

	// <p>高级配置-数据来源类型；不超过64个字符</p>
	SourceType *string `json:"SourceType,omitnil,omitempty" name:"SourceType"`

	// <p>高级配置-Splunk写入的索引；不超过64个字符</p>
	Index *string `json:"Index,omitnil,omitempty" name:"Index"`

	// <p>高级配置-通道<br>需满足限制：如果启用索引器，那么Channel必填</p>
	Channel *string `json:"Channel,omitnil,omitempty" name:"Channel"`

	// <p>日志预过滤-数据写入 Splunk 的原始数据进行预过滤处理</p>
	DSLFilter *string `json:"DSLFilter,omitnil,omitempty" name:"DSLFilter"`

	// <p>高级配置-跨账户投递用户角色授权信息</p><p>取值参考：<a href="https://console.cloud.tencent.com/cam/role/create?payloadType=account">新建自定义角色</a></p>
	ExternalRole *ExternalRole `json:"ExternalRole,omitnil,omitempty" name:"ExternalRole"`
}

func (r *CreateSplunkDeliverRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateSplunkDeliverRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TopicId")
	delete(f, "Name")
	delete(f, "NetInfo")
	delete(f, "MetadataInfo")
	delete(f, "HasServiceLog")
	delete(f, "IndexAck")
	delete(f, "Source")
	delete(f, "SourceType")
	delete(f, "Index")
	delete(f, "Channel")
	delete(f, "DSLFilter")
	delete(f, "ExternalRole")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateSplunkDeliverRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateSplunkDeliverResponseParams struct {
	// <p>splunk投递任务id</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateSplunkDeliverResponse struct {
	*tchttp.BaseResponse
	Response *CreateSplunkDeliverResponseParams `json:"Response"`
}

func (r *CreateSplunkDeliverResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateSplunkDeliverResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateTopicRequestParams struct {
	// <p>日志集ID</p><ul><li>通过<a href="https://cloud.tencent.com/document/product/614/58624">获取日志集列表</a>获取日志集Id。</li></ul>
	LogsetId *string `json:"LogsetId,omitnil,omitempty" name:"LogsetId"`

	// <p>主题名称<br>名称限制</p><ul><li>不能为空字符串</li><li>不能包含字符&#39;|&#39;</li><li>不能使用以下名称[&quot;cls_service_log&quot;,&quot;loglistener_status&quot;,&quot;loglistener_alarm&quot;,&quot;loglistener_business&quot;,&quot;cls_service_metric&quot;]</li></ul>
	TopicName *string `json:"TopicName,omitnil,omitempty" name:"TopicName"`

	// <p>主题分区个数。默认创建1个，最大支持创建10个分区。</p>
	PartitionCount *int64 `json:"PartitionCount,omitnil,omitempty" name:"PartitionCount"`

	// <p>标签描述列表，通过指定该参数可以同时绑定标签到相应的主题。最大支持10个标签键值对，同一个资源只能绑定到同一个标签键下。</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>是否开启自动分裂，默认值为true</p>
	AutoSplit *bool `json:"AutoSplit,omitnil,omitempty" name:"AutoSplit"`

	// <p>开启自动分裂后，每个主题能够允许的最大分区数，默认值为50</p>
	MaxSplitPartitions *int64 `json:"MaxSplitPartitions,omitnil,omitempty" name:"MaxSplitPartitions"`

	// <p>日志主题的存储类型，可选值 hot（标准存储），cold（低频存储）；默认为hot。指标主题不支持该配置。</p>
	StorageType *string `json:"StorageType,omitnil,omitempty" name:"StorageType"`

	// <p>存储时间，单位天。</p><ul><li>日志主题：日志接入标准存储时，支持1至3600天，值为3640时代表永久保存。</li><li>日志主题：日志接入低频存储时，支持7至3600天，值为3640时代表永久保存。</li><li>指标主题：支持1至3600天，值为3640时代表永久保存。</li></ul>
	Period *int64 `json:"Period,omitnil,omitempty" name:"Period"`

	// <p>主题描述</p>
	Describes *string `json:"Describes,omitnil,omitempty" name:"Describes"`

	// <p>0：日志主题关闭日志沉降。<br>非0：日志主题开启日志沉降后标准存储的天数，HotPeriod需要大于等于7，且小于Period。<br>仅在StorageType为 hot 时生效，指标主题不支持该配置。</p>
	HotPeriod *uint64 `json:"HotPeriod,omitnil,omitempty" name:"HotPeriod"`

	// <p>加密相关参数。 支持加密地域并且开白用户可以传此参数，其他场景不能传递该参数。<br>0或者不传： 不加密<br>1：kms-cls 云产品密钥加密</p>
	Encryption *uint64 `json:"Encryption,omitnil,omitempty" name:"Encryption"`

	// <p>用户自定义 KMS 密钥信息；为空则使用默认密钥（别名 KMS-CLS）</p><p>当参数 Encryption为 1 时有效。</p>
	CustomKmsInfo *CustomKmsInfo `json:"CustomKmsInfo,omitnil,omitempty" name:"CustomKmsInfo"`

	// <p>主题类型</p><ul><li>0:日志主题，默认值</li><li>1:指标主题</li></ul>
	BizType *uint64 `json:"BizType,omitnil,omitempty" name:"BizType"`

	// <p>主题自定义ID，格式为：用户自定义部分-用户APPID。未填写该参数时将自动生成ID。</p><ul><li>用户自定义部分仅支持小写字母、数字和-，且不能以-开头和结尾，长度为3至40字符</li><li>尾部需要使用-拼接用户APPID，APPID可在https://console.cloud.tencent.com/developer页面查询。</li><li>如果指定该字段，需保证全地域唯一</li></ul>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>免鉴权开关。 false：关闭； true：开启。默认为false。<br>开启后将支持指定操作匿名访问该日志主题。详情请参见<a href="https://cloud.tencent.com/document/product/614/41035">日志主题</a>。指标主题不支持该配置。</p>
	IsWebTracking *bool `json:"IsWebTracking,omitnil,omitempty" name:"IsWebTracking"`

	// <p>主题扩展信息</p>
	Extends *TopicExtendInfo `json:"Extends,omitnil,omitempty" name:"Extends"`

	// <p>开启记录公网来源ip和服务端接收时间</p>
	IsSourceFrom *bool `json:"IsSourceFrom,omitnil,omitempty" name:"IsSourceFrom"`

	// <p>计费模式</p><p>枚举值：</p><ul><li>0： 按使用功能计费</li><li>1： 按原始日志量计费（目前仅面向少部分客户支持）</li></ul><p>默认值：0</p>
	BillingMode *uint64 `json:"BillingMode,omitnil,omitempty" name:"BillingMode"`
}

type CreateTopicRequest struct {
	*tchttp.BaseRequest
	
	// <p>日志集ID</p><ul><li>通过<a href="https://cloud.tencent.com/document/product/614/58624">获取日志集列表</a>获取日志集Id。</li></ul>
	LogsetId *string `json:"LogsetId,omitnil,omitempty" name:"LogsetId"`

	// <p>主题名称<br>名称限制</p><ul><li>不能为空字符串</li><li>不能包含字符&#39;|&#39;</li><li>不能使用以下名称[&quot;cls_service_log&quot;,&quot;loglistener_status&quot;,&quot;loglistener_alarm&quot;,&quot;loglistener_business&quot;,&quot;cls_service_metric&quot;]</li></ul>
	TopicName *string `json:"TopicName,omitnil,omitempty" name:"TopicName"`

	// <p>主题分区个数。默认创建1个，最大支持创建10个分区。</p>
	PartitionCount *int64 `json:"PartitionCount,omitnil,omitempty" name:"PartitionCount"`

	// <p>标签描述列表，通过指定该参数可以同时绑定标签到相应的主题。最大支持10个标签键值对，同一个资源只能绑定到同一个标签键下。</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>是否开启自动分裂，默认值为true</p>
	AutoSplit *bool `json:"AutoSplit,omitnil,omitempty" name:"AutoSplit"`

	// <p>开启自动分裂后，每个主题能够允许的最大分区数，默认值为50</p>
	MaxSplitPartitions *int64 `json:"MaxSplitPartitions,omitnil,omitempty" name:"MaxSplitPartitions"`

	// <p>日志主题的存储类型，可选值 hot（标准存储），cold（低频存储）；默认为hot。指标主题不支持该配置。</p>
	StorageType *string `json:"StorageType,omitnil,omitempty" name:"StorageType"`

	// <p>存储时间，单位天。</p><ul><li>日志主题：日志接入标准存储时，支持1至3600天，值为3640时代表永久保存。</li><li>日志主题：日志接入低频存储时，支持7至3600天，值为3640时代表永久保存。</li><li>指标主题：支持1至3600天，值为3640时代表永久保存。</li></ul>
	Period *int64 `json:"Period,omitnil,omitempty" name:"Period"`

	// <p>主题描述</p>
	Describes *string `json:"Describes,omitnil,omitempty" name:"Describes"`

	// <p>0：日志主题关闭日志沉降。<br>非0：日志主题开启日志沉降后标准存储的天数，HotPeriod需要大于等于7，且小于Period。<br>仅在StorageType为 hot 时生效，指标主题不支持该配置。</p>
	HotPeriod *uint64 `json:"HotPeriod,omitnil,omitempty" name:"HotPeriod"`

	// <p>加密相关参数。 支持加密地域并且开白用户可以传此参数，其他场景不能传递该参数。<br>0或者不传： 不加密<br>1：kms-cls 云产品密钥加密</p>
	Encryption *uint64 `json:"Encryption,omitnil,omitempty" name:"Encryption"`

	// <p>用户自定义 KMS 密钥信息；为空则使用默认密钥（别名 KMS-CLS）</p><p>当参数 Encryption为 1 时有效。</p>
	CustomKmsInfo *CustomKmsInfo `json:"CustomKmsInfo,omitnil,omitempty" name:"CustomKmsInfo"`

	// <p>主题类型</p><ul><li>0:日志主题，默认值</li><li>1:指标主题</li></ul>
	BizType *uint64 `json:"BizType,omitnil,omitempty" name:"BizType"`

	// <p>主题自定义ID，格式为：用户自定义部分-用户APPID。未填写该参数时将自动生成ID。</p><ul><li>用户自定义部分仅支持小写字母、数字和-，且不能以-开头和结尾，长度为3至40字符</li><li>尾部需要使用-拼接用户APPID，APPID可在https://console.cloud.tencent.com/developer页面查询。</li><li>如果指定该字段，需保证全地域唯一</li></ul>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>免鉴权开关。 false：关闭； true：开启。默认为false。<br>开启后将支持指定操作匿名访问该日志主题。详情请参见<a href="https://cloud.tencent.com/document/product/614/41035">日志主题</a>。指标主题不支持该配置。</p>
	IsWebTracking *bool `json:"IsWebTracking,omitnil,omitempty" name:"IsWebTracking"`

	// <p>主题扩展信息</p>
	Extends *TopicExtendInfo `json:"Extends,omitnil,omitempty" name:"Extends"`

	// <p>开启记录公网来源ip和服务端接收时间</p>
	IsSourceFrom *bool `json:"IsSourceFrom,omitnil,omitempty" name:"IsSourceFrom"`

	// <p>计费模式</p><p>枚举值：</p><ul><li>0： 按使用功能计费</li><li>1： 按原始日志量计费（目前仅面向少部分客户支持）</li></ul><p>默认值：0</p>
	BillingMode *uint64 `json:"BillingMode,omitnil,omitempty" name:"BillingMode"`
}

func (r *CreateTopicRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateTopicRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "LogsetId")
	delete(f, "TopicName")
	delete(f, "PartitionCount")
	delete(f, "Tags")
	delete(f, "AutoSplit")
	delete(f, "MaxSplitPartitions")
	delete(f, "StorageType")
	delete(f, "Period")
	delete(f, "Describes")
	delete(f, "HotPeriod")
	delete(f, "Encryption")
	delete(f, "CustomKmsInfo")
	delete(f, "BizType")
	delete(f, "TopicId")
	delete(f, "IsWebTracking")
	delete(f, "Extends")
	delete(f, "IsSourceFrom")
	delete(f, "BillingMode")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateTopicRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateTopicResponseParams struct {
	// <p>主题ID</p>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateTopicResponse struct {
	*tchttp.BaseResponse
	Response *CreateTopicResponseParams `json:"Response"`
}

func (r *CreateTopicResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateTopicResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateWebCallbackRequestParams struct {
	// 通知内容名称。最大支持255个字节
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 渠道类型。
	// 
	// WeCom:企业微信;DingTalk:钉钉;Lark:飞书;Http:自定义回调。
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// Webhook地址。
	Webhook *string `json:"Webhook,omitnil,omitempty" name:"Webhook"`

	// 请求方式。 支持POST、PUT。
	// 
	// 当Type为Http时，必填。
	Method *string `json:"Method,omitnil,omitempty" name:"Method"`

	// 秘钥。最大支持1024个字节
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`
}

type CreateWebCallbackRequest struct {
	*tchttp.BaseRequest
	
	// 通知内容名称。最大支持255个字节
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 渠道类型。
	// 
	// WeCom:企业微信;DingTalk:钉钉;Lark:飞书;Http:自定义回调。
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// Webhook地址。
	Webhook *string `json:"Webhook,omitnil,omitempty" name:"Webhook"`

	// 请求方式。 支持POST、PUT。
	// 
	// 当Type为Http时，必填。
	Method *string `json:"Method,omitnil,omitempty" name:"Method"`

	// 秘钥。最大支持1024个字节
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`
}

func (r *CreateWebCallbackRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateWebCallbackRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Name")
	delete(f, "Type")
	delete(f, "Webhook")
	delete(f, "Method")
	delete(f, "Key")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateWebCallbackRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateWebCallbackResponseParams struct {
	// 回调配置ID。
	WebCallbackId *string `json:"WebCallbackId,omitnil,omitempty" name:"WebCallbackId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateWebCallbackResponse struct {
	*tchttp.BaseResponse
	Response *CreateWebCallbackResponseParams `json:"Response"`
}

func (r *CreateWebCallbackResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateWebCallbackResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CsvInfo struct {
	// csv首行是否打印key
	PrintKey *bool `json:"PrintKey,omitnil,omitempty" name:"PrintKey"`

	// 每列key的名字
	// 注意：此字段可能返回 null，表示取不到有效值。
	Keys []*string `json:"Keys,omitnil,omitempty" name:"Keys"`

	// 各字段间的分隔符
	Delimiter *string `json:"Delimiter,omitnil,omitempty" name:"Delimiter"`

	// 若字段内容中包含分隔符，则使用该转义符包裹改字段，只能填写单引号、双引号、空字符串
	EscapeChar *string `json:"EscapeChar,omitnil,omitempty" name:"EscapeChar"`

	// 对于上面指定的不存在字段使用该内容填充
	NonExistingField *string `json:"NonExistingField,omitnil,omitempty" name:"NonExistingField"`
}

type CustomField struct {
	// <p>自定义字段键</p><p>入参限制：不能以“source_”开头；不能为空字符串；长度最多为64</p>
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// <p>自定义字段值</p><p>入参限制：长度最多为128；不能为空字符串</p>
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

type CustomKmsInfo struct {
	// <p>KMS支持的地域，详见 腾讯云-密钥管理系统 官方文档</p><p>参数格式：ap-guangzhou</p>
	KmsRegion *string `json:"KmsRegion,omitnil,omitempty" name:"KmsRegion"`

	// <p>KMS秘钥ID</p>
	KmsKeyId *string `json:"KmsKeyId,omitnil,omitempty" name:"KmsKeyId"`
}

type CustomLabel struct {
	// 标签的键。
	// - 必须以字母或下划线开头，但不可以双下划线（__）开头，后面可以跟任意字母，数字或下划线。
	// - 最大支持256个字符。
	// - key不能重复
	// 注意：此字段可能返回 null，表示取不到有效值。
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 标签的值。
	// - 最大支持256个字符。
	// 注意：此字段可能返回 null，表示取不到有效值。
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

type CustomMetricSpec struct {
	// 端口。取值范围 [1,65535]
	// 注意：此字段可能返回 null，表示取不到有效值。
	Port *string `json:"Port,omitnil,omitempty" name:"Port"`

	// Metric地址。校验格式：`^/[a-zA-Z0-9-_./]*$`
	// 注意：此字段可能返回 null，表示取不到有效值。
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`

	// 命名空间列表。
	// - 最大支持100个
	// - namespace 校验格式 `[a-z0-9]([-a-z0-9]*[a-z0-9])?` ， 长度不能超过63
	// - namespace 不能重复
	// 注意：此字段可能返回 null，表示取不到有效值。
	Namespaces []*string `json:"Namespaces,omitnil,omitempty" name:"Namespaces"`

	// Pod标签。
	// - 最大支持100个
	// 
	// 注意：此字段可能返回 null，表示取不到有效值。
	PodLabel []*Label `json:"PodLabel,omitnil,omitempty" name:"PodLabel"`
}

type DashboardInfo struct {
	// 仪表盘id
	DashboardId *string `json:"DashboardId,omitnil,omitempty" name:"DashboardId"`

	// 仪表盘名字
	DashboardName *string `json:"DashboardName,omitnil,omitempty" name:"DashboardName"`

	// 仪表盘数据
	Data *string `json:"Data,omitnil,omitempty" name:"Data"`

	// 创建仪表盘的时间。格式：YYYY-MM-DD HH:MM:SS
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// AssumerUin非空则表示创建该日志主题的服务方Uin
	AssumerUin *uint64 `json:"AssumerUin,omitnil,omitempty" name:"AssumerUin"`

	// RoleName非空则表示创建该日志主题的服务方使用的角色
	RoleName *string `json:"RoleName,omitnil,omitempty" name:"RoleName"`

	// AssumerName非空则表示创建该日志主题的服务方名称
	AssumerName *string `json:"AssumerName,omitnil,omitempty" name:"AssumerName"`

	// 日志主题绑定的标签信息
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// 仪表盘所在地域： 为了兼容老的地域。
	DashboardRegion *string `json:"DashboardRegion,omitnil,omitempty" name:"DashboardRegion"`

	// 修改仪表盘的时间。格式：YYYY-MM-DD HH:MM:SS
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// 仪表盘对应的topic相关信息
	DashboardTopicInfos []*DashboardTopicInfo `json:"DashboardTopicInfos,omitnil,omitempty" name:"DashboardTopicInfos"`
}

type DashboardNoticeMode struct {
	// 仪表盘通知方式。
	// 
	// - Uin：腾讯云用户
	// - Group：腾讯云用户组
	// - WeCom：企业微信回调
	// - Email：自定义邮件
	// - DingTalk：钉钉
	// - Lark：飞书
	ReceiverType *string `json:"ReceiverType,omitnil,omitempty" name:"ReceiverType"`

	// 知方式对应的值。
	// - 当ReceiverType为：`WeCom`、`DingTalk`、`Lark` 时，Values必须为空，且Url字段必填。
	// - 当ReceiverType为：`Uin`、`Group`、`Email` 时，Values必填，且Url字段必须为空。
	// - 当ReceiverType为：`Uin ` 时，Values为用户id，通过 [拉取子用户](https://cloud.tencent.com/document/product/598/34587) 获取子用户 UID 。
	// - 当ReceiverType为：`Group` 时，Values为用户组id，通过 [查询用户组列表](https://cloud.tencent.com/document/product/598/34589) 获取用户组 ID 。
	// - 当ReceiverType为：`Email` 时，Values为用户邮箱信息。
	Values []*string `json:"Values,omitnil,omitempty" name:"Values"`

	// 仪表盘通知渠道。
	// 
	// -  支持：["Email","Sms","WeChat","Phone"]。
	// -  当ReceiverType为 `Email` 或 `WeCom` 时，ReceiverChannels无效。
	// 注意：此字段可能返回 null，表示取不到有效值。
	ReceiverChannels []*string `json:"ReceiverChannels,omitnil,omitempty" name:"ReceiverChannels"`

	// 订阅方式	- 回调地址。
	// - 当ReceiverType为：`WeCom`、`DingTalk`、`Lark` 时，Url字段必填为各渠道的回调地址。
	//     - 为：`WeCom` 时，Url为 企业微信回调地址。
	//     - 为：`DingTalk` 时，Url为 钉钉机器人Webhook地址。
	//     - 为：`Lark` 时，Url为 飞书机器人Webhook地址。
	// - 当ReceiverType为：`Uin`、`Group`、`Email` 时，Url字段必须为空。
	Url *string `json:"Url,omitnil,omitempty" name:"Url"`
}

type DashboardSubscribeData struct {
	// 仪表盘订阅通知方式。
	NoticeModes []*DashboardNoticeMode `json:"NoticeModes,omitnil,omitempty" name:"NoticeModes"`

	// 仪表盘订阅时间，为空标识取仪表盘默认的时间。
	// 注意：此字段可能返回 null，表示取不到有效值。
	DashboardTime []*string `json:"DashboardTime,omitnil,omitempty" name:"DashboardTime"`

	// 仪表盘订阅模板变量。
	// 注意：此字段可能返回 null，表示取不到有效值。
	TemplateVariables []*DashboardTemplateVariable `json:"TemplateVariables,omitnil,omitempty" name:"TemplateVariables"`

	// 时区。参考：https://en.wikipedia.org/wiki/List_of_tz_database_time_zones#SHANGHAI
	Timezone *string `json:"Timezone,omitnil,omitempty" name:"Timezone"`

	// 语言。 zh 中文、en`英文。
	SubscribeLanguage *string `json:"SubscribeLanguage,omitnil,omitempty" name:"SubscribeLanguage"`

	// 调用链接域名。http:// 或者 https:// 开头，不能/结尾
	JumpDomain *string `json:"JumpDomain,omitnil,omitempty" name:"JumpDomain"`

	// 自定义跳转链接。
	JumpUrl *string `json:"JumpUrl,omitnil,omitempty" name:"JumpUrl"`
}

type DashboardSubscribeInfo struct {
	// 仪表盘订阅id。
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// 仪表盘订阅名称。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 仪表盘id。
	DashboardId *string `json:"DashboardId,omitnil,omitempty" name:"DashboardId"`

	// 仪表盘订阅时间。
	Cron *string `json:"Cron,omitnil,omitempty" name:"Cron"`

	// 仪表盘订阅数据。
	SubscribeData *DashboardSubscribeData `json:"SubscribeData,omitnil,omitempty" name:"SubscribeData"`

	// 仪表盘订阅记录创建时间。格式：`YYYY-MM-DD HH:MM:SS`
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 仪表盘订阅记录更新时间。格式：`YYYY-MM-DD HH:MM:SS`
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// 仪表盘订阅记录最后一次发送成功时间。格式：`YYYY-MM-DD HH:MM:SS`
	LastTime *string `json:"LastTime,omitnil,omitempty" name:"LastTime"`

	// 腾讯云主账号Id。
	Uin *uint64 `json:"Uin,omitnil,omitempty" name:"Uin"`

	// 腾讯云主账号下的子账号Id。
	SubUin *uint64 `json:"SubUin,omitnil,omitempty" name:"SubUin"`

	// 仪表盘订阅记录最后一次发送的状态。success：全部发送成功，fail：未发送， partialSuccess：部分发送成功。
	LastStatus *string `json:"LastStatus,omitnil,omitempty" name:"LastStatus"`
}

type DashboardTemplateVariable struct {
	// key的值
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// key对应的values取值values
	Values []*string `json:"Values,omitnil,omitempty" name:"Values"`
}

type DashboardTopicInfo struct {
	// 主题id
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// topic所在的地域。
	// - 1:广州
	// - 4:上海
	// - 5:中国香港
	// - 7:上海金融
	// - 8:北京
	// - 9:新加坡
	// - 11:深圳金融
	// - 15:硅谷
	// - 16:成都
	// - 17:法兰克福
	// - 18:首尔
	// - 19:重庆
	// - 22:弗吉尼亚
	// - 23:曼谷
	// - 25:东京
	// - 33:南京
	// - 36:天津
	// - 39:台北
	// - 46:北京金融
	// - 72:雅加达
	// - 74:圣保罗
	// - 78:上海自动驾驶云
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`
}

type DataTransformResouceInfo struct {
	// <p>日志主题ID</p><ul><li>通过<a href="https://cloud.tencent.com/document/product/614/56454">获取日志主题列表</a>获取日志主题Id。</li></ul>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>别名<br>限制：不能包含字符 |。</p>
	Alias *string `json:"Alias,omitnil,omitempty" name:"Alias"`

	// <p>是否是跨账号主题，false不是跨账号主题，true是跨账号主题</p><p>默认值：false</p>
	IsCrossAccount *bool `json:"IsCrossAccount,omitnil,omitempty" name:"IsCrossAccount"`

	// <p>跨账号场景下，被投递账号给投递账号创建的角色ARN值，在被投递账号的角色里查找</p>
	RoleARN *string `json:"RoleARN,omitnil,omitempty" name:"RoleARN"`

	// <p>外部ID值，可以在被投递账号的角色-载体里找到该值</p>
	ExternalId *string `json:"ExternalId,omitnil,omitempty" name:"ExternalId"`

	// <p>目标日志主题的名称,当DataTransformType=1(前置加工任务)时, 该值和源日志主题名称的值相同.</p>
	TopicName *string `json:"TopicName,omitnil,omitempty" name:"TopicName"`

	// <p>日志集的名称</p>
	LogsetName *string `json:"LogsetName,omitnil,omitempty" name:"LogsetName"`
}

type DataTransformSqlDataSource struct {
	// 数据源类型 1:MySql;2:自建mysql;3:pgsql
	DataSource *uint64 `json:"DataSource,omitnil,omitempty" name:"DataSource"`

	// InstanceId所属地域。例如：ap-guangzhou
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// 实例Id。
	// - 当DataSource为1时，表示云数据库Mysql 实例id，如：cdb-zxcvbnm
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// mysql访问用户名
	User *string `json:"User,omitnil,omitempty" name:"User"`

	// 别名。数据加工语句中使用
	AliasName *string `json:"AliasName,omitnil,omitempty" name:"AliasName"`

	// mysql访问密码。
	Password *string `json:"Password,omitnil,omitempty" name:"Password"`
}

type DataTransformTaskInfo struct {
	// <p>数据加工任务名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>数据加工任务id</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>任务启用状态，默认为1，正常开启,  2关闭</p>
	EnableFlag *int64 `json:"EnableFlag,omitnil,omitempty" name:"EnableFlag"`

	// <p>加工任务类型，1： DSL(使用自定义加工语言的加工任务)， 2：SQL(使用sql的加工任务)</p>
	Type *int64 `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>源日志主题ID,当DataTransformType=1,代表当前任务的类型是前置加工任务,该值和目标日志主题的ID值相同.</p>
	SrcTopicId *string `json:"SrcTopicId,omitnil,omitempty" name:"SrcTopicId"`

	// <p>当前加工任务状态（1准备中/2运行中/3停止中/4已停止）</p>
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>创建时间<br>时间格式：yyyy-MM-dd HH:mm:ss</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>最近修改时间<br>时间格式：yyyy-MM-dd HH:mm:ss</p>
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// <p>最后启用时间，如果需要重建集群，修改该时间<br>时间格式：yyyy-MM-dd HH:mm:ss</p>
	LastEnableTime *string `json:"LastEnableTime,omitnil,omitempty" name:"LastEnableTime"`

	// <p>源日志主题名称,当DataTransformType=1,代表当前任务的类型是前置加工任务,该值和目标日志主题名称的值相同.</p>
	SrcTopicName *string `json:"SrcTopicName,omitnil,omitempty" name:"SrcTopicName"`

	// <p>日志集id</p>
	LogsetId *string `json:"LogsetId,omitnil,omitempty" name:"LogsetId"`

	// <p>加工任务目的topic_id以及别名</p>
	DstResources []*DataTransformResouceInfo `json:"DstResources,omitnil,omitempty" name:"DstResources"`

	// <p>加工逻辑函数。</p>
	EtlContent *string `json:"EtlContent,omitnil,omitempty" name:"EtlContent"`

	// <p>兜底topic_id</p>
	BackupTopicID *string `json:"BackupTopicID,omitnil,omitempty" name:"BackupTopicID"`

	// <p>超限之后是否丢弃日志数据</p>
	BackupGiveUpData *bool `json:"BackupGiveUpData,omitnil,omitempty" name:"BackupGiveUpData"`

	// <p>是否开启投递服务日志。 1关闭,2开启</p>
	HasServicesLog *uint64 `json:"HasServicesLog,omitnil,omitempty" name:"HasServicesLog"`

	// <p>任务目标日志主题数量</p>
	TaskDstCount *uint64 `json:"TaskDstCount,omitnil,omitempty" name:"TaskDstCount"`

	// <p>数据加工类型。0：标准加工任务；1：前置加工任务。当该值=1时, 源日志主题和目标日志主题的名称和ID相同.</p><p>枚举值：</p><ul><li>1： 前置加工任务</li><li>0： 标准加工任务</li></ul>
	DataTransformType *uint64 `json:"DataTransformType,omitnil,omitempty" name:"DataTransformType"`

	// <p>保留失败日志状态。 1:不保留，2:保留</p>
	KeepFailureLog *uint64 `json:"KeepFailureLog,omitnil,omitempty" name:"KeepFailureLog"`

	// <p>失败日志的字段名称</p>
	FailureLogKey *string `json:"FailureLogKey,omitnil,omitempty" name:"FailureLogKey"`

	// <p>指定加工数据的开始时间，秒级时间戳。</p><ul><li>日志主题生命周期内的任意时间范围，如果超出了生命周期,只处理生命周期内有数据的部分。</li></ul>
	ProcessFromTimestamp *uint64 `json:"ProcessFromTimestamp,omitnil,omitempty" name:"ProcessFromTimestamp"`

	// <p>指定加工数据的结束时间，秒级时间戳。</p><ol><li>不可指定未来的时间</li><li>不填则表示持续执行</li></ol>
	ProcessToTimestamp *uint64 `json:"ProcessToTimestamp,omitnil,omitempty" name:"ProcessToTimestamp"`

	// <p>sql数据源信息</p>
	DataTransformSqlDataSources []*DataTransformSqlDataSource `json:"DataTransformSqlDataSources,omitnil,omitempty" name:"DataTransformSqlDataSources"`

	// <p>环境变量</p>
	EnvInfos []*EnvInfo `json:"EnvInfos,omitnil,omitempty" name:"EnvInfos"`

	// <p>前置加工任务源主题、目标主题说明</p>
	Describe *string `json:"Describe,omitnil,omitempty" name:"Describe"`
}

// Predefined struct for user
type DeleteAgentApplicationRequestParams struct {
	// <p>应用id</p>
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// <p>是否删除agent应用关联的主题</p><p>枚举值：</p><ul><li>false： 不删除agent应用关联的主题</li><li>true： 删除agent应用关联的主题</li></ul><p>默认值：false</p>
	DeleteTopics *bool `json:"DeleteTopics,omitnil,omitempty" name:"DeleteTopics"`
}

type DeleteAgentApplicationRequest struct {
	*tchttp.BaseRequest
	
	// <p>应用id</p>
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// <p>是否删除agent应用关联的主题</p><p>枚举值：</p><ul><li>false： 不删除agent应用关联的主题</li><li>true： 删除agent应用关联的主题</li></ul><p>默认值：false</p>
	DeleteTopics *bool `json:"DeleteTopics,omitnil,omitempty" name:"DeleteTopics"`
}

func (r *DeleteAgentApplicationRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteAgentApplicationRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ApplicationId")
	delete(f, "DeleteTopics")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteAgentApplicationRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteAgentApplicationResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteAgentApplicationResponse struct {
	*tchttp.BaseResponse
	Response *DeleteAgentApplicationResponseParams `json:"Response"`
}

func (r *DeleteAgentApplicationResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteAgentApplicationResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteAlarmNoticeRequestParams struct {
	// 通知渠道组ID。-通过[获取通知渠道组列表](https://cloud.tencent.com/document/api/614/56462)获取通知渠道组ID
	AlarmNoticeId *string `json:"AlarmNoticeId,omitnil,omitempty" name:"AlarmNoticeId"`
}

type DeleteAlarmNoticeRequest struct {
	*tchttp.BaseRequest
	
	// 通知渠道组ID。-通过[获取通知渠道组列表](https://cloud.tencent.com/document/api/614/56462)获取通知渠道组ID
	AlarmNoticeId *string `json:"AlarmNoticeId,omitnil,omitempty" name:"AlarmNoticeId"`
}

func (r *DeleteAlarmNoticeRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteAlarmNoticeRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "AlarmNoticeId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteAlarmNoticeRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteAlarmNoticeResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteAlarmNoticeResponse struct {
	*tchttp.BaseResponse
	Response *DeleteAlarmNoticeResponseParams `json:"Response"`
}

func (r *DeleteAlarmNoticeResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteAlarmNoticeResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteAlarmRequestParams struct {
	// 告警策略ID。
	AlarmId *string `json:"AlarmId,omitnil,omitempty" name:"AlarmId"`
}

type DeleteAlarmRequest struct {
	*tchttp.BaseRequest
	
	// 告警策略ID。
	AlarmId *string `json:"AlarmId,omitnil,omitempty" name:"AlarmId"`
}

func (r *DeleteAlarmRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteAlarmRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "AlarmId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteAlarmRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteAlarmResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteAlarmResponse struct {
	*tchttp.BaseResponse
	Response *DeleteAlarmResponseParams `json:"Response"`
}

func (r *DeleteAlarmResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteAlarmResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteAlarmShieldRequestParams struct {
	// 屏蔽规则id。通过[获取告警屏蔽配置规则](https://cloud.tencent.com/document/api/614/103650)获取屏蔽规则ID
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 通知渠道组id。通过[获取告警屏蔽配置规则](https://cloud.tencent.com/document/api/614/103650)获取通知渠道组id
	AlarmNoticeId *string `json:"AlarmNoticeId,omitnil,omitempty" name:"AlarmNoticeId"`
}

type DeleteAlarmShieldRequest struct {
	*tchttp.BaseRequest
	
	// 屏蔽规则id。通过[获取告警屏蔽配置规则](https://cloud.tencent.com/document/api/614/103650)获取屏蔽规则ID
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 通知渠道组id。通过[获取告警屏蔽配置规则](https://cloud.tencent.com/document/api/614/103650)获取通知渠道组id
	AlarmNoticeId *string `json:"AlarmNoticeId,omitnil,omitempty" name:"AlarmNoticeId"`
}

func (r *DeleteAlarmShieldRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteAlarmShieldRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TaskId")
	delete(f, "AlarmNoticeId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteAlarmShieldRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteAlarmShieldResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteAlarmShieldResponse struct {
	*tchttp.BaseResponse
	Response *DeleteAlarmShieldResponseParams `json:"Response"`
}

func (r *DeleteAlarmShieldResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteAlarmShieldResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteApiKeyRequestParams struct {
	// <p>应用ID</p>
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// <p>API Key ID</p>
	ApiKeyId *string `json:"ApiKeyId,omitnil,omitempty" name:"ApiKeyId"`
}

type DeleteApiKeyRequest struct {
	*tchttp.BaseRequest
	
	// <p>应用ID</p>
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// <p>API Key ID</p>
	ApiKeyId *string `json:"ApiKeyId,omitnil,omitempty" name:"ApiKeyId"`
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
	delete(f, "ApplicationId")
	delete(f, "ApiKeyId")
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
type DeleteCLSDeliverTaskRequestParams struct {
	// <p>任务id</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`
}

type DeleteCLSDeliverTaskRequest struct {
	*tchttp.BaseRequest
	
	// <p>任务id</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`
}

func (r *DeleteCLSDeliverTaskRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCLSDeliverTaskRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TaskId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteCLSDeliverTaskRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCLSDeliverTaskResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteCLSDeliverTaskResponse struct {
	*tchttp.BaseResponse
	Response *DeleteCLSDeliverTaskResponseParams `json:"Response"`
}

func (r *DeleteCLSDeliverTaskResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCLSDeliverTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCloudProductLogCollectionRequestParams struct {
	// <p>实例ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>云产品标识，支持枚举：CDS、CWP、CDB、TDSQL-C、MongoDB、TDStore、DCDB、MariaDB、PostgreSQL、BH、APIS</p>
	AssumerName *string `json:"AssumerName,omitnil,omitempty" name:"AssumerName"`

	// <p>日志类型，支持枚举：CDS-AUDIT、CDS-RISK、CDB-AUDIT、TDSQL-C-AUDIT、MongoDB-AUDIT、MongoDB-SlowLog、MongoDB-ErrorLog、TDMYSQL-SLOW、DCDB-AUDIT、DCDB-SLOW、DCDB-ERROR、MariaDB-AUDIT、MariaDB-SLOW、MariaDB-ERROR、PostgreSQL-SLOW、PostgreSQL-ERROR、PostgreSQL-AUDIT、BH-FILELOG、BH-COMMANDLOG、APIS-ACCESS</p>
	LogType *string `json:"LogType,omitnil,omitempty" name:"LogType"`

	// <p>云产品地域。 不同日志类型(LogType)地域入参格式存在差异， 请参考如下示例：</p><ul><li>CDS所有日志类型：ap-guangzhou</li><li>CDB-AUDIT: gz</li><li>TDSQL-C-AUDIT: gz</li><li>MongoDB-AUDIT: gz</li><li>MongoDB-SlowLog：ap-guangzhou</li><li>MongoDB-ErrorLog：ap-guangzhou</li><li>TDMYSQL-SLOW：gz</li><li>DCDB所有日志类型：gz</li><li>MariaDB所有日志类型：gz</li><li>PostgreSQL所有日志类型：gz</li><li>BH所有日志类型：overseas-polaris(中国香港地区和其他)/fsi-polaris(金融区)/general-polaris(普通区)/intl-sg-prod(国际站)</li><li>APIS所有日志类型：gz</li></ul>
	CloudProductRegion *string `json:"CloudProductRegion,omitnil,omitempty" name:"CloudProductRegion"`

	// <p>是否删除关联的topic</p>
	IsDeleteTopic *bool `json:"IsDeleteTopic,omitnil,omitempty" name:"IsDeleteTopic"`

	// <p>是否删除关联的logset。如果logset下还有topic的话，不会进行删除</p>
	IsDeleteLogset *bool `json:"IsDeleteLogset,omitnil,omitempty" name:"IsDeleteLogset"`
}

type DeleteCloudProductLogCollectionRequest struct {
	*tchttp.BaseRequest
	
	// <p>实例ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>云产品标识，支持枚举：CDS、CWP、CDB、TDSQL-C、MongoDB、TDStore、DCDB、MariaDB、PostgreSQL、BH、APIS</p>
	AssumerName *string `json:"AssumerName,omitnil,omitempty" name:"AssumerName"`

	// <p>日志类型，支持枚举：CDS-AUDIT、CDS-RISK、CDB-AUDIT、TDSQL-C-AUDIT、MongoDB-AUDIT、MongoDB-SlowLog、MongoDB-ErrorLog、TDMYSQL-SLOW、DCDB-AUDIT、DCDB-SLOW、DCDB-ERROR、MariaDB-AUDIT、MariaDB-SLOW、MariaDB-ERROR、PostgreSQL-SLOW、PostgreSQL-ERROR、PostgreSQL-AUDIT、BH-FILELOG、BH-COMMANDLOG、APIS-ACCESS</p>
	LogType *string `json:"LogType,omitnil,omitempty" name:"LogType"`

	// <p>云产品地域。 不同日志类型(LogType)地域入参格式存在差异， 请参考如下示例：</p><ul><li>CDS所有日志类型：ap-guangzhou</li><li>CDB-AUDIT: gz</li><li>TDSQL-C-AUDIT: gz</li><li>MongoDB-AUDIT: gz</li><li>MongoDB-SlowLog：ap-guangzhou</li><li>MongoDB-ErrorLog：ap-guangzhou</li><li>TDMYSQL-SLOW：gz</li><li>DCDB所有日志类型：gz</li><li>MariaDB所有日志类型：gz</li><li>PostgreSQL所有日志类型：gz</li><li>BH所有日志类型：overseas-polaris(中国香港地区和其他)/fsi-polaris(金融区)/general-polaris(普通区)/intl-sg-prod(国际站)</li><li>APIS所有日志类型：gz</li></ul>
	CloudProductRegion *string `json:"CloudProductRegion,omitnil,omitempty" name:"CloudProductRegion"`

	// <p>是否删除关联的topic</p>
	IsDeleteTopic *bool `json:"IsDeleteTopic,omitnil,omitempty" name:"IsDeleteTopic"`

	// <p>是否删除关联的logset。如果logset下还有topic的话，不会进行删除</p>
	IsDeleteLogset *bool `json:"IsDeleteLogset,omitnil,omitempty" name:"IsDeleteLogset"`
}

func (r *DeleteCloudProductLogCollectionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCloudProductLogCollectionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "AssumerName")
	delete(f, "LogType")
	delete(f, "CloudProductRegion")
	delete(f, "IsDeleteTopic")
	delete(f, "IsDeleteLogset")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteCloudProductLogCollectionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCloudProductLogCollectionResponseParams struct {
	// <p>枚举值，0创建中 1创建完成 2删除中 3删除完成</p>
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteCloudProductLogCollectionResponse struct {
	*tchttp.BaseResponse
	Response *DeleteCloudProductLogCollectionResponseParams `json:"Response"`
}

func (r *DeleteCloudProductLogCollectionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCloudProductLogCollectionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteConfigExtraRequestParams struct {
	// 特殊采集规则扩展配置ID
	// - 通过[获取特殊采集配置](https://cloud.tencent.com/document/api/614/71164)特殊采集规则扩展配置ID。
	ConfigExtraId *string `json:"ConfigExtraId,omitnil,omitempty" name:"ConfigExtraId"`
}

type DeleteConfigExtraRequest struct {
	*tchttp.BaseRequest
	
	// 特殊采集规则扩展配置ID
	// - 通过[获取特殊采集配置](https://cloud.tencent.com/document/api/614/71164)特殊采集规则扩展配置ID。
	ConfigExtraId *string `json:"ConfigExtraId,omitnil,omitempty" name:"ConfigExtraId"`
}

func (r *DeleteConfigExtraRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteConfigExtraRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ConfigExtraId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteConfigExtraRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteConfigExtraResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteConfigExtraResponse struct {
	*tchttp.BaseResponse
	Response *DeleteConfigExtraResponseParams `json:"Response"`
}

func (r *DeleteConfigExtraResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteConfigExtraResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteConfigFromMachineGroupRequestParams struct {
	// 机器组ID
	// - 通过[获取机器组列表](https://cloud.tencent.com/document/api/614/56438)获取机器组Id。
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// 采集配置ID
	//  - 通过[获取采集规则配置](https://cloud.tencent.com/document/product/614/58616)获取采集配置Id。
	ConfigId *string `json:"ConfigId,omitnil,omitempty" name:"ConfigId"`
}

type DeleteConfigFromMachineGroupRequest struct {
	*tchttp.BaseRequest
	
	// 机器组ID
	// - 通过[获取机器组列表](https://cloud.tencent.com/document/api/614/56438)获取机器组Id。
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// 采集配置ID
	//  - 通过[获取采集规则配置](https://cloud.tencent.com/document/product/614/58616)获取采集配置Id。
	ConfigId *string `json:"ConfigId,omitnil,omitempty" name:"ConfigId"`
}

func (r *DeleteConfigFromMachineGroupRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteConfigFromMachineGroupRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GroupId")
	delete(f, "ConfigId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteConfigFromMachineGroupRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteConfigFromMachineGroupResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteConfigFromMachineGroupResponse struct {
	*tchttp.BaseResponse
	Response *DeleteConfigFromMachineGroupResponseParams `json:"Response"`
}

func (r *DeleteConfigFromMachineGroupResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteConfigFromMachineGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteConfigRequestParams struct {
	// 采集配置ID
	//  - 通过[获取采集规则配置](https://cloud.tencent.com/document/product/614/58616)获取采集配置Id。
	ConfigId *string `json:"ConfigId,omitnil,omitempty" name:"ConfigId"`
}

type DeleteConfigRequest struct {
	*tchttp.BaseRequest
	
	// 采集配置ID
	//  - 通过[获取采集规则配置](https://cloud.tencent.com/document/product/614/58616)获取采集配置Id。
	ConfigId *string `json:"ConfigId,omitnil,omitempty" name:"ConfigId"`
}

func (r *DeleteConfigRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteConfigRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ConfigId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteConfigRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteConfigResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteConfigResponse struct {
	*tchttp.BaseResponse
	Response *DeleteConfigResponseParams `json:"Response"`
}

func (r *DeleteConfigResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteConfigResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteConsoleRequestParams struct {
	// <p>DataSight控制台Id</p>
	ConsoleId *string `json:"ConsoleId,omitnil,omitempty" name:"ConsoleId"`
}

type DeleteConsoleRequest struct {
	*tchttp.BaseRequest
	
	// <p>DataSight控制台Id</p>
	ConsoleId *string `json:"ConsoleId,omitnil,omitempty" name:"ConsoleId"`
}

func (r *DeleteConsoleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteConsoleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ConsoleId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteConsoleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteConsoleResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteConsoleResponse struct {
	*tchttp.BaseResponse
	Response *DeleteConsoleResponseParams `json:"Response"`
}

func (r *DeleteConsoleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteConsoleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteConsoleSharingRequestParams struct {
	// 免密分享Id。
	// - 通过 [获取免密分享列表](https://cloud.tencent.com/document/product/614/109798) 获取免密分享Id。 
	// - 通过 [创建免密分享](https://cloud.tencent.com/document/product/614/109800) 获取免密分享Id。
	SharingId *string `json:"SharingId,omitnil,omitempty" name:"SharingId"`
}

type DeleteConsoleSharingRequest struct {
	*tchttp.BaseRequest
	
	// 免密分享Id。
	// - 通过 [获取免密分享列表](https://cloud.tencent.com/document/product/614/109798) 获取免密分享Id。 
	// - 通过 [创建免密分享](https://cloud.tencent.com/document/product/614/109800) 获取免密分享Id。
	SharingId *string `json:"SharingId,omitnil,omitempty" name:"SharingId"`
}

func (r *DeleteConsoleSharingRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteConsoleSharingRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "SharingId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteConsoleSharingRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteConsoleSharingResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteConsoleSharingResponse struct {
	*tchttp.BaseResponse
	Response *DeleteConsoleSharingResponseParams `json:"Response"`
}

func (r *DeleteConsoleSharingResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteConsoleSharingResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteConsumerGroupRequestParams struct {
	// 需要删除的消费者组标识
	ConsumerGroup *string `json:"ConsumerGroup,omitnil,omitempty" name:"ConsumerGroup"`

	// 日志集id
	LogsetId *string `json:"LogsetId,omitnil,omitempty" name:"LogsetId"`
}

type DeleteConsumerGroupRequest struct {
	*tchttp.BaseRequest
	
	// 需要删除的消费者组标识
	ConsumerGroup *string `json:"ConsumerGroup,omitnil,omitempty" name:"ConsumerGroup"`

	// 日志集id
	LogsetId *string `json:"LogsetId,omitnil,omitempty" name:"LogsetId"`
}

func (r *DeleteConsumerGroupRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteConsumerGroupRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ConsumerGroup")
	delete(f, "LogsetId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteConsumerGroupRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteConsumerGroupResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteConsumerGroupResponse struct {
	*tchttp.BaseResponse
	Response *DeleteConsumerGroupResponseParams `json:"Response"`
}

func (r *DeleteConsumerGroupResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteConsumerGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteConsumerRequestParams struct {
	// 投递任务绑定的日志主题Id。
	// - 通过 [获取日志主题列表](https://cloud.tencent.com/document/product/614/56454) 获取日志主题Id。
	// - 通过 [创建日志主题](https://cloud.tencent.com/document/product/614/56456) 获取日志主题Id。
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`
}

type DeleteConsumerRequest struct {
	*tchttp.BaseRequest
	
	// 投递任务绑定的日志主题Id。
	// - 通过 [获取日志主题列表](https://cloud.tencent.com/document/product/614/56454) 获取日志主题Id。
	// - 通过 [创建日志主题](https://cloud.tencent.com/document/product/614/56456) 获取日志主题Id。
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`
}

func (r *DeleteConsumerRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteConsumerRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TopicId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteConsumerRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteConsumerResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteConsumerResponse struct {
	*tchttp.BaseResponse
	Response *DeleteConsumerResponseParams `json:"Response"`
}

func (r *DeleteConsumerResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteConsumerResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCosRechargeRequestParams struct {
	// COS导入配置Id。
	// - 通过 [获取cos导入配置](https://cloud.tencent.com/document/product/614/88099) 获取COS导入配置Id。
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// 日志主题Id。
	// -  通过[获取日志主题列表](https://cloud.tencent.com/document/api/614/56454)获取日志主题Id。
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`
}

type DeleteCosRechargeRequest struct {
	*tchttp.BaseRequest
	
	// COS导入配置Id。
	// - 通过 [获取cos导入配置](https://cloud.tencent.com/document/product/614/88099) 获取COS导入配置Id。
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// 日志主题Id。
	// -  通过[获取日志主题列表](https://cloud.tencent.com/document/api/614/56454)获取日志主题Id。
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`
}

func (r *DeleteCosRechargeRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCosRechargeRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Id")
	delete(f, "TopicId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteCosRechargeRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCosRechargeResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteCosRechargeResponse struct {
	*tchttp.BaseResponse
	Response *DeleteCosRechargeResponseParams `json:"Response"`
}

func (r *DeleteCosRechargeResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCosRechargeResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteDashboardRequestParams struct {
	// 仪表盘id
	DashboardId *string `json:"DashboardId,omitnil,omitempty" name:"DashboardId"`
}

type DeleteDashboardRequest struct {
	*tchttp.BaseRequest
	
	// 仪表盘id
	DashboardId *string `json:"DashboardId,omitnil,omitempty" name:"DashboardId"`
}

func (r *DeleteDashboardRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteDashboardRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DashboardId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteDashboardRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteDashboardResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteDashboardResponse struct {
	*tchttp.BaseResponse
	Response *DeleteDashboardResponseParams `json:"Response"`
}

func (r *DeleteDashboardResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteDashboardResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteDashboardSubscribeRequestParams struct {
	// 仪表盘订阅记录id。通过 [获取仪表盘订阅列表](https://cloud.tencent.com/document/api/614/105779)接口获取Id。
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`
}

type DeleteDashboardSubscribeRequest struct {
	*tchttp.BaseRequest
	
	// 仪表盘订阅记录id。通过 [获取仪表盘订阅列表](https://cloud.tencent.com/document/api/614/105779)接口获取Id。
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`
}

func (r *DeleteDashboardSubscribeRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteDashboardSubscribeRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Id")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteDashboardSubscribeRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteDashboardSubscribeResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteDashboardSubscribeResponse struct {
	*tchttp.BaseResponse
	Response *DeleteDashboardSubscribeResponseParams `json:"Response"`
}

func (r *DeleteDashboardSubscribeResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteDashboardSubscribeResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteDataTransformRequestParams struct {
	// 数据加工任务ID- 通过[获取数据加工任务列表基本信息](https://cloud.tencent.com/document/product/614/72182)获取数据加工任务Id。
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`
}

type DeleteDataTransformRequest struct {
	*tchttp.BaseRequest
	
	// 数据加工任务ID- 通过[获取数据加工任务列表基本信息](https://cloud.tencent.com/document/product/614/72182)获取数据加工任务Id。
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`
}

func (r *DeleteDataTransformRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteDataTransformRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TaskId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteDataTransformRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteDataTransformResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteDataTransformResponse struct {
	*tchttp.BaseResponse
	Response *DeleteDataTransformResponseParams `json:"Response"`
}

func (r *DeleteDataTransformResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteDataTransformResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteDlcDeliverRequestParams struct {
	// 日志主题id。
	// - 通过[获取日志主题列表](https://cloud.tencent.com/document/product/614/56454)获取日志主题Id。
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 任务id。
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`
}

type DeleteDlcDeliverRequest struct {
	*tchttp.BaseRequest
	
	// 日志主题id。
	// - 通过[获取日志主题列表](https://cloud.tencent.com/document/product/614/56454)获取日志主题Id。
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 任务id。
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`
}

func (r *DeleteDlcDeliverRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteDlcDeliverRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TopicId")
	delete(f, "TaskId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteDlcDeliverRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteDlcDeliverResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteDlcDeliverResponse struct {
	*tchttp.BaseResponse
	Response *DeleteDlcDeliverResponseParams `json:"Response"`
}

func (r *DeleteDlcDeliverResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteDlcDeliverResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteEsRechargeRequestParams struct {
	// 任务id
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 任务配置的日志主题id。
	// - 通过 [获取日志主题列表](https://cloud.tencent.com/document/product/614/56454) 获取日志主题Id。
	// - 通过 [创建日志主题](https://cloud.tencent.com/document/product/614/56456) 获取日志主题Id。
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`
}

type DeleteEsRechargeRequest struct {
	*tchttp.BaseRequest
	
	// 任务id
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 任务配置的日志主题id。
	// - 通过 [获取日志主题列表](https://cloud.tencent.com/document/product/614/56454) 获取日志主题Id。
	// - 通过 [创建日志主题](https://cloud.tencent.com/document/product/614/56456) 获取日志主题Id。
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`
}

func (r *DeleteEsRechargeRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteEsRechargeRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TaskId")
	delete(f, "TopicId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteEsRechargeRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteEsRechargeResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteEsRechargeResponse struct {
	*tchttp.BaseResponse
	Response *DeleteEsRechargeResponseParams `json:"Response"`
}

func (r *DeleteEsRechargeResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteEsRechargeResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteExportRequestParams struct {
	// 日志导出任务Id
	// - 通过[获取日志下载任务列表](https://cloud.tencent.com/document/product/614/56449)获取日志导出任务Id。
	ExportId *string `json:"ExportId,omitnil,omitempty" name:"ExportId"`
}

type DeleteExportRequest struct {
	*tchttp.BaseRequest
	
	// 日志导出任务Id
	// - 通过[获取日志下载任务列表](https://cloud.tencent.com/document/product/614/56449)获取日志导出任务Id。
	ExportId *string `json:"ExportId,omitnil,omitempty" name:"ExportId"`
}

func (r *DeleteExportRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteExportRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ExportId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteExportRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteExportResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteExportResponse struct {
	*tchttp.BaseResponse
	Response *DeleteExportResponseParams `json:"Response"`
}

func (r *DeleteExportResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteExportResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteHostMetricConfigRequestParams struct {
	// 指标日志主题id。
	// - 通过 [获取日志主题列表](https://cloud.tencent.com/document/product/614/56454) 获取日志主题Id。注意BizType 0:日志主题（默认值）， 1:指标主题
	// - 通过 [创建日志主题](https://cloud.tencent.com/document/product/614/56456) 获取日志主题Id。注意BizType 0:日志主题（默认值）， 1:指标主题
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 采集配置id。
	ConfigId *string `json:"ConfigId,omitnil,omitempty" name:"ConfigId"`
}

type DeleteHostMetricConfigRequest struct {
	*tchttp.BaseRequest
	
	// 指标日志主题id。
	// - 通过 [获取日志主题列表](https://cloud.tencent.com/document/product/614/56454) 获取日志主题Id。注意BizType 0:日志主题（默认值）， 1:指标主题
	// - 通过 [创建日志主题](https://cloud.tencent.com/document/product/614/56456) 获取日志主题Id。注意BizType 0:日志主题（默认值）， 1:指标主题
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 采集配置id。
	ConfigId *string `json:"ConfigId,omitnil,omitempty" name:"ConfigId"`
}

func (r *DeleteHostMetricConfigRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteHostMetricConfigRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TopicId")
	delete(f, "ConfigId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteHostMetricConfigRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteHostMetricConfigResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteHostMetricConfigResponse struct {
	*tchttp.BaseResponse
	Response *DeleteHostMetricConfigResponseParams `json:"Response"`
}

func (r *DeleteHostMetricConfigResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteHostMetricConfigResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteIndexRequestParams struct {
	// 日志主题Id。
	// - 通过[获取日志主题列表](https://cloud.tencent.com/document/product/614/56454)获取日志主题Id。
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`
}

type DeleteIndexRequest struct {
	*tchttp.BaseRequest
	
	// 日志主题Id。
	// - 通过[获取日志主题列表](https://cloud.tencent.com/document/product/614/56454)获取日志主题Id。
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`
}

func (r *DeleteIndexRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteIndexRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TopicId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteIndexRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteIndexResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteIndexResponse struct {
	*tchttp.BaseResponse
	Response *DeleteIndexResponseParams `json:"Response"`
}

func (r *DeleteIndexResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteIndexResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteKafkaRechargeRequestParams struct {
	// Kafka导入配置Id。
	// 
	// - 通过 [创建Kafka数据订阅任务](https://cloud.tencent.com/document/product/614/94448)获取Kafka导入配置Id。
	// - 通过 [获取Kafka数据订阅任务列表](https://cloud.tencent.com/document/product/614/94446)获取Kafka导入配置Id。
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// 导入CLS目标日志主题Id。
	// - 通过[获取日志主题列表](https://cloud.tencent.com/document/product/614/56454)获取日志主题Id。
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`
}

type DeleteKafkaRechargeRequest struct {
	*tchttp.BaseRequest
	
	// Kafka导入配置Id。
	// 
	// - 通过 [创建Kafka数据订阅任务](https://cloud.tencent.com/document/product/614/94448)获取Kafka导入配置Id。
	// - 通过 [获取Kafka数据订阅任务列表](https://cloud.tencent.com/document/product/614/94446)获取Kafka导入配置Id。
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// 导入CLS目标日志主题Id。
	// - 通过[获取日志主题列表](https://cloud.tencent.com/document/product/614/56454)获取日志主题Id。
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`
}

func (r *DeleteKafkaRechargeRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteKafkaRechargeRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Id")
	delete(f, "TopicId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteKafkaRechargeRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteKafkaRechargeResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteKafkaRechargeResponse struct {
	*tchttp.BaseResponse
	Response *DeleteKafkaRechargeResponseParams `json:"Response"`
}

func (r *DeleteKafkaRechargeResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteKafkaRechargeResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteLogRequestParams struct {
	// <p>日志主题id</p><p>仅在创建日志主题时，开启了日志修改/删除开关的主题，支持日志修改/删除。该功能暂时仅面向白名单内客户使用。</p>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>检索时间范围-开始时间</p><p>单位：ms</p>
	From *int64 `json:"From,omitnil,omitempty" name:"From"`

	// <p>检索时间范围-结束时间</p><p>单位：ms</p>
	To *int64 `json:"To,omitnil,omitempty" name:"To"`

	// <p>日志检索条件，仅支持 CQL 语法，不支持 Lucene 语法</p><p>对符合检索条件的日志进行删除</p>
	QueryString *string `json:"QueryString,omitnil,omitempty" name:"QueryString"`
}

type DeleteLogRequest struct {
	*tchttp.BaseRequest
	
	// <p>日志主题id</p><p>仅在创建日志主题时，开启了日志修改/删除开关的主题，支持日志修改/删除。该功能暂时仅面向白名单内客户使用。</p>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>检索时间范围-开始时间</p><p>单位：ms</p>
	From *int64 `json:"From,omitnil,omitempty" name:"From"`

	// <p>检索时间范围-结束时间</p><p>单位：ms</p>
	To *int64 `json:"To,omitnil,omitempty" name:"To"`

	// <p>日志检索条件，仅支持 CQL 语法，不支持 Lucene 语法</p><p>对符合检索条件的日志进行删除</p>
	QueryString *string `json:"QueryString,omitnil,omitempty" name:"QueryString"`
}

func (r *DeleteLogRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteLogRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TopicId")
	delete(f, "From")
	delete(f, "To")
	delete(f, "QueryString")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteLogRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteLogResponseParams struct {
	// <p>影响日志条数</p>
	AffectedRows *int64 `json:"AffectedRows,omitnil,omitempty" name:"AffectedRows"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteLogResponse struct {
	*tchttp.BaseResponse
	Response *DeleteLogResponseParams `json:"Response"`
}

func (r *DeleteLogResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteLogResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteLogsetRequestParams struct {
	// 日志集Id。通过 [获取日志集列表](https://cloud.tencent.com/document/product/614/58624)获取日志集Id。
	LogsetId *string `json:"LogsetId,omitnil,omitempty" name:"LogsetId"`
}

type DeleteLogsetRequest struct {
	*tchttp.BaseRequest
	
	// 日志集Id。通过 [获取日志集列表](https://cloud.tencent.com/document/product/614/58624)获取日志集Id。
	LogsetId *string `json:"LogsetId,omitnil,omitempty" name:"LogsetId"`
}

func (r *DeleteLogsetRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteLogsetRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "LogsetId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteLogsetRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteLogsetResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteLogsetResponse struct {
	*tchttp.BaseResponse
	Response *DeleteLogsetResponseParams `json:"Response"`
}

func (r *DeleteLogsetResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteLogsetResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteMachineGroupInfoRequestParams struct {
	// 机器组Id
	// - 通过[获取机器组列表](https://cloud.tencent.com/document/product/614/56438)获取机器组Id。
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// 机器组类型
	// 目前type支持 ip 和 label
	MachineGroupType *MachineGroupTypeInfo `json:"MachineGroupType,omitnil,omitempty" name:"MachineGroupType"`
}

type DeleteMachineGroupInfoRequest struct {
	*tchttp.BaseRequest
	
	// 机器组Id
	// - 通过[获取机器组列表](https://cloud.tencent.com/document/product/614/56438)获取机器组Id。
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// 机器组类型
	// 目前type支持 ip 和 label
	MachineGroupType *MachineGroupTypeInfo `json:"MachineGroupType,omitnil,omitempty" name:"MachineGroupType"`
}

func (r *DeleteMachineGroupInfoRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteMachineGroupInfoRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GroupId")
	delete(f, "MachineGroupType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteMachineGroupInfoRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteMachineGroupInfoResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteMachineGroupInfoResponse struct {
	*tchttp.BaseResponse
	Response *DeleteMachineGroupInfoResponseParams `json:"Response"`
}

func (r *DeleteMachineGroupInfoResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteMachineGroupInfoResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteMachineGroupRequestParams struct {
	// 机器组Id
	// - 通过[获取机器组列表](https://cloud.tencent.com/document/product/614/56438)获取机器组Id。
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`
}

type DeleteMachineGroupRequest struct {
	*tchttp.BaseRequest
	
	// 机器组Id
	// - 通过[获取机器组列表](https://cloud.tencent.com/document/product/614/56438)获取机器组Id。
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`
}

func (r *DeleteMachineGroupRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteMachineGroupRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GroupId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteMachineGroupRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteMachineGroupResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteMachineGroupResponse struct {
	*tchttp.BaseResponse
	Response *DeleteMachineGroupResponseParams `json:"Response"`
}

func (r *DeleteMachineGroupResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteMachineGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteMetricConfigRequestParams struct {
	// 指标日志主题id。
	// - 通过 [获取日志主题列表](https://cloud.tencent.com/document/product/614/56454) 获取日志主题Id。注意BizType 0:日志主题（默认值）， 1:指标主题
	// - 通过 [创建日志主题](https://cloud.tencent.com/document/product/614/56456) 获取日志主题Id。注意BizType 0:日志主题（默认值）， 1:指标主题
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 指标采集配置id。
	ConfigId *string `json:"ConfigId,omitnil,omitempty" name:"ConfigId"`
}

type DeleteMetricConfigRequest struct {
	*tchttp.BaseRequest
	
	// 指标日志主题id。
	// - 通过 [获取日志主题列表](https://cloud.tencent.com/document/product/614/56454) 获取日志主题Id。注意BizType 0:日志主题（默认值）， 1:指标主题
	// - 通过 [创建日志主题](https://cloud.tencent.com/document/product/614/56456) 获取日志主题Id。注意BizType 0:日志主题（默认值）， 1:指标主题
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 指标采集配置id。
	ConfigId *string `json:"ConfigId,omitnil,omitempty" name:"ConfigId"`
}

func (r *DeleteMetricConfigRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteMetricConfigRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TopicId")
	delete(f, "ConfigId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteMetricConfigRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteMetricConfigResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteMetricConfigResponse struct {
	*tchttp.BaseResponse
	Response *DeleteMetricConfigResponseParams `json:"Response"`
}

func (r *DeleteMetricConfigResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteMetricConfigResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteMetricSubscribeRequestParams struct {
	// 指标采集任务id
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 指标采集任务配置的日志主题id。
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`
}

type DeleteMetricSubscribeRequest struct {
	*tchttp.BaseRequest
	
	// 指标采集任务id
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 指标采集任务配置的日志主题id。
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`
}

func (r *DeleteMetricSubscribeRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteMetricSubscribeRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TaskId")
	delete(f, "TopicId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteMetricSubscribeRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteMetricSubscribeResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteMetricSubscribeResponse struct {
	*tchttp.BaseResponse
	Response *DeleteMetricSubscribeResponseParams `json:"Response"`
}

func (r *DeleteMetricSubscribeResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteMetricSubscribeResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteNetworkApplicationRequestParams struct {
	// <p>网络应用id。</p>
	NetworkAppId *string `json:"NetworkAppId,omitnil,omitempty" name:"NetworkAppId"`
}

type DeleteNetworkApplicationRequest struct {
	*tchttp.BaseRequest
	
	// <p>网络应用id。</p>
	NetworkAppId *string `json:"NetworkAppId,omitnil,omitempty" name:"NetworkAppId"`
}

func (r *DeleteNetworkApplicationRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteNetworkApplicationRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "NetworkAppId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteNetworkApplicationRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteNetworkApplicationResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteNetworkApplicationResponse struct {
	*tchttp.BaseResponse
	Response *DeleteNetworkApplicationResponseParams `json:"Response"`
}

func (r *DeleteNetworkApplicationResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteNetworkApplicationResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteNoticeContentRequestParams struct {
	// 通知内容模板ID。-通过[获取通知内容模板](https://cloud.tencent.com/document/api/614/111714)获取通知内容模版ID
	NoticeContentId *string `json:"NoticeContentId,omitnil,omitempty" name:"NoticeContentId"`
}

type DeleteNoticeContentRequest struct {
	*tchttp.BaseRequest
	
	// 通知内容模板ID。-通过[获取通知内容模板](https://cloud.tencent.com/document/api/614/111714)获取通知内容模版ID
	NoticeContentId *string `json:"NoticeContentId,omitnil,omitempty" name:"NoticeContentId"`
}

func (r *DeleteNoticeContentRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteNoticeContentRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "NoticeContentId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteNoticeContentRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteNoticeContentResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteNoticeContentResponse struct {
	*tchttp.BaseResponse
	Response *DeleteNoticeContentResponseParams `json:"Response"`
}

func (r *DeleteNoticeContentResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteNoticeContentResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteRecordingRuleTaskRequestParams struct {
	// <p>任务ID</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>源指标主题id</p>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`
}

type DeleteRecordingRuleTaskRequest struct {
	*tchttp.BaseRequest
	
	// <p>任务ID</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>源指标主题id</p>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`
}

func (r *DeleteRecordingRuleTaskRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteRecordingRuleTaskRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TaskId")
	delete(f, "TopicId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteRecordingRuleTaskRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteRecordingRuleTaskResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteRecordingRuleTaskResponse struct {
	*tchttp.BaseResponse
	Response *DeleteRecordingRuleTaskResponseParams `json:"Response"`
}

func (r *DeleteRecordingRuleTaskResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteRecordingRuleTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteRecordingRuleYamlTaskRequestParams struct {
	// <p>任务ID</p>
	YamlId *string `json:"YamlId,omitnil,omitempty" name:"YamlId"`

	// <p>源指标主题id</p>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`
}

type DeleteRecordingRuleYamlTaskRequest struct {
	*tchttp.BaseRequest
	
	// <p>任务ID</p>
	YamlId *string `json:"YamlId,omitnil,omitempty" name:"YamlId"`

	// <p>源指标主题id</p>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`
}

func (r *DeleteRecordingRuleYamlTaskRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteRecordingRuleYamlTaskRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "YamlId")
	delete(f, "TopicId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteRecordingRuleYamlTaskRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteRecordingRuleYamlTaskResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteRecordingRuleYamlTaskResponse struct {
	*tchttp.BaseResponse
	Response *DeleteRecordingRuleYamlTaskResponseParams `json:"Response"`
}

func (r *DeleteRecordingRuleYamlTaskResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteRecordingRuleYamlTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteRemoteWriteTaskRequestParams struct {
	// RemoteWrite导入任务ID
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 日志主题ID
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`
}

type DeleteRemoteWriteTaskRequest struct {
	*tchttp.BaseRequest
	
	// RemoteWrite导入任务ID
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 日志主题ID
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`
}

func (r *DeleteRemoteWriteTaskRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteRemoteWriteTaskRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TaskId")
	delete(f, "TopicId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteRemoteWriteTaskRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteRemoteWriteTaskResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteRemoteWriteTaskResponse struct {
	*tchttp.BaseResponse
	Response *DeleteRemoteWriteTaskResponseParams `json:"Response"`
}

func (r *DeleteRemoteWriteTaskResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteRemoteWriteTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteResourceGraphProductIngestTaskRequestParams struct {
	// <p>资源图谱id</p>
	ResourceGraphId *string `json:"ResourceGraphId,omitnil,omitempty" name:"ResourceGraphId"`

	// <p>接入任务id</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`
}

type DeleteResourceGraphProductIngestTaskRequest struct {
	*tchttp.BaseRequest
	
	// <p>资源图谱id</p>
	ResourceGraphId *string `json:"ResourceGraphId,omitnil,omitempty" name:"ResourceGraphId"`

	// <p>接入任务id</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`
}

func (r *DeleteResourceGraphProductIngestTaskRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteResourceGraphProductIngestTaskRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ResourceGraphId")
	delete(f, "TaskId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteResourceGraphProductIngestTaskRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteResourceGraphProductIngestTaskResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteResourceGraphProductIngestTaskResponse struct {
	*tchttp.BaseResponse
	Response *DeleteResourceGraphProductIngestTaskResponseParams `json:"Response"`
}

func (r *DeleteResourceGraphProductIngestTaskResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteResourceGraphProductIngestTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteResourceGraphRequestParams struct {
	// <p>待删除的资源图谱id</p>
	ResourceGraphId *string `json:"ResourceGraphId,omitnil,omitempty" name:"ResourceGraphId"`
}

type DeleteResourceGraphRequest struct {
	*tchttp.BaseRequest
	
	// <p>待删除的资源图谱id</p>
	ResourceGraphId *string `json:"ResourceGraphId,omitnil,omitempty" name:"ResourceGraphId"`
}

func (r *DeleteResourceGraphRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteResourceGraphRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ResourceGraphId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteResourceGraphRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteResourceGraphResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteResourceGraphResponse struct {
	*tchttp.BaseResponse
	Response *DeleteResourceGraphResponseParams `json:"Response"`
}

func (r *DeleteResourceGraphResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteResourceGraphResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteS3RechargeRequestParams struct {
	// <p>导入任务Id</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>日志主题Id。</p><ul><li>通过<a href="https://cloud.tencent.com/document/api/614/56454">获取日志主题列表</a>获取日志主题Id。</li></ul>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`
}

type DeleteS3RechargeRequest struct {
	*tchttp.BaseRequest
	
	// <p>导入任务Id</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>日志主题Id。</p><ul><li>通过<a href="https://cloud.tencent.com/document/api/614/56454">获取日志主题列表</a>获取日志主题Id。</li></ul>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`
}

func (r *DeleteS3RechargeRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteS3RechargeRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TaskId")
	delete(f, "TopicId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteS3RechargeRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteS3RechargeResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteS3RechargeResponse struct {
	*tchttp.BaseResponse
	Response *DeleteS3RechargeResponseParams `json:"Response"`
}

func (r *DeleteS3RechargeResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteS3RechargeResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteScheduledSqlRequestParams struct {
	// 任务ID，通过[获取定时SQL分析任务列表](https://cloud.tencent.com/document/product/614/95519)获取
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 源日志主题ID，通过[获取定时SQL分析任务列表](https://cloud.tencent.com/document/product/614/95519)获取
	SrcTopicId *string `json:"SrcTopicId,omitnil,omitempty" name:"SrcTopicId"`
}

type DeleteScheduledSqlRequest struct {
	*tchttp.BaseRequest
	
	// 任务ID，通过[获取定时SQL分析任务列表](https://cloud.tencent.com/document/product/614/95519)获取
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 源日志主题ID，通过[获取定时SQL分析任务列表](https://cloud.tencent.com/document/product/614/95519)获取
	SrcTopicId *string `json:"SrcTopicId,omitnil,omitempty" name:"SrcTopicId"`
}

func (r *DeleteScheduledSqlRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteScheduledSqlRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TaskId")
	delete(f, "SrcTopicId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteScheduledSqlRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteScheduledSqlResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteScheduledSqlResponse struct {
	*tchttp.BaseResponse
	Response *DeleteScheduledSqlResponseParams `json:"Response"`
}

func (r *DeleteScheduledSqlResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteScheduledSqlResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteSearchViewRequestParams struct {
	// <p>视图ID</p>
	ViewId *string `json:"ViewId,omitnil,omitempty" name:"ViewId"`
}

type DeleteSearchViewRequest struct {
	*tchttp.BaseRequest
	
	// <p>视图ID</p>
	ViewId *string `json:"ViewId,omitnil,omitempty" name:"ViewId"`
}

func (r *DeleteSearchViewRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteSearchViewRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ViewId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteSearchViewRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteSearchViewResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteSearchViewResponse struct {
	*tchttp.BaseResponse
	Response *DeleteSearchViewResponseParams `json:"Response"`
}

func (r *DeleteSearchViewResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteSearchViewResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteShipperRequestParams struct {
	// 投递规则Id。
	// - 通过 [获取投递任务列表](https://cloud.tencent.com/document/product/614/58745)获取ShipperId。
	ShipperId *string `json:"ShipperId,omitnil,omitempty" name:"ShipperId"`
}

type DeleteShipperRequest struct {
	*tchttp.BaseRequest
	
	// 投递规则Id。
	// - 通过 [获取投递任务列表](https://cloud.tencent.com/document/product/614/58745)获取ShipperId。
	ShipperId *string `json:"ShipperId,omitnil,omitempty" name:"ShipperId"`
}

func (r *DeleteShipperRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteShipperRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ShipperId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteShipperRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteShipperResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteShipperResponse struct {
	*tchttp.BaseResponse
	Response *DeleteShipperResponseParams `json:"Response"`
}

func (r *DeleteShipperResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteShipperResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteSplunkDeliverRequestParams struct {
	// 任务id
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 日志主题id
	// - 通过[获取日志主题列表](https://cloud.tencent.com/document/product/614/56454)获取日志主题Id。
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`
}

type DeleteSplunkDeliverRequest struct {
	*tchttp.BaseRequest
	
	// 任务id
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 日志主题id
	// - 通过[获取日志主题列表](https://cloud.tencent.com/document/product/614/56454)获取日志主题Id。
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`
}

func (r *DeleteSplunkDeliverRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteSplunkDeliverRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TaskId")
	delete(f, "TopicId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteSplunkDeliverRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteSplunkDeliverResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteSplunkDeliverResponse struct {
	*tchttp.BaseResponse
	Response *DeleteSplunkDeliverResponseParams `json:"Response"`
}

func (r *DeleteSplunkDeliverResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteSplunkDeliverResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteTopicRequestParams struct {
	// 主题ID- 通过[获取日志主题列表](https://cloud.tencent.com/document/product/614/56454)获取日志主题Id。
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`
}

type DeleteTopicRequest struct {
	*tchttp.BaseRequest
	
	// 主题ID- 通过[获取日志主题列表](https://cloud.tencent.com/document/product/614/56454)获取日志主题Id。
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`
}

func (r *DeleteTopicRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteTopicRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TopicId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteTopicRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteTopicResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteTopicResponse struct {
	*tchttp.BaseResponse
	Response *DeleteTopicResponseParams `json:"Response"`
}

func (r *DeleteTopicResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteTopicResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteWebCallbackRequestParams struct {
	// 告警渠道回调配置ID。-通过[获取告警渠道回调配置列表](https://cloud.tencent.com/document/api/614/115229)获取告警渠道回调配置ID
	WebCallbackId *string `json:"WebCallbackId,omitnil,omitempty" name:"WebCallbackId"`
}

type DeleteWebCallbackRequest struct {
	*tchttp.BaseRequest
	
	// 告警渠道回调配置ID。-通过[获取告警渠道回调配置列表](https://cloud.tencent.com/document/api/614/115229)获取告警渠道回调配置ID
	WebCallbackId *string `json:"WebCallbackId,omitnil,omitempty" name:"WebCallbackId"`
}

func (r *DeleteWebCallbackRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteWebCallbackRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "WebCallbackId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteWebCallbackRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteWebCallbackResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteWebCallbackResponse struct {
	*tchttp.BaseResponse
	Response *DeleteWebCallbackResponseParams `json:"Response"`
}

func (r *DeleteWebCallbackResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteWebCallbackResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DeliverConfig struct {
	// 地域信息。
	// 
	// 示例：
	//  ap-guangzhou  广州地域；
	// ap-nanjing 南京地域。
	// 
	// 详细信息请查看官网[地域和访问域名](https://cloud.tencent.com/document/product/614/18940)
	// 
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// 日志主题ID。-通过[获取日志主题列表](https://cloud.tencent.com/document/product/614/56454)获取日志主题ID
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 投递数据范围。
	// 
	// 0: 全部日志, 包括告警策略日常周期执行的所有日志，也包括告警策略变更产生的日志，默认值
	// 
	// 1:仅告警触发及恢复日志
	Scope *uint64 `json:"Scope,omitnil,omitempty" name:"Scope"`
}

type DeliverRule struct {
	// <p>数据投递范围。</p><p>枚举值：</p><ul><li>1： 历史+新增数据</li><li>2： 自定义时间范围</li><li>3： 仅新增</li></ul>
	DataScope *uint64 `json:"DataScope,omitnil,omitempty" name:"DataScope"`

	// <p>开始时间</p><p>单位：秒级时间戳</p><p>DataScope为1、2时必填；DataScope为3时不填写</p>
	StartTime *uint64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>结束时间，不填则持续投递</p><p>单位：秒级时间戳</p><p>DataScope为2时必填；DataScope为1、3时不填写</p>
	EndTime *uint64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`
}

type Delta struct {
	// <p>角色</p><p>枚举值：</p><ul><li>user： 用户</li><li>assistant： AI助手</li></ul>
	Role *string `json:"Role,omitnil,omitempty" name:"Role"`

	// <p>内容详情</p>
	Content *string `json:"Content,omitnil,omitempty" name:"Content"`

	// <p>思维链内容。<br>用于展示模型思考过程，仅深度思考模式可用。仅作为输出参数返回，在进行多轮对话时，无需传入输入参数中。</p>
	ReasoningContent *string `json:"ReasoningContent,omitnil,omitempty" name:"ReasoningContent"`

	// <p>模型生成的工具调用。仅支持输出参数返回。<br>对于每一次的输出值应该以Id为标识对Type、Name、Arguments字段进行合并。</p>
	ToolCalls []*ToolCall `json:"ToolCalls,omitnil,omitempty" name:"ToolCalls"`
}

type DependencyTopology struct {
	// 节点列表
	Nodes []*TopologyNode `json:"Nodes,omitnil,omitempty" name:"Nodes"`

	// 边列表
	Edges []*TopologyEdge `json:"Edges,omitnil,omitempty" name:"Edges"`
}

// Predefined struct for user
type DescribeAgentApplicationsRequestParams struct {
	// <p>过滤项</p><ul><li><p>applicationName<br>按照【应用名称】进行过滤。模糊匹配方式查询。<br>类型：String<br>必选：否</p></li><li><p>applicationId<br>按照【应用id】进行过滤。<br>类型：String<br>必选：否</p></li><li><p>accessType<br>按照【接入类型】进行过滤。<br>类型：String<br>支持：<code>Langfuse</code><br>必选：否</p></li></ul><p>每次请求的Filters的上限为10，Filter.Values的上限为10。</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>分页的偏移量，默认值为0。</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>分页单页限制数目，默认值为20，最大值100。</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeAgentApplicationsRequest struct {
	*tchttp.BaseRequest
	
	// <p>过滤项</p><ul><li><p>applicationName<br>按照【应用名称】进行过滤。模糊匹配方式查询。<br>类型：String<br>必选：否</p></li><li><p>applicationId<br>按照【应用id】进行过滤。<br>类型：String<br>必选：否</p></li><li><p>accessType<br>按照【接入类型】进行过滤。<br>类型：String<br>支持：<code>Langfuse</code><br>必选：否</p></li></ul><p>每次请求的Filters的上限为10，Filter.Values的上限为10。</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>分页的偏移量，默认值为0。</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>分页单页限制数目，默认值为20，最大值100。</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeAgentApplicationsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAgentApplicationsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAgentApplicationsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAgentApplicationsResponseParams struct {
	// <p>符合查询条件的大模型性能剖析任务列表</p>
	Infos []*AgentApplicationInfo `json:"Infos,omitnil,omitempty" name:"Infos"`

	// <p>符合查询条件的任务总数。</p>
	Total *uint64 `json:"Total,omitnil,omitempty" name:"Total"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAgentApplicationsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAgentApplicationsResponseParams `json:"Response"`
}

func (r *DescribeAgentApplicationsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAgentApplicationsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAgentConfigsRequestParams struct {
	// <p>agent的版本号</p>
	AgentVersion *string `json:"AgentVersion,omitnil,omitempty" name:"AgentVersion"`

	// <p>agent的IP地址</p>
	AgentIp *string `json:"AgentIp,omitnil,omitempty" name:"AgentIp"`

	// <p>机器组标签列表</p>
	Labels []*string `json:"Labels,omitnil,omitempty" name:"Labels"`

	// <p>agent的instance id</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

type DescribeAgentConfigsRequest struct {
	*tchttp.BaseRequest
	
	// <p>agent的版本号</p>
	AgentVersion *string `json:"AgentVersion,omitnil,omitempty" name:"AgentVersion"`

	// <p>agent的IP地址</p>
	AgentIp *string `json:"AgentIp,omitnil,omitempty" name:"AgentIp"`

	// <p>机器组标签列表</p>
	Labels []*string `json:"Labels,omitnil,omitempty" name:"Labels"`

	// <p>agent的instance id</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

func (r *DescribeAgentConfigsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAgentConfigsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "AgentVersion")
	delete(f, "AgentIp")
	delete(f, "Labels")
	delete(f, "InstanceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAgentConfigsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAgentConfigsResponseParams struct {
	// <p>采集配置</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	LogConfigs []*LogConfigInfo `json:"LogConfigs,omitnil,omitempty" name:"LogConfigs"`

	// <p>服务日志的配置信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ServiceLogConfigs []*ServiceLogConfigInfo `json:"ServiceLogConfigs,omitnil,omitempty" name:"ServiceLogConfigs"`

	// <p>弃用</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	LastVersion *string `json:"LastVersion,omitnil,omitempty" name:"LastVersion"`

	// <p>弃用</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	NeedUpdate *bool `json:"NeedUpdate,omitnil,omitempty" name:"NeedUpdate"`

	// <p>弃用</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	URL *string `json:"URL,omitnil,omitempty" name:"URL"`

	// <p>弃用</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	FileMd5 *string `json:"FileMd5,omitnil,omitempty" name:"FileMd5"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAgentConfigsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAgentConfigsResponseParams `json:"Response"`
}

func (r *DescribeAgentConfigsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAgentConfigsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAlarmNoticesRequestParams struct {
	// name
	// 按照【通知渠道组名称】进行过滤。
	// 类型：String
	// 示例："Filters":[{"Key":"name","Values":["test-notice"]}]
	// 必选：否
	// alarmNoticeId
	// 按照【通知渠道组ID】进行过滤。
	// 类型：String
	// 示例："Filters": [{Key: "alarmNoticeId", Values: ["notice-5281f1d2-6275-4e56-9ec3-a1eb19d8bc2f"]}]
	// 必选：否
	// uid
	// 按照【接收用户ID】进行过滤。
	// 类型：String
	// 示例："Filters": [{Key: "uid", Values: ["1137546"]}]
	// 必选：否
	// groupId
	// 按照【接收用户组ID】进行过滤。
	// 类型：String
	// 示例："Filters": [{Key: "groupId", Values: ["344098"]}]
	// 必选：否
	// 
	// deliverFlag
	// 按照【投递状态】进行过滤。
	// 类型：String
	// 必选：否
	// 可选值： "1":未启用,  "2": 已启用, "3":投递异常
	// 示例："Filters":[{"Key":"deliverFlag","Values":["2"]}]
	// 每次请求的Filters的上限为10，Filter.Values的上限为5。
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 分页的偏移量，默认值为0。
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页单页限制数目，默认值为20，最大值100。
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 是否需要返回通知渠道组配置的告警屏蔽统计状态数量信息。
	// - true：需要返回；
	// - false：不返回（默认false）。
	HasAlarmShieldCount *bool `json:"HasAlarmShieldCount,omitnil,omitempty" name:"HasAlarmShieldCount"`
}

type DescribeAlarmNoticesRequest struct {
	*tchttp.BaseRequest
	
	// name
	// 按照【通知渠道组名称】进行过滤。
	// 类型：String
	// 示例："Filters":[{"Key":"name","Values":["test-notice"]}]
	// 必选：否
	// alarmNoticeId
	// 按照【通知渠道组ID】进行过滤。
	// 类型：String
	// 示例："Filters": [{Key: "alarmNoticeId", Values: ["notice-5281f1d2-6275-4e56-9ec3-a1eb19d8bc2f"]}]
	// 必选：否
	// uid
	// 按照【接收用户ID】进行过滤。
	// 类型：String
	// 示例："Filters": [{Key: "uid", Values: ["1137546"]}]
	// 必选：否
	// groupId
	// 按照【接收用户组ID】进行过滤。
	// 类型：String
	// 示例："Filters": [{Key: "groupId", Values: ["344098"]}]
	// 必选：否
	// 
	// deliverFlag
	// 按照【投递状态】进行过滤。
	// 类型：String
	// 必选：否
	// 可选值： "1":未启用,  "2": 已启用, "3":投递异常
	// 示例："Filters":[{"Key":"deliverFlag","Values":["2"]}]
	// 每次请求的Filters的上限为10，Filter.Values的上限为5。
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 分页的偏移量，默认值为0。
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页单页限制数目，默认值为20，最大值100。
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 是否需要返回通知渠道组配置的告警屏蔽统计状态数量信息。
	// - true：需要返回；
	// - false：不返回（默认false）。
	HasAlarmShieldCount *bool `json:"HasAlarmShieldCount,omitnil,omitempty" name:"HasAlarmShieldCount"`
}

func (r *DescribeAlarmNoticesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAlarmNoticesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "HasAlarmShieldCount")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAlarmNoticesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAlarmNoticesResponseParams struct {
	// 告警通知模板列表。
	AlarmNotices []*AlarmNotice `json:"AlarmNotices,omitnil,omitempty" name:"AlarmNotices"`

	// 符合条件的告警通知模板总数。
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAlarmNoticesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAlarmNoticesResponseParams `json:"Response"`
}

func (r *DescribeAlarmNoticesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAlarmNoticesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAlarmShieldsRequestParams struct {
	// 通知渠道组id。-通过[获取通知渠道组列表](https://cloud.tencent.com/document/api/614/56462)获取通知渠道组id
	AlarmNoticeId *string `json:"AlarmNoticeId,omitnil,omitempty" name:"AlarmNoticeId"`

	// - taskId:按照【规则id】进行过滤。类型：String  必选：否
	// - status:按照【规则状态】进行过滤。类型：String。 支持 0:暂未生效，1:生效中，2:已失效。 必选：否
	// 每次请求的Filters的上限为10，Filter.Values的上限为100。
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 分页的偏移量，默认值为0。
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页单页限制数目，默认值为20，最大值100。
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeAlarmShieldsRequest struct {
	*tchttp.BaseRequest
	
	// 通知渠道组id。-通过[获取通知渠道组列表](https://cloud.tencent.com/document/api/614/56462)获取通知渠道组id
	AlarmNoticeId *string `json:"AlarmNoticeId,omitnil,omitempty" name:"AlarmNoticeId"`

	// - taskId:按照【规则id】进行过滤。类型：String  必选：否
	// - status:按照【规则状态】进行过滤。类型：String。 支持 0:暂未生效，1:生效中，2:已失效。 必选：否
	// 每次请求的Filters的上限为10，Filter.Values的上限为100。
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 分页的偏移量，默认值为0。
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页单页限制数目，默认值为20，最大值100。
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeAlarmShieldsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAlarmShieldsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "AlarmNoticeId")
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAlarmShieldsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAlarmShieldsResponseParams struct {
	// 符合条件的规则总数目
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 告警屏蔽规则详情
	AlarmShields []*AlarmShieldInfo `json:"AlarmShields,omitnil,omitempty" name:"AlarmShields"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAlarmShieldsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAlarmShieldsResponseParams `json:"Response"`
}

func (r *DescribeAlarmShieldsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAlarmShieldsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAlarmsRequestParams struct {
	// name
	// - 按照【告警策略名称】进行过滤。
	// - 类型：String
	// - 必选：否
	// - 示例：test-alarm
	// 
	// alarmId
	// - 按照【告警策略ID】进行过滤。
	// - 类型：String
	// - 必选：否
	// - 示例：alarm-b60cf034-c3d6-4b01-xxxx-4e877ebb4751
	// 
	// topicId
	// - 按照【监控对象的日志主题ID】进行过滤。
	// - 类型：String
	// - 必选：否
	// - 示例：6766f83d-659e-xxxx-a8f7-9104a1012743
	// 
	// enable
	// - 按照【启用状态】进行过滤。
	// - 类型：String
	// - 备注：enable参数值范围: 1, t, T, TRUE, true, True, 0, f, F, FALSE, false, False。 其它值将返回参数错误信息.
	// - 必选：否
	// - 示例：true
	// 
	// 每次请求的Filters的上限为10，Filter.Values的上限为5。
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 分页的偏移量，默认值为0。
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页单页限制数目，默认值为20，最大值100。
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeAlarmsRequest struct {
	*tchttp.BaseRequest
	
	// name
	// - 按照【告警策略名称】进行过滤。
	// - 类型：String
	// - 必选：否
	// - 示例：test-alarm
	// 
	// alarmId
	// - 按照【告警策略ID】进行过滤。
	// - 类型：String
	// - 必选：否
	// - 示例：alarm-b60cf034-c3d6-4b01-xxxx-4e877ebb4751
	// 
	// topicId
	// - 按照【监控对象的日志主题ID】进行过滤。
	// - 类型：String
	// - 必选：否
	// - 示例：6766f83d-659e-xxxx-a8f7-9104a1012743
	// 
	// enable
	// - 按照【启用状态】进行过滤。
	// - 类型：String
	// - 备注：enable参数值范围: 1, t, T, TRUE, true, True, 0, f, F, FALSE, false, False。 其它值将返回参数错误信息.
	// - 必选：否
	// - 示例：true
	// 
	// 每次请求的Filters的上限为10，Filter.Values的上限为5。
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 分页的偏移量，默认值为0。
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页单页限制数目，默认值为20，最大值100。
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeAlarmsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAlarmsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAlarmsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAlarmsResponseParams struct {
	// 告警策略列表。
	Alarms []*AlarmInfo `json:"Alarms,omitnil,omitempty" name:"Alarms"`

	// 符合查询条件的告警策略数目。
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAlarmsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAlarmsResponseParams `json:"Response"`
}

func (r *DescribeAlarmsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAlarmsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAlertRecordHistoryRequestParams struct {
	// 查询时间范围启始时间，毫秒级unix时间戳(ms)
	From *uint64 `json:"From,omitnil,omitempty" name:"From"`

	// 查询时间范围结束时间，毫秒级unix时间戳(ms)
	To *uint64 `json:"To,omitnil,omitempty" name:"To"`

	// 分页的偏移量，默认值为0。
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页单页限制数目，最大值100。
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// - alertId：按照告警策略ID进行过滤。类型：String 必选：否
	// - topicId：按照监控对象ID进行过滤。类型：String 必选：否
	// - status：按照告警状态进行过滤。类型：String 必选：否，0代表未恢复，1代表已恢复，2代表已失效
	// - alarmLevel：按照告警等级进行过滤。类型：String 必选：否，0代表警告，1代表提醒，2代表紧急
	// 
	// 每次请求的Filters的上限为10，Filter.Values的上限为100。
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

type DescribeAlertRecordHistoryRequest struct {
	*tchttp.BaseRequest
	
	// 查询时间范围启始时间，毫秒级unix时间戳(ms)
	From *uint64 `json:"From,omitnil,omitempty" name:"From"`

	// 查询时间范围结束时间，毫秒级unix时间戳(ms)
	To *uint64 `json:"To,omitnil,omitempty" name:"To"`

	// 分页的偏移量，默认值为0。
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页单页限制数目，最大值100。
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// - alertId：按照告警策略ID进行过滤。类型：String 必选：否
	// - topicId：按照监控对象ID进行过滤。类型：String 必选：否
	// - status：按照告警状态进行过滤。类型：String 必选：否，0代表未恢复，1代表已恢复，2代表已失效
	// - alarmLevel：按照告警等级进行过滤。类型：String 必选：否，0代表警告，1代表提醒，2代表紧急
	// 
	// 每次请求的Filters的上限为10，Filter.Values的上限为100。
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

func (r *DescribeAlertRecordHistoryRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAlertRecordHistoryRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "From")
	delete(f, "To")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Filters")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAlertRecordHistoryRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAlertRecordHistoryResponseParams struct {
	// 告警历史总数
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 告警历史详情
	Records []*AlertHistoryRecord `json:"Records,omitnil,omitempty" name:"Records"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAlertRecordHistoryResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAlertRecordHistoryResponseParams `json:"Response"`
}

func (r *DescribeAlertRecordHistoryResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAlertRecordHistoryResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeApiKeyRequestParams struct {
	// <p>应用ID</p>
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// <p>API Key ID</p>
	ApiKeyId *string `json:"ApiKeyId,omitnil,omitempty" name:"ApiKeyId"`
}

type DescribeApiKeyRequest struct {
	*tchttp.BaseRequest
	
	// <p>应用ID</p>
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// <p>API Key ID</p>
	ApiKeyId *string `json:"ApiKeyId,omitnil,omitempty" name:"ApiKeyId"`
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
	delete(f, "ApplicationId")
	delete(f, "ApiKeyId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeApiKeyRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeApiKeyResponseParams struct {
	// <p>API Key ID</p>
	ApiKeyId *string `json:"ApiKeyId,omitnil,omitempty" name:"ApiKeyId"`

	// <p>应用id</p>
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// <p>API Key名称</p>
	ApiKeyName *string `json:"ApiKeyName,omitnil,omitempty" name:"ApiKeyName"`

	// <p>状态：1启用，0禁用</p>
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>API Key值</p>
	ApiKey *string `json:"ApiKey,omitnil,omitempty" name:"ApiKey"`

	// <p>创建者子账号Uin</p>
	SubUin *uint64 `json:"SubUin,omitnil,omitempty" name:"SubUin"`

	// <p>地域</p>
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// <p>最近使用时间（Unix时间戳）</p>
	LastUsedTime *uint64 `json:"LastUsedTime,omitnil,omitempty" name:"LastUsedTime"`

	// <p>创建时间（Unix时间戳）</p>
	CreateTime *uint64 `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>更新时间（Unix时间戳）</p>
	UpdateTime *uint64 `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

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
type DescribeApiKeysRequestParams struct {
	// <p>应用ID</p>
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// <p>分页偏移量，默认0</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>分页大小，默认20，最大100</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeApiKeysRequest struct {
	*tchttp.BaseRequest
	
	// <p>应用ID</p>
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// <p>分页偏移量，默认0</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>分页大小，默认20，最大100</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeApiKeysRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeApiKeysRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ApplicationId")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeApiKeysRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeApiKeysResponseParams struct {
	// <p>API Key列表，其中ApiKey为掩码</p>
	ApiKeys []*ApiKeyListItem `json:"ApiKeys,omitnil,omitempty" name:"ApiKeys"`

	// <p>API Key总数</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeApiKeysResponse struct {
	*tchttp.BaseResponse
	Response *DescribeApiKeysResponseParams `json:"Response"`
}

func (r *DescribeApiKeysResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeApiKeysResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCLSDeliverTasksRequestParams struct {
	// <ul><li>taskId 按照【任务id】进行过滤。 类型：String 必选：否  </li><li>taskName 按照【任务名称】进行过滤。 类型：String 必选：否  </li><li>sourceLogsetId 按照【源日志集】进行过滤。 类型：String 必选：否  </li><li>targetLogsetId 按照【目标日志集】进行过滤。 类型：String 必选：否<br>每次请求的Filters的上限为10，Filter.Values的上限为10。</li></ul>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>分页的偏移量，默认值为0。</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>分页单页限制数目，默认值为20，最大值100。</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeCLSDeliverTasksRequest struct {
	*tchttp.BaseRequest
	
	// <ul><li>taskId 按照【任务id】进行过滤。 类型：String 必选：否  </li><li>taskName 按照【任务名称】进行过滤。 类型：String 必选：否  </li><li>sourceLogsetId 按照【源日志集】进行过滤。 类型：String 必选：否  </li><li>targetLogsetId 按照【目标日志集】进行过滤。 类型：String 必选：否<br>每次请求的Filters的上限为10，Filter.Values的上限为10。</li></ul>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>分页的偏移量，默认值为0。</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>分页单页限制数目，默认值为20，最大值100。</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeCLSDeliverTasksRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCLSDeliverTasksRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCLSDeliverTasksRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCLSDeliverTasksResponseParams struct {
	// <p>投递任务信息列表</p>
	Infos []*CLSDeliverTaskInfo `json:"Infos,omitnil,omitempty" name:"Infos"`

	// <p>符合条件的任务总数。</p>
	Total *uint64 `json:"Total,omitnil,omitempty" name:"Total"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCLSDeliverTasksResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCLSDeliverTasksResponseParams `json:"Response"`
}

func (r *DescribeCLSDeliverTasksResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCLSDeliverTasksResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudProductLogTasksRequestParams struct {
	// <p>分页的偏移量，默认值为0。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>分页单页限制数目，默认值为20，最大值100。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <ul><li>assumerName<ul><li>按照【云产品标识】进行过滤。</li><li>类型：String</li><li>必选：否</li><li>枚举：CDS、CWP、CDB、TDSQL-C、MongoDB、TDStore、DCDB、MariaDB、PostgreSQL、BH、APIS</li></ul></li><li>logType<ul><li>按照【日志类型】进行过滤。</li><li>类型：String</li><li>必选：否</li><li>枚举：CDS-AUDIT、CDS-RISK、CDB-AUDIT、TDSQL-C-AUDIT、MongoDB-AUDIT、MongoDB-SlowLog、MongoDB-ErrorLog、TDMYSQL-SLOW、DCDB-AUDIT、DCDB-SLOW、DCDB-ERROR、MariaDB-AUDIT、MariaDB-SLOW、MariaDB-ERROR、PostgreSQL-SLOW、PostgreSQL-ERROR、PostgreSQL-AUDIT、BH-FILELOG、BH-COMMANDLOG、APIS-ACCESS</li></ul></li><li>instanceId<ul><li>按照【实例ID】进行过滤。</li><li>类型：String</li><li>必选：否</li></ul></li></ul>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>是否携带topic和logset的标签信息</p>
	WithTags *bool `json:"WithTags,omitnil,omitempty" name:"WithTags"`
}

type DescribeCloudProductLogTasksRequest struct {
	*tchttp.BaseRequest
	
	// <p>分页的偏移量，默认值为0。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>分页单页限制数目，默认值为20，最大值100。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <ul><li>assumerName<ul><li>按照【云产品标识】进行过滤。</li><li>类型：String</li><li>必选：否</li><li>枚举：CDS、CWP、CDB、TDSQL-C、MongoDB、TDStore、DCDB、MariaDB、PostgreSQL、BH、APIS</li></ul></li><li>logType<ul><li>按照【日志类型】进行过滤。</li><li>类型：String</li><li>必选：否</li><li>枚举：CDS-AUDIT、CDS-RISK、CDB-AUDIT、TDSQL-C-AUDIT、MongoDB-AUDIT、MongoDB-SlowLog、MongoDB-ErrorLog、TDMYSQL-SLOW、DCDB-AUDIT、DCDB-SLOW、DCDB-ERROR、MariaDB-AUDIT、MariaDB-SLOW、MariaDB-ERROR、PostgreSQL-SLOW、PostgreSQL-ERROR、PostgreSQL-AUDIT、BH-FILELOG、BH-COMMANDLOG、APIS-ACCESS</li></ul></li><li>instanceId<ul><li>按照【实例ID】进行过滤。</li><li>类型：String</li><li>必选：否</li></ul></li></ul>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>是否携带topic和logset的标签信息</p>
	WithTags *bool `json:"WithTags,omitnil,omitempty" name:"WithTags"`
}

func (r *DescribeCloudProductLogTasksRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudProductLogTasksRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Filters")
	delete(f, "WithTags")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudProductLogTasksRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudProductLogTasksResponseParams struct {
	// <p>日志配置详情列表</p>
	Tasks []*CloudProductLogTaskInfo `json:"Tasks,omitnil,omitempty" name:"Tasks"`

	// <p>日志配置总数</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>额外信息。如查询topic、logset标签信息错误</p>
	Message *string `json:"Message,omitnil,omitempty" name:"Message"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudProductLogTasksResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudProductLogTasksResponseParams `json:"Response"`
}

func (r *DescribeCloudProductLogTasksResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudProductLogTasksResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeClusterBaseMetricConfigsRequestParams struct {
	// 机器组id
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// <li> topicId按照【指标主题id】进行过滤。类型：String  必选：否</li>
	// <li> 每次请求的Filters的上限为10，所有Filter.Values总和上限为100。</li>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 分页的偏移量，默认值为0。
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页单页限制数目，默认值为20，最大值100。
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeClusterBaseMetricConfigsRequest struct {
	*tchttp.BaseRequest
	
	// 机器组id
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// <li> topicId按照【指标主题id】进行过滤。类型：String  必选：否</li>
	// <li> 每次请求的Filters的上限为10，所有Filter.Values总和上限为100。</li>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 分页的偏移量，默认值为0。
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页单页限制数目，默认值为20，最大值100。
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeClusterBaseMetricConfigsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeClusterBaseMetricConfigsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GroupId")
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeClusterBaseMetricConfigsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeClusterBaseMetricConfigsResponseParams struct {
	// 总数目
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 指标采集配置列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	Datas []*BaseMetricCollectConfig `json:"Datas,omitnil,omitempty" name:"Datas"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeClusterBaseMetricConfigsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeClusterBaseMetricConfigsResponseParams `json:"Response"`
}

func (r *DescribeClusterBaseMetricConfigsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeClusterBaseMetricConfigsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeClusterMetricConfigsRequestParams struct {
	// 机器组id
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// <li> configId按照【指标采集配置id】进行过滤。类型：String  必选：否</li>
	// <li> name按照【配置名称】进行过滤。类型：String 必选：否</li>
	// <li> 每次请求的Filters的上限为10，所有Filter.Values总和上限为100。</li>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 分页的偏移量，默认值为0。
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页单页限制数目，默认值为20，最大值100。
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeClusterMetricConfigsRequest struct {
	*tchttp.BaseRequest
	
	// 机器组id
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// <li> configId按照【指标采集配置id】进行过滤。类型：String  必选：否</li>
	// <li> name按照【配置名称】进行过滤。类型：String 必选：否</li>
	// <li> 每次请求的Filters的上限为10，所有Filter.Values总和上限为100。</li>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 分页的偏移量，默认值为0。
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页单页限制数目，默认值为20，最大值100。
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeClusterMetricConfigsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeClusterMetricConfigsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GroupId")
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeClusterMetricConfigsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeClusterMetricConfigsResponseParams struct {
	// 总数目
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 指标采集配置列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	Datas []*MetricCollectConfig `json:"Datas,omitnil,omitempty" name:"Datas"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeClusterMetricConfigsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeClusterMetricConfigsResponseParams `json:"Response"`
}

func (r *DescribeClusterMetricConfigsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeClusterMetricConfigsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeConfigExtrasRequestParams struct {
	// 过滤器，支持如下选项：
	// name
	// - 按照【特殊采集配置名称】进行模糊匹配过滤。
	// - 类型：String
	// - 示例：test-config
	// 
	// configExtraId
	// - 按照【特殊采集配置ID】进行过滤。
	// - 类型：String
	// - 示例：3b83f9d6-3a4d-47f9-9b7f-285c868b2f9a
	// 
	// topicId
	// - 按照【日志主题】进行过滤。
	// - 类型：String
	// - 示例：3581a3be-aa41-423b-995a-54ec84da6264
	// 
	// machineGroupId
	// - 按照【机器组ID】进行过滤。
	// - 类型：String
	// - 示例：f948972f-a063-408c-a59f-8c3230bddaf6
	// 
	// 每次请求的Filters的上限为10，Filter.Values的上限为5。
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 分页的偏移量，默认值为0
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页单页的限制数目，默认值为20，最大值100
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeConfigExtrasRequest struct {
	*tchttp.BaseRequest
	
	// 过滤器，支持如下选项：
	// name
	// - 按照【特殊采集配置名称】进行模糊匹配过滤。
	// - 类型：String
	// - 示例：test-config
	// 
	// configExtraId
	// - 按照【特殊采集配置ID】进行过滤。
	// - 类型：String
	// - 示例：3b83f9d6-3a4d-47f9-9b7f-285c868b2f9a
	// 
	// topicId
	// - 按照【日志主题】进行过滤。
	// - 类型：String
	// - 示例：3581a3be-aa41-423b-995a-54ec84da6264
	// 
	// machineGroupId
	// - 按照【机器组ID】进行过滤。
	// - 类型：String
	// - 示例：f948972f-a063-408c-a59f-8c3230bddaf6
	// 
	// 每次请求的Filters的上限为10，Filter.Values的上限为5。
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 分页的偏移量，默认值为0
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页单页的限制数目，默认值为20，最大值100
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeConfigExtrasRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeConfigExtrasRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeConfigExtrasRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeConfigExtrasResponseParams struct {
	// 采集配置列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	Configs []*ConfigExtraInfo `json:"Configs,omitnil,omitempty" name:"Configs"`

	// 过滤到的总数目
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeConfigExtrasResponse struct {
	*tchttp.BaseResponse
	Response *DescribeConfigExtrasResponseParams `json:"Response"`
}

func (r *DescribeConfigExtrasResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeConfigExtrasResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeConfigMachineGroupsRequestParams struct {
	// 采集配置ID
	// - 通过[获取采集规则配置](https://cloud.tencent.com/document/product/614/58616)获取采集配置Id。
	ConfigId *string `json:"ConfigId,omitnil,omitempty" name:"ConfigId"`
}

type DescribeConfigMachineGroupsRequest struct {
	*tchttp.BaseRequest
	
	// 采集配置ID
	// - 通过[获取采集规则配置](https://cloud.tencent.com/document/product/614/58616)获取采集配置Id。
	ConfigId *string `json:"ConfigId,omitnil,omitempty" name:"ConfigId"`
}

func (r *DescribeConfigMachineGroupsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeConfigMachineGroupsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ConfigId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeConfigMachineGroupsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeConfigMachineGroupsResponseParams struct {
	// 采集规则配置绑定的机器组列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	MachineGroups []*MachineGroupInfo `json:"MachineGroups,omitnil,omitempty" name:"MachineGroups"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeConfigMachineGroupsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeConfigMachineGroupsResponseParams `json:"Response"`
}

func (r *DescribeConfigMachineGroupsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeConfigMachineGroupsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeConfigsRequestParams struct {
	// configName
	// - 按照【采集配置名称】进行模糊匹配过滤。
	// - 类型：String
	// - 必选：否
	// - 示例：test-config
	// 
	// configId
	// - 按照【采集配置ID】进行过滤。
	// - 类型：String
	// - 必选：否
	// - 示例：3581a3be-aa41-423b-995a-54ec84da6264
	// 
	// topicId
	// - 按照【日志主题】进行过滤。
	// - 类型：String
	// - 必选：否
	// - 示例：3b83f9d6-3a4d-47f9-9b7f-285c868b2f9a
	// - 通过[获取日志主题列表](https://cloud.tencent.com/document/product/614/56454)获取日志主题Id。
	// 
	// 每次请求的Filters的上限为10，Filter.Values的上限为5。
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 分页的偏移量，默认值为0
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页单页的限制数目，默认值为20，最大值100
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeConfigsRequest struct {
	*tchttp.BaseRequest
	
	// configName
	// - 按照【采集配置名称】进行模糊匹配过滤。
	// - 类型：String
	// - 必选：否
	// - 示例：test-config
	// 
	// configId
	// - 按照【采集配置ID】进行过滤。
	// - 类型：String
	// - 必选：否
	// - 示例：3581a3be-aa41-423b-995a-54ec84da6264
	// 
	// topicId
	// - 按照【日志主题】进行过滤。
	// - 类型：String
	// - 必选：否
	// - 示例：3b83f9d6-3a4d-47f9-9b7f-285c868b2f9a
	// - 通过[获取日志主题列表](https://cloud.tencent.com/document/product/614/56454)获取日志主题Id。
	// 
	// 每次请求的Filters的上限为10，Filter.Values的上限为5。
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 分页的偏移量，默认值为0
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页单页的限制数目，默认值为20，最大值100
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeConfigsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeConfigsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeConfigsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeConfigsResponseParams struct {
	// 采集配置列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	Configs []*ConfigInfo `json:"Configs,omitnil,omitempty" name:"Configs"`

	// 过滤到的总数目
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeConfigsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeConfigsResponseParams `json:"Response"`
}

func (r *DescribeConfigsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeConfigsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeConsoleSharingListRequestParams struct {

}

type DescribeConsoleSharingListRequest struct {
	*tchttp.BaseRequest
	
}

func (r *DescribeConsoleSharingListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeConsoleSharingListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeConsoleSharingListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeConsoleSharingListResponseParams struct {
	// 分页的总数目
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 控制台免密分享列表
	ConsoleSharingInfos []*ConsoleSharingInfo `json:"ConsoleSharingInfos,omitnil,omitempty" name:"ConsoleSharingInfos"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeConsoleSharingListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeConsoleSharingListResponseParams `json:"Response"`
}

func (r *DescribeConsoleSharingListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeConsoleSharingListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeConsolesRequestParams struct {
	// <p>分页的偏移量，默认值为0。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>分页单页限制数目，默认值为100，最大值100。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <li> DomainPrefix按照【域名前缀】进行过滤。类型：String必选：否</li><li> ConsoleId按照【DataSight实例ID】进行过滤。类型：String必选：否</li><li> tagKey按照【标签键】进行过滤。类型：String必选：否</li><li> tag:tagKey按照【标签键值对】进行过滤。tagKey使用具体的标签键进行替换，例如tag:exampleKey。类型：String必选：否</li>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

type DescribeConsolesRequest struct {
	*tchttp.BaseRequest
	
	// <p>分页的偏移量，默认值为0。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>分页单页限制数目，默认值为100，最大值100。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <li> DomainPrefix按照【域名前缀】进行过滤。类型：String必选：否</li><li> ConsoleId按照【DataSight实例ID】进行过滤。类型：String必选：否</li><li> tagKey按照【标签键】进行过滤。类型：String必选：否</li><li> tag:tagKey按照【标签键值对】进行过滤。tagKey使用具体的标签键进行替换，例如tag:exampleKey。类型：String必选：否</li>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

func (r *DescribeConsolesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeConsolesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Filters")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeConsolesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeConsolesResponseParams struct {
	// <p>DataSight控制台实例列表</p>
	Consoles []*Console `json:"Consoles,omitnil,omitempty" name:"Consoles"`

	// <p>实例总数</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeConsolesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeConsolesResponseParams `json:"Response"`
}

func (r *DescribeConsolesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeConsolesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeConsumerGroupsRequestParams struct {
	// 日志集Id（日志主题所属的日志集）
	LogsetId *string `json:"LogsetId,omitnil,omitempty" name:"LogsetId"`

	// topic列表
	Topics []*string `json:"Topics,omitnil,omitempty" name:"Topics"`
}

type DescribeConsumerGroupsRequest struct {
	*tchttp.BaseRequest
	
	// 日志集Id（日志主题所属的日志集）
	LogsetId *string `json:"LogsetId,omitnil,omitempty" name:"LogsetId"`

	// topic列表
	Topics []*string `json:"Topics,omitnil,omitempty" name:"Topics"`
}

func (r *DescribeConsumerGroupsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeConsumerGroupsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "LogsetId")
	delete(f, "Topics")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeConsumerGroupsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeConsumerGroupsResponseParams struct {
	// 消费组详情列表
	ConsumerGroupsInfo []*ConsumerGroupInfo `json:"ConsumerGroupsInfo,omitnil,omitempty" name:"ConsumerGroupsInfo"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeConsumerGroupsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeConsumerGroupsResponseParams `json:"Response"`
}

func (r *DescribeConsumerGroupsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeConsumerGroupsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeConsumerOffsetsRequestParams struct {
	// 日志主题对应的消费组标识
	ConsumerGroup *string `json:"ConsumerGroup,omitnil,omitempty" name:"ConsumerGroup"`

	// 时间戳(秒级时间戳)
	From *string `json:"From,omitnil,omitempty" name:"From"`

	// 日志集id(日志主题对应的id)
	LogsetId *string `json:"LogsetId,omitnil,omitempty" name:"LogsetId"`

	// 日志主题id
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 分区id
	PartitionId *string `json:"PartitionId,omitnil,omitempty" name:"PartitionId"`

	// 获取offset方式。 0 表示 fetch_offset，1 表示 list_offset
	OffsetType *int64 `json:"OffsetType,omitnil,omitempty" name:"OffsetType"`
}

type DescribeConsumerOffsetsRequest struct {
	*tchttp.BaseRequest
	
	// 日志主题对应的消费组标识
	ConsumerGroup *string `json:"ConsumerGroup,omitnil,omitempty" name:"ConsumerGroup"`

	// 时间戳(秒级时间戳)
	From *string `json:"From,omitnil,omitempty" name:"From"`

	// 日志集id(日志主题对应的id)
	LogsetId *string `json:"LogsetId,omitnil,omitempty" name:"LogsetId"`

	// 日志主题id
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 分区id
	PartitionId *string `json:"PartitionId,omitnil,omitempty" name:"PartitionId"`

	// 获取offset方式。 0 表示 fetch_offset，1 表示 list_offset
	OffsetType *int64 `json:"OffsetType,omitnil,omitempty" name:"OffsetType"`
}

func (r *DescribeConsumerOffsetsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeConsumerOffsetsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ConsumerGroup")
	delete(f, "From")
	delete(f, "LogsetId")
	delete(f, "TopicId")
	delete(f, "PartitionId")
	delete(f, "OffsetType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeConsumerOffsetsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeConsumerOffsetsResponseParams struct {
	// 消费者组标识
	ConsumerGroup *string `json:"ConsumerGroup,omitnil,omitempty" name:"ConsumerGroup"`

	// 消费点位信息
	TopicPartitionOffsetsInfo []*TopicPartitionOffsetInfo `json:"TopicPartitionOffsetsInfo,omitnil,omitempty" name:"TopicPartitionOffsetsInfo"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeConsumerOffsetsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeConsumerOffsetsResponseParams `json:"Response"`
}

func (r *DescribeConsumerOffsetsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeConsumerOffsetsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeConsumerPreviewRequestParams struct {

}

type DescribeConsumerPreviewRequest struct {
	*tchttp.BaseRequest
	
}

func (r *DescribeConsumerPreviewRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeConsumerPreviewRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeConsumerPreviewRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeConsumerPreviewResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeConsumerPreviewResponse struct {
	*tchttp.BaseResponse
	Response *DescribeConsumerPreviewResponseParams `json:"Response"`
}

func (r *DescribeConsumerPreviewResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeConsumerPreviewResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeConsumerRequestParams struct {
	// <p>投递任务绑定的日志主题Id。</p><ul><li>通过 <a href="https://cloud.tencent.com/document/product/614/56454">获取日志主题列表</a> 获取日志主题Id。</li><li>通过 <a href="https://cloud.tencent.com/document/product/614/56456">创建日志主题</a> 获取日志主题Id。</li></ul>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`
}

type DescribeConsumerRequest struct {
	*tchttp.BaseRequest
	
	// <p>投递任务绑定的日志主题Id。</p><ul><li>通过 <a href="https://cloud.tencent.com/document/product/614/56454">获取日志主题列表</a> 获取日志主题Id。</li><li>通过 <a href="https://cloud.tencent.com/document/product/614/56456">创建日志主题</a> 获取日志主题Id。</li></ul>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`
}

func (r *DescribeConsumerRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeConsumerRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TopicId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeConsumerRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeConsumerResponseParams struct {
	// <p>投递任务是否生效</p>
	Effective *bool `json:"Effective,omitnil,omitempty" name:"Effective"`

	// <p>是否投递日志的元数据信息</p>
	NeedContent *bool `json:"NeedContent,omitnil,omitempty" name:"NeedContent"`

	// <p>如果需要投递元数据信息，元数据信息的描述</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Content *ConsumerContent `json:"Content,omitnil,omitempty" name:"Content"`

	// <p>CKafka的描述</p>
	Ckafka *Ckafka `json:"Ckafka,omitnil,omitempty" name:"Ckafka"`

	// <p>压缩方式[0:NONE；2:SNAPPY；3:LZ4]</p>
	Compression *int64 `json:"Compression,omitnil,omitempty" name:"Compression"`

	// <p>任务创建时间</p>
	CreateTime *uint64 `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>角色访问描述名 <a href="https://cloud.tencent.com/document/product/598/19381">创建角色</a></p>
	RoleArn *string `json:"RoleArn,omitnil,omitempty" name:"RoleArn"`

	// <p>外部ID</p>
	ExternalId *string `json:"ExternalId,omitnil,omitempty" name:"ExternalId"`

	// <p>任务运行状态。支持<code>0</code>,<code>1</code>,<code>2</code>  - <code>0</code>: 停止 - <code>1</code>: 运行中 - <code>2</code>: 异常</p>
	TaskStatus *uint64 `json:"TaskStatus,omitnil,omitempty" name:"TaskStatus"`

	// <p>高级配置</p>
	AdvancedConfig *AdvancedConsumerConfiguration `json:"AdvancedConfig,omitnil,omitempty" name:"AdvancedConfig"`

	// <p>日志预过滤-数据写入 ckafka 的原始数据进行预过滤处理</p>
	DSLFilter *string `json:"DSLFilter,omitnil,omitempty" name:"DSLFilter"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeConsumerResponse struct {
	*tchttp.BaseResponse
	Response *DescribeConsumerResponseParams `json:"Response"`
}

func (r *DescribeConsumerResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeConsumerResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeConsumersRequestParams struct {
	// - consumerId
	// 按照【投递规则ID】进行过滤。
	// 类型：String
	// 必选：否
	// 
	// - topicId
	// 按照【日志主题】进行过滤。
	// 类型：String
	// 必选：否
	// 
	// - taskStatus
	// 按照【任务运行状态】进行过滤。 支持`0`：停止，`1`：运行中，`2`：异常
	// 类型：String
	// 必选：否
	// 
	// 
	// 每次请求的Filters的上限为10，Filter.Values的上限为10。
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 分页的偏移量，默认值为0
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页单页的限制数目，默认值为20，最大值100
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeConsumersRequest struct {
	*tchttp.BaseRequest
	
	// - consumerId
	// 按照【投递规则ID】进行过滤。
	// 类型：String
	// 必选：否
	// 
	// - topicId
	// 按照【日志主题】进行过滤。
	// 类型：String
	// 必选：否
	// 
	// - taskStatus
	// 按照【任务运行状态】进行过滤。 支持`0`：停止，`1`：运行中，`2`：异常
	// 类型：String
	// 必选：否
	// 
	// 
	// 每次请求的Filters的上限为10，Filter.Values的上限为10。
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 分页的偏移量，默认值为0
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页单页的限制数目，默认值为20，最大值100
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeConsumersRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeConsumersRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeConsumersRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeConsumersResponseParams struct {
	// 投递规则列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	Consumers []*ConsumerInfo `json:"Consumers,omitnil,omitempty" name:"Consumers"`

	// 本次查询获取到的总数
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeConsumersResponse struct {
	*tchttp.BaseResponse
	Response *DescribeConsumersResponseParams `json:"Response"`
}

func (r *DescribeConsumersResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeConsumersResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCosRechargesRequestParams struct {
	// 日志主题Id。
	// -  通过[获取日志主题列表](https://cloud.tencent.com/document/api/614/56454)获取日志主题Id。
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 状态   status 0: 已创建, 1: 运行中, 2: 已停止, 3: 已完成, 4: 运行失败。
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 是否启用:   0： 未启用  ， 1：启用
	Enable *uint64 `json:"Enable,omitnil,omitempty" name:"Enable"`
}

type DescribeCosRechargesRequest struct {
	*tchttp.BaseRequest
	
	// 日志主题Id。
	// -  通过[获取日志主题列表](https://cloud.tencent.com/document/api/614/56454)获取日志主题Id。
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 状态   status 0: 已创建, 1: 运行中, 2: 已停止, 3: 已完成, 4: 运行失败。
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 是否启用:   0： 未启用  ， 1：启用
	Enable *uint64 `json:"Enable,omitnil,omitempty" name:"Enable"`
}

func (r *DescribeCosRechargesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCosRechargesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TopicId")
	delete(f, "Status")
	delete(f, "Enable")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCosRechargesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCosRechargesResponseParams struct {
	// 见: CosRechargeInfo 结构描述
	Data []*CosRechargeInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCosRechargesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCosRechargesResponseParams `json:"Response"`
}

func (r *DescribeCosRechargesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCosRechargesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDashboardSubscribesRequestParams struct {
	// dashboardId：按照【仪表盘id】进行过滤。类型：String必选：否
	// 
	// - 仪表盘id。通过 [获取仪表盘](https://cloud.tencent.com/document/api/614/95636)接口获取DashboardId。
	// - 入参示例：dashboard-522a5609-1f41-4b11-8086-5afd1d7574f5
	// 
	// 每次请求的Filters的上限为10，Filter.Values的上限为100。
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 分页的偏移量，默认值为0。
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页单页限制数目，默认值为20，最大值100。
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeDashboardSubscribesRequest struct {
	*tchttp.BaseRequest
	
	// dashboardId：按照【仪表盘id】进行过滤。类型：String必选：否
	// 
	// - 仪表盘id。通过 [获取仪表盘](https://cloud.tencent.com/document/api/614/95636)接口获取DashboardId。
	// - 入参示例：dashboard-522a5609-1f41-4b11-8086-5afd1d7574f5
	// 
	// 每次请求的Filters的上限为10，Filter.Values的上限为100。
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 分页的偏移量，默认值为0。
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页单页限制数目，默认值为20，最大值100。
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeDashboardSubscribesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDashboardSubscribesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDashboardSubscribesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDashboardSubscribesResponseParams struct {
	// 仪表盘订阅列表
	DashboardSubscribeInfos []*DashboardSubscribeInfo `json:"DashboardSubscribeInfos,omitnil,omitempty" name:"DashboardSubscribeInfos"`

	// 总数目
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDashboardSubscribesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDashboardSubscribesResponseParams `json:"Response"`
}

func (r *DescribeDashboardSubscribesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDashboardSubscribesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDashboardsRequestParams struct {
	// 分页的偏移量，默认值为0。
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页单页限制数目，默认值为20，最大值100。
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// - dashboardId 按照【仪表盘id】进行过滤，类型：String， 必选：否。
	//     - 示例值：dashboard-522a5609-1f41-4b11-8086-5afd1d7574f5
	// - dashboardName 按照【仪表盘名字】进行模糊搜索过滤，类型：String，必选：否。
	//     - 示例值：业务大盘
	// - dashboardRegion 按照【仪表盘地域】进行过滤（兼容老的仪表盘），通过云API创建的仪表盘该属性，类型：String，必选：否。
	//     - 参考  [地域和访问域名](https://cloud.tencent.com/document/product/614/18940)
	//     - 示例：ap-guangzhou
	// - tagKey 按照【标签键】进行过滤，类型：String，必选：否。
	//     - 示例值：
	//     ```
	//     "Filters":[
	//         {
	//             "Key": "tagKey",
	//             "Values": [
	//                 "tag-key-test"
	//             ]
	//         }
	//     ]
	//     ```
	// 
	// - tag:tagKey 按照【标签键值对】进行过滤。tagKey使用具体的标签键进行替换，类型：String，必选：否，
	//     - 参考 [示例1](https://cloud.tencent.com/document/api/614/95636#4.-.E7.A4.BA.E4.BE.8B) 使用。
	//     ```
	//     "Filters": [
	//         {
	//             "Key": "tag:tag-key-test",
	//             "Values": [
	//                 "12"
	//             ]
	//         }
	//     ]
	//     ```
	// 
	// 每次请求的Filters的上限为10，Filter.Values的上限为100。
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 按照topicId和regionId过滤。
	// - topicId:日志主题Id。
	//     -  通过[获取日志主题列表](https://cloud.tencent.com/document/product/614/56454)获取日志主题Id。
	//     - 示例值：439a5304-08f9-484b-9c4d-46ff57133816
	// - regionId
	//     - 1:广州
	//     - 4:上海
	//     - 5:中国香港
	//     - 7:上海金融
	//     - 8:北京
	//     - 9:新加坡
	//     - 11:深圳金融
	//     - 15:硅谷
	//     - 16:成都
	//     - 17:法兰克福
	//     - 18:首尔
	//     - 19:重庆
	//     - 22:弗吉尼亚
	//     - 23:曼谷
	//     - 25:东京
	//     - 33:南京
	//     - 36:天津
	//     - 39:台北
	//     - 46:北京金融
	//     - 72:雅加达
	//     - 74:圣保罗
	//     - 78:上海自动驾驶云
	TopicIdRegionFilter []*TopicIdAndRegion `json:"TopicIdRegionFilter,omitnil,omitempty" name:"TopicIdRegionFilter"`
}

type DescribeDashboardsRequest struct {
	*tchttp.BaseRequest
	
	// 分页的偏移量，默认值为0。
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页单页限制数目，默认值为20，最大值100。
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// - dashboardId 按照【仪表盘id】进行过滤，类型：String， 必选：否。
	//     - 示例值：dashboard-522a5609-1f41-4b11-8086-5afd1d7574f5
	// - dashboardName 按照【仪表盘名字】进行模糊搜索过滤，类型：String，必选：否。
	//     - 示例值：业务大盘
	// - dashboardRegion 按照【仪表盘地域】进行过滤（兼容老的仪表盘），通过云API创建的仪表盘该属性，类型：String，必选：否。
	//     - 参考  [地域和访问域名](https://cloud.tencent.com/document/product/614/18940)
	//     - 示例：ap-guangzhou
	// - tagKey 按照【标签键】进行过滤，类型：String，必选：否。
	//     - 示例值：
	//     ```
	//     "Filters":[
	//         {
	//             "Key": "tagKey",
	//             "Values": [
	//                 "tag-key-test"
	//             ]
	//         }
	//     ]
	//     ```
	// 
	// - tag:tagKey 按照【标签键值对】进行过滤。tagKey使用具体的标签键进行替换，类型：String，必选：否，
	//     - 参考 [示例1](https://cloud.tencent.com/document/api/614/95636#4.-.E7.A4.BA.E4.BE.8B) 使用。
	//     ```
	//     "Filters": [
	//         {
	//             "Key": "tag:tag-key-test",
	//             "Values": [
	//                 "12"
	//             ]
	//         }
	//     ]
	//     ```
	// 
	// 每次请求的Filters的上限为10，Filter.Values的上限为100。
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 按照topicId和regionId过滤。
	// - topicId:日志主题Id。
	//     -  通过[获取日志主题列表](https://cloud.tencent.com/document/product/614/56454)获取日志主题Id。
	//     - 示例值：439a5304-08f9-484b-9c4d-46ff57133816
	// - regionId
	//     - 1:广州
	//     - 4:上海
	//     - 5:中国香港
	//     - 7:上海金融
	//     - 8:北京
	//     - 9:新加坡
	//     - 11:深圳金融
	//     - 15:硅谷
	//     - 16:成都
	//     - 17:法兰克福
	//     - 18:首尔
	//     - 19:重庆
	//     - 22:弗吉尼亚
	//     - 23:曼谷
	//     - 25:东京
	//     - 33:南京
	//     - 36:天津
	//     - 39:台北
	//     - 46:北京金融
	//     - 72:雅加达
	//     - 74:圣保罗
	//     - 78:上海自动驾驶云
	TopicIdRegionFilter []*TopicIdAndRegion `json:"TopicIdRegionFilter,omitnil,omitempty" name:"TopicIdRegionFilter"`
}

func (r *DescribeDashboardsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDashboardsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Filters")
	delete(f, "TopicIdRegionFilter")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDashboardsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDashboardsResponseParams struct {
	// 仪表盘的数量
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 仪表盘详细明细
	DashboardInfos []*DashboardInfo `json:"DashboardInfos,omitnil,omitempty" name:"DashboardInfos"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDashboardsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDashboardsResponseParams `json:"Response"`
}

func (r *DescribeDashboardsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDashboardsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDataTransformInfoRequestParams struct {
	// - taskName
	// 按照【加工任务名称】进行过滤。
	// 类型：String
	// 必选：否
	// 示例：test-task
	// 
	// - taskId
	// 按照【加工任务id】进行过滤。
	// 类型：String
	// 必选：否
	// 示例：a3622556-6402-4942-b4ff-5ae32ec29810
	// 数据加工任务ID- 通过[获取数据加工任务列表基本信息](https://cloud.tencent.com/document/product/614/72182)获取数据加工任务Id。
	// 
	// - topicId
	// 按照【源topicId】进行过滤。
	// 类型：String
	// 必选：否
	// 示例：756cec3e-a0a5-44c3-85a8-090870582000
	// 日志主题ID
	// 通过[获取日志主题列表](https://cloud.tencent.com/document/product/614/56454)获取日志主题Id。
	// 
	// - status
	// 按照【 任务运行状态】进行过滤。 1：准备中，2：运行中，3：停止中，4：已停止
	// 类型：String
	// 必选：否
	// 示例：1
	// 
	// - hasServiceLog
	// 按照【是否开启服务日志】进行过滤。 1：未开启，2：已开启
	// 类型：String
	// 必选：否
	// 示例：1
	// 
	// - dstTopicType
	// 按照【目标topic类型】进行过滤。  1：固定，2：动态
	// 类型：String
	// 必选：否
	// 示例：1
	// 
	// 每次请求的Filters的上限为10，Filter.Values的上限为100。
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 分页的偏移量，默认值为0。
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页单页限制数目，默认值为20，最大值100。
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 默认值为2.   1: 获取单个任务的详细信息 2：获取任务列表
	Type *int64 `json:"Type,omitnil,omitempty" name:"Type"`

	// Type为1， 此参数必填
	// 数据加工任务ID- 通过[获取数据加工任务列表基本信息](https://cloud.tencent.com/document/product/614/72182)获取数据加工任务Id。
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`
}

type DescribeDataTransformInfoRequest struct {
	*tchttp.BaseRequest
	
	// - taskName
	// 按照【加工任务名称】进行过滤。
	// 类型：String
	// 必选：否
	// 示例：test-task
	// 
	// - taskId
	// 按照【加工任务id】进行过滤。
	// 类型：String
	// 必选：否
	// 示例：a3622556-6402-4942-b4ff-5ae32ec29810
	// 数据加工任务ID- 通过[获取数据加工任务列表基本信息](https://cloud.tencent.com/document/product/614/72182)获取数据加工任务Id。
	// 
	// - topicId
	// 按照【源topicId】进行过滤。
	// 类型：String
	// 必选：否
	// 示例：756cec3e-a0a5-44c3-85a8-090870582000
	// 日志主题ID
	// 通过[获取日志主题列表](https://cloud.tencent.com/document/product/614/56454)获取日志主题Id。
	// 
	// - status
	// 按照【 任务运行状态】进行过滤。 1：准备中，2：运行中，3：停止中，4：已停止
	// 类型：String
	// 必选：否
	// 示例：1
	// 
	// - hasServiceLog
	// 按照【是否开启服务日志】进行过滤。 1：未开启，2：已开启
	// 类型：String
	// 必选：否
	// 示例：1
	// 
	// - dstTopicType
	// 按照【目标topic类型】进行过滤。  1：固定，2：动态
	// 类型：String
	// 必选：否
	// 示例：1
	// 
	// 每次请求的Filters的上限为10，Filter.Values的上限为100。
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 分页的偏移量，默认值为0。
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页单页限制数目，默认值为20，最大值100。
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 默认值为2.   1: 获取单个任务的详细信息 2：获取任务列表
	Type *int64 `json:"Type,omitnil,omitempty" name:"Type"`

	// Type为1， 此参数必填
	// 数据加工任务ID- 通过[获取数据加工任务列表基本信息](https://cloud.tencent.com/document/product/614/72182)获取数据加工任务Id。
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`
}

func (r *DescribeDataTransformInfoRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDataTransformInfoRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Type")
	delete(f, "TaskId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDataTransformInfoRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDataTransformInfoResponseParams struct {
	// 数据加工任务列表信息
	DataTransformTaskInfos []*DataTransformTaskInfo `json:"DataTransformTaskInfos,omitnil,omitempty" name:"DataTransformTaskInfos"`

	// 任务总次数
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDataTransformInfoResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDataTransformInfoResponseParams `json:"Response"`
}

func (r *DescribeDataTransformInfoResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDataTransformInfoResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDlcDeliversRequestParams struct {
	// 日志主题id。
	// - 通过[获取日志主题列表](https://cloud.tencent.com/document/product/614/56454)获取日志主题Id。
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// - taskId
	// 按照【任务id】进行过滤。
	// 类型：String
	// 必选：否
	// 
	// - name
	// 按照【任务名称】进行过滤。
	// 类型：String
	// 必选：否
	// 
	// - tableName
	// 按照【数据表】进行过滤。
	// 类型：String
	// 必选：否
	// 
	// - statusFlag
	// 按照【状态】进行过滤。支持："1","2","3","4"。含义：1：RUNNING，2：STOPPED，3：FINISHED，4：FAILED
	// 类型：String
	// 必选：否
	// 
	// 每次请求的Filters的上限为10，Filter.Values的上限为10。
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 分页的偏移量，默认值为0。
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页单页限制数目，默认值为20，最大值100。
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeDlcDeliversRequest struct {
	*tchttp.BaseRequest
	
	// 日志主题id。
	// - 通过[获取日志主题列表](https://cloud.tencent.com/document/product/614/56454)获取日志主题Id。
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// - taskId
	// 按照【任务id】进行过滤。
	// 类型：String
	// 必选：否
	// 
	// - name
	// 按照【任务名称】进行过滤。
	// 类型：String
	// 必选：否
	// 
	// - tableName
	// 按照【数据表】进行过滤。
	// 类型：String
	// 必选：否
	// 
	// - statusFlag
	// 按照【状态】进行过滤。支持："1","2","3","4"。含义：1：RUNNING，2：STOPPED，3：FINISHED，4：FAILED
	// 类型：String
	// 必选：否
	// 
	// 每次请求的Filters的上限为10，Filter.Values的上限为10。
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 分页的偏移量，默认值为0。
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页单页限制数目，默认值为20，最大值100。
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeDlcDeliversRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDlcDeliversRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TopicId")
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDlcDeliversRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDlcDeliversResponseParams struct {
	// 告警渠道回调配置列表。
	Infos []*DlcDeliverInfo `json:"Infos,omitnil,omitempty" name:"Infos"`

	// 符合条件的通知内容配置总数。
	Total *uint64 `json:"Total,omitnil,omitempty" name:"Total"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDlcDeliversResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDlcDeliversResponseParams `json:"Response"`
}

func (r *DescribeDlcDeliversResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDlcDeliversResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeEsRechargePreviewRequestParams struct {
	// 名称：长度不超过64字符。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 日志主题id。
	// - 通过 [获取日志主题列表](https://cloud.tencent.com/document/product/614/56454) 获取日志主题Id。
	// - 通过 [创建日志主题](https://cloud.tencent.com/document/product/614/56456) 获取日志主题Id。
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 索引信息。不同索引可以通过英文逗号分隔，支持*通配符
	Index *string `json:"Index,omitnil,omitempty" name:"Index"`

	// es查询语句。
	Query *string `json:"Query,omitnil,omitempty" name:"Query"`

	// es集群配置信息。
	EsInfo *EsInfo `json:"EsInfo,omitnil,omitempty" name:"EsInfo"`

	// es导入信息。
	ImportInfo *EsImportInfo `json:"ImportInfo,omitnil,omitempty" name:"ImportInfo"`

	// es导入时间字段信息。
	TimeInfo *EsTimeInfo `json:"TimeInfo,omitnil,omitempty" name:"TimeInfo"`
}

type DescribeEsRechargePreviewRequest struct {
	*tchttp.BaseRequest
	
	// 名称：长度不超过64字符。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 日志主题id。
	// - 通过 [获取日志主题列表](https://cloud.tencent.com/document/product/614/56454) 获取日志主题Id。
	// - 通过 [创建日志主题](https://cloud.tencent.com/document/product/614/56456) 获取日志主题Id。
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 索引信息。不同索引可以通过英文逗号分隔，支持*通配符
	Index *string `json:"Index,omitnil,omitempty" name:"Index"`

	// es查询语句。
	Query *string `json:"Query,omitnil,omitempty" name:"Query"`

	// es集群配置信息。
	EsInfo *EsInfo `json:"EsInfo,omitnil,omitempty" name:"EsInfo"`

	// es导入信息。
	ImportInfo *EsImportInfo `json:"ImportInfo,omitnil,omitempty" name:"ImportInfo"`

	// es导入时间字段信息。
	TimeInfo *EsTimeInfo `json:"TimeInfo,omitnil,omitempty" name:"TimeInfo"`
}

func (r *DescribeEsRechargePreviewRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeEsRechargePreviewRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Name")
	delete(f, "TopicId")
	delete(f, "Index")
	delete(f, "Query")
	delete(f, "EsInfo")
	delete(f, "ImportInfo")
	delete(f, "TimeInfo")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeEsRechargePreviewRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeEsRechargePreviewResponseParams struct {
	// 预览数据信息
	Data []*string `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeEsRechargePreviewResponse struct {
	*tchttp.BaseResponse
	Response *DescribeEsRechargePreviewResponseParams `json:"Response"`
}

func (r *DescribeEsRechargePreviewResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeEsRechargePreviewResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeEsRechargesRequestParams struct {
	// 日志主题id。
	// - 通过 [获取日志主题列表](https://cloud.tencent.com/document/product/614/56454) 获取日志主题Id。
	// - 通过 [创建日志主题](https://cloud.tencent.com/document/product/614/56456) 获取日志主题Id。
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// -  taskId按照【配置id】进行过滤。类型：String  必选：否
	// -  name按照【配置名称】进行过滤。类型：String 必选：否
	// -  statusFlag按照【配置状态标记】进行过滤。类型：String 必选：否
	// -  每次请求的Filters的上限为10，Filter.Values的上限为100。
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 分页的偏移量，默认值为0。
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页单页限制数目，默认值为20，最大值100。
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeEsRechargesRequest struct {
	*tchttp.BaseRequest
	
	// 日志主题id。
	// - 通过 [获取日志主题列表](https://cloud.tencent.com/document/product/614/56454) 获取日志主题Id。
	// - 通过 [创建日志主题](https://cloud.tencent.com/document/product/614/56456) 获取日志主题Id。
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// -  taskId按照【配置id】进行过滤。类型：String  必选：否
	// -  name按照【配置名称】进行过滤。类型：String 必选：否
	// -  statusFlag按照【配置状态标记】进行过滤。类型：String 必选：否
	// -  每次请求的Filters的上限为10，Filter.Values的上限为100。
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 分页的偏移量，默认值为0。
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页单页限制数目，默认值为20，最大值100。
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeEsRechargesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeEsRechargesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TopicId")
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeEsRechargesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeEsRechargesResponseParams struct {
	// 总数目
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// es导入配置信息
	Infos []*EsRechargeInfo `json:"Infos,omitnil,omitempty" name:"Infos"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeEsRechargesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeEsRechargesResponseParams `json:"Response"`
}

func (r *DescribeEsRechargesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeEsRechargesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeExportsRequestParams struct {
	// 日志主题Id
	// - 通过[获取日志主题列表](https://cloud.tencent.com/document/product/614/56454)获取日志主题Id。
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 分页的偏移量，默认值为0
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页单页限制数目，默认值为20，最大值100
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeExportsRequest struct {
	*tchttp.BaseRequest
	
	// 日志主题Id
	// - 通过[获取日志主题列表](https://cloud.tencent.com/document/product/614/56454)获取日志主题Id。
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 分页的偏移量，默认值为0
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页单页限制数目，默认值为20，最大值100
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeExportsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeExportsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TopicId")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeExportsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeExportsResponseParams struct {
	// 日志导出列表
	Exports []*ExportInfo `json:"Exports,omitnil,omitempty" name:"Exports"`

	// 总数目
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeExportsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeExportsResponseParams `json:"Response"`
}

func (r *DescribeExportsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeExportsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeHostMetricConfigsRequestParams struct {
	// 指标日志主题id。
	// - 通过 [获取日志主题列表](https://cloud.tencent.com/document/product/614/56454) 获取日志主题Id。注意BizType 0:日志主题（默认值）， 1:指标主题
	// - 通过 [创建日志主题](https://cloud.tencent.com/document/product/614/56456) 获取日志主题Id。注意BizType 0:日志主题（默认值）， 1:指标主题
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// - configId按照【配置id】进行过滤。类型：String  必选：否
	// - name按照【配置名称】进行过滤。类型：String 必选：否
	// 
	// 每次请求的Filters的上限为10，Filter.Values的上限为10。
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 分页的偏移量，默认值为0。
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页单页限制数目，默认值为20，最大值100。
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeHostMetricConfigsRequest struct {
	*tchttp.BaseRequest
	
	// 指标日志主题id。
	// - 通过 [获取日志主题列表](https://cloud.tencent.com/document/product/614/56454) 获取日志主题Id。注意BizType 0:日志主题（默认值）， 1:指标主题
	// - 通过 [创建日志主题](https://cloud.tencent.com/document/product/614/56456) 获取日志主题Id。注意BizType 0:日志主题（默认值）， 1:指标主题
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// - configId按照【配置id】进行过滤。类型：String  必选：否
	// - name按照【配置名称】进行过滤。类型：String 必选：否
	// 
	// 每次请求的Filters的上限为10，Filter.Values的上限为10。
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 分页的偏移量，默认值为0。
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页单页限制数目，默认值为20，最大值100。
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeHostMetricConfigsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeHostMetricConfigsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TopicId")
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeHostMetricConfigsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeHostMetricConfigsResponseParams struct {
	// 总数目
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 指标订阅配置信息
	Infos []*HostMetricConfig `json:"Infos,omitnil,omitempty" name:"Infos"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeHostMetricConfigsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeHostMetricConfigsResponseParams `json:"Response"`
}

func (r *DescribeHostMetricConfigsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeHostMetricConfigsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeIndexRequestParams struct {
	// <p>日志主题Id。</p><ul><li>通过<a href="https://cloud.tencent.com/document/product/614/56454">获取日志主题列表</a>获取日志主题Id。</li></ul>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`
}

type DescribeIndexRequest struct {
	*tchttp.BaseRequest
	
	// <p>日志主题Id。</p><ul><li>通过<a href="https://cloud.tencent.com/document/product/614/56454">获取日志主题列表</a>获取日志主题Id。</li></ul>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`
}

func (r *DescribeIndexRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeIndexRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TopicId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeIndexRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeIndexResponseParams struct {
	// <p>日志主题Id</p>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>索引状态。true：开启状态，false：关闭状态<br>开启后可对日志进行检索分析，将产生索引流量、索引存储及相应费用。<a href="https://cloud.tencent.com/document/product/614/45802#.E8.AE.A1.E8.B4.B9.E9.A1.B9">费用详情</a></p>
	Status *bool `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>索引配置信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Rule *RuleInfo `json:"Rule,omitnil,omitempty" name:"Rule"`

	// <p>索引修改时间，初始值为索引创建时间。格式 <code>YYYY-MM-DD HH:MM:SS</code></p>
	ModifyTime *string `json:"ModifyTime,omitnil,omitempty" name:"ModifyTime"`

	// <p>内置保留字段（<code>__FILENAME__</code>，<code>__HOSTNAME__</code>及<code>__SOURCE__</code>）是否包含至全文索引</p><ul><li>false:不包含</li><li>true:包含</li></ul>
	IncludeInternalFields *bool `json:"IncludeInternalFields,omitnil,omitempty" name:"IncludeInternalFields"`

	// <p>元数据字段（前缀为<code>__TAG__</code>的字段）是否包含至全文索引</p><ul><li>0:仅包含开启键值索引的元数据字段</li><li>1:包含所有元数据字段</li><li>2:不包含任何元数据字段</li></ul>
	MetadataFlag *uint64 `json:"MetadataFlag,omitnil,omitempty" name:"MetadataFlag"`

	// <p>自定义日志解析异常存储字段。</p>
	CoverageField *string `json:"CoverageField,omitnil,omitempty" name:"CoverageField"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeIndexResponse struct {
	*tchttp.BaseResponse
	Response *DescribeIndexResponseParams `json:"Response"`
}

func (r *DescribeIndexResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeIndexResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeKafkaConsumerGroupDetailRequestParams struct {
	// 日志主题id。
	// - 通过[获取日志主题列表](https://cloud.tencent.com/document/product/614/56454)获取日志主题Id。
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 消费组名称
	Group *string `json:"Group,omitnil,omitempty" name:"Group"`
}

type DescribeKafkaConsumerGroupDetailRequest struct {
	*tchttp.BaseRequest
	
	// 日志主题id。
	// - 通过[获取日志主题列表](https://cloud.tencent.com/document/product/614/56454)获取日志主题Id。
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 消费组名称
	Group *string `json:"Group,omitnil,omitempty" name:"Group"`
}

func (r *DescribeKafkaConsumerGroupDetailRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeKafkaConsumerGroupDetailRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TopicId")
	delete(f, "Group")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeKafkaConsumerGroupDetailRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeKafkaConsumerGroupDetailResponseParams struct {
	// 日志集id
	LogsetId *string `json:"LogsetId,omitnil,omitempty" name:"LogsetId"`

	// 消费组名称
	Group *string `json:"Group,omitnil,omitempty" name:"Group"`

	// 消费组信息列表
	PartitionInfos []*GroupPartitionInfo `json:"PartitionInfos,omitnil,omitempty" name:"PartitionInfos"`

	// Empty：组内没有成员，但存在已提交的偏移量。所有消费者都离开但保留了偏移量
	// Dead：组内没有成员，且没有已提交的偏移量。组被删除或长时间无活动
	// Stable：组内成员正常消费，分区分配平衡。正常运行状态
	// PreparingRebalance：组正在准备重新平衡。有新成员加入或现有成员离开
	// CompletingRebalance：组正在准备重新平衡。有新成员加入或现有成员离开
	State *string `json:"State,omitnil,omitempty" name:"State"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeKafkaConsumerGroupDetailResponse struct {
	*tchttp.BaseResponse
	Response *DescribeKafkaConsumerGroupDetailResponseParams `json:"Response"`
}

func (r *DescribeKafkaConsumerGroupDetailResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeKafkaConsumerGroupDetailResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeKafkaConsumerGroupListRequestParams struct {
	// 日志主题id。
	// - 通过[获取日志主题列表](https://cloud.tencent.com/document/product/614/56454)获取日志主题Id。
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// - group
	// 按照【消费组名称】进行过滤。
	// 类型：String
	// 必选：否
	// 示例：消费组1
	// 
	// 每次请求的Filters的上限为10，Filter.Values的上限为10。
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 分页的偏移量，默认值为0。
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页单页限制数目，默认值为20，最大值100。
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeKafkaConsumerGroupListRequest struct {
	*tchttp.BaseRequest
	
	// 日志主题id。
	// - 通过[获取日志主题列表](https://cloud.tencent.com/document/product/614/56454)获取日志主题Id。
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// - group
	// 按照【消费组名称】进行过滤。
	// 类型：String
	// 必选：否
	// 示例：消费组1
	// 
	// 每次请求的Filters的上限为10，Filter.Values的上限为10。
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 分页的偏移量，默认值为0。
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页单页限制数目，默认值为20，最大值100。
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeKafkaConsumerGroupListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeKafkaConsumerGroupListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TopicId")
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeKafkaConsumerGroupListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeKafkaConsumerGroupListResponseParams struct {
	// 日志主题名称
	TopicName *string `json:"TopicName,omitnil,omitempty" name:"TopicName"`

	// 日志集id
	LogsetId *string `json:"LogsetId,omitnil,omitempty" name:"LogsetId"`

	// 总个数
	Total *uint64 `json:"Total,omitnil,omitempty" name:"Total"`

	// 消费组信息列表
	Groups []*ConsumerGroup `json:"Groups,omitnil,omitempty" name:"Groups"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeKafkaConsumerGroupListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeKafkaConsumerGroupListResponseParams `json:"Response"`
}

func (r *DescribeKafkaConsumerGroupListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeKafkaConsumerGroupListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeKafkaConsumerPreviewRequestParams struct {

}

type DescribeKafkaConsumerPreviewRequest struct {
	*tchttp.BaseRequest
	
}

func (r *DescribeKafkaConsumerPreviewRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeKafkaConsumerPreviewRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeKafkaConsumerPreviewRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeKafkaConsumerPreviewResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeKafkaConsumerPreviewResponse struct {
	*tchttp.BaseResponse
	Response *DescribeKafkaConsumerPreviewResponseParams `json:"Response"`
}

func (r *DescribeKafkaConsumerPreviewResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeKafkaConsumerPreviewResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeKafkaConsumerRequestParams struct {
	// <p>日志主题Id。</p><ul><li>通过 <a href="https://cloud.tencent.com/document/product/614/56454">获取日志主题列表</a> 获取日志主题Id。</li><li>通过 <a href="https://cloud.tencent.com/document/product/614/56456">创建日志主题</a> 获取日志主题Id。</li></ul>
	FromTopicId *string `json:"FromTopicId,omitnil,omitempty" name:"FromTopicId"`
}

type DescribeKafkaConsumerRequest struct {
	*tchttp.BaseRequest
	
	// <p>日志主题Id。</p><ul><li>通过 <a href="https://cloud.tencent.com/document/product/614/56454">获取日志主题列表</a> 获取日志主题Id。</li><li>通过 <a href="https://cloud.tencent.com/document/product/614/56456">创建日志主题</a> 获取日志主题Id。</li></ul>
	FromTopicId *string `json:"FromTopicId,omitnil,omitempty" name:"FromTopicId"`
}

func (r *DescribeKafkaConsumerRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeKafkaConsumerRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "FromTopicId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeKafkaConsumerRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeKafkaConsumerResponseParams struct {
	// <p>Kafka协议消费是否打开</p>
	Status *bool `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>KafkaConsumer 消费时使用的Topic参数</p>
	TopicID *string `json:"TopicID,omitnil,omitempty" name:"TopicID"`

	// <p>压缩方式[0:NONE；2:SNAPPY；3:LZ4]</p>
	Compression *int64 `json:"Compression,omitnil,omitempty" name:"Compression"`

	// <p>kafka协议消费数据格式</p>
	ConsumerContent *KafkaConsumerContent `json:"ConsumerContent,omitnil,omitempty" name:"ConsumerContent"`

	// <p>是否开启投递服务日志。1：关闭，2：开启。</p>
	HasServicesLog *uint64 `json:"HasServicesLog,omitnil,omitempty" name:"HasServicesLog"`

	// <p>外网消费开关。</p>
	EnableInternetConsume *bool `json:"EnableInternetConsume,omitnil,omitempty" name:"EnableInternetConsume"`

	// <p>内网消费开关。</p>
	EnableIntranetConsume *bool `json:"EnableIntranetConsume,omitnil,omitempty" name:"EnableIntranetConsume"`

	// <p>消费范围类型，0:最新，1:历史+最新</p>
	ScopeType *uint64 `json:"ScopeType,omitnil,omitempty" name:"ScopeType"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeKafkaConsumerResponse struct {
	*tchttp.BaseResponse
	Response *DescribeKafkaConsumerResponseParams `json:"Response"`
}

func (r *DescribeKafkaConsumerResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeKafkaConsumerResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeKafkaConsumerTopicsRequestParams struct {

}

type DescribeKafkaConsumerTopicsRequest struct {
	*tchttp.BaseRequest
	
}

func (r *DescribeKafkaConsumerTopicsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeKafkaConsumerTopicsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeKafkaConsumerTopicsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeKafkaConsumerTopicsResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeKafkaConsumerTopicsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeKafkaConsumerTopicsResponseParams `json:"Response"`
}

func (r *DescribeKafkaConsumerTopicsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeKafkaConsumerTopicsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeKafkaRechargesRequestParams struct {
	// 日志主题Id。
	// - 通过[获取日志主题列表](https://cloud.tencent.com/document/product/614/56454)获取日志主题Id。
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 导入配置Id。
	// - 通过 [创建Kafka数据订阅任务](https://cloud.tencent.com/document/product/614/94448)获取Kafka导入配置Id。
	// - 通过 [获取Kafka数据订阅任务列表](https://cloud.tencent.com/document/product/614/94446)获取Kafka导入配置Id。
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// 状态。1: 运行中，2: 暂停，3：错误
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`
}

type DescribeKafkaRechargesRequest struct {
	*tchttp.BaseRequest
	
	// 日志主题Id。
	// - 通过[获取日志主题列表](https://cloud.tencent.com/document/product/614/56454)获取日志主题Id。
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 导入配置Id。
	// - 通过 [创建Kafka数据订阅任务](https://cloud.tencent.com/document/product/614/94448)获取Kafka导入配置Id。
	// - 通过 [获取Kafka数据订阅任务列表](https://cloud.tencent.com/document/product/614/94446)获取Kafka导入配置Id。
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// 状态。1: 运行中，2: 暂停，3：错误
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`
}

func (r *DescribeKafkaRechargesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeKafkaRechargesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TopicId")
	delete(f, "Id")
	delete(f, "Status")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeKafkaRechargesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeKafkaRechargesResponseParams struct {
	// KafkaRechargeInfo 信息列表
	Infos []*KafkaRechargeInfo `json:"Infos,omitnil,omitempty" name:"Infos"`

	// Kafka导入信息总条数
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeKafkaRechargesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeKafkaRechargesResponseParams `json:"Response"`
}

func (r *DescribeKafkaRechargesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeKafkaRechargesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeLogContextRequestParams struct {
	// <p>要查询的日志主题Id。</p><ul><li>通过 <a href="https://cloud.tencent.com/document/product/614/56454">获取日志主题列表</a> 获取日志主题Id。</li><li>通过 <a href="https://cloud.tencent.com/document/product/614/56456">创建日志主题</a> 获取日志主题Id。</li></ul>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>日志时间,  即 <a href="https://cloud.tencent.com/document/product/614/56447">检索分析日志</a> 接口返回信息中Results结构体中的Time，需按照 UTC+8 时区将该毫秒级Unix时间戳转换为 YYYY-mm-dd HH:MM:SS.FFF 格式的字符串。</p>
	BTime *string `json:"BTime,omitnil,omitempty" name:"BTime"`

	// <p>日志包序号，即 <a href="https://cloud.tencent.com/document/product/614/56447">检索分析日志</a> 接口返回信息中Results结构体中的PkgId。</p>
	PkgId *string `json:"PkgId,omitnil,omitempty" name:"PkgId"`

	// <p>日志包内一条日志的序号，即 <a href="https://cloud.tencent.com/document/product/614/56447">检索分析日志</a> 接口返回信息中Results结构中的PkgLogId。</p>
	PkgLogId *int64 `json:"PkgLogId,omitnil,omitempty" name:"PkgLogId"`

	// <p>前${PrevLogs}条日志，默认值10，最大100。</p>
	PrevLogs *int64 `json:"PrevLogs,omitnil,omitempty" name:"PrevLogs"`

	// <p>后${NextLogs}条日志，默认值10，最大100。</p>
	NextLogs *int64 `json:"NextLogs,omitnil,omitempty" name:"NextLogs"`

	// <p>检索语句，对日志上下文进行过滤，最大长度为12KB<br>语句由 <a href="https://cloud.tencent.com/document/product/614/47044" target="_blank">[检索条件]</a>构成，不支持SQL语句</p>
	Query *string `json:"Query,omitnil,omitempty" name:"Query"`

	// <p>上下文检索的开始时间，单位：毫秒级时间戳<br>注意：</p><ul><li>From为空时，表示上下文检索的开始时间不做限制</li><li>From和To非空时，From &lt; To</li></ul>
	From *uint64 `json:"From,omitnil,omitempty" name:"From"`

	// <p>上下文检索的结束时间，单位：毫秒级时间戳。<br>注意：</p><ul><li>To为空时，表示上下文检索的结束时间不做限制</li><li>From和To非空时，From &lt; To</li></ul>
	To *uint64 `json:"To,omitnil,omitempty" name:"To"`
}

type DescribeLogContextRequest struct {
	*tchttp.BaseRequest
	
	// <p>要查询的日志主题Id。</p><ul><li>通过 <a href="https://cloud.tencent.com/document/product/614/56454">获取日志主题列表</a> 获取日志主题Id。</li><li>通过 <a href="https://cloud.tencent.com/document/product/614/56456">创建日志主题</a> 获取日志主题Id。</li></ul>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>日志时间,  即 <a href="https://cloud.tencent.com/document/product/614/56447">检索分析日志</a> 接口返回信息中Results结构体中的Time，需按照 UTC+8 时区将该毫秒级Unix时间戳转换为 YYYY-mm-dd HH:MM:SS.FFF 格式的字符串。</p>
	BTime *string `json:"BTime,omitnil,omitempty" name:"BTime"`

	// <p>日志包序号，即 <a href="https://cloud.tencent.com/document/product/614/56447">检索分析日志</a> 接口返回信息中Results结构体中的PkgId。</p>
	PkgId *string `json:"PkgId,omitnil,omitempty" name:"PkgId"`

	// <p>日志包内一条日志的序号，即 <a href="https://cloud.tencent.com/document/product/614/56447">检索分析日志</a> 接口返回信息中Results结构中的PkgLogId。</p>
	PkgLogId *int64 `json:"PkgLogId,omitnil,omitempty" name:"PkgLogId"`

	// <p>前${PrevLogs}条日志，默认值10，最大100。</p>
	PrevLogs *int64 `json:"PrevLogs,omitnil,omitempty" name:"PrevLogs"`

	// <p>后${NextLogs}条日志，默认值10，最大100。</p>
	NextLogs *int64 `json:"NextLogs,omitnil,omitempty" name:"NextLogs"`

	// <p>检索语句，对日志上下文进行过滤，最大长度为12KB<br>语句由 <a href="https://cloud.tencent.com/document/product/614/47044" target="_blank">[检索条件]</a>构成，不支持SQL语句</p>
	Query *string `json:"Query,omitnil,omitempty" name:"Query"`

	// <p>上下文检索的开始时间，单位：毫秒级时间戳<br>注意：</p><ul><li>From为空时，表示上下文检索的开始时间不做限制</li><li>From和To非空时，From &lt; To</li></ul>
	From *uint64 `json:"From,omitnil,omitempty" name:"From"`

	// <p>上下文检索的结束时间，单位：毫秒级时间戳。<br>注意：</p><ul><li>To为空时，表示上下文检索的结束时间不做限制</li><li>From和To非空时，From &lt; To</li></ul>
	To *uint64 `json:"To,omitnil,omitempty" name:"To"`
}

func (r *DescribeLogContextRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeLogContextRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TopicId")
	delete(f, "BTime")
	delete(f, "PkgId")
	delete(f, "PkgLogId")
	delete(f, "PrevLogs")
	delete(f, "NextLogs")
	delete(f, "Query")
	delete(f, "From")
	delete(f, "To")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeLogContextRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeLogContextResponseParams struct {
	// <p>日志上下文信息集合</p>
	LogContextInfos []*LogContextInfo `json:"LogContextInfos,omitnil,omitempty" name:"LogContextInfos"`

	// <p>上文日志是否已经返回完成（当PrevOver为false，表示有上文日志还未全部返回）。</p>
	PrevOver *bool `json:"PrevOver,omitnil,omitempty" name:"PrevOver"`

	// <p>下文日志是否已经返回完成（当NextOver为false，表示有下文日志还未全部返回）。</p>
	NextOver *bool `json:"NextOver,omitnil,omitempty" name:"NextOver"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeLogContextResponse struct {
	*tchttp.BaseResponse
	Response *DescribeLogContextResponseParams `json:"Response"`
}

func (r *DescribeLogContextResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeLogContextResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeLogHistogramRequestParams struct {
	// 要查询的日志的起始时间，Unix时间戳，单位ms
	From *int64 `json:"From,omitnil,omitempty" name:"From"`

	// 要查询的日志的结束时间，Unix时间戳，单位ms
	To *int64 `json:"To,omitnil,omitempty" name:"To"`

	// 检索分析语句。
	// 语句由 [检索条件] | [SQL语句]构成，无需对日志进行统计分析时，可省略其中的管道符 | 及SQL语句。
	// 使用*或空字符串可查询所有日志。
	Query *string `json:"Query,omitnil,omitempty" name:"Query"`

	// 要查询的日志主题ID
	// - 通过[获取日志主题列表](https://cloud.tencent.com/document/product/614/56454)获取日志主题Id。
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 时间间隔: 单位ms  限制性条件：(To-From) / interval <= 200
	Interval *int64 `json:"Interval,omitnil,omitempty" name:"Interval"`

	// 检索语法规则，默认值为0。
	// 0：Lucene语法，1：CQL语法。
	// 详细说明参见<a href="https://cloud.tencent.com/document/product/614/47044#RetrievesConditionalRules" target="_blank">检索条件语法规则</a>
	SyntaxRule *uint64 `json:"SyntaxRule,omitnil,omitempty" name:"SyntaxRule"`
}

type DescribeLogHistogramRequest struct {
	*tchttp.BaseRequest
	
	// 要查询的日志的起始时间，Unix时间戳，单位ms
	From *int64 `json:"From,omitnil,omitempty" name:"From"`

	// 要查询的日志的结束时间，Unix时间戳，单位ms
	To *int64 `json:"To,omitnil,omitempty" name:"To"`

	// 检索分析语句。
	// 语句由 [检索条件] | [SQL语句]构成，无需对日志进行统计分析时，可省略其中的管道符 | 及SQL语句。
	// 使用*或空字符串可查询所有日志。
	Query *string `json:"Query,omitnil,omitempty" name:"Query"`

	// 要查询的日志主题ID
	// - 通过[获取日志主题列表](https://cloud.tencent.com/document/product/614/56454)获取日志主题Id。
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 时间间隔: 单位ms  限制性条件：(To-From) / interval <= 200
	Interval *int64 `json:"Interval,omitnil,omitempty" name:"Interval"`

	// 检索语法规则，默认值为0。
	// 0：Lucene语法，1：CQL语法。
	// 详细说明参见<a href="https://cloud.tencent.com/document/product/614/47044#RetrievesConditionalRules" target="_blank">检索条件语法规则</a>
	SyntaxRule *uint64 `json:"SyntaxRule,omitnil,omitempty" name:"SyntaxRule"`
}

func (r *DescribeLogHistogramRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeLogHistogramRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "From")
	delete(f, "To")
	delete(f, "Query")
	delete(f, "TopicId")
	delete(f, "Interval")
	delete(f, "SyntaxRule")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeLogHistogramRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeLogHistogramResponseParams struct {
	// 统计周期： 单位ms
	Interval *int64 `json:"Interval,omitnil,omitempty" name:"Interval"`

	// 命中关键字的日志总条数
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 周期内统计结果详情
	HistogramInfos []*HistogramInfo `json:"HistogramInfos,omitnil,omitempty" name:"HistogramInfos"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeLogHistogramResponse struct {
	*tchttp.BaseResponse
	Response *DescribeLogHistogramResponseParams `json:"Response"`
}

func (r *DescribeLogHistogramResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeLogHistogramResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeLogsetsRequestParams struct {
	// logsetName
	// - 按照【日志集名称】进行过滤。
	// - 类型：String
	// - 必选：否
	// - 通过 [获取日志集列表](https://cloud.tencent.com/document/product/614/58624)获取日志集名称。
	// logsetId
	// - 按照【日志集ID】进行过滤。
	// - 类型：String
	// - 必选：否
	// - 通过 [获取日志集列表](https://cloud.tencent.com/document/product/614/58624)获取日志集Id。
	// 
	// tagKey
	// - 按照【标签键】进行过滤。
	// - 类型：String
	// - 必选：否
	// 
	// tag:tagKey
	// - 按照【标签键值对】进行过滤。tagKey使用具体的标签键进行替换。
	// - 类型：String
	// - 必选：否
	// 
	// 每次请求的Filters的上限为10，Filter.Values的上限为5。
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 分页的偏移量，默认值为0
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页单页的限制数目，默认值为20，最大值100
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeLogsetsRequest struct {
	*tchttp.BaseRequest
	
	// logsetName
	// - 按照【日志集名称】进行过滤。
	// - 类型：String
	// - 必选：否
	// - 通过 [获取日志集列表](https://cloud.tencent.com/document/product/614/58624)获取日志集名称。
	// logsetId
	// - 按照【日志集ID】进行过滤。
	// - 类型：String
	// - 必选：否
	// - 通过 [获取日志集列表](https://cloud.tencent.com/document/product/614/58624)获取日志集Id。
	// 
	// tagKey
	// - 按照【标签键】进行过滤。
	// - 类型：String
	// - 必选：否
	// 
	// tag:tagKey
	// - 按照【标签键值对】进行过滤。tagKey使用具体的标签键进行替换。
	// - 类型：String
	// - 必选：否
	// 
	// 每次请求的Filters的上限为10，Filter.Values的上限为5。
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 分页的偏移量，默认值为0
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页单页的限制数目，默认值为20，最大值100
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeLogsetsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeLogsetsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeLogsetsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeLogsetsResponseParams struct {
	// 分页的总数目
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 日志集列表
	Logsets []*LogsetInfo `json:"Logsets,omitnil,omitempty" name:"Logsets"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeLogsetsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeLogsetsResponseParams `json:"Response"`
}

func (r *DescribeLogsetsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeLogsetsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMachineGroupConfigsRequestParams struct {
	// 机器组ID
	// - 通过[获取机器组列表](https://cloud.tencent.com/document/api/614/56438)获取机器组Id。
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`
}

type DescribeMachineGroupConfigsRequest struct {
	*tchttp.BaseRequest
	
	// 机器组ID
	// - 通过[获取机器组列表](https://cloud.tencent.com/document/api/614/56438)获取机器组Id。
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`
}

func (r *DescribeMachineGroupConfigsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMachineGroupConfigsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GroupId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMachineGroupConfigsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMachineGroupConfigsResponseParams struct {
	// 采集规则配置列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	Configs []*ConfigInfo `json:"Configs,omitnil,omitempty" name:"Configs"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMachineGroupConfigsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMachineGroupConfigsResponseParams `json:"Response"`
}

func (r *DescribeMachineGroupConfigsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMachineGroupConfigsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMachineGroupsRequestParams struct {
	// 过滤条件
	// machineGroupName
	// - 按照【机器组名称】进行过滤。
	// - 类型：String
	// - 必选：否
	// 
	// machineGroupId
	// - 按照【机器组ID】进行过滤。
	// - 类型：String
	// - 必选：否
	// 
	// osType
	// - 按照【操作系统类型】进行过滤。0： Linux；1： Windows
	// - 类型：Int
	// - 必选：否
	// 
	// tagKey
	// - 按照【标签键】进行过滤。
	// - 类型：String
	// - 必选：否
	// 
	// tag:tagKey
	// - 按照【标签键值对】进行过滤。tagKey使用具体的标签键进行替换。
	// - 类型：String
	// - 必选：否
	// 
	// 每次请求的Filters的上限为10，Filter.Values的上限为5。
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 分页的偏移量，默认值为0
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页单页的限制数目，默认值为20，最大值100
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeMachineGroupsRequest struct {
	*tchttp.BaseRequest
	
	// 过滤条件
	// machineGroupName
	// - 按照【机器组名称】进行过滤。
	// - 类型：String
	// - 必选：否
	// 
	// machineGroupId
	// - 按照【机器组ID】进行过滤。
	// - 类型：String
	// - 必选：否
	// 
	// osType
	// - 按照【操作系统类型】进行过滤。0： Linux；1： Windows
	// - 类型：Int
	// - 必选：否
	// 
	// tagKey
	// - 按照【标签键】进行过滤。
	// - 类型：String
	// - 必选：否
	// 
	// tag:tagKey
	// - 按照【标签键值对】进行过滤。tagKey使用具体的标签键进行替换。
	// - 类型：String
	// - 必选：否
	// 
	// 每次请求的Filters的上限为10，Filter.Values的上限为5。
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 分页的偏移量，默认值为0
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页单页的限制数目，默认值为20，最大值100
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeMachineGroupsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMachineGroupsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMachineGroupsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMachineGroupsResponseParams struct {
	// 机器组信息列表
	MachineGroups []*MachineGroupInfo `json:"MachineGroups,omitnil,omitempty" name:"MachineGroups"`

	// 分页的总数目
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMachineGroupsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMachineGroupsResponseParams `json:"Response"`
}

func (r *DescribeMachineGroupsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMachineGroupsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMachinesRequestParams struct {
	// 查询的机器组ID。
	// 
	// - 通过[获取机器组列表](https://cloud.tencent.com/document/api/614/56438)获取机器组ID。
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// ip
	// - 按照ip进行过滤。
	// - 类型：String
	// - 必选：否
	// 
	// instance
	// - 按照实例id进行过滤。
	// - 类型：String
	// - 必选：否
	// 
	// version
	// - 按照LogListener版本进行过滤。
	// - 类型：String
	// - 必选：否
	// 
	// status
	// - 按照机器状态进行过滤。
	// - 类型：String
	// - 必选：否
	// - 可选值：0：离线，1：正常
	// 
	// offlineTime
	// - 按照机器离线时间进行过滤。
	// - 类型：String
	// - 必选：否
	// - -可选值：0：无离线时间，12：12小时内，24：一天内，48：两天内，99：两天前
	// 
	// 每次请求的Filters的上限为10，Filter.Values的上限为100。
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 分页的偏移量。
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页单页限制数目。最大支持100
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeMachinesRequest struct {
	*tchttp.BaseRequest
	
	// 查询的机器组ID。
	// 
	// - 通过[获取机器组列表](https://cloud.tencent.com/document/api/614/56438)获取机器组ID。
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// ip
	// - 按照ip进行过滤。
	// - 类型：String
	// - 必选：否
	// 
	// instance
	// - 按照实例id进行过滤。
	// - 类型：String
	// - 必选：否
	// 
	// version
	// - 按照LogListener版本进行过滤。
	// - 类型：String
	// - 必选：否
	// 
	// status
	// - 按照机器状态进行过滤。
	// - 类型：String
	// - 必选：否
	// - 可选值：0：离线，1：正常
	// 
	// offlineTime
	// - 按照机器离线时间进行过滤。
	// - 类型：String
	// - 必选：否
	// - -可选值：0：无离线时间，12：12小时内，24：一天内，48：两天内，99：两天前
	// 
	// 每次请求的Filters的上限为10，Filter.Values的上限为100。
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 分页的偏移量。
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页单页限制数目。最大支持100
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeMachinesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMachinesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GroupId")
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMachinesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMachinesResponseParams struct {
	// 机器状态信息组
	Machines []*MachineInfo `json:"Machines,omitnil,omitempty" name:"Machines"`

	// 机器组是否开启自动升级功能。 0：未开启自动升级；1：开启了自动升级。
	AutoUpdate *int64 `json:"AutoUpdate,omitnil,omitempty" name:"AutoUpdate"`

	// 机器组自动升级功能预设开始时间
	UpdateStartTime *string `json:"UpdateStartTime,omitnil,omitempty" name:"UpdateStartTime"`

	// 机器组自动升级功能预设结束时间
	UpdateEndTime *string `json:"UpdateEndTime,omitnil,omitempty" name:"UpdateEndTime"`

	// 当前用户可用最新的Loglistener版本
	LatestAgentVersion *string `json:"LatestAgentVersion,omitnil,omitempty" name:"LatestAgentVersion"`

	// 是否开启服务日志
	ServiceLogging *bool `json:"ServiceLogging,omitnil,omitempty" name:"ServiceLogging"`

	// 总数目
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMachinesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMachinesResponseParams `json:"Response"`
}

func (r *DescribeMachinesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMachinesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMetricCorrectDimensionRequestParams struct {

}

type DescribeMetricCorrectDimensionRequest struct {
	*tchttp.BaseRequest
	
}

func (r *DescribeMetricCorrectDimensionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMetricCorrectDimensionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMetricCorrectDimensionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMetricCorrectDimensionResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMetricCorrectDimensionResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMetricCorrectDimensionResponseParams `json:"Response"`
}

func (r *DescribeMetricCorrectDimensionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMetricCorrectDimensionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMetricSubscribePreviewRequestParams struct {
	// 云产品命名空间。
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// 数据库配置信息。
	Metrics []*MetricConfig `json:"Metrics,omitnil,omitempty" name:"Metrics"`

	// 实例配置配置。
	InstanceInfo *InstanceConfig `json:"InstanceInfo,omitnil,omitempty" name:"InstanceInfo"`
}

type DescribeMetricSubscribePreviewRequest struct {
	*tchttp.BaseRequest
	
	// 云产品命名空间。
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// 数据库配置信息。
	Metrics []*MetricConfig `json:"Metrics,omitnil,omitempty" name:"Metrics"`

	// 实例配置配置。
	InstanceInfo *InstanceConfig `json:"InstanceInfo,omitnil,omitempty" name:"InstanceInfo"`
}

func (r *DescribeMetricSubscribePreviewRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMetricSubscribePreviewRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Namespace")
	delete(f, "Metrics")
	delete(f, "InstanceInfo")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMetricSubscribePreviewRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMetricSubscribePreviewResponseParams struct {
	// 总数量
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 成功数量
	SuccessCount *uint64 `json:"SuccessCount,omitnil,omitempty" name:"SuccessCount"`

	// 失败数量
	FailCount *uint64 `json:"FailCount,omitnil,omitempty" name:"FailCount"`

	// 成功实例数据
	SuccessInstances []*InstanceData `json:"SuccessInstances,omitnil,omitempty" name:"SuccessInstances"`

	// 失败实例数据
	FailInstances []*InstanceData `json:"FailInstances,omitnil,omitempty" name:"FailInstances"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMetricSubscribePreviewResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMetricSubscribePreviewResponseParams `json:"Response"`
}

func (r *DescribeMetricSubscribePreviewResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMetricSubscribePreviewResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMetricSubscribesRequestParams struct {
	// 日志主题id
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <br><li> taskId按照【配置id】进行过滤。类型：String  必选：否</li>
	// <br><li> name按照【配置名称】进行过滤。类型：String 必选：否</li>
	// <br><li> status按照【配置状态标记】进行过滤。类型：String 必选：否</li>
	// <br><li> 每次请求的Filters的上限为10，Filter.Values的上限为100。</li>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 分页的偏移量，默认值为0。
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页单页限制数目，默认值为20，最大值100。
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeMetricSubscribesRequest struct {
	*tchttp.BaseRequest
	
	// 日志主题id
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <br><li> taskId按照【配置id】进行过滤。类型：String  必选：否</li>
	// <br><li> name按照【配置名称】进行过滤。类型：String 必选：否</li>
	// <br><li> status按照【配置状态标记】进行过滤。类型：String 必选：否</li>
	// <br><li> 每次请求的Filters的上限为10，Filter.Values的上限为100。</li>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 分页的偏移量，默认值为0。
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页单页限制数目，默认值为20，最大值100。
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeMetricSubscribesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMetricSubscribesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TopicId")
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMetricSubscribesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMetricSubscribesResponseParams struct {
	// 总数目
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 指标订阅配置信息
	Datas []*MetricSubscribeInfo `json:"Datas,omitnil,omitempty" name:"Datas"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMetricSubscribesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMetricSubscribesResponseParams `json:"Response"`
}

func (r *DescribeMetricSubscribesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMetricSubscribesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeNetworkApplicationDetailRequestParams struct {
	// <p>网络应用id</p>
	NetworkAppId *string `json:"NetworkAppId,omitnil,omitempty" name:"NetworkAppId"`
}

type DescribeNetworkApplicationDetailRequest struct {
	*tchttp.BaseRequest
	
	// <p>网络应用id</p>
	NetworkAppId *string `json:"NetworkAppId,omitnil,omitempty" name:"NetworkAppId"`
}

func (r *DescribeNetworkApplicationDetailRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeNetworkApplicationDetailRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "NetworkAppId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeNetworkApplicationDetailRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeNetworkApplicationDetailResponseParams struct {
	// <p>查询指定的网络应用详情</p>
	Info *NetworkApplicationDetail `json:"Info,omitnil,omitempty" name:"Info"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeNetworkApplicationDetailResponse struct {
	*tchttp.BaseResponse
	Response *DescribeNetworkApplicationDetailResponseParams `json:"Response"`
}

func (r *DescribeNetworkApplicationDetailResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeNetworkApplicationDetailResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeNetworkApplicationsRequestParams struct {
	// <p>过滤项</p><ul><li><p>name<br>按照【任务名称】进行过滤。模糊匹配方式查询。<br>类型：String<br>必选：否</p></li><li><p>networkAppId<br>按照【网络应用id】进行过滤。<br>类型：String<br>必选：否</p></li></ul><p>每次请求的Filters的上限为10，Filter.Values的上限为10。</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>分页的偏移量，默认值为0。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>分页单页限制数目，默认值为20，最大值100。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeNetworkApplicationsRequest struct {
	*tchttp.BaseRequest
	
	// <p>过滤项</p><ul><li><p>name<br>按照【任务名称】进行过滤。模糊匹配方式查询。<br>类型：String<br>必选：否</p></li><li><p>networkAppId<br>按照【网络应用id】进行过滤。<br>类型：String<br>必选：否</p></li></ul><p>每次请求的Filters的上限为10，Filter.Values的上限为10。</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>分页的偏移量，默认值为0。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>分页单页限制数目，默认值为20，最大值100。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeNetworkApplicationsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeNetworkApplicationsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeNetworkApplicationsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeNetworkApplicationsResponseParams struct {
	// <p>符合查询条件的大模型性能剖析任务列表</p>
	Infos []*NetworkApplicationInfo `json:"Infos,omitnil,omitempty" name:"Infos"`

	// <p>符合查询条件的任务总数。</p>
	Total *uint64 `json:"Total,omitnil,omitempty" name:"Total"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeNetworkApplicationsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeNetworkApplicationsResponseParams `json:"Response"`
}

func (r *DescribeNetworkApplicationsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeNetworkApplicationsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeNoticeContentsRequestParams struct {
	// <li> name
	// 按照【通知内容模板名称】进行过滤。
	// 类型：String
	// 必选：否
	// </li>
	// <li> noticeContentId
	// 按照【通知内容模板ID】进行过滤。
	// 类型：String
	// 必选：否
	// </li>
	// 每次请求的Filters的上限为10，Filter.Values的上限为100。
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 分页的偏移量，默认值为0。
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页单页限制数目，默认值为20，最大值100。
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeNoticeContentsRequest struct {
	*tchttp.BaseRequest
	
	// <li> name
	// 按照【通知内容模板名称】进行过滤。
	// 类型：String
	// 必选：否
	// </li>
	// <li> noticeContentId
	// 按照【通知内容模板ID】进行过滤。
	// 类型：String
	// 必选：否
	// </li>
	// 每次请求的Filters的上限为10，Filter.Values的上限为100。
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 分页的偏移量，默认值为0。
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页单页限制数目，默认值为20，最大值100。
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeNoticeContentsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeNoticeContentsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeNoticeContentsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeNoticeContentsResponseParams struct {
	// 通知内容模板列表。
	NoticeContents []*NoticeContentTemplate `json:"NoticeContents,omitnil,omitempty" name:"NoticeContents"`

	// 符合条件的通知内容模板总数。
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeNoticeContentsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeNoticeContentsResponseParams `json:"Response"`
}

func (r *DescribeNoticeContentsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeNoticeContentsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribePartitionsRequestParams struct {
	// 日志主题Id
	// - 通过[获取日志主题列表](https://cloud.tencent.com/document/product/614/56454)获取日志主题Id。
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`
}

type DescribePartitionsRequest struct {
	*tchttp.BaseRequest
	
	// 日志主题Id
	// - 通过[获取日志主题列表](https://cloud.tencent.com/document/product/614/56454)获取日志主题Id。
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`
}

func (r *DescribePartitionsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribePartitionsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TopicId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribePartitionsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribePartitionsResponseParams struct {
	// 分区列表
	Partitions []*PartitionInfo `json:"Partitions,omitnil,omitempty" name:"Partitions"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribePartitionsResponse struct {
	*tchttp.BaseResponse
	Response *DescribePartitionsResponseParams `json:"Response"`
}

func (r *DescribePartitionsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribePartitionsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRebuildIndexTasksRequestParams struct {
	// <p>日志主题ID</p>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>索引重建任务ID</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>索引重建任务状态，不填返回所有状态任务列表，多种状态之间用逗号分隔。</p><p>枚举值：</p><ul><li>0： 索引重建任务已创建</li><li>1： 正在创建索引重建资源</li><li>2： 已创建索引重建资源</li><li>3： 重建中</li><li>4： 暂停</li><li>5： 重建完成</li><li>6： 重建成功（可检索）</li><li>7： 重建失败</li><li>8： 任务取消</li><li>9： 元数据和索引已删除</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>分页的偏移量，默认值为0。</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>分页单页限制数目，默认值为10，最大值20。</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeRebuildIndexTasksRequest struct {
	*tchttp.BaseRequest
	
	// <p>日志主题ID</p>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>索引重建任务ID</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>索引重建任务状态，不填返回所有状态任务列表，多种状态之间用逗号分隔。</p><p>枚举值：</p><ul><li>0： 索引重建任务已创建</li><li>1： 正在创建索引重建资源</li><li>2： 已创建索引重建资源</li><li>3： 重建中</li><li>4： 暂停</li><li>5： 重建完成</li><li>6： 重建成功（可检索）</li><li>7： 重建失败</li><li>8： 任务取消</li><li>9： 元数据和索引已删除</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>分页的偏移量，默认值为0。</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>分页单页限制数目，默认值为10，最大值20。</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeRebuildIndexTasksRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRebuildIndexTasksRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TopicId")
	delete(f, "TaskId")
	delete(f, "Status")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeRebuildIndexTasksRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRebuildIndexTasksResponseParams struct {
	// <p>索引重建任务列表</p>
	RebuildTasks []*RebuildIndexTaskInfo `json:"RebuildTasks,omitnil,omitempty" name:"RebuildTasks"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeRebuildIndexTasksResponse struct {
	*tchttp.BaseResponse
	Response *DescribeRebuildIndexTasksResponseParams `json:"Response"`
}

func (r *DescribeRebuildIndexTasksResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRebuildIndexTasksResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRecordingRuleTaskRequestParams struct {
	// <p>源指标主题id</p>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>分页的偏移量，默认值为0。</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>分页单页限制数目，默认值为20，最大值100。</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <li>yamlId【关联yaml配置ID】进行过滤，模糊匹配。类型：String。必选：否</li> <li>taskName按照【任务名称】进行过滤，模糊匹配。类型：String。必选：否</li> <li>taskId按照【任务ID】进行过滤，模糊匹配。类型：String。必选：否</li>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

type DescribeRecordingRuleTaskRequest struct {
	*tchttp.BaseRequest
	
	// <p>源指标主题id</p>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>分页的偏移量，默认值为0。</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>分页单页限制数目，默认值为20，最大值100。</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <li>yamlId【关联yaml配置ID】进行过滤，模糊匹配。类型：String。必选：否</li> <li>taskName按照【任务名称】进行过滤，模糊匹配。类型：String。必选：否</li> <li>taskId按照【任务ID】进行过滤，模糊匹配。类型：String。必选：否</li>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

func (r *DescribeRecordingRuleTaskRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRecordingRuleTaskRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TopicId")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Filters")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeRecordingRuleTaskRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRecordingRuleTaskResponseParams struct {
	// <p>RecordingRule任务列表信息</p>
	RecordingRuleTaskInfos []*RecordingRuleTaskInfo `json:"RecordingRuleTaskInfos,omitnil,omitempty" name:"RecordingRuleTaskInfos"`

	// <p>任务总条数</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeRecordingRuleTaskResponse struct {
	*tchttp.BaseResponse
	Response *DescribeRecordingRuleTaskResponseParams `json:"Response"`
}

func (r *DescribeRecordingRuleTaskResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRecordingRuleTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRecordingRuleYamlTaskRequestParams struct {
	// <p>源指标主题id</p>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>分页的偏移量，默认值为0。</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>分页单页限制数目，默认值为20，最大值100。</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <li>yamlConfigName【配置文件名称】进行过滤，模糊匹配。类型：String。必选：否</li> <li>yamlId按照【yamlID】进行过滤，模糊匹配。类型：String。必选：否</li>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

type DescribeRecordingRuleYamlTaskRequest struct {
	*tchttp.BaseRequest
	
	// <p>源指标主题id</p>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>分页的偏移量，默认值为0。</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>分页单页限制数目，默认值为20，最大值100。</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <li>yamlConfigName【配置文件名称】进行过滤，模糊匹配。类型：String。必选：否</li> <li>yamlId按照【yamlID】进行过滤，模糊匹配。类型：String。必选：否</li>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

func (r *DescribeRecordingRuleYamlTaskRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRecordingRuleYamlTaskRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TopicId")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Filters")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeRecordingRuleYamlTaskRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRecordingRuleYamlTaskResponseParams struct {
	// <p>RecordingRule任务列表信息</p>
	RecordingRuleYamlTaskInfos []*RecordingRuleYamlTaskInfo `json:"RecordingRuleYamlTaskInfos,omitnil,omitempty" name:"RecordingRuleYamlTaskInfos"`

	// <p>任务总条数</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeRecordingRuleYamlTaskResponse struct {
	*tchttp.BaseResponse
	Response *DescribeRecordingRuleYamlTaskResponseParams `json:"Response"`
}

func (r *DescribeRecordingRuleYamlTaskResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRecordingRuleYamlTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRemoteWriteTasksRequestParams struct {
	// - taskId
	// 按照【任务ID】进行过滤。
	// 类型：String
	// 必选：否
	// 
	// - topicId
	// 按照【日志主题】进行过滤。
	// 类型：String
	// 必选：否
	// 
	// - taskStatus
	// 按照【任务运行状态】进行过滤。 支持`1`：运行中，`2`：停止，`3`：异常
	// 类型：String
	// 必选：否
	// 
	// - name
	// 按照【任务名称】进行模糊过滤。 
	// 类型：String
	// 必选：否
	// 
	// 
	// 每次请求的Filters的上限为10，Filter.Values的上限为10。
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 分页的偏移量，默认值为0。
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页单页限制数目，默认值为20，最大值100。	
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeRemoteWriteTasksRequest struct {
	*tchttp.BaseRequest
	
	// - taskId
	// 按照【任务ID】进行过滤。
	// 类型：String
	// 必选：否
	// 
	// - topicId
	// 按照【日志主题】进行过滤。
	// 类型：String
	// 必选：否
	// 
	// - taskStatus
	// 按照【任务运行状态】进行过滤。 支持`1`：运行中，`2`：停止，`3`：异常
	// 类型：String
	// 必选：否
	// 
	// - name
	// 按照【任务名称】进行模糊过滤。 
	// 类型：String
	// 必选：否
	// 
	// 
	// 每次请求的Filters的上限为10，Filter.Values的上限为10。
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 分页的偏移量，默认值为0。
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页单页限制数目，默认值为20，最大值100。	
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeRemoteWriteTasksRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRemoteWriteTasksRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeRemoteWriteTasksRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRemoteWriteTasksResponseParams struct {
	// RemoteWrite 信息列表
	Infos []*RemoteWriteInfo `json:"Infos,omitnil,omitempty" name:"Infos"`

	// RemoteWrite信息总条数
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeRemoteWriteTasksResponse struct {
	*tchttp.BaseResponse
	Response *DescribeRemoteWriteTasksResponseParams `json:"Response"`
}

func (r *DescribeRemoteWriteTasksResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRemoteWriteTasksResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeResourceGraphDetailRequestParams struct {
	// <p>资源图谱id</p>
	ResourceGraphId *string `json:"ResourceGraphId,omitnil,omitempty" name:"ResourceGraphId"`
}

type DescribeResourceGraphDetailRequest struct {
	*tchttp.BaseRequest
	
	// <p>资源图谱id</p>
	ResourceGraphId *string `json:"ResourceGraphId,omitnil,omitempty" name:"ResourceGraphId"`
}

func (r *DescribeResourceGraphDetailRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeResourceGraphDetailRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ResourceGraphId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeResourceGraphDetailRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeResourceGraphDetailResponseParams struct {
	// <p>资源图谱详情信息</p>
	ResourceGraphDetailInfo *ResourceGraphDetailInfo `json:"ResourceGraphDetailInfo,omitnil,omitempty" name:"ResourceGraphDetailInfo"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeResourceGraphDetailResponse struct {
	*tchttp.BaseResponse
	Response *DescribeResourceGraphDetailResponseParams `json:"Response"`
}

func (r *DescribeResourceGraphDetailResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeResourceGraphDetailResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeResourceGraphEntitiesRequestParams struct {
	// <p>资源图谱id</p>
	ResourceGraphId *string `json:"ResourceGraphId,omitnil,omitempty" name:"ResourceGraphId"`

	// <ul><li>Product 按【产品分组】精确匹配，可用参数：all / business_service / tke / cdb / redis / mongodb 。类型：String。必选：否</li><li>EntityClassName 按【实体类型】精确匹配，可用参数：all / app.service.application / tc.tke.cluster / tc.tkex.project / tc.cdb.instance / tc.redis.instance / tc.mongodb.instance / k8s.cluster / k8s.namespace / k8s.node / k8s.pod / k8s.ip / k8s.service / k8s.deployment / k8s.statefulset / k8s.statefulsetplus / k8s.daemonset / k8s.storageclass / k8s.persistentvolume / k8s.persistentvolumeclaim / k8s.secret。类型：String。必选：否</li><li>Name 按【实体名称】模糊匹配。类型：String。必选：否</li><li>ResourceId 按 【实体资源id】精确匹配。类型：String。必选：否</li></ul><p>注意：每次请求的 Filters 上限 10。</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>查询偏移</p>
	NextCursor *string `json:"NextCursor,omitnil,omitempty" name:"NextCursor"`

	// <p>分页单页数量，默认 20，最大 100</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>查询开始时间</p><p>单位：毫秒</p>
	FromTime *uint64 `json:"FromTime,omitnil,omitempty" name:"FromTime"`

	// <p>查询结束时间</p><p>单位：毫秒</p>
	ToTime *uint64 `json:"ToTime,omitnil,omitempty" name:"ToTime"`
}

type DescribeResourceGraphEntitiesRequest struct {
	*tchttp.BaseRequest
	
	// <p>资源图谱id</p>
	ResourceGraphId *string `json:"ResourceGraphId,omitnil,omitempty" name:"ResourceGraphId"`

	// <ul><li>Product 按【产品分组】精确匹配，可用参数：all / business_service / tke / cdb / redis / mongodb 。类型：String。必选：否</li><li>EntityClassName 按【实体类型】精确匹配，可用参数：all / app.service.application / tc.tke.cluster / tc.tkex.project / tc.cdb.instance / tc.redis.instance / tc.mongodb.instance / k8s.cluster / k8s.namespace / k8s.node / k8s.pod / k8s.ip / k8s.service / k8s.deployment / k8s.statefulset / k8s.statefulsetplus / k8s.daemonset / k8s.storageclass / k8s.persistentvolume / k8s.persistentvolumeclaim / k8s.secret。类型：String。必选：否</li><li>Name 按【实体名称】模糊匹配。类型：String。必选：否</li><li>ResourceId 按 【实体资源id】精确匹配。类型：String。必选：否</li></ul><p>注意：每次请求的 Filters 上限 10。</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>查询偏移</p>
	NextCursor *string `json:"NextCursor,omitnil,omitempty" name:"NextCursor"`

	// <p>分页单页数量，默认 20，最大 100</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>查询开始时间</p><p>单位：毫秒</p>
	FromTime *uint64 `json:"FromTime,omitnil,omitempty" name:"FromTime"`

	// <p>查询结束时间</p><p>单位：毫秒</p>
	ToTime *uint64 `json:"ToTime,omitnil,omitempty" name:"ToTime"`
}

func (r *DescribeResourceGraphEntitiesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeResourceGraphEntitiesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ResourceGraphId")
	delete(f, "Filters")
	delete(f, "NextCursor")
	delete(f, "Limit")
	delete(f, "FromTime")
	delete(f, "ToTime")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeResourceGraphEntitiesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeResourceGraphEntitiesResponseParams struct {
	// <p>实体列表</p>
	EntityInfos []*EntityInfo `json:"EntityInfos,omitnil,omitempty" name:"EntityInfos"`

	// <p>是否还有下一页</p><p>枚举值：</p><ul><li>0： 没有下一页</li><li>1： 还有下一页</li></ul>
	HasMore *uint64 `json:"HasMore,omitnil,omitempty" name:"HasMore"`

	// <p>分页的游标，有值则下次分页请求原样带上，无值则表示无下一页</p>
	NextCursor *string `json:"NextCursor,omitnil,omitempty" name:"NextCursor"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeResourceGraphEntitiesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeResourceGraphEntitiesResponseParams `json:"Response"`
}

func (r *DescribeResourceGraphEntitiesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeResourceGraphEntitiesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeResourceGraphEntityDependencyRequestParams struct {
	// <p>资源图谱id</p>
	ResourceGraphId *string `json:"ResourceGraphId,omitnil,omitempty" name:"ResourceGraphId"`

	// <p>实体id</p>
	EntityId *string `json:"EntityId,omitnil,omitempty" name:"EntityId"`

	// <p>距离Entity的深度</p>
	Depth *int64 `json:"Depth,omitnil,omitempty" name:"Depth"`

	// <p>返回数量</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>查询范围-开始时间</p><p>单位：毫秒</p>
	FromTime *uint64 `json:"FromTime,omitnil,omitempty" name:"FromTime"`

	// <p>查询范围-结束时间</p><p>单位：毫秒</p>
	ToTime *uint64 `json:"ToTime,omitnil,omitempty" name:"ToTime"`
}

type DescribeResourceGraphEntityDependencyRequest struct {
	*tchttp.BaseRequest
	
	// <p>资源图谱id</p>
	ResourceGraphId *string `json:"ResourceGraphId,omitnil,omitempty" name:"ResourceGraphId"`

	// <p>实体id</p>
	EntityId *string `json:"EntityId,omitnil,omitempty" name:"EntityId"`

	// <p>距离Entity的深度</p>
	Depth *int64 `json:"Depth,omitnil,omitempty" name:"Depth"`

	// <p>返回数量</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>查询范围-开始时间</p><p>单位：毫秒</p>
	FromTime *uint64 `json:"FromTime,omitnil,omitempty" name:"FromTime"`

	// <p>查询范围-结束时间</p><p>单位：毫秒</p>
	ToTime *uint64 `json:"ToTime,omitnil,omitempty" name:"ToTime"`
}

func (r *DescribeResourceGraphEntityDependencyRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeResourceGraphEntityDependencyRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ResourceGraphId")
	delete(f, "EntityId")
	delete(f, "Depth")
	delete(f, "Limit")
	delete(f, "FromTime")
	delete(f, "ToTime")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeResourceGraphEntityDependencyRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeResourceGraphEntityDependencyResponseParams struct {
	// <p>拓扑图（节点 + 边）</p>
	Topology *DependencyTopology `json:"Topology,omitnil,omitempty" name:"Topology"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeResourceGraphEntityDependencyResponse struct {
	*tchttp.BaseResponse
	Response *DescribeResourceGraphEntityDependencyResponseParams `json:"Response"`
}

func (r *DescribeResourceGraphEntityDependencyResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeResourceGraphEntityDependencyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeResourceGraphEntityDetailRequestParams struct {
	// <p>实体 ID</p>
	EntityId *string `json:"EntityId,omitnil,omitempty" name:"EntityId"`

	// <p>资源图谱id</p>
	ResourceGraphId *string `json:"ResourceGraphId,omitnil,omitempty" name:"ResourceGraphId"`

	// <p>查询范围-开始时间</p><p>单位：毫秒</p>
	FromTime *uint64 `json:"FromTime,omitnil,omitempty" name:"FromTime"`

	// <p>查询范围-结束时间</p><p>单位：毫秒</p>
	ToTime *uint64 `json:"ToTime,omitnil,omitempty" name:"ToTime"`
}

type DescribeResourceGraphEntityDetailRequest struct {
	*tchttp.BaseRequest
	
	// <p>实体 ID</p>
	EntityId *string `json:"EntityId,omitnil,omitempty" name:"EntityId"`

	// <p>资源图谱id</p>
	ResourceGraphId *string `json:"ResourceGraphId,omitnil,omitempty" name:"ResourceGraphId"`

	// <p>查询范围-开始时间</p><p>单位：毫秒</p>
	FromTime *uint64 `json:"FromTime,omitnil,omitempty" name:"FromTime"`

	// <p>查询范围-结束时间</p><p>单位：毫秒</p>
	ToTime *uint64 `json:"ToTime,omitnil,omitempty" name:"ToTime"`
}

func (r *DescribeResourceGraphEntityDetailRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeResourceGraphEntityDetailRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "EntityId")
	delete(f, "ResourceGraphId")
	delete(f, "FromTime")
	delete(f, "ToTime")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeResourceGraphEntityDetailRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeResourceGraphEntityDetailResponseParams struct {
	// <p>实体信息</p>
	EntityInfo *EntityInfo `json:"EntityInfo,omitnil,omitempty" name:"EntityInfo"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeResourceGraphEntityDetailResponse struct {
	*tchttp.BaseResponse
	Response *DescribeResourceGraphEntityDetailResponseParams `json:"Response"`
}

func (r *DescribeResourceGraphEntityDetailResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeResourceGraphEntityDetailResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeResourceGraphFailureDetailRequestParams struct {
	// <p>资源图谱id</p>
	ResourceGraphId *string `json:"ResourceGraphId,omitnil,omitempty" name:"ResourceGraphId"`
}

type DescribeResourceGraphFailureDetailRequest struct {
	*tchttp.BaseRequest
	
	// <p>资源图谱id</p>
	ResourceGraphId *string `json:"ResourceGraphId,omitnil,omitempty" name:"ResourceGraphId"`
}

func (r *DescribeResourceGraphFailureDetailRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeResourceGraphFailureDetailRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ResourceGraphId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeResourceGraphFailureDetailRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeResourceGraphFailureDetailResponseParams struct {
	// <p>失败详情信息</p>
	ErrorMessage *string `json:"ErrorMessage,omitnil,omitempty" name:"ErrorMessage"`

	// <p>最近一次失败时间</p><p>单位：秒</p>
	LastFailedTime *int64 `json:"LastFailedTime,omitnil,omitempty" name:"LastFailedTime"`

	// <p>重试次数</p>
	RetryCount *int64 `json:"RetryCount,omitnil,omitempty" name:"RetryCount"`

	// <p>首次失败时间</p><p>单位：秒</p>
	FirstFailedAt *int64 `json:"FirstFailedAt,omitnil,omitempty" name:"FirstFailedAt"`

	// <p>引起失败的操作</p>
	Operation *string `json:"Operation,omitnil,omitempty" name:"Operation"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeResourceGraphFailureDetailResponse struct {
	*tchttp.BaseResponse
	Response *DescribeResourceGraphFailureDetailResponseParams `json:"Response"`
}

func (r *DescribeResourceGraphFailureDetailResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeResourceGraphFailureDetailResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeResourceGraphIngestTaskFailureDetailRequestParams struct {
	// <p>资源图谱id</p>
	ResourceGraphId *string `json:"ResourceGraphId,omitnil,omitempty" name:"ResourceGraphId"`

	// <p>接入任务id</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`
}

type DescribeResourceGraphIngestTaskFailureDetailRequest struct {
	*tchttp.BaseRequest
	
	// <p>资源图谱id</p>
	ResourceGraphId *string `json:"ResourceGraphId,omitnil,omitempty" name:"ResourceGraphId"`

	// <p>接入任务id</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`
}

func (r *DescribeResourceGraphIngestTaskFailureDetailRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeResourceGraphIngestTaskFailureDetailRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ResourceGraphId")
	delete(f, "TaskId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeResourceGraphIngestTaskFailureDetailRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeResourceGraphIngestTaskFailureDetailResponseParams struct {
	// <p>接入任务报错信息详情</p>
	ErrorMessage *string `json:"ErrorMessage,omitnil,omitempty" name:"ErrorMessage"`

	// <p>最近一次失败时间</p><p>单位：秒</p>
	LastFailedTime *int64 `json:"LastFailedTime,omitnil,omitempty" name:"LastFailedTime"`

	// <p>重试次数</p>
	RetryCount *int64 `json:"RetryCount,omitnil,omitempty" name:"RetryCount"`

	// <p>第一次失败时间</p><p>单位：秒</p>
	FirstFailedAt *int64 `json:"FirstFailedAt,omitnil,omitempty" name:"FirstFailedAt"`

	// <p>引起失败的操作</p>
	Operation *string `json:"Operation,omitnil,omitempty" name:"Operation"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeResourceGraphIngestTaskFailureDetailResponse struct {
	*tchttp.BaseResponse
	Response *DescribeResourceGraphIngestTaskFailureDetailResponseParams `json:"Response"`
}

func (r *DescribeResourceGraphIngestTaskFailureDetailResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeResourceGraphIngestTaskFailureDetailResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeResourceGraphProductIngestTaskDetailRequestParams struct {
	// <p>资源图谱id</p>
	ResourceGraphId *string `json:"ResourceGraphId,omitnil,omitempty" name:"ResourceGraphId"`

	// <p>接入任务id</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`
}

type DescribeResourceGraphProductIngestTaskDetailRequest struct {
	*tchttp.BaseRequest
	
	// <p>资源图谱id</p>
	ResourceGraphId *string `json:"ResourceGraphId,omitnil,omitempty" name:"ResourceGraphId"`

	// <p>接入任务id</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`
}

func (r *DescribeResourceGraphProductIngestTaskDetailRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeResourceGraphProductIngestTaskDetailRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ResourceGraphId")
	delete(f, "TaskId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeResourceGraphProductIngestTaskDetailRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeResourceGraphProductIngestTaskDetailResponseParams struct {
	// <p>接入任务详情</p>
	ProductIngestTaskDetail *ProductIngestTaskDetail `json:"ProductIngestTaskDetail,omitnil,omitempty" name:"ProductIngestTaskDetail"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeResourceGraphProductIngestTaskDetailResponse struct {
	*tchttp.BaseResponse
	Response *DescribeResourceGraphProductIngestTaskDetailResponseParams `json:"Response"`
}

func (r *DescribeResourceGraphProductIngestTaskDetailResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeResourceGraphProductIngestTaskDetailResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeResourceGraphProductIngestTaskListRequestParams struct {
	// <p>资源图谱id</p>
	ResourceGraphId *string `json:"ResourceGraphId,omitnil,omitempty" name:"ResourceGraphId"`

	// <p>过滤条件</p><ul><li>taskId 按照【接入任务id】进行过滤，默认为模糊匹配。类型：String。必选：否 </li><li>product 按照【接入产品】进行过滤，默认为模糊匹配。类型：String。必选：否 </li><li>name 按照【接入任务名称】进行过滤，默认为模糊匹配。类型：String。必选：否 </li><li>status 按照【接入任务状态】进行过滤。类型：int。必选：否 ；0：初始化中；1：已接入；2：接入失败；3：删除中；5：删除失败<br>注意：每次请求的 Filters 的上限为10，Filter.Values 的上限为100。</li></ul>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>分页偏移量，默认 0</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>分页单页数量，默认 20，最大 100</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeResourceGraphProductIngestTaskListRequest struct {
	*tchttp.BaseRequest
	
	// <p>资源图谱id</p>
	ResourceGraphId *string `json:"ResourceGraphId,omitnil,omitempty" name:"ResourceGraphId"`

	// <p>过滤条件</p><ul><li>taskId 按照【接入任务id】进行过滤，默认为模糊匹配。类型：String。必选：否 </li><li>product 按照【接入产品】进行过滤，默认为模糊匹配。类型：String。必选：否 </li><li>name 按照【接入任务名称】进行过滤，默认为模糊匹配。类型：String。必选：否 </li><li>status 按照【接入任务状态】进行过滤。类型：int。必选：否 ；0：初始化中；1：已接入；2：接入失败；3：删除中；5：删除失败<br>注意：每次请求的 Filters 的上限为10，Filter.Values 的上限为100。</li></ul>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>分页偏移量，默认 0</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>分页单页数量，默认 20，最大 100</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeResourceGraphProductIngestTaskListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeResourceGraphProductIngestTaskListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ResourceGraphId")
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeResourceGraphProductIngestTaskListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeResourceGraphProductIngestTaskListResponseParams struct {
	// <p>接入任务列表</p>
	ProductIngestTaskItems []*ProductIngestTaskItem `json:"ProductIngestTaskItems,omitnil,omitempty" name:"ProductIngestTaskItems"`

	// <p>筛选后总数</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeResourceGraphProductIngestTaskListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeResourceGraphProductIngestTaskListResponseParams `json:"Response"`
}

func (r *DescribeResourceGraphProductIngestTaskListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeResourceGraphProductIngestTaskListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeResourceGraphTkeClusterStatusRequestParams struct {
	// <p>待检测的tke集群id</p>
	ClusterIds []*string `json:"ClusterIds,omitnil,omitempty" name:"ClusterIds"`
}

type DescribeResourceGraphTkeClusterStatusRequest struct {
	*tchttp.BaseRequest
	
	// <p>待检测的tke集群id</p>
	ClusterIds []*string `json:"ClusterIds,omitnil,omitempty" name:"ClusterIds"`
}

func (r *DescribeResourceGraphTkeClusterStatusRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeResourceGraphTkeClusterStatusRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ClusterIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeResourceGraphTkeClusterStatusRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeResourceGraphTkeClusterStatusResponseParams struct {
	// <p>已接入的tke集群信息</p>
	ConnectedClusterInfos []*ResourceGraphTkeClusterInfo `json:"ConnectedClusterInfos,omitnil,omitempty" name:"ConnectedClusterInfos"`

	// <p>未接入的tke集群id</p>
	UnconnectedClusterIds []*string `json:"UnconnectedClusterIds,omitnil,omitempty" name:"UnconnectedClusterIds"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeResourceGraphTkeClusterStatusResponse struct {
	*tchttp.BaseResponse
	Response *DescribeResourceGraphTkeClusterStatusResponseParams `json:"Response"`
}

func (r *DescribeResourceGraphTkeClusterStatusResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeResourceGraphTkeClusterStatusResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeResourceGraphsRequestParams struct {
	// <ul><li>ResourceGraphId 按【资源图谱 ID】精确匹配。类型：String。必选：否</li><li>Name 按【资源图谱名称】模糊匹配。类型：String。必选：否</li><li>Status 按【状态】模糊匹配。类型：int。必选：否；0：初始化中；1：就绪；2：创建失败；3：删除中；5：删除失败</li><li>tagKey 按照【标签键】进行过滤。类型：String。必选：否</li><li>tag:tagKey 按照【标签键值对】进行过滤。tagKey 使用具体的标签键进行替换，例如 tag:exampleKey。类型：String。必选：否</li></ul>注意：每次请求的 Filters 上限 10，Filter.Values 上限 100。
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>分页偏移量</p><p>默认值：0</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>分页单页数量</p><p>取值范围：[0, 100]</p><p>默认值：20</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeResourceGraphsRequest struct {
	*tchttp.BaseRequest
	
	// <ul><li>ResourceGraphId 按【资源图谱 ID】精确匹配。类型：String。必选：否</li><li>Name 按【资源图谱名称】模糊匹配。类型：String。必选：否</li><li>Status 按【状态】模糊匹配。类型：int。必选：否；0：初始化中；1：就绪；2：创建失败；3：删除中；5：删除失败</li><li>tagKey 按照【标签键】进行过滤。类型：String。必选：否</li><li>tag:tagKey 按照【标签键值对】进行过滤。tagKey 使用具体的标签键进行替换，例如 tag:exampleKey。类型：String。必选：否</li></ul>注意：每次请求的 Filters 上限 10，Filter.Values 上限 100。
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>分页偏移量</p><p>默认值：0</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>分页单页数量</p><p>取值范围：[0, 100]</p><p>默认值：20</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeResourceGraphsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeResourceGraphsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeResourceGraphsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeResourceGraphsResponseParams struct {
	// <p>资源图谱信息</p>
	ResourceGraphInfos []*ResourceGraphInfo `json:"ResourceGraphInfos,omitnil,omitempty" name:"ResourceGraphInfos"`

	// <p>总数</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeResourceGraphsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeResourceGraphsResponseParams `json:"Response"`
}

func (r *DescribeResourceGraphsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeResourceGraphsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeS3RechargesRequestParams struct {
	// <p>日志主题Id。</p><ul><li>通过<a href="https://cloud.tencent.com/document/api/614/56454">获取日志主题列表</a>获取日志主题Id。</li></ul>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <ul><li>name 按照【主题名称】进行过滤，默认为模糊匹配，可使用 PreciseSearch 参数设置为精确匹配。类型：String。必选：否</li><li>bucket 按照【S3 存储桶名称】进行过滤。类型：String。必选：否</li><li>status 按照【任务状态】进行过滤，支持0:已创建, 1:运行中, 2:已停止, 3:已完成, 4:运行失败。 类型：String。必选：否</li><li>enable 按照【启用状态】进行过滤，支持0:暂停，1:启用。类型：String。必选：否</li></ul><p>注意：每次请求的 Filters 的上限为10，Filter.Values 的上限为10。</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>分页的偏移量，默认值为0。</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>分页单页限制数目，默认值为20，最大值100。</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeS3RechargesRequest struct {
	*tchttp.BaseRequest
	
	// <p>日志主题Id。</p><ul><li>通过<a href="https://cloud.tencent.com/document/api/614/56454">获取日志主题列表</a>获取日志主题Id。</li></ul>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <ul><li>name 按照【主题名称】进行过滤，默认为模糊匹配，可使用 PreciseSearch 参数设置为精确匹配。类型：String。必选：否</li><li>bucket 按照【S3 存储桶名称】进行过滤。类型：String。必选：否</li><li>status 按照【任务状态】进行过滤，支持0:已创建, 1:运行中, 2:已停止, 3:已完成, 4:运行失败。 类型：String。必选：否</li><li>enable 按照【启用状态】进行过滤，支持0:暂停，1:启用。类型：String。必选：否</li></ul><p>注意：每次请求的 Filters 的上限为10，Filter.Values 的上限为10。</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>分页的偏移量，默认值为0。</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>分页单页限制数目，默认值为20，最大值100。</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeS3RechargesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeS3RechargesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TopicId")
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeS3RechargesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeS3RechargesResponseParams struct {
	// <p>S3导入任务配置列表</p>
	Infos []*S3RechargeInfo `json:"Infos,omitnil,omitempty" name:"Infos"`

	// <p>任务总数</p>
	Total *uint64 `json:"Total,omitnil,omitempty" name:"Total"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeS3RechargesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeS3RechargesResponseParams `json:"Response"`
}

func (r *DescribeS3RechargesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeS3RechargesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeScheduledSqlInfoRequestParams struct {
	// 分页的偏移量，默认值为0。
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页单页限制数目，默认值为20，最大值100。
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 任务名称。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 任务id。
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// - srcTopicName按照【源日志主题名称】进行过滤，模糊匹配。类型：String。必选：否。示例：业务日志主题1 ，通过 [获取日志主题列表](https://cloud.tencent.com/document/product/614/56454) 获取日志主题名称。
	// - dstTopicName按照【目标日志主题名称】进行过滤，模糊匹配。类型：String。必选：否。示例：业务日志主题 2，通过 [获取日志主题列表](https://cloud.tencent.com/document/product/614/56454) 获取日志主题名称。
	// - srcTopicId按照【源日志主题ID】进行过滤。类型：String。必选：否。示例：a4478687-2382-4486-9692-de7986350f6b ，通过 [获取日志主题列表](https://cloud.tencent.com/document/product/614/56454) 获取日志主题id。
	// - dstTopicId按照【目标日志主题ID】进行过滤。类型：String。必选：否。示例：bd4d3375-d72a-4cd2-988d-d8eda2bd62b0，通过 [获取日志主题列表](https://cloud.tencent.com/document/product/614/56454) 获取日志主题id。
	// - bizType按照【主题类型】进行过滤，0：日志主题；1：指标主题。类型：String。必选：否
	// - status按照【任务状态】进行过滤，1：运行；2：停止；3：异常。类型：String。必选：否
	// - taskName按照【任务名称】进行过滤，模糊匹配。类型：String。必选：否。示例：metricTask ，通过 [获取定时SQL分析任务列表](https://cloud.tencent.com/document/product/614/95519) 获取任务名称。
	// - taskId按照【任务ID】进行过滤，模糊匹配。类型：String。必选：否。示例：9c64f9c1-a14e-4b59-b074-5b73cac3dd66 ，通过 [获取定时SQL分析任务列表](https://cloud.tencent.com/document/product/614/95519) 获取任务id。
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

type DescribeScheduledSqlInfoRequest struct {
	*tchttp.BaseRequest
	
	// 分页的偏移量，默认值为0。
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页单页限制数目，默认值为20，最大值100。
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 任务名称。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 任务id。
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// - srcTopicName按照【源日志主题名称】进行过滤，模糊匹配。类型：String。必选：否。示例：业务日志主题1 ，通过 [获取日志主题列表](https://cloud.tencent.com/document/product/614/56454) 获取日志主题名称。
	// - dstTopicName按照【目标日志主题名称】进行过滤，模糊匹配。类型：String。必选：否。示例：业务日志主题 2，通过 [获取日志主题列表](https://cloud.tencent.com/document/product/614/56454) 获取日志主题名称。
	// - srcTopicId按照【源日志主题ID】进行过滤。类型：String。必选：否。示例：a4478687-2382-4486-9692-de7986350f6b ，通过 [获取日志主题列表](https://cloud.tencent.com/document/product/614/56454) 获取日志主题id。
	// - dstTopicId按照【目标日志主题ID】进行过滤。类型：String。必选：否。示例：bd4d3375-d72a-4cd2-988d-d8eda2bd62b0，通过 [获取日志主题列表](https://cloud.tencent.com/document/product/614/56454) 获取日志主题id。
	// - bizType按照【主题类型】进行过滤，0：日志主题；1：指标主题。类型：String。必选：否
	// - status按照【任务状态】进行过滤，1：运行；2：停止；3：异常。类型：String。必选：否
	// - taskName按照【任务名称】进行过滤，模糊匹配。类型：String。必选：否。示例：metricTask ，通过 [获取定时SQL分析任务列表](https://cloud.tencent.com/document/product/614/95519) 获取任务名称。
	// - taskId按照【任务ID】进行过滤，模糊匹配。类型：String。必选：否。示例：9c64f9c1-a14e-4b59-b074-5b73cac3dd66 ，通过 [获取定时SQL分析任务列表](https://cloud.tencent.com/document/product/614/95519) 获取任务id。
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

func (r *DescribeScheduledSqlInfoRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeScheduledSqlInfoRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Name")
	delete(f, "TaskId")
	delete(f, "Filters")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeScheduledSqlInfoRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeScheduledSqlInfoResponseParams struct {
	// ScheduledSQL任务列表信息
	ScheduledSqlTaskInfos []*ScheduledSqlTaskInfo `json:"ScheduledSqlTaskInfos,omitnil,omitempty" name:"ScheduledSqlTaskInfos"`

	// 任务总次数
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeScheduledSqlInfoResponse struct {
	*tchttp.BaseResponse
	Response *DescribeScheduledSqlInfoResponseParams `json:"Response"`
}

func (r *DescribeScheduledSqlInfoResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeScheduledSqlInfoResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSearchViewsRequestParams struct {
	// <ul><li>viewId 按照【视图ID】进行过滤。 类型：String 必选：否  </li><li>viewName 按照【视图名称】进行过滤。 类型：String 必选：否  </li><li>logsetId 按照【日志集ID】进行过滤。 类型：String 必选：否<br>每次请求的Filters的上限为10，Filter.Values的上限为10。</li></ul>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>分页的偏移量，默认值为0。</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>分页单页限制数目，默认值为20，最大值100。</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeSearchViewsRequest struct {
	*tchttp.BaseRequest
	
	// <ul><li>viewId 按照【视图ID】进行过滤。 类型：String 必选：否  </li><li>viewName 按照【视图名称】进行过滤。 类型：String 必选：否  </li><li>logsetId 按照【日志集ID】进行过滤。 类型：String 必选：否<br>每次请求的Filters的上限为10，Filter.Values的上限为10。</li></ul>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>分页的偏移量，默认值为0。</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>分页单页限制数目，默认值为20，最大值100。</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeSearchViewsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSearchViewsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeSearchViewsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSearchViewsResponseParams struct {
	// <p>查询视图详细信息</p>
	Infos []*SearchViewInfo `json:"Infos,omitnil,omitempty" name:"Infos"`

	// <p>符合条件的任务总数。</p>
	Total *uint64 `json:"Total,omitnil,omitempty" name:"Total"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeSearchViewsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeSearchViewsResponseParams `json:"Response"`
}

func (r *DescribeSearchViewsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSearchViewsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeShipperTasksRequestParams struct {
	// 投递规则Id。
	// 
	// - 通过 [获取投递任务列表](https://cloud.tencent.com/document/product/614/58745)获取ShipperId。
	ShipperId *string `json:"ShipperId,omitnil,omitempty" name:"ShipperId"`

	// 查询的开始时间戳，支持最近3天的查询， 毫秒。
	// StartTime必须小于EndTime
	StartTime *int64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 查询的结束时间戳， 毫秒。
	// StartTime必须小于EndTime
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`
}

type DescribeShipperTasksRequest struct {
	*tchttp.BaseRequest
	
	// 投递规则Id。
	// 
	// - 通过 [获取投递任务列表](https://cloud.tencent.com/document/product/614/58745)获取ShipperId。
	ShipperId *string `json:"ShipperId,omitnil,omitempty" name:"ShipperId"`

	// 查询的开始时间戳，支持最近3天的查询， 毫秒。
	// StartTime必须小于EndTime
	StartTime *int64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 查询的结束时间戳， 毫秒。
	// StartTime必须小于EndTime
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`
}

func (r *DescribeShipperTasksRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeShipperTasksRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ShipperId")
	delete(f, "StartTime")
	delete(f, "EndTime")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeShipperTasksRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeShipperTasksResponseParams struct {
	// 投递任务列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	Tasks []*ShipperTaskInfo `json:"Tasks,omitnil,omitempty" name:"Tasks"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeShipperTasksResponse struct {
	*tchttp.BaseResponse
	Response *DescribeShipperTasksResponseParams `json:"Response"`
}

func (r *DescribeShipperTasksResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeShipperTasksResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeShippersRequestParams struct {
	// - shipperName：按照【投递规则名称】进行过滤。
	//     类型：String。
	//     必选：否
	// - shipperId：按照【投递规则ID】进行过滤。
	//     类型：String。
	//     必选：否
	// - topicId：按照【日志主题】进行过滤。
	//     类型：String。
	//     必选：否
	// - taskStatus：按照【任务运行状态】进行过滤。 支持`0`：停止，`1`：运行中，`2`：异常
	//     类型：String
	//     必选：否
	// 
	// 每次请求的Filters的上限为10，Filter.Values的上限为10。
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 分页的偏移量，默认值为0
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页单页的限制数目，默认值为20，最大值100
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 控制Filters相关字段是否为精确匹配。  0: 默认值，shipperName模糊匹配 1: shipperName 精确匹配
	PreciseSearch *uint64 `json:"PreciseSearch,omitnil,omitempty" name:"PreciseSearch"`
}

type DescribeShippersRequest struct {
	*tchttp.BaseRequest
	
	// - shipperName：按照【投递规则名称】进行过滤。
	//     类型：String。
	//     必选：否
	// - shipperId：按照【投递规则ID】进行过滤。
	//     类型：String。
	//     必选：否
	// - topicId：按照【日志主题】进行过滤。
	//     类型：String。
	//     必选：否
	// - taskStatus：按照【任务运行状态】进行过滤。 支持`0`：停止，`1`：运行中，`2`：异常
	//     类型：String
	//     必选：否
	// 
	// 每次请求的Filters的上限为10，Filter.Values的上限为10。
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 分页的偏移量，默认值为0
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页单页的限制数目，默认值为20，最大值100
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 控制Filters相关字段是否为精确匹配。  0: 默认值，shipperName模糊匹配 1: shipperName 精确匹配
	PreciseSearch *uint64 `json:"PreciseSearch,omitnil,omitempty" name:"PreciseSearch"`
}

func (r *DescribeShippersRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeShippersRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "PreciseSearch")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeShippersRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeShippersResponseParams struct {
	// 投递规则列表
	Shippers []*ShipperInfo `json:"Shippers,omitnil,omitempty" name:"Shippers"`

	// 本次查询获取到的总数
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeShippersResponse struct {
	*tchttp.BaseResponse
	Response *DescribeShippersResponseParams `json:"Response"`
}

func (r *DescribeShippersResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeShippersResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSplunkDeliversRequestParams struct {
	// <p>日志主题Id</p><ul><li>通过<a href="https://cloud.tencent.com/document/product/614/56454">获取日志主题列表</a>获取日志主题Id。</li></ul>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <ul><li>taskId 按照【任务id】进行过滤。 类型：String 必选：否  </li><li>name 按照【任务名称】进行过滤。 类型：String 必选：否  </li><li>statusFlag 按照【状态】进行过滤。 类型：String 必选：否<br>每次请求的Filters的上限为10，Filter.Values的上限为10。</li></ul>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>分页的偏移量，默认值为0。</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>分页单页限制数目，默认值为20，最大值100。</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeSplunkDeliversRequest struct {
	*tchttp.BaseRequest
	
	// <p>日志主题Id</p><ul><li>通过<a href="https://cloud.tencent.com/document/product/614/56454">获取日志主题列表</a>获取日志主题Id。</li></ul>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <ul><li>taskId 按照【任务id】进行过滤。 类型：String 必选：否  </li><li>name 按照【任务名称】进行过滤。 类型：String 必选：否  </li><li>statusFlag 按照【状态】进行过滤。 类型：String 必选：否<br>每次请求的Filters的上限为10，Filter.Values的上限为10。</li></ul>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>分页的偏移量，默认值为0。</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>分页单页限制数目，默认值为20，最大值100。</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeSplunkDeliversRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSplunkDeliversRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TopicId")
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeSplunkDeliversRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSplunkDeliversResponseParams struct {
	// <p>Splunk投递任务信息列表</p>
	Infos []*SplunkDeliverInfo `json:"Infos,omitnil,omitempty" name:"Infos"`

	// <p>符合条件的任务总数。</p>
	Total *uint64 `json:"Total,omitnil,omitempty" name:"Total"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeSplunkDeliversResponse struct {
	*tchttp.BaseResponse
	Response *DescribeSplunkDeliversResponseParams `json:"Response"`
}

func (r *DescribeSplunkDeliversResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSplunkDeliversResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSplunkPreviewRequestParams struct {
	// <p>日志主题id。- 通过<a href="https://cloud.tencent.com/document/product/614/56454">获取日志主题列表</a>获取日志主题Id。</p>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>splunk投递任务-元信息</p>
	MetadataInfo *MetadataInfo `json:"MetadataInfo,omitnil,omitempty" name:"MetadataInfo"`

	// <p>splunk投递任务-投递 splunk过滤原始日志语句</p>
	DSLFilter *string `json:"DSLFilter,omitnil,omitempty" name:"DSLFilter"`
}

type DescribeSplunkPreviewRequest struct {
	*tchttp.BaseRequest
	
	// <p>日志主题id。- 通过<a href="https://cloud.tencent.com/document/product/614/56454">获取日志主题列表</a>获取日志主题Id。</p>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>splunk投递任务-元信息</p>
	MetadataInfo *MetadataInfo `json:"MetadataInfo,omitnil,omitempty" name:"MetadataInfo"`

	// <p>splunk投递任务-投递 splunk过滤原始日志语句</p>
	DSLFilter *string `json:"DSLFilter,omitnil,omitempty" name:"DSLFilter"`
}

func (r *DescribeSplunkPreviewRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSplunkPreviewRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TopicId")
	delete(f, "MetadataInfo")
	delete(f, "DSLFilter")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeSplunkPreviewRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSplunkPreviewResponseParams struct {
	// <p>预览结果</p>
	PreviewInfos []*string `json:"PreviewInfos,omitnil,omitempty" name:"PreviewInfos"`

	// <p>数据过滤结果</p>
	FilterStats *FilterStatistics `json:"FilterStats,omitnil,omitempty" name:"FilterStats"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeSplunkPreviewResponse struct {
	*tchttp.BaseResponse
	Response *DescribeSplunkPreviewResponseParams `json:"Response"`
}

func (r *DescribeSplunkPreviewResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSplunkPreviewResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTopicBaseMetricConfigsRequestParams struct {
	// 指标日志主题id。
	// - 通过 [获取日志主题列表](https://cloud.tencent.com/document/product/614/56454) 获取日志主题Id。注意BizType 0:日志主题（默认值）， 1:指标主题
	// - 通过 [创建日志主题](https://cloud.tencent.com/document/product/614/56456) 获取日志主题Id。注意BizType 0:日志主题（默认值）， 1:指标主题
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// groupId按照【机器组id】进行过滤。类型：String  必选：否
	// 每次请求的Filters的上限为10，所有Filter.Values总和上限为100。
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 分页的偏移量，默认值为0。
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页单页限制数目，默认值为20，最大值100。
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeTopicBaseMetricConfigsRequest struct {
	*tchttp.BaseRequest
	
	// 指标日志主题id。
	// - 通过 [获取日志主题列表](https://cloud.tencent.com/document/product/614/56454) 获取日志主题Id。注意BizType 0:日志主题（默认值）， 1:指标主题
	// - 通过 [创建日志主题](https://cloud.tencent.com/document/product/614/56456) 获取日志主题Id。注意BizType 0:日志主题（默认值）， 1:指标主题
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// groupId按照【机器组id】进行过滤。类型：String  必选：否
	// 每次请求的Filters的上限为10，所有Filter.Values总和上限为100。
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 分页的偏移量，默认值为0。
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页单页限制数目，默认值为20，最大值100。
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeTopicBaseMetricConfigsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTopicBaseMetricConfigsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TopicId")
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeTopicBaseMetricConfigsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTopicBaseMetricConfigsResponseParams struct {
	// 总数目
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 指标采集配置列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	Datas []*BaseMetricCollectConfig `json:"Datas,omitnil,omitempty" name:"Datas"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeTopicBaseMetricConfigsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeTopicBaseMetricConfigsResponseParams `json:"Response"`
}

func (r *DescribeTopicBaseMetricConfigsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTopicBaseMetricConfigsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTopicMetricConfigsRequestParams struct {
	// 指标日志主题id。
	// - 通过 [获取日志主题列表](https://cloud.tencent.com/document/product/614/56454) 获取日志主题Id。注意BizType 0:日志主题（默认值）， 1:指标主题
	// - 通过 [创建日志主题](https://cloud.tencent.com/document/product/614/56456) 获取日志主题Id。注意BizType 0:日志主题（默认值）， 1:指标主题
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// configId按照【指标采集配置id】进行过滤。类型：String  必选：否
	// name按照【配置名称】进行过滤。类型：String 必选：否
	// 每次请求的Filters的上限为10，所有Filter.Values总和上限为100。
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 分页的偏移量，默认值为0。
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页单页限制数目，默认值为20，最大值100。
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeTopicMetricConfigsRequest struct {
	*tchttp.BaseRequest
	
	// 指标日志主题id。
	// - 通过 [获取日志主题列表](https://cloud.tencent.com/document/product/614/56454) 获取日志主题Id。注意BizType 0:日志主题（默认值）， 1:指标主题
	// - 通过 [创建日志主题](https://cloud.tencent.com/document/product/614/56456) 获取日志主题Id。注意BizType 0:日志主题（默认值）， 1:指标主题
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// configId按照【指标采集配置id】进行过滤。类型：String  必选：否
	// name按照【配置名称】进行过滤。类型：String 必选：否
	// 每次请求的Filters的上限为10，所有Filter.Values总和上限为100。
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 分页的偏移量，默认值为0。
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页单页限制数目，默认值为20，最大值100。
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeTopicMetricConfigsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTopicMetricConfigsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TopicId")
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeTopicMetricConfigsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTopicMetricConfigsResponseParams struct {
	// 总数目
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 指标采集配置列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	Datas []*MetricCollectConfig `json:"Datas,omitnil,omitempty" name:"Datas"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeTopicMetricConfigsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeTopicMetricConfigsResponseParams `json:"Response"`
}

func (r *DescribeTopicMetricConfigsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTopicMetricConfigsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTopicsRequestParams struct {
	// <ul><li>topicName 按照【主题名称】进行过滤，默认为模糊匹配，可使用 PreciseSearch 参数设置为精确匹配。类型：String。必选：否</li><li>logsetName 按照【日志集名称】进行过滤，默认为模糊匹配，可使用 PreciseSearch 参数设置为精确匹配。类型：String。必选：否</li><li>topicId 按照【主题ID】进行过滤。类型：String。必选：否</li><li>logsetId 按照【日志集ID】进行过滤，可通过调用 <a href="https://cloud.tencent.com/document/product/614/58624">DescribeLogsets</a> 查询已创建的日志集列表或登录控制台进行查看；也可以调用<a href="https://cloud.tencent.com/document/product/614/58626">CreateLogset</a> 创建新的日志集。类型：String。必选：否</li><li>tagKey 按照【标签键】进行过滤。类型：String。必选：否</li><li>tag:tagKey 按照【标签键值对】进行过滤。tagKey 使用具体的标签键进行替换，例如 tag:exampleKey。类型：String。必选：否</li><li>storageType 按照【主题的存储类型】进行过滤。可选值 hot（标准存储），cold（低频存储）类型：String。必选：否</li></ul>注意：每次请求的 Filters 的上限为10，Filter.Values 的上限为100。
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>分页的偏移量，默认值为0。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>分页单页限制数目，默认值为20，最大值100。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>控制Filters相关字段是否为精确匹配。</p><ul><li>0: 默认值，topicName 和 logsetName 模糊匹配</li><li>1: topicName   精确匹配</li><li>2: logsetName精确匹配</li><li>3: topicName 和logsetName 都精确匹配</li></ul>
	PreciseSearch *uint64 `json:"PreciseSearch,omitnil,omitempty" name:"PreciseSearch"`

	// <p>主题类型</p><ul><li>0:日志主题，默认值</li><li>1:指标主题</li></ul>
	BizType *uint64 `json:"BizType,omitnil,omitempty" name:"BizType"`
}

type DescribeTopicsRequest struct {
	*tchttp.BaseRequest
	
	// <ul><li>topicName 按照【主题名称】进行过滤，默认为模糊匹配，可使用 PreciseSearch 参数设置为精确匹配。类型：String。必选：否</li><li>logsetName 按照【日志集名称】进行过滤，默认为模糊匹配，可使用 PreciseSearch 参数设置为精确匹配。类型：String。必选：否</li><li>topicId 按照【主题ID】进行过滤。类型：String。必选：否</li><li>logsetId 按照【日志集ID】进行过滤，可通过调用 <a href="https://cloud.tencent.com/document/product/614/58624">DescribeLogsets</a> 查询已创建的日志集列表或登录控制台进行查看；也可以调用<a href="https://cloud.tencent.com/document/product/614/58626">CreateLogset</a> 创建新的日志集。类型：String。必选：否</li><li>tagKey 按照【标签键】进行过滤。类型：String。必选：否</li><li>tag:tagKey 按照【标签键值对】进行过滤。tagKey 使用具体的标签键进行替换，例如 tag:exampleKey。类型：String。必选：否</li><li>storageType 按照【主题的存储类型】进行过滤。可选值 hot（标准存储），cold（低频存储）类型：String。必选：否</li></ul>注意：每次请求的 Filters 的上限为10，Filter.Values 的上限为100。
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>分页的偏移量，默认值为0。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>分页单页限制数目，默认值为20，最大值100。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>控制Filters相关字段是否为精确匹配。</p><ul><li>0: 默认值，topicName 和 logsetName 模糊匹配</li><li>1: topicName   精确匹配</li><li>2: logsetName精确匹配</li><li>3: topicName 和logsetName 都精确匹配</li></ul>
	PreciseSearch *uint64 `json:"PreciseSearch,omitnil,omitempty" name:"PreciseSearch"`

	// <p>主题类型</p><ul><li>0:日志主题，默认值</li><li>1:指标主题</li></ul>
	BizType *uint64 `json:"BizType,omitnil,omitempty" name:"BizType"`
}

func (r *DescribeTopicsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTopicsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "PreciseSearch")
	delete(f, "BizType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeTopicsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTopicsResponseParams struct {
	// <p>主题列表</p>
	Topics []*TopicInfo `json:"Topics,omitnil,omitempty" name:"Topics"`

	// <p>总数目</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeTopicsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeTopicsResponseParams `json:"Response"`
}

func (r *DescribeTopicsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTopicsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeWebCallbacksRequestParams struct {
	// - name
	// 按照【告警渠道回调配置名称】进行过滤。
	// 类型：String
	// 必选：否
	// 
	// - webCallbackId
	// 按照【告警渠道回调配置ID】进行过滤。
	// 类型：String
	// 必选：否
	// 
	// - type
	// 按照【告警渠道回调配置渠道类型】进行过滤。
	// 类型：String
	// 必选：否
	// 枚举值：WeCom，DingTalk，Lark，Http
	// 每次请求的Filters的上限为10，Filter.Values的上限为100。
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 分页的偏移量，默认值为0。
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页单页限制数目，默认值为20，最大值100。
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeWebCallbacksRequest struct {
	*tchttp.BaseRequest
	
	// - name
	// 按照【告警渠道回调配置名称】进行过滤。
	// 类型：String
	// 必选：否
	// 
	// - webCallbackId
	// 按照【告警渠道回调配置ID】进行过滤。
	// 类型：String
	// 必选：否
	// 
	// - type
	// 按照【告警渠道回调配置渠道类型】进行过滤。
	// 类型：String
	// 必选：否
	// 枚举值：WeCom，DingTalk，Lark，Http
	// 每次请求的Filters的上限为10，Filter.Values的上限为100。
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 分页的偏移量，默认值为0。
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页单页限制数目，默认值为20，最大值100。
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeWebCallbacksRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeWebCallbacksRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeWebCallbacksRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeWebCallbacksResponseParams struct {
	// 告警渠道回调配置列表。
	WebCallbacks []*WebCallbackInfo `json:"WebCallbacks,omitnil,omitempty" name:"WebCallbacks"`

	// 符合条件的通知内容配置总数。
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeWebCallbacksResponse struct {
	*tchttp.BaseResponse
	Response *DescribeWebCallbacksResponseParams `json:"Response"`
}

func (r *DescribeWebCallbacksResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeWebCallbacksResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type Dimension struct {
	// 实例维度名称,此字段可能返回 null，表示取不到有效值。
	// 注意：此字段可能返回 null，表示取不到有效值。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 实例维度值,此字段可能返回 null，表示取不到有效值。
	// 注意：此字段可能返回 null，表示取不到有效值。
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

type DlcDeliverInfo struct {
	// <p>任务id。</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>账号id。</p>
	Uin *uint64 `json:"Uin,omitnil,omitempty" name:"Uin"`

	// <p>日志主题id。</p>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>任务名称。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>投递类型，0：实时投递，1：历史投递</p>
	DeliverType *uint64 `json:"DeliverType,omitnil,omitempty" name:"DeliverType"`

	// <p>投递文件大小，单位MB</p>
	MaxSize *uint64 `json:"MaxSize,omitnil,omitempty" name:"MaxSize"`

	// <p>投递间隔 单位秒</p>
	Interval *uint64 `json:"Interval,omitnil,omitempty" name:"Interval"`

	// <p>投递时间范围的开始时间</p>
	StartTime *uint64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>投递时间范围的结束时间</p>
	EndTime *uint64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>dlc配置信息</p>
	DlcInfo *DlcInfo `json:"DlcInfo,omitnil,omitempty" name:"DlcInfo"`

	// <p>是否开启投递服务日志。1关闭，2开启</p>
	HasServicesLog *uint64 `json:"HasServicesLog,omitnil,omitempty" name:"HasServicesLog"`

	// <p>任务状态。</p>
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>任务进度。历史投递任务生效。</p>
	Progress *uint64 `json:"Progress,omitnil,omitempty" name:"Progress"`

	// <p>日志主题类型。0:标准主题，1:指标主题</p>
	BizType *uint64 `json:"BizType,omitnil,omitempty" name:"BizType"`

	// <p>任务创建时间。</p>
	CreateTime *uint64 `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>任务修改时间。</p>
	UpdateTime *uint64 `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// <p>自动创建dlc字段</p><p>默认值：false</p><p>当您的日志中有新增字段时，系统自动将其投递至DLC</p>
	AutoCreateField *bool `json:"AutoCreateField,omitnil,omitempty" name:"AutoCreateField"`

	// <p>将投递失败的日志存储至DLC表</p>
	DlcFailHandle *DlcFailHandle `json:"DlcFailHandle,omitnil,omitempty" name:"DlcFailHandle"`

	// <p>日志预过滤-数据写入 Splunk 的原始数据进行预过滤处理</p>
	DSLFilter *string `json:"DSLFilter,omitnil,omitempty" name:"DSLFilter"`
}

type DlcFailHandle struct {
	// <p>是否存储到DLC</p><p>默认值：false</p><p>用于控制是否开启投递失败的日志存储至DLC表</p>
	StoreToDlc *bool `json:"StoreToDlc,omitnil,omitempty" name:"StoreToDlc"`

	// <p>DLC表信息</p>
	DlcFailTableInfo *DlcFailTableInfo `json:"DlcFailTableInfo,omitnil,omitempty" name:"DlcFailTableInfo"`
}

type DlcFailTableInfo struct {
	// <p>DLC的表名称</p>
	TableName *string `json:"TableName,omitnil,omitempty" name:"TableName"`

	// <p>表中的字段名称</p><p>字段类型必须是String类型</p>
	FieldName *string `json:"FieldName,omitnil,omitempty" name:"FieldName"`
}

type DlcFiledInfo struct {
	// <p>cls日志中的字段名</p>
	ClsField *string `json:"ClsField,omitnil,omitempty" name:"ClsField"`

	// <p>数据湖计算服务表的列名</p>
	DlcField *string `json:"DlcField,omitnil,omitempty" name:"DlcField"`

	// <p>数据湖计算服务字段类型</p><p>枚举值：</p><ul><li>int|string|struct等： 参考 <a href="https://cloud.tencent.com/document/product/1342/53778#Column">DLC  cloumn中的Type 定义 </a></li></ul>
	DlcFieldType *string `json:"DlcFieldType,omitnil,omitempty" name:"DlcFieldType"`

	// <p>解析失败填充字段</p>
	FillField *string `json:"FillField,omitnil,omitempty" name:"FillField"`

	// <p>是否禁用</p>
	Disable *bool `json:"Disable,omitnil,omitempty" name:"Disable"`
}

type DlcInfo struct {
	// dlc表信息
	TableInfo *DlcTableInfo `json:"TableInfo,omitnil,omitempty" name:"TableInfo"`

	// dlc数据字段信息
	FieldInfos []*DlcFiledInfo `json:"FieldInfos,omitnil,omitempty" name:"FieldInfos"`

	// dlc分区信息
	PartitionInfos []*DlcPartitionInfo `json:"PartitionInfos,omitnil,omitempty" name:"PartitionInfos"`

	// dlc分区额外信息
	PartitionExtra *DlcPartitionExtra `json:"PartitionExtra,omitnil,omitempty" name:"PartitionExtra"`
}

type DlcPartitionExtra struct {
	// 时间格式	eg: %Y-%m-%d %H:%M:%S.%f
	TimeFormat *string `json:"TimeFormat,omitnil,omitempty" name:"TimeFormat"`

	// 时间时区
	TimeZone *string `json:"TimeZone,omitnil,omitempty" name:"TimeZone"`
}

type DlcPartitionInfo struct {
	// <p>cls日志中的字段名</p>
	ClsField *string `json:"ClsField,omitnil,omitempty" name:"ClsField"`

	// <p>dlc表的列名</p>
	DlcField *string `json:"DlcField,omitnil,omitempty" name:"DlcField"`

	// <p>请参考 <a href="https://cloud.tencent.com/document/product/1342/53778#Column">DLC  cloumn中的Type 定义 </a></p><p>枚举值：</p><ul><li>int|string|array等： 请参考 <a href="https://cloud.tencent.com/document/product/1342/53778#Column">DLC  cloumn中的Type 定义 </a></li></ul>
	DlcFieldType *string `json:"DlcFieldType,omitnil,omitempty" name:"DlcFieldType"`
}

type DlcTableInfo struct {
	// 数据目录
	DataDirectory *string `json:"DataDirectory,omitnil,omitempty" name:"DataDirectory"`

	// 数据库
	DatabaseName *string `json:"DatabaseName,omitnil,omitempty" name:"DatabaseName"`

	// 数据表
	TableName *string `json:"TableName,omitnil,omitempty" name:"TableName"`
}

type DynamicIndex struct {
	// <p>键值索引自动配置开关</p>
	Status *bool `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>索引的分词符，其中的每个字符代表一个分词符；<br>仅支持英文符号、\n\t\r及转义符\；<br>注意：\n\t\r本身已被转义，直接使用双引号包裹即可作为入参，无需再次转义。使用API Explorer进行调试时请使用JSON参数输入方式，以避免\n\t\r被重复转义</p>
	Tokenizer *string `json:"Tokenizer,omitnil,omitempty" name:"Tokenizer"`
}

type EBPFCollectFilters struct {
	// 进程名过滤
	ProcessName *EBPFProcessNameFilter `json:"ProcessName,omitnil,omitempty" name:"ProcessName"`

	// 目的端点过滤
	DestEndpoint *EBPFDestEndpointFilter `json:"DestEndpoint,omitnil,omitempty" name:"DestEndpoint"`

	// DNS 过滤
	DNS *EBPFDNSFilter `json:"DNS,omitnil,omitempty" name:"DNS"`
}

type EBPFCollectRule struct {
	// <p>采集规则名称</p>
	RuleName *string `json:"RuleName,omitnil,omitempty" name:"RuleName"`

	// <p>采集对象</p><p>枚举值：</p><ul><li>1： 所有进程</li></ul>
	TrackTarget *int64 `json:"TrackTarget,omitnil,omitempty" name:"TrackTarget"`

	// <p>三维过滤器</p>
	Filters *EBPFCollectFilters `json:"Filters,omitnil,omitempty" name:"Filters"`
}

type EBPFDNSFilter struct {
	// <p>过滤模式</p><p>枚举值：</p><ul><li>0： 不过滤</li><li>1： 白名单</li><li>2： 黑名单</li></ul>
	Mode *int64 `json:"Mode,omitnil,omitempty" name:"Mode"`

	// <p>域名列表，支持 *.example.com 通配</p>
	Domains []*string `json:"Domains,omitnil,omitempty" name:"Domains"`
}

type EBPFDestEndpointFilter struct {
	// <p>过滤模式</p><p>枚举值：</p><ul><li>0： 不过滤</li><li>1： 白名单</li><li>2： 黑名单</li></ul>
	Mode *int64 `json:"Mode,omitnil,omitempty" name:"Mode"`

	// <p>端点列表</p>
	Endpoints []*EBPFEndpoint `json:"Endpoints,omitnil,omitempty" name:"Endpoints"`
}

type EBPFEndpoint struct {
	// 目标 IP，支持 IPv4/IPv6
	IP *string `json:"IP,omitnil,omitempty" name:"IP"`

	// 目标端口（1-65535），为空表示仅按 IP 过滤
	// 注意：此字段可能返回 null，表示取不到有效值。
	Port *uint64 `json:"Port,omitnil,omitempty" name:"Port"`
}

type EBPFProcessNameFilter struct {
	// <p>过滤模式</p><p>枚举值：</p><ul><li>0： 不过滤</li><li>1： 白名单</li><li>2： 黑名单</li></ul>
	Mode *int64 `json:"Mode,omitnil,omitempty" name:"Mode"`

	// <p>进程名列表</p>
	ProcessNames []*string `json:"ProcessNames,omitnil,omitempty" name:"ProcessNames"`
}

type EntityAttribute struct {
	// 属性 key
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 属性 value
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

type EntityInfo struct {
	// <p>实体 ID</p>
	EntityId *string `json:"EntityId,omitnil,omitempty" name:"EntityId"`

	// <p>实体所属域</p><p>默认值：实体所在域，如TC，App</p>
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// <p>实体所属产品</p><p>参数格式：实体归属的产品，如CDB, Application</p>
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// <p>实体名称</p>
	EntityName *string `json:"EntityName,omitnil,omitempty" name:"EntityName"`

	// <p>实体类名称</p><p>参数格式：TC.CDB.Instance</p>
	EntityClassName *string `json:"EntityClassName,omitnil,omitempty" name:"EntityClassName"`

	// <p>动态属性（base 在前 + 字典序）</p>
	Attributes []*EntityAttribute `json:"Attributes,omitnil,omitempty" name:"Attributes"`

	// <p>标签列表</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>关联日志主题</p>
	RelatedLogTopics []*RelatedTopicItem `json:"RelatedLogTopics,omitnil,omitempty" name:"RelatedLogTopics"`

	// <p> 实体资源ID </p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`
}

type EnvInfo struct {
	// 环境变量名
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 环境变量值
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

type EsImportInfo struct {
	// 导入模式。
	// 1. 导入历史数据
	// 2. 导入实时数据
	Type *uint64 `json:"Type,omitnil,omitempty" name:"Type"`

	// 开始时间。 单位:秒级时间戳。
	StartTime *uint64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 结束时间。 单位：秒级时间戳。
	EndTime *uint64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 最大延迟时间。单位：s
	// 
	// 导入模式为 2: 导入实时数据时必填
	MaxDelay *uint64 `json:"MaxDelay,omitnil,omitempty" name:"MaxDelay"`

	// 检查间隔。单位：s
	// 
	// 导入模式为 2: 导入实时数据时必填
	CheckInterval *uint64 `json:"CheckInterval,omitnil,omitempty" name:"CheckInterval"`
}

type EsInfo struct {
	// es类型。 1:云es, 2:自建es
	EsType *uint64 `json:"EsType,omitnil,omitempty" name:"EsType"`

	// 访问方式 1:内网, 2:外网。自建es必填
	AccessMode *uint64 `json:"AccessMode,omitnil,omitempty" name:"AccessMode"`

	// 实例id。云es实例必填
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 用户名。
	User *string `json:"User,omitnil,omitempty" name:"User"`

	// 访问地址。自建es必填
	Address *string `json:"Address,omitnil,omitempty" name:"Address"`

	// 访问端口。自建es必填
	Port *uint64 `json:"Port,omitnil,omitempty" name:"Port"`

	// 所属网络。自建es且访问方式为内网访问时必填
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// 网络服务类型。自建es且访问方式为内网访问时必填。
	// 负载均衡 CLB:1025 云服务器CVM:0
	VirtualGatewayType *uint64 `json:"VirtualGatewayType,omitnil,omitempty" name:"VirtualGatewayType"`

	// 密码。
	Password *string `json:"Password,omitnil,omitempty" name:"Password"`
}

type EsRechargeInfo struct {
	// 任务id。
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 主账号id。
	Uin *uint64 `json:"Uin,omitnil,omitempty" name:"Uin"`

	// 日志主题id。
	// - 通过 [获取日志主题列表](https://cloud.tencent.com/document/product/614/56454) 获取日志主题Id。
	// - 通过 [创建日志主题](https://cloud.tencent.com/document/product/614/56456) 获取日志主题Id。
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 配置名称。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// es索引。
	Index *string `json:"Index,omitnil,omitempty" name:"Index"`

	// es查询语句。
	Query *string `json:"Query,omitnil,omitempty" name:"Query"`

	// es集群信息。
	EsInfo *EsInfo `json:"EsInfo,omitnil,omitempty" name:"EsInfo"`

	// es导入信息。
	ImportInfo *EsImportInfo `json:"ImportInfo,omitnil,omitempty" name:"ImportInfo"`

	// es导入时间配置信息。
	TimeInfo *EsTimeInfo `json:"TimeInfo,omitnil,omitempty" name:"TimeInfo"`

	// 任务状态。
	// 1. 运行中
	// 2. 暂停
	// 3. 完成
	// 4. 异常
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 任务进度 0~100 百分比。100：表示完成。
	Progress *uint64 `json:"Progress,omitnil,omitempty" name:"Progress"`

	// 子账号id。
	SubUin *uint64 `json:"SubUin,omitnil,omitempty" name:"SubUin"`

	// 创建时间。
	CreateTime *uint64 `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 修改时间。
	UpdateTime *uint64 `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// 是否开启投递服务日志。1：关闭，2：开启。
	HasServicesLog *uint64 `json:"HasServicesLog,omitnil,omitempty" name:"HasServicesLog"`
}

type EsTimeInfo struct {
	// 时间类型 1: 日志采集时间 2: 指定日志字段
	Type *uint64 `json:"Type,omitnil,omitempty" name:"Type"`

	// 日志时间字段。
	// 
	// 时间类型为 2: 指定日志字段时必填
	TimeKey *string `json:"TimeKey,omitnil,omitempty" name:"TimeKey"`

	// 日志时间格式。
	// 
	// 时间类型为 2: 指定日志字段时必填
	TimeFormat *string `json:"TimeFormat,omitnil,omitempty" name:"TimeFormat"`

	// 时间字段时区。
	// 
	// 时间类型为 2: 指定日志字段时必填
	TimeZone *string `json:"TimeZone,omitnil,omitempty" name:"TimeZone"`
}

type EscalateNoticeInfo struct {
	// 告警通知模板接收者信息。
	NoticeReceivers []*NoticeReceiver `json:"NoticeReceivers,omitnil,omitempty" name:"NoticeReceivers"`

	// 告警通知模板回调信息。
	WebCallbacks []*WebCallback `json:"WebCallbacks,omitnil,omitempty" name:"WebCallbacks"`

	// 告警升级开关。`true`：开启告警升级、`false`：关闭告警升级，默认：false
	Escalate *bool `json:"Escalate,omitnil,omitempty" name:"Escalate"`

	// 告警升级间隔。单位：分钟，范围`[1，14400]`
	Interval *uint64 `json:"Interval,omitnil,omitempty" name:"Interval"`

	// 升级条件。`1`：无人认领且未恢复、`2`：未恢复，默认为1
	// - 无人认领且未恢复：告警没有恢复并且没有人认领则升级
	// - 未恢复：当前告警持续未恢复则升级
	Type *uint64 `json:"Type,omitnil,omitempty" name:"Type"`

	// 告警升级后下一个环节的通知渠道配置，最多可配置5个环节。
	EscalateNotice *EscalateNoticeInfo `json:"EscalateNotice,omitnil,omitempty" name:"EscalateNotice"`
}

// Predefined struct for user
type EstimateRebuildIndexTaskRequestParams struct {
	// 日志主题ID
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 预估任务起始时间，毫秒
	StartTime *uint64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 预估任务结束时间，毫秒
	EndTime *uint64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`
}

type EstimateRebuildIndexTaskRequest struct {
	*tchttp.BaseRequest
	
	// 日志主题ID
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 预估任务起始时间，毫秒
	StartTime *uint64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 预估任务结束时间，毫秒
	EndTime *uint64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`
}

func (r *EstimateRebuildIndexTaskRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *EstimateRebuildIndexTaskRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TopicId")
	delete(f, "StartTime")
	delete(f, "EndTime")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "EstimateRebuildIndexTaskRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type EstimateRebuildIndexTaskResponseParams struct {
	// 预估索引重建需要时间，单位秒
	RemainTime *uint64 `json:"RemainTime,omitnil,omitempty" name:"RemainTime"`

	// 预估写流量大小，单位MB
	WriteTraffic *uint64 `json:"WriteTraffic,omitnil,omitempty" name:"WriteTraffic"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type EstimateRebuildIndexTaskResponse struct {
	*tchttp.BaseResponse
	Response *EstimateRebuildIndexTaskResponseParams `json:"Response"`
}

func (r *EstimateRebuildIndexTaskResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *EstimateRebuildIndexTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type EventLog struct {
	// 事件通道，支持
	// - Application 应用日志
	// - Security 安全日志
	// - Setup 启动日志
	// - System 系统日志
	// - ALL 所有日志
	EventChannel *string `json:"EventChannel,omitnil,omitempty" name:"EventChannel"`

	// 时间字段（Timestamp）支持的类型
	// - 1（用户自定义时间）
	// - 2（当前时间）
	TimeType *uint64 `json:"TimeType,omitnil,omitempty" name:"TimeType"`

	// 时间，用户选择自定义时间类型时，需要指定时间，单位秒
	// 格式：时间戳，1754897446
	Timestamp *uint64 `json:"Timestamp,omitnil,omitempty" name:"Timestamp"`

	// 事件ID过滤列表
	// 	
	// 选填，为空表示不做过滤
	// 支持正向过滤单个值（例：20）或范围（例：0-20），也支持反向过滤单个值(例：-20)
	// 多个过滤项之间可由逗号隔开，例：1-200,-100表示采集1-200范围内除了100以外的事件日志
	EventIDs []*string `json:"EventIDs,omitnil,omitempty" name:"EventIDs"`
}

type ExcludePathInfo struct {
	// 类型，选填File或Path
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// Type对应的具体内容
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

type ExportInfo struct {
	// <p>日志主题ID</p>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>日志导出任务ID</p>
	ExportId *string `json:"ExportId,omitnil,omitempty" name:"ExportId"`

	// <p>日志导出查询语句</p>
	Query *string `json:"Query,omitnil,omitempty" name:"Query"`

	// <p>日志导出文件名</p>
	FileName *string `json:"FileName,omitnil,omitempty" name:"FileName"`

	// <p>日志文件大小</p><p>单位：Byte</p>
	FileSize *uint64 `json:"FileSize,omitnil,omitempty" name:"FileSize"`

	// <p>日志导出时间排序</p>
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// <p>日志导出格式</p>
	Format *string `json:"Format,omitnil,omitempty" name:"Format"`

	// <p>日志导出数量</p>
	Count *uint64 `json:"Count,omitnil,omitempty" name:"Count"`

	// <p>日志下载状态。Processing:导出正在进行中，Completed:导出完成，Failed:导出失败，Expired:日志导出已过期(三天有效期), Queuing 排队中</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>日志导出起始时间，毫秒时间戳</p>
	From *int64 `json:"From,omitnil,omitempty" name:"From"`

	// <p>日志导出结束时间，毫秒时间戳</p>
	To *int64 `json:"To,omitnil,omitempty" name:"To"`

	// <p>日志导出路径,有效期一个小时，请尽快使用该路径下载。</p>
	CosPath *string `json:"CosPath,omitnil,omitempty" name:"CosPath"`

	// <p>日志导出创建时间<br>时间格式：yyyy-MM-dd HH:mm:ss</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>语法规则。 默认值为0。<br>0：Lucene语法，1：CQL语法。</p>
	SyntaxRule *uint64 `json:"SyntaxRule,omitnil,omitempty" name:"SyntaxRule"`

	// <p>导出字段</p>
	DerivedFields []*string `json:"DerivedFields,omitnil,omitempty" name:"DerivedFields"`

	// <p>日志导出创建时间，毫秒时间戳</p><p>单位：ms</p>
	CreateTimestamp *uint64 `json:"CreateTimestamp,omitnil,omitempty" name:"CreateTimestamp"`
}

type ExternalRole struct {
	// <p>跨账户投递-用户角色RoleArn</p>
	RoleArn *string `json:"RoleArn,omitnil,omitempty" name:"RoleArn"`

	// <p>跨账户投递-用户角色名称</p>
	ExternalId *string `json:"ExternalId,omitnil,omitempty" name:"ExternalId"`
}

type ExtractRuleInfo struct {
	// <p>时间字段的key名字，TimeKey和TimeFormat必须成对出现</p>
	TimeKey *string `json:"TimeKey,omitnil,omitempty" name:"TimeKey"`

	// <p>时间字段的格式，参考c语言的strftime函数对于时间的格式说明输出参数</p><ul><li>参考 <a href="https://cloud.tencent.com/document/product/614/38614">配置时间格式</a> 文档</li></ul>
	TimeFormat *string `json:"TimeFormat,omitnil,omitempty" name:"TimeFormat"`

	// <p>分隔符类型日志的分隔符，只有LogType为delimiter_log时有效</p>
	Delimiter *string `json:"Delimiter,omitnil,omitempty" name:"Delimiter"`

	// <p>整条日志匹配规则，只有LogType为fullregex_log时有效</p>
	LogRegex *string `json:"LogRegex,omitnil,omitempty" name:"LogRegex"`

	// <p>行首匹配规则，只有LogType为multiline_log或fullregex_log时有效</p>
	BeginRegex *string `json:"BeginRegex,omitnil,omitempty" name:"BeginRegex"`

	// <p>取的每个字段的key名字，为空的key代表丢弃这个字段，只有LogType为delimiter_log时有效，json_log的日志使用json本身的key。限制100个。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Keys []*string `json:"Keys,omitnil,omitempty" name:"Keys"`

	// <p>日志过滤规则列表（旧版），需要过滤日志的key，及其对应的regex。<br> 注意：2.9.3及以上版本LogListener ，建议使用AdvanceFilterRules配置日志过滤规则。</p>
	FilterKeyRegex []*KeyRegexInfo `json:"FilterKeyRegex,omitnil,omitempty" name:"FilterKeyRegex"`

	// <p>解析失败日志是否上传，true表示上传，false表示不上传</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	UnMatchUpLoadSwitch *bool `json:"UnMatchUpLoadSwitch,omitnil,omitempty" name:"UnMatchUpLoadSwitch"`

	// <p>失败日志的key，当UnMatchUpLoadSwitch为true时必填</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	UnMatchLogKey *string `json:"UnMatchLogKey,omitnil,omitempty" name:"UnMatchLogKey"`

	// <p>增量采集模式下的回溯数据量，默认：-1（全量采集）；其他非负数表示增量采集（从最新的位置，往前采集${Backtracking}字节（Byte）的日志）最大支持1073741824（1G）。<br>注意：</p><ul><li>COS导入不支持此字段。</li></ul>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Backtracking *int64 `json:"Backtracking,omitnil,omitempty" name:"Backtracking"`

	// <p>是否为Gbk编码。 0：否；1：是。<br>注意</p><ul><li>目前取0值时，表示UTF-8编码</li><li>COS导入不支持此字段。</li></ul>
	IsGBK *int64 `json:"IsGBK,omitnil,omitempty" name:"IsGBK"`

	// <p>是否为标准json。  0：否； 1：是。</p><ul><li>标准json指采集器使用业界标准开源解析器进行json解析，非标json指采集器使用CLS自研json解析器进行解析，两种解析器没有本质区别，建议客户使用标准json进行解析。</li></ul>
	// 注意：此字段可能返回 null，表示取不到有效值。
	JsonStandard *int64 `json:"JsonStandard,omitnil,omitempty" name:"JsonStandard"`

	// <p>syslog传输协议，取值为tcp或者udp，只有在LogType为service_syslog时生效，其余类型无需填写。<br>注意：</p><ul><li>该字段适用于：创建采集规则配置、修改采集规则配置。</li><li>COS导入不支持此字段。</li></ul>
	Protocol *string `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// <p>syslog系统日志采集指定采集器监听的地址和端口 ，形式：[ip]:[port]，只有在LogType为service_syslog时生效，其余类型无需填写。<br>注意：</p><ul><li>该字段适用于：创建采集规则配置、修改采集规则配置。</li><li>COS导入不支持此字段。</li></ul>
	Address *string `json:"Address,omitnil,omitempty" name:"Address"`

	// <p>rfc3164：指定系统日志采集使用RFC3164协议解析日志。<br>rfc5424：指定系统日志采集使用RFC5424协议解析日志。<br>auto：自动匹配rfc3164或者rfc5424其中一种协议。<br>只有在LogType为service_syslog时生效，其余类型无需填写。<br>注意：</p><ul><li>该字段适用于：创建采集规则配置、修改采集规则配置</li><li>COS导入不支持此字段。</li></ul>
	ParseProtocol *string `json:"ParseProtocol,omitnil,omitempty" name:"ParseProtocol"`

	// <p>元数据类型。0: 不使用元数据信息；1:使用机器组元数据；2:使用用户自定义元数据；3:使用采集配置路径。<br>注意：</p><ul><li>COS导入不支持此字段。</li></ul>
	MetadataType *int64 `json:"MetadataType,omitnil,omitempty" name:"MetadataType"`

	// <p>采集配置路径正则表达式。</p><p><pre><code>请用&quot;()&quot;标识路径中目标字段对应的正则表达式，解析时将&quot;()&quot;视为捕获组，并以__TAG__.{i}:{目标字段}的形式与日志一起上报，其中i为捕获组的序号。若不希望以序号为键名，可以通过命名捕获组&quot;(?&lt;{键名}&gt;{正则})&quot;自定义键名，并以__TAG__.{键名}:{目标字段}的形式与日志一起上报。最多支持5个捕获组</code></pre></p><p>注意：</p><ul><li>MetadataType为3时必填。</li><li>COS导入不支持此字段。</li></ul>
	PathRegex *string `json:"PathRegex,omitnil,omitempty" name:"PathRegex"`

	// <p>用户自定义元数据信息。<br>注意：</p><ul><li>MetadataType为2时必填。</li><li>COS导入不支持此字段。</li></ul>
	MetaTags []*MetaTagInfo `json:"MetaTags,omitnil,omitempty" name:"MetaTags"`

	// <p>Windows事件日志采集规则，只有在LogType为windows_event_log时生效，其余类型无需填写。</p>
	EventLogRules []*EventLog `json:"EventLogRules,omitnil,omitempty" name:"EventLogRules"`

	// <p>日志过滤规则列表（新版）。<br>注意：</p><ul><li>2.9.3以下版本LogListener不支持， 请使用FilterKeyRegex配置日志过滤规则。</li><li>自建k8s采集配置（CreateConfigExtra、ModifyConfigExtra）不支持此字段。</li></ul>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AdvanceFilterRules []*AdvanceFilterRuleInfo `json:"AdvanceFilterRules,omitnil,omitempty" name:"AdvanceFilterRules"`

	// <p>原始日志的键名称(Key)；所有原始日志， 均以您指定的键名称（Key），原始日志内容作为值（Value）进行上传，为空时表示不开启原始日志上传。</p><ul><li>COS导入不支持此字段。</li></ul>
	RawLogKey *string `json:"RawLogKey,omitnil,omitempty" name:"RawLogKey"`

	// <p>采集范围。空数组表示采集全部Unit，非空数组表示采集指定Unit</p>
	Units []*string `json:"Units,omitnil,omitempty" name:"Units"`

	// <p>是否采集内核日志</p><p>默认值：true</p>
	IncludeKernel *bool `json:"IncludeKernel,omitnil,omitempty" name:"IncludeKernel"`

	// <p>是否使用journal原始时间。true ：用 journal 原始时间；false： 用采集时间 </p><p>默认值：false</p>
	UseJournalTime *bool `json:"UseJournalTime,omitnil,omitempty" name:"UseJournalTime"`

	// <p>字段间分隔符数组（长度 = keys.length），每个元素是前一字段结尾到当前字段开头的分隔串</p>
	KeysDelimiter []*string `json:"KeysDelimiter,omitnil,omitempty" name:"KeysDelimiter"`

	// <p>字段标志位数组（长度 = keys.length），<code>0</code> = 普通字段，<code>1</code> = 包含子字段需二次拆分</p>
	KeysFlag []*int64 `json:"KeysFlag,omitnil,omitempty" name:"KeysFlag"`

	// <p>默认抽样比例</p><p>取值范围：[0.01, 100]</p><p>最多两位小数</p>
	SampleRate *float64 `json:"SampleRate,omitnil,omitempty" name:"SampleRate"`

	// <p>抽样规则</p>
	SampleRules []*SampleRuleInfo `json:"SampleRules,omitnil,omitempty" name:"SampleRules"`
}

type FilePathInfo struct {
	// 文件路径
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`

	// 文件名称
	File *string `json:"File,omitnil,omitempty" name:"File"`
}

type Filter struct {
	// 需要过滤的字段。
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 需要过滤的值。
	Values []*string `json:"Values,omitnil,omitempty" name:"Values"`
}

type FilterRuleInfo struct {
	// 过滤规则Key
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 过滤规则
	Regex *string `json:"Regex,omitnil,omitempty" name:"Regex"`

	// 过滤规则Value
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

type FilterStatistics struct {
	// <p>原始日志数</p>
	OriginalCount *uint64 `json:"OriginalCount,omitnil,omitempty" name:"OriginalCount"`

	// <p>过滤后日志数</p>
	FilteredCount *uint64 `json:"FilteredCount,omitnil,omitempty" name:"FilteredCount"`

	// <p>过滤后结果</p>
	FilteredResult []*string `json:"FilteredResult,omitnil,omitempty" name:"FilteredResult"`
}

type FullTextInfo struct {
	// 是否大小写敏感
	CaseSensitive *bool `json:"CaseSensitive,omitnil,omitempty" name:"CaseSensitive"`

	// 全文索引的分词符，其中的每个字符代表一个分词符；
	// 仅支持英文符号、\n\t\r及转义符\；
	// 注意：\n\t\r本身已被转义，直接使用双引号包裹即可作为入参，无需再次转义。使用API Explorer进行调试时请使用JSON参数输入方式，以避免\n\t\r被重复转义
	Tokenizer *string `json:"Tokenizer,omitnil,omitempty" name:"Tokenizer"`

	// 是否包含中文
	ContainZH *bool `json:"ContainZH,omitnil,omitempty" name:"ContainZH"`
}

// Predefined struct for user
type GetAlarmLogRequestParams struct {
	// <p>要查询的执行详情的起始时间，Unix时间戳，单位ms。</p>
	From *int64 `json:"From,omitnil,omitempty" name:"From"`

	// <p>要查询的执行详情的结束时间，Unix时间戳，单位ms。</p>
	To *int64 `json:"To,omitnil,omitempty" name:"To"`

	// <p>查询过滤条件，例如：</p><ul><li>按告警策略ID查询：<code>alert_id:&quot;alarm-0745ec00-e605-xxxx-b50b-54afe61fc971&quot;</code><ul><li>通过<a href="https://cloud.tencent.com/document/api/614/56461">获取告警策略列表</a>获取告警策略ID</li></ul></li><li>按监控对象ID查询：<code>monitored_object:&quot;823d8bfa-76a7-xxxx-8399-8cda74d4009b&quot;</code><ul><li>通过<a href="https://cloud.tencent.com/document/api/614/56461">获取告警策略列表</a>获取监控对象ID</li></ul></li><li>按告警策略ID及监控对象ID查询：<code>alert_id:&quot;alarm-0745ec00-e605-xxxx-b50b-54afe61fc971&quot; AND monitored_object:&quot;823d8bfa-76a7-xxxx-8399-8cda74d4009b&quot;</code></li><li>按告警策略ID及监控对象ID查询支持SQL语句：<code>(alert_id:&quot;alarm-5ce45495-0918-4d58-xxxx-768134bf330c&quot;) AND (monitored_object:&quot;3c514e84-6f1f-46ec-xxxx-05de6163f7fe&quot;) AND NOT condition_evaluate_result: &quot;Skip&quot; AND condition_evaluate_result:[* TO *] | SELECT count(*) as top50StatisticsTotalCount, count_if(condition_evaluate_result=&#39;ProcessError&#39;) as top50StatisticsFailureCount, count_if(notification_send_result!=&#39;NotSend&#39;) as top50NoticeTotalCount, count_if(notification_send_result=&#39;SendPartFail&#39; or notification_send_result=&#39;SendFail&#39;) as top50NoticeFailureCount, alert_id, alert_name, monitored_object, topic_type, happen_threshold, alert_threshold, notify_template group by alert_id, alert_name, monitored_object,topic_type, happen_threshold, alert_threshold, notify_template order by top50StatisticsTotalCount desc limit 1</code></li></ul><p>该查询语句走Lucene语法（已废弃）</p>
	//
	// Deprecated: Query is deprecated.
	Query *string `json:"Query,omitnil,omitempty" name:"Query"`

	// <p>查询过滤条件，例如：- 按告警策略ID查询：<code>alert_id:&quot;alarm-0745ec00-e605-xxxx-b50b-54afe61fc971&quot;</code>   - 通过<a href="https://cloud.tencent.com/document/api/614/56461">获取告警策略列表</a>获取告警策略ID- 按监控对象ID查询：<code>monitored_object:&quot;823d8bfa-76a7-xxxx-8399-8cda74d4009b&quot;</code>  - 通过<a href="https://cloud.tencent.com/document/api/614/56461">获取告警策略列表</a>获取监控对象ID- 按告警策略ID及监控对象ID查询：<code>alert_id:&quot;alarm-0745ec00-e605-xxxx-b50b-54afe61fc971&quot; AND monitored_object:&quot;823d8bfa-76a7-xxxx-8399-8cda74d4009b&quot;</code>- 按告警策略ID及监控对象ID查询支持SQL语句：<code>(alert_id:&quot;alarm-5ce45495-0918-4d58-xxxx-768134bf330c&quot;) AND (monitored_object:&quot;3c514e84-6f1f-46ec-xxxx-05de6163f7fe&quot;) AND NOT condition_evaluate_result: &quot;Skip&quot; AND condition_evaluate_result:[* TO *] | SELECT count(*) as top50StatisticsTotalCount, count_if(condition_evaluate_result=&#39;ProcessError&#39;) as top50StatisticsFailureCount, count_if(notification_send_result!=&#39;NotSend&#39;) as top50NoticeTotalCount, count_if(notification_send_result=&#39;SendPartFail&#39; or notification_send_result=&#39;SendFail&#39;) as top50NoticeFailureCount, alert_id, alert_name, monitored_object, topic_type, happen_threshold, alert_threshold, notify_template group by alert_id, alert_name, monitored_object,topic_type, happen_threshold, alert_threshold, notify_template order by top50StatisticsTotalCount desc limit 1</code></p><p>该查询语句走CQL语法</p>
	QueryString *string `json:"QueryString,omitnil,omitempty" name:"QueryString"`

	// <p>单次查询返回的执行详情条数，最大值为1000</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>透传上次接口返回的Context值，可获取后续更多日志，总计最多可获取1万条原始日志，过期时间1小时。<br>注意：</p><ul><li>透传该参数时，请勿修改除该参数外的其它参数</li><li>仅当检索分析语句(Query)不包含SQL时有效，SQL获取后续结果参考<a href="https://cloud.tencent.com/document/product/614/58977" target="_blank">SQL LIMIT语法</a></li></ul>
	Context *string `json:"Context,omitnil,omitempty" name:"Context"`

	// <p>原始日志是否按时间排序返回；可选值：asc(升序)、desc(降序)，默认为 desc<br>注意：</p><ul><li>仅当检索分析语句(Query)不包含SQL时有效</li><li>SQL结果排序方式参考<a href="https://cloud.tencent.com/document/product/614/58978" target="_blank">SQL ORDER BY语法</a></li></ul>
	Sort *string `json:"Sort,omitnil,omitempty" name:"Sort"`

	// <p>true：代表使用新的检索结果返回方式，输出参数AnalysisRecords和Columns有效；<br>false：代表使用老的检索结果返回方式，输出AnalysisResults和ColNames有效；<br>两种返回方式在编码格式上有少量区别，建议使用true。</p>
	UseNewAnalysis *bool `json:"UseNewAnalysis,omitnil,omitempty" name:"UseNewAnalysis"`
}

type GetAlarmLogRequest struct {
	*tchttp.BaseRequest
	
	// <p>要查询的执行详情的起始时间，Unix时间戳，单位ms。</p>
	From *int64 `json:"From,omitnil,omitempty" name:"From"`

	// <p>要查询的执行详情的结束时间，Unix时间戳，单位ms。</p>
	To *int64 `json:"To,omitnil,omitempty" name:"To"`

	// <p>查询过滤条件，例如：</p><ul><li>按告警策略ID查询：<code>alert_id:&quot;alarm-0745ec00-e605-xxxx-b50b-54afe61fc971&quot;</code><ul><li>通过<a href="https://cloud.tencent.com/document/api/614/56461">获取告警策略列表</a>获取告警策略ID</li></ul></li><li>按监控对象ID查询：<code>monitored_object:&quot;823d8bfa-76a7-xxxx-8399-8cda74d4009b&quot;</code><ul><li>通过<a href="https://cloud.tencent.com/document/api/614/56461">获取告警策略列表</a>获取监控对象ID</li></ul></li><li>按告警策略ID及监控对象ID查询：<code>alert_id:&quot;alarm-0745ec00-e605-xxxx-b50b-54afe61fc971&quot; AND monitored_object:&quot;823d8bfa-76a7-xxxx-8399-8cda74d4009b&quot;</code></li><li>按告警策略ID及监控对象ID查询支持SQL语句：<code>(alert_id:&quot;alarm-5ce45495-0918-4d58-xxxx-768134bf330c&quot;) AND (monitored_object:&quot;3c514e84-6f1f-46ec-xxxx-05de6163f7fe&quot;) AND NOT condition_evaluate_result: &quot;Skip&quot; AND condition_evaluate_result:[* TO *] | SELECT count(*) as top50StatisticsTotalCount, count_if(condition_evaluate_result=&#39;ProcessError&#39;) as top50StatisticsFailureCount, count_if(notification_send_result!=&#39;NotSend&#39;) as top50NoticeTotalCount, count_if(notification_send_result=&#39;SendPartFail&#39; or notification_send_result=&#39;SendFail&#39;) as top50NoticeFailureCount, alert_id, alert_name, monitored_object, topic_type, happen_threshold, alert_threshold, notify_template group by alert_id, alert_name, monitored_object,topic_type, happen_threshold, alert_threshold, notify_template order by top50StatisticsTotalCount desc limit 1</code></li></ul><p>该查询语句走Lucene语法（已废弃）</p>
	Query *string `json:"Query,omitnil,omitempty" name:"Query"`

	// <p>查询过滤条件，例如：- 按告警策略ID查询：<code>alert_id:&quot;alarm-0745ec00-e605-xxxx-b50b-54afe61fc971&quot;</code>   - 通过<a href="https://cloud.tencent.com/document/api/614/56461">获取告警策略列表</a>获取告警策略ID- 按监控对象ID查询：<code>monitored_object:&quot;823d8bfa-76a7-xxxx-8399-8cda74d4009b&quot;</code>  - 通过<a href="https://cloud.tencent.com/document/api/614/56461">获取告警策略列表</a>获取监控对象ID- 按告警策略ID及监控对象ID查询：<code>alert_id:&quot;alarm-0745ec00-e605-xxxx-b50b-54afe61fc971&quot; AND monitored_object:&quot;823d8bfa-76a7-xxxx-8399-8cda74d4009b&quot;</code>- 按告警策略ID及监控对象ID查询支持SQL语句：<code>(alert_id:&quot;alarm-5ce45495-0918-4d58-xxxx-768134bf330c&quot;) AND (monitored_object:&quot;3c514e84-6f1f-46ec-xxxx-05de6163f7fe&quot;) AND NOT condition_evaluate_result: &quot;Skip&quot; AND condition_evaluate_result:[* TO *] | SELECT count(*) as top50StatisticsTotalCount, count_if(condition_evaluate_result=&#39;ProcessError&#39;) as top50StatisticsFailureCount, count_if(notification_send_result!=&#39;NotSend&#39;) as top50NoticeTotalCount, count_if(notification_send_result=&#39;SendPartFail&#39; or notification_send_result=&#39;SendFail&#39;) as top50NoticeFailureCount, alert_id, alert_name, monitored_object, topic_type, happen_threshold, alert_threshold, notify_template group by alert_id, alert_name, monitored_object,topic_type, happen_threshold, alert_threshold, notify_template order by top50StatisticsTotalCount desc limit 1</code></p><p>该查询语句走CQL语法</p>
	QueryString *string `json:"QueryString,omitnil,omitempty" name:"QueryString"`

	// <p>单次查询返回的执行详情条数，最大值为1000</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>透传上次接口返回的Context值，可获取后续更多日志，总计最多可获取1万条原始日志，过期时间1小时。<br>注意：</p><ul><li>透传该参数时，请勿修改除该参数外的其它参数</li><li>仅当检索分析语句(Query)不包含SQL时有效，SQL获取后续结果参考<a href="https://cloud.tencent.com/document/product/614/58977" target="_blank">SQL LIMIT语法</a></li></ul>
	Context *string `json:"Context,omitnil,omitempty" name:"Context"`

	// <p>原始日志是否按时间排序返回；可选值：asc(升序)、desc(降序)，默认为 desc<br>注意：</p><ul><li>仅当检索分析语句(Query)不包含SQL时有效</li><li>SQL结果排序方式参考<a href="https://cloud.tencent.com/document/product/614/58978" target="_blank">SQL ORDER BY语法</a></li></ul>
	Sort *string `json:"Sort,omitnil,omitempty" name:"Sort"`

	// <p>true：代表使用新的检索结果返回方式，输出参数AnalysisRecords和Columns有效；<br>false：代表使用老的检索结果返回方式，输出AnalysisResults和ColNames有效；<br>两种返回方式在编码格式上有少量区别，建议使用true。</p>
	UseNewAnalysis *bool `json:"UseNewAnalysis,omitnil,omitempty" name:"UseNewAnalysis"`
}

func (r *GetAlarmLogRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetAlarmLogRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "From")
	delete(f, "To")
	delete(f, "Query")
	delete(f, "QueryString")
	delete(f, "Limit")
	delete(f, "Context")
	delete(f, "Sort")
	delete(f, "UseNewAnalysis")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetAlarmLogRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetAlarmLogResponseParams struct {
	// <p>加载后续详情的Context</p>
	Context *string `json:"Context,omitnil,omitempty" name:"Context"`

	// <p>指定时间范围内的告警执行详情是否完整返回</p>
	ListOver *bool `json:"ListOver,omitnil,omitempty" name:"ListOver"`

	// <p>返回的结果是否为SQL分析结果</p>
	Analysis *bool `json:"Analysis,omitnil,omitempty" name:"Analysis"`

	// <p>分析结果的列名，如果Query语句有SQL查询，则返回查询字段的列名；<br>否则为空。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ColNames []*string `json:"ColNames,omitnil,omitempty" name:"ColNames"`

	// <p>执行详情查询结果。<br>当Query字段无SQL语句时，返回查询结果。<br>当Query字段有SQL语句时，可能返回null。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Results []*LogInfo `json:"Results,omitnil,omitempty" name:"Results"`

	// <p>执行详情统计分析结果。当Query字段有SQL语句时，返回SQL统计结果，否则可能返回null。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AnalysisResults []*LogItems `json:"AnalysisResults,omitnil,omitempty" name:"AnalysisResults"`

	// <p>执行详情统计分析结果；UseNewAnalysis为true有效。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AnalysisRecords []*string `json:"AnalysisRecords,omitnil,omitempty" name:"AnalysisRecords"`

	// <p>分析结果的列名， UseNewAnalysis为true有效</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Columns []*Column `json:"Columns,omitnil,omitempty" name:"Columns"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetAlarmLogResponse struct {
	*tchttp.BaseResponse
	Response *GetAlarmLogResponseParams `json:"Response"`
}

func (r *GetAlarmLogResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetAlarmLogResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetClsServiceRequestParams struct {

}

type GetClsServiceRequest struct {
	*tchttp.BaseRequest
	
}

func (r *GetClsServiceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetClsServiceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetClsServiceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetClsServiceResponseParams struct {
	// 账户服务开通状态，0:服务已开通，1:服务未开通
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetClsServiceResponse struct {
	*tchttp.BaseResponse
	Response *GetClsServiceResponseParams `json:"Response"`
}

func (r *GetClsServiceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetClsServiceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetMetricLabelValuesRequestParams struct {
	// <p>时序主题id</p>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>时序label名称</p>
	LabelName *string `json:"LabelName,omitnil,omitempty" name:"LabelName"`

	// <p>起始时间</p>
	Start *uint64 `json:"Start,omitnil,omitempty" name:"Start"`

	// <p>结束时间</p>
	End *uint64 `json:"End,omitnil,omitempty" name:"End"`

	// <p>Label匹配规则</p>
	Match []*string `json:"Match,omitnil,omitempty" name:"Match"`
}

type GetMetricLabelValuesRequest struct {
	*tchttp.BaseRequest
	
	// <p>时序主题id</p>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>时序label名称</p>
	LabelName *string `json:"LabelName,omitnil,omitempty" name:"LabelName"`

	// <p>起始时间</p>
	Start *uint64 `json:"Start,omitnil,omitempty" name:"Start"`

	// <p>结束时间</p>
	End *uint64 `json:"End,omitnil,omitempty" name:"End"`

	// <p>Label匹配规则</p>
	Match []*string `json:"Match,omitnil,omitempty" name:"Match"`
}

func (r *GetMetricLabelValuesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetMetricLabelValuesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TopicId")
	delete(f, "LabelName")
	delete(f, "Start")
	delete(f, "End")
	delete(f, "Match")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetMetricLabelValuesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetMetricLabelValuesResponseParams struct {
	// <p>时序metric label values</p>
	Values []*string `json:"Values,omitnil,omitempty" name:"Values"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetMetricLabelValuesResponse struct {
	*tchttp.BaseResponse
	Response *GetMetricLabelValuesResponseParams `json:"Response"`
}

func (r *GetMetricLabelValuesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetMetricLabelValuesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GroupPartitionInfo struct {
	// 分区id
	PartitionId *int64 `json:"PartitionId,omitnil,omitempty" name:"PartitionId"`

	// 分区最新数据时间戳，单位：s
	CommitTimestamp *int64 `json:"CommitTimestamp,omitnil,omitempty" name:"CommitTimestamp"`

	// 消费者
	Consumer *string `json:"Consumer,omitnil,omitempty" name:"Consumer"`
}

type GroupTriggerConditionInfo struct {
	// 分组触发字段名称
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 分组触发字段值
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

type HighLightItem struct {
	// 高亮的日志字段名称
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 高亮的关键词
	Values []*string `json:"Values,omitnil,omitempty" name:"Values"`
}

type HistogramInfo struct {
	// 统计周期内的日志条数
	Count *int64 `json:"Count,omitnil,omitempty" name:"Count"`

	// 按 period 取整后的 unix timestamp： 单位毫秒
	BTime *int64 `json:"BTime,omitnil,omitempty" name:"BTime"`
}

type HostFileInfo struct {
	// 日志文件夹
	LogPath *string `json:"LogPath,omitnil,omitempty" name:"LogPath"`

	// 日志文件名
	FilePattern *string `json:"FilePattern,omitnil,omitempty" name:"FilePattern"`

	// metadata信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	CustomLabels []*string `json:"CustomLabels,omitnil,omitempty" name:"CustomLabels"`
}

type HostMetricConfig struct {
	// 采集配置 id
	ConfigId *string `json:"ConfigId,omitnil,omitempty" name:"ConfigId"`

	// 采集配置名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 采集频率,单位ms
	Interval *uint64 `json:"Interval,omitnil,omitempty" name:"Interval"`

	// 采集项.
	HostMetricItems []*HostMetricItem `json:"HostMetricItems,omitnil,omitempty" name:"HostMetricItems"`

	// 机器组 id 列表
	MachineGroupIds []*string `json:"MachineGroupIds,omitnil,omitempty" name:"MachineGroupIds"`

	// 创建时间
	CreateTime *uint64 `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 修改时间
	UpdateTime *uint64 `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`
}

type HostMetricItem struct {
	// 主机指标采集项类型。支持"cpu"，"mem"，"net"，"disk"，"system"。
	// 
	// - cpu：CPU
	// - mem：内存
	// - net：网络
	// - disk：磁盘
	// - system：系统
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`
}

type Instance struct {
	// 实例信息
	Values []*string `json:"Values,omitnil,omitempty" name:"Values"`
}

type InstanceConfig struct {
	// 实例维度
	InstanceDimension []*string `json:"InstanceDimension,omitnil,omitempty" name:"InstanceDimension"`

	// 实例值
	Instances []*Instance `json:"Instances,omitnil,omitempty" name:"Instances"`
}

type InstanceData struct {
	// 云监控指标名称
	// 注意：此字段可能返回 null，表示取不到有效值。
	MetricName *string `json:"MetricName,omitnil,omitempty" name:"MetricName"`

	// CLS指标名称
	// 注意：此字段可能返回 null，表示取不到有效值。
	CLSMetricName *string `json:"CLSMetricName,omitnil,omitempty" name:"CLSMetricName"`

	// 云产品命名空间
	// 注意：此字段可能返回 null，表示取不到有效值。
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// 实例信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	Dimensions []*Dimension `json:"Dimensions,omitnil,omitempty" name:"Dimensions"`

	// 周期,单位：秒
	// 注意：此字段可能返回 null，表示取不到有效值。
	Period *uint64 `json:"Period,omitnil,omitempty" name:"Period"`

	// 指标统计值
	// 注意：此字段可能返回 null，表示取不到有效值。
	Value *float64 `json:"Value,omitnil,omitempty" name:"Value"`

	// 错误信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	ErrMsg *string `json:"ErrMsg,omitnil,omitempty" name:"ErrMsg"`
}

type JsonExpandInfo struct {
	// <p>是否开启JSON嵌套展开功能。开启后将对指定JSON字段进行扁平化展开处理</p><p>默认值：无（必选参数）</p>
	Switch *bool `json:"Switch,omitnil,omitempty" name:"Switch"`

	// <p>待展开的JSON字段名列表，支持1~3个字段，字段名不可为空串且不可重复 </p><p>入参限制：1. 字段数量：1~3个2. 每个字段名长度不超过128个字符3. 字段名不可为空字符串4. 字段名之间不可重复</p><p>默认值：无（必选参数）</p><p>取值参考：取值：message；描述：示例字段名</p><p>示例：[&quot;message&quot;, &quot;data&quot;, &quot;content&quot;]</p>
	Fields []*string `json:"Fields,omitnil,omitempty" name:"Fields"`

	// <p>展开后是否丢弃原始的嵌套字段。true: 丢弃原始字段只保留展开后的平铺字段; false: 保留原始字段同时增加展开后的平铺字段</p><p>枚举值：</p><ul><li>true / false： 丢弃原字段 / 保留原字段</li></ul><p>默认值：true</p><p>非必选，不传时默认为true</p>
	DropOriginal *bool `json:"DropOriginal,omitnil,omitempty" name:"DropOriginal"`

	// <p>展开后的字段与已有字段发生冲突时的处理策略</p><p>枚举值：</p><ul><li>keep_outer / keep_inner： 保留外层(已存在)字段 / 保留内层(新展开)字段</li></ul><p>默认值：keep_outer</p><p>非必选，不传时默认为keep_outer</p>
	ConflictPolicy *string `json:"ConflictPolicy,omitnil,omitempty" name:"ConflictPolicy"`
}

type JsonInfo struct {
	// 启用标志
	EnableTag *bool `json:"EnableTag,omitnil,omitempty" name:"EnableTag"`

	// 元数据信息列表, 可选值为 __SOURCE__、__FILENAME__、__TIMESTAMP__、__HOSTNAME__。
	// 
	// - __SOURCE__：日志采集的源 IP，示例：10.0.1.2
	// - __FILENAME__：日志采集的文件名，示例：/data/log/nginx/access.log
	// - __TIMESTAMP__：日志时间戳（毫秒级别 Unix 时间戳），按时间范围检索日志时，将自动使用该时间对日志进行检索，在控制台显示为“日志时间”，示例：1640005601188
	// - __HOSTNAME__：日志来源机器名称，需使用2.7.4及以上版本的 Loglistener 才会采集该字段，示例：localhost
	// 注意：此字段可能返回 null，表示取不到有效值。
	MetaFields []*string `json:"MetaFields,omitnil,omitempty" name:"MetaFields"`

	// 投递Json格式，0：字符串方式投递；1:以结构化方式投递
	JsonType *int64 `json:"JsonType,omitnil,omitempty" name:"JsonType"`
}

type KafkaConsumerContent struct {
	// <p>消费数据格式。 0：原始内容；1：JSON。</p>
	Format *int64 `json:"Format,omitnil,omitempty" name:"Format"`

	// <p>是否投递 TAG 信息<br>Format为0时，此字段不需要赋值</p>
	EnableTag *bool `json:"EnableTag,omitnil,omitempty" name:"EnableTag"`

	// <p>元数据信息列表, 可选值为：__SOURCE__、__FILENAME__<br>、__TIMESTAMP__、__HOSTNAME__、__PKGID__<br>Format为0时，此字段不需要赋值</p>
	MetaFields []*string `json:"MetaFields,omitnil,omitempty" name:"MetaFields"`

	// <p>tag数据处理方式：1:不平铺（默认值）；2:平铺。</p><p>不平铺示例：<br>TAG信息：<code>{&quot;__TAG__&quot;:{&quot;fieldA&quot;:200,&quot;fieldB&quot;:&quot;text&quot;}}</code><br>不平铺：<code>{&quot;__TAG__&quot;:{&quot;fieldA&quot;:200,&quot;fieldB&quot;:&quot;text&quot;}}</code></p><p>平铺示例：<br>TAG信息：<code>{&quot;__TAG__&quot;:{&quot;fieldA&quot;:200,&quot;fieldB&quot;:&quot;text&quot;}}</code><br>平铺：<code>{&quot;__TAG__.fieldA&quot;:200,&quot;__TAG__.fieldB&quot;:&quot;text&quot;}</code></p>
	TagTransaction *int64 `json:"TagTransaction,omitnil,omitempty" name:"TagTransaction"`

	// <p>消费数据Json格式：<br>1：不转义（默认格式）<br>2：转义</p><p>投递Json格式。<br>JsonType为1：和原始日志一致，不转义。示例：<br>日志原文：<code>{&quot;a&quot;:&quot;aa&quot;, &quot;b&quot;:{&quot;b1&quot;:&quot;b1b1&quot;, &quot;c1&quot;:&quot;c1c1&quot;}}</code><br>投递到Ckafka：<code>{&quot;a&quot;:&quot;aa&quot;, &quot;b&quot;:{&quot;b1&quot;:&quot;b1b1&quot;, &quot;c1&quot;:&quot;c1c1&quot;}}</code></p><p>JsonType为2：转义。示例：<br>日志原文：<code>{&quot;a&quot;:&quot;aa&quot;, &quot;b&quot;:{&quot;b1&quot;:&quot;b1b1&quot;, &quot;c1&quot;:&quot;c1c1&quot;}}</code><br>投递到Ckafka：<code>{&quot;a&quot;:&quot;aa&quot;,&quot;b&quot;:&quot;{\&quot;b1\&quot;:\&quot;b1b1\&quot;, \&quot;c1\&quot;:\&quot;c1c1\&quot;}&quot;}</code></p>
	JsonType *int64 `json:"JsonType,omitnil,omitempty" name:"JsonType"`

	// <p>数值类型自动转换开关</p><p>枚举值：</p><ul><li>true： JSON 结构中第一层级的 value 中的数字字符串（如 &quot;123&quot; ）会被自动转换为数值类型（int / float）。</li><li>false： JSON 结构中第一层级的 value 中的数字字符串（如 &quot;123&quot; ）为字符串。</li></ul><p>默认值：false</p>
	AutoConvertNumber *bool `json:"AutoConvertNumber,omitnil,omitempty" name:"AutoConvertNumber"`
}

type KafkaProtocolInfo struct {
	// <p>协议类型，支持的协议类型包括 plaintext、sasl_plaintext 或 sasl_ssl。建议使用 sasl_ssl，此协议会进行连接加密同时需要用户认证。</p><ul><li>当IsEncryptionAddr为true时，Protocol必填。</li><li>支持的协议类型如下：<ul><li>plaintext：纯文本无加密协议</li><li>sasl_ssl：SASL 认证 + SSL 加密</li><li>ssl：纯 SSL/TLS 加密协议</li><li>sasl_plaintext：SASL 认证 + 非加密通道</li></ul></li></ul>
	Protocol *string `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// <p>加密类型，支持 PLAIN、SCRAM-SHA-256 或 SCRAM-SHA-512。</p><ul><li>当Protocol为  <code>sasl_plaintext</code> 或 <code>sasl_ssl</code> 时 Mechanism 必填。</li><li>支持加密类型如下<ul><li>PLAIN：明文认证</li><li>SCRAM-SHA-256：基于挑战-响应机制，使用PBKDF2-HMAC-SHA256算法</li><li>SCRAM-SHA-512：增强版SCRAM，使用PBKDF2-HMAC-SHA512算法</li></ul></li></ul>
	Mechanism *string `json:"Mechanism,omitnil,omitempty" name:"Mechanism"`

	// <p>用户名。<br>当Protocol为sasl_plaintext或sasl_ssl时必填</p>
	UserName *string `json:"UserName,omitnil,omitempty" name:"UserName"`

	// <p>用户密码。<br>当Protocol为sasl_plaintext或sasl_ssl时必填</p>
	Password *string `json:"Password,omitnil,omitempty" name:"Password"`

	// <p>是否开启客户端证书验证</p>
	EnableClientCertificate *uint64 `json:"EnableClientCertificate,omitnil,omitempty" name:"EnableClientCertificate"`

	// <p>是否开启服务端证书验证</p>
	EnableServerCertificate *uint64 `json:"EnableServerCertificate,omitnil,omitempty" name:"EnableServerCertificate"`

	// <p>云托管CA证书id</p>
	CACertificateId *string `json:"CACertificateId,omitnil,omitempty" name:"CACertificateId"`

	// <p>云托管服务端证书id</p>
	SVRCertificateId *string `json:"SVRCertificateId,omitnil,omitempty" name:"SVRCertificateId"`
}

type KafkaRechargeInfo struct {
	// <p>Kafka数据订阅配置的ID。</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>日志主题ID</p>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>Kafka导入任务名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>导入Kafka类型，0: 腾讯云CKafka，1: 用户自建Kafka</p>
	KafkaType *uint64 `json:"KafkaType,omitnil,omitempty" name:"KafkaType"`

	// <p>腾讯云CKafka实例ID，KafkaType为0时必填</p>
	KafkaInstance *string `json:"KafkaInstance,omitnil,omitempty" name:"KafkaInstance"`

	// <p>服务地址</p>
	ServerAddr *string `json:"ServerAddr,omitnil,omitempty" name:"ServerAddr"`

	// <p>ServerAddr是否为加密连接</p>
	IsEncryptionAddr *bool `json:"IsEncryptionAddr,omitnil,omitempty" name:"IsEncryptionAddr"`

	// <p>加密访问协议，IsEncryptionAddr参数为true时必填</p>
	Protocol *KafkaProtocolInfo `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// <p>用户需要导入的Kafka相关topic列表，多个topic之间使用半角逗号隔开</p>
	UserKafkaTopics *string `json:"UserKafkaTopics,omitnil,omitempty" name:"UserKafkaTopics"`

	// <p>用户Kafka消费组名称</p>
	ConsumerGroupName *string `json:"ConsumerGroupName,omitnil,omitempty" name:"ConsumerGroupName"`

	// <p>状态 ，1：运行中；2：暂停。</p>
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>导入数据位置，-2:最早（默认），-1：最晚</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>创建时间。格式<code>YYYY-MM-DD HH:MM:SS</code></p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>更新时间。格式<code>YYYY-MM-DD HH:MM:SS</code></p>
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// <p>日志导入规则</p>
	LogRechargeRule *LogRechargeRuleInfo `json:"LogRechargeRule,omitnil,omitempty" name:"LogRechargeRule"`

	// <p>私有网络信息</p>
	NetworkInfo *NetworkInfo `json:"NetworkInfo,omitnil,omitempty" name:"NetworkInfo"`

	// <p>用户kafka拓展信息</p>
	UserKafkaMeta *UserKafkaMeta `json:"UserKafkaMeta,omitnil,omitempty" name:"UserKafkaMeta"`
}

type KeyRegexInfo struct {
	// 需要过滤日志的key
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// key对应的过滤规则regex
	Regex *string `json:"Regex,omitnil,omitempty" name:"Regex"`
}

type KeyValueInfo struct {
	// 需要配置键值或者元字段索引的字段名称，仅支持字母、数字、下划线和-./@，且不能以下划线开头
	// 
	// 注意：
	// 1，元字段（tag）的Key无需额外添加`__TAG__.`前缀，与上传日志时对应的字段Key一致即可，腾讯云控制台展示时将自动添加`__TAG__.`前缀
	// 2，键值索引（KeyValue）及元字段索引（Tag）中的Key总数不能超过300
	// 3，Key的层级不能超过10层，例如a.b.c.d.e.f.g.h.j.k
	// 4，不允许同时包含json父子级字段，例如a及a.b
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 字段的索引描述信息
	Value *ValueInfo `json:"Value,omitnil,omitempty" name:"Value"`
}

type Label struct {
	// 标签的键。有效标签键有两个部分：可选前缀和名称，以斜杠 (/) 分隔。名称部分是必需的，并且必须不超过 63 个字符，以字母数字字符 ([a-z0-9A-Z]) 开头和结尾，中间有破折号(-)、下划线(_)、点(.) 和字母数字。前缀是可选的。如果指定，前缀必须是 DNS 子域：一系列以点 (.) 分隔的 DNS 标签，总长度不超过 253 个字符，后跟斜杠 ( /)。
	// 
	// -  prefix 格式  `[a-z0-9]([-a-z0-9]*[a-z0-9])?(\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)*`
	// -  name 格式 `([A-Za-z0-9][-A-Za-z0-9_.]*)?[A-Za-z0-9]`
	// - key不能重复
	// 注意：此字段可能返回 null，表示取不到有效值。
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 标签键值直接的比较关系。 不同业务场景支持的比较符不同，具体支持那些参考接口业务描述。
	// 例如：`in`、`notin`
	// 注意：此字段可能返回 null，表示取不到有效值。
	Operate *string `json:"Operate,omitnil,omitempty" name:"Operate"`

	// 标签的值.
	// - 最大支持63个字符。
	// - 格式：`([A-Za-z0-9][-A-Za-z0-9_.]*)?[A-Za-z0-9]`
	// 注意：此字段可能返回 null，表示取不到有效值。
	Values []*string `json:"Values,omitnil,omitempty" name:"Values"`
}

type LogConfigInfo struct {
	// 日志主题ID
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 日志集ID
	LogsetId *string `json:"LogsetId,omitnil,omitempty" name:"LogsetId"`

	// 采集日志路径列表
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`

	// 日志类型
	LogType *string `json:"LogType,omitnil,omitempty" name:"LogType"`

	// 提取规则
	ExtractRule *ExtractRuleInfo `json:"ExtractRule,omitnil,omitempty" name:"ExtractRule"`

	// 日志格式化格式
	// 注意：此字段可能返回 null，表示取不到有效值。
	LogFormat *string `json:"LogFormat,omitnil,omitempty" name:"LogFormat"`

	// 黑名单path列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	ExcludePaths []*ExcludePathInfo `json:"ExcludePaths,omitnil,omitempty" name:"ExcludePaths"`

	// 用户自定义解析字符串
	// 注意：此字段可能返回 null，表示取不到有效值。
	UserDefineRule *string `json:"UserDefineRule,omitnil,omitempty" name:"UserDefineRule"`

	// 采集配置ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	ConfigId *string `json:"ConfigId,omitnil,omitempty" name:"ConfigId"`

	// 使用了元数据的机器组ID列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	GroupIds []*string `json:"GroupIds,omitnil,omitempty" name:"GroupIds"`
}

type LogContextInfo struct {
	// 日志来源设备
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`

	// 采集路径
	Filename *string `json:"Filename,omitnil,omitempty" name:"Filename"`

	// 日志内容
	Content *string `json:"Content,omitnil,omitempty" name:"Content"`

	// 日志包序号
	PkgId *string `json:"PkgId,omitnil,omitempty" name:"PkgId"`

	// 日志包内一条日志的序号
	PkgLogId *int64 `json:"PkgLogId,omitnil,omitempty" name:"PkgLogId"`

	// 日志时间戳
	BTime *int64 `json:"BTime,omitnil,omitempty" name:"BTime"`

	// 日志来源主机名称
	HostName *string `json:"HostName,omitnil,omitempty" name:"HostName"`

	// 原始日志(仅在日志创建索引异常时有值)
	RawLog *string `json:"RawLog,omitnil,omitempty" name:"RawLog"`

	// 日志创建索引异常原因(仅在日志创建索引异常时有值)
	IndexStatus *string `json:"IndexStatus,omitnil,omitempty" name:"IndexStatus"`

	// 日志内容的高亮描述信息
	HighLights []*HighLightItem `json:"HighLights,omitnil,omitempty" name:"HighLights"`
}

type LogInfo struct {
	// <p>日志时间，单位ms</p>
	Time *int64 `json:"Time,omitnil,omitempty" name:"Time"`

	// <p>日志主题ID</p>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>日志主题名称</p>
	TopicName *string `json:"TopicName,omitnil,omitempty" name:"TopicName"`

	// <p>日志来源IP</p>
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`

	// <p>日志文件名称</p>
	FileName *string `json:"FileName,omitnil,omitempty" name:"FileName"`

	// <p>日志上报请求包的ID</p>
	PkgId *string `json:"PkgId,omitnil,omitempty" name:"PkgId"`

	// <p>请求包内日志的ID</p>
	PkgLogId *string `json:"PkgLogId,omitnil,omitempty" name:"PkgLogId"`

	// <p>符合检索条件的关键词，一般用于高亮显示。仅支持键值检索，不支持全文检索</p>
	HighLights []*HighLightItem `json:"HighLights,omitnil,omitempty" name:"HighLights"`

	// <p>日志内容的Json序列化字符串</p>
	LogJson *string `json:"LogJson,omitnil,omitempty" name:"LogJson"`

	// <p>日志来源主机名称</p>
	HostName *string `json:"HostName,omitnil,omitempty" name:"HostName"`

	// <p>原始日志(仅在日志创建索引异常时有值)</p>
	RawLog *string `json:"RawLog,omitnil,omitempty" name:"RawLog"`

	// <p>日志创建索引异常原因(仅在日志创建索引异常时有值)</p>
	IndexStatus *string `json:"IndexStatus,omitnil,omitempty" name:"IndexStatus"`

	// <p>日志时间，单位ns</p><p>单位：纳秒</p>
	TimeNanos *int64 `json:"TimeNanos,omitnil,omitempty" name:"TimeNanos"`
}

type LogItem struct {
	// 日志Key
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 日志Value
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

type LogItems struct {
	// 分析结果返回的KV数据对
	Data []*LogItem `json:"Data,omitnil,omitempty" name:"Data"`
}

type LogRechargeRuleInfo struct {
	// <p>导入类型，支持json_log：json格式日志，minimalist_log: 单行全文，fullregex_log: 单行完全正则</p>
	RechargeType *string `json:"RechargeType,omitnil,omitempty" name:"RechargeType"`

	// <p>解析编码格式，0: UTF-8（默认值），1: GBK</p>
	EncodingFormat *uint64 `json:"EncodingFormat,omitnil,omitempty" name:"EncodingFormat"`

	// <p>使用默认时间状态。true：开启后将使用系统当前时间或 Kafka 消息时间戳作为日志时间戳；false：关闭将使用日志中的时间字段作为日志时间戳。 默认：true</p>
	DefaultTimeSwitch *bool `json:"DefaultTimeSwitch,omitnil,omitempty" name:"DefaultTimeSwitch"`

	// <p>整条日志匹配规则，只有RechargeType为fullregex_log时有效</p>
	LogRegex *string `json:"LogRegex,omitnil,omitempty" name:"LogRegex"`

	// <p>解析失败日志是否上传，true表示上传，false表示不上传</p>
	UnMatchLogSwitch *bool `json:"UnMatchLogSwitch,omitnil,omitempty" name:"UnMatchLogSwitch"`

	// <p>解析失败日志的键名称</p>
	UnMatchLogKey *string `json:"UnMatchLogKey,omitnil,omitempty" name:"UnMatchLogKey"`

	// <p>解析失败日志时间来源，0: 系统当前时间，1: Kafka消息时间戳</p>
	UnMatchLogTimeSrc *uint64 `json:"UnMatchLogTimeSrc,omitnil,omitempty" name:"UnMatchLogTimeSrc"`

	// <p>默认时间来源，0: 系统当前时间，1: Kafka消息时间戳</p>
	DefaultTimeSrc *uint64 `json:"DefaultTimeSrc,omitnil,omitempty" name:"DefaultTimeSrc"`

	// <p>时间字段，日志中代表时间的字段名。</p><ul><li>当DefaultTimeSwitch为false，且RechargeType数据提取模式为 <code>json_log</code> JSON-文件日志 或 <code>fullregex_log</code> 单行完全正则-文件日志时， TimeKey不能为空。</li></ul>
	TimeKey *string `json:"TimeKey,omitnil,omitempty" name:"TimeKey"`

	// <p>时间提取正则表达式。</p><ul><li>当DefaultTimeSwitch为false，且RechargeType数据提取模式为 <code>minimalist_log</code> 单行全文-文件日志时， TimeRegex不能为空。</li><li>仅需输入日志中代表时间的字段的正则表达式即可；若匹配到多个字段，将使用第一个。<br> 例：日志原文为：message with time 2022-08-08 14:20:20，则您可以设置提取时间正则为\d\d\d\d-\d\d-\d\d \d\d:\d\d:\d\d</li></ul>
	TimeRegex *string `json:"TimeRegex,omitnil,omitempty" name:"TimeRegex"`

	// <p>时间字段格式。</p><ul><li>当DefaultTimeSwitch为false时， TimeFormat不能为空。</li></ul>
	TimeFormat *string `json:"TimeFormat,omitnil,omitempty" name:"TimeFormat"`

	// <p>时间字段时区。</p><ul><li><p>当DefaultTimeSwitch为false时， TimeZone不能为空。</p></li><li><p>时区格式规则<br>前缀：使用 GMT 或 UTC 作为时区基准<br>偏移量：</p><ul><li><code>-</code> 表示西时区（比基准时间晚）</li><li><code>+</code> 表示东时区（比基准时间早）</li><li>格式为 ±HH:MM（小时:分钟）</li></ul></li><li><p>当前支持：<br><pre><code>&quot;GMT-12:00&quot; &quot;GMT-11:00&quot; &quot;GMT-10:00&quot; &quot;GMT-09:30&quot; &quot;GMT-09:00&quot; &quot;GMT-08:00&quot; &quot;GMT-07:00&quot; &quot;GMT-06:00&quot; &quot;GMT-05:00&quot; &quot;GMT-04:00&quot; &quot;GMT-03:30&quot; &quot;GMT-03:00&quot; &quot;GMT-02:00&quot; &quot;GMT-01:00&quot; &quot;GMT+00:00&quot;&quot;GMT+01:00&quot;&quot;GMT+02:00&quot;&quot;GMT+03:30&quot;&quot;GMT+04:00&quot;&quot;GMT+04:30&quot;&quot;GMT+05:00&quot;&quot;GMT+05:30&quot;&quot;GMT+05:45&quot;&quot;GMT+06:00&quot;&quot;GMT+06:30&quot;&quot;GMT+07:00&quot;&quot;GMT+08:00&quot;&quot;GMT+09:00&quot;&quot;GMT+09:30&quot;&quot;GMT+10:00&quot;&quot;GMT+10:30&quot;&quot;GMT+11:00&quot;&quot;GMT+11:30&quot;&quot;GMT+12:00&quot;&quot;GMT+12:45&quot;&quot;GMT+13:00&quot;&quot;GMT+14:00&quot;&quot;UTC-11:00&quot;&quot;UTC-10:00&quot;&quot;UTC-09:00&quot;&quot;UTC-08:00&quot;&quot;UTC-12:00&quot;&quot;UTC-07:00&quot;&quot;UTC-06:00&quot;&quot;UTC-05:00&quot;&quot;UTC-04:30&quot;&quot;UTC-04:00&quot;&quot;UTC-03:30&quot;&quot;UTC-03:00&quot;&quot;UTC-02:00&quot;&quot;UTC-01:00&quot;&quot;UTC+00:00&quot;&quot;UTC+01:00&quot;&quot;UTC+02:00&quot;&quot;UTC+03:00&quot;&quot;UTC+03:30&quot;&quot;UTC+04:00&quot;&quot;UTC+04:30&quot;&quot;UTC+05:00&quot;&quot;UTC+05:45&quot;&quot;UTC+06:00&quot;&quot;UTC+06:30&quot;&quot;UTC+07:00&quot;&quot;UTC+08:00&quot;&quot;UTC+09:00&quot;&quot;UTC+09:30&quot;&quot;UTC+10:00&quot;&quot;UTC+11:00&quot;&quot;UTC+12:00&quot;&quot;UTC+13:00&quot;</code></pre></p></li></ul>
	TimeZone *string `json:"TimeZone,omitnil,omitempty" name:"TimeZone"`

	// <p>元数据信息，Kafka导入支持kafka_topic,kafka_partition,kafka_offset,kafka_timestamp</p>
	Metadata []*string `json:"Metadata,omitnil,omitempty" name:"Metadata"`

	// <p>日志Key列表，RechargeType为full_regex_log、delimiter_log时必填</p>
	Keys []*string `json:"Keys,omitnil,omitempty" name:"Keys"`

	// <p>json解析模式，开启首层数据解析</p>
	ParseArray *bool `json:"ParseArray,omitnil,omitempty" name:"ParseArray"`

	// <p>分隔符解析模式-分隔符<br>当解析格式为分隔符提取时，该字段必填</p>
	Delimiter *string `json:"Delimiter,omitnil,omitempty" name:"Delimiter"`

	// <p>JSON嵌套展开配置。仅RechargeType为json_log时生效，不传表示不开启。</p>
	JsonExpand *JsonExpandInfo `json:"JsonExpand,omitnil,omitempty" name:"JsonExpand"`
}

type LogsetInfo struct {
	// 日志集ID
	LogsetId *string `json:"LogsetId,omitnil,omitempty" name:"LogsetId"`

	// 日志集名称
	LogsetName *string `json:"LogsetName,omitnil,omitempty" name:"LogsetName"`

	// 创建时间。格式 `YYYY-MM-DD HH:MM:SS`
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 若AssumerUin非空，则表示创建该日志集的服务方Uin
	AssumerUin *uint64 `json:"AssumerUin,omitnil,omitempty" name:"AssumerUin"`

	// 云产品标识，日志集由其它云产品创建时，该字段会显示云产品名称，例如CDN、TKE
	AssumerName *string `json:"AssumerName,omitnil,omitempty" name:"AssumerName"`

	// 日志集绑定的标签
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// 日志集下日志主题的数目
	TopicCount *int64 `json:"TopicCount,omitnil,omitempty" name:"TopicCount"`

	// 若AssumerName非空，则表示创建该日志集的服务方角色
	RoleName *string `json:"RoleName,omitnil,omitempty" name:"RoleName"`

	// 日志集下指标主题的数目
	MetricTopicCount *int64 `json:"MetricTopicCount,omitnil,omitempty" name:"MetricTopicCount"`
}

type MachineGroupInfo struct {
	// 机器组ID
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// 机器组名称
	GroupName *string `json:"GroupName,omitnil,omitempty" name:"GroupName"`

	// 机器组类型
	MachineGroupType *MachineGroupTypeInfo `json:"MachineGroupType,omitnil,omitempty" name:"MachineGroupType"`

	// 创建时间
	// 时间格式：yyyy-MM-dd HH:mm:ss
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 机器组绑定的标签列表
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// 是否开启机器组自动更新
	AutoUpdate *string `json:"AutoUpdate,omitnil,omitempty" name:"AutoUpdate"`

	// 升级开始时间，建议业务低峰期升级LogListener
	// 时间格式：HH:mm:ss
	UpdateStartTime *string `json:"UpdateStartTime,omitnil,omitempty" name:"UpdateStartTime"`

	// 升级结束时间，建议业务低峰期升级LogListener
	// 时间格式：HH:mm:ss
	UpdateEndTime *string `json:"UpdateEndTime,omitnil,omitempty" name:"UpdateEndTime"`

	// 是否开启服务日志，用于记录因Loglistener 服务自身产生的log，开启后，会创建内部日志集cls_service_logging和日志主题loglistener_status,loglistener_alarm,loglistener_business，不产生计费
	ServiceLogging *bool `json:"ServiceLogging,omitnil,omitempty" name:"ServiceLogging"`

	// 机器组中机器离线定期清理时间，单位天，默认设置30天。
	DelayCleanupTime *int64 `json:"DelayCleanupTime,omitnil,omitempty" name:"DelayCleanupTime"`

	// 机器组元数据信息列表
	MetaTags []*MetaTagInfo `json:"MetaTags,omitnil,omitempty" name:"MetaTags"`

	// 操作系统类型，0: Linux，1: windows
	OSType *uint64 `json:"OSType,omitnil,omitempty" name:"OSType"`
}

type MachineGroupTypeInfo struct {
	// 机器组类型。支持 ip 和 label。
	// - ip：表示该机器组Values中存的是采集机器的ip地址
	// - label：表示该机器组Values中存储的是机器的标签
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 机器描述列表。
	Values []*string `json:"Values,omitnil,omitempty" name:"Values"`
}

type MachineInfo struct {
	// 机器的IP
	Ip *string `json:"Ip,omitnil,omitempty" name:"Ip"`

	// 机器实例ID
	InstanceID *string `json:"InstanceID,omitnil,omitempty" name:"InstanceID"`

	// 机器状态，0:异常，1:正常
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 机器离线时间，空为正常，异常返回具体时间。时间格式：YYYY-MM-DD HH:mm:ss
	OfflineTime *string `json:"OfflineTime,omitnil,omitempty" name:"OfflineTime"`

	// 机器是否开启自动升级。0:关闭，1:开启
	AutoUpdate *int64 `json:"AutoUpdate,omitnil,omitempty" name:"AutoUpdate"`

	// 机器当前版本号。
	Version *string `json:"Version,omitnil,omitempty" name:"Version"`

	// 机器升级功能状态。 0：升级成功；1：升级中；-1：升级失败。
	UpdateStatus *int64 `json:"UpdateStatus,omitnil,omitempty" name:"UpdateStatus"`

	// 机器升级结果标识。
	// 0：成功；1200：升级成功；其他值表示异常。
	ErrCode *int64 `json:"ErrCode,omitnil,omitempty" name:"ErrCode"`

	// 机器升级结果信息。
	// “ok”：成功；“update success”：升级成功；其他值为失败原因。
	ErrMsg *string `json:"ErrMsg,omitnil,omitempty" name:"ErrMsg"`
}

// Predefined struct for user
type MergePartitionRequestParams struct {
	// 日志主题Id
	// - 通过[获取日志主题列表](https://cloud.tencent.com/document/product/614/56454)获取日志主题Id。
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 合并的PartitionId（找到下一个分区InclusiveBeginKey与入参PartitionId对应的ExclusiveEndKey相等，且找到的分区必须是读写分区（Status:readwrite），入参PartitionId与找到的PartitionId设置为只读分区（Status:readonly）,再新建一个新的读写分区） 。[获取分区列表](https://cloud.tencent.com/document/product/614/56470)
	// 
	// 1. 入参PartitionId只能是读写分区（Status的值有readonly，readwrite），且能找到入参PartitionId的下一个可读写分区（找到下一个分区InclusiveBeginKey与入参PartitionId对应的ExclusiveEndKey相等）；
	// 2. 入参PartitionId不能是最后一个分区（PartitionId的ExclusiveEndKey不能是ffffffffffffffffffffffffffffffff）；
	// 3. topic的分区数量是有限制的（默认50个），合并之后不能超过最大分区，否则不能合并。
	PartitionId *int64 `json:"PartitionId,omitnil,omitempty" name:"PartitionId"`
}

type MergePartitionRequest struct {
	*tchttp.BaseRequest
	
	// 日志主题Id
	// - 通过[获取日志主题列表](https://cloud.tencent.com/document/product/614/56454)获取日志主题Id。
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 合并的PartitionId（找到下一个分区InclusiveBeginKey与入参PartitionId对应的ExclusiveEndKey相等，且找到的分区必须是读写分区（Status:readwrite），入参PartitionId与找到的PartitionId设置为只读分区（Status:readonly）,再新建一个新的读写分区） 。[获取分区列表](https://cloud.tencent.com/document/product/614/56470)
	// 
	// 1. 入参PartitionId只能是读写分区（Status的值有readonly，readwrite），且能找到入参PartitionId的下一个可读写分区（找到下一个分区InclusiveBeginKey与入参PartitionId对应的ExclusiveEndKey相等）；
	// 2. 入参PartitionId不能是最后一个分区（PartitionId的ExclusiveEndKey不能是ffffffffffffffffffffffffffffffff）；
	// 3. topic的分区数量是有限制的（默认50个），合并之后不能超过最大分区，否则不能合并。
	PartitionId *int64 `json:"PartitionId,omitnil,omitempty" name:"PartitionId"`
}

func (r *MergePartitionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *MergePartitionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TopicId")
	delete(f, "PartitionId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "MergePartitionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type MergePartitionResponseParams struct {
	// 合并结果集
	Partitions []*PartitionInfo `json:"Partitions,omitnil,omitempty" name:"Partitions"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type MergePartitionResponse struct {
	*tchttp.BaseResponse
	Response *MergePartitionResponseParams `json:"Response"`
}

func (r *MergePartitionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *MergePartitionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type Message struct {
	// <p>角色</p><p>枚举值：</p><ul><li>user： 用户</li><li>assistant： AI助手</li></ul>
	Role *string `json:"Role,omitnil,omitempty" name:"Role"`

	// <p>文本内容</p>
	Content *string `json:"Content,omitnil,omitempty" name:"Content"`

	// <p>思维链内容。<br>用于展示模型思考过程，仅深度思考模式可用。仅作为输出参数返回，在进行多轮对话时，无需传入输入参数中。</p>
	ReasoningContent *string `json:"ReasoningContent,omitnil,omitempty" name:"ReasoningContent"`

	// <p>模型生成的工具调用。仅支持输出参数返回。</p>
	ToolCalls []*ToolCall `json:"ToolCalls,omitnil,omitempty" name:"ToolCalls"`
}

type MetaTagInfo struct {
	// 元数据key
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 元数据value
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

type MetadataInfo struct {
	// 数据格式,rawlog/json
	Format *string `json:"Format,omitnil,omitempty" name:"Format"`

	// 投递字段，包括\_\_SOURCE\_\_、\_\_FILENAME\_\_
	// 、\_\_TIMESTAMP\_\_、\_\_HOSTNAME\_\_、\_\_PKG\_ID\_\_
	MetaFields []*string `json:"MetaFields,omitnil,omitempty" name:"MetaFields"`

	// 是否投递__TAG__字段
	EnableTag *bool `json:"EnableTag,omitnil,omitempty" name:"EnableTag"`

	// JSON是否平铺，投递__TAG__字段时必填
	TagJsonTiled *bool `json:"TagJsonTiled,omitnil,omitempty" name:"TagJsonTiled"`
}

type MetadataItem struct {
	// <p>元数据标签键</p>
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// <p>元数据标签值</p>
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

type MetricCollectConfig struct {
	// 采集配置id
	ConfigId *string `json:"ConfigId,omitnil,omitempty" name:"ConfigId"`

	// 日志主题id。
	TopicIds []*string `json:"TopicIds,omitnil,omitempty" name:"TopicIds"`

	// 采集配置来源。支持 ：`0`、`1`
	// - 0:自建k8s
	// - 1:TKE
	Source *uint64 `json:"Source,omitnil,omitempty" name:"Source"`

	// 机器组id。
	GroupIds []*string `json:"GroupIds,omitnil,omitempty" name:"GroupIds"`

	// 监控类型。支持 ：`0`、`1`，不支持修改
	// 
	// - 0:基础监控
	// - 1:自定义监控, 
	Type *uint64 `json:"Type,omitnil,omitempty" name:"Type"`

	// 采集配置方式。支持 ：`0`、`1`，不支持修改
	// - 0:普通配置方式，Type字段只能为：`1`
	// - 1:YAML导入方式，Type 可以是：`0`或者`1`
	Flag *uint64 `json:"Flag,omitnil,omitempty" name:"Flag"`

	// 名称：长度不超过253字符，校验格式  ` [a-z0-9]([-a-z0-9]*[a-z0-9])?(\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)*`。
	// 注意：此字段可能返回 null，表示取不到有效值。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 采集对象, Flag=0时生效
	// 注意：此字段可能返回 null，表示取不到有效值。
	Spec *MetricSpec `json:"Spec,omitnil,omitempty" name:"Spec"`

	// 标签处理, Flag=0时生效
	// 注意：此字段可能返回 null，表示取不到有效值。
	MetricRelabels []*Relabeling `json:"MetricRelabels,omitnil,omitempty" name:"MetricRelabels"`

	// 自定义元数据, Flag=0时生效
	// 注意：此字段可能返回 null，表示取不到有效值。
	MetricLabel *MetricConfigLabel `json:"MetricLabel,omitnil,omitempty" name:"MetricLabel"`

	// 通信协议 `http`、`https`；Flag=0时生效
	// 注意：此字段可能返回 null，表示取不到有效值。
	Scheme *string `json:"Scheme,omitnil,omitempty" name:"Scheme"`

	// 采集频率,  Flag=0时生效
	// - 校验格式：`^(((\d+)y)?((\d+)w)?((\d+)d)?((\d+)h)?((\d+)m)?((\d+)s)?((\d+)ms)?|0)$`
	// 注意：此字段可能返回 null，表示取不到有效值。
	ScrapeInterval *string `json:"ScrapeInterval,omitnil,omitempty" name:"ScrapeInterval"`

	// 采集超时时间。  Flag=0 && Type=1时生效
	// - format:`^(((\d+)y)?((\d+)w)?((\d+)d)?((\d+)h)?((\d+)m)?((\d+)s)?((\d+)ms)?|0)$`
	// 
	// 注意：此字段可能返回 null，表示取不到有效值。
	ScrapeTimeout *string `json:"ScrapeTimeout,omitnil,omitempty" name:"ScrapeTimeout"`

	// Prometheus如何处理标签之间的冲突。当Flag=0生效，支持`true`,`false`
	// 
	// - `false`:配置数据中冲突的标签重命名
	// - `true`:忽略冲突的服务器端标签
	// 注意：此字段可能返回 null，表示取不到有效值。
	HonorLabels *bool `json:"HonorLabels,omitnil,omitempty" name:"HonorLabels"`

	// 采集配置yaml格式字符串, Flag=1时必填
	// 注意：此字段可能返回 null，表示取不到有效值。
	YamlSpec *MetricYamlSpec `json:"YamlSpec,omitnil,omitempty" name:"YamlSpec"`

	// 操作状态,0:应用,1:暂停
	Operate *uint64 `json:"Operate,omitnil,omitempty" name:"Operate"`

	// 创建时间戳 秒级
	CreateTime *uint64 `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 更新时间戳 秒级
	UpdateTime *uint64 `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`
}

type MetricConfig struct {
	// 指标名称
	MetricName *string `json:"MetricName,omitnil,omitempty" name:"MetricName"`

	// 统计周期,单位:秒（s）
	Periods []*uint64 `json:"Periods,omitnil,omitempty" name:"Periods"`

	// 自定义指标标签
	MetricLabels []*MetricLabel `json:"MetricLabels,omitnil,omitempty" name:"MetricLabels"`
}

type MetricConfigLabel struct {
	// 元数据。
	// 支持
	// - `namespace`
	// - `pod_name`
	// - `pod_ip`
	// - `pod_uid`
	// - `container_name`
	// - `container_id`
	// - `image_name`
	// - `cluster_id`
	// - `node_id`
	// - `node_ip`
	// 注意：此字段可能返回 null，表示取不到有效值。
	Metadata []*string `json:"Metadata,omitnil,omitempty" name:"Metadata"`

	// 元数据Pod Label信息。
	// 注意：此字段可能返回 null，表示取不到有效值。
	Label *AppointLabel `json:"Label,omitnil,omitempty" name:"Label"`

	// 自定义label信息。
	// 注意：此字段可能返回 null，表示取不到有效值。
	CustomLabels []*CustomLabel `json:"CustomLabels,omitnil,omitempty" name:"CustomLabels"`
}

type MetricLabel struct {
	// 指标名称
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 指标内容
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

type MetricSpec struct {
	// 自定义指标采集配置项
	// 注意：此字段可能返回 null，表示取不到有效值。
	CustomSpecs []*CustomMetricSpec `json:"CustomSpecs,omitnil,omitempty" name:"CustomSpecs"`
}

type MetricSubscribeInfo struct {
	// 订阅任务id。
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 日志主题id。
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 订阅任务名称。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 云产品命名空间。
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// 指标配置信息。
	Metrics []*MetricConfig `json:"Metrics,omitnil,omitempty" name:"Metrics"`

	// 实例配置信息。
	InstanceInfo *InstanceConfig `json:"InstanceInfo,omitnil,omitempty" name:"InstanceInfo"`

	// 订阅任务开关。1:暂停 2:启用
	Enable *uint64 `json:"Enable,omitnil,omitempty" name:"Enable"`

	// 订阅任务运行状态。0:创建中 1:暂停 2:运行中 3:异常
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 订阅任务运行异常时的错误信息。
	// 注意：此字段可能返回 null，表示取不到有效值。
	ErrMsg *string `json:"ErrMsg,omitnil,omitempty" name:"ErrMsg"`

	// 创建时间（秒级时间戳）
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreateTime *int64 `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 更新时间（秒级时间戳）
	// 注意：此字段可能返回 null，表示取不到有效值。
	UpdateTime *int64 `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`
}

type MetricYamlSpec struct {
	// yaml监控类型。
	// 支持：
	// - PodMonitor
	// - ServiceMonitor
	// - ScrapeConfig
	// - ScrapeConfig-prometheus
	// 
	// `PodMonitor `,`ServiceMonitor `,`ScrapeConfig ` 属于prometheus-operator
	// `ScrapeConfig-prometheus` 属于prometheus
	// 注意：此字段可能返回 null，表示取不到有效值。
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 配置yaml格式。
	// 例如：Type: ServiceMonitor
	// 
	// 
	// ```
	// apiVersion: monitoring.coreos.com/v1
	// kind: ServiceMonitor
	// metadata:
	//   name: test
	//   namespace: test
	//   labels:
	//     k8s-app1: test
	//     k8s-app2: test
	// spec:
	//   endpoints:
	//     - interval: 15s
	//       port: 8080-8080-tcp
	//       path: /metrics
	//       relabelings:
	//         - action: replace
	//           sourceLabels:
	//             - __meta_kubernetes_pod_label_app
	//           targetLabel: application
	//   namespaceSelector:
	//     matchNames:
	//       - test
	//   selector:
	//     matchLabels:
	//       app: test
	// ```
	// 注意：此字段可能返回 null，表示取不到有效值。
	Spec *string `json:"Spec,omitnil,omitempty" name:"Spec"`
}

// Predefined struct for user
type ModifyAgentApplicationRequestParams struct {
	// <p>应用id</p>
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// <p>应用名称</p><p>参数格式：- 不能为空字符串- 不能包含字符<code>|</code>- 不能超过64字符</p>
	ApplicationName *string `json:"ApplicationName,omitnil,omitempty" name:"ApplicationName"`
}

type ModifyAgentApplicationRequest struct {
	*tchttp.BaseRequest
	
	// <p>应用id</p>
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// <p>应用名称</p><p>参数格式：- 不能为空字符串- 不能包含字符<code>|</code>- 不能超过64字符</p>
	ApplicationName *string `json:"ApplicationName,omitnil,omitempty" name:"ApplicationName"`
}

func (r *ModifyAgentApplicationRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyAgentApplicationRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ApplicationId")
	delete(f, "ApplicationName")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyAgentApplicationRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyAgentApplicationResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyAgentApplicationResponse struct {
	*tchttp.BaseResponse
	Response *ModifyAgentApplicationResponseParams `json:"Response"`
}

func (r *ModifyAgentApplicationResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyAgentApplicationResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyAlarmNoticeRequestParams struct {
	// <p>通知渠道组ID。-通过<a href="https://cloud.tencent.com/document/api/614/56462">获取通知渠道组列表</a>获取通知渠道组ID</p>
	AlarmNoticeId *string `json:"AlarmNoticeId,omitnil,omitempty" name:"AlarmNoticeId"`

	// <p>标签描述列表，通过指定该参数可以同时绑定标签到相应的通知渠道组。最大支持10个标签键值对，并且不能有重复的键值对。</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>通知渠道组名称。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>通知类型。可选值：</p><li> Trigger - 告警触发</li><li> Recovery - 告警恢复</li><li> All - 告警触发和告警恢复</li>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>通知接收对象。</p>
	NoticeReceivers []*NoticeReceiver `json:"NoticeReceivers,omitnil,omitempty" name:"NoticeReceivers"`

	// <p>接口回调信息（包括企业微信等）。</p>
	WebCallbacks []*WebCallback `json:"WebCallbacks,omitnil,omitempty" name:"WebCallbacks"`

	// <p>通知规则。</p><p>注意: </p><ul><li>Type、NoticeReceivers和WebCallbacks是一组配置，NoticeRules是另一组配置，2组配置互斥。</li><li>传其中一组数据，则另一组数据置空。</li></ul>
	NoticeRules []*NoticeRule `json:"NoticeRules,omitnil,omitempty" name:"NoticeRules"`

	// <p>调用链接域名。http:// 或者 https:// 开头，不能/结尾</p>
	JumpDomain *string `json:"JumpDomain,omitnil,omitempty" name:"JumpDomain"`

	// <p>投递日志开关。</p><p>参数值：<br>1：关闭；</p><p>2：开启</p>
	DeliverStatus *uint64 `json:"DeliverStatus,omitnil,omitempty" name:"DeliverStatus"`

	// <p>投递日志配置。</p>
	DeliverConfig *DeliverConfig `json:"DeliverConfig,omitnil,omitempty" name:"DeliverConfig"`

	// <p>免登录操作告警开关。</p><p>参数值：<br>        1：关闭<br>        2：开启（默认开启）</p>
	AlarmShieldStatus *uint64 `json:"AlarmShieldStatus,omitnil,omitempty" name:"AlarmShieldStatus"`

	// <p>告警详情安全认证跳转开关，未传时默认&quot;关闭&quot;</p><p>枚举值：</p><ul><li>1： 关闭（默认值）</li><li>2： 开启</li></ul>
	SecureDetailStatus *uint64 `json:"SecureDetailStatus,omitnil,omitempty" name:"SecureDetailStatus"`

	// <p>统一设定自定义回调参数。</p><ul><li>true: 使用通知内容模板中的自定义回调参数覆盖告警策略中单独配置的请求头及请求内容。</li><li>false:优先使用告警策略中单独配置的请求头及请求内容。</li></ul>
	CallbackPrioritize *bool `json:"CallbackPrioritize,omitnil,omitempty" name:"CallbackPrioritize"`
}

type ModifyAlarmNoticeRequest struct {
	*tchttp.BaseRequest
	
	// <p>通知渠道组ID。-通过<a href="https://cloud.tencent.com/document/api/614/56462">获取通知渠道组列表</a>获取通知渠道组ID</p>
	AlarmNoticeId *string `json:"AlarmNoticeId,omitnil,omitempty" name:"AlarmNoticeId"`

	// <p>标签描述列表，通过指定该参数可以同时绑定标签到相应的通知渠道组。最大支持10个标签键值对，并且不能有重复的键值对。</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>通知渠道组名称。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>通知类型。可选值：</p><li> Trigger - 告警触发</li><li> Recovery - 告警恢复</li><li> All - 告警触发和告警恢复</li>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>通知接收对象。</p>
	NoticeReceivers []*NoticeReceiver `json:"NoticeReceivers,omitnil,omitempty" name:"NoticeReceivers"`

	// <p>接口回调信息（包括企业微信等）。</p>
	WebCallbacks []*WebCallback `json:"WebCallbacks,omitnil,omitempty" name:"WebCallbacks"`

	// <p>通知规则。</p><p>注意: </p><ul><li>Type、NoticeReceivers和WebCallbacks是一组配置，NoticeRules是另一组配置，2组配置互斥。</li><li>传其中一组数据，则另一组数据置空。</li></ul>
	NoticeRules []*NoticeRule `json:"NoticeRules,omitnil,omitempty" name:"NoticeRules"`

	// <p>调用链接域名。http:// 或者 https:// 开头，不能/结尾</p>
	JumpDomain *string `json:"JumpDomain,omitnil,omitempty" name:"JumpDomain"`

	// <p>投递日志开关。</p><p>参数值：<br>1：关闭；</p><p>2：开启</p>
	DeliverStatus *uint64 `json:"DeliverStatus,omitnil,omitempty" name:"DeliverStatus"`

	// <p>投递日志配置。</p>
	DeliverConfig *DeliverConfig `json:"DeliverConfig,omitnil,omitempty" name:"DeliverConfig"`

	// <p>免登录操作告警开关。</p><p>参数值：<br>        1：关闭<br>        2：开启（默认开启）</p>
	AlarmShieldStatus *uint64 `json:"AlarmShieldStatus,omitnil,omitempty" name:"AlarmShieldStatus"`

	// <p>告警详情安全认证跳转开关，未传时默认&quot;关闭&quot;</p><p>枚举值：</p><ul><li>1： 关闭（默认值）</li><li>2： 开启</li></ul>
	SecureDetailStatus *uint64 `json:"SecureDetailStatus,omitnil,omitempty" name:"SecureDetailStatus"`

	// <p>统一设定自定义回调参数。</p><ul><li>true: 使用通知内容模板中的自定义回调参数覆盖告警策略中单独配置的请求头及请求内容。</li><li>false:优先使用告警策略中单独配置的请求头及请求内容。</li></ul>
	CallbackPrioritize *bool `json:"CallbackPrioritize,omitnil,omitempty" name:"CallbackPrioritize"`
}

func (r *ModifyAlarmNoticeRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyAlarmNoticeRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "AlarmNoticeId")
	delete(f, "Tags")
	delete(f, "Name")
	delete(f, "Type")
	delete(f, "NoticeReceivers")
	delete(f, "WebCallbacks")
	delete(f, "NoticeRules")
	delete(f, "JumpDomain")
	delete(f, "DeliverStatus")
	delete(f, "DeliverConfig")
	delete(f, "AlarmShieldStatus")
	delete(f, "SecureDetailStatus")
	delete(f, "CallbackPrioritize")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyAlarmNoticeRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyAlarmNoticeResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyAlarmNoticeResponse struct {
	*tchttp.BaseResponse
	Response *ModifyAlarmNoticeResponseParams `json:"Response"`
}

func (r *ModifyAlarmNoticeResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyAlarmNoticeResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyAlarmRequestParams struct {
	// <p>告警策略ID。-通过<a href="https://cloud.tencent.com/document/product/614/56461">获取告警策略列表</a>获取告警策略ID</p>
	AlarmId *string `json:"AlarmId,omitnil,omitempty" name:"AlarmId"`

	// <p>告警策略名称。最大支持255个字节，不支持 &#39;|&#39;。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>监控任务运行时间点。</p>
	MonitorTime *MonitorTime `json:"MonitorTime,omitnil,omitempty" name:"MonitorTime"`

	// <p>告警信息发送的触发条件。</p><p>注意:  </p><ul><li>Condition和AlarmLevel是一组配置，MultiConditions是另一组配置，2组配置互斥。</li></ul>
	Condition *string `json:"Condition,omitnil,omitempty" name:"Condition"`

	// <p>告警级别。</p><p>0:警告(Warn);1:提醒(Info);2:紧急 (Critical)</p><p>注意:  </p><ul><li>Condition和AlarmLevel是一组配置，MultiConditions是另一组配置，2组配置互斥。</li></ul>
	AlarmLevel *uint64 `json:"AlarmLevel,omitnil,omitempty" name:"AlarmLevel"`

	// <p>多触发条件。 </p><p>注意:  </p><ul><li>Condition和AlarmLevel是一组配置，MultiConditions是另一组配置，2组配置互斥。</li></ul>
	MultiConditions []*MultiCondition `json:"MultiConditions,omitnil,omitempty" name:"MultiConditions"`

	// <p>持续周期。持续满足触发条件TriggerCount个周期后，再进行告警；最小值为1，最大值为2000。</p>
	TriggerCount *int64 `json:"TriggerCount,omitnil,omitempty" name:"TriggerCount"`

	// <p>告警重复的周期。单位是分钟。取值范围是0~1440。</p>
	AlarmPeriod *int64 `json:"AlarmPeriod,omitnil,omitempty" name:"AlarmPeriod"`

	// <p>监控对象列表。</p>
	AlarmTargets []*AlarmTarget `json:"AlarmTargets,omitnil,omitempty" name:"AlarmTargets"`

	// <p>是否开启告警策略。</p>
	Status *bool `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>该参数已废弃，请使用Status参数控制是否开启告警策略。</p>
	//
	// Deprecated: Enable is deprecated.
	Enable *bool `json:"Enable,omitnil,omitempty" name:"Enable"`

	// <p>用户自定义告警内容</p>
	MessageTemplate *string `json:"MessageTemplate,omitnil,omitempty" name:"MessageTemplate"`

	// <p>用户自定义回调</p>
	CallBack *CallBackInfo `json:"CallBack,omitnil,omitempty" name:"CallBack"`

	// <p>多维分析</p>
	Analysis []*AnalysisDimensional `json:"Analysis,omitnil,omitempty" name:"Analysis"`

	// <p>分组触发状态。true：开启，false：关闭（默认）</p>
	GroupTriggerStatus *bool `json:"GroupTriggerStatus,omitnil,omitempty" name:"GroupTriggerStatus"`

	// <p>分组触发条件。</p>
	GroupTriggerCondition []*string `json:"GroupTriggerCondition,omitnil,omitempty" name:"GroupTriggerCondition"`

	// <p>标签描述列表，通过指定该参数可以同时绑定标签到相应的告警策略。最大支持10个标签键值对，并且不能有重复的键值对。</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>监控对象类型。0:执行语句共用监控对象; 1:每个执行语句单独选择监控对象。<br>当值为1时，AlarmTargets元素个数不能超过10个，AlarmTargets中的Number必须是从1开始的连续正整数，不能重复。</p>
	MonitorObjectType *uint64 `json:"MonitorObjectType,omitnil,omitempty" name:"MonitorObjectType"`

	// <p>告警附加分类信息列表。<br>Classifications元素个数不能超过20个。<br>Classifications元素的Key不能为空，不能重复，长度不能超过50个字符，符合正则 <code>^[a-z]([a-z0-9_]{0,49})$</code>。<br>Classifications元素的Value长度不能超过200个字符。</p>
	Classifications []*AlarmClassification `json:"Classifications,omitnil,omitempty" name:"Classifications"`

	// <p>关联的日志服务告警通知渠道组列表。-通过<a href="https://cloud.tencent.com/document/product/614/56462">获取通知渠道组列表</a>获取关联的告警通知渠道组列表，和MonitorNotice互斥</p>
	AlarmNoticeIds []*string `json:"AlarmNoticeIds,omitnil,omitempty" name:"AlarmNoticeIds"`

	// <p>关联的可观测平台通知模板，与 AlarmNoticeIds 参数互斥，不能同时使用</p>
	MonitorNotice *MonitorNotice `json:"MonitorNotice,omitnil,omitempty" name:"MonitorNotice"`
}

type ModifyAlarmRequest struct {
	*tchttp.BaseRequest
	
	// <p>告警策略ID。-通过<a href="https://cloud.tencent.com/document/product/614/56461">获取告警策略列表</a>获取告警策略ID</p>
	AlarmId *string `json:"AlarmId,omitnil,omitempty" name:"AlarmId"`

	// <p>告警策略名称。最大支持255个字节，不支持 &#39;|&#39;。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>监控任务运行时间点。</p>
	MonitorTime *MonitorTime `json:"MonitorTime,omitnil,omitempty" name:"MonitorTime"`

	// <p>告警信息发送的触发条件。</p><p>注意:  </p><ul><li>Condition和AlarmLevel是一组配置，MultiConditions是另一组配置，2组配置互斥。</li></ul>
	Condition *string `json:"Condition,omitnil,omitempty" name:"Condition"`

	// <p>告警级别。</p><p>0:警告(Warn);1:提醒(Info);2:紧急 (Critical)</p><p>注意:  </p><ul><li>Condition和AlarmLevel是一组配置，MultiConditions是另一组配置，2组配置互斥。</li></ul>
	AlarmLevel *uint64 `json:"AlarmLevel,omitnil,omitempty" name:"AlarmLevel"`

	// <p>多触发条件。 </p><p>注意:  </p><ul><li>Condition和AlarmLevel是一组配置，MultiConditions是另一组配置，2组配置互斥。</li></ul>
	MultiConditions []*MultiCondition `json:"MultiConditions,omitnil,omitempty" name:"MultiConditions"`

	// <p>持续周期。持续满足触发条件TriggerCount个周期后，再进行告警；最小值为1，最大值为2000。</p>
	TriggerCount *int64 `json:"TriggerCount,omitnil,omitempty" name:"TriggerCount"`

	// <p>告警重复的周期。单位是分钟。取值范围是0~1440。</p>
	AlarmPeriod *int64 `json:"AlarmPeriod,omitnil,omitempty" name:"AlarmPeriod"`

	// <p>监控对象列表。</p>
	AlarmTargets []*AlarmTarget `json:"AlarmTargets,omitnil,omitempty" name:"AlarmTargets"`

	// <p>是否开启告警策略。</p>
	Status *bool `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>该参数已废弃，请使用Status参数控制是否开启告警策略。</p>
	Enable *bool `json:"Enable,omitnil,omitempty" name:"Enable"`

	// <p>用户自定义告警内容</p>
	MessageTemplate *string `json:"MessageTemplate,omitnil,omitempty" name:"MessageTemplate"`

	// <p>用户自定义回调</p>
	CallBack *CallBackInfo `json:"CallBack,omitnil,omitempty" name:"CallBack"`

	// <p>多维分析</p>
	Analysis []*AnalysisDimensional `json:"Analysis,omitnil,omitempty" name:"Analysis"`

	// <p>分组触发状态。true：开启，false：关闭（默认）</p>
	GroupTriggerStatus *bool `json:"GroupTriggerStatus,omitnil,omitempty" name:"GroupTriggerStatus"`

	// <p>分组触发条件。</p>
	GroupTriggerCondition []*string `json:"GroupTriggerCondition,omitnil,omitempty" name:"GroupTriggerCondition"`

	// <p>标签描述列表，通过指定该参数可以同时绑定标签到相应的告警策略。最大支持10个标签键值对，并且不能有重复的键值对。</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>监控对象类型。0:执行语句共用监控对象; 1:每个执行语句单独选择监控对象。<br>当值为1时，AlarmTargets元素个数不能超过10个，AlarmTargets中的Number必须是从1开始的连续正整数，不能重复。</p>
	MonitorObjectType *uint64 `json:"MonitorObjectType,omitnil,omitempty" name:"MonitorObjectType"`

	// <p>告警附加分类信息列表。<br>Classifications元素个数不能超过20个。<br>Classifications元素的Key不能为空，不能重复，长度不能超过50个字符，符合正则 <code>^[a-z]([a-z0-9_]{0,49})$</code>。<br>Classifications元素的Value长度不能超过200个字符。</p>
	Classifications []*AlarmClassification `json:"Classifications,omitnil,omitempty" name:"Classifications"`

	// <p>关联的日志服务告警通知渠道组列表。-通过<a href="https://cloud.tencent.com/document/product/614/56462">获取通知渠道组列表</a>获取关联的告警通知渠道组列表，和MonitorNotice互斥</p>
	AlarmNoticeIds []*string `json:"AlarmNoticeIds,omitnil,omitempty" name:"AlarmNoticeIds"`

	// <p>关联的可观测平台通知模板，与 AlarmNoticeIds 参数互斥，不能同时使用</p>
	MonitorNotice *MonitorNotice `json:"MonitorNotice,omitnil,omitempty" name:"MonitorNotice"`
}

func (r *ModifyAlarmRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyAlarmRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "AlarmId")
	delete(f, "Name")
	delete(f, "MonitorTime")
	delete(f, "Condition")
	delete(f, "AlarmLevel")
	delete(f, "MultiConditions")
	delete(f, "TriggerCount")
	delete(f, "AlarmPeriod")
	delete(f, "AlarmTargets")
	delete(f, "Status")
	delete(f, "Enable")
	delete(f, "MessageTemplate")
	delete(f, "CallBack")
	delete(f, "Analysis")
	delete(f, "GroupTriggerStatus")
	delete(f, "GroupTriggerCondition")
	delete(f, "Tags")
	delete(f, "MonitorObjectType")
	delete(f, "Classifications")
	delete(f, "AlarmNoticeIds")
	delete(f, "MonitorNotice")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyAlarmRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyAlarmResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyAlarmResponse struct {
	*tchttp.BaseResponse
	Response *ModifyAlarmResponseParams `json:"Response"`
}

func (r *ModifyAlarmResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyAlarmResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyAlarmShieldRequestParams struct {
	// 屏蔽规则ID。-通过[获取告警屏蔽配置规则](https://cloud.tencent.com/document/api/614/103650)获取屏蔽规则ID
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 通知渠道组id。-通过[获取告警屏蔽配置规则](https://cloud.tencent.com/document/api/614/103650)获取通知渠道组id
	AlarmNoticeId *string `json:"AlarmNoticeId,omitnil,omitempty" name:"AlarmNoticeId"`

	// 屏蔽开始时间，秒级(s)时间戳。
	StartTime *uint64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 屏蔽结束时间，秒级(s)时间戳。
	EndTime *uint64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 屏蔽类型。1：屏蔽所有通知，2：按照Rule参数屏蔽匹配规则的通知。
	Type *uint64 `json:"Type,omitnil,omitempty" name:"Type"`

	// 屏蔽规则，当Type为2时必填。规则填写方式详见[产品文档](https://cloud.tencent.com/document/product/614/103178#rule)。
	Rule *string `json:"Rule,omitnil,omitempty" name:"Rule"`

	// 屏蔽原因。
	Reason *string `json:"Reason,omitnil,omitempty" name:"Reason"`

	// 规则状态。只有规则状态为生效中（status:1）时，才能将其修改为已失效（status:2）。
	// 枚举：0（未生效），1（生效中），2（已失效）
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`
}

type ModifyAlarmShieldRequest struct {
	*tchttp.BaseRequest
	
	// 屏蔽规则ID。-通过[获取告警屏蔽配置规则](https://cloud.tencent.com/document/api/614/103650)获取屏蔽规则ID
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 通知渠道组id。-通过[获取告警屏蔽配置规则](https://cloud.tencent.com/document/api/614/103650)获取通知渠道组id
	AlarmNoticeId *string `json:"AlarmNoticeId,omitnil,omitempty" name:"AlarmNoticeId"`

	// 屏蔽开始时间，秒级(s)时间戳。
	StartTime *uint64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 屏蔽结束时间，秒级(s)时间戳。
	EndTime *uint64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 屏蔽类型。1：屏蔽所有通知，2：按照Rule参数屏蔽匹配规则的通知。
	Type *uint64 `json:"Type,omitnil,omitempty" name:"Type"`

	// 屏蔽规则，当Type为2时必填。规则填写方式详见[产品文档](https://cloud.tencent.com/document/product/614/103178#rule)。
	Rule *string `json:"Rule,omitnil,omitempty" name:"Rule"`

	// 屏蔽原因。
	Reason *string `json:"Reason,omitnil,omitempty" name:"Reason"`

	// 规则状态。只有规则状态为生效中（status:1）时，才能将其修改为已失效（status:2）。
	// 枚举：0（未生效），1（生效中），2（已失效）
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`
}

func (r *ModifyAlarmShieldRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyAlarmShieldRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TaskId")
	delete(f, "AlarmNoticeId")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "Type")
	delete(f, "Rule")
	delete(f, "Reason")
	delete(f, "Status")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyAlarmShieldRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyAlarmShieldResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyAlarmShieldResponse struct {
	*tchttp.BaseResponse
	Response *ModifyAlarmShieldResponseParams `json:"Response"`
}

func (r *ModifyAlarmShieldResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyAlarmShieldResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyApiKeyStatusRequestParams struct {
	// <p>应用ID</p>
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// <p>API Key ID</p>
	ApiKeyId *string `json:"ApiKeyId,omitnil,omitempty" name:"ApiKeyId"`

	// <p>目标状态：1启用，0禁用</p>
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`
}

type ModifyApiKeyStatusRequest struct {
	*tchttp.BaseRequest
	
	// <p>应用ID</p>
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// <p>API Key ID</p>
	ApiKeyId *string `json:"ApiKeyId,omitnil,omitempty" name:"ApiKeyId"`

	// <p>目标状态：1启用，0禁用</p>
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`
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
	delete(f, "ApplicationId")
	delete(f, "ApiKeyId")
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
type ModifyCLSDeliverTaskRequestParams struct {
	// <p>任务id</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>任务名称</p><p>参数格式：<code>^[a-zA-Z0-9_-]{1,64}$</code></p>
	TaskName *string `json:"TaskName,omitnil,omitempty" name:"TaskName"`

	// <p>源主题信息</p>
	SourceTopicConfig *SourceTopicConfig `json:"SourceTopicConfig,omitnil,omitempty" name:"SourceTopicConfig"`

	// <p>目标主题信息</p>
	TargetTopicConfig *TargetTopicConfig `json:"TargetTopicConfig,omitnil,omitempty" name:"TargetTopicConfig"`

	// <p>投递规则</p>
	DeliverRule *DeliverRule `json:"DeliverRule,omitnil,omitempty" name:"DeliverRule"`

	// <p>状态</p><p>枚举值：</p><ul><li>0： 运行</li><li>1： 暂停</li></ul>
	Enable *uint64 `json:"Enable,omitnil,omitempty" name:"Enable"`

	// <p>是否开启投递服务日志。</p><p>枚举值：</p><ul><li>1： 关闭</li><li>2： 开启</li></ul>
	HasServicesLog *uint64 `json:"HasServicesLog,omitnil,omitempty" name:"HasServicesLog"`

	// <p>日志附加信息配置</p>
	AppendFieldConfig *AppendFieldConfigInfo `json:"AppendFieldConfig,omitnil,omitempty" name:"AppendFieldConfig"`
}

type ModifyCLSDeliverTaskRequest struct {
	*tchttp.BaseRequest
	
	// <p>任务id</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>任务名称</p><p>参数格式：<code>^[a-zA-Z0-9_-]{1,64}$</code></p>
	TaskName *string `json:"TaskName,omitnil,omitempty" name:"TaskName"`

	// <p>源主题信息</p>
	SourceTopicConfig *SourceTopicConfig `json:"SourceTopicConfig,omitnil,omitempty" name:"SourceTopicConfig"`

	// <p>目标主题信息</p>
	TargetTopicConfig *TargetTopicConfig `json:"TargetTopicConfig,omitnil,omitempty" name:"TargetTopicConfig"`

	// <p>投递规则</p>
	DeliverRule *DeliverRule `json:"DeliverRule,omitnil,omitempty" name:"DeliverRule"`

	// <p>状态</p><p>枚举值：</p><ul><li>0： 运行</li><li>1： 暂停</li></ul>
	Enable *uint64 `json:"Enable,omitnil,omitempty" name:"Enable"`

	// <p>是否开启投递服务日志。</p><p>枚举值：</p><ul><li>1： 关闭</li><li>2： 开启</li></ul>
	HasServicesLog *uint64 `json:"HasServicesLog,omitnil,omitempty" name:"HasServicesLog"`

	// <p>日志附加信息配置</p>
	AppendFieldConfig *AppendFieldConfigInfo `json:"AppendFieldConfig,omitnil,omitempty" name:"AppendFieldConfig"`
}

func (r *ModifyCLSDeliverTaskRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCLSDeliverTaskRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TaskId")
	delete(f, "TaskName")
	delete(f, "SourceTopicConfig")
	delete(f, "TargetTopicConfig")
	delete(f, "DeliverRule")
	delete(f, "Enable")
	delete(f, "HasServicesLog")
	delete(f, "AppendFieldConfig")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyCLSDeliverTaskRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCLSDeliverTaskResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyCLSDeliverTaskResponse struct {
	*tchttp.BaseResponse
	Response *ModifyCLSDeliverTaskResponseParams `json:"Response"`
}

func (r *ModifyCLSDeliverTaskResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCLSDeliverTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudProductLogCollectionRequestParams struct {
	// <p>实例ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>云产品标识，支持枚举：CDS、CWP、CDB、TDSQL-C、MongoDB、TDStore、DCDB、MariaDB、PostgreSQL、BH、APIS</p>
	AssumerName *string `json:"AssumerName,omitnil,omitempty" name:"AssumerName"`

	// <p>日志类型，支持枚举：CDS-AUDIT、CDS-RISK、CDB-AUDIT、TDSQL-C-AUDIT、MongoDB-AUDIT、MongoDB-SlowLog、MongoDB-ErrorLog、TDMYSQL-SLOW、DCDB-AUDIT、DCDB-SLOW、DCDB-ERROR、MariaDB-AUDIT、MariaDB-SLOW、MariaDB-ERROR、PostgreSQL-SLOW、PostgreSQL-ERROR、PostgreSQL-AUDIT、BH-FILELOG、BH-COMMANDLOG、APIS-ACCESS</p>
	LogType *string `json:"LogType,omitnil,omitempty" name:"LogType"`

	// <p>云产品地域。 不同日志类型(LogType)地域入參格式存在差异， 请参考如下示例：</p><ul><li>CDS所有日志类型：ap-guangzhou</li><li>CDB-AUDIT: gz</li><li>TDSQL-C-AUDIT: gz</li><li>MongoDB-AUDIT: gz</li><li>MongoDB-SlowLog：ap-guangzhou</li><li>MongoDB-ErrorLog：ap-guangzhou</li><li>TDMYSQL-SLOW：gz</li><li>DCDB所有日志类型：gz</li><li>MariaDB所有日志类型：gz</li><li>PostgreSQL所有日志类型：gz</li><li>BH所有日志类型：overseas-polaris(中国香港地区和其他)/fsi-polaris(金融区)/general-polaris(普通区)/intl-sg-prod(国际站)</li><li>APIS所有日志类型：gz</li></ul>
	CloudProductRegion *string `json:"CloudProductRegion,omitnil,omitempty" name:"CloudProductRegion"`

	// <p>日志配置拓展信息， 一般用于存储额外的日志投递配置</p>
	Extend *string `json:"Extend,omitnil,omitempty" name:"Extend"`

	// <p>标签描述列表，通过指定该参数可以同时绑定标签到相应的logset和topic。最大支持10个标签键值对，同一个资源只能绑定到同一个标签键下。</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`
}

type ModifyCloudProductLogCollectionRequest struct {
	*tchttp.BaseRequest
	
	// <p>实例ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>云产品标识，支持枚举：CDS、CWP、CDB、TDSQL-C、MongoDB、TDStore、DCDB、MariaDB、PostgreSQL、BH、APIS</p>
	AssumerName *string `json:"AssumerName,omitnil,omitempty" name:"AssumerName"`

	// <p>日志类型，支持枚举：CDS-AUDIT、CDS-RISK、CDB-AUDIT、TDSQL-C-AUDIT、MongoDB-AUDIT、MongoDB-SlowLog、MongoDB-ErrorLog、TDMYSQL-SLOW、DCDB-AUDIT、DCDB-SLOW、DCDB-ERROR、MariaDB-AUDIT、MariaDB-SLOW、MariaDB-ERROR、PostgreSQL-SLOW、PostgreSQL-ERROR、PostgreSQL-AUDIT、BH-FILELOG、BH-COMMANDLOG、APIS-ACCESS</p>
	LogType *string `json:"LogType,omitnil,omitempty" name:"LogType"`

	// <p>云产品地域。 不同日志类型(LogType)地域入參格式存在差异， 请参考如下示例：</p><ul><li>CDS所有日志类型：ap-guangzhou</li><li>CDB-AUDIT: gz</li><li>TDSQL-C-AUDIT: gz</li><li>MongoDB-AUDIT: gz</li><li>MongoDB-SlowLog：ap-guangzhou</li><li>MongoDB-ErrorLog：ap-guangzhou</li><li>TDMYSQL-SLOW：gz</li><li>DCDB所有日志类型：gz</li><li>MariaDB所有日志类型：gz</li><li>PostgreSQL所有日志类型：gz</li><li>BH所有日志类型：overseas-polaris(中国香港地区和其他)/fsi-polaris(金融区)/general-polaris(普通区)/intl-sg-prod(国际站)</li><li>APIS所有日志类型：gz</li></ul>
	CloudProductRegion *string `json:"CloudProductRegion,omitnil,omitempty" name:"CloudProductRegion"`

	// <p>日志配置拓展信息， 一般用于存储额外的日志投递配置</p>
	Extend *string `json:"Extend,omitnil,omitempty" name:"Extend"`

	// <p>标签描述列表，通过指定该参数可以同时绑定标签到相应的logset和topic。最大支持10个标签键值对，同一个资源只能绑定到同一个标签键下。</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`
}

func (r *ModifyCloudProductLogCollectionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudProductLogCollectionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "AssumerName")
	delete(f, "LogType")
	delete(f, "CloudProductRegion")
	delete(f, "Extend")
	delete(f, "Tags")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyCloudProductLogCollectionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudProductLogCollectionResponseParams struct {
	// <p>额外信息。如修改topic、logset标签失败。</p>
	Message *string `json:"Message,omitnil,omitempty" name:"Message"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyCloudProductLogCollectionResponse struct {
	*tchttp.BaseResponse
	Response *ModifyCloudProductLogCollectionResponseParams `json:"Response"`
}

func (r *ModifyCloudProductLogCollectionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudProductLogCollectionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyConfigExtraRequestParams struct {
	// 采集配置扩展信息id
	// - 通过[获取特殊采集配置](https://cloud.tencent.com/document/api/614/71164)获取采集配置扩展信息id。
	ConfigExtraId *string `json:"ConfigExtraId,omitnil,omitempty" name:"ConfigExtraId"`

	// 采集配置规程名称，最长63个字符，只能包含小写字符、数字及分隔符（“-”），且必须以小写字符开头，数字或小写字符结尾
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 日志主题id
	// - 通过[获取日志主题列表](https://cloud.tencent.com/document/product/614/56454)获取日志主题Id。
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 自建k8s-节点文件配置信息,包括文件路径、名称及元数据相关信息。
	// 
	// - 详情参考  [HostFileInfo](https://cloud.tencent.com/document/api/614/56471#HostFileInfo) 文档。
	HostFile *HostFileInfo `json:"HostFile,omitnil,omitempty" name:"HostFile"`

	// 采集配置标记。
	// - 目前只支持label_k8s，用于标记自建k8s集群使用的采集配置
	// - 详情参考 [ ContainerFileInfo](https://cloud.tencent.com/document/api/614/56471#ContainerFileInfo) 文档
	ContainerFile *ContainerFileInfo `json:"ContainerFile,omitnil,omitempty" name:"ContainerFile"`

	// 自建 Kubernetes 容器标准输出配置。不传此对象则保留原配置；传入时整体替换，须同时提供需要保留的容器选择条件。详见 [ContainerStdoutInfo](https://cloud.tencent.com/document/api/614/56471#ContainerStdoutInfo)。
	ContainerStdout *ContainerStdoutInfo `json:"ContainerStdout,omitnil,omitempty" name:"ContainerStdout"`

	// 采集的日志类型，默认为minimalist_log。支持以下类型：
	// - json_log代表：JSON-文件日志（详见[使用 JSON 提取模式采集日志](https://cloud.tencent.com/document/product/614/17419)）；
	// - delimiter_log代表：分隔符-文件日志（详见[使用分隔符提取模式采集日志](https://cloud.tencent.com/document/product/614/17420)）；
	// - minimalist_log代表：单行全文-文件日志（详见[使用单行全文提取模式采集日志](https://cloud.tencent.com/document/product/614/17421)）；
	// - fullregex_log代表：单行完全正则-文件日志（详见[使用单行-完全正则提取模式采集日志](https://cloud.tencent.com/document/product/614/52365)）；
	// - multiline_log代表：多行全文-文件日志（详见[使用多行全文提取模式采集日志](https://cloud.tencent.com/document/product/614/17422)）；
	// - multiline_fullregex_log代表：多行完全正则-文件日志（详见[使用多行-完全正则提取模式采集日志](https://cloud.tencent.com/document/product/614/52366)）；
	// - user_define_log代表：组合解析（适用于多格式嵌套的日志，详见[使用组合解析提取模式采集日志](https://cloud.tencent.com/document/product/614/61310)）。
	LogType *string `json:"LogType,omitnil,omitempty" name:"LogType"`

	// 日志格式化方式，用于容器采集场景。
	// - stdout-docker-json：用于docker容器采集场景
	// - stdout-containerd：用于containerd容器采集场景
	//
	// Deprecated: LogFormat is deprecated.
	LogFormat *string `json:"LogFormat,omitnil,omitempty" name:"LogFormat"`

	// 日志提取规则。不传则保留原规则；传入时整体替换，包括其中的 AdvanceFilterRules。要清除高级过滤，可在新的提取规则中省略 AdvanceFilterRules 或传入空数组；请保留当前日志类型要求的其他提取字段。未同时传入 LogType 时，按配置已有的日志类型校验。
	ExtractRule *ExtractRuleInfo `json:"ExtractRule,omitnil,omitempty" name:"ExtractRule"`

	// 采集黑名单路径列表
	ExcludePaths []*ExcludePathInfo `json:"ExcludePaths,omitnil,omitempty" name:"ExcludePaths"`

	// 组合解析采集规则，用于复杂场景下的日志采集。
	// - 取值参考：[使用组合解析提取模式采集日志
	// ](https://cloud.tencent.com/document/product/614/61310)
	UserDefineRule *string `json:"UserDefineRule,omitnil,omitempty" name:"UserDefineRule"`

	// 容器场景，日志采集输入类型，支持以下三种类型
	// - container_stdout 标准输出
	// - container_file 容器文件
	// - host_file 主机节点文件
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 机器组ID
	// - 通过[获取机器组列表](https://cloud.tencent.com/document/api/614/56438)获取机器组Id。
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// 自建采集配置标
	ConfigFlag *string `json:"ConfigFlag,omitnil,omitempty" name:"ConfigFlag"`

	// 日志集ID
	// - 通过[获取日志集列表](https://cloud.tencent.com/document/api/614/58624)获取日志集Id。
	LogsetId *string `json:"LogsetId,omitnil,omitempty" name:"LogsetId"`

	// 日志集名称
	// - 通过[获取日志集列表](https://cloud.tencent.com/document/api/614/58624)获取日志集名称。
	LogsetName *string `json:"LogsetName,omitnil,omitempty" name:"LogsetName"`

	// 日志主题名称
	// - 通过[获取日志主题列表](https://cloud.tencent.com/document/product/614/56454)获取日志主题名称。
	TopicName *string `json:"TopicName,omitnil,omitempty" name:"TopicName"`

	// 高级采集配置。 Json字符串， Key/Value定义为如下：
	// - ClsAgentFileTimeout(超时属性), 取值范围: 大于等于0的整数， 0为不超时
	// - ClsAgentMaxDepth(最大目录深度)，取值范围: 大于等于0的整数
	// - ClsAgentParseFailMerge(合并解析失败日志)，取值范围: true或false
	// - ClsAgentDefault(自定义默认值，无特殊含义，用于清空其他选项)，建议取值0
	AdvancedConfig *string `json:"AdvancedConfig,omitnil,omitempty" name:"AdvancedConfig"`
}

type ModifyConfigExtraRequest struct {
	*tchttp.BaseRequest
	
	// 采集配置扩展信息id
	// - 通过[获取特殊采集配置](https://cloud.tencent.com/document/api/614/71164)获取采集配置扩展信息id。
	ConfigExtraId *string `json:"ConfigExtraId,omitnil,omitempty" name:"ConfigExtraId"`

	// 采集配置规程名称，最长63个字符，只能包含小写字符、数字及分隔符（“-”），且必须以小写字符开头，数字或小写字符结尾
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 日志主题id
	// - 通过[获取日志主题列表](https://cloud.tencent.com/document/product/614/56454)获取日志主题Id。
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 自建k8s-节点文件配置信息,包括文件路径、名称及元数据相关信息。
	// 
	// - 详情参考  [HostFileInfo](https://cloud.tencent.com/document/api/614/56471#HostFileInfo) 文档。
	HostFile *HostFileInfo `json:"HostFile,omitnil,omitempty" name:"HostFile"`

	// 采集配置标记。
	// - 目前只支持label_k8s，用于标记自建k8s集群使用的采集配置
	// - 详情参考 [ ContainerFileInfo](https://cloud.tencent.com/document/api/614/56471#ContainerFileInfo) 文档
	ContainerFile *ContainerFileInfo `json:"ContainerFile,omitnil,omitempty" name:"ContainerFile"`

	// 自建 Kubernetes 容器标准输出配置。不传此对象则保留原配置；传入时整体替换，须同时提供需要保留的容器选择条件。详见 [ContainerStdoutInfo](https://cloud.tencent.com/document/api/614/56471#ContainerStdoutInfo)。
	ContainerStdout *ContainerStdoutInfo `json:"ContainerStdout,omitnil,omitempty" name:"ContainerStdout"`

	// 采集的日志类型，默认为minimalist_log。支持以下类型：
	// - json_log代表：JSON-文件日志（详见[使用 JSON 提取模式采集日志](https://cloud.tencent.com/document/product/614/17419)）；
	// - delimiter_log代表：分隔符-文件日志（详见[使用分隔符提取模式采集日志](https://cloud.tencent.com/document/product/614/17420)）；
	// - minimalist_log代表：单行全文-文件日志（详见[使用单行全文提取模式采集日志](https://cloud.tencent.com/document/product/614/17421)）；
	// - fullregex_log代表：单行完全正则-文件日志（详见[使用单行-完全正则提取模式采集日志](https://cloud.tencent.com/document/product/614/52365)）；
	// - multiline_log代表：多行全文-文件日志（详见[使用多行全文提取模式采集日志](https://cloud.tencent.com/document/product/614/17422)）；
	// - multiline_fullregex_log代表：多行完全正则-文件日志（详见[使用多行-完全正则提取模式采集日志](https://cloud.tencent.com/document/product/614/52366)）；
	// - user_define_log代表：组合解析（适用于多格式嵌套的日志，详见[使用组合解析提取模式采集日志](https://cloud.tencent.com/document/product/614/61310)）。
	LogType *string `json:"LogType,omitnil,omitempty" name:"LogType"`

	// 日志格式化方式，用于容器采集场景。
	// - stdout-docker-json：用于docker容器采集场景
	// - stdout-containerd：用于containerd容器采集场景
	LogFormat *string `json:"LogFormat,omitnil,omitempty" name:"LogFormat"`

	// 日志提取规则。不传则保留原规则；传入时整体替换，包括其中的 AdvanceFilterRules。要清除高级过滤，可在新的提取规则中省略 AdvanceFilterRules 或传入空数组；请保留当前日志类型要求的其他提取字段。未同时传入 LogType 时，按配置已有的日志类型校验。
	ExtractRule *ExtractRuleInfo `json:"ExtractRule,omitnil,omitempty" name:"ExtractRule"`

	// 采集黑名单路径列表
	ExcludePaths []*ExcludePathInfo `json:"ExcludePaths,omitnil,omitempty" name:"ExcludePaths"`

	// 组合解析采集规则，用于复杂场景下的日志采集。
	// - 取值参考：[使用组合解析提取模式采集日志
	// ](https://cloud.tencent.com/document/product/614/61310)
	UserDefineRule *string `json:"UserDefineRule,omitnil,omitempty" name:"UserDefineRule"`

	// 容器场景，日志采集输入类型，支持以下三种类型
	// - container_stdout 标准输出
	// - container_file 容器文件
	// - host_file 主机节点文件
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 机器组ID
	// - 通过[获取机器组列表](https://cloud.tencent.com/document/api/614/56438)获取机器组Id。
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// 自建采集配置标
	ConfigFlag *string `json:"ConfigFlag,omitnil,omitempty" name:"ConfigFlag"`

	// 日志集ID
	// - 通过[获取日志集列表](https://cloud.tencent.com/document/api/614/58624)获取日志集Id。
	LogsetId *string `json:"LogsetId,omitnil,omitempty" name:"LogsetId"`

	// 日志集名称
	// - 通过[获取日志集列表](https://cloud.tencent.com/document/api/614/58624)获取日志集名称。
	LogsetName *string `json:"LogsetName,omitnil,omitempty" name:"LogsetName"`

	// 日志主题名称
	// - 通过[获取日志主题列表](https://cloud.tencent.com/document/product/614/56454)获取日志主题名称。
	TopicName *string `json:"TopicName,omitnil,omitempty" name:"TopicName"`

	// 高级采集配置。 Json字符串， Key/Value定义为如下：
	// - ClsAgentFileTimeout(超时属性), 取值范围: 大于等于0的整数， 0为不超时
	// - ClsAgentMaxDepth(最大目录深度)，取值范围: 大于等于0的整数
	// - ClsAgentParseFailMerge(合并解析失败日志)，取值范围: true或false
	// - ClsAgentDefault(自定义默认值，无特殊含义，用于清空其他选项)，建议取值0
	AdvancedConfig *string `json:"AdvancedConfig,omitnil,omitempty" name:"AdvancedConfig"`
}

func (r *ModifyConfigExtraRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyConfigExtraRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ConfigExtraId")
	delete(f, "Name")
	delete(f, "TopicId")
	delete(f, "HostFile")
	delete(f, "ContainerFile")
	delete(f, "ContainerStdout")
	delete(f, "LogType")
	delete(f, "LogFormat")
	delete(f, "ExtractRule")
	delete(f, "ExcludePaths")
	delete(f, "UserDefineRule")
	delete(f, "Type")
	delete(f, "GroupId")
	delete(f, "ConfigFlag")
	delete(f, "LogsetId")
	delete(f, "LogsetName")
	delete(f, "TopicName")
	delete(f, "AdvancedConfig")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyConfigExtraRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyConfigExtraResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyConfigExtraResponse struct {
	*tchttp.BaseResponse
	Response *ModifyConfigExtraResponseParams `json:"Response"`
}

func (r *ModifyConfigExtraResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyConfigExtraResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyConfigRequestParams struct {
	// <p>采集规则配置ID，通过<a href="https://cloud.tencent.com/document/product/614/58616">获取采集规则配置</a>返回信息获取。</p>
	ConfigId *string `json:"ConfigId,omitnil,omitempty" name:"ConfigId"`

	// <p>采集规则配置名称</p><ul><li>不能包含特殊字符｜</li><li>长度不能超过255字符，超过会被截断</li></ul>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>日志采集路径，包含文件名</p>
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`

	// <p>采集的日志类型。支持以下类型：</p><ul><li>json_log代表：JSON-文件日志（详见<a href="https://cloud.tencent.com/document/product/614/17419">使用 JSON 提取模式采集日志</a>）；</li><li>delimiter_log代表：分隔符-文件日志（详见<a href="https://cloud.tencent.com/document/product/614/17420">使用分隔符提取模式采集日志</a>）；</li><li>minimalist_log代表：单行全文-文件日志（详见<a href="https://cloud.tencent.com/document/product/614/17421">使用单行全文提取模式采集日志</a>）；</li><li>fullregex_log代表：单行完全正则-文件日志（详见<a href="https://cloud.tencent.com/document/product/614/52365">使用单行-完全正则提取模式采集日志</a>）；</li><li>multiline_log代表：多行全文-文件日志（详见<a href="https://cloud.tencent.com/document/product/614/17422">使用多行全文提取模式采集日志</a>）；</li><li>multiline_fullregex_log代表：多行完全正则-文件日志（详见<a href="https://cloud.tencent.com/document/product/614/52366">使用多行-完全正则提取模式采集日志</a>）；</li><li>user_define_log代表：组合解析（适用于多格式嵌套的日志，详见<a href="https://cloud.tencent.com/document/product/614/61310">使用组合解析提取模式采集日志</a>）；</li><li>service_syslog代表：syslog 采集（详见<a href="https://cloud.tencent.com/document/product/614/81454">采集 Syslog</a>）；</li><li>windows_event_log代表：Windows事件日志（详见<a href="https://cloud.tencent.com/document/product/614/96678">采集 Windows 事件日志</a>）。</li><li>journal_log代表：journal日志采集</li></ul>
	LogType *string `json:"LogType,omitnil,omitempty" name:"LogType"`

	// <p>提取规则，如果设置了ExtractRule，则必须设置LogType</p>
	ExtractRule *ExtractRuleInfo `json:"ExtractRule,omitnil,omitempty" name:"ExtractRule"`

	// <p>采集黑名单路径列表</p>
	ExcludePaths []*ExcludePathInfo `json:"ExcludePaths,omitnil,omitempty" name:"ExcludePaths"`

	// <p>采集配置关联的日志主题（TopicId）</p><ul><li>通过<a href="https://cloud.tencent.com/document/product/614/56454">获取日志主题列表</a>获取日志主题Id。</li></ul>
	Output *string `json:"Output,omitnil,omitempty" name:"Output"`

	// <p>用户自定义解析字符串，Json格式序列化的字符串。</p>
	UserDefineRule *string `json:"UserDefineRule,omitnil,omitempty" name:"UserDefineRule"`

	// <p>高级采集配置。 Json字符串， Key/Value定义为如下：</p><ul><li>ClsAgentFileTimeout(超时属性), 取值范围: 大于等于0的整数， 0为不超时</li><li>ClsAgentMaxDepth(最大目录深度)，取值范围: 大于等于0的整数</li><li>ClsAgentParseFailMerge(合并解析失败日志)，取值范围: true或false<br>样例：<br><code>{\&quot;ClsAgentFileTimeout\&quot;:0,\&quot;ClsAgentMaxDepth\&quot;:10,\&quot;ClsAgentParseFailMerge\&quot;:true}</code></li></ul>
	AdvancedConfig *string `json:"AdvancedConfig,omitnil,omitempty" name:"AdvancedConfig"`

	// <p>日志输入类型（<span style="color:red; font-weight:bold">注：windows场景必填且仅支持file和windows_event类型</span>）</p><ul><li>file: 文件类型采集</li><li>windows_event：windows事件采集</li><li>syslog：系统日志采集</li></ul>
	InputType *string `json:"InputType,omitnil,omitempty" name:"InputType"`
}

type ModifyConfigRequest struct {
	*tchttp.BaseRequest
	
	// <p>采集规则配置ID，通过<a href="https://cloud.tencent.com/document/product/614/58616">获取采集规则配置</a>返回信息获取。</p>
	ConfigId *string `json:"ConfigId,omitnil,omitempty" name:"ConfigId"`

	// <p>采集规则配置名称</p><ul><li>不能包含特殊字符｜</li><li>长度不能超过255字符，超过会被截断</li></ul>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>日志采集路径，包含文件名</p>
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`

	// <p>采集的日志类型。支持以下类型：</p><ul><li>json_log代表：JSON-文件日志（详见<a href="https://cloud.tencent.com/document/product/614/17419">使用 JSON 提取模式采集日志</a>）；</li><li>delimiter_log代表：分隔符-文件日志（详见<a href="https://cloud.tencent.com/document/product/614/17420">使用分隔符提取模式采集日志</a>）；</li><li>minimalist_log代表：单行全文-文件日志（详见<a href="https://cloud.tencent.com/document/product/614/17421">使用单行全文提取模式采集日志</a>）；</li><li>fullregex_log代表：单行完全正则-文件日志（详见<a href="https://cloud.tencent.com/document/product/614/52365">使用单行-完全正则提取模式采集日志</a>）；</li><li>multiline_log代表：多行全文-文件日志（详见<a href="https://cloud.tencent.com/document/product/614/17422">使用多行全文提取模式采集日志</a>）；</li><li>multiline_fullregex_log代表：多行完全正则-文件日志（详见<a href="https://cloud.tencent.com/document/product/614/52366">使用多行-完全正则提取模式采集日志</a>）；</li><li>user_define_log代表：组合解析（适用于多格式嵌套的日志，详见<a href="https://cloud.tencent.com/document/product/614/61310">使用组合解析提取模式采集日志</a>）；</li><li>service_syslog代表：syslog 采集（详见<a href="https://cloud.tencent.com/document/product/614/81454">采集 Syslog</a>）；</li><li>windows_event_log代表：Windows事件日志（详见<a href="https://cloud.tencent.com/document/product/614/96678">采集 Windows 事件日志</a>）。</li><li>journal_log代表：journal日志采集</li></ul>
	LogType *string `json:"LogType,omitnil,omitempty" name:"LogType"`

	// <p>提取规则，如果设置了ExtractRule，则必须设置LogType</p>
	ExtractRule *ExtractRuleInfo `json:"ExtractRule,omitnil,omitempty" name:"ExtractRule"`

	// <p>采集黑名单路径列表</p>
	ExcludePaths []*ExcludePathInfo `json:"ExcludePaths,omitnil,omitempty" name:"ExcludePaths"`

	// <p>采集配置关联的日志主题（TopicId）</p><ul><li>通过<a href="https://cloud.tencent.com/document/product/614/56454">获取日志主题列表</a>获取日志主题Id。</li></ul>
	Output *string `json:"Output,omitnil,omitempty" name:"Output"`

	// <p>用户自定义解析字符串，Json格式序列化的字符串。</p>
	UserDefineRule *string `json:"UserDefineRule,omitnil,omitempty" name:"UserDefineRule"`

	// <p>高级采集配置。 Json字符串， Key/Value定义为如下：</p><ul><li>ClsAgentFileTimeout(超时属性), 取值范围: 大于等于0的整数， 0为不超时</li><li>ClsAgentMaxDepth(最大目录深度)，取值范围: 大于等于0的整数</li><li>ClsAgentParseFailMerge(合并解析失败日志)，取值范围: true或false<br>样例：<br><code>{\&quot;ClsAgentFileTimeout\&quot;:0,\&quot;ClsAgentMaxDepth\&quot;:10,\&quot;ClsAgentParseFailMerge\&quot;:true}</code></li></ul>
	AdvancedConfig *string `json:"AdvancedConfig,omitnil,omitempty" name:"AdvancedConfig"`

	// <p>日志输入类型（<span style="color:red; font-weight:bold">注：windows场景必填且仅支持file和windows_event类型</span>）</p><ul><li>file: 文件类型采集</li><li>windows_event：windows事件采集</li><li>syslog：系统日志采集</li></ul>
	InputType *string `json:"InputType,omitnil,omitempty" name:"InputType"`
}

func (r *ModifyConfigRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyConfigRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ConfigId")
	delete(f, "Name")
	delete(f, "Path")
	delete(f, "LogType")
	delete(f, "ExtractRule")
	delete(f, "ExcludePaths")
	delete(f, "Output")
	delete(f, "UserDefineRule")
	delete(f, "AdvancedConfig")
	delete(f, "InputType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyConfigRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyConfigResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyConfigResponse struct {
	*tchttp.BaseResponse
	Response *ModifyConfigResponseParams `json:"Response"`
}

func (r *ModifyConfigResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyConfigResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyConsoleRequestParams struct {
	// <p>DataSight控制台ConsoleId</p>
	ConsoleId *string `json:"ConsoleId,omitnil,omitempty" name:"ConsoleId"`

	// <p>访问方式：public - 公网，internal - 内网</p>
	AccessMode []*string `json:"AccessMode,omitnil,omitempty" name:"AccessMode"`

	// <p>登录方式</p><p>枚举值：</p><ul><li>0： 账号密码鉴权</li><li>1： 匿名登录</li><li>2： 第三方认证登录</li></ul>
	LoginMode *uint64 `json:"LoginMode,omitnil,omitempty" name:"LoginMode"`

	// <p>自定义域名前缀</p>
	DomainPrefix *string `json:"DomainPrefix,omitnil,omitempty" name:"DomainPrefix"`

	// <p>用户账号信息</p><p>“账号密码鉴权”登录方式必传。<br>如果SecretId、SecretKey、RoleArn都不传，表示不修改这部分鉴权信息。</p>
	Accounts []*ConsoleAccount `json:"Accounts,omitnil,omitempty" name:"Accounts"`

	// <p>匿名登录账号信息</p><p>“匿名登录”登录方式必传。<br>如果SecretId、SecretKey、RoleArn都不传，表示不修改这部分鉴权信息。</p>
	AnonymousLogin *AnonymousLoginInfo `json:"AnonymousLogin,omitnil,omitempty" name:"AnonymousLogin"`

	// <p>内网类型，默认为0</p>
	IntranetType *uint64 `json:"IntranetType,omitnil,omitempty" name:"IntranetType"`

	// <p>内网地域</p>
	IntranetRegion *string `json:"IntranetRegion,omitnil,omitempty" name:"IntranetRegion"`

	// <p>内网私有网络VpcId</p>
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// <p>内网子网SubnetId</p>
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`

	// <p>Auth用户角色信息</p><p>“第三方认证登录”登录方式必传。<br>如果SecretId、SecretKey、RoleArn都不传，表示不修改这部分鉴权信息。</p>
	AuthRoles []*AuthRoleInfo `json:"AuthRoles,omitnil,omitempty" name:"AuthRoles"`

	// <p>自定义隐藏参数</p>
	HideParams []*string `json:"HideParams,omitnil,omitempty" name:"HideParams"`

	// <p>访问控制规则</p><p>“第三方认证登录”登录方式必传 AccessMode: internal &amp;&amp; Action: ACCEPT 规则</p>
	AccessControlRules []*AccessControlRule `json:"AccessControlRules,omitnil,omitempty" name:"AccessControlRules"`

	// <p>备注</p>
	Remarks *string `json:"Remarks,omitnil,omitempty" name:"Remarks"`

	// <p>自定义显示菜单</p>
	Menus []*string `json:"Menus,omitnil,omitempty" name:"Menus"`
}

type ModifyConsoleRequest struct {
	*tchttp.BaseRequest
	
	// <p>DataSight控制台ConsoleId</p>
	ConsoleId *string `json:"ConsoleId,omitnil,omitempty" name:"ConsoleId"`

	// <p>访问方式：public - 公网，internal - 内网</p>
	AccessMode []*string `json:"AccessMode,omitnil,omitempty" name:"AccessMode"`

	// <p>登录方式</p><p>枚举值：</p><ul><li>0： 账号密码鉴权</li><li>1： 匿名登录</li><li>2： 第三方认证登录</li></ul>
	LoginMode *uint64 `json:"LoginMode,omitnil,omitempty" name:"LoginMode"`

	// <p>自定义域名前缀</p>
	DomainPrefix *string `json:"DomainPrefix,omitnil,omitempty" name:"DomainPrefix"`

	// <p>用户账号信息</p><p>“账号密码鉴权”登录方式必传。<br>如果SecretId、SecretKey、RoleArn都不传，表示不修改这部分鉴权信息。</p>
	Accounts []*ConsoleAccount `json:"Accounts,omitnil,omitempty" name:"Accounts"`

	// <p>匿名登录账号信息</p><p>“匿名登录”登录方式必传。<br>如果SecretId、SecretKey、RoleArn都不传，表示不修改这部分鉴权信息。</p>
	AnonymousLogin *AnonymousLoginInfo `json:"AnonymousLogin,omitnil,omitempty" name:"AnonymousLogin"`

	// <p>内网类型，默认为0</p>
	IntranetType *uint64 `json:"IntranetType,omitnil,omitempty" name:"IntranetType"`

	// <p>内网地域</p>
	IntranetRegion *string `json:"IntranetRegion,omitnil,omitempty" name:"IntranetRegion"`

	// <p>内网私有网络VpcId</p>
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// <p>内网子网SubnetId</p>
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`

	// <p>Auth用户角色信息</p><p>“第三方认证登录”登录方式必传。<br>如果SecretId、SecretKey、RoleArn都不传，表示不修改这部分鉴权信息。</p>
	AuthRoles []*AuthRoleInfo `json:"AuthRoles,omitnil,omitempty" name:"AuthRoles"`

	// <p>自定义隐藏参数</p>
	HideParams []*string `json:"HideParams,omitnil,omitempty" name:"HideParams"`

	// <p>访问控制规则</p><p>“第三方认证登录”登录方式必传 AccessMode: internal &amp;&amp; Action: ACCEPT 规则</p>
	AccessControlRules []*AccessControlRule `json:"AccessControlRules,omitnil,omitempty" name:"AccessControlRules"`

	// <p>备注</p>
	Remarks *string `json:"Remarks,omitnil,omitempty" name:"Remarks"`

	// <p>自定义显示菜单</p>
	Menus []*string `json:"Menus,omitnil,omitempty" name:"Menus"`
}

func (r *ModifyConsoleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyConsoleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ConsoleId")
	delete(f, "AccessMode")
	delete(f, "LoginMode")
	delete(f, "DomainPrefix")
	delete(f, "Accounts")
	delete(f, "AnonymousLogin")
	delete(f, "IntranetType")
	delete(f, "IntranetRegion")
	delete(f, "VpcId")
	delete(f, "SubnetId")
	delete(f, "AuthRoles")
	delete(f, "HideParams")
	delete(f, "AccessControlRules")
	delete(f, "Remarks")
	delete(f, "Menus")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyConsoleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyConsoleResponseParams struct {
	// <p>DataSight控制台Id</p>
	ConsoleId *string `json:"ConsoleId,omitnil,omitempty" name:"ConsoleId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyConsoleResponse struct {
	*tchttp.BaseResponse
	Response *ModifyConsoleResponseParams `json:"Response"`
}

func (r *ModifyConsoleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyConsoleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyConsoleSharingRequestParams struct {
	// 免密分享Id。
	// - 通过 [获取免密分享列表](https://cloud.tencent.com/document/product/614/109798) 获取免密分享Id。 
	// - 通过 [创建免密分享](https://cloud.tencent.com/document/product/614/109800) 获取免密分享Id。
	SharingId *string `json:"SharingId,omitnil,omitempty" name:"SharingId"`

	// 指定分享链接有效期，单位：毫秒，最长可设定有效期为30天
	DurationMilliseconds *uint64 `json:"DurationMilliseconds,omitnil,omitempty" name:"DurationMilliseconds"`
}

type ModifyConsoleSharingRequest struct {
	*tchttp.BaseRequest
	
	// 免密分享Id。
	// - 通过 [获取免密分享列表](https://cloud.tencent.com/document/product/614/109798) 获取免密分享Id。 
	// - 通过 [创建免密分享](https://cloud.tencent.com/document/product/614/109800) 获取免密分享Id。
	SharingId *string `json:"SharingId,omitnil,omitempty" name:"SharingId"`

	// 指定分享链接有效期，单位：毫秒，最长可设定有效期为30天
	DurationMilliseconds *uint64 `json:"DurationMilliseconds,omitnil,omitempty" name:"DurationMilliseconds"`
}

func (r *ModifyConsoleSharingRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyConsoleSharingRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "SharingId")
	delete(f, "DurationMilliseconds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyConsoleSharingRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyConsoleSharingResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyConsoleSharingResponse struct {
	*tchttp.BaseResponse
	Response *ModifyConsoleSharingResponseParams `json:"Response"`
}

func (r *ModifyConsoleSharingResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyConsoleSharingResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyConsumerGroupRequestParams struct {
	// 更新的目标消费者组标识
	ConsumerGroup *string `json:"ConsumerGroup,omitnil,omitempty" name:"ConsumerGroup"`

	// 消费者心跳超时时间（秒）
	Timeout *uint64 `json:"Timeout,omitnil,omitempty" name:"Timeout"`

	// 更新的消费者组包含的日志主题列表
	Topics []*string `json:"Topics,omitnil,omitempty" name:"Topics"`

	// 日志集Id（日志主题所属的日志集）
	LogsetId *string `json:"LogsetId,omitnil,omitempty" name:"LogsetId"`
}

type ModifyConsumerGroupRequest struct {
	*tchttp.BaseRequest
	
	// 更新的目标消费者组标识
	ConsumerGroup *string `json:"ConsumerGroup,omitnil,omitempty" name:"ConsumerGroup"`

	// 消费者心跳超时时间（秒）
	Timeout *uint64 `json:"Timeout,omitnil,omitempty" name:"Timeout"`

	// 更新的消费者组包含的日志主题列表
	Topics []*string `json:"Topics,omitnil,omitempty" name:"Topics"`

	// 日志集Id（日志主题所属的日志集）
	LogsetId *string `json:"LogsetId,omitnil,omitempty" name:"LogsetId"`
}

func (r *ModifyConsumerGroupRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyConsumerGroupRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ConsumerGroup")
	delete(f, "Timeout")
	delete(f, "Topics")
	delete(f, "LogsetId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyConsumerGroupRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyConsumerGroupResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyConsumerGroupResponse struct {
	*tchttp.BaseResponse
	Response *ModifyConsumerGroupResponseParams `json:"Response"`
}

func (r *ModifyConsumerGroupResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyConsumerGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyConsumerRequestParams struct {
	// <p>投递任务绑定的日志主题Id。</p><ul><li>通过 <a href="https://cloud.tencent.com/document/product/614/56454">获取日志主题列表</a> 获取日志主题Id。</li><li>通过 <a href="https://cloud.tencent.com/document/product/614/56456">创建日志主题</a> 获取日志主题Id。</li></ul>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>投递任务是否生效，默认不生效</p>
	Effective *bool `json:"Effective,omitnil,omitempty" name:"Effective"`

	// <p>是否投递日志的元数据信息，默认为 true。<br>当NeedContent为true时：字段Content有效。<br>当NeedContent为false时：字段Content无效。</p>
	NeedContent *bool `json:"NeedContent,omitnil,omitempty" name:"NeedContent"`

	// <p>如果需要投递元数据信息，元数据信息的描述</p>
	Content *ConsumerContent `json:"Content,omitnil,omitempty" name:"Content"`

	// <p>CKafka的描述</p>
	Ckafka *Ckafka `json:"Ckafka,omitnil,omitempty" name:"Ckafka"`

	// <p>投递时压缩方式，取值0，2，3。[0：NONE；2：SNAPPY；3：LZ4]</p>
	Compression *int64 `json:"Compression,omitnil,omitempty" name:"Compression"`

	// <p>角色访问描述名 <a href="https://cloud.tencent.com/document/product/598/19381">创建角色</a></p>
	RoleArn *string `json:"RoleArn,omitnil,omitempty" name:"RoleArn"`

	// <p>外部ID</p>
	ExternalId *string `json:"ExternalId,omitnil,omitempty" name:"ExternalId"`

	// <p>高级配置</p>
	AdvancedConfig *AdvancedConsumerConfiguration `json:"AdvancedConfig,omitnil,omitempty" name:"AdvancedConfig"`

	// <p>日志预过滤-数据写入 ckafka 的原始数据进行预过滤处理</p>
	DSLFilter *string `json:"DSLFilter,omitnil,omitempty" name:"DSLFilter"`
}

type ModifyConsumerRequest struct {
	*tchttp.BaseRequest
	
	// <p>投递任务绑定的日志主题Id。</p><ul><li>通过 <a href="https://cloud.tencent.com/document/product/614/56454">获取日志主题列表</a> 获取日志主题Id。</li><li>通过 <a href="https://cloud.tencent.com/document/product/614/56456">创建日志主题</a> 获取日志主题Id。</li></ul>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>投递任务是否生效，默认不生效</p>
	Effective *bool `json:"Effective,omitnil,omitempty" name:"Effective"`

	// <p>是否投递日志的元数据信息，默认为 true。<br>当NeedContent为true时：字段Content有效。<br>当NeedContent为false时：字段Content无效。</p>
	NeedContent *bool `json:"NeedContent,omitnil,omitempty" name:"NeedContent"`

	// <p>如果需要投递元数据信息，元数据信息的描述</p>
	Content *ConsumerContent `json:"Content,omitnil,omitempty" name:"Content"`

	// <p>CKafka的描述</p>
	Ckafka *Ckafka `json:"Ckafka,omitnil,omitempty" name:"Ckafka"`

	// <p>投递时压缩方式，取值0，2，3。[0：NONE；2：SNAPPY；3：LZ4]</p>
	Compression *int64 `json:"Compression,omitnil,omitempty" name:"Compression"`

	// <p>角色访问描述名 <a href="https://cloud.tencent.com/document/product/598/19381">创建角色</a></p>
	RoleArn *string `json:"RoleArn,omitnil,omitempty" name:"RoleArn"`

	// <p>外部ID</p>
	ExternalId *string `json:"ExternalId,omitnil,omitempty" name:"ExternalId"`

	// <p>高级配置</p>
	AdvancedConfig *AdvancedConsumerConfiguration `json:"AdvancedConfig,omitnil,omitempty" name:"AdvancedConfig"`

	// <p>日志预过滤-数据写入 ckafka 的原始数据进行预过滤处理</p>
	DSLFilter *string `json:"DSLFilter,omitnil,omitempty" name:"DSLFilter"`
}

func (r *ModifyConsumerRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyConsumerRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TopicId")
	delete(f, "Effective")
	delete(f, "NeedContent")
	delete(f, "Content")
	delete(f, "Ckafka")
	delete(f, "Compression")
	delete(f, "RoleArn")
	delete(f, "ExternalId")
	delete(f, "AdvancedConfig")
	delete(f, "DSLFilter")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyConsumerRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyConsumerResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyConsumerResponse struct {
	*tchttp.BaseResponse
	Response *ModifyConsumerResponseParams `json:"Response"`
}

func (r *ModifyConsumerResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyConsumerResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCosRechargeRequestParams struct {
	// COS导入配置Id。
	// 
	// - 通过[获取cos导入配置](https://cloud.tencent.com/document/product/614/88099)接口获取COS导入配置Id。
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// 日志主题Id。
	// 
	// - 通过[获取日志主题列表](https://cloud.tencent.com/document/product/614/56454)获取日志主题Id。
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// COS导入任务名称,最大支持128个字节。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 任务状态   0： 停用 ， 1：启用
	Enable *uint64 `json:"Enable,omitnil,omitempty" name:"Enable"`

	// COS存储桶，详见产品支持的[存储桶命名规范](https://cloud.tencent.com/document/product/436/13312)。	
	// 
	// - 通过[GET Service（List Buckets）](https://cloud.tencent.com/document/product/436/8291)获取COS存储桶。
	Bucket *string `json:"Bucket,omitnil,omitempty" name:"Bucket"`

	// COS存储桶所在地域，详见产品支持的[地域列表](https://cloud.tencent.com/document/product/436/6224)。
	BucketRegion *string `json:"BucketRegion,omitnil,omitempty" name:"BucketRegion"`

	// COS文件所在文件夹的前缀。为空串时投递存储桶下所有的文件。
	Prefix *string `json:"Prefix,omitnil,omitempty" name:"Prefix"`

	// 采集的日志类型，json_log代表json格式日志，delimiter_log代表分隔符格式日志，minimalist_log代表单行全文； 默认为minimalist_log
	LogType *string `json:"LogType,omitnil,omitempty" name:"LogType"`

	// 解析格式。supported: "", "gzip", "lzop", "snappy"。空串表示不压缩。
	Compress *string `json:"Compress,omitnil,omitempty" name:"Compress"`

	// 提取规则，如果设置了ExtractRule，则必须设置LogType
	ExtractRuleInfo *ExtractRuleInfo `json:"ExtractRuleInfo,omitnil,omitempty" name:"ExtractRuleInfo"`

	// COS导入任务类型。1：一次性导入任务；2：持续性导入任务。
	TaskType *uint64 `json:"TaskType,omitnil,omitempty" name:"TaskType"`

	// 元数据。支持 bucket，object。
	Metadata []*string `json:"Metadata,omitnil,omitempty" name:"Metadata"`
}

type ModifyCosRechargeRequest struct {
	*tchttp.BaseRequest
	
	// COS导入配置Id。
	// 
	// - 通过[获取cos导入配置](https://cloud.tencent.com/document/product/614/88099)接口获取COS导入配置Id。
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// 日志主题Id。
	// 
	// - 通过[获取日志主题列表](https://cloud.tencent.com/document/product/614/56454)获取日志主题Id。
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// COS导入任务名称,最大支持128个字节。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 任务状态   0： 停用 ， 1：启用
	Enable *uint64 `json:"Enable,omitnil,omitempty" name:"Enable"`

	// COS存储桶，详见产品支持的[存储桶命名规范](https://cloud.tencent.com/document/product/436/13312)。	
	// 
	// - 通过[GET Service（List Buckets）](https://cloud.tencent.com/document/product/436/8291)获取COS存储桶。
	Bucket *string `json:"Bucket,omitnil,omitempty" name:"Bucket"`

	// COS存储桶所在地域，详见产品支持的[地域列表](https://cloud.tencent.com/document/product/436/6224)。
	BucketRegion *string `json:"BucketRegion,omitnil,omitempty" name:"BucketRegion"`

	// COS文件所在文件夹的前缀。为空串时投递存储桶下所有的文件。
	Prefix *string `json:"Prefix,omitnil,omitempty" name:"Prefix"`

	// 采集的日志类型，json_log代表json格式日志，delimiter_log代表分隔符格式日志，minimalist_log代表单行全文； 默认为minimalist_log
	LogType *string `json:"LogType,omitnil,omitempty" name:"LogType"`

	// 解析格式。supported: "", "gzip", "lzop", "snappy"。空串表示不压缩。
	Compress *string `json:"Compress,omitnil,omitempty" name:"Compress"`

	// 提取规则，如果设置了ExtractRule，则必须设置LogType
	ExtractRuleInfo *ExtractRuleInfo `json:"ExtractRuleInfo,omitnil,omitempty" name:"ExtractRuleInfo"`

	// COS导入任务类型。1：一次性导入任务；2：持续性导入任务。
	TaskType *uint64 `json:"TaskType,omitnil,omitempty" name:"TaskType"`

	// 元数据。支持 bucket，object。
	Metadata []*string `json:"Metadata,omitnil,omitempty" name:"Metadata"`
}

func (r *ModifyCosRechargeRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCosRechargeRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Id")
	delete(f, "TopicId")
	delete(f, "Name")
	delete(f, "Enable")
	delete(f, "Bucket")
	delete(f, "BucketRegion")
	delete(f, "Prefix")
	delete(f, "LogType")
	delete(f, "Compress")
	delete(f, "ExtractRuleInfo")
	delete(f, "TaskType")
	delete(f, "Metadata")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyCosRechargeRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCosRechargeResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyCosRechargeResponse struct {
	*tchttp.BaseResponse
	Response *ModifyCosRechargeResponseParams `json:"Response"`
}

func (r *ModifyCosRechargeResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCosRechargeResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyDashboardRequestParams struct {
	// 仪表盘id。通过 [获取仪表盘](https://cloud.tencent.com/document/api/614/95636)接口获取DashboardId。
	DashboardId *string `json:"DashboardId,omitnil,omitempty" name:"DashboardId"`

	// 仪表盘名称
	DashboardName *string `json:"DashboardName,omitnil,omitempty" name:"DashboardName"`

	// 仪表盘配置数据
	Data *string `json:"Data,omitnil,omitempty" name:"Data"`

	// 标签描述列表，通过指定该参数可以同时绑定标签到相应的日志主题。最大支持10个标签键值对，同一个资源只能绑定到同一个标签键下。
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`
}

type ModifyDashboardRequest struct {
	*tchttp.BaseRequest
	
	// 仪表盘id。通过 [获取仪表盘](https://cloud.tencent.com/document/api/614/95636)接口获取DashboardId。
	DashboardId *string `json:"DashboardId,omitnil,omitempty" name:"DashboardId"`

	// 仪表盘名称
	DashboardName *string `json:"DashboardName,omitnil,omitempty" name:"DashboardName"`

	// 仪表盘配置数据
	Data *string `json:"Data,omitnil,omitempty" name:"Data"`

	// 标签描述列表，通过指定该参数可以同时绑定标签到相应的日志主题。最大支持10个标签键值对，同一个资源只能绑定到同一个标签键下。
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`
}

func (r *ModifyDashboardRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyDashboardRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DashboardId")
	delete(f, "DashboardName")
	delete(f, "Data")
	delete(f, "Tags")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyDashboardRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyDashboardResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyDashboardResponse struct {
	*tchttp.BaseResponse
	Response *ModifyDashboardResponseParams `json:"Response"`
}

func (r *ModifyDashboardResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyDashboardResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyDashboardSubscribeRequestParams struct {
	// 仪表盘订阅id。通过 [获取仪表盘订阅列表](https://cloud.tencent.com/document/api/614/105779)接口获取Id。
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// 仪表盘id。通过 [获取仪表盘](https://cloud.tencent.com/document/api/614/95636)接口获取DashboardId。
	DashboardId *string `json:"DashboardId,omitnil,omitempty" name:"DashboardId"`

	// 仪表盘订阅名称。最大支持128个字符，且不支持'|'字符。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 订阅时间cron表达式，格式为：{秒数} {分钟} {小时} {日期} {月份} {星期}；（有效数据为：{分钟} {小时} {日期} {月份} {星期}）。
	Cron *string `json:"Cron,omitnil,omitempty" name:"Cron"`

	// 仪表盘订阅数据。
	SubscribeData *DashboardSubscribeData `json:"SubscribeData,omitnil,omitempty" name:"SubscribeData"`
}

type ModifyDashboardSubscribeRequest struct {
	*tchttp.BaseRequest
	
	// 仪表盘订阅id。通过 [获取仪表盘订阅列表](https://cloud.tencent.com/document/api/614/105779)接口获取Id。
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// 仪表盘id。通过 [获取仪表盘](https://cloud.tencent.com/document/api/614/95636)接口获取DashboardId。
	DashboardId *string `json:"DashboardId,omitnil,omitempty" name:"DashboardId"`

	// 仪表盘订阅名称。最大支持128个字符，且不支持'|'字符。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 订阅时间cron表达式，格式为：{秒数} {分钟} {小时} {日期} {月份} {星期}；（有效数据为：{分钟} {小时} {日期} {月份} {星期}）。
	Cron *string `json:"Cron,omitnil,omitempty" name:"Cron"`

	// 仪表盘订阅数据。
	SubscribeData *DashboardSubscribeData `json:"SubscribeData,omitnil,omitempty" name:"SubscribeData"`
}

func (r *ModifyDashboardSubscribeRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyDashboardSubscribeRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Id")
	delete(f, "DashboardId")
	delete(f, "Name")
	delete(f, "Cron")
	delete(f, "SubscribeData")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyDashboardSubscribeRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyDashboardSubscribeResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyDashboardSubscribeResponse struct {
	*tchttp.BaseResponse
	Response *ModifyDashboardSubscribeResponseParams `json:"Response"`
}

func (r *ModifyDashboardSubscribeResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyDashboardSubscribeResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyDataTransformRequestParams struct {
	// 数据加工任务ID
	// - 通过[获取数据加工任务列表基本信息](https://cloud.tencent.com/document/product/614/72182)获取数据加工任务Id。
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 加工任务名称
	// - 通过[获取数据加工任务列表基本信息](https://cloud.tencent.com/document/product/614/72182)获取数据加工任务名称。
	// 
	// 名称限制
	// - 不能为空字符串
	// - 不能包含字符'|'
	// - 最长 255 个字符
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 加工语句。 当FuncType为2时，EtlContent必须使用[log_auto_output](https://cloud.tencent.com/document/product/614/70733#b3c58797-4825-4807-bef4-68106e25024f) 
	// 
	// 其他参考文档：
	// 
	// - [创建加工任务](https://cloud.tencent.com/document/product/614/63940) 
	// -  [函数总览](https://cloud.tencent.com/document/product/614/70395)
	EtlContent *string `json:"EtlContent,omitnil,omitempty" name:"EtlContent"`

	// 任务启动状态. 默认为1，开启,  2关闭
	EnableFlag *int64 `json:"EnableFlag,omitnil,omitempty" name:"EnableFlag"`

	// 加工任务目的topic_id以及别名
	DstResources []*DataTransformResouceInfo `json:"DstResources,omitnil,omitempty" name:"DstResources"`

	// 超限之后是否丢弃日志数据
	BackupGiveUpData *bool `json:"BackupGiveUpData,omitnil,omitempty" name:"BackupGiveUpData"`

	// 是否开启投递服务日志。1关闭，2开启
	HasServicesLog *uint64 `json:"HasServicesLog,omitnil,omitempty" name:"HasServicesLog"`

	// 保留失败日志状态。 1:不保留，2:保留
	KeepFailureLog *uint64 `json:"KeepFailureLog,omitnil,omitempty" name:"KeepFailureLog"`

	// 失败日志的字段名称
	FailureLogKey *string `json:"FailureLogKey,omitnil,omitempty" name:"FailureLogKey"`

	// 外部数据源信息
	DataTransformSqlDataSources []*DataTransformSqlDataSource `json:"DataTransformSqlDataSources,omitnil,omitempty" name:"DataTransformSqlDataSources"`

	// 设置的环境变量
	EnvInfos []*EnvInfo `json:"EnvInfos,omitnil,omitempty" name:"EnvInfos"`
}

type ModifyDataTransformRequest struct {
	*tchttp.BaseRequest
	
	// 数据加工任务ID
	// - 通过[获取数据加工任务列表基本信息](https://cloud.tencent.com/document/product/614/72182)获取数据加工任务Id。
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 加工任务名称
	// - 通过[获取数据加工任务列表基本信息](https://cloud.tencent.com/document/product/614/72182)获取数据加工任务名称。
	// 
	// 名称限制
	// - 不能为空字符串
	// - 不能包含字符'|'
	// - 最长 255 个字符
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 加工语句。 当FuncType为2时，EtlContent必须使用[log_auto_output](https://cloud.tencent.com/document/product/614/70733#b3c58797-4825-4807-bef4-68106e25024f) 
	// 
	// 其他参考文档：
	// 
	// - [创建加工任务](https://cloud.tencent.com/document/product/614/63940) 
	// -  [函数总览](https://cloud.tencent.com/document/product/614/70395)
	EtlContent *string `json:"EtlContent,omitnil,omitempty" name:"EtlContent"`

	// 任务启动状态. 默认为1，开启,  2关闭
	EnableFlag *int64 `json:"EnableFlag,omitnil,omitempty" name:"EnableFlag"`

	// 加工任务目的topic_id以及别名
	DstResources []*DataTransformResouceInfo `json:"DstResources,omitnil,omitempty" name:"DstResources"`

	// 超限之后是否丢弃日志数据
	BackupGiveUpData *bool `json:"BackupGiveUpData,omitnil,omitempty" name:"BackupGiveUpData"`

	// 是否开启投递服务日志。1关闭，2开启
	HasServicesLog *uint64 `json:"HasServicesLog,omitnil,omitempty" name:"HasServicesLog"`

	// 保留失败日志状态。 1:不保留，2:保留
	KeepFailureLog *uint64 `json:"KeepFailureLog,omitnil,omitempty" name:"KeepFailureLog"`

	// 失败日志的字段名称
	FailureLogKey *string `json:"FailureLogKey,omitnil,omitempty" name:"FailureLogKey"`

	// 外部数据源信息
	DataTransformSqlDataSources []*DataTransformSqlDataSource `json:"DataTransformSqlDataSources,omitnil,omitempty" name:"DataTransformSqlDataSources"`

	// 设置的环境变量
	EnvInfos []*EnvInfo `json:"EnvInfos,omitnil,omitempty" name:"EnvInfos"`
}

func (r *ModifyDataTransformRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyDataTransformRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TaskId")
	delete(f, "Name")
	delete(f, "EtlContent")
	delete(f, "EnableFlag")
	delete(f, "DstResources")
	delete(f, "BackupGiveUpData")
	delete(f, "HasServicesLog")
	delete(f, "KeepFailureLog")
	delete(f, "FailureLogKey")
	delete(f, "DataTransformSqlDataSources")
	delete(f, "EnvInfos")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyDataTransformRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyDataTransformResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyDataTransformResponse struct {
	*tchttp.BaseResponse
	Response *ModifyDataTransformResponseParams `json:"Response"`
}

func (r *ModifyDataTransformResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyDataTransformResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyDlcDeliverRequestParams struct {
	// <p>日志主题id。</p><ul><li>通过<a href="https://cloud.tencent.com/document/product/614/56454">获取日志主题列表</a>获取日志主题Id。</li></ul>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>任务id。</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>名称：长度不超过64字符，以字母开头，接受0-9,a-z,A-Z, _,-,中文字符。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>投递类型。0:批投递,1:实时投递</p>
	DeliverType *uint64 `json:"DeliverType,omitnil,omitempty" name:"DeliverType"`

	// <p>投递时间范围的开始时间</p>
	StartTime *uint64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>投递时间范围的结束时间。 如果为空，则表示不限时</p>
	EndTime *uint64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>投递文件大小,单位MB。 DeliverType=0时必填，范围 5&lt;= MaxSize &lt;= 256。</p>
	MaxSize *uint64 `json:"MaxSize,omitnil,omitempty" name:"MaxSize"`

	// <p>投递间隔，单位秒。 DeliverType=0时必填，范围 300&lt;= Interval &lt;=900。</p>
	Interval *uint64 `json:"Interval,omitnil,omitempty" name:"Interval"`

	// <p>dlc配置信息</p>
	DlcInfo *DlcInfo `json:"DlcInfo,omitnil,omitempty" name:"DlcInfo"`

	// <p>是否开启投递服务日志。1关闭，2开启。默认开启</p>
	HasServicesLog *uint64 `json:"HasServicesLog,omitnil,omitempty" name:"HasServicesLog"`

	// <p>任务状态。</p><p>枚举值：</p><ul><li>1： 运行</li><li>2： 停止</li></ul>
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>自动创建dlc字段</p><p>默认值：false</p><p>当您的日志中有新增字段时，系统自动将其投递至DLC</p>
	AutoCreateField *bool `json:"AutoCreateField,omitnil,omitempty" name:"AutoCreateField"`

	// <p>将投递失败的日志存储至DLC表</p>
	DlcFailHandle *DlcFailHandle `json:"DlcFailHandle,omitnil,omitempty" name:"DlcFailHandle"`

	// <p>日志预过滤-数据写入 Splunk 的原始数据进行预过滤处理</p>
	DSLFilter *string `json:"DSLFilter,omitnil,omitempty" name:"DSLFilter"`
}

type ModifyDlcDeliverRequest struct {
	*tchttp.BaseRequest
	
	// <p>日志主题id。</p><ul><li>通过<a href="https://cloud.tencent.com/document/product/614/56454">获取日志主题列表</a>获取日志主题Id。</li></ul>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>任务id。</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>名称：长度不超过64字符，以字母开头，接受0-9,a-z,A-Z, _,-,中文字符。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>投递类型。0:批投递,1:实时投递</p>
	DeliverType *uint64 `json:"DeliverType,omitnil,omitempty" name:"DeliverType"`

	// <p>投递时间范围的开始时间</p>
	StartTime *uint64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>投递时间范围的结束时间。 如果为空，则表示不限时</p>
	EndTime *uint64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>投递文件大小,单位MB。 DeliverType=0时必填，范围 5&lt;= MaxSize &lt;= 256。</p>
	MaxSize *uint64 `json:"MaxSize,omitnil,omitempty" name:"MaxSize"`

	// <p>投递间隔，单位秒。 DeliverType=0时必填，范围 300&lt;= Interval &lt;=900。</p>
	Interval *uint64 `json:"Interval,omitnil,omitempty" name:"Interval"`

	// <p>dlc配置信息</p>
	DlcInfo *DlcInfo `json:"DlcInfo,omitnil,omitempty" name:"DlcInfo"`

	// <p>是否开启投递服务日志。1关闭，2开启。默认开启</p>
	HasServicesLog *uint64 `json:"HasServicesLog,omitnil,omitempty" name:"HasServicesLog"`

	// <p>任务状态。</p><p>枚举值：</p><ul><li>1： 运行</li><li>2： 停止</li></ul>
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>自动创建dlc字段</p><p>默认值：false</p><p>当您的日志中有新增字段时，系统自动将其投递至DLC</p>
	AutoCreateField *bool `json:"AutoCreateField,omitnil,omitempty" name:"AutoCreateField"`

	// <p>将投递失败的日志存储至DLC表</p>
	DlcFailHandle *DlcFailHandle `json:"DlcFailHandle,omitnil,omitempty" name:"DlcFailHandle"`

	// <p>日志预过滤-数据写入 Splunk 的原始数据进行预过滤处理</p>
	DSLFilter *string `json:"DSLFilter,omitnil,omitempty" name:"DSLFilter"`
}

func (r *ModifyDlcDeliverRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyDlcDeliverRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TopicId")
	delete(f, "TaskId")
	delete(f, "Name")
	delete(f, "DeliverType")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "MaxSize")
	delete(f, "Interval")
	delete(f, "DlcInfo")
	delete(f, "HasServicesLog")
	delete(f, "Status")
	delete(f, "AutoCreateField")
	delete(f, "DlcFailHandle")
	delete(f, "DSLFilter")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyDlcDeliverRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyDlcDeliverResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyDlcDeliverResponse struct {
	*tchttp.BaseResponse
	Response *ModifyDlcDeliverResponseParams `json:"Response"`
}

func (r *ModifyDlcDeliverResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyDlcDeliverResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyEsRechargeRequestParams struct {
	// 导入任务id。
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 日志主题id。
	// - 通过 [获取日志主题列表](https://cloud.tencent.com/document/product/614/56454) 获取日志主题Id。
	// - 通过 [创建日志主题](https://cloud.tencent.com/document/product/614/56456) 获取日志主题Id。
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 名称：长度不超过64字符。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 索引信息。不同索引可以通过英文逗号分隔，支持*通配符
	Index *string `json:"Index,omitnil,omitempty" name:"Index"`

	// es查询语句。
	Query *string `json:"Query,omitnil,omitempty" name:"Query"`

	// es集群配置信息。
	EsInfo *EsInfo `json:"EsInfo,omitnil,omitempty" name:"EsInfo"`

	// es导入信息。
	ImportInfo *EsImportInfo `json:"ImportInfo,omitnil,omitempty" name:"ImportInfo"`

	// es导入时间字段信息。
	TimeInfo *EsTimeInfo `json:"TimeInfo,omitnil,omitempty" name:"TimeInfo"`

	// 任务状态。1:运行， 2:暂停
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 是否开启投递服务日志。1：关闭，2：开启。
	HasServicesLog *uint64 `json:"HasServicesLog,omitnil,omitempty" name:"HasServicesLog"`
}

type ModifyEsRechargeRequest struct {
	*tchttp.BaseRequest
	
	// 导入任务id。
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 日志主题id。
	// - 通过 [获取日志主题列表](https://cloud.tencent.com/document/product/614/56454) 获取日志主题Id。
	// - 通过 [创建日志主题](https://cloud.tencent.com/document/product/614/56456) 获取日志主题Id。
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 名称：长度不超过64字符。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 索引信息。不同索引可以通过英文逗号分隔，支持*通配符
	Index *string `json:"Index,omitnil,omitempty" name:"Index"`

	// es查询语句。
	Query *string `json:"Query,omitnil,omitempty" name:"Query"`

	// es集群配置信息。
	EsInfo *EsInfo `json:"EsInfo,omitnil,omitempty" name:"EsInfo"`

	// es导入信息。
	ImportInfo *EsImportInfo `json:"ImportInfo,omitnil,omitempty" name:"ImportInfo"`

	// es导入时间字段信息。
	TimeInfo *EsTimeInfo `json:"TimeInfo,omitnil,omitempty" name:"TimeInfo"`

	// 任务状态。1:运行， 2:暂停
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 是否开启投递服务日志。1：关闭，2：开启。
	HasServicesLog *uint64 `json:"HasServicesLog,omitnil,omitempty" name:"HasServicesLog"`
}

func (r *ModifyEsRechargeRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyEsRechargeRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TaskId")
	delete(f, "TopicId")
	delete(f, "Name")
	delete(f, "Index")
	delete(f, "Query")
	delete(f, "EsInfo")
	delete(f, "ImportInfo")
	delete(f, "TimeInfo")
	delete(f, "Status")
	delete(f, "HasServicesLog")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyEsRechargeRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyEsRechargeResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyEsRechargeResponse struct {
	*tchttp.BaseResponse
	Response *ModifyEsRechargeResponseParams `json:"Response"`
}

func (r *ModifyEsRechargeResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyEsRechargeResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyHostMetricConfigRequestParams struct {
	// 指标日志主题id。
	// - 通过 [获取日志主题列表](https://cloud.tencent.com/document/product/614/56454) 获取日志主题Id。注意BizType 0:日志主题（默认值）， 1:指标主题
	// - 通过 [创建日志主题](https://cloud.tencent.com/document/product/614/56456) 获取日志主题Id。注意BizType 0:日志主题（默认值）， 1:指标主题
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 采集配置id
	ConfigId *string `json:"ConfigId,omitnil,omitempty" name:"ConfigId"`

	// 名称。
	// 
	// - 长度不超过 64字符。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 机器组id列表。最多支持100个机器组。
	MachineGroupIds []*string `json:"MachineGroupIds,omitnil,omitempty" name:"MachineGroupIds"`

	// 采集频率。单位:ms。 最小支持5000ms
	Interval *uint64 `json:"Interval,omitnil,omitempty" name:"Interval"`

	// 采集项。支持"cpu"，"mem"，"net"，"disk"，"system"。**目前仅支持:所有采集项都需配置**。
	// - cpu：CPU
	// - mem：内存
	// - net：网络
	// - disk：磁盘
	// - system：系统
	HostMetricItems []*HostMetricItem `json:"HostMetricItems,omitnil,omitempty" name:"HostMetricItems"`
}

type ModifyHostMetricConfigRequest struct {
	*tchttp.BaseRequest
	
	// 指标日志主题id。
	// - 通过 [获取日志主题列表](https://cloud.tencent.com/document/product/614/56454) 获取日志主题Id。注意BizType 0:日志主题（默认值）， 1:指标主题
	// - 通过 [创建日志主题](https://cloud.tencent.com/document/product/614/56456) 获取日志主题Id。注意BizType 0:日志主题（默认值）， 1:指标主题
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 采集配置id
	ConfigId *string `json:"ConfigId,omitnil,omitempty" name:"ConfigId"`

	// 名称。
	// 
	// - 长度不超过 64字符。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 机器组id列表。最多支持100个机器组。
	MachineGroupIds []*string `json:"MachineGroupIds,omitnil,omitempty" name:"MachineGroupIds"`

	// 采集频率。单位:ms。 最小支持5000ms
	Interval *uint64 `json:"Interval,omitnil,omitempty" name:"Interval"`

	// 采集项。支持"cpu"，"mem"，"net"，"disk"，"system"。**目前仅支持:所有采集项都需配置**。
	// - cpu：CPU
	// - mem：内存
	// - net：网络
	// - disk：磁盘
	// - system：系统
	HostMetricItems []*HostMetricItem `json:"HostMetricItems,omitnil,omitempty" name:"HostMetricItems"`
}

func (r *ModifyHostMetricConfigRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyHostMetricConfigRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TopicId")
	delete(f, "ConfigId")
	delete(f, "Name")
	delete(f, "MachineGroupIds")
	delete(f, "Interval")
	delete(f, "HostMetricItems")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyHostMetricConfigRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyHostMetricConfigResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyHostMetricConfigResponse struct {
	*tchttp.BaseResponse
	Response *ModifyHostMetricConfigResponseParams `json:"Response"`
}

func (r *ModifyHostMetricConfigResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyHostMetricConfigResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyIndexRequestParams struct {
	// 日志主题Id。
	// - 通过[获取日志主题列表](https://cloud.tencent.com/document/product/614/56454)获取日志主题Id。
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 索引状态。false：关闭索引， true：开启索引
	// 开启后可对日志进行检索分析，将产生索引流量、索引存储及相应费用。[费用详情](https://cloud.tencent.com/document/product/614/45802#.E8.AE.A1.E8.B4.B9.E9.A1.B9)
	Status *bool `json:"Status,omitnil,omitempty" name:"Status"`

	// 索引规则
	Rule *RuleInfo `json:"Rule,omitnil,omitempty" name:"Rule"`

	// 内置保留字段（`__FILENAME__`，`__HOSTNAME__`及`__SOURCE__`）是否包含至全文索引，默认为false，推荐设置为true
	// * false:不包含
	// * true:包含
	IncludeInternalFields *bool `json:"IncludeInternalFields,omitnil,omitempty" name:"IncludeInternalFields"`

	// 元数据字段（前缀为`__TAG__`的字段）是否包含至全文索引，默认为0，推荐设置为1
	// * 0:仅包含开启键值索引的元数据字段
	// * 1:包含所有元数据字段
	// * 2:不包含任何元数据字段
	MetadataFlag *uint64 `json:"MetadataFlag,omitnil,omitempty" name:"MetadataFlag"`

	// 自定义日志解析异常存储字段。
	CoverageField *string `json:"CoverageField,omitnil,omitempty" name:"CoverageField"`
}

type ModifyIndexRequest struct {
	*tchttp.BaseRequest
	
	// 日志主题Id。
	// - 通过[获取日志主题列表](https://cloud.tencent.com/document/product/614/56454)获取日志主题Id。
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 索引状态。false：关闭索引， true：开启索引
	// 开启后可对日志进行检索分析，将产生索引流量、索引存储及相应费用。[费用详情](https://cloud.tencent.com/document/product/614/45802#.E8.AE.A1.E8.B4.B9.E9.A1.B9)
	Status *bool `json:"Status,omitnil,omitempty" name:"Status"`

	// 索引规则
	Rule *RuleInfo `json:"Rule,omitnil,omitempty" name:"Rule"`

	// 内置保留字段（`__FILENAME__`，`__HOSTNAME__`及`__SOURCE__`）是否包含至全文索引，默认为false，推荐设置为true
	// * false:不包含
	// * true:包含
	IncludeInternalFields *bool `json:"IncludeInternalFields,omitnil,omitempty" name:"IncludeInternalFields"`

	// 元数据字段（前缀为`__TAG__`的字段）是否包含至全文索引，默认为0，推荐设置为1
	// * 0:仅包含开启键值索引的元数据字段
	// * 1:包含所有元数据字段
	// * 2:不包含任何元数据字段
	MetadataFlag *uint64 `json:"MetadataFlag,omitnil,omitempty" name:"MetadataFlag"`

	// 自定义日志解析异常存储字段。
	CoverageField *string `json:"CoverageField,omitnil,omitempty" name:"CoverageField"`
}

func (r *ModifyIndexRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyIndexRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TopicId")
	delete(f, "Status")
	delete(f, "Rule")
	delete(f, "IncludeInternalFields")
	delete(f, "MetadataFlag")
	delete(f, "CoverageField")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyIndexRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyIndexResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyIndexResponse struct {
	*tchttp.BaseResponse
	Response *ModifyIndexResponseParams `json:"Response"`
}

func (r *ModifyIndexResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyIndexResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyKafkaConsumerGroupOffsetRequestParams struct {

}

type ModifyKafkaConsumerGroupOffsetRequest struct {
	*tchttp.BaseRequest
	
}

func (r *ModifyKafkaConsumerGroupOffsetRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyKafkaConsumerGroupOffsetRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyKafkaConsumerGroupOffsetRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyKafkaConsumerGroupOffsetResponseParams struct {
	// 状态码。0：成功，-1：失败
	Code *int64 `json:"Code,omitnil,omitempty" name:"Code"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyKafkaConsumerGroupOffsetResponse struct {
	*tchttp.BaseResponse
	Response *ModifyKafkaConsumerGroupOffsetResponseParams `json:"Response"`
}

func (r *ModifyKafkaConsumerGroupOffsetResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyKafkaConsumerGroupOffsetResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyKafkaConsumerRequestParams struct {
	// <p>日志主题Id。</p><ul><li>通过 <a href="https://cloud.tencent.com/document/product/614/56454">获取日志主题列表</a> 获取日志主题Id。</li><li>通过 <a href="https://cloud.tencent.com/document/product/614/56456">创建日志主题</a> 获取日志主题Id。</li></ul>
	FromTopicId *string `json:"FromTopicId,omitnil,omitempty" name:"FromTopicId"`

	// <p>压缩方式。0：不压缩；2：使用Snappy压缩；3：使用LZ4压缩</p>
	Compression *int64 `json:"Compression,omitnil,omitempty" name:"Compression"`

	// <p>kafka协议消费数据格式</p>
	ConsumerContent *KafkaConsumerContent `json:"ConsumerContent,omitnil,omitempty" name:"ConsumerContent"`

	// <p>是否开启投递服务日志。1：关闭，2：开启。</p>
	HasServicesLog *uint64 `json:"HasServicesLog,omitnil,omitempty" name:"HasServicesLog"`

	// <p>外网消费开关。</p>
	EnableInternetConsume *bool `json:"EnableInternetConsume,omitnil,omitempty" name:"EnableInternetConsume"`

	// <p>内网消费开关。</p>
	EnableIntranetConsume *bool `json:"EnableIntranetConsume,omitnil,omitempty" name:"EnableIntranetConsume"`

	// <p>消费范围类型，0:最新，1:历史+最新</p>
	ScopeType *uint64 `json:"ScopeType,omitnil,omitempty" name:"ScopeType"`
}

type ModifyKafkaConsumerRequest struct {
	*tchttp.BaseRequest
	
	// <p>日志主题Id。</p><ul><li>通过 <a href="https://cloud.tencent.com/document/product/614/56454">获取日志主题列表</a> 获取日志主题Id。</li><li>通过 <a href="https://cloud.tencent.com/document/product/614/56456">创建日志主题</a> 获取日志主题Id。</li></ul>
	FromTopicId *string `json:"FromTopicId,omitnil,omitempty" name:"FromTopicId"`

	// <p>压缩方式。0：不压缩；2：使用Snappy压缩；3：使用LZ4压缩</p>
	Compression *int64 `json:"Compression,omitnil,omitempty" name:"Compression"`

	// <p>kafka协议消费数据格式</p>
	ConsumerContent *KafkaConsumerContent `json:"ConsumerContent,omitnil,omitempty" name:"ConsumerContent"`

	// <p>是否开启投递服务日志。1：关闭，2：开启。</p>
	HasServicesLog *uint64 `json:"HasServicesLog,omitnil,omitempty" name:"HasServicesLog"`

	// <p>外网消费开关。</p>
	EnableInternetConsume *bool `json:"EnableInternetConsume,omitnil,omitempty" name:"EnableInternetConsume"`

	// <p>内网消费开关。</p>
	EnableIntranetConsume *bool `json:"EnableIntranetConsume,omitnil,omitempty" name:"EnableIntranetConsume"`

	// <p>消费范围类型，0:最新，1:历史+最新</p>
	ScopeType *uint64 `json:"ScopeType,omitnil,omitempty" name:"ScopeType"`
}

func (r *ModifyKafkaConsumerRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyKafkaConsumerRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "FromTopicId")
	delete(f, "Compression")
	delete(f, "ConsumerContent")
	delete(f, "HasServicesLog")
	delete(f, "EnableInternetConsume")
	delete(f, "EnableIntranetConsume")
	delete(f, "ScopeType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyKafkaConsumerRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyKafkaConsumerResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyKafkaConsumerResponse struct {
	*tchttp.BaseResponse
	Response *ModifyKafkaConsumerResponseParams `json:"Response"`
}

func (r *ModifyKafkaConsumerResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyKafkaConsumerResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyKafkaRechargeRequestParams struct {
	// <p>导入配置Id。</p><ul><li>通过 <a href="https://cloud.tencent.com/document/product/614/94448">创建Kafka数据订阅任务</a>获取Kafka导入配置Id。</li><li>通过 <a href="https://cloud.tencent.com/document/product/614/94446">获取Kafka数据订阅任务列表</a>获取Kafka导入配置Id。</li></ul>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>导入CLS目标TopicId。</p><ul><li>通过 <a href="https://cloud.tencent.com/document/product/614/56454">获取日志主题列表</a>获取日志主题Id。</li><li>通过 <a href="https://cloud.tencent.com/document/product/614/56456">创建日志主题</a>获取日志主题Id。</li></ul>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>Kafka导入配置名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>导入Kafka类型，0：腾讯云CKafka：1：用户自建Kafka。</p>
	KafkaType *uint64 `json:"KafkaType,omitnil,omitempty" name:"KafkaType"`

	// <p>腾讯云CKafka实例ID，KafkaType为0时必填。</p><ul><li>通过 <a href="https://cloud.tencent.com/document/product/597/40835">获取实例列表信息</a> 获取实例id。</li></ul>
	KafkaInstance *string `json:"KafkaInstance,omitnil,omitempty" name:"KafkaInstance"`

	// <p>服务地址，KafkaType为1时必填。</p>
	ServerAddr *string `json:"ServerAddr,omitnil,omitempty" name:"ServerAddr"`

	// <p>ServerAddr是否为加密连接，KafkaType为1时必填。</p>
	IsEncryptionAddr *bool `json:"IsEncryptionAddr,omitnil,omitempty" name:"IsEncryptionAddr"`

	// <p>加密访问协议，KafkaType参数为1并且IsEncryptionAddr参数为true时必填。</p>
	Protocol *KafkaProtocolInfo `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// <p>用户需要导入的Kafka相关topic列表，多个topic之间使用半角逗号隔开。</p><ul><li>Kafka类型为腾讯云CKafka时：通过 <a href="https://cloud.tencent.com/document/product/597/40847">获取主题列表</a> 获取TopicName。</li></ul>
	UserKafkaTopics *string `json:"UserKafkaTopics,omitnil,omitempty" name:"UserKafkaTopics"`

	// <p>用户Kafka消费组名称</p>
	ConsumerGroupName *string `json:"ConsumerGroupName,omitnil,omitempty" name:"ConsumerGroupName"`

	// <p>日志导入规则</p>
	LogRechargeRule *LogRechargeRuleInfo `json:"LogRechargeRule,omitnil,omitempty" name:"LogRechargeRule"`

	// <p>导入控制，1：暂停；2：启动。</p>
	StatusControl *uint64 `json:"StatusControl,omitnil,omitempty" name:"StatusControl"`

	// <p>私有网络信息参数</p>
	NetworkInfo *NetworkInfo `json:"NetworkInfo,omitnil,omitempty" name:"NetworkInfo"`

	// <p>用户kafka拓展信息</p>
	UserKafkaMeta *UserKafkaMeta `json:"UserKafkaMeta,omitnil,omitempty" name:"UserKafkaMeta"`
}

type ModifyKafkaRechargeRequest struct {
	*tchttp.BaseRequest
	
	// <p>导入配置Id。</p><ul><li>通过 <a href="https://cloud.tencent.com/document/product/614/94448">创建Kafka数据订阅任务</a>获取Kafka导入配置Id。</li><li>通过 <a href="https://cloud.tencent.com/document/product/614/94446">获取Kafka数据订阅任务列表</a>获取Kafka导入配置Id。</li></ul>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>导入CLS目标TopicId。</p><ul><li>通过 <a href="https://cloud.tencent.com/document/product/614/56454">获取日志主题列表</a>获取日志主题Id。</li><li>通过 <a href="https://cloud.tencent.com/document/product/614/56456">创建日志主题</a>获取日志主题Id。</li></ul>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>Kafka导入配置名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>导入Kafka类型，0：腾讯云CKafka：1：用户自建Kafka。</p>
	KafkaType *uint64 `json:"KafkaType,omitnil,omitempty" name:"KafkaType"`

	// <p>腾讯云CKafka实例ID，KafkaType为0时必填。</p><ul><li>通过 <a href="https://cloud.tencent.com/document/product/597/40835">获取实例列表信息</a> 获取实例id。</li></ul>
	KafkaInstance *string `json:"KafkaInstance,omitnil,omitempty" name:"KafkaInstance"`

	// <p>服务地址，KafkaType为1时必填。</p>
	ServerAddr *string `json:"ServerAddr,omitnil,omitempty" name:"ServerAddr"`

	// <p>ServerAddr是否为加密连接，KafkaType为1时必填。</p>
	IsEncryptionAddr *bool `json:"IsEncryptionAddr,omitnil,omitempty" name:"IsEncryptionAddr"`

	// <p>加密访问协议，KafkaType参数为1并且IsEncryptionAddr参数为true时必填。</p>
	Protocol *KafkaProtocolInfo `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// <p>用户需要导入的Kafka相关topic列表，多个topic之间使用半角逗号隔开。</p><ul><li>Kafka类型为腾讯云CKafka时：通过 <a href="https://cloud.tencent.com/document/product/597/40847">获取主题列表</a> 获取TopicName。</li></ul>
	UserKafkaTopics *string `json:"UserKafkaTopics,omitnil,omitempty" name:"UserKafkaTopics"`

	// <p>用户Kafka消费组名称</p>
	ConsumerGroupName *string `json:"ConsumerGroupName,omitnil,omitempty" name:"ConsumerGroupName"`

	// <p>日志导入规则</p>
	LogRechargeRule *LogRechargeRuleInfo `json:"LogRechargeRule,omitnil,omitempty" name:"LogRechargeRule"`

	// <p>导入控制，1：暂停；2：启动。</p>
	StatusControl *uint64 `json:"StatusControl,omitnil,omitempty" name:"StatusControl"`

	// <p>私有网络信息参数</p>
	NetworkInfo *NetworkInfo `json:"NetworkInfo,omitnil,omitempty" name:"NetworkInfo"`

	// <p>用户kafka拓展信息</p>
	UserKafkaMeta *UserKafkaMeta `json:"UserKafkaMeta,omitnil,omitempty" name:"UserKafkaMeta"`
}

func (r *ModifyKafkaRechargeRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyKafkaRechargeRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Id")
	delete(f, "TopicId")
	delete(f, "Name")
	delete(f, "KafkaType")
	delete(f, "KafkaInstance")
	delete(f, "ServerAddr")
	delete(f, "IsEncryptionAddr")
	delete(f, "Protocol")
	delete(f, "UserKafkaTopics")
	delete(f, "ConsumerGroupName")
	delete(f, "LogRechargeRule")
	delete(f, "StatusControl")
	delete(f, "NetworkInfo")
	delete(f, "UserKafkaMeta")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyKafkaRechargeRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyKafkaRechargeResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyKafkaRechargeResponse struct {
	*tchttp.BaseResponse
	Response *ModifyKafkaRechargeResponseParams `json:"Response"`
}

func (r *ModifyKafkaRechargeResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyKafkaRechargeResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyLogRequestParams struct {
	// <p>日志主题id</p><p>仅在创建日志主题时，开启了日志修改/删除开关的主题，支持日志修改/删除。该功能暂时仅面向白名单内客户使用。</p>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>检索时间范围-开始时间</p><p>单位：ms</p>
	From *int64 `json:"From,omitnil,omitempty" name:"From"`

	// <p>检索时间范围-结束时间</p><p>单位：ms</p>
	To *int64 `json:"To,omitnil,omitempty" name:"To"`

	// <p>日志检索条件，仅支持 CQL 语法，不支持 Lucene 语法</p><p>对符合检索条件的日志进行修改</p>
	QueryString *string `json:"QueryString,omitnil,omitempty" name:"QueryString"`

	// <p>修改模式</p><p>枚举值：</p><ul><li>PARTIAL： 只修改指定的日志字段</li><li>REPLACE： 整体替换原有日志（不包含预置字段及元数据字段）</li></ul>
	ModifyMode *string `json:"ModifyMode,omitnil,omitempty" name:"ModifyMode"`

	// <p>修改内容</p><p>不支持修改预置字段(__FILENAME__、__SOURCE__等，但不包括__CONTENT__)及元数据字段(__TAG__开头的字段)</p>
	ModifyContent *string `json:"ModifyContent,omitnil,omitempty" name:"ModifyContent"`
}

type ModifyLogRequest struct {
	*tchttp.BaseRequest
	
	// <p>日志主题id</p><p>仅在创建日志主题时，开启了日志修改/删除开关的主题，支持日志修改/删除。该功能暂时仅面向白名单内客户使用。</p>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>检索时间范围-开始时间</p><p>单位：ms</p>
	From *int64 `json:"From,omitnil,omitempty" name:"From"`

	// <p>检索时间范围-结束时间</p><p>单位：ms</p>
	To *int64 `json:"To,omitnil,omitempty" name:"To"`

	// <p>日志检索条件，仅支持 CQL 语法，不支持 Lucene 语法</p><p>对符合检索条件的日志进行修改</p>
	QueryString *string `json:"QueryString,omitnil,omitempty" name:"QueryString"`

	// <p>修改模式</p><p>枚举值：</p><ul><li>PARTIAL： 只修改指定的日志字段</li><li>REPLACE： 整体替换原有日志（不包含预置字段及元数据字段）</li></ul>
	ModifyMode *string `json:"ModifyMode,omitnil,omitempty" name:"ModifyMode"`

	// <p>修改内容</p><p>不支持修改预置字段(__FILENAME__、__SOURCE__等，但不包括__CONTENT__)及元数据字段(__TAG__开头的字段)</p>
	ModifyContent *string `json:"ModifyContent,omitnil,omitempty" name:"ModifyContent"`
}

func (r *ModifyLogRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyLogRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TopicId")
	delete(f, "From")
	delete(f, "To")
	delete(f, "QueryString")
	delete(f, "ModifyMode")
	delete(f, "ModifyContent")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyLogRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyLogResponseParams struct {
	// <p>影响日志条数</p>
	AffectedRows *int64 `json:"AffectedRows,omitnil,omitempty" name:"AffectedRows"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyLogResponse struct {
	*tchttp.BaseResponse
	Response *ModifyLogResponseParams `json:"Response"`
}

func (r *ModifyLogResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyLogResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyLogsetRequestParams struct {
	// <p>日志集Id。通过 <a href="https://cloud.tencent.com/document/product/614/58624">获取日志集列表</a>获取日志集Id。</p>
	LogsetId *string `json:"LogsetId,omitnil,omitempty" name:"LogsetId"`

	// <p>日志集名字。- 最大支持255个字符。不支持&quot;|&quot;字符。</p>
	LogsetName *string `json:"LogsetName,omitnil,omitempty" name:"LogsetName"`

	// <p>日志集的绑定的标签键值对。最大支持10个标签键值对，同一个资源只能同时绑定一个标签键。</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`
}

type ModifyLogsetRequest struct {
	*tchttp.BaseRequest
	
	// <p>日志集Id。通过 <a href="https://cloud.tencent.com/document/product/614/58624">获取日志集列表</a>获取日志集Id。</p>
	LogsetId *string `json:"LogsetId,omitnil,omitempty" name:"LogsetId"`

	// <p>日志集名字。- 最大支持255个字符。不支持&quot;|&quot;字符。</p>
	LogsetName *string `json:"LogsetName,omitnil,omitempty" name:"LogsetName"`

	// <p>日志集的绑定的标签键值对。最大支持10个标签键值对，同一个资源只能同时绑定一个标签键。</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`
}

func (r *ModifyLogsetRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyLogsetRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "LogsetId")
	delete(f, "LogsetName")
	delete(f, "Tags")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyLogsetRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyLogsetResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyLogsetResponse struct {
	*tchttp.BaseResponse
	Response *ModifyLogsetResponseParams `json:"Response"`
}

func (r *ModifyLogsetResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyLogsetResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyMachineGroupRequestParams struct {
	// 机器组Id
	// - 通过[获取机器组列表](https://cloud.tencent.com/document/product/614/56438)获取机器组Id。
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// 机器组名称
	// 输入限制：
	// - 不能为空字符串
	// - 不能包含字符'|'
	GroupName *string `json:"GroupName,omitnil,omitempty" name:"GroupName"`

	// 机器组类型。 
	// Type：ip，Values中为ip字符串列表机器组；
	// Type：label，Values中为标签字符串列表机器组。
	MachineGroupType *MachineGroupTypeInfo `json:"MachineGroupType,omitnil,omitempty" name:"MachineGroupType"`

	// 标签列表
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// 是否开启机器组自动更新
	AutoUpdate *bool `json:"AutoUpdate,omitnil,omitempty" name:"AutoUpdate"`

	// 升级开始时间，建议业务低峰期升级LogListener
	// 时间格式：HH:mm:ss
	UpdateStartTime *string `json:"UpdateStartTime,omitnil,omitempty" name:"UpdateStartTime"`

	// 升级结束时间，建议业务低峰期升级LogListener
	// 时间格式：HH:mm:ss
	UpdateEndTime *string `json:"UpdateEndTime,omitnil,omitempty" name:"UpdateEndTime"`

	// 是否开启服务日志，用于记录因Loglistener 服务自身产生的log，开启后，会创建内部日志集cls_service_logging和日志主题loglistener_status,loglistener_alarm,loglistener_business，不产生计费
	ServiceLogging *bool `json:"ServiceLogging,omitnil,omitempty" name:"ServiceLogging"`

	// 机器组中机器定期离线清理时间。单位：天
	DelayCleanupTime *int64 `json:"DelayCleanupTime,omitnil,omitempty" name:"DelayCleanupTime"`

	// 机器组元数据信息列表
	MetaTags []*MetaTagInfo `json:"MetaTags,omitnil,omitempty" name:"MetaTags"`
}

type ModifyMachineGroupRequest struct {
	*tchttp.BaseRequest
	
	// 机器组Id
	// - 通过[获取机器组列表](https://cloud.tencent.com/document/product/614/56438)获取机器组Id。
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// 机器组名称
	// 输入限制：
	// - 不能为空字符串
	// - 不能包含字符'|'
	GroupName *string `json:"GroupName,omitnil,omitempty" name:"GroupName"`

	// 机器组类型。 
	// Type：ip，Values中为ip字符串列表机器组；
	// Type：label，Values中为标签字符串列表机器组。
	MachineGroupType *MachineGroupTypeInfo `json:"MachineGroupType,omitnil,omitempty" name:"MachineGroupType"`

	// 标签列表
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// 是否开启机器组自动更新
	AutoUpdate *bool `json:"AutoUpdate,omitnil,omitempty" name:"AutoUpdate"`

	// 升级开始时间，建议业务低峰期升级LogListener
	// 时间格式：HH:mm:ss
	UpdateStartTime *string `json:"UpdateStartTime,omitnil,omitempty" name:"UpdateStartTime"`

	// 升级结束时间，建议业务低峰期升级LogListener
	// 时间格式：HH:mm:ss
	UpdateEndTime *string `json:"UpdateEndTime,omitnil,omitempty" name:"UpdateEndTime"`

	// 是否开启服务日志，用于记录因Loglistener 服务自身产生的log，开启后，会创建内部日志集cls_service_logging和日志主题loglistener_status,loglistener_alarm,loglistener_business，不产生计费
	ServiceLogging *bool `json:"ServiceLogging,omitnil,omitempty" name:"ServiceLogging"`

	// 机器组中机器定期离线清理时间。单位：天
	DelayCleanupTime *int64 `json:"DelayCleanupTime,omitnil,omitempty" name:"DelayCleanupTime"`

	// 机器组元数据信息列表
	MetaTags []*MetaTagInfo `json:"MetaTags,omitnil,omitempty" name:"MetaTags"`
}

func (r *ModifyMachineGroupRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyMachineGroupRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GroupId")
	delete(f, "GroupName")
	delete(f, "MachineGroupType")
	delete(f, "Tags")
	delete(f, "AutoUpdate")
	delete(f, "UpdateStartTime")
	delete(f, "UpdateEndTime")
	delete(f, "ServiceLogging")
	delete(f, "DelayCleanupTime")
	delete(f, "MetaTags")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyMachineGroupRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyMachineGroupResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyMachineGroupResponse struct {
	*tchttp.BaseResponse
	Response *ModifyMachineGroupResponseParams `json:"Response"`
}

func (r *ModifyMachineGroupResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyMachineGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyMetricConfigRequestParams struct {
	// 指标日志主题id。
	// - 通过 [获取日志主题列表](https://cloud.tencent.com/document/product/614/56454) 获取日志主题Id。注意BizType 0:日志主题（默认值）， 1:指标主题
	// - 通过 [创建日志主题](https://cloud.tencent.com/document/product/614/56456) 获取日志主题Id。注意BizType 0:日志主题（默认值）， 1:指标主题
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 指标采集配置id
	ConfigId *string `json:"ConfigId,omitnil,omitempty" name:"ConfigId"`

	// 采集配置来源。支持 ：`0`、`1`
	// - 0:自建k8s
	// - 1:TKE
	Source *uint64 `json:"Source,omitnil,omitempty" name:"Source"`

	// 机器组id。
	GroupIds []*string `json:"GroupIds,omitnil,omitempty" name:"GroupIds"`

	// 操作状态,0:应用,1:暂停
	Operate *uint64 `json:"Operate,omitnil,omitempty" name:"Operate"`

	// 采集对象, Flag=0时生效
	Spec *MetricSpec `json:"Spec,omitnil,omitempty" name:"Spec"`

	// 标签处理, Flag=0时生效
	MetricRelabels []*Relabeling `json:"MetricRelabels,omitnil,omitempty" name:"MetricRelabels"`

	// 自定义元数据, Flag=0时生效
	MetricLabel *MetricConfigLabel `json:"MetricLabel,omitnil,omitempty" name:"MetricLabel"`

	// 通信协议 `http`、`https`；Flag=0时生效
	Scheme *string `json:"Scheme,omitnil,omitempty" name:"Scheme"`

	// 采集频率,  Flag=0时生效
	// - 校验格式：`^(((\d+)y)?((\d+)w)?((\d+)d)?((\d+)h)?((\d+)m)?((\d+)s)?((\d+)ms)?|0)$`
	// - 默认：60s
	ScrapeInterval *string `json:"ScrapeInterval,omitnil,omitempty" name:"ScrapeInterval"`

	// 采集超时时间。   Flag=0时生效
	// - 校验格式：`^(((\d+)y)?((\d+)w)?((\d+)d)?((\d+)h)?((\d+)m)?((\d+)s)?((\d+)ms)?|0)$`
	ScrapeTimeout *string `json:"ScrapeTimeout,omitnil,omitempty" name:"ScrapeTimeout"`

	// Prometheus如何处理标签之间的冲突。当Flag=0 && Type=1时生效，支持`true`,`false`
	// - `false`:配置数据中冲突的标签重命名
	// - `true`:忽略冲突的服务器端标签
	HonorLabels *bool `json:"HonorLabels,omitnil,omitempty" name:"HonorLabels"`

	// 采集配置yaml格式字符串, Flag=1时必填
	YamlSpec *MetricYamlSpec `json:"YamlSpec,omitnil,omitempty" name:"YamlSpec"`
}

type ModifyMetricConfigRequest struct {
	*tchttp.BaseRequest
	
	// 指标日志主题id。
	// - 通过 [获取日志主题列表](https://cloud.tencent.com/document/product/614/56454) 获取日志主题Id。注意BizType 0:日志主题（默认值）， 1:指标主题
	// - 通过 [创建日志主题](https://cloud.tencent.com/document/product/614/56456) 获取日志主题Id。注意BizType 0:日志主题（默认值）， 1:指标主题
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 指标采集配置id
	ConfigId *string `json:"ConfigId,omitnil,omitempty" name:"ConfigId"`

	// 采集配置来源。支持 ：`0`、`1`
	// - 0:自建k8s
	// - 1:TKE
	Source *uint64 `json:"Source,omitnil,omitempty" name:"Source"`

	// 机器组id。
	GroupIds []*string `json:"GroupIds,omitnil,omitempty" name:"GroupIds"`

	// 操作状态,0:应用,1:暂停
	Operate *uint64 `json:"Operate,omitnil,omitempty" name:"Operate"`

	// 采集对象, Flag=0时生效
	Spec *MetricSpec `json:"Spec,omitnil,omitempty" name:"Spec"`

	// 标签处理, Flag=0时生效
	MetricRelabels []*Relabeling `json:"MetricRelabels,omitnil,omitempty" name:"MetricRelabels"`

	// 自定义元数据, Flag=0时生效
	MetricLabel *MetricConfigLabel `json:"MetricLabel,omitnil,omitempty" name:"MetricLabel"`

	// 通信协议 `http`、`https`；Flag=0时生效
	Scheme *string `json:"Scheme,omitnil,omitempty" name:"Scheme"`

	// 采集频率,  Flag=0时生效
	// - 校验格式：`^(((\d+)y)?((\d+)w)?((\d+)d)?((\d+)h)?((\d+)m)?((\d+)s)?((\d+)ms)?|0)$`
	// - 默认：60s
	ScrapeInterval *string `json:"ScrapeInterval,omitnil,omitempty" name:"ScrapeInterval"`

	// 采集超时时间。   Flag=0时生效
	// - 校验格式：`^(((\d+)y)?((\d+)w)?((\d+)d)?((\d+)h)?((\d+)m)?((\d+)s)?((\d+)ms)?|0)$`
	ScrapeTimeout *string `json:"ScrapeTimeout,omitnil,omitempty" name:"ScrapeTimeout"`

	// Prometheus如何处理标签之间的冲突。当Flag=0 && Type=1时生效，支持`true`,`false`
	// - `false`:配置数据中冲突的标签重命名
	// - `true`:忽略冲突的服务器端标签
	HonorLabels *bool `json:"HonorLabels,omitnil,omitempty" name:"HonorLabels"`

	// 采集配置yaml格式字符串, Flag=1时必填
	YamlSpec *MetricYamlSpec `json:"YamlSpec,omitnil,omitempty" name:"YamlSpec"`
}

func (r *ModifyMetricConfigRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyMetricConfigRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TopicId")
	delete(f, "ConfigId")
	delete(f, "Source")
	delete(f, "GroupIds")
	delete(f, "Operate")
	delete(f, "Spec")
	delete(f, "MetricRelabels")
	delete(f, "MetricLabel")
	delete(f, "Scheme")
	delete(f, "ScrapeInterval")
	delete(f, "ScrapeTimeout")
	delete(f, "HonorLabels")
	delete(f, "YamlSpec")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyMetricConfigRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyMetricConfigResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyMetricConfigResponse struct {
	*tchttp.BaseResponse
	Response *ModifyMetricConfigResponseParams `json:"Response"`
}

func (r *ModifyMetricConfigResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyMetricConfigResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyMetricSubscribeRequestParams struct {
	// 指标采集任务的日志主题id。必填字段
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 指标采集任务id。必填字段
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 名称：长度不超过64字符，以字母开头，接受0-9,a-z,A-Z, _,-,中文字符。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 云产品命名空间。
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// 指标配置信息。
	Metrics []*MetricConfig `json:"Metrics,omitnil,omitempty" name:"Metrics"`

	// 实例配置信息。
	InstanceInfo *InstanceConfig `json:"InstanceInfo,omitnil,omitempty" name:"InstanceInfo"`

	// 任务状态。
	// 
	// 1： 未启用
	// 
	// 2： 启用
	Enable *uint64 `json:"Enable,omitnil,omitempty" name:"Enable"`
}

type ModifyMetricSubscribeRequest struct {
	*tchttp.BaseRequest
	
	// 指标采集任务的日志主题id。必填字段
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 指标采集任务id。必填字段
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 名称：长度不超过64字符，以字母开头，接受0-9,a-z,A-Z, _,-,中文字符。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 云产品命名空间。
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// 指标配置信息。
	Metrics []*MetricConfig `json:"Metrics,omitnil,omitempty" name:"Metrics"`

	// 实例配置信息。
	InstanceInfo *InstanceConfig `json:"InstanceInfo,omitnil,omitempty" name:"InstanceInfo"`

	// 任务状态。
	// 
	// 1： 未启用
	// 
	// 2： 启用
	Enable *uint64 `json:"Enable,omitnil,omitempty" name:"Enable"`
}

func (r *ModifyMetricSubscribeRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyMetricSubscribeRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TopicId")
	delete(f, "TaskId")
	delete(f, "Name")
	delete(f, "Namespace")
	delete(f, "Metrics")
	delete(f, "InstanceInfo")
	delete(f, "Enable")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyMetricSubscribeRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyMetricSubscribeResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyMetricSubscribeResponse struct {
	*tchttp.BaseResponse
	Response *ModifyMetricSubscribeResponseParams `json:"Response"`
}

func (r *ModifyMetricSubscribeResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyMetricSubscribeResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyNetworkApplicationRequestParams struct {
	// <p>网络应用id</p>
	NetworkAppId *string `json:"NetworkAppId,omitnil,omitempty" name:"NetworkAppId"`

	// <p>网络应用名称：长度不超过64字符，名称不能重复。</p><ul><li>只能包含以下字符：<ul><li>英文字母（大小写）</li><li>数字</li><li>下划线</li><li>连字符（减号）</li><li>汉字</li></ul></li><li>至少包含一个字符</li><li>不能包含空格</li><li>不能包含其他特殊字符（如 @、#、$、% 等）</li></ul>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`
}

type ModifyNetworkApplicationRequest struct {
	*tchttp.BaseRequest
	
	// <p>网络应用id</p>
	NetworkAppId *string `json:"NetworkAppId,omitnil,omitempty" name:"NetworkAppId"`

	// <p>网络应用名称：长度不超过64字符，名称不能重复。</p><ul><li>只能包含以下字符：<ul><li>英文字母（大小写）</li><li>数字</li><li>下划线</li><li>连字符（减号）</li><li>汉字</li></ul></li><li>至少包含一个字符</li><li>不能包含空格</li><li>不能包含其他特殊字符（如 @、#、$、% 等）</li></ul>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`
}

func (r *ModifyNetworkApplicationRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyNetworkApplicationRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "NetworkAppId")
	delete(f, "Name")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyNetworkApplicationRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyNetworkApplicationResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyNetworkApplicationResponse struct {
	*tchttp.BaseResponse
	Response *ModifyNetworkApplicationResponseParams `json:"Response"`
}

func (r *ModifyNetworkApplicationResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyNetworkApplicationResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyNoticeContentRequestParams struct {
	// 通知内容模板ID。-通过[获取通知内容模板](https://cloud.tencent.com/document/api/614/111714)获取通知内容模板ID
	NoticeContentId *string `json:"NoticeContentId,omitnil,omitempty" name:"NoticeContentId"`

	// 通知内容模板名称。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 通知内容语言。
	// 
	// 0：中文 1：英文
	Type *uint64 `json:"Type,omitnil,omitempty" name:"Type"`

	// 通知内容模板详细信息。
	NoticeContents []*NoticeContent `json:"NoticeContents,omitnil,omitempty" name:"NoticeContents"`
}

type ModifyNoticeContentRequest struct {
	*tchttp.BaseRequest
	
	// 通知内容模板ID。-通过[获取通知内容模板](https://cloud.tencent.com/document/api/614/111714)获取通知内容模板ID
	NoticeContentId *string `json:"NoticeContentId,omitnil,omitempty" name:"NoticeContentId"`

	// 通知内容模板名称。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 通知内容语言。
	// 
	// 0：中文 1：英文
	Type *uint64 `json:"Type,omitnil,omitempty" name:"Type"`

	// 通知内容模板详细信息。
	NoticeContents []*NoticeContent `json:"NoticeContents,omitnil,omitempty" name:"NoticeContents"`
}

func (r *ModifyNoticeContentRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyNoticeContentRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "NoticeContentId")
	delete(f, "Name")
	delete(f, "Type")
	delete(f, "NoticeContents")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyNoticeContentRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyNoticeContentResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyNoticeContentResponse struct {
	*tchttp.BaseResponse
	Response *ModifyNoticeContentResponseParams `json:"Response"`
}

func (r *ModifyNoticeContentResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyNoticeContentResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyRecordingRuleTaskRequestParams struct {
	// <p>任务ID</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>源指标主题id</p>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>目标指标主题id</p>
	DstTopicId *string `json:"DstTopicId,omitnil,omitempty" name:"DstTopicId"`

	// <p>任务名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>任务启动状态.   1开启,  2关闭</p>
	EnableFlag *int64 `json:"EnableFlag,omitnil,omitempty" name:"EnableFlag"`

	// <p>调度开始时间,Unix时间戳，单位ms</p>
	ProcessStartTime *int64 `json:"ProcessStartTime,omitnil,omitempty" name:"ProcessStartTime"`

	// <p>调度周期(分钟)，支持范围(0,1440]分钟。</p>
	ProcessPeriod *int64 `json:"ProcessPeriod,omitnil,omitempty" name:"ProcessPeriod"`

	// <p>执行延迟(秒)</p>
	ProcessDelay *int64 `json:"ProcessDelay,omitnil,omitempty" name:"ProcessDelay"`

	// <p>指标名称</p>
	MetricName *string `json:"MetricName,omitnil,omitempty" name:"MetricName"`

	// <p>执行语句(PromQL)</p>
	RecordingRuleContent *string `json:"RecordingRuleContent,omitnil,omitempty" name:"RecordingRuleContent"`

	// <p>自定义指标名称</p>
	CustomMetricLabels []*MetricLabel `json:"CustomMetricLabels,omitnil,omitempty" name:"CustomMetricLabels"`

	// <p>是否开启投递服务日志。1：关闭，2：开启。</p>
	HasServicesLog *uint64 `json:"HasServicesLog,omitnil,omitempty" name:"HasServicesLog"`
}

type ModifyRecordingRuleTaskRequest struct {
	*tchttp.BaseRequest
	
	// <p>任务ID</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>源指标主题id</p>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>目标指标主题id</p>
	DstTopicId *string `json:"DstTopicId,omitnil,omitempty" name:"DstTopicId"`

	// <p>任务名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>任务启动状态.   1开启,  2关闭</p>
	EnableFlag *int64 `json:"EnableFlag,omitnil,omitempty" name:"EnableFlag"`

	// <p>调度开始时间,Unix时间戳，单位ms</p>
	ProcessStartTime *int64 `json:"ProcessStartTime,omitnil,omitempty" name:"ProcessStartTime"`

	// <p>调度周期(分钟)，支持范围(0,1440]分钟。</p>
	ProcessPeriod *int64 `json:"ProcessPeriod,omitnil,omitempty" name:"ProcessPeriod"`

	// <p>执行延迟(秒)</p>
	ProcessDelay *int64 `json:"ProcessDelay,omitnil,omitempty" name:"ProcessDelay"`

	// <p>指标名称</p>
	MetricName *string `json:"MetricName,omitnil,omitempty" name:"MetricName"`

	// <p>执行语句(PromQL)</p>
	RecordingRuleContent *string `json:"RecordingRuleContent,omitnil,omitempty" name:"RecordingRuleContent"`

	// <p>自定义指标名称</p>
	CustomMetricLabels []*MetricLabel `json:"CustomMetricLabels,omitnil,omitempty" name:"CustomMetricLabels"`

	// <p>是否开启投递服务日志。1：关闭，2：开启。</p>
	HasServicesLog *uint64 `json:"HasServicesLog,omitnil,omitempty" name:"HasServicesLog"`
}

func (r *ModifyRecordingRuleTaskRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyRecordingRuleTaskRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TaskId")
	delete(f, "TopicId")
	delete(f, "DstTopicId")
	delete(f, "Name")
	delete(f, "EnableFlag")
	delete(f, "ProcessStartTime")
	delete(f, "ProcessPeriod")
	delete(f, "ProcessDelay")
	delete(f, "MetricName")
	delete(f, "RecordingRuleContent")
	delete(f, "CustomMetricLabels")
	delete(f, "HasServicesLog")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyRecordingRuleTaskRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyRecordingRuleTaskResponseParams struct {
	// <p>预聚合任务id</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyRecordingRuleTaskResponse struct {
	*tchttp.BaseResponse
	Response *ModifyRecordingRuleTaskResponseParams `json:"Response"`
}

func (r *ModifyRecordingRuleTaskResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyRecordingRuleTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyRecordingRuleYamlTaskRequestParams struct {
	// <p>Yaml配置id</p>
	YamlID *string `json:"YamlID,omitnil,omitempty" name:"YamlID"`

	// <p>源指标主题id</p>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>目标指标主题id</p>
	DstTopicId *string `json:"DstTopicId,omitnil,omitempty" name:"DstTopicId"`

	// <p>任务状态； 1:开启；2:关闭</p>
	EnableFlag *uint64 `json:"EnableFlag,omitnil,omitempty" name:"EnableFlag"`

	// <p>调度开始时间,Unix时间戳，单位ms</p>
	ProcessStartTime *uint64 `json:"ProcessStartTime,omitnil,omitempty" name:"ProcessStartTime"`

	// <p>调度周期(分钟)，支持范围(0,1440]分钟。</p>
	ProcessPeriod *int64 `json:"ProcessPeriod,omitnil,omitempty" name:"ProcessPeriod"`

	// <p>执行延迟(秒)</p>
	ProcessDelay *int64 `json:"ProcessDelay,omitnil,omitempty" name:"ProcessDelay"`

	// <p>yaml配置名称</p>
	YamlConfigName *string `json:"YamlConfigName,omitnil,omitempty" name:"YamlConfigName"`

	// <p>yaml配置内容</p>
	YamlContent *string `json:"YamlContent,omitnil,omitempty" name:"YamlContent"`

	// <p>是否开启投递服务日志。1：关闭，2：开启。</p>
	HasServicesLog *uint64 `json:"HasServicesLog,omitnil,omitempty" name:"HasServicesLog"`
}

type ModifyRecordingRuleYamlTaskRequest struct {
	*tchttp.BaseRequest
	
	// <p>Yaml配置id</p>
	YamlID *string `json:"YamlID,omitnil,omitempty" name:"YamlID"`

	// <p>源指标主题id</p>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>目标指标主题id</p>
	DstTopicId *string `json:"DstTopicId,omitnil,omitempty" name:"DstTopicId"`

	// <p>任务状态； 1:开启；2:关闭</p>
	EnableFlag *uint64 `json:"EnableFlag,omitnil,omitempty" name:"EnableFlag"`

	// <p>调度开始时间,Unix时间戳，单位ms</p>
	ProcessStartTime *uint64 `json:"ProcessStartTime,omitnil,omitempty" name:"ProcessStartTime"`

	// <p>调度周期(分钟)，支持范围(0,1440]分钟。</p>
	ProcessPeriod *int64 `json:"ProcessPeriod,omitnil,omitempty" name:"ProcessPeriod"`

	// <p>执行延迟(秒)</p>
	ProcessDelay *int64 `json:"ProcessDelay,omitnil,omitempty" name:"ProcessDelay"`

	// <p>yaml配置名称</p>
	YamlConfigName *string `json:"YamlConfigName,omitnil,omitempty" name:"YamlConfigName"`

	// <p>yaml配置内容</p>
	YamlContent *string `json:"YamlContent,omitnil,omitempty" name:"YamlContent"`

	// <p>是否开启投递服务日志。1：关闭，2：开启。</p>
	HasServicesLog *uint64 `json:"HasServicesLog,omitnil,omitempty" name:"HasServicesLog"`
}

func (r *ModifyRecordingRuleYamlTaskRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyRecordingRuleYamlTaskRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "YamlID")
	delete(f, "TopicId")
	delete(f, "DstTopicId")
	delete(f, "EnableFlag")
	delete(f, "ProcessStartTime")
	delete(f, "ProcessPeriod")
	delete(f, "ProcessDelay")
	delete(f, "YamlConfigName")
	delete(f, "YamlContent")
	delete(f, "HasServicesLog")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyRecordingRuleYamlTaskRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyRecordingRuleYamlTaskResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyRecordingRuleYamlTaskResponse struct {
	*tchttp.BaseResponse
	Response *ModifyRecordingRuleYamlTaskResponseParams `json:"Response"`
}

func (r *ModifyRecordingRuleYamlTaskResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyRecordingRuleYamlTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyRemoteWriteTaskRequestParams struct {
	// <p>任务id</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>日志主题id</p>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>任务状态<br>0 关闭 1 开启</p>
	Enable *uint64 `json:"Enable,omitnil,omitempty" name:"Enable"`

	// <p>RemoteWrite任务名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>1 内网 2外网</p>
	NetType *uint64 `json:"NetType,omitnil,omitempty" name:"NetType"`

	// <p>私有网络id</p>
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// <p>目标服务名称</p>
	Target *string `json:"Target,omitnil,omitempty" name:"Target"`

	// <p>目标地址</p>
	RemoteWriteURL *string `json:"RemoteWriteURL,omitnil,omitempty" name:"RemoteWriteURL"`

	// <p>0: 无鉴权 1: basic_auth 2: token</p>
	AuthType *uint64 `json:"AuthType,omitnil,omitempty" name:"AuthType"`

	// <p>鉴权信息</p>
	AuthInfo *RemoteWriteAuthInfo `json:"AuthInfo,omitnil,omitempty" name:"AuthInfo"`

	// <p>后端服务类型<br>-1 没有<br>0 CVM<br>1025 CLB</p>
	VirtualGatewayType *int64 `json:"VirtualGatewayType,omitnil,omitempty" name:"VirtualGatewayType"`

	// <p>云时序数据库实例ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>是否开启投递服务日志。1：关闭，2：开启。</p>
	HasServicesLog *uint64 `json:"HasServicesLog,omitnil,omitempty" name:"HasServicesLog"`
}

type ModifyRemoteWriteTaskRequest struct {
	*tchttp.BaseRequest
	
	// <p>任务id</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>日志主题id</p>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>任务状态<br>0 关闭 1 开启</p>
	Enable *uint64 `json:"Enable,omitnil,omitempty" name:"Enable"`

	// <p>RemoteWrite任务名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>1 内网 2外网</p>
	NetType *uint64 `json:"NetType,omitnil,omitempty" name:"NetType"`

	// <p>私有网络id</p>
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// <p>目标服务名称</p>
	Target *string `json:"Target,omitnil,omitempty" name:"Target"`

	// <p>目标地址</p>
	RemoteWriteURL *string `json:"RemoteWriteURL,omitnil,omitempty" name:"RemoteWriteURL"`

	// <p>0: 无鉴权 1: basic_auth 2: token</p>
	AuthType *uint64 `json:"AuthType,omitnil,omitempty" name:"AuthType"`

	// <p>鉴权信息</p>
	AuthInfo *RemoteWriteAuthInfo `json:"AuthInfo,omitnil,omitempty" name:"AuthInfo"`

	// <p>后端服务类型<br>-1 没有<br>0 CVM<br>1025 CLB</p>
	VirtualGatewayType *int64 `json:"VirtualGatewayType,omitnil,omitempty" name:"VirtualGatewayType"`

	// <p>云时序数据库实例ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>是否开启投递服务日志。1：关闭，2：开启。</p>
	HasServicesLog *uint64 `json:"HasServicesLog,omitnil,omitempty" name:"HasServicesLog"`
}

func (r *ModifyRemoteWriteTaskRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyRemoteWriteTaskRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TaskId")
	delete(f, "TopicId")
	delete(f, "Enable")
	delete(f, "Name")
	delete(f, "NetType")
	delete(f, "VpcId")
	delete(f, "Target")
	delete(f, "RemoteWriteURL")
	delete(f, "AuthType")
	delete(f, "AuthInfo")
	delete(f, "VirtualGatewayType")
	delete(f, "InstanceId")
	delete(f, "HasServicesLog")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyRemoteWriteTaskRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyRemoteWriteTaskResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyRemoteWriteTaskResponse struct {
	*tchttp.BaseResponse
	Response *ModifyRemoteWriteTaskResponseParams `json:"Response"`
}

func (r *ModifyRemoteWriteTaskResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyRemoteWriteTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyResourceGraphEntityTopicsRelationRequestParams struct {
	// <p>资源图谱id</p>
	ResourceGraphId *string `json:"ResourceGraphId,omitnil,omitempty" name:"ResourceGraphId"`

	// <p>实体id</p><p>仅支持手动关联tke以下实体：node、pod、deployment、statefulset、daemonset</p>
	EntityId *string `json:"EntityId,omitnil,omitempty" name:"EntityId"`

	// <p>资源图谱实体关联的topic</p>
	TopicInfos []*ResourceGraphEntityRelatedTopic `json:"TopicInfos,omitnil,omitempty" name:"TopicInfos"`
}

type ModifyResourceGraphEntityTopicsRelationRequest struct {
	*tchttp.BaseRequest
	
	// <p>资源图谱id</p>
	ResourceGraphId *string `json:"ResourceGraphId,omitnil,omitempty" name:"ResourceGraphId"`

	// <p>实体id</p><p>仅支持手动关联tke以下实体：node、pod、deployment、statefulset、daemonset</p>
	EntityId *string `json:"EntityId,omitnil,omitempty" name:"EntityId"`

	// <p>资源图谱实体关联的topic</p>
	TopicInfos []*ResourceGraphEntityRelatedTopic `json:"TopicInfos,omitnil,omitempty" name:"TopicInfos"`
}

func (r *ModifyResourceGraphEntityTopicsRelationRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyResourceGraphEntityTopicsRelationRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ResourceGraphId")
	delete(f, "EntityId")
	delete(f, "TopicInfos")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyResourceGraphEntityTopicsRelationRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyResourceGraphEntityTopicsRelationResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyResourceGraphEntityTopicsRelationResponse struct {
	*tchttp.BaseResponse
	Response *ModifyResourceGraphEntityTopicsRelationResponseParams `json:"Response"`
}

func (r *ModifyResourceGraphEntityTopicsRelationResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyResourceGraphEntityTopicsRelationResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyResourceGraphProductIngestTaskRequestParams struct {
	// <p>资源图谱id</p>
	ResourceGraphId *string `json:"ResourceGraphId,omitnil,omitempty" name:"ResourceGraphId"`

	// <p>待修改的任务id</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>实例选择方案</p><p>枚举值：</p><ul><li>0： 所有示例</li><li>1： 按标签选择</li><li>2： 手动选择</li></ul>
	SelectionMode *uint64 `json:"SelectionMode,omitnil,omitempty" name:"SelectionMode"`

	// <p>实例id。当选择方式使用“指定实例”时，需要填写</p>
	InstanceIds []*string `json:"InstanceIds,omitnil,omitempty" name:"InstanceIds"`

	// <p>eBPF 采集规则（仅 EBPF 产品）</p>
	EBPFCollectRule *EBPFCollectRule `json:"EBPFCollectRule,omitnil,omitempty" name:"EBPFCollectRule"`

	// <p>标签。当实例选择方案使用“按标签选择”时，需要填写</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`
}

type ModifyResourceGraphProductIngestTaskRequest struct {
	*tchttp.BaseRequest
	
	// <p>资源图谱id</p>
	ResourceGraphId *string `json:"ResourceGraphId,omitnil,omitempty" name:"ResourceGraphId"`

	// <p>待修改的任务id</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>实例选择方案</p><p>枚举值：</p><ul><li>0： 所有示例</li><li>1： 按标签选择</li><li>2： 手动选择</li></ul>
	SelectionMode *uint64 `json:"SelectionMode,omitnil,omitempty" name:"SelectionMode"`

	// <p>实例id。当选择方式使用“指定实例”时，需要填写</p>
	InstanceIds []*string `json:"InstanceIds,omitnil,omitempty" name:"InstanceIds"`

	// <p>eBPF 采集规则（仅 EBPF 产品）</p>
	EBPFCollectRule *EBPFCollectRule `json:"EBPFCollectRule,omitnil,omitempty" name:"EBPFCollectRule"`

	// <p>标签。当实例选择方案使用“按标签选择”时，需要填写</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`
}

func (r *ModifyResourceGraphProductIngestTaskRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyResourceGraphProductIngestTaskRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ResourceGraphId")
	delete(f, "TaskId")
	delete(f, "SelectionMode")
	delete(f, "InstanceIds")
	delete(f, "EBPFCollectRule")
	delete(f, "Tags")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyResourceGraphProductIngestTaskRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyResourceGraphProductIngestTaskResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyResourceGraphProductIngestTaskResponse struct {
	*tchttp.BaseResponse
	Response *ModifyResourceGraphProductIngestTaskResponseParams `json:"Response"`
}

func (r *ModifyResourceGraphProductIngestTaskResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyResourceGraphProductIngestTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyResourceGraphRequestParams struct {
	// <p>待修改的资源图谱id</p>
	ResourceGraphId *string `json:"ResourceGraphId,omitnil,omitempty" name:"ResourceGraphId"`

	// <p>修改后的资源图谱名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>修改后的资源图谱描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>标签描述列表，通过指定该参数可以同时绑定标签到相应的主题。最大支持10个标签键值对，同一个资源只能绑定到同一个标签键下。</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`
}

type ModifyResourceGraphRequest struct {
	*tchttp.BaseRequest
	
	// <p>待修改的资源图谱id</p>
	ResourceGraphId *string `json:"ResourceGraphId,omitnil,omitempty" name:"ResourceGraphId"`

	// <p>修改后的资源图谱名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>修改后的资源图谱描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>标签描述列表，通过指定该参数可以同时绑定标签到相应的主题。最大支持10个标签键值对，同一个资源只能绑定到同一个标签键下。</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`
}

func (r *ModifyResourceGraphRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyResourceGraphRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ResourceGraphId")
	delete(f, "Name")
	delete(f, "Description")
	delete(f, "Tags")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyResourceGraphRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyResourceGraphResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyResourceGraphResponse struct {
	*tchttp.BaseResponse
	Response *ModifyResourceGraphResponseParams `json:"Response"`
}

func (r *ModifyResourceGraphResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyResourceGraphResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyS3RechargeRequestParams struct {
	// <p>导入任务Id</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>日志主题Id。</p><ul><li>通过<a href="https://cloud.tencent.com/document/product/614/56454">获取日志主题列表</a>获取日志主题Id。</li></ul>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>s3导入任务名称,最大支持128个字节。</p><p>同一个TopicId下的s3任务Name必须唯一</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>s3导入任务类型.</p><p>枚举值：</p><ul><li>1： 一次性导入任务</li><li>2： 持续性导入任务</li></ul>
	TaskType *uint64 `json:"TaskType,omitnil,omitempty" name:"TaskType"`

	// <p>是否启用</p><p>枚举值：</p><ul><li>0： 暂停</li><li>1： 启用</li></ul>
	Enable *uint64 `json:"Enable,omitnil,omitempty" name:"Enable"`

	// <p>s3存储桶</p>
	Bucket *string `json:"Bucket,omitnil,omitempty" name:"Bucket"`

	// <p>地域</p>
	S3Region *string `json:"S3Region,omitnil,omitempty" name:"S3Region"`

	// <p>访问密钥 ID（Access Key ID）</p>
	AccessKeyId *string `json:"AccessKeyId,omitnil,omitempty" name:"AccessKeyId"`

	// <p>访问密钥Key（Secret Access Key）</p>
	SecretAccessKey *string `json:"SecretAccessKey,omitnil,omitempty" name:"SecretAccessKey"`

	// <p>自定义端点</p>
	Endpoint *string `json:"Endpoint,omitnil,omitempty" name:"Endpoint"`

	// <p>采集的日志类型，json_log代表json格式日志，delimiter_log代表分隔符格式日志，minimalist_log代表单行全文；<br>默认为minimalist_log</p>
	LogType *string `json:"LogType,omitnil,omitempty" name:"LogType"`

	// <p>s3文件所在文件夹的前缀。默认为空，投递存储桶下所有的文件。</p>
	Prefix *string `json:"Prefix,omitnil,omitempty" name:"Prefix"`

	// <p>压缩模式。支持: &quot;&quot;, &quot;gzip&quot;, &quot;lzop&quot;, &quot;snappy&quot;。</p>
	Compress *string `json:"Compress,omitnil,omitempty" name:"Compress"`

	// <p>提取规则，如果设置了ExtractRule，则必须设置LogType</p>
	ExtractRuleInfo *ExtractRuleInfo `json:"ExtractRuleInfo,omitnil,omitempty" name:"ExtractRuleInfo"`

	// <p>是否启用SQS。不传保持原配置； 开启开关仅对增量数据生效。</p>
	SQSEnabled *bool `json:"SQSEnabled,omitnil,omitempty" name:"SQSEnabled"`

	// <p>SQS队列URL。开启开关后仅对增量数据生效。</p>
	SQSUrl *string `json:"SQSUrl,omitnil,omitempty" name:"SQSUrl"`
}

type ModifyS3RechargeRequest struct {
	*tchttp.BaseRequest
	
	// <p>导入任务Id</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>日志主题Id。</p><ul><li>通过<a href="https://cloud.tencent.com/document/product/614/56454">获取日志主题列表</a>获取日志主题Id。</li></ul>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>s3导入任务名称,最大支持128个字节。</p><p>同一个TopicId下的s3任务Name必须唯一</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>s3导入任务类型.</p><p>枚举值：</p><ul><li>1： 一次性导入任务</li><li>2： 持续性导入任务</li></ul>
	TaskType *uint64 `json:"TaskType,omitnil,omitempty" name:"TaskType"`

	// <p>是否启用</p><p>枚举值：</p><ul><li>0： 暂停</li><li>1： 启用</li></ul>
	Enable *uint64 `json:"Enable,omitnil,omitempty" name:"Enable"`

	// <p>s3存储桶</p>
	Bucket *string `json:"Bucket,omitnil,omitempty" name:"Bucket"`

	// <p>地域</p>
	S3Region *string `json:"S3Region,omitnil,omitempty" name:"S3Region"`

	// <p>访问密钥 ID（Access Key ID）</p>
	AccessKeyId *string `json:"AccessKeyId,omitnil,omitempty" name:"AccessKeyId"`

	// <p>访问密钥Key（Secret Access Key）</p>
	SecretAccessKey *string `json:"SecretAccessKey,omitnil,omitempty" name:"SecretAccessKey"`

	// <p>自定义端点</p>
	Endpoint *string `json:"Endpoint,omitnil,omitempty" name:"Endpoint"`

	// <p>采集的日志类型，json_log代表json格式日志，delimiter_log代表分隔符格式日志，minimalist_log代表单行全文；<br>默认为minimalist_log</p>
	LogType *string `json:"LogType,omitnil,omitempty" name:"LogType"`

	// <p>s3文件所在文件夹的前缀。默认为空，投递存储桶下所有的文件。</p>
	Prefix *string `json:"Prefix,omitnil,omitempty" name:"Prefix"`

	// <p>压缩模式。支持: &quot;&quot;, &quot;gzip&quot;, &quot;lzop&quot;, &quot;snappy&quot;。</p>
	Compress *string `json:"Compress,omitnil,omitempty" name:"Compress"`

	// <p>提取规则，如果设置了ExtractRule，则必须设置LogType</p>
	ExtractRuleInfo *ExtractRuleInfo `json:"ExtractRuleInfo,omitnil,omitempty" name:"ExtractRuleInfo"`

	// <p>是否启用SQS。不传保持原配置； 开启开关仅对增量数据生效。</p>
	SQSEnabled *bool `json:"SQSEnabled,omitnil,omitempty" name:"SQSEnabled"`

	// <p>SQS队列URL。开启开关后仅对增量数据生效。</p>
	SQSUrl *string `json:"SQSUrl,omitnil,omitempty" name:"SQSUrl"`
}

func (r *ModifyS3RechargeRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyS3RechargeRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TaskId")
	delete(f, "TopicId")
	delete(f, "Name")
	delete(f, "TaskType")
	delete(f, "Enable")
	delete(f, "Bucket")
	delete(f, "S3Region")
	delete(f, "AccessKeyId")
	delete(f, "SecretAccessKey")
	delete(f, "Endpoint")
	delete(f, "LogType")
	delete(f, "Prefix")
	delete(f, "Compress")
	delete(f, "ExtractRuleInfo")
	delete(f, "SQSEnabled")
	delete(f, "SQSUrl")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyS3RechargeRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyS3RechargeResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyS3RechargeResponse struct {
	*tchttp.BaseResponse
	Response *ModifyS3RechargeResponseParams `json:"Response"`
}

func (r *ModifyS3RechargeResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyS3RechargeResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyScheduledSqlRequestParams struct {
	// <p>任务ID，通过<a href="https://cloud.tencent.com/document/product/614/95519">获取定时SQL分析任务列表</a>获取</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>源日志主题，通过<a href="https://cloud.tencent.com/document/product/614/95519">获取定时SQL分析任务列表</a>获取</p>
	SrcTopicId *string `json:"SrcTopicId,omitnil,omitempty" name:"SrcTopicId"`

	// <p>任务启动状态.   1开启,  2关闭</p>
	EnableFlag *int64 `json:"EnableFlag,omitnil,omitempty" name:"EnableFlag"`

	// <p>定时SQL分析的目标日志主题</p>
	DstResource *ScheduledSqlResouceInfo `json:"DstResource,omitnil,omitempty" name:"DstResource"`

	// <p>查询语句</p>
	ScheduledSqlContent *string `json:"ScheduledSqlContent,omitnil,omitempty" name:"ScheduledSqlContent"`

	// <p>调度周期(分钟)，1~1440分钟</p>
	ProcessPeriod *int64 `json:"ProcessPeriod,omitnil,omitempty" name:"ProcessPeriod"`

	// <p>单次查询的时间窗口. 例子中为近15分钟</p>
	ProcessTimeWindow *string `json:"ProcessTimeWindow,omitnil,omitempty" name:"ProcessTimeWindow"`

	// <p>执行延迟(秒)，0~120秒，默认60秒</p>
	ProcessDelay *int64 `json:"ProcessDelay,omitnil,omitempty" name:"ProcessDelay"`

	// <p>源topicId的地域信息,支持地域见 <a href="https://cloud.tencent.com/document/api/614/56474#.E5.9C.B0.E5.9F.9F.E5.88.97.E8.A1.A8">地域列表</a> 文档</p>
	SrcTopicRegion *string `json:"SrcTopicRegion,omitnil,omitempty" name:"SrcTopicRegion"`

	// <p>任务名称，0~255字符</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>语法规则。 默认值为0。 0：Lucene语法，1：CQL语法</p>
	SyntaxRule *uint64 `json:"SyntaxRule,omitnil,omitempty" name:"SyntaxRule"`

	// <p>是否开启投递服务日志。1：关闭，2：开启。</p>
	HasServicesLog *uint64 `json:"HasServicesLog,omitnil,omitempty" name:"HasServicesLog"`

	// <p>全文检索查询标记。1：关闭，2：打开。</p>
	FullQuery *uint64 `json:"FullQuery,omitnil,omitempty" name:"FullQuery"`

	// <p>调度周期单位</p><p>取值范围：[1, 2]</p><p>默认值：1</p><p>默认值1（分钟），其他值2（秒）</p>
	ProcessPeriodUnit *int64 `json:"ProcessPeriodUnit,omitnil,omitempty" name:"ProcessPeriodUnit"`
}

type ModifyScheduledSqlRequest struct {
	*tchttp.BaseRequest
	
	// <p>任务ID，通过<a href="https://cloud.tencent.com/document/product/614/95519">获取定时SQL分析任务列表</a>获取</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>源日志主题，通过<a href="https://cloud.tencent.com/document/product/614/95519">获取定时SQL分析任务列表</a>获取</p>
	SrcTopicId *string `json:"SrcTopicId,omitnil,omitempty" name:"SrcTopicId"`

	// <p>任务启动状态.   1开启,  2关闭</p>
	EnableFlag *int64 `json:"EnableFlag,omitnil,omitempty" name:"EnableFlag"`

	// <p>定时SQL分析的目标日志主题</p>
	DstResource *ScheduledSqlResouceInfo `json:"DstResource,omitnil,omitempty" name:"DstResource"`

	// <p>查询语句</p>
	ScheduledSqlContent *string `json:"ScheduledSqlContent,omitnil,omitempty" name:"ScheduledSqlContent"`

	// <p>调度周期(分钟)，1~1440分钟</p>
	ProcessPeriod *int64 `json:"ProcessPeriod,omitnil,omitempty" name:"ProcessPeriod"`

	// <p>单次查询的时间窗口. 例子中为近15分钟</p>
	ProcessTimeWindow *string `json:"ProcessTimeWindow,omitnil,omitempty" name:"ProcessTimeWindow"`

	// <p>执行延迟(秒)，0~120秒，默认60秒</p>
	ProcessDelay *int64 `json:"ProcessDelay,omitnil,omitempty" name:"ProcessDelay"`

	// <p>源topicId的地域信息,支持地域见 <a href="https://cloud.tencent.com/document/api/614/56474#.E5.9C.B0.E5.9F.9F.E5.88.97.E8.A1.A8">地域列表</a> 文档</p>
	SrcTopicRegion *string `json:"SrcTopicRegion,omitnil,omitempty" name:"SrcTopicRegion"`

	// <p>任务名称，0~255字符</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>语法规则。 默认值为0。 0：Lucene语法，1：CQL语法</p>
	SyntaxRule *uint64 `json:"SyntaxRule,omitnil,omitempty" name:"SyntaxRule"`

	// <p>是否开启投递服务日志。1：关闭，2：开启。</p>
	HasServicesLog *uint64 `json:"HasServicesLog,omitnil,omitempty" name:"HasServicesLog"`

	// <p>全文检索查询标记。1：关闭，2：打开。</p>
	FullQuery *uint64 `json:"FullQuery,omitnil,omitempty" name:"FullQuery"`

	// <p>调度周期单位</p><p>取值范围：[1, 2]</p><p>默认值：1</p><p>默认值1（分钟），其他值2（秒）</p>
	ProcessPeriodUnit *int64 `json:"ProcessPeriodUnit,omitnil,omitempty" name:"ProcessPeriodUnit"`
}

func (r *ModifyScheduledSqlRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyScheduledSqlRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TaskId")
	delete(f, "SrcTopicId")
	delete(f, "EnableFlag")
	delete(f, "DstResource")
	delete(f, "ScheduledSqlContent")
	delete(f, "ProcessPeriod")
	delete(f, "ProcessTimeWindow")
	delete(f, "ProcessDelay")
	delete(f, "SrcTopicRegion")
	delete(f, "Name")
	delete(f, "SyntaxRule")
	delete(f, "HasServicesLog")
	delete(f, "FullQuery")
	delete(f, "ProcessPeriodUnit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyScheduledSqlRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyScheduledSqlResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyScheduledSqlResponse struct {
	*tchttp.BaseResponse
	Response *ModifyScheduledSqlResponseParams `json:"Response"`
}

func (r *ModifyScheduledSqlResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyScheduledSqlResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifySearchViewRequestParams struct {
	// <p>视图ID</p>
	ViewId *string `json:"ViewId,omitnil,omitempty" name:"ViewId"`

	// <p>视图名称</p><p>参数格式：<code>^[a-z0-9][a-z0-9_-]{1,61}[a-z0-9]$</code></p>
	ViewName *string `json:"ViewName,omitnil,omitempty" name:"ViewName"`

	// <p>视图类型</p><p>枚举值：</p><ul><li>log： 日志主题</li><li>metric： 指标主题</li></ul><p>Topics字段中配置的主题信息应该与ViewType类型匹配</p>
	ViewType *string `json:"ViewType,omitnil,omitempty" name:"ViewType"`

	// <p>查询视图中包含的主题，最大可包含10个主题</p>
	Topics []*ViewSearchTopic `json:"Topics,omitnil,omitempty" name:"Topics"`

	// <p>描述信息</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`
}

type ModifySearchViewRequest struct {
	*tchttp.BaseRequest
	
	// <p>视图ID</p>
	ViewId *string `json:"ViewId,omitnil,omitempty" name:"ViewId"`

	// <p>视图名称</p><p>参数格式：<code>^[a-z0-9][a-z0-9_-]{1,61}[a-z0-9]$</code></p>
	ViewName *string `json:"ViewName,omitnil,omitempty" name:"ViewName"`

	// <p>视图类型</p><p>枚举值：</p><ul><li>log： 日志主题</li><li>metric： 指标主题</li></ul><p>Topics字段中配置的主题信息应该与ViewType类型匹配</p>
	ViewType *string `json:"ViewType,omitnil,omitempty" name:"ViewType"`

	// <p>查询视图中包含的主题，最大可包含10个主题</p>
	Topics []*ViewSearchTopic `json:"Topics,omitnil,omitempty" name:"Topics"`

	// <p>描述信息</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`
}

func (r *ModifySearchViewRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifySearchViewRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ViewId")
	delete(f, "ViewName")
	delete(f, "ViewType")
	delete(f, "Topics")
	delete(f, "Description")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifySearchViewRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifySearchViewResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifySearchViewResponse struct {
	*tchttp.BaseResponse
	Response *ModifySearchViewResponseParams `json:"Response"`
}

func (r *ModifySearchViewResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifySearchViewResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyShipperRequestParams struct {
	// <p>投递规则Id。</p><ul><li>通过 <a href="https://cloud.tencent.com/document/product/614/58745">获取投递任务列表</a>获取ShipperId。</li></ul>
	ShipperId *string `json:"ShipperId,omitnil,omitempty" name:"ShipperId"`

	// <p>COS存储桶，详见产品支持的<a href="https://cloud.tencent.com/document/product/436/13312">存储桶命名规范</a>。    </p><ul><li>通过<a href="https://cloud.tencent.com/document/product/436/8291">GET Service（List Buckets）</a>获取COS存储桶。</li></ul>
	Bucket *string `json:"Bucket,omitnil,omitempty" name:"Bucket"`

	// <p>投递规则投递的新的目录前缀。</p><ul><li>仅支持0-9A-Za-z-_/</li><li>最大支持256个字符</li></ul>
	Prefix *string `json:"Prefix,omitnil,omitempty" name:"Prefix"`

	// <p>投递规则的开关状态。true：开启投递任务；false：关闭投递任务。</p>
	Status *bool `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>投递规则的名字</p>
	ShipperName *string `json:"ShipperName,omitnil,omitempty" name:"ShipperName"`

	// <p>投递的时间间隔，单位 秒，默认300，范围 300-900</p>
	Interval *uint64 `json:"Interval,omitnil,omitempty" name:"Interval"`

	// <p>投递的文件的最大值，单位 MB，默认256，范围 5-256</p>
	MaxSize *uint64 `json:"MaxSize,omitnil,omitempty" name:"MaxSize"`

	// <p>投递日志的过滤规则，匹配的日志进行投递，各rule之间是and关系，最多5个，数组为空则表示不过滤而全部投递</p>
	FilterRules []*FilterRuleInfo `json:"FilterRules,omitnil,omitempty" name:"FilterRules"`

	// <p>投递日志的分区规则，支持strftime的时间格式表示</p>
	Partition *string `json:"Partition,omitnil,omitempty" name:"Partition"`

	// <p>投递日志的压缩配置</p>
	Compress *CompressInfo `json:"Compress,omitnil,omitempty" name:"Compress"`

	// <p>投递日志的内容格式配置</p>
	Content *ContentInfo `json:"Content,omitnil,omitempty" name:"Content"`

	// <p>投递文件命名配置，0：随机数命名，1：投递时间命名。</p>
	FilenameMode *uint64 `json:"FilenameMode,omitnil,omitempty" name:"FilenameMode"`

	// <p>对象存储类型，默认值为 STANDARD。枚举值请参见<a href="https://cloud.tencent.com/document/product/436/33417"> 存储类型概述</a> 文档。<br>参考值有：</p><ul><li>STANDARD：标准存储</li><li>STANDARD_IA：低频存储</li><li>ARCHIVE：归档存储</li><li>DEEP_ARCHIVE：深度归档存储</li><li>MAZ_STANDARD：标准存储（多 AZ）</li><li>MAZ_STANDARD_IA：低频存储（多 AZ）</li><li>INTELLIGENT_TIERING：智能分层存储</li><li>MAZ_INTELLIGENT_TIERING：智能分层存储（多 AZ）</li></ul>
	StorageType *string `json:"StorageType,omitnil,omitempty" name:"StorageType"`

	// <p>角色访问描述名 <a href="https://cloud.tencent.com/document/product/598/19381">创建角色</a></p>
	RoleArn *string `json:"RoleArn,omitnil,omitempty" name:"RoleArn"`

	// <p>外部ID</p>
	ExternalId *string `json:"ExternalId,omitnil,omitempty" name:"ExternalId"`

	// <p>用于生成投递到COS 的文件路径中的时间变量</p><p>入参限制：支持下面时区列表</p><ul><li>GMT-12:00</li><li>GMT-11:00</li><li>GMT-10:00</li><li>GMT-09:30</li><li>GMT-09:00</li><li>GMT-08:00</li><li>GMT-07:00</li><li>GMT-06:00</li><li>GMT-05:00</li><li>GMT-04:00</li><li>GMT-03:30</li><li>GMT-03:00</li><li>GMT-02:00</li><li>GMT-01:00</li><li>GMT+00:00</li><li>GMT+01:00</li><li>GMT+02:00</li><li>GMT+03:30</li><li>GMT+04:00</li><li>GMT+04:30</li><li>GMT+05:00</li><li>GMT+05:30</li><li>GMT+05:45</li><li>GMT+06:00</li><li>GMT+06:30</li><li>GMT+07:00</li><li>GMT+08:00</li><li>GMT+09:00</li><li>GMT+09:30</li><li>GMT+10:00</li><li>GMT+10:30</li><li>GMT+11:00</li><li>GMT+11:30</li><li>GMT+12:00</li><li>GMT+12:45</li><li>GMT+13:00</li><li>GMT+14:00</li><li>UTC-11:00</li><li>UTC-10:00</li><li>UTC-09:00</li><li>UTC-08:00</li><li>UTC-12:00</li><li>UTC-07:00</li><li>UTC-06:00</li><li>UTC-05:00</li><li>UTC-04:30</li><li>UTC-04:00</li><li>UTC-03:30</li><li>UTC-03:00</li><li>UTC-02:00</li><li>UTC-01:00</li><li>UTC+00:00</li><li>UTC+01:00</li><li>UTC+02:00</li><li>UTC+03:00</li><li>UTC+03:30</li><li>UTC+04:00</li><li>UTC+04:30</li><li>UTC+05:00</li><li>UTC+05:45</li><li>UTC+06:00</li><li>UTC+06:30</li><li>UTC+07:00</li><li>UTC+08:00</li><li>UTC+09:00</li><li>UTC+09:30</li><li>UTC+10:00</li><li>UTC+11:00</li><li>UTC+12:00</li><li>UTC+13:00</li></ul>
	TimeZone *string `json:"TimeZone,omitnil,omitempty" name:"TimeZone"`

	// <p>预过滤处理-对写入COS原始数据进行预过滤处理</p>
	DSLFilter *string `json:"DSLFilter,omitnil,omitempty" name:"DSLFilter"`
}

type ModifyShipperRequest struct {
	*tchttp.BaseRequest
	
	// <p>投递规则Id。</p><ul><li>通过 <a href="https://cloud.tencent.com/document/product/614/58745">获取投递任务列表</a>获取ShipperId。</li></ul>
	ShipperId *string `json:"ShipperId,omitnil,omitempty" name:"ShipperId"`

	// <p>COS存储桶，详见产品支持的<a href="https://cloud.tencent.com/document/product/436/13312">存储桶命名规范</a>。    </p><ul><li>通过<a href="https://cloud.tencent.com/document/product/436/8291">GET Service（List Buckets）</a>获取COS存储桶。</li></ul>
	Bucket *string `json:"Bucket,omitnil,omitempty" name:"Bucket"`

	// <p>投递规则投递的新的目录前缀。</p><ul><li>仅支持0-9A-Za-z-_/</li><li>最大支持256个字符</li></ul>
	Prefix *string `json:"Prefix,omitnil,omitempty" name:"Prefix"`

	// <p>投递规则的开关状态。true：开启投递任务；false：关闭投递任务。</p>
	Status *bool `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>投递规则的名字</p>
	ShipperName *string `json:"ShipperName,omitnil,omitempty" name:"ShipperName"`

	// <p>投递的时间间隔，单位 秒，默认300，范围 300-900</p>
	Interval *uint64 `json:"Interval,omitnil,omitempty" name:"Interval"`

	// <p>投递的文件的最大值，单位 MB，默认256，范围 5-256</p>
	MaxSize *uint64 `json:"MaxSize,omitnil,omitempty" name:"MaxSize"`

	// <p>投递日志的过滤规则，匹配的日志进行投递，各rule之间是and关系，最多5个，数组为空则表示不过滤而全部投递</p>
	FilterRules []*FilterRuleInfo `json:"FilterRules,omitnil,omitempty" name:"FilterRules"`

	// <p>投递日志的分区规则，支持strftime的时间格式表示</p>
	Partition *string `json:"Partition,omitnil,omitempty" name:"Partition"`

	// <p>投递日志的压缩配置</p>
	Compress *CompressInfo `json:"Compress,omitnil,omitempty" name:"Compress"`

	// <p>投递日志的内容格式配置</p>
	Content *ContentInfo `json:"Content,omitnil,omitempty" name:"Content"`

	// <p>投递文件命名配置，0：随机数命名，1：投递时间命名。</p>
	FilenameMode *uint64 `json:"FilenameMode,omitnil,omitempty" name:"FilenameMode"`

	// <p>对象存储类型，默认值为 STANDARD。枚举值请参见<a href="https://cloud.tencent.com/document/product/436/33417"> 存储类型概述</a> 文档。<br>参考值有：</p><ul><li>STANDARD：标准存储</li><li>STANDARD_IA：低频存储</li><li>ARCHIVE：归档存储</li><li>DEEP_ARCHIVE：深度归档存储</li><li>MAZ_STANDARD：标准存储（多 AZ）</li><li>MAZ_STANDARD_IA：低频存储（多 AZ）</li><li>INTELLIGENT_TIERING：智能分层存储</li><li>MAZ_INTELLIGENT_TIERING：智能分层存储（多 AZ）</li></ul>
	StorageType *string `json:"StorageType,omitnil,omitempty" name:"StorageType"`

	// <p>角色访问描述名 <a href="https://cloud.tencent.com/document/product/598/19381">创建角色</a></p>
	RoleArn *string `json:"RoleArn,omitnil,omitempty" name:"RoleArn"`

	// <p>外部ID</p>
	ExternalId *string `json:"ExternalId,omitnil,omitempty" name:"ExternalId"`

	// <p>用于生成投递到COS 的文件路径中的时间变量</p><p>入参限制：支持下面时区列表</p><ul><li>GMT-12:00</li><li>GMT-11:00</li><li>GMT-10:00</li><li>GMT-09:30</li><li>GMT-09:00</li><li>GMT-08:00</li><li>GMT-07:00</li><li>GMT-06:00</li><li>GMT-05:00</li><li>GMT-04:00</li><li>GMT-03:30</li><li>GMT-03:00</li><li>GMT-02:00</li><li>GMT-01:00</li><li>GMT+00:00</li><li>GMT+01:00</li><li>GMT+02:00</li><li>GMT+03:30</li><li>GMT+04:00</li><li>GMT+04:30</li><li>GMT+05:00</li><li>GMT+05:30</li><li>GMT+05:45</li><li>GMT+06:00</li><li>GMT+06:30</li><li>GMT+07:00</li><li>GMT+08:00</li><li>GMT+09:00</li><li>GMT+09:30</li><li>GMT+10:00</li><li>GMT+10:30</li><li>GMT+11:00</li><li>GMT+11:30</li><li>GMT+12:00</li><li>GMT+12:45</li><li>GMT+13:00</li><li>GMT+14:00</li><li>UTC-11:00</li><li>UTC-10:00</li><li>UTC-09:00</li><li>UTC-08:00</li><li>UTC-12:00</li><li>UTC-07:00</li><li>UTC-06:00</li><li>UTC-05:00</li><li>UTC-04:30</li><li>UTC-04:00</li><li>UTC-03:30</li><li>UTC-03:00</li><li>UTC-02:00</li><li>UTC-01:00</li><li>UTC+00:00</li><li>UTC+01:00</li><li>UTC+02:00</li><li>UTC+03:00</li><li>UTC+03:30</li><li>UTC+04:00</li><li>UTC+04:30</li><li>UTC+05:00</li><li>UTC+05:45</li><li>UTC+06:00</li><li>UTC+06:30</li><li>UTC+07:00</li><li>UTC+08:00</li><li>UTC+09:00</li><li>UTC+09:30</li><li>UTC+10:00</li><li>UTC+11:00</li><li>UTC+12:00</li><li>UTC+13:00</li></ul>
	TimeZone *string `json:"TimeZone,omitnil,omitempty" name:"TimeZone"`

	// <p>预过滤处理-对写入COS原始数据进行预过滤处理</p>
	DSLFilter *string `json:"DSLFilter,omitnil,omitempty" name:"DSLFilter"`
}

func (r *ModifyShipperRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyShipperRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ShipperId")
	delete(f, "Bucket")
	delete(f, "Prefix")
	delete(f, "Status")
	delete(f, "ShipperName")
	delete(f, "Interval")
	delete(f, "MaxSize")
	delete(f, "FilterRules")
	delete(f, "Partition")
	delete(f, "Compress")
	delete(f, "Content")
	delete(f, "FilenameMode")
	delete(f, "StorageType")
	delete(f, "RoleArn")
	delete(f, "ExternalId")
	delete(f, "TimeZone")
	delete(f, "DSLFilter")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyShipperRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyShipperResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyShipperResponse struct {
	*tchttp.BaseResponse
	Response *ModifyShipperResponseParams `json:"Response"`
}

func (r *ModifyShipperResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyShipperResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifySplunkDeliverRequestParams struct {
	// <p>任务id</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>日志主题id</p><ul><li>通过<a href="https://cloud.tencent.com/document/product/614/56454">获取日志主题列表</a>获取日志主题Id。</li></ul>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>投递任务名称name有以下限制：- 不能为空- 长度不大于256- 只能包含aA-zZ、下划线、-、0-9</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>投递任务启用状态；0:禁用；1:启用</p>
	Enable *int64 `json:"Enable,omitnil,omitempty" name:"Enable"`

	// <p>splunk投递任务-目标配置</p>
	NetInfo *NetInfo `json:"NetInfo,omitnil,omitempty" name:"NetInfo"`

	// <p>splunk投递任务元信息</p>
	MetadataInfo *MetadataInfo `json:"MetadataInfo,omitnil,omitempty" name:"MetadataInfo"`

	// <p>是否启用服务日志；1:关闭；2:开启</p>
	HasServiceLog *int64 `json:"HasServiceLog,omitnil,omitempty" name:"HasServiceLog"`

	// <p>高级配置-是否启用索引器;<br>1-不开启；2-开启；默认为：1</p>
	IndexAck *int64 `json:"IndexAck,omitnil,omitempty" name:"IndexAck"`

	// <p>高级配置-数据来源；不超过64个字符</p>
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`

	// <p>高级配置-数据来源类型；不超过64个字符</p>
	SourceType *string `json:"SourceType,omitnil,omitempty" name:"SourceType"`

	// <p>高级配置-Splunk写入的索引；不超过64个字符</p>
	Index *string `json:"Index,omitnil,omitempty" name:"Index"`

	// <p>高级配置-通道。<br>需满足限制：如果启用索引器，该值不能为空</p>
	Channel *string `json:"Channel,omitnil,omitempty" name:"Channel"`

	// <p>预过滤处理-对写入 Splunk 原始数据进行预过滤处理</p>
	DSLFilter *string `json:"DSLFilter,omitnil,omitempty" name:"DSLFilter"`

	// <p>高级配置-跨账户投递用户角色授权信息</p><p>取值参考：<a href="https://console.cloud.tencent.com/cam/role/create?payloadType=account">新建自定义角色</a></p>
	ExternalRole *ExternalRole `json:"ExternalRole,omitnil,omitempty" name:"ExternalRole"`
}

type ModifySplunkDeliverRequest struct {
	*tchttp.BaseRequest
	
	// <p>任务id</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>日志主题id</p><ul><li>通过<a href="https://cloud.tencent.com/document/product/614/56454">获取日志主题列表</a>获取日志主题Id。</li></ul>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>投递任务名称name有以下限制：- 不能为空- 长度不大于256- 只能包含aA-zZ、下划线、-、0-9</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>投递任务启用状态；0:禁用；1:启用</p>
	Enable *int64 `json:"Enable,omitnil,omitempty" name:"Enable"`

	// <p>splunk投递任务-目标配置</p>
	NetInfo *NetInfo `json:"NetInfo,omitnil,omitempty" name:"NetInfo"`

	// <p>splunk投递任务元信息</p>
	MetadataInfo *MetadataInfo `json:"MetadataInfo,omitnil,omitempty" name:"MetadataInfo"`

	// <p>是否启用服务日志；1:关闭；2:开启</p>
	HasServiceLog *int64 `json:"HasServiceLog,omitnil,omitempty" name:"HasServiceLog"`

	// <p>高级配置-是否启用索引器;<br>1-不开启；2-开启；默认为：1</p>
	IndexAck *int64 `json:"IndexAck,omitnil,omitempty" name:"IndexAck"`

	// <p>高级配置-数据来源；不超过64个字符</p>
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`

	// <p>高级配置-数据来源类型；不超过64个字符</p>
	SourceType *string `json:"SourceType,omitnil,omitempty" name:"SourceType"`

	// <p>高级配置-Splunk写入的索引；不超过64个字符</p>
	Index *string `json:"Index,omitnil,omitempty" name:"Index"`

	// <p>高级配置-通道。<br>需满足限制：如果启用索引器，该值不能为空</p>
	Channel *string `json:"Channel,omitnil,omitempty" name:"Channel"`

	// <p>预过滤处理-对写入 Splunk 原始数据进行预过滤处理</p>
	DSLFilter *string `json:"DSLFilter,omitnil,omitempty" name:"DSLFilter"`

	// <p>高级配置-跨账户投递用户角色授权信息</p><p>取值参考：<a href="https://console.cloud.tencent.com/cam/role/create?payloadType=account">新建自定义角色</a></p>
	ExternalRole *ExternalRole `json:"ExternalRole,omitnil,omitempty" name:"ExternalRole"`
}

func (r *ModifySplunkDeliverRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifySplunkDeliverRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TaskId")
	delete(f, "TopicId")
	delete(f, "Name")
	delete(f, "Enable")
	delete(f, "NetInfo")
	delete(f, "MetadataInfo")
	delete(f, "HasServiceLog")
	delete(f, "IndexAck")
	delete(f, "Source")
	delete(f, "SourceType")
	delete(f, "Index")
	delete(f, "Channel")
	delete(f, "DSLFilter")
	delete(f, "ExternalRole")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifySplunkDeliverRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifySplunkDeliverResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifySplunkDeliverResponse struct {
	*tchttp.BaseResponse
	Response *ModifySplunkDeliverResponseParams `json:"Response"`
}

func (r *ModifySplunkDeliverResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifySplunkDeliverResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyTopicRequestParams struct {
	// <p>主题ID- 通过<a href="https://cloud.tencent.com/document/product/614/56454">获取主题列表</a>获取主题Id。</p>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>主题名称<br>输入限制：</p><ul><li>不能为空字符串</li><li>不能包含字符&#39;|&#39;</li><li>不能使用以下名称[&quot;cls_service_log&quot;,&quot;loglistener_status&quot;,&quot;loglistener_alarm&quot;,&quot;loglistener_business&quot;,&quot;cls_service_metric&quot;]</li></ul>
	TopicName *string `json:"TopicName,omitnil,omitempty" name:"TopicName"`

	// <p>标签描述列表，通过指定该参数可以同时绑定标签到相应的主题。最大支持10个标签键值对，并且不能有重复的键值对。</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>主题是否开启采集，true：开启采集；false：关闭采集。<br>控制台目前不支持修改此参数。</p>
	Status *bool `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>是否开启自动分裂</p>
	AutoSplit *bool `json:"AutoSplit,omitnil,omitempty" name:"AutoSplit"`

	// <p>若开启最大分裂，该主题能够允许的最大分区数；<br>默认为50；必须为正数</p>
	MaxSplitPartitions *int64 `json:"MaxSplitPartitions,omitnil,omitempty" name:"MaxSplitPartitions"`

	// <p>生命周期，单位天，标准存储取值范围1~3600，低频存储取值范围7~3600。取值为3640时代表永久保存</p>
	Period *int64 `json:"Period,omitnil,omitempty" name:"Period"`

	// <p>存储类型：cold 低频存储，hot 标准存储</p>
	StorageType *string `json:"StorageType,omitnil,omitempty" name:"StorageType"`

	// <p>主题描述</p>
	Describes *string `json:"Describes,omitnil,omitempty" name:"Describes"`

	// <p>0：日志主题关闭日志沉降。<br>非0：日志主题开启日志沉降后标准存储的天数。HotPeriod需要大于等于7，且小于Period。<br>仅在StorageType为 hot 时生效，指标主题不支持该配置。</p>
	HotPeriod *uint64 `json:"HotPeriod,omitnil,omitempty" name:"HotPeriod"`

	// <p>免鉴权开关。 false：关闭； true：开启。<br>开启后将支持指定操作匿名访问该日志主题。详情请参见<a href="https://cloud.tencent.com/document/product/614/41035">日志主题</a>。</p>
	IsWebTracking *bool `json:"IsWebTracking,omitnil,omitempty" name:"IsWebTracking"`

	// <p>主题扩展信息</p>
	Extends *TopicExtendInfo `json:"Extends,omitnil,omitempty" name:"Extends"`

	// <p>主题分区数量。<br>默认为1；<br>取值范围及约束：</p><ul><li>当输入值&lt;=0，系统自动调整为1。</li><li>如果未传MaxSplitPartitions，需要PartitionCount&lt;=50；</li><li>如果传递了MaxSplitPartitions，需要PartitionCount&lt;=MaxSplitPartitions；</li></ul>
	PartitionCount *uint64 `json:"PartitionCount,omitnil,omitempty" name:"PartitionCount"`

	// <p>取消切换存储任务的id</p><ul><li>通过<a href="https://cloud.tencent.com/document/product/614/56454">获取日志主题列表</a>获取取消切换存储任务的id【Topics中的TopicAsyncTaskID字段】。</li></ul>
	CancelTopicAsyncTaskID *string `json:"CancelTopicAsyncTaskID,omitnil,omitempty" name:"CancelTopicAsyncTaskID"`

	// <p>加密相关参数。 支持加密地域并且开白用户可以传此参数，其他场景不能传递该参数。<br>只支持传入1：kms-cls 云产品秘钥加密</p>
	Encryption *uint64 `json:"Encryption,omitnil,omitempty" name:"Encryption"`

	// <p>用户自定义 KMS 密钥信息；为空则使用默认密钥（别名 KMS-CLS）</p><p>当参数 Encryption为 1 时生效</p>
	CustomKmsInfo *CustomKmsInfo `json:"CustomKmsInfo,omitnil,omitempty" name:"CustomKmsInfo"`

	// <p>开启记录公网来源ip和服务端接收时间</p>
	IsSourceFrom *bool `json:"IsSourceFrom,omitnil,omitempty" name:"IsSourceFrom"`

	// <p>计费模式</p><p>枚举值：</p><ul><li>0： 按使用功能计费</li><li>1： 按原始日志量计费（目前仅面向少部分客户支持）</li></ul><p>默认值：0</p>
	BillingMode *uint64 `json:"BillingMode,omitnil,omitempty" name:"BillingMode"`
}

type ModifyTopicRequest struct {
	*tchttp.BaseRequest
	
	// <p>主题ID- 通过<a href="https://cloud.tencent.com/document/product/614/56454">获取主题列表</a>获取主题Id。</p>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>主题名称<br>输入限制：</p><ul><li>不能为空字符串</li><li>不能包含字符&#39;|&#39;</li><li>不能使用以下名称[&quot;cls_service_log&quot;,&quot;loglistener_status&quot;,&quot;loglistener_alarm&quot;,&quot;loglistener_business&quot;,&quot;cls_service_metric&quot;]</li></ul>
	TopicName *string `json:"TopicName,omitnil,omitempty" name:"TopicName"`

	// <p>标签描述列表，通过指定该参数可以同时绑定标签到相应的主题。最大支持10个标签键值对，并且不能有重复的键值对。</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>主题是否开启采集，true：开启采集；false：关闭采集。<br>控制台目前不支持修改此参数。</p>
	Status *bool `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>是否开启自动分裂</p>
	AutoSplit *bool `json:"AutoSplit,omitnil,omitempty" name:"AutoSplit"`

	// <p>若开启最大分裂，该主题能够允许的最大分区数；<br>默认为50；必须为正数</p>
	MaxSplitPartitions *int64 `json:"MaxSplitPartitions,omitnil,omitempty" name:"MaxSplitPartitions"`

	// <p>生命周期，单位天，标准存储取值范围1~3600，低频存储取值范围7~3600。取值为3640时代表永久保存</p>
	Period *int64 `json:"Period,omitnil,omitempty" name:"Period"`

	// <p>存储类型：cold 低频存储，hot 标准存储</p>
	StorageType *string `json:"StorageType,omitnil,omitempty" name:"StorageType"`

	// <p>主题描述</p>
	Describes *string `json:"Describes,omitnil,omitempty" name:"Describes"`

	// <p>0：日志主题关闭日志沉降。<br>非0：日志主题开启日志沉降后标准存储的天数。HotPeriod需要大于等于7，且小于Period。<br>仅在StorageType为 hot 时生效，指标主题不支持该配置。</p>
	HotPeriod *uint64 `json:"HotPeriod,omitnil,omitempty" name:"HotPeriod"`

	// <p>免鉴权开关。 false：关闭； true：开启。<br>开启后将支持指定操作匿名访问该日志主题。详情请参见<a href="https://cloud.tencent.com/document/product/614/41035">日志主题</a>。</p>
	IsWebTracking *bool `json:"IsWebTracking,omitnil,omitempty" name:"IsWebTracking"`

	// <p>主题扩展信息</p>
	Extends *TopicExtendInfo `json:"Extends,omitnil,omitempty" name:"Extends"`

	// <p>主题分区数量。<br>默认为1；<br>取值范围及约束：</p><ul><li>当输入值&lt;=0，系统自动调整为1。</li><li>如果未传MaxSplitPartitions，需要PartitionCount&lt;=50；</li><li>如果传递了MaxSplitPartitions，需要PartitionCount&lt;=MaxSplitPartitions；</li></ul>
	PartitionCount *uint64 `json:"PartitionCount,omitnil,omitempty" name:"PartitionCount"`

	// <p>取消切换存储任务的id</p><ul><li>通过<a href="https://cloud.tencent.com/document/product/614/56454">获取日志主题列表</a>获取取消切换存储任务的id【Topics中的TopicAsyncTaskID字段】。</li></ul>
	CancelTopicAsyncTaskID *string `json:"CancelTopicAsyncTaskID,omitnil,omitempty" name:"CancelTopicAsyncTaskID"`

	// <p>加密相关参数。 支持加密地域并且开白用户可以传此参数，其他场景不能传递该参数。<br>只支持传入1：kms-cls 云产品秘钥加密</p>
	Encryption *uint64 `json:"Encryption,omitnil,omitempty" name:"Encryption"`

	// <p>用户自定义 KMS 密钥信息；为空则使用默认密钥（别名 KMS-CLS）</p><p>当参数 Encryption为 1 时生效</p>
	CustomKmsInfo *CustomKmsInfo `json:"CustomKmsInfo,omitnil,omitempty" name:"CustomKmsInfo"`

	// <p>开启记录公网来源ip和服务端接收时间</p>
	IsSourceFrom *bool `json:"IsSourceFrom,omitnil,omitempty" name:"IsSourceFrom"`

	// <p>计费模式</p><p>枚举值：</p><ul><li>0： 按使用功能计费</li><li>1： 按原始日志量计费（目前仅面向少部分客户支持）</li></ul><p>默认值：0</p>
	BillingMode *uint64 `json:"BillingMode,omitnil,omitempty" name:"BillingMode"`
}

func (r *ModifyTopicRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyTopicRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TopicId")
	delete(f, "TopicName")
	delete(f, "Tags")
	delete(f, "Status")
	delete(f, "AutoSplit")
	delete(f, "MaxSplitPartitions")
	delete(f, "Period")
	delete(f, "StorageType")
	delete(f, "Describes")
	delete(f, "HotPeriod")
	delete(f, "IsWebTracking")
	delete(f, "Extends")
	delete(f, "PartitionCount")
	delete(f, "CancelTopicAsyncTaskID")
	delete(f, "Encryption")
	delete(f, "CustomKmsInfo")
	delete(f, "IsSourceFrom")
	delete(f, "BillingMode")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyTopicRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyTopicResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyTopicResponse struct {
	*tchttp.BaseResponse
	Response *ModifyTopicResponseParams `json:"Response"`
}

func (r *ModifyTopicResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyTopicResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyWebCallbackRequestParams struct {
	// 告警渠道回调配置ID。-通过[获取告警渠道回调配置列表](https://cloud.tencent.com/document/api/614/115229)获取告警渠道回调配置ID
	WebCallbackId *string `json:"WebCallbackId,omitnil,omitempty" name:"WebCallbackId"`

	// 告警渠道回调配置名称。最大支持255个字节
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 渠道类型
	// 
	// WeCom:企业微信;DingTalk:钉钉;Lark:飞书;Http:自定义回调;
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 回调地址。
	Webhook *string `json:"Webhook,omitnil,omitempty" name:"Webhook"`

	// 请求方式。
	// 
	// 支持POST、PUT。
	// 
	// 注意：当Type为Http时，必填。
	Method *string `json:"Method,omitnil,omitempty" name:"Method"`

	// 秘钥信息。最大支持1024个字节
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`
}

type ModifyWebCallbackRequest struct {
	*tchttp.BaseRequest
	
	// 告警渠道回调配置ID。-通过[获取告警渠道回调配置列表](https://cloud.tencent.com/document/api/614/115229)获取告警渠道回调配置ID
	WebCallbackId *string `json:"WebCallbackId,omitnil,omitempty" name:"WebCallbackId"`

	// 告警渠道回调配置名称。最大支持255个字节
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 渠道类型
	// 
	// WeCom:企业微信;DingTalk:钉钉;Lark:飞书;Http:自定义回调;
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 回调地址。
	Webhook *string `json:"Webhook,omitnil,omitempty" name:"Webhook"`

	// 请求方式。
	// 
	// 支持POST、PUT。
	// 
	// 注意：当Type为Http时，必填。
	Method *string `json:"Method,omitnil,omitempty" name:"Method"`

	// 秘钥信息。最大支持1024个字节
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`
}

func (r *ModifyWebCallbackRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyWebCallbackRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "WebCallbackId")
	delete(f, "Name")
	delete(f, "Type")
	delete(f, "Webhook")
	delete(f, "Method")
	delete(f, "Key")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyWebCallbackRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyWebCallbackResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyWebCallbackResponse struct {
	*tchttp.BaseResponse
	Response *ModifyWebCallbackResponseParams `json:"Response"`
}

func (r *ModifyWebCallbackResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyWebCallbackResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type MonitorNotice struct {
	// 以数组的形式提供MonitorNoticeRule
	Notices []*MonitorNoticeRule `json:"Notices,omitnil,omitempty" name:"Notices"`
}

type MonitorNoticeRule struct {
	// <p>腾讯云可观测平台通知模板 ID</p>
	NoticeId *string `json:"NoticeId,omitnil,omitempty" name:"NoticeId"`

	// <p>腾讯云可观测平台内容模板ID，为空时使用默认内容模板</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ContentTmplId *string `json:"ContentTmplId,omitnil,omitempty" name:"ContentTmplId"`

	// <p>告警级别,0:警告(Warn); 1:提醒(Info); 2:紧急 (Critical)</p>
	AlarmLevels []*uint64 `json:"AlarmLevels,omitnil,omitempty" name:"AlarmLevels"`
}

type MonitorTime struct {
	// <p>执行周期， 可选值：<code>Period</code>、<code>Fixed</code>、<code>Cron</code>。</p><ul><li>Period：固定频率</li><li>Fixed：固定时间</li><li>Cron：Cron表达式</li></ul>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>执行的周期，或者定制执行的时间节点。单位为分钟，取值范围为1~1440。<br>当type为<code>Period</code>,<code>Fixed</code>时，time字段生效。</p>
	Time *int64 `json:"Time,omitnil,omitempty" name:"Time"`

	// <p>执行的周期cron表达式。示例：<code>0/1 * * * *</code> 从左到右每个field的含义 Minutes field(分钟), Hours field(小时),Day of month field(日期),Month field(月份),Day of week field(星期)， 不支持秒级别。当type为<code>Cron</code>时，CronExpression字段生效。</p>
	CronExpression *string `json:"CronExpression,omitnil,omitempty" name:"CronExpression"`
}

type MultiCondition struct {
	// 触发条件。
	Condition *string `json:"Condition,omitnil,omitempty" name:"Condition"`

	// 告警级别。0:警告(Warn); 1:提醒(Info); 2:紧急 (Critical)。
	// 
	// - 不填则默认为0。
	AlarmLevel *uint64 `json:"AlarmLevel,omitnil,omitempty" name:"AlarmLevel"`
}

type MultiTopicSearchInformation struct {
	// 要检索分析的日志主题ID
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 透传上次接口返回的Context值，可获取后续更多日志，总计最多可获取1万条原始日志，过期时间1小时
	Context *string `json:"Context,omitnil,omitempty" name:"Context"`
}

type NetInfo struct {
	// 网络地址
	Host *string `json:"Host,omitnil,omitempty" name:"Host"`

	// 端口
	Port *uint64 `json:"Port,omitnil,omitempty" name:"Port"`

	// 认证token
	Token *string `json:"Token,omitnil,omitempty" name:"Token"`

	// 网络类型;1：内网；2:外网
	NetType *uint64 `json:"NetType,omitnil,omitempty" name:"NetType"`

	// 所属网络；如果网络类型为内网，该字段必填
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// 网络服务类型；如果网络类型为内网，该字段必填
	// - 0:云上cvm
	// - 3:云上专线网关
	// - 11:云联网
	// - 1025:云上clb
	VirtualGatewayType *uint64 `json:"VirtualGatewayType,omitnil,omitempty" name:"VirtualGatewayType"`

	// 认证机制，是否使用SSL，默认不使用
	IsSSL *bool `json:"IsSSL,omitnil,omitempty" name:"IsSSL"`
}

type NetworkApplicationDetail struct {
	// 网络应用Id
	NetworkAppId *string `json:"NetworkAppId,omitnil,omitempty" name:"NetworkAppId"`

	// 网络应用名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 地域code
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// 日志主题id
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 日志集id
	LogsetId *string `json:"LogsetId,omitnil,omitempty" name:"LogsetId"`

	// 应用token
	Token *string `json:"Token,omitnil,omitempty" name:"Token"`

	// 主账号id
	Uin *uint64 `json:"Uin,omitnil,omitempty" name:"Uin"`

	// 子账号id
	SubUin *uint64 `json:"SubUin,omitnil,omitempty" name:"SubUin"`

	// 创建时间，秒级时间戳
	CreateTime *uint64 `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 更新时间，秒级时间戳
	UpdateTime *uint64 `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`
}

type NetworkApplicationInfo struct {
	// 网络应用Id
	NetworkAppId *string `json:"NetworkAppId,omitnil,omitempty" name:"NetworkAppId"`

	// 网络应用名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 地域code
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// 日志主题id
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 日志集id
	LogsetId *string `json:"LogsetId,omitnil,omitempty" name:"LogsetId"`

	// 主账号id
	Uin *uint64 `json:"Uin,omitnil,omitempty" name:"Uin"`

	// 子账号id
	SubUin *uint64 `json:"SubUin,omitnil,omitempty" name:"SubUin"`

	// 创建时间，秒级时间戳
	CreateTime *uint64 `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 更新时间，秒级时间戳
	UpdateTime *uint64 `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`
}

type NetworkInfo struct {
	// <p>网络类型。 0：公网，1：内网</p>
	NetworkType *uint64 `json:"NetworkType,omitnil,omitempty" name:"NetworkType"`

	// <p>私有网络id</p>
	VpcID *string `json:"VpcID,omitnil,omitempty" name:"VpcID"`

	// <p>私有网络所属用户app id</p>
	AppID *uint64 `json:"AppID,omitnil,omitempty" name:"AppID"`

	// <p>网络服务类型。0：CVM，3：专线网关，11：云联网，1025：CLB</p>
	VirtualGatewayType *uint64 `json:"VirtualGatewayType,omitnil,omitempty" name:"VirtualGatewayType"`

	// <p>专线网关id或者云联网id</p>
	VpcGatewayIndex *string `json:"VpcGatewayIndex,omitnil,omitempty" name:"VpcGatewayIndex"`

	// <p>私有域名映射地址</p>
	PrivateDomainNames []*PrivateDomainNames `json:"PrivateDomainNames,omitnil,omitempty" name:"PrivateDomainNames"`
}

type NoticeContent struct {
	// 渠道类型
	// 
	// Email:邮件;Sms:短信;WeChat:微信;Phone:电话;WeCom:企业微信;DingTalk:钉钉;Lark:飞书;Http:自定义回调;
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 告警触发通知内容模板。
	TriggerContent *NoticeContentInfo `json:"TriggerContent,omitnil,omitempty" name:"TriggerContent"`

	// 告警恢复通知内容模板。
	RecoveryContent *NoticeContentInfo `json:"RecoveryContent,omitnil,omitempty" name:"RecoveryContent"`
}

type NoticeContentInfo struct {
	// 通知内容模板标题信息。
	// 部分通知渠道类型不支持“标题”，请参照[腾讯云控制台页面](https://console.cloud.tencent.com/cls/alarm/notice-template)。
	Title *string `json:"Title,omitnil,omitempty" name:"Title"`

	// 通知内容模板正文信息。
	Content *string `json:"Content,omitnil,omitempty" name:"Content"`

	// 请求头（Request Headers）：在HTTP请求中，请求头包含了客户端向服务器发送的附加信息，如用户代理、授权凭证、期望的响应格式等。
	// 仅“自定义回调”支持该配置。
	Headers []*string `json:"Headers,omitnil,omitempty" name:"Headers"`
}

type NoticeContentTemplate struct {
	// 通知内容模板ID。
	NoticeContentId *string `json:"NoticeContentId,omitnil,omitempty" name:"NoticeContentId"`

	// 通知内容模板名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 语言类型。
	// 
	// 0： 中文
	// 1： 英文
	Type *uint64 `json:"Type,omitnil,omitempty" name:"Type"`

	// 通知内容模板信息。
	NoticeContents []*NoticeContent `json:"NoticeContents,omitnil,omitempty" name:"NoticeContents"`

	// 通知内容模板标记。
	// 
	// 0： 用户自定义
	// 1： 系统内置
	Flag *uint64 `json:"Flag,omitnil,omitempty" name:"Flag"`

	// 创建者主账号。
	Uin *uint64 `json:"Uin,omitnil,omitempty" name:"Uin"`

	// 创建/修改者子账号。
	SubUin *uint64 `json:"SubUin,omitnil,omitempty" name:"SubUin"`

	// 创建时间 秒级(s)时间戳。
	CreateTime *int64 `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 更新时间 秒级(s)时间戳。
	UpdateTime *int64 `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`
}

type NoticeReceiver struct {
	// 接受者类型。可选值：
	// -  Uin - 用户ID
	// - Group - 用户组ID
	// 暂不支持其余接收者类型。
	ReceiverType *string `json:"ReceiverType,omitnil,omitempty" name:"ReceiverType"`

	// 接收者。
	// 当ReceiverType为Uin时，ReceiverIds的值为用户uid。[子用户信息查询](https://cloud.tencent.com/document/api/598/53486)
	// 当ReceiverType为Group时，ReceiverIds的值为用户组id。[CAM用户组](https://cloud.tencent.com/document/product/598/34589)
	ReceiverIds []*int64 `json:"ReceiverIds,omitnil,omitempty" name:"ReceiverIds"`

	// 通知接收渠道。
	// - Email - 邮件
	// - Sms - 短信
	// - WeChat - 微信
	// - Phone - 电话
	ReceiverChannels []*string `json:"ReceiverChannels,omitnil,omitempty" name:"ReceiverChannels"`

	// 通知内容模板ID，使用Default-zh引用默认模板（中文），使用Default-en引用DefaultTemplate(English)。-通过[获取通知内容模板](https://cloud.tencent.com/document/product/614/111714)获取通知内容模板ID
	NoticeContentId *string `json:"NoticeContentId,omitnil,omitempty" name:"NoticeContentId"`

	// 允许接收信息的开始时间。格式：`15:04:05`。必填
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 允许接收信息的结束时间。格式：`15:04:05`。必填
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 位序。
	// 
	// - 入参时无效。
	// - 出参时有效。
	Index *int64 `json:"Index,omitnil,omitempty" name:"Index"`
}

type NoticeRule struct {
	// 匹配规则 JSON串。
	// **rule规则树格式为嵌套结构体JSON字符串**
	// `{"Value":"AND","Type":"Operation","Children":[{"Value":"OR","Type":"Operation","Children":[{"Type":"Condition","Value":"Level","Children":[{"Value":"In","Type":"Compare"},{"Value":"[1,0]","Type":"Value"}]},{"Type":"Condition","Value":"Level","Children":[{"Value":"NotIn","Type":"Compare"},{"Value":"[2]","Type":"Value"}]}]}]}`
	// 
	// **rule规则树限制规则如下**：
	// - 顶层rule中Type可取值：`Condition`，`Operation`
	// - Type为`Operation`的子节点支持的Type可取值：`Condition`，`Operation`
	// - Type为`Condition`的子节点支持的Type可取值：`String`，`Compare`，`Array`，`TimeRange`，`Value`，`Key`
	// - 其他Type无子节点
	// - 当rule Type为`Operation`时，value可取值：`AND`，`OR`
	// - 当rule Type为`Condition`时，value不可为空，子节点个数不能小于2
	//     - 当子节点Type为  `Compare` 时，value可取值：`>`，`<`，`>=`，`<=`，`=`，`!=`，`Between`，`NotBetween`，`=~`，`!=~`，`In`，`NotIn`
	//     - value为`Between`，`NotBetween`时，下一个子节点value必须是长度为2的数组
	//     - value为`=~`，`!=~`时，下一个子节点value必须是一个正则表达式
	//     - value为`In`，`NotIn`时， 下一个子节点value必须是一个数组
	// 
	// **业务参数含义**：
	// - Type：Condition 表示是规则条件，Value：Level 表示告警等级
	//     - 子节点Type支持`Compare`，Value支持`In`，`NotIn`
	//     - 下一个子节点value支持的值：0（警告），1（提醒），2 （紧急）
	// 以下示例表示：告警等级属于提醒
	// `{\"Value\":\"AND\",\"Type\":\"Operation\",\"Children\":[{\"Type\":\"Condition\",\"Value\":\"Level\",\"Children\":[{\"Value\":\"In\",\"Type\":\"Compare\"},{\"Value\":\"[1]\",\"Type\":\"Value\"}]}]}`
	// 
	// - Type：Condition 表示是规则条件，Value：NotifyType 表示通知类型
	//     - 子节点Type支持`Compare`，Value支持`In`，`NotIn`
	//     - 下一个子节点value支持的值：1（告警通知），2 （恢复通知）
	// 以下示例表示：通知类型属于告警通知或通知类型不属于恢复通知
	// `{\"Value\":\"AND\",\"Type\":\"Operation\",\"Children\":[{\"Value\":\"OR\",\"Type\":\"Operation\",\"Children\":[{\"Type\":\"Condition\",\"Value\":\"NotifyType\",\"Children\":[{\"Value\":\"In\",\"Type\":\"Compare\"},{\"Value\":\"[1]\",\"Type\":\"Value\"}]},{\"Type\":\"Condition\",\"Value\":\"NotifyType\",\"Children\":[{\"Value\":\"NotIn\",\"Type\":\"Compare\"},{\"Value\":\"[2]\",\"Type\":\"Value\"}]}]}]}`
	// 
	// - Type：Condition 表示是规则条件，Value：AlarmID 表示告警策略
	//     - 子节点Type支持`Compare`，Value支持`In`，`NotIn`
	//     - 下一个子节点value支持的值：告警策略id数组
	// 以下示例表示：告警策略属于alarm-53af048c-254b-4c73-bb48-xxx,alarm-6dfa8bc5-08da-4d64-b6cb-xxx或告警策略不属于alarm-1036314c-1e49-4cee-a8fb-xxx
	// `"{\"Value\":\"AND\",\"Type\":\"Operation\",\"Children\":[{\"Value\":\"OR\",\"Type\":\"Operation\",\"Children\":[{\"Type\":\"Condition\",\"Value\":\"AlarmID\",\"Children\":[{\"Value\":\"In\",\"Type\":\"Compare\"},{\"Value\":\"[\\\"alarm-53af048c-254b-4c73-bb48-xxx\\\",\\\"alarm-6dfa8bc5-08da-4d64-b6cb-xxx\\\"]\",\"Type\":\"Value\"}]},{\"Type\":\"Condition\",\"Value\":\"AlarmID\",\"Children\":[{\"Value\":\"NotIn\",\"Type\":\"Compare\"},{\"Value\":\"[\\\"alarm-1036314c-1e49-4cee-a8fb-xxx\\\"]\",\"Type\":\"Value\"}]}]}]}"`
	// 
	// - Type：Condition 表示是规则条件，Value：AlarmName 表示告警策略名称
	//     - 子节点Type支持`Compare`，Value支持`=~`，`!=~`
	//     - 下一个子节点value支持的值：必须是正则表达式
	// 以下示例表示：告警策略名称正则匹配^test$或告警策略名称正则不匹配^hahaha$
	// `{\"Value\":\"AND\",\"Type\":\"Operation\",\"Children\":[{\"Value\":\"OR\",\"Type\":\"Operation\",\"Children\":[{\"Type\":\"Condition\",\"Value\":\"AlarmName\",\"Children\":[{\"Value\":\"=~\",\"Type\":\"Compare\"},{\"Value\":\"^test$\",\"Type\":\"Value\"}]},{\"Type\":\"Condition\",\"Value\":\"AlarmName\",\"Children\":[{\"Value\":\"!=~\",\"Type\":\"Compare\"},{\"Value\":\"^hahaha$\",\"Type\":\"Value\"}]}]}]}`
	// 
	// - Type：Condition 表示是规则条件，Value：Label 表示告警分类字段
	//     - 子节点Type支持`Compare`，Value支持`In`，`NotIn`，`=~`，`!=~`
	//     - 下一个子节点value支持的值：`In`，`NotIn` 时value是数组，`=~`，`!=~`时value是正则表达式
	// 以下示例表示：告警分类字段key1属于v1或告警分类字段key2不属于v2或告警分类字段key3正则匹配^test$或告警分类字段key4正则不匹配^hahaha$
	// `{\"Value\":\"AND\",\"Type\":\"Operation\",\"Children\":[{\"Value\":\"OR\",\"Type\":\"Operation\",\"Children\":[{\"Type\":\"Condition\",\"Value\":\"Label\",\"Children\":[{\"Value\":\"key1\",\"Type\":\"Key\"},{\"Value\":\"In\",\"Type\":\"Compare\"},{\"Value\":\"[\\\"v1\\\"]\",\"Type\":\"Value\"}]},{\"Type\":\"Condition\",\"Value\":\"Label\",\"Children\":[{\"Value\":\"key2\",\"Type\":\"Key\"},{\"Value\":\"NotIn\",\"Type\":\"Compare\"},{\"Value\":\"[\\\"v2\\\"]\",\"Type\":\"Value\"}]},{\"Type\":\"Condition\",\"Value\":\"Label\",\"Children\":[{\"Value\":\"key3\",\"Type\":\"Key\"},{\"Value\":\"=~\",\"Type\":\"Compare\"},{\"Value\":\"^test$\",\"Type\":\"Value\"}]},{\"Type\":\"Condition\",\"Value\":\"Label\",\"Children\":[{\"Value\":\"key4\",\"Type\":\"Key\"},{\"Value\":\"!=~\",\"Type\":\"Compare\"},{\"Value\":\"^hahaha$\",\"Type\":\"Value\"}]}]}]}`
	// 
	// - Type：Condition 表示是规则条件，Value：NotifyTime 表示通知时间
	//     - 子节点Type支持`Compare`，Value支持`Between `，`NotBetween `
	//     - 下一个子节点value支持的值：长度为2，格式为`14:20:36`的字符串数组
	// 以下示例表示：通知时间在指定范围内14:18:36至14:33:36或通知时间不在指定范围内14:20:36至14:30:36
	// `{\"Value\":\"AND\",\"Type\":\"Operation\",\"Children\":[{\"Value\":\"OR\",\"Type\":\"Operation\",\"Children\":[{\"Type\":\"Condition\",\"Value\":\"NotifyTime\",\"Children\":[{\"Value\":\"Between\",\"Type\":\"Compare\"},{\"Value\":\"[\\\"14:18:36\\\",\\\"14:33:36\\\"]\",\"Type\":\"Value\"}]},{\"Type\":\"Condition\",\"Value\":\"NotifyTime\",\"Children\":[{\"Value\":\"NotBetween\",\"Type\":\"Compare\"},{\"Value\":\"[\\\"14:20:36\\\",\\\"14:30:36\\\"]\",\"Type\":\"Value\"}]}]}]}`
	// 
	// - Type：Condition 表示是规则条件，Value：Duration 表示告警持续时间
	//     - 子节点Type支持`Compare`，Value支持`>`，`<`，`>=`，`<=`
	//     - 下一个子节点value支持的值：整型值单位分钟
	// 以下示例表示：告警持续时间大于1分钟或告警持续时间大于等于2分钟或告警持续时间小于3分钟或告警持续时间小于等于4分钟
	// `{\"Value\":\"AND\",\"Type\":\"Operation\",\"Children\":[{\"Value\":\"OR\",\"Type\":\"Operation\",\"Children\":[{\"Type\":\"Condition\",\"Value\":\"Duration\",\"Children\":[{\"Value\":\">\",\"Type\":\"Compare\"},{\"Value\":1,\"Type\":\"Value\"}]},{\"Type\":\"Condition\",\"Value\":\"Duration\",\"Children\":[{\"Value\":\">=\",\"Type\":\"Compare\"},{\"Value\":2,\"Type\":\"Value\"}]},{\"Type\":\"Condition\",\"Value\":\"Duration\",\"Children\":[{\"Value\":\"<\",\"Type\":\"Compare\"},{\"Value\":3,\"Type\":\"Value\"}]},{\"Type\":\"Condition\",\"Value\":\"Duration\",\"Children\":[{\"Value\":\"<=\",\"Type\":\"Compare\"},{\"Value\":4,\"Type\":\"Value\"}]}]}]}`
	Rule *string `json:"Rule,omitnil,omitempty" name:"Rule"`

	// 告警通知接收者信息。
	NoticeReceivers []*NoticeReceiver `json:"NoticeReceivers,omitnil,omitempty" name:"NoticeReceivers"`

	// 告警通知模板回调信息，包括企业微信、钉钉、飞书。
	WebCallbacks []*WebCallback `json:"WebCallbacks,omitnil,omitempty" name:"WebCallbacks"`

	// 告警升级开关。`true`：开启告警升级、`false`：关闭告警升级，默认：false
	Escalate *bool `json:"Escalate,omitnil,omitempty" name:"Escalate"`

	// 告警升级条件。`1`：无人认领且未恢复、`2`：未恢复，默认为1
	// - 无人认领且未恢复：告警没有恢复并且没有人认领则升级
	// - 未恢复：当前告警持续未恢复则升级
	Type *uint64 `json:"Type,omitnil,omitempty" name:"Type"`

	// 告警升级间隔。单位：分钟，范围`[1，14400]`
	Interval *uint64 `json:"Interval,omitnil,omitempty" name:"Interval"`

	// 告警升级后下一个环节的通知渠道配置
	EscalateNotice *EscalateNoticeInfo `json:"EscalateNotice,omitnil,omitempty" name:"EscalateNotice"`
}

// Predefined struct for user
type OpenClawServiceRequestParams struct {
	// <p>标签类型</p><p>枚举值：</p><ul><li>OpenClaw： OpenClaw类型</li><li>ClawPro： ClawPro类型</li></ul>
	Tag *string `json:"Tag,omitnil,omitempty" name:"Tag"`

	// <p>是否创建 trace 主题，默认为 false</p><p>枚举值：</p><ul><li>true： 创建trace 主题</li><li>false： 不创建trace 主题</li></ul>
	EnableTrace *bool `json:"EnableTrace,omitnil,omitempty" name:"EnableTrace"`
}

type OpenClawServiceRequest struct {
	*tchttp.BaseRequest
	
	// <p>标签类型</p><p>枚举值：</p><ul><li>OpenClaw： OpenClaw类型</li><li>ClawPro： ClawPro类型</li></ul>
	Tag *string `json:"Tag,omitnil,omitempty" name:"Tag"`

	// <p>是否创建 trace 主题，默认为 false</p><p>枚举值：</p><ul><li>true： 创建trace 主题</li><li>false： 不创建trace 主题</li></ul>
	EnableTrace *bool `json:"EnableTrace,omitnil,omitempty" name:"EnableTrace"`
}

func (r *OpenClawServiceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *OpenClawServiceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Tag")
	delete(f, "EnableTrace")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "OpenClawServiceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type OpenClawServiceResponseParams struct {
	// <p>日志集id</p><p><a href="https://cloud.tencent.com/document/product/614/41034">日志集文档</a></p>
	LogsetId *string `json:"LogsetId,omitnil,omitempty" name:"LogsetId"`

	// <p>日志集名称</p>
	LogsetName *string `json:"LogsetName,omitnil,omitempty" name:"LogsetName"`

	// <p>日志主题id</p><p><a href="https://cloud.tencent.com/document/product/614/41035">日志主题文档</a></p>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>日志主题名称</p>
	TopicName *string `json:"TopicName,omitnil,omitempty" name:"TopicName"`

	// <p>指标主题id</p><p><a href="https://cloud.tencent.com/document/product/614/90328">指标主题文档</a></p>
	MetricTopicId *string `json:"MetricTopicId,omitnil,omitempty" name:"MetricTopicId"`

	// <p>指标主题名称</p>
	MetricTopicName *string `json:"MetricTopicName,omitnil,omitempty" name:"MetricTopicName"`

	// <p>机器组id</p><p><a href="https://cloud.tencent.com/document/product/614/17412">机器组文档</a></p>
	MachineGroupId *string `json:"MachineGroupId,omitnil,omitempty" name:"MachineGroupId"`

	// <p>机器组名称</p>
	MachineGroupName *string `json:"MachineGroupName,omitnil,omitempty" name:"MachineGroupName"`

	// <p>采集配置id。应用日志</p><p><a href="https://cloud.tencent.com/document/product/614/33494">采集概述文档</a> - <a href="https://cloud.tencent.com/document/product/614/57497">LogListener 采集配置导入</a></p>
	AppLogConfigId *string `json:"AppLogConfigId,omitnil,omitempty" name:"AppLogConfigId"`

	// <p>采集配置名称。应用日志</p>
	AppLogConfigName *string `json:"AppLogConfigName,omitnil,omitempty" name:"AppLogConfigName"`

	// <p>采集配置id。会话日志</p><p><a href="https://cloud.tencent.com/document/product/614/33494">采集概述文档</a> - <a href="https://cloud.tencent.com/document/product/614/57497">LogListener 采集配置导入</a></p>
	SessionLogConfigId *string `json:"SessionLogConfigId,omitnil,omitempty" name:"SessionLogConfigId"`

	// <p>采集配置名称。会话日志</p>
	SessionLogConfigName *string `json:"SessionLogConfigName,omitnil,omitempty" name:"SessionLogConfigName"`

	// <p>trace 主题 ID</p>
	TraceTopicId *string `json:"TraceTopicId,omitnil,omitempty" name:"TraceTopicId"`

	// <p>trace 主题名称</p>
	TraceTopicName *string `json:"TraceTopicName,omitnil,omitempty" name:"TraceTopicName"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type OpenClawServiceResponse struct {
	*tchttp.BaseResponse
	Response *OpenClawServiceResponseParams `json:"Response"`
}

func (r *OpenClawServiceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *OpenClawServiceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type OpenClsServiceRequestParams struct {

}

type OpenClsServiceRequest struct {
	*tchttp.BaseRequest
	
}

func (r *OpenClsServiceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *OpenClsServiceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "OpenClsServiceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type OpenClsServiceResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type OpenClsServiceResponse struct {
	*tchttp.BaseResponse
	Response *OpenClsServiceResponseParams `json:"Response"`
}

func (r *OpenClsServiceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *OpenClsServiceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type OpenKafkaConsumerRequestParams struct {
	// <p>日志主题Id。</p><ul><li>通过 <a href="https://cloud.tencent.com/document/product/614/56454">获取日志主题列表</a> 获取日志主题Id。</li><li>通过 <a href="https://cloud.tencent.com/document/product/614/56456">创建日志主题</a> 获取日志主题Id。</li></ul>
	FromTopicId *string `json:"FromTopicId,omitnil,omitempty" name:"FromTopicId"`

	// <p>压缩方式[0:NONE；2:SNAPPY；3:LZ4]，默认：0</p>
	Compression *int64 `json:"Compression,omitnil,omitempty" name:"Compression"`

	// <p>kafka协议消费数据格式</p>
	ConsumerContent *KafkaConsumerContent `json:"ConsumerContent,omitnil,omitempty" name:"ConsumerContent"`

	// <p>是否开启投递服务日志。1：关闭，2：开启。 默认值：2</p>
	HasServicesLog *uint64 `json:"HasServicesLog,omitnil,omitempty" name:"HasServicesLog"`

	// <p>外网消费开关，默认开启</p>
	EnableInternetConsume *bool `json:"EnableInternetConsume,omitnil,omitempty" name:"EnableInternetConsume"`

	// <p>内网消费开关，默认开启</p>
	EnableIntranetConsume *bool `json:"EnableIntranetConsume,omitnil,omitempty" name:"EnableIntranetConsume"`

	// <p>消费范围类型，0:最新；1:历史+最新；默认值:0</p>
	ScopeType *uint64 `json:"ScopeType,omitnil,omitempty" name:"ScopeType"`
}

type OpenKafkaConsumerRequest struct {
	*tchttp.BaseRequest
	
	// <p>日志主题Id。</p><ul><li>通过 <a href="https://cloud.tencent.com/document/product/614/56454">获取日志主题列表</a> 获取日志主题Id。</li><li>通过 <a href="https://cloud.tencent.com/document/product/614/56456">创建日志主题</a> 获取日志主题Id。</li></ul>
	FromTopicId *string `json:"FromTopicId,omitnil,omitempty" name:"FromTopicId"`

	// <p>压缩方式[0:NONE；2:SNAPPY；3:LZ4]，默认：0</p>
	Compression *int64 `json:"Compression,omitnil,omitempty" name:"Compression"`

	// <p>kafka协议消费数据格式</p>
	ConsumerContent *KafkaConsumerContent `json:"ConsumerContent,omitnil,omitempty" name:"ConsumerContent"`

	// <p>是否开启投递服务日志。1：关闭，2：开启。 默认值：2</p>
	HasServicesLog *uint64 `json:"HasServicesLog,omitnil,omitempty" name:"HasServicesLog"`

	// <p>外网消费开关，默认开启</p>
	EnableInternetConsume *bool `json:"EnableInternetConsume,omitnil,omitempty" name:"EnableInternetConsume"`

	// <p>内网消费开关，默认开启</p>
	EnableIntranetConsume *bool `json:"EnableIntranetConsume,omitnil,omitempty" name:"EnableIntranetConsume"`

	// <p>消费范围类型，0:最新；1:历史+最新；默认值:0</p>
	ScopeType *uint64 `json:"ScopeType,omitnil,omitempty" name:"ScopeType"`
}

func (r *OpenKafkaConsumerRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *OpenKafkaConsumerRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "FromTopicId")
	delete(f, "Compression")
	delete(f, "ConsumerContent")
	delete(f, "HasServicesLog")
	delete(f, "EnableInternetConsume")
	delete(f, "EnableIntranetConsume")
	delete(f, "ScopeType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "OpenKafkaConsumerRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type OpenKafkaConsumerResponseParams struct {
	// <p>KafkaConsumer 消费时使用的Topic参数</p>
	TopicID *string `json:"TopicID,omitnil,omitempty" name:"TopicID"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type OpenKafkaConsumerResponse struct {
	*tchttp.BaseResponse
	Response *OpenKafkaConsumerResponseParams `json:"Response"`
}

func (r *OpenKafkaConsumerResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *OpenKafkaConsumerResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ParquetInfo struct {
	// ParquetKeyInfo数组
	ParquetKeyInfo []*ParquetKeyInfo `json:"ParquetKeyInfo,omitnil,omitempty" name:"ParquetKeyInfo"`
}

type ParquetKeyInfo struct {
	// 键值名称
	KeyName *string `json:"KeyName,omitnil,omitempty" name:"KeyName"`

	// 数据类型，目前支持6种类型：string、boolean、int32、int64、float、double
	KeyType *string `json:"KeyType,omitnil,omitempty" name:"KeyType"`

	// 解析失败赋值信息
	KeyNonExistingField *string `json:"KeyNonExistingField,omitnil,omitempty" name:"KeyNonExistingField"`
}

type PartitionInfo struct {
	// 分区ID
	PartitionId *int64 `json:"PartitionId,omitnil,omitempty" name:"PartitionId"`

	// 分区的状态（readwrite或者是readonly）
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// 分区哈希键起始key
	InclusiveBeginKey *string `json:"InclusiveBeginKey,omitnil,omitempty" name:"InclusiveBeginKey"`

	// 分区哈希键结束key
	ExclusiveEndKey *string `json:"ExclusiveEndKey,omitnil,omitempty" name:"ExclusiveEndKey"`

	// 分区创建时间
	// 时间格式：yyyy-MM-dd HH:mm:ss
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 只读分区数据停止写入时间
	// 时间格式：yyyy-MM-dd HH:mm:ss
	// 注意：此字段可能返回 null，表示取不到有效值。
	LastWriteTime *string `json:"LastWriteTime,omitnil,omitempty" name:"LastWriteTime"`
}

type PartitionOffsetInfo struct {
	// 分区id
	// 注意：此字段可能返回 null，表示取不到有效值。
	PartitionId *uint64 `json:"PartitionId,omitnil,omitempty" name:"PartitionId"`

	// offset点位
	// 注意：此字段可能返回 null，表示取不到有效值。
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`
}

// Predefined struct for user
type PreviewKafkaRechargeRequestParams struct {
	// <p>预览类型，1：源数据预览；2：导出结果预览。</p>
	PreviewType *uint64 `json:"PreviewType,omitnil,omitempty" name:"PreviewType"`

	// <p>导入Kafka类型，0：腾讯云CKafka；1：用户自建Kafka。</p>
	KafkaType *uint64 `json:"KafkaType,omitnil,omitempty" name:"KafkaType"`

	// <p>用户需要导入的Kafka相关topic列表，多个topic之间使用半角逗号隔开。<br>最多支持100个。</p>
	UserKafkaTopics *string `json:"UserKafkaTopics,omitnil,omitempty" name:"UserKafkaTopics"`

	// <p>导入数据位置，-2：最早；-1：最晚。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>腾讯云CKafka实例ID，当KafkaType为0时参数KafkaInstance有效且必填。</p><ul><li>通过 <a href="https://cloud.tencent.com/document/product/597/40835">获取实例列表信息</a> 获取实例id。</li></ul>
	KafkaInstance *string `json:"KafkaInstance,omitnil,omitempty" name:"KafkaInstance"`

	// <p>服务地址。<br>KafkaType为1时ServerAddr必填。</p>
	ServerAddr *string `json:"ServerAddr,omitnil,omitempty" name:"ServerAddr"`

	// <p>ServerAddr是否为加密连接。<br>KafkaType为1时有效。</p>
	IsEncryptionAddr *bool `json:"IsEncryptionAddr,omitnil,omitempty" name:"IsEncryptionAddr"`

	// <p>加密访问协议。<br>KafkaType为1并且IsEncryptionAddr为true时Protocol必填。</p>
	Protocol *KafkaProtocolInfo `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// <p>用户Kafka消费组。</p><ul><li>消费组是 Kafka 提供的可扩展且具有容错性的消费者机制，一个消费组中存在多个消费者，组内的所有消费者共同消费订阅 Topic 中的消息。一个消费者可同时消费多个 Partition，但一个 Partition 只能被消费组内的一个消费者消费。</li></ul>
	ConsumerGroupName *string `json:"ConsumerGroupName,omitnil,omitempty" name:"ConsumerGroupName"`

	// <p>日志导入规则</p>
	LogRechargeRule *LogRechargeRuleInfo `json:"LogRechargeRule,omitnil,omitempty" name:"LogRechargeRule"`

	// <p>网络连接参数</p>
	NetworkInfo *NetworkInfo `json:"NetworkInfo,omitnil,omitempty" name:"NetworkInfo"`

	// <p>用户kafka拓展信息</p>
	UserKafkaMeta *UserKafkaMeta `json:"UserKafkaMeta,omitnil,omitempty" name:"UserKafkaMeta"`
}

type PreviewKafkaRechargeRequest struct {
	*tchttp.BaseRequest
	
	// <p>预览类型，1：源数据预览；2：导出结果预览。</p>
	PreviewType *uint64 `json:"PreviewType,omitnil,omitempty" name:"PreviewType"`

	// <p>导入Kafka类型，0：腾讯云CKafka；1：用户自建Kafka。</p>
	KafkaType *uint64 `json:"KafkaType,omitnil,omitempty" name:"KafkaType"`

	// <p>用户需要导入的Kafka相关topic列表，多个topic之间使用半角逗号隔开。<br>最多支持100个。</p>
	UserKafkaTopics *string `json:"UserKafkaTopics,omitnil,omitempty" name:"UserKafkaTopics"`

	// <p>导入数据位置，-2：最早；-1：最晚。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>腾讯云CKafka实例ID，当KafkaType为0时参数KafkaInstance有效且必填。</p><ul><li>通过 <a href="https://cloud.tencent.com/document/product/597/40835">获取实例列表信息</a> 获取实例id。</li></ul>
	KafkaInstance *string `json:"KafkaInstance,omitnil,omitempty" name:"KafkaInstance"`

	// <p>服务地址。<br>KafkaType为1时ServerAddr必填。</p>
	ServerAddr *string `json:"ServerAddr,omitnil,omitempty" name:"ServerAddr"`

	// <p>ServerAddr是否为加密连接。<br>KafkaType为1时有效。</p>
	IsEncryptionAddr *bool `json:"IsEncryptionAddr,omitnil,omitempty" name:"IsEncryptionAddr"`

	// <p>加密访问协议。<br>KafkaType为1并且IsEncryptionAddr为true时Protocol必填。</p>
	Protocol *KafkaProtocolInfo `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// <p>用户Kafka消费组。</p><ul><li>消费组是 Kafka 提供的可扩展且具有容错性的消费者机制，一个消费组中存在多个消费者，组内的所有消费者共同消费订阅 Topic 中的消息。一个消费者可同时消费多个 Partition，但一个 Partition 只能被消费组内的一个消费者消费。</li></ul>
	ConsumerGroupName *string `json:"ConsumerGroupName,omitnil,omitempty" name:"ConsumerGroupName"`

	// <p>日志导入规则</p>
	LogRechargeRule *LogRechargeRuleInfo `json:"LogRechargeRule,omitnil,omitempty" name:"LogRechargeRule"`

	// <p>网络连接参数</p>
	NetworkInfo *NetworkInfo `json:"NetworkInfo,omitnil,omitempty" name:"NetworkInfo"`

	// <p>用户kafka拓展信息</p>
	UserKafkaMeta *UserKafkaMeta `json:"UserKafkaMeta,omitnil,omitempty" name:"UserKafkaMeta"`
}

func (r *PreviewKafkaRechargeRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *PreviewKafkaRechargeRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "PreviewType")
	delete(f, "KafkaType")
	delete(f, "UserKafkaTopics")
	delete(f, "Offset")
	delete(f, "KafkaInstance")
	delete(f, "ServerAddr")
	delete(f, "IsEncryptionAddr")
	delete(f, "Protocol")
	delete(f, "ConsumerGroupName")
	delete(f, "LogRechargeRule")
	delete(f, "NetworkInfo")
	delete(f, "UserKafkaMeta")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "PreviewKafkaRechargeRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type PreviewKafkaRechargeResponseParams struct {
	// <p>日志样例，PreviewType为2时返回</p>
	LogSample *string `json:"LogSample,omitnil,omitempty" name:"LogSample"`

	// <p>日志预览结果</p>
	LogData *string `json:"LogData,omitnil,omitempty" name:"LogData"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type PreviewKafkaRechargeResponse struct {
	*tchttp.BaseResponse
	Response *PreviewKafkaRechargeResponseParams `json:"Response"`
}

func (r *PreviewKafkaRechargeResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *PreviewKafkaRechargeResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type PreviewLogStatistic struct {
	// 日志内容
	LogContent *string `json:"LogContent,omitnil,omitempty" name:"LogContent"`

	// 行号。从0开始
	LineNum *int64 `json:"LineNum,omitnil,omitempty" name:"LineNum"`

	// 目标日志主题ID
	// - 通过[获取日志主题列表](https://cloud.tencent.com/document/product/614/56454)获取日志主题Id。
	DstTopicId *string `json:"DstTopicId,omitnil,omitempty" name:"DstTopicId"`

	// 失败错误信息， 空字符串""表示正常
	FailReason *string `json:"FailReason,omitnil,omitempty" name:"FailReason"`

	// 日志时间，格式：`2024-05-07 17:13:17.105`
	// 
	// - 入参时无效
	// - 出参时有效，为日志中的时间格式
	Time *string `json:"Time,omitnil,omitempty" name:"Time"`

	// 目标topic-name
	// 注意：此字段可能返回 null，表示取不到有效值。
	//
	// Deprecated: DstTopicName is deprecated.
	DstTopicName *string `json:"DstTopicName,omitnil,omitempty" name:"DstTopicName"`
}

type PrivateDomainNames struct {
	// 域名地址
	DomainName *string `json:"DomainName,omitnil,omitempty" name:"DomainName"`

	// ip地址
	IpAddr *string `json:"IpAddr,omitnil,omitempty" name:"IpAddr"`
}

type ProductIngestTaskDetail struct {
	// <p>接入任务id</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>接入任务信息</p>
	ProductIngestTaskItem *ProductIngestTaskItem `json:"ProductIngestTaskItem,omitnil,omitempty" name:"ProductIngestTaskItem"`

	// <p>接入实例选择方式</p><p>枚举值：</p><ul><li>0： 全部实例</li><li>1： 按标签筛选</li><li>2： 手动选择</li></ul>
	SelectionMode *uint64 `json:"SelectionMode,omitnil,omitempty" name:"SelectionMode"`

	// <p>所选实例id列表</p>
	InstanceIds []*string `json:"InstanceIds,omitnil,omitempty" name:"InstanceIds"`

	// <p>所选接入实例所处范围标签</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>eBPF 采集规则</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	EBPFCollectRule *EBPFCollectRule `json:"EBPFCollectRule,omitnil,omitempty" name:"EBPFCollectRule"`
}

type ProductIngestTaskItem struct {
	// <p>接入任务id</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>接入任务名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>产品分组</p>
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// <p>状态</p><p>枚举值：</p><ul><li>0： 接入中</li><li>1： 已接入</li><li>2： 接入失败</li><li>3： 删除中</li><li>4： 已删除</li><li>5： 删除失败</li></ul>
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>接入任务创建时间</p><p>单位：ms</p>
	CreateTime *uint64 `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>接入任务修改时间</p><p>单位：ms</p>
	UpdateTime *uint64 `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`
}

// Predefined struct for user
type QueryMetricRequestParams struct {
	// 查询语句，使用PromQL语法	
	// - 参考 [语法规则](https://cloud.tencent.com/document/product/614/90334) 文档
	Query *string `json:"Query,omitnil,omitempty" name:"Query"`

	// 指标主题ID
	// - 通过[获取日志主题列表](https://cloud.tencent.com/document/product/614/56454)获取日志主题Id。
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 查询时间，秒级Unix时间戳。为空时代表当前时间戳。
	Time *uint64 `json:"Time,omitnil,omitempty" name:"Time"`
}

type QueryMetricRequest struct {
	*tchttp.BaseRequest
	
	// 查询语句，使用PromQL语法	
	// - 参考 [语法规则](https://cloud.tencent.com/document/product/614/90334) 文档
	Query *string `json:"Query,omitnil,omitempty" name:"Query"`

	// 指标主题ID
	// - 通过[获取日志主题列表](https://cloud.tencent.com/document/product/614/56454)获取日志主题Id。
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 查询时间，秒级Unix时间戳。为空时代表当前时间戳。
	Time *uint64 `json:"Time,omitnil,omitempty" name:"Time"`
}

func (r *QueryMetricRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *QueryMetricRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Query")
	delete(f, "TopicId")
	delete(f, "Time")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "QueryMetricRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type QueryMetricResponseParams struct {
	// 指标查询结果类型，支持
	// - scalar 标量值
	// - string 字符串值
	// - vector 瞬时向量
	// - matrix 区间向量
	ResultType *string `json:"ResultType,omitnil,omitempty" name:"ResultType"`

	// 指标查询结果
	Result *string `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type QueryMetricResponse struct {
	*tchttp.BaseResponse
	Response *QueryMetricResponseParams `json:"Response"`
}

func (r *QueryMetricResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *QueryMetricResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type QueryRangeMetricRequestParams struct {
	// 指标主题ID
	// - 通过[获取日志主题列表](https://cloud.tencent.com/document/product/614/56454)获取日志主题Id。
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 查询语句，使用PromQL语法
	// - 参考 [语法规则](https://cloud.tencent.com/document/product/614/90334) 文档
	Query *string `json:"Query,omitnil,omitempty" name:"Query"`

	// 查询起始时间，秒级Unix时间戳
	Start *uint64 `json:"Start,omitnil,omitempty" name:"Start"`

	// 查询结束时间，秒级Unix时间戳
	End *uint64 `json:"End,omitnil,omitempty" name:"End"`

	// 查询时间间隔，单位秒
	Step *uint64 `json:"Step,omitnil,omitempty" name:"Step"`
}

type QueryRangeMetricRequest struct {
	*tchttp.BaseRequest
	
	// 指标主题ID
	// - 通过[获取日志主题列表](https://cloud.tencent.com/document/product/614/56454)获取日志主题Id。
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 查询语句，使用PromQL语法
	// - 参考 [语法规则](https://cloud.tencent.com/document/product/614/90334) 文档
	Query *string `json:"Query,omitnil,omitempty" name:"Query"`

	// 查询起始时间，秒级Unix时间戳
	Start *uint64 `json:"Start,omitnil,omitempty" name:"Start"`

	// 查询结束时间，秒级Unix时间戳
	End *uint64 `json:"End,omitnil,omitempty" name:"End"`

	// 查询时间间隔，单位秒
	Step *uint64 `json:"Step,omitnil,omitempty" name:"Step"`
}

func (r *QueryRangeMetricRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *QueryRangeMetricRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TopicId")
	delete(f, "Query")
	delete(f, "Start")
	delete(f, "End")
	delete(f, "Step")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "QueryRangeMetricRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type QueryRangeMetricResponseParams struct {
	// 指标查询结果类型，支持
	// - scalar 标量值
	// - string 字符串值
	// - vector 瞬时向量
	// - matrix 区间向量
	ResultType *string `json:"ResultType,omitnil,omitempty" name:"ResultType"`

	// 指标查询结果
	Result *string `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type QueryRangeMetricResponse struct {
	*tchttp.BaseResponse
	Response *QueryRangeMetricResponseParams `json:"Response"`
}

func (r *QueryRangeMetricResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *QueryRangeMetricResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type RebuildIndexTaskInfo struct {
	// 索引重建任务ID
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 索引重建任务当前状态，0:索引重建任务已创建，1:创建索引重建资源，2:索引重建资源创建完成，3:重建中，4:暂停，5:重建索引成功，6:重建成功（可检索），7:重建失败，8:撤销，9:删除元数据和索引
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 重建任务开始时间戳
	StartTime *uint64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 重建任务结束时间戳
	EndTime *uint64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 重投预估剩余时间，单位秒
	RemainTime *int64 `json:"RemainTime,omitnil,omitempty" name:"RemainTime"`

	// 重建任务创建时间戳
	CreateTime *uint64 `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 重投完成度，百分比
	Progress *float64 `json:"Progress,omitnil,omitempty" name:"Progress"`

	// 重建任务更新时间
	UpdateTime *uint64 `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// 附加状态描述信息（目前仅描述失败时失败原因）
	StatusMessage *string `json:"StatusMessage,omitnil,omitempty" name:"StatusMessage"`
}

type RecordingRuleTaskInfo struct {
	// 预聚合任务id
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 源日志主题id
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 预聚合任务名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 任务创建时间
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 任务更新时间
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// 任务状态，1:运行 2:停止 3:异常-找不到源日志主题 4:异常-找不到目标主题
	// 
	// 5: 访问权限问题 6:内部故障 7:其他故障
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 任务启用状态，1开启,  2关闭
	EnableFlag *int64 `json:"EnableFlag,omitnil,omitempty" name:"EnableFlag"`

	// 调度开始时间
	ProcessStartTime *uint64 `json:"ProcessStartTime,omitnil,omitempty" name:"ProcessStartTime"`

	// 调度周期(分钟)
	ProcessPeriod *int64 `json:"ProcessPeriod,omitnil,omitempty" name:"ProcessPeriod"`

	// 执行延迟(秒)
	ProcessDelay *int64 `json:"ProcessDelay,omitnil,omitempty" name:"ProcessDelay"`

	// 是否开启投递服务日志。1：关闭，2：开启。
	HasServicesLog *uint64 `json:"HasServicesLog,omitnil,omitempty" name:"HasServicesLog"`

	// 预聚合检索语句
	RecordingRuleContent *string `json:"RecordingRuleContent,omitnil,omitempty" name:"RecordingRuleContent"`

	// 指标名称
	MetricName *string `json:"MetricName,omitnil,omitempty" name:"MetricName"`

	// 自定义指标名称
	CustomMetricLabels []*MetricLabel `json:"CustomMetricLabels,omitnil,omitempty" name:"CustomMetricLabels"`

	// yaml配置文件id
	YamlId *string `json:"YamlId,omitnil,omitempty" name:"YamlId"`

	// yaml配置文件名称
	YamlConfigName *string `json:"YamlConfigName,omitnil,omitempty" name:"YamlConfigName"`

	// 目标日志主题id
	DstTopicId *string `json:"DstTopicId,omitnil,omitempty" name:"DstTopicId"`
}

type RecordingRuleYamlTaskInfo struct {
	// yaml配置文件id
	YamlId *string `json:"YamlId,omitnil,omitempty" name:"YamlId"`

	// 源日志主题id
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 写入描述的日志主题id
	DstTopicId *string `json:"DstTopicId,omitnil,omitempty" name:"DstTopicId"`

	// 任务创建时间
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 任务更新时间
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// 任务状态，1:运行 2:停止 3:异常-找不到源日志主题 4:异常-找不到目标主题
	// 
	// 5: 访问权限问题 6:内部故障 7:其他故障
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 任务启用状态，1开启,  2关闭
	EnableFlag *int64 `json:"EnableFlag,omitnil,omitempty" name:"EnableFlag"`

	// 调度开始时间
	ProcessStartTime *uint64 `json:"ProcessStartTime,omitnil,omitempty" name:"ProcessStartTime"`

	// 调度周期(分钟)
	ProcessPeriod *int64 `json:"ProcessPeriod,omitnil,omitempty" name:"ProcessPeriod"`

	// 执行延迟(秒)
	ProcessDelay *int64 `json:"ProcessDelay,omitnil,omitempty" name:"ProcessDelay"`

	// 是否开启投递服务日志。1：关闭，2：开启。
	HasServicesLog *uint64 `json:"HasServicesLog,omitnil,omitempty" name:"HasServicesLog"`

	// yaml配置文件名称
	YamlConfigName *string `json:"YamlConfigName,omitnil,omitempty" name:"YamlConfigName"`

	// yaml配置文件内容
	YamlContent *string `json:"YamlContent,omitnil,omitempty" name:"YamlContent"`

	// yaml文件子任务数量
	SubTaskCount *int64 `json:"SubTaskCount,omitnil,omitempty" name:"SubTaskCount"`
}

type Relabeling struct {
	// 基于正则表达式匹配执行的动作。
	// - replace: Label替换, 必填: SourceLabels, Separator, Regex, TargetLabel, Replacement
	// - labeldrop: 丢弃Label, 必填: Regex
	// - labelkeep: 保留Label, 必填: Regex
	// - lowercase: 小写化, 必填: SourceLabels, Separator, TargetLabel
	// - uppercase: 大写化, 必填: SourceLabels, Separator, TargetLabel
	// - dropequal: 丢弃指标-完全匹配, 必填: SourceLabels, Separator, TargetLabel
	// - keepequal: 保留指标-完全匹配, 必填: SourceLabels, Separator, TargetLabel
	// - drop: 丢弃指标-正则匹配, 必填: SourceLabels, Separator, Regex
	// - keep: 保留指标-正则匹配, 必填: SourceLabels, Separator, Regex
	// - hashmod:哈希取模, 必填: SourceLabels, Separator, TargetLabel, Modulus
	// - labelmap:Label映射, 必填: Regex, Replacement
	// 注意：此字段可能返回 null，表示取不到有效值。
	Action *string `json:"Action,omitnil,omitempty" name:"Action"`

	// 原始label
	// 注意：此字段可能返回 null，表示取不到有效值。
	SourceLabels []*string `json:"SourceLabels,omitnil,omitempty" name:"SourceLabels"`

	// 原始label连接符。 必填时不能为空串， 长度不能超过256
	// 注意：此字段可能返回 null，表示取不到有效值。
	Separator *string `json:"Separator,omitnil,omitempty" name:"Separator"`

	// 目标label。必填时不能为空串，校验格式：`^[a-zA-Z_][a-zA-Z0-9_]*$` ， 长度不能超过256
	// 注意：此字段可能返回 null，表示取不到有效值。
	TargetLabel *string `json:"TargetLabel,omitnil,omitempty" name:"TargetLabel"`

	// 替换值。如果正则表达式匹配，则对其执行替换操作。
	// - 必填时不能为空串，长度不能超过256
	// - 当action为LabelMap时， Replacement 校验格式：`^(?:(?:[a-zA-Z_]|\$(?:\{\w+\}|\w+))+\w*)+$`
	// 注意：此字段可能返回 null，表示取不到有效值。
	Replacement *string `json:"Replacement,omitnil,omitempty" name:"Replacement"`

	// 正则表达式。提取与之匹配值。必填时不能为空串，校验必须是一个合法的 RE2 
	// 注意：此字段可能返回 null，表示取不到有效值。
	Regex *string `json:"Regex,omitnil,omitempty" name:"Regex"`

	// 获取源标签值的哈希值。必填时不能为空,不能为0
	// 注意：此字段可能返回 null，表示取不到有效值。
	Modulus *uint64 `json:"Modulus,omitnil,omitempty" name:"Modulus"`
}

type RelatedTopicItem struct {
	// <p>主题 ID</p>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>主题地域</p>
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// <p>日志类型</p><p>枚举值：</p><ul><li>Auditlog： 审计日志</li><li>Eventlog： 事件日志</li><li>ComponentLog： 组件日志</li></ul>
	LogType *string `json:"LogType,omitnil,omitempty" name:"LogType"`

	// <p>日志类型， 0: 日志主题 ; 1: 指标主题</p><p>枚举值：</p><ul><li>0： 日志主题</li><li>1： 指标主题</li></ul>
	BizType *int64 `json:"BizType,omitnil,omitempty" name:"BizType"`
}

type RelationLogset struct {
	// <p>日志集id</p>
	LogsetId *string `json:"LogsetId,omitnil,omitempty" name:"LogsetId"`

	// <p>日志集名称</p>
	LogsetName *string `json:"LogsetName,omitnil,omitempty" name:"LogsetName"`
}

type RelationTopic struct {
	// <p>日志主题id</p>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>日志主题名称</p>
	TopicName *string `json:"TopicName,omitnil,omitempty" name:"TopicName"`

	// <p>日志主题类型</p><p>枚举值：</p><ul><li>entity： 实体主题</li><li>relation： 关系主题</li><li>ebpf： ebpf采集主题</li></ul>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`
}

type RemoteWriteAuthInfo struct {
	// basic auth username
	// 注意：此字段可能返回 null，表示取不到有效值。
	Username *string `json:"Username,omitnil,omitempty" name:"Username"`

	// basic auth password
	// 注意：此字段可能返回 null，表示取不到有效值。
	Password *string `json:"Password,omitnil,omitempty" name:"Password"`

	// basic auth token
	// 注意：此字段可能返回 null，表示取不到有效值。
	Token *string `json:"Token,omitnil,omitempty" name:"Token"`
}

type RemoteWriteInfo struct {
	// <p>任务id</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>日志主题ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>Remote Write任务名称</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>网络类型<br>1: 内网<br>2:外网</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	NetType *uint64 `json:"NetType,omitnil,omitempty" name:"NetType"`

	// <p>私有网络id</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// <p>任务运行状态<br>1: 运行中<br>2:暂停<br>3: 失败</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>创建时间</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>更新时间</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// <p>目标服务名称</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Target *string `json:"Target,omitnil,omitempty" name:"Target"`

	// <p>目标地址</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RemoteWriteURL *string `json:"RemoteWriteURL,omitnil,omitempty" name:"RemoteWriteURL"`

	// <p>鉴权类型<br>0: 无鉴权 1: basic_auth 2: token</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AuthType *uint64 `json:"AuthType,omitnil,omitempty" name:"AuthType"`

	// <p>鉴权信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AuthInfo *RemoteWriteAuthInfo `json:"AuthInfo,omitnil,omitempty" name:"AuthInfo"`

	// <p>日志集</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	LogsetId *string `json:"LogsetId,omitnil,omitempty" name:"LogsetId"`

	// <p>任务状态</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Enable *uint64 `json:"Enable,omitnil,omitempty" name:"Enable"`

	// <p>后端服务类型</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	VirtualGatewayType *int64 `json:"VirtualGatewayType,omitnil,omitempty" name:"VirtualGatewayType"`

	// <p>云时序数据库实例ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>是否开启投递服务日志。1：关闭，2：开启。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	HasServicesLog *uint64 `json:"HasServicesLog,omitnil,omitempty" name:"HasServicesLog"`
}

type ResourceGraphDetailInfo struct {
	// <p>资源图谱id</p>
	ResourceGraphId *string `json:"ResourceGraphId,omitnil,omitempty" name:"ResourceGraphId"`

	// <p>工作区名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>工作区描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>工作区状态</p><p>枚举值：</p><ul><li>0： 初始化中</li><li>1： 成功</li><li>2： 失败</li><li>3： 删除中</li><li>4： 已删除</li><li>5： 删除失败</li></ul>
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>已接入产品数量</p>
	AccessCount *uint64 `json:"AccessCount,omitnil,omitempty" name:"AccessCount"`

	// <p>接入的产品列表</p>
	Products []*string `json:"Products,omitnil,omitempty" name:"Products"`

	// <p>创建时间</p>
	CreateTime *uint64 `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>更新时间</p>
	UpdateTime *uint64 `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// <p>关联的日志集</p>
	RelationLogset *RelationLogset `json:"RelationLogset,omitnil,omitempty" name:"RelationLogset"`

	// <p>关联的topic</p>
	RelationTopics []*RelationTopic `json:"RelationTopics,omitnil,omitempty" name:"RelationTopics"`

	// <p>工作区绑定的标签信息</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`
}

type ResourceGraphEntityRelatedTopic struct {
	// <p>日志主题id</p>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>日志主题所在地域</p>
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// <p>日志类型</p><p>枚举值：</p><ul><li>bussinesslog： 业务日志</li></ul>
	LogType *string `json:"LogType,omitnil,omitempty" name:"LogType"`

	// <p>日志类型</p><p>枚举值：</p><ul><li>0： 日志主题</li><li>1： 指标主题</li></ul>
	BizType *int64 `json:"BizType,omitnil,omitempty" name:"BizType"`
}

type ResourceGraphInfo struct {
	// <p>资源图谱id</p>
	ResourceGraphId *string `json:"ResourceGraphId,omitnil,omitempty" name:"ResourceGraphId"`

	// <p>工作区名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>工作区描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>工作区状态</p><p>枚举值：</p><ul><li>0： 初始化中</li><li>1： 成功</li><li>2： 失败</li><li>3： 删除中</li><li>4： 已删除</li><li>5： 删除失败</li></ul>
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>创建时间</p>
	CreateTime *uint64 `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>更新时间</p>
	UpdateTime *uint64 `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// <p>关联的日志集</p>
	RelationLogset *RelationLogset `json:"RelationLogset,omitnil,omitempty" name:"RelationLogset"`

	// <p>关联的topic</p>
	RelationTopics []*RelationTopic `json:"RelationTopics,omitnil,omitempty" name:"RelationTopics"`

	// <p>工作区绑定的标签信息</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`
}

type ResourceGraphTkeClusterInfo struct {
	// <p>tke集群id</p>
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`

	// <p>资源图谱id</p>
	ResourceGraphId *string `json:"ResourceGraphId,omitnil,omitempty" name:"ResourceGraphId"`

	// <p>资源图谱名称</p>
	ResourceGraphName *string `json:"ResourceGraphName,omitnil,omitempty" name:"ResourceGraphName"`

	// <p>资源图谱接入任务id</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>资源图谱接入任务名称</p>
	TaskName *string `json:"TaskName,omitnil,omitempty" name:"TaskName"`
}

// Predefined struct for user
type RetryResourceGraphProductIngestTaskRequestParams struct {
	// <p>资源图谱id</p>
	ResourceGraphId *string `json:"ResourceGraphId,omitnil,omitempty" name:"ResourceGraphId"`

	// <p>接入任务id</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`
}

type RetryResourceGraphProductIngestTaskRequest struct {
	*tchttp.BaseRequest
	
	// <p>资源图谱id</p>
	ResourceGraphId *string `json:"ResourceGraphId,omitnil,omitempty" name:"ResourceGraphId"`

	// <p>接入任务id</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`
}

func (r *RetryResourceGraphProductIngestTaskRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RetryResourceGraphProductIngestTaskRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ResourceGraphId")
	delete(f, "TaskId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "RetryResourceGraphProductIngestTaskRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RetryResourceGraphProductIngestTaskResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type RetryResourceGraphProductIngestTaskResponse struct {
	*tchttp.BaseResponse
	Response *RetryResourceGraphProductIngestTaskResponseParams `json:"Response"`
}

func (r *RetryResourceGraphProductIngestTaskResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RetryResourceGraphProductIngestTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RetryResourceGraphRequestParams struct {
	// <p>资源图谱id</p>
	ResourceGraphId *string `json:"ResourceGraphId,omitnil,omitempty" name:"ResourceGraphId"`
}

type RetryResourceGraphRequest struct {
	*tchttp.BaseRequest
	
	// <p>资源图谱id</p>
	ResourceGraphId *string `json:"ResourceGraphId,omitnil,omitempty" name:"ResourceGraphId"`
}

func (r *RetryResourceGraphRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RetryResourceGraphRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ResourceGraphId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "RetryResourceGraphRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RetryResourceGraphResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type RetryResourceGraphResponse struct {
	*tchttp.BaseResponse
	Response *RetryResourceGraphResponseParams `json:"Response"`
}

func (r *RetryResourceGraphResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RetryResourceGraphResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RetryShipperTaskRequestParams struct {
	// 投递规则Id。
	// 
	// - 通过 [获取投递任务列表](https://cloud.tencent.com/document/product/614/58745)获取ShipperId。
	ShipperId *string `json:"ShipperId,omitnil,omitempty" name:"ShipperId"`

	// 投递任务Id。
	// 
	// - 通过 [获取投递任务列表](https://cloud.tencent.com/document/product/614/58745) 获取TaskId。
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`
}

type RetryShipperTaskRequest struct {
	*tchttp.BaseRequest
	
	// 投递规则Id。
	// 
	// - 通过 [获取投递任务列表](https://cloud.tencent.com/document/product/614/58745)获取ShipperId。
	ShipperId *string `json:"ShipperId,omitnil,omitempty" name:"ShipperId"`

	// 投递任务Id。
	// 
	// - 通过 [获取投递任务列表](https://cloud.tencent.com/document/product/614/58745) 获取TaskId。
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`
}

func (r *RetryShipperTaskRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RetryShipperTaskRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ShipperId")
	delete(f, "TaskId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "RetryShipperTaskRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RetryShipperTaskResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type RetryShipperTaskResponse struct {
	*tchttp.BaseResponse
	Response *RetryShipperTaskResponseParams `json:"Response"`
}

func (r *RetryShipperTaskResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RetryShipperTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type RuleInfo struct {
	// 全文索引配置, 为空时代表未开启全文索引
	// 注意：此字段可能返回 null，表示取不到有效值。
	FullText *FullTextInfo `json:"FullText,omitnil,omitempty" name:"FullText"`

	// 键值索引配置，为空时代表未开启键值索引
	// 注意：此字段可能返回 null，表示取不到有效值。
	KeyValue *RuleKeyValueInfo `json:"KeyValue,omitnil,omitempty" name:"KeyValue"`

	// 元字段索引配置，为空时代表未开启元字段索引
	// 注意：此字段可能返回 null，表示取不到有效值。
	Tag *RuleTagInfo `json:"Tag,omitnil,omitempty" name:"Tag"`

	// 键值索引自动配置，为空时代表未开启该功能。
	// 启用后自动将日志内的字段添加到键值索引中，包括日志中后续新增的字段。
	// 注意：此字段可能返回 null，表示取不到有效值。
	DynamicIndex *DynamicIndex `json:"DynamicIndex,omitnil,omitempty" name:"DynamicIndex"`
}

type RuleKeyValueInfo struct {
	// 是否大小写敏感
	CaseSensitive *bool `json:"CaseSensitive,omitnil,omitempty" name:"CaseSensitive"`

	// 需要建立索引的键值对信息
	KeyValues []*KeyValueInfo `json:"KeyValues,omitnil,omitempty" name:"KeyValues"`
}

type RuleTagInfo struct {
	// 是否大小写敏感
	CaseSensitive *bool `json:"CaseSensitive,omitnil,omitempty" name:"CaseSensitive"`

	// 元字段索引配置中的字段信息
	KeyValues []*KeyValueInfo `json:"KeyValues,omitnil,omitempty" name:"KeyValues"`
}

type S3RechargeInfo struct {
	// <p>导入任务Id</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>日志主题Id。- 通过<a href="https://cloud.tencent.com/document/product/614/56454">获取日志主题列表</a>获取日志主题Id。</p>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>日志集Id。通过 <a href="https://cloud.tencent.com/document/product/614/58624">获取日志集列表</a>获取日志集Id。</p>
	LogsetId *string `json:"LogsetId,omitnil,omitempty" name:"LogsetId"`

	// <p>任务名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>s3存储桶</p>
	Bucket *string `json:"Bucket,omitnil,omitempty" name:"Bucket"`

	// <p>地域</p>
	S3Region *string `json:"S3Region,omitnil,omitempty" name:"S3Region"`

	// <p>访问密钥 ID（Access Key ID）</p>
	AccessKeyId *string `json:"AccessKeyId,omitnil,omitempty" name:"AccessKeyId"`

	// <p>自定义端点</p>
	Endpoint *string `json:"Endpoint,omitnil,omitempty" name:"Endpoint"`

	// <p>采集的日志类型，json_log代表json格式日志，delimiter_log代表分隔符格式日志，minimalist_log代表单行全文；默认为minimalist_log</p>
	LogType *string `json:"LogType,omitnil,omitempty" name:"LogType"`

	// <p>s3文件所在文件夹的前缀。默认为空，投递存储桶下所有的文件。</p>
	Prefix *string `json:"Prefix,omitnil,omitempty" name:"Prefix"`

	// <p>压缩模式。支持: &quot;&quot;, &quot;gzip&quot;, &quot;lzop&quot;, &quot;snappy&quot;。</p><p>默认值：不压缩</p>
	Compress *string `json:"Compress,omitnil,omitempty" name:"Compress"`

	// <p>提取规则，如果设置了ExtractRule，则必须设置LogType</p>
	ExtractRule *ExtractRuleInfo `json:"ExtractRule,omitnil,omitempty" name:"ExtractRule"`

	// <p>s3导入任务类型.</p><p>枚举值：</p><ul><li>1： 一次性导入任务</li><li>2： 持续性导入任务</li></ul>
	TaskType *uint64 `json:"TaskType,omitnil,omitempty" name:"TaskType"`

	// <p>元数据。</p><p>枚举值：</p><ul><li>bucket： 桶</li><li>object： 对象</li></ul><p>选中元数据将以 <strong>TAG</strong>.{元数据}:xxx 的形式与日志一起导入。如：<strong>TAG</strong>.object: csv/object.gz</p>
	Metadata []*string `json:"Metadata,omitnil,omitempty" name:"Metadata"`

	// <p>任务状态</p><p>枚举值：</p><ul><li>0： 已创建</li><li>1： 运行中</li><li>2： 已停止</li><li>3： 已完成</li><li>4： 运行失败</li></ul>
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>是否启用</p><p>枚举值：</p><ul><li>0： 暂停</li><li>1： 启用</li></ul>
	Enable *uint64 `json:"Enable,omitnil,omitempty" name:"Enable"`

	// <p>进度条百分值</p>
	Progress *uint64 `json:"Progress,omitnil,omitempty" name:"Progress"`

	// <p>创建时间</p><p>单位：秒</p><p>秒级时间戳</p>
	CreateTime *uint64 `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>更新时间</p><p>单位：秒</p><p>秒级时间戳</p>
	UpdateTime *uint64 `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// <p>是否启用SQS。</p>
	SQSEnabled *bool `json:"SQSEnabled,omitnil,omitempty" name:"SQSEnabled"`

	// <p>SQS队列URL。</p>
	SQSUrl *string `json:"SQSUrl,omitnil,omitempty" name:"SQSUrl"`
}

type SampleRuleInfo struct {
	// <p>参与匹配的字段名。日志中不存在该字段时视为不命中，继续匹配下一条规则。</p><p>入参限制：长度小于128，且不能为空字符串</p><p>全文类日志固定填  <code>__CONTENT__</code> 。</p>
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// <p>匹配正则。</p><p>入参限制：长度小于256，不能为空字符串</p>
	Rule *string `json:"Rule,omitnil,omitempty" name:"Rule"`

	// <p>命中本规则时的上报比例</p><p>取值范围：[0.01, 100]</p><p>最多两位小数</p>
	Rate *float64 `json:"Rate,omitnil,omitempty" name:"Rate"`
}

type ScheduledSqlResouceInfo struct {
	// 通过 [获取日志主题列表](https://cloud.tencent.com/document/product/614/56454) 获取日志主题Id。
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 主题的地域信息，当前不支持跨地域，支持地域参考 [地域列表](https://cloud.tencent.com/document/api/614/56474#.E5.9C.B0.E5.9F.9F.E5.88.97.E8.A1.A8) 文档。
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// 主题类型：0为日志主题，1为指标主题
	BizType *int64 `json:"BizType,omitnil,omitempty" name:"BizType"`

	// 指标名称。当BizType为1时，MetricName需要填写
	MetricName *string `json:"MetricName,omitnil,omitempty" name:"MetricName"`

	// 指标名称
	// BizType为1时，优先使用MetricNames字段多指标只能填充到MetricNames字段，单指标建议填充到MetricName字段
	MetricNames []*string `json:"MetricNames,omitnil,omitempty" name:"MetricNames"`

	// 指标维度，不接受时间类型。
	MetricLabels []*string `json:"MetricLabels,omitnil,omitempty" name:"MetricLabels"`

	// 指标时间戳，默认值为SQL查询时间范围的左侧时间点，您也可以指定其他字段（类型为uinx时间、TimeStamp，精度毫秒）为指标时间戳。
	CustomTime *string `json:"CustomTime,omitnil,omitempty" name:"CustomTime"`

	// 除了MetricLabels，您还可以使用该参数，为指标补充静态的维度。
	// 维度名以字母或下划线开头，后面可以跟字母、数字或下划线，长度小于等于1024 字节
	CustomMetricLabels []*MetricLabel `json:"CustomMetricLabels,omitnil,omitempty" name:"CustomMetricLabels"`
}

type ScheduledSqlTaskInfo struct {
	// <p>ScheduledSql任务id</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>ScheduledSql任务名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>源日志主题id</p>
	SrcTopicId *string `json:"SrcTopicId,omitnil,omitempty" name:"SrcTopicId"`

	// <p>源日志主题名称</p>
	SrcTopicName *string `json:"SrcTopicName,omitnil,omitempty" name:"SrcTopicName"`

	// <p>定时SQL分析目标主题</p>
	DstResource *ScheduledSqlResouceInfo `json:"DstResource,omitnil,omitempty" name:"DstResource"`

	// <p>任务创建时间。格式：yyyy-MM-dd HH:mm:ss</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>任务更新时间，格式：yyyy-MM-dd HH:mm:ss</p>
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// <p>任务状态，1:运行 2:停止 3:异常-找不到源日志主题 4:异常-找不到目标主题</p><p>5: 访问权限问题 6:内部故障 7:其他故障</p>
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>任务启用状态，1开启,  2关闭</p>
	EnableFlag *int64 `json:"EnableFlag,omitnil,omitempty" name:"EnableFlag"`

	// <p>查询语句</p>
	ScheduledSqlContent *string `json:"ScheduledSqlContent,omitnil,omitempty" name:"ScheduledSqlContent"`

	// <p>调度开始时间，格式：yyyy-MM-dd HH:mm:ss</p>
	ProcessStartTime *string `json:"ProcessStartTime,omitnil,omitempty" name:"ProcessStartTime"`

	// <p>调度类型，1:持续运行 2:指定时间范围</p>
	ProcessType *int64 `json:"ProcessType,omitnil,omitempty" name:"ProcessType"`

	// <p>调度结束时间，格式：yyyy-MM-dd HH:mm:ss，当process_type=2时为必传字段</p>
	ProcessEndTime *string `json:"ProcessEndTime,omitnil,omitempty" name:"ProcessEndTime"`

	// <p>调度周期(分钟)，1~1440分钟</p>
	ProcessPeriod *int64 `json:"ProcessPeriod,omitnil,omitempty" name:"ProcessPeriod"`

	// <p>查询的时间窗口. @m-15m, @m，意为近15分钟</p>
	ProcessTimeWindow *string `json:"ProcessTimeWindow,omitnil,omitempty" name:"ProcessTimeWindow"`

	// <p>执行延迟(秒)，0~120秒，默认60秒</p>
	ProcessDelay *int64 `json:"ProcessDelay,omitnil,omitempty" name:"ProcessDelay"`

	// <p>源topicId的地域信息，支持地域见 <a href="https://cloud.tencent.com/document/api/614/56474#.E5.9C.B0.E5.9F.9F.E5.88.97.E8.A1.A8">地域列表</a> 文档。</p>
	SrcTopicRegion *string `json:"SrcTopicRegion,omitnil,omitempty" name:"SrcTopicRegion"`

	// <p>语法规则，0：Lucene语法，1：CQL语法</p>
	SyntaxRule *uint64 `json:"SyntaxRule,omitnil,omitempty" name:"SyntaxRule"`

	// <p>是否开启投递服务日志。1：关闭，2：开启。</p>
	HasServicesLog *uint64 `json:"HasServicesLog,omitnil,omitempty" name:"HasServicesLog"`

	// <p>全文检索标记。1：关闭，2：打开。</p>
	FullQuery *uint64 `json:"FullQuery,omitnil,omitempty" name:"FullQuery"`

	// <p>调度周期时间单位</p><p>取值范围：[1, 2]</p><p>默认值：1</p><p>默认值1（分钟），其他值2（秒）</p>
	ProcessPeriodUnit *int64 `json:"ProcessPeriodUnit,omitnil,omitempty" name:"ProcessPeriodUnit"`
}

// Predefined struct for user
type SearchCosRechargeInfoRequestParams struct {
	// 日志主题Id。
	// - 通过[获取日志主题列表](https://cloud.tencent.com/document/product/614/56454)获取日志主题Id。
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 日志集Id。
	// 
	// - 通过[获取日志集列表](https://cloud.tencent.com/document/product/614/58624)获取日志集Id。
	LogsetId *string `json:"LogsetId,omitnil,omitempty" name:"LogsetId"`

	// COS导入任务名称,最大支持128个字节。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// COS存储桶，详见产品支持的[存储桶命名规范](https://cloud.tencent.com/document/product/436/13312)。	
	// 
	// - 通过[GET Service（List Buckets）](https://cloud.tencent.com/document/product/436/8291)获取COS存储桶。
	Bucket *string `json:"Bucket,omitnil,omitempty" name:"Bucket"`

	// COS存储桶所在地域，详见产品支持的[地域列表](https://cloud.tencent.com/document/product/436/6224)。
	BucketRegion *string `json:"BucketRegion,omitnil,omitempty" name:"BucketRegion"`

	// COS文件所在文件夹的前缀。默认为空，投递存储桶下所有的文件。
	Prefix *string `json:"Prefix,omitnil,omitempty" name:"Prefix"`

	// 压缩模式:   "", "gzip", "lzop", "snappy"。  默认："" 不压缩
	Compress *string `json:"Compress,omitnil,omitempty" name:"Compress"`
}

type SearchCosRechargeInfoRequest struct {
	*tchttp.BaseRequest
	
	// 日志主题Id。
	// - 通过[获取日志主题列表](https://cloud.tencent.com/document/product/614/56454)获取日志主题Id。
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 日志集Id。
	// 
	// - 通过[获取日志集列表](https://cloud.tencent.com/document/product/614/58624)获取日志集Id。
	LogsetId *string `json:"LogsetId,omitnil,omitempty" name:"LogsetId"`

	// COS导入任务名称,最大支持128个字节。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// COS存储桶，详见产品支持的[存储桶命名规范](https://cloud.tencent.com/document/product/436/13312)。	
	// 
	// - 通过[GET Service（List Buckets）](https://cloud.tencent.com/document/product/436/8291)获取COS存储桶。
	Bucket *string `json:"Bucket,omitnil,omitempty" name:"Bucket"`

	// COS存储桶所在地域，详见产品支持的[地域列表](https://cloud.tencent.com/document/product/436/6224)。
	BucketRegion *string `json:"BucketRegion,omitnil,omitempty" name:"BucketRegion"`

	// COS文件所在文件夹的前缀。默认为空，投递存储桶下所有的文件。
	Prefix *string `json:"Prefix,omitnil,omitempty" name:"Prefix"`

	// 压缩模式:   "", "gzip", "lzop", "snappy"。  默认："" 不压缩
	Compress *string `json:"Compress,omitnil,omitempty" name:"Compress"`
}

func (r *SearchCosRechargeInfoRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *SearchCosRechargeInfoRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TopicId")
	delete(f, "LogsetId")
	delete(f, "Name")
	delete(f, "Bucket")
	delete(f, "BucketRegion")
	delete(f, "Prefix")
	delete(f, "Compress")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "SearchCosRechargeInfoRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type SearchCosRechargeInfoResponseParams struct {
	// 匹配到的存储桶下的某个文件的前几行数据
	Data []*string `json:"Data,omitnil,omitempty" name:"Data"`

	// 匹配到的存储桶下的文件个数
	Sum *uint64 `json:"Sum,omitnil,omitempty" name:"Sum"`

	// 当前预览文件路径
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`

	// 预览获取数据失败原因
	Msg *string `json:"Msg,omitnil,omitempty" name:"Msg"`

	// 状态。
	// - 0：成功
	// - 10000：参数错误，请确认参数
	// - 10001：授权失败，请确认授权
	// - 10002：获取文件列表失败，请稍后再试。若无法解决，请咨询 [在线支持](https://cloud.tencent.com/online-service) 或 [提交工单](https://console.cloud.tencent.com/workorder/category?level1_id=83&level2_id=469&source=14&data_title=%E6%97%A5%E5%BF%97%E6%9C%8D%E5%8A%A1&step=1) 处理。
	// - 10003：桶内无相应前缀文件，请使用正确的桶、文件前缀和压缩方式
	// - 10004：文件下载失败，请稍后再试。若无法解决，请咨询 [在线支持](https://cloud.tencent.com/online-service) 或 [提交工单](https://console.cloud.tencent.com/workorder/category?level1_id=83&level2_id=469&source=14&data_title=%E6%97%A5%E5%BF%97%E6%9C%8D%E5%8A%A1&step=1) 处理。
	// - 10005：文件解压缩失败，请选择正确的压缩方式然后再试
	// - 10006：读取文件内容失败，请确认文件可读
	// - 10007：文件预览失败，请稍后再试。若无法解决，请咨询 [在线支持](https://cloud.tencent.com/online-service) 或 [提交工单](https://console.cloud.tencent.com/workorder/category?level1_id=83&level2_id=469&source=14&data_title=%E6%97%A5%E5%BF%97%E6%9C%8D%E5%8A%A1&step=1) 处理。
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type SearchCosRechargeInfoResponse struct {
	*tchttp.BaseResponse
	Response *SearchCosRechargeInfoResponseParams `json:"Response"`
}

func (r *SearchCosRechargeInfoResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *SearchCosRechargeInfoResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type SearchDashboardSubscribeRequestParams struct {
	// 仪表盘id。通过 [获取仪表盘](https://cloud.tencent.com/document/api/614/95636)接口获取DashboardId。
	DashboardId *string `json:"DashboardId,omitnil,omitempty" name:"DashboardId"`

	// 仪表盘订阅数据。
	SubscribeData *DashboardSubscribeData `json:"SubscribeData,omitnil,omitempty" name:"SubscribeData"`

	// 仪表盘订阅Id。通过 [获取仪表盘订阅列表](https://cloud.tencent.com/document/api/614/105779)接口获取Id。
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// 仪表盘订阅名称。通过 [获取仪表盘订阅列表](https://cloud.tencent.com/document/api/614/105779)接口获取Name。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`
}

type SearchDashboardSubscribeRequest struct {
	*tchttp.BaseRequest
	
	// 仪表盘id。通过 [获取仪表盘](https://cloud.tencent.com/document/api/614/95636)接口获取DashboardId。
	DashboardId *string `json:"DashboardId,omitnil,omitempty" name:"DashboardId"`

	// 仪表盘订阅数据。
	SubscribeData *DashboardSubscribeData `json:"SubscribeData,omitnil,omitempty" name:"SubscribeData"`

	// 仪表盘订阅Id。通过 [获取仪表盘订阅列表](https://cloud.tencent.com/document/api/614/105779)接口获取Id。
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// 仪表盘订阅名称。通过 [获取仪表盘订阅列表](https://cloud.tencent.com/document/api/614/105779)接口获取Name。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`
}

func (r *SearchDashboardSubscribeRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *SearchDashboardSubscribeRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DashboardId")
	delete(f, "SubscribeData")
	delete(f, "Id")
	delete(f, "Name")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "SearchDashboardSubscribeRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type SearchDashboardSubscribeResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type SearchDashboardSubscribeResponse struct {
	*tchttp.BaseResponse
	Response *SearchDashboardSubscribeResponseParams `json:"Response"`
}

func (r *SearchDashboardSubscribeResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *SearchDashboardSubscribeResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type SearchLogErrors struct {
	// 日志主题ID
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 错误信息
	ErrorMsg *string `json:"ErrorMsg,omitnil,omitempty" name:"ErrorMsg"`

	// 错误码
	ErrorCodeStr *string `json:"ErrorCodeStr,omitnil,omitempty" name:"ErrorCodeStr"`
}

type SearchLogInfos struct {
	// 日志主题ID
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 日志存储生命周期
	Period *int64 `json:"Period,omitnil,omitempty" name:"Period"`

	// 透传本次接口返回的Context值，可获取后续更多日志，过期时间1小时
	Context *string `json:"Context,omitnil,omitempty" name:"Context"`
}

// Predefined struct for user
type SearchLogRequestParams struct {
	// <p>要检索分析的日志的起始时间，<strong>Unix时间戳（毫秒）</strong></p><p>时间范围为左闭右开区间 [From, To)，包含 From 时刻</p>
	From *int64 `json:"From,omitnil,omitempty" name:"From"`

	// <p>要检索分析的日志的结束时间，<strong>Unix时间戳（毫秒）</strong></p><p>时间范围为左闭右开区间 [From, To)，不包含 To 时刻</p>
	To *int64 `json:"To,omitnil,omitempty" name:"To"`

	// <p>检索分析语句，最大长度为12KB<br>语句由 <a href="https://cloud.tencent.com/document/product/614/47044" target="_blank">[检索条件]</a> | <a href="https://cloud.tencent.com/document/product/614/44061" target="_blank">[SQL语句]</a>构成，无需对日志进行统计分析时，可省略其中的管道符<code> | </code>及SQL语句<br>使用*或空字符串可查询所有日志</p><p>默认值：空字符串</p>
	QueryString *string `json:"QueryString,omitnil,omitempty" name:"QueryString"`

	// <p>检索语法规则，默认值为1，推荐使用1 。</p><ul><li>0：Lucene语法</li><li>1：CQL语法（CLS Query Language，日志服务专用检索语法）</li></ul><p>详细说明参见<a href="https://cloud.tencent.com/document/product/614/47044#RetrievesConditionalRules" target="_blank">检索条件语法规则</a>。</p><p>默认值：1</p>
	QuerySyntax *uint64 `json:"QuerySyntax,omitnil,omitempty" name:"QuerySyntax"`

	// <ul><li>要检索分析的日志主题ID，仅能指定一个日志主题。</li><li>如需同时检索多个日志主题，请使用Topics参数。</li><li>TopicId 和 Topics 不能同时使用，在一次请求中有且只能选择一个。</li></ul>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <ul><li>要检索分析的日志主题列表，最大支持50个日志主题。</li><li>检索单个日志主题时请使用TopicId。</li><li>TopicId 和 Topics 不能同时使用，在一次请求中有且只能选择一个。</li></ul>
	Topics []*MultiTopicSearchInformation `json:"Topics,omitnil,omitempty" name:"Topics"`

	// <p>原始日志是否按时间排序返回；可选值：asc(升序)、desc(降序)，默认为 desc<br>注意：</p><ul><li>仅当检索分析语句(Query)不包含SQL时有效</li><li>SQL结果排序方式参考<a href="https://cloud.tencent.com/document/product/614/58978" target="_blank">SQL ORDER BY语法</a></li></ul>
	Sort *string `json:"Sort,omitnil,omitempty" name:"Sort"`

	// <p>表示单次查询返回的原始日志条数，默认为100，最大值为1000。<br>注意：</p><ul><li>仅当检索分析语句(Query)不包含SQL时有效</li><li>SQL结果条数指定方式参考<a href="https://cloud.tencent.com/document/product/614/58977" target="_blank">SQL LIMIT语法</a></li></ul><p>可通过两种方式获取后续更多日志：</p><ul><li>Context:透传上次接口返回的Context值，获取后续更多日志，总计最多可获取1万条原始日志</li><li>Offset:偏移量，表示从第几行开始返回原始日志，无日志条数限制</li></ul>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>查询原始日志的偏移量，表示从第几行开始返回原始日志，默认为0。<br>注意：</p><ul><li>仅当检索分析语句(Query)不包含SQL时有效</li><li>不能与Context参数同时使用</li><li>仅适用于单日志主题检索</li></ul>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>透传上次接口返回的Context值，可获取后续更多日志，总计最多可获取1万条原始日志，过期时间1小时。<br>注意：</p><ul><li>透传该参数时，请勿修改除该参数外的其它参数</li><li>仅适用于单日志主题检索，检索多个日志主题时，请使用Topics中的Context</li><li>仅当检索分析语句(Query)不包含SQL时有效，SQL获取后续结果参考<a href="https://cloud.tencent.com/document/product/614/58977" target="_blank">SQL LIMIT语法</a></li></ul>
	Context *string `json:"Context,omitnil,omitempty" name:"Context"`

	// <p>执行统计分析（Query中包含SQL）时，是否对原始日志先进行采样，再进行统计分析。<br>0：自动采样;<br>0～1：按指定采样率采样，例如0.02;<br>1：不采样，即精确分析<br>默认值为1</p>
	SamplingRate *float64 `json:"SamplingRate,omitnil,omitempty" name:"SamplingRate"`

	// <p>为true代表使用新的检索结果返回方式，输出参数AnalysisRecords和Columns有效<br>为false时代表使用老的检索结果返回方式, 输出AnalysisResults和ColNames有效<br>两种返回方式在编码格式上有少量区别，建议使用true</p>
	UseNewAnalysis *bool `json:"UseNewAnalysis,omitnil,omitempty" name:"UseNewAnalysis"`

	// <p>是否高亮符合检索条件的关键词，一般用于高亮显示。仅支持键值检索，不支持全文检索</p>
	HighLight *bool `json:"HighLight,omitnil,omitempty" name:"HighLight"`

	// <p><strong>Query字段已废弃，请使用QueryString字段</strong><br>字段差异：未指定语法规则时，Query默认使用Lucene语法，QueryString默认使用CQL语法，语法差异详见 <a href="https://cloud.tencent.com/document/product/614/47044#RetrievesConditionalRules">语法规则</a></p>
	//
	// Deprecated: Query is deprecated.
	Query *string `json:"Query,omitnil,omitempty" name:"Query"`

	// <p><strong>SyntaxRule字段已废弃，请使用QuerySyntax字段</strong></p><p>字段差异：</p><ul><li>SyntaxRule与Query字段搭配使用，默认使用Lucene语法</li><li>QuerySyntax与QueryString字段搭配使用，默认使用CQL语法</li></ul><p>SyntaxRule参数说明：</p><ul><li>0：Lucene语法</li><li>1：CQL语法（CLS Query Language，日志服务专用检索语法）</li></ul>
	//
	// Deprecated: SyntaxRule is deprecated.
	SyntaxRule *uint64 `json:"SyntaxRule,omitnil,omitempty" name:"SyntaxRule"`
}

type SearchLogRequest struct {
	*tchttp.BaseRequest
	
	// <p>要检索分析的日志的起始时间，<strong>Unix时间戳（毫秒）</strong></p><p>时间范围为左闭右开区间 [From, To)，包含 From 时刻</p>
	From *int64 `json:"From,omitnil,omitempty" name:"From"`

	// <p>要检索分析的日志的结束时间，<strong>Unix时间戳（毫秒）</strong></p><p>时间范围为左闭右开区间 [From, To)，不包含 To 时刻</p>
	To *int64 `json:"To,omitnil,omitempty" name:"To"`

	// <p>检索分析语句，最大长度为12KB<br>语句由 <a href="https://cloud.tencent.com/document/product/614/47044" target="_blank">[检索条件]</a> | <a href="https://cloud.tencent.com/document/product/614/44061" target="_blank">[SQL语句]</a>构成，无需对日志进行统计分析时，可省略其中的管道符<code> | </code>及SQL语句<br>使用*或空字符串可查询所有日志</p><p>默认值：空字符串</p>
	QueryString *string `json:"QueryString,omitnil,omitempty" name:"QueryString"`

	// <p>检索语法规则，默认值为1，推荐使用1 。</p><ul><li>0：Lucene语法</li><li>1：CQL语法（CLS Query Language，日志服务专用检索语法）</li></ul><p>详细说明参见<a href="https://cloud.tencent.com/document/product/614/47044#RetrievesConditionalRules" target="_blank">检索条件语法规则</a>。</p><p>默认值：1</p>
	QuerySyntax *uint64 `json:"QuerySyntax,omitnil,omitempty" name:"QuerySyntax"`

	// <ul><li>要检索分析的日志主题ID，仅能指定一个日志主题。</li><li>如需同时检索多个日志主题，请使用Topics参数。</li><li>TopicId 和 Topics 不能同时使用，在一次请求中有且只能选择一个。</li></ul>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <ul><li>要检索分析的日志主题列表，最大支持50个日志主题。</li><li>检索单个日志主题时请使用TopicId。</li><li>TopicId 和 Topics 不能同时使用，在一次请求中有且只能选择一个。</li></ul>
	Topics []*MultiTopicSearchInformation `json:"Topics,omitnil,omitempty" name:"Topics"`

	// <p>原始日志是否按时间排序返回；可选值：asc(升序)、desc(降序)，默认为 desc<br>注意：</p><ul><li>仅当检索分析语句(Query)不包含SQL时有效</li><li>SQL结果排序方式参考<a href="https://cloud.tencent.com/document/product/614/58978" target="_blank">SQL ORDER BY语法</a></li></ul>
	Sort *string `json:"Sort,omitnil,omitempty" name:"Sort"`

	// <p>表示单次查询返回的原始日志条数，默认为100，最大值为1000。<br>注意：</p><ul><li>仅当检索分析语句(Query)不包含SQL时有效</li><li>SQL结果条数指定方式参考<a href="https://cloud.tencent.com/document/product/614/58977" target="_blank">SQL LIMIT语法</a></li></ul><p>可通过两种方式获取后续更多日志：</p><ul><li>Context:透传上次接口返回的Context值，获取后续更多日志，总计最多可获取1万条原始日志</li><li>Offset:偏移量，表示从第几行开始返回原始日志，无日志条数限制</li></ul>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>查询原始日志的偏移量，表示从第几行开始返回原始日志，默认为0。<br>注意：</p><ul><li>仅当检索分析语句(Query)不包含SQL时有效</li><li>不能与Context参数同时使用</li><li>仅适用于单日志主题检索</li></ul>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>透传上次接口返回的Context值，可获取后续更多日志，总计最多可获取1万条原始日志，过期时间1小时。<br>注意：</p><ul><li>透传该参数时，请勿修改除该参数外的其它参数</li><li>仅适用于单日志主题检索，检索多个日志主题时，请使用Topics中的Context</li><li>仅当检索分析语句(Query)不包含SQL时有效，SQL获取后续结果参考<a href="https://cloud.tencent.com/document/product/614/58977" target="_blank">SQL LIMIT语法</a></li></ul>
	Context *string `json:"Context,omitnil,omitempty" name:"Context"`

	// <p>执行统计分析（Query中包含SQL）时，是否对原始日志先进行采样，再进行统计分析。<br>0：自动采样;<br>0～1：按指定采样率采样，例如0.02;<br>1：不采样，即精确分析<br>默认值为1</p>
	SamplingRate *float64 `json:"SamplingRate,omitnil,omitempty" name:"SamplingRate"`

	// <p>为true代表使用新的检索结果返回方式，输出参数AnalysisRecords和Columns有效<br>为false时代表使用老的检索结果返回方式, 输出AnalysisResults和ColNames有效<br>两种返回方式在编码格式上有少量区别，建议使用true</p>
	UseNewAnalysis *bool `json:"UseNewAnalysis,omitnil,omitempty" name:"UseNewAnalysis"`

	// <p>是否高亮符合检索条件的关键词，一般用于高亮显示。仅支持键值检索，不支持全文检索</p>
	HighLight *bool `json:"HighLight,omitnil,omitempty" name:"HighLight"`

	// <p><strong>Query字段已废弃，请使用QueryString字段</strong><br>字段差异：未指定语法规则时，Query默认使用Lucene语法，QueryString默认使用CQL语法，语法差异详见 <a href="https://cloud.tencent.com/document/product/614/47044#RetrievesConditionalRules">语法规则</a></p>
	Query *string `json:"Query,omitnil,omitempty" name:"Query"`

	// <p><strong>SyntaxRule字段已废弃，请使用QuerySyntax字段</strong></p><p>字段差异：</p><ul><li>SyntaxRule与Query字段搭配使用，默认使用Lucene语法</li><li>QuerySyntax与QueryString字段搭配使用，默认使用CQL语法</li></ul><p>SyntaxRule参数说明：</p><ul><li>0：Lucene语法</li><li>1：CQL语法（CLS Query Language，日志服务专用检索语法）</li></ul>
	SyntaxRule *uint64 `json:"SyntaxRule,omitnil,omitempty" name:"SyntaxRule"`
}

func (r *SearchLogRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *SearchLogRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "From")
	delete(f, "To")
	delete(f, "QueryString")
	delete(f, "QuerySyntax")
	delete(f, "TopicId")
	delete(f, "Topics")
	delete(f, "Sort")
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "Context")
	delete(f, "SamplingRate")
	delete(f, "UseNewAnalysis")
	delete(f, "HighLight")
	delete(f, "Query")
	delete(f, "SyntaxRule")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "SearchLogRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type SearchLogResponseParams struct {
	// <p>透传本次接口返回的Context值，可获取后续更多日志，过期时间1小时。<br>注意：</p><ul><li>仅适用于单日志主题检索，检索多个日志主题时，请使用Topics中的Context</li></ul>
	Context *string `json:"Context,omitnil,omitempty" name:"Context"`

	// <p>符合检索条件的日志是否已全部返回，如未全部返回可使用Context参数获取后续更多日志<br>注意：仅当检索分析语句(Query)不包含SQL时有效</p>
	ListOver *bool `json:"ListOver,omitnil,omitempty" name:"ListOver"`

	// <p>返回的是否为统计分析（即SQL）结果</p>
	Analysis *bool `json:"Analysis,omitnil,omitempty" name:"Analysis"`

	// <p>匹配检索条件的原始日志</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Results []*LogInfo `json:"Results,omitnil,omitempty" name:"Results"`

	// <p>日志统计分析结果的列名<br>当UseNewAnalysis为false时生效</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ColNames []*string `json:"ColNames,omitnil,omitempty" name:"ColNames"`

	// <p>日志统计分析结果<br>当UseNewAnalysis为false时生效</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AnalysisResults []*LogItems `json:"AnalysisResults,omitnil,omitempty" name:"AnalysisResults"`

	// <p>日志统计分析结果<br>当UseNewAnalysis为true时生效</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AnalysisRecords []*string `json:"AnalysisRecords,omitnil,omitempty" name:"AnalysisRecords"`

	// <p>日志统计分析结果的列属性<br>当UseNewAnalysis为true时生效</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Columns []*Column `json:"Columns,omitnil,omitempty" name:"Columns"`

	// <p>本次统计分析使用的采样率</p>
	SamplingRate *float64 `json:"SamplingRate,omitnil,omitempty" name:"SamplingRate"`

	// <p>使用多日志主题检索时，各个日志主题的基本信息，例如报错信息。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Topics *SearchLogTopics `json:"Topics,omitnil,omitempty" name:"Topics"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type SearchLogResponse struct {
	*tchttp.BaseResponse
	Response *SearchLogResponseParams `json:"Response"`
}

func (r *SearchLogResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *SearchLogResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type SearchLogTopics struct {
	// 多日志主题检索对应的错误信息
	Errors []*SearchLogErrors `json:"Errors,omitnil,omitempty" name:"Errors"`

	// 多日志主题检索各日志主题信息
	Infos []*SearchLogInfos `json:"Infos,omitnil,omitempty" name:"Infos"`
}

// Predefined struct for user
type SearchS3RechargeInfoRequestParams struct {
	// <p>日志主题Id。</p><ul><li>通过<a href="https://cloud.tencent.com/document/product/614/56454">获取日志主题列表</a>获取日志主题Id。</li></ul>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>s3导入任务名称,最大支持128个字节。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>s3存储桶</p>
	Bucket *string `json:"Bucket,omitnil,omitempty" name:"Bucket"`

	// <p>地域</p>
	S3Region *string `json:"S3Region,omitnil,omitempty" name:"S3Region"`

	// <p>访问密钥 ID（Access Key ID）</p>
	AccessKeyId *string `json:"AccessKeyId,omitnil,omitempty" name:"AccessKeyId"`

	// <p>访问密钥Key（Secret Access Key）</p>
	SecretAccessKey *string `json:"SecretAccessKey,omitnil,omitempty" name:"SecretAccessKey"`

	// <p>自定义端点</p>
	Endpoint *string `json:"Endpoint,omitnil,omitempty" name:"Endpoint"`

	// <p>s3文件所在文件夹的前缀。默认为空，投递存储桶下所有的文件。</p>
	Prefix *string `json:"Prefix,omitnil,omitempty" name:"Prefix"`

	// <p>压缩模式。支持: &quot;&quot;, &quot;gzip&quot;, &quot;lzop&quot;, &quot;snappy&quot;。</p><p>默认值：不压缩</p>
	Compress *string `json:"Compress,omitnil,omitempty" name:"Compress"`
}

type SearchS3RechargeInfoRequest struct {
	*tchttp.BaseRequest
	
	// <p>日志主题Id。</p><ul><li>通过<a href="https://cloud.tencent.com/document/product/614/56454">获取日志主题列表</a>获取日志主题Id。</li></ul>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>s3导入任务名称,最大支持128个字节。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>s3存储桶</p>
	Bucket *string `json:"Bucket,omitnil,omitempty" name:"Bucket"`

	// <p>地域</p>
	S3Region *string `json:"S3Region,omitnil,omitempty" name:"S3Region"`

	// <p>访问密钥 ID（Access Key ID）</p>
	AccessKeyId *string `json:"AccessKeyId,omitnil,omitempty" name:"AccessKeyId"`

	// <p>访问密钥Key（Secret Access Key）</p>
	SecretAccessKey *string `json:"SecretAccessKey,omitnil,omitempty" name:"SecretAccessKey"`

	// <p>自定义端点</p>
	Endpoint *string `json:"Endpoint,omitnil,omitempty" name:"Endpoint"`

	// <p>s3文件所在文件夹的前缀。默认为空，投递存储桶下所有的文件。</p>
	Prefix *string `json:"Prefix,omitnil,omitempty" name:"Prefix"`

	// <p>压缩模式。支持: &quot;&quot;, &quot;gzip&quot;, &quot;lzop&quot;, &quot;snappy&quot;。</p><p>默认值：不压缩</p>
	Compress *string `json:"Compress,omitnil,omitempty" name:"Compress"`
}

func (r *SearchS3RechargeInfoRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *SearchS3RechargeInfoRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TopicId")
	delete(f, "Name")
	delete(f, "Bucket")
	delete(f, "S3Region")
	delete(f, "AccessKeyId")
	delete(f, "SecretAccessKey")
	delete(f, "Endpoint")
	delete(f, "Prefix")
	delete(f, "Compress")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "SearchS3RechargeInfoRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type SearchS3RechargeInfoResponseParams struct {
	// <p>匹配到的存储桶下的某个文件的前几行数据</p>
	Data []*string `json:"Data,omitnil,omitempty" name:"Data"`

	// <p>匹配到的存储桶下的文件个数</p>
	Sum *uint64 `json:"Sum,omitnil,omitempty" name:"Sum"`

	// <p>当前预览文件路径</p>
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`

	// <p>预览获取数据失败原因</p>
	Msg *string `json:"Msg,omitnil,omitempty" name:"Msg"`

	// <p>状态。</p><ul><li>0：成功</li><li>10000：参数错误，请确认参数</li><li>10001：授权失败，请确认授权</li><li>10002：获取文件列表失败，请稍后再试。若无法解决，请咨询 <a href="https://cloud.tencent.com/online-service">在线支持</a> 或 <a href="https://console.cloud.tencent.com/workorder/category?level1_id=83&amp;level2_id=469&amp;source=14&amp;data_title=%E6%97%A5%E5%BF%97%E6%9C%8D%E5%8A%A1&amp;step=1">提交工单</a> 处理。</li><li>10003：桶内无相应前缀文件，请使用正确的桶、文件前缀和压缩方式</li><li>10004：文件下载失败，请稍后再试。若无法解决，请咨询 <a href="https://cloud.tencent.com/online-service">在线支持</a> 或 <a href="https://console.cloud.tencent.com/workorder/category?level1_id=83&amp;level2_id=469&amp;source=14&amp;data_title=%E6%97%A5%E5%BF%97%E6%9C%8D%E5%8A%A1&amp;step=1">提交工单</a> 处理。</li><li>10005：文件解压缩失败，请选择正确的压缩方式然后再试</li><li>10006：读取文件内容失败，请确认文件可读</li><li>10007：文件预览失败，请稍后再试。若无法解决，请咨询 <a href="https://cloud.tencent.com/online-service">在线支持</a> 或 <a href="https://console.cloud.tencent.com/workorder/category?level1_id=83&amp;level2_id=469&amp;source=14&amp;data_title=%E6%97%A5%E5%BF%97%E6%9C%8D%E5%8A%A1&amp;step=1">提交工单</a> 处理。</li></ul>
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type SearchS3RechargeInfoResponse struct {
	*tchttp.BaseResponse
	Response *SearchS3RechargeInfoResponseParams `json:"Response"`
}

func (r *SearchS3RechargeInfoResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *SearchS3RechargeInfoResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type SearchViewInfo struct {
	// <p>视图ID</p>
	ViewId *string `json:"ViewId,omitnil,omitempty" name:"ViewId"`

	// <p>视图名称</p>
	ViewName *string `json:"ViewName,omitnil,omitempty" name:"ViewName"`

	// <p>视图类型</p><p>枚举值：</p><ul><li>log： 日志主题</li><li>metric： 指标主题</li></ul>
	ViewType *string `json:"ViewType,omitnil,omitempty" name:"ViewType"`

	// <p>日志集id</p><p>视图所属日志集</p>
	LogsetId *string `json:"LogsetId,omitnil,omitempty" name:"LogsetId"`

	// <p>日志集所属地域</p><p>参数格式：ap-guangzhou</p>
	LogsetRegion *string `json:"LogsetRegion,omitnil,omitempty" name:"LogsetRegion"`

	// <p>视图日志主题信息</p>
	Topics []*ViewSearchTopic `json:"Topics,omitnil,omitempty" name:"Topics"`

	// <p>视图描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>创建时间</p><p>单位：秒级别时间戳</p>
	CreateTime *uint64 `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>更新时间</p><p>单位：秒级别时间戳</p>
	UpdateTime *uint64 `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`
}

// Predefined struct for user
type SendConsumerHeartbeatRequestParams struct {
	// 上报心跳的消费组标识
	ConsumerGroup *string `json:"ConsumerGroup,omitnil,omitempty" name:"ConsumerGroup"`

	// 上报心跳的消费者名称
	// （字母数字下划线，不允许数字、_开头， 长度小于256）
	Consumer *string `json:"Consumer,omitnil,omitempty" name:"Consumer"`

	// 日志集ID
	LogsetId *string `json:"LogsetId,omitnil,omitempty" name:"LogsetId"`

	// topic 分区信息
	TopicPartitionsInfo []*TopicPartitionInfo `json:"TopicPartitionsInfo,omitnil,omitempty" name:"TopicPartitionsInfo"`
}

type SendConsumerHeartbeatRequest struct {
	*tchttp.BaseRequest
	
	// 上报心跳的消费组标识
	ConsumerGroup *string `json:"ConsumerGroup,omitnil,omitempty" name:"ConsumerGroup"`

	// 上报心跳的消费者名称
	// （字母数字下划线，不允许数字、_开头， 长度小于256）
	Consumer *string `json:"Consumer,omitnil,omitempty" name:"Consumer"`

	// 日志集ID
	LogsetId *string `json:"LogsetId,omitnil,omitempty" name:"LogsetId"`

	// topic 分区信息
	TopicPartitionsInfo []*TopicPartitionInfo `json:"TopicPartitionsInfo,omitnil,omitempty" name:"TopicPartitionsInfo"`
}

func (r *SendConsumerHeartbeatRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *SendConsumerHeartbeatRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ConsumerGroup")
	delete(f, "Consumer")
	delete(f, "LogsetId")
	delete(f, "TopicPartitionsInfo")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "SendConsumerHeartbeatRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type SendConsumerHeartbeatResponseParams struct {
	// 日志主题对应的消费组标识
	ConsumerGroup *string `json:"ConsumerGroup,omitnil,omitempty" name:"ConsumerGroup"`

	// 分区信息
	TopicPartitionsInfo []*TopicPartitionInfo `json:"TopicPartitionsInfo,omitnil,omitempty" name:"TopicPartitionsInfo"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type SendConsumerHeartbeatResponse struct {
	*tchttp.BaseResponse
	Response *SendConsumerHeartbeatResponseParams `json:"Response"`
}

func (r *SendConsumerHeartbeatResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *SendConsumerHeartbeatResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ServiceLogConfigInfo struct {

}

type ShipperInfo struct {
	// <p>投递规则ID</p>
	ShipperId *string `json:"ShipperId,omitnil,omitempty" name:"ShipperId"`

	// <p>日志主题ID</p>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>投递的bucket地址</p>
	Bucket *string `json:"Bucket,omitnil,omitempty" name:"Bucket"`

	// <p>投递的前缀目录</p>
	Prefix *string `json:"Prefix,omitnil,omitempty" name:"Prefix"`

	// <p>投递规则的名字</p>
	ShipperName *string `json:"ShipperName,omitnil,omitempty" name:"ShipperName"`

	// <p>投递的时间间隔，单位 秒</p>
	Interval *uint64 `json:"Interval,omitnil,omitempty" name:"Interval"`

	// <p>投递的文件的最大值，单位 MB</p>
	MaxSize *uint64 `json:"MaxSize,omitnil,omitempty" name:"MaxSize"`

	// <p>是否生效</p>
	Status *bool `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>投递日志的过滤规则</p>
	FilterRules []*FilterRuleInfo `json:"FilterRules,omitnil,omitempty" name:"FilterRules"`

	// <p>投递日志的分区规则，支持strftime的时间格式表示</p>
	Partition *string `json:"Partition,omitnil,omitempty" name:"Partition"`

	// <p>投递日志的压缩配置</p>
	Compress *CompressInfo `json:"Compress,omitnil,omitempty" name:"Compress"`

	// <p>投递日志的内容格式配置</p>
	Content *ContentInfo `json:"Content,omitnil,omitempty" name:"Content"`

	// <p>投递日志的创建时间。格式：YYYY-MM-DD HH:MM:SS</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>投递文件命名配置，0：随机数命名，1：投递时间命名，默认0（随机数命名）</p>
	FilenameMode *uint64 `json:"FilenameMode,omitnil,omitempty" name:"FilenameMode"`

	// <p>投递数据范围的开始时间点</p>
	StartTime *int64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>投递数据范围的结束时间点</p>
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>历史数据投递的进度（仅当用户选择的数据内中历史数据时才有效）</p>
	Progress *float64 `json:"Progress,omitnil,omitempty" name:"Progress"`

	// <p>历史数据全部投递完成剩余的时间（仅当用户选择的数据中有历史数据时才有效）</p><p>单位：秒</p>
	RemainTime *int64 `json:"RemainTime,omitnil,omitempty" name:"RemainTime"`

	// <p>历史任务状态：<br>0：实时任务<br>1：任务准备中<br>2：任务运行中<br>3：任务运行异常<br>4：任务运行结束</p>
	HistoryStatus *int64 `json:"HistoryStatus,omitnil,omitempty" name:"HistoryStatus"`

	// <p>对象存储类型，默认值为 STANDARD。枚举值请参见<a href="https://cloud.tencent.com/document/product/436/33417"> 存储类型概述</a> 文档。<br>参考值有：<br>STANDARD：标准存储<br>STANDARD_IA：低频存储<br>ARCHIVE：归档存储<br>DEEP_ARCHIVE：深度归档存储<br>MAZ_STANDARD：标准存储（多 AZ）<br>MAZ_STANDARD_IA：低频存储（多 AZ）<br>INTELLIGENT_TIERING：智能分层存储<br>MAZ_INTELLIGENT_TIERING：智能分层存储（多 AZ）</p>
	StorageType *string `json:"StorageType,omitnil,omitempty" name:"StorageType"`

	// <p>角色访问描述名 <a href="https://cloud.tencent.com/document/product/598/19381">创建角色</a></p>
	RoleArn *string `json:"RoleArn,omitnil,omitempty" name:"RoleArn"`

	// <p>外部ID</p>
	ExternalId *string `json:"ExternalId,omitnil,omitempty" name:"ExternalId"`

	// <p>任务运行状态。支持<code>0</code>,<code>1</code>,<code>2</code></p><ul><li><code>0</code>: 停止</li><li><code>1</code>: 运行中</li><li><code>2</code>: 异常</li></ul>
	TaskStatus *uint64 `json:"TaskStatus,omitnil,omitempty" name:"TaskStatus"`

	// <p>用于生成投递到COS 的文件路径中的时间变量</p>
	TimeZone *string `json:"TimeZone,omitnil,omitempty" name:"TimeZone"`

	// <p>预过滤处理-对写入COS原始数据进行预过滤处理</p>
	DSLFilter *string `json:"DSLFilter,omitnil,omitempty" name:"DSLFilter"`
}

type ShipperTaskInfo struct {
	// 投递任务ID
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 投递信息ID
	ShipperId *string `json:"ShipperId,omitnil,omitempty" name:"ShipperId"`

	// 日志主题ID
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 本批投递的日志的开始时间戳，毫秒
	RangeStart *int64 `json:"RangeStart,omitnil,omitempty" name:"RangeStart"`

	// 本批投递的日志的结束时间戳， 毫秒
	RangeEnd *int64 `json:"RangeEnd,omitnil,omitempty" name:"RangeEnd"`

	// 本次投递任务的开始时间戳， 毫秒
	StartTime *int64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 本次投递任务的结束时间戳， 毫秒
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 本次投递的结果。"success"，"running"，"failed"
	// 
	// - success：任务成功。
	// - running：任务处理中。
	// - failed：任务失败。
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// 结果的详细信息
	Message *string `json:"Message,omitnil,omitempty" name:"Message"`
}

type SourceTopicConfig struct {
	// <p>日志主题筛选方式。</p><p>枚举值：</p><ul><li>1： 静态选择</li></ul>
	TopicFilterType *uint64 `json:"TopicFilterType,omitnil,omitempty" name:"TopicFilterType"`

	// <p>源日志集id</p>
	LogsetId *string `json:"LogsetId,omitnil,omitempty" name:"LogsetId"`

	// <p>源日志主题列表</p><p>TopicFilterType=1时必填</p>
	Topics []*SourceTopicInfo `json:"Topics,omitnil,omitempty" name:"Topics"`
}

type SourceTopicInfo struct {
	// <p>日志主题id</p>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`
}

// Predefined struct for user
type SplitPartitionRequestParams struct {
	// 日志主题Id
	// - 通过[获取日志主题列表](https://cloud.tencent.com/document/product/614/56454)获取日志主题Id。
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 待分裂分区Id
	// - 通过[获取分区列表](https://cloud.tencent.com/document/product/614/56470)获取待分裂分区Id。
	PartitionId *int64 `json:"PartitionId,omitnil,omitempty" name:"PartitionId"`

	// 分区切分的哈希key的位置，只在Number=2时有意义
	SplitKey *string `json:"SplitKey,omitnil,omitempty" name:"SplitKey"`

	// 分区分裂个数(可选)，默认等于2
	Number *int64 `json:"Number,omitnil,omitempty" name:"Number"`
}

type SplitPartitionRequest struct {
	*tchttp.BaseRequest
	
	// 日志主题Id
	// - 通过[获取日志主题列表](https://cloud.tencent.com/document/product/614/56454)获取日志主题Id。
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 待分裂分区Id
	// - 通过[获取分区列表](https://cloud.tencent.com/document/product/614/56470)获取待分裂分区Id。
	PartitionId *int64 `json:"PartitionId,omitnil,omitempty" name:"PartitionId"`

	// 分区切分的哈希key的位置，只在Number=2时有意义
	SplitKey *string `json:"SplitKey,omitnil,omitempty" name:"SplitKey"`

	// 分区分裂个数(可选)，默认等于2
	Number *int64 `json:"Number,omitnil,omitempty" name:"Number"`
}

func (r *SplitPartitionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *SplitPartitionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TopicId")
	delete(f, "PartitionId")
	delete(f, "SplitKey")
	delete(f, "Number")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "SplitPartitionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type SplitPartitionResponseParams struct {
	// 分裂结果集
	Partitions []*PartitionInfo `json:"Partitions,omitnil,omitempty" name:"Partitions"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type SplitPartitionResponse struct {
	*tchttp.BaseResponse
	Response *SplitPartitionResponseParams `json:"Response"`
}

func (r *SplitPartitionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *SplitPartitionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type SplunkDeliverInfo struct {
	// <p>任务id</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>任务名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>用户id</p>
	Uin *uint64 `json:"Uin,omitnil,omitempty" name:"Uin"`

	// <p>日志主题id</p>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>任务状态；1.运行中；2:暂停；3：异常</p>
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>启用状态；0:禁用；1:启用</p>
	Enable *int64 `json:"Enable,omitnil,omitempty" name:"Enable"`

	// <p>创建时间；单位：秒</p>
	CreateTime *uint64 `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>更新时间；单位：秒</p>
	UpdateTime *uint64 `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// <p>splunk投递任务-目标配置</p>
	NetInfo *NetInfo `json:"NetInfo,omitnil,omitempty" name:"NetInfo"`

	// <p>splunk投递任务元信息</p>
	Metadata *MetadataInfo `json:"Metadata,omitnil,omitempty" name:"Metadata"`

	// <p>是否启用服务日志；1:关闭；2:开启</p>
	HasServiceLog *int64 `json:"HasServiceLog,omitnil,omitempty" name:"HasServiceLog"`

	// <p>高级配置-数据来源；</p>
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`

	// <p>高级配置-数据来源类型；</p>
	SourceType *string `json:"SourceType,omitnil,omitempty" name:"SourceType"`

	// <p>高级配置-Splunk写入的索引</p>
	Index *string `json:"Index,omitnil,omitempty" name:"Index"`

	// <p>高级配置-是否启用索引器；1-不开启；2-开启；</p>
	IndexAck *int64 `json:"IndexAck,omitnil,omitempty" name:"IndexAck"`

	// <p>高级配置-通道</p>
	Channel *string `json:"Channel,omitnil,omitempty" name:"Channel"`

	// <p>预过滤处理-对写入 Splunk 原始数据进行预过滤处理语句</p>
	DSLFilter *string `json:"DSLFilter,omitnil,omitempty" name:"DSLFilter"`

	// <p>高级配置-跨账户投递参数</p>
	ExternalRole *ExternalRole `json:"ExternalRole,omitnil,omitempty" name:"ExternalRole"`
}

type Tag struct {
	// 标签键
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 标签值
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

type TargetTopicConfig struct {
	// <p>目标账号类型。</p><p>枚举值：</p><ul><li>1： 当前主账号</li><li>2： 其他主账号</li></ul>
	AccountType *uint64 `json:"AccountType,omitnil,omitempty" name:"AccountType"`

	// <p>目标地域</p><p>参数格式：ap-guangzhou</p>
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// <p>目标日志集id</p>
	LogsetId *string `json:"LogsetId,omitnil,omitempty" name:"LogsetId"`

	// <p>目标日志主题id</p>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>角色ARN</p><p>AccountType=2时必填</p>
	RoleArn *string `json:"RoleArn,omitnil,omitempty" name:"RoleArn"`

	// <p>外部ID</p><p>AccountType=2时必填</p>
	ExternalId *string `json:"ExternalId,omitnil,omitempty" name:"ExternalId"`
}

type ToolCall struct {
	// <p>工具调用id</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>工具调用类型，当前只支持function</p>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>具体的function调用</p>
	Function *ToolCallFunction `json:"Function,omitnil,omitempty" name:"Function"`

	// <p>索引值</p>
	Index *uint64 `json:"Index,omitnil,omitempty" name:"Index"`

	// <p>模型返回的思考签名，执行工具后需在后续请求中原样回传</p>
	ThoughtSignature *string `json:"ThoughtSignature,omitnil,omitempty" name:"ThoughtSignature"`
}

type ToolCallFunction struct {
	// <p>Function名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Function参数，一般为json字符串</p>
	Arguments *string `json:"Arguments,omitnil,omitempty" name:"Arguments"`
}

type TopicExtendInfo struct {
	// 日志主题免鉴权配置信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	AnonymousAccess *AnonymousInfo `json:"AnonymousAccess,omitnil,omitempty" name:"AnonymousAccess"`
}

type TopicIdAndRegion struct {
	// 日志主题id
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 日志主题id所在的地域id。
	// 
	// id,地域,简称信息如下：
	// - 1,   广州,ap-guangzhou
	// - 4,   上海,ap-shanghai
	// - 5,   中国香港,ap-hongkong
	// - 7,   上海金融,ap-shanghai-fsi
	// - 8,   北京,ap-beijing
	// - 9,   新加坡,ap-singapore
	// - 11,  深圳金融,ap-shenzhen-fsi
	// - 15,  硅谷,na-siliconvalley
	// - 16,  成都,ap-chengdu
	// - 17,  法兰克福,eu-frankfurt
	// - 18,  首尔,ap-seoul
	// - 19,  重庆,ap-chongqing
	// - 22,  弗吉尼亚,na-ashburn
	// - 23,  曼谷,ap-bangkok
	// - 25,  东京,ap-tokyo
	// - 33,  南京,ap-nanjing
	// - 46,  北京金融,ap-beijing-fsi
	// - 72,  雅加达,ap-jakarta
	// - 74,  圣保罗,sa-saopaulo
	RegionId *uint64 `json:"RegionId,omitnil,omitempty" name:"RegionId"`
}

type TopicInfo struct {
	// <p>日志集ID</p>
	LogsetId *string `json:"LogsetId,omitnil,omitempty" name:"LogsetId"`

	// <p>主题ID</p>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>主题名称</p>
	TopicName *string `json:"TopicName,omitnil,omitempty" name:"TopicName"`

	// <p>主题分区个数</p>
	PartitionCount *int64 `json:"PartitionCount,omitnil,omitempty" name:"PartitionCount"`

	// <p>主题是否开启索引（主题类型需为日志主题）</p>
	Index *bool `json:"Index,omitnil,omitempty" name:"Index"`

	// <p>AssumerUin非空则表示创建该日志主题的服务方Uin</p>
	AssumerUin *uint64 `json:"AssumerUin,omitnil,omitempty" name:"AssumerUin"`

	// <p>云产品标识，主题由其它云产品创建时，该字段会显示云产品名称，例如CDN、TKE</p>
	AssumerName *string `json:"AssumerName,omitnil,omitempty" name:"AssumerName"`

	// <p>创建时间。格式：yyyy-MM-dd HH:mm:ss</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>主题是否开启采集，true：开启采集；false：关闭采集。<br>创建日志主题时默认开启，可通过SDK调用ModifyTopic修改此字段。<br>控制台目前不支持修改此参数。</p>
	Status *bool `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>主题绑定的标签信息</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>RoleName非空则表示创建该日志主题的服务方使用的角色</p>
	RoleName *string `json:"RoleName,omitnil,omitempty" name:"RoleName"`

	// <p>该主题是否开启自动分裂</p>
	AutoSplit *bool `json:"AutoSplit,omitnil,omitempty" name:"AutoSplit"`

	// <p>若开启自动分裂的话，该主题能够允许的最大分区数</p>
	MaxSplitPartitions *int64 `json:"MaxSplitPartitions,omitnil,omitempty" name:"MaxSplitPartitions"`

	// <p>主题的存储类型</p><ul><li>hot: 标准存储</li><li>cold: 低频存储</li></ul>
	StorageType *string `json:"StorageType,omitnil,omitempty" name:"StorageType"`

	// <p>生命周期，单位天，可取值范围1~3600。取值为3640时代表永久保存</p>
	Period *int64 `json:"Period,omitnil,omitempty" name:"Period"`

	// <p>云产品二级标识，日志主题由其它云产品创建时，该字段会显示云产品名称及其日志类型的二级分类，例如TKE-Audit、TKE-Event。部分云产品仅有云产品标识(AssumerName)，无该字段。</p>
	SubAssumerName *string `json:"SubAssumerName,omitnil,omitempty" name:"SubAssumerName"`

	// <p>主题描述</p>
	Describes *string `json:"Describes,omitnil,omitempty" name:"Describes"`

	// <p>开启日志沉降，标准存储的生命周期， hotPeriod &lt; Period。<br>标准存储为 hotPeriod, 低频存储则为 Period-hotPeriod。（主题类型需为日志主题）<br>HotPeriod=0为没有开启日志沉降。</p>
	HotPeriod *uint64 `json:"HotPeriod,omitnil,omitempty" name:"HotPeriod"`

	// <p>kms-cls服务秘钥id</p><p>CustomKmsInfo为空时为系统默认密钥，CustomKmsInfo不为空时为用户自定义密钥</p>
	KeyId *string `json:"KeyId,omitnil,omitempty" name:"KeyId"`

	// <p>用户自定义 KMS 密钥信息</p>
	CustomKmsInfo *CustomKmsInfo `json:"CustomKmsInfo,omitnil,omitempty" name:"CustomKmsInfo"`

	// <p>主题类型。</p><ul><li>0: 日志主题 </li><li>1: 指标主题</li></ul>
	BizType *uint64 `json:"BizType,omitnil,omitempty" name:"BizType"`

	// <p>免鉴权开关。 false：关闭； true：开启。<br>开启后将支持指定操作匿名访问该日志主题。详情请参见<a href="https://cloud.tencent.com/document/product/614/41035">日志主题</a>。</p>
	IsWebTracking *bool `json:"IsWebTracking,omitnil,omitempty" name:"IsWebTracking"`

	// <p>日志主题扩展信息</p>
	Extends *TopicExtendInfo `json:"Extends,omitnil,omitempty" name:"Extends"`

	// <p>异步迁移任务ID</p>
	TopicAsyncTaskID *string `json:"TopicAsyncTaskID,omitnil,omitempty" name:"TopicAsyncTaskID"`

	// <p>异步迁移状态</p><ul><li>1：进行中</li><li>2：已完成</li><li>3：失败</li><li>4：已取消</li></ul>
	MigrationStatus *uint64 `json:"MigrationStatus,omitnil,omitempty" name:"MigrationStatus"`

	// <p>异步迁移完成后，预计生效日期<br>时间格式：yyyy-MM-dd HH:mm:ss</p>
	EffectiveDate *string `json:"EffectiveDate,omitnil,omitempty" name:"EffectiveDate"`

	// <p>IsSourceFrom 开启记录公网来源ip和服务端接收时间</p>
	IsSourceFrom *bool `json:"IsSourceFrom,omitnil,omitempty" name:"IsSourceFrom"`

	// <p>当前计费模式</p><p>枚举值：</p><ul><li>0： 按使用功能计费</li><li>1： 按原始日志量计费（目前仅面向少部分客户支持）</li></ul>
	BillingMode *uint64 `json:"BillingMode,omitnil,omitempty" name:"BillingMode"`

	// <p>如果有异步任务，任务成功后的新计费模式</p><p>枚举值：</p><ul><li>0： 按使用功能计费</li><li>1： 按原始日志量计费（目前仅面向少部分客户支持）</li></ul>
	NewBillingMode *uint64 `json:"NewBillingMode,omitnil,omitempty" name:"NewBillingMode"`

	// <p>是否开启查询记录日志</p>
	EnableClsAuditLog *bool `json:"EnableClsAuditLog,omitnil,omitempty" name:"EnableClsAuditLog"`
}

type TopicPartitionInfo struct {
	// 日志主题ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	TopicID *string `json:"TopicID,omitnil,omitempty" name:"TopicID"`

	// 分区id列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	Partitions []*uint64 `json:"Partitions,omitnil,omitempty" name:"Partitions"`
}

type TopicPartitionOffsetInfo struct {
	// 日志主题id
	// 注意：此字段可能返回 null，表示取不到有效值。
	TopicID *string `json:"TopicID,omitnil,omitempty" name:"TopicID"`

	// 分区点位信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	PartitionOffsets []*PartitionOffsetInfo `json:"PartitionOffsets,omitnil,omitempty" name:"PartitionOffsets"`
}

type TopologyEdge struct {
	// <p>源实体 ID</p>
	SrcEntityId *string `json:"SrcEntityId,omitnil,omitempty" name:"SrcEntityId"`

	// <p>目的实体 ID</p>
	DstEntityId *string `json:"DstEntityId,omitnil,omitempty" name:"DstEntityId"`

	// <p>关系类型：contains / same_as / calls</p><p>枚举值：</p><ul><li>contains： 包含关系，A 包含 B</li><li>same_as： 等价关系，A 等价 B</li><li>calls： 调用关系， A 调用 B</li></ul><p>默认值：-</p>
	RelationType *string `json:"RelationType,omitnil,omitempty" name:"RelationType"`
}

type TopologyNode struct {
	// <p>实体 ID</p>
	EntityId *string `json:"EntityId,omitnil,omitempty" name:"EntityId"`

	// <p>实体名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>实体所属域</p>
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// <p>实体所在产品</p>
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// <p>实体类型</p>
	EntityClassName *string `json:"EntityClassName,omitnil,omitempty" name:"EntityClassName"`

	// <p>距离中心节点深度</p>
	Depth *int64 `json:"Depth,omitnil,omitempty" name:"Depth"`
}

// Predefined struct for user
type UploadLogRequestParams struct {
	// 日志主题id
	// - 通过[获取日志主题列表](https://cloud.tencent.com/document/product/614/56454)获取日志主题Id。
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 该参数已废弃，请勿使用
	//
	// Deprecated: HashKey is deprecated.
	HashKey *string `json:"HashKey,omitnil,omitempty" name:"HashKey"`

	// 压缩方法，目前支持
	// - lz4
	// - zstd
	CompressType *string `json:"CompressType,omitnil,omitempty" name:"CompressType"`
}

type UploadLogRequest struct {
	*tchttp.BaseRequest
	
	// 日志主题id
	// - 通过[获取日志主题列表](https://cloud.tencent.com/document/product/614/56454)获取日志主题Id。
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 该参数已废弃，请勿使用
	HashKey *string `json:"HashKey,omitnil,omitempty" name:"HashKey"`

	// 压缩方法，目前支持
	// - lz4
	// - zstd
	CompressType *string `json:"CompressType,omitnil,omitempty" name:"CompressType"`
}

func (r *UploadLogRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UploadLogRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TopicId")
	delete(f, "HashKey")
	delete(f, "CompressType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UploadLogRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UploadLogResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UploadLogResponse struct {
	*tchttp.BaseResponse
	Response *UploadLogResponseParams `json:"Response"`
}

func (r *UploadLogResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UploadLogResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type UserKafkaMeta struct {
	// 用户kafka version
	// 支持如下版本：
	//   - 0.10.2.0
	//   - 1.0.0
	//   - 2.0.0
	//   - 2.2.0
	//   - 2.4.0
	//   - 2.6.0
	//   - 2.7.0
	//   - 2.8.0
	//   - 3.0.0
	//   - 3.2.0
	KafkaVersion *string `json:"KafkaVersion,omitnil,omitempty" name:"KafkaVersion"`
}

type ValueInfo struct {
	// 字段类型，支持的类型有：long、text、double、json
	// 注意：json 类型目前仅部分用户或日志主题支持，如需使用请联系我们开启功能白名单
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 字段的分词符，其中的每个字符代表一个分词符；
	// 仅支持英文符号、\n\t\r及转义符\；
	// long及double类型字段需为空；
	// 注意：\n\t\r本身已被转义，直接使用双引号包裹即可作为入参，无需再次转义。使用API Explorer进行调试时请使用JSON参数输入方式，以避免\n\t\r被重复转义
	Tokenizer *string `json:"Tokenizer,omitnil,omitempty" name:"Tokenizer"`

	// 字段是否开启分析功能
	SqlFlag *bool `json:"SqlFlag,omitnil,omitempty" name:"SqlFlag"`

	// 是否包含中文，long及double类型字段需为false
	ContainZH *bool `json:"ContainZH,omitnil,omitempty" name:"ContainZH"`

	// 字段别名
	Alias *string `json:"Alias,omitnil,omitempty" name:"Alias"`

	// 仅为子节点开启索引，本字段不开启。
	// 注意：仅json类型字段可配置该参数
	OpenIndexForChildOnly *bool `json:"OpenIndexForChildOnly,omitnil,omitempty" name:"OpenIndexForChildOnly"`

	// json子节点列表
	// 注意：仅json类型字段可配置该参数
	ChildNode []*KeyValueInfo `json:"ChildNode,omitnil,omitempty" name:"ChildNode"`
}

type ViewSearchTopic struct {
	// <p>日志集与主题所属地域</p><p>参数格式：ap-guangzhou</p><p>同一查询视图内，包含的各个主题需为相同地域</p>
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// <p>日志集id</p>
	LogsetId *string `json:"LogsetId,omitnil,omitempty" name:"LogsetId"`

	// <p>日志主题id</p>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`
}

type WebCallback struct {
	// 回调的类型。可选值：
	// - Http(自定义接口回调)
	// - WeCom(企业微信)
	// - DingTalk(钉钉)
	// - Lark(飞书)
	CallbackType *string `json:"CallbackType,omitnil,omitempty" name:"CallbackType"`

	// 回调地址，最大支持1024个字节。
	// 也可使用WebCallbackId引用集成配置中的URL，此时该字段请填写为空字符串。
	Url *string `json:"Url,omitnil,omitempty" name:"Url"`

	// 集成配置ID。-通过[获取告警渠道回调配置列表](https://cloud.tencent.com/document/product/614/115229)获取集成配置ID
	WebCallbackId *string `json:"WebCallbackId,omitnil,omitempty" name:"WebCallbackId"`

	// 回调方法。可选值：
	// - POST（默认值）
	// - PUT
	// 
	// 注意：
	// - 参数CallbackType为Http时为必选，其它回调方式无需填写。
	Method *string `json:"Method,omitnil,omitempty" name:"Method"`

	// 通知内容模板ID，使用Default-zh引用默认模板（中文），使用Default-en引用DefaultTemplate(English)。
	NoticeContentId *string `json:"NoticeContentId,omitnil,omitempty" name:"NoticeContentId"`

	// 提醒类型。
	// 
	// 0：不提醒；1：指定人；2：所有人
	RemindType *uint64 `json:"RemindType,omitnil,omitempty" name:"RemindType"`

	// 电话列表。
	Mobiles []*string `json:"Mobiles,omitnil,omitempty" name:"Mobiles"`

	// 用户ID列表。
	UserIds []*string `json:"UserIds,omitnil,omitempty" name:"UserIds"`

	// 该参数已废弃，请使用NoticeContentId。
	//
	// Deprecated: Headers is deprecated.
	Headers []*string `json:"Headers,omitnil,omitempty" name:"Headers"`

	// 该参数已废弃，请使用NoticeContentId。
	// 注意：此字段可能返回 null，表示取不到有效值。
	//
	// Deprecated: Body is deprecated.
	Body *string `json:"Body,omitnil,omitempty" name:"Body"`

	// 序号。
	// - 入参无效。
	// - 出参有效。
	Index *int64 `json:"Index,omitnil,omitempty" name:"Index"`
}

type WebCallbackInfo struct {
	// 告警渠道回调配置id。
	WebCallbackId *string `json:"WebCallbackId,omitnil,omitempty" name:"WebCallbackId"`

	// 告警渠道回调配置名称。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 渠道类型
	// 
	// WeCom:企业微信;DingTalk:钉钉;Lark:飞书;Http:自定义回调;
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 回调地址。
	Webhook *string `json:"Webhook,omitnil,omitempty" name:"Webhook"`

	// 请求方式。
	Method *string `json:"Method,omitnil,omitempty" name:"Method"`

	// 秘钥信息。
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 主账号。
	Uin *uint64 `json:"Uin,omitnil,omitempty" name:"Uin"`

	// 子账号。
	SubUin *uint64 `json:"SubUin,omitnil,omitempty" name:"SubUin"`

	// 创建时间。秒(s)级时间戳
	CreateTime *uint64 `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 更新时间。秒(s)级时间戳
	UpdateTime *uint64 `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`
}