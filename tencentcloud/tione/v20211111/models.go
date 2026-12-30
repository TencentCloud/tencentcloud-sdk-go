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

package v20211111

import (
    tcerr "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/errors"
    tchttp "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/http"
    "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/json"
)

type AccessRule struct {
	// <p>模块</p>
	Module *string `json:"Module,omitnil,omitempty" name:"Module"`

	// <p>功能权限点</p>
	ActionType []*string `json:"ActionType,omitnil,omitempty" name:"ActionType"`

	// <p>数据权限点</p>
	DataActionType []*string `json:"DataActionType,omitnil,omitempty" name:"DataActionType"`

	// <p>功能权限点名称</p>
	ActionTypeName []*string `json:"ActionTypeName,omitnil,omitempty" name:"ActionTypeName"`
}

type AdjustmentInferenceResult struct {
	// 推理状态
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// 推理错误信息
	Error *string `json:"Error,omitnil,omitempty" name:"Error"`

	// 待评测模型的回答，JSON字符串列表
	Responses []*string `json:"Responses,omitnil,omitempty" name:"Responses"`
}

type AdjustmentJudgeResult struct {
	// 当前数据集某一条数据打分状态
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// 打分各节点详情
	PipelineDetailedResults *PipelineDetailedResults `json:"PipelineDetailedResults,omitnil,omitempty" name:"PipelineDetailedResults"`

	// 打分失败的具体原因
	Error *string `json:"Error,omitnil,omitempty" name:"Error"`
}

type AggregatePublicAlgoVersion struct {
	// 用于聚合的系列名字
	// 注意：此字段可能返回 null，表示取不到有效值。
	GroupName *string `json:"GroupName,omitnil,omitempty" name:"GroupName"`

	// 算法公共版本列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	PublicAlgoVersions []*PublicAlgoVersion `json:"PublicAlgoVersions,omitnil,omitempty" name:"PublicAlgoVersions"`
}

type AggregatedMetric struct {
	// 聚合指标名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 聚合方式
	Method *string `json:"Method,omitnil,omitempty" name:"Method"`

	// 聚合指标所包含的评测指标
	DetailedMetrics []*DetailedMetric `json:"DetailedMetrics,omitnil,omitempty" name:"DetailedMetrics"`
}

type AggregatedMetricConfig struct {
	// 聚合指标配置Id
	AggregatedMetricConfigId *string `json:"AggregatedMetricConfigId,omitnil,omitempty" name:"AggregatedMetricConfigId"`

	// 聚合指标配置名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 聚合指标
	AggregatedMetrics []*AggregatedMetric `json:"AggregatedMetrics,omitnil,omitempty" name:"AggregatedMetrics"`
}

type AnnotationTaskInfo struct {
	// <p>标注任务id</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>标注任务名称</p>
	TaskName *string `json:"TaskName,omitnil,omitempty" name:"TaskName"`

	// <p>数据集id</p>
	DatasetId *string `json:"DatasetId,omitnil,omitempty" name:"DatasetId"`

	// <p>数据集名称</p>
	DatasetName *string `json:"DatasetName,omitnil,omitempty" name:"DatasetName"`

	// <p>标注场景名称</p>
	SceneName *string `json:"SceneName,omitnil,omitempty" name:"SceneName"`

	// <p>标注任务的label信息数组</p>
	LabelValueList []*LabelValue `json:"LabelValueList,omitnil,omitempty" name:"LabelValueList"`

	// <p>tag详情数组</p>
	CamTagList []*CamTag `json:"CamTagList,omitnil,omitempty" name:"CamTagList"`

	// <p>任务状态</p>
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>创建任务失败原因说明</p>
	AbnormalMsg *string `json:"AbnormalMsg,omitnil,omitempty" name:"AbnormalMsg"`

	// <p>标注任务是否正在提交</p>
	IsSubmitting *bool `json:"IsSubmitting,omitnil,omitempty" name:"IsSubmitting"`

	// <p>任务详情描述</p>
	TaskNote *string `json:"TaskNote,omitnil,omitempty" name:"TaskNote"`

	// <p>数据集版本</p>
	DataSetVersion *string `json:"DataSetVersion,omitnil,omitempty" name:"DataSetVersion"`

	// <p>已经标注的图片数量</p>
	NumAnnotated *uint64 `json:"NumAnnotated,omitnil,omitempty" name:"NumAnnotated"`

	// <p>标注的总图片数量</p>
	NumTotal *uint64 `json:"NumTotal,omitnil,omitempty" name:"NumTotal"`

	// <p>创建任务的时间戳</p>
	CreateTime *uint64 `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>Ocr Tool Type</p>
	OcrToolType *uint64 `json:"OcrToolType,omitnil,omitempty" name:"OcrToolType"`

	// <p>Ocr Text Attribute Annotate Enable</p>
	OcrTextAttributeAnnotateEnable *bool `json:"OcrTextAttributeAnnotateEnable,omitnil,omitempty" name:"OcrTextAttributeAnnotateEnable"`

	// <p>导出格式</p>
	ExportFormat *string `json:"ExportFormat,omitnil,omitempty" name:"ExportFormat"`

	// <p>提交错误说明</p>
	SubmittingErrorMsg *string `json:"SubmittingErrorMsg,omitnil,omitempty" name:"SubmittingErrorMsg"`

	// <p>ocr任务类型：1-识别。2-智能结构化</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	OcrAnnotationContentType *uint64 `json:"OcrAnnotationContentType,omitnil,omitempty" name:"OcrAnnotationContentType"`

	// <p>OCR任务：是否启用辅助标注</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	EnableAuxiliaryAnnotation *bool `json:"EnableAuxiliaryAnnotation,omitnil,omitempty" name:"EnableAuxiliaryAnnotation"`

	// <p>数据集创建者UIN</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DatasetCreator *string `json:"DatasetCreator,omitnil,omitempty" name:"DatasetCreator"`

	// <p>任务创建者UIN</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Creator *string `json:"Creator,omitnil,omitempty" name:"Creator"`

	// <p>数据集创建者名称</p>
	DatasetCreatorName *string `json:"DatasetCreatorName,omitnil,omitempty" name:"DatasetCreatorName"`

	// <p>任务创建者名称</p>
	CreatorName *string `json:"CreatorName,omitnil,omitempty" name:"CreatorName"`

	// <p>标注任务状态枚举</p><p>枚举值：</p><ul><li>CREATING： 创建中</li><li>CREATE_SUCCESS： 创建成功，可标注</li><li>CREATE_FAILED： 创建失败</li><li>SUBMITTING： 提交中</li><li>SUBMIT_SUCCESS： 提交成功，需重启才可标注</li><li>SUBMIT_FAILED： 提交失败</li><li>ABNORMAL： 数据版本异常，需删除重建（大模型场景）</li></ul>
	TaskStatus *string `json:"TaskStatus,omitnil,omitempty" name:"TaskStatus"`
}

type Attribute struct {
	// 为‘List’时属性值取Values 否则取Value
	// 注意：此字段可能返回 null，表示取不到有效值。
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 属性key
	// 注意：此字段可能返回 null，表示取不到有效值。
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 属性值
	// 注意：此字段可能返回 null，表示取不到有效值。
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`

	// 属性值列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	Values []*string `json:"Values,omitnil,omitempty" name:"Values"`
}

type AuthToken struct {
	// AuthToken 基础信息
	Base *AuthTokenBase `json:"Base,omitnil,omitempty" name:"Base"`

	// AuthToken 限流数组
	Limits []*AuthTokenLimit `json:"Limits,omitnil,omitempty" name:"Limits"`
}

type AuthTokenBase struct {
	// token 值
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`

	// token 别名
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// token 描述
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// token 创建时间
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// token状态
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// token的唯一id，与value一一对应，重置后id也会一并变化
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`
}

type AuthTokenLimit struct {
	// 限频策略：PerMinute 每分钟限频；PerDay 每日限频
	Strategy *string `json:"Strategy,omitnil,omitempty" name:"Strategy"`

	// 上限值
	Max *uint64 `json:"Max,omitnil,omitempty" name:"Max"`
}

type AuthorizationHTTPHeader struct {
	// 鉴权HTTP Header名称
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 鉴权HTTP Header值
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

type Baseline struct {
	// 基线标准ID，编辑时需要填写
	BaselineId *string `json:"BaselineId,omitnil,omitempty" name:"BaselineId"`

	// 类别/来源：SUPPLIER(供应商)、OTHERS(其他)
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`

	// 基线标准名称，不超过60个字符，仅支持中英文、数字、下划线、短横、英文句号和空格，只能以中英文、数字开头
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 类型：CAPABILITY(功能)、EFFICIENCY(性能)、QUALITY(效果)
	Category *string `json:"Category,omitnil,omitempty" name:"Category"`

	// 创建者信息
	Creator *UserBriefInfo `json:"Creator,omitnil,omitempty" name:"Creator"`

	// 负责人列表
	AdministratorList []*UserBriefInfo `json:"AdministratorList,omitnil,omitempty" name:"AdministratorList"`

	// 备注，最大长度512
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 更新时间
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// 模型名称，不超过60个字符，仅支持中英文、数字、下划线、短横、英文句号和空格，只能以中英文、数字开头
	ModelName *string `json:"ModelName,omitnil,omitempty" name:"ModelName"`

	// 供应商名称，当Source为SUPPLIER时不为空，不超过60个字符，仅支持中英文、数字、下划线、短横、英文句号和空格，只能以中英文、数字开头
	SupplierName *string `json:"SupplierName,omitnil,omitempty" name:"SupplierName"`

	// 评测任务ID
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 评测集基线指标的列表
	EvaluationSetBaselineList []*EvaluationSetBaseline `json:"EvaluationSetBaselineList,omitnil,omitempty" name:"EvaluationSetBaselineList"`

	// 创建时间
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 模型版本；历史数据允许为空
	Version *string `json:"Version,omitnil,omitempty" name:"Version"`

	// 模型卡型；历史数据允许为空
	GPUType *string `json:"GPUType,omitnil,omitempty" name:"GPUType"`

	// 配置管理中的模型 ID；与 SupplierId 同时非空表示 MANAGED，手工录入或历史数据允许为空
	EvaluationModelInfoId *string `json:"EvaluationModelInfoId,omitnil,omitempty" name:"EvaluationModelInfoId"`

	// 配置管理中的供应商 ID；与 EvaluationModelInfoId 同时非空表示 MANAGED MANAGED 时后端使用配置覆盖 SupplierName、ModelName、Version 和 GPUType
	SupplierId *string `json:"SupplierId,omitnil,omitempty" name:"SupplierId"`
}

type BaselineComparisonBrief struct {
	// 基线ID
	BaselineId *string `json:"BaselineId,omitnil,omitempty" name:"BaselineId"`

	// 基线名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 基线类别，只会是 QUALITY 或 EFFICIENCY；CAPABILITY 基线不参与对比
	Category *string `json:"Category,omitnil,omitempty" name:"Category"`

	// 基线更新时间
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`
}

type BaselineComparisonEvaluationSetOption struct {
	// 效果基线的键为 Category + EvaluationSetId，性能基线额外包含 ConfigName
	Key *ComparisonEvaluationSetKey `json:"Key,omitnil,omitempty" name:"Key"`

	// 是否为共同评测集；交集按评测类型分别计算 QUALITY 评测集在全部已选 QUALITY 基线中都存在即为共同，EFFICIENCY 同理 不做跨类型交集：已选基线可以同时含效果和性能基线，跨类型求交必然为空
	IsCommon *bool `json:"IsCommon,omitnil,omitempty" name:"IsCommon"`

	// 每个评测类型默认选中该类型下第一个共同评测集 该类型没有共同评测集时不设默认项，由前端手工选择非共同项查看已有数据
	DefaultSelected *bool `json:"DefaultSelected,omitnil,omitempty" name:"DefaultSelected"`

	// 该评测项下的可选指标，按指标名升序
	// 注意：此字段可能返回 null，表示取不到有效值。
	MetricOptions []*BaselineComparisonMetricOption `json:"MetricOptions,omitnil,omitempty" name:"MetricOptions"`
}

type BaselineComparisonMetricOption struct {
	// 指标名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 指标单位，基线对比中恒为空：基线只保存指标名、值和上下偏差 性能指标的单位按既有约定包含在指标名中，例如 "TTFT(s)"，前端从指标名读取
	Unit *string `json:"Unit,omitnil,omitempty" name:"Unit"`

	// 恒为 true：可用指标即默认选中的指标，与所在评测集是否被默认选中无关 这样用户手工切到非共同评测集时前端仍有默认指标可用
	DefaultSelected *bool `json:"DefaultSelected,omitnil,omitempty" name:"DefaultSelected"`
}

type BaselineComparisonModelSummary struct {
	// 模型身份
	Model *ComparisonModelIdentity `json:"Model,omitnil,omitempty" name:"Model"`

	// 该模型身份下的可对比基线，按更新时间降序、基线ID升序
	// 注意：此字段可能返回 null，表示取不到有效值。
	Baselines []*BaselineComparisonBrief `json:"Baselines,omitnil,omitempty" name:"Baselines"`
}

type BaselineMetric struct {
	// 基线指标名，仅支持中英文、数字、下划线、短横，只能以中英文、数字开头，最大长度256
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 指标值
	Value *float64 `json:"Value,omitnil,omitempty" name:"Value"`

	// 上偏差
	UpperDeviation *float64 `json:"UpperDeviation,omitnil,omitempty" name:"UpperDeviation"`

	// 下偏差
	LowerDeviation *float64 `json:"LowerDeviation,omitnil,omitempty" name:"LowerDeviation"`
}

type BuiltInEvaluationDataset struct {
	// 内置评测集 ID
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// 内置评测集名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 内置评测集简介
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 内置评测集样例
	Samples []*BuiltInEvaluationDatasetItem `json:"Samples,omitnil,omitempty" name:"Samples"`

	// 评测指标简介
	MetricIntros []*MetricIntro `json:"MetricIntros,omitnil,omitempty" name:"MetricIntros"`
}

type BuiltInEvaluationDatasetItem struct {
	// 内置数据集原始题目文本
	Content *string `json:"Content,omitnil,omitempty" name:"Content"`

	// 标准答案
	GT *string `json:"GT,omitnil,omitempty" name:"GT"`
}

type CBSConfig struct {
	// 存储大小
	// 注意：此字段可能返回 null，表示取不到有效值。
	VolumeSizeInGB *int64 `json:"VolumeSizeInGB,omitnil,omitempty" name:"VolumeSizeInGB"`
}

type CBSDisk struct {
	// <p>CBS 大小</p>
	VolumeSizeInGB *int64 `json:"VolumeSizeInGB,omitnil,omitempty" name:"VolumeSizeInGB"`

	// <p>CBS 类型</p>
	DiskType *string `json:"DiskType,omitnil,omitempty" name:"DiskType"`
}

type CFSConfig struct {
	// <p>cfs的实例的ID</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>存储的路径</p>
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`

	// <p>cfs的挂载类型，可选值为：STORAGE、SOURCE 分别表示存储拓展模式和数据源模式，默认为 STORAGE</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	MountType *string `json:"MountType,omitnil,omitempty" name:"MountType"`

	// <p>协议 1: NFS, 2: TURBO</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Protocol *string `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// <p>是否平台预置存储</p>
	IsPresetStorage *bool `json:"IsPresetStorage,omitnil,omitempty" name:"IsPresetStorage"`
}

type CFSTurbo struct {
	// CFSTurbo实例id
	// 注意：此字段可能返回 null，表示取不到有效值。
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// CFSTurbo路径
	// 注意：此字段可能返回 null，表示取不到有效值。
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`
}

type CVMInstanceWithSpec struct {
	// <p>CVM实例ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>CVM实例名称</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>配置项</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Spec *Spec `json:"Spec,omitnil,omitempty" name:"Spec"`

	// <p>刊例价</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Price *float64 `json:"Price,omitnil,omitempty" name:"Price"`

	// <p>无法纳管原因</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RejectedReasons []*string `json:"RejectedReasons,omitnil,omitempty" name:"RejectedReasons"`

	// <p>相关安全组ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SecurityGroupIds []*string `json:"SecurityGroupIds,omitnil,omitempty" name:"SecurityGroupIds"`

	// <p>VPC相关信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	VirtualPrivateCloud *VPCInfo `json:"VirtualPrivateCloud,omitnil,omitempty" name:"VirtualPrivateCloud"`

	// <p>系统盘信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SystemDisk *SystemDisk `json:"SystemDisk,omitnil,omitempty" name:"SystemDisk"`

	// <p>数据盘信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DataDisks []*DataDisk `json:"DataDisks,omitnil,omitempty" name:"DataDisks"`

	// <p>节点的标签信息</p>
	TagSet []*Tag `json:"TagSet,omitnil,omitempty" name:"TagSet"`

	// <p>本地盘信息</p>
	LocalDiskTypeList []*LocalDiskType `json:"LocalDiskTypeList,omitnil,omitempty" name:"LocalDiskTypeList"`

	// <p>队列ID</p>
	Quota *int64 `json:"Quota,omitnil,omitempty" name:"Quota"`
}

type CamTag struct {
	// tag键值
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// tag值
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

type CapacityProbingConfig struct {
	// 测试方式，取值为 `BY_DURATION`（按时间）或 `BY_REQUEST_COUNT`（按请求数量）
	TestMethod *string `json:"TestMethod,omitnil,omitempty" name:"TestMethod"`

	// 起始并发数
	StartConcurrency *int64 `json:"StartConcurrency,omitnil,omitempty" name:"StartConcurrency"`

	// 递增步长
	ConcurrencyIncrement *int64 `json:"ConcurrencyIncrement,omitnil,omitempty" name:"ConcurrencyIncrement"`

	// 梯度时长（秒），每个梯度持续的时间
	StepDurationInSeconds *int64 `json:"StepDurationInSeconds,omitnil,omitempty" name:"StepDurationInSeconds"`

	// 输入长度（Token 数）
	InputTokenNumber *int64 `json:"InputTokenNumber,omitnil,omitempty" name:"InputTokenNumber"`

	// 输出长度（Token 数）
	OutputTokenNumber *int64 `json:"OutputTokenNumber,omitnil,omitempty" name:"OutputTokenNumber"`

	// 预热配置
	WarmupConfig *WarmupConfig `json:"WarmupConfig,omitnil,omitempty" name:"WarmupConfig"`

	// 终止条件
	StoppingCondition *EvaluationStoppingCondition `json:"StoppingCondition,omitnil,omitempty" name:"StoppingCondition"`

	// 发送策略，`WAITING` 表示等待 worker 收到响应，`CONTINUOUS` 表示不等待持续发送
	SendingStrategy *string `json:"SendingStrategy,omitnil,omitempty" name:"SendingStrategy"`

	// 目标 TPM，单位为万 TPM，例如 20 表示 200000 TPM
	TargetTPM *float64 `json:"TargetTPM,omitnil,omitempty" name:"TargetTPM"`

	// TPM 探测比例，例如 [0.5, 0.75, 1, 1.2] 表示探测达到 50%、75%、100%、120% 目标 TPM 时的性能表现
	TPMProbeRatios []*float64 `json:"TPMProbeRatios,omitnil,omitempty" name:"TPMProbeRatios"`

	// 达到目标 TPM 后的持续压测时长（秒）
	TargetTPMInSeconds *int64 `json:"TargetTPMInSeconds,omitnil,omitempty" name:"TargetTPMInSeconds"`
}

// Predefined struct for user
type ChatCompletionRequestParams struct {
	// <p>对话的目标模型ID。<br>自行部署的开源大模型聊天：部署的模型服务组ID，形如ms-q7pfr29p。</p>
	Model *string `json:"Model,omitnil,omitempty" name:"Model"`

	// <p>输入对话历史。旧的对话在前，数组中最后一项应该为这次的问题。</p>
	Messages []*Message `json:"Messages,omitnil,omitempty" name:"Messages"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>仅当模型为自行部署的开源大模型时生效。采样随机值，默认值为0.7，取值范围[0,2]。较高的值(如0.8)将使输出更加随机，而较低的值(如0.2)将使输出更加确定。建议仅修改此参数或TopP，但不建议两者都修改。</p>
	Temperature *float64 `json:"Temperature,omitnil,omitempty" name:"Temperature"`

	// <p>仅当模型为自行部署的开源大模型时生效。核采样，默认值为1，取值范围[0,1]。指的是预先设置一个概率界限 p，然后将所有可能生成的token，根据概率大小从高到低排列，依次选取。当这些选取的token的累积概率大于或等于 p 值时停止，然后从已经选取的token中进行采样，生成下一个token。例如top_p为0.1时意味着模型只考虑累积概率为10%的token。建议仅修改此参数或Temperature，不建议两者都修改。</p>
	TopP *float64 `json:"TopP,omitnil,omitempty" name:"TopP"`

	// <p>仅当模型为自行部署的开源大模型时生效。默认 512，模型可生成内容的最长 token 数量，最大不能超过模型支持的上下文长度。</p>
	MaxTokens *int64 `json:"MaxTokens,omitnil,omitempty" name:"MaxTokens"`
}

type ChatCompletionRequest struct {
	*tchttp.BaseRequest
	
	// <p>对话的目标模型ID。<br>自行部署的开源大模型聊天：部署的模型服务组ID，形如ms-q7pfr29p。</p>
	Model *string `json:"Model,omitnil,omitempty" name:"Model"`

	// <p>输入对话历史。旧的对话在前，数组中最后一项应该为这次的问题。</p>
	Messages []*Message `json:"Messages,omitnil,omitempty" name:"Messages"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>仅当模型为自行部署的开源大模型时生效。采样随机值，默认值为0.7，取值范围[0,2]。较高的值(如0.8)将使输出更加随机，而较低的值(如0.2)将使输出更加确定。建议仅修改此参数或TopP，但不建议两者都修改。</p>
	Temperature *float64 `json:"Temperature,omitnil,omitempty" name:"Temperature"`

	// <p>仅当模型为自行部署的开源大模型时生效。核采样，默认值为1，取值范围[0,1]。指的是预先设置一个概率界限 p，然后将所有可能生成的token，根据概率大小从高到低排列，依次选取。当这些选取的token的累积概率大于或等于 p 值时停止，然后从已经选取的token中进行采样，生成下一个token。例如top_p为0.1时意味着模型只考虑累积概率为10%的token。建议仅修改此参数或Temperature，不建议两者都修改。</p>
	TopP *float64 `json:"TopP,omitnil,omitempty" name:"TopP"`

	// <p>仅当模型为自行部署的开源大模型时生效。默认 512，模型可生成内容的最长 token 数量，最大不能超过模型支持的上下文长度。</p>
	MaxTokens *int64 `json:"MaxTokens,omitnil,omitempty" name:"MaxTokens"`
}

func (r *ChatCompletionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ChatCompletionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Model")
	delete(f, "Messages")
	delete(f, "TiProjectId")
	delete(f, "Temperature")
	delete(f, "TopP")
	delete(f, "MaxTokens")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ChatCompletionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ChatCompletionResponseParams struct {
	// <p>对话的模型服务组ID</p>
	Model *string `json:"Model,omitnil,omitempty" name:"Model"`

	// <p>本次问答的答案。</p>
	Choices []*Choice `json:"Choices,omitnil,omitempty" name:"Choices"`

	// <p>会话Id。</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>token统计</p>
	Usage *Usage `json:"Usage,omitnil,omitempty" name:"Usage"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ChatCompletionResponse struct {
	*tchttp.BaseResponse
	Response *ChatCompletionResponseParams `json:"Response"`
}

func (r *ChatCompletionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ChatCompletionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type Choice struct {
	// 对话结果
	Message *Message `json:"Message,omitnil,omitempty" name:"Message"`

	// 结束理由: stop, length, content_filter, null
	FinishReason *string `json:"FinishReason,omitnil,omitempty" name:"FinishReason"`

	// 序号
	Index *int64 `json:"Index,omitnil,omitempty" name:"Index"`
}

type ClsAnonymousInfo struct {
	// 操作列表，支持 trackLog 和 realtimeProducer
	// 注意：此字段可能返回 null，表示取不到有效值。
	Operations []*string `json:"Operations,omitnil,omitempty" name:"Operations"`

	// 条件列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	Conditions []*ClsConditionInfo `json:"Conditions,omitnil,omitempty" name:"Conditions"`
}

type ClsColumn struct {
	// 列的名字
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 列的属性
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`
}

type ClsConditionInfo struct {
	// 条件属性，目前只支持 VpcID
	Attributes *string `json:"Attributes,omitnil,omitempty" name:"Attributes"`

	// 条件规则，1:等于，2:不等于
	Rule *uint64 `json:"Rule,omitnil,omitempty" name:"Rule"`

	// 对应条件属性的值
	ConditionValue *string `json:"ConditionValue,omitnil,omitempty" name:"ConditionValue"`
}

type ClsFilter struct {
	// 需要过滤的字段
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 需要过滤的值
	// 注意：此字段可能返回 null，表示取不到有效值。
	Values []*string `json:"Values,omitnil,omitempty" name:"Values"`
}

type ClsHighLightItem struct {
	// 高亮的日志字段名称
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 高亮的关键词
	// 注意：此字段可能返回 null，表示取不到有效值。
	Values []*string `json:"Values,omitnil,omitempty" name:"Values"`
}

type ClsHistogramInfo struct {
	// 统计周期内的日志条数
	Count *int64 `json:"Count,omitnil,omitempty" name:"Count"`

	// 按 period 取整后的 unix timestamp，单位毫秒
	BTime *int64 `json:"BTime,omitnil,omitempty" name:"BTime"`
}

type ClsLogInfo struct {
	// 日志时间，单位 ms
	Time *int64 `json:"Time,omitnil,omitempty" name:"Time"`

	// 日志主题 ID
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 日志主题名称
	TopicName *string `json:"TopicName,omitnil,omitempty" name:"TopicName"`

	// 日志来源 IP
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`

	// 日志文件名称
	FileName *string `json:"FileName,omitnil,omitempty" name:"FileName"`

	// 日志上报请求包的 ID
	PkgId *string `json:"PkgId,omitnil,omitempty" name:"PkgId"`

	// 请求包内日志的 ID
	PkgLogId *string `json:"PkgLogId,omitnil,omitempty" name:"PkgLogId"`

	// 符合检索条件的关键词，用于高亮
	// 注意：此字段可能返回 null，表示取不到有效值。
	HighLights []*ClsHighLightItem `json:"HighLights,omitnil,omitempty" name:"HighLights"`

	// 日志内容的 Json 序列化字符串
	LogJson *string `json:"LogJson,omitnil,omitempty" name:"LogJson"`

	// 日志来源主机名称
	HostName *string `json:"HostName,omitnil,omitempty" name:"HostName"`

	// 原始日志（仅在日志创建索引异常时有值）
	RawLog *string `json:"RawLog,omitnil,omitempty" name:"RawLog"`

	// 日志创建索引异常原因（仅在日志创建索引异常时有值）
	IndexStatus *string `json:"IndexStatus,omitnil,omitempty" name:"IndexStatus"`
}

type ClsLogItem struct {
	// 日志 Key
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 日志 Value
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

type ClsLogItems struct {
	// 分析结果返回的 KV 数据对
	// 注意：此字段可能返回 null，表示取不到有效值。
	Data []*ClsLogItem `json:"Data,omitnil,omitempty" name:"Data"`
}

type ClsLogsetInfo struct {
	// 日志集 ID
	LogsetId *string `json:"LogsetId,omitnil,omitempty" name:"LogsetId"`

	// 日志集名称
	LogsetName *string `json:"LogsetName,omitnil,omitempty" name:"LogsetName"`

	// 创建时间，格式 YYYY-MM-DD HH:MM:SS
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 非空则表示创建该日志集的服务方 Uin
	AssumerUin *uint64 `json:"AssumerUin,omitnil,omitempty" name:"AssumerUin"`

	// 云产品标识
	AssumerName *string `json:"AssumerName,omitnil,omitempty" name:"AssumerName"`

	// 日志集绑定的标签
	// 注意：此字段可能返回 null，表示取不到有效值。
	Tags []*ClsTag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// 日志集下日志主题的数目
	TopicCount *int64 `json:"TopicCount,omitnil,omitempty" name:"TopicCount"`

	// 非空则表示创建该日志集的服务方角色
	RoleName *string `json:"RoleName,omitnil,omitempty" name:"RoleName"`

	// 日志集下指标主题的数目
	MetricTopicCount *int64 `json:"MetricTopicCount,omitnil,omitempty" name:"MetricTopicCount"`
}

type ClsMultiTopicSearchInformation struct {
	// 要检索分析的日志主题 ID
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 透传上次接口返回的 Context 值
	Context *string `json:"Context,omitnil,omitempty" name:"Context"`
}

type ClsSearchLogErrors struct {
	// 日志主题 ID
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 错误信息
	ErrorMsg *string `json:"ErrorMsg,omitnil,omitempty" name:"ErrorMsg"`

	// 错误码
	ErrorCodeStr *string `json:"ErrorCodeStr,omitnil,omitempty" name:"ErrorCodeStr"`
}

type ClsSearchLogInfos struct {
	// 日志主题 ID
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 日志存储生命周期
	Period *int64 `json:"Period,omitnil,omitempty" name:"Period"`

	// 透传本次接口返回的 Context 值
	Context *string `json:"Context,omitnil,omitempty" name:"Context"`
}

type ClsSearchLogTopics struct {
	// 多日志主题检索对应的错误信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	Errors []*ClsSearchLogErrors `json:"Errors,omitnil,omitempty" name:"Errors"`

	// 多日志主题检索各日志主题信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	Infos []*ClsSearchLogInfos `json:"Infos,omitnil,omitempty" name:"Infos"`
}

type ClsTag struct {
	// 标签键
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 标签值
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

type ClsTopicExtendInfo struct {
	// 日志主题免鉴权配置信息
	AnonymousAccess *ClsAnonymousInfo `json:"AnonymousAccess,omitnil,omitempty" name:"AnonymousAccess"`
}

type ClsTopicInfo struct {
	// 日志集 ID
	LogsetId *string `json:"LogsetId,omitnil,omitempty" name:"LogsetId"`

	// 主题 ID
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 主题名称
	TopicName *string `json:"TopicName,omitnil,omitempty" name:"TopicName"`

	// 主题分区个数
	PartitionCount *int64 `json:"PartitionCount,omitnil,omitempty" name:"PartitionCount"`

	// 主题是否开启索引
	Index *bool `json:"Index,omitnil,omitempty" name:"Index"`

	// 非空则表示创建该日志主题的服务方 Uin
	AssumerUin *uint64 `json:"AssumerUin,omitnil,omitempty" name:"AssumerUin"`

	// 云产品标识
	AssumerName *string `json:"AssumerName,omitnil,omitempty" name:"AssumerName"`

	// 创建时间，格式 yyyy-MM-dd HH:mm:ss
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 主题是否开启采集
	Status *bool `json:"Status,omitnil,omitempty" name:"Status"`

	// 主题绑定的标签信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	Tags []*ClsTag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// 非空则表示创建该日志主题的服务方使用的角色
	RoleName *string `json:"RoleName,omitnil,omitempty" name:"RoleName"`

	// 该主题是否开启自动分裂
	AutoSplit *bool `json:"AutoSplit,omitnil,omitempty" name:"AutoSplit"`

	// 开启自动分裂时允许的最大分区数
	MaxSplitPartitions *int64 `json:"MaxSplitPartitions,omitnil,omitempty" name:"MaxSplitPartitions"`

	// 主题的存储类型，hot/cold
	StorageType *string `json:"StorageType,omitnil,omitempty" name:"StorageType"`

	// 生命周期，单位天
	Period *int64 `json:"Period,omitnil,omitempty" name:"Period"`

	// 云产品二级标识
	SubAssumerName *string `json:"SubAssumerName,omitnil,omitempty" name:"SubAssumerName"`

	// 主题描述
	Describes *string `json:"Describes,omitnil,omitempty" name:"Describes"`

	// 日志沉降标准存储生命周期，0 为未开启
	HotPeriod *uint64 `json:"HotPeriod,omitnil,omitempty" name:"HotPeriod"`

	// kms-cls 服务秘钥 id
	KeyId *string `json:"KeyId,omitnil,omitempty" name:"KeyId"`

	// 主题类型，0:日志主题，1:指标主题
	BizType *uint64 `json:"BizType,omitnil,omitempty" name:"BizType"`

	// 免鉴权开关
	IsWebTracking *bool `json:"IsWebTracking,omitnil,omitempty" name:"IsWebTracking"`

	// 日志主题扩展信息
	Extends *ClsTopicExtendInfo `json:"Extends,omitnil,omitempty" name:"Extends"`

	// 异步迁移任务 ID
	TopicAsyncTaskID *string `json:"TopicAsyncTaskID,omitnil,omitempty" name:"TopicAsyncTaskID"`

	// 异步迁移状态
	MigrationStatus *uint64 `json:"MigrationStatus,omitnil,omitempty" name:"MigrationStatus"`

	// 异步迁移完成后预计生效日期
	EffectiveDate *string `json:"EffectiveDate,omitnil,omitempty" name:"EffectiveDate"`

	// 是否开启记录公网来源 ip 和服务端接收时间
	IsSourceFrom *bool `json:"IsSourceFrom,omitnil,omitempty" name:"IsSourceFrom"`

	// 当前计费模式
	BillingMode *uint64 `json:"BillingMode,omitnil,omitempty" name:"BillingMode"`

	// 异步任务成功后的新计费模式
	NewBillingMode *uint64 `json:"NewBillingMode,omitnil,omitempty" name:"NewBillingMode"`
}

type ClusterRoomInfo struct {
	// <p>集群id</p>
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`

	// <p>机房id</p>
	RoomId *string `json:"RoomId,omitnil,omitempty" name:"RoomId"`

	// <p>队列id</p>
	QueueId *string `json:"QueueId,omitnil,omitempty" name:"QueueId"`

	// <p>供给说明</p>
	Supplier *string `json:"Supplier,omitnil,omitempty" name:"Supplier"`
}

type CodeRepoConfig struct {
	// 代码仓库Id
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// 代码仓下载目标地址
	TargetPath *string `json:"TargetPath,omitnil,omitempty" name:"TargetPath"`
}

type ComparisonCurrentTaskSelection struct {
	// 模型身份
	Model *ComparisonModelIdentity `json:"Model,omitnil,omitempty" name:"Model"`

	// 评测类别，QUALITY 为效果评测、EFFICIENCY 为性能评测
	Category *string `json:"Category,omitnil,omitempty" name:"Category"`

	// 评测模板ID，与模型身份、评测类别共同定位一个对比分组
	EvaluationTemplateId *string `json:"EvaluationTemplateId,omitnil,omitempty" name:"EvaluationTemplateId"`

	// 该分组使用的执行记录ID；必须落在该分组的候选执行记录里，否则报参数错误
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 必须使用 Context 为当前 TaskId 返回的值，从 0 开始
	ModelIndex *int64 `json:"ModelIndex,omitnil,omitempty" name:"ModelIndex"`
}

type ComparisonEvaluationSetKey struct {
	// 评测类别，QUALITY 为效果评测、EFFICIENCY 为性能评测
	Category *string `json:"Category,omitnil,omitempty" name:"Category"`

	// 评测项ID
	EvaluationSetId *string `json:"EvaluationSetId,omitnil,omitempty" name:"EvaluationSetId"`

	// 评测项名称，仅用于展示 同一评测项在不同历史基线中保存了不同名称时，取更新时间最新的基线中的名称
	EvaluationSetName *string `json:"EvaluationSetName,omitnil,omitempty" name:"EvaluationSetName"`

	// 压测配置名称，用于区分同一评测集下的不同压测配置 性能评测填写；效果评测恒为空。历史数据没有配置名称时为空，按空配置参与比较
	ConfigName *string `json:"ConfigName,omitnil,omitempty" name:"ConfigName"`
}

type ComparisonEvaluationSetOption struct {
	// 效果评测的键为 Category 加评测项ID，性能评测额外包含压测配置名称
	Key *ComparisonEvaluationSetKey `json:"Key,omitnil,omitempty" name:"Key"`

	// 该评测项下的可选指标
	// 注意：此字段可能返回 null，表示取不到有效值。
	MetricOptions []*ComparisonMetricOption `json:"MetricOptions,omitnil,omitempty" name:"MetricOptions"`

	// 是否为共同评测集：该评测类型下全部已选模型的 CurrentTask 都存在这个评测集键 交集按评测类型分别计算，不跨类型求交，否则混选效果和性能基线时必然为空
	IsCommon *bool `json:"IsCommon,omitnil,omitempty" name:"IsCommon"`

	// 每个评测类型默认选中该类型下第一个共同评测集 该类型没有共同评测集时不设默认项，由前端手工选择非共同项查看已有数据
	DefaultSelected *bool `json:"DefaultSelected,omitnil,omitempty" name:"DefaultSelected"`
}

type ComparisonEvaluationSetResult struct {
	// 该组指标所属的评测项
	EvaluationSet *ComparisonEvaluationSetKey `json:"EvaluationSet,omitnil,omitempty" name:"EvaluationSet"`

	// 该评测项下的指标取值
	// 注意：此字段可能返回 null，表示取不到有效值。
	Metrics []*ComparisonMetricResult `json:"Metrics,omitnil,omitempty" name:"Metrics"`
}

type ComparisonEvaluationSetSelection struct {
	// 评测项键；其中 Category 必须与执行记录的评测类别一致，否则报参数错误
	EvaluationSet *ComparisonEvaluationSetKey `json:"EvaluationSet,omitnil,omitempty" name:"EvaluationSet"`

	// 该评测项下要查询的指标名称；只返回请求指标与该评测项候选指标的交集
	// 注意：此字段可能返回 null，表示取不到有效值。
	MetricNames []*string `json:"MetricNames,omitnil,omitempty" name:"MetricNames"`
}

type ComparisonMetricOption struct {
	// 指标名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 指标单位；效果指标取落库结果里的单位，性能指标按既有约定含在指标名中，此时为空
	Unit *string `json:"Unit,omitnil,omitempty" name:"Unit"`
}

type ComparisonMetricPoint struct {
	// 该指标点来自哪条基线
	BaselineId *string `json:"BaselineId,omitnil,omitempty" name:"BaselineId"`

	// 该基线的模型身份
	Model *ComparisonModelIdentity `json:"Model,omitnil,omitempty" name:"Model"`

	// 该指标点所属的评测项
	EvaluationSet *ComparisonEvaluationSetKey `json:"EvaluationSet,omitnil,omitempty" name:"EvaluationSet"`

	// 指标名称
	MetricName *string `json:"MetricName,omitnil,omitempty" name:"MetricName"`

	// 指标值；IsInvalid 为 true 时是零值，不能当作真实值 0
	Value *float64 `json:"Value,omitnil,omitempty" name:"Value"`

	// 指标单位，基线对比中恒为空，单位按既有约定包含在 MetricName 中
	Unit *string `json:"Unit,omitnil,omitempty" name:"Unit"`

	// 值是否缺失 true: 该基线在这个评测集下没有这个指标，Value 为零值，不能当作真实值 0 false: Value 是基线中保存的真实值
	IsInvalid *bool `json:"IsInvalid,omitnil,omitempty" name:"IsInvalid"`
}

type ComparisonMetricResult struct {
	// 指标名称
	MetricName *string `json:"MetricName,omitnil,omitempty" name:"MetricName"`

	// 指标值；IsInvalid 为 true 时是零值，不能当作真实值 0
	Value *float64 `json:"Value,omitnil,omitempty" name:"Value"`

	// 指标单位；性能指标按既有约定含在指标名中，此时为空
	Unit *string `json:"Unit,omitnil,omitempty" name:"Unit"`

	// 值是否缺失 true: 请求的指标在结果中不存在，或性能结果文件缺失，Value 为零值 false: Value 是结果中的真实值
	IsInvalid *bool `json:"IsInvalid,omitnil,omitempty" name:"IsInvalid"`
}

type ComparisonModelIdentity struct {
	// 供应商名称，取基线中保存的快照，不读取配置管理中的模型当前值
	SupplierName *string `json:"SupplierName,omitnil,omitempty" name:"SupplierName"`

	// 模型名称
	ModelName *string `json:"ModelName,omitnil,omitempty" name:"ModelName"`

	// 模型版本，历史基线为空时按空值参与匹配，不与非空值合并
	Version *string `json:"Version,omitnil,omitempty" name:"Version"`

	// 模型卡型，历史基线为空时按空值参与匹配，不与非空值合并
	GPUType *string `json:"GPUType,omitnil,omitempty" name:"GPUType"`
}

type ComparisonModelTemplateSelection struct {
	// 模型身份
	Model *ComparisonModelIdentity `json:"Model,omitnil,omitempty" name:"Model"`

	// 显式选择；空列表表示该模型明确不选择任何模板
	// 注意：此字段可能返回 null，表示取不到有效值。
	EvaluationTemplateIds []*string `json:"EvaluationTemplateIds,omitnil,omitempty" name:"EvaluationTemplateIds"`
}

type ComparisonModelTemplates struct {
	// 模型身份
	Model *ComparisonModelIdentity `json:"Model,omitnil,omitempty" name:"Model"`

	// 该模型身份关联的全部评测模板
	// 注意：此字段可能返回 null，表示取不到有效值。
	Templates []*ComparisonTemplateBrief `json:"Templates,omitnil,omitempty" name:"Templates"`
}

type ComparisonTaskGroup struct {
	// 模型身份
	Model *ComparisonModelIdentity `json:"Model,omitnil,omitempty" name:"Model"`

	// 评测类别，QUALITY 为效果评测、EFFICIENCY 为性能评测
	Category *string `json:"Category,omitnil,omitempty" name:"Category"`

	// 该分组使用的评测模板
	Template *ComparisonTemplateBrief `json:"Template,omitnil,omitempty" name:"Template"`

	// 当前用于对比的执行记录；请求未指定时取该分组排序第一的执行记录
	CurrentTask *ComparisonTaskOption `json:"CurrentTask,omitnil,omitempty" name:"CurrentTask"`

	// 当前分组全部有权限、状态为 COMPLETED 的 execution 元信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	Tasks []*ComparisonTaskOption `json:"Tasks,omitnil,omitempty" name:"Tasks"`
}

type ComparisonTaskOption struct {
	// 执行记录ID
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 该执行记录所属的逻辑任务ID
	MainTaskId *string `json:"MainTaskId,omitnil,omitempty" name:"MainTaskId"`

	// 是该 TaskId 中的模型下标，从 0 开始 同一模型在不同 execution 中的下标可以不同，前端必须原样回传，不能跨 execution 复用 与其它接口响应中从 1 开始的 ModelIndex 不是同一口径
	ModelIndex *int64 `json:"ModelIndex,omitnil,omitempty" name:"ModelIndex"`

	// 该执行记录中这个下标对应的模型身份
	Model *ComparisonModelIdentity `json:"Model,omitnil,omitempty" name:"Model"`

	// 评测类别，QUALITY 为效果评测、EFFICIENCY 为性能评测
	Category *string `json:"Category,omitnil,omitempty" name:"Category"`

	// 该执行记录使用的评测模板ID
	EvaluationTemplateId *string `json:"EvaluationTemplateId,omitnil,omitempty" name:"EvaluationTemplateId"`

	// 评测模板名称快照，查不到时为空，由前端退回展示模板ID
	EvaluationTemplateName *string `json:"EvaluationTemplateName,omitnil,omitempty" name:"EvaluationTemplateName"`

	// 任务名称
	TaskName *string `json:"TaskName,omitnil,omitempty" name:"TaskName"`

	// 执行记录结束时间
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 逻辑任务内的执行序号，从 1 开始
	ExecutionSeq *int64 `json:"ExecutionSeq,omitnil,omitempty" name:"ExecutionSeq"`
}

type ComparisonTaskResult struct {
	// 执行记录ID
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 该执行记录所属的逻辑任务ID
	MainTaskId *string `json:"MainTaskId,omitnil,omitempty" name:"MainTaskId"`

	// 该执行记录中的模型下标，从 0 开始，与请求原样对应
	ModelIndex *int64 `json:"ModelIndex,omitnil,omitempty" name:"ModelIndex"`

	// 该下标对应的模型身份
	Model *ComparisonModelIdentity `json:"Model,omitnil,omitempty" name:"Model"`

	// 按评测项组织的指标结果
	// 注意：此字段可能返回 null，表示取不到有效值。
	EvaluationSetResults []*ComparisonEvaluationSetResult `json:"EvaluationSetResults,omitnil,omitempty" name:"EvaluationSetResults"`
}

type ComparisonTaskSelection struct {
	// 执行记录ID
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 必须原样使用 Context 为当前 TaskId 返回的值，不能由前端计算或跨 execution 复用 从 0 开始，与其它接口响应中从 1 开始的 ModelIndex 不是同一口径
	ModelIndex *int64 `json:"ModelIndex,omitnil,omitempty" name:"ModelIndex"`

	// 该模型要查询的评测项与指标范围
	// 注意：此字段可能返回 null，表示取不到有效值。
	EvaluationSetSelections []*ComparisonEvaluationSetSelection `json:"EvaluationSetSelections,omitnil,omitempty" name:"EvaluationSetSelections"`
}

type ComparisonTemplateBrief struct {
	// 评测模板ID
	EvaluationTemplateId *string `json:"EvaluationTemplateId,omitnil,omitempty" name:"EvaluationTemplateId"`

	// 评测模板名称，取任务创建时的名称快照；模板改名或删除后仍按创建时的名称展示
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 评测类别，QUALITY 为效果评测、EFFICIENCY 为性能评测
	Category *string `json:"Category,omitnil,omitempty" name:"Category"`
}

type ConcurrencyTestConfig struct {
	// 测试方式，取值为 `BY_DURATION`（按时间）或 `BY_REQUEST_COUNT`（按请求数量），默认 `BY_DURATION`
	TestMethod *string `json:"TestMethod,omitnil,omitempty" name:"TestMethod"`

	// 并发数
	Concurrency []*int64 `json:"Concurrency,omitnil,omitempty" name:"Concurrency"`

	// 上下文上限长度
	ContextLength *int64 `json:"ContextLength,omitnil,omitempty" name:"ContextLength"`

	// 输入长度（Token 数）
	InputTokenNumber *int64 `json:"InputTokenNumber,omitnil,omitempty" name:"InputTokenNumber"`

	// 输出长度（Token 数）
	OutputTokenNumber *int64 `json:"OutputTokenNumber,omitnil,omitempty" name:"OutputTokenNumber"`

	// 评测持续时间（秒），TestMethod 为 `BY_DURATION` 时生效
	DurationInSeconds *int64 `json:"DurationInSeconds,omitnil,omitempty" name:"DurationInSeconds"`

	// 请求数（与并发数对应），TestMethod 为 `BY_REQUEST_COUNT` 时生效
	RequestNumber []*int64 `json:"RequestNumber,omitnil,omitempty" name:"RequestNumber"`

	// 预热配置
	WarmupConfig *WarmupConfig `json:"WarmupConfig,omitnil,omitempty" name:"WarmupConfig"`

	// 终止条件
	StoppingCondition *EvaluationStoppingCondition `json:"StoppingCondition,omitnil,omitempty" name:"StoppingCondition"`

	// 发送策略，`WAITING` 表示等待 worker 收到响应，`CONTINUOUS` 表示不等待持续发送
	SendingStrategy *string `json:"SendingStrategy,omitnil,omitempty" name:"SendingStrategy"`
}

type Container struct {
	// 名字
	// 注意：此字段可能返回 null，表示取不到有效值。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// id
	// 注意：此字段可能返回 null，表示取不到有效值。
	ContainerId *string `json:"ContainerId,omitnil,omitempty" name:"ContainerId"`

	// 镜像地址
	// 注意：此字段可能返回 null，表示取不到有效值。
	Image *string `json:"Image,omitnil,omitempty" name:"Image"`

	// 容器状态
	// 注意：此字段可能返回 null，表示取不到有效值。
	Status *ContainerStatus `json:"Status,omitnil,omitempty" name:"Status"`
}

type ContainerCidrConfig struct {
	// <p>名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>容器网段列表，1-10 个，IPv4 私有地址段标准 CIDR，掩码 /16-/28</p>
	ContainerCidrList []*string `json:"ContainerCidrList,omitnil,omitempty" name:"ContainerCidrList"`

	// <p>排除 IP 列表，最多 50 条，单个 IP 或 CIDR，需落在本条容器网段内</p>
	ExcludeIpList []*string `json:"ExcludeIpList,omitnil,omitempty" name:"ExcludeIpList"`

	// <p>适用节点范围：ALL（全部节点，含后续新增）/ SPECIFIED（指定节点 IP 范围）</p>
	NodeScope *string `json:"NodeScope,omitnil,omitempty" name:"NodeScope"`

	// <p>适用节点 IP 范围，单个 IP 或 CIDR；NodeScope=SPECIFIED 时必填</p>
	NodeIpRangeList []*string `json:"NodeIpRangeList,omitnil,omitempty" name:"NodeIpRangeList"`
}

type ContainerNetworkConfig struct {
	// <p>是否开启独立容器网络</p>
	Enabled *bool `json:"Enabled,omitnil,omitempty" name:"Enabled"`

	// <p>容器网段，IPv4 私有地址段标准 CIDR；开启时必填</p>
	ContainerCidr *string `json:"ContainerCidr,omitnil,omitempty" name:"ContainerCidr"`

	// <p>RDMA 网段，IPv4 私有地址段标准 CIDR</p>
	RdmaCidr *string `json:"RdmaCidr,omitnil,omitempty" name:"RdmaCidr"`

	// <p>RDMA 网卡（RDMA 设备名，如 mlx5_0）</p>
	RdmaDeviceList []*string `json:"RdmaDeviceList,omitnil,omitempty" name:"RdmaDeviceList"`

	// <p>新字段：容器网段配置列表，最多 10 条；非空时以此为准，ContainerCidr 仅为兼容旧调用方保留</p>
	ContainerCidrConfigList []*ContainerCidrConfig `json:"ContainerCidrConfigList,omitnil,omitempty" name:"ContainerCidrConfigList"`
}

type ContainerStatus struct {
	// 重启次数
	// 注意：此字段可能返回 null，表示取不到有效值。
	RestartCount *int64 `json:"RestartCount,omitnil,omitempty" name:"RestartCount"`

	// 状态
	// 注意：此字段可能返回 null，表示取不到有效值。
	State *string `json:"State,omitnil,omitempty" name:"State"`

	// 是否就绪
	// 注意：此字段可能返回 null，表示取不到有效值。
	Ready *bool `json:"Ready,omitnil,omitempty" name:"Ready"`

	// 状态原因
	// 注意：此字段可能返回 null，表示取不到有效值。
	Reason *string `json:"Reason,omitnil,omitempty" name:"Reason"`

	// 容器的错误信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	Message *string `json:"Message,omitnil,omitempty" name:"Message"`
}

type CosPathInfo struct {
	// <p>存储桶</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Bucket *string `json:"Bucket,omitnil,omitempty" name:"Bucket"`

	// <p>所在地域</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// <p>路径列表，目前只支持单个</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Paths []*string `json:"Paths,omitnil,omitempty" name:"Paths"`

	// <p>COSFS 自定义挂载参数，用于覆盖 cosfs2 默认配置。</p>
	MountParams *string `json:"MountParams,omitnil,omitempty" name:"MountParams"`

	// <p>COS 高性能桶（Rapid Bucket）所在可用区</p>
	Zone *string `json:"Zone,omitnil,omitempty" name:"Zone"`

	// <p>COS 高性能桶所在私有网络 ID</p>
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// <p>COS 高性能桶所在子网 ID</p>
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`
}

// Predefined struct for user
type CreateAggregatedMetricConfigRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 聚合指标配置
	AggregatedMetricConfig *AggregatedMetricConfig `json:"AggregatedMetricConfig,omitnil,omitempty" name:"AggregatedMetricConfig"`
}

type CreateAggregatedMetricConfigRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 聚合指标配置
	AggregatedMetricConfig *AggregatedMetricConfig `json:"AggregatedMetricConfig,omitnil,omitempty" name:"AggregatedMetricConfig"`
}

func (r *CreateAggregatedMetricConfigRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateAggregatedMetricConfigRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "AggregatedMetricConfig")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateAggregatedMetricConfigRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateAggregatedMetricConfigResponseParams struct {
	// 聚合指标配置ID
	AggregatedMetricConfigId *string `json:"AggregatedMetricConfigId,omitnil,omitempty" name:"AggregatedMetricConfigId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateAggregatedMetricConfigResponse struct {
	*tchttp.BaseResponse
	Response *CreateAggregatedMetricConfigResponseParams `json:"Response"`
}

func (r *CreateAggregatedMetricConfigResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateAggregatedMetricConfigResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateBaselineRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>基线标准</p>
	Baseline *Baseline `json:"Baseline,omitnil,omitempty" name:"Baseline"`
}

type CreateBaselineRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>基线标准</p>
	Baseline *Baseline `json:"Baseline,omitnil,omitempty" name:"Baseline"`
}

func (r *CreateBaselineRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateBaselineRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "Baseline")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateBaselineRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateBaselineResponseParams struct {
	// <p>基线标准ID</p>
	BaselineId *string `json:"BaselineId,omitnil,omitempty" name:"BaselineId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateBaselineResponse struct {
	*tchttp.BaseResponse
	Response *CreateBaselineResponseParams `json:"Response"`
}

func (r *CreateBaselineResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateBaselineResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateBillingInstanceSemiCheckTaskRequestParams struct {
	// 资源组id
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 计费类型
	ChargeType *string `json:"ChargeType,omitnil,omitempty" name:"ChargeType"`

	// cvm实例id
	CVMInstanceIds []*string `json:"CVMInstanceIds,omitnil,omitempty" name:"CVMInstanceIds"`
}

type CreateBillingInstanceSemiCheckTaskRequest struct {
	*tchttp.BaseRequest
	
	// 资源组id
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 计费类型
	ChargeType *string `json:"ChargeType,omitnil,omitempty" name:"ChargeType"`

	// cvm实例id
	CVMInstanceIds []*string `json:"CVMInstanceIds,omitnil,omitempty" name:"CVMInstanceIds"`
}

func (r *CreateBillingInstanceSemiCheckTaskRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateBillingInstanceSemiCheckTaskRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ResourceGroupId")
	delete(f, "TiProjectId")
	delete(f, "ChargeType")
	delete(f, "CVMInstanceIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateBillingInstanceSemiCheckTaskRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateBillingInstanceSemiCheckTaskResponseParams struct {
	// 任务id
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateBillingInstanceSemiCheckTaskResponse struct {
	*tchttp.BaseResponse
	Response *CreateBillingInstanceSemiCheckTaskResponseParams `json:"Response"`
}

func (r *CreateBillingInstanceSemiCheckTaskResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateBillingInstanceSemiCheckTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateBillingPostpaidSWInstancesRequestParams struct {
	// 资源组ID
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 纳管的CVM节点列表
	CVMInstanceIds []*string `json:"CVMInstanceIds,omitnil,omitempty" name:"CVMInstanceIds"`

	// 第三方节点
	ExternalNodes []*ExternalNode `json:"ExternalNodes,omitnil,omitempty" name:"ExternalNodes"`

	// 竞价资源购买节点
	SpotPaidNodes []*SpotPaidNode `json:"SpotPaidNodes,omitnil,omitempty" name:"SpotPaidNodes"`
}

type CreateBillingPostpaidSWInstancesRequest struct {
	*tchttp.BaseRequest
	
	// 资源组ID
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 纳管的CVM节点列表
	CVMInstanceIds []*string `json:"CVMInstanceIds,omitnil,omitempty" name:"CVMInstanceIds"`

	// 第三方节点
	ExternalNodes []*ExternalNode `json:"ExternalNodes,omitnil,omitempty" name:"ExternalNodes"`

	// 竞价资源购买节点
	SpotPaidNodes []*SpotPaidNode `json:"SpotPaidNodes,omitnil,omitempty" name:"SpotPaidNodes"`
}

func (r *CreateBillingPostpaidSWInstancesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateBillingPostpaidSWInstancesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ResourceGroupId")
	delete(f, "TiProjectId")
	delete(f, "CVMInstanceIds")
	delete(f, "ExternalNodes")
	delete(f, "SpotPaidNodes")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateBillingPostpaidSWInstancesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateBillingPostpaidSWInstancesResponseParams struct {
	// 纳管失败的节点列表
	FailedCVMInstances []*FailedPostpaidSWInstance `json:"FailedCVMInstances,omitnil,omitempty" name:"FailedCVMInstances"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateBillingPostpaidSWInstancesResponse struct {
	*tchttp.BaseResponse
	Response *CreateBillingPostpaidSWInstancesResponseParams `json:"Response"`
}

func (r *CreateBillingPostpaidSWInstancesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateBillingPostpaidSWInstancesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateBillingResourceGroupRequestParams struct {
	// <p>资源组名称<br>注意：此字段仅支持英文、数字、下划线 _、短横 -，只能以英文、数字开头，长度为60个字<br>注意：此字段相同地域相同资源组类型下不可同名。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>资源组类型;<br>枚举值:<br>空: 通用, TRAIN: 训练, INFERENCE: 推理</p>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>资源组标签列表<br>注意：此字段从腾讯云标签服务获取。</p>
	TagSet []*Tag `json:"TagSet,omitnil,omitempty" name:"TagSet"`

	// <p>纳管资源组类型，可填空、NORMAL、SW</p>
	SWType *string `json:"SWType,omitnil,omitempty" name:"SWType"`

	// <p>调度策略</p>
	ScheduleStrategy *string `json:"ScheduleStrategy,omitnil,omitempty" name:"ScheduleStrategy"`

	// <p>是否限制GPU按比例申请资源</p>
	GpuPackageEnabled *bool `json:"GpuPackageEnabled,omitnil,omitempty" name:"GpuPackageEnabled"`

	// <p>资源组负责人</p>
	SupervisorUins []*string `json:"SupervisorUins,omitnil,omitempty" name:"SupervisorUins"`

	// <p>资源出借范围</p>
	ResourceLendingScopes []*string `json:"ResourceLendingScopes,omitnil,omitempty" name:"ResourceLendingScopes"`

	// <p>是否热备资源组</p>
	IsHotBackupResourceGroup *bool `json:"IsHotBackupResourceGroup,omitnil,omitempty" name:"IsHotBackupResourceGroup"`

	// <p>需要关联的工作空间ID列表</p>
	AttachedWorkspaceIds []*string `json:"AttachedWorkspaceIds,omitnil,omitempty" name:"AttachedWorkspaceIds"`

	// <p>是否启用空间编辑, true-启用，false-禁用</p>
	SpaceEditEnabled *bool `json:"SpaceEditEnabled,omitnil,omitempty" name:"SpaceEditEnabled"`

	// <p>第三方资源组关联的VpcId</p>
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// <p>第三方资源组关联的子网ID</p>
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`

	// <p>资源组节点来源类型</p><p>枚举值：</p><ul><li>TIDE： 潮汐</li><li>EXCLUSIVE： 独占</li></ul>
	ResourceMode *string `json:"ResourceMode,omitnil,omitempty" name:"ResourceMode"`

	// <p>调度策略模式：form=表单模式，json=JSON模式；不传默认 json</p><p>枚举值：</p><ul><li>form： 表单模式</li><li>json： JSON模式</li></ul>
	ScheduleStrategyMode *string `json:"ScheduleStrategyMode,omitnil,omitempty" name:"ScheduleStrategyMode"`

	// <p>表单模式调度策略参数</p>
	ScheduleStrategyForm *ScheduleStrategyForm `json:"ScheduleStrategyForm,omitnil,omitempty" name:"ScheduleStrategyForm"`
}

type CreateBillingResourceGroupRequest struct {
	*tchttp.BaseRequest
	
	// <p>资源组名称<br>注意：此字段仅支持英文、数字、下划线 _、短横 -，只能以英文、数字开头，长度为60个字<br>注意：此字段相同地域相同资源组类型下不可同名。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>资源组类型;<br>枚举值:<br>空: 通用, TRAIN: 训练, INFERENCE: 推理</p>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>资源组标签列表<br>注意：此字段从腾讯云标签服务获取。</p>
	TagSet []*Tag `json:"TagSet,omitnil,omitempty" name:"TagSet"`

	// <p>纳管资源组类型，可填空、NORMAL、SW</p>
	SWType *string `json:"SWType,omitnil,omitempty" name:"SWType"`

	// <p>调度策略</p>
	ScheduleStrategy *string `json:"ScheduleStrategy,omitnil,omitempty" name:"ScheduleStrategy"`

	// <p>是否限制GPU按比例申请资源</p>
	GpuPackageEnabled *bool `json:"GpuPackageEnabled,omitnil,omitempty" name:"GpuPackageEnabled"`

	// <p>资源组负责人</p>
	SupervisorUins []*string `json:"SupervisorUins,omitnil,omitempty" name:"SupervisorUins"`

	// <p>资源出借范围</p>
	ResourceLendingScopes []*string `json:"ResourceLendingScopes,omitnil,omitempty" name:"ResourceLendingScopes"`

	// <p>是否热备资源组</p>
	IsHotBackupResourceGroup *bool `json:"IsHotBackupResourceGroup,omitnil,omitempty" name:"IsHotBackupResourceGroup"`

	// <p>需要关联的工作空间ID列表</p>
	AttachedWorkspaceIds []*string `json:"AttachedWorkspaceIds,omitnil,omitempty" name:"AttachedWorkspaceIds"`

	// <p>是否启用空间编辑, true-启用，false-禁用</p>
	SpaceEditEnabled *bool `json:"SpaceEditEnabled,omitnil,omitempty" name:"SpaceEditEnabled"`

	// <p>第三方资源组关联的VpcId</p>
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// <p>第三方资源组关联的子网ID</p>
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`

	// <p>资源组节点来源类型</p><p>枚举值：</p><ul><li>TIDE： 潮汐</li><li>EXCLUSIVE： 独占</li></ul>
	ResourceMode *string `json:"ResourceMode,omitnil,omitempty" name:"ResourceMode"`

	// <p>调度策略模式：form=表单模式，json=JSON模式；不传默认 json</p><p>枚举值：</p><ul><li>form： 表单模式</li><li>json： JSON模式</li></ul>
	ScheduleStrategyMode *string `json:"ScheduleStrategyMode,omitnil,omitempty" name:"ScheduleStrategyMode"`

	// <p>表单模式调度策略参数</p>
	ScheduleStrategyForm *ScheduleStrategyForm `json:"ScheduleStrategyForm,omitnil,omitempty" name:"ScheduleStrategyForm"`
}

func (r *CreateBillingResourceGroupRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateBillingResourceGroupRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Name")
	delete(f, "TiProjectId")
	delete(f, "Type")
	delete(f, "TagSet")
	delete(f, "SWType")
	delete(f, "ScheduleStrategy")
	delete(f, "GpuPackageEnabled")
	delete(f, "SupervisorUins")
	delete(f, "ResourceLendingScopes")
	delete(f, "IsHotBackupResourceGroup")
	delete(f, "AttachedWorkspaceIds")
	delete(f, "SpaceEditEnabled")
	delete(f, "VpcId")
	delete(f, "SubnetId")
	delete(f, "ResourceMode")
	delete(f, "ScheduleStrategyMode")
	delete(f, "ScheduleStrategyForm")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateBillingResourceGroupRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateBillingResourceGroupResponseParams struct {
	// <p>资源组id;</p>
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateBillingResourceGroupResponse struct {
	*tchttp.BaseResponse
	Response *CreateBillingResourceGroupResponseParams `json:"Response"`
}

func (r *CreateBillingResourceGroupResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateBillingResourceGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateBillingResourceInstanceHealthCheckTaskRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

type CreateBillingResourceInstanceHealthCheckTaskRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

func (r *CreateBillingResourceInstanceHealthCheckTaskRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateBillingResourceInstanceHealthCheckTaskRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateBillingResourceInstanceHealthCheckTaskRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateBillingResourceInstanceHealthCheckTaskResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateBillingResourceInstanceHealthCheckTaskResponse struct {
	*tchttp.BaseResponse
	Response *CreateBillingResourceInstanceHealthCheckTaskResponseParams `json:"Response"`
}

func (r *CreateBillingResourceInstanceHealthCheckTaskResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateBillingResourceInstanceHealthCheckTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateBillingResourceInstanceRequestParams struct {
	// 资源组节点id
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

type CreateBillingResourceInstanceRequest struct {
	*tchttp.BaseRequest
	
	// 资源组节点id
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

func (r *CreateBillingResourceInstanceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateBillingResourceInstanceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ResourceGroupId")
	delete(f, "TiProjectId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateBillingResourceInstanceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateBillingResourceInstanceResponseParams struct {
	// 校验结果 true: 有权限 false 无权限
	// 注意：此字段可能返回 null，表示取不到有效值。
	CheckResult *bool `json:"CheckResult,omitnil,omitempty" name:"CheckResult"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateBillingResourceInstanceResponse struct {
	*tchttp.BaseResponse
	Response *CreateBillingResourceInstanceResponseParams `json:"Response"`
}

func (r *CreateBillingResourceInstanceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateBillingResourceInstanceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateDataSourceRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>数据源名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>数据源类型英文名</p>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>数据源权限，取值有RW RO</p>
	Permission *string `json:"Permission,omitnil,omitempty" name:"Permission"`

	// <p>存储实例ID</p>
	StorageId *string `json:"StorageId,omitnil,omitempty" name:"StorageId"`

	// <p>数据源挂载配置</p>
	MountConfigure *MountConfigureInfo `json:"MountConfigure,omitnil,omitempty" name:"MountConfigure"`

	// <p>标签配置</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>挂载数据源时默认填充的容器内路径</p>
	ContainerPath *string `json:"ContainerPath,omitnil,omitempty" name:"ContainerPath"`
}

type CreateDataSourceRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>数据源名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>数据源类型英文名</p>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>数据源权限，取值有RW RO</p>
	Permission *string `json:"Permission,omitnil,omitempty" name:"Permission"`

	// <p>存储实例ID</p>
	StorageId *string `json:"StorageId,omitnil,omitempty" name:"StorageId"`

	// <p>数据源挂载配置</p>
	MountConfigure *MountConfigureInfo `json:"MountConfigure,omitnil,omitempty" name:"MountConfigure"`

	// <p>标签配置</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>挂载数据源时默认填充的容器内路径</p>
	ContainerPath *string `json:"ContainerPath,omitnil,omitempty" name:"ContainerPath"`
}

func (r *CreateDataSourceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateDataSourceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "Name")
	delete(f, "Type")
	delete(f, "Permission")
	delete(f, "StorageId")
	delete(f, "MountConfigure")
	delete(f, "Tags")
	delete(f, "ContainerPath")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateDataSourceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateDataSourceResponseParams struct {
	// <p>数据源ID</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateDataSourceResponse struct {
	*tchttp.BaseResponse
	Response *CreateDataSourceResponseParams `json:"Response"`
}

func (r *CreateDataSourceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateDataSourceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateDatasetRequestParams struct {
	// <p>数据集名称，不超过60个字符，仅支持中英文、数字、下划线&quot;_&quot;、短横&quot;-&quot;，只能以中英文、数字开头</p>
	DatasetName *string `json:"DatasetName,omitnil,omitempty" name:"DatasetName"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>数据集类型</p><p>枚举值：</p><ul><li>TYPE_DATASET_IMAGE： 图片</li><li>TYPE_DATASET_LLM： 大模型</li><li>TYPE_DATASET_TABLE： 表格</li><li>TYPE_DATASET_OTHER： 其他</li></ul>
	DatasetType *string `json:"DatasetType,omitnil,omitempty" name:"DatasetType"`

	// <p>数据源cos路径</p>
	StorageDataPath *CosPathInfo `json:"StorageDataPath,omitnil,omitempty" name:"StorageDataPath"`

	// <p>数据集标签cos存储路径</p>
	StorageLabelPath *CosPathInfo `json:"StorageLabelPath,omitnil,omitempty" name:"StorageLabelPath"`

	// <p>数据集标签</p>
	DatasetTags []*Tag `json:"DatasetTags,omitnil,omitempty" name:"DatasetTags"`

	// <p>数据集标注状态</p><p>枚举值：</p><ul><li>STATUS_NON_ANNOTATED： 未标注</li><li>STATUS_ANNOTATED： 已标注</li></ul>
	AnnotationStatus *string `json:"AnnotationStatus,omitnil,omitempty" name:"AnnotationStatus"`

	// <p>标注类型</p><p>枚举值：</p><ul><li>ANNOTATION_TYPE_CLASSIFICATION： 图片分类</li><li>ANNOTATION_TYPE_DETECTION： 目标检测</li><li>ANNOTATION_TYPE_SEGMENTATION： 图片分割</li><li>ANNOTATION_TYPE_TRACKING： 目标跟踪</li><li>ANNOTATION_TYPE_OCR： OCR</li></ul>
	AnnotationType *string `json:"AnnotationType,omitnil,omitempty" name:"AnnotationType"`

	// <p>标注格式</p><p>枚举值：</p><ul><li>ANNOTATION_FORMAT_TI： TI-ONE平台格式</li><li>ANNOTATION_FORMAT_PASCAL： Pascal Voc格式</li><li>ANNOTATION_FORMAT_COCO： COCO格式</li><li>ANNOTATION_FORMAT_FILE： 文件目录结构</li></ul>
	AnnotationFormat *string `json:"AnnotationFormat,omitnil,omitempty" name:"AnnotationFormat"`

	// <p>表头信息</p>
	SchemaInfos []*SchemaInfo `json:"SchemaInfos,omitnil,omitempty" name:"SchemaInfos"`

	// <p>数据是否存在表头</p>
	IsSchemaExisted *bool `json:"IsSchemaExisted,omitnil,omitempty" name:"IsSchemaExisted"`

	// <p>导入文件粒度</p><p>枚举值：</p><ul><li>TYPE_TEXT_LINE： 按行</li><li>TYPE_TEXT_FILE： 按文件</li></ul>
	ContentType *string `json:"ContentType,omitnil,omitempty" name:"ContentType"`

	// <p>数据集建模一级类别</p><p>枚举值：</p><ul><li>LLM： 大模型建模</li><li>CV： 传统CV建模</li><li>STRUCTURE： 大数据建模</li><li>OTHER： 其它</li></ul>
	DatasetScene *string `json:"DatasetScene,omitnil,omitempty" name:"DatasetScene"`

	// <p>数据集标签。</p>
	SceneTags []*string `json:"SceneTags,omitnil,omitempty" name:"SceneTags"`

	// <p>数据集CFS配置。仅支持LLM场景</p>
	CFSConfig *CFSConfig `json:"CFSConfig,omitnil,omitempty" name:"CFSConfig"`
}

type CreateDatasetRequest struct {
	*tchttp.BaseRequest
	
	// <p>数据集名称，不超过60个字符，仅支持中英文、数字、下划线&quot;_&quot;、短横&quot;-&quot;，只能以中英文、数字开头</p>
	DatasetName *string `json:"DatasetName,omitnil,omitempty" name:"DatasetName"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>数据集类型</p><p>枚举值：</p><ul><li>TYPE_DATASET_IMAGE： 图片</li><li>TYPE_DATASET_LLM： 大模型</li><li>TYPE_DATASET_TABLE： 表格</li><li>TYPE_DATASET_OTHER： 其他</li></ul>
	DatasetType *string `json:"DatasetType,omitnil,omitempty" name:"DatasetType"`

	// <p>数据源cos路径</p>
	StorageDataPath *CosPathInfo `json:"StorageDataPath,omitnil,omitempty" name:"StorageDataPath"`

	// <p>数据集标签cos存储路径</p>
	StorageLabelPath *CosPathInfo `json:"StorageLabelPath,omitnil,omitempty" name:"StorageLabelPath"`

	// <p>数据集标签</p>
	DatasetTags []*Tag `json:"DatasetTags,omitnil,omitempty" name:"DatasetTags"`

	// <p>数据集标注状态</p><p>枚举值：</p><ul><li>STATUS_NON_ANNOTATED： 未标注</li><li>STATUS_ANNOTATED： 已标注</li></ul>
	AnnotationStatus *string `json:"AnnotationStatus,omitnil,omitempty" name:"AnnotationStatus"`

	// <p>标注类型</p><p>枚举值：</p><ul><li>ANNOTATION_TYPE_CLASSIFICATION： 图片分类</li><li>ANNOTATION_TYPE_DETECTION： 目标检测</li><li>ANNOTATION_TYPE_SEGMENTATION： 图片分割</li><li>ANNOTATION_TYPE_TRACKING： 目标跟踪</li><li>ANNOTATION_TYPE_OCR： OCR</li></ul>
	AnnotationType *string `json:"AnnotationType,omitnil,omitempty" name:"AnnotationType"`

	// <p>标注格式</p><p>枚举值：</p><ul><li>ANNOTATION_FORMAT_TI： TI-ONE平台格式</li><li>ANNOTATION_FORMAT_PASCAL： Pascal Voc格式</li><li>ANNOTATION_FORMAT_COCO： COCO格式</li><li>ANNOTATION_FORMAT_FILE： 文件目录结构</li></ul>
	AnnotationFormat *string `json:"AnnotationFormat,omitnil,omitempty" name:"AnnotationFormat"`

	// <p>表头信息</p>
	SchemaInfos []*SchemaInfo `json:"SchemaInfos,omitnil,omitempty" name:"SchemaInfos"`

	// <p>数据是否存在表头</p>
	IsSchemaExisted *bool `json:"IsSchemaExisted,omitnil,omitempty" name:"IsSchemaExisted"`

	// <p>导入文件粒度</p><p>枚举值：</p><ul><li>TYPE_TEXT_LINE： 按行</li><li>TYPE_TEXT_FILE： 按文件</li></ul>
	ContentType *string `json:"ContentType,omitnil,omitempty" name:"ContentType"`

	// <p>数据集建模一级类别</p><p>枚举值：</p><ul><li>LLM： 大模型建模</li><li>CV： 传统CV建模</li><li>STRUCTURE： 大数据建模</li><li>OTHER： 其它</li></ul>
	DatasetScene *string `json:"DatasetScene,omitnil,omitempty" name:"DatasetScene"`

	// <p>数据集标签。</p>
	SceneTags []*string `json:"SceneTags,omitnil,omitempty" name:"SceneTags"`

	// <p>数据集CFS配置。仅支持LLM场景</p>
	CFSConfig *CFSConfig `json:"CFSConfig,omitnil,omitempty" name:"CFSConfig"`
}

func (r *CreateDatasetRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateDatasetRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DatasetName")
	delete(f, "TiProjectId")
	delete(f, "DatasetType")
	delete(f, "StorageDataPath")
	delete(f, "StorageLabelPath")
	delete(f, "DatasetTags")
	delete(f, "AnnotationStatus")
	delete(f, "AnnotationType")
	delete(f, "AnnotationFormat")
	delete(f, "SchemaInfos")
	delete(f, "IsSchemaExisted")
	delete(f, "ContentType")
	delete(f, "DatasetScene")
	delete(f, "SceneTags")
	delete(f, "CFSConfig")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateDatasetRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateDatasetResponseParams struct {
	// <p>数据集ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DatasetId *string `json:"DatasetId,omitnil,omitempty" name:"DatasetId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateDatasetResponse struct {
	*tchttp.BaseResponse
	Response *CreateDatasetResponseParams `json:"Response"`
}

func (r *CreateDatasetResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateDatasetResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateEvaluationCustomSpecRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 任务配置
	CustomSpec *EvaluationCustomSpec `json:"CustomSpec,omitnil,omitempty" name:"CustomSpec"`
}

type CreateEvaluationCustomSpecRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 任务配置
	CustomSpec *EvaluationCustomSpec `json:"CustomSpec,omitnil,omitempty" name:"CustomSpec"`
}

func (r *CreateEvaluationCustomSpecRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateEvaluationCustomSpecRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "CustomSpec")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateEvaluationCustomSpecRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateEvaluationCustomSpecResponseParams struct {
	// 用户任务配置ID
	SpecId *string `json:"SpecId,omitnil,omitempty" name:"SpecId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateEvaluationCustomSpecResponse struct {
	*tchttp.BaseResponse
	Response *CreateEvaluationCustomSpecResponseParams `json:"Response"`
}

func (r *CreateEvaluationCustomSpecResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateEvaluationCustomSpecResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateEvaluationDatasetMetricsRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// ID指标和数据集
	DatasetMetricsId *string `json:"DatasetMetricsId,omitnil,omitempty" name:"DatasetMetricsId"`

	// 该数据集包含的指标配置
	UserMetrics []*EvaluationMetricConfig `json:"UserMetrics,omitnil,omitempty" name:"UserMetrics"`
}

type CreateEvaluationDatasetMetricsRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// ID指标和数据集
	DatasetMetricsId *string `json:"DatasetMetricsId,omitnil,omitempty" name:"DatasetMetricsId"`

	// 该数据集包含的指标配置
	UserMetrics []*EvaluationMetricConfig `json:"UserMetrics,omitnil,omitempty" name:"UserMetrics"`
}

func (r *CreateEvaluationDatasetMetricsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateEvaluationDatasetMetricsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "DatasetMetricsId")
	delete(f, "UserMetrics")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateEvaluationDatasetMetricsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateEvaluationDatasetMetricsResponseParams struct {
	// 该数据集-指标配置的ID
	DatasetMetricsId *string `json:"DatasetMetricsId,omitnil,omitempty" name:"DatasetMetricsId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateEvaluationDatasetMetricsResponse struct {
	*tchttp.BaseResponse
	Response *CreateEvaluationDatasetMetricsResponseParams `json:"Response"`
}

func (r *CreateEvaluationDatasetMetricsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateEvaluationDatasetMetricsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateEvaluationJudgeTemplateRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 模板名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 模板内容
	Content *string `json:"Content,omitnil,omitempty" name:"Content"`

	// 模板类型，包含前处理、后处理与打分三种类型
	NodeType *string `json:"NodeType,omitnil,omitempty" name:"NodeType"`
}

type CreateEvaluationJudgeTemplateRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 模板名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 模板内容
	Content *string `json:"Content,omitnil,omitempty" name:"Content"`

	// 模板类型，包含前处理、后处理与打分三种类型
	NodeType *string `json:"NodeType,omitnil,omitempty" name:"NodeType"`
}

func (r *CreateEvaluationJudgeTemplateRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateEvaluationJudgeTemplateRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "Name")
	delete(f, "Content")
	delete(f, "NodeType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateEvaluationJudgeTemplateRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateEvaluationJudgeTemplateResponseParams struct {
	// 打分模板ID
	TemplateId *string `json:"TemplateId,omitnil,omitempty" name:"TemplateId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateEvaluationJudgeTemplateResponse struct {
	*tchttp.BaseResponse
	Response *CreateEvaluationJudgeTemplateResponseParams `json:"Response"`
}

func (r *CreateEvaluationJudgeTemplateResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateEvaluationJudgeTemplateResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateEvaluationModelInfoRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 供应商及其下的模型列表；ModelInfoList 至少一个元素
	Supplier *Supplier `json:"Supplier,omitnil,omitempty" name:"Supplier"`
}

type CreateEvaluationModelInfoRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 供应商及其下的模型列表；ModelInfoList 至少一个元素
	Supplier *Supplier `json:"Supplier,omitnil,omitempty" name:"Supplier"`
}

func (r *CreateEvaluationModelInfoRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateEvaluationModelInfoRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "Supplier")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateEvaluationModelInfoRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateEvaluationModelInfoResponseParams struct {
	// 新建的供应商 ID
	SupplierId *string `json:"SupplierId,omitnil,omitempty" name:"SupplierId"`

	// 新建的模型 ID 列表，顺序与请求的 ModelInfoList 一致
	// 注意：此字段可能返回 null，表示取不到有效值。
	ModelInfoIds []*string `json:"ModelInfoIds,omitnil,omitempty" name:"ModelInfoIds"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateEvaluationModelInfoResponse struct {
	*tchttp.BaseResponse
	Response *CreateEvaluationModelInfoResponseParams `json:"Response"`
}

func (r *CreateEvaluationModelInfoResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateEvaluationModelInfoResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateEvaluationSetRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>评测项</p>
	EvaluationSet *EvaluationSet `json:"EvaluationSet,omitnil,omitempty" name:"EvaluationSet"`
}

type CreateEvaluationSetRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>评测项</p>
	EvaluationSet *EvaluationSet `json:"EvaluationSet,omitnil,omitempty" name:"EvaluationSet"`
}

func (r *CreateEvaluationSetRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateEvaluationSetRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "EvaluationSet")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateEvaluationSetRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateEvaluationSetResponseParams struct {
	// <p>评测项ID</p>
	EvaluationSetId *string `json:"EvaluationSetId,omitnil,omitempty" name:"EvaluationSetId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateEvaluationSetResponse struct {
	*tchttp.BaseResponse
	Response *CreateEvaluationSetResponseParams `json:"Response"`
}

func (r *CreateEvaluationSetResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateEvaluationSetResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateEvaluationTemplateRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>评测模板</p>
	EvaluationTemplate *EvaluationTemplate `json:"EvaluationTemplate,omitnil,omitempty" name:"EvaluationTemplate"`
}

type CreateEvaluationTemplateRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>评测模板</p>
	EvaluationTemplate *EvaluationTemplate `json:"EvaluationTemplate,omitnil,omitempty" name:"EvaluationTemplate"`
}

func (r *CreateEvaluationTemplateRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateEvaluationTemplateRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "EvaluationTemplate")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateEvaluationTemplateRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateEvaluationTemplateResponseParams struct {
	// <p>评测模板ID</p>
	EvaluationTemplateId *string `json:"EvaluationTemplateId,omitnil,omitempty" name:"EvaluationTemplateId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateEvaluationTemplateResponse struct {
	*tchttp.BaseResponse
	Response *CreateEvaluationTemplateResponseParams `json:"Response"`
}

func (r *CreateEvaluationTemplateResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateEvaluationTemplateResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateExportRequestParams struct {
	// 服务类型，TRAIN为任务式建模, NOTEBOOK为Notebook, INFER为在线服务, BATCH为批量预测枚举值：- TRAIN- NOTEBOOK- INFER- BATCH
	Service *string `json:"Service,omitnil,omitempty" name:"Service"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 服务ID，和Service参数对应，不同Service的服务ID获取方式不同，具体如下：- Service类型为TRAIN：  调用[DescribeTrainingTask接口](/document/product/851/75089)查询训练任务详情，ServiceId为接口返回值中Response.TrainingTaskDetail.LatestInstanceId- Service类型为NOTEBOOK：  调用[DescribeNotebook接口](/document/product/851/95662)查询Notebook详情，ServiceId为接口返回值中Response.NotebookDetail.PodName- Service类型为INFER：  调用[DescribeModelServiceGroup接口](/document/product/851/82285)查询服务组详情，ServiceId为接口返回值中Response.ServiceGroup.Services.ServiceId- Service类型为BATCH：  调用[DescribeBatchTask接口](/document/product/851/80180)查询跑批任务详情，ServiceId为接口返回值中Response.BatchTaskDetail.LatestInstanceId
	ServiceId *string `json:"ServiceId,omitnil,omitempty" name:"ServiceId"`

	// 日志查询开始时间（RFC3339格式的时间字符串），默认值为当前时间的前一个小时
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 日志查询结束时间（RFC3339格式的时间字符串），开始时间和结束时间必须同时填或同时不填，默认值为当前时间
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 日志导出数据格式。json，csv，默认为csv
	Format *string `json:"Format,omitnil,omitempty" name:"Format"`

	// Pod的名称，即需要查询服务对应的Pod，和Service参数对应，不同Service的PodName获取方式不同，具体如下：- Service类型为TRAIN：  调用[DescribeTrainingTaskPods接口](/document/product/851/75088)查询训练任务pod列表，PodName为接口返回值中Response.PodNames- Service类型为NOTEBOOK：  调用[DescribeNotebook接口](/document/product/851/95662)查询Notebook详情，PodName为接口返回值中Response.NotebookDetail.PodName- Service类型为INFER：  调用[DescribeModelService接口](/document/product/851/82287)查询单个服务详情，PodName为接口返回值中Response.Service.ServiceInfo.PodInfos- Service类型为BATCH：  调用[DescribeBatchTask接口](/document/product/851/80180)查询跑批任务详情，PodName为接口返回值中Response.BatchTaskDetail. PodList注：支持结尾通配符*
	PodName *string `json:"PodName,omitnil,omitempty" name:"PodName"`

	// 描述任务的类型
	JobCategory *string `json:"JobCategory,omitnil,omitempty" name:"JobCategory"`

	// 实例的类型
	InstanceType *string `json:"InstanceType,omitnil,omitempty" name:"InstanceType"`

	// 查实例Id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 日志类型： PLATFORM_INIT, PLATFORM_SANITY_CHECK, USER
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`
}

type CreateExportRequest struct {
	*tchttp.BaseRequest
	
	// 服务类型，TRAIN为任务式建模, NOTEBOOK为Notebook, INFER为在线服务, BATCH为批量预测枚举值：- TRAIN- NOTEBOOK- INFER- BATCH
	Service *string `json:"Service,omitnil,omitempty" name:"Service"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 服务ID，和Service参数对应，不同Service的服务ID获取方式不同，具体如下：- Service类型为TRAIN：  调用[DescribeTrainingTask接口](/document/product/851/75089)查询训练任务详情，ServiceId为接口返回值中Response.TrainingTaskDetail.LatestInstanceId- Service类型为NOTEBOOK：  调用[DescribeNotebook接口](/document/product/851/95662)查询Notebook详情，ServiceId为接口返回值中Response.NotebookDetail.PodName- Service类型为INFER：  调用[DescribeModelServiceGroup接口](/document/product/851/82285)查询服务组详情，ServiceId为接口返回值中Response.ServiceGroup.Services.ServiceId- Service类型为BATCH：  调用[DescribeBatchTask接口](/document/product/851/80180)查询跑批任务详情，ServiceId为接口返回值中Response.BatchTaskDetail.LatestInstanceId
	ServiceId *string `json:"ServiceId,omitnil,omitempty" name:"ServiceId"`

	// 日志查询开始时间（RFC3339格式的时间字符串），默认值为当前时间的前一个小时
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 日志查询结束时间（RFC3339格式的时间字符串），开始时间和结束时间必须同时填或同时不填，默认值为当前时间
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 日志导出数据格式。json，csv，默认为csv
	Format *string `json:"Format,omitnil,omitempty" name:"Format"`

	// Pod的名称，即需要查询服务对应的Pod，和Service参数对应，不同Service的PodName获取方式不同，具体如下：- Service类型为TRAIN：  调用[DescribeTrainingTaskPods接口](/document/product/851/75088)查询训练任务pod列表，PodName为接口返回值中Response.PodNames- Service类型为NOTEBOOK：  调用[DescribeNotebook接口](/document/product/851/95662)查询Notebook详情，PodName为接口返回值中Response.NotebookDetail.PodName- Service类型为INFER：  调用[DescribeModelService接口](/document/product/851/82287)查询单个服务详情，PodName为接口返回值中Response.Service.ServiceInfo.PodInfos- Service类型为BATCH：  调用[DescribeBatchTask接口](/document/product/851/80180)查询跑批任务详情，PodName为接口返回值中Response.BatchTaskDetail. PodList注：支持结尾通配符*
	PodName *string `json:"PodName,omitnil,omitempty" name:"PodName"`

	// 描述任务的类型
	JobCategory *string `json:"JobCategory,omitnil,omitempty" name:"JobCategory"`

	// 实例的类型
	InstanceType *string `json:"InstanceType,omitnil,omitempty" name:"InstanceType"`

	// 查实例Id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 日志类型： PLATFORM_INIT, PLATFORM_SANITY_CHECK, USER
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`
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
	delete(f, "Service")
	delete(f, "TiProjectId")
	delete(f, "ServiceId")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "Format")
	delete(f, "PodName")
	delete(f, "JobCategory")
	delete(f, "InstanceType")
	delete(f, "InstanceId")
	delete(f, "Type")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateExportRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateExportResponseParams struct {
	// 日志下载任务的ID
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
type CreateModelServiceAuthTokenRequestParams struct {
	// <p>服务组 id</p>
	ServiceGroupId *string `json:"ServiceGroupId,omitnil,omitempty" name:"ServiceGroupId"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>token 名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Description 描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`
}

type CreateModelServiceAuthTokenRequest struct {
	*tchttp.BaseRequest
	
	// <p>服务组 id</p>
	ServiceGroupId *string `json:"ServiceGroupId,omitnil,omitempty" name:"ServiceGroupId"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>token 名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Description 描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`
}

func (r *CreateModelServiceAuthTokenRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateModelServiceAuthTokenRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ServiceGroupId")
	delete(f, "TiProjectId")
	delete(f, "Name")
	delete(f, "Description")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateModelServiceAuthTokenRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateModelServiceAuthTokenResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateModelServiceAuthTokenResponse struct {
	*tchttp.BaseResponse
	Response *CreateModelServiceAuthTokenResponseParams `json:"Response"`
}

func (r *CreateModelServiceAuthTokenResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateModelServiceAuthTokenResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateModelServiceRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>新增版本时需要填写</p>
	ServiceGroupId *string `json:"ServiceGroupId,omitnil,omitempty" name:"ServiceGroupId"`

	// <p>不超过60个字，仅支持英文、数字、下划线&quot;_&quot;、短横&quot;-&quot;，只能以英文、数字开头</p>
	ServiceGroupName *string `json:"ServiceGroupName,omitnil,omitempty" name:"ServiceGroupName"`

	// <p>模型服务的描述</p>
	ServiceDescription *string `json:"ServiceDescription,omitnil,omitempty" name:"ServiceDescription"`

	// <p>付费模式,有 PREPAID （包年包月）和 POSTPAID_BY_HOUR（按量付费）</p>
	ChargeType *string `json:"ChargeType,omitnil,omitempty" name:"ChargeType"`

	// <p>预付费模式下所属的资源组id，同服务组下唯一</p>
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// <p>模型信息，需要挂载模型时填写</p>
	ModelInfo *ModelInfo `json:"ModelInfo,omitnil,omitempty" name:"ModelInfo"`

	// <p>镜像信息，配置服务运行所需的镜像地址等信息</p>
	ImageInfo *ImageInfo `json:"ImageInfo,omitnil,omitempty" name:"ImageInfo"`

	// <p>环境变量，可选参数，用于配置容器中的环境变量</p>
	Env []*EnvVar `json:"Env,omitnil,omitempty" name:"Env"`

	// <p>资源描述，指定包年包月模式下的cpu,mem,gpu等信息，后付费无需填写</p>
	Resources *ResourceInfo `json:"Resources,omitnil,omitempty" name:"Resources"`

	// <p>使用DescribeBillingSpecs接口返回的规格列表中的值，或者参考实例列表:<br>TI.S.MEDIUM.POST    2C4G<br>TI.S.LARGE.POST    4C8G<br>TI.S.2XLARGE16.POST    8C16G<br>TI.S.2XLARGE32.POST    8C32G<br>TI.S.4XLARGE32.POST    16C32G<br>TI.S.4XLARGE64.POST    16C64G<br>TI.S.6XLARGE48.POST    24C48G<br>TI.S.6XLARGE96.POST    24C96G<br>TI.S.8XLARGE64.POST    32C64G<br>TI.S.8XLARGE128.POST 32C128G<br>TI.GN7.LARGE20.POST    4C20G T4<em>1/4<br>TI.GN7.2XLARGE40.POST    10C40G T4</em>1/2<br>TI.GN7.2XLARGE32.POST    8C32G T4<em>1<br>TI.GN7.5XLARGE80.POST    20C80G T4</em>1<br>TI.GN7.8XLARGE128.POST    32C128G T4<em>1<br>TI.GN7.10XLARGE160.POST    40C160G T4</em>2<br>TI.GN7.20XLARGE320.POST    80C320G T4*4</p>
	InstanceType *string `json:"InstanceType,omitnil,omitempty" name:"InstanceType"`

	// <p>扩缩容类型 支持：自动 - &quot;AUTO&quot;, 手动 - &quot;MANUAL&quot;,默认为MANUAL</p>
	ScaleMode *string `json:"ScaleMode,omitnil,omitempty" name:"ScaleMode"`

	// <p>实例数量, 不同计费模式和调节模式下对应关系如下<br>PREPAID 和 POSTPAID_BY_HOUR:<br>手动调节模式下对应 实例数量<br>自动调节模式下对应 基于时间的默认策略的实例数量<br>HYBRID_PAID:<br>后付费实例手动调节模式下对应 实例数量<br>后付费实例自动调节模式下对应 时间策略的默认策略的实例数量</p>
	Replicas *int64 `json:"Replicas,omitnil,omitempty" name:"Replicas"`

	// <p>自动伸缩信息</p>
	HorizontalPodAutoscaler *HorizontalPodAutoscaler `json:"HorizontalPodAutoscaler,omitnil,omitempty" name:"HorizontalPodAutoscaler"`

	// <p>是否开启日志投递，开启后需填写配置投递到指定cls</p>
	LogEnable *bool `json:"LogEnable,omitnil,omitempty" name:"LogEnable"`

	// <p>日志配置，需要投递服务日志到指定cls时填写</p>
	LogConfig *LogConfig `json:"LogConfig,omitnil,omitempty" name:"LogConfig"`

	// <p>是否开启接口鉴权，开启后自动生成token信息，访问需要token鉴权</p>
	AuthorizationEnable *bool `json:"AuthorizationEnable,omitnil,omitempty" name:"AuthorizationEnable"`

	// <p>腾讯云标签</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>是否新增版本</p>
	NewVersion *bool `json:"NewVersion,omitnil,omitempty" name:"NewVersion"`

	// <p>定时任务配置，使用定时策略时填写</p>
	CronScaleJobs []*CronScaleJob `json:"CronScaleJobs,omitnil,omitempty" name:"CronScaleJobs"`

	// <p>自动伸缩策略配置 HPA : 通过HPA进行弹性伸缩 CRON 通过定时任务进行伸缩</p>
	ScaleStrategy *string `json:"ScaleStrategy,omitnil,omitempty" name:"ScaleStrategy"`

	// <p>计费模式[HYBRID_PAID]时生效, 用于标识混合计费模式下的预付费实例数</p>
	HybridBillingPrepaidReplicas *int64 `json:"HybridBillingPrepaidReplicas,omitnil,omitempty" name:"HybridBillingPrepaidReplicas"`

	// <p>[AUTO_ML 自动学习，自动学习正式发布 AUTO_ML_FORMAL, DEFAULT 默认]</p>
	CreateSource *string `json:"CreateSource,omitnil,omitempty" name:"CreateSource"`

	// <p>是否开启模型的热更新。默认不开启</p>
	ModelHotUpdateEnable *bool `json:"ModelHotUpdateEnable,omitnil,omitempty" name:"ModelHotUpdateEnable"`

	// <p>定时停止配置</p>
	ScheduledAction *ScheduledAction `json:"ScheduledAction,omitnil,omitempty" name:"ScheduledAction"`

	// <p>挂载配置，目前只支持CFS</p>
	VolumeMount *VolumeMount `json:"VolumeMount,omitnil,omitempty" name:"VolumeMount"`

	// <p>服务限速限流相关配置</p>
	ServiceLimit *ServiceLimit `json:"ServiceLimit,omitnil,omitempty" name:"ServiceLimit"`

	// <p>回调地址，用于回调创建服务状态信息，回调格式&amp;内容详情见：<a href="https://cloud.tencent.com/document/product/851/84292">TI-ONE 接口回调说明</a></p>
	CallbackUrl *string `json:"CallbackUrl,omitnil,omitempty" name:"CallbackUrl"`

	// <p>是否开启模型的加速, 仅对StableDiffusion(动态加速)格式的模型有效。</p>
	ModelTurboEnable *bool `json:"ModelTurboEnable,omitnil,omitempty" name:"ModelTurboEnable"`

	// <p>服务分类</p>
	ServiceCategory *string `json:"ServiceCategory,omitnil,omitempty" name:"ServiceCategory"`

	// <p>服务的启动命令，如遇特殊字符导致配置失败，可使用CommandBase64参数</p>
	Command *string `json:"Command,omitnil,omitempty" name:"Command"`

	// <p>是否开启TIONE内网访问外部，此功能仅支持后付费机型与从TIONE平台购买的预付费机型；使用从CVM选择资源组时此配置不生效。</p>
	ServiceEIP *ServiceEIP `json:"ServiceEIP,omitnil,omitempty" name:"ServiceEIP"`

	// <p>服务的启动命令，以base64格式进行输入，与Command同时配置时，仅当前参数生效</p>
	CommandBase64 *string `json:"CommandBase64,omitnil,omitempty" name:"CommandBase64"`

	// <p>服务端口，仅在非内置镜像时生效，默认8501。不支持输入8501-8510,6006,9092</p>
	ServicePort *int64 `json:"ServicePort,omitnil,omitempty" name:"ServicePort"`

	// <p>服务的部署类型 [标准部署，分布式多机部署，] 默认STANDARD</p><p>枚举值：</p><ul><li>STANDARD： 标准部署</li><li>DIST： 多机分布式部署</li><li>ROLE_SET： 多角色部署</li></ul>
	DeployType *string `json:"DeployType,omitnil,omitempty" name:"DeployType"`

	// <p>单副本下的实例数，仅在部署类型为DIST时生效，默认1</p>
	InstancePerReplicas *int64 `json:"InstancePerReplicas,omitnil,omitempty" name:"InstancePerReplicas"`

	// <p>服务的优雅退出时限。单位为秒，默认值为30，最小为1</p>
	TerminationGracePeriodSeconds *int64 `json:"TerminationGracePeriodSeconds,omitnil,omitempty" name:"TerminationGracePeriodSeconds"`

	// <p>服务实例停止前执行的命令，执行完毕或执行时间超过优雅退出时限后实例结束</p>
	PreStopCommand []*string `json:"PreStopCommand,omitnil,omitempty" name:"PreStopCommand"`

	// <p>是否启用 grpc 端口</p>
	GrpcEnable *bool `json:"GrpcEnable,omitnil,omitempty" name:"GrpcEnable"`

	// <p>健康探针</p>
	HealthProbe *HealthProbe `json:"HealthProbe,omitnil,omitempty" name:"HealthProbe"`

	// <p>滚动更新策略</p>
	RollingUpdate *RollingUpdate `json:"RollingUpdate,omitnil,omitempty" name:"RollingUpdate"`

	// <p>sidecar配置</p>
	Sidecar *SidecarSpec `json:"Sidecar,omitnil,omitempty" name:"Sidecar"`

	// <p>数据盘批量挂载配置，当前仅支持CFS，仅针对“模型来源-腾讯云存储、模型来源-腾讯云容器镜像、模型来源-资源组、模型来源-数据源”。</p>
	VolumeMounts []*VolumeMount `json:"VolumeMounts,omitnil,omitempty" name:"VolumeMounts"`

	// <p>调度策略 [binpack] 优先占满整机，尽量避免碎卡（默认值）[spread] 优先分散在各个节点，确保服务高可用</p>
	SchedulingStrategy *string `json:"SchedulingStrategy,omitnil,omitempty" name:"SchedulingStrategy"`

	// <p>网关日志投递相关配置</p>
	GatewayLogConfig *LogConfig `json:"GatewayLogConfig,omitnil,omitempty" name:"GatewayLogConfig"`

	// <p>网关相关配置</p>
	GatewayConfig *GatewayConfig `json:"GatewayConfig,omitnil,omitempty" name:"GatewayConfig"`

	// <p>资源供应属性(潮汐/竞价等供应模式);空表示常规按量后付费</p>
	ResourceSupplyAttribute *ResourceSupplyAttribute `json:"ResourceSupplyAttribute,omitnil,omitempty" name:"ResourceSupplyAttribute"`

	// <p>推理模板 ID</p>
	InferTemplateId *string `json:"InferTemplateId,omitnil,omitempty" name:"InferTemplateId"`

	// <p>服务的优先级</p><p>取值范围：[0, 9]</p>
	Priority *int64 `json:"Priority,omitnil,omitempty" name:"Priority"`
}

type CreateModelServiceRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>新增版本时需要填写</p>
	ServiceGroupId *string `json:"ServiceGroupId,omitnil,omitempty" name:"ServiceGroupId"`

	// <p>不超过60个字，仅支持英文、数字、下划线&quot;_&quot;、短横&quot;-&quot;，只能以英文、数字开头</p>
	ServiceGroupName *string `json:"ServiceGroupName,omitnil,omitempty" name:"ServiceGroupName"`

	// <p>模型服务的描述</p>
	ServiceDescription *string `json:"ServiceDescription,omitnil,omitempty" name:"ServiceDescription"`

	// <p>付费模式,有 PREPAID （包年包月）和 POSTPAID_BY_HOUR（按量付费）</p>
	ChargeType *string `json:"ChargeType,omitnil,omitempty" name:"ChargeType"`

	// <p>预付费模式下所属的资源组id，同服务组下唯一</p>
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// <p>模型信息，需要挂载模型时填写</p>
	ModelInfo *ModelInfo `json:"ModelInfo,omitnil,omitempty" name:"ModelInfo"`

	// <p>镜像信息，配置服务运行所需的镜像地址等信息</p>
	ImageInfo *ImageInfo `json:"ImageInfo,omitnil,omitempty" name:"ImageInfo"`

	// <p>环境变量，可选参数，用于配置容器中的环境变量</p>
	Env []*EnvVar `json:"Env,omitnil,omitempty" name:"Env"`

	// <p>资源描述，指定包年包月模式下的cpu,mem,gpu等信息，后付费无需填写</p>
	Resources *ResourceInfo `json:"Resources,omitnil,omitempty" name:"Resources"`

	// <p>使用DescribeBillingSpecs接口返回的规格列表中的值，或者参考实例列表:<br>TI.S.MEDIUM.POST    2C4G<br>TI.S.LARGE.POST    4C8G<br>TI.S.2XLARGE16.POST    8C16G<br>TI.S.2XLARGE32.POST    8C32G<br>TI.S.4XLARGE32.POST    16C32G<br>TI.S.4XLARGE64.POST    16C64G<br>TI.S.6XLARGE48.POST    24C48G<br>TI.S.6XLARGE96.POST    24C96G<br>TI.S.8XLARGE64.POST    32C64G<br>TI.S.8XLARGE128.POST 32C128G<br>TI.GN7.LARGE20.POST    4C20G T4<em>1/4<br>TI.GN7.2XLARGE40.POST    10C40G T4</em>1/2<br>TI.GN7.2XLARGE32.POST    8C32G T4<em>1<br>TI.GN7.5XLARGE80.POST    20C80G T4</em>1<br>TI.GN7.8XLARGE128.POST    32C128G T4<em>1<br>TI.GN7.10XLARGE160.POST    40C160G T4</em>2<br>TI.GN7.20XLARGE320.POST    80C320G T4*4</p>
	InstanceType *string `json:"InstanceType,omitnil,omitempty" name:"InstanceType"`

	// <p>扩缩容类型 支持：自动 - &quot;AUTO&quot;, 手动 - &quot;MANUAL&quot;,默认为MANUAL</p>
	ScaleMode *string `json:"ScaleMode,omitnil,omitempty" name:"ScaleMode"`

	// <p>实例数量, 不同计费模式和调节模式下对应关系如下<br>PREPAID 和 POSTPAID_BY_HOUR:<br>手动调节模式下对应 实例数量<br>自动调节模式下对应 基于时间的默认策略的实例数量<br>HYBRID_PAID:<br>后付费实例手动调节模式下对应 实例数量<br>后付费实例自动调节模式下对应 时间策略的默认策略的实例数量</p>
	Replicas *int64 `json:"Replicas,omitnil,omitempty" name:"Replicas"`

	// <p>自动伸缩信息</p>
	HorizontalPodAutoscaler *HorizontalPodAutoscaler `json:"HorizontalPodAutoscaler,omitnil,omitempty" name:"HorizontalPodAutoscaler"`

	// <p>是否开启日志投递，开启后需填写配置投递到指定cls</p>
	LogEnable *bool `json:"LogEnable,omitnil,omitempty" name:"LogEnable"`

	// <p>日志配置，需要投递服务日志到指定cls时填写</p>
	LogConfig *LogConfig `json:"LogConfig,omitnil,omitempty" name:"LogConfig"`

	// <p>是否开启接口鉴权，开启后自动生成token信息，访问需要token鉴权</p>
	AuthorizationEnable *bool `json:"AuthorizationEnable,omitnil,omitempty" name:"AuthorizationEnable"`

	// <p>腾讯云标签</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>是否新增版本</p>
	NewVersion *bool `json:"NewVersion,omitnil,omitempty" name:"NewVersion"`

	// <p>定时任务配置，使用定时策略时填写</p>
	CronScaleJobs []*CronScaleJob `json:"CronScaleJobs,omitnil,omitempty" name:"CronScaleJobs"`

	// <p>自动伸缩策略配置 HPA : 通过HPA进行弹性伸缩 CRON 通过定时任务进行伸缩</p>
	ScaleStrategy *string `json:"ScaleStrategy,omitnil,omitempty" name:"ScaleStrategy"`

	// <p>计费模式[HYBRID_PAID]时生效, 用于标识混合计费模式下的预付费实例数</p>
	HybridBillingPrepaidReplicas *int64 `json:"HybridBillingPrepaidReplicas,omitnil,omitempty" name:"HybridBillingPrepaidReplicas"`

	// <p>[AUTO_ML 自动学习，自动学习正式发布 AUTO_ML_FORMAL, DEFAULT 默认]</p>
	CreateSource *string `json:"CreateSource,omitnil,omitempty" name:"CreateSource"`

	// <p>是否开启模型的热更新。默认不开启</p>
	ModelHotUpdateEnable *bool `json:"ModelHotUpdateEnable,omitnil,omitempty" name:"ModelHotUpdateEnable"`

	// <p>定时停止配置</p>
	ScheduledAction *ScheduledAction `json:"ScheduledAction,omitnil,omitempty" name:"ScheduledAction"`

	// <p>挂载配置，目前只支持CFS</p>
	VolumeMount *VolumeMount `json:"VolumeMount,omitnil,omitempty" name:"VolumeMount"`

	// <p>服务限速限流相关配置</p>
	ServiceLimit *ServiceLimit `json:"ServiceLimit,omitnil,omitempty" name:"ServiceLimit"`

	// <p>回调地址，用于回调创建服务状态信息，回调格式&amp;内容详情见：<a href="https://cloud.tencent.com/document/product/851/84292">TI-ONE 接口回调说明</a></p>
	CallbackUrl *string `json:"CallbackUrl,omitnil,omitempty" name:"CallbackUrl"`

	// <p>是否开启模型的加速, 仅对StableDiffusion(动态加速)格式的模型有效。</p>
	ModelTurboEnable *bool `json:"ModelTurboEnable,omitnil,omitempty" name:"ModelTurboEnable"`

	// <p>服务分类</p>
	ServiceCategory *string `json:"ServiceCategory,omitnil,omitempty" name:"ServiceCategory"`

	// <p>服务的启动命令，如遇特殊字符导致配置失败，可使用CommandBase64参数</p>
	Command *string `json:"Command,omitnil,omitempty" name:"Command"`

	// <p>是否开启TIONE内网访问外部，此功能仅支持后付费机型与从TIONE平台购买的预付费机型；使用从CVM选择资源组时此配置不生效。</p>
	ServiceEIP *ServiceEIP `json:"ServiceEIP,omitnil,omitempty" name:"ServiceEIP"`

	// <p>服务的启动命令，以base64格式进行输入，与Command同时配置时，仅当前参数生效</p>
	CommandBase64 *string `json:"CommandBase64,omitnil,omitempty" name:"CommandBase64"`

	// <p>服务端口，仅在非内置镜像时生效，默认8501。不支持输入8501-8510,6006,9092</p>
	ServicePort *int64 `json:"ServicePort,omitnil,omitempty" name:"ServicePort"`

	// <p>服务的部署类型 [标准部署，分布式多机部署，] 默认STANDARD</p><p>枚举值：</p><ul><li>STANDARD： 标准部署</li><li>DIST： 多机分布式部署</li><li>ROLE_SET： 多角色部署</li></ul>
	DeployType *string `json:"DeployType,omitnil,omitempty" name:"DeployType"`

	// <p>单副本下的实例数，仅在部署类型为DIST时生效，默认1</p>
	InstancePerReplicas *int64 `json:"InstancePerReplicas,omitnil,omitempty" name:"InstancePerReplicas"`

	// <p>服务的优雅退出时限。单位为秒，默认值为30，最小为1</p>
	TerminationGracePeriodSeconds *int64 `json:"TerminationGracePeriodSeconds,omitnil,omitempty" name:"TerminationGracePeriodSeconds"`

	// <p>服务实例停止前执行的命令，执行完毕或执行时间超过优雅退出时限后实例结束</p>
	PreStopCommand []*string `json:"PreStopCommand,omitnil,omitempty" name:"PreStopCommand"`

	// <p>是否启用 grpc 端口</p>
	GrpcEnable *bool `json:"GrpcEnable,omitnil,omitempty" name:"GrpcEnable"`

	// <p>健康探针</p>
	HealthProbe *HealthProbe `json:"HealthProbe,omitnil,omitempty" name:"HealthProbe"`

	// <p>滚动更新策略</p>
	RollingUpdate *RollingUpdate `json:"RollingUpdate,omitnil,omitempty" name:"RollingUpdate"`

	// <p>sidecar配置</p>
	Sidecar *SidecarSpec `json:"Sidecar,omitnil,omitempty" name:"Sidecar"`

	// <p>数据盘批量挂载配置，当前仅支持CFS，仅针对“模型来源-腾讯云存储、模型来源-腾讯云容器镜像、模型来源-资源组、模型来源-数据源”。</p>
	VolumeMounts []*VolumeMount `json:"VolumeMounts,omitnil,omitempty" name:"VolumeMounts"`

	// <p>调度策略 [binpack] 优先占满整机，尽量避免碎卡（默认值）[spread] 优先分散在各个节点，确保服务高可用</p>
	SchedulingStrategy *string `json:"SchedulingStrategy,omitnil,omitempty" name:"SchedulingStrategy"`

	// <p>网关日志投递相关配置</p>
	GatewayLogConfig *LogConfig `json:"GatewayLogConfig,omitnil,omitempty" name:"GatewayLogConfig"`

	// <p>网关相关配置</p>
	GatewayConfig *GatewayConfig `json:"GatewayConfig,omitnil,omitempty" name:"GatewayConfig"`

	// <p>资源供应属性(潮汐/竞价等供应模式);空表示常规按量后付费</p>
	ResourceSupplyAttribute *ResourceSupplyAttribute `json:"ResourceSupplyAttribute,omitnil,omitempty" name:"ResourceSupplyAttribute"`

	// <p>推理模板 ID</p>
	InferTemplateId *string `json:"InferTemplateId,omitnil,omitempty" name:"InferTemplateId"`

	// <p>服务的优先级</p><p>取值范围：[0, 9]</p>
	Priority *int64 `json:"Priority,omitnil,omitempty" name:"Priority"`
}

func (r *CreateModelServiceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateModelServiceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "ServiceGroupId")
	delete(f, "ServiceGroupName")
	delete(f, "ServiceDescription")
	delete(f, "ChargeType")
	delete(f, "ResourceGroupId")
	delete(f, "ModelInfo")
	delete(f, "ImageInfo")
	delete(f, "Env")
	delete(f, "Resources")
	delete(f, "InstanceType")
	delete(f, "ScaleMode")
	delete(f, "Replicas")
	delete(f, "HorizontalPodAutoscaler")
	delete(f, "LogEnable")
	delete(f, "LogConfig")
	delete(f, "AuthorizationEnable")
	delete(f, "Tags")
	delete(f, "NewVersion")
	delete(f, "CronScaleJobs")
	delete(f, "ScaleStrategy")
	delete(f, "HybridBillingPrepaidReplicas")
	delete(f, "CreateSource")
	delete(f, "ModelHotUpdateEnable")
	delete(f, "ScheduledAction")
	delete(f, "VolumeMount")
	delete(f, "ServiceLimit")
	delete(f, "CallbackUrl")
	delete(f, "ModelTurboEnable")
	delete(f, "ServiceCategory")
	delete(f, "Command")
	delete(f, "ServiceEIP")
	delete(f, "CommandBase64")
	delete(f, "ServicePort")
	delete(f, "DeployType")
	delete(f, "InstancePerReplicas")
	delete(f, "TerminationGracePeriodSeconds")
	delete(f, "PreStopCommand")
	delete(f, "GrpcEnable")
	delete(f, "HealthProbe")
	delete(f, "RollingUpdate")
	delete(f, "Sidecar")
	delete(f, "VolumeMounts")
	delete(f, "SchedulingStrategy")
	delete(f, "GatewayLogConfig")
	delete(f, "GatewayConfig")
	delete(f, "ResourceSupplyAttribute")
	delete(f, "InferTemplateId")
	delete(f, "Priority")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateModelServiceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateModelServiceResponseParams struct {
	// <p>生成的模型服务</p>
	Service *Service `json:"Service,omitnil,omitempty" name:"Service"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateModelServiceResponse struct {
	*tchttp.BaseResponse
	Response *CreateModelServiceResponseParams `json:"Response"`
}

func (r *CreateModelServiceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateModelServiceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateMountLimitRequestParams struct {
	// 数据源类型英文名
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 存储实例ID
	StorageId *string `json:"StorageId,omitnil,omitempty" name:"StorageId"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 限制开关是否开启，只有开启时才有限制，默认关闭
	LimitMount *bool `json:"LimitMount,omitnil,omitempty" name:"LimitMount"`
}

type CreateMountLimitRequest struct {
	*tchttp.BaseRequest
	
	// 数据源类型英文名
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 存储实例ID
	StorageId *string `json:"StorageId,omitnil,omitempty" name:"StorageId"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 限制开关是否开启，只有开启时才有限制，默认关闭
	LimitMount *bool `json:"LimitMount,omitnil,omitempty" name:"LimitMount"`
}

func (r *CreateMountLimitRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateMountLimitRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Type")
	delete(f, "StorageId")
	delete(f, "TiProjectId")
	delete(f, "LimitMount")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateMountLimitRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateMountLimitResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateMountLimitResponse struct {
	*tchttp.BaseResponse
	Response *CreateMountLimitResponseParams `json:"Response"`
}

func (r *CreateMountLimitResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateMountLimitResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateNotebookImageRequestParams struct {
	// <p>镜像信息</p>
	ImageInfo *ImageInfo `json:"ImageInfo,omitnil,omitempty" name:"ImageInfo"`

	// <p>notebook id</p>
	NotebookId *string `json:"NotebookId,omitnil,omitempty" name:"NotebookId"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>要保存的kernel数组</p>
	Kernels []*string `json:"Kernels,omitnil,omitempty" name:"Kernels"`

	// <p>是否保存到镜像中心</p>
	RegisterToImageCenter *bool `json:"RegisterToImageCenter,omitnil,omitempty" name:"RegisterToImageCenter"`

	// <p>是否忽略无法被冻结的进程</p>
	IgnoreUnfreezableProcesses *bool `json:"IgnoreUnfreezableProcesses,omitnil,omitempty" name:"IgnoreUnfreezableProcesses"`
}

type CreateNotebookImageRequest struct {
	*tchttp.BaseRequest
	
	// <p>镜像信息</p>
	ImageInfo *ImageInfo `json:"ImageInfo,omitnil,omitempty" name:"ImageInfo"`

	// <p>notebook id</p>
	NotebookId *string `json:"NotebookId,omitnil,omitempty" name:"NotebookId"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>要保存的kernel数组</p>
	Kernels []*string `json:"Kernels,omitnil,omitempty" name:"Kernels"`

	// <p>是否保存到镜像中心</p>
	RegisterToImageCenter *bool `json:"RegisterToImageCenter,omitnil,omitempty" name:"RegisterToImageCenter"`

	// <p>是否忽略无法被冻结的进程</p>
	IgnoreUnfreezableProcesses *bool `json:"IgnoreUnfreezableProcesses,omitnil,omitempty" name:"IgnoreUnfreezableProcesses"`
}

func (r *CreateNotebookImageRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateNotebookImageRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ImageInfo")
	delete(f, "NotebookId")
	delete(f, "TiProjectId")
	delete(f, "Kernels")
	delete(f, "RegisterToImageCenter")
	delete(f, "IgnoreUnfreezableProcesses")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateNotebookImageRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateNotebookImageResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateNotebookImageResponse struct {
	*tchttp.BaseResponse
	Response *CreateNotebookImageResponseParams `json:"Response"`
}

func (r *CreateNotebookImageResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateNotebookImageResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateNotebookRequestParams struct {
	// <p>名称。不超过60个字符，仅支持中英文、数字、下划线&quot;_&quot;、短横&quot;-&quot;，只能以中英文、数字开头</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>计算资源付费模式 ，可选值为：<br>PREPAID：预付费，即包年包月<br>POSTPAID_BY_HOUR：按小时后付费</p>
	ChargeType *string `json:"ChargeType,omitnil,omitempty" name:"ChargeType"`

	// <p>计算资源配置</p>
	ResourceConf *ResourceConf `json:"ResourceConf,omitnil,omitempty" name:"ResourceConf"`

	// <p>是否上报日志</p>
	LogEnable *bool `json:"LogEnable,omitnil,omitempty" name:"LogEnable"`

	// <p>是否ROOT权限</p>
	RootAccess *bool `json:"RootAccess,omitnil,omitempty" name:"RootAccess"`

	// <p>是否自动停止</p>
	AutoStopping *bool `json:"AutoStopping,omitnil,omitempty" name:"AutoStopping"`

	// <p>是否访问公网</p>
	DirectInternetAccess *bool `json:"DirectInternetAccess,omitnil,omitempty" name:"DirectInternetAccess"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>资源组ID(for预付费)</p>
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// <p>Vpc-Id</p>
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// <p>子网Id</p>
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`

	// <p>存储的类型。取值包含：<br>FREE：预付费的免费存储<br>CLOUD_PREMIUM：高性能云硬盘<br>CLOUD_SSD：SSD云硬盘<br>CFS：CFS存储<br>CFS_TURBO：CFS Turbo存储<br>GooseFSx：GooseFSx存储</p>
	VolumeSourceType *string `json:"VolumeSourceType,omitnil,omitempty" name:"VolumeSourceType"`

	// <p>云硬盘存储卷大小，单位GB</p>
	VolumeSizeInGB *uint64 `json:"VolumeSizeInGB,omitnil,omitempty" name:"VolumeSizeInGB"`

	// <p>CFS存储的配置</p>
	VolumeSourceCFS *CFSConfig `json:"VolumeSourceCFS,omitnil,omitempty" name:"VolumeSourceCFS"`

	// <p>日志配置</p>
	LogConfig *LogConfig `json:"LogConfig,omitnil,omitempty" name:"LogConfig"`

	// <p>生命周期脚本的ID</p>
	LifecycleScriptId *string `json:"LifecycleScriptId,omitnil,omitempty" name:"LifecycleScriptId"`

	// <p>默认GIT存储库的ID</p>
	DefaultCodeRepoId *string `json:"DefaultCodeRepoId,omitnil,omitempty" name:"DefaultCodeRepoId"`

	// <p>其他GIT存储库的ID，最多3个</p>
	AdditionalCodeRepoIds []*string `json:"AdditionalCodeRepoIds,omitnil,omitempty" name:"AdditionalCodeRepoIds"`

	// <p>自动停止时间，单位小时</p>
	AutomaticStopTime *uint64 `json:"AutomaticStopTime,omitnil,omitempty" name:"AutomaticStopTime"`

	// <p>标签配置</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>数据存储挂载配置</p>
	DataConfigs []*DataConfig `json:"DataConfigs,omitnil,omitempty" name:"DataConfigs"`

	// <p>镜像信息</p>
	ImageInfo *ImageInfo `json:"ImageInfo,omitnil,omitempty" name:"ImageInfo"`

	// <p>镜像类型，包括SYSTEM、TCR、CCR</p>
	ImageType *string `json:"ImageType,omitnil,omitempty" name:"ImageType"`

	// <p>SSH配置信息</p>
	SSHConfig *SSHConfig `json:"SSHConfig,omitnil,omitempty" name:"SSHConfig"`

	// <p>GooseFS存储配置</p>
	VolumeSourceGooseFS *GooseFS `json:"VolumeSourceGooseFS,omitnil,omitempty" name:"VolumeSourceGooseFS"`

	// <p>自定义环境变量</p>
	Envs []*EnvVar `json:"Envs,omitnil,omitempty" name:"Envs"`

	// <p>暴露开发机服务端口信息</p>
	ExposePortConfig *ExposePortConfig `json:"ExposePortConfig,omitnil,omitempty" name:"ExposePortConfig"`

	// <p>系统盘信息</p>
	SystemDiskConfig *SystemDiskConfig `json:"SystemDiskConfig,omitnil,omitempty" name:"SystemDiskConfig"`

	// <p>描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>Isaac Sim GUI 配置</p>
	IsaacSimConfig *IsaacSimConfig `json:"IsaacSimConfig,omitnil,omitempty" name:"IsaacSimConfig"`

	// <p>开发机 worker 配置</p>
	WorkerConfig *WorkerConfig `json:"WorkerConfig,omitnil,omitempty" name:"WorkerConfig"`

	// <p>资源供应属性</p>
	ResourceSupplyAttribute *ResourceSupplyAttribute `json:"ResourceSupplyAttribute,omitnil,omitempty" name:"ResourceSupplyAttribute"`

	// <p>队列ID</p>
	Queues []*string `json:"Queues,omitnil,omitempty" name:"Queues"`
}

type CreateNotebookRequest struct {
	*tchttp.BaseRequest
	
	// <p>名称。不超过60个字符，仅支持中英文、数字、下划线&quot;_&quot;、短横&quot;-&quot;，只能以中英文、数字开头</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>计算资源付费模式 ，可选值为：<br>PREPAID：预付费，即包年包月<br>POSTPAID_BY_HOUR：按小时后付费</p>
	ChargeType *string `json:"ChargeType,omitnil,omitempty" name:"ChargeType"`

	// <p>计算资源配置</p>
	ResourceConf *ResourceConf `json:"ResourceConf,omitnil,omitempty" name:"ResourceConf"`

	// <p>是否上报日志</p>
	LogEnable *bool `json:"LogEnable,omitnil,omitempty" name:"LogEnable"`

	// <p>是否ROOT权限</p>
	RootAccess *bool `json:"RootAccess,omitnil,omitempty" name:"RootAccess"`

	// <p>是否自动停止</p>
	AutoStopping *bool `json:"AutoStopping,omitnil,omitempty" name:"AutoStopping"`

	// <p>是否访问公网</p>
	DirectInternetAccess *bool `json:"DirectInternetAccess,omitnil,omitempty" name:"DirectInternetAccess"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>资源组ID(for预付费)</p>
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// <p>Vpc-Id</p>
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// <p>子网Id</p>
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`

	// <p>存储的类型。取值包含：<br>FREE：预付费的免费存储<br>CLOUD_PREMIUM：高性能云硬盘<br>CLOUD_SSD：SSD云硬盘<br>CFS：CFS存储<br>CFS_TURBO：CFS Turbo存储<br>GooseFSx：GooseFSx存储</p>
	VolumeSourceType *string `json:"VolumeSourceType,omitnil,omitempty" name:"VolumeSourceType"`

	// <p>云硬盘存储卷大小，单位GB</p>
	VolumeSizeInGB *uint64 `json:"VolumeSizeInGB,omitnil,omitempty" name:"VolumeSizeInGB"`

	// <p>CFS存储的配置</p>
	VolumeSourceCFS *CFSConfig `json:"VolumeSourceCFS,omitnil,omitempty" name:"VolumeSourceCFS"`

	// <p>日志配置</p>
	LogConfig *LogConfig `json:"LogConfig,omitnil,omitempty" name:"LogConfig"`

	// <p>生命周期脚本的ID</p>
	LifecycleScriptId *string `json:"LifecycleScriptId,omitnil,omitempty" name:"LifecycleScriptId"`

	// <p>默认GIT存储库的ID</p>
	DefaultCodeRepoId *string `json:"DefaultCodeRepoId,omitnil,omitempty" name:"DefaultCodeRepoId"`

	// <p>其他GIT存储库的ID，最多3个</p>
	AdditionalCodeRepoIds []*string `json:"AdditionalCodeRepoIds,omitnil,omitempty" name:"AdditionalCodeRepoIds"`

	// <p>自动停止时间，单位小时</p>
	AutomaticStopTime *uint64 `json:"AutomaticStopTime,omitnil,omitempty" name:"AutomaticStopTime"`

	// <p>标签配置</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>数据存储挂载配置</p>
	DataConfigs []*DataConfig `json:"DataConfigs,omitnil,omitempty" name:"DataConfigs"`

	// <p>镜像信息</p>
	ImageInfo *ImageInfo `json:"ImageInfo,omitnil,omitempty" name:"ImageInfo"`

	// <p>镜像类型，包括SYSTEM、TCR、CCR</p>
	ImageType *string `json:"ImageType,omitnil,omitempty" name:"ImageType"`

	// <p>SSH配置信息</p>
	SSHConfig *SSHConfig `json:"SSHConfig,omitnil,omitempty" name:"SSHConfig"`

	// <p>GooseFS存储配置</p>
	VolumeSourceGooseFS *GooseFS `json:"VolumeSourceGooseFS,omitnil,omitempty" name:"VolumeSourceGooseFS"`

	// <p>自定义环境变量</p>
	Envs []*EnvVar `json:"Envs,omitnil,omitempty" name:"Envs"`

	// <p>暴露开发机服务端口信息</p>
	ExposePortConfig *ExposePortConfig `json:"ExposePortConfig,omitnil,omitempty" name:"ExposePortConfig"`

	// <p>系统盘信息</p>
	SystemDiskConfig *SystemDiskConfig `json:"SystemDiskConfig,omitnil,omitempty" name:"SystemDiskConfig"`

	// <p>描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>Isaac Sim GUI 配置</p>
	IsaacSimConfig *IsaacSimConfig `json:"IsaacSimConfig,omitnil,omitempty" name:"IsaacSimConfig"`

	// <p>开发机 worker 配置</p>
	WorkerConfig *WorkerConfig `json:"WorkerConfig,omitnil,omitempty" name:"WorkerConfig"`

	// <p>资源供应属性</p>
	ResourceSupplyAttribute *ResourceSupplyAttribute `json:"ResourceSupplyAttribute,omitnil,omitempty" name:"ResourceSupplyAttribute"`

	// <p>队列ID</p>
	Queues []*string `json:"Queues,omitnil,omitempty" name:"Queues"`
}

func (r *CreateNotebookRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateNotebookRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Name")
	delete(f, "ChargeType")
	delete(f, "ResourceConf")
	delete(f, "LogEnable")
	delete(f, "RootAccess")
	delete(f, "AutoStopping")
	delete(f, "DirectInternetAccess")
	delete(f, "TiProjectId")
	delete(f, "ResourceGroupId")
	delete(f, "VpcId")
	delete(f, "SubnetId")
	delete(f, "VolumeSourceType")
	delete(f, "VolumeSizeInGB")
	delete(f, "VolumeSourceCFS")
	delete(f, "LogConfig")
	delete(f, "LifecycleScriptId")
	delete(f, "DefaultCodeRepoId")
	delete(f, "AdditionalCodeRepoIds")
	delete(f, "AutomaticStopTime")
	delete(f, "Tags")
	delete(f, "DataConfigs")
	delete(f, "ImageInfo")
	delete(f, "ImageType")
	delete(f, "SSHConfig")
	delete(f, "VolumeSourceGooseFS")
	delete(f, "Envs")
	delete(f, "ExposePortConfig")
	delete(f, "SystemDiskConfig")
	delete(f, "Description")
	delete(f, "IsaacSimConfig")
	delete(f, "WorkerConfig")
	delete(f, "ResourceSupplyAttribute")
	delete(f, "Queues")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateNotebookRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateNotebookResponseParams struct {
	// <p>notebook标志</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateNotebookResponse struct {
	*tchttp.BaseResponse
	Response *CreateNotebookResponseParams `json:"Response"`
}

func (r *CreateNotebookResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateNotebookResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateObjectiveEvaluationDraftRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 任务ID（如果是基于已创建的草稿进行编辑，保存时需要填写TaskId）
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 用户创建草稿时需要提供名称，以重名校验
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 草稿内容，完全由前端解析、控制的字符串，后端不作修改
	Content *string `json:"Content,omitnil,omitempty" name:"Content"`

	// 标签
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`
}

type CreateObjectiveEvaluationDraftRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 任务ID（如果是基于已创建的草稿进行编辑，保存时需要填写TaskId）
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 用户创建草稿时需要提供名称，以重名校验
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 草稿内容，完全由前端解析、控制的字符串，后端不作修改
	Content *string `json:"Content,omitnil,omitempty" name:"Content"`

	// 标签
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`
}

func (r *CreateObjectiveEvaluationDraftRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateObjectiveEvaluationDraftRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "TaskId")
	delete(f, "Name")
	delete(f, "Content")
	delete(f, "Tags")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateObjectiveEvaluationDraftRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateObjectiveEvaluationDraftResponseParams struct {
	// 任务ID
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateObjectiveEvaluationDraftResponse struct {
	*tchttp.BaseResponse
	Response *CreateObjectiveEvaluationDraftResponseParams `json:"Response"`
}

func (r *CreateObjectiveEvaluationDraftResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateObjectiveEvaluationDraftResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateObjectiveEvaluationRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>模型配置</p>
	Models []*EvalModel `json:"Models,omitnil,omitempty" name:"Models"`

	// <p>描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>创建来源</p>
	CreateSource *string `json:"CreateSource,omitnil,omitempty" name:"CreateSource"`

	// <p>计费</p>
	ChargeType *string `json:"ChargeType,omitnil,omitempty" name:"ChargeType"`

	// <p>资源</p>
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// <p>预付费资源</p>
	Resources *ResourceInfo `json:"Resources,omitnil,omitempty" name:"Resources"`

	// <p>资源类型</p>
	InstanceType *string `json:"InstanceType,omitnil,omitempty" name:"InstanceType"`

	// <p>资源组名称</p>
	ResourceGroupName *string `json:"ResourceGroupName,omitnil,omitempty" name:"ResourceGroupName"`

	// <p>资源组类型</p>
	ResourceGroupSWType *string `json:"ResourceGroupSWType,omitnil,omitempty" name:"ResourceGroupSWType"`

	// <p>部署类型</p>
	DeployType *string `json:"DeployType,omitnil,omitempty" name:"DeployType"`

	// <p>单副本下的实例数，仅在部署类型为DIST时生效，默认1</p>
	InstancePerReplicas *int64 `json:"InstancePerReplicas,omitnil,omitempty" name:"InstancePerReplicas"`

	// <p>标签</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>评测集</p>
	InputDatasets []*SimpleCFSConfig `json:"InputDatasets,omitnil,omitempty" name:"InputDatasets"`

	// <p>后付费资源信息</p>
	InstanceTypeAlias *string `json:"InstanceTypeAlias,omitnil,omitempty" name:"InstanceTypeAlias"`

	// <p>草稿-&gt;任务需填写</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>评测模式</p>
	Mode *string `json:"Mode,omitnil,omitempty" name:"Mode"`

	// <p>自定义评测模式评测集资源</p>
	JobResource *EvaluationResource `json:"JobResource,omitnil,omitempty" name:"JobResource"`

	// <p>评测模板</p>
	EvaluationTemplate *EvaluationTemplate `json:"EvaluationTemplate,omitnil,omitempty" name:"EvaluationTemplate"`

	// <p>评测次数</p>
	Repetition *uint64 `json:"Repetition,omitnil,omitempty" name:"Repetition"`

	// <p>资源供应属性；SupplyType: TIDE 潮汐 / SPOT 竞价 / 空</p>
	ResourceSupplyAttribute *ResourceSupplyAttribute `json:"ResourceSupplyAttribute,omitnil,omitempty" name:"ResourceSupplyAttribute"`
}

type CreateObjectiveEvaluationRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>模型配置</p>
	Models []*EvalModel `json:"Models,omitnil,omitempty" name:"Models"`

	// <p>描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>创建来源</p>
	CreateSource *string `json:"CreateSource,omitnil,omitempty" name:"CreateSource"`

	// <p>计费</p>
	ChargeType *string `json:"ChargeType,omitnil,omitempty" name:"ChargeType"`

	// <p>资源</p>
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// <p>预付费资源</p>
	Resources *ResourceInfo `json:"Resources,omitnil,omitempty" name:"Resources"`

	// <p>资源类型</p>
	InstanceType *string `json:"InstanceType,omitnil,omitempty" name:"InstanceType"`

	// <p>资源组名称</p>
	ResourceGroupName *string `json:"ResourceGroupName,omitnil,omitempty" name:"ResourceGroupName"`

	// <p>资源组类型</p>
	ResourceGroupSWType *string `json:"ResourceGroupSWType,omitnil,omitempty" name:"ResourceGroupSWType"`

	// <p>部署类型</p>
	DeployType *string `json:"DeployType,omitnil,omitempty" name:"DeployType"`

	// <p>单副本下的实例数，仅在部署类型为DIST时生效，默认1</p>
	InstancePerReplicas *int64 `json:"InstancePerReplicas,omitnil,omitempty" name:"InstancePerReplicas"`

	// <p>标签</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>评测集</p>
	InputDatasets []*SimpleCFSConfig `json:"InputDatasets,omitnil,omitempty" name:"InputDatasets"`

	// <p>后付费资源信息</p>
	InstanceTypeAlias *string `json:"InstanceTypeAlias,omitnil,omitempty" name:"InstanceTypeAlias"`

	// <p>草稿-&gt;任务需填写</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>评测模式</p>
	Mode *string `json:"Mode,omitnil,omitempty" name:"Mode"`

	// <p>自定义评测模式评测集资源</p>
	JobResource *EvaluationResource `json:"JobResource,omitnil,omitempty" name:"JobResource"`

	// <p>评测模板</p>
	EvaluationTemplate *EvaluationTemplate `json:"EvaluationTemplate,omitnil,omitempty" name:"EvaluationTemplate"`

	// <p>评测次数</p>
	Repetition *uint64 `json:"Repetition,omitnil,omitempty" name:"Repetition"`

	// <p>资源供应属性；SupplyType: TIDE 潮汐 / SPOT 竞价 / 空</p>
	ResourceSupplyAttribute *ResourceSupplyAttribute `json:"ResourceSupplyAttribute,omitnil,omitempty" name:"ResourceSupplyAttribute"`
}

func (r *CreateObjectiveEvaluationRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateObjectiveEvaluationRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "Name")
	delete(f, "Models")
	delete(f, "Description")
	delete(f, "CreateSource")
	delete(f, "ChargeType")
	delete(f, "ResourceGroupId")
	delete(f, "Resources")
	delete(f, "InstanceType")
	delete(f, "ResourceGroupName")
	delete(f, "ResourceGroupSWType")
	delete(f, "DeployType")
	delete(f, "InstancePerReplicas")
	delete(f, "Tags")
	delete(f, "InputDatasets")
	delete(f, "InstanceTypeAlias")
	delete(f, "TaskId")
	delete(f, "Mode")
	delete(f, "JobResource")
	delete(f, "EvaluationTemplate")
	delete(f, "Repetition")
	delete(f, "ResourceSupplyAttribute")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateObjectiveEvaluationRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateObjectiveEvaluationResponseParams struct {
	// <p>任务id</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateObjectiveEvaluationResponse struct {
	*tchttp.BaseResponse
	Response *CreateObjectiveEvaluationResponseParams `json:"Response"`
}

func (r *CreateObjectiveEvaluationResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateObjectiveEvaluationResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreatePerformanceEvaluationRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>性能评测配置</p>
	PerformanceEvaluation *PerformanceEvaluation `json:"PerformanceEvaluation,omitnil,omitempty" name:"PerformanceEvaluation"`
}

type CreatePerformanceEvaluationRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>性能评测配置</p>
	PerformanceEvaluation *PerformanceEvaluation `json:"PerformanceEvaluation,omitnil,omitempty" name:"PerformanceEvaluation"`
}

func (r *CreatePerformanceEvaluationRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreatePerformanceEvaluationRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "PerformanceEvaluation")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreatePerformanceEvaluationRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreatePerformanceEvaluationResponseParams struct {
	// <p>任务id</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreatePerformanceEvaluationResponse struct {
	*tchttp.BaseResponse
	Response *CreatePerformanceEvaluationResponseParams `json:"Response"`
}

func (r *CreatePerformanceEvaluationResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreatePerformanceEvaluationResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreatePresignedNotebookUrlRequestParams struct {
	// Notebook ID
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

type CreatePresignedNotebookUrlRequest struct {
	*tchttp.BaseRequest
	
	// Notebook ID
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

func (r *CreatePresignedNotebookUrlRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreatePresignedNotebookUrlRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Id")
	delete(f, "TiProjectId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreatePresignedNotebookUrlRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreatePresignedNotebookUrlResponseParams struct {
	// 携带认证TOKEN的URL
	AuthorizedUrl *string `json:"AuthorizedUrl,omitnil,omitempty" name:"AuthorizedUrl"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreatePresignedNotebookUrlResponse struct {
	*tchttp.BaseResponse
	Response *CreatePresignedNotebookUrlResponseParams `json:"Response"`
}

func (r *CreatePresignedNotebookUrlResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreatePresignedNotebookUrlResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateRoleRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>角色名称</p>
	RoleName *string `json:"RoleName,omitnil,omitempty" name:"RoleName"`

	// <p>角色备注</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`
}

type CreateRoleRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>角色名称</p>
	RoleName *string `json:"RoleName,omitnil,omitempty" name:"RoleName"`

	// <p>角色备注</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`
}

func (r *CreateRoleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateRoleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "RoleName")
	delete(f, "Description")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateRoleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateRoleResponseParams struct {
	// <p>角色ID</p>
	RoleId *string `json:"RoleId,omitnil,omitempty" name:"RoleId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateRoleResponse struct {
	*tchttp.BaseResponse
	Response *CreateRoleResponseParams `json:"Response"`
}

func (r *CreateRoleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateRoleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateSubjectiveEvaluationRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>模型配置</p>
	Models []*EvalModel `json:"Models,omitnil,omitempty" name:"Models"`

	// <p>描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>计费</p>
	ChargeType *string `json:"ChargeType,omitnil,omitempty" name:"ChargeType"`

	// <p>资源</p>
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// <p>预付费资源</p>
	Resources *ResourceInfo `json:"Resources,omitnil,omitempty" name:"Resources"`

	// <p>资源类型</p>
	InstanceType *string `json:"InstanceType,omitnil,omitempty" name:"InstanceType"`

	// <p>资源组名称</p>
	ResourceGroupName *string `json:"ResourceGroupName,omitnil,omitempty" name:"ResourceGroupName"`

	// <p>部署类型</p>
	DeployType *string `json:"DeployType,omitnil,omitempty" name:"DeployType"`

	// <p>单副本下的实例数，仅在部署类型为DIST时生效，默认1</p>
	InstancePerReplicas *int64 `json:"InstancePerReplicas,omitnil,omitempty" name:"InstancePerReplicas"`

	// <p>标签</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>评测集</p>
	InputDatasets []*SimpleCFSConfig `json:"InputDatasets,omitnil,omitempty" name:"InputDatasets"`

	// <p>后付费资源信息</p>
	InstanceTypeAlias *string `json:"InstanceTypeAlias,omitnil,omitempty" name:"InstanceTypeAlias"`

	// <p>评测输出配置</p>
	Output *EvaluationOutput `json:"Output,omitnil,omitempty" name:"Output"`

	// <p>资源组纳管/托管类型</p>
	ResourceGroupSWType *string `json:"ResourceGroupSWType,omitnil,omitempty" name:"ResourceGroupSWType"`

	// <p>资源供应属性；SupplyType: TIDE 潮汐 / SPOT 竞价 / 空</p>
	ResourceSupplyAttribute *ResourceSupplyAttribute `json:"ResourceSupplyAttribute,omitnil,omitempty" name:"ResourceSupplyAttribute"`
}

type CreateSubjectiveEvaluationRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>模型配置</p>
	Models []*EvalModel `json:"Models,omitnil,omitempty" name:"Models"`

	// <p>描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>计费</p>
	ChargeType *string `json:"ChargeType,omitnil,omitempty" name:"ChargeType"`

	// <p>资源</p>
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// <p>预付费资源</p>
	Resources *ResourceInfo `json:"Resources,omitnil,omitempty" name:"Resources"`

	// <p>资源类型</p>
	InstanceType *string `json:"InstanceType,omitnil,omitempty" name:"InstanceType"`

	// <p>资源组名称</p>
	ResourceGroupName *string `json:"ResourceGroupName,omitnil,omitempty" name:"ResourceGroupName"`

	// <p>部署类型</p>
	DeployType *string `json:"DeployType,omitnil,omitempty" name:"DeployType"`

	// <p>单副本下的实例数，仅在部署类型为DIST时生效，默认1</p>
	InstancePerReplicas *int64 `json:"InstancePerReplicas,omitnil,omitempty" name:"InstancePerReplicas"`

	// <p>标签</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>评测集</p>
	InputDatasets []*SimpleCFSConfig `json:"InputDatasets,omitnil,omitempty" name:"InputDatasets"`

	// <p>后付费资源信息</p>
	InstanceTypeAlias *string `json:"InstanceTypeAlias,omitnil,omitempty" name:"InstanceTypeAlias"`

	// <p>评测输出配置</p>
	Output *EvaluationOutput `json:"Output,omitnil,omitempty" name:"Output"`

	// <p>资源组纳管/托管类型</p>
	ResourceGroupSWType *string `json:"ResourceGroupSWType,omitnil,omitempty" name:"ResourceGroupSWType"`

	// <p>资源供应属性；SupplyType: TIDE 潮汐 / SPOT 竞价 / 空</p>
	ResourceSupplyAttribute *ResourceSupplyAttribute `json:"ResourceSupplyAttribute,omitnil,omitempty" name:"ResourceSupplyAttribute"`
}

func (r *CreateSubjectiveEvaluationRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateSubjectiveEvaluationRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "Name")
	delete(f, "Models")
	delete(f, "Description")
	delete(f, "ChargeType")
	delete(f, "ResourceGroupId")
	delete(f, "Resources")
	delete(f, "InstanceType")
	delete(f, "ResourceGroupName")
	delete(f, "DeployType")
	delete(f, "InstancePerReplicas")
	delete(f, "Tags")
	delete(f, "InputDatasets")
	delete(f, "InstanceTypeAlias")
	delete(f, "Output")
	delete(f, "ResourceGroupSWType")
	delete(f, "ResourceSupplyAttribute")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateSubjectiveEvaluationRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateSubjectiveEvaluationResponseParams struct {
	// <p>任务id</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateSubjectiveEvaluationResponse struct {
	*tchttp.BaseResponse
	Response *CreateSubjectiveEvaluationResponseParams `json:"Response"`
}

func (r *CreateSubjectiveEvaluationResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateSubjectiveEvaluationResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateTrainingModelRequestParams struct {
	// 导入方式
	// MODEL：导入新模型
	// VERSION：导入新版本
	// EXIST：导入现有版本
	ImportMethod *string `json:"ImportMethod,omitnil,omitempty" name:"ImportMethod"`

	// 推理环境来源（SYSTEM/CUSTOM）
	ReasoningEnvironmentSource *string `json:"ReasoningEnvironmentSource,omitnil,omitempty" name:"ReasoningEnvironmentSource"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 模型名称，不超过60个字符，仅支持中英文、数字、下划线"_"、短横"-"，只能以中英文、数字开头
	TrainingModelName *string `json:"TrainingModelName,omitnil,omitempty" name:"TrainingModelName"`

	// 标签配置
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// 训练任务名称
	TrainingJobName *string `json:"TrainingJobName,omitnil,omitempty" name:"TrainingJobName"`

	// 模型来源cos目录，以/结尾
	TrainingModelCosPath *CosPathInfo `json:"TrainingModelCosPath,omitnil,omitempty" name:"TrainingModelCosPath"`

	// 算法框架 （PYTORCH/TENSORFLOW/DETECTRON2/PMML/MMDETECTION/ONNX)
	AlgorithmFramework *string `json:"AlgorithmFramework,omitnil,omitempty" name:"AlgorithmFramework"`

	// 推理环境
	ReasoningEnvironment *string `json:"ReasoningEnvironment,omitnil,omitempty" name:"ReasoningEnvironment"`

	// 训练指标，最多支持1000字符
	TrainingModelIndex *string `json:"TrainingModelIndex,omitnil,omitempty" name:"TrainingModelIndex"`

	// 模型版本
	TrainingModelVersion *string `json:"TrainingModelVersion,omitnil,omitempty" name:"TrainingModelVersion"`

	// 自定义推理环境
	ReasoningImageInfo *ImageInfo `json:"ReasoningImageInfo,omitnil,omitempty" name:"ReasoningImageInfo"`

	// 模型移动方式（CUT/COPY）
	ModelMoveMode *string `json:"ModelMoveMode,omitnil,omitempty" name:"ModelMoveMode"`

	// 训练任务ID
	TrainingJobId *string `json:"TrainingJobId,omitnil,omitempty" name:"TrainingJobId"`

	// 模型ID（导入新模型不需要，导入新版本需要）
	TrainingModelId *string `json:"TrainingModelId,omitnil,omitempty" name:"TrainingModelId"`

	// 模型存储cos目录
	ModelOutputPath *CosPathInfo `json:"ModelOutputPath,omitnil,omitempty" name:"ModelOutputPath"`

	// 模型来源 （JOB/COS）
	TrainingModelSource *string `json:"TrainingModelSource,omitnil,omitempty" name:"TrainingModelSource"`

	// 模型偏好
	TrainingPreference *string `json:"TrainingPreference,omitnil,omitempty" name:"TrainingPreference"`

	// 自动学习任务ID（已废弃）
	AutoMLTaskId *string `json:"AutoMLTaskId,omitnil,omitempty" name:"AutoMLTaskId"`

	// 任务版本
	TrainingJobVersion *string `json:"TrainingJobVersion,omitnil,omitempty" name:"TrainingJobVersion"`

	// 模型版本类型；
	// 枚举值：NORMAL(通用)  ACCELERATE(加速)
	// 注意:  默认为NORMAL
	ModelVersionType *string `json:"ModelVersionType,omitnil,omitempty" name:"ModelVersionType"`

	// 模型格式 （PYTORCH/TORCH_SCRIPT/DETECTRON2/SAVED_MODEL/FROZEN_GRAPH/PMML/MMDETECTION/ONNX/HUGGING_FACE_BERT/HUGGING_FACE_STABLE_DIFFUSION/HUGGING_FACE_STABLE_DIFFUSION_LORA/WEB_UI_STABLE_DIFFUSION）
	ModelFormat *string `json:"ModelFormat,omitnil,omitempty" name:"ModelFormat"`

	// 推理镜像ID
	ReasoningEnvironmentId *string `json:"ReasoningEnvironmentId,omitnil,omitempty" name:"ReasoningEnvironmentId"`

	// 模型自动清理开关(true/false)，当前版本仅支持SAVED_MODEL格式模型
	AutoClean *string `json:"AutoClean,omitnil,omitempty" name:"AutoClean"`

	// 模型数量保留上限(默认值为24个，上限为24，下限为1，步长为1)
	MaxReservedModels *uint64 `json:"MaxReservedModels,omitnil,omitempty" name:"MaxReservedModels"`

	// 模型清理周期(默认值为1分钟，上限为1440，下限为1分钟，步长为1)
	ModelCleanPeriod *uint64 `json:"ModelCleanPeriod,omitnil,omitempty" name:"ModelCleanPeriod"`

	// 是否QAT模型
	IsQAT *bool `json:"IsQAT,omitnil,omitempty" name:"IsQAT"`
}

type CreateTrainingModelRequest struct {
	*tchttp.BaseRequest
	
	// 导入方式
	// MODEL：导入新模型
	// VERSION：导入新版本
	// EXIST：导入现有版本
	ImportMethod *string `json:"ImportMethod,omitnil,omitempty" name:"ImportMethod"`

	// 推理环境来源（SYSTEM/CUSTOM）
	ReasoningEnvironmentSource *string `json:"ReasoningEnvironmentSource,omitnil,omitempty" name:"ReasoningEnvironmentSource"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 模型名称，不超过60个字符，仅支持中英文、数字、下划线"_"、短横"-"，只能以中英文、数字开头
	TrainingModelName *string `json:"TrainingModelName,omitnil,omitempty" name:"TrainingModelName"`

	// 标签配置
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// 训练任务名称
	TrainingJobName *string `json:"TrainingJobName,omitnil,omitempty" name:"TrainingJobName"`

	// 模型来源cos目录，以/结尾
	TrainingModelCosPath *CosPathInfo `json:"TrainingModelCosPath,omitnil,omitempty" name:"TrainingModelCosPath"`

	// 算法框架 （PYTORCH/TENSORFLOW/DETECTRON2/PMML/MMDETECTION/ONNX)
	AlgorithmFramework *string `json:"AlgorithmFramework,omitnil,omitempty" name:"AlgorithmFramework"`

	// 推理环境
	ReasoningEnvironment *string `json:"ReasoningEnvironment,omitnil,omitempty" name:"ReasoningEnvironment"`

	// 训练指标，最多支持1000字符
	TrainingModelIndex *string `json:"TrainingModelIndex,omitnil,omitempty" name:"TrainingModelIndex"`

	// 模型版本
	TrainingModelVersion *string `json:"TrainingModelVersion,omitnil,omitempty" name:"TrainingModelVersion"`

	// 自定义推理环境
	ReasoningImageInfo *ImageInfo `json:"ReasoningImageInfo,omitnil,omitempty" name:"ReasoningImageInfo"`

	// 模型移动方式（CUT/COPY）
	ModelMoveMode *string `json:"ModelMoveMode,omitnil,omitempty" name:"ModelMoveMode"`

	// 训练任务ID
	TrainingJobId *string `json:"TrainingJobId,omitnil,omitempty" name:"TrainingJobId"`

	// 模型ID（导入新模型不需要，导入新版本需要）
	TrainingModelId *string `json:"TrainingModelId,omitnil,omitempty" name:"TrainingModelId"`

	// 模型存储cos目录
	ModelOutputPath *CosPathInfo `json:"ModelOutputPath,omitnil,omitempty" name:"ModelOutputPath"`

	// 模型来源 （JOB/COS）
	TrainingModelSource *string `json:"TrainingModelSource,omitnil,omitempty" name:"TrainingModelSource"`

	// 模型偏好
	TrainingPreference *string `json:"TrainingPreference,omitnil,omitempty" name:"TrainingPreference"`

	// 自动学习任务ID（已废弃）
	AutoMLTaskId *string `json:"AutoMLTaskId,omitnil,omitempty" name:"AutoMLTaskId"`

	// 任务版本
	TrainingJobVersion *string `json:"TrainingJobVersion,omitnil,omitempty" name:"TrainingJobVersion"`

	// 模型版本类型；
	// 枚举值：NORMAL(通用)  ACCELERATE(加速)
	// 注意:  默认为NORMAL
	ModelVersionType *string `json:"ModelVersionType,omitnil,omitempty" name:"ModelVersionType"`

	// 模型格式 （PYTORCH/TORCH_SCRIPT/DETECTRON2/SAVED_MODEL/FROZEN_GRAPH/PMML/MMDETECTION/ONNX/HUGGING_FACE_BERT/HUGGING_FACE_STABLE_DIFFUSION/HUGGING_FACE_STABLE_DIFFUSION_LORA/WEB_UI_STABLE_DIFFUSION）
	ModelFormat *string `json:"ModelFormat,omitnil,omitempty" name:"ModelFormat"`

	// 推理镜像ID
	ReasoningEnvironmentId *string `json:"ReasoningEnvironmentId,omitnil,omitempty" name:"ReasoningEnvironmentId"`

	// 模型自动清理开关(true/false)，当前版本仅支持SAVED_MODEL格式模型
	AutoClean *string `json:"AutoClean,omitnil,omitempty" name:"AutoClean"`

	// 模型数量保留上限(默认值为24个，上限为24，下限为1，步长为1)
	MaxReservedModels *uint64 `json:"MaxReservedModels,omitnil,omitempty" name:"MaxReservedModels"`

	// 模型清理周期(默认值为1分钟，上限为1440，下限为1分钟，步长为1)
	ModelCleanPeriod *uint64 `json:"ModelCleanPeriod,omitnil,omitempty" name:"ModelCleanPeriod"`

	// 是否QAT模型
	IsQAT *bool `json:"IsQAT,omitnil,omitempty" name:"IsQAT"`
}

func (r *CreateTrainingModelRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateTrainingModelRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ImportMethod")
	delete(f, "ReasoningEnvironmentSource")
	delete(f, "TiProjectId")
	delete(f, "TrainingModelName")
	delete(f, "Tags")
	delete(f, "TrainingJobName")
	delete(f, "TrainingModelCosPath")
	delete(f, "AlgorithmFramework")
	delete(f, "ReasoningEnvironment")
	delete(f, "TrainingModelIndex")
	delete(f, "TrainingModelVersion")
	delete(f, "ReasoningImageInfo")
	delete(f, "ModelMoveMode")
	delete(f, "TrainingJobId")
	delete(f, "TrainingModelId")
	delete(f, "ModelOutputPath")
	delete(f, "TrainingModelSource")
	delete(f, "TrainingPreference")
	delete(f, "AutoMLTaskId")
	delete(f, "TrainingJobVersion")
	delete(f, "ModelVersionType")
	delete(f, "ModelFormat")
	delete(f, "ReasoningEnvironmentId")
	delete(f, "AutoClean")
	delete(f, "MaxReservedModels")
	delete(f, "ModelCleanPeriod")
	delete(f, "IsQAT")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateTrainingModelRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateTrainingModelResponseParams struct {
	// 模型ID，TrainingModel ID
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// 模型版本ID
	TrainingModelVersionId *string `json:"TrainingModelVersionId,omitnil,omitempty" name:"TrainingModelVersionId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateTrainingModelResponse struct {
	*tchttp.BaseResponse
	Response *CreateTrainingModelResponseParams `json:"Response"`
}

func (r *CreateTrainingModelResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateTrainingModelResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateTrainingTaskRequestParams struct {
	// <p>训练任务名称，不超过256个字符，仅支持中英文、数字、下划线&quot;_&quot;、短横&quot;-&quot;，只能以中英文、数字开头</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>计费模式，eg：PREPAID 包年包月（资源组）;<br>POSTPAID_BY_HOUR 按量计费</p>
	ChargeType *string `json:"ChargeType,omitnil,omitempty" name:"ChargeType"`

	// <p>资源配置，需填写对应算力规格ID和节点数量，算力规格ID查询接口为DescribeBillingSpecsPrice，eg：[{&quot;Role&quot;:&quot;WORKER&quot;, &quot;InstanceType&quot;: &quot;TI.S.MEDIUM.POST&quot;, &quot;InstanceNum&quot;: 1}]</p>
	ResourceConfigInfos []*ResourceConfigInfo `json:"ResourceConfigInfos,omitnil,omitempty" name:"ResourceConfigInfos"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>训练框架名称，通过DescribeTrainingFrameworks接口查询，eg：SPARK、PYSPARK、TENSORFLOW、PYTORCH</p>
	FrameworkName *string `json:"FrameworkName,omitnil,omitempty" name:"FrameworkName"`

	// <p>训练框架版本，通过DescribeTrainingFrameworks接口查询，eg：1.15、1.9</p>
	FrameworkVersion *string `json:"FrameworkVersion,omitnil,omitempty" name:"FrameworkVersion"`

	// <p>训练框架环境，通过DescribeTrainingFrameworks接口查询，eg：tf1.15-py3.7-cpu、torch1.9-py3.8-cuda11.1-gpu</p>
	FrameworkEnvironment *string `json:"FrameworkEnvironment,omitnil,omitempty" name:"FrameworkEnvironment"`

	// <p>预付费专用资源组ID，通过DescribeBillingResourceGroups接口查询</p>
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// <p>标签配置</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>自定义镜像信息</p>
	ImageInfo *ImageInfo `json:"ImageInfo,omitnil,omitempty" name:"ImageInfo"`

	// <p>COS代码包路径</p>
	CodePackagePath *CosPathInfo `json:"CodePackagePath,omitnil,omitempty" name:"CodePackagePath"`

	// <p>任务的启动命令，按任务训练模式输入，如遇特殊字符导致配置失败，可使用EncodedStartCmdInfo参数</p>
	StartCmdInfo *StartCmdInfo `json:"StartCmdInfo,omitnil,omitempty" name:"StartCmdInfo"`

	// <p>训练模式，通过DescribeTrainingFrameworks接口查询，eg：PS_WORKER、DDP、MPI、HOROVOD</p>
	TrainingMode *string `json:"TrainingMode,omitnil,omitempty" name:"TrainingMode"`

	// <p>数据配置，数量不超过10个</p>
	DataConfigs []*DataConfig `json:"DataConfigs,omitnil,omitempty" name:"DataConfigs"`

	// <p>VPC Id</p>
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// <p>子网Id</p>
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`

	// <p>COS训练输出路径</p>
	Output *CosPathInfo `json:"Output,omitnil,omitempty" name:"Output"`

	// <p>CLS日志配置</p>
	LogConfig *LogConfig `json:"LogConfig,omitnil,omitempty" name:"LogConfig"`

	// <p>调优参数，不超过2048个字符</p>
	TuningParameters *string `json:"TuningParameters,omitnil,omitempty" name:"TuningParameters"`

	// <p>是否上报日志</p>
	LogEnable *bool `json:"LogEnable,omitnil,omitempty" name:"LogEnable"`

	// <p>备注，不超过1024个字符</p>
	Remark *string `json:"Remark,omitnil,omitempty" name:"Remark"`

	// <p>数据来源，eg：DATASET、COS、CFS、CFSTurbo、HDFS、GooseFSx</p>
	DataSource *string `json:"DataSource,omitnil,omitempty" name:"DataSource"`

	// <p>回调地址，用于创建/启动/停止训练任务的异步回调。回调格式&amp;内容详见：<a href="https://cloud.tencent.com/document/product/851/84292">[TI-ONE接口回调说明]</a></p>
	CallbackUrl *string `json:"CallbackUrl,omitnil,omitempty" name:"CallbackUrl"`

	// <p>配置调度策略</p>
	SchedulePolicy *SchedulePolicy `json:"SchedulePolicy,omitnil,omitempty" name:"SchedulePolicy"`

	// <p>编码后的任务启动命令，与StartCmdInfo同时配置时，仅当前参数生效</p>
	EncodedStartCmdInfo *EncodedStartCmdInfo `json:"EncodedStartCmdInfo,omitnil,omitempty" name:"EncodedStartCmdInfo"`

	// <p>代码仓库配置</p>
	CodeRepos []*CodeRepoConfig `json:"CodeRepos,omitnil,omitempty" name:"CodeRepos"`

	// <p>网络暴露配置</p>
	ExposeNetworkConfig *ExposeNetworkConfig `json:"ExposeNetworkConfig,omitnil,omitempty" name:"ExposeNetworkConfig"`

	// <p>环境变量</p>
	Envs []*EnvVar `json:"Envs,omitnil,omitempty" name:"Envs"`

	// <p>训练诊断工具配置</p>
	TrainToolConfig *TrainToolConfig `json:"TrainToolConfig,omitnil,omitempty" name:"TrainToolConfig"`

	// <p>资源供应属性</p>
	ResourceSupplyAttribute *ResourceSupplyAttribute `json:"ResourceSupplyAttribute,omitnil,omitempty" name:"ResourceSupplyAttribute"`

	// <p>队列ID</p>
	Queues []*string `json:"Queues,omitnil,omitempty" name:"Queues"`
}

type CreateTrainingTaskRequest struct {
	*tchttp.BaseRequest
	
	// <p>训练任务名称，不超过256个字符，仅支持中英文、数字、下划线&quot;_&quot;、短横&quot;-&quot;，只能以中英文、数字开头</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>计费模式，eg：PREPAID 包年包月（资源组）;<br>POSTPAID_BY_HOUR 按量计费</p>
	ChargeType *string `json:"ChargeType,omitnil,omitempty" name:"ChargeType"`

	// <p>资源配置，需填写对应算力规格ID和节点数量，算力规格ID查询接口为DescribeBillingSpecsPrice，eg：[{&quot;Role&quot;:&quot;WORKER&quot;, &quot;InstanceType&quot;: &quot;TI.S.MEDIUM.POST&quot;, &quot;InstanceNum&quot;: 1}]</p>
	ResourceConfigInfos []*ResourceConfigInfo `json:"ResourceConfigInfos,omitnil,omitempty" name:"ResourceConfigInfos"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>训练框架名称，通过DescribeTrainingFrameworks接口查询，eg：SPARK、PYSPARK、TENSORFLOW、PYTORCH</p>
	FrameworkName *string `json:"FrameworkName,omitnil,omitempty" name:"FrameworkName"`

	// <p>训练框架版本，通过DescribeTrainingFrameworks接口查询，eg：1.15、1.9</p>
	FrameworkVersion *string `json:"FrameworkVersion,omitnil,omitempty" name:"FrameworkVersion"`

	// <p>训练框架环境，通过DescribeTrainingFrameworks接口查询，eg：tf1.15-py3.7-cpu、torch1.9-py3.8-cuda11.1-gpu</p>
	FrameworkEnvironment *string `json:"FrameworkEnvironment,omitnil,omitempty" name:"FrameworkEnvironment"`

	// <p>预付费专用资源组ID，通过DescribeBillingResourceGroups接口查询</p>
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// <p>标签配置</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>自定义镜像信息</p>
	ImageInfo *ImageInfo `json:"ImageInfo,omitnil,omitempty" name:"ImageInfo"`

	// <p>COS代码包路径</p>
	CodePackagePath *CosPathInfo `json:"CodePackagePath,omitnil,omitempty" name:"CodePackagePath"`

	// <p>任务的启动命令，按任务训练模式输入，如遇特殊字符导致配置失败，可使用EncodedStartCmdInfo参数</p>
	StartCmdInfo *StartCmdInfo `json:"StartCmdInfo,omitnil,omitempty" name:"StartCmdInfo"`

	// <p>训练模式，通过DescribeTrainingFrameworks接口查询，eg：PS_WORKER、DDP、MPI、HOROVOD</p>
	TrainingMode *string `json:"TrainingMode,omitnil,omitempty" name:"TrainingMode"`

	// <p>数据配置，数量不超过10个</p>
	DataConfigs []*DataConfig `json:"DataConfigs,omitnil,omitempty" name:"DataConfigs"`

	// <p>VPC Id</p>
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// <p>子网Id</p>
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`

	// <p>COS训练输出路径</p>
	Output *CosPathInfo `json:"Output,omitnil,omitempty" name:"Output"`

	// <p>CLS日志配置</p>
	LogConfig *LogConfig `json:"LogConfig,omitnil,omitempty" name:"LogConfig"`

	// <p>调优参数，不超过2048个字符</p>
	TuningParameters *string `json:"TuningParameters,omitnil,omitempty" name:"TuningParameters"`

	// <p>是否上报日志</p>
	LogEnable *bool `json:"LogEnable,omitnil,omitempty" name:"LogEnable"`

	// <p>备注，不超过1024个字符</p>
	Remark *string `json:"Remark,omitnil,omitempty" name:"Remark"`

	// <p>数据来源，eg：DATASET、COS、CFS、CFSTurbo、HDFS、GooseFSx</p>
	DataSource *string `json:"DataSource,omitnil,omitempty" name:"DataSource"`

	// <p>回调地址，用于创建/启动/停止训练任务的异步回调。回调格式&amp;内容详见：<a href="https://cloud.tencent.com/document/product/851/84292">[TI-ONE接口回调说明]</a></p>
	CallbackUrl *string `json:"CallbackUrl,omitnil,omitempty" name:"CallbackUrl"`

	// <p>配置调度策略</p>
	SchedulePolicy *SchedulePolicy `json:"SchedulePolicy,omitnil,omitempty" name:"SchedulePolicy"`

	// <p>编码后的任务启动命令，与StartCmdInfo同时配置时，仅当前参数生效</p>
	EncodedStartCmdInfo *EncodedStartCmdInfo `json:"EncodedStartCmdInfo,omitnil,omitempty" name:"EncodedStartCmdInfo"`

	// <p>代码仓库配置</p>
	CodeRepos []*CodeRepoConfig `json:"CodeRepos,omitnil,omitempty" name:"CodeRepos"`

	// <p>网络暴露配置</p>
	ExposeNetworkConfig *ExposeNetworkConfig `json:"ExposeNetworkConfig,omitnil,omitempty" name:"ExposeNetworkConfig"`

	// <p>环境变量</p>
	Envs []*EnvVar `json:"Envs,omitnil,omitempty" name:"Envs"`

	// <p>训练诊断工具配置</p>
	TrainToolConfig *TrainToolConfig `json:"TrainToolConfig,omitnil,omitempty" name:"TrainToolConfig"`

	// <p>资源供应属性</p>
	ResourceSupplyAttribute *ResourceSupplyAttribute `json:"ResourceSupplyAttribute,omitnil,omitempty" name:"ResourceSupplyAttribute"`

	// <p>队列ID</p>
	Queues []*string `json:"Queues,omitnil,omitempty" name:"Queues"`
}

func (r *CreateTrainingTaskRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateTrainingTaskRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Name")
	delete(f, "ChargeType")
	delete(f, "ResourceConfigInfos")
	delete(f, "TiProjectId")
	delete(f, "FrameworkName")
	delete(f, "FrameworkVersion")
	delete(f, "FrameworkEnvironment")
	delete(f, "ResourceGroupId")
	delete(f, "Tags")
	delete(f, "ImageInfo")
	delete(f, "CodePackagePath")
	delete(f, "StartCmdInfo")
	delete(f, "TrainingMode")
	delete(f, "DataConfigs")
	delete(f, "VpcId")
	delete(f, "SubnetId")
	delete(f, "Output")
	delete(f, "LogConfig")
	delete(f, "TuningParameters")
	delete(f, "LogEnable")
	delete(f, "Remark")
	delete(f, "DataSource")
	delete(f, "CallbackUrl")
	delete(f, "SchedulePolicy")
	delete(f, "EncodedStartCmdInfo")
	delete(f, "CodeRepos")
	delete(f, "ExposeNetworkConfig")
	delete(f, "Envs")
	delete(f, "TrainToolConfig")
	delete(f, "ResourceSupplyAttribute")
	delete(f, "Queues")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateTrainingTaskRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateTrainingTaskResponseParams struct {
	// <p>训练任务ID</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateTrainingTaskResponse struct {
	*tchttp.BaseResponse
	Response *CreateTrainingTaskResponseParams `json:"Response"`
}

func (r *CreateTrainingTaskResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateTrainingTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CronScaleJob struct {
	// Cron表达式，标识任务的执行时间，精确到分钟级
	Schedule *string `json:"Schedule,omitnil,omitempty" name:"Schedule"`

	// 定时任务名
	// 注意：此字段可能返回 null，表示取不到有效值。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 目标实例数
	// 注意：此字段可能返回 null，表示取不到有效值。
	TargetReplicas *int64 `json:"TargetReplicas,omitnil,omitempty" name:"TargetReplicas"`

	// 目标min
	// 注意：此字段可能返回 null，表示取不到有效值。
	MinReplicas *int64 `json:"MinReplicas,omitnil,omitempty" name:"MinReplicas"`

	// 目标max
	// 注意：此字段可能返回 null，表示取不到有效值。
	MaxReplicas *int64 `json:"MaxReplicas,omitnil,omitempty" name:"MaxReplicas"`

	// 例外时间，Cron表达式，在对应时间内不执行任务。最多支持3条。
	// 注意：此字段可能返回 null，表示取不到有效值。
	ExcludeDates []*string `json:"ExcludeDates,omitnil,omitempty" name:"ExcludeDates"`
}

type CrossAccountConfig struct {
	// 跨账号拉取时，被拉取日志所属账号的主账号 Uin
	Uin *string `json:"Uin,omitnil,omitempty" name:"Uin"`

	// 跨账号拉取时使用的角色名称
	RoleName *string `json:"RoleName,omitnil,omitempty" name:"RoleName"`

	// 角色 ARN
	RoleArn *string `json:"RoleArn,omitnil,omitempty" name:"RoleArn"`

	// 外部 ID
	ExternalId *string `json:"ExternalId,omitnil,omitempty" name:"ExternalId"`
}

type CrossTenantENIInfo struct {
	// Pod IP
	// 注意：此字段可能返回 null，表示取不到有效值。
	PrimaryIP *string `json:"PrimaryIP,omitnil,omitempty" name:"PrimaryIP"`

	// Pod Port
	// 注意：此字段可能返回 null，表示取不到有效值。
	Port *string `json:"Port,omitnil,omitempty" name:"Port"`
}

type DataConfig struct {
	// <p>映射路径</p>
	MappingPath *string `json:"MappingPath,omitnil,omitempty" name:"MappingPath"`

	// <p>存储用途，用于标识该数据配置中数据的使用场景。</p><p>枚举值：</p><ul><li>BUILTIN_CODE： 内置代码</li><li>BUILTIN_DATA： 内置数据</li><li>BUILTIN_MODEL： 内置模型</li><li>USER_DATA： 用户数据</li><li>USER_CODE： 用户代码</li><li>USER_MODEL： 用户模型</li><li>OUTPUT： 训练输出</li><li>DEFAULT： 其他</li></ul>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DataSourceUsage *string `json:"DataSourceUsage,omitnil,omitempty" name:"DataSourceUsage"`

	// <p>存储类型，各取值对应的数据结构见下方枚举值说明。</p><p>枚举值：</p><ul><li>DATASET： 数据集，填 DataSetSource</li><li>COS： COS 对象存储，填 COSSource；仅 Train 支持</li><li>COSFS： COS 挂载（COSFS），填 COSSource</li><li>CFS： CFS 文件存储，填 CFSSource</li><li>CFSTurbo： CFSTurbo 文件存储，填 CFSSource；兼容历史字段 CFSTurboSource；仅 Train 支持</li><li>GooseFS： GooseFS 实例，填 GooseFSSource</li><li>GooseFSx： GooseFSx 实例，填 GooseFSSource</li><li>HDFS： HDFS 存储，填 HDFSSource；仅 Train 支持</li><li>LOCAL_DISK： 本地磁盘，填 LocalDiskSource</li><li>HOST_PATH： 宿主机路径，填 HostPathSource</li><li>PUBLIC_DATA_SOURCE： 公有云数据源，填 PublicDataSource</li><li>CLOUD_PREMIUM： 高性能云硬盘（CBS），填 CBSSource，需指定 VolumeSizeInGB；仅 Notebook 支持</li><li>CLOUD_SSD： SSD 云硬盘（CBS），填 CBSSource，需指定 VolumeSizeInGB；仅 Notebook 支持</li><li>FREE： 免费云硬盘（CBS），填 CBSSource；仅 Notebook 支持</li><li>CFS_TURBO： CFSTurbo 文件存储，填 CFSSource；仅 Notebook 支持</li><li>BUILTIN_DATASET： 平台内置数据集，填 DataSetSource</li><li>PRELOAD_FILE： 预加载文件，填 PreloadFileSource</li></ul>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DataSourceType *string `json:"DataSourceType,omitnil,omitempty" name:"DataSourceType"`

	// <p>来自数据集的数据</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DataSetSource *DataSetConfig `json:"DataSetSource,omitnil,omitempty" name:"DataSetSource"`

	// <p>来自cos的数据</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	COSSource *CosPathInfo `json:"COSSource,omitnil,omitempty" name:"COSSource"`

	// <p>来自CFS的数据</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CFSSource *CFSConfig `json:"CFSSource,omitnil,omitempty" name:"CFSSource"`

	// <p>来自HDFS的数据</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	HDFSSource *HDFSConfig `json:"HDFSSource,omitnil,omitempty" name:"HDFSSource"`

	// <p>配置GooseFS的数据</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	GooseFSSource *GooseFS `json:"GooseFSSource,omitnil,omitempty" name:"GooseFSSource"`

	// <p>配置TurboFS的数据</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CFSTurboSource *CFSTurbo `json:"CFSTurboSource,omitnil,omitempty" name:"CFSTurboSource"`

	// <p>来自本地磁盘的信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	LocalDiskSource *LocalDisk `json:"LocalDiskSource,omitnil,omitempty" name:"LocalDiskSource"`

	// <p>CBS配置信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CBSSource *CBSConfig `json:"CBSSource,omitnil,omitempty" name:"CBSSource"`

	// <p>主机路径信息</p>
	HostPathSource *HostPath `json:"HostPathSource,omitnil,omitempty" name:"HostPathSource"`

	// <p>公有云数据源</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	PublicDataSource *PublicDataSourceFS `json:"PublicDataSource,omitnil,omitempty" name:"PublicDataSource"`

	// <p>预加载文件</p>
	PreloadFileSource *PreloadFileSource `json:"PreloadFileSource,omitnil,omitempty" name:"PreloadFileSource"`

	// <p>goosefsx client id</p>
	GooseFSxClientClusterId *string `json:"GooseFSxClientClusterId,omitnil,omitempty" name:"GooseFSxClientClusterId"`

	// <p>是否是只读存储</p>
	ReadOnly *bool `json:"ReadOnly,omitnil,omitempty" name:"ReadOnly"`
}

type DataDisk struct {
	// 云硬盘容量
	// 注意：此字段可能返回 null，表示取不到有效值。
	DiskSize *uint64 `json:"DiskSize,omitnil,omitempty" name:"DiskSize"`

	// 云硬盘类型
	// 注意：此字段可能返回 null，表示取不到有效值。
	DiskType *string `json:"DiskType,omitnil,omitempty" name:"DiskType"`

	// 云硬盘ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	DiskId *string `json:"DiskId,omitnil,omitempty" name:"DiskId"`

	// 是否在CVM实例删除时一并删掉
	// 注意：此字段可能返回 null，表示取不到有效值。
	DeleteWithInstance *bool `json:"DeleteWithInstance,omitnil,omitempty" name:"DeleteWithInstance"`

	// 磁盘快照ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	SnapshotId *string `json:"SnapshotId,omitnil,omitempty" name:"SnapshotId"`

	// 是否加密
	// 注意：此字段可能返回 null，表示取不到有效值。
	Encrypt *bool `json:"Encrypt,omitnil,omitempty" name:"Encrypt"`

	// 加密key的ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	KmsKeyId *string `json:"KmsKeyId,omitnil,omitempty" name:"KmsKeyId"`

	// 云硬盘性能，单位：MB/s
	// 注意：此字段可能返回 null，表示取不到有效值。
	ThroughputPerformance *uint64 `json:"ThroughputPerformance,omitnil,omitempty" name:"ThroughputPerformance"`

	// 所属的独享集群ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	CdcId *string `json:"CdcId,omitnil,omitempty" name:"CdcId"`

	// 突发性能
	// 注意：此字段可能返回 null，表示取不到有效值。
	BurstPerformance *bool `json:"BurstPerformance,omitnil,omitempty" name:"BurstPerformance"`
}

type DataPoint struct {
	// 指标名字
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 值
	Value *float64 `json:"Value,omitnil,omitempty" name:"Value"`
}

type DataSetConfig struct {
	// 数据集ID
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`
}

type DataSourceBrief struct {
	// <p>存储实例ID</p>
	StorageId *string `json:"StorageId,omitnil,omitempty" name:"StorageId"`

	// <p>存储实例名称</p>
	StorageName *string `json:"StorageName,omitnil,omitempty" name:"StorageName"`

	// <p>存储目录</p>
	WorkDir *string `json:"WorkDir,omitnil,omitempty" name:"WorkDir"`

	// <p>数据源读写权限，RW/RO</p>
	Permission *string `json:"Permission,omitnil,omitempty" name:"Permission"`
}

type DataSourceInfo struct {
	// <p>数据源ID</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>数据源名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>创建者uin</p>
	Creator *string `json:"Creator,omitnil,omitempty" name:"Creator"`

	// <p>创建者名称</p>
	CreatorName *string `json:"CreatorName,omitnil,omitempty" name:"CreatorName"`

	// <p>数据源类型英文名</p>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>数据源权限，取值有RW RO</p>
	Permission *string `json:"Permission,omitnil,omitempty" name:"Permission"`

	// <p>数据源所属存储实例ID</p>
	StorageId *string `json:"StorageId,omitnil,omitempty" name:"StorageId"`

	// <p>数据源所属存储实例名称</p>
	StorageName *string `json:"StorageName,omitnil,omitempty" name:"StorageName"`

	// <p>数据源挂载配置</p>
	MountConfigure *MountConfigureInfo `json:"MountConfigure,omitnil,omitempty" name:"MountConfigure"`

	// <p>创建时间, 格式为yyyy-mm-ddThh:mm:ssZ</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>更新时间, 格式为yyyy-mm-ddThh:mm:ssZ</p>
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// <p>限制开关是否开启，只有开启时才有限制</p>
	LimitMount *bool `json:"LimitMount,omitnil,omitempty" name:"LimitMount"`

	// <p>标签配置</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>额外配置,对应存储实例的额外配置</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ExtraConf *StorageExtraConf `json:"ExtraConf,omitnil,omitempty" name:"ExtraConf"`

	// <p>挂载数据源时默认填充的容器内路径</p>
	ContainerPath *string `json:"ContainerPath,omitnil,omitempty" name:"ContainerPath"`
}

type DatasetGroup struct {
	// 数据集ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	DatasetId *string `json:"DatasetId,omitnil,omitempty" name:"DatasetId"`

	// 数据集名称
	// 注意：此字段可能返回 null，表示取不到有效值。
	DatasetName *string `json:"DatasetName,omitnil,omitempty" name:"DatasetName"`

	// 创建者
	// 注意：此字段可能返回 null，表示取不到有效值。
	Creator *string `json:"Creator,omitnil,omitempty" name:"Creator"`

	// 数据集版本
	// 注意：此字段可能返回 null，表示取不到有效值。
	DatasetVersion *string `json:"DatasetVersion,omitnil,omitempty" name:"DatasetVersion"`

	// 数据集类型
	// 注意：此字段可能返回 null，表示取不到有效值。
	DatasetType *string `json:"DatasetType,omitnil,omitempty" name:"DatasetType"`

	// 数据集标签
	// 注意：此字段可能返回 null，表示取不到有效值。
	DatasetTags []*Tag `json:"DatasetTags,omitnil,omitempty" name:"DatasetTags"`

	// 数据集标注任务名称
	// 注意：此字段可能返回 null，表示取不到有效值。
	DatasetAnnotationTaskName *string `json:"DatasetAnnotationTaskName,omitnil,omitempty" name:"DatasetAnnotationTaskName"`

	// 数据集标注任务ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	DatasetAnnotationTaskId *string `json:"DatasetAnnotationTaskId,omitnil,omitempty" name:"DatasetAnnotationTaskId"`

	// 处理进度
	// 注意：此字段可能返回 null，表示取不到有效值。
	Process *uint64 `json:"Process,omitnil,omitempty" name:"Process"`

	// 数据集状态
	// 注意：此字段可能返回 null，表示取不到有效值。
	DatasetStatus *string `json:"DatasetStatus,omitnil,omitempty" name:"DatasetStatus"`

	// 错误详情
	// 注意：此字段可能返回 null，表示取不到有效值。
	ErrorMsg *string `json:"ErrorMsg,omitnil,omitempty" name:"ErrorMsg"`

	// 创建时间
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 更新时间
	// 注意：此字段可能返回 null，表示取不到有效值。
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// 外部关联TASKType
	// 注意：此字段可能返回 null，表示取不到有效值。
	ExternalTaskType *string `json:"ExternalTaskType,omitnil,omitempty" name:"ExternalTaskType"`

	// 数据集大小
	// 注意：此字段可能返回 null，表示取不到有效值。
	DatasetSize *string `json:"DatasetSize,omitnil,omitempty" name:"DatasetSize"`

	// 数据集数据量
	// 注意：此字段可能返回 null，表示取不到有效值。
	FileNum *uint64 `json:"FileNum,omitnil,omitempty" name:"FileNum"`

	// 数据集源COS路径
	// 注意：此字段可能返回 null，表示取不到有效值。
	StorageDataPath *CosPathInfo `json:"StorageDataPath,omitnil,omitempty" name:"StorageDataPath"`

	// 数据集标签存储路径
	// 注意：此字段可能返回 null，表示取不到有效值。
	StorageLabelPath *CosPathInfo `json:"StorageLabelPath,omitnil,omitempty" name:"StorageLabelPath"`

	// 数据集版本聚合详情
	// 注意：此字段可能返回 null，表示取不到有效值。
	DatasetVersions []*DatasetInfo `json:"DatasetVersions,omitnil,omitempty" name:"DatasetVersions"`

	// 数据集标注状态
	// 注意：此字段可能返回 null，表示取不到有效值。
	AnnotationStatus *string `json:"AnnotationStatus,omitnil,omitempty" name:"AnnotationStatus"`

	// 数据集类型
	// 注意：此字段可能返回 null，表示取不到有效值。
	AnnotationType *string `json:"AnnotationType,omitnil,omitempty" name:"AnnotationType"`

	// 数据集标注格式
	// 注意：此字段可能返回 null，表示取不到有效值。
	AnnotationFormat *string `json:"AnnotationFormat,omitnil,omitempty" name:"AnnotationFormat"`

	// 数据集范围
	// 注意：此字段可能返回 null，表示取不到有效值。
	DatasetScope *string `json:"DatasetScope,omitnil,omitempty" name:"DatasetScope"`

	// 数据集OCR子场景
	// 注意：此字段可能返回 null，表示取不到有效值。
	OcrScene *string `json:"OcrScene,omitnil,omitempty" name:"OcrScene"`

	// 数据集字典修改状态
	// 注意：此字段可能返回 null，表示取不到有效值。
	AnnotationKeyStatus *string `json:"AnnotationKeyStatus,omitnil,omitempty" name:"AnnotationKeyStatus"`

	// 文本数据集导入方式
	// 注意：此字段可能返回 null，表示取不到有效值。
	ContentType *string `json:"ContentType,omitnil,omitempty" name:"ContentType"`

	// 数据集建模类别。
	// 注意：此字段可能返回 null，表示取不到有效值。
	DatasetScene *string `json:"DatasetScene,omitnil,omitempty" name:"DatasetScene"`

	// CFS配置
	// 注意：此字段可能返回 null，表示取不到有效值。
	CFSConfig *CFSConfig `json:"CFSConfig,omitnil,omitempty" name:"CFSConfig"`

	// 数据集标签
	// 注意：此字段可能返回 null，表示取不到有效值。
	SceneTags []*string `json:"SceneTags,omitnil,omitempty" name:"SceneTags"`

	// 已标注数量
	// 注意：此字段可能返回 null，表示取不到有效值。
	NumAnnotated *uint64 `json:"NumAnnotated,omitnil,omitempty" name:"NumAnnotated"`

	// 标注规范
	// 注意：此字段可能返回 null，表示取不到有效值。
	AnnotationSpecification *string `json:"AnnotationSpecification,omitnil,omitempty" name:"AnnotationSpecification"`

	// 标注Schema是否配置
	// 注意：此字段可能返回 null，表示取不到有效值。
	AnnotationSchemaConfigured *bool `json:"AnnotationSchemaConfigured,omitnil,omitempty" name:"AnnotationSchemaConfigured"`

	// 创建者名称
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreatorNickname *string `json:"CreatorNickname,omitnil,omitempty" name:"CreatorNickname"`

	// cfs路径是否有修改
	// 注意：此字段可能返回 null，表示取不到有效值。
	IsCfsUpdated *bool `json:"IsCfsUpdated,omitnil,omitempty" name:"IsCfsUpdated"`
}

type DatasetInfo struct {
	// 数据集id
	// 注意：此字段可能返回 null，表示取不到有效值。
	DatasetId *string `json:"DatasetId,omitnil,omitempty" name:"DatasetId"`

	// 数据集名称
	// 注意：此字段可能返回 null，表示取不到有效值。
	DatasetName *string `json:"DatasetName,omitnil,omitempty" name:"DatasetName"`

	// 数据集创建者
	// 注意：此字段可能返回 null，表示取不到有效值。
	Creator *string `json:"Creator,omitnil,omitempty" name:"Creator"`

	// 数据集版本
	// 注意：此字段可能返回 null，表示取不到有效值。
	DatasetVersion *string `json:"DatasetVersion,omitnil,omitempty" name:"DatasetVersion"`

	// 数据集类型
	// 注意：此字段可能返回 null，表示取不到有效值。
	DatasetType *string `json:"DatasetType,omitnil,omitempty" name:"DatasetType"`

	// 数据集标签
	// 注意：此字段可能返回 null，表示取不到有效值。
	DatasetTags []*Tag `json:"DatasetTags,omitnil,omitempty" name:"DatasetTags"`

	// 数据集对应标注任务名称
	// 注意：此字段可能返回 null，表示取不到有效值。
	DatasetAnnotationTaskName *string `json:"DatasetAnnotationTaskName,omitnil,omitempty" name:"DatasetAnnotationTaskName"`

	// 数据集对应标注任务ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	DatasetAnnotationTaskId *string `json:"DatasetAnnotationTaskId,omitnil,omitempty" name:"DatasetAnnotationTaskId"`

	// 处理进度
	// 注意：此字段可能返回 null，表示取不到有效值。
	Process *int64 `json:"Process,omitnil,omitempty" name:"Process"`

	// 数据集状态
	// 注意：此字段可能返回 null，表示取不到有效值。
	DatasetStatus *string `json:"DatasetStatus,omitnil,omitempty" name:"DatasetStatus"`

	// 错误详情
	// 注意：此字段可能返回 null，表示取不到有效值。
	ErrorMsg *string `json:"ErrorMsg,omitnil,omitempty" name:"ErrorMsg"`

	// 数据集创建时间
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 数据集更新时间
	// 注意：此字段可能返回 null，表示取不到有效值。
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// 外部任务类型
	// 注意：此字段可能返回 null，表示取不到有效值。
	ExternalTaskType *string `json:"ExternalTaskType,omitnil,omitempty" name:"ExternalTaskType"`

	// 数据集存储大小
	// 注意：此字段可能返回 null，表示取不到有效值。
	DatasetSize *string `json:"DatasetSize,omitnil,omitempty" name:"DatasetSize"`

	// 数据集数据数量
	// 注意：此字段可能返回 null，表示取不到有效值。
	FileNum *uint64 `json:"FileNum,omitnil,omitempty" name:"FileNum"`

	// 数据集源cos 路径
	// 注意：此字段可能返回 null，表示取不到有效值。
	StorageDataPath *CosPathInfo `json:"StorageDataPath,omitnil,omitempty" name:"StorageDataPath"`

	// 数据集输出cos路径
	// 注意：此字段可能返回 null，表示取不到有效值。
	StorageLabelPath *CosPathInfo `json:"StorageLabelPath,omitnil,omitempty" name:"StorageLabelPath"`

	// 数据集标注状态
	// 注意：此字段可能返回 null，表示取不到有效值。
	AnnotationStatus *string `json:"AnnotationStatus,omitnil,omitempty" name:"AnnotationStatus"`

	// 数据集类型
	// 注意：此字段可能返回 null，表示取不到有效值。
	AnnotationType *string `json:"AnnotationType,omitnil,omitempty" name:"AnnotationType"`

	// 数据集标注格式
	// 注意：此字段可能返回 null，表示取不到有效值。
	AnnotationFormat *string `json:"AnnotationFormat,omitnil,omitempty" name:"AnnotationFormat"`

	// 数据集范围
	// 注意：此字段可能返回 null，表示取不到有效值。
	DatasetScope *string `json:"DatasetScope,omitnil,omitempty" name:"DatasetScope"`

	// 数据集OCR子场景
	// 注意：此字段可能返回 null，表示取不到有效值。
	OcrScene *string `json:"OcrScene,omitnil,omitempty" name:"OcrScene"`

	// 数据集字典修改状态
	// 注意：此字段可能返回 null，表示取不到有效值。
	AnnotationKeyStatus *string `json:"AnnotationKeyStatus,omitnil,omitempty" name:"AnnotationKeyStatus"`

	// 内容类型
	// 注意：此字段可能返回 null，表示取不到有效值。
	ContentType *string `json:"ContentType,omitnil,omitempty" name:"ContentType"`

	// 数据集建模类别。
	// 注意：此字段可能返回 null，表示取不到有效值。
	DatasetScene *string `json:"DatasetScene,omitnil,omitempty" name:"DatasetScene"`

	// CFS配置
	// 注意：此字段可能返回 null，表示取不到有效值。
	CFSConfig *CFSConfig `json:"CFSConfig,omitnil,omitempty" name:"CFSConfig"`

	// 数据集标签
	// 注意：此字段可能返回 null，表示取不到有效值。
	SceneTags []*string `json:"SceneTags,omitnil,omitempty" name:"SceneTags"`

	// 已标注数量
	// 注意：此字段可能返回 null，表示取不到有效值。
	NumAnnotated *uint64 `json:"NumAnnotated,omitnil,omitempty" name:"NumAnnotated"`

	// 标注规范
	// 注意：此字段可能返回 null，表示取不到有效值。
	AnnotationSpecification *string `json:"AnnotationSpecification,omitnil,omitempty" name:"AnnotationSpecification"`

	// 标注Schema是否配置
	// 注意：此字段可能返回 null，表示取不到有效值。
	AnnotationSchemaConfigured *bool `json:"AnnotationSchemaConfigured,omitnil,omitempty" name:"AnnotationSchemaConfigured"`

	// 创建者名称
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreatorNickname *string `json:"CreatorNickname,omitnil,omitempty" name:"CreatorNickname"`

	// cfs路径是否有修改
	// 注意：此字段可能返回 null，表示取不到有效值。
	IsCfsUpdated *bool `json:"IsCfsUpdated,omitnil,omitempty" name:"IsCfsUpdated"`
}

type DatasetNameWithDatasetMetricsId struct {
	// 数据集名称
	DatasetName *string `json:"DatasetName,omitnil,omitempty" name:"DatasetName"`

	// 指标配置ID
	DatasetMetricsId *string `json:"DatasetMetricsId,omitnil,omitempty" name:"DatasetMetricsId"`
}

type DatasetProgress struct {
	// 数据集配置
	// 注意：此字段可能返回 null，表示取不到有效值。
	DatasetCFSConfig *SimpleCFSConfig `json:"DatasetCFSConfig,omitnil,omitempty" name:"DatasetCFSConfig"`

	// 已标注数量
	// 注意：此字段可能返回 null，表示取不到有效值。
	ScoredCount *uint64 `json:"ScoredCount,omitnil,omitempty" name:"ScoredCount"`

	// 总数
	// 注意：此字段可能返回 null，表示取不到有效值。
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`
}

type DatasetWithResults struct {
	// 评测集路径信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	DatasetCFSConfig *SimpleCFSConfig `json:"DatasetCFSConfig,omitnil,omitempty" name:"DatasetCFSConfig"`

	// 评测输出配置
	Outputs []*EvaluationOutput `json:"Outputs,omitnil,omitempty" name:"Outputs"`
}

type DefaultInnerCallInfo struct {
	// 可以进行调用的VPC-ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	VpcIds []*string `json:"VpcIds,omitnil,omitempty" name:"VpcIds"`

	// 默认内网调用地址
	// 注意：此字段可能返回 null，表示取不到有效值。
	InnerHttpAddr *string `json:"InnerHttpAddr,omitnil,omitempty" name:"InnerHttpAddr"`
}

type DefaultNginxGatewayCallInfo struct {
	// host
	// 注意：此字段可能返回 null，表示取不到有效值。
	Host *string `json:"Host,omitnil,omitempty" name:"Host"`
}

// Predefined struct for user
type DeleteAggregatedMetricConfigRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 聚合指标配置ID
	AggregatedMetricConfigId *string `json:"AggregatedMetricConfigId,omitnil,omitempty" name:"AggregatedMetricConfigId"`
}

type DeleteAggregatedMetricConfigRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 聚合指标配置ID
	AggregatedMetricConfigId *string `json:"AggregatedMetricConfigId,omitnil,omitempty" name:"AggregatedMetricConfigId"`
}

func (r *DeleteAggregatedMetricConfigRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteAggregatedMetricConfigRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "AggregatedMetricConfigId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteAggregatedMetricConfigRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteAggregatedMetricConfigResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteAggregatedMetricConfigResponse struct {
	*tchttp.BaseResponse
	Response *DeleteAggregatedMetricConfigResponseParams `json:"Response"`
}

func (r *DeleteAggregatedMetricConfigResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteAggregatedMetricConfigResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteBaselineRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>基线标准ID</p>
	BaselineId *string `json:"BaselineId,omitnil,omitempty" name:"BaselineId"`
}

type DeleteBaselineRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>基线标准ID</p>
	BaselineId *string `json:"BaselineId,omitnil,omitempty" name:"BaselineId"`
}

func (r *DeleteBaselineRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteBaselineRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "BaselineId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteBaselineRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteBaselineResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteBaselineResponse struct {
	*tchttp.BaseResponse
	Response *DeleteBaselineResponseParams `json:"Response"`
}

func (r *DeleteBaselineResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteBaselineResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteBillingResourceGroupRequestParams struct {
	// 资源组id
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

type DeleteBillingResourceGroupRequest struct {
	*tchttp.BaseRequest
	
	// 资源组id
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

func (r *DeleteBillingResourceGroupRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteBillingResourceGroupRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ResourceGroupId")
	delete(f, "TiProjectId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteBillingResourceGroupRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteBillingResourceGroupResponseParams struct {
	// 资源组id
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteBillingResourceGroupResponse struct {
	*tchttp.BaseResponse
	Response *DeleteBillingResourceGroupResponseParams `json:"Response"`
}

func (r *DeleteBillingResourceGroupResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteBillingResourceGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteDataSourceRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 数据源ID
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`
}

type DeleteDataSourceRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 数据源ID
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`
}

func (r *DeleteDataSourceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteDataSourceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "Id")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteDataSourceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteDataSourceResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteDataSourceResponse struct {
	*tchttp.BaseResponse
	Response *DeleteDataSourceResponseParams `json:"Response"`
}

func (r *DeleteDataSourceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteDataSourceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteDatasetRequestParams struct {
	// <p>数据集id</p>
	DatasetId *string `json:"DatasetId,omitnil,omitempty" name:"DatasetId"`

	// <p>是否删除cos标签文件</p>
	DeleteLabelEnable *bool `json:"DeleteLabelEnable,omitnil,omitempty" name:"DeleteLabelEnable"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

type DeleteDatasetRequest struct {
	*tchttp.BaseRequest
	
	// <p>数据集id</p>
	DatasetId *string `json:"DatasetId,omitnil,omitempty" name:"DatasetId"`

	// <p>是否删除cos标签文件</p>
	DeleteLabelEnable *bool `json:"DeleteLabelEnable,omitnil,omitempty" name:"DeleteLabelEnable"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

func (r *DeleteDatasetRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteDatasetRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DatasetId")
	delete(f, "DeleteLabelEnable")
	delete(f, "TiProjectId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteDatasetRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteDatasetResponseParams struct {
	// <p>删除的datasetId</p>
	DatasetId *string `json:"DatasetId,omitnil,omitempty" name:"DatasetId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteDatasetResponse struct {
	*tchttp.BaseResponse
	Response *DeleteDatasetResponseParams `json:"Response"`
}

func (r *DeleteDatasetResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteDatasetResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteEvaluationCustomSpecRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 任务配置ID
	SpecId *string `json:"SpecId,omitnil,omitempty" name:"SpecId"`
}

type DeleteEvaluationCustomSpecRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 任务配置ID
	SpecId *string `json:"SpecId,omitnil,omitempty" name:"SpecId"`
}

func (r *DeleteEvaluationCustomSpecRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteEvaluationCustomSpecRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "SpecId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteEvaluationCustomSpecRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteEvaluationCustomSpecResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteEvaluationCustomSpecResponse struct {
	*tchttp.BaseResponse
	Response *DeleteEvaluationCustomSpecResponseParams `json:"Response"`
}

func (r *DeleteEvaluationCustomSpecResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteEvaluationCustomSpecResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteEvaluationJudgeTemplateRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 打分模板ID
	TemplateId *string `json:"TemplateId,omitnil,omitempty" name:"TemplateId"`
}

type DeleteEvaluationJudgeTemplateRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 打分模板ID
	TemplateId *string `json:"TemplateId,omitnil,omitempty" name:"TemplateId"`
}

func (r *DeleteEvaluationJudgeTemplateRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteEvaluationJudgeTemplateRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "TemplateId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteEvaluationJudgeTemplateRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteEvaluationJudgeTemplateResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteEvaluationJudgeTemplateResponse struct {
	*tchttp.BaseResponse
	Response *DeleteEvaluationJudgeTemplateResponseParams `json:"Response"`
}

func (r *DeleteEvaluationJudgeTemplateResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteEvaluationJudgeTemplateResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteEvaluationModelInfoRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 待删除的供应商 ID；其下所属模型一并删除
	SupplierId *string `json:"SupplierId,omitnil,omitempty" name:"SupplierId"`
}

type DeleteEvaluationModelInfoRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 待删除的供应商 ID；其下所属模型一并删除
	SupplierId *string `json:"SupplierId,omitnil,omitempty" name:"SupplierId"`
}

func (r *DeleteEvaluationModelInfoRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteEvaluationModelInfoRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "SupplierId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteEvaluationModelInfoRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteEvaluationModelInfoResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteEvaluationModelInfoResponse struct {
	*tchttp.BaseResponse
	Response *DeleteEvaluationModelInfoResponseParams `json:"Response"`
}

func (r *DeleteEvaluationModelInfoResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteEvaluationModelInfoResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteEvaluationSetRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>评测项ID</p>
	EvaluationSetId *string `json:"EvaluationSetId,omitnil,omitempty" name:"EvaluationSetId"`
}

type DeleteEvaluationSetRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>评测项ID</p>
	EvaluationSetId *string `json:"EvaluationSetId,omitnil,omitempty" name:"EvaluationSetId"`
}

func (r *DeleteEvaluationSetRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteEvaluationSetRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "EvaluationSetId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteEvaluationSetRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteEvaluationSetResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteEvaluationSetResponse struct {
	*tchttp.BaseResponse
	Response *DeleteEvaluationSetResponseParams `json:"Response"`
}

func (r *DeleteEvaluationSetResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteEvaluationSetResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteEvaluationTemplateRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>评测模板ID</p>
	EvaluationTemplateId *string `json:"EvaluationTemplateId,omitnil,omitempty" name:"EvaluationTemplateId"`
}

type DeleteEvaluationTemplateRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>评测模板ID</p>
	EvaluationTemplateId *string `json:"EvaluationTemplateId,omitnil,omitempty" name:"EvaluationTemplateId"`
}

func (r *DeleteEvaluationTemplateRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteEvaluationTemplateRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "EvaluationTemplateId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteEvaluationTemplateRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteEvaluationTemplateResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteEvaluationTemplateResponse struct {
	*tchttp.BaseResponse
	Response *DeleteEvaluationTemplateResponseParams `json:"Response"`
}

func (r *DeleteEvaluationTemplateResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteEvaluationTemplateResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteExportRequestParams struct {
	// 日志下载任务的ID
	ExportId *string `json:"ExportId,omitnil,omitempty" name:"ExportId"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

type DeleteExportRequest struct {
	*tchttp.BaseRequest
	
	// 日志下载任务的ID
	ExportId *string `json:"ExportId,omitnil,omitempty" name:"ExportId"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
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
	delete(f, "TiProjectId")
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
type DeleteModelServiceAuthTokenRequestParams struct {
	// <p>服务组 id</p>
	ServiceGroupId *string `json:"ServiceGroupId,omitnil,omitempty" name:"ServiceGroupId"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>token 值</p>
	AuthTokenValue *string `json:"AuthTokenValue,omitnil,omitempty" name:"AuthTokenValue"`
}

type DeleteModelServiceAuthTokenRequest struct {
	*tchttp.BaseRequest
	
	// <p>服务组 id</p>
	ServiceGroupId *string `json:"ServiceGroupId,omitnil,omitempty" name:"ServiceGroupId"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>token 值</p>
	AuthTokenValue *string `json:"AuthTokenValue,omitnil,omitempty" name:"AuthTokenValue"`
}

func (r *DeleteModelServiceAuthTokenRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteModelServiceAuthTokenRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ServiceGroupId")
	delete(f, "TiProjectId")
	delete(f, "AuthTokenValue")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteModelServiceAuthTokenRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteModelServiceAuthTokenResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteModelServiceAuthTokenResponse struct {
	*tchttp.BaseResponse
	Response *DeleteModelServiceAuthTokenResponseParams `json:"Response"`
}

func (r *DeleteModelServiceAuthTokenResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteModelServiceAuthTokenResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteModelServiceGroupRequestParams struct {
	// 服务id
	ServiceGroupId *string `json:"ServiceGroupId,omitnil,omitempty" name:"ServiceGroupId"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

type DeleteModelServiceGroupRequest struct {
	*tchttp.BaseRequest
	
	// 服务id
	ServiceGroupId *string `json:"ServiceGroupId,omitnil,omitempty" name:"ServiceGroupId"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

func (r *DeleteModelServiceGroupRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteModelServiceGroupRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ServiceGroupId")
	delete(f, "TiProjectId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteModelServiceGroupRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteModelServiceGroupResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteModelServiceGroupResponse struct {
	*tchttp.BaseResponse
	Response *DeleteModelServiceGroupResponseParams `json:"Response"`
}

func (r *DeleteModelServiceGroupResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteModelServiceGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteModelServiceRequestParams struct {
	// 服务id
	ServiceId *string `json:"ServiceId,omitnil,omitempty" name:"ServiceId"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 服务分类
	//
	// Deprecated: ServiceCategory is deprecated.
	ServiceCategory *string `json:"ServiceCategory,omitnil,omitempty" name:"ServiceCategory"`
}

type DeleteModelServiceRequest struct {
	*tchttp.BaseRequest
	
	// 服务id
	ServiceId *string `json:"ServiceId,omitnil,omitempty" name:"ServiceId"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 服务分类
	ServiceCategory *string `json:"ServiceCategory,omitnil,omitempty" name:"ServiceCategory"`
}

func (r *DeleteModelServiceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteModelServiceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ServiceId")
	delete(f, "TiProjectId")
	delete(f, "ServiceCategory")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteModelServiceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteModelServiceResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteModelServiceResponse struct {
	*tchttp.BaseResponse
	Response *DeleteModelServiceResponseParams `json:"Response"`
}

func (r *DeleteModelServiceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteModelServiceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteMountLimitRequestParams struct {
	// <p>TI工作空间ID</p><p>仅用于“工作空间”白名单功能。如需使用，请联系TI管理员开通白名单。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 数据源类型英文名
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 存储实例ID
	StorageId *string `json:"StorageId,omitnil,omitempty" name:"StorageId"`
}

type DeleteMountLimitRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>仅用于“工作空间”白名单功能。如需使用，请联系TI管理员开通白名单。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 数据源类型英文名
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 存储实例ID
	StorageId *string `json:"StorageId,omitnil,omitempty" name:"StorageId"`
}

func (r *DeleteMountLimitRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteMountLimitRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "Type")
	delete(f, "StorageId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteMountLimitRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteMountLimitResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteMountLimitResponse struct {
	*tchttp.BaseResponse
	Response *DeleteMountLimitResponseParams `json:"Response"`
}

func (r *DeleteMountLimitResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteMountLimitResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteNotebookRequestParams struct {
	// notebook id
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

type DeleteNotebookRequest struct {
	*tchttp.BaseRequest
	
	// notebook id
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

func (r *DeleteNotebookRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteNotebookRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Id")
	delete(f, "TiProjectId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteNotebookRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteNotebookResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteNotebookResponse struct {
	*tchttp.BaseResponse
	Response *DeleteNotebookResponseParams `json:"Response"`
}

func (r *DeleteNotebookResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteNotebookResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteObjectiveEvaluationRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 任务id
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`
}

type DeleteObjectiveEvaluationRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 任务id
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`
}

func (r *DeleteObjectiveEvaluationRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteObjectiveEvaluationRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "TaskId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteObjectiveEvaluationRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteObjectiveEvaluationResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteObjectiveEvaluationResponse struct {
	*tchttp.BaseResponse
	Response *DeleteObjectiveEvaluationResponseParams `json:"Response"`
}

func (r *DeleteObjectiveEvaluationResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteObjectiveEvaluationResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeletePerformanceEvaluationRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>任务id</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`
}

type DeletePerformanceEvaluationRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>任务id</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`
}

func (r *DeletePerformanceEvaluationRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeletePerformanceEvaluationRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "TaskId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeletePerformanceEvaluationRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeletePerformanceEvaluationResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeletePerformanceEvaluationResponse struct {
	*tchttp.BaseResponse
	Response *DeletePerformanceEvaluationResponseParams `json:"Response"`
}

func (r *DeletePerformanceEvaluationResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeletePerformanceEvaluationResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteRoleRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>角色ID</p>
	RoleId *string `json:"RoleId,omitnil,omitempty" name:"RoleId"`
}

type DeleteRoleRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>角色ID</p>
	RoleId *string `json:"RoleId,omitnil,omitempty" name:"RoleId"`
}

func (r *DeleteRoleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteRoleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "RoleId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteRoleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteRoleResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteRoleResponse struct {
	*tchttp.BaseResponse
	Response *DeleteRoleResponseParams `json:"Response"`
}

func (r *DeleteRoleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteRoleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteSubjectiveEvaluationRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 任务id
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`
}

type DeleteSubjectiveEvaluationRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 任务id
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`
}

func (r *DeleteSubjectiveEvaluationRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteSubjectiveEvaluationRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "TaskId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteSubjectiveEvaluationRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteSubjectiveEvaluationResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteSubjectiveEvaluationResponse struct {
	*tchttp.BaseResponse
	Response *DeleteSubjectiveEvaluationResponseParams `json:"Response"`
}

func (r *DeleteSubjectiveEvaluationResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteSubjectiveEvaluationResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteTrainingModelRequestParams struct {
	// 模型ID
	TrainingModelId *string `json:"TrainingModelId,omitnil,omitempty" name:"TrainingModelId"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 是否同步清理cos
	EnableDeleteCos *bool `json:"EnableDeleteCos,omitnil,omitempty" name:"EnableDeleteCos"`

	// 删除模型类型，枚举值：NORMAL 普通，ACCELERATE 加速，不传则删除所有
	ModelVersionType *string `json:"ModelVersionType,omitnil,omitempty" name:"ModelVersionType"`
}

type DeleteTrainingModelRequest struct {
	*tchttp.BaseRequest
	
	// 模型ID
	TrainingModelId *string `json:"TrainingModelId,omitnil,omitempty" name:"TrainingModelId"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 是否同步清理cos
	EnableDeleteCos *bool `json:"EnableDeleteCos,omitnil,omitempty" name:"EnableDeleteCos"`

	// 删除模型类型，枚举值：NORMAL 普通，ACCELERATE 加速，不传则删除所有
	ModelVersionType *string `json:"ModelVersionType,omitnil,omitempty" name:"ModelVersionType"`
}

func (r *DeleteTrainingModelRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteTrainingModelRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TrainingModelId")
	delete(f, "TiProjectId")
	delete(f, "EnableDeleteCos")
	delete(f, "ModelVersionType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteTrainingModelRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteTrainingModelResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteTrainingModelResponse struct {
	*tchttp.BaseResponse
	Response *DeleteTrainingModelResponseParams `json:"Response"`
}

func (r *DeleteTrainingModelResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteTrainingModelResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteTrainingModelVersionRequestParams struct {
	// 模型版本ID
	TrainingModelVersionId *string `json:"TrainingModelVersionId,omitnil,omitempty" name:"TrainingModelVersionId"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 是否同步清理cos
	EnableDeleteCos *bool `json:"EnableDeleteCos,omitnil,omitempty" name:"EnableDeleteCos"`
}

type DeleteTrainingModelVersionRequest struct {
	*tchttp.BaseRequest
	
	// 模型版本ID
	TrainingModelVersionId *string `json:"TrainingModelVersionId,omitnil,omitempty" name:"TrainingModelVersionId"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 是否同步清理cos
	EnableDeleteCos *bool `json:"EnableDeleteCos,omitnil,omitempty" name:"EnableDeleteCos"`
}

func (r *DeleteTrainingModelVersionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteTrainingModelVersionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TrainingModelVersionId")
	delete(f, "TiProjectId")
	delete(f, "EnableDeleteCos")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteTrainingModelVersionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteTrainingModelVersionResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteTrainingModelVersionResponse struct {
	*tchttp.BaseResponse
	Response *DeleteTrainingModelVersionResponseParams `json:"Response"`
}

func (r *DeleteTrainingModelVersionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteTrainingModelVersionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteTrainingTaskRequestParams struct {
	// 训练任务ID
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

type DeleteTrainingTaskRequest struct {
	*tchttp.BaseRequest
	
	// 训练任务ID
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

func (r *DeleteTrainingTaskRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteTrainingTaskRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Id")
	delete(f, "TiProjectId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteTrainingTaskRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteTrainingTaskResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteTrainingTaskResponse struct {
	*tchttp.BaseResponse
	Response *DeleteTrainingTaskResponseParams `json:"Response"`
}

func (r *DeleteTrainingTaskResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteTrainingTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteUploadedAggregatedMetricsFileRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 已上传的文件
	File *EvaluationFile `json:"File,omitnil,omitempty" name:"File"`
}

type DeleteUploadedAggregatedMetricsFileRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 已上传的文件
	File *EvaluationFile `json:"File,omitnil,omitempty" name:"File"`
}

func (r *DeleteUploadedAggregatedMetricsFileRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteUploadedAggregatedMetricsFileRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "File")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteUploadedAggregatedMetricsFileRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteUploadedAggregatedMetricsFileResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteUploadedAggregatedMetricsFileResponse struct {
	*tchttp.BaseResponse
	Response *DeleteUploadedAggregatedMetricsFileResponseParams `json:"Response"`
}

func (r *DeleteUploadedAggregatedMetricsFileResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteUploadedAggregatedMetricsFileResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteUploadedDatasetMetricsFileRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 已上传的文件
	File *EvaluationFile `json:"File,omitnil,omitempty" name:"File"`
}

type DeleteUploadedDatasetMetricsFileRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 已上传的文件
	File *EvaluationFile `json:"File,omitnil,omitempty" name:"File"`
}

func (r *DeleteUploadedDatasetMetricsFileRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteUploadedDatasetMetricsFileRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "File")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteUploadedDatasetMetricsFileRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteUploadedDatasetMetricsFileResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteUploadedDatasetMetricsFileResponse struct {
	*tchttp.BaseResponse
	Response *DeleteUploadedDatasetMetricsFileResponseParams `json:"Response"`
}

func (r *DeleteUploadedDatasetMetricsFileResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteUploadedDatasetMetricsFileResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAccessRulesRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

type DescribeAccessRulesRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

func (r *DescribeAccessRulesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAccessRulesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAccessRulesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAccessRulesResponseParams struct {
	// <p>当前用户有哪些权限</p>
	AccessRules []*AccessRule `json:"AccessRules,omitnil,omitempty" name:"AccessRules"`

	// <p>权限点全量集合</p>
	FullAccessRules []*AccessRule `json:"FullAccessRules,omitnil,omitempty" name:"FullAccessRules"`

	// <p>当前用户拥有的空间外角色</p>
	GlobalRoles []*string `json:"GlobalRoles,omitnil,omitempty" name:"GlobalRoles"`

	// <p>当前用户可见的空间列表</p>
	Workspaces []*Workspace `json:"Workspaces,omitnil,omitempty" name:"Workspaces"`

	// <p>当前用户有哪些空间外权限</p>
	OutsideAccessRules []*AccessRule `json:"OutsideAccessRules,omitnil,omitempty" name:"OutsideAccessRules"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAccessRulesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAccessRulesResponseParams `json:"Response"`
}

func (r *DescribeAccessRulesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAccessRulesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAggregatedMetricConfigsRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

type DescribeAggregatedMetricConfigsRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

func (r *DescribeAggregatedMetricConfigsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAggregatedMetricConfigsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAggregatedMetricConfigsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAggregatedMetricConfigsResponseParams struct {
	// 聚合指标配置
	AggregatedMetricConfigs []*AggregatedMetricConfig `json:"AggregatedMetricConfigs,omitnil,omitempty" name:"AggregatedMetricConfigs"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAggregatedMetricConfigsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAggregatedMetricConfigsResponseParams `json:"Response"`
}

func (r *DescribeAggregatedMetricConfigsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAggregatedMetricConfigsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAggregatedMetricsFilesCredentialRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

type DescribeAggregatedMetricsFilesCredentialRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

func (r *DescribeAggregatedMetricsFilesCredentialRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAggregatedMetricsFilesCredentialRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAggregatedMetricsFilesCredentialRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAggregatedMetricsFilesCredentialResponseParams struct {
	// 临时COS目录
	TempFolder *string `json:"TempFolder,omitnil,omitempty" name:"TempFolder"`

	// 临时COS桶
	TempBucket *string `json:"TempBucket,omitnil,omitempty" name:"TempBucket"`

	// 临时COS凭证
	TempCosCredential *EvaluationCOSCredential `json:"TempCosCredential,omitnil,omitempty" name:"TempCosCredential"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAggregatedMetricsFilesCredentialResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAggregatedMetricsFilesCredentialResponseParams `json:"Response"`
}

func (r *DescribeAggregatedMetricsFilesCredentialResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAggregatedMetricsFilesCredentialResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAggregatedMetricsOutputFileRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 聚合指标对比结果内容
	CSVContent *string `json:"CSVContent,omitnil,omitempty" name:"CSVContent"`

	// 对比结果文件名称
	FileName *string `json:"FileName,omitnil,omitempty" name:"FileName"`
}

type DescribeAggregatedMetricsOutputFileRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 聚合指标对比结果内容
	CSVContent *string `json:"CSVContent,omitnil,omitempty" name:"CSVContent"`

	// 对比结果文件名称
	FileName *string `json:"FileName,omitnil,omitempty" name:"FileName"`
}

func (r *DescribeAggregatedMetricsOutputFileRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAggregatedMetricsOutputFileRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "CSVContent")
	delete(f, "FileName")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAggregatedMetricsOutputFileRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAggregatedMetricsOutputFileResponseParams struct {
	// 聚合指标对比结果下载链接
	DownloadURL *string `json:"DownloadURL,omitnil,omitempty" name:"DownloadURL"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAggregatedMetricsOutputFileResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAggregatedMetricsOutputFileResponseParams `json:"Response"`
}

func (r *DescribeAggregatedMetricsOutputFileResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAggregatedMetricsOutputFileResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAnnotatedTaskListRequestParams struct {
	// 偏移量，默认为0
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 页面大小，默认为10
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 过滤条件数组，支持数据集ID，标注场景、任务状态、数据集名称、人物名称的过滤，后面两个支持模糊查询
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 标签过滤条件
	TagFilters []*TagFilter `json:"TagFilters,omitnil,omitempty" name:"TagFilters"`

	// 排序方向：Asc Desc
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// 排序字段
	OrderField *string `json:"OrderField,omitnil,omitempty" name:"OrderField"`
}

type DescribeAnnotatedTaskListRequest struct {
	*tchttp.BaseRequest
	
	// 偏移量，默认为0
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 页面大小，默认为10
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 过滤条件数组，支持数据集ID，标注场景、任务状态、数据集名称、人物名称的过滤，后面两个支持模糊查询
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 标签过滤条件
	TagFilters []*TagFilter `json:"TagFilters,omitnil,omitempty" name:"TagFilters"`

	// 排序方向：Asc Desc
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// 排序字段
	OrderField *string `json:"OrderField,omitnil,omitempty" name:"OrderField"`
}

func (r *DescribeAnnotatedTaskListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAnnotatedTaskListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "TiProjectId")
	delete(f, "Filters")
	delete(f, "TagFilters")
	delete(f, "Order")
	delete(f, "OrderField")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAnnotatedTaskListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAnnotatedTaskListResponseParams struct {
	// 任务列表总数量
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 标注任务详情列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	TaskList []*AnnotationTaskInfo `json:"TaskList,omitnil,omitempty" name:"TaskList"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAnnotatedTaskListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAnnotatedTaskListResponseParams `json:"Response"`
}

func (r *DescribeAnnotatedTaskListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAnnotatedTaskListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAvailableSWInstancesRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 资源组ID
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// 节点计费类型，可选值为PREPAID和POSTPAID_BY_HOUR，默认值为PREPAID
	ChargeType *string `json:"ChargeType,omitnil,omitempty" name:"ChargeType"`

	// 分页的Marker
	Marker *string `json:"Marker,omitnil,omitempty" name:"Marker"`

	// 过滤条件
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 标签过滤条件
	TagFilters []*TagFilter `json:"TagFilters,omitnil,omitempty" name:"TagFilters"`
}

type DescribeAvailableSWInstancesRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 资源组ID
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// 节点计费类型，可选值为PREPAID和POSTPAID_BY_HOUR，默认值为PREPAID
	ChargeType *string `json:"ChargeType,omitnil,omitempty" name:"ChargeType"`

	// 分页的Marker
	Marker *string `json:"Marker,omitnil,omitempty" name:"Marker"`

	// 过滤条件
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 标签过滤条件
	TagFilters []*TagFilter `json:"TagFilters,omitnil,omitempty" name:"TagFilters"`
}

func (r *DescribeAvailableSWInstancesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAvailableSWInstancesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "ResourceGroupId")
	delete(f, "ChargeType")
	delete(f, "Marker")
	delete(f, "Filters")
	delete(f, "TagFilters")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAvailableSWInstancesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAvailableSWInstancesResponseParams struct {
	// CVM实例与TI配置项信息
	Instances []*CVMInstanceWithSpec `json:"Instances,omitnil,omitempty" name:"Instances"`

	// 下一页分页的Marker
	Marker *string `json:"Marker,omitnil,omitempty" name:"Marker"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAvailableSWInstancesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAvailableSWInstancesResponseParams `json:"Response"`
}

func (r *DescribeAvailableSWInstancesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAvailableSWInstancesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBaselineComparisonDataRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 已选基线；必须全部存在、全部有读取权限且类别都是 QUALITY 或 EFFICIENCY 【后端校验】任一基线不存在、无权限或类别为 CAPABILITY 时整体失败，不返回部分结果
	BaselineIds []*string `json:"BaselineIds,omitnil,omitempty" name:"BaselineIds"`
}

type DescribeBaselineComparisonDataRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 已选基线；必须全部存在、全部有读取权限且类别都是 QUALITY 或 EFFICIENCY 【后端校验】任一基线不存在、无权限或类别为 CAPABILITY 时整体失败，不返回部分结果
	BaselineIds []*string `json:"BaselineIds,omitnil,omitempty" name:"BaselineIds"`
}

func (r *DescribeBaselineComparisonDataRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBaselineComparisonDataRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "BaselineIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeBaselineComparisonDataRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBaselineComparisonDataResponseParams struct {
	// 按评测类型分组返回，QUALITY 在前、EFFICIENCY 在后，组内共同评测集置顶
	// 注意：此字段可能返回 null，表示取不到有效值。
	EvaluationSets []*BaselineComparisonEvaluationSetOption `json:"EvaluationSets,omitnil,omitempty" name:"EvaluationSets"`

	// 全部已选基线在上述评测集和指标上的原始值 雷达图、柱状图、基准模型差值和效果聚合指标由前端计算，后端不保存选择
	// 注意：此字段可能返回 null，表示取不到有效值。
	MetricPoints []*ComparisonMetricPoint `json:"MetricPoints,omitnil,omitempty" name:"MetricPoints"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeBaselineComparisonDataResponse struct {
	*tchttp.BaseResponse
	Response *DescribeBaselineComparisonDataResponseParams `json:"Response"`
}

func (r *DescribeBaselineComparisonDataResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBaselineComparisonDataResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBaselineComparisonOverviewRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// Filter.Name 仅支持 ModelName
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

type DescribeBaselineComparisonOverviewRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// Filter.Name 仅支持 ModelName
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

func (r *DescribeBaselineComparisonOverviewRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBaselineComparisonOverviewRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "Filters")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeBaselineComparisonOverviewRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBaselineComparisonOverviewResponseParams struct {
	// 去重后的模型身份数
	ModelCount *int64 `json:"ModelCount,omitnil,omitempty" name:"ModelCount"`

	// 可对比基线数
	BaselineCount *int64 `json:"BaselineCount,omitnil,omitempty" name:"BaselineCount"`

	// 去重后的评测集键数
	EvaluationSetCount *int64 `json:"EvaluationSetCount,omitnil,omitempty" name:"EvaluationSetCount"`

	// 去重后的评测集键加指标名组合数，同名指标分属不同评测集时分别计数
	MetricCount *int64 `json:"MetricCount,omitnil,omitempty" name:"MetricCount"`

	// 按模型身份聚合的基线摘要，按模型名称、供应商、版本、卡型升序
	// 注意：此字段可能返回 null，表示取不到有效值。
	Models []*BaselineComparisonModelSummary `json:"Models,omitnil,omitempty" name:"Models"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeBaselineComparisonOverviewResponse struct {
	*tchttp.BaseResponse
	Response *DescribeBaselineComparisonOverviewResponseParams `json:"Response"`
}

func (r *DescribeBaselineComparisonOverviewResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBaselineComparisonOverviewResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBaselineListRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>筛选条件</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>偏移量</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>每次请求的量</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeBaselineListRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>筛选条件</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>偏移量</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>每次请求的量</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeBaselineListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBaselineListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeBaselineListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBaselineListResponseParams struct {
	// <p>总量</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>基线标准列表</p>
	BaselineList []*Baseline `json:"BaselineList,omitnil,omitempty" name:"BaselineList"`

	// <p>供应商列表</p>
	SupplierList []*string `json:"SupplierList,omitnil,omitempty" name:"SupplierList"`

	// <p>模型名称列表</p>
	ModelNameList []*string `json:"ModelNameList,omitnil,omitempty" name:"ModelNameList"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeBaselineListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeBaselineListResponseParams `json:"Response"`
}

func (r *DescribeBaselineListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBaselineListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBillingPermissionResourceGroupsRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>资源组id列表</p>
	ResourceGroupIds []*string `json:"ResourceGroupIds,omitnil,omitempty" name:"ResourceGroupIds"`
}

type DescribeBillingPermissionResourceGroupsRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>资源组id列表</p>
	ResourceGroupIds []*string `json:"ResourceGroupIds,omitnil,omitempty" name:"ResourceGroupIds"`
}

func (r *DescribeBillingPermissionResourceGroupsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBillingPermissionResourceGroupsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "ResourceGroupIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeBillingPermissionResourceGroupsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBillingPermissionResourceGroupsResponseParams struct {
	// <p>有权限的资源组</p>
	ResourceGroups []*PermissionResourceGroup `json:"ResourceGroups,omitnil,omitempty" name:"ResourceGroups"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeBillingPermissionResourceGroupsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeBillingPermissionResourceGroupsResponseParams `json:"Response"`
}

func (r *DescribeBillingPermissionResourceGroupsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBillingPermissionResourceGroupsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBillingResourceGroupAttachedWorkspacesRequestParams struct {
	// <p>资源组ID</p>
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

type DescribeBillingResourceGroupAttachedWorkspacesRequest struct {
	*tchttp.BaseRequest
	
	// <p>资源组ID</p>
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

func (r *DescribeBillingResourceGroupAttachedWorkspacesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBillingResourceGroupAttachedWorkspacesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ResourceGroupId")
	delete(f, "TiProjectId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeBillingResourceGroupAttachedWorkspacesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBillingResourceGroupAttachedWorkspacesResponseParams struct {
	// <p>工作空间列表</p>
	Workspaces []*ResourceGroupAttachedWorkspace `json:"Workspaces,omitnil,omitempty" name:"Workspaces"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeBillingResourceGroupAttachedWorkspacesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeBillingResourceGroupAttachedWorkspacesResponseParams `json:"Response"`
}

func (r *DescribeBillingResourceGroupAttachedWorkspacesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBillingResourceGroupAttachedWorkspacesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBillingResourceGroupRequestParams struct {
	// <p>资源组id, 取值为创建资源组接口(CreateBillingResourceGroup)响应中的ResourceGroupId</p>
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>过滤条件<br>注意: </p><ol><li>Filter.Name 只支持以下枚举值:<br> InstanceId (资源组节点id)<br> InstanceStatus (资源组节点状态)</li><li>Filter.Values: 长度为1且Filter.Fuzzy=true时，支持模糊查询; 不为1时，精确查询</li><li>Filter.Negative: 是否取反，默认为false</li><li>Filter.Fuzzy: 是否模糊查询，默认为false</li><li>每次请求的Filters的上限为10，Filter.Values的上限为100</li></ol>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>分页查询起始位置，如：Limit为10，第一页Offset为0，第二页Offset为10...即每页左边为闭区间; 默认0</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>分页查询每页大小，默认20</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>排序方向; 枚举值: ASC | DESC；默认DESC</p>
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// <p>排序字段; 枚举值: CreateTime (创建时间) ｜ ExpireTime (到期时间)；默认CreateTime</p>
	OrderField *string `json:"OrderField,omitnil,omitempty" name:"OrderField"`
}

type DescribeBillingResourceGroupRequest struct {
	*tchttp.BaseRequest
	
	// <p>资源组id, 取值为创建资源组接口(CreateBillingResourceGroup)响应中的ResourceGroupId</p>
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>过滤条件<br>注意: </p><ol><li>Filter.Name 只支持以下枚举值:<br> InstanceId (资源组节点id)<br> InstanceStatus (资源组节点状态)</li><li>Filter.Values: 长度为1且Filter.Fuzzy=true时，支持模糊查询; 不为1时，精确查询</li><li>Filter.Negative: 是否取反，默认为false</li><li>Filter.Fuzzy: 是否模糊查询，默认为false</li><li>每次请求的Filters的上限为10，Filter.Values的上限为100</li></ol>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>分页查询起始位置，如：Limit为10，第一页Offset为0，第二页Offset为10...即每页左边为闭区间; 默认0</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>分页查询每页大小，默认20</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>排序方向; 枚举值: ASC | DESC；默认DESC</p>
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// <p>排序字段; 枚举值: CreateTime (创建时间) ｜ ExpireTime (到期时间)；默认CreateTime</p>
	OrderField *string `json:"OrderField,omitnil,omitempty" name:"OrderField"`
}

func (r *DescribeBillingResourceGroupRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBillingResourceGroupRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ResourceGroupId")
	delete(f, "TiProjectId")
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Order")
	delete(f, "OrderField")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeBillingResourceGroupRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBillingResourceGroupResponseParams struct {
	// <p>资源组节点总数； 注意接口是分页拉取的，total是指资源组节点总数，不是本次返回中InstanceSet数组的大小</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>资源组节点信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	InstanceSet []*Instance `json:"InstanceSet,omitnil,omitempty" name:"InstanceSet"`

	// <p>资源组纳管类型</p>
	ResourceGroupSWType *string `json:"ResourceGroupSWType,omitnil,omitempty" name:"ResourceGroupSWType"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeBillingResourceGroupResponse struct {
	*tchttp.BaseResponse
	Response *DescribeBillingResourceGroupResponseParams `json:"Response"`
}

func (r *DescribeBillingResourceGroupResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBillingResourceGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBillingResourceGroupRunningJobsRequestParams struct {
	// <p>资源组id</p>
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>过滤条件。ResourceInstanceId: 资源组节点ID，TaskType: 任务类型，TaskId: 任务 ID，TaskName: 任务名称，JobStatus: 任务状态</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>偏移量</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>数据条数</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>排序方向，ASC|DESC</p>
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// <p>排序字段</p>
	OrderField *string `json:"OrderField,omitnil,omitempty" name:"OrderField"`
}

type DescribeBillingResourceGroupRunningJobsRequest struct {
	*tchttp.BaseRequest
	
	// <p>资源组id</p>
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>过滤条件。ResourceInstanceId: 资源组节点ID，TaskType: 任务类型，TaskId: 任务 ID，TaskName: 任务名称，JobStatus: 任务状态</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>偏移量</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>数据条数</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>排序方向，ASC|DESC</p>
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// <p>排序字段</p>
	OrderField *string `json:"OrderField,omitnil,omitempty" name:"OrderField"`
}

func (r *DescribeBillingResourceGroupRunningJobsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBillingResourceGroupRunningJobsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ResourceGroupId")
	delete(f, "TiProjectId")
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Order")
	delete(f, "OrderField")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeBillingResourceGroupRunningJobsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBillingResourceGroupRunningJobsResponseParams struct {
	// <p>资源组运行中的任务信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ResourceGroupRunningJobInfos []*ResourceGroupRunningJobInfo `json:"ResourceGroupRunningJobInfos,omitnil,omitempty" name:"ResourceGroupRunningJobInfos"`

	// <p>资源组中调度的任务信息</p>
	ResourceGroupJobInfos []*ResourceGroupJobInfo `json:"ResourceGroupJobInfos,omitnil,omitempty" name:"ResourceGroupJobInfos"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeBillingResourceGroupRunningJobsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeBillingResourceGroupRunningJobsResponseParams `json:"Response"`
}

func (r *DescribeBillingResourceGroupRunningJobsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBillingResourceGroupRunningJobsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBillingResourceGroupsRequestParams struct {
	// <p>TI工作空间ID</p><p>仅用于“工作空间”白名单功能。如需使用，请联系TI管理员开通白名单。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// Filter.Name: 枚举值: ResourceGroupId (资源组id列表)                    ResourceGroupName (资源组名称列表)                    AvailableNodeCount（资源组中可用节点数量） Filter.Values: 长度为1且Filter.Fuzzy=true时，支持模糊查询; 不为1时，精确查询每次请求的Filters的上限为5，Filter.Values的上限为100
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 标签过滤
	TagFilters []*TagFilter `json:"TagFilters,omitnil,omitempty" name:"TagFilters"`

	// 偏移量，默认为0；分页查询起始位置，如：Limit为100，第一页Offset为0，第二页OffSet为100....即每页左边为闭区间
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页查询每页大小，默认20
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 支持模糊查找资源组id和资源组名
	SearchWord *string `json:"SearchWord,omitnil,omitempty" name:"SearchWord"`

	// 是否不展示节点列表; 
	// true: 不展示，false 展示；
	// 默认为false
	DontShowInstanceSet *bool `json:"DontShowInstanceSet,omitnil,omitempty" name:"DontShowInstanceSet"`
}

type DescribeBillingResourceGroupsRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>仅用于“工作空间”白名单功能。如需使用，请联系TI管理员开通白名单。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// Filter.Name: 枚举值: ResourceGroupId (资源组id列表)                    ResourceGroupName (资源组名称列表)                    AvailableNodeCount（资源组中可用节点数量） Filter.Values: 长度为1且Filter.Fuzzy=true时，支持模糊查询; 不为1时，精确查询每次请求的Filters的上限为5，Filter.Values的上限为100
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 标签过滤
	TagFilters []*TagFilter `json:"TagFilters,omitnil,omitempty" name:"TagFilters"`

	// 偏移量，默认为0；分页查询起始位置，如：Limit为100，第一页Offset为0，第二页OffSet为100....即每页左边为闭区间
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页查询每页大小，默认20
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 支持模糊查找资源组id和资源组名
	SearchWord *string `json:"SearchWord,omitnil,omitempty" name:"SearchWord"`

	// 是否不展示节点列表; 
	// true: 不展示，false 展示；
	// 默认为false
	DontShowInstanceSet *bool `json:"DontShowInstanceSet,omitnil,omitempty" name:"DontShowInstanceSet"`
}

func (r *DescribeBillingResourceGroupsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBillingResourceGroupsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "Filters")
	delete(f, "TagFilters")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "SearchWord")
	delete(f, "DontShowInstanceSet")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeBillingResourceGroupsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBillingResourceGroupsResponseParams struct {
	// 资源组总数； 注意接口是分页拉取的，total是指资源组总数，不是本次返回中ResourceGroupSet数组的大小
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 资源组详情
	// 注意：此字段可能返回 null，表示取不到有效值。
	ResourceGroupSet []*ResourceGroup `json:"ResourceGroupSet,omitnil,omitempty" name:"ResourceGroupSet"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeBillingResourceGroupsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeBillingResourceGroupsResponseParams `json:"Response"`
}

func (r *DescribeBillingResourceGroupsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBillingResourceGroupsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBillingResourceInstanceRunningJobsRequestParams struct {
	// 资源组id
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// 资源组节点id
	ResourceInstanceId *string `json:"ResourceInstanceId,omitnil,omitempty" name:"ResourceInstanceId"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

type DescribeBillingResourceInstanceRunningJobsRequest struct {
	*tchttp.BaseRequest
	
	// 资源组id
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// 资源组节点id
	ResourceInstanceId *string `json:"ResourceInstanceId,omitnil,omitempty" name:"ResourceInstanceId"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

func (r *DescribeBillingResourceInstanceRunningJobsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBillingResourceInstanceRunningJobsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ResourceGroupId")
	delete(f, "ResourceInstanceId")
	delete(f, "TiProjectId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeBillingResourceInstanceRunningJobsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBillingResourceInstanceRunningJobsResponseParams struct {
	// 资源组节点运行中的任务信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	ResourceInstanceRunningJobInfos []*ResourceInstanceRunningJobInfo `json:"ResourceInstanceRunningJobInfos,omitnil,omitempty" name:"ResourceInstanceRunningJobInfos"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeBillingResourceInstanceRunningJobsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeBillingResourceInstanceRunningJobsResponseParams `json:"Response"`
}

func (r *DescribeBillingResourceInstanceRunningJobsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBillingResourceInstanceRunningJobsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBillingResourceInstanceStatusStatisticRequestParams struct {
	// 资源组id
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 是否用在现实历史节点
	HistoryInstances *bool `json:"HistoryInstances,omitnil,omitempty" name:"HistoryInstances"`
}

type DescribeBillingResourceInstanceStatusStatisticRequest struct {
	*tchttp.BaseRequest
	
	// 资源组id
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 是否用在现实历史节点
	HistoryInstances *bool `json:"HistoryInstances,omitnil,omitempty" name:"HistoryInstances"`
}

func (r *DescribeBillingResourceInstanceStatusStatisticRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBillingResourceInstanceStatusStatisticRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ResourceGroupId")
	delete(f, "TiProjectId")
	delete(f, "HistoryInstances")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeBillingResourceInstanceStatusStatisticRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBillingResourceInstanceStatusStatisticResponseParams struct {
	// 资源组名称
	// 注意：此字段可能返回 null，表示取不到有效值。
	ResourceGroupName *string `json:"ResourceGroupName,omitnil,omitempty" name:"ResourceGroupName"`

	// 资源组节点状态信息统计
	// 注意：此字段可能返回 null，表示取不到有效值。
	InstanceStatusSet []*InstanceStatusStatistic `json:"InstanceStatusSet,omitnil,omitempty" name:"InstanceStatusSet"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeBillingResourceInstanceStatusStatisticResponse struct {
	*tchttp.BaseResponse
	Response *DescribeBillingResourceInstanceStatusStatisticResponseParams `json:"Response"`
}

func (r *DescribeBillingResourceInstanceStatusStatisticResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBillingResourceInstanceStatusStatisticResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBillingSpecsPriceRequestParams struct {
	// 询价参数，支持批量询价
	SpecsParam []*SpecUnit `json:"SpecsParam,omitnil,omitempty" name:"SpecsParam"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

type DescribeBillingSpecsPriceRequest struct {
	*tchttp.BaseRequest
	
	// 询价参数，支持批量询价
	SpecsParam []*SpecUnit `json:"SpecsParam,omitnil,omitempty" name:"SpecsParam"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

func (r *DescribeBillingSpecsPriceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBillingSpecsPriceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "SpecsParam")
	delete(f, "TiProjectId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeBillingSpecsPriceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBillingSpecsPriceResponseParams struct {
	// 计费项价格，支持批量返回
	SpecsPrice []*SpecPrice `json:"SpecsPrice,omitnil,omitempty" name:"SpecsPrice"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeBillingSpecsPriceResponse struct {
	*tchttp.BaseResponse
	Response *DescribeBillingSpecsPriceResponseParams `json:"Response"`
}

func (r *DescribeBillingSpecsPriceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBillingSpecsPriceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBillingSpecsRequestParams struct {
	// <p>付费模式：POSTPAID_BY_HOUR按量计费、PREPAID包年包月</p>
	ChargeType *string `json:"ChargeType,omitnil,omitempty" name:"ChargeType"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>枚举值：空、TRAIN、NOTEBOOK、INFERENCE或EMS</p>
	TaskType *string `json:"TaskType,omitnil,omitempty" name:"TaskType"`

	// <p>资源类型：[&quot;&quot;, &quot;CALC&quot;, &quot;CPU&quot;, &quot;GPU&quot;, &quot;GPU-SW&quot;]</p>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`
}

type DescribeBillingSpecsRequest struct {
	*tchttp.BaseRequest
	
	// <p>付费模式：POSTPAID_BY_HOUR按量计费、PREPAID包年包月</p>
	ChargeType *string `json:"ChargeType,omitnil,omitempty" name:"ChargeType"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>枚举值：空、TRAIN、NOTEBOOK、INFERENCE或EMS</p>
	TaskType *string `json:"TaskType,omitnil,omitempty" name:"TaskType"`

	// <p>资源类型：[&quot;&quot;, &quot;CALC&quot;, &quot;CPU&quot;, &quot;GPU&quot;, &quot;GPU-SW&quot;]</p>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`
}

func (r *DescribeBillingSpecsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBillingSpecsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ChargeType")
	delete(f, "TiProjectId")
	delete(f, "TaskType")
	delete(f, "ResourceType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeBillingSpecsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBillingSpecsResponseParams struct {
	// <p>计费项列表</p>
	Specs []*Spec `json:"Specs,omitnil,omitempty" name:"Specs"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeBillingSpecsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeBillingSpecsResponseParams `json:"Response"`
}

func (r *DescribeBillingSpecsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBillingSpecsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBuildInImagesRequestParams struct {
	// 镜像过滤器
	ImageFilters []*ImageFIlter `json:"ImageFilters,omitnil,omitempty" name:"ImageFilters"`
}

type DescribeBuildInImagesRequest struct {
	*tchttp.BaseRequest
	
	// 镜像过滤器
	ImageFilters []*ImageFIlter `json:"ImageFilters,omitnil,omitempty" name:"ImageFilters"`
}

func (r *DescribeBuildInImagesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBuildInImagesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ImageFilters")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeBuildInImagesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBuildInImagesResponseParams struct {
	// 内置镜像详情列表
	BuildInImageInfos []*ImageInfo `json:"BuildInImageInfos,omitnil,omitempty" name:"BuildInImageInfos"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeBuildInImagesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeBuildInImagesResponseParams `json:"Response"`
}

func (r *DescribeBuildInImagesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBuildInImagesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCVMSemiPrecheckRequestParams struct {
	// 需要检查的CVM节点ID
	CVMInstanceIds []*string `json:"CVMInstanceIds,omitnil,omitempty" name:"CVMInstanceIds"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 资源组ID
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// 计费类型，当前无用
	ChargeType *string `json:"ChargeType,omitnil,omitempty" name:"ChargeType"`
}

type DescribeCVMSemiPrecheckRequest struct {
	*tchttp.BaseRequest
	
	// 需要检查的CVM节点ID
	CVMInstanceIds []*string `json:"CVMInstanceIds,omitnil,omitempty" name:"CVMInstanceIds"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 资源组ID
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// 计费类型，当前无用
	ChargeType *string `json:"ChargeType,omitnil,omitempty" name:"ChargeType"`
}

func (r *DescribeCVMSemiPrecheckRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCVMSemiPrecheckRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "CVMInstanceIds")
	delete(f, "TiProjectId")
	delete(f, "ResourceGroupId")
	delete(f, "ChargeType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCVMSemiPrecheckRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCVMSemiPrecheckResponseParams struct {
	// 预检结果
	Result []*PrecheckResult `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCVMSemiPrecheckResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCVMSemiPrecheckResponseParams `json:"Response"`
}

func (r *DescribeCVMSemiPrecheckResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCVMSemiPrecheckResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeComparisonResultsRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 指定用户选了哪些客观评测任务
	ObjectiveEvaluationIds []*string `json:"ObjectiveEvaluationIds,omitnil,omitempty" name:"ObjectiveEvaluationIds"`

	// 指定用户选了哪些主观评测任务
	SubjectiveEvaluationIds []*string `json:"SubjectiveEvaluationIds,omitnil,omitempty" name:"SubjectiveEvaluationIds"`

	// 指定客观评测选了哪些开源数据集
	EvaluationSuites []*string `json:"EvaluationSuites,omitnil,omitempty" name:"EvaluationSuites"`

	// 指定主观评测选了哪些评测集
	SubjectiveDatasets []*SimpleCFSConfig `json:"SubjectiveDatasets,omitnil,omitempty" name:"SubjectiveDatasets"`

	// 指定客观评测选了哪些模型
	ModelsForObjevals []*WhichModel `json:"ModelsForObjevals,omitnil,omitempty" name:"ModelsForObjevals"`

	// 指定主观评测选了哪些模型
	ModelsForSubevals []*WhichModel `json:"ModelsForSubevals,omitnil,omitempty" name:"ModelsForSubevals"`

	// 是否重置
	Reset *bool `json:"Reset,omitnil,omitempty" name:"Reset"`
}

type DescribeComparisonResultsRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 指定用户选了哪些客观评测任务
	ObjectiveEvaluationIds []*string `json:"ObjectiveEvaluationIds,omitnil,omitempty" name:"ObjectiveEvaluationIds"`

	// 指定用户选了哪些主观评测任务
	SubjectiveEvaluationIds []*string `json:"SubjectiveEvaluationIds,omitnil,omitempty" name:"SubjectiveEvaluationIds"`

	// 指定客观评测选了哪些开源数据集
	EvaluationSuites []*string `json:"EvaluationSuites,omitnil,omitempty" name:"EvaluationSuites"`

	// 指定主观评测选了哪些评测集
	SubjectiveDatasets []*SimpleCFSConfig `json:"SubjectiveDatasets,omitnil,omitempty" name:"SubjectiveDatasets"`

	// 指定客观评测选了哪些模型
	ModelsForObjevals []*WhichModel `json:"ModelsForObjevals,omitnil,omitempty" name:"ModelsForObjevals"`

	// 指定主观评测选了哪些模型
	ModelsForSubevals []*WhichModel `json:"ModelsForSubevals,omitnil,omitempty" name:"ModelsForSubevals"`

	// 是否重置
	Reset *bool `json:"Reset,omitnil,omitempty" name:"Reset"`
}

func (r *DescribeComparisonResultsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeComparisonResultsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "ObjectiveEvaluationIds")
	delete(f, "SubjectiveEvaluationIds")
	delete(f, "EvaluationSuites")
	delete(f, "SubjectiveDatasets")
	delete(f, "ModelsForObjevals")
	delete(f, "ModelsForSubevals")
	delete(f, "Reset")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeComparisonResultsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeComparisonResultsResponseParams struct {
	// 客观评测对比结果
	ObjevalCompResults []*ObjevalCompResult `json:"ObjevalCompResults,omitnil,omitempty" name:"ObjevalCompResults"`

	// 主观评测对比结果
	SubevalCompResults []*SubevalCompResult `json:"SubevalCompResults,omitnil,omitempty" name:"SubevalCompResults"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeComparisonResultsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeComparisonResultsResponseParams `json:"Response"`
}

func (r *DescribeComparisonResultsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeComparisonResultsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeComparisonsOutputsRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 指定用户选了哪些客观评测任务
	ObjectiveEvaluationIds []*string `json:"ObjectiveEvaluationIds,omitnil,omitempty" name:"ObjectiveEvaluationIds"`

	// 指定用户选了哪些主观评测任务
	SubjectiveEvaluationIds []*string `json:"SubjectiveEvaluationIds,omitnil,omitempty" name:"SubjectiveEvaluationIds"`

	// 指定客观评测选了哪些开源数据集
	EvaluationSuites []*string `json:"EvaluationSuites,omitnil,omitempty" name:"EvaluationSuites"`

	// 指定主观评测选了哪些评测集
	SubjectiveDatasets []*SimpleCFSConfig `json:"SubjectiveDatasets,omitnil,omitempty" name:"SubjectiveDatasets"`

	// 指定客观评测选了哪些模型
	ModelsForObjevals []*WhichModel `json:"ModelsForObjevals,omitnil,omitempty" name:"ModelsForObjevals"`

	// 指定主观评测选了哪些模型
	ModelsForSubevals []*WhichModel `json:"ModelsForSubevals,omitnil,omitempty" name:"ModelsForSubevals"`
}

type DescribeComparisonsOutputsRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 指定用户选了哪些客观评测任务
	ObjectiveEvaluationIds []*string `json:"ObjectiveEvaluationIds,omitnil,omitempty" name:"ObjectiveEvaluationIds"`

	// 指定用户选了哪些主观评测任务
	SubjectiveEvaluationIds []*string `json:"SubjectiveEvaluationIds,omitnil,omitempty" name:"SubjectiveEvaluationIds"`

	// 指定客观评测选了哪些开源数据集
	EvaluationSuites []*string `json:"EvaluationSuites,omitnil,omitempty" name:"EvaluationSuites"`

	// 指定主观评测选了哪些评测集
	SubjectiveDatasets []*SimpleCFSConfig `json:"SubjectiveDatasets,omitnil,omitempty" name:"SubjectiveDatasets"`

	// 指定客观评测选了哪些模型
	ModelsForObjevals []*WhichModel `json:"ModelsForObjevals,omitnil,omitempty" name:"ModelsForObjevals"`

	// 指定主观评测选了哪些模型
	ModelsForSubevals []*WhichModel `json:"ModelsForSubevals,omitnil,omitempty" name:"ModelsForSubevals"`
}

func (r *DescribeComparisonsOutputsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeComparisonsOutputsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "ObjectiveEvaluationIds")
	delete(f, "SubjectiveEvaluationIds")
	delete(f, "EvaluationSuites")
	delete(f, "SubjectiveDatasets")
	delete(f, "ModelsForObjevals")
	delete(f, "ModelsForSubevals")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeComparisonsOutputsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeComparisonsOutputsResponseParams struct {
	// 下载链接
	DownloadURL *string `json:"DownloadURL,omitnil,omitempty" name:"DownloadURL"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeComparisonsOutputsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeComparisonsOutputsResponseParams `json:"Response"`
}

func (r *DescribeComparisonsOutputsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeComparisonsOutputsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCrossAccountLogHistogramRequestParams struct {
	// 跨账号 CLS 拉取公共配置
	Config *UserLogConfig `json:"Config,omitnil,omitempty" name:"Config"`

	// 要查询的日志的起始时间，Unix 时间戳，单位 ms
	From *int64 `json:"From,omitnil,omitempty" name:"From"`

	// 要查询的日志的结束时间，Unix 时间戳，单位 ms
	To *int64 `json:"To,omitnil,omitempty" name:"To"`

	// 检索分析语句
	Query *string `json:"Query,omitnil,omitempty" name:"Query"`

	// 要查询的日志主题 ID
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 时间间隔，单位 ms，限制 (To-From)/Interval <= 200
	Interval *int64 `json:"Interval,omitnil,omitempty" name:"Interval"`

	// 检索语法规则，0:Lucene，1:CQL（默认 0）
	SyntaxRule *uint64 `json:"SyntaxRule,omitnil,omitempty" name:"SyntaxRule"`
}

type DescribeCrossAccountLogHistogramRequest struct {
	*tchttp.BaseRequest
	
	// 跨账号 CLS 拉取公共配置
	Config *UserLogConfig `json:"Config,omitnil,omitempty" name:"Config"`

	// 要查询的日志的起始时间，Unix 时间戳，单位 ms
	From *int64 `json:"From,omitnil,omitempty" name:"From"`

	// 要查询的日志的结束时间，Unix 时间戳，单位 ms
	To *int64 `json:"To,omitnil,omitempty" name:"To"`

	// 检索分析语句
	Query *string `json:"Query,omitnil,omitempty" name:"Query"`

	// 要查询的日志主题 ID
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 时间间隔，单位 ms，限制 (To-From)/Interval <= 200
	Interval *int64 `json:"Interval,omitnil,omitempty" name:"Interval"`

	// 检索语法规则，0:Lucene，1:CQL（默认 0）
	SyntaxRule *uint64 `json:"SyntaxRule,omitnil,omitempty" name:"SyntaxRule"`
}

func (r *DescribeCrossAccountLogHistogramRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCrossAccountLogHistogramRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Config")
	delete(f, "From")
	delete(f, "To")
	delete(f, "Query")
	delete(f, "TopicId")
	delete(f, "Interval")
	delete(f, "SyntaxRule")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCrossAccountLogHistogramRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCrossAccountLogHistogramResponseParams struct {
	// 统计周期，单位 ms
	Interval *int64 `json:"Interval,omitnil,omitempty" name:"Interval"`

	// 命中关键字的日志总条数
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 周期内统计结果详情
	// 注意：此字段可能返回 null，表示取不到有效值。
	HistogramInfos []*ClsHistogramInfo `json:"HistogramInfos,omitnil,omitempty" name:"HistogramInfos"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCrossAccountLogHistogramResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCrossAccountLogHistogramResponseParams `json:"Response"`
}

func (r *DescribeCrossAccountLogHistogramResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCrossAccountLogHistogramResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCrossAccountLogsRequestParams struct {
	// 跨账号 CLS 拉取公共配置
	Config *UserLogConfig `json:"Config,omitnil,omitempty" name:"Config"`

	// 要检索分析的日志的起始时间，Unix 时间戳（毫秒）
	From *int64 `json:"From,omitnil,omitempty" name:"From"`

	// 要检索分析的日志的结束时间，Unix 时间戳（毫秒）
	To *int64 `json:"To,omitnil,omitempty" name:"To"`

	// 检索分析语句，最大长度 12KB
	QueryString *string `json:"QueryString,omitnil,omitempty" name:"QueryString"`

	// 检索语法规则，0:Lucene，1:CQL（默认 1）
	QuerySyntax *uint64 `json:"QuerySyntax,omitnil,omitempty" name:"QuerySyntax"`

	// 单个日志主题 ID（与 Topics 二选一）
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 多日志主题列表（与 TopicId 二选一），最大 50 个
	Topics []*ClsMultiTopicSearchInformation `json:"Topics,omitnil,omitempty" name:"Topics"`

	// 原始日志按时间排序返回，asc/desc，默认 desc
	Sort *string `json:"Sort,omitnil,omitempty" name:"Sort"`

	// 单次查询返回的原始日志条数，默认 100，最大 1000
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 查询原始日志的偏移量，默认 0
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 透传上次接口返回的 Context 值
	Context *string `json:"Context,omitnil,omitempty" name:"Context"`

	// 统计分析采样率，默认 1（不采样）
	SamplingRate *float64 `json:"SamplingRate,omitnil,omitempty" name:"SamplingRate"`

	// true 使用新的检索结果返回方式（AnalysisRecords/Columns）
	UseNewAnalysis *bool `json:"UseNewAnalysis,omitnil,omitempty" name:"UseNewAnalysis"`

	// 是否高亮符合检索条件的关键词
	HighLight *bool `json:"HighLight,omitnil,omitempty" name:"HighLight"`
}

type DescribeCrossAccountLogsRequest struct {
	*tchttp.BaseRequest
	
	// 跨账号 CLS 拉取公共配置
	Config *UserLogConfig `json:"Config,omitnil,omitempty" name:"Config"`

	// 要检索分析的日志的起始时间，Unix 时间戳（毫秒）
	From *int64 `json:"From,omitnil,omitempty" name:"From"`

	// 要检索分析的日志的结束时间，Unix 时间戳（毫秒）
	To *int64 `json:"To,omitnil,omitempty" name:"To"`

	// 检索分析语句，最大长度 12KB
	QueryString *string `json:"QueryString,omitnil,omitempty" name:"QueryString"`

	// 检索语法规则，0:Lucene，1:CQL（默认 1）
	QuerySyntax *uint64 `json:"QuerySyntax,omitnil,omitempty" name:"QuerySyntax"`

	// 单个日志主题 ID（与 Topics 二选一）
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 多日志主题列表（与 TopicId 二选一），最大 50 个
	Topics []*ClsMultiTopicSearchInformation `json:"Topics,omitnil,omitempty" name:"Topics"`

	// 原始日志按时间排序返回，asc/desc，默认 desc
	Sort *string `json:"Sort,omitnil,omitempty" name:"Sort"`

	// 单次查询返回的原始日志条数，默认 100，最大 1000
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 查询原始日志的偏移量，默认 0
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 透传上次接口返回的 Context 值
	Context *string `json:"Context,omitnil,omitempty" name:"Context"`

	// 统计分析采样率，默认 1（不采样）
	SamplingRate *float64 `json:"SamplingRate,omitnil,omitempty" name:"SamplingRate"`

	// true 使用新的检索结果返回方式（AnalysisRecords/Columns）
	UseNewAnalysis *bool `json:"UseNewAnalysis,omitnil,omitempty" name:"UseNewAnalysis"`

	// 是否高亮符合检索条件的关键词
	HighLight *bool `json:"HighLight,omitnil,omitempty" name:"HighLight"`
}

func (r *DescribeCrossAccountLogsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCrossAccountLogsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Config")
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
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCrossAccountLogsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCrossAccountLogsResponseParams struct {
	// 透传本次接口返回的 Context 值
	Context *string `json:"Context,omitnil,omitempty" name:"Context"`

	// 符合检索条件的日志是否已全部返回
	ListOver *bool `json:"ListOver,omitnil,omitempty" name:"ListOver"`

	// 返回的是否为统计分析（SQL）结果
	Analysis *bool `json:"Analysis,omitnil,omitempty" name:"Analysis"`

	// 匹配检索条件的原始日志
	// 注意：此字段可能返回 null，表示取不到有效值。
	Results []*ClsLogInfo `json:"Results,omitnil,omitempty" name:"Results"`

	// 日志统计分析结果的列名（UseNewAnalysis 为 false 时生效）
	// 注意：此字段可能返回 null，表示取不到有效值。
	ColNames []*string `json:"ColNames,omitnil,omitempty" name:"ColNames"`

	// 日志统计分析结果（UseNewAnalysis 为 false 时生效）
	// 注意：此字段可能返回 null，表示取不到有效值。
	AnalysisResults []*ClsLogItems `json:"AnalysisResults,omitnil,omitempty" name:"AnalysisResults"`

	// 日志统计分析结果（UseNewAnalysis 为 true 时生效）
	// 注意：此字段可能返回 null，表示取不到有效值。
	AnalysisRecords []*string `json:"AnalysisRecords,omitnil,omitempty" name:"AnalysisRecords"`

	// 日志统计分析结果的列属性（UseNewAnalysis 为 true 时生效）
	// 注意：此字段可能返回 null，表示取不到有效值。
	Columns []*ClsColumn `json:"Columns,omitnil,omitempty" name:"Columns"`

	// 本次统计分析使用的采样率
	SamplingRate *float64 `json:"SamplingRate,omitnil,omitempty" name:"SamplingRate"`

	// 多日志主题检索时，各日志主题的基本信息
	Topics *ClsSearchLogTopics `json:"Topics,omitnil,omitempty" name:"Topics"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCrossAccountLogsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCrossAccountLogsResponseParams `json:"Response"`
}

func (r *DescribeCrossAccountLogsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCrossAccountLogsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCrossAccountLogsetsRequestParams struct {
	// 跨账号 CLS 拉取公共配置
	Config *UserLogConfig `json:"Config,omitnil,omitempty" name:"Config"`

	// 过滤条件，支持 logsetName/logsetId/tagKey 等
	Filters []*ClsFilter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 分页的偏移量，默认值为 0
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页单页的限制数目，默认值为 20，最大值 100
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeCrossAccountLogsetsRequest struct {
	*tchttp.BaseRequest
	
	// 跨账号 CLS 拉取公共配置
	Config *UserLogConfig `json:"Config,omitnil,omitempty" name:"Config"`

	// 过滤条件，支持 logsetName/logsetId/tagKey 等
	Filters []*ClsFilter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 分页的偏移量，默认值为 0
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页单页的限制数目，默认值为 20，最大值 100
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeCrossAccountLogsetsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCrossAccountLogsetsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Config")
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCrossAccountLogsetsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCrossAccountLogsetsResponseParams struct {
	// 分页的总数目
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 日志集列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	Logsets []*ClsLogsetInfo `json:"Logsets,omitnil,omitempty" name:"Logsets"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCrossAccountLogsetsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCrossAccountLogsetsResponseParams `json:"Response"`
}

func (r *DescribeCrossAccountLogsetsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCrossAccountLogsetsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCrossAccountTopicsRequestParams struct {
	// 跨账号 CLS 拉取公共配置
	Config *UserLogConfig `json:"Config,omitnil,omitempty" name:"Config"`

	// 过滤条件，支持 topicName/logsetName/topicId/logsetId/tagKey 等
	Filters []*ClsFilter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 分页的偏移量，默认值为 0
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页单页限制数目，默认值为 20，最大值 100
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 控制 Filters 相关字段是否精确匹配
	PreciseSearch *uint64 `json:"PreciseSearch,omitnil,omitempty" name:"PreciseSearch"`

	// 主题类型，0:日志主题（默认），1:指标主题
	BizType *uint64 `json:"BizType,omitnil,omitempty" name:"BizType"`
}

type DescribeCrossAccountTopicsRequest struct {
	*tchttp.BaseRequest
	
	// 跨账号 CLS 拉取公共配置
	Config *UserLogConfig `json:"Config,omitnil,omitempty" name:"Config"`

	// 过滤条件，支持 topicName/logsetName/topicId/logsetId/tagKey 等
	Filters []*ClsFilter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 分页的偏移量，默认值为 0
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页单页限制数目，默认值为 20，最大值 100
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 控制 Filters 相关字段是否精确匹配
	PreciseSearch *uint64 `json:"PreciseSearch,omitnil,omitempty" name:"PreciseSearch"`

	// 主题类型，0:日志主题（默认），1:指标主题
	BizType *uint64 `json:"BizType,omitnil,omitempty" name:"BizType"`
}

func (r *DescribeCrossAccountTopicsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCrossAccountTopicsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Config")
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "PreciseSearch")
	delete(f, "BizType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCrossAccountTopicsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCrossAccountTopicsResponseParams struct {
	// 主题列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	Topics []*ClsTopicInfo `json:"Topics,omitnil,omitempty" name:"Topics"`

	// 总数目
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCrossAccountTopicsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCrossAccountTopicsResponseParams `json:"Response"`
}

func (r *DescribeCrossAccountTopicsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCrossAccountTopicsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDataSourceRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 数据源id
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`
}

type DescribeDataSourceRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 数据源id
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`
}

func (r *DescribeDataSourceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDataSourceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "Id")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDataSourceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDataSourceResponseParams struct {
	// 数据源信息
	DataSourceInfo *DataSourceInfo `json:"DataSourceInfo,omitnil,omitempty" name:"DataSourceInfo"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDataSourceResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDataSourceResponseParams `json:"Response"`
}

func (r *DescribeDataSourceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDataSourceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDataSourcesRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 过滤条件
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 标签过滤条件
	TagFilters []*TagFilter `json:"TagFilters,omitnil,omitempty" name:"TagFilters"`

	// 偏移量
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页大小
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 排序的依据字段
	OrderField *string `json:"OrderField,omitnil,omitempty" name:"OrderField"`

	// 输出列表的排列顺序。取值范围：ASC：升序排列 DESC：降序排列
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`
}

type DescribeDataSourcesRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 过滤条件
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 标签过滤条件
	TagFilters []*TagFilter `json:"TagFilters,omitnil,omitempty" name:"TagFilters"`

	// 偏移量
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页大小
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 排序的依据字段
	OrderField *string `json:"OrderField,omitnil,omitempty" name:"OrderField"`

	// 输出列表的排列顺序。取值范围：ASC：升序排列 DESC：降序排列
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`
}

func (r *DescribeDataSourcesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDataSourcesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "Filters")
	delete(f, "TagFilters")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "OrderField")
	delete(f, "Order")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDataSourcesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDataSourcesResponseParams struct {
	// 数据源列表
	DataSourceInfos []*DataSourceInfo `json:"DataSourceInfos,omitnil,omitempty" name:"DataSourceInfos"`

	// 总条数
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDataSourcesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDataSourcesResponseParams `json:"Response"`
}

func (r *DescribeDataSourcesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDataSourcesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDatasetMetricsFilesCredentialRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

type DescribeDatasetMetricsFilesCredentialRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

func (r *DescribeDatasetMetricsFilesCredentialRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDatasetMetricsFilesCredentialRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDatasetMetricsFilesCredentialRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDatasetMetricsFilesCredentialResponseParams struct {
	// 临时COS目录
	TempFolder *string `json:"TempFolder,omitnil,omitempty" name:"TempFolder"`

	// 临时COS桶
	TempBucket *string `json:"TempBucket,omitnil,omitempty" name:"TempBucket"`

	// 临时COS凭证
	TempCosCredential *EvaluationCOSCredential `json:"TempCosCredential,omitnil,omitempty" name:"TempCosCredential"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDatasetMetricsFilesCredentialResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDatasetMetricsFilesCredentialResponseParams `json:"Response"`
}

func (r *DescribeDatasetMetricsFilesCredentialResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDatasetMetricsFilesCredentialResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDatasetsRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>数据集id列表</p>
	DatasetIds []*string `json:"DatasetIds,omitnil,omitempty" name:"DatasetIds"`

	// <p>数据集查询过滤条件，多个Filter之间的关系为逻辑与（AND）关系，过滤字段Filter.Name，类型为String<br>DatasetName，数据集名称<br>DatasetScope，数据集范围，SCOPE_DATASET_PRIVATE或SCOPE_DATASET_PUBLIC</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>标签过滤条件</p>
	TagFilters []*TagFilter `json:"TagFilters,omitnil,omitempty" name:"TagFilters"`

	// <p>排序值，支持Asc或Desc，默认Desc</p>
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// <p>排序字段，支持CreateTime或UpdateTime，默认CreateTime</p>
	OrderField *string `json:"OrderField,omitnil,omitempty" name:"OrderField"`

	// <p>偏移值</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>返回数据个数，默认20，最大支持200</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>是否检查CFS。若开启，则在CFS挂载好之前，不会返回数据集列表。</p>
	CFSChecking *bool `json:"CFSChecking,omitnil,omitempty" name:"CFSChecking"`

	// <p>是否返回CFS详情。</p>
	CFSDetail *bool `json:"CFSDetail,omitnil,omitempty" name:"CFSDetail"`
}

type DescribeDatasetsRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>数据集id列表</p>
	DatasetIds []*string `json:"DatasetIds,omitnil,omitempty" name:"DatasetIds"`

	// <p>数据集查询过滤条件，多个Filter之间的关系为逻辑与（AND）关系，过滤字段Filter.Name，类型为String<br>DatasetName，数据集名称<br>DatasetScope，数据集范围，SCOPE_DATASET_PRIVATE或SCOPE_DATASET_PUBLIC</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>标签过滤条件</p>
	TagFilters []*TagFilter `json:"TagFilters,omitnil,omitempty" name:"TagFilters"`

	// <p>排序值，支持Asc或Desc，默认Desc</p>
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// <p>排序字段，支持CreateTime或UpdateTime，默认CreateTime</p>
	OrderField *string `json:"OrderField,omitnil,omitempty" name:"OrderField"`

	// <p>偏移值</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>返回数据个数，默认20，最大支持200</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>是否检查CFS。若开启，则在CFS挂载好之前，不会返回数据集列表。</p>
	CFSChecking *bool `json:"CFSChecking,omitnil,omitempty" name:"CFSChecking"`

	// <p>是否返回CFS详情。</p>
	CFSDetail *bool `json:"CFSDetail,omitnil,omitempty" name:"CFSDetail"`
}

func (r *DescribeDatasetsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDatasetsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "DatasetIds")
	delete(f, "Filters")
	delete(f, "TagFilters")
	delete(f, "Order")
	delete(f, "OrderField")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "CFSChecking")
	delete(f, "CFSDetail")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDatasetsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDatasetsResponseParams struct {
	// <p>数据集总量（名称维度）</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>数据集按照数据集名称聚合的分组</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DatasetGroups []*DatasetGroup `json:"DatasetGroups,omitnil,omitempty" name:"DatasetGroups"`

	// <p>数据集ID总量</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DatasetIdNums *uint64 `json:"DatasetIdNums,omitnil,omitempty" name:"DatasetIdNums"`

	// <p>若开启了CFSChecking，则检查CFS是否准备完毕。若CFS未准备完毕，则返回true，并且TotalCount为0，DatasetGroups为空。</p>
	CFSNotReady *bool `json:"CFSNotReady,omitnil,omitempty" name:"CFSNotReady"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDatasetsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDatasetsResponseParams `json:"Response"`
}

func (r *DescribeDatasetsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDatasetsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeEvaluationBuiltInDatasetsRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

type DescribeEvaluationBuiltInDatasetsRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

func (r *DescribeEvaluationBuiltInDatasetsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeEvaluationBuiltInDatasetsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeEvaluationBuiltInDatasetsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeEvaluationBuiltInDatasetsResponseParams struct {
	// <p>内置的客观评测集</p>
	ObjevalEntries []*EvaluationDatasetCategoryEntry `json:"ObjevalEntries,omitnil,omitempty" name:"ObjevalEntries"`

	// <p>内置性能评测集配置</p>
	BuiltInEvaluationDatasetList []*BuiltInEvaluationDataset `json:"BuiltInEvaluationDatasetList,omitnil,omitempty" name:"BuiltInEvaluationDatasetList"`

	// <p>性能评测配置</p>
	PerformanceEvaluationConfigList []*PerformanceEvaluationConfig `json:"PerformanceEvaluationConfigList,omitnil,omitempty" name:"PerformanceEvaluationConfigList"`

	// <p>性能评测指标组</p>
	PerformanceEvaluationMetricGroupList []*PerformanceEvaluationMetricGroup `json:"PerformanceEvaluationMetricGroupList,omitnil,omitempty" name:"PerformanceEvaluationMetricGroupList"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeEvaluationBuiltInDatasetsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeEvaluationBuiltInDatasetsResponseParams `json:"Response"`
}

func (r *DescribeEvaluationBuiltInDatasetsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeEvaluationBuiltInDatasetsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeEvaluationComparisonContextRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 初始化模式使用；与 ModelTemplateSelections 必须且只能填写一个
	Models []*ComparisonModelIdentity `json:"Models,omitnil,omitempty" name:"Models"`

	// 显式模板模式使用；与 Models 必须且只能填写一个
	ModelTemplateSelections []*ComparisonModelTemplateSelection `json:"ModelTemplateSelections,omitnil,omitempty" name:"ModelTemplateSelections"`

	// 可选；未指定的分组使用最新 completed execution
	CurrentTasks []*ComparisonCurrentTaskSelection `json:"CurrentTasks,omitnil,omitempty" name:"CurrentTasks"`
}

type DescribeEvaluationComparisonContextRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 初始化模式使用；与 ModelTemplateSelections 必须且只能填写一个
	Models []*ComparisonModelIdentity `json:"Models,omitnil,omitempty" name:"Models"`

	// 显式模板模式使用；与 Models 必须且只能填写一个
	ModelTemplateSelections []*ComparisonModelTemplateSelection `json:"ModelTemplateSelections,omitnil,omitempty" name:"ModelTemplateSelections"`

	// 可选；未指定的分组使用最新 completed execution
	CurrentTasks []*ComparisonCurrentTaskSelection `json:"CurrentTasks,omitnil,omitempty" name:"CurrentTasks"`
}

func (r *DescribeEvaluationComparisonContextRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeEvaluationComparisonContextRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "Models")
	delete(f, "ModelTemplateSelections")
	delete(f, "CurrentTasks")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeEvaluationComparisonContextRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeEvaluationComparisonContextResponseParams struct {
	// 各模型身份关联的评测模板清单
	// 注意：此字段可能返回 null，表示取不到有效值。
	ModelTemplates []*ComparisonModelTemplates `json:"ModelTemplates,omitnil,omitempty" name:"ModelTemplates"`

	// 按模型身份、评测类别和评测模板划分的对比分组
	// 注意：此字段可能返回 null，表示取不到有效值。
	TaskGroups []*ComparisonTaskGroup `json:"TaskGroups,omitnil,omitempty" name:"TaskGroups"`

	// 评测项选项，只针对各分组的 CurrentTask 计算 按评测类别分组返回，QUALITY 在前、EFFICIENCY 在后，组内共同评测项置顶
	// 注意：此字段可能返回 null，表示取不到有效值。
	EvaluationSets []*ComparisonEvaluationSetOption `json:"EvaluationSets,omitnil,omitempty" name:"EvaluationSets"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeEvaluationComparisonContextResponse struct {
	*tchttp.BaseResponse
	Response *DescribeEvaluationComparisonContextResponseParams `json:"Response"`
}

func (r *DescribeEvaluationComparisonContextResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeEvaluationComparisonContextResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeEvaluationComparisonModelListRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 评测类别，QUALITY 为效果评测、EFFICIENCY 为性能评测、BOTH 为两类都要
	Category *string `json:"Category,omitnil,omitempty" name:"Category"`

	// Filter.Name 支持 ModelName、EvaluationTemplateId；筛选在服务端聚合与分页之前生效， TotalCount 同样是筛选后的总数
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 偏移量，作用于聚合后的模型身份
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 返回数量，作用于聚合后的模型身份
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeEvaluationComparisonModelListRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 评测类别，QUALITY 为效果评测、EFFICIENCY 为性能评测、BOTH 为两类都要
	Category *string `json:"Category,omitnil,omitempty" name:"Category"`

	// Filter.Name 支持 ModelName、EvaluationTemplateId；筛选在服务端聚合与分页之前生效， TotalCount 同样是筛选后的总数
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 偏移量，作用于聚合后的模型身份
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 返回数量，作用于聚合后的模型身份
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeEvaluationComparisonModelListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeEvaluationComparisonModelListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "Category")
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeEvaluationComparisonModelListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeEvaluationComparisonModelListResponseParams struct {
	// 权限范围内的顶部逻辑任务统计，不受当前列表筛选和分页影响
	Statistics *EvaluationTaskStatistics `json:"Statistics,omitnil,omitempty" name:"Statistics"`

	// 筛选后去重的模型身份总数
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 模型列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	Models []*EvaluationComparisonModelSummary `json:"Models,omitnil,omitempty" name:"Models"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeEvaluationComparisonModelListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeEvaluationComparisonModelListResponseParams `json:"Response"`
}

func (r *DescribeEvaluationComparisonModelListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeEvaluationComparisonModelListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeEvaluationComparisonResultsRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 上限 20：性能结果需要按 execution 下载并解压结果文件，无上限会打死接口
	Selections []*ComparisonTaskSelection `json:"Selections,omitnil,omitempty" name:"Selections"`
}

type DescribeEvaluationComparisonResultsRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 上限 20：性能结果需要按 execution 下载并解压结果文件，无上限会打死接口
	Selections []*ComparisonTaskSelection `json:"Selections,omitnil,omitempty" name:"Selections"`
}

func (r *DescribeEvaluationComparisonResultsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeEvaluationComparisonResultsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "Selections")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeEvaluationComparisonResultsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeEvaluationComparisonResultsResponseParams struct {
	// 每个执行记录加模型下标一项
	// 注意：此字段可能返回 null，表示取不到有效值。
	Results []*ComparisonTaskResult `json:"Results,omitnil,omitempty" name:"Results"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeEvaluationComparisonResultsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeEvaluationComparisonResultsResponseParams `json:"Response"`
}

func (r *DescribeEvaluationComparisonResultsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeEvaluationComparisonResultsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeEvaluationCustomSpecListRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 过滤
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 偏移量
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 获取量
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 标签过滤
	TagFilters []*TagFilter `json:"TagFilters,omitnil,omitempty" name:"TagFilters"`
}

type DescribeEvaluationCustomSpecListRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 过滤
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 偏移量
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 获取量
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 标签过滤
	TagFilters []*TagFilter `json:"TagFilters,omitnil,omitempty" name:"TagFilters"`
}

func (r *DescribeEvaluationCustomSpecListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeEvaluationCustomSpecListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "TagFilters")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeEvaluationCustomSpecListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeEvaluationCustomSpecListResponseParams struct {
	// 任务配置
	CustomSpecList []*EvaluationCustomSpec `json:"CustomSpecList,omitnil,omitempty" name:"CustomSpecList"`

	// 总量
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeEvaluationCustomSpecListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeEvaluationCustomSpecListResponseParams `json:"Response"`
}

func (r *DescribeEvaluationCustomSpecListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeEvaluationCustomSpecListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeEvaluationDatasetMetricsRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 数据集-指标配置ID
	DatasetMetricsId *string `json:"DatasetMetricsId,omitnil,omitempty" name:"DatasetMetricsId"`
}

type DescribeEvaluationDatasetMetricsRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 数据集-指标配置ID
	DatasetMetricsId *string `json:"DatasetMetricsId,omitnil,omitempty" name:"DatasetMetricsId"`
}

func (r *DescribeEvaluationDatasetMetricsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeEvaluationDatasetMetricsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "DatasetMetricsId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeEvaluationDatasetMetricsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeEvaluationDatasetMetricsResponseParams struct {
	// 该数据集包含的指标配置
	UserMetrics []*EvaluationMetricConfig `json:"UserMetrics,omitnil,omitempty" name:"UserMetrics"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeEvaluationDatasetMetricsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeEvaluationDatasetMetricsResponseParams `json:"Response"`
}

func (r *DescribeEvaluationDatasetMetricsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeEvaluationDatasetMetricsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeEvaluationJudgeAdjustmentAsyncResponseRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 调试推理任务ID
	InferenceId *string `json:"InferenceId,omitnil,omitempty" name:"InferenceId"`
}

type DescribeEvaluationJudgeAdjustmentAsyncResponseRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 调试推理任务ID
	InferenceId *string `json:"InferenceId,omitnil,omitempty" name:"InferenceId"`
}

func (r *DescribeEvaluationJudgeAdjustmentAsyncResponseRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeEvaluationJudgeAdjustmentAsyncResponseRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "InferenceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeEvaluationJudgeAdjustmentAsyncResponseRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeEvaluationJudgeAdjustmentAsyncResponseResponseParams struct {
	// 调试推理结果
	AdjustmentInferenceResults []*AdjustmentInferenceResult `json:"AdjustmentInferenceResults,omitnil,omitempty" name:"AdjustmentInferenceResults"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeEvaluationJudgeAdjustmentAsyncResponseResponse struct {
	*tchttp.BaseResponse
	Response *DescribeEvaluationJudgeAdjustmentAsyncResponseResponseParams `json:"Response"`
}

func (r *DescribeEvaluationJudgeAdjustmentAsyncResponseResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeEvaluationJudgeAdjustmentAsyncResponseResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeEvaluationJudgeAdjustmentAsyncScoreRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 调试打分任务ID
	AdjustmentId *string `json:"AdjustmentId,omitnil,omitempty" name:"AdjustmentId"`
}

type DescribeEvaluationJudgeAdjustmentAsyncScoreRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 调试打分任务ID
	AdjustmentId *string `json:"AdjustmentId,omitnil,omitempty" name:"AdjustmentId"`
}

func (r *DescribeEvaluationJudgeAdjustmentAsyncScoreRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeEvaluationJudgeAdjustmentAsyncScoreRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "AdjustmentId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeEvaluationJudgeAdjustmentAsyncScoreRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeEvaluationJudgeAdjustmentAsyncScoreResponseParams struct {
	// 调试打分结果
	AdjustmentJudgeResults []*AdjustmentJudgeResult `json:"AdjustmentJudgeResults,omitnil,omitempty" name:"AdjustmentJudgeResults"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeEvaluationJudgeAdjustmentAsyncScoreResponse struct {
	*tchttp.BaseResponse
	Response *DescribeEvaluationJudgeAdjustmentAsyncScoreResponseParams `json:"Response"`
}

func (r *DescribeEvaluationJudgeAdjustmentAsyncScoreResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeEvaluationJudgeAdjustmentAsyncScoreResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeEvaluationJudgeAdjustmentResponseRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 调试推理待评测模型配置详情
	Model *EvalModel `json:"Model,omitnil,omitempty" name:"Model"`

	// 调试推理数据
	Data []*string `json:"Data,omitnil,omitempty" name:"Data"`

	// 数据集详情
	Dataset *SimpleCFSConfig `json:"Dataset,omitnil,omitempty" name:"Dataset"`
}

type DescribeEvaluationJudgeAdjustmentResponseRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 调试推理待评测模型配置详情
	Model *EvalModel `json:"Model,omitnil,omitempty" name:"Model"`

	// 调试推理数据
	Data []*string `json:"Data,omitnil,omitempty" name:"Data"`

	// 数据集详情
	Dataset *SimpleCFSConfig `json:"Dataset,omitnil,omitempty" name:"Dataset"`
}

func (r *DescribeEvaluationJudgeAdjustmentResponseRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeEvaluationJudgeAdjustmentResponseRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "Model")
	delete(f, "Data")
	delete(f, "Dataset")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeEvaluationJudgeAdjustmentResponseRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeEvaluationJudgeAdjustmentResponseResponseParams struct {
	// 调试推理任务ID
	InferenceId *string `json:"InferenceId,omitnil,omitempty" name:"InferenceId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeEvaluationJudgeAdjustmentResponseResponse struct {
	*tchttp.BaseResponse
	Response *DescribeEvaluationJudgeAdjustmentResponseResponseParams `json:"Response"`
}

func (r *DescribeEvaluationJudgeAdjustmentResponseResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeEvaluationJudgeAdjustmentResponseResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeEvaluationJudgeAdjustmentScoreRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 调试评测指标配置
	UserMetrics *EvaluationMetricConfig `json:"UserMetrics,omitnil,omitempty" name:"UserMetrics"`

	// 调试打分数据+推理结果组合的列表
	ScoringInputs []*ScoringInput `json:"ScoringInputs,omitnil,omitempty" name:"ScoringInputs"`

	// 数据集详情
	Dataset *SimpleCFSConfig `json:"Dataset,omitnil,omitempty" name:"Dataset"`
}

type DescribeEvaluationJudgeAdjustmentScoreRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 调试评测指标配置
	UserMetrics *EvaluationMetricConfig `json:"UserMetrics,omitnil,omitempty" name:"UserMetrics"`

	// 调试打分数据+推理结果组合的列表
	ScoringInputs []*ScoringInput `json:"ScoringInputs,omitnil,omitempty" name:"ScoringInputs"`

	// 数据集详情
	Dataset *SimpleCFSConfig `json:"Dataset,omitnil,omitempty" name:"Dataset"`
}

func (r *DescribeEvaluationJudgeAdjustmentScoreRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeEvaluationJudgeAdjustmentScoreRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "UserMetrics")
	delete(f, "ScoringInputs")
	delete(f, "Dataset")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeEvaluationJudgeAdjustmentScoreRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeEvaluationJudgeAdjustmentScoreResponseParams struct {
	// 调试打分任务ID
	AdjustmentId *string `json:"AdjustmentId,omitnil,omitempty" name:"AdjustmentId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeEvaluationJudgeAdjustmentScoreResponse struct {
	*tchttp.BaseResponse
	Response *DescribeEvaluationJudgeAdjustmentScoreResponseParams `json:"Response"`
}

func (r *DescribeEvaluationJudgeAdjustmentScoreResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeEvaluationJudgeAdjustmentScoreResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeEvaluationJudgeTemplateContentRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 打分模板ID
	TemplateId *string `json:"TemplateId,omitnil,omitempty" name:"TemplateId"`

	// 打分模板类型：BUILT_IN 内置 USER 用户创建
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`
}

type DescribeEvaluationJudgeTemplateContentRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 打分模板ID
	TemplateId *string `json:"TemplateId,omitnil,omitempty" name:"TemplateId"`

	// 打分模板类型：BUILT_IN 内置 USER 用户创建
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`
}

func (r *DescribeEvaluationJudgeTemplateContentRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeEvaluationJudgeTemplateContentRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "TemplateId")
	delete(f, "Type")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeEvaluationJudgeTemplateContentRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeEvaluationJudgeTemplateContentResponseParams struct {
	// 打分模板内容
	Content *string `json:"Content,omitnil,omitempty" name:"Content"`

	// 相关联的模板信息
	RelatedTemplateInfos []*JudgeTemplateInfo `json:"RelatedTemplateInfos,omitnil,omitempty" name:"RelatedTemplateInfos"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeEvaluationJudgeTemplateContentResponse struct {
	*tchttp.BaseResponse
	Response *DescribeEvaluationJudgeTemplateContentResponseParams `json:"Response"`
}

func (r *DescribeEvaluationJudgeTemplateContentResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeEvaluationJudgeTemplateContentResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeEvaluationJudgeTemplateListRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 模板类型
	NodeType *string `json:"NodeType,omitnil,omitempty" name:"NodeType"`
}

type DescribeEvaluationJudgeTemplateListRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 模板类型
	NodeType *string `json:"NodeType,omitnil,omitempty" name:"NodeType"`
}

func (r *DescribeEvaluationJudgeTemplateListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeEvaluationJudgeTemplateListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "NodeType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeEvaluationJudgeTemplateListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeEvaluationJudgeTemplateListResponseParams struct {
	// 内置打分模板信息
	BuiltInTemplates []*JudgeTemplateInfo `json:"BuiltInTemplates,omitnil,omitempty" name:"BuiltInTemplates"`

	// 用户打分模板信息
	UserTemplates []*JudgeTemplateInfo `json:"UserTemplates,omitnil,omitempty" name:"UserTemplates"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeEvaluationJudgeTemplateListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeEvaluationJudgeTemplateListResponseParams `json:"Response"`
}

func (r *DescribeEvaluationJudgeTemplateListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeEvaluationJudgeTemplateListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeEvaluationModelInfoListRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 查询视图：BY_SUPPLIER 按供应商聚合，BY_MODEL 按模型记录平铺
	Mode *string `json:"Mode,omitnil,omitempty" name:"Mode"`

	// Filter.Name: - Supplier 供应商名称 - ModelName 模型名称 - SupplierId 供应商ID - ModelInfoId 模型ID
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 分页偏移量，默认 0
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页大小，取值范围 (0, 1000]
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeEvaluationModelInfoListRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 查询视图：BY_SUPPLIER 按供应商聚合，BY_MODEL 按模型记录平铺
	Mode *string `json:"Mode,omitnil,omitempty" name:"Mode"`

	// Filter.Name: - Supplier 供应商名称 - ModelName 模型名称 - SupplierId 供应商ID - ModelInfoId 模型ID
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 分页偏移量，默认 0
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页大小，取值范围 (0, 1000]
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeEvaluationModelInfoListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeEvaluationModelInfoListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "Mode")
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeEvaluationModelInfoListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeEvaluationModelInfoListResponseParams struct {
	// BY_SUPPLIER 模式按供应商计数，BY_MODEL 模式按模型记录计数
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 供应商视图；仅在 BY_SUPPLIER 模式返回；AuthorizationHTTPHeader.Value 永不返回
	// 注意：此字段可能返回 null，表示取不到有效值。
	SupplierList []*Supplier `json:"SupplierList,omitnil,omitempty" name:"SupplierList"`

	// 模型视图；仅在 BY_MODEL 模式返回
	// 注意：此字段可能返回 null，表示取不到有效值。
	ModelList []*EvaluationModelView `json:"ModelList,omitnil,omitempty" name:"ModelList"`

	// 当前项目历史录入过的卡型候选，不是固定枚举
	// 注意：此字段可能返回 null，表示取不到有效值。
	GPUTypeHistoryList []*string `json:"GPUTypeHistoryList,omitnil,omitempty" name:"GPUTypeHistoryList"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeEvaluationModelInfoListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeEvaluationModelInfoListResponseParams `json:"Response"`
}

func (r *DescribeEvaluationModelInfoListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeEvaluationModelInfoListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeEvaluationPathNameRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 要查询的物料类型
	MaterialType *string `json:"MaterialType,omitnil,omitempty" name:"MaterialType"`

	// CFS信息
	CFSConfig *SimpleCFSConfig `json:"CFSConfig,omitnil,omitempty" name:"CFSConfig"`
}

type DescribeEvaluationPathNameRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 要查询的物料类型
	MaterialType *string `json:"MaterialType,omitnil,omitempty" name:"MaterialType"`

	// CFS信息
	CFSConfig *SimpleCFSConfig `json:"CFSConfig,omitnil,omitempty" name:"CFSConfig"`
}

func (r *DescribeEvaluationPathNameRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeEvaluationPathNameRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "MaterialType")
	delete(f, "CFSConfig")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeEvaluationPathNameRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeEvaluationPathNameResponseParams struct {
	// 名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeEvaluationPathNameResponse struct {
	*tchttp.BaseResponse
	Response *DescribeEvaluationPathNameResponseParams `json:"Response"`
}

func (r *DescribeEvaluationPathNameResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeEvaluationPathNameResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeEvaluationSetListRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>筛选条件</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>偏移量</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>每次请求的量</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>来源</p>
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`
}

type DescribeEvaluationSetListRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>筛选条件</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>偏移量</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>每次请求的量</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>来源</p>
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`
}

func (r *DescribeEvaluationSetListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeEvaluationSetListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Source")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeEvaluationSetListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeEvaluationSetListResponseParams struct {
	// <p>总量</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>评测项列表</p>
	EvaluationSetList []*EvaluationSet `json:"EvaluationSetList,omitnil,omitempty" name:"EvaluationSetList"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeEvaluationSetListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeEvaluationSetListResponseParams `json:"Response"`
}

func (r *DescribeEvaluationSetListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeEvaluationSetListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeEvaluationSummariesRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 训练ID
	TrainTaskId *string `json:"TrainTaskId,omitnil,omitempty" name:"TrainTaskId"`

	// 训练实例ID
	TrainInstanceId *string `json:"TrainInstanceId,omitnil,omitempty" name:"TrainInstanceId"`
}

type DescribeEvaluationSummariesRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 训练ID
	TrainTaskId *string `json:"TrainTaskId,omitnil,omitempty" name:"TrainTaskId"`

	// 训练实例ID
	TrainInstanceId *string `json:"TrainInstanceId,omitnil,omitempty" name:"TrainInstanceId"`
}

func (r *DescribeEvaluationSummariesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeEvaluationSummariesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "TrainTaskId")
	delete(f, "TrainInstanceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeEvaluationSummariesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeEvaluationSummariesResponseParams struct {
	// 评测结果
	EvaluationSummaries []*EvaluationSummary `json:"EvaluationSummaries,omitnil,omitempty" name:"EvaluationSummaries"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeEvaluationSummariesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeEvaluationSummariesResponseParams `json:"Response"`
}

func (r *DescribeEvaluationSummariesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeEvaluationSummariesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeEvaluationTemplateListRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>筛选条件</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>偏移量</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>每次请求的量</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeEvaluationTemplateListRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>筛选条件</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>偏移量</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>每次请求的量</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeEvaluationTemplateListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeEvaluationTemplateListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeEvaluationTemplateListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeEvaluationTemplateListResponseParams struct {
	// <p>总量</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>评测模板列表</p>
	EvaluationTemplateList []*EvaluationTemplate `json:"EvaluationTemplateList,omitnil,omitempty" name:"EvaluationTemplateList"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeEvaluationTemplateListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeEvaluationTemplateListResponseParams `json:"Response"`
}

func (r *DescribeEvaluationTemplateListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeEvaluationTemplateListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeEvaluationsMetricsRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 任务ID
	TaskIds []*string `json:"TaskIds,omitnil,omitempty" name:"TaskIds"`

	// 聚合指标页面前端保存的信息
	SavedSpec *string `json:"SavedSpec,omitnil,omitempty" name:"SavedSpec"`
}

type DescribeEvaluationsMetricsRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 任务ID
	TaskIds []*string `json:"TaskIds,omitnil,omitempty" name:"TaskIds"`

	// 聚合指标页面前端保存的信息
	SavedSpec *string `json:"SavedSpec,omitnil,omitempty" name:"SavedSpec"`
}

func (r *DescribeEvaluationsMetricsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeEvaluationsMetricsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "TaskIds")
	delete(f, "SavedSpec")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeEvaluationsMetricsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeEvaluationsMetricsResponseParams struct {
	// 所有任务相关联的评测指标
	EvaluationModelMetrics []*EvaluationModelMetrics `json:"EvaluationModelMetrics,omitnil,omitempty" name:"EvaluationModelMetrics"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeEvaluationsMetricsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeEvaluationsMetricsResponseParams `json:"Response"`
}

func (r *DescribeEvaluationsMetricsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeEvaluationsMetricsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeEventsRequestParams struct {
	// <p>服务类型，TRAIN为任务式建模, NOTEBOOK为Notebook, INFER为在线服务, BATCH为批量预测<br>枚举值：</p><ul><li>TRAIN</li><li>NOTEBOOK</li><li>INFER</li><li>BATCH</li></ul>
	Service *string `json:"Service,omitnil,omitempty" name:"Service"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>服务ID，和Service参数对应，不同Service的服务ID获取方式不同，具体如下：</p><ul><li>Service类型为TRAIN：<br>调用<a href="/document/product/851/75089">DescribeTrainingTask接口</a>查询训练任务详情，ServiceId为接口返回值中Response.TrainingTaskDetail.LatestInstanceId</li><li>Service类型为NOTEBOOK：<br>调用<a href="/document/product/851/95662">DescribeNotebook接口</a>查询Notebook详情，ServiceId为接口返回值中Response.NotebookDetail.PodName</li><li>Service类型为INFER：<br>调用<a href="/document/product/851/82285">DescribeModelServiceGroup接口</a>查询服务组详情，ServiceId为接口返回值中Response.ServiceGroup.Services.ServiceId</li><li>Service类型为BATCH：<br>调用<a href="/document/product/851/80180">DescribeBatchTask接口</a>查询跑批任务详情，ServiceId为接口返回值中Response.BatchTaskDetail.LatestInstanceId</li></ul>
	ServiceId *string `json:"ServiceId,omitnil,omitempty" name:"ServiceId"`

	// <p>查询事件最早发生的时间（RFC3339格式的时间字符串），默认值为当前时间的前一天</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>查询事件最晚发生的时间（RFC3339格式的时间字符串），默认值为当前时间</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>分页Limit，默认值为100，最大值为100</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>分页Offset，默认值为0</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>排列顺序（可选值为ASC, DESC ），默认为DESC</p>
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// <p>排序的依据字段（可选值为FirstTimestamp, LastTimestamp），默认值为LastTimestamp</p>
	OrderField *string `json:"OrderField,omitnil,omitempty" name:"OrderField"`

	// <p>过滤条件<br>注意: </p><ol><li>Filter.Name：目前支持ResourceKind（按事件关联的资源类型过滤）；Type（按事件类型过滤）</li><li>Filter.Values：<br>对于Name为ResourceKind，Values的可选取值为Deployment, Replicaset, Pod等K8S资源类型；<br>对于Name为Type，Values的可选取值仅为Normal或者Warning；<br>Values为多个的时候表示同时满足</li><li>Filter. Negative和Filter. Fuzzy没有使用</li></ol>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

type DescribeEventsRequest struct {
	*tchttp.BaseRequest
	
	// <p>服务类型，TRAIN为任务式建模, NOTEBOOK为Notebook, INFER为在线服务, BATCH为批量预测<br>枚举值：</p><ul><li>TRAIN</li><li>NOTEBOOK</li><li>INFER</li><li>BATCH</li></ul>
	Service *string `json:"Service,omitnil,omitempty" name:"Service"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>服务ID，和Service参数对应，不同Service的服务ID获取方式不同，具体如下：</p><ul><li>Service类型为TRAIN：<br>调用<a href="/document/product/851/75089">DescribeTrainingTask接口</a>查询训练任务详情，ServiceId为接口返回值中Response.TrainingTaskDetail.LatestInstanceId</li><li>Service类型为NOTEBOOK：<br>调用<a href="/document/product/851/95662">DescribeNotebook接口</a>查询Notebook详情，ServiceId为接口返回值中Response.NotebookDetail.PodName</li><li>Service类型为INFER：<br>调用<a href="/document/product/851/82285">DescribeModelServiceGroup接口</a>查询服务组详情，ServiceId为接口返回值中Response.ServiceGroup.Services.ServiceId</li><li>Service类型为BATCH：<br>调用<a href="/document/product/851/80180">DescribeBatchTask接口</a>查询跑批任务详情，ServiceId为接口返回值中Response.BatchTaskDetail.LatestInstanceId</li></ul>
	ServiceId *string `json:"ServiceId,omitnil,omitempty" name:"ServiceId"`

	// <p>查询事件最早发生的时间（RFC3339格式的时间字符串），默认值为当前时间的前一天</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>查询事件最晚发生的时间（RFC3339格式的时间字符串），默认值为当前时间</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>分页Limit，默认值为100，最大值为100</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>分页Offset，默认值为0</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>排列顺序（可选值为ASC, DESC ），默认为DESC</p>
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// <p>排序的依据字段（可选值为FirstTimestamp, LastTimestamp），默认值为LastTimestamp</p>
	OrderField *string `json:"OrderField,omitnil,omitempty" name:"OrderField"`

	// <p>过滤条件<br>注意: </p><ol><li>Filter.Name：目前支持ResourceKind（按事件关联的资源类型过滤）；Type（按事件类型过滤）</li><li>Filter.Values：<br>对于Name为ResourceKind，Values的可选取值为Deployment, Replicaset, Pod等K8S资源类型；<br>对于Name为Type，Values的可选取值仅为Normal或者Warning；<br>Values为多个的时候表示同时满足</li><li>Filter. Negative和Filter. Fuzzy没有使用</li></ol>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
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
	delete(f, "Service")
	delete(f, "TiProjectId")
	delete(f, "ServiceId")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "Order")
	delete(f, "OrderField")
	delete(f, "Filters")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeEventsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeEventsResponseParams struct {
	// <p>事件的列表</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Events []*Event `json:"Events,omitnil,omitempty" name:"Events"`

	// <p>此次查询的事件的个数</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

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
type DescribeExportRequestParams struct {
	// <p>日志下载任务的ID</p>
	ExportId *string `json:"ExportId,omitnil,omitempty" name:"ExportId"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

type DescribeExportRequest struct {
	*tchttp.BaseRequest
	
	// <p>日志下载任务的ID</p>
	ExportId *string `json:"ExportId,omitnil,omitempty" name:"ExportId"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

func (r *DescribeExportRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeExportRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ExportId")
	delete(f, "TiProjectId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeExportRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeExportResponseParams struct {
	// <p>日志下载任务的ID</p>
	ExportId *string `json:"ExportId,omitnil,omitempty" name:"ExportId"`

	// <p>日志下载文件名</p>
	FileName *string `json:"FileName,omitnil,omitempty" name:"FileName"`

	// <p>日志导出路径,有效期一个小时，请尽快使用该路径下载。</p>
	CosPath *string `json:"CosPath,omitnil,omitempty" name:"CosPath"`

	// <p>下载任务创建时间</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>日志文件大小</p>
	FileSize *string `json:"FileSize,omitnil,omitempty" name:"FileSize"`

	// <p>日志下载状态。Processing:导出正在进行中，Completed:导出完成，Failed:导出失败，Expired:日志导出已过期(三天有效期), Queuing 排队中</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeExportResponse struct {
	*tchttp.BaseResponse
	Response *DescribeExportResponseParams `json:"Response"`
}

func (r *DescribeExportResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeExportResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeInferTemplatesRequestParams struct {

}

type DescribeInferTemplatesRequest struct {
	*tchttp.BaseRequest
	
}

func (r *DescribeInferTemplatesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeInferTemplatesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeInferTemplatesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeInferTemplatesResponseParams struct {
	// 模板列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	FrameworkTemplates []*InferTemplateGroup `json:"FrameworkTemplates,omitnil,omitempty" name:"FrameworkTemplates"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeInferTemplatesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeInferTemplatesResponseParams `json:"Response"`
}

func (r *DescribeInferTemplatesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeInferTemplatesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeJudgeTemplateHintsRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

type DescribeJudgeTemplateHintsRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

func (r *DescribeJudgeTemplateHintsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeJudgeTemplateHintsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeJudgeTemplateHintsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeJudgeTemplateHintsResponseParams struct {
	// 打分模板输入提示
	Hints []*JudgeTemplateHint `json:"Hints,omitnil,omitempty" name:"Hints"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeJudgeTemplateHintsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeJudgeTemplateHintsResponseParams `json:"Response"`
}

func (r *DescribeJudgeTemplateHintsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeJudgeTemplateHintsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeJudgedDatumRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>任务ID</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>评测集索引，从1开始</p>
	DatasetIndex *uint64 `json:"DatasetIndex,omitnil,omitempty" name:"DatasetIndex"`

	// <p>Name: Status     // - ALL:全部     // - FAILED:失败     // - SUCCEEDED:成功</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>第几条（由于是offset故从0开始）</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>评测指标分数范围筛选条件</p>
	MetricScoreRangeFilter *MetricScoreRange `json:"MetricScoreRangeFilter,omitnil,omitempty" name:"MetricScoreRangeFilter"`
}

type DescribeJudgedDatumRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>任务ID</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>评测集索引，从1开始</p>
	DatasetIndex *uint64 `json:"DatasetIndex,omitnil,omitempty" name:"DatasetIndex"`

	// <p>Name: Status     // - ALL:全部     // - FAILED:失败     // - SUCCEEDED:成功</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>第几条（由于是offset故从0开始）</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>评测指标分数范围筛选条件</p>
	MetricScoreRangeFilter *MetricScoreRange `json:"MetricScoreRangeFilter,omitnil,omitempty" name:"MetricScoreRangeFilter"`
}

func (r *DescribeJudgedDatumRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeJudgedDatumRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "TaskId")
	delete(f, "DatasetIndex")
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "MetricScoreRangeFilter")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeJudgedDatumRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeJudgedDatumResponseParams struct {
	// <p>数据类型</p><ul><li>BUILT_IN_OBJDS: 内置客观评测集：返回BuiltInEvaluationDatasetItem字段</li><li>USER: 用户评测集：返回Data字段</li></ul>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>在框1的“数据预览”里，按需求展示成：role为user的列表元素<br><pre><code>    [role:user] 1+1=?    [role:user] 1+2=?</code></pre></p><p>在框2里，展示每个字段，并且messages不做过滤，格式类似框1</p>
	Data *string `json:"Data,omitnil,omitempty" name:"Data"`

	// <p>内置评测集数据</p>
	BuiltInEvaluationDatasetItem *BuiltInEvaluationDatasetItem `json:"BuiltInEvaluationDatasetItem,omitnil,omitempty" name:"BuiltInEvaluationDatasetItem"`

	// <p>本数据集最多包含多少条数据（后续传入的 DatumIndex 需要小于等于该值）</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>失败条数</p>
	FailedCount *uint64 `json:"FailedCount,omitnil,omitempty" name:"FailedCount"`

	// <p>该条数据实际为第几条数据，用于进一步请求打分详情</p>
	DatumIndex *uint64 `json:"DatumIndex,omitnil,omitempty" name:"DatumIndex"`

	// <p>评测指标分数范围筛选条件</p>
	MetricScoreRangeList []*MetricScoreRange `json:"MetricScoreRangeList,omitnil,omitempty" name:"MetricScoreRangeList"`

	// <p>分数范围过滤后的数据总数</p>
	FilteredTotalCount *uint64 `json:"FilteredTotalCount,omitnil,omitempty" name:"FilteredTotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeJudgedDatumResponse struct {
	*tchttp.BaseResponse
	Response *DescribeJudgedDatumResponseParams `json:"Response"`
}

func (r *DescribeJudgedDatumResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeJudgedDatumResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeJudgedDatumScoringDetailRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 任务ID
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 选择的模型的名称
	ModelNames []*string `json:"ModelNames,omitnil,omitempty" name:"ModelNames"`

	// 评测集索引，从1开始
	DatasetIndex *uint64 `json:"DatasetIndex,omitnil,omitempty" name:"DatasetIndex"`

	// 该条数据是第几条，从1开始
	DatumIndex *uint64 `json:"DatumIndex,omitnil,omitempty" name:"DatumIndex"`

	// 评测指标名
	MetricName *string `json:"MetricName,omitnil,omitempty" name:"MetricName"`
}

type DescribeJudgedDatumScoringDetailRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 任务ID
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 选择的模型的名称
	ModelNames []*string `json:"ModelNames,omitnil,omitempty" name:"ModelNames"`

	// 评测集索引，从1开始
	DatasetIndex *uint64 `json:"DatasetIndex,omitnil,omitempty" name:"DatasetIndex"`

	// 该条数据是第几条，从1开始
	DatumIndex *uint64 `json:"DatumIndex,omitnil,omitempty" name:"DatumIndex"`

	// 评测指标名
	MetricName *string `json:"MetricName,omitnil,omitempty" name:"MetricName"`
}

func (r *DescribeJudgedDatumScoringDetailRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeJudgedDatumScoringDetailRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "TaskId")
	delete(f, "ModelNames")
	delete(f, "DatasetIndex")
	delete(f, "DatumIndex")
	delete(f, "MetricName")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeJudgedDatumScoringDetailRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeJudgedDatumScoringDetailResponseParams struct {
	// 模型输出与打分详情
	Details []*JudgedDetail `json:"Details,omitnil,omitempty" name:"Details"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeJudgedDatumScoringDetailResponse struct {
	*tchttp.BaseResponse
	Response *DescribeJudgedDatumScoringDetailResponseParams `json:"Response"`
}

func (r *DescribeJudgedDatumScoringDetailResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeJudgedDatumScoringDetailResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeLLMAPIConnectivityRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>评测第三方url及鉴权信息</p>
	ThirdPartyAPIInfo *ThirdPartyAPIInfo `json:"ThirdPartyAPIInfo,omitnil,omitempty" name:"ThirdPartyAPIInfo"`

	// <p>评测时所需推理参数</p>
	InferParam *string `json:"InferParam,omitnil,omitempty" name:"InferParam"`

	// <p>模型名称</p>
	ModelName *string `json:"ModelName,omitnil,omitempty" name:"ModelName"`

	// 配置管理模式的供应商 ID；与 ModelInfoId 同时填写，后端读取保存的鉴权信息
	SupplierId *string `json:"SupplierId,omitnil,omitempty" name:"SupplierId"`

	// 配置管理模式的模型 ID；与 SupplierId 同时填写
	ModelInfoId *string `json:"ModelInfoId,omitnil,omitempty" name:"ModelInfoId"`
}

type DescribeLLMAPIConnectivityRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>评测第三方url及鉴权信息</p>
	ThirdPartyAPIInfo *ThirdPartyAPIInfo `json:"ThirdPartyAPIInfo,omitnil,omitempty" name:"ThirdPartyAPIInfo"`

	// <p>评测时所需推理参数</p>
	InferParam *string `json:"InferParam,omitnil,omitempty" name:"InferParam"`

	// <p>模型名称</p>
	ModelName *string `json:"ModelName,omitnil,omitempty" name:"ModelName"`

	// 配置管理模式的供应商 ID；与 ModelInfoId 同时填写，后端读取保存的鉴权信息
	SupplierId *string `json:"SupplierId,omitnil,omitempty" name:"SupplierId"`

	// 配置管理模式的模型 ID；与 SupplierId 同时填写
	ModelInfoId *string `json:"ModelInfoId,omitnil,omitempty" name:"ModelInfoId"`
}

func (r *DescribeLLMAPIConnectivityRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeLLMAPIConnectivityRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "ThirdPartyAPIInfo")
	delete(f, "InferParam")
	delete(f, "ModelName")
	delete(f, "SupplierId")
	delete(f, "ModelInfoId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeLLMAPIConnectivityRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeLLMAPIConnectivityResponseParams struct {
	// <p>访问状态</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>针对Status进一步说明</p>
	Message *string `json:"Message,omitnil,omitempty" name:"Message"`

	// <p>提示内容，前端进一步提示</p>
	Hint *string `json:"Hint,omitnil,omitempty" name:"Hint"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeLLMAPIConnectivityResponse struct {
	*tchttp.BaseResponse
	Response *DescribeLLMAPIConnectivityResponseParams `json:"Response"`
}

func (r *DescribeLLMAPIConnectivityResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeLLMAPIConnectivityResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeLatestComparisonEvaluationsRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

type DescribeLatestComparisonEvaluationsRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

func (r *DescribeLatestComparisonEvaluationsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeLatestComparisonEvaluationsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeLatestComparisonEvaluationsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeLatestComparisonEvaluationsResponseParams struct {
	// 所选的客观评测列表
	ObjectiveEvaluations []*ObjectiveEvaluation `json:"ObjectiveEvaluations,omitnil,omitempty" name:"ObjectiveEvaluations"`

	// 所选的主观评测列表
	SubjectiveEvaluations []*SubjectiveEvaluation `json:"SubjectiveEvaluations,omitnil,omitempty" name:"SubjectiveEvaluations"`

	// 保存的聚合指标页面信息
	SavedSpec *string `json:"SavedSpec,omitnil,omitempty" name:"SavedSpec"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeLatestComparisonEvaluationsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeLatestComparisonEvaluationsResponseParams `json:"Response"`
}

func (r *DescribeLatestComparisonEvaluationsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeLatestComparisonEvaluationsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeLogsRequestParams struct {
	// <p>服务类型，TRAIN为任务式建模, NOTEBOOK为Notebook, INFER为在线服务, BATCH为批量预测<br>枚举值：</p><ul><li>TRAIN</li><li>NOTEBOOK</li><li>INFER</li><li>BATCH</li></ul>
	Service *string `json:"Service,omitnil,omitempty" name:"Service"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>日志查询开始时间（RFC3339格式的时间字符串），默认值为当前时间的前一个小时</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>日志查询结束时间（RFC3339格式的时间字符串），默认值为当前时间</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>日志查询条数，默认值100，最大值1000</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>服务ID，和Service参数对应，不同Service的服务ID获取方式不同，具体如下：</p><ul><li>Service类型为TRAIN：<br>调用<a href="/document/product/851/75089">DescribeTrainingTask接口</a>查询训练任务详情，ServiceId为接口返回值中Response.TrainingTaskDetail.LatestInstanceId</li><li>Service类型为NOTEBOOK：<br>调用<a href="/document/product/851/95662">DescribeNotebook接口</a>查询Notebook详情，ServiceId为接口返回值中Response.NotebookDetail.PodName</li><li>Service类型为INFER：<br>调用<a href="/document/product/851/82285">DescribeModelServiceGroup接口</a>查询服务组详情，ServiceId为接口返回值中Response.ServiceGroup.Services.ServiceId</li><li>Service类型为BATCH：<br>调用<a href="/document/product/851/80180">DescribeBatchTask接口</a>查询跑批任务详情，ServiceId为接口返回值中Response.BatchTaskDetail.LatestInstanceId</li></ul>
	ServiceId *string `json:"ServiceId,omitnil,omitempty" name:"ServiceId"`

	// <p>Pod的名称，即需要查询服务对应的Pod，和Service参数对应，不同Service的PodName获取方式不同，具体如下：</p><ul><li>Service类型为TRAIN：<br>调用<a href="/document/product/851/75088">DescribeTrainingTaskPods接口</a>查询训练任务pod列表，PodName为接口返回值中Response.PodNames</li><li>Service类型为NOTEBOOK：<br>调用<a href="/document/product/851/95662">DescribeNotebook接口</a>查询Notebook详情，PodName为接口返回值中Response.NotebookDetail.PodName</li><li>Service类型为INFER：<br>调用<a href="/document/product/851/82287">DescribeModelService接口</a>查询单个服务详情，PodName为接口返回值中Response.Service.ServiceInfo.PodInfos</li><li>Service类型为BATCH：<br>调用<a href="/document/product/851/80180">DescribeBatchTask接口</a>查询跑批任务详情，PodName为接口返回值中Response.BatchTaskDetail. PodList<br>注：支持结尾通配符*</li></ul>
	PodName *string `json:"PodName,omitnil,omitempty" name:"PodName"`

	// <p>排序方向（可选值为ASC, DESC ），默认为DESC</p>
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// <p>按哪个字段排序（可选值为Timestamp），默认值为Timestamp</p>
	OrderField *string `json:"OrderField,omitnil,omitempty" name:"OrderField"`

	// <p>日志查询上下文，查询下一页的时候需要回传这个字段，该字段来自本接口的返回</p>
	Context *string `json:"Context,omitnil,omitempty" name:"Context"`

	// <p>过滤条件<br>注意: </p><ol><li>Filter.Name：目前只支持Key（也就是按关键字过滤日志）</li><li>Filter.Values：表示过滤日志的关键字；Values为多个的时候表示同时满足</li><li>Filter. Negative和Filter. Fuzzy没有使用</li></ol>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>使用OFFSET分页查询时，指定返回的数据偏移量，默认为0</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>日志类别</p><p>枚举值：</p><ul><li>stdout： stdout</li><li>stderr： stderr</li></ul><p>默认值：&quot;&quot;</p>
	LogStream *string `json:"LogStream,omitnil,omitempty" name:"LogStream"`
}

type DescribeLogsRequest struct {
	*tchttp.BaseRequest
	
	// <p>服务类型，TRAIN为任务式建模, NOTEBOOK为Notebook, INFER为在线服务, BATCH为批量预测<br>枚举值：</p><ul><li>TRAIN</li><li>NOTEBOOK</li><li>INFER</li><li>BATCH</li></ul>
	Service *string `json:"Service,omitnil,omitempty" name:"Service"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>日志查询开始时间（RFC3339格式的时间字符串），默认值为当前时间的前一个小时</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>日志查询结束时间（RFC3339格式的时间字符串），默认值为当前时间</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>日志查询条数，默认值100，最大值1000</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>服务ID，和Service参数对应，不同Service的服务ID获取方式不同，具体如下：</p><ul><li>Service类型为TRAIN：<br>调用<a href="/document/product/851/75089">DescribeTrainingTask接口</a>查询训练任务详情，ServiceId为接口返回值中Response.TrainingTaskDetail.LatestInstanceId</li><li>Service类型为NOTEBOOK：<br>调用<a href="/document/product/851/95662">DescribeNotebook接口</a>查询Notebook详情，ServiceId为接口返回值中Response.NotebookDetail.PodName</li><li>Service类型为INFER：<br>调用<a href="/document/product/851/82285">DescribeModelServiceGroup接口</a>查询服务组详情，ServiceId为接口返回值中Response.ServiceGroup.Services.ServiceId</li><li>Service类型为BATCH：<br>调用<a href="/document/product/851/80180">DescribeBatchTask接口</a>查询跑批任务详情，ServiceId为接口返回值中Response.BatchTaskDetail.LatestInstanceId</li></ul>
	ServiceId *string `json:"ServiceId,omitnil,omitempty" name:"ServiceId"`

	// <p>Pod的名称，即需要查询服务对应的Pod，和Service参数对应，不同Service的PodName获取方式不同，具体如下：</p><ul><li>Service类型为TRAIN：<br>调用<a href="/document/product/851/75088">DescribeTrainingTaskPods接口</a>查询训练任务pod列表，PodName为接口返回值中Response.PodNames</li><li>Service类型为NOTEBOOK：<br>调用<a href="/document/product/851/95662">DescribeNotebook接口</a>查询Notebook详情，PodName为接口返回值中Response.NotebookDetail.PodName</li><li>Service类型为INFER：<br>调用<a href="/document/product/851/82287">DescribeModelService接口</a>查询单个服务详情，PodName为接口返回值中Response.Service.ServiceInfo.PodInfos</li><li>Service类型为BATCH：<br>调用<a href="/document/product/851/80180">DescribeBatchTask接口</a>查询跑批任务详情，PodName为接口返回值中Response.BatchTaskDetail. PodList<br>注：支持结尾通配符*</li></ul>
	PodName *string `json:"PodName,omitnil,omitempty" name:"PodName"`

	// <p>排序方向（可选值为ASC, DESC ），默认为DESC</p>
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// <p>按哪个字段排序（可选值为Timestamp），默认值为Timestamp</p>
	OrderField *string `json:"OrderField,omitnil,omitempty" name:"OrderField"`

	// <p>日志查询上下文，查询下一页的时候需要回传这个字段，该字段来自本接口的返回</p>
	Context *string `json:"Context,omitnil,omitempty" name:"Context"`

	// <p>过滤条件<br>注意: </p><ol><li>Filter.Name：目前只支持Key（也就是按关键字过滤日志）</li><li>Filter.Values：表示过滤日志的关键字；Values为多个的时候表示同时满足</li><li>Filter. Negative和Filter. Fuzzy没有使用</li></ol>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>使用OFFSET分页查询时，指定返回的数据偏移量，默认为0</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>日志类别</p><p>枚举值：</p><ul><li>stdout： stdout</li><li>stderr： stderr</li></ul><p>默认值：&quot;&quot;</p>
	LogStream *string `json:"LogStream,omitnil,omitempty" name:"LogStream"`
}

func (r *DescribeLogsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeLogsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Service")
	delete(f, "TiProjectId")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "Limit")
	delete(f, "ServiceId")
	delete(f, "PodName")
	delete(f, "Order")
	delete(f, "OrderField")
	delete(f, "Context")
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "LogStream")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeLogsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeLogsResponseParams struct {
	// <p>分页的游标</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Context *string `json:"Context,omitnil,omitempty" name:"Context"`

	// <p>日志数组</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Content []*LogIdentity `json:"Content,omitnil,omitempty" name:"Content"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeLogsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeLogsResponseParams `json:"Response"`
}

func (r *DescribeLogsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeLogsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeModelAccelerateTaskRequestParams struct {
	// <p>模型加速任务ID</p>
	ModelAccTaskId *string `json:"ModelAccTaskId,omitnil,omitempty" name:"ModelAccTaskId"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

type DescribeModelAccelerateTaskRequest struct {
	*tchttp.BaseRequest
	
	// <p>模型加速任务ID</p>
	ModelAccTaskId *string `json:"ModelAccTaskId,omitnil,omitempty" name:"ModelAccTaskId"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

func (r *DescribeModelAccelerateTaskRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeModelAccelerateTaskRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ModelAccTaskId")
	delete(f, "TiProjectId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeModelAccelerateTaskRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeModelAccelerateTaskResponseParams struct {
	// <p>模型加速任务详情</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ModelAccelerateTask *ModelAccelerateTask `json:"ModelAccelerateTask,omitnil,omitempty" name:"ModelAccelerateTask"`

	// <p>模型加速时长，单位s</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ModelAccRuntimeInSecond *uint64 `json:"ModelAccRuntimeInSecond,omitnil,omitempty" name:"ModelAccRuntimeInSecond"`

	// <p>模型加速任务开始时间</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ModelAccStartTime *string `json:"ModelAccStartTime,omitnil,omitempty" name:"ModelAccStartTime"`

	// <p>模型加速任务结束时间</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ModelAccEndTime *string `json:"ModelAccEndTime,omitnil,omitempty" name:"ModelAccEndTime"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeModelAccelerateTaskResponse struct {
	*tchttp.BaseResponse
	Response *DescribeModelAccelerateTaskResponseParams `json:"Response"`
}

func (r *DescribeModelAccelerateTaskResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeModelAccelerateTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeModelAccelerateVersionsRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 过滤条件
	//     Filter.Name: 枚举值: ModelJobName (任务名称)|TrainingModelVersionId (模型版本id)
	//     Filter.Values: 当长度为1时，支持模糊查询; 不为1时，精确查询
	// 每次请求的Filters的上限为10，Filter.Values的上限为100
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 排序字段; 枚举值: CreateTime (创建时间) ；默认CreateTime
	OrderField *string `json:"OrderField,omitnil,omitempty" name:"OrderField"`

	// 排序方向; 枚举值: ASC | DESC；默认DESC
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// 分页查询起始位置，如：Limit为100，第一页Offset为0，第二页Offset为100...即每页左边为闭区间; 默认0
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页查询每页大小，最大20000; 默认10
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 模型ID
	TrainingModelId *string `json:"TrainingModelId,omitnil,omitempty" name:"TrainingModelId"`
}

type DescribeModelAccelerateVersionsRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 过滤条件
	//     Filter.Name: 枚举值: ModelJobName (任务名称)|TrainingModelVersionId (模型版本id)
	//     Filter.Values: 当长度为1时，支持模糊查询; 不为1时，精确查询
	// 每次请求的Filters的上限为10，Filter.Values的上限为100
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 排序字段; 枚举值: CreateTime (创建时间) ；默认CreateTime
	OrderField *string `json:"OrderField,omitnil,omitempty" name:"OrderField"`

	// 排序方向; 枚举值: ASC | DESC；默认DESC
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// 分页查询起始位置，如：Limit为100，第一页Offset为0，第二页Offset为100...即每页左边为闭区间; 默认0
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页查询每页大小，最大20000; 默认10
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 模型ID
	TrainingModelId *string `json:"TrainingModelId,omitnil,omitempty" name:"TrainingModelId"`
}

func (r *DescribeModelAccelerateVersionsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeModelAccelerateVersionsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "Filters")
	delete(f, "OrderField")
	delete(f, "Order")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "TrainingModelId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeModelAccelerateVersionsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeModelAccelerateVersionsResponseParams struct {
	// 优化模型总数； 注意接口是分页拉取的，total是指优化模型节点总数，不是本次返回中ModelAccelerateVersions数组的大小
	// 注意：此字段可能返回 null，表示取不到有效值。
	// 注意：此字段可能返回 null，表示取不到有效值。
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 优化模型列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	ModelAccelerateVersions []*ModelAccelerateVersion `json:"ModelAccelerateVersions,omitnil,omitempty" name:"ModelAccelerateVersions"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeModelAccelerateVersionsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeModelAccelerateVersionsResponseParams `json:"Response"`
}

func (r *DescribeModelAccelerateVersionsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeModelAccelerateVersionsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeModelServiceCallInfoRequestParams struct {
	// 服务组id
	ServiceGroupId *string `json:"ServiceGroupId,omitnil,omitempty" name:"ServiceGroupId"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 服务分类
	//
	// Deprecated: ServiceCategory is deprecated.
	ServiceCategory *string `json:"ServiceCategory,omitnil,omitempty" name:"ServiceCategory"`
}

type DescribeModelServiceCallInfoRequest struct {
	*tchttp.BaseRequest
	
	// 服务组id
	ServiceGroupId *string `json:"ServiceGroupId,omitnil,omitempty" name:"ServiceGroupId"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 服务分类
	ServiceCategory *string `json:"ServiceCategory,omitnil,omitempty" name:"ServiceCategory"`
}

func (r *DescribeModelServiceCallInfoRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeModelServiceCallInfoRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ServiceGroupId")
	delete(f, "TiProjectId")
	delete(f, "ServiceCategory")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeModelServiceCallInfoRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeModelServiceCallInfoResponseParams struct {
	// 服务调用信息
	ServiceCallInfo *ServiceCallInfo `json:"ServiceCallInfo,omitnil,omitempty" name:"ServiceCallInfo"`

	// 升级网关调用信息
	InferGatewayCallInfo *InferGatewayCallInfo `json:"InferGatewayCallInfo,omitnil,omitempty" name:"InferGatewayCallInfo"`

	// 默认nginx网关的调用信息
	DefaultNginxGatewayCallInfo *DefaultNginxGatewayCallInfo `json:"DefaultNginxGatewayCallInfo,omitnil,omitempty" name:"DefaultNginxGatewayCallInfo"`

	// 太极服务的调用信息
	TJCallInfo *TJCallInfo `json:"TJCallInfo,omitnil,omitempty" name:"TJCallInfo"`

	// 内网调用信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	IntranetCallInfo *IntranetCallInfo `json:"IntranetCallInfo,omitnil,omitempty" name:"IntranetCallInfo"`

	// 基于新网关的服务调用信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	ServiceCallInfoV2 *ServiceCallInfoV2 `json:"ServiceCallInfoV2,omitnil,omitempty" name:"ServiceCallInfoV2"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeModelServiceCallInfoResponse struct {
	*tchttp.BaseResponse
	Response *DescribeModelServiceCallInfoResponseParams `json:"Response"`
}

func (r *DescribeModelServiceCallInfoResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeModelServiceCallInfoResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeModelServiceGroupRequestParams struct {
	// 服务组ID
	ServiceGroupId *string `json:"ServiceGroupId,omitnil,omitempty" name:"ServiceGroupId"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 服务分类
	//
	// Deprecated: ServiceCategory is deprecated.
	ServiceCategory *string `json:"ServiceCategory,omitnil,omitempty" name:"ServiceCategory"`
}

type DescribeModelServiceGroupRequest struct {
	*tchttp.BaseRequest
	
	// 服务组ID
	ServiceGroupId *string `json:"ServiceGroupId,omitnil,omitempty" name:"ServiceGroupId"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 服务分类
	ServiceCategory *string `json:"ServiceCategory,omitnil,omitempty" name:"ServiceCategory"`
}

func (r *DescribeModelServiceGroupRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeModelServiceGroupRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ServiceGroupId")
	delete(f, "TiProjectId")
	delete(f, "ServiceCategory")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeModelServiceGroupRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeModelServiceGroupResponseParams struct {
	// 服务组信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	ServiceGroup *ServiceGroup `json:"ServiceGroup,omitnil,omitempty" name:"ServiceGroup"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeModelServiceGroupResponse struct {
	*tchttp.BaseResponse
	Response *DescribeModelServiceGroupResponseParams `json:"Response"`
}

func (r *DescribeModelServiceGroupResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeModelServiceGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeModelServiceGroupsRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>偏移量，默认为0</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>返回数量，默认为20，最大值为100</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>输出列表的排列顺序。取值范围：ASC：升序排列 DESC：降序排列</p>
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// <p>排序的依据字段， 取值范围 &quot;CreateTime&quot; &quot;UpdateTime&quot;</p>
	OrderField *string `json:"OrderField,omitnil,omitempty" name:"OrderField"`

	// <p>分页参数，支持的分页过滤Name包括：<br>[&quot;ClusterId&quot;, &quot;ServiceId&quot;, &quot;ServiceGroupName&quot;, &quot;ServiceGroupId&quot;,&quot;Status&quot;,&quot;CreatedBy&quot;,&quot;ModelVersionId&quot;]</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>标签过滤参数</p>
	TagFilters []*TagFilter `json:"TagFilters,omitnil,omitempty" name:"TagFilters"`

	// <p>服务分类</p>
	//
	// Deprecated: ServiceCategory is deprecated.
	ServiceCategory *string `json:"ServiceCategory,omitnil,omitempty" name:"ServiceCategory"`
}

type DescribeModelServiceGroupsRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>偏移量，默认为0</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>返回数量，默认为20，最大值为100</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>输出列表的排列顺序。取值范围：ASC：升序排列 DESC：降序排列</p>
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// <p>排序的依据字段， 取值范围 &quot;CreateTime&quot; &quot;UpdateTime&quot;</p>
	OrderField *string `json:"OrderField,omitnil,omitempty" name:"OrderField"`

	// <p>分页参数，支持的分页过滤Name包括：<br>[&quot;ClusterId&quot;, &quot;ServiceId&quot;, &quot;ServiceGroupName&quot;, &quot;ServiceGroupId&quot;,&quot;Status&quot;,&quot;CreatedBy&quot;,&quot;ModelVersionId&quot;]</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>标签过滤参数</p>
	TagFilters []*TagFilter `json:"TagFilters,omitnil,omitempty" name:"TagFilters"`

	// <p>服务分类</p>
	ServiceCategory *string `json:"ServiceCategory,omitnil,omitempty" name:"ServiceCategory"`
}

func (r *DescribeModelServiceGroupsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeModelServiceGroupsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Order")
	delete(f, "OrderField")
	delete(f, "Filters")
	delete(f, "TagFilters")
	delete(f, "ServiceCategory")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeModelServiceGroupsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeModelServiceGroupsResponseParams struct {
	// <p>推理服务组数量。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>服务组信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ServiceGroups []*ServiceGroup `json:"ServiceGroups,omitnil,omitempty" name:"ServiceGroups"`

	// <p>当前uin和region下全量服务组数量</p>
	GlobalTotalCount *int64 `json:"GlobalTotalCount,omitnil,omitempty" name:"GlobalTotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeModelServiceGroupsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeModelServiceGroupsResponseParams `json:"Response"`
}

func (r *DescribeModelServiceGroupsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeModelServiceGroupsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeModelServiceHotUpdatedRequestParams struct {
	// 镜像信息，配置服务运行所需的镜像地址等信息
	ImageInfo *ImageInfo `json:"ImageInfo,omitnil,omitempty" name:"ImageInfo"`

	// 模型信息，需要挂载模型时填写
	ModelInfo *ModelInfo `json:"ModelInfo,omitnil,omitempty" name:"ModelInfo"`

	// 挂载信息
	VolumeMount *VolumeMount `json:"VolumeMount,omitnil,omitempty" name:"VolumeMount"`
}

type DescribeModelServiceHotUpdatedRequest struct {
	*tchttp.BaseRequest
	
	// 镜像信息，配置服务运行所需的镜像地址等信息
	ImageInfo *ImageInfo `json:"ImageInfo,omitnil,omitempty" name:"ImageInfo"`

	// 模型信息，需要挂载模型时填写
	ModelInfo *ModelInfo `json:"ModelInfo,omitnil,omitempty" name:"ModelInfo"`

	// 挂载信息
	VolumeMount *VolumeMount `json:"VolumeMount,omitnil,omitempty" name:"VolumeMount"`
}

func (r *DescribeModelServiceHotUpdatedRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeModelServiceHotUpdatedRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ImageInfo")
	delete(f, "ModelInfo")
	delete(f, "VolumeMount")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeModelServiceHotUpdatedRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeModelServiceHotUpdatedResponseParams struct {
	// 模型加速标志位.Allowed 允许模型加速. Forbidden 禁止模型加速
	ModelTurboFlag *string `json:"ModelTurboFlag,omitnil,omitempty" name:"ModelTurboFlag"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeModelServiceHotUpdatedResponse struct {
	*tchttp.BaseResponse
	Response *DescribeModelServiceHotUpdatedResponseParams `json:"Response"`
}

func (r *DescribeModelServiceHotUpdatedResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeModelServiceHotUpdatedResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeModelServiceRequestParams struct {
	// 服务id
	ServiceId *string `json:"ServiceId,omitnil,omitempty" name:"ServiceId"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 服务分类
	//
	// Deprecated: ServiceCategory is deprecated.
	ServiceCategory *string `json:"ServiceCategory,omitnil,omitempty" name:"ServiceCategory"`
}

type DescribeModelServiceRequest struct {
	*tchttp.BaseRequest
	
	// 服务id
	ServiceId *string `json:"ServiceId,omitnil,omitempty" name:"ServiceId"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 服务分类
	ServiceCategory *string `json:"ServiceCategory,omitnil,omitempty" name:"ServiceCategory"`
}

func (r *DescribeModelServiceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeModelServiceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ServiceId")
	delete(f, "TiProjectId")
	delete(f, "ServiceCategory")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeModelServiceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeModelServiceResponseParams struct {
	// 服务信息
	Service *Service `json:"Service,omitnil,omitempty" name:"Service"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeModelServiceResponse struct {
	*tchttp.BaseResponse
	Response *DescribeModelServiceResponseParams `json:"Response"`
}

func (r *DescribeModelServiceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeModelServiceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMountInstanceRequestParams struct {
	// 数据源类型英文名
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 存储实例ID
	StorageId *string `json:"StorageId,omitnil,omitempty" name:"StorageId"`
}

type DescribeMountInstanceRequest struct {
	*tchttp.BaseRequest
	
	// 数据源类型英文名
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 存储实例ID
	StorageId *string `json:"StorageId,omitnil,omitempty" name:"StorageId"`
}

func (r *DescribeMountInstanceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMountInstanceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Type")
	delete(f, "TiProjectId")
	delete(f, "StorageId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMountInstanceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMountInstanceResponseParams struct {
	// 挂载的实例详情
	MountInstance *MountInstanceInfo `json:"MountInstance,omitnil,omitempty" name:"MountInstance"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMountInstanceResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMountInstanceResponseParams `json:"Response"`
}

func (r *DescribeMountInstanceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMountInstanceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMountInstancesRequestParams struct {
	// 数据源类型英文名
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 偏移量
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页大小
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeMountInstancesRequest struct {
	*tchttp.BaseRequest
	
	// 数据源类型英文名
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 偏移量
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页大小
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeMountInstancesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMountInstancesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Type")
	delete(f, "TiProjectId")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMountInstancesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMountInstancesResponseParams struct {
	// 挂载的实例列表
	MountInstances []*MountInstanceInfo `json:"MountInstances,omitnil,omitempty" name:"MountInstances"`

	// 总条数
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMountInstancesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMountInstancesResponseParams `json:"Response"`
}

func (r *DescribeMountInstancesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMountInstancesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMountLimitsRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 过滤条件
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 偏移量
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页大小
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 输出列表的排列顺序。取值范围：ASC：升序排列 DESC：降序排列
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// 排序的依据字段
	OrderField *string `json:"OrderField,omitnil,omitempty" name:"OrderField"`
}

type DescribeMountLimitsRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 过滤条件
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 偏移量
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页大小
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 输出列表的排列顺序。取值范围：ASC：升序排列 DESC：降序排列
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// 排序的依据字段
	OrderField *string `json:"OrderField,omitnil,omitempty" name:"OrderField"`
}

func (r *DescribeMountLimitsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMountLimitsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Order")
	delete(f, "OrderField")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMountLimitsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMountLimitsResponseParams struct {
	// 挂载限制列表
	MountLimits []*MountLimitInfo `json:"MountLimits,omitnil,omitempty" name:"MountLimits"`

	// 总数
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMountLimitsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMountLimitsResponseParams `json:"Response"`
}

func (r *DescribeMountLimitsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMountLimitsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeNotebookRequestParams struct {
	// notebook id
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

type DescribeNotebookRequest struct {
	*tchttp.BaseRequest
	
	// notebook id
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

func (r *DescribeNotebookRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeNotebookRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Id")
	delete(f, "TiProjectId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeNotebookRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeNotebookResponseParams struct {
	// 详情
	NotebookDetail *NotebookDetail `json:"NotebookDetail,omitnil,omitempty" name:"NotebookDetail"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeNotebookResponse struct {
	*tchttp.BaseResponse
	Response *DescribeNotebookResponseParams `json:"Response"`
}

func (r *DescribeNotebookResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeNotebookResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeNotebooksRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>偏移量，默认为0</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>每页返回的实例数，默认为 10，最小值 0，最大值 100</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>输出列表的排列顺序。取值范围：ASC：升序排列 DESC：降序排列。默认为DESC</p>
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// <p>根据哪个字段排序，如：CreateTime、UpdateTime，默认为UpdateTime</p>
	OrderField *string `json:"OrderField,omitnil,omitempty" name:"OrderField"`

	// <p>过滤器，eg：[{ &quot;Name&quot;: &quot;Id&quot;, &quot;Values&quot;: [&quot;nb-123456789&quot;] }]</p><p>取值范围<br>Name（名称）：notebook1<br>Id（notebook ID）：nb-123456789<br>Status（状态）：Starting / Running / Stopped / Stopping / Failed / SubmitFailed<br>Creator（创建者 uin）：100014761913<br>ChargeType（计费类型）：PREPAID（预付费）/ POSTPAID_BY_HOUR（后付费）<br>ChargeStatus（计费状态）：NOT_BILLING（未开始计费）/ BILLING（计费中）/ BILLING_STORAGE（存储计费中）/ARREARS_STOP（欠费停止）<br>DefaultCodeRepoId（默认代码仓库ID）：cr-123456789<br>AdditionalCodeRepoId（关联代码仓库ID）：cr-123456789<br>LifecycleScriptId（生命周期ID）：ls-12312312311312</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>标签过滤器，eg：[{ &quot;TagKey&quot;: &quot;TagKeyA&quot;, &quot;TagValue&quot;: [&quot;TagValueA&quot;] }]</p>
	TagFilters []*TagFilter `json:"TagFilters,omitnil,omitempty" name:"TagFilters"`
}

type DescribeNotebooksRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>偏移量，默认为0</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>每页返回的实例数，默认为 10，最小值 0，最大值 100</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>输出列表的排列顺序。取值范围：ASC：升序排列 DESC：降序排列。默认为DESC</p>
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// <p>根据哪个字段排序，如：CreateTime、UpdateTime，默认为UpdateTime</p>
	OrderField *string `json:"OrderField,omitnil,omitempty" name:"OrderField"`

	// <p>过滤器，eg：[{ &quot;Name&quot;: &quot;Id&quot;, &quot;Values&quot;: [&quot;nb-123456789&quot;] }]</p><p>取值范围<br>Name（名称）：notebook1<br>Id（notebook ID）：nb-123456789<br>Status（状态）：Starting / Running / Stopped / Stopping / Failed / SubmitFailed<br>Creator（创建者 uin）：100014761913<br>ChargeType（计费类型）：PREPAID（预付费）/ POSTPAID_BY_HOUR（后付费）<br>ChargeStatus（计费状态）：NOT_BILLING（未开始计费）/ BILLING（计费中）/ BILLING_STORAGE（存储计费中）/ARREARS_STOP（欠费停止）<br>DefaultCodeRepoId（默认代码仓库ID）：cr-123456789<br>AdditionalCodeRepoId（关联代码仓库ID）：cr-123456789<br>LifecycleScriptId（生命周期ID）：ls-12312312311312</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>标签过滤器，eg：[{ &quot;TagKey&quot;: &quot;TagKeyA&quot;, &quot;TagValue&quot;: [&quot;TagValueA&quot;] }]</p>
	TagFilters []*TagFilter `json:"TagFilters,omitnil,omitempty" name:"TagFilters"`
}

func (r *DescribeNotebooksRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeNotebooksRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Order")
	delete(f, "OrderField")
	delete(f, "Filters")
	delete(f, "TagFilters")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeNotebooksRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeNotebooksResponseParams struct {
	// <p>notebook详情</p>
	NotebookSet []*NotebookSetItem `json:"NotebookSet,omitnil,omitempty" name:"NotebookSet"`

	// <p>总条数</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeNotebooksResponse struct {
	*tchttp.BaseResponse
	Response *DescribeNotebooksResponseParams `json:"Response"`
}

func (r *DescribeNotebooksResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeNotebooksResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeObjectiveEvaluationDraftRequestParams struct {
	// 任务ID
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

type DescribeObjectiveEvaluationDraftRequest struct {
	*tchttp.BaseRequest
	
	// 任务ID
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

func (r *DescribeObjectiveEvaluationDraftRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeObjectiveEvaluationDraftRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TaskId")
	delete(f, "TiProjectId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeObjectiveEvaluationDraftRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeObjectiveEvaluationDraftResponseParams struct {
	// 评测名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 草稿内容
	Content *string `json:"Content,omitnil,omitempty" name:"Content"`

	// 该任务的Tag
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeObjectiveEvaluationDraftResponse struct {
	*tchttp.BaseResponse
	Response *DescribeObjectiveEvaluationDraftResponseParams `json:"Response"`
}

func (r *DescribeObjectiveEvaluationDraftResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeObjectiveEvaluationDraftResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeObjectiveEvaluationMetricsRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 任务ID
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`
}

type DescribeObjectiveEvaluationMetricsRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 任务ID
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`
}

func (r *DescribeObjectiveEvaluationMetricsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeObjectiveEvaluationMetricsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "TaskId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeObjectiveEvaluationMetricsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeObjectiveEvaluationMetricsResponseParams struct {
	// 所有模型在所有数据集下的所有指标及权重
	ModelMetrics []*ModelMetrics `json:"ModelMetrics,omitnil,omitempty" name:"ModelMetrics"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeObjectiveEvaluationMetricsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeObjectiveEvaluationMetricsResponseParams `json:"Response"`
}

func (r *DescribeObjectiveEvaluationMetricsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeObjectiveEvaluationMetricsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeObjectiveEvaluationOutputsRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 任务id
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`
}

type DescribeObjectiveEvaluationOutputsRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 任务id
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`
}

func (r *DescribeObjectiveEvaluationOutputsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeObjectiveEvaluationOutputsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "TaskId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeObjectiveEvaluationOutputsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeObjectiveEvaluationOutputsResponseParams struct {
	// 下载链接
	EvaluationCosUrl *string `json:"EvaluationCosUrl,omitnil,omitempty" name:"EvaluationCosUrl"`

	// 评测名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeObjectiveEvaluationOutputsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeObjectiveEvaluationOutputsResponseParams `json:"Response"`
}

func (r *DescribeObjectiveEvaluationOutputsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeObjectiveEvaluationOutputsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeObjectiveEvaluationProgressRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 任务id
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`
}

type DescribeObjectiveEvaluationProgressRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 任务id
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`
}

func (r *DescribeObjectiveEvaluationProgressRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeObjectiveEvaluationProgressRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "TaskId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeObjectiveEvaluationProgressRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeObjectiveEvaluationProgressResponseParams struct {
	// 评测进度
	Progress *float64 `json:"Progress,omitnil,omitempty" name:"Progress"`

	//  评测进度详情
	// 注意：此字段可能返回 null，表示取不到有效值。
	Events []*ObjevalEvent `json:"Events,omitnil,omitempty" name:"Events"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeObjectiveEvaluationProgressResponse struct {
	*tchttp.BaseResponse
	Response *DescribeObjectiveEvaluationProgressResponseParams `json:"Response"`
}

func (r *DescribeObjectiveEvaluationProgressResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeObjectiveEvaluationProgressResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeObjectiveEvaluationRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>任务id</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`
}

type DescribeObjectiveEvaluationRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>任务id</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`
}

func (r *DescribeObjectiveEvaluationRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeObjectiveEvaluationRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "TaskId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeObjectiveEvaluationRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeObjectiveEvaluationResponseParams struct {
	// <p>模型</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Models []*EvalModel `json:"Models,omitnil,omitempty" name:"Models"`

	// <p>评测集</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Datasets []*SimpleCFSConfig `json:"Datasets,omitnil,omitempty" name:"Datasets"`

	// <p>评测名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>状态</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>日志查询参数</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	LogParams []*LogParam `json:"LogParams,omitnil,omitempty" name:"LogParams"`

	// <p>标签</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>计费</p>
	ChargeType *string `json:"ChargeType,omitnil,omitempty" name:"ChargeType"`

	// <p>资源</p>
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// <p>预付费资源</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Resources *ResourceInfo `json:"Resources,omitnil,omitempty" name:"Resources"`

	// <p>资源类型</p>
	InstanceType *string `json:"InstanceType,omitnil,omitempty" name:"InstanceType"`

	// <p>资源组名称</p>
	ResourceGroupName *string `json:"ResourceGroupName,omitnil,omitempty" name:"ResourceGroupName"`

	// <p>部署类型</p>
	DeployType *string `json:"DeployType,omitnil,omitempty" name:"DeployType"`

	// <p>单副本下的实例数，仅在部署类型为DIST时生效，默认1</p>
	InstancePerReplicas *int64 `json:"InstancePerReplicas,omitnil,omitempty" name:"InstancePerReplicas"`

	// <p>Uin</p>
	Uin *string `json:"Uin,omitnil,omitempty" name:"Uin"`

	// <p>SubUin</p>
	SubUin *string `json:"SubUin,omitnil,omitempty" name:"SubUin"`

	// <p>SubUinName</p>
	SubUinName *string `json:"SubUinName,omitnil,omitempty" name:"SubUinName"`

	// <p>Region</p>
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// <p>纳管类型信息</p>
	ResourceGroupSWType *string `json:"ResourceGroupSWType,omitnil,omitempty" name:"ResourceGroupSWType"`

	// <p>创建时间，RFC3339</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>后付费资源信息</p>
	InstanceTypeAlias *string `json:"InstanceTypeAlias,omitnil,omitempty" name:"InstanceTypeAlias"`

	// <p>TRAIN</p>
	CreateSource *string `json:"CreateSource,omitnil,omitempty" name:"CreateSource"`

	// <p>评测任务创建时的版本，决定评测任务可展示的内容</p>
	Functionality *string `json:"Functionality,omitnil,omitempty" name:"Functionality"`

	// <p>模型-评测集详细状态，同ObjevalEvent</p>
	DetailedStatuses []*EvaluationModelDetailedStatus `json:"DetailedStatuses,omitnil,omitempty" name:"DetailedStatuses"`

	// <p>评测模式</p>
	Mode *string `json:"Mode,omitnil,omitempty" name:"Mode"`

	// <p>评测脚本资源</p>
	JobResource *EvaluationResource `json:"JobResource,omitnil,omitempty" name:"JobResource"`

	// <p>评测模板</p>
	EvaluationTemplate *EvaluationTemplate `json:"EvaluationTemplate,omitnil,omitempty" name:"EvaluationTemplate"`

	// 逻辑任务 ID；CAM / 标签资源 ID，规则与 TaskId 一致
	MainTaskId *string `json:"MainTaskId,omitnil,omitempty" name:"MainTaskId"`

	// 当前 execution 序号
	ExecutionSeq *int64 `json:"ExecutionSeq,omitnil,omitempty" name:"ExecutionSeq"`

	// 当前 execution 进入终态的时间，RFC3339
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 当前 execution 是否为最新
	IsLatest *bool `json:"IsLatest,omitnil,omitempty" name:"IsLatest"`

	// 同逻辑任务下全部 execution，按 ExecutionSeq 降序（最新在前），供详情页切换
	// 注意：此字段可能返回 null，表示取不到有效值。
	ExecutionRecords []*ExecutionRecord `json:"ExecutionRecords,omitnil,omitempty" name:"ExecutionRecords"`

	// <p>资源供应属性；SupplyType: TIDE 潮汐 / SPOT 竞价 / 空</p>
	ResourceSupplyAttribute *ResourceSupplyAttribute `json:"ResourceSupplyAttribute,omitnil,omitempty" name:"ResourceSupplyAttribute"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeObjectiveEvaluationResponse struct {
	*tchttp.BaseResponse
	Response *DescribeObjectiveEvaluationResponseParams `json:"Response"`
}

func (r *DescribeObjectiveEvaluationResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeObjectiveEvaluationResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeObjectiveEvaluationReuseCandidatesRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// TaskId 永远表示精确 execution id；复用候选查询不使用 TaskId/MainTaskId 作为筛选条件 Filter.Name: Status DatasetName ModelName Mode 复用候选按 execution × model × dataset 维度匹配，且按逻辑任务聚合统计 TotalTaskCount
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 标签过滤条件
	TagFilters []*TagFilter `json:"TagFilters,omitnil,omitempty" name:"TagFilters"`

	// 分页偏移量
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页大小
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeObjectiveEvaluationReuseCandidatesRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// TaskId 永远表示精确 execution id；复用候选查询不使用 TaskId/MainTaskId 作为筛选条件 Filter.Name: Status DatasetName ModelName Mode 复用候选按 execution × model × dataset 维度匹配，且按逻辑任务聚合统计 TotalTaskCount
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 标签过滤条件
	TagFilters []*TagFilter `json:"TagFilters,omitnil,omitempty" name:"TagFilters"`

	// 分页偏移量
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页大小
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeObjectiveEvaluationReuseCandidatesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeObjectiveEvaluationReuseCandidatesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "Filters")
	delete(f, "TagFilters")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeObjectiveEvaluationReuseCandidatesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeObjectiveEvaluationReuseCandidatesResponseParams struct {
	// 命中的逻辑任务总数（MainTaskId 去重后）
	TotalTaskCount *int64 `json:"TotalTaskCount,omitnil,omitempty" name:"TotalTaskCount"`

	// 按数据集聚合的逻辑任务数量
	// 注意：此字段可能返回 null，表示取不到有效值。
	CountsByDataset []*EvaluationCountByDataset `json:"CountsByDataset,omitnil,omitempty" name:"CountsByDataset"`

	// 当前页的 execution 候选，供用户选择具体 execution 复用
	// 注意：此字段可能返回 null，表示取不到有效值。
	Candidates []*ObjectiveEvaluationReuseCandidate `json:"Candidates,omitnil,omitempty" name:"Candidates"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeObjectiveEvaluationReuseCandidatesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeObjectiveEvaluationReuseCandidatesResponseParams `json:"Response"`
}

func (r *DescribeObjectiveEvaluationReuseCandidatesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeObjectiveEvaluationReuseCandidatesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeObjectiveEvaluationsRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 过滤
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// Offset
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// Limit
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 标签过滤
	TagFilters []*TagFilter `json:"TagFilters,omitnil,omitempty" name:"TagFilters"`

	// 列表返回粒度 todo(wenxinglai): 后端目前仅校验 DetailLevel；RECORD_BRIEF / RECORD_DETAIL 的差异化返回暂未实现 空字符串或 `NONE`：仅返回每个逻辑任务的 latest execution（默认） `RECORD_BRIEF`：同时返回 ExecutionRecords `RECORD_DETAIL`：同时返回评测详情（TODO：暂未实现，预留枚举值）
	DetailLevel *string `json:"DetailLevel,omitnil,omitempty" name:"DetailLevel"`
}

type DescribeObjectiveEvaluationsRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 过滤
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// Offset
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// Limit
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 标签过滤
	TagFilters []*TagFilter `json:"TagFilters,omitnil,omitempty" name:"TagFilters"`

	// 列表返回粒度 todo(wenxinglai): 后端目前仅校验 DetailLevel；RECORD_BRIEF / RECORD_DETAIL 的差异化返回暂未实现 空字符串或 `NONE`：仅返回每个逻辑任务的 latest execution（默认） `RECORD_BRIEF`：同时返回 ExecutionRecords `RECORD_DETAIL`：同时返回评测详情（TODO：暂未实现，预留枚举值）
	DetailLevel *string `json:"DetailLevel,omitnil,omitempty" name:"DetailLevel"`
}

func (r *DescribeObjectiveEvaluationsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeObjectiveEvaluationsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "TagFilters")
	delete(f, "DetailLevel")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeObjectiveEvaluationsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeObjectiveEvaluationsResponseParams struct {
	// 总数
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 评测列表
	Evaluations []*ObjectiveEvaluation `json:"Evaluations,omitnil,omitempty" name:"Evaluations"`

	// 权限范围内的顶部逻辑任务统计，不受当前列表筛选和分页影响
	Statistics *EvaluationTaskStatistics `json:"Statistics,omitnil,omitempty" name:"Statistics"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeObjectiveEvaluationsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeObjectiveEvaluationsResponseParams `json:"Response"`
}

func (r *DescribeObjectiveEvaluationsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeObjectiveEvaluationsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribePerformanceEvaluationListRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>过滤条件</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>分页</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>查询任务数量</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>标签过滤条件</p>
	TagFilters []*TagFilter `json:"TagFilters,omitnil,omitempty" name:"TagFilters"`
}

type DescribePerformanceEvaluationListRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>过滤条件</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>分页</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>查询任务数量</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>标签过滤条件</p>
	TagFilters []*TagFilter `json:"TagFilters,omitnil,omitempty" name:"TagFilters"`
}

func (r *DescribePerformanceEvaluationListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribePerformanceEvaluationListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "TagFilters")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribePerformanceEvaluationListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribePerformanceEvaluationListResponseParams struct {
	// <p>任务总数</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>任务详情</p>
	PerformanceEvaluationList []*PerformanceEvaluation `json:"PerformanceEvaluationList,omitnil,omitempty" name:"PerformanceEvaluationList"`

	// <p>逻辑数据任务</p>
	Statistics *EvaluationTaskStatistics `json:"Statistics,omitnil,omitempty" name:"Statistics"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribePerformanceEvaluationListResponse struct {
	*tchttp.BaseResponse
	Response *DescribePerformanceEvaluationListResponseParams `json:"Response"`
}

func (r *DescribePerformanceEvaluationListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribePerformanceEvaluationListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribePerformanceEvaluationMetricsRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>任务ID</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 为 true 时跳过时序数据，响应不返回 TimeSeriesMetrics
	SkipTimeSeriesMetrics *bool `json:"SkipTimeSeriesMetrics,omitnil,omitempty" name:"SkipTimeSeriesMetrics"`

	// 为 true 时结合各配置的 ObservedMetrics 过滤，只返回被观察的指标； 某配置 ObservedMetrics 为空时该配置不过滤（返回全量）
	FilterObservedMetrics *bool `json:"FilterObservedMetrics,omitnil,omitempty" name:"FilterObservedMetrics"`
}

type DescribePerformanceEvaluationMetricsRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>任务ID</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 为 true 时跳过时序数据，响应不返回 TimeSeriesMetrics
	SkipTimeSeriesMetrics *bool `json:"SkipTimeSeriesMetrics,omitnil,omitempty" name:"SkipTimeSeriesMetrics"`

	// 为 true 时结合各配置的 ObservedMetrics 过滤，只返回被观察的指标； 某配置 ObservedMetrics 为空时该配置不过滤（返回全量）
	FilterObservedMetrics *bool `json:"FilterObservedMetrics,omitnil,omitempty" name:"FilterObservedMetrics"`
}

func (r *DescribePerformanceEvaluationMetricsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribePerformanceEvaluationMetricsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "TaskId")
	delete(f, "SkipTimeSeriesMetrics")
	delete(f, "FilterObservedMetrics")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribePerformanceEvaluationMetricsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribePerformanceEvaluationMetricsResponseParams struct {
	// <p>模型压测结果</p>
	ModelMetrics []*PerformanceModelMetrics `json:"ModelMetrics,omitnil,omitempty" name:"ModelMetrics"`

	// <p>模型压测结论</p>
	ModelMetricConclusionConfigList []*ModelMetricConclusionConfig `json:"ModelMetricConclusionConfigList,omitnil,omitempty" name:"ModelMetricConclusionConfigList"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribePerformanceEvaluationMetricsResponse struct {
	*tchttp.BaseResponse
	Response *DescribePerformanceEvaluationMetricsResponseParams `json:"Response"`
}

func (r *DescribePerformanceEvaluationMetricsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribePerformanceEvaluationMetricsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribePerformanceEvaluationOutputsRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>任务id</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`
}

type DescribePerformanceEvaluationOutputsRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>任务id</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`
}

func (r *DescribePerformanceEvaluationOutputsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribePerformanceEvaluationOutputsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "TaskId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribePerformanceEvaluationOutputsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribePerformanceEvaluationOutputsResponseParams struct {
	// <p>下载链接</p>
	EvaluationCosUrl *string `json:"EvaluationCosUrl,omitnil,omitempty" name:"EvaluationCosUrl"`

	// <p>评测名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribePerformanceEvaluationOutputsResponse struct {
	*tchttp.BaseResponse
	Response *DescribePerformanceEvaluationOutputsResponseParams `json:"Response"`
}

func (r *DescribePerformanceEvaluationOutputsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribePerformanceEvaluationOutputsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribePerformanceEvaluationRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 执行记录 ID（execution id），指定要查看的 execution
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`
}

type DescribePerformanceEvaluationRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 执行记录 ID（execution id），指定要查看的 execution
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`
}

func (r *DescribePerformanceEvaluationRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribePerformanceEvaluationRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "TaskId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribePerformanceEvaluationRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribePerformanceEvaluationResponseParams struct {
	// 性能评测详情
	PerformanceEvaluation *PerformanceEvaluation `json:"PerformanceEvaluation,omitnil,omitempty" name:"PerformanceEvaluation"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribePerformanceEvaluationResponse struct {
	*tchttp.BaseResponse
	Response *DescribePerformanceEvaluationResponseParams `json:"Response"`
}

func (r *DescribePerformanceEvaluationResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribePerformanceEvaluationResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribePerformanceEvaluationReuseCandidatesRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// Filter.Name: - Status - ConfigName 压测配置名称（PerformanceEvaluationConfig.Name） - ModelName 复用候选按 execution × model × config 维度匹配，且按逻辑任务聚合统计 TotalTaskCount
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 标签过滤条件
	TagFilters []*TagFilter `json:"TagFilters,omitnil,omitempty" name:"TagFilters"`

	// 分页偏移量
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页大小
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribePerformanceEvaluationReuseCandidatesRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// Filter.Name: - Status - ConfigName 压测配置名称（PerformanceEvaluationConfig.Name） - ModelName 复用候选按 execution × model × config 维度匹配，且按逻辑任务聚合统计 TotalTaskCount
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 标签过滤条件
	TagFilters []*TagFilter `json:"TagFilters,omitnil,omitempty" name:"TagFilters"`

	// 分页偏移量
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页大小
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribePerformanceEvaluationReuseCandidatesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribePerformanceEvaluationReuseCandidatesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "Filters")
	delete(f, "TagFilters")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribePerformanceEvaluationReuseCandidatesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribePerformanceEvaluationReuseCandidatesResponseParams struct {
	// 命中的逻辑任务总数（MainTaskId 去重后）
	TotalTaskCount *int64 `json:"TotalTaskCount,omitnil,omitempty" name:"TotalTaskCount"`

	// 按压测配置名称聚合的逻辑任务数量（字段名沿用通用结构）
	// 注意：此字段可能返回 null，表示取不到有效值。
	CountsByDataset []*EvaluationCountByDataset `json:"CountsByDataset,omitnil,omitempty" name:"CountsByDataset"`

	// 当前页的 execution 候选，供用户选择具体 execution 复用
	// 注意：此字段可能返回 null，表示取不到有效值。
	Candidates []*PerformanceEvaluationReuseCandidate `json:"Candidates,omitnil,omitempty" name:"Candidates"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribePerformanceEvaluationReuseCandidatesResponse struct {
	*tchttp.BaseResponse
	Response *DescribePerformanceEvaluationReuseCandidatesResponseParams `json:"Response"`
}

func (r *DescribePerformanceEvaluationReuseCandidatesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribePerformanceEvaluationReuseCandidatesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribePlatformImagesRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 过滤器,  Name支持ImageId/ImageName/SupportDataPipeline/AllowSaveAllContent/ImageRange，其中ImageRange支持枚举值Train,Inference,Notebook
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 偏移信息
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 返回数量, 默认100
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribePlatformImagesRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 过滤器,  Name支持ImageId/ImageName/SupportDataPipeline/AllowSaveAllContent/ImageRange，其中ImageRange支持枚举值Train,Inference,Notebook
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 偏移信息
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 返回数量, 默认100
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribePlatformImagesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribePlatformImagesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribePlatformImagesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribePlatformImagesResponseParams struct {
	// 数量
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 镜像列表
	PlatformImageInfos []*PlatformImageInfo `json:"PlatformImageInfos,omitnil,omitempty" name:"PlatformImageInfos"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribePlatformImagesResponse struct {
	*tchttp.BaseResponse
	Response *DescribePlatformImagesResponseParams `json:"Response"`
}

func (r *DescribePlatformImagesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribePlatformImagesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribePresetImageListRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>业务过滤表达式</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>分页排序</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>单页大小</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>排序字段</p>
	OrderField []*string `json:"OrderField,omitnil,omitempty" name:"OrderField"`

	// <p>对应字段的排序方式</p>
	Order []*string `json:"Order,omitnil,omitempty" name:"Order"`
}

type DescribePresetImageListRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>业务过滤表达式</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>分页排序</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>单页大小</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>排序字段</p>
	OrderField []*string `json:"OrderField,omitnil,omitempty" name:"OrderField"`

	// <p>对应字段的排序方式</p>
	Order []*string `json:"Order,omitnil,omitempty" name:"Order"`
}

func (r *DescribePresetImageListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribePresetImageListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "OrderField")
	delete(f, "Order")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribePresetImageListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribePresetImageListResponseParams struct {
	// <p>记录总数</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>镜像列表</p>
	PresetImageList []*PresetImageInfo `json:"PresetImageList,omitnil,omitempty" name:"PresetImageList"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribePresetImageListResponse struct {
	*tchttp.BaseResponse
	Response *DescribePresetImageListResponseParams `json:"Response"`
}

func (r *DescribePresetImageListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribePresetImageListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribePublicAlgoVersionListRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 过滤器
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 偏移量
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 返回记录条数，默认10
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 是否需要聚合
	NeedsAggregate *bool `json:"NeedsAggregate,omitnil,omitempty" name:"NeedsAggregate"`
}

type DescribePublicAlgoVersionListRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 过滤器
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 偏移量
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 返回记录条数，默认10
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 是否需要聚合
	NeedsAggregate *bool `json:"NeedsAggregate,omitnil,omitempty" name:"NeedsAggregate"`
}

func (r *DescribePublicAlgoVersionListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribePublicAlgoVersionListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "NeedsAggregate")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribePublicAlgoVersionListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribePublicAlgoVersionListResponseParams struct {
	// 算法版本数量
	// 注意：此字段可能返回 null，表示取不到有效值。
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 公共算法版本列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	PublicAlgoVersions []*PublicAlgoVersion `json:"PublicAlgoVersions,omitnil,omitempty" name:"PublicAlgoVersions"`

	// 聚合后的公共算法版本列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	AggregatePublicAlgoVersions []*AggregatePublicAlgoVersion `json:"AggregatePublicAlgoVersions,omitnil,omitempty" name:"AggregatePublicAlgoVersions"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribePublicAlgoVersionListResponse struct {
	*tchttp.BaseResponse
	Response *DescribePublicAlgoVersionListResponseParams `json:"Response"`
}

func (r *DescribePublicAlgoVersionListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribePublicAlgoVersionListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRoleRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>角色ID</p>
	RoleId *string `json:"RoleId,omitnil,omitempty" name:"RoleId"`

	// <p>资源类型</p>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>偏移值</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>分页数量</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>过滤条件</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

type DescribeRoleRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>角色ID</p>
	RoleId *string `json:"RoleId,omitnil,omitempty" name:"RoleId"`

	// <p>资源类型</p>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>偏移值</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>分页数量</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>过滤条件</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

func (r *DescribeRoleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRoleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "RoleId")
	delete(f, "ResourceType")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Filters")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeRoleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRoleResponseParams struct {
	// <p>角色ID</p>
	RoleId *string `json:"RoleId,omitnil,omitempty" name:"RoleId"`

	// <p>角色名称</p>
	RoleName *string `json:"RoleName,omitnil,omitempty" name:"RoleName"`

	// <p>角色类型</p>
	RoleType *string `json:"RoleType,omitnil,omitempty" name:"RoleType"`

	// <p>描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>创建时间</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>权限规则列表</p>
	AccessRules []*AccessRule `json:"AccessRules,omitnil,omitempty" name:"AccessRules"`

	// <p>资源级权限列表</p>
	ResourcePermissions []*ResourcePermission `json:"ResourcePermissions,omitnil,omitempty" name:"ResourcePermissions"`

	// <p>总数</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeRoleResponse struct {
	*tchttp.BaseResponse
	Response *DescribeRoleResponseParams `json:"Response"`
}

func (r *DescribeRoleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRoleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRoleUsersRequestParams struct {
	// <p>角色ID</p>
	RoleId *string `json:"RoleId,omitnil,omitempty" name:"RoleId"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

type DescribeRoleUsersRequest struct {
	*tchttp.BaseRequest
	
	// <p>角色ID</p>
	RoleId *string `json:"RoleId,omitnil,omitempty" name:"RoleId"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

func (r *DescribeRoleUsersRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRoleUsersRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "RoleId")
	delete(f, "TiProjectId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeRoleUsersRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRoleUsersResponseParams struct {
	// <p>符合过滤条件的用户总数</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>用户列表</p>
	Users []*UserRoleInfo `json:"Users,omitnil,omitempty" name:"Users"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeRoleUsersResponse struct {
	*tchttp.BaseResponse
	Response *DescribeRoleUsersResponseParams `json:"Response"`
}

func (r *DescribeRoleUsersResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRoleUsersResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRolesRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>过滤条件</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>偏移值</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>分页数量</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>排序方式</p>
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// <p>排序字段</p>
	OrderField *string `json:"OrderField,omitnil,omitempty" name:"OrderField"`

	// <p>是否返回绑定的用户数</p>
	WithUserCount *bool `json:"WithUserCount,omitnil,omitempty" name:"WithUserCount"`
}

type DescribeRolesRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>过滤条件</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>偏移值</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>分页数量</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>排序方式</p>
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// <p>排序字段</p>
	OrderField *string `json:"OrderField,omitnil,omitempty" name:"OrderField"`

	// <p>是否返回绑定的用户数</p>
	WithUserCount *bool `json:"WithUserCount,omitnil,omitempty" name:"WithUserCount"`
}

func (r *DescribeRolesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRolesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Order")
	delete(f, "OrderField")
	delete(f, "WithUserCount")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeRolesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRolesResponseParams struct {
	// <p>总数</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>角色列表</p>
	Roles []*RoleInfo `json:"Roles,omitnil,omitempty" name:"Roles"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeRolesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeRolesResponseParams `json:"Response"`
}

func (r *DescribeRolesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRolesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeScoringDetailRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 任务id
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 过滤
	Filters []*EvalFilter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 不包含筛选条件的绝对序号——这是总体的第几条: 从1开始
	Index *uint64 `json:"Index,omitnil,omitempty" name:"Index"`

	// 基于Index和Filters的上一条、下一条
	Direction *string `json:"Direction,omitnil,omitempty" name:"Direction"`
}

type DescribeScoringDetailRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 任务id
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 过滤
	Filters []*EvalFilter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 不包含筛选条件的绝对序号——这是总体的第几条: 从1开始
	Index *uint64 `json:"Index,omitnil,omitempty" name:"Index"`

	// 基于Index和Filters的上一条、下一条
	Direction *string `json:"Direction,omitnil,omitempty" name:"Direction"`
}

func (r *DescribeScoringDetailRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeScoringDetailRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "TaskId")
	delete(f, "Filters")
	delete(f, "Index")
	delete(f, "Direction")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeScoringDetailRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeScoringDetailResponseParams struct {
	// TaskId
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 用户请求时的过滤器
	// 注意：此字段可能返回 null，表示取不到有效值。
	Filters []*EvalFilter `json:"Filters,omitnil,omitempty" name:"Filters"`

	//  此刻各数据集的打分情况
	// 注意：此字段可能返回 null，表示取不到有效值。
	DatasetProgress []*DatasetProgress `json:"DatasetProgress,omitnil,omitempty" name:"DatasetProgress"`

	// 返回的是第几条
	Index *uint64 `json:"Index,omitnil,omitempty" name:"Index"`

	// prompt、response和打分
	// 注意：此字段可能返回 null，表示取不到有效值。
	ScoreInfo *ScoreInfo `json:"ScoreInfo,omitnil,omitempty" name:"ScoreInfo"`

	// Tip 提示
	Tip *string `json:"Tip,omitnil,omitempty" name:"Tip"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeScoringDetailResponse struct {
	*tchttp.BaseResponse
	Response *DescribeScoringDetailResponseParams `json:"Response"`
}

func (r *DescribeScoringDetailResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeScoringDetailResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSubAccountLinuxUserInfosRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 分页偏移量（0 表示全量）
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 每页数量（0 表示全量）
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 过滤条件
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

type DescribeSubAccountLinuxUserInfosRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 分页偏移量（0 表示全量）
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 每页数量（0 表示全量）
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 过滤条件
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

func (r *DescribeSubAccountLinuxUserInfosRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSubAccountLinuxUserInfosRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Filters")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeSubAccountLinuxUserInfosRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSubAccountLinuxUserInfosResponseParams struct {
	// 子账号信息列表
	SubAccountList []*SubAccountInfo `json:"SubAccountList,omitnil,omitempty" name:"SubAccountList"`

	// 总数（配合分页使用）
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeSubAccountLinuxUserInfosResponse struct {
	*tchttp.BaseResponse
	Response *DescribeSubAccountLinuxUserInfosResponseParams `json:"Response"`
}

func (r *DescribeSubAccountLinuxUserInfosResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSubAccountLinuxUserInfosResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSubjectiveEvaluationOutputsRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 任务id
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`
}

type DescribeSubjectiveEvaluationOutputsRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 任务id
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`
}

func (r *DescribeSubjectiveEvaluationOutputsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSubjectiveEvaluationOutputsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "TaskId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeSubjectiveEvaluationOutputsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSubjectiveEvaluationOutputsResponseParams struct {
	// 下载链接
	EvaluationCosUrl *string `json:"EvaluationCosUrl,omitnil,omitempty" name:"EvaluationCosUrl"`

	// 评测名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeSubjectiveEvaluationOutputsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeSubjectiveEvaluationOutputsResponseParams `json:"Response"`
}

func (r *DescribeSubjectiveEvaluationOutputsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSubjectiveEvaluationOutputsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSubjectiveEvaluationProgressRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 任务id
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`
}

type DescribeSubjectiveEvaluationProgressRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 任务id
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`
}

func (r *DescribeSubjectiveEvaluationProgressRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSubjectiveEvaluationProgressRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "TaskId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeSubjectiveEvaluationProgressRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSubjectiveEvaluationProgressResponseParams struct {
	// 评测进度
	Progress *float64 `json:"Progress,omitnil,omitempty" name:"Progress"`

	// 评测详细进度
	Events []*SubjectiveEvaluationEvent `json:"Events,omitnil,omitempty" name:"Events"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeSubjectiveEvaluationProgressResponse struct {
	*tchttp.BaseResponse
	Response *DescribeSubjectiveEvaluationProgressResponseParams `json:"Response"`
}

func (r *DescribeSubjectiveEvaluationProgressResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSubjectiveEvaluationProgressResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSubjectiveEvaluationRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 任务id
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`
}

type DescribeSubjectiveEvaluationRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 任务id
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`
}

func (r *DescribeSubjectiveEvaluationRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSubjectiveEvaluationRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "TaskId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeSubjectiveEvaluationRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSubjectiveEvaluationResponseParams struct {
	// 模型与标注、得分
	// 注意：此字段可能返回 null，表示取不到有效值。
	ModelProgress []*ModelProgress `json:"ModelProgress,omitnil,omitempty" name:"ModelProgress"`

	// 评测集及其对应推理结果信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	DatasetAndResults []*DatasetWithResults `json:"DatasetAndResults,omitnil,omitempty" name:"DatasetAndResults"`

	// 评测名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 评测状态
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// 日志查询参数
	// 注意：此字段可能返回 null，表示取不到有效值。
	LogParams []*LogParam `json:"LogParams,omitnil,omitempty" name:"LogParams"`

	// 标签
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// 描述
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 计费
	ChargeType *string `json:"ChargeType,omitnil,omitempty" name:"ChargeType"`

	// 资源
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// 预付费资源
	// 注意：此字段可能返回 null，表示取不到有效值。
	Resources *ResourceInfo `json:"Resources,omitnil,omitempty" name:"Resources"`

	// 资源类型
	InstanceType *string `json:"InstanceType,omitnil,omitempty" name:"InstanceType"`

	// 资源组名称
	ResourceGroupName *string `json:"ResourceGroupName,omitnil,omitempty" name:"ResourceGroupName"`

	// 部署类型
	DeployType *string `json:"DeployType,omitnil,omitempty" name:"DeployType"`

	// 单副本下的实例数，仅在部署类型为DIST时生效，默认1
	InstancePerReplicas *int64 `json:"InstancePerReplicas,omitnil,omitempty" name:"InstancePerReplicas"`

	// Uin
	Uin *string `json:"Uin,omitnil,omitempty" name:"Uin"`

	// SubUin
	SubUin *string `json:"SubUin,omitnil,omitempty" name:"SubUin"`

	// SubUinName
	SubUinName *string `json:"SubUinName,omitnil,omitempty" name:"SubUinName"`

	// Region
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// 模型
	// 注意：此字段可能返回 null，表示取不到有效值。
	Models []*EvalModel `json:"Models,omitnil,omitempty" name:"Models"`

	// 评测集
	// 注意：此字段可能返回 null，表示取不到有效值。
	Datasets []*SimpleCFSConfig `json:"Datasets,omitnil,omitempty" name:"Datasets"`

	// 纳管类型信息
	ResourceGroupSWType *string `json:"ResourceGroupSWType,omitnil,omitempty" name:"ResourceGroupSWType"`

	// 创建时间，RFC3339
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 后付费资源信息
	InstanceTypeAlias *string `json:"InstanceTypeAlias,omitnil,omitempty" name:"InstanceTypeAlias"`

	// 评测输出配置
	Output *EvaluationOutput `json:"Output,omitnil,omitempty" name:"Output"`

	// 逻辑任务 ID；CAM / 标签资源 ID，规则与 TaskId 一致
	MainTaskId *string `json:"MainTaskId,omitnil,omitempty" name:"MainTaskId"`

	// 当前 execution 序号
	ExecutionSeq *int64 `json:"ExecutionSeq,omitnil,omitempty" name:"ExecutionSeq"`

	// 当前 execution 进入终态的时间，RFC3339
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 当前 execution 是否为最新
	IsLatest *bool `json:"IsLatest,omitnil,omitempty" name:"IsLatest"`

	// 同逻辑任务下全部 execution，按 ExecutionSeq 降序（最新在前），供详情页切换
	// 注意：此字段可能返回 null，表示取不到有效值。
	ExecutionRecords []*ExecutionRecord `json:"ExecutionRecords,omitnil,omitempty" name:"ExecutionRecords"`

	// <p>资源供应属性；SupplyType: TIDE 潮汐 / SPOT 竞价 / 空</p>
	ResourceSupplyAttribute *ResourceSupplyAttribute `json:"ResourceSupplyAttribute,omitnil,omitempty" name:"ResourceSupplyAttribute"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeSubjectiveEvaluationResponse struct {
	*tchttp.BaseResponse
	Response *DescribeSubjectiveEvaluationResponseParams `json:"Response"`
}

func (r *DescribeSubjectiveEvaluationResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSubjectiveEvaluationResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSubjectiveEvaluationsRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 过滤
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// Offset
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// Limit
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 标签过滤
	TagFilters []*TagFilter `json:"TagFilters,omitnil,omitempty" name:"TagFilters"`

	// 列表返回粒度 todo(wenxinglai): 后端目前仅校验 DetailLevel；RECORD_BRIEF / RECORD_DETAIL 的差异化返回暂未实现 空字符串或 `NONE`：仅返回每个逻辑任务的 latest execution（默认） `RECORD_BRIEF`：同时返回 ExecutionRecords `RECORD_DETAIL`：同时返回评测详情（TODO：暂未实现，预留枚举值）
	DetailLevel *string `json:"DetailLevel,omitnil,omitempty" name:"DetailLevel"`
}

type DescribeSubjectiveEvaluationsRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 过滤
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// Offset
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// Limit
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 标签过滤
	TagFilters []*TagFilter `json:"TagFilters,omitnil,omitempty" name:"TagFilters"`

	// 列表返回粒度 todo(wenxinglai): 后端目前仅校验 DetailLevel；RECORD_BRIEF / RECORD_DETAIL 的差异化返回暂未实现 空字符串或 `NONE`：仅返回每个逻辑任务的 latest execution（默认） `RECORD_BRIEF`：同时返回 ExecutionRecords `RECORD_DETAIL`：同时返回评测详情（TODO：暂未实现，预留枚举值）
	DetailLevel *string `json:"DetailLevel,omitnil,omitempty" name:"DetailLevel"`
}

func (r *DescribeSubjectiveEvaluationsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSubjectiveEvaluationsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "TagFilters")
	delete(f, "DetailLevel")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeSubjectiveEvaluationsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSubjectiveEvaluationsResponseParams struct {
	// 总数
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 评测列表
	Evaluations []*SubjectiveEvaluation `json:"Evaluations,omitnil,omitempty" name:"Evaluations"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeSubjectiveEvaluationsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeSubjectiveEvaluationsResponseParams `json:"Response"`
}

func (r *DescribeSubjectiveEvaluationsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSubjectiveEvaluationsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTrainingModelVersionRequestParams struct {
	// <p>模型版本ID</p>
	TrainingModelVersionId *string `json:"TrainingModelVersionId,omitnil,omitempty" name:"TrainingModelVersionId"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

type DescribeTrainingModelVersionRequest struct {
	*tchttp.BaseRequest
	
	// <p>模型版本ID</p>
	TrainingModelVersionId *string `json:"TrainingModelVersionId,omitnil,omitempty" name:"TrainingModelVersionId"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

func (r *DescribeTrainingModelVersionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTrainingModelVersionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TrainingModelVersionId")
	delete(f, "TiProjectId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeTrainingModelVersionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTrainingModelVersionResponseParams struct {
	// <p>模型版本</p>
	TrainingModelVersion *TrainingModelVersionDTO `json:"TrainingModelVersion,omitnil,omitempty" name:"TrainingModelVersion"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeTrainingModelVersionResponse struct {
	*tchttp.BaseResponse
	Response *DescribeTrainingModelVersionResponseParams `json:"Response"`
}

func (r *DescribeTrainingModelVersionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTrainingModelVersionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTrainingModelVersionsRequestParams struct {
	// <p>模型ID</p>
	TrainingModelId *string `json:"TrainingModelId,omitnil,omitempty" name:"TrainingModelId"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>过滤条件<br>Filter.Name: 枚举值:<br>    TrainingModelVersionId (模型版本ID)<br>    ModelVersionType (模型版本类型) 其值支持: NORMAL(通用) ACCELERATE (加速)<br>    ModelFormat（模型格式）其值Filter.Values支持：<br>TORCH_SCRIPT/PYTORCH/DETECTRON2/SAVED_MODEL/FROZEN_GRAPH/PMML<br>    AlgorithmFramework (算法框架) 其值Filter.Values支持：TENSORFLOW/PYTORCH/DETECTRON2<br>Filter.Values: 当长度为1时，支持模糊查询; 不为1时，精确查询<br>每次请求的Filters的上限为10，Filter.Values的上限为100</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

type DescribeTrainingModelVersionsRequest struct {
	*tchttp.BaseRequest
	
	// <p>模型ID</p>
	TrainingModelId *string `json:"TrainingModelId,omitnil,omitempty" name:"TrainingModelId"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>过滤条件<br>Filter.Name: 枚举值:<br>    TrainingModelVersionId (模型版本ID)<br>    ModelVersionType (模型版本类型) 其值支持: NORMAL(通用) ACCELERATE (加速)<br>    ModelFormat（模型格式）其值Filter.Values支持：<br>TORCH_SCRIPT/PYTORCH/DETECTRON2/SAVED_MODEL/FROZEN_GRAPH/PMML<br>    AlgorithmFramework (算法框架) 其值Filter.Values支持：TENSORFLOW/PYTORCH/DETECTRON2<br>Filter.Values: 当长度为1时，支持模糊查询; 不为1时，精确查询<br>每次请求的Filters的上限为10，Filter.Values的上限为100</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

func (r *DescribeTrainingModelVersionsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTrainingModelVersionsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TrainingModelId")
	delete(f, "TiProjectId")
	delete(f, "Filters")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeTrainingModelVersionsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTrainingModelVersionsResponseParams struct {
	// <p>模型版本列表</p>
	TrainingModelVersions []*TrainingModelVersionDTO `json:"TrainingModelVersions,omitnil,omitempty" name:"TrainingModelVersions"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeTrainingModelVersionsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeTrainingModelVersionsResponseParams `json:"Response"`
}

func (r *DescribeTrainingModelVersionsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTrainingModelVersionsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTrainingTaskPodUrlRequestParams struct {
	// 任务实例名
	PodName *string `json:"PodName,omitnil,omitempty" name:"PodName"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

type DescribeTrainingTaskPodUrlRequest struct {
	*tchttp.BaseRequest
	
	// 任务实例名
	PodName *string `json:"PodName,omitnil,omitempty" name:"PodName"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

func (r *DescribeTrainingTaskPodUrlRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTrainingTaskPodUrlRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "PodName")
	delete(f, "TiProjectId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeTrainingTaskPodUrlRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTrainingTaskPodUrlResponseParams struct {
	// Pod登录URL
	PodUrl *string `json:"PodUrl,omitnil,omitempty" name:"PodUrl"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeTrainingTaskPodUrlResponse struct {
	*tchttp.BaseResponse
	Response *DescribeTrainingTaskPodUrlResponseParams `json:"Response"`
}

func (r *DescribeTrainingTaskPodUrlResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTrainingTaskPodUrlResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTrainingTaskPodsRequestParams struct {
	// 训练任务ID
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

type DescribeTrainingTaskPodsRequest struct {
	*tchttp.BaseRequest
	
	// 训练任务ID
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

func (r *DescribeTrainingTaskPodsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTrainingTaskPodsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Id")
	delete(f, "TiProjectId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeTrainingTaskPodsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTrainingTaskPodsResponseParams struct {
	// pod名称列表
	PodNames []*string `json:"PodNames,omitnil,omitempty" name:"PodNames"`

	// 数量
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// pod详细信息
	PodInfoList []*PodInfo `json:"PodInfoList,omitnil,omitempty" name:"PodInfoList"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeTrainingTaskPodsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeTrainingTaskPodsResponseParams `json:"Response"`
}

func (r *DescribeTrainingTaskPodsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTrainingTaskPodsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTrainingTaskRequestParams struct {
	// <p>训练任务ID</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>训练任务实例ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

type DescribeTrainingTaskRequest struct {
	*tchttp.BaseRequest
	
	// <p>训练任务ID</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>训练任务实例ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

func (r *DescribeTrainingTaskRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTrainingTaskRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Id")
	delete(f, "TiProjectId")
	delete(f, "InstanceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeTrainingTaskRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTrainingTaskResponseParams struct {
	// <p>训练任务详情</p>
	TrainingTaskDetail *TrainingTaskDetail `json:"TrainingTaskDetail,omitnil,omitempty" name:"TrainingTaskDetail"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeTrainingTaskResponse struct {
	*tchttp.BaseResponse
	Response *DescribeTrainingTaskResponseParams `json:"Response"`
}

func (r *DescribeTrainingTaskResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTrainingTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTrainingTasksRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 过滤器，eg：[{ "Name": "Id", "Values": ["train-23091792777383936"] }]
	// 
	// 取值范围：
	// Name（名称）：task1
	// Id（task ID）：train-23091792777383936
	// Status（状态）：SUBMITTING/PENDING/STARTING / RUNNING / STOPPING / STOPPED / FAILED / SUCCEED / SUBMIT_FAILED
	// ResourceGroupId（资源组 Id）：trsg-kvvfrwl7
	// Creator（创建者 uin）：100014761913
	// ChargeType（计费类型）：PREPAID（预付费）/ POSTPAID_BY_HOUR（后付费）
	// CHARGE_STATUS（计费状态）：NOT_BILLING（未开始计费）/ BILLING（计费中）/ ARREARS_STOP（欠费停止）
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 标签过滤器，eg：[{ "TagKey": "TagKeyA", "TagValue": ["TagValueA"] }]
	TagFilters []*TagFilter `json:"TagFilters,omitnil,omitempty" name:"TagFilters"`

	// 偏移量，默认为0
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 返回数量，默认为10，最大为50
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 输出列表的排列顺序。取值范围：ASC（升序排列）/ DESC（降序排列），默认为DESC
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// 排序的依据字段， 取值范围 "CreateTime" 、"UpdateTime"、"StartTime"，默认为UpdateTime
	OrderField *string `json:"OrderField,omitnil,omitempty" name:"OrderField"`
}

type DescribeTrainingTasksRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 过滤器，eg：[{ "Name": "Id", "Values": ["train-23091792777383936"] }]
	// 
	// 取值范围：
	// Name（名称）：task1
	// Id（task ID）：train-23091792777383936
	// Status（状态）：SUBMITTING/PENDING/STARTING / RUNNING / STOPPING / STOPPED / FAILED / SUCCEED / SUBMIT_FAILED
	// ResourceGroupId（资源组 Id）：trsg-kvvfrwl7
	// Creator（创建者 uin）：100014761913
	// ChargeType（计费类型）：PREPAID（预付费）/ POSTPAID_BY_HOUR（后付费）
	// CHARGE_STATUS（计费状态）：NOT_BILLING（未开始计费）/ BILLING（计费中）/ ARREARS_STOP（欠费停止）
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 标签过滤器，eg：[{ "TagKey": "TagKeyA", "TagValue": ["TagValueA"] }]
	TagFilters []*TagFilter `json:"TagFilters,omitnil,omitempty" name:"TagFilters"`

	// 偏移量，默认为0
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 返回数量，默认为10，最大为50
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 输出列表的排列顺序。取值范围：ASC（升序排列）/ DESC（降序排列），默认为DESC
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// 排序的依据字段， 取值范围 "CreateTime" 、"UpdateTime"、"StartTime"，默认为UpdateTime
	OrderField *string `json:"OrderField,omitnil,omitempty" name:"OrderField"`
}

func (r *DescribeTrainingTasksRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTrainingTasksRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "Filters")
	delete(f, "TagFilters")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Order")
	delete(f, "OrderField")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeTrainingTasksRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTrainingTasksResponseParams struct {
	// 训练任务集
	TrainingTaskSet []*TrainingTaskSetItem `json:"TrainingTaskSet,omitnil,omitempty" name:"TrainingTaskSet"`

	// 数量
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeTrainingTasksResponse struct {
	*tchttp.BaseResponse
	Response *DescribeTrainingTasksResponseParams `json:"Response"`
}

func (r *DescribeTrainingTasksResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTrainingTasksResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeUploadedAggregatedMetricsConfigRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

type DescribeUploadedAggregatedMetricsConfigRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

func (r *DescribeUploadedAggregatedMetricsConfigRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeUploadedAggregatedMetricsConfigRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeUploadedAggregatedMetricsConfigRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeUploadedAggregatedMetricsConfigResponseParams struct {
	// 聚合指标配置情况
	AggregatedMetricConfigs []*AggregatedMetricConfig `json:"AggregatedMetricConfigs,omitnil,omitempty" name:"AggregatedMetricConfigs"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeUploadedAggregatedMetricsConfigResponse struct {
	*tchttp.BaseResponse
	Response *DescribeUploadedAggregatedMetricsConfigResponseParams `json:"Response"`
}

func (r *DescribeUploadedAggregatedMetricsConfigResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeUploadedAggregatedMetricsConfigResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeUploadedAggregatedMetricsFilesRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

type DescribeUploadedAggregatedMetricsFilesRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

func (r *DescribeUploadedAggregatedMetricsFilesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeUploadedAggregatedMetricsFilesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeUploadedAggregatedMetricsFilesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeUploadedAggregatedMetricsFilesResponseParams struct {
	// 打分配置文件
	JudgeConfig *EvaluationFile `json:"JudgeConfig,omitnil,omitempty" name:"JudgeConfig"`

	// 其他文件
	Related []*EvaluationFile `json:"Related,omitnil,omitempty" name:"Related"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeUploadedAggregatedMetricsFilesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeUploadedAggregatedMetricsFilesResponseParams `json:"Response"`
}

func (r *DescribeUploadedAggregatedMetricsFilesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeUploadedAggregatedMetricsFilesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeUploadedDatasetMetricsConfigRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 用户已选择的数据集名称
	DatasetNames []*string `json:"DatasetNames,omitnil,omitempty" name:"DatasetNames"`
}

type DescribeUploadedDatasetMetricsConfigRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 用户已选择的数据集名称
	DatasetNames []*string `json:"DatasetNames,omitnil,omitempty" name:"DatasetNames"`
}

func (r *DescribeUploadedDatasetMetricsConfigRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeUploadedDatasetMetricsConfigRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "DatasetNames")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeUploadedDatasetMetricsConfigRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeUploadedDatasetMetricsConfigResponseParams struct {
	// 指标配置情况
	DatasetMetricsIds []*DatasetNameWithDatasetMetricsId `json:"DatasetMetricsIds,omitnil,omitempty" name:"DatasetMetricsIds"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeUploadedDatasetMetricsConfigResponse struct {
	*tchttp.BaseResponse
	Response *DescribeUploadedDatasetMetricsConfigResponseParams `json:"Response"`
}

func (r *DescribeUploadedDatasetMetricsConfigResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeUploadedDatasetMetricsConfigResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeUploadedDatasetMetricsFilesRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

type DescribeUploadedDatasetMetricsFilesRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

func (r *DescribeUploadedDatasetMetricsFilesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeUploadedDatasetMetricsFilesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeUploadedDatasetMetricsFilesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeUploadedDatasetMetricsFilesResponseParams struct {
	// 打分配置文件
	JudgeConfig *EvaluationFile `json:"JudgeConfig,omitnil,omitempty" name:"JudgeConfig"`

	// 其他文件
	Related []*EvaluationFile `json:"Related,omitnil,omitempty" name:"Related"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeUploadedDatasetMetricsFilesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeUploadedDatasetMetricsFilesResponseParams `json:"Response"`
}

func (r *DescribeUploadedDatasetMetricsFilesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeUploadedDatasetMetricsFilesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeWorkspaceMembersRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>过滤条件</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>偏移量</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>数量</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>排序字段</p>
	OrderField *string `json:"OrderField,omitnil,omitempty" name:"OrderField"`

	// <p>排序方式</p>
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// <p>是否包含角色信息</p>
	WithRoles *bool `json:"WithRoles,omitnil,omitempty" name:"WithRoles"`
}

type DescribeWorkspaceMembersRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>过滤条件</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>偏移量</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>数量</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>排序字段</p>
	OrderField *string `json:"OrderField,omitnil,omitempty" name:"OrderField"`

	// <p>排序方式</p>
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// <p>是否包含角色信息</p>
	WithRoles *bool `json:"WithRoles,omitnil,omitempty" name:"WithRoles"`
}

func (r *DescribeWorkspaceMembersRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeWorkspaceMembersRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "OrderField")
	delete(f, "Order")
	delete(f, "WithRoles")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeWorkspaceMembersRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeWorkspaceMembersResponseParams struct {
	// <p>总数</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>用户列表</p>
	Members []*UserRoleInfo `json:"Members,omitnil,omitempty" name:"Members"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeWorkspaceMembersResponse struct {
	*tchttp.BaseResponse
	Response *DescribeWorkspaceMembersResponseParams `json:"Response"`
}

func (r *DescribeWorkspaceMembersResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeWorkspaceMembersResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeWorkspaceQuotaUsageRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

type DescribeWorkspaceQuotaUsageRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

func (r *DescribeWorkspaceQuotaUsageRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeWorkspaceQuotaUsageRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeWorkspaceQuotaUsageRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeWorkspaceQuotaUsageResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeWorkspaceQuotaUsageResponse struct {
	*tchttp.BaseResponse
	Response *DescribeWorkspaceQuotaUsageResponseParams `json:"Response"`
}

func (r *DescribeWorkspaceQuotaUsageResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeWorkspaceQuotaUsageResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeWorkspaceQuotasRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

type DescribeWorkspaceQuotasRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

func (r *DescribeWorkspaceQuotasRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeWorkspaceQuotasRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeWorkspaceQuotasRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeWorkspaceQuotasResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeWorkspaceQuotasResponse struct {
	*tchttp.BaseResponse
	Response *DescribeWorkspaceQuotasResponseParams `json:"Response"`
}

func (r *DescribeWorkspaceQuotasResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeWorkspaceQuotasResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeWorkspaceRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>是否包含运行中的任务</p>
	WithRunningTasks *bool `json:"WithRunningTasks,omitnil,omitempty" name:"WithRunningTasks"`

	// <p>是否包含有管理权限的人员信息</p>
	WithMembers *bool `json:"WithMembers,omitnil,omitempty" name:"WithMembers"`
}

type DescribeWorkspaceRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>是否包含运行中的任务</p>
	WithRunningTasks *bool `json:"WithRunningTasks,omitnil,omitempty" name:"WithRunningTasks"`

	// <p>是否包含有管理权限的人员信息</p>
	WithMembers *bool `json:"WithMembers,omitnil,omitempty" name:"WithMembers"`
}

func (r *DescribeWorkspaceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeWorkspaceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "WithRunningTasks")
	delete(f, "WithMembers")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeWorkspaceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeWorkspaceResponseParams struct {
	// <p>项目ID</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>创建时间</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>运行中的任务信息</p>
	RunningTasks []*WorkspaceTaskInfo `json:"RunningTasks,omitnil,omitempty" name:"RunningTasks"`

	// <p>空间创建人信息</p>
	Creator *UserBriefInfo `json:"Creator,omitnil,omitempty" name:"Creator"`

	// <p>当前空间拥有的角色信息</p>
	OwnedRoles []*RoleBriefInfo `json:"OwnedRoles,omitnil,omitempty" name:"OwnedRoles"`

	// <p>空间成员信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	MemberInfo *MemberInfo `json:"MemberInfo,omitnil,omitempty" name:"MemberInfo"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeWorkspaceResponse struct {
	*tchttp.BaseResponse
	Response *DescribeWorkspaceResponseParams `json:"Response"`
}

func (r *DescribeWorkspaceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeWorkspaceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeWorkspacesRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>过滤条件</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>偏移量</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>数量</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>排序字段</p>
	OrderField *string `json:"OrderField,omitnil,omitempty" name:"OrderField"`

	// <p>排序方式</p>
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`
}

type DescribeWorkspacesRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>过滤条件</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>偏移量</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>数量</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>排序字段</p>
	OrderField *string `json:"OrderField,omitnil,omitempty" name:"OrderField"`

	// <p>排序方式</p>
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`
}

func (r *DescribeWorkspacesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeWorkspacesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "OrderField")
	delete(f, "Order")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeWorkspacesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeWorkspacesResponseParams struct {
	// <p>总数</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>工作空间列表</p>
	Workspaces []*Workspace `json:"Workspaces,omitnil,omitempty" name:"Workspaces"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeWorkspacesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeWorkspacesResponseParams `json:"Response"`
}

func (r *DescribeWorkspacesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeWorkspacesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DestroyBillingResourceRequestParams struct {
	// 资源组节点id列表
	// 注意: 单次最多100个
	ResourceIds []*string `json:"ResourceIds,omitnil,omitempty" name:"ResourceIds"`

	// 资源组id
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

type DestroyBillingResourceRequest struct {
	*tchttp.BaseRequest
	
	// 资源组节点id列表
	// 注意: 单次最多100个
	ResourceIds []*string `json:"ResourceIds,omitnil,omitempty" name:"ResourceIds"`

	// 资源组id
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

func (r *DestroyBillingResourceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DestroyBillingResourceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ResourceIds")
	delete(f, "ResourceGroupId")
	delete(f, "TiProjectId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DestroyBillingResourceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DestroyBillingResourceResponseParams struct {
	// 节点失败详情
	// 注意：此字段可能返回 null，表示取不到有效值。
	FailResources []*FailResource `json:"FailResources,omitnil,omitempty" name:"FailResources"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DestroyBillingResourceResponse struct {
	*tchttp.BaseResponse
	Response *DestroyBillingResourceResponseParams `json:"Response"`
}

func (r *DestroyBillingResourceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DestroyBillingResourceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DetailedMetric struct {
	// 数据集名称
	DatasetName *string `json:"DatasetName,omitnil,omitempty" name:"DatasetName"`

	// 评测指标名称
	MetricNames []*string `json:"MetricNames,omitnil,omitempty" name:"MetricNames"`
}

type DeviceImageInfo struct {
	// 设备类型, 支持GPU等
	// 注意：此字段可能返回 null，表示取不到有效值。
	DeviceType *string `json:"DeviceType,omitnil,omitempty" name:"DeviceType"`

	// 镜像信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	ImageInfo *ImageInfo `json:"ImageInfo,omitnil,omitempty" name:"ImageInfo"`
}

type DeviceMaterialInfo struct {
	// 设备信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	DeviceType *string `json:"DeviceType,omitnil,omitempty" name:"DeviceType"`

	// 物料信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	MaterialInfo *MaterialInfo `json:"MaterialInfo,omitnil,omitempty" name:"MaterialInfo"`
}

// Predefined struct for user
type EnableTrainingTaskClsConfigRequestParams struct {
	// 训练任务ID
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 是否开启CLS日志投递
	LogEnable *bool `json:"LogEnable,omitnil,omitempty" name:"LogEnable"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 日志配置
	LogConfig *LogConfig `json:"LogConfig,omitnil,omitempty" name:"LogConfig"`
}

type EnableTrainingTaskClsConfigRequest struct {
	*tchttp.BaseRequest
	
	// 训练任务ID
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 是否开启CLS日志投递
	LogEnable *bool `json:"LogEnable,omitnil,omitempty" name:"LogEnable"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 日志配置
	LogConfig *LogConfig `json:"LogConfig,omitnil,omitempty" name:"LogConfig"`
}

func (r *EnableTrainingTaskClsConfigRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *EnableTrainingTaskClsConfigRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TaskId")
	delete(f, "LogEnable")
	delete(f, "TiProjectId")
	delete(f, "LogConfig")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "EnableTrainingTaskClsConfigRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type EnableTrainingTaskClsConfigResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type EnableTrainingTaskClsConfigResponse struct {
	*tchttp.BaseResponse
	Response *EnableTrainingTaskClsConfigResponseParams `json:"Response"`
}

func (r *EnableTrainingTaskClsConfigResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *EnableTrainingTaskClsConfigResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type EncodedStartCmdInfo struct {
	// 任务的启动命令，以base64格式输入，注意转换时需要完整输入{"StartCmd":"","PsStartCmd":"","WorkerStartCmd":""}
	StartCmdInfo *string `json:"StartCmdInfo,omitnil,omitempty" name:"StartCmdInfo"`
}

type EnvVar struct {
	// <p>环境变量key</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>环境变量value</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`

	// <p>是否对外不可见,true 表示该环境变量的 Value 为敏感值.</p>
	IsPrivate *bool `json:"IsPrivate,omitnil,omitempty" name:"IsPrivate"`
}

type EvalFilter struct {
	// 过滤字段名称	
	// 注意：此字段可能返回 null，表示取不到有效值。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 过滤字段取值	
	// 注意：此字段可能返回 null，表示取不到有效值。
	Values []*string `json:"Values,omitnil,omitempty" name:"Values"`

	// 是否开启反向查询
	// 注意：此字段可能返回 null，表示取不到有效值。
	Negative *bool `json:"Negative,omitnil,omitempty" name:"Negative"`

	// 是否开启模糊匹配	
	// 注意：此字段可能返回 null，表示取不到有效值。
	Fuzzy *bool `json:"Fuzzy,omitnil,omitempty" name:"Fuzzy"`
}

type EvalModel struct {
	// <p>模型通过CFS路径指定</p>
	ModelCFSConfig *SimpleCFSConfig `json:"ModelCFSConfig,omitnil,omitempty" name:"ModelCFSConfig"`

	// <p>内置大模型</p>
	PublicAlgo *PublicAlgo `json:"PublicAlgo,omitnil,omitempty" name:"PublicAlgo"`

	// <p>推理超参</p>
	InferParam *string `json:"InferParam,omitnil,omitempty" name:"InferParam"`

	// <p>推理服务启动参数</p>
	ModelServiceCommand *string `json:"ModelServiceCommand,omitnil,omitempty" name:"ModelServiceCommand"`

	// <p>推理服务环境变量</p>
	ModelServiceEnvs []*EvaluationModelServiceEnv `json:"ModelServiceEnvs,omitnil,omitempty" name:"ModelServiceEnvs"`

	// <p>评测脚本环境变量</p>
	EvaluationFrameworkEnvs []*EvaluationFrameworkEnv `json:"EvaluationFrameworkEnvs,omitnil,omitempty" name:"EvaluationFrameworkEnvs"`

	// <p>评测 system prompt</p>
	SystemPrompt *string `json:"SystemPrompt,omitnil,omitempty" name:"SystemPrompt"`

	// <p>模型名称（如果有）</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>模型服务调用信息</p>
	ModelServiceAPIInfo *ModelServiceAPIInfo `json:"ModelServiceAPIInfo,omitnil,omitempty" name:"ModelServiceAPIInfo"`

	// <p>第三方API调用信息</p>
	ThirdPartyAPIInfo *ThirdPartyAPIInfo `json:"ThirdPartyAPIInfo,omitnil,omitempty" name:"ThirdPartyAPIInfo"`

	// <p>数据源</p>
	PublicDataSource *PublicDataSourceFS `json:"PublicDataSource,omitnil,omitempty" name:"PublicDataSource"`

	// <p>GooseFSx文件系统配置</p>
	GooseFSx *GooseFSx `json:"GooseFSx,omitnil,omitempty" name:"GooseFSx"`

	// <p>COS物料</p>
	CosPathInfo *CosPathInfo `json:"CosPathInfo,omitnil,omitempty" name:"CosPathInfo"`

	// <p>评测集中推理结果作为模型的输出</p>
	InferredResultsAsModel *InferredResultsAsModel `json:"InferredResultsAsModel,omitnil,omitempty" name:"InferredResultsAsModel"`

	// <p>指标复用的配置</p>
	MetricsReuseSpecs []*MetricsReuseSpec `json:"MetricsReuseSpecs,omitnil,omitempty" name:"MetricsReuseSpecs"`

	// <p>推理服务的镜像</p>
	ModelServiceImageInfo *ImageInfo `json:"ModelServiceImageInfo,omitnil,omitempty" name:"ModelServiceImageInfo"`

	// <p>GooseFS配置</p>
	GooseFSSource *GooseFS `json:"GooseFSSource,omitnil,omitempty" name:"GooseFSSource"`

	// 本模型在本次评测中关联的基线标准 ID；填写时校验基线是否存在
	BaselineIdList []*string `json:"BaselineIdList,omitnil,omitempty" name:"BaselineIdList"`

	// 供应商名称；MANAGED 模式可不传，由后端从配置覆盖
	SupplierName *string `json:"SupplierName,omitnil,omitempty" name:"SupplierName"`

	// GooseFSx 客户端集群 ID；PublicDataSource 底层为 GooseFSx 时填写，与训练保持一致
	GooseFSxClientClusterId *string `json:"GooseFSxClientClusterId,omitnil,omitempty" name:"GooseFSxClientClusterId"`

	// 模型版本；历史数据和非页面调用允许为空
	Version *string `json:"Version,omitnil,omitempty" name:"Version"`

	// 模型卡型；历史数据和非页面调用允许为空
	GPUType *string `json:"GPUType,omitnil,omitempty" name:"GPUType"`

	// 模型信息来源；空字符串兼容历史调用；MANAGED 仅支持效果评测和性能评测
	ModelSource *string `json:"ModelSource,omitnil,omitempty" name:"ModelSource"`

	// 配置管理中的模型 ID；MANAGED 时与 SupplierId 同时必填
	EvaluationModelInfoId *string `json:"EvaluationModelInfoId,omitnil,omitempty" name:"EvaluationModelInfoId"`

	// 配置管理中的供应商 ID；MANAGED 时与 EvaluationModelInfoId 同时必填 MANAGED 模式下，后端使用配置覆盖 Name、Version、GPUType、SupplierName 和 ThirdPartyAPIInfo
	SupplierId *string `json:"SupplierId,omitnil,omitempty" name:"SupplierId"`
}

type EvalModelInfo struct {
	// 模型名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 模型版本
	Version *string `json:"Version,omitnil,omitempty" name:"Version"`

	// 模型部署使用的卡型
	GPUType *string `json:"GPUType,omitnil,omitempty" name:"GPUType"`

	// 模型描述
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 创建响应和查询响应返回；单独修改模型时必填
	ModelInfoId *string `json:"ModelInfoId,omitnil,omitempty" name:"ModelInfoId"`

	// 查询响应返回；单独修改模型时用于校验所属供应商
	SupplierId *string `json:"SupplierId,omitnil,omitempty" name:"SupplierId"`

	// 创建者
	Creator *UserBriefInfo `json:"Creator,omitnil,omitempty" name:"Creator"`

	// 更新时间
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// 创建时间
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`
}

type EvaluationCOSCredential struct {
	// 临时SecretId
	TempSecretId *string `json:"TempSecretId,omitnil,omitempty" name:"TempSecretId"`

	// 临时SecretKey
	TempSecretKey *string `json:"TempSecretKey,omitnil,omitempty" name:"TempSecretKey"`

	// 临时token
	Token *string `json:"Token,omitnil,omitempty" name:"Token"`

	// 有效期时长
	ExpiredTime *int64 `json:"ExpiredTime,omitnil,omitempty" name:"ExpiredTime"`

	// 有效期开始时间
	StartTime *int64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 过期时间
	Expiration *string `json:"Expiration,omitnil,omitempty" name:"Expiration"`
}

type EvaluationComparisonModelSummary struct {
	// 模型身份
	Model *ComparisonModelIdentity `json:"Model,omitnil,omitempty" name:"Model"`

	// 该模型身份出现过的评测类别，去重
	// 注意：此字段可能返回 null，表示取不到有效值。
	Categories []*string `json:"Categories,omitnil,omitempty" name:"Categories"`

	// 按 MainTaskId 去重后的逻辑任务数
	TaskCount *int64 `json:"TaskCount,omitnil,omitempty" name:"TaskCount"`

	// latest execution 状态为 COMPLETED 的逻辑任务数
	CompletedTaskCount *int64 `json:"CompletedTaskCount,omitnil,omitempty" name:"CompletedTaskCount"`

	// 该模型身份下已完成执行记录的最近结束时间
	LatestEvaluationTime *string `json:"LatestEvaluationTime,omitnil,omitempty" name:"LatestEvaluationTime"`

	// 该模型身份关联过的评测模板，按评测类别加模板ID去重，名称取最近一次快照
	// 注意：此字段可能返回 null，表示取不到有效值。
	Templates []*ComparisonTemplateBrief `json:"Templates,omitnil,omitempty" name:"Templates"`
}

type EvaluationCountByDataset struct {
	// 数据集名称
	DatasetName *string `json:"DatasetName,omitnil,omitempty" name:"DatasetName"`

	// 总数量
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`
}

type EvaluationCustomSpec struct {
	// ID
	SpecId *string `json:"SpecId,omitnil,omitempty" name:"SpecId"`

	// 名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 创建者主账号
	Uin *string `json:"Uin,omitnil,omitempty" name:"Uin"`

	// 创建者子账号
	SubUin *string `json:"SubUin,omitnil,omitempty" name:"SubUin"`

	// 创建者名称
	SubUinName *string `json:"SubUinName,omitnil,omitempty" name:"SubUinName"`

	// 创建时间（RFC3339）
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 更新时间（RFC3339）
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// 标签
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// 镜像
	ImageInfo *ImageInfo `json:"ImageInfo,omitnil,omitempty" name:"ImageInfo"`

	// 启动命令
	StartCommand *string `json:"StartCommand,omitnil,omitempty" name:"StartCommand"`

	// 环境变量
	Envs []*EvaluationFrameworkEnv `json:"Envs,omitnil,omitempty" name:"Envs"`

	// 挂载配置
	MountSpecs []*EvaluationMountSpec `json:"MountSpecs,omitnil,omitempty" name:"MountSpecs"`

	// 用户备注
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 资源所属工作空间 ID，默认空间为 "0"；仅列表查询返回，创建与编辑时忽略本字段
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

type EvaluationDatasetCategoryEntry struct {
	// 评测集类别
	Category *string `json:"Category,omitnil,omitempty" name:"Category"`

	// 内置客观评测集
	ObjectiveDatasets []*BuiltInEvaluationDataset `json:"ObjectiveDatasets,omitnil,omitempty" name:"ObjectiveDatasets"`

	// 子类别
	Entries []*EvaluationDatasetCategoryEntry `json:"Entries,omitnil,omitempty" name:"Entries"`
}

type EvaluationDatasetDetailedStatus struct {
	// 数据集名称
	DatasetName *string `json:"DatasetName,omitnil,omitempty" name:"DatasetName"`

	// 数据集索引，从1开始
	DatasetIndex *int64 `json:"DatasetIndex,omitnil,omitempty" name:"DatasetIndex"`

	// 评测状态，和ObjevalEvent保持一致
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`
}

type EvaluationEventAttachment struct {
	// 附属信息类别
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 客观评测指标
	ObjectiveMetrics []*ObjectiveMetric `json:"ObjectiveMetrics,omitnil,omitempty" name:"ObjectiveMetrics"`

	// 如果 Type == `JudgedMetrics`，则返回自动评测指标数组
	JudgedMetrics []*JudgedMetric `json:"JudgedMetrics,omitnil,omitempty" name:"JudgedMetrics"`
}

type EvaluationFile struct {
	// 评测文件名
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`
}

type EvaluationFrameworkEnv struct {
	// 环境变量名
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 环境变量值
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

type EvaluationMetricConfig struct {
	// 指标名
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 打分节点
	Pipeline []*PipelineItem `json:"Pipeline,omitnil,omitempty" name:"Pipeline"`
}

type EvaluationModelDetailedStatus struct {
	// 模型名
	ModelName *string `json:"ModelName,omitnil,omitempty" name:"ModelName"`

	// 模型索引，从1开始
	ModelIndex *int64 `json:"ModelIndex,omitnil,omitempty" name:"ModelIndex"`

	// 该模型的评测状态，和ObjevalEvent保持一致
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// 模型下数据集的评测状态
	DatasetStatuses []*EvaluationDatasetDetailedStatus `json:"DatasetStatuses,omitnil,omitempty" name:"DatasetStatuses"`
}

type EvaluationModelMetrics struct {
	// 评测任务相关的评测指标
	ModelMetrics []*ModelMetrics `json:"ModelMetrics,omitnil,omitempty" name:"ModelMetrics"`
}

type EvaluationModelServiceEnv struct {
	// 环境变量名
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 环境变量值
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

type EvaluationModelSupplierBrief struct {
	// 供应商 ID
	SupplierId *string `json:"SupplierId,omitnil,omitempty" name:"SupplierId"`

	// 供应商名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 供应商服务地址
	URL *string `json:"URL,omitnil,omitempty" name:"URL"`

	// 调用对话补全的 Path
	PathSuffix *string `json:"PathSuffix,omitnil,omitempty" name:"PathSuffix"`

	// 供应商负责人列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	AdministratorList []*UserBriefInfo `json:"AdministratorList,omitnil,omitempty" name:"AdministratorList"`
}

type EvaluationModelView struct {
	// 模型配置
	ModelInfo *EvalModelInfo `json:"ModelInfo,omitnil,omitempty" name:"ModelInfo"`

	// 该模型所属供应商的非敏感摘要
	Supplier *EvaluationModelSupplierBrief `json:"Supplier,omitnil,omitempty" name:"Supplier"`
}

type EvaluationMountSpec struct {
	// <p>挂载路径</p>
	MappingPath *string `json:"MappingPath,omitnil,omitempty" name:"MappingPath"`

	// <p>类型</p>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>数据源</p>
	PublicDataSource *PublicDataSourceFS `json:"PublicDataSource,omitnil,omitempty" name:"PublicDataSource"`

	// <p>GooseFSx配置</p>
	GooseFSx *GooseFSx `json:"GooseFSx,omitnil,omitempty" name:"GooseFSx"`

	// <p>数据集配置</p>
	PublicDataset *DataSetConfig `json:"PublicDataset,omitnil,omitempty" name:"PublicDataset"`

	// <p>COS配置</p>
	CosPathInfo *CosPathInfo `json:"CosPathInfo,omitnil,omitempty" name:"CosPathInfo"`

	// <p>GooseFS配置</p>
	GooseFSSource *GooseFS `json:"GooseFSSource,omitnil,omitempty" name:"GooseFSSource"`

	// <p>用于 PublicDataset 和 PublicDataSource 中底层为 GooseFSx 的情况</p>
	GooseFSxClientClusterId *string `json:"GooseFSxClientClusterId,omitnil,omitempty" name:"GooseFSxClientClusterId"`

	// <p>是否只读</p>
	ReadOnly *bool `json:"ReadOnly,omitnil,omitempty" name:"ReadOnly"`
}

type EvaluationOutput struct {
	// <p>输出配置的类型，例如<br>&quot;&quot;: CFS<br>&quot;PUBLIC_DATA_SOURCE&quot;: 数据源<br>&quot;GOOSEFSX&quot;: GooseFSx<br>&quot;COS&quot;: COS</p>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>相关输出底层配置的ID</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>相关输出底层配置的路径</p>
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`

	// <p>当Type填COS时，填写本字段</p>
	CosPathInfo *CosPathInfo `json:"CosPathInfo,omitnil,omitempty" name:"CosPathInfo"`

	// <p>GooseFS配置</p>
	GooseFSSource *GooseFS `json:"GooseFSSource,omitnil,omitempty" name:"GooseFSSource"`

	// GooseFSx 配置
	GooseFSx *GooseFSx `json:"GooseFSx,omitnil,omitempty" name:"GooseFSx"`

	// GooseFSx 客户端集群 ID，输出到公有数据源且底层为 GooseFSx 时填写
	GooseFSxClientClusterId *string `json:"GooseFSxClientClusterId,omitnil,omitempty" name:"GooseFSxClientClusterId"`
}

type EvaluationResource struct {
	// 计费与资源
	ChargeType *string `json:"ChargeType,omitnil,omitempty" name:"ChargeType"`

	// 计费与资源 
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// 资源组名称
	ResourceGroupName *string `json:"ResourceGroupName,omitnil,omitempty" name:"ResourceGroupName"`

	// 计费与资源 
	Resources *ResourceInfo `json:"Resources,omitnil,omitempty" name:"Resources"`

	// 资源类型
	InstanceType *string `json:"InstanceType,omitnil,omitempty" name:"InstanceType"`

	// 后付费资源信息
	InstanceTypeAlias *string `json:"InstanceTypeAlias,omitnil,omitempty" name:"InstanceTypeAlias"`

	// 单副本下的实例数，仅在部署类型为DIST时生效，默认1
	InstancePerReplicas *int64 `json:"InstancePerReplicas,omitnil,omitempty" name:"InstancePerReplicas"`

	// 部署类型
	DeployType *string `json:"DeployType,omitnil,omitempty" name:"DeployType"`

	// 资源组类型
	ResourceGroupSWType *string `json:"ResourceGroupSWType,omitnil,omitempty" name:"ResourceGroupSWType"`

	// <p>资源供应属性；SupplyType: TIDE 潮汐 / SPOT 竞价 / 空</p>
	ResourceSupplyAttribute *ResourceSupplyAttribute `json:"ResourceSupplyAttribute,omitnil,omitempty" name:"ResourceSupplyAttribute"`
}

type EvaluationSet struct {
	// 评测集ID
	EvaluationSetId *string `json:"EvaluationSetId,omitnil,omitempty" name:"EvaluationSetId"`

	// 评测模式
	Mode *string `json:"Mode,omitnil,omitempty" name:"Mode"`

	// 名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 评测集
	Dataset *SimpleCFSConfig `json:"Dataset,omitnil,omitempty" name:"Dataset"`

	// 创建者
	Creator *UserBriefInfo `json:"Creator,omitnil,omitempty" name:"Creator"`

	// 负责人
	AdministratorList []*UserBriefInfo `json:"AdministratorList,omitnil,omitempty" name:"AdministratorList"`

	// 备注
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 评测集标签
	KeywordList []*string `json:"KeywordList,omitnil,omitempty" name:"KeywordList"`

	// 更新时间
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// 创建时间
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 来源
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`

	// 资源说明，示例：推荐 CPU 4核、内存 8G
	ResourceRemark *string `json:"ResourceRemark,omitnil,omitempty" name:"ResourceRemark"`

	// 类型
	Category *string `json:"Category,omitnil,omitempty" name:"Category"`

	// 用于记录性能评测的评测项中用户关注的指标
	PerformanceEvaluationMetricNameList []*MetricIntro `json:"PerformanceEvaluationMetricNameList,omitnil,omitempty" name:"PerformanceEvaluationMetricNameList"`

	// 数据集就绪状态；CLS 日志数据回放评测项创建后，日志数据在后台异步拉取，本字段反映拉取进度 "PULLING": 数据集拉取中（尚未就绪） "READY":   数据集已就绪 "FAILED":  数据集拉取失败
	DatasetStatus *string `json:"DatasetStatus,omitnil,omitempty" name:"DatasetStatus"`

	// DatasetStatus 为 `FAILED` 时的失败原因
	DatasetFailureReason *string `json:"DatasetFailureReason,omitnil,omitempty" name:"DatasetFailureReason"`
}

type EvaluationSetBaseline struct {
	// 评测项ID
	EvaluationSetId *string `json:"EvaluationSetId,omitnil,omitempty" name:"EvaluationSetId"`

	// 评测项名称，不超过60个字符，仅支持中英文、数字、下划线、短横、英文句号和空格，只能以中英文、数字开头
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 基线指标列表，至少1个元素；每个元素的名称不重复，且名称集合等于对应评测项的Dataset.MetricNames
	BaselineMetricList []*BaselineMetric `json:"BaselineMetricList,omitnil,omitempty" name:"BaselineMetricList"`

	// 压测配置名称，取 PerformanceEvaluationConfig.Name 性能基线用于区分同一评测项下的多组压测配置，例如“并发10-短文本”和“并发50-长文本” 【后端校验】1. Category 为 EFFICIENCY 以外的基线必须为空; 2. 历史性能基线为空时按空配置参与对比
	ConfigName *string `json:"ConfigName,omitnil,omitempty" name:"ConfigName"`
}

type EvaluationSetReference struct {
	// 评测项ID
	EvaluationSetId *string `json:"EvaluationSetId,omitnil,omitempty" name:"EvaluationSetId"`

	// 针对评测项进行了修改的部分
	Dataset *SimpleCFSConfig `json:"Dataset,omitnil,omitempty" name:"Dataset"`

	// 评测项来源
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`
}

type EvaluationStoppingCondition struct {
	// 最大并发数，达到后停止（容量探测模式下生效）
	MaxConcurrency *int64 `json:"MaxConcurrency,omitnil,omitempty" name:"MaxConcurrency"`

	// 最大运行时长（秒），达到后停止
	MaxDurationInSeconds *int64 `json:"MaxDurationInSeconds,omitnil,omitempty" name:"MaxDurationInSeconds"`

	// 最大失败率（0~1），达到后停止，例如 0.1 表示 10%
	MaxFailureRate *float64 `json:"MaxFailureRate,omitnil,omitempty" name:"MaxFailureRate"`

	// token 最低生成速度，单位为 token/s，达到后停止
	MinOutputThroughput *float64 `json:"MinOutputThroughput,omitnil,omitempty" name:"MinOutputThroughput"`

	// 其他终止条件列表，采用 key-value 结构，满足任一条件即触发停止
	// 注意：此字段可能返回 null，表示取不到有效值。
	Conditions []*StoppingConditionItem `json:"Conditions,omitnil,omitempty" name:"Conditions"`
}

type EvaluationSummary struct {
	// 任务id
	// 注意：此字段可能返回 null，表示取不到有效值。
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 评测类型
	// 注意：此字段可能返回 null，表示取不到有效值。
	EvaluationType *string `json:"EvaluationType,omitnil,omitempty" name:"EvaluationType"`

	// 创建时间
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 客观评测指标
	// 注意：此字段可能返回 null，表示取不到有效值。
	ObjectiveMetrics []*ObjectiveMetric `json:"ObjectiveMetrics,omitnil,omitempty" name:"ObjectiveMetrics"`

	// 主观评测指标
	// 注意：此字段可能返回 null，表示取不到有效值。
	SubjectiveMetrics []*SubjectiveMetric `json:"SubjectiveMetrics,omitnil,omitempty" name:"SubjectiveMetrics"`

	// 评测名称
	// 注意：此字段可能返回 null，表示取不到有效值。
	TaskName *string `json:"TaskName,omitnil,omitempty" name:"TaskName"`
}

type EvaluationTaskStatistics struct {
	// 权限范围内的逻辑任务总数
	TotalTaskCount *int64 `json:"TotalTaskCount,omitnil,omitempty" name:"TotalTaskCount"`

	// latest execution 状态为 COMPLETED 的逻辑任务数
	CompletedTaskCount *int64 `json:"CompletedTaskCount,omitnil,omitempty" name:"CompletedTaskCount"`

	// latest execution 状态为 EVALUATING 的逻辑任务数
	EvaluatingTaskCount *int64 `json:"EvaluatingTaskCount,omitnil,omitempty" name:"EvaluatingTaskCount"`

	// latest execution 由评测模板创建的逻辑任务数
	TemplateTaskCount *int64 `json:"TemplateTaskCount,omitnil,omitempty" name:"TemplateTaskCount"`
}

type EvaluationTemplate struct {
	// <p>评测模板ID</p>
	EvaluationTemplateId *string `json:"EvaluationTemplateId,omitnil,omitempty" name:"EvaluationTemplateId"`

	// <p>类型：CAPABILITY(功能)、EFFICIENCY(性能)、QUALITY(效果)</p>
	Category *string `json:"Category,omitnil,omitempty" name:"Category"`

	// <p>评测模板名称，不超过60个字符，仅支持中英文、数字、下划线、短横、英文句号和空格，只能以中英文、数字开头</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>【入参】评测模板对评测集的引用，以及独立出来可修改的部分</p>
	EvaluationSetReferenceList []*EvaluationSetReference `json:"EvaluationSetReferenceList,omitnil,omitempty" name:"EvaluationSetReferenceList"`

	// <p>【出参】评测项列表</p>
	EvaluationSetList []*EvaluationSet `json:"EvaluationSetList,omitnil,omitempty" name:"EvaluationSetList"`

	// <p>创建者信息</p>
	Creator *UserBriefInfo `json:"Creator,omitnil,omitempty" name:"Creator"`

	// <p>负责人列表</p>
	AdministratorList []*UserBriefInfo `json:"AdministratorList,omitnil,omitempty" name:"AdministratorList"`

	// <p>备注，最大长度512</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>更新时间</p>
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// <p>重复运行次数</p>
	Repetition *uint64 `json:"Repetition,omitnil,omitempty" name:"Repetition"`

	// <p>创建时间</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>评测配置</p>
	PerformanceEvaluationConfigList []*PerformanceEvaluationConfig `json:"PerformanceEvaluationConfigList,omitnil,omitempty" name:"PerformanceEvaluationConfigList"`

	// <p>评测使用资源</p>
	JobResource *EvaluationResource `json:"JobResource,omitnil,omitempty" name:"JobResource"`
}

type Event struct {
	// 事件的id
	// 注意：此字段可能返回 null，表示取不到有效值。
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// 事件的具体信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	Message *string `json:"Message,omitnil,omitempty" name:"Message"`

	// 事件第一次发生的时间
	// 注意：此字段可能返回 null，表示取不到有效值。
	FirstTimestamp *string `json:"FirstTimestamp,omitnil,omitempty" name:"FirstTimestamp"`

	// 事件最后一次发生的时间
	// 注意：此字段可能返回 null，表示取不到有效值。
	LastTimestamp *string `json:"LastTimestamp,omitnil,omitempty" name:"LastTimestamp"`

	// 事件发生的次数
	// 注意：此字段可能返回 null，表示取不到有效值。
	Count *uint64 `json:"Count,omitnil,omitempty" name:"Count"`

	// 事件的类型
	// 注意：此字段可能返回 null，表示取不到有效值。
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 事件关联的资源的类型
	// 注意：此字段可能返回 null，表示取不到有效值。
	ResourceKind *string `json:"ResourceKind,omitnil,omitempty" name:"ResourceKind"`

	// 事件关联的资源的名字
	// 注意：此字段可能返回 null，表示取不到有效值。
	ResourceName *string `json:"ResourceName,omitnil,omitempty" name:"ResourceName"`
}

type ExecAction struct {
	// 执行命令列表
	Command []*string `json:"Command,omitnil,omitempty" name:"Command"`
}

type ExecutionRecord struct {
	// 执行记录 ID（execution id）；切换详情及调用具体能力时使用
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 逻辑任务内的执行序号，从 1 开始
	ExecutionSeq *int64 `json:"ExecutionSeq,omitnil,omitempty" name:"ExecutionSeq"`

	// 本次执行创建/启动时间，RFC3339
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 本次执行进入终态的时间，RFC3339；未终态时为空
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 本次执行状态，枚举值与同类型列表项 Status 一致
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// 是否为该逻辑任务下最新 execution（冗余展示字段）
	IsLatest *bool `json:"IsLatest,omitnil,omitempty" name:"IsLatest"`
}

type ExposeNetworkConfig struct {
	// ssh配置
	SSHConfig *SSHConfig `json:"SSHConfig,omitnil,omitempty" name:"SSHConfig"`

	// 容器端口暴露到公网配置
	ExposePortConfig *ExposePortConfig `json:"ExposePortConfig,omitnil,omitempty" name:"ExposePortConfig"`
}

type ExposePortConfig struct {
	// <p>是否开启暴露容器服务端口</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Enable *bool `json:"Enable,omitnil,omitempty" name:"Enable"`

	// <p>vpc id</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// <p>clb id</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ClbId *string `json:"ClbId,omitnil,omitempty" name:"ClbId"`

	// <p>clb domain</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ClbHost *string `json:"ClbHost,omitnil,omitempty" name:"ClbHost"`

	// <p>单条暴露端口信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	PortElements []*PortElement `json:"PortElements,omitnil,omitempty" name:"PortElements"`
}

type ExternalNode struct {
	// <p>节点ip</p>
	Ip *string `json:"Ip,omitnil,omitempty" name:"Ip"`

	// <p>ssh登录端口号</p>
	Port *string `json:"Port,omitnil,omitempty" name:"Port"`

	// <p>ssh登录用户名</p>
	User *string `json:"User,omitnil,omitempty" name:"User"`

	// <p>ssh登录用户密码</p>
	Password *string `json:"Password,omitnil,omitempty" name:"Password"`

	// <p>kms加密秘钥ID</p>
	KeyId *string `json:"KeyId,omitnil,omitempty" name:"KeyId"`

	// <p>节点名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>异构加速器类型，可选值NVIDIA、AMD、DCU、XPU、ZIXIAO等</p>
	AcceleratorType *string `json:"AcceleratorType,omitnil,omitempty" name:"AcceleratorType"`

	// <p>节点是否开启大页(目前仅服务内网版)</p><p>默认值：false</p>
	EnableHugePages *bool `json:"EnableHugePages,omitnil,omitempty" name:"EnableHugePages"`
}

type FailResource struct {
	// 资源组节点id
	// 注意：此字段可能返回 null，表示取不到有效值。
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// 失败原因
	// 注意：此字段可能返回 null，表示取不到有效值。
	FailMsg *string `json:"FailMsg,omitnil,omitempty" name:"FailMsg"`
}

type FailedPostpaidSWInstance struct {
	// CVM节点ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	CVMInstanceId *string `json:"CVMInstanceId,omitnil,omitempty" name:"CVMInstanceId"`

	// 纳管失败原因
	// 注意：此字段可能返回 null，表示取不到有效值。
	FailedErrorMessage *string `json:"FailedErrorMessage,omitnil,omitempty" name:"FailedErrorMessage"`
}

type Filter struct {
	// <p>过滤字段名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>过滤字段取值</p>
	Values []*string `json:"Values,omitnil,omitempty" name:"Values"`

	// <p>是否开启反向查询</p>
	Negative *bool `json:"Negative,omitnil,omitempty" name:"Negative"`

	// <p>是否开启模糊匹配</p>
	Fuzzy *bool `json:"Fuzzy,omitnil,omitempty" name:"Fuzzy"`
}

type GatewayConfig struct {
	// 网关类型
	GatewayType *string `json:"GatewayType,omitnil,omitempty" name:"GatewayType"`

	// 网关调度算法：轮询、一致性哈希等
	SchedulingAlgorithm *string `json:"SchedulingAlgorithm,omitnil,omitempty" name:"SchedulingAlgorithm"`

	// 一致性哈希使用的Header字段名
	HashHeaderKey *string `json:"HashHeaderKey,omitnil,omitempty" name:"HashHeaderKey"`
}

type GooseFS struct {
	// <p>goosefs实例id</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>GooseFS类型，包括GooseFS和GooseFSx</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>GooseFSx实例需要挂载的路径</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`

	// <p>GooseFS命名空间</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	NameSpace *string `json:"NameSpace,omitnil,omitempty" name:"NameSpace"`

	// <p>客户端的挂载参数，逗号分隔的参数名</p>
	MountOptions *string `json:"MountOptions,omitnil,omitempty" name:"MountOptions"`

	// <p>GooseFS FUSE，支持用户自定义配置，输入格式为“空格”分隔的参数名</p>
	FuseOptions *string `json:"FuseOptions,omitnil,omitempty" name:"FuseOptions"`
}

type GooseFSx struct {
	// <p>goosefsx实例id</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>GooseFSx实例需要挂载的路径</p>
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`
}

type GpuDetail struct {
	// GPU 显卡类型；枚举值: V100 A100 T4
	// 注意：此字段可能返回 null，表示取不到有效值。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// GPU 显卡数；单位为1/100卡，比如100代表1卡
	// 注意：此字段可能返回 null，表示取不到有效值。
	Value *uint64 `json:"Value,omitnil,omitempty" name:"Value"`
}

type GroupResource struct {
	// CPU核数; 单位为1/1000核，比如100表示0.1核
	Cpu *uint64 `json:"Cpu,omitnil,omitempty" name:"Cpu"`

	// 内存；单位为MB
	Memory *uint64 `json:"Memory,omitnil,omitempty" name:"Memory"`

	// 总卡数；GPUDetail 显卡数之和；单位为1/100卡，比如100代表1卡
	// 注意：此字段可能返回 null，表示取不到有效值。
	Gpu *uint64 `json:"Gpu,omitnil,omitempty" name:"Gpu"`

	// Gpu详情
	// 注意：此字段可能返回 null，表示取不到有效值。
	GpuDetailSet []*GpuDetail `json:"GpuDetailSet,omitnil,omitempty" name:"GpuDetailSet"`
}

type HDFSConfig struct {
	// 集群实例ID,实例ID形如: emr-xxxxxxxx
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// 路径
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`
}

type HTTPGetAction struct {
	// http 路径
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`

	// 调用端口
	Port *int64 `json:"Port,omitnil,omitempty" name:"Port"`
}

type HealthProbe struct {
	// 存活探针
	LivenessProbe *Probe `json:"LivenessProbe,omitnil,omitempty" name:"LivenessProbe"`

	// 就绪探针
	ReadinessProbe *Probe `json:"ReadinessProbe,omitnil,omitempty" name:"ReadinessProbe"`

	// 启动探针
	StartupProbe *Probe `json:"StartupProbe,omitnil,omitempty" name:"StartupProbe"`
}

type HorizontalPodAutoscaler struct {
	// 最小实例数
	// 注意：此字段可能返回 null，表示取不到有效值。
	MinReplicas *int64 `json:"MinReplicas,omitnil,omitempty" name:"MinReplicas"`

	// 最大实例数
	// 注意：此字段可能返回 null，表示取不到有效值。
	MaxReplicas *int64 `json:"MaxReplicas,omitnil,omitempty" name:"MaxReplicas"`

	// 支持：
	// "gpu-util": GPU利用率。范围{10, 100}      "cpu-util": CPU利用率。范围{10, 100}	      "memory-util": 内存利用率。范围{10, 100}      "service-qps": 单个实例QPS值。范围{1, 5000}
	// "concurrency-util":单个实例请求数量值。范围{1,100000}
	// 注意：此字段可能返回 null，表示取不到有效值。
	HpaMetrics []*Option `json:"HpaMetrics,omitnil,omitempty" name:"HpaMetrics"`

	// 扩容观察期，单位秒
	ScaleUpStabilizationWindowSeconds *int64 `json:"ScaleUpStabilizationWindowSeconds,omitnil,omitempty" name:"ScaleUpStabilizationWindowSeconds"`

	// 缩容观察期，单位秒
	ScaleDownStabilizationWindowSeconds *int64 `json:"ScaleDownStabilizationWindowSeconds,omitnil,omitempty" name:"ScaleDownStabilizationWindowSeconds"`
}

type HostPath struct {
	// 需要挂载的主机路径
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`
}

type HyperParameter struct {
	// 最大nnz数
	// 注意：此字段可能返回 null，表示取不到有效值。
	MaxNNZ *string `json:"MaxNNZ,omitnil,omitempty" name:"MaxNNZ"`

	// slot数
	// 注意：此字段可能返回 null，表示取不到有效值。
	SlotNum *string `json:"SlotNum,omitnil,omitempty" name:"SlotNum"`

	// gpu cache 使用率
	// 注意：此字段可能返回 null，表示取不到有效值。
	CpuCachePercentage *string `json:"CpuCachePercentage,omitnil,omitempty" name:"CpuCachePercentage"`

	// cpu cache 使用率
	// 注意：此字段可能返回 null，表示取不到有效值。
	GpuCachePercentage *string `json:"GpuCachePercentage,omitnil,omitempty" name:"GpuCachePercentage"`

	// 是否开启分布式模式(true/false)
	// 注意：此字段可能返回 null，表示取不到有效值。
	EnableDistributed *string `json:"EnableDistributed,omitnil,omitempty" name:"EnableDistributed"`

	// TORCH_SCRIPT、MMDETECTION、DETECTRON2、HUGGINGFACE格式在进行优化时切分子图的最小算子数目，一般无需进行改动，默认为3
	// 注意：此字段可能返回 null，表示取不到有效值。
	MinBlockSizePt *string `json:"MinBlockSizePt,omitnil,omitempty" name:"MinBlockSizePt"`

	// FROZEN_GRAPH、SAVED_MODEL格式在进行优化时切分子图的最小算子数目，一般无需进行改动，默认为10
	// 注意：此字段可能返回 null，表示取不到有效值。
	MinBlockSizeTf *string `json:"MinBlockSizeTf,omitnil,omitempty" name:"MinBlockSizeTf"`

	// Stable Diffusion 模型优化参数
	// 注意：此字段可能返回 null，表示取不到有效值。
	PipelineArgs *string `json:"PipelineArgs,omitnil,omitempty" name:"PipelineArgs"`

	// Stable Diffusion 模型优化参数，控制Lora模型的影响效果
	// 注意：此字段可能返回 null，表示取不到有效值。
	LoraScale *string `json:"LoraScale,omitnil,omitempty" name:"LoraScale"`
}

type ImageFIlter struct {
	// 过滤字段名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 过滤值
	Values []*string `json:"Values,omitnil,omitempty" name:"Values"`

	// 是否反选
	Negative *bool `json:"Negative,omitnil,omitempty" name:"Negative"`
}

type ImageInfo struct {
	// <p>镜像类型：TCR为腾讯云TCR镜像; CCR为腾讯云TCR个人版镜像，PreSet为平台预置镜像，CUSTOM为第三方自定义镜像</p>
	ImageType *string `json:"ImageType,omitnil,omitempty" name:"ImageType"`

	// <p>镜像地址</p>
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// <p>TCR镜像对应的地域</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RegistryRegion *string `json:"RegistryRegion,omitnil,omitempty" name:"RegistryRegion"`

	// <p>TCR镜像对应的实例id</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RegistryId *string `json:"RegistryId,omitnil,omitempty" name:"RegistryId"`

	// <p>是否允许导出全部内容</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AllowSaveAllContent *bool `json:"AllowSaveAllContent,omitnil,omitempty" name:"AllowSaveAllContent"`

	// <p>镜像名称</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ImageName *string `json:"ImageName,omitnil,omitempty" name:"ImageName"`

	// <p>是否支持数据构建</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SupportDataPipeline *bool `json:"SupportDataPipeline,omitnil,omitempty" name:"SupportDataPipeline"`

	// <p>镜像仓库用户名密码信息(仅当ImageType为CUSTOM第三方镜像的时候需要)</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ImageSecret *ImageSecret `json:"ImageSecret,omitnil,omitempty" name:"ImageSecret"`

	// <p>镜像ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ImageId *string `json:"ImageId,omitnil,omitempty" name:"ImageId"`
}

type ImageSecret struct {
	// 用于加密密码的KMS公钥ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	KeyId *string `json:"KeyId,omitnil,omitempty" name:"KeyId"`

	// 用户名
	// 注意：此字段可能返回 null，表示取不到有效值。
	Username *string `json:"Username,omitnil,omitempty" name:"Username"`

	// 密码,base64编码； 当keyId不为空时，密码是加密后的
	// 注意：此字段可能返回 null，表示取不到有效值。
	Password *string `json:"Password,omitnil,omitempty" name:"Password"`

	// 用户凭据ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	SecretId *string `json:"SecretId,omitnil,omitempty" name:"SecretId"`
}

type ImageUrl struct {
	// 图片url
	Url *string `json:"Url,omitnil,omitempty" name:"Url"`
}

type InferCodeInfo struct {
	// 推理代码所在的cos详情
	// 注意：此字段可能返回 null，表示取不到有效值。
	CosPathInfo *CosPathInfo `json:"CosPathInfo,omitnil,omitempty" name:"CosPathInfo"`
}

type InferGatewayCallInfo struct {
	// 内网http调用地址
	// 注意：此字段可能返回 null，表示取不到有效值。
	VpcHttpAddr *string `json:"VpcHttpAddr,omitnil,omitempty" name:"VpcHttpAddr"`

	// 内网https调用地址
	// 注意：此字段可能返回 null，表示取不到有效值。
	VpcHttpsAddr *string `json:"VpcHttpsAddr,omitnil,omitempty" name:"VpcHttpsAddr"`

	// 内网grpc调用地址
	// 注意：此字段可能返回 null，表示取不到有效值。
	VpcGrpcTlsAddr *string `json:"VpcGrpcTlsAddr,omitnil,omitempty" name:"VpcGrpcTlsAddr"`

	// 可访问的vpcid
	// 注意：此字段可能返回 null，表示取不到有效值。
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// 后端ip对应的子网
	// 注意：此字段可能返回 null，表示取不到有效值。
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`
}

type InferTemplate struct {
	// 模板ID
	InferTemplateId *string `json:"InferTemplateId,omitnil,omitempty" name:"InferTemplateId"`

	// 模板镜像
	InferTemplateImage *string `json:"InferTemplateImage,omitnil,omitempty" name:"InferTemplateImage"`
}

type InferTemplateGroup struct {
	// 算法框架
	// 注意：此字段可能返回 null，表示取不到有效值。
	Framework *string `json:"Framework,omitnil,omitempty" name:"Framework"`

	// 版本号
	// 注意：此字段可能返回 null，表示取不到有效值。
	FrameworkVersion *string `json:"FrameworkVersion,omitnil,omitempty" name:"FrameworkVersion"`

	// 支持的训练框架集合
	// 注意：此字段可能返回 null，表示取不到有效值。
	Groups []*string `json:"Groups,omitnil,omitempty" name:"Groups"`

	// 镜像模板参数列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	InferTemplates []*InferTemplate `json:"InferTemplates,omitnil,omitempty" name:"InferTemplates"`
}

type InferredResultsAsModel struct {
	// 包含推理结果的评测集名称
	RelatedDatasetNames []*string `json:"RelatedDatasetNames,omitnil,omitempty" name:"RelatedDatasetNames"`
}

type IngressPrivateLinkInfo struct {
	// 用户VpcId
	// 注意：此字段可能返回 null，表示取不到有效值。
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// 用户子网ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`

	// 内网http调用地址
	// 注意：此字段可能返回 null，表示取不到有效值。
	InnerHttpAddr []*string `json:"InnerHttpAddr,omitnil,omitempty" name:"InnerHttpAddr"`

	// 内网https调用地址
	// 注意：此字段可能返回 null，表示取不到有效值。
	InnerHttpsAddr []*string `json:"InnerHttpsAddr,omitnil,omitempty" name:"InnerHttpsAddr"`

	// 私有连接状态
	// 注意：此字段可能返回 null，表示取不到有效值。
	State *string `json:"State,omitnil,omitempty" name:"State"`
}

type Instance struct {
	// <p>资源组节点id</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>节点已用资源</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	UsedResource *ResourceInfo `json:"UsedResource,omitnil,omitempty" name:"UsedResource"`

	// <p>节点总资源</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TotalResource *ResourceInfo `json:"TotalResource,omitnil,omitempty" name:"TotalResource"`

	// <p>节点状态<br>注意：此字段为枚举值<br>说明:<br>DEPLOYING: 部署中<br>RUNNING: 运行中<br>DEPLOY_FAILED: 部署失败<br>RELEASING 释放中<br>RELEASED：已释放<br>EXCEPTION：异常<br>DEBT_OR_EXPIRED: 欠费过期</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	InstanceStatus *string `json:"InstanceStatus,omitnil,omitempty" name:"InstanceStatus"`

	// <p>创建人</p>
	SubUin *string `json:"SubUin,omitnil,omitempty" name:"SubUin"`

	// <p>创建时间:<br>注意：北京时间，比如: 2021-12-01 12:00:00</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>到期时间<br>注意：北京时间，比如：2021-12-11 12:00:00</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ExpireTime *string `json:"ExpireTime,omitnil,omitempty" name:"ExpireTime"`

	// <p>自动续费标识<br>注意：此字段为枚举值<br>说明：<br>NOTIFY_AND_MANUAL_RENEW：手动续费(取消自动续费)且到期通知<br>NOTIFY_AND_AUTO_RENEW：自动续费且到期通知<br>DISABLE_NOTIFY_AND_MANUAL_RENEW：手动续费(取消自动续费)且到期不通知</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AutoRenewFlag *string `json:"AutoRenewFlag,omitnil,omitempty" name:"AutoRenewFlag"`

	// <p>计费项ID</p>
	SpecId *string `json:"SpecId,omitnil,omitempty" name:"SpecId"`

	// <p>计费项别名</p>
	SpecAlias *string `json:"SpecAlias,omitnil,omitempty" name:"SpecAlias"`

	// <p>计费项特性列表</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SpecFeatures []*string `json:"SpecFeatures,omitnil,omitempty" name:"SpecFeatures"`

	// <p>纳管cvmid</p>
	CvmInstanceId *string `json:"CvmInstanceId,omitnil,omitempty" name:"CvmInstanceId"`

	// <p>部署失败错误码</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ErrCode *string `json:"ErrCode,omitnil,omitempty" name:"ErrCode"`

	// <p>部署失败错误信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ErrMsg *string `json:"ErrMsg,omitnil,omitempty" name:"ErrMsg"`

	// <p>节点可用资源</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AvailableResource *ResourceInfo `json:"AvailableResource,omitnil,omitempty" name:"AvailableResource"`

	// <p>资源组节点的IP</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	InstanceIP *string `json:"InstanceIP,omitnil,omitempty" name:"InstanceIP"`

	// <p>资源组节点的名称</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	InstanceName *string `json:"InstanceName,omitnil,omitempty" name:"InstanceName"`

	// <p>cvm机型</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CvmInstanceType *string `json:"CvmInstanceType,omitnil,omitempty" name:"CvmInstanceType"`

	// <p>是否自动续买</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AutoRenew *bool `json:"AutoRenew,omitnil,omitempty" name:"AutoRenew"`

	// <p>是否被隔离</p>
	Isolated *bool `json:"Isolated,omitnil,omitempty" name:"Isolated"`

	// <p>维修任务信息</p>
	RepairTaskInfo *RepairTaskInfo `json:"RepairTaskInfo,omitnil,omitempty" name:"RepairTaskInfo"`

	// <p>节点可用区名称</p>
	ZoneName *string `json:"ZoneName,omitnil,omitempty" name:"ZoneName"`
}

type InstanceMarketOptions struct {
	// 竞价市场选项
	SpotOptions *SpotOptions `json:"SpotOptions,omitnil,omitempty" name:"SpotOptions"`

	// 市场类型
	MarketType *string `json:"MarketType,omitnil,omitempty" name:"MarketType"`
}

type InstanceStatusStatistic struct {
	// 节点状态
	// 注意：枚举值
	// RUNNING (运行中)
	// DEPLOYING （部署中）
	// DEPLOY_FAILED （部署失败）
	// RELEASED （已经释放）
	// EXCEPTION （异常）
	// RELEASING （释放中）
	// 注意：此字段可能返回 null，表示取不到有效值。
	InstanceStatus *string `json:"InstanceStatus,omitnil,omitempty" name:"InstanceStatus"`

	// 此状态节点总数
	// 注意：此字段可能返回 null，表示取不到有效值。
	Count *uint64 `json:"Count,omitnil,omitempty" name:"Count"`
}

type InternetAccessible struct {
	// <p>计费类型</p>
	InternetChargeType *string `json:"InternetChargeType,omitnil,omitempty" name:"InternetChargeType"`

	// <p>带宽</p>
	InternetMaxBandwidthOut *int64 `json:"InternetMaxBandwidthOut,omitnil,omitempty" name:"InternetMaxBandwidthOut"`

	// <p>是否已指定公网ip</p>
	PublicIpAssigned *bool `json:"PublicIpAssigned,omitnil,omitempty" name:"PublicIpAssigned"`

	// <p>带宽包</p>
	BandwidthPackageId *string `json:"BandwidthPackageId,omitnil,omitempty" name:"BandwidthPackageId"`

	// <p>网络提供方</p>
	InternetServiceProvider *string `json:"InternetServiceProvider,omitnil,omitempty" name:"InternetServiceProvider"`
}

type IntranetCallInfo struct {
	// 私有连接通道信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	IngressPrivateLinkInfo *IngressPrivateLinkInfo `json:"IngressPrivateLinkInfo,omitnil,omitempty" name:"IngressPrivateLinkInfo"`

	// 共享弹性网卡信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	ServiceEIPInfo []*ServiceEIPInfo `json:"ServiceEIPInfo,omitnil,omitempty" name:"ServiceEIPInfo"`

	// 默认内网调用信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	DefaultInnerCallInfos []*DefaultInnerCallInfo `json:"DefaultInnerCallInfos,omitnil,omitempty" name:"DefaultInnerCallInfos"`

	// 私有连接信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	PrivateLinkInfos []*PrivateLinkInfo `json:"PrivateLinkInfos,omitnil,omitempty" name:"PrivateLinkInfos"`

	// 基于新网关的私有连接信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	PrivateLinkInfosV2 []*PrivateLinkInfo `json:"PrivateLinkInfosV2,omitnil,omitempty" name:"PrivateLinkInfosV2"`
}

type IsaacSimConfig struct {
	// <p>是否启用</p>
	Enable *bool `json:"Enable,omitnil,omitempty" name:"Enable"`

	// <p>访问方式：BROWSER（浏览器访问）/ STREAMING（串流访问）</p>
	AccessType *string `json:"AccessType,omitnil,omitempty" name:"AccessType"`
}

type JobBrief struct {
	// <p>任务ID</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>任务名称</p>
	TaskName *string `json:"TaskName,omitnil,omitempty" name:"TaskName"`

	// <p>任务类型</p>
	TaskType *string `json:"TaskType,omitnil,omitempty" name:"TaskType"`

	// <p>任务状态</p>
	TaskStatus *string `json:"TaskStatus,omitnil,omitempty" name:"TaskStatus"`

	// <p>任务创建者子账号UIN</p>
	SubUin *string `json:"SubUin,omitnil,omitempty" name:"SubUin"`

	// <p>任务创建者子账号名称</p>
	SubUinName *string `json:"SubUinName,omitnil,omitempty" name:"SubUinName"`

	// <p>启动时间</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>任务占用的资源信息</p>
	TaskResourceInfos []*TaskResourceInfo `json:"TaskResourceInfos,omitnil,omitempty" name:"TaskResourceInfos"`

	// <p>任务调度到的节点信息</p>
	InstanceSet []*ResourceInstanceInfo `json:"InstanceSet,omitnil,omitempty" name:"InstanceSet"`

	// <p>任务启动的Pod名</p>
	PodNames []*string `json:"PodNames,omitnil,omitempty" name:"PodNames"`
}

type JudgeModel struct {
	// 裁判模型名
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 裁判模型API来源：
	// MS：在线服务
	// URL：第三方URL
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`

	// 在线服务调用信息
	ModelServiceAPIInfo *ModelServiceAPIInfo `json:"ModelServiceAPIInfo,omitnil,omitempty" name:"ModelServiceAPIInfo"`

	// 第三方URL调用信息
	ThirdPartyAPIInfo *ThirdPartyAPIInfo `json:"ThirdPartyAPIInfo,omitnil,omitempty" name:"ThirdPartyAPIInfo"`

	// 裁判模型的调用参数，JSON
	GenerationParams *string `json:"GenerationParams,omitnil,omitempty" name:"GenerationParams"`

	// 裁判模型打分模板内容
	JudgeTemplateContent *string `json:"JudgeTemplateContent,omitnil,omitempty" name:"JudgeTemplateContent"`

	// 调用裁判员模型的SystemPrompt
	SystemPrompt *string `json:"SystemPrompt,omitnil,omitempty" name:"SystemPrompt"`

	// 如果用户从页面创建，本字段记录了打分模板是从哪个内置/自定义打分模板创建的
	TemplateId *string `json:"TemplateId,omitnil,omitempty" name:"TemplateId"`
}

type JudgeModelDetail struct {
	// Prompt输入
	Prompt *string `json:"Prompt,omitnil,omitempty" name:"Prompt"`

	// 对应需求单区域3节点1的“模型评价”
	Response *string `json:"Response,omitnil,omitempty" name:"Response"`

	// 错误信息
	Error *string `json:"Error,omitnil,omitempty" name:"Error"`

	// 裁判模型名称
	JudgeName *string `json:"JudgeName,omitnil,omitempty" name:"JudgeName"`
}

type JudgeTemplateHint struct {
	// 提示字段
	Hint *string `json:"Hint,omitnil,omitempty" name:"Hint"`

	// 提示描述
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`
}

type JudgeTemplateInfo struct {
	// 名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 打分模板ID
	TemplateId *string `json:"TemplateId,omitnil,omitempty" name:"TemplateId"`

	// 模板类型
	NodeType *string `json:"NodeType,omitnil,omitempty" name:"NodeType"`

	// 模板内容
	Content *string `json:"Content,omitnil,omitempty" name:"Content"`
}

type JudgedDetail struct {
	// 待评测模型的输入，JSON字符串。例如：
	// ```json
	// {
	//       "messages":[
	//            {"role":"system","content":"xxx"},
	//            {"role":"user","content":"1+1=?"},
	//            {"role":"assistant","content":"2"},
	//            {"role":"user","content":"1+2=?"},
	//            {"role":"assistant","content":"3"}],
	//       "seed":123
	// }
	// ```
	Request *string `json:"Request,omitnil,omitempty" name:"Request"`

	// 裁判模型打分详情
	PipelineDetailedResults *PipelineDetailedResults `json:"PipelineDetailedResults,omitnil,omitempty" name:"PipelineDetailedResults"`

	// 待评测模型的回答，JSON字符串列表
	Responses []*string `json:"Responses,omitnil,omitempty" name:"Responses"`
}

type JudgedMetric struct {
	// <p>指标名</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>指标值</p>
	Value *float64 `json:"Value,omitnil,omitempty" name:"Value"`

	// <p>值是否无效</p>
	IsInvalid *bool `json:"IsInvalid,omitnil,omitempty" name:"IsInvalid"`

	// <p>单位</p>
	Unit *string `json:"Unit,omitnil,omitempty" name:"Unit"`
}

type JudgedMetricAndWeight struct {
	// 模型在该数据集下的一个评测指标
	Metric *JudgedMetric `json:"Metric,omitnil,omitempty" name:"Metric"`

	// 该指标的权重
	Weight *float64 `json:"Weight,omitnil,omitempty" name:"Weight"`
}

type LabelValue struct {
	// 标签名称
	LabelName *string `json:"LabelName,omitnil,omitempty" name:"LabelName"`

	// 标签的颜色
	LabelColor *string `json:"LabelColor,omitnil,omitempty" name:"LabelColor"`
}

type LocalDisk struct {
	// 节点ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 本地路径
	// 注意：此字段可能返回 null，表示取不到有效值。
	LocalPath *string `json:"LocalPath,omitnil,omitempty" name:"LocalPath"`
}

type LocalDiskType struct {
	// 本地磁盘类型。
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 本地磁盘属性。
	PartitionType *string `json:"PartitionType,omitnil,omitempty" name:"PartitionType"`

	// 本地磁盘最小值。
	MinSize *int64 `json:"MinSize,omitnil,omitempty" name:"MinSize"`

	// 本地磁盘最大值。
	MaxSize *int64 `json:"MaxSize,omitnil,omitempty" name:"MaxSize"`

	// 购买时本地盘是否为必选。取值范围：<br><li>REQUIRED：表示必选</li><li>OPTIONAL：表示可选。</li>
	RequiredLength *string `json:"RequiredLength,omitnil,omitempty" name:"RequiredLength"`

	// 购买时本地盘是否为必选。取值范围：<br><li>REQUIRED：表示必选</li><li>OPTIONAL：表示可选。</li>
	Required *string `json:"Required,omitnil,omitempty" name:"Required"`
}

type LogConfig struct {
	// 日志需要投递到cls的日志集
	// 注意：此字段可能返回 null，表示取不到有效值。
	LogsetId *string `json:"LogsetId,omitnil,omitempty" name:"LogsetId"`

	// 日志需要投递到cls的主题
	// 注意：此字段可能返回 null，表示取不到有效值。
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`
}

type LogIdentity struct {
	// <p>单条日志的ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>单条日志的内容</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Message *string `json:"Message,omitnil,omitempty" name:"Message"`

	// <p>这条日志对应的Pod名称</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	PodName *string `json:"PodName,omitnil,omitempty" name:"PodName"`

	// <p>日志的时间戳（RFC3339格式的时间字符串）</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Timestamp *string `json:"Timestamp,omitnil,omitempty" name:"Timestamp"`

	// <p>日志上报请求包的ID</p>
	PkgId *string `json:"PkgId,omitnil,omitempty" name:"PkgId"`

	// <p>请求包内日志的ID</p>
	PkgLogId *string `json:"PkgLogId,omitnil,omitempty" name:"PkgLogId"`
}

type LogParam struct {
	// 查询用字段
	// 注意：此字段可能返回 null，表示取不到有效值。
	Service *string `json:"Service,omitnil,omitempty" name:"Service"`

	// 查询用字段
	// 注意：此字段可能返回 null，表示取不到有效值。
	ServiceId *string `json:"ServiceId,omitnil,omitempty" name:"ServiceId"`

	// 查询用字段
	// 注意：此字段可能返回 null，表示取不到有效值。
	InstanceType *string `json:"InstanceType,omitnil,omitempty" name:"InstanceType"`

	// 查询用字段
	// 注意：此字段可能返回 null，表示取不到有效值。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 查询起始时间
	// 注意：此字段可能返回 null，表示取不到有效值。
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`
}

type LogPullConfig struct {
	// <p>拉取方式</p>
	PullMode *string `json:"PullMode,omitnil,omitempty" name:"PullMode"`

	// <p>跨账号拉取配置 【后端校验】 PullMode == <code>CROSS_ACCOUNT</code> 时必填</p>
	CrossAccountConfig *CrossAccountConfig `json:"CrossAccountConfig,omitnil,omitempty" name:"CrossAccountConfig"`

	// <p>日志时间范围起始，RFC3339 格式，如 <code>2026-04-01T10:00:00+08:00</code></p>
	LogStartTime *string `json:"LogStartTime,omitnil,omitempty" name:"LogStartTime"`

	// <p>日志时间范围结束，RFC3339 格式，如 <code>2026-04-01T11:00:00+08:00</code></p>
	LogEndTime *string `json:"LogEndTime,omitnil,omitempty" name:"LogEndTime"`

	// <p>筛选条件，JSON 格式的字符串，用于过滤需要拉取的日志</p>
	FilterQuery *string `json:"FilterQuery,omitnil,omitempty" name:"FilterQuery"`

	// <p>日志集 ID（CLS LogSet）</p>
	LogSetId *string `json:"LogSetId,omitnil,omitempty" name:"LogSetId"`

	// <p>日志主题 ID（CLS LogTopic）</p>
	LogTopicId *string `json:"LogTopicId,omitnil,omitempty" name:"LogTopicId"`

	// <p>拉取到的日志总条数</p>
	LogTotalNumber *string `json:"LogTotalNumber,omitnil,omitempty" name:"LogTotalNumber"`

	// <p>CLS 日志所在地域（如 &#39;ap-guangzhou&#39; 广州、&#39;ap-shanghai&#39; 上海）</p>
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`
}

type LogReplayConfig struct {
	// 预热比例，范围 [0, 1]，例如 0.1 表示用前 10% 的回放数据进行预热
	WarmupRatio *float64 `json:"WarmupRatio,omitnil,omitempty" name:"WarmupRatio"`

	// 回放模式 "BY_TIMESTAMP":  按时间戳回放，按日志原始时间间隔还原真实流量节奏 "BY_CONCURRENCY": 多并发回放，以固定并发回放日志请求 "BY_SESSION_ID": 按 session id 回放，按会话粒度组织并回放请求
	ReplayMode *string `json:"ReplayMode,omitnil,omitempty" name:"ReplayMode"`

	// 数据集中 session id 对应的字段名
	SessionIdField *string `json:"SessionIdField,omitnil,omitempty" name:"SessionIdField"`

	// 数据集中时间戳对应的字段名
	TimestampField *string `json:"TimestampField,omitnil,omitempty" name:"TimestampField"`

	// 数据集中请求体对应的字段名
	RequestBodyField *string `json:"RequestBodyField,omitnil,omitempty" name:"RequestBodyField"`

	// 并发上限
	MaxConcurrency *int64 `json:"MaxConcurrency,omitnil,omitempty" name:"MaxConcurrency"`

	// 终止条件
	StoppingCondition *EvaluationStoppingCondition `json:"StoppingCondition,omitnil,omitempty" name:"StoppingCondition"`

	// 动态控制并发的配置，JSON 格式的字符串 根据运行时指标动态调整并发，目前仅支持 ttft、tpm 两类指标，填写示例：{"ttft": 2.0, "tpm": 100000}
	DynamicConcurrencyControl *string `json:"DynamicConcurrencyControl,omitnil,omitempty" name:"DynamicConcurrencyControl"`
}

type MaterialInfo struct {
	// 存储类型
	// 注意：此字段可能返回 null，表示取不到有效值。
	StorageType *string `json:"StorageType,omitnil,omitempty" name:"StorageType"`

	// Cos存储信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	CosPathInfo *CosPathInfo `json:"CosPathInfo,omitnil,omitempty" name:"CosPathInfo"`

	// 物料名，支持Code、Model
	// 注意：此字段可能返回 null，表示取不到有效值。
	MaterialName *string `json:"MaterialName,omitnil,omitempty" name:"MaterialName"`

	// 物料类型，支持PreSet(预置)、 Custom(自定义)
	// 注意：此字段可能返回 null，表示取不到有效值。
	MaterialType *string `json:"MaterialType,omitnil,omitempty" name:"MaterialType"`

	// 训练任务挂载路径
	// 注意：此字段可能返回 null，表示取不到有效值。
	MountPath *string `json:"MountPath,omitnil,omitempty" name:"MountPath"`
}

type MemberInfo struct {
	// <p>超管成员列表</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SuperAdmins []*UserBriefInfo `json:"SuperAdmins,omitnil,omitempty" name:"SuperAdmins"`

	// <p>空间内管理员列表</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Admins []*UserBriefInfo `json:"Admins,omitnil,omitempty" name:"Admins"`
}

type Message struct {
	// 角色名。支持三个角色：system、user、assistant，其中system仅开头可出现一次，也可忽略。
	Role *string `json:"Role,omitnil,omitempty" name:"Role"`

	// 对话输入内容。
	Content *string `json:"Content,omitnil,omitempty" name:"Content"`

	// 多模态对话输入内容，Content与MultiModalContents两者只需要填写其中一个即可，当对话中包含多模态对话信息时，则填写本参数
	MultiModalContents []*MultiModalContent `json:"MultiModalContents,omitnil,omitempty" name:"MultiModalContents"`
}

type MetricConcurrencyConfig struct {
	// 指标名
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 选定的并发数
	Concurrency *int64 `json:"Concurrency,omitnil,omitempty" name:"Concurrency"`
}

type MetricData struct {
	// 训练任务id
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 时间戳.unix timestamp,单位为秒
	// 注意：此字段可能返回 null，表示取不到有效值。
	Timestamp *int64 `json:"Timestamp,omitnil,omitempty" name:"Timestamp"`

	// 用户uin
	// 注意：此字段可能返回 null，表示取不到有效值。
	Uin *string `json:"Uin,omitnil,omitempty" name:"Uin"`

	// 本次上报数据所处的训练周期数。
	// 注意：此字段可能返回 null，表示取不到有效值。
	Epoch *int64 `json:"Epoch,omitnil,omitempty" name:"Epoch"`

	// 本次上报数据所处的训练迭代次数。
	// 注意：此字段可能返回 null，表示取不到有效值。
	Step *int64 `json:"Step,omitnil,omitempty" name:"Step"`

	// 训练停止所需的迭代总数。
	// 注意：此字段可能返回 null，表示取不到有效值。
	TotalSteps *int64 `json:"TotalSteps,omitnil,omitempty" name:"TotalSteps"`

	// 数据点。数组元素为不同指标的数据。数组长度不超过10。
	// 注意：此字段可能返回 null，表示取不到有效值。
	Points []*DataPoint `json:"Points,omitnil,omitempty" name:"Points"`
}

type MetricIntro struct {
	// 指标名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 指标简介
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 指标单位
	Unit *string `json:"Unit,omitnil,omitempty" name:"Unit"`
}

type MetricScoreRange struct {
	// <p>评测指标名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>该评测指标下最小评分值</p>
	Min *float64 `json:"Min,omitnil,omitempty" name:"Min"`

	// <p>该评测指标下最大评分值</p>
	Max *float64 `json:"Max,omitnil,omitempty" name:"Max"`
}

type MetricsReuseSpec struct {
	// 评测ID
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 评测名称
	TaskName *string `json:"TaskName,omitnil,omitempty" name:"TaskName"`

	// 被复用的模型名称
	ModelName *string `json:"ModelName,omitnil,omitempty" name:"ModelName"`

	// 被复用的数据集名称
	DatasetName *string `json:"DatasetName,omitnil,omitempty" name:"DatasetName"`

	// 用户复用的指标
	Attachments []*EvaluationEventAttachment `json:"Attachments,omitnil,omitempty" name:"Attachments"`

	// 性能评测复用：复用该任务下该模型的哪个压测配置（PerformanceEvaluationConfig.Name）的全部结果
	PerformanceEvaluationConfigName *string `json:"PerformanceEvaluationConfigName,omitnil,omitempty" name:"PerformanceEvaluationConfigName"`
}

type ModelAccelerateTask struct {
	// 模型加速任务ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	ModelAccTaskId *string `json:"ModelAccTaskId,omitnil,omitempty" name:"ModelAccTaskId"`

	// 模型加速任务名称
	// 注意：此字段可能返回 null，表示取不到有效值。
	ModelAccTaskName *string `json:"ModelAccTaskName,omitnil,omitempty" name:"ModelAccTaskName"`

	// 模型ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	ModelId *string `json:"ModelId,omitnil,omitempty" name:"ModelId"`

	// 模型名称
	// 注意：此字段可能返回 null，表示取不到有效值。
	ModelName *string `json:"ModelName,omitnil,omitempty" name:"ModelName"`

	// 模型版本
	// 注意：此字段可能返回 null，表示取不到有效值。
	ModelVersion *string `json:"ModelVersion,omitnil,omitempty" name:"ModelVersion"`

	// 模型来源
	// 注意：此字段可能返回 null，表示取不到有效值。
	ModelSource *string `json:"ModelSource,omitnil,omitempty" name:"ModelSource"`

	// 优化级别
	// 注意：此字段可能返回 null，表示取不到有效值。
	OptimizationLevel *string `json:"OptimizationLevel,omitnil,omitempty" name:"OptimizationLevel"`

	// 任务状态
	// 注意：此字段可能返回 null，表示取不到有效值。
	TaskStatus *string `json:"TaskStatus,omitnil,omitempty" name:"TaskStatus"`

	// input节点个数
	// 注意：此字段可能返回 null，表示取不到有效值。
	ModelInputNum *uint64 `json:"ModelInputNum,omitnil,omitempty" name:"ModelInputNum"`

	// input节点信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	ModelInputInfos []*ModelInputInfo `json:"ModelInputInfos,omitnil,omitempty" name:"ModelInputInfos"`

	// GPU型号
	// 注意：此字段可能返回 null，表示取不到有效值。
	GPUType *string `json:"GPUType,omitnil,omitempty" name:"GPUType"`

	// 计费模式
	// 注意：此字段可能返回 null，表示取不到有效值。
	ChargeType *string `json:"ChargeType,omitnil,omitempty" name:"ChargeType"`

	// 加速比
	// 注意：此字段可能返回 null，表示取不到有效值。
	Speedup *string `json:"Speedup,omitnil,omitempty" name:"Speedup"`

	// 模型输入cos路径
	// 注意：此字段可能返回 null，表示取不到有效值。
	ModelInputPath *CosPathInfo `json:"ModelInputPath,omitnil,omitempty" name:"ModelInputPath"`

	// 模型输出cos路径
	// 注意：此字段可能返回 null，表示取不到有效值。
	ModelOutputPath *CosPathInfo `json:"ModelOutputPath,omitnil,omitempty" name:"ModelOutputPath"`

	// 错误信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	ErrorMsg *string `json:"ErrorMsg,omitnil,omitempty" name:"ErrorMsg"`

	// 算法框架
	// 注意：此字段可能返回 null，表示取不到有效值。
	AlgorithmFramework *string `json:"AlgorithmFramework,omitnil,omitempty" name:"AlgorithmFramework"`

	// 排队个数
	// 注意：此字段可能返回 null，表示取不到有效值。
	WaitNumber *uint64 `json:"WaitNumber,omitnil,omitempty" name:"WaitNumber"`

	// 创建时间
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 任务进度
	// 注意：此字段可能返回 null，表示取不到有效值。
	TaskProgress *uint64 `json:"TaskProgress,omitnil,omitempty" name:"TaskProgress"`

	// 模型格式
	// 注意：此字段可能返回 null，表示取不到有效值。
	ModelFormat *string `json:"ModelFormat,omitnil,omitempty" name:"ModelFormat"`

	// 模型Tensor信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	TensorInfos []*string `json:"TensorInfos,omitnil,omitempty" name:"TensorInfos"`

	// 模型专业参数
	// 注意：此字段可能返回 null，表示取不到有效值。
	HyperParameter *HyperParameter `json:"HyperParameter,omitnil,omitempty" name:"HyperParameter"`

	// 加速引擎版本
	// 注意：此字段可能返回 null，表示取不到有效值。
	AccEngineVersion *string `json:"AccEngineVersion,omitnil,omitempty" name:"AccEngineVersion"`

	// 标签
	// 注意：此字段可能返回 null，表示取不到有效值。
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// 优化模型是否已保存到模型仓库
	// 注意：此字段可能返回 null，表示取不到有效值。
	IsSaved *bool `json:"IsSaved,omitnil,omitempty" name:"IsSaved"`

	// SAVED_MODEL保存时配置的签名
	// 注意：此字段可能返回 null，表示取不到有效值。
	ModelSignature *string `json:"ModelSignature,omitnil,omitempty" name:"ModelSignature"`

	// 是否是QAT模型
	// 注意：此字段可能返回 null，表示取不到有效值。
	QATModel *bool `json:"QATModel,omitnil,omitempty" name:"QATModel"`

	// 加速引擎对应的框架版本
	// 注意：此字段可能返回 null，表示取不到有效值。
	FrameworkVersion *string `json:"FrameworkVersion,omitnil,omitempty" name:"FrameworkVersion"`

	// 模型版本ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	ModelVersionId *string `json:"ModelVersionId,omitnil,omitempty" name:"ModelVersionId"`

	// 资源组id
	// 注意：此字段可能返回 null，表示取不到有效值。
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// 资源组名称
	// 注意：此字段可能返回 null，表示取不到有效值。
	ResourceGroupName *string `json:"ResourceGroupName,omitnil,omitempty" name:"ResourceGroupName"`
}

type ModelAccelerateVersion struct {
	// 模型id
	// 注意：此字段可能返回 null，表示取不到有效值。
	ModelId *string `json:"ModelId,omitnil,omitempty" name:"ModelId"`

	// 优化模型版本id
	// 注意：此字段可能返回 null，表示取不到有效值。
	ModelVersionId *string `json:"ModelVersionId,omitnil,omitempty" name:"ModelVersionId"`

	// 优化任务id
	// 注意：此字段可能返回 null，表示取不到有效值。
	ModelJobId *string `json:"ModelJobId,omitnil,omitempty" name:"ModelJobId"`

	// 优化任务名称
	// 注意：此字段可能返回 null，表示取不到有效值。
	ModelJobName *string `json:"ModelJobName,omitnil,omitempty" name:"ModelJobName"`

	// 优化后模型版本
	// 注意：此字段可能返回 null，表示取不到有效值。
	ModelVersion *string `json:"ModelVersion,omitnil,omitempty" name:"ModelVersion"`

	// 加速比
	// 注意：此字段可能返回 null，表示取不到有效值。
	SpeedUp *string `json:"SpeedUp,omitnil,omitempty" name:"SpeedUp"`

	// 模型来源/任务名称/任务版本
	// 注意：此字段可能返回 null，表示取不到有效值。
	ModelSource *ModelSource `json:"ModelSource,omitnil,omitempty" name:"ModelSource"`

	// 模型cos路径
	// 注意：此字段可能返回 null，表示取不到有效值。
	CosPathInfo *CosPathInfo `json:"CosPathInfo,omitnil,omitempty" name:"CosPathInfo"`

	// 创建时间
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 模型规范
	// 注意：此字段可能返回 null，表示取不到有效值。
	ModelFormat *string `json:"ModelFormat,omitnil,omitempty" name:"ModelFormat"`

	// 状态
	// 注意：此字段可能返回 null，表示取不到有效值。
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// 进度
	// 注意：此字段可能返回 null，表示取不到有效值。
	Progress *uint64 `json:"Progress,omitnil,omitempty" name:"Progress"`

	// 错误信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	ErrorMsg *string `json:"ErrorMsg,omitnil,omitempty" name:"ErrorMsg"`

	// GPU类型
	// 注意：此字段可能返回 null，表示取不到有效值。
	GPUType *string `json:"GPUType,omitnil,omitempty" name:"GPUType"`

	// 模型cos路径
	// 注意：此字段可能返回 null，表示取不到有效值。
	ModelCosPath *CosPathInfo `json:"ModelCosPath,omitnil,omitempty" name:"ModelCosPath"`
}

type ModelDatasetMetrics struct {
	// 评测集索引，从1开始
	DatasetIndex *uint64 `json:"DatasetIndex,omitnil,omitempty" name:"DatasetIndex"`

	// 该模型在该数据集上的分数
	DatasetScore *float64 `json:"DatasetScore,omitnil,omitempty" name:"DatasetScore"`

	// 该分数是否无效
	IsScoreInvalid *bool `json:"IsScoreInvalid,omitnil,omitempty" name:"IsScoreInvalid"`

	// 这个评测集占模型总分的权重，0~1的数字
	DatasetWeight *float64 `json:"DatasetWeight,omitnil,omitempty" name:"DatasetWeight"`

	// 该模型在该数据集下的所有指标和权重
	MetricsAndWeights []*JudgedMetricAndWeight `json:"MetricsAndWeights,omitnil,omitempty" name:"MetricsAndWeights"`

	// 失败的错误码
	FailureCode *string `json:"FailureCode,omitnil,omitempty" name:"FailureCode"`

	// 失败的错误信息
	FailureReason *string `json:"FailureReason,omitnil,omitempty" name:"FailureReason"`

	// 透传对应模型、对应数据集的（Subject 为 `MODEL_DATASET`） Event 的 Status
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// 数据集名称
	DatasetName *string `json:"DatasetName,omitnil,omitempty" name:"DatasetName"`

	// 数据集类型
	DatasetType *string `json:"DatasetType,omitnil,omitempty" name:"DatasetType"`
}

type ModelInfo struct {
	// <p>模型版本id, DescribeTrainingModelVersion查询模型接口时的id<br>自动学习类型的模型填写自动学习的任务id</p>
	ModelVersionId *string `json:"ModelVersionId,omitnil,omitempty" name:"ModelVersionId"`

	// <p>模型id</p>
	ModelId *string `json:"ModelId,omitnil,omitempty" name:"ModelId"`

	// <p>模型名</p>
	ModelName *string `json:"ModelName,omitnil,omitempty" name:"ModelName"`

	// <p>模型版本</p>
	ModelVersion *string `json:"ModelVersion,omitnil,omitempty" name:"ModelVersion"`

	// <p>模型来源</p>
	ModelSource *string `json:"ModelSource,omitnil,omitempty" name:"ModelSource"`

	// <p>cos路径信息</p>
	CosPathInfo *CosPathInfo `json:"CosPathInfo,omitnil,omitempty" name:"CosPathInfo"`

	// <p>GooseFSx的配置，ModelSource为GooseFSx时有效</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	GooseFSx *GooseFSx `json:"GooseFSx,omitnil,omitempty" name:"GooseFSx"`

	// <p>模型对应的算法框架，预留</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AlgorithmFramework *string `json:"AlgorithmFramework,omitnil,omitempty" name:"AlgorithmFramework"`

	// <p>默认为 NORMAL, 已加速模型: ACCELERATE, 自动学习模型 AUTO_ML</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ModelType *string `json:"ModelType,omitnil,omitempty" name:"ModelType"`

	// <p>模型格式</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ModelFormat *string `json:"ModelFormat,omitnil,omitempty" name:"ModelFormat"`

	// <p>是否为私有化大模型</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IsPrivateModel *bool `json:"IsPrivateModel,omitnil,omitempty" name:"IsPrivateModel"`

	// <p>模型的类别 多模态MultiModal, 文本大模型 LLM</p>
	ModelCategory *string `json:"ModelCategory,omitnil,omitempty" name:"ModelCategory"`

	// <p>数据源的配置</p>
	PublicDataSource *PublicDataSourceFS `json:"PublicDataSource,omitnil,omitempty" name:"PublicDataSource"`
}

type ModelInputInfo struct {
	// input数据类型
	// FIXED：固定
	// RANGE：浮动
	// 注意：此字段可能返回 null，表示取不到有效值。
	ModelInputType *string `json:"ModelInputType,omitnil,omitempty" name:"ModelInputType"`

	// input数据尺寸
	// 注意：此字段可能返回 null，表示取不到有效值。
	ModelInputDimension []*string `json:"ModelInputDimension,omitnil,omitempty" name:"ModelInputDimension"`
}

type ModelMetricConclusionConfig struct {
	// 模型名称
	ModelName *string `json:"ModelName,omitnil,omitempty" name:"ModelName"`

	// 该模型下的压测配置结论
	ModelPerfConfigList []*ModelPerfConfig `json:"ModelPerfConfigList,omitnil,omitempty" name:"ModelPerfConfigList"`
}

type ModelMetrics struct {
	// 模型索引，从1开始
	ModelIndex *uint64 `json:"ModelIndex,omitnil,omitempty" name:"ModelIndex"`

	// 该模型在所有数据集下的所有指标
	DatasetScores []*ModelDatasetMetrics `json:"DatasetScores,omitnil,omitempty" name:"DatasetScores"`

	// 模型的分数
	ModelScore *float64 `json:"ModelScore,omitnil,omitempty" name:"ModelScore"`

	// 该分数是否**无效**
	IsScoreInvalid *bool `json:"IsScoreInvalid,omitnil,omitempty" name:"IsScoreInvalid"`

	// 模型名称
	ModelName *string `json:"ModelName,omitnil,omitempty" name:"ModelName"`

	// 模型完成第一个评测集的时间
	FirstCompletionTime *string `json:"FirstCompletionTime,omitnil,omitempty" name:"FirstCompletionTime"`
}

type ModelPerfConfig struct {
	// 压测配置名称，对应 PerformanceEvaluationConfig.Name
	ConfigName *string `json:"ConfigName,omitnil,omitempty" name:"ConfigName"`

	// 各指标选定的并发
	MetricConcurrencyConfigList []*MetricConcurrencyConfig `json:"MetricConcurrencyConfigList,omitnil,omitempty" name:"MetricConcurrencyConfigList"`
}

type ModelProgress struct {
	// 模型
	// 注意：此字段可能返回 null，表示取不到有效值。
	Model *EvalModel `json:"Model,omitnil,omitempty" name:"Model"`

	// 已标注数量
	// 注意：此字段可能返回 null，表示取不到有效值。
	ScoredCount *uint64 `json:"ScoredCount,omitnil,omitempty" name:"ScoredCount"`

	// 总数
	// 注意：此字段可能返回 null，表示取不到有效值。
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 人工标注得分
	// 注意：此字段可能返回 null，表示取不到有效值。
	Score *float64 `json:"Score,omitnil,omitempty" name:"Score"`
}

type ModelServiceAPIInfo struct {
	// 服务组ID
	ServiceGroupId *string `json:"ServiceGroupId,omitnil,omitempty" name:"ServiceGroupId"`

	// 服务组名称
	ServiceGroupName *string `json:"ServiceGroupName,omitnil,omitempty" name:"ServiceGroupName"`

	// 服务ID
	ServiceId *string `json:"ServiceId,omitnil,omitempty" name:"ServiceId"`

	// 服务版本
	ServiceVersion *string `json:"ServiceVersion,omitnil,omitempty" name:"ServiceVersion"`

	// URL前缀
	URLPrefix *string `json:"URLPrefix,omitnil,omitempty" name:"URLPrefix"`

	// 路径后缀
	PathSuffix *string `json:"PathSuffix,omitnil,omitempty" name:"PathSuffix"`

	// 鉴权Token
	AuthToken *string `json:"AuthToken,omitnil,omitempty" name:"AuthToken"`
}

type ModelSource struct {
	// 来源
	// 注意：此字段可能返回 null，表示取不到有效值。
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`

	// 来源任务名称
	// 注意：此字段可能返回 null，表示取不到有效值。
	JobName *string `json:"JobName,omitnil,omitempty" name:"JobName"`

	// 来源任务版本
	// 注意：此字段可能返回 null，表示取不到有效值。
	JobVersion *string `json:"JobVersion,omitnil,omitempty" name:"JobVersion"`

	// 来源任务id
	// 注意：此字段可能返回 null，表示取不到有效值。
	JobId *string `json:"JobId,omitnil,omitempty" name:"JobId"`

	// 模型名称
	// 注意：此字段可能返回 null，表示取不到有效值。
	ModelName *string `json:"ModelName,omitnil,omitempty" name:"ModelName"`

	// 算法框架
	// 注意：此字段可能返回 null，表示取不到有效值。
	AlgorithmFramework *string `json:"AlgorithmFramework,omitnil,omitempty" name:"AlgorithmFramework"`

	// 训练偏好
	// 注意：此字段可能返回 null，表示取不到有效值。
	TrainingPreference *string `json:"TrainingPreference,omitnil,omitempty" name:"TrainingPreference"`

	// 推理环境来源，SYSTEM/CUSTOM
	// 注意：此字段可能返回 null，表示取不到有效值。
	ReasoningEnvironmentSource *string `json:"ReasoningEnvironmentSource,omitnil,omitempty" name:"ReasoningEnvironmentSource"`

	// 推理环境
	// 注意：此字段可能返回 null，表示取不到有效值。
	ReasoningEnvironment *string `json:"ReasoningEnvironment,omitnil,omitempty" name:"ReasoningEnvironment"`

	// 推理环境id
	// 注意：此字段可能返回 null，表示取不到有效值。
	ReasoningEnvironmentId *string `json:"ReasoningEnvironmentId,omitnil,omitempty" name:"ReasoningEnvironmentId"`

	// 自定义推理环境
	// 注意：此字段可能返回 null，表示取不到有效值。
	ReasoningImageInfo *ImageInfo `json:"ReasoningImageInfo,omitnil,omitempty" name:"ReasoningImageInfo"`
}

// Predefined struct for user
type ModifyBaselineRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>基线标准</p>
	Baseline *Baseline `json:"Baseline,omitnil,omitempty" name:"Baseline"`
}

type ModifyBaselineRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>基线标准</p>
	Baseline *Baseline `json:"Baseline,omitnil,omitempty" name:"Baseline"`
}

func (r *ModifyBaselineRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyBaselineRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "Baseline")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyBaselineRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyBaselineResponseParams struct {
	// <p>基线标准ID</p>
	BaselineId *string `json:"BaselineId,omitnil,omitempty" name:"BaselineId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyBaselineResponse struct {
	*tchttp.BaseResponse
	Response *ModifyBaselineResponseParams `json:"Response"`
}

func (r *ModifyBaselineResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyBaselineResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyBillingResourceGroupAttachedWorkspacesRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

type ModifyBillingResourceGroupAttachedWorkspacesRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

func (r *ModifyBillingResourceGroupAttachedWorkspacesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyBillingResourceGroupAttachedWorkspacesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyBillingResourceGroupAttachedWorkspacesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyBillingResourceGroupAttachedWorkspacesResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyBillingResourceGroupAttachedWorkspacesResponse struct {
	*tchttp.BaseResponse
	Response *ModifyBillingResourceGroupAttachedWorkspacesResponseParams `json:"Response"`
}

func (r *ModifyBillingResourceGroupAttachedWorkspacesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyBillingResourceGroupAttachedWorkspacesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyBillingResourceGroupContainerNetworkRequestParams struct {
	// <p>资源组id</p>
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// <p>独立容器网络配置</p>
	ContainerNetworkConfig *ContainerNetworkConfig `json:"ContainerNetworkConfig,omitnil,omitempty" name:"ContainerNetworkConfig"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

type ModifyBillingResourceGroupContainerNetworkRequest struct {
	*tchttp.BaseRequest
	
	// <p>资源组id</p>
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// <p>独立容器网络配置</p>
	ContainerNetworkConfig *ContainerNetworkConfig `json:"ContainerNetworkConfig,omitnil,omitempty" name:"ContainerNetworkConfig"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

func (r *ModifyBillingResourceGroupContainerNetworkRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyBillingResourceGroupContainerNetworkRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ResourceGroupId")
	delete(f, "ContainerNetworkConfig")
	delete(f, "TiProjectId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyBillingResourceGroupContainerNetworkRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyBillingResourceGroupContainerNetworkResponseParams struct {
	// <p>资源组id</p>
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyBillingResourceGroupContainerNetworkResponse struct {
	*tchttp.BaseResponse
	Response *ModifyBillingResourceGroupContainerNetworkResponseParams `json:"Response"`
}

func (r *ModifyBillingResourceGroupContainerNetworkResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyBillingResourceGroupContainerNetworkResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyBillingResourceGroupEnableModelsRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

type ModifyBillingResourceGroupEnableModelsRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

func (r *ModifyBillingResourceGroupEnableModelsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyBillingResourceGroupEnableModelsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyBillingResourceGroupEnableModelsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyBillingResourceGroupEnableModelsResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyBillingResourceGroupEnableModelsResponse struct {
	*tchttp.BaseResponse
	Response *ModifyBillingResourceGroupEnableModelsResponseParams `json:"Response"`
}

func (r *ModifyBillingResourceGroupEnableModelsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyBillingResourceGroupEnableModelsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyBillingResourceGroupHotBackupRequestParams struct {
	// 资源组id
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

type ModifyBillingResourceGroupHotBackupRequest struct {
	*tchttp.BaseRequest
	
	// 资源组id
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

func (r *ModifyBillingResourceGroupHotBackupRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyBillingResourceGroupHotBackupRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ResourceGroupId")
	delete(f, "TiProjectId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyBillingResourceGroupHotBackupRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyBillingResourceGroupHotBackupResponseParams struct {
	// 资源组id
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyBillingResourceGroupHotBackupResponse struct {
	*tchttp.BaseResponse
	Response *ModifyBillingResourceGroupHotBackupResponseParams `json:"Response"`
}

func (r *ModifyBillingResourceGroupHotBackupResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyBillingResourceGroupHotBackupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyBillingResourceGroupPresetResourceRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

type ModifyBillingResourceGroupPresetResourceRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

func (r *ModifyBillingResourceGroupPresetResourceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyBillingResourceGroupPresetResourceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyBillingResourceGroupPresetResourceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyBillingResourceGroupPresetResourceResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyBillingResourceGroupPresetResourceResponse struct {
	*tchttp.BaseResponse
	Response *ModifyBillingResourceGroupPresetResourceResponseParams `json:"Response"`
}

func (r *ModifyBillingResourceGroupPresetResourceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyBillingResourceGroupPresetResourceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyBillingResourceGroupQuotaRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

type ModifyBillingResourceGroupQuotaRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

func (r *ModifyBillingResourceGroupQuotaRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyBillingResourceGroupQuotaRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyBillingResourceGroupQuotaRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyBillingResourceGroupQuotaResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyBillingResourceGroupQuotaResponse struct {
	*tchttp.BaseResponse
	Response *ModifyBillingResourceGroupQuotaResponseParams `json:"Response"`
}

func (r *ModifyBillingResourceGroupQuotaResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyBillingResourceGroupQuotaResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyBillingResourceGroupRequestParams struct {
	// <p>资源组id</p>
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// <p>资源组名称<br>注意：此字段仅支持英文、数字、下划线 _、短横 -，只能以英文、数字开头，长度为60个字<br>注意：此字段相同地域相同资源组类型下不可同名。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>资源组类型;<br>枚举值:<br>空: 通用, TRAIN: 训练, INFERENCE: 推理</p>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>资源组标签列表</p>
	TagSet []*Tag `json:"TagSet,omitnil,omitempty" name:"TagSet"`

	// <p>资源组调度策略</p>
	ScheduleStrategy *string `json:"ScheduleStrategy,omitnil,omitempty" name:"ScheduleStrategy"`

	// <p>是否限制GPU按比例申请资源</p>
	GpuPackageEnabled *bool `json:"GpuPackageEnabled,omitnil,omitempty" name:"GpuPackageEnabled"`

	// <p>更多配置开启模块</p>
	EnableModels []*string `json:"EnableModels,omitnil,omitempty" name:"EnableModels"`

	// <p>规格模版</p>
	SpecTemps []*SpecTemp `json:"SpecTemps,omitnil,omitempty" name:"SpecTemps"`

	// <p>预设资源开关：枚举值： CLOSE,GPU.TEMPLATE</p>
	PresetResourceSwitch *string `json:"PresetResourceSwitch,omitnil,omitempty" name:"PresetResourceSwitch"`

	// <p>是否可修改预设资源</p>
	IsCanModifyPreset *bool `json:"IsCanModifyPreset,omitnil,omitempty" name:"IsCanModifyPreset"`

	// <p>资源组负责人</p>
	SupervisorUins []*string `json:"SupervisorUins,omitnil,omitempty" name:"SupervisorUins"`

	// <p>资源出借范围</p>
	ResourceLendingScopes []*string `json:"ResourceLendingScopes,omitnil,omitempty" name:"ResourceLendingScopes"`

	// <p>源组回收策略，取值范围：unified-scheduling（统一调度）或 force-reclaim（强制回收）</p>
	ReclaimPolicy *string `json:"ReclaimPolicy,omitnil,omitempty" name:"ReclaimPolicy"`

	// <p>是否启用空间编辑, true-启用，false-禁用</p>
	SpaceEditEnabled *bool `json:"SpaceEditEnabled,omitnil,omitempty" name:"SpaceEditEnabled"`

	// <p>调度策略模式</p><p>枚举值：</p><ul><li>form： 表单模式</li><li>json： JSON模式</li></ul>
	ScheduleStrategyMode *string `json:"ScheduleStrategyMode,omitnil,omitempty" name:"ScheduleStrategyMode"`

	// <p>表单模式调度策略参数</p>
	ScheduleStrategyForm *ScheduleStrategyForm `json:"ScheduleStrategyForm,omitnil,omitempty" name:"ScheduleStrategyForm"`
}

type ModifyBillingResourceGroupRequest struct {
	*tchttp.BaseRequest
	
	// <p>资源组id</p>
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// <p>资源组名称<br>注意：此字段仅支持英文、数字、下划线 _、短横 -，只能以英文、数字开头，长度为60个字<br>注意：此字段相同地域相同资源组类型下不可同名。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>资源组类型;<br>枚举值:<br>空: 通用, TRAIN: 训练, INFERENCE: 推理</p>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>资源组标签列表</p>
	TagSet []*Tag `json:"TagSet,omitnil,omitempty" name:"TagSet"`

	// <p>资源组调度策略</p>
	ScheduleStrategy *string `json:"ScheduleStrategy,omitnil,omitempty" name:"ScheduleStrategy"`

	// <p>是否限制GPU按比例申请资源</p>
	GpuPackageEnabled *bool `json:"GpuPackageEnabled,omitnil,omitempty" name:"GpuPackageEnabled"`

	// <p>更多配置开启模块</p>
	EnableModels []*string `json:"EnableModels,omitnil,omitempty" name:"EnableModels"`

	// <p>规格模版</p>
	SpecTemps []*SpecTemp `json:"SpecTemps,omitnil,omitempty" name:"SpecTemps"`

	// <p>预设资源开关：枚举值： CLOSE,GPU.TEMPLATE</p>
	PresetResourceSwitch *string `json:"PresetResourceSwitch,omitnil,omitempty" name:"PresetResourceSwitch"`

	// <p>是否可修改预设资源</p>
	IsCanModifyPreset *bool `json:"IsCanModifyPreset,omitnil,omitempty" name:"IsCanModifyPreset"`

	// <p>资源组负责人</p>
	SupervisorUins []*string `json:"SupervisorUins,omitnil,omitempty" name:"SupervisorUins"`

	// <p>资源出借范围</p>
	ResourceLendingScopes []*string `json:"ResourceLendingScopes,omitnil,omitempty" name:"ResourceLendingScopes"`

	// <p>源组回收策略，取值范围：unified-scheduling（统一调度）或 force-reclaim（强制回收）</p>
	ReclaimPolicy *string `json:"ReclaimPolicy,omitnil,omitempty" name:"ReclaimPolicy"`

	// <p>是否启用空间编辑, true-启用，false-禁用</p>
	SpaceEditEnabled *bool `json:"SpaceEditEnabled,omitnil,omitempty" name:"SpaceEditEnabled"`

	// <p>调度策略模式</p><p>枚举值：</p><ul><li>form： 表单模式</li><li>json： JSON模式</li></ul>
	ScheduleStrategyMode *string `json:"ScheduleStrategyMode,omitnil,omitempty" name:"ScheduleStrategyMode"`

	// <p>表单模式调度策略参数</p>
	ScheduleStrategyForm *ScheduleStrategyForm `json:"ScheduleStrategyForm,omitnil,omitempty" name:"ScheduleStrategyForm"`
}

func (r *ModifyBillingResourceGroupRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyBillingResourceGroupRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ResourceGroupId")
	delete(f, "Name")
	delete(f, "TiProjectId")
	delete(f, "Type")
	delete(f, "TagSet")
	delete(f, "ScheduleStrategy")
	delete(f, "GpuPackageEnabled")
	delete(f, "EnableModels")
	delete(f, "SpecTemps")
	delete(f, "PresetResourceSwitch")
	delete(f, "IsCanModifyPreset")
	delete(f, "SupervisorUins")
	delete(f, "ResourceLendingScopes")
	delete(f, "ReclaimPolicy")
	delete(f, "SpaceEditEnabled")
	delete(f, "ScheduleStrategyMode")
	delete(f, "ScheduleStrategyForm")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyBillingResourceGroupRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyBillingResourceGroupResponseParams struct {
	// <p>资源组id</p>
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyBillingResourceGroupResponse struct {
	*tchttp.BaseResponse
	Response *ModifyBillingResourceGroupResponseParams `json:"Response"`
}

func (r *ModifyBillingResourceGroupResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyBillingResourceGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyBillingResourceGroupScheduleStrategyRequestParams struct {
	// <p>资源组id</p>
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

type ModifyBillingResourceGroupScheduleStrategyRequest struct {
	*tchttp.BaseRequest
	
	// <p>资源组id</p>
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

func (r *ModifyBillingResourceGroupScheduleStrategyRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyBillingResourceGroupScheduleStrategyRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ResourceGroupId")
	delete(f, "TiProjectId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyBillingResourceGroupScheduleStrategyRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyBillingResourceGroupScheduleStrategyResponseParams struct {
	// <p>资源组id</p>
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyBillingResourceGroupScheduleStrategyResponse struct {
	*tchttp.BaseResponse
	Response *ModifyBillingResourceGroupScheduleStrategyResponseParams `json:"Response"`
}

func (r *ModifyBillingResourceGroupScheduleStrategyResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyBillingResourceGroupScheduleStrategyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyBillingResourceGroupSpaceEditEnabledRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

type ModifyBillingResourceGroupSpaceEditEnabledRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

func (r *ModifyBillingResourceGroupSpaceEditEnabledRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyBillingResourceGroupSpaceEditEnabledRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyBillingResourceGroupSpaceEditEnabledRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyBillingResourceGroupSpaceEditEnabledResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyBillingResourceGroupSpaceEditEnabledResponse struct {
	*tchttp.BaseResponse
	Response *ModifyBillingResourceGroupSpaceEditEnabledResponseParams `json:"Response"`
}

func (r *ModifyBillingResourceGroupSpaceEditEnabledResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyBillingResourceGroupSpaceEditEnabledResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyEvaluationModelInfoRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 按供应商维度编辑时填写；与 ModelInfo 必须且只能填写一个
	Supplier *Supplier `json:"Supplier,omitnil,omitempty" name:"Supplier"`

	// 单独编辑模型时填写；与 Supplier 必须且只能填写一个
	ModelInfo *EvalModelInfo `json:"ModelInfo,omitnil,omitempty" name:"ModelInfo"`
}

type ModifyEvaluationModelInfoRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 按供应商维度编辑时填写；与 ModelInfo 必须且只能填写一个
	Supplier *Supplier `json:"Supplier,omitnil,omitempty" name:"Supplier"`

	// 单独编辑模型时填写；与 Supplier 必须且只能填写一个
	ModelInfo *EvalModelInfo `json:"ModelInfo,omitnil,omitempty" name:"ModelInfo"`
}

func (r *ModifyEvaluationModelInfoRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyEvaluationModelInfoRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "Supplier")
	delete(f, "ModelInfo")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyEvaluationModelInfoRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyEvaluationModelInfoResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyEvaluationModelInfoResponse struct {
	*tchttp.BaseResponse
	Response *ModifyEvaluationModelInfoResponseParams `json:"Response"`
}

func (r *ModifyEvaluationModelInfoResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyEvaluationModelInfoResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyEvaluationSetRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>评测项</p>
	EvaluationSet *EvaluationSet `json:"EvaluationSet,omitnil,omitempty" name:"EvaluationSet"`
}

type ModifyEvaluationSetRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>评测项</p>
	EvaluationSet *EvaluationSet `json:"EvaluationSet,omitnil,omitempty" name:"EvaluationSet"`
}

func (r *ModifyEvaluationSetRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyEvaluationSetRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "EvaluationSet")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyEvaluationSetRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyEvaluationSetResponseParams struct {
	// <p>评测项ID</p>
	EvaluationSetId *string `json:"EvaluationSetId,omitnil,omitempty" name:"EvaluationSetId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyEvaluationSetResponse struct {
	*tchttp.BaseResponse
	Response *ModifyEvaluationSetResponseParams `json:"Response"`
}

func (r *ModifyEvaluationSetResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyEvaluationSetResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyEvaluationTemplateRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>评测模板</p>
	EvaluationTemplate *EvaluationTemplate `json:"EvaluationTemplate,omitnil,omitempty" name:"EvaluationTemplate"`
}

type ModifyEvaluationTemplateRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>评测模板</p>
	EvaluationTemplate *EvaluationTemplate `json:"EvaluationTemplate,omitnil,omitempty" name:"EvaluationTemplate"`
}

func (r *ModifyEvaluationTemplateRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyEvaluationTemplateRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "EvaluationTemplate")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyEvaluationTemplateRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyEvaluationTemplateResponseParams struct {
	// <p>评测模板ID</p>
	EvaluationTemplateId *string `json:"EvaluationTemplateId,omitnil,omitempty" name:"EvaluationTemplateId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyEvaluationTemplateResponse struct {
	*tchttp.BaseResponse
	Response *ModifyEvaluationTemplateResponseParams `json:"Response"`
}

func (r *ModifyEvaluationTemplateResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyEvaluationTemplateResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyModelServiceAuthTokenRequestParams struct {
	// <p>服务组 id</p>
	ServiceGroupId *string `json:"ServiceGroupId,omitnil,omitempty" name:"ServiceGroupId"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>是否需要重置，如果为 true，重置 token 值</p>
	NeedReset *bool `json:"NeedReset,omitnil,omitempty" name:"NeedReset"`

	// <p>AuthToken 数据</p>
	AuthToken *AuthToken `json:"AuthToken,omitnil,omitempty" name:"AuthToken"`
}

type ModifyModelServiceAuthTokenRequest struct {
	*tchttp.BaseRequest
	
	// <p>服务组 id</p>
	ServiceGroupId *string `json:"ServiceGroupId,omitnil,omitempty" name:"ServiceGroupId"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>是否需要重置，如果为 true，重置 token 值</p>
	NeedReset *bool `json:"NeedReset,omitnil,omitempty" name:"NeedReset"`

	// <p>AuthToken 数据</p>
	AuthToken *AuthToken `json:"AuthToken,omitnil,omitempty" name:"AuthToken"`
}

func (r *ModifyModelServiceAuthTokenRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyModelServiceAuthTokenRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ServiceGroupId")
	delete(f, "TiProjectId")
	delete(f, "NeedReset")
	delete(f, "AuthToken")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyModelServiceAuthTokenRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyModelServiceAuthTokenResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyModelServiceAuthTokenResponse struct {
	*tchttp.BaseResponse
	Response *ModifyModelServiceAuthTokenResponseParams `json:"Response"`
}

func (r *ModifyModelServiceAuthTokenResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyModelServiceAuthTokenResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyModelServiceAuthorizationRequestParams struct {
	// 服务组Id
	ServiceGroupId *string `json:"ServiceGroupId,omitnil,omitempty" name:"ServiceGroupId"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 是否开启鉴权,true表示开启
	AuthorizationEnable *bool `json:"AuthorizationEnable,omitnil,omitempty" name:"AuthorizationEnable"`
}

type ModifyModelServiceAuthorizationRequest struct {
	*tchttp.BaseRequest
	
	// 服务组Id
	ServiceGroupId *string `json:"ServiceGroupId,omitnil,omitempty" name:"ServiceGroupId"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 是否开启鉴权,true表示开启
	AuthorizationEnable *bool `json:"AuthorizationEnable,omitnil,omitempty" name:"AuthorizationEnable"`
}

func (r *ModifyModelServiceAuthorizationRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyModelServiceAuthorizationRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ServiceGroupId")
	delete(f, "TiProjectId")
	delete(f, "AuthorizationEnable")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyModelServiceAuthorizationRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyModelServiceAuthorizationResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyModelServiceAuthorizationResponse struct {
	*tchttp.BaseResponse
	Response *ModifyModelServiceAuthorizationResponseParams `json:"Response"`
}

func (r *ModifyModelServiceAuthorizationResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyModelServiceAuthorizationResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyModelServiceRequestParams struct {
	// <p>服务id</p>
	ServiceId *string `json:"ServiceId,omitnil,omitempty" name:"ServiceId"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>模型信息，需要挂载模型时填写</p>
	ModelInfo *ModelInfo `json:"ModelInfo,omitnil,omitempty" name:"ModelInfo"`

	// <p>镜像信息，配置服务运行所需的镜像地址等信息</p>
	ImageInfo *ImageInfo `json:"ImageInfo,omitnil,omitempty" name:"ImageInfo"`

	// <p>环境变量，可选参数，用于配置容器中的环境变量</p>
	Env []*EnvVar `json:"Env,omitnil,omitempty" name:"Env"`

	// <p>资源描述，指定预付费模式下的cpu,mem,gpu等信息，后付费无需填写</p>
	Resources *ResourceInfo `json:"Resources,omitnil,omitempty" name:"Resources"`

	// <p>使用DescribeBillingSpecs接口返回的规格列表中的值，或者参考实例列表:<br>TI.S.MEDIUM.POST    2C4G<br>TI.S.LARGE.POST    4C8G<br>TI.S.2XLARGE16.POST    8C16G<br>TI.S.2XLARGE32.POST    8C32G<br>TI.S.4XLARGE32.POST    16C32G<br>TI.S.4XLARGE64.POST    16C64G<br>TI.S.6XLARGE48.POST    24C48G<br>TI.S.6XLARGE96.POST    24C96G<br>TI.S.8XLARGE64.POST    32C64G<br>TI.S.8XLARGE128.POST 32C128G<br>TI.GN7.LARGE20.POST    4C20G T4<em>1/4<br>TI.GN7.2XLARGE40.POST    10C40G T4</em>1/2<br>TI.GN7.2XLARGE32.POST    8C32G T4<em>1<br>TI.GN7.5XLARGE80.POST    20C80G T4</em>1<br>TI.GN7.8XLARGE128.POST    32C128G T4<em>1<br>TI.GN7.10XLARGE160.POST    40C160G T4</em>2<br>TI.GN7.20XLARGE320.POST    80C320G T4*4</p>
	InstanceType *string `json:"InstanceType,omitnil,omitempty" name:"InstanceType"`

	// <p>扩缩容类型 支持：自动 - &quot;AUTO&quot;, 手动 - &quot;MANUAL&quot;</p>
	ScaleMode *string `json:"ScaleMode,omitnil,omitempty" name:"ScaleMode"`

	// <p>实例数量, 不同计费模式和调节模式下对应关系如下<br>PREPAID 和 POSTPAID_BY_HOUR:<br>手动调节模式下对应 实例数量<br>自动调节模式下对应 基于时间的默认策略的实例数量<br>HYBRID_PAID:<br>后付费实例手动调节模式下对应 实例数量<br>后付费实例自动调节模式下对应 时间策略的默认策略的实例数量</p>
	Replicas *int64 `json:"Replicas,omitnil,omitempty" name:"Replicas"`

	// <p>自动伸缩信息</p>
	HorizontalPodAutoscaler *HorizontalPodAutoscaler `json:"HorizontalPodAutoscaler,omitnil,omitempty" name:"HorizontalPodAutoscaler"`

	// <p>是否开启日志投递，开启后需填写配置投递到指定cls</p>
	LogEnable *bool `json:"LogEnable,omitnil,omitempty" name:"LogEnable"`

	// <p>日志配置，需要投递服务日志到指定cls时填写</p>
	LogConfig *LogConfig `json:"LogConfig,omitnil,omitempty" name:"LogConfig"`

	// <p>特殊更新行为： &quot;STOP&quot;: 停止, &quot;RESUME&quot;: 重启, &quot;SCALE&quot;: 扩缩容, 存在这些特殊更新行为时，会忽略其他更新字段</p>
	ServiceAction *string `json:"ServiceAction,omitnil,omitempty" name:"ServiceAction"`

	// <p>服务的描述</p>
	ServiceDescription *string `json:"ServiceDescription,omitnil,omitempty" name:"ServiceDescription"`

	// <p>自动伸缩策略</p>
	ScaleStrategy *string `json:"ScaleStrategy,omitnil,omitempty" name:"ScaleStrategy"`

	// <p>自动伸缩策略配置 HPA : 通过HPA进行弹性伸缩 CRON 通过定时任务进行伸缩</p>
	CronScaleJobs []*CronScaleJob `json:"CronScaleJobs,omitnil,omitempty" name:"CronScaleJobs"`

	// <p>计费模式[HYBRID_PAID]时生效, 用于标识混合计费模式下的预付费实例数, 若不填则默认为1</p>
	HybridBillingPrepaidReplicas *int64 `json:"HybridBillingPrepaidReplicas,omitnil,omitempty" name:"HybridBillingPrepaidReplicas"`

	// <p>是否开启模型的热更新。默认不开启</p>
	ModelHotUpdateEnable *bool `json:"ModelHotUpdateEnable,omitnil,omitempty" name:"ModelHotUpdateEnable"`

	// <p>定时停止配置</p>
	ScheduledAction *ScheduledAction `json:"ScheduledAction,omitnil,omitempty" name:"ScheduledAction"`

	// <p>服务限速限流相关配置</p>
	ServiceLimit *ServiceLimit `json:"ServiceLimit,omitnil,omitempty" name:"ServiceLimit"`

	// <p>挂载配置，目前只支持CFS</p>
	VolumeMount *VolumeMount `json:"VolumeMount,omitnil,omitempty" name:"VolumeMount"`

	// <p>是否开启模型的加速, 仅对StableDiffusion(动态加速)格式的模型有效。默认不开启</p>
	ModelTurboEnable *bool `json:"ModelTurboEnable,omitnil,omitempty" name:"ModelTurboEnable"`

	// <p>服务的启动命令，如遇特殊字符导致配置失败，可使用CommandBase64参数</p>
	Command *string `json:"Command,omitnil,omitempty" name:"Command"`

	// <p>是否开启TIONE内网访问外部，此功能仅支持后付费机型与从TIONE平台购买的预付费机型；使用从CVM选择资源组时此配置不生效。</p>
	ServiceEIP *ServiceEIP `json:"ServiceEIP,omitnil,omitempty" name:"ServiceEIP"`

	// <p>服务的启动命令，以base64格式进行输入，与Command同时配置时，仅当前参数生效</p>
	CommandBase64 *string `json:"CommandBase64,omitnil,omitempty" name:"CommandBase64"`

	// <p>服务端口，仅在非内置镜像时生效，默认8501。不支持输入8501-8510,6006,9092</p>
	ServicePort *int64 `json:"ServicePort,omitnil,omitempty" name:"ServicePort"`

	// <p>单副本下的实例数，仅在部署类型为DIST时生效，默认1</p>
	InstancePerReplicas *int64 `json:"InstancePerReplicas,omitnil,omitempty" name:"InstancePerReplicas"`

	// <p>服务的优雅退出时限。单位为秒，默认值为30，最小为1</p>
	TerminationGracePeriodSeconds *int64 `json:"TerminationGracePeriodSeconds,omitnil,omitempty" name:"TerminationGracePeriodSeconds"`

	// <p>服务实例停止前执行的命令，执行完毕或执行时间超过优雅退出时限后实例结束</p>
	PreStopCommand []*string `json:"PreStopCommand,omitnil,omitempty" name:"PreStopCommand"`

	// <p>是否启动grpc端口</p>
	GrpcEnable *bool `json:"GrpcEnable,omitnil,omitempty" name:"GrpcEnable"`

	// <p>健康探针</p>
	HealthProbe *HealthProbe `json:"HealthProbe,omitnil,omitempty" name:"HealthProbe"`

	// <p>滚动更新策略</p>
	RollingUpdate *RollingUpdate `json:"RollingUpdate,omitnil,omitempty" name:"RollingUpdate"`

	// <p>sidecar配置</p>
	Sidecar *SidecarSpec `json:"Sidecar,omitnil,omitempty" name:"Sidecar"`

	// <p>资源组 id</p>
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// <p>数据盘批量挂载配置，当前仅支持CFS，仅针对“模型来源-腾讯云存储、模型来源-腾讯云容器镜像、模型来源-资源组、模型来源-数据源”。</p>
	VolumeMounts []*VolumeMount `json:"VolumeMounts,omitnil,omitempty" name:"VolumeMounts"`

	// <p>调度策略 [binpack] 优先占满整机，尽量避免碎卡（默认值）[spread] 优先分散在各个节点，确保服务高可用</p>
	SchedulingStrategy *string `json:"SchedulingStrategy,omitnil,omitempty" name:"SchedulingStrategy"`

	// <p>目标工作空间，不为0则进行迁移，源服务只允许在默认空间</p>
	TargetProjectId *int64 `json:"TargetProjectId,omitnil,omitempty" name:"TargetProjectId"`

	// <p>推理模板 ID，在内置大模型场景下使用</p>
	InferTemplateId *string `json:"InferTemplateId,omitnil,omitempty" name:"InferTemplateId"`

	// <p>服务的优先级</p><p>取值范围：[0, 9]</p>
	Priority *int64 `json:"Priority,omitnil,omitempty" name:"Priority"`
}

type ModifyModelServiceRequest struct {
	*tchttp.BaseRequest
	
	// <p>服务id</p>
	ServiceId *string `json:"ServiceId,omitnil,omitempty" name:"ServiceId"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>模型信息，需要挂载模型时填写</p>
	ModelInfo *ModelInfo `json:"ModelInfo,omitnil,omitempty" name:"ModelInfo"`

	// <p>镜像信息，配置服务运行所需的镜像地址等信息</p>
	ImageInfo *ImageInfo `json:"ImageInfo,omitnil,omitempty" name:"ImageInfo"`

	// <p>环境变量，可选参数，用于配置容器中的环境变量</p>
	Env []*EnvVar `json:"Env,omitnil,omitempty" name:"Env"`

	// <p>资源描述，指定预付费模式下的cpu,mem,gpu等信息，后付费无需填写</p>
	Resources *ResourceInfo `json:"Resources,omitnil,omitempty" name:"Resources"`

	// <p>使用DescribeBillingSpecs接口返回的规格列表中的值，或者参考实例列表:<br>TI.S.MEDIUM.POST    2C4G<br>TI.S.LARGE.POST    4C8G<br>TI.S.2XLARGE16.POST    8C16G<br>TI.S.2XLARGE32.POST    8C32G<br>TI.S.4XLARGE32.POST    16C32G<br>TI.S.4XLARGE64.POST    16C64G<br>TI.S.6XLARGE48.POST    24C48G<br>TI.S.6XLARGE96.POST    24C96G<br>TI.S.8XLARGE64.POST    32C64G<br>TI.S.8XLARGE128.POST 32C128G<br>TI.GN7.LARGE20.POST    4C20G T4<em>1/4<br>TI.GN7.2XLARGE40.POST    10C40G T4</em>1/2<br>TI.GN7.2XLARGE32.POST    8C32G T4<em>1<br>TI.GN7.5XLARGE80.POST    20C80G T4</em>1<br>TI.GN7.8XLARGE128.POST    32C128G T4<em>1<br>TI.GN7.10XLARGE160.POST    40C160G T4</em>2<br>TI.GN7.20XLARGE320.POST    80C320G T4*4</p>
	InstanceType *string `json:"InstanceType,omitnil,omitempty" name:"InstanceType"`

	// <p>扩缩容类型 支持：自动 - &quot;AUTO&quot;, 手动 - &quot;MANUAL&quot;</p>
	ScaleMode *string `json:"ScaleMode,omitnil,omitempty" name:"ScaleMode"`

	// <p>实例数量, 不同计费模式和调节模式下对应关系如下<br>PREPAID 和 POSTPAID_BY_HOUR:<br>手动调节模式下对应 实例数量<br>自动调节模式下对应 基于时间的默认策略的实例数量<br>HYBRID_PAID:<br>后付费实例手动调节模式下对应 实例数量<br>后付费实例自动调节模式下对应 时间策略的默认策略的实例数量</p>
	Replicas *int64 `json:"Replicas,omitnil,omitempty" name:"Replicas"`

	// <p>自动伸缩信息</p>
	HorizontalPodAutoscaler *HorizontalPodAutoscaler `json:"HorizontalPodAutoscaler,omitnil,omitempty" name:"HorizontalPodAutoscaler"`

	// <p>是否开启日志投递，开启后需填写配置投递到指定cls</p>
	LogEnable *bool `json:"LogEnable,omitnil,omitempty" name:"LogEnable"`

	// <p>日志配置，需要投递服务日志到指定cls时填写</p>
	LogConfig *LogConfig `json:"LogConfig,omitnil,omitempty" name:"LogConfig"`

	// <p>特殊更新行为： &quot;STOP&quot;: 停止, &quot;RESUME&quot;: 重启, &quot;SCALE&quot;: 扩缩容, 存在这些特殊更新行为时，会忽略其他更新字段</p>
	ServiceAction *string `json:"ServiceAction,omitnil,omitempty" name:"ServiceAction"`

	// <p>服务的描述</p>
	ServiceDescription *string `json:"ServiceDescription,omitnil,omitempty" name:"ServiceDescription"`

	// <p>自动伸缩策略</p>
	ScaleStrategy *string `json:"ScaleStrategy,omitnil,omitempty" name:"ScaleStrategy"`

	// <p>自动伸缩策略配置 HPA : 通过HPA进行弹性伸缩 CRON 通过定时任务进行伸缩</p>
	CronScaleJobs []*CronScaleJob `json:"CronScaleJobs,omitnil,omitempty" name:"CronScaleJobs"`

	// <p>计费模式[HYBRID_PAID]时生效, 用于标识混合计费模式下的预付费实例数, 若不填则默认为1</p>
	HybridBillingPrepaidReplicas *int64 `json:"HybridBillingPrepaidReplicas,omitnil,omitempty" name:"HybridBillingPrepaidReplicas"`

	// <p>是否开启模型的热更新。默认不开启</p>
	ModelHotUpdateEnable *bool `json:"ModelHotUpdateEnable,omitnil,omitempty" name:"ModelHotUpdateEnable"`

	// <p>定时停止配置</p>
	ScheduledAction *ScheduledAction `json:"ScheduledAction,omitnil,omitempty" name:"ScheduledAction"`

	// <p>服务限速限流相关配置</p>
	ServiceLimit *ServiceLimit `json:"ServiceLimit,omitnil,omitempty" name:"ServiceLimit"`

	// <p>挂载配置，目前只支持CFS</p>
	VolumeMount *VolumeMount `json:"VolumeMount,omitnil,omitempty" name:"VolumeMount"`

	// <p>是否开启模型的加速, 仅对StableDiffusion(动态加速)格式的模型有效。默认不开启</p>
	ModelTurboEnable *bool `json:"ModelTurboEnable,omitnil,omitempty" name:"ModelTurboEnable"`

	// <p>服务的启动命令，如遇特殊字符导致配置失败，可使用CommandBase64参数</p>
	Command *string `json:"Command,omitnil,omitempty" name:"Command"`

	// <p>是否开启TIONE内网访问外部，此功能仅支持后付费机型与从TIONE平台购买的预付费机型；使用从CVM选择资源组时此配置不生效。</p>
	ServiceEIP *ServiceEIP `json:"ServiceEIP,omitnil,omitempty" name:"ServiceEIP"`

	// <p>服务的启动命令，以base64格式进行输入，与Command同时配置时，仅当前参数生效</p>
	CommandBase64 *string `json:"CommandBase64,omitnil,omitempty" name:"CommandBase64"`

	// <p>服务端口，仅在非内置镜像时生效，默认8501。不支持输入8501-8510,6006,9092</p>
	ServicePort *int64 `json:"ServicePort,omitnil,omitempty" name:"ServicePort"`

	// <p>单副本下的实例数，仅在部署类型为DIST时生效，默认1</p>
	InstancePerReplicas *int64 `json:"InstancePerReplicas,omitnil,omitempty" name:"InstancePerReplicas"`

	// <p>服务的优雅退出时限。单位为秒，默认值为30，最小为1</p>
	TerminationGracePeriodSeconds *int64 `json:"TerminationGracePeriodSeconds,omitnil,omitempty" name:"TerminationGracePeriodSeconds"`

	// <p>服务实例停止前执行的命令，执行完毕或执行时间超过优雅退出时限后实例结束</p>
	PreStopCommand []*string `json:"PreStopCommand,omitnil,omitempty" name:"PreStopCommand"`

	// <p>是否启动grpc端口</p>
	GrpcEnable *bool `json:"GrpcEnable,omitnil,omitempty" name:"GrpcEnable"`

	// <p>健康探针</p>
	HealthProbe *HealthProbe `json:"HealthProbe,omitnil,omitempty" name:"HealthProbe"`

	// <p>滚动更新策略</p>
	RollingUpdate *RollingUpdate `json:"RollingUpdate,omitnil,omitempty" name:"RollingUpdate"`

	// <p>sidecar配置</p>
	Sidecar *SidecarSpec `json:"Sidecar,omitnil,omitempty" name:"Sidecar"`

	// <p>资源组 id</p>
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// <p>数据盘批量挂载配置，当前仅支持CFS，仅针对“模型来源-腾讯云存储、模型来源-腾讯云容器镜像、模型来源-资源组、模型来源-数据源”。</p>
	VolumeMounts []*VolumeMount `json:"VolumeMounts,omitnil,omitempty" name:"VolumeMounts"`

	// <p>调度策略 [binpack] 优先占满整机，尽量避免碎卡（默认值）[spread] 优先分散在各个节点，确保服务高可用</p>
	SchedulingStrategy *string `json:"SchedulingStrategy,omitnil,omitempty" name:"SchedulingStrategy"`

	// <p>目标工作空间，不为0则进行迁移，源服务只允许在默认空间</p>
	TargetProjectId *int64 `json:"TargetProjectId,omitnil,omitempty" name:"TargetProjectId"`

	// <p>推理模板 ID，在内置大模型场景下使用</p>
	InferTemplateId *string `json:"InferTemplateId,omitnil,omitempty" name:"InferTemplateId"`

	// <p>服务的优先级</p><p>取值范围：[0, 9]</p>
	Priority *int64 `json:"Priority,omitnil,omitempty" name:"Priority"`
}

func (r *ModifyModelServiceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyModelServiceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ServiceId")
	delete(f, "TiProjectId")
	delete(f, "ModelInfo")
	delete(f, "ImageInfo")
	delete(f, "Env")
	delete(f, "Resources")
	delete(f, "InstanceType")
	delete(f, "ScaleMode")
	delete(f, "Replicas")
	delete(f, "HorizontalPodAutoscaler")
	delete(f, "LogEnable")
	delete(f, "LogConfig")
	delete(f, "ServiceAction")
	delete(f, "ServiceDescription")
	delete(f, "ScaleStrategy")
	delete(f, "CronScaleJobs")
	delete(f, "HybridBillingPrepaidReplicas")
	delete(f, "ModelHotUpdateEnable")
	delete(f, "ScheduledAction")
	delete(f, "ServiceLimit")
	delete(f, "VolumeMount")
	delete(f, "ModelTurboEnable")
	delete(f, "Command")
	delete(f, "ServiceEIP")
	delete(f, "CommandBase64")
	delete(f, "ServicePort")
	delete(f, "InstancePerReplicas")
	delete(f, "TerminationGracePeriodSeconds")
	delete(f, "PreStopCommand")
	delete(f, "GrpcEnable")
	delete(f, "HealthProbe")
	delete(f, "RollingUpdate")
	delete(f, "Sidecar")
	delete(f, "ResourceGroupId")
	delete(f, "VolumeMounts")
	delete(f, "SchedulingStrategy")
	delete(f, "TargetProjectId")
	delete(f, "InferTemplateId")
	delete(f, "Priority")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyModelServiceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyModelServiceResponseParams struct {
	// <p>生成的模型服务</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Service *Service `json:"Service,omitnil,omitempty" name:"Service"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyModelServiceResponse struct {
	*tchttp.BaseResponse
	Response *ModifyModelServiceResponseParams `json:"Response"`
}

func (r *ModifyModelServiceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyModelServiceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyNotebookRequestParams struct {
	// <p>notebook id</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>名称。不超过60个字符，仅支持中英文、数字、下划线&quot;_&quot;、短横&quot;-&quot;，只能以中英文、数字开头</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>（不允许修改）计算资源付费模式 ，可选值为：<br>PREPAID：预付费，即包年包月<br>POSTPAID_BY_HOUR：按小时后付费</p>
	ChargeType *string `json:"ChargeType,omitnil,omitempty" name:"ChargeType"`

	// <p>计算资源配置</p>
	ResourceConf *ResourceConf `json:"ResourceConf,omitnil,omitempty" name:"ResourceConf"`

	// <p>是否自动停止</p>
	AutoStopping *bool `json:"AutoStopping,omitnil,omitempty" name:"AutoStopping"`

	// <p>是否访问公网</p>
	DirectInternetAccess *bool `json:"DirectInternetAccess,omitnil,omitempty" name:"DirectInternetAccess"`

	// <p>是否ROOT权限</p>
	RootAccess *bool `json:"RootAccess,omitnil,omitempty" name:"RootAccess"`

	// <p>是否上报日志</p>
	LogEnable *bool `json:"LogEnable,omitnil,omitempty" name:"LogEnable"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>资源组ID(for预付费)</p>
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// <p>（不允许修改）Vpc-Id</p>
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// <p>（不允许修改）子网Id</p>
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`

	// <p>存储卷大小，单位GB</p>
	VolumeSizeInGB *uint64 `json:"VolumeSizeInGB,omitnil,omitempty" name:"VolumeSizeInGB"`

	// <p>（不允许修改）存储的类型。取值包含：<br>    FREE:    预付费的免费存储<br>    CLOUD_PREMIUM： 高性能云硬盘<br>    CLOUD_SSD： SSD云硬盘<br>    CFS:     CFS存储，包含NFS和turbo</p>
	VolumeSourceType *string `json:"VolumeSourceType,omitnil,omitempty" name:"VolumeSourceType"`

	// <p>（不允许修改）CFS存储的配置</p>
	VolumeSourceCFS *CFSConfig `json:"VolumeSourceCFS,omitnil,omitempty" name:"VolumeSourceCFS"`

	// <p>日志配置</p>
	LogConfig *LogConfig `json:"LogConfig,omitnil,omitempty" name:"LogConfig"`

	// <p>生命周期脚本的ID</p>
	LifecycleScriptId *string `json:"LifecycleScriptId,omitnil,omitempty" name:"LifecycleScriptId"`

	// <p>默认GIT存储库的ID</p>
	DefaultCodeRepoId *string `json:"DefaultCodeRepoId,omitnil,omitempty" name:"DefaultCodeRepoId"`

	// <p>其他GIT存储库的ID，最多3个</p>
	AdditionalCodeRepoIds []*string `json:"AdditionalCodeRepoIds,omitnil,omitempty" name:"AdditionalCodeRepoIds"`

	// <p>自动停止时间，单位小时</p>
	AutomaticStopTime *int64 `json:"AutomaticStopTime,omitnil,omitempty" name:"AutomaticStopTime"`

	// <p>标签配置</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>数据配置，只支持WEDATA_HDFS</p>
	DataConfigs []*DataConfig `json:"DataConfigs,omitnil,omitempty" name:"DataConfigs"`

	// <p>镜像信息</p>
	ImageInfo *ImageInfo `json:"ImageInfo,omitnil,omitempty" name:"ImageInfo"`

	// <p>镜像类型，包括SYSTEM、TCR、CCR</p>
	ImageType *string `json:"ImageType,omitnil,omitempty" name:"ImageType"`

	// <p>SSH配置</p>
	SSHConfig *SSHConfig `json:"SSHConfig,omitnil,omitempty" name:"SSHConfig"`

	// <p>自定义环境变量</p>
	Envs []*EnvVar `json:"Envs,omitnil,omitempty" name:"Envs"`

	// <p>暴露容器端口配置</p>
	ExposePortConfig *ExposePortConfig `json:"ExposePortConfig,omitnil,omitempty" name:"ExposePortConfig"`

	// <p>系统盘信息</p>
	SystemDiskConfig *SystemDiskConfig `json:"SystemDiskConfig,omitnil,omitempty" name:"SystemDiskConfig"`

	// <p>描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>Isaac Sim GUI 配置</p>
	IsaacSimConfig *IsaacSimConfig `json:"IsaacSimConfig,omitnil,omitempty" name:"IsaacSimConfig"`

	// <p>开发机 worker 配置</p>
	WorkerConfig *WorkerConfig `json:"WorkerConfig,omitnil,omitempty" name:"WorkerConfig"`

	// <p>资源供应属性</p>
	ResourceSupplyAttribute *ResourceSupplyAttribute `json:"ResourceSupplyAttribute,omitnil,omitempty" name:"ResourceSupplyAttribute"`

	// <p>队列ID</p>
	Queues []*string `json:"Queues,omitnil,omitempty" name:"Queues"`

	// <p>开发机调度策略</p>
	SchedulePolicy *NotebookSchedulePolicy `json:"SchedulePolicy,omitnil,omitempty" name:"SchedulePolicy"`
}

type ModifyNotebookRequest struct {
	*tchttp.BaseRequest
	
	// <p>notebook id</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>名称。不超过60个字符，仅支持中英文、数字、下划线&quot;_&quot;、短横&quot;-&quot;，只能以中英文、数字开头</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>（不允许修改）计算资源付费模式 ，可选值为：<br>PREPAID：预付费，即包年包月<br>POSTPAID_BY_HOUR：按小时后付费</p>
	ChargeType *string `json:"ChargeType,omitnil,omitempty" name:"ChargeType"`

	// <p>计算资源配置</p>
	ResourceConf *ResourceConf `json:"ResourceConf,omitnil,omitempty" name:"ResourceConf"`

	// <p>是否自动停止</p>
	AutoStopping *bool `json:"AutoStopping,omitnil,omitempty" name:"AutoStopping"`

	// <p>是否访问公网</p>
	DirectInternetAccess *bool `json:"DirectInternetAccess,omitnil,omitempty" name:"DirectInternetAccess"`

	// <p>是否ROOT权限</p>
	RootAccess *bool `json:"RootAccess,omitnil,omitempty" name:"RootAccess"`

	// <p>是否上报日志</p>
	LogEnable *bool `json:"LogEnable,omitnil,omitempty" name:"LogEnable"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>资源组ID(for预付费)</p>
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// <p>（不允许修改）Vpc-Id</p>
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// <p>（不允许修改）子网Id</p>
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`

	// <p>存储卷大小，单位GB</p>
	VolumeSizeInGB *uint64 `json:"VolumeSizeInGB,omitnil,omitempty" name:"VolumeSizeInGB"`

	// <p>（不允许修改）存储的类型。取值包含：<br>    FREE:    预付费的免费存储<br>    CLOUD_PREMIUM： 高性能云硬盘<br>    CLOUD_SSD： SSD云硬盘<br>    CFS:     CFS存储，包含NFS和turbo</p>
	VolumeSourceType *string `json:"VolumeSourceType,omitnil,omitempty" name:"VolumeSourceType"`

	// <p>（不允许修改）CFS存储的配置</p>
	VolumeSourceCFS *CFSConfig `json:"VolumeSourceCFS,omitnil,omitempty" name:"VolumeSourceCFS"`

	// <p>日志配置</p>
	LogConfig *LogConfig `json:"LogConfig,omitnil,omitempty" name:"LogConfig"`

	// <p>生命周期脚本的ID</p>
	LifecycleScriptId *string `json:"LifecycleScriptId,omitnil,omitempty" name:"LifecycleScriptId"`

	// <p>默认GIT存储库的ID</p>
	DefaultCodeRepoId *string `json:"DefaultCodeRepoId,omitnil,omitempty" name:"DefaultCodeRepoId"`

	// <p>其他GIT存储库的ID，最多3个</p>
	AdditionalCodeRepoIds []*string `json:"AdditionalCodeRepoIds,omitnil,omitempty" name:"AdditionalCodeRepoIds"`

	// <p>自动停止时间，单位小时</p>
	AutomaticStopTime *int64 `json:"AutomaticStopTime,omitnil,omitempty" name:"AutomaticStopTime"`

	// <p>标签配置</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>数据配置，只支持WEDATA_HDFS</p>
	DataConfigs []*DataConfig `json:"DataConfigs,omitnil,omitempty" name:"DataConfigs"`

	// <p>镜像信息</p>
	ImageInfo *ImageInfo `json:"ImageInfo,omitnil,omitempty" name:"ImageInfo"`

	// <p>镜像类型，包括SYSTEM、TCR、CCR</p>
	ImageType *string `json:"ImageType,omitnil,omitempty" name:"ImageType"`

	// <p>SSH配置</p>
	SSHConfig *SSHConfig `json:"SSHConfig,omitnil,omitempty" name:"SSHConfig"`

	// <p>自定义环境变量</p>
	Envs []*EnvVar `json:"Envs,omitnil,omitempty" name:"Envs"`

	// <p>暴露容器端口配置</p>
	ExposePortConfig *ExposePortConfig `json:"ExposePortConfig,omitnil,omitempty" name:"ExposePortConfig"`

	// <p>系统盘信息</p>
	SystemDiskConfig *SystemDiskConfig `json:"SystemDiskConfig,omitnil,omitempty" name:"SystemDiskConfig"`

	// <p>描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>Isaac Sim GUI 配置</p>
	IsaacSimConfig *IsaacSimConfig `json:"IsaacSimConfig,omitnil,omitempty" name:"IsaacSimConfig"`

	// <p>开发机 worker 配置</p>
	WorkerConfig *WorkerConfig `json:"WorkerConfig,omitnil,omitempty" name:"WorkerConfig"`

	// <p>资源供应属性</p>
	ResourceSupplyAttribute *ResourceSupplyAttribute `json:"ResourceSupplyAttribute,omitnil,omitempty" name:"ResourceSupplyAttribute"`

	// <p>队列ID</p>
	Queues []*string `json:"Queues,omitnil,omitempty" name:"Queues"`

	// <p>开发机调度策略</p>
	SchedulePolicy *NotebookSchedulePolicy `json:"SchedulePolicy,omitnil,omitempty" name:"SchedulePolicy"`
}

func (r *ModifyNotebookRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyNotebookRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Id")
	delete(f, "Name")
	delete(f, "ChargeType")
	delete(f, "ResourceConf")
	delete(f, "AutoStopping")
	delete(f, "DirectInternetAccess")
	delete(f, "RootAccess")
	delete(f, "LogEnable")
	delete(f, "TiProjectId")
	delete(f, "ResourceGroupId")
	delete(f, "VpcId")
	delete(f, "SubnetId")
	delete(f, "VolumeSizeInGB")
	delete(f, "VolumeSourceType")
	delete(f, "VolumeSourceCFS")
	delete(f, "LogConfig")
	delete(f, "LifecycleScriptId")
	delete(f, "DefaultCodeRepoId")
	delete(f, "AdditionalCodeRepoIds")
	delete(f, "AutomaticStopTime")
	delete(f, "Tags")
	delete(f, "DataConfigs")
	delete(f, "ImageInfo")
	delete(f, "ImageType")
	delete(f, "SSHConfig")
	delete(f, "Envs")
	delete(f, "ExposePortConfig")
	delete(f, "SystemDiskConfig")
	delete(f, "Description")
	delete(f, "IsaacSimConfig")
	delete(f, "WorkerConfig")
	delete(f, "ResourceSupplyAttribute")
	delete(f, "Queues")
	delete(f, "SchedulePolicy")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyNotebookRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyNotebookResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyNotebookResponse struct {
	*tchttp.BaseResponse
	Response *ModifyNotebookResponseParams `json:"Response"`
}

func (r *ModifyNotebookResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyNotebookResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyNotebookTagsRequestParams struct {
	// Notebook Id
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// Notebook修改标签集合
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`
}

type ModifyNotebookTagsRequest struct {
	*tchttp.BaseRequest
	
	// Notebook Id
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// Notebook修改标签集合
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`
}

func (r *ModifyNotebookTagsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyNotebookTagsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Id")
	delete(f, "TiProjectId")
	delete(f, "Tags")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyNotebookTagsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyNotebookTagsResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyNotebookTagsResponse struct {
	*tchttp.BaseResponse
	Response *ModifyNotebookTagsResponseParams `json:"Response"`
}

func (r *ModifyNotebookTagsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyNotebookTagsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyObjectiveEvaluationMetricsWeightsRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 任务ID
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 数据集与指标权重
	DatasetWeights []*WeightsOfDataset `json:"DatasetWeights,omitnil,omitempty" name:"DatasetWeights"`
}

type ModifyObjectiveEvaluationMetricsWeightsRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 任务ID
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 数据集与指标权重
	DatasetWeights []*WeightsOfDataset `json:"DatasetWeights,omitnil,omitempty" name:"DatasetWeights"`
}

func (r *ModifyObjectiveEvaluationMetricsWeightsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyObjectiveEvaluationMetricsWeightsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "TaskId")
	delete(f, "DatasetWeights")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyObjectiveEvaluationMetricsWeightsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyObjectiveEvaluationMetricsWeightsResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyObjectiveEvaluationMetricsWeightsResponse struct {
	*tchttp.BaseResponse
	Response *ModifyObjectiveEvaluationMetricsWeightsResponseParams `json:"Response"`
}

func (r *ModifyObjectiveEvaluationMetricsWeightsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyObjectiveEvaluationMetricsWeightsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyObjectiveEvaluationNameRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 任务ID
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 任务名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`
}

type ModifyObjectiveEvaluationNameRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 任务ID
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 任务名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`
}

func (r *ModifyObjectiveEvaluationNameRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyObjectiveEvaluationNameRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "TaskId")
	delete(f, "Name")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyObjectiveEvaluationNameRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyObjectiveEvaluationNameResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyObjectiveEvaluationNameResponse struct {
	*tchttp.BaseResponse
	Response *ModifyObjectiveEvaluationNameResponseParams `json:"Response"`
}

func (r *ModifyObjectiveEvaluationNameResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyObjectiveEvaluationNameResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyObjectiveEvaluationRequestParams struct {
	// <p>任务ID</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>评测集</p>
	InputDatasets []*SimpleCFSConfig `json:"InputDatasets,omitnil,omitempty" name:"InputDatasets"`

	// <p>模型配置</p>
	Models []*EvalModel `json:"Models,omitnil,omitempty" name:"Models"`

	// <p>描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>创建来源</p>
	CreateSource *string `json:"CreateSource,omitnil,omitempty" name:"CreateSource"`

	// <p>计费</p>
	ChargeType *string `json:"ChargeType,omitnil,omitempty" name:"ChargeType"`

	// <p>资源</p>
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// <p>预付费资源</p>
	Resources *ResourceInfo `json:"Resources,omitnil,omitempty" name:"Resources"`

	// <p>资源类型</p>
	InstanceType *string `json:"InstanceType,omitnil,omitempty" name:"InstanceType"`

	// <p>资源组名称</p>
	ResourceGroupName *string `json:"ResourceGroupName,omitnil,omitempty" name:"ResourceGroupName"`

	// <p>部署类型</p>
	DeployType *string `json:"DeployType,omitnil,omitempty" name:"DeployType"`

	// <p>单副本下的实例数，仅在部署类型为DIST时生效，默认1</p>
	InstancePerReplicas *int64 `json:"InstancePerReplicas,omitnil,omitempty" name:"InstancePerReplicas"`

	// <p>标签</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>后付费资源信息</p>
	InstanceTypeAlias *string `json:"InstanceTypeAlias,omitnil,omitempty" name:"InstanceTypeAlias"`

	// <p>评测脚本资源</p>
	JobResource *EvaluationResource `json:"JobResource,omitnil,omitempty" name:"JobResource"`

	// <p>评测模式</p>
	Mode *string `json:"Mode,omitnil,omitempty" name:"Mode"`

	// <p>资源组类型</p>
	ResourceGroupSWType *string `json:"ResourceGroupSWType,omitnil,omitempty" name:"ResourceGroupSWType"`

	// <p>评测模板</p>
	EvaluationTemplate *EvaluationTemplate `json:"EvaluationTemplate,omitnil,omitempty" name:"EvaluationTemplate"`

	// <p>评测次数（默认为1）</p>
	Repetition *uint64 `json:"Repetition,omitnil,omitempty" name:"Repetition"`

	// <p>资源供应属性；SupplyType: TIDE 潮汐 / SPOT 竞价 / 空</p>
	ResourceSupplyAttribute *ResourceSupplyAttribute `json:"ResourceSupplyAttribute,omitnil,omitempty" name:"ResourceSupplyAttribute"`
}

type ModifyObjectiveEvaluationRequest struct {
	*tchttp.BaseRequest
	
	// <p>任务ID</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>评测集</p>
	InputDatasets []*SimpleCFSConfig `json:"InputDatasets,omitnil,omitempty" name:"InputDatasets"`

	// <p>模型配置</p>
	Models []*EvalModel `json:"Models,omitnil,omitempty" name:"Models"`

	// <p>描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>创建来源</p>
	CreateSource *string `json:"CreateSource,omitnil,omitempty" name:"CreateSource"`

	// <p>计费</p>
	ChargeType *string `json:"ChargeType,omitnil,omitempty" name:"ChargeType"`

	// <p>资源</p>
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// <p>预付费资源</p>
	Resources *ResourceInfo `json:"Resources,omitnil,omitempty" name:"Resources"`

	// <p>资源类型</p>
	InstanceType *string `json:"InstanceType,omitnil,omitempty" name:"InstanceType"`

	// <p>资源组名称</p>
	ResourceGroupName *string `json:"ResourceGroupName,omitnil,omitempty" name:"ResourceGroupName"`

	// <p>部署类型</p>
	DeployType *string `json:"DeployType,omitnil,omitempty" name:"DeployType"`

	// <p>单副本下的实例数，仅在部署类型为DIST时生效，默认1</p>
	InstancePerReplicas *int64 `json:"InstancePerReplicas,omitnil,omitempty" name:"InstancePerReplicas"`

	// <p>标签</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>后付费资源信息</p>
	InstanceTypeAlias *string `json:"InstanceTypeAlias,omitnil,omitempty" name:"InstanceTypeAlias"`

	// <p>评测脚本资源</p>
	JobResource *EvaluationResource `json:"JobResource,omitnil,omitempty" name:"JobResource"`

	// <p>评测模式</p>
	Mode *string `json:"Mode,omitnil,omitempty" name:"Mode"`

	// <p>资源组类型</p>
	ResourceGroupSWType *string `json:"ResourceGroupSWType,omitnil,omitempty" name:"ResourceGroupSWType"`

	// <p>评测模板</p>
	EvaluationTemplate *EvaluationTemplate `json:"EvaluationTemplate,omitnil,omitempty" name:"EvaluationTemplate"`

	// <p>评测次数（默认为1）</p>
	Repetition *uint64 `json:"Repetition,omitnil,omitempty" name:"Repetition"`

	// <p>资源供应属性；SupplyType: TIDE 潮汐 / SPOT 竞价 / 空</p>
	ResourceSupplyAttribute *ResourceSupplyAttribute `json:"ResourceSupplyAttribute,omitnil,omitempty" name:"ResourceSupplyAttribute"`
}

func (r *ModifyObjectiveEvaluationRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyObjectiveEvaluationRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TaskId")
	delete(f, "TiProjectId")
	delete(f, "Name")
	delete(f, "InputDatasets")
	delete(f, "Models")
	delete(f, "Description")
	delete(f, "CreateSource")
	delete(f, "ChargeType")
	delete(f, "ResourceGroupId")
	delete(f, "Resources")
	delete(f, "InstanceType")
	delete(f, "ResourceGroupName")
	delete(f, "DeployType")
	delete(f, "InstancePerReplicas")
	delete(f, "Tags")
	delete(f, "InstanceTypeAlias")
	delete(f, "JobResource")
	delete(f, "Mode")
	delete(f, "ResourceGroupSWType")
	delete(f, "EvaluationTemplate")
	delete(f, "Repetition")
	delete(f, "ResourceSupplyAttribute")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyObjectiveEvaluationRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyObjectiveEvaluationResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyObjectiveEvaluationResponse struct {
	*tchttp.BaseResponse
	Response *ModifyObjectiveEvaluationResponseParams `json:"Response"`
}

func (r *ModifyObjectiveEvaluationResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyObjectiveEvaluationResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyObjevalTagsRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 评测ID
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 标签
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`
}

type ModifyObjevalTagsRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 评测ID
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 标签
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`
}

func (r *ModifyObjevalTagsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyObjevalTagsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "TaskId")
	delete(f, "Tags")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyObjevalTagsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyObjevalTagsResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyObjevalTagsResponse struct {
	*tchttp.BaseResponse
	Response *ModifyObjevalTagsResponseParams `json:"Response"`
}

func (r *ModifyObjevalTagsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyObjevalTagsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyPerformanceEvaluationConclusionConfigRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>任务ID</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>性能评测模型整体结论</p>
	ModelMetricConclusionConfigList []*ModelMetricConclusionConfig `json:"ModelMetricConclusionConfigList,omitnil,omitempty" name:"ModelMetricConclusionConfigList"`
}

type ModifyPerformanceEvaluationConclusionConfigRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>任务ID</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>性能评测模型整体结论</p>
	ModelMetricConclusionConfigList []*ModelMetricConclusionConfig `json:"ModelMetricConclusionConfigList,omitnil,omitempty" name:"ModelMetricConclusionConfigList"`
}

func (r *ModifyPerformanceEvaluationConclusionConfigRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyPerformanceEvaluationConclusionConfigRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "TaskId")
	delete(f, "ModelMetricConclusionConfigList")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyPerformanceEvaluationConclusionConfigRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyPerformanceEvaluationConclusionConfigResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyPerformanceEvaluationConclusionConfigResponse struct {
	*tchttp.BaseResponse
	Response *ModifyPerformanceEvaluationConclusionConfigResponseParams `json:"Response"`
}

func (r *ModifyPerformanceEvaluationConclusionConfigResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyPerformanceEvaluationConclusionConfigResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyPerformanceEvaluationRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>压测配置</p>
	PerformanceEvaluation *PerformanceEvaluation `json:"PerformanceEvaluation,omitnil,omitempty" name:"PerformanceEvaluation"`

	// <p>接口修改内容</p>
	ModificationField *PerformanceEvaluation `json:"ModificationField,omitnil,omitempty" name:"ModificationField"`
}

type ModifyPerformanceEvaluationRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>压测配置</p>
	PerformanceEvaluation *PerformanceEvaluation `json:"PerformanceEvaluation,omitnil,omitempty" name:"PerformanceEvaluation"`

	// <p>接口修改内容</p>
	ModificationField *PerformanceEvaluation `json:"ModificationField,omitnil,omitempty" name:"ModificationField"`
}

func (r *ModifyPerformanceEvaluationRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyPerformanceEvaluationRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "PerformanceEvaluation")
	delete(f, "ModificationField")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyPerformanceEvaluationRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyPerformanceEvaluationResponseParams struct {
	// <p>任务id</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyPerformanceEvaluationResponse struct {
	*tchttp.BaseResponse
	Response *ModifyPerformanceEvaluationResponseParams `json:"Response"`
}

func (r *ModifyPerformanceEvaluationResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyPerformanceEvaluationResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyRoleAccessRulesRequestParams struct {

}

type ModifyRoleAccessRulesRequest struct {
	*tchttp.BaseRequest
	
}

func (r *ModifyRoleAccessRulesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyRoleAccessRulesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyRoleAccessRulesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyRoleAccessRulesResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyRoleAccessRulesResponse struct {
	*tchttp.BaseResponse
	Response *ModifyRoleAccessRulesResponseParams `json:"Response"`
}

func (r *ModifyRoleAccessRulesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyRoleAccessRulesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyRoleRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>角色ID</p>
	RoleId *string `json:"RoleId,omitnil,omitempty" name:"RoleId"`

	// <p>角色名称</p>
	RoleName *string `json:"RoleName,omitnil,omitempty" name:"RoleName"`

	// <p>描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`
}

type ModifyRoleRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>角色ID</p>
	RoleId *string `json:"RoleId,omitnil,omitempty" name:"RoleId"`

	// <p>角色名称</p>
	RoleName *string `json:"RoleName,omitnil,omitempty" name:"RoleName"`

	// <p>描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`
}

func (r *ModifyRoleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyRoleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "RoleId")
	delete(f, "RoleName")
	delete(f, "Description")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyRoleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyRoleResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyRoleResponse struct {
	*tchttp.BaseResponse
	Response *ModifyRoleResponseParams `json:"Response"`
}

func (r *ModifyRoleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyRoleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyRoleUserGrantRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>角色ID列表</p>
	RoleIds []*string `json:"RoleIds,omitnil,omitempty" name:"RoleIds"`

	// <p>用户UIN列表</p>
	SubUins []*string `json:"SubUins,omitnil,omitempty" name:"SubUins"`

	// <p>授权方式</p>
	Grant *string `json:"Grant,omitnil,omitempty" name:"Grant"`
}

type ModifyRoleUserGrantRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>角色ID列表</p>
	RoleIds []*string `json:"RoleIds,omitnil,omitempty" name:"RoleIds"`

	// <p>用户UIN列表</p>
	SubUins []*string `json:"SubUins,omitnil,omitempty" name:"SubUins"`

	// <p>授权方式</p>
	Grant *string `json:"Grant,omitnil,omitempty" name:"Grant"`
}

func (r *ModifyRoleUserGrantRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyRoleUserGrantRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "RoleIds")
	delete(f, "SubUins")
	delete(f, "Grant")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyRoleUserGrantRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyRoleUserGrantResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyRoleUserGrantResponse struct {
	*tchttp.BaseResponse
	Response *ModifyRoleUserGrantResponseParams `json:"Response"`
}

func (r *ModifyRoleUserGrantResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyRoleUserGrantResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyServiceGroupWeightsRequestParams struct {
	// 服务组id
	ServiceGroupId *string `json:"ServiceGroupId,omitnil,omitempty" name:"ServiceGroupId"`

	// 权重设置
	Weights []*WeightEntry `json:"Weights,omitnil,omitempty" name:"Weights"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

type ModifyServiceGroupWeightsRequest struct {
	*tchttp.BaseRequest
	
	// 服务组id
	ServiceGroupId *string `json:"ServiceGroupId,omitnil,omitempty" name:"ServiceGroupId"`

	// 权重设置
	Weights []*WeightEntry `json:"Weights,omitnil,omitempty" name:"Weights"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

func (r *ModifyServiceGroupWeightsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyServiceGroupWeightsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ServiceGroupId")
	delete(f, "Weights")
	delete(f, "TiProjectId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyServiceGroupWeightsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyServiceGroupWeightsResponseParams struct {
	// 更新权重后的服务组信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	ServiceGroup *ServiceGroup `json:"ServiceGroup,omitnil,omitempty" name:"ServiceGroup"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyServiceGroupWeightsResponse struct {
	*tchttp.BaseResponse
	Response *ModifyServiceGroupWeightsResponseParams `json:"Response"`
}

func (r *ModifyServiceGroupWeightsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyServiceGroupWeightsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifySubevalTagsRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 评测ID
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 标签
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`
}

type ModifySubevalTagsRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 评测ID
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 标签
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`
}

func (r *ModifySubevalTagsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifySubevalTagsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "TaskId")
	delete(f, "Tags")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifySubevalTagsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifySubevalTagsResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifySubevalTagsResponse struct {
	*tchttp.BaseResponse
	Response *ModifySubevalTagsResponseParams `json:"Response"`
}

func (r *ModifySubevalTagsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifySubevalTagsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifySubjectiveEvaluationNameRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 任务ID
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 任务名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`
}

type ModifySubjectiveEvaluationNameRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 任务ID
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 任务名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`
}

func (r *ModifySubjectiveEvaluationNameRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifySubjectiveEvaluationNameRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "TaskId")
	delete(f, "Name")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifySubjectiveEvaluationNameRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifySubjectiveEvaluationNameResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifySubjectiveEvaluationNameResponse struct {
	*tchttp.BaseResponse
	Response *ModifySubjectiveEvaluationNameResponseParams `json:"Response"`
}

func (r *ModifySubjectiveEvaluationNameResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifySubjectiveEvaluationNameResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifySubjectiveEvaluationRequestParams struct {
	// 任务ID
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 评测集
	InputDatasets []*SimpleCFSConfig `json:"InputDatasets,omitnil,omitempty" name:"InputDatasets"`

	// 模型配置
	Models []*EvalModel `json:"Models,omitnil,omitempty" name:"Models"`

	// 评测输出配置
	Output *EvaluationOutput `json:"Output,omitnil,omitempty" name:"Output"`

	// 描述
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 计费
	ChargeType *string `json:"ChargeType,omitnil,omitempty" name:"ChargeType"`

	// 资源
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// 预付费资源
	Resources *ResourceInfo `json:"Resources,omitnil,omitempty" name:"Resources"`

	// 资源类型
	InstanceType *string `json:"InstanceType,omitnil,omitempty" name:"InstanceType"`

	// 资源组名称
	ResourceGroupName *string `json:"ResourceGroupName,omitnil,omitempty" name:"ResourceGroupName"`

	// 部署类型
	DeployType *string `json:"DeployType,omitnil,omitempty" name:"DeployType"`

	// 单副本下的实例数，仅在部署类型为DIST时生效，默认1
	InstancePerReplicas *int64 `json:"InstancePerReplicas,omitnil,omitempty" name:"InstancePerReplicas"`

	// 标签
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// 后付费资源信息
	InstanceTypeAlias *string `json:"InstanceTypeAlias,omitnil,omitempty" name:"InstanceTypeAlias"`

	// 资源组软件类型
	ResourceGroupSWType *string `json:"ResourceGroupSWType,omitnil,omitempty" name:"ResourceGroupSWType"`

	// <p>资源供应属性；SupplyType: TIDE 潮汐 / SPOT 竞价 / 空</p>
	ResourceSupplyAttribute *ResourceSupplyAttribute `json:"ResourceSupplyAttribute,omitnil,omitempty" name:"ResourceSupplyAttribute"`
}

type ModifySubjectiveEvaluationRequest struct {
	*tchttp.BaseRequest
	
	// 任务ID
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 评测集
	InputDatasets []*SimpleCFSConfig `json:"InputDatasets,omitnil,omitempty" name:"InputDatasets"`

	// 模型配置
	Models []*EvalModel `json:"Models,omitnil,omitempty" name:"Models"`

	// 评测输出配置
	Output *EvaluationOutput `json:"Output,omitnil,omitempty" name:"Output"`

	// 描述
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 计费
	ChargeType *string `json:"ChargeType,omitnil,omitempty" name:"ChargeType"`

	// 资源
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// 预付费资源
	Resources *ResourceInfo `json:"Resources,omitnil,omitempty" name:"Resources"`

	// 资源类型
	InstanceType *string `json:"InstanceType,omitnil,omitempty" name:"InstanceType"`

	// 资源组名称
	ResourceGroupName *string `json:"ResourceGroupName,omitnil,omitempty" name:"ResourceGroupName"`

	// 部署类型
	DeployType *string `json:"DeployType,omitnil,omitempty" name:"DeployType"`

	// 单副本下的实例数，仅在部署类型为DIST时生效，默认1
	InstancePerReplicas *int64 `json:"InstancePerReplicas,omitnil,omitempty" name:"InstancePerReplicas"`

	// 标签
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// 后付费资源信息
	InstanceTypeAlias *string `json:"InstanceTypeAlias,omitnil,omitempty" name:"InstanceTypeAlias"`

	// 资源组软件类型
	ResourceGroupSWType *string `json:"ResourceGroupSWType,omitnil,omitempty" name:"ResourceGroupSWType"`

	// <p>资源供应属性；SupplyType: TIDE 潮汐 / SPOT 竞价 / 空</p>
	ResourceSupplyAttribute *ResourceSupplyAttribute `json:"ResourceSupplyAttribute,omitnil,omitempty" name:"ResourceSupplyAttribute"`
}

func (r *ModifySubjectiveEvaluationRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifySubjectiveEvaluationRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TaskId")
	delete(f, "TiProjectId")
	delete(f, "Name")
	delete(f, "InputDatasets")
	delete(f, "Models")
	delete(f, "Output")
	delete(f, "Description")
	delete(f, "ChargeType")
	delete(f, "ResourceGroupId")
	delete(f, "Resources")
	delete(f, "InstanceType")
	delete(f, "ResourceGroupName")
	delete(f, "DeployType")
	delete(f, "InstancePerReplicas")
	delete(f, "Tags")
	delete(f, "InstanceTypeAlias")
	delete(f, "ResourceGroupSWType")
	delete(f, "ResourceSupplyAttribute")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifySubjectiveEvaluationRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifySubjectiveEvaluationResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifySubjectiveEvaluationResponse struct {
	*tchttp.BaseResponse
	Response *ModifySubjectiveEvaluationResponseParams `json:"Response"`
}

func (r *ModifySubjectiveEvaluationResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifySubjectiveEvaluationResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyTrainingTaskSchedulingPolicyRequestParams struct {
	// <p>训练任务 id</p>
	TrainingTaskId *string `json:"TrainingTaskId,omitnil,omitempty" name:"TrainingTaskId"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>是否开启跨资源组调度。缺省为 false，仅改优先级时若任务已开启需显式传 true，否则会被关闭。</p>
	CrossResourceGroupScheduling *bool `json:"CrossResourceGroupScheduling,omitnil,omitempty" name:"CrossResourceGroupScheduling"`

	// <p>调度策略</p>
	SchedulePolicy *SchedulePolicy `json:"SchedulePolicy,omitnil,omitempty" name:"SchedulePolicy"`
}

type ModifyTrainingTaskSchedulingPolicyRequest struct {
	*tchttp.BaseRequest
	
	// <p>训练任务 id</p>
	TrainingTaskId *string `json:"TrainingTaskId,omitnil,omitempty" name:"TrainingTaskId"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>是否开启跨资源组调度。缺省为 false，仅改优先级时若任务已开启需显式传 true，否则会被关闭。</p>
	CrossResourceGroupScheduling *bool `json:"CrossResourceGroupScheduling,omitnil,omitempty" name:"CrossResourceGroupScheduling"`

	// <p>调度策略</p>
	SchedulePolicy *SchedulePolicy `json:"SchedulePolicy,omitnil,omitempty" name:"SchedulePolicy"`
}

func (r *ModifyTrainingTaskSchedulingPolicyRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyTrainingTaskSchedulingPolicyRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TrainingTaskId")
	delete(f, "TiProjectId")
	delete(f, "CrossResourceGroupScheduling")
	delete(f, "SchedulePolicy")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyTrainingTaskSchedulingPolicyRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyTrainingTaskSchedulingPolicyResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyTrainingTaskSchedulingPolicyResponse struct {
	*tchttp.BaseResponse
	Response *ModifyTrainingTaskSchedulingPolicyResponseParams `json:"Response"`
}

func (r *ModifyTrainingTaskSchedulingPolicyResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyTrainingTaskSchedulingPolicyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyUserGrantRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>用户列表</p>
	SubUins []*string `json:"SubUins,omitnil,omitempty" name:"SubUins"`

	// <p>角色列表</p>
	RoleIds []*string `json:"RoleIds,omitnil,omitempty" name:"RoleIds"`

	// <p>授权类型</p>
	Grant *string `json:"Grant,omitnil,omitempty" name:"Grant"`
}

type ModifyUserGrantRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>用户列表</p>
	SubUins []*string `json:"SubUins,omitnil,omitempty" name:"SubUins"`

	// <p>角色列表</p>
	RoleIds []*string `json:"RoleIds,omitnil,omitempty" name:"RoleIds"`

	// <p>授权类型</p>
	Grant *string `json:"Grant,omitnil,omitempty" name:"Grant"`
}

func (r *ModifyUserGrantRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyUserGrantRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "SubUins")
	delete(f, "RoleIds")
	delete(f, "Grant")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyUserGrantRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyUserGrantResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyUserGrantResponse struct {
	*tchttp.BaseResponse
	Response *ModifyUserGrantResponseParams `json:"Response"`
}

func (r *ModifyUserGrantResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyUserGrantResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyWorkspaceMembersRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

type ModifyWorkspaceMembersRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

func (r *ModifyWorkspaceMembersRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyWorkspaceMembersRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyWorkspaceMembersRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyWorkspaceMembersResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyWorkspaceMembersResponse struct {
	*tchttp.BaseResponse
	Response *ModifyWorkspaceMembersResponseParams `json:"Response"`
}

func (r *ModifyWorkspaceMembersResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyWorkspaceMembersResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type MountConfigureInfo struct {
	// <p>数据源的相对路径，支持&lt;@subaccount&gt;这样的占位符</p>
	WorkDir *string `json:"WorkDir,omitnil,omitempty" name:"WorkDir"`
}

type MountInstanceInfo struct {
	// <p>类型英文名</p>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>存储实例ID</p>
	StorageId *string `json:"StorageId,omitnil,omitempty" name:"StorageId"`

	// <p>存储实例名称</p>
	StorageName *string `json:"StorageName,omitnil,omitempty" name:"StorageName"`

	// <p>状态</p><p>枚举值：</p><ul><li>0： 可挂载（正常）</li><li>1： 不可挂载（挂载限制）</li><li>2： 不可挂载（存储配置关闭）</li></ul>
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>额外配置</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ExtraConf *StorageExtraConf `json:"ExtraConf,omitnil,omitempty" name:"ExtraConf"`
}

type MountLimitInfo struct {
	// <p>数据源类型英文名</p>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>数据源所属存储实例ID</p>
	StorageId *string `json:"StorageId,omitnil,omitempty" name:"StorageId"`

	// <p>数据源所属存储实例名称</p>
	StorageName *string `json:"StorageName,omitnil,omitempty" name:"StorageName"`

	// <p>限制开关是否开启，只有开启时才有限制</p>
	LimitMount *bool `json:"LimitMount,omitnil,omitempty" name:"LimitMount"`

	// <p>创建者uin</p>
	Creator *string `json:"Creator,omitnil,omitempty" name:"Creator"`

	// <p>创建者名称</p>
	CreatorName *string `json:"CreatorName,omitnil,omitempty" name:"CreatorName"`

	// <p>创建时间, 格式为yyyy-mm-ddThh:mm:ssZ</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>更新时间, 格式为yyyy-mm-ddThh:mm:ssZ</p>
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// <p>额外配置</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ExtraConf *StorageExtraConf `json:"ExtraConf,omitnil,omitempty" name:"ExtraConf"`
}

type MultiModalContent struct {
	// 对话类型，text表示文本对话内容，image_url表示图片对话内容
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 文本对话内容，当Type为text时需要填写该值
	Text *string `json:"Text,omitnil,omitempty" name:"Text"`

	// 图片对话内容，当Type为image_url时需要填写该值
	ImageUrl *ImageUrl `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`
}

type NotebookDetail struct {
	// <p>notebook  ID</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>notebook 名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>生命周期脚本</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	LifecycleScriptId *string `json:"LifecycleScriptId,omitnil,omitempty" name:"LifecycleScriptId"`

	// <p>Pod-Name</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	PodName *string `json:"PodName,omitnil,omitempty" name:"PodName"`

	// <p>Update-Time</p>
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// <p>是否访问公网</p>
	DirectInternetAccess *bool `json:"DirectInternetAccess,omitnil,omitempty" name:"DirectInternetAccess"`

	// <p>预付费专用资源组</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// <p>标签配置</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>是否自动停止</p>
	AutoStopping *bool `json:"AutoStopping,omitnil,omitempty" name:"AutoStopping"`

	// <p>其他GIT存储库，最多3个，单个<br>长度不超过512字符</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AdditionalCodeRepoIds []*string `json:"AdditionalCodeRepoIds,omitnil,omitempty" name:"AdditionalCodeRepoIds"`

	// <p>自动停止时间，单位小时</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AutomaticStopTime *int64 `json:"AutomaticStopTime,omitnil,omitempty" name:"AutomaticStopTime"`

	// <p>资源配置</p>
	ResourceConf *ResourceConf `json:"ResourceConf,omitnil,omitempty" name:"ResourceConf"`

	// <p>默认GIT存储库，长度不超过512字符</p>
	DefaultCodeRepoId *string `json:"DefaultCodeRepoId,omitnil,omitempty" name:"DefaultCodeRepoId"`

	// <p>训练输出</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>是否上报日志</p>
	LogEnable *bool `json:"LogEnable,omitnil,omitempty" name:"LogEnable"`

	// <p>日志配置</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	LogConfig *LogConfig `json:"LogConfig,omitnil,omitempty" name:"LogConfig"`

	// <p>VPC ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// <p>子网ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`

	// <p>任务状态</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>运行时长</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RuntimeInSeconds *uint64 `json:"RuntimeInSeconds,omitnil,omitempty" name:"RuntimeInSeconds"`

	// <p>创建时间</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>训练开始时间</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>计费状态，eg：BILLING计费中，ARREARS_STOP欠费停止，NOT_BILLING不在计费中</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ChargeStatus *string `json:"ChargeStatus,omitnil,omitempty" name:"ChargeStatus"`

	// <p>是否ROOT权限</p>
	RootAccess *bool `json:"RootAccess,omitnil,omitempty" name:"RootAccess"`

	// <p>计贺金额信息，eg:2.00元/小时</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BillingInfos []*string `json:"BillingInfos,omitnil,omitempty" name:"BillingInfos"`

	// <p>存储卷大小 （单位时GB，最小10GB，必须是10G的倍数）</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	VolumeSizeInGB *uint64 `json:"VolumeSizeInGB,omitnil,omitempty" name:"VolumeSizeInGB"`

	// <p>失败原因</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	FailureReason *string `json:"FailureReason,omitnil,omitempty" name:"FailureReason"`

	// <p>计算资源付费模式 (- PREPAID：预付费，即包年包月 - POSTPAID_BY_HOUR：按小时后付费)</p>
	ChargeType *string `json:"ChargeType,omitnil,omitempty" name:"ChargeType"`

	// <p>后付费资源规格说明</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	InstanceTypeAlias *string `json:"InstanceTypeAlias,omitnil,omitempty" name:"InstanceTypeAlias"`

	// <p>预付费资源组名称</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ResourceGroupName *string `json:"ResourceGroupName,omitnil,omitempty" name:"ResourceGroupName"`

	// <p>存储的类型。取值包含：<br>    FREE:        预付费的免费存储<br>    CLOUD_PREMIUM： 高性能云硬盘<br>    CLOUD_SSD： SSD云硬盘<br>    CFS:     CFS存储，包含NFS和turbo</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	VolumeSourceType *string `json:"VolumeSourceType,omitnil,omitempty" name:"VolumeSourceType"`

	// <p>CFS存储的配置</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	VolumeSourceCFS *CFSConfig `json:"VolumeSourceCFS,omitnil,omitempty" name:"VolumeSourceCFS"`

	// <p>数据配置</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DataConfigs []*DataConfig `json:"DataConfigs,omitnil,omitempty" name:"DataConfigs"`

	// <p>notebook 信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Message *string `json:"Message,omitnil,omitempty" name:"Message"`

	// <p>数据源来源，eg：WeData_HDFS</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DataSource *string `json:"DataSource,omitnil,omitempty" name:"DataSource"`

	// <p>镜像信息</p>
	ImageInfo *ImageInfo `json:"ImageInfo,omitnil,omitempty" name:"ImageInfo"`

	// <p>镜像类型</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ImageType *string `json:"ImageType,omitnil,omitempty" name:"ImageType"`

	// <p>SSH配置</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SSHConfig *SSHConfig `json:"SSHConfig,omitnil,omitempty" name:"SSHConfig"`

	// <p>GooseFS存储配置</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	VolumeSourceGooseFS *GooseFS `json:"VolumeSourceGooseFS,omitnil,omitempty" name:"VolumeSourceGooseFS"`

	// <p>告警信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Warnings []*Warning `json:"Warnings,omitnil,omitempty" name:"Warnings"`

	// <p>子用户ID</p>
	SubUin *string `json:"SubUin,omitnil,omitempty" name:"SubUin"`

	// <p>调度节点ID</p>
	ResourceGroupInstanceId *string `json:"ResourceGroupInstanceId,omitnil,omitempty" name:"ResourceGroupInstanceId"`

	// <p>子用户名称</p>
	SubUinName *string `json:"SubUinName,omitnil,omitempty" name:"SubUinName"`

	// <p>任务实例创建时间</p>
	JobCreateTime *string `json:"JobCreateTime,omitnil,omitempty" name:"JobCreateTime"`

	// <p>Appid</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AppId *string `json:"AppId,omitnil,omitempty" name:"AppId"`

	// <p>自定义环境变量</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Envs []*EnvVar `json:"Envs,omitnil,omitempty" name:"Envs"`

	// <p>自定义端口暴露</p>
	ExposePortConfig *ExposePortConfig `json:"ExposePortConfig,omitnil,omitempty" name:"ExposePortConfig"`

	// <p>系统盘信息</p>
	SystemDiskConfig *SystemDiskConfig `json:"SystemDiskConfig,omitnil,omitempty" name:"SystemDiskConfig"`

	// <p>项目ID</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>描述</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>Isaac Sim GUI 配置</p>
	IsaacSimConfig *IsaacSimConfig `json:"IsaacSimConfig,omitnil,omitempty" name:"IsaacSimConfig"`

	// <p>运行记录列表</p>
	RunRecords []*NotebookRunRecord `json:"RunRecords,omitnil,omitempty" name:"RunRecords"`

	// <p>最后操作者信息</p>
	LatestOperatorInfo *OperatorInfo `json:"LatestOperatorInfo,omitnil,omitempty" name:"LatestOperatorInfo"`

	// <p>Worker配置</p>
	WorkerConfig *WorkerConfig `json:"WorkerConfig,omitnil,omitempty" name:"WorkerConfig"`

	// <p>是否有 worker 实例</p>
	HasWorkerInstance *bool `json:"HasWorkerInstance,omitnil,omitempty" name:"HasWorkerInstance"`

	// <p>错误标题说明</p>
	FailureTitle *string `json:"FailureTitle,omitnil,omitempty" name:"FailureTitle"`

	// <p>发生错误的实例 ID</p>
	FailureInstanceIds []*string `json:"FailureInstanceIds,omitnil,omitempty" name:"FailureInstanceIds"`

	// <p>开发机调度策略</p>
	SchedulePolicy *NotebookSchedulePolicy `json:"SchedulePolicy,omitnil,omitempty" name:"SchedulePolicy"`

	// <p>开始排队时间</p>
	StartScheduleTime *string `json:"StartScheduleTime,omitnil,omitempty" name:"StartScheduleTime"`

	// <p>资源供应属性</p>
	ResourceSupplyAttribute *ResourceSupplyAttribute `json:"ResourceSupplyAttribute,omitnil,omitempty" name:"ResourceSupplyAttribute"`
}

type NotebookRunRecord struct {
	// <p>执行ID (Job 实例ID)</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>运行开始时间</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>结束时间</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>停止原因</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	StopReason *string `json:"StopReason,omitnil,omitempty" name:"StopReason"`

	// <p>Job 状态</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`
}

type NotebookSchedulePolicy struct {
	// <p>优先级，取值 p0~p9，p0 最高。只在 EnableQueue=true 时生效；不传就用资源组的默认优先级</p>
	PriorityClass *string `json:"PriorityClass,omitnil,omitempty" name:"PriorityClass"`

	// <p>资源组资源不足时是否排队。true：进入排队中（Pending）等待调度；false：直接失败。只支持包年包月，默认 false</p>
	EnableQueue *bool `json:"EnableQueue,omitnil,omitempty" name:"EnableQueue"`
}

type NotebookSetItem struct {
	// <p>notebook ID</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>notebook 名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>计费模式</p>
	ChargeType *string `json:"ChargeType,omitnil,omitempty" name:"ChargeType"`

	// <p>资源配置</p>
	ResourceConf *ResourceConf `json:"ResourceConf,omitnil,omitempty" name:"ResourceConf"`

	// <p>预付费资源组</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// <p>存储卷大小</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	VolumeSizeInGB *uint64 `json:"VolumeSizeInGB,omitnil,omitempty" name:"VolumeSizeInGB"`

	// <p>计费金额信息，eg：2.00元/小时 (for后付费)</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BillingInfos []*string `json:"BillingInfos,omitnil,omitempty" name:"BillingInfos"`

	// <p>标签配置</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>创建时间</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>启动时间</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>更新时间</p>
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// <p>运行时间</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RuntimeInSeconds *uint64 `json:"RuntimeInSeconds,omitnil,omitempty" name:"RuntimeInSeconds"`

	// <p>计费状态</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ChargeStatus *string `json:"ChargeStatus,omitnil,omitempty" name:"ChargeStatus"`

	// <p>状态</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>错误原因</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	FailureReason *string `json:"FailureReason,omitnil,omitempty" name:"FailureReason"`

	// <p>结束时间</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>Pod名称</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	PodName *string `json:"PodName,omitnil,omitempty" name:"PodName"`

	// <p>后付费资源规格名称</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	InstanceTypeAlias *string `json:"InstanceTypeAlias,omitnil,omitempty" name:"InstanceTypeAlias"`

	// <p>预付费资源组名称</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ResourceGroupName *string `json:"ResourceGroupName,omitnil,omitempty" name:"ResourceGroupName"`

	// <p>是否自动终止</p>
	AutoStopping *bool `json:"AutoStopping,omitnil,omitempty" name:"AutoStopping"`

	// <p>自动停止时间</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AutomaticStopTime *uint64 `json:"AutomaticStopTime,omitnil,omitempty" name:"AutomaticStopTime"`

	// <p>存储的类型。取值包含：<br>    FREE:        预付费的免费存储<br>    CLOUD_PREMIUM： 高性能云硬盘<br>    CLOUD_SSD： SSD云硬盘<br>    CFS:     CFS存储，包含NFS和turbo</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	VolumeSourceType *string `json:"VolumeSourceType,omitnil,omitempty" name:"VolumeSourceType"`

	// <p>CFS存储的配置</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	VolumeSourceCFS *CFSConfig `json:"VolumeSourceCFS,omitnil,omitempty" name:"VolumeSourceCFS"`

	// <p>notebook 信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Message *string `json:"Message,omitnil,omitempty" name:"Message"`

	// <p>notebook用户类型</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	UserTypes []*string `json:"UserTypes,omitnil,omitempty" name:"UserTypes"`

	// <p>SSH配置</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SSHConfig *SSHConfig `json:"SSHConfig,omitnil,omitempty" name:"SSHConfig"`

	// <p>GooseFS存储配置</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	VolumeSourceGooseFS *GooseFS `json:"VolumeSourceGooseFS,omitnil,omitempty" name:"VolumeSourceGooseFS"`

	// <p>子用户ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SubUin *string `json:"SubUin,omitnil,omitempty" name:"SubUin"`

	// <p>子用户名称</p>
	SubUinName *string `json:"SubUinName,omitnil,omitempty" name:"SubUinName"`

	// <p>AppId</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AppId *string `json:"AppId,omitnil,omitempty" name:"AppId"`

	// <p>容器服务暴露端口配置</p>
	ExposePortConfig *ExposePortConfig `json:"ExposePortConfig,omitnil,omitempty" name:"ExposePortConfig"`

	// <p>描述</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>操作者信息</p>
	LatestOperatorInfo *OperatorInfo `json:"LatestOperatorInfo,omitnil,omitempty" name:"LatestOperatorInfo"`

	// <p>预付费专用资源组</p>
	ResourceGroupInstanceId *string `json:"ResourceGroupInstanceId,omitnil,omitempty" name:"ResourceGroupInstanceId"`
}

type NumOrPercent struct {
	// Num,Percent ,分别表示数量和百分比，默认为 Num
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 数值
	Value *int64 `json:"Value,omitnil,omitempty" name:"Value"`
}

type ObjectiveEvaluation struct {
	// 任务ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 评测名称
	// 注意：此字段可能返回 null，表示取不到有效值。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 进度
	// 注意：此字段可能返回 null，表示取不到有效值。
	Progress *float64 `json:"Progress,omitnil,omitempty" name:"Progress"`

	// 状态
	// 注意：此字段可能返回 null，表示取不到有效值。
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	//  失败原因
	// 注意：此字段可能返回 null，表示取不到有效值。
	FailureReason *string `json:"FailureReason,omitnil,omitempty" name:"FailureReason"`

	// 创建时间
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 计费与资源
	// 注意：此字段可能返回 null，表示取不到有效值。
	ChargeType *string `json:"ChargeType,omitnil,omitempty" name:"ChargeType"`

	// 计费与资源 
	// 注意：此字段可能返回 null，表示取不到有效值。
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// 计费与资源 
	// 注意：此字段可能返回 null，表示取不到有效值。
	Resources *ResourceInfo `json:"Resources,omitnil,omitempty" name:"Resources"`

	// 资源类型
	// 注意：此字段可能返回 null，表示取不到有效值。
	InstanceType *string `json:"InstanceType,omitnil,omitempty" name:"InstanceType"`

	// 资源组名称
	// 注意：此字段可能返回 null，表示取不到有效值。
	ResourceGroupName *string `json:"ResourceGroupName,omitnil,omitempty" name:"ResourceGroupName"`

	// 错误码
	// 注意：此字段可能返回 null，表示取不到有效值。
	FailureCode *string `json:"FailureCode,omitnil,omitempty" name:"FailureCode"`

	// 计费信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	BillingInfo *string `json:"BillingInfo,omitnil,omitempty" name:"BillingInfo"`

	// 计费状态
	// 注意：此字段可能返回 null，表示取不到有效值。
	BusinessStatus *string `json:"BusinessStatus,omitnil,omitempty" name:"BusinessStatus"`

	// 评测的模型列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	Models []*EvalModel `json:"Models,omitnil,omitempty" name:"Models"`

	// 评测集
	// 注意：此字段可能返回 null，表示取不到有效值。
	Datasets []*SimpleCFSConfig `json:"Datasets,omitnil,omitempty" name:"Datasets"`

	// 评测的开源数据集
	// 注意：此字段可能返回 null，表示取不到有效值。
	EvaluationSuites []*string `json:"EvaluationSuites,omitnil,omitempty" name:"EvaluationSuites"`

	// 标签
	// 注意：此字段可能返回 null，表示取不到有效值。
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// 资源组类型
	ResourceGroupSWType *string `json:"ResourceGroupSWType,omitnil,omitempty" name:"ResourceGroupSWType"`

	// 已运行时长（秒）
	DurationInSeconds *int64 `json:"DurationInSeconds,omitnil,omitempty" name:"DurationInSeconds"`

	// 部署类型
	DeployType *string `json:"DeployType,omitnil,omitempty" name:"DeployType"`

	// 单副本下的实例数，仅在部署类型为DIST时生效，默认1
	InstancePerReplicas *int64 `json:"InstancePerReplicas,omitnil,omitempty" name:"InstancePerReplicas"`

	// Uin
	Uin *string `json:"Uin,omitnil,omitempty" name:"Uin"`

	// SubUin
	SubUin *string `json:"SubUin,omitnil,omitempty" name:"SubUin"`

	// SubUinName
	SubUinName *string `json:"SubUinName,omitnil,omitempty" name:"SubUinName"`

	// Region
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// 评测进度详情
	Events []*ObjevalEvent `json:"Events,omitnil,omitempty" name:"Events"`

	// 后付费资源信息
	InstanceTypeAlias *string `json:"InstanceTypeAlias,omitnil,omitempty" name:"InstanceTypeAlias"`

	// TRAIN
	CreateSource *string `json:"CreateSource,omitnil,omitempty" name:"CreateSource"`

	// 评测进度
	JudgingProgress *float64 `json:"JudgingProgress,omitnil,omitempty" name:"JudgingProgress"`

	// 模型第一个评测集完成的时间
	FirstCompletionTime *string `json:"FirstCompletionTime,omitnil,omitempty" name:"FirstCompletionTime"`

	// 评测模式
	Mode *string `json:"Mode,omitnil,omitempty" name:"Mode"`

	// 评测脚本资源
	JobResource *EvaluationResource `json:"JobResource,omitnil,omitempty" name:"JobResource"`

	// 评测模板，当 Mode == EVALUATION_TEMPLATE 时返回
	EvaluationTemplate *EvaluationTemplate `json:"EvaluationTemplate,omitnil,omitempty" name:"EvaluationTemplate"`

	// 逻辑任务 ID；CAM / 标签资源 ID，规则与 TaskId 一致
	MainTaskId *string `json:"MainTaskId,omitnil,omitempty" name:"MainTaskId"`

	// 逻辑任务内的执行序号，从 1 开始
	ExecutionSeq *int64 `json:"ExecutionSeq,omitnil,omitempty" name:"ExecutionSeq"`

	// 本次 execution 进入终态的时间，RFC3339；未终态时为空
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 是否为该逻辑任务下最新 execution（冗余展示字段）
	IsLatest *bool `json:"IsLatest,omitnil,omitempty" name:"IsLatest"`

	// 同逻辑任务下全部 execution 摘要；仅当列表请求 DetailLevel 为 RECORD_BRIEF 时返回，按 ExecutionSeq 降序（最新在前）
	// 注意：此字段可能返回 null，表示取不到有效值。
	ExecutionRecords []*ExecutionRecord `json:"ExecutionRecords,omitnil,omitempty" name:"ExecutionRecords"`

	// <p>资源供应属性；SupplyType: TIDE 潮汐 / SPOT 竞价 / 空</p>
	ResourceSupplyAttribute *ResourceSupplyAttribute `json:"ResourceSupplyAttribute,omitnil,omitempty" name:"ResourceSupplyAttribute"`

	// 资源所属工作空间 ID，默认空间为 "0"
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

type ObjectiveEvaluationReuseCandidate struct {
	// 逻辑任务 ID
	MainTaskId *string `json:"MainTaskId,omitnil,omitempty" name:"MainTaskId"`

	// 执行记录 ID（execution id）
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 逻辑任务名称
	TaskName *string `json:"TaskName,omitnil,omitempty" name:"TaskName"`

	// 命中的模型名
	ModelName *string `json:"ModelName,omitnil,omitempty" name:"ModelName"`

	// 命中的数据集名
	DatasetName *string `json:"DatasetName,omitnil,omitempty" name:"DatasetName"`

	// execution 状态
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// execution 创建时间，RFC3339
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// execution 完成时间，RFC3339；未终态时为空
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// execution 序号
	ExecutionSeq *int64 `json:"ExecutionSeq,omitnil,omitempty" name:"ExecutionSeq"`

	// 是否为当前逻辑任务的最新 execution
	IsLatest *bool `json:"IsLatest,omitnil,omitempty" name:"IsLatest"`

	// 该 execution 在该模型和数据集下可复用的指标
	// 注意：此字段可能返回 null，表示取不到有效值。
	Attachments []*EvaluationEventAttachment `json:"Attachments,omitnil,omitempty" name:"Attachments"`
}

type ObjectiveMetric struct {
	// 数据集文件路径
	// 注意：此字段可能返回 null，表示取不到有效值。
	DatasetFilepath *string `json:"DatasetFilepath,omitnil,omitempty" name:"DatasetFilepath"`

	// 指标名称
	// 注意：此字段可能返回 null，表示取不到有效值。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 指标值
	// 注意：此字段可能返回 null，表示取不到有效值。
	Value *float64 `json:"Value,omitnil,omitempty" name:"Value"`

	// 客观评测集
	// 注意：此字段可能返回 null，表示取不到有效值。
	EvaluationSuite *string `json:"EvaluationSuite,omitnil,omitempty" name:"EvaluationSuite"`

	// 指标单位
	// 注意：此字段可能返回 null，表示取不到有效值。
	Unit *string `json:"Unit,omitnil,omitempty" name:"Unit"`
}

type ObjevalCompMetric struct {
	// 当前数据是哪个任务评出来的（ID）
	// 注意：此字段可能返回 null，表示取不到有效值。
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 当前数据是哪个任务评出来的（任务名）
	// 注意：此字段可能返回 null，表示取不到有效值。
	TaskName *string `json:"TaskName,omitnil,omitempty" name:"TaskName"`

	// 当前数据是任务的哪个模型评出来的：行名
	// 注意：此字段可能返回 null，表示取不到有效值。
	Model *EvalModel `json:"Model,omitnil,omitempty" name:"Model"`

	// 当前数据是任务的哪个开源数据集评出来的：列名
	// 注意：此字段可能返回 null，表示取不到有效值。
	EvaluationSuite *string `json:"EvaluationSuite,omitnil,omitempty" name:"EvaluationSuite"`

	// 当前数据的值
	// 注意：此字段可能返回 null，表示取不到有效值。
	Value *float64 `json:"Value,omitnil,omitempty" name:"Value"`
}

type ObjevalCompResult struct {
	// 当前是哪个指标对应的数据
	// 注意：此字段可能返回 null，表示取不到有效值。
	MetricName *string `json:"MetricName,omitnil,omitempty" name:"MetricName"`

	// 客观评测对比表格数据点
	// 注意：此字段可能返回 null，表示取不到有效值。
	ObjevalCompMetrics []*ObjevalCompMetric `json:"ObjevalCompMetrics,omitnil,omitempty" name:"ObjevalCompMetrics"`
}

type ObjevalEvent struct {
	// <p>// Subject 事件主题：<br>// <code>MODEL_DEPLOYMENT</code>: 模型部署 -&gt; 列表页<br>// <code>MODEL</code>: 评测当前模型 -&gt; 结果页<br>// <code>MODEL_DATASET</code>: 评测当前数据集 -&gt; 列表页 + 结果页</p>
	Subject *string `json:"Subject,omitnil,omitempty" name:"Subject"`

	// <p>状态</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>关于哪个模型（从 1 开始）</p>
	ModelIndex *int64 `json:"ModelIndex,omitnil,omitempty" name:"ModelIndex"`

	// <p>关于哪个评测集（从 1 开始）</p>
	DatasetIndex *int64 `json:"DatasetIndex,omitnil,omitempty" name:"DatasetIndex"`

	// <p>进度的总量</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>进度的已完成量</p>
	FinishedCount *int64 `json:"FinishedCount,omitnil,omitempty" name:"FinishedCount"`

	// <p>事件开始时间</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>事件结束时间</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>已持续时长（秒）</p>
	DurationInSeconds *int64 `json:"DurationInSeconds,omitnil,omitempty" name:"DurationInSeconds"`

	// <p>预估剩余时长（秒）</p>
	RemainingDurationInSeconds *int64 `json:"RemainingDurationInSeconds,omitnil,omitempty" name:"RemainingDurationInSeconds"`

	// <p>评测时间附属信息</p>
	Attachments []*EvaluationEventAttachment `json:"Attachments,omitnil,omitempty" name:"Attachments"`

	// <p>评测集</p>
	Dataset *SimpleCFSConfig `json:"Dataset,omitnil,omitempty" name:"Dataset"`

	// <p>客观评测用户自定义评测集裁判员模型打分进度</p>
	JudgedCount *int64 `json:"JudgedCount,omitnil,omitempty" name:"JudgedCount"`

	// <p>推理失败数量</p>
	InferenceFailureCount *int64 `json:"InferenceFailureCount,omitnil,omitempty" name:"InferenceFailureCount"`

	// <p>打分失败数量</p>
	JudgingFailureCount *int64 `json:"JudgingFailureCount,omitnil,omitempty" name:"JudgingFailureCount"`

	// <p>评测运行的模式</p>
	JobMode *string `json:"JobMode,omitnil,omitempty" name:"JobMode"`

	// <p>评测相关的模型</p>
	Model *EvalModel `json:"Model,omitnil,omitempty" name:"Model"`

	// <p>失败原因错误码；Status 为 PENDING 时可能承载排队原因对应的错误码；空字符串表示无</p>
	FailureCode *string `json:"FailureCode,omitnil,omitempty" name:"FailureCode"`

	// <p>失败原因；Status 为 PENDING 时可能承载排队原因；空字符串表示无</p>
	FailureReason *string `json:"FailureReason,omitnil,omitempty" name:"FailureReason"`
}

type OperatorInfo struct {
	// <p>操作者子账号 UIN</p>
	SubUin *string `json:"SubUin,omitnil,omitempty" name:"SubUin"`

	// <p>操作者子账号名称</p>
	SubUinName *string `json:"SubUinName,omitnil,omitempty" name:"SubUinName"`

	// <p>是否为平台操作</p>
	IsPlatformOperator *bool `json:"IsPlatformOperator,omitnil,omitempty" name:"IsPlatformOperator"`

	// <p>操作类型</p>
	OperationType *string `json:"OperationType,omitnil,omitempty" name:"OperationType"`
}

type Option struct {
	// <p>指标名</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>指标值</p>
	Value *int64 `json:"Value,omitnil,omitempty" name:"Value"`
}

type PerformanceConfigMetrics struct {
	// <p>压测配置名称</p>
	ConfigName *string `json:"ConfigName,omitnil,omitempty" name:"ConfigName"`

	// <p>该配置下的评测状态</p><p>枚举值：</p><ul><li>COMPLETED： 配置任务完成</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>失败时的错误码</p>
	FailureCode *string `json:"FailureCode,omitnil,omitempty" name:"FailureCode"`

	// <p>失败后的详细错误信息</p>
	FailureReason *string `json:"FailureReason,omitnil,omitempty" name:"FailureReason"`

	// <p>该配置的评测模式</p><p>枚举值：</p><ul><li>CONCURRENCY_TEST： 多并发压测</li></ul>
	Mode *string `json:"Mode,omitnil,omitempty" name:"Mode"`

	// <p>各阶段（并发数/梯度）的指标结果</p>
	StageMetrics []*PerformanceStageMetrics `json:"StageMetrics,omitnil,omitempty" name:"StageMetrics"`

	// <p>配置压测执行时长</p>
	DurationInSeconds *uint64 `json:"DurationInSeconds,omitnil,omitempty" name:"DurationInSeconds"`

	// 仅 LOG_REPLAY 模式有值：本次回放结果与 CLS 原始日志记录值的聚合对比
	ReplayComparison *ReplayComparison `json:"ReplayComparison,omitnil,omitempty" name:"ReplayComparison"`
}

type PerformanceEvaluation struct {
	// <p>任务ID</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>任务名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>模型配置</p>
	Models []*EvalModel `json:"Models,omitnil,omitempty" name:"Models"`

	// <p>任务描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>压测配置</p>
	PerformanceEvaluationConfigList []*PerformanceEvaluationConfig `json:"PerformanceEvaluationConfigList,omitnil,omitempty" name:"PerformanceEvaluationConfigList"`

	// <p>任务资源</p>
	JobResource *EvaluationResource `json:"JobResource,omitnil,omitempty" name:"JobResource"`

	// <p>评测配置模版ID</p>
	EvaluationTemplateId *string `json:"EvaluationTemplateId,omitnil,omitempty" name:"EvaluationTemplateId"`

	// <p>评测状态</p><p>枚举值：</p><ul><li>FAILED： 评测失败</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>运行时长</p><p>单位：秒</p>
	DurationInSeconds *int64 `json:"DurationInSeconds,omitnil,omitempty" name:"DurationInSeconds"`

	// <p>失败原因</p>
	FailureReason *string `json:"FailureReason,omitnil,omitempty" name:"FailureReason"`

	// <p>失败错误码</p>
	FailureCode *string `json:"FailureCode,omitnil,omitempty" name:"FailureCode"`

	// <p>创建时间</p><p>参数格式：2026-04-23 12:23:10</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>更新时间</p><p>参数格式：2026-04-23 12:23:10</p>
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// <p>评测事件详情</p>
	Events []*ObjevalEvent `json:"Events,omitnil,omitempty" name:"Events"`

	// <p>日志查询参数</p>
	LogParams []*LogParam `json:"LogParams,omitnil,omitempty" name:"LogParams"`

	// <p>用户uin</p>
	Uin *string `json:"Uin,omitnil,omitempty" name:"Uin"`

	// <p>用户subuin</p>
	SubUin *string `json:"SubUin,omitnil,omitempty" name:"SubUin"`

	// <p>用户subuin名称</p>
	SubUinName *string `json:"SubUinName,omitnil,omitempty" name:"SubUinName"`

	// <p>地域</p>
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// <p>评测模式</p><p>枚举值：</p><ul><li>EVALUATION_TEMPLATE：  从评测模板创建</li></ul>
	Mode *string `json:"Mode,omitnil,omitempty" name:"Mode"`

	// <p>计费详情</p>
	BillingInfo *string `json:"BillingInfo,omitnil,omitempty" name:"BillingInfo"`

	// <p>计费状态</p>
	BusinessStatus *string `json:"BusinessStatus,omitnil,omitempty" name:"BusinessStatus"`

	// 逻辑任务 ID；CAM / 标签资源 ID，规则与 TaskId 一致
	MainTaskId *string `json:"MainTaskId,omitnil,omitempty" name:"MainTaskId"`

	// 逻辑任务内的执行序号，从 1 开始
	ExecutionSeq *int64 `json:"ExecutionSeq,omitnil,omitempty" name:"ExecutionSeq"`

	// 本次 execution 进入终态的时间，RFC3339；未终态时为空
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 是否为该逻辑任务下最新 execution（冗余展示字段）
	IsLatest *bool `json:"IsLatest,omitnil,omitempty" name:"IsLatest"`

	// 同逻辑任务下全部 execution 摘要；详情接口返回，列表仅当请求 DetailLevel 为 RECORD_BRIEF 时返回，按 ExecutionSeq 降序（最新在前）
	// 注意：此字段可能返回 null，表示取不到有效值。
	ExecutionRecords []*ExecutionRecord `json:"ExecutionRecords,omitnil,omitempty" name:"ExecutionRecords"`
}

type PerformanceEvaluationConfig struct {
	// <p>性能评测配置名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>性能评测模式</p>
	Mode *string `json:"Mode,omitnil,omitempty" name:"Mode"`

	// <p>多并发模式配置</p>
	ConcurrencyTestConfig *ConcurrencyTestConfig `json:"ConcurrencyTestConfig,omitnil,omitempty" name:"ConcurrencyTestConfig"`

	// <p>容量探测配置</p>
	CapacityProbeConfig *CapacityProbingConfig `json:"CapacityProbeConfig,omitnil,omitempty" name:"CapacityProbeConfig"`

	// <p>指标名列表</p>
	ObservedMetrics []*string `json:"ObservedMetrics,omitnil,omitempty" name:"ObservedMetrics"`

	// <p>评测集</p>
	EvaluationSet *EvaluationSet `json:"EvaluationSet,omitnil,omitempty" name:"EvaluationSet"`

	// <p>评测集来源</p>
	DatasetSource *string `json:"DatasetSource,omitnil,omitempty" name:"DatasetSource"`

	// <p>Tokenizer路径</p>
	TokenizerPath *string `json:"TokenizerPath,omitnil,omitempty" name:"TokenizerPath"`

	// <p>推理超参</p>
	InferenceParams *string `json:"InferenceParams,omitnil,omitempty" name:"InferenceParams"`

	// CLS 日志数据回放模式配置 【后端校验】Mode = LOG_REPLAY 时必填
	LogReplayConfig *LogReplayConfig `json:"LogReplayConfig,omitnil,omitempty" name:"LogReplayConfig"`
}

type PerformanceEvaluationMetricGroup struct {
	// 指标组名称，例如 `TTFT（首Token耗时）`
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 指标简介，包含指标名、介绍和指标单位
	MetricIntros []*MetricIntro `json:"MetricIntros,omitnil,omitempty" name:"MetricIntros"`
}

type PerformanceEvaluationReuseCandidate struct {
	// 逻辑任务 ID
	MainTaskId *string `json:"MainTaskId,omitnil,omitempty" name:"MainTaskId"`

	// 执行记录 ID（execution id）
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 逻辑任务名称
	TaskName *string `json:"TaskName,omitnil,omitempty" name:"TaskName"`

	// 命中的模型名
	ModelName *string `json:"ModelName,omitnil,omitempty" name:"ModelName"`

	// 命中的数据集名
	DatasetName *string `json:"DatasetName,omitnil,omitempty" name:"DatasetName"`

	// execution 状态
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// execution 创建时间，RFC3339
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// execution 完成时间，RFC3339；未终态时为空
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// execution 序号
	ExecutionSeq *int64 `json:"ExecutionSeq,omitnil,omitempty" name:"ExecutionSeq"`

	// 是否为当前逻辑任务的最新 execution
	IsLatest *bool `json:"IsLatest,omitnil,omitempty" name:"IsLatest"`

	// 该 execution 在该模型和数据集下可复用的指标
	// 注意：此字段可能返回 null，表示取不到有效值。
	Metrics []*JudgedMetric `json:"Metrics,omitnil,omitempty" name:"Metrics"`
}

type PerformanceModelMetrics struct {
	// 模型名称
	ModelName *string `json:"ModelName,omitnil,omitempty" name:"ModelName"`

	// 该模型在各压测配置下的指标结果
	ConfigMetrics []*PerformanceConfigMetrics `json:"ConfigMetrics,omitnil,omitempty" name:"ConfigMetrics"`
}

type PerformanceStageMetrics struct {
	// <p>并发数</p>
	Concurrency *uint64 `json:"Concurrency,omitnil,omitempty" name:"Concurrency"`

	// <p>评测配置并发阶段下标</p>
	StageIndex *uint64 `json:"StageIndex,omitnil,omitempty" name:"StageIndex"`

	// <p>评测状态</p><p>枚举值：</p><ul><li>FAILED： 失败</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>性能指标列表</p>
	Metrics []*JudgedMetric `json:"Metrics,omitnil,omitempty" name:"Metrics"`

	// <p>时序数据</p>
	TimeSeriesMetrics []*PerformanceTimeSeriesPoint `json:"TimeSeriesMetrics,omitnil,omitempty" name:"TimeSeriesMetrics"`

	// <p>负载阶段</p>
	Load *float64 `json:"Load,omitnil,omitempty" name:"Load"`

	// <p>开始时间</p><p>参数格式：2026-04-23 12:23:10</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>结束时间</p><p>参数格式：2026-04-23 12:23:10</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`
}

type PerformanceTimeSeriesPoint struct {
	// 数据点时间戳，RFC3339 格式，如 `2026-04-01T10:00:30+08:00`
	Timestamp *string `json:"Timestamp,omitnil,omitempty" name:"Timestamp"`

	// 距离评测开始的秒数
	ElapsedSeconds *uint64 `json:"ElapsedSeconds,omitnil,omitempty" name:"ElapsedSeconds"`

	// 该时刻的各项指标值
	Metrics []*JudgedMetric `json:"Metrics,omitnil,omitempty" name:"Metrics"`
}

type PermissionResourceGroup struct {
	// 资源组id
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// 是否开启空间内编辑
	SpaceEditEnabled *bool `json:"SpaceEditEnabled,omitnil,omitempty" name:"SpaceEditEnabled"`
}

type PipelineDetailedResults struct {
	// 分数
	Score *float64 `json:"Score,omitnil,omitempty" name:"Score"`

	// 裁判模型打分详情
	PipelineItemResults []*PipelineItemResult `json:"PipelineItemResults,omitnil,omitempty" name:"PipelineItemResults"`
}

type PipelineItem struct {
	// PREPROCESS 前处理     JUDGE_MODEL 裁判员模型
	// POSTPROCESS 后处理
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// （前处理/后处理的）脚本内容
	FileContent *string `json:"FileContent,omitnil,omitempty" name:"FileContent"`

	// 裁判模型配置
	JudgeModel *JudgeModel `json:"JudgeModel,omitnil,omitempty" name:"JudgeModel"`

	// 处理脚本模板ID
	TemplateId *string `json:"TemplateId,omitnil,omitempty" name:"TemplateId"`
}

type PipelineItemResult struct {
	// Type 步骤类型
	// - PREPROCESS： 前处理
	// - JUDGE_MODEL：裁判模型打分
	// - POSTPROCESS：后处理
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 前处理详情
	PreProcessDetail *PreProcessDetail `json:"PreProcessDetail,omitnil,omitempty" name:"PreProcessDetail"`

	// 裁判模型打分详情
	JudgeModelDetail *JudgeModelDetail `json:"JudgeModelDetail,omitnil,omitempty" name:"JudgeModelDetail"`

	// 后处理详情
	PostProcessDetail *PostProcessDetail `json:"PostProcessDetail,omitnil,omitempty" name:"PostProcessDetail"`

	// 该结果是否是平台默认添加的步骤而产生的
	IsDefault *bool `json:"IsDefault,omitnil,omitempty" name:"IsDefault"`
}

type Placement struct {
	// <p>地域</p>
	Zone *string `json:"Zone,omitnil,omitempty" name:"Zone"`

	// <p>项目Id</p>
	ProjectIdSet *string `json:"ProjectIdSet,omitnil,omitempty" name:"ProjectIdSet"`

	// <p>主机Id</p>
	HostIds []*string `json:"HostIds,omitnil,omitempty" name:"HostIds"`

	// <p>主机ip</p>
	HostIp *string `json:"HostIp,omitnil,omitempty" name:"HostIp"`

	// <p>项目Id</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`
}

type PlatformImageInfo struct {
	// 框架名
	// 注意：此字段可能返回 null，表示取不到有效值。
	Framework *string `json:"Framework,omitnil,omitempty" name:"Framework"`

	// 镜像类型: ccr or tcr
	// 注意：此字段可能返回 null，表示取不到有效值。
	ImageType *string `json:"ImageType,omitnil,omitempty" name:"ImageType"`

	// 镜像地址
	// 注意：此字段可能返回 null，表示取不到有效值。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// TCR镜像示例所属地域
	// 注意：此字段可能返回 null，表示取不到有效值。
	RegistryRegion *string `json:"RegistryRegion,omitnil,omitempty" name:"RegistryRegion"`

	// TCR镜像所属实例ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	RegistryId *string `json:"RegistryId,omitnil,omitempty" name:"RegistryId"`

	// 镜像名称
	// 注意：此字段可能返回 null，表示取不到有效值。
	ImageName *string `json:"ImageName,omitnil,omitempty" name:"ImageName"`

	// 镜像Id
	// 注意：此字段可能返回 null，表示取不到有效值。
	ImageId *string `json:"ImageId,omitnil,omitempty" name:"ImageId"`

	// 框架版本
	// 注意：此字段可能返回 null，表示取不到有效值。
	FrameworkVersion *string `json:"FrameworkVersion,omitnil,omitempty" name:"FrameworkVersion"`

	// 支持的gpu列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	SupportGpuList []*string `json:"SupportGpuList,omitnil,omitempty" name:"SupportGpuList"`

	// 描述信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 业务属性
	// 注意：此字段可能返回 null，表示取不到有效值。
	ExtraAttributes []*Attribute `json:"ExtraAttributes,omitnil,omitempty" name:"ExtraAttributes"`

	// 镜像适用场景Train/Inference/Notebook
	// 注意：此字段可能返回 null，表示取不到有效值。
	ImageRange []*string `json:"ImageRange,omitnil,omitempty" name:"ImageRange"`

	// 是否支持分布式部署
	// 注意：此字段可能返回 null，表示取不到有效值。
	SupportDistributedDeploy *bool `json:"SupportDistributedDeploy,omitnil,omitempty" name:"SupportDistributedDeploy"`

	// 支持的地域 all(所有地域)/autonomous(自动驾驶地域)/general(通用地域)
	// 注意：此字段可能返回 null，表示取不到有效值。
	RegionScope *string `json:"RegionScope,omitnil,omitempty" name:"RegionScope"`
}

type Pod struct {
	// <p>pod名</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>pod的唯一id</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Uid *string `json:"Uid,omitnil,omitempty" name:"Uid"`

	// <p>服务付费模式</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ChargeType *string `json:"ChargeType,omitnil,omitempty" name:"ChargeType"`

	// <p>pod的状态</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Phase *string `json:"Phase,omitnil,omitempty" name:"Phase"`

	// <p>pod的IP</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IP *string `json:"IP,omitnil,omitempty" name:"IP"`

	// <p>pod的创建时间</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>容器列表</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	//
	// Deprecated: Containers is deprecated.
	Containers *Container `json:"Containers,omitnil,omitempty" name:"Containers"`

	// <p>容器列表</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ContainerInfos []*Container `json:"ContainerInfos,omitnil,omitempty" name:"ContainerInfos"`

	// <p>容器调用信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CrossTenantENIInfo *CrossTenantENIInfo `json:"CrossTenantENIInfo,omitnil,omitempty" name:"CrossTenantENIInfo"`

	// <p>实例的状态信息</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>实例的开始调度时间</p>
	StartScheduleTime *string `json:"StartScheduleTime,omitnil,omitempty" name:"StartScheduleTime"`

	// <p>实例状态的补充信息</p>
	Message *string `json:"Message,omitnil,omitempty" name:"Message"`

	// <p>当前实例所在的节点 IP</p>
	NodeIP *string `json:"NodeIP,omitnil,omitempty" name:"NodeIP"`

	// <p>当前实例所在节点id</p>
	NodeId *string `json:"NodeId,omitnil,omitempty" name:"NodeId"`

	// <p>当时实例所属资源组 id</p>
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// <p>资源组名称</p>
	ResourceGroupName *string `json:"ResourceGroupName,omitnil,omitempty" name:"ResourceGroupName"`

	// <p>实例的资源占用信息</p>
	ResourceInfo *ResourceInfo `json:"ResourceInfo,omitnil,omitempty" name:"ResourceInfo"`
}

type PodInfo struct {
	// <p>pod名</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>pod的IP</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IP *string `json:"IP,omitnil,omitempty" name:"IP"`

	// <p>pod状态</p><p>枚举值：</p><ul><li>PENDING： 排队中</li><li>RUNNING： 运行中</li><li>SUCCEEDED： 已完成</li><li>FAILED： 异常</li><li>TERMINATING： 停止中</li><li>TERMINATED： 已停止</li><li>UNKNOWN： 未知</li></ul>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>pod启动时间</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>pod结束时间</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>pod资源配置</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ResourceConfigInfo *ResourceConfigInfo `json:"ResourceConfigInfo,omitnil,omitempty" name:"ResourceConfigInfo"`

	// <p>Pod所属任务的SubUin信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SubUin *string `json:"SubUin,omitnil,omitempty" name:"SubUin"`
}

type PodSSHInfo struct {
	// pod访问ip
	Host *string `json:"Host,omitnil,omitempty" name:"Host"`

	// pod ssh访问端口
	Port *int64 `json:"Port,omitnil,omitempty" name:"Port"`

	// ssh访问命令
	LoginCommand *string `json:"LoginCommand,omitnil,omitempty" name:"LoginCommand"`
}

type PortElement struct {
	// 任意符合条件字符串
	// 注意：此字段可能返回 null，表示取不到有效值。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 容器服务监听端口号
	// 注意：此字段可能返回 null，表示取不到有效值。
	ServiceListenPort *int64 `json:"ServiceListenPort,omitnil,omitempty" name:"ServiceListenPort"`

	// CLB监听暴露端口号
	// 注意：此字段可能返回 null，表示取不到有效值。
	PublicVisitPort *int64 `json:"PublicVisitPort,omitnil,omitempty" name:"PublicVisitPort"`

	// 端口绑定状态
	BindStatus *string `json:"BindStatus,omitnil,omitempty" name:"BindStatus"`

	// 协议
	Protocol *string `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// 是否取消绑定 Clb
	UnbindClb *bool `json:"UnbindClb,omitnil,omitempty" name:"UnbindClb"`
}

type PostProcessDetail struct {
	// 结果
	Result *string `json:"Result,omitnil,omitempty" name:"Result"`

	// 错误信息
	Error *string `json:"Error,omitnil,omitempty" name:"Error"`
}

type PreProcessDetail struct {
	// 结果
	Result *string `json:"Result,omitnil,omitempty" name:"Result"`

	// 错误信息
	Error *string `json:"Error,omitnil,omitempty" name:"Error"`
}

type PrecheckResult struct {
	// <p>CVM节点ID</p>
	CVMInstanceId *string `json:"CVMInstanceId,omitnil,omitempty" name:"CVMInstanceId"`

	// <p>是否能被纳管，为true时RejectedInfo为空，为false的时候需要展示RejectedInfo中的信息</p>
	Valid *bool `json:"Valid,omitnil,omitempty" name:"Valid"`

	// <p>被拒绝纳管的原因</p>
	RejectedInfo []*RejectedInfo `json:"RejectedInfo,omitnil,omitempty" name:"RejectedInfo"`
}

type PreloadFileSource struct {
	// <p>文件缓存 id</p>
	FileId *string `json:"FileId,omitnil,omitempty" name:"FileId"`

	// <p>预加载文件类型</p>
	PreloadFileType *string `json:"PreloadFileType,omitnil,omitempty" name:"PreloadFileType"`
}

type PresetImageInfo struct {
	// <p>镜像id</p>
	ImageId *string `json:"ImageId,omitnil,omitempty" name:"ImageId"`

	// <p>镜像仓库名称</p>
	ImageRepo *string `json:"ImageRepo,omitnil,omitempty" name:"ImageRepo"`

	// <p>镜像标签</p>
	ImageTag *string `json:"ImageTag,omitnil,omitempty" name:"ImageTag"`

	// <p>镜像url地址</p>
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// <p>镜像的大小</p>
	ImageSize *string `json:"ImageSize,omitnil,omitempty" name:"ImageSize"`

	// <p>镜像描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>适用模块</p>
	ApplicableModuleList []*string `json:"ApplicableModuleList,omitnil,omitempty" name:"ApplicableModuleList"`

	// <p>使用场景</p>
	Scenario *string `json:"Scenario,omitnil,omitempty" name:"Scenario"`

	// <p>框架名称</p>
	Framework *string `json:"Framework,omitnil,omitempty" name:"Framework"`

	// <p>框架版本</p>
	FrameworkVersion *string `json:"FrameworkVersion,omitnil,omitempty" name:"FrameworkVersion"`

	// <p>芯片类型</p>
	ChipTypeList []*string `json:"ChipTypeList,omitnil,omitempty" name:"ChipTypeList"`

	// <p>运行库版本</p>
	ComputeLibVersion *string `json:"ComputeLibVersion,omitnil,omitempty" name:"ComputeLibVersion"`

	// <p>python版本</p>
	PythonVersion *string `json:"PythonVersion,omitnil,omitempty" name:"PythonVersion"`

	// <p>操作系统</p>
	OS *string `json:"OS,omitnil,omitempty" name:"OS"`

	// <p>运行库列表</p>
	RuntimeLibList []*RuntimeLib `json:"RuntimeLibList,omitnil,omitempty" name:"RuntimeLibList"`

	// <p>支持的gpu列表</p>
	SupportGpuList []*string `json:"SupportGpuList,omitnil,omitempty" name:"SupportGpuList"`

	// <p>扩展属性</p>
	ExtraAttributeList []*Attribute `json:"ExtraAttributeList,omitnil,omitempty" name:"ExtraAttributeList"`

	// <p>是否支持分布式部署</p>
	SupportDistributedDeploy *bool `json:"SupportDistributedDeploy,omitnil,omitempty" name:"SupportDistributedDeploy"`

	// <p>是否最新稳定版本</p>
	IsLatestStable *bool `json:"IsLatestStable,omitnil,omitempty" name:"IsLatestStable"`

	// <p>镜像的名称</p>
	ImageName *string `json:"ImageName,omitnil,omitempty" name:"ImageName"`

	// <p>镜像版本号（内部）</p>
	Version *uint64 `json:"Version,omitnil,omitempty" name:"Version"`

	// <p>录入时间</p><p>参数格式：YYYY-MM-DDThh:mm:ssZ</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>更新时间</p><p>参数格式：YYYY-MM-DDThh:mm:ssZ</p>
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// <p>镜像类型</p><p>枚举值：</p><ul><li>TCR： TCR类型的镜像</li></ul>
	ImageType *string `json:"ImageType,omitnil,omitempty" name:"ImageType"`
}

type PrivateLinkInfo struct {
	// <p>私有连接所在的VPCID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// <p>私有连接所在的子网ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`

	// <p>HTTP内网调用地址</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	InnerHttpAddr []*string `json:"InnerHttpAddr,omitnil,omitempty" name:"InnerHttpAddr"`

	// <p>HTTPS内网调用地址</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	InnerHttpsAddr []*string `json:"InnerHttpsAddr,omitnil,omitempty" name:"InnerHttpsAddr"`

	// <p>私有连接状态</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	State *string `json:"State,omitnil,omitempty" name:"State"`

	// <p>grpc内网调用地址</p>
	InnerGrpcAddr []*string `json:"InnerGrpcAddr,omitnil,omitempty" name:"InnerGrpcAddr"`

	// <p>创建者 UIN</p>
	CreatedBy *string `json:"CreatedBy,omitnil,omitempty" name:"CreatedBy"`

	// <p>创建时间</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>子用户名称</p>
	SubUinName *string `json:"SubUinName,omitnil,omitempty" name:"SubUinName"`
}

type Probe struct {
	// 探针行为
	ProbeAction *ProbeAction `json:"ProbeAction,omitnil,omitempty" name:"ProbeAction"`

	// 等待服务启动的延迟
	InitialDelaySeconds *int64 `json:"InitialDelaySeconds,omitnil,omitempty" name:"InitialDelaySeconds"`

	// 轮询检查时间间隔
	PeriodSeconds *int64 `json:"PeriodSeconds,omitnil,omitempty" name:"PeriodSeconds"`

	// 检查超时时长
	TimeoutSeconds *int64 `json:"TimeoutSeconds,omitnil,omitempty" name:"TimeoutSeconds"`

	// 检测失败认定次数
	FailureThreshold *int64 `json:"FailureThreshold,omitnil,omitempty" name:"FailureThreshold"`

	// 检测成功认定次数，就绪默认 3，存活/启动默认 1
	SuccessThreshold *int64 `json:"SuccessThreshold,omitnil,omitempty" name:"SuccessThreshold"`
}

type ProbeAction struct {
	// http get 行为
	HTTPGet *HTTPGetAction `json:"HTTPGet,omitnil,omitempty" name:"HTTPGet"`

	// 执行命令检查 行为
	Exec *ExecAction `json:"Exec,omitnil,omitempty" name:"Exec"`

	// tcp socket 检查行为
	TCPSocket *TCPSocketAction `json:"TCPSocket,omitnil,omitempty" name:"TCPSocket"`

	// 探针类型，默认 HTTPGet，可选值：HTTPGet、Exec、TCPSocket
	ActionType *string `json:"ActionType,omitnil,omitempty" name:"ActionType"`
}

type PublicAlgo struct {
	// Llama3 系列模型
	// 注意：此字段可能返回 null，表示取不到有效值。
	GroupName *string `json:"GroupName,omitnil,omitempty" name:"GroupName"`

	// llama_3_8b_chat-v1
	// 注意：此字段可能返回 null，表示取不到有效值。
	PublicAlgoVersionId *string `json:"PublicAlgoVersionId,omitnil,omitempty" name:"PublicAlgoVersionId"`

	// v1
	// 注意：此字段可能返回 null，表示取不到有效值。
	Version *string `json:"Version,omitnil,omitempty" name:"Version"`

	// llama_3_8b_chat
	// 注意：此字段可能返回 null，表示取不到有效值。
	PublicAlgoGroupId *string `json:"PublicAlgoGroupId,omitnil,omitempty" name:"PublicAlgoGroupId"`
}

type PublicAlgoVersion struct {
	// 公共算法版本Id
	// 注意：此字段可能返回 null，表示取不到有效值。
	PublicAlgoVersionId *string `json:"PublicAlgoVersionId,omitnil,omitempty" name:"PublicAlgoVersionId"`

	// 对应的公共算法组Id
	// 注意：此字段可能返回 null，表示取不到有效值。
	PublicAlgoGroupId *string `json:"PublicAlgoGroupId,omitnil,omitempty" name:"PublicAlgoGroupId"`

	// 版本号
	// 注意：此字段可能返回 null，表示取不到有效值。
	Version *string `json:"Version,omitnil,omitempty" name:"Version"`

	// 模型简介
	// 注意：此字段可能返回 null，表示取不到有效值。
	Introduction *string `json:"Introduction,omitnil,omitempty" name:"Introduction"`

	// 预览信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	PreviewInfo *string `json:"PreviewInfo,omitnil,omitempty" name:"PreviewInfo"`

	// 预置训练镜像信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	PresetTrainImageInfo *ImageInfo `json:"PresetTrainImageInfo,omitnil,omitempty" name:"PresetTrainImageInfo"`

	// 预置训练代码信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	PresetTrainCodeInfo *MaterialInfo `json:"PresetTrainCodeInfo,omitnil,omitempty" name:"PresetTrainCodeInfo"`

	// 预置模型信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	PresetModelInfo *MaterialInfo `json:"PresetModelInfo,omitnil,omitempty" name:"PresetModelInfo"`

	// 是否已经被导入到我的算法
	// 注意：此字段可能返回 null，表示取不到有效值。
	IsImported *bool `json:"IsImported,omitnil,omitempty" name:"IsImported"`

	// 创建时间
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 更新时间
	// 注意：此字段可能返回 null，表示取不到有效值。
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// 默认训练资源规格
	// 注意：此字段可能返回 null，表示取不到有效值。
	DefaultResourceSpec *ResourceSpec `json:"DefaultResourceSpec,omitnil,omitempty" name:"DefaultResourceSpec"`

	// 默认推理资源规格
	// 注意：此字段可能返回 null，表示取不到有效值。
	DefaultInferenceResourceSpec *ResourceSpec `json:"DefaultInferenceResourceSpec,omitnil,omitempty" name:"DefaultInferenceResourceSpec"`

	// 是否支持直接部署推理服务
	// 注意：此字段可能返回 null，表示取不到有效值。
	SupportDeploy *bool `json:"SupportDeploy,omitnil,omitempty" name:"SupportDeploy"`

	// 内置训练数据集
	// 注意：此字段可能返回 null，表示取不到有效值。
	PresetTrainDataset *MaterialInfo `json:"PresetTrainDataset,omitnil,omitempty" name:"PresetTrainDataset"`

	// 训练代码包下载路径
	// 注意：此字段可能返回 null，表示取不到有效值。
	TrainCodeDownloadUrl *string `json:"TrainCodeDownloadUrl,omitnil,omitempty" name:"TrainCodeDownloadUrl"`

	// 内置数据下载路径
	// 注意：此字段可能返回 null，表示取不到有效值。
	TrainDataDownloadUrl *string `json:"TrainDataDownloadUrl,omitnil,omitempty" name:"TrainDataDownloadUrl"`

	// 训练参数列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	TrainParams []*TrainParam `json:"TrainParams,omitnil,omitempty" name:"TrainParams"`

	// 训练启动命令
	// 注意：此字段可能返回 null，表示取不到有效值。
	PresetTrainCodeStartCmd *string `json:"PresetTrainCodeStartCmd,omitnil,omitempty" name:"PresetTrainCodeStartCmd"`

	// 是否非公开模型
	// 注意：此字段可能返回 null，表示取不到有效值。
	IsPrivateModel *bool `json:"IsPrivateModel,omitnil,omitempty" name:"IsPrivateModel"`

	// 各种设备下的训练镜像
	// 注意：此字段可能返回 null，表示取不到有效值。
	PresetTrainImageInfoList []*DeviceImageInfo `json:"PresetTrainImageInfoList,omitnil,omitempty" name:"PresetTrainImageInfoList"`

	// 各种设备下的推理镜像
	// 注意：此字段可能返回 null，表示取不到有效值。
	PresetInferenceImageInfoList []*DeviceImageInfo `json:"PresetInferenceImageInfoList,omitnil,omitempty" name:"PresetInferenceImageInfoList"`

	// 各种设备下的训练代码信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	PresetTrainCodeInfoList []*DeviceMaterialInfo `json:"PresetTrainCodeInfoList,omitnil,omitempty" name:"PresetTrainCodeInfoList"`

	// 各种设备下的内置模型信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	PresetModelInfoList []*DeviceMaterialInfo `json:"PresetModelInfoList,omitnil,omitempty" name:"PresetModelInfoList"`

	// 模型类别，比如LLM/MultiModal
	// 注意：此字段可能返回 null，表示取不到有效值。
	ModelCategory *string `json:"ModelCategory,omitnil,omitempty" name:"ModelCategory"`

	// 公共算法Id
	PublicAlgoSeriesId *string `json:"PublicAlgoSeriesId,omitnil,omitempty" name:"PublicAlgoSeriesId"`
}

type PublicDataSourceFS struct {
	// 数据源id
	DataSourceId *string `json:"DataSourceId,omitnil,omitempty" name:"DataSourceId"`

	// 相对数据源子路径
	SubPath *string `json:"SubPath,omitnil,omitempty" name:"SubPath"`
}

// Predefined struct for user
type PushTrainingMetricsRequestParams struct {
	// <p>TI工作空间ID</p><p>仅用于“工作空间”白名单功能。如需使用，请联系TI管理员开通白名单。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 指标数据
	Data []*MetricData `json:"Data,omitnil,omitempty" name:"Data"`
}

type PushTrainingMetricsRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>仅用于“工作空间”白名单功能。如需使用，请联系TI管理员开通白名单。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 指标数据
	Data []*MetricData `json:"Data,omitnil,omitempty" name:"Data"`
}

func (r *PushTrainingMetricsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *PushTrainingMetricsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "Data")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "PushTrainingMetricsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type PushTrainingMetricsResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type PushTrainingMetricsResponse struct {
	*tchttp.BaseResponse
	Response *PushTrainingMetricsResponseParams `json:"Response"`
}

func (r *PushTrainingMetricsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *PushTrainingMetricsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type RDMAConfig struct {
	// 是否开启RDMA
	// 注意：此字段可能返回 null，表示取不到有效值。
	Enable *bool `json:"Enable,omitnil,omitempty" name:"Enable"`
}

type RejectedInfo struct {
	// CVM节点被拒绝纳管的原因类型
	Code *string `json:"Code,omitnil,omitempty" name:"Code"`

	// CVM节点被拒绝纳管的具体原因信息
	Reason *string `json:"Reason,omitnil,omitempty" name:"Reason"`
}

// Predefined struct for user
type ReleaseBillingPostpaidSWInstancesRequestParams struct {
	// 资源组ID
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// 纳管节点列表
	InstanceIds []*string `json:"InstanceIds,omitnil,omitempty" name:"InstanceIds"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

type ReleaseBillingPostpaidSWInstancesRequest struct {
	*tchttp.BaseRequest
	
	// 资源组ID
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// 纳管节点列表
	InstanceIds []*string `json:"InstanceIds,omitnil,omitempty" name:"InstanceIds"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

func (r *ReleaseBillingPostpaidSWInstancesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ReleaseBillingPostpaidSWInstancesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ResourceGroupId")
	delete(f, "InstanceIds")
	delete(f, "TiProjectId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ReleaseBillingPostpaidSWInstancesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ReleaseBillingPostpaidSWInstancesResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ReleaseBillingPostpaidSWInstancesResponse struct {
	*tchttp.BaseResponse
	Response *ReleaseBillingPostpaidSWInstancesResponseParams `json:"Response"`
}

func (r *ReleaseBillingPostpaidSWInstancesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ReleaseBillingPostpaidSWInstancesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type RepairTaskInfo struct {
	// <p>维修任务ID</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>任务类型ID<br>// - <code>101</code>：实例运行隐患<br>    // - <code>102</code>：实例运行异常<br>    // - <code>103</code>：实例硬盘异常<br>    // - <code>104</code>：实例网络连接异常<br>    // - <code>105</code>：实例运行预警<br>    // - <code>106</code>：实例硬盘预警<br>    // - <code>107</code>：实例维护升级</p>
	TaskTypeId *uint64 `json:"TaskTypeId,omitnil,omitempty" name:"TaskTypeId"`

	// <p>任务类型中文名</p>
	TaskTypeName *string `json:"TaskTypeName,omitnil,omitempty" name:"TaskTypeName"`

	// <p>任务创建时间</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>任务详情</p>
	TaskDetail *string `json:"TaskDetail,omitnil,omitempty" name:"TaskDetail"`

	// <p>产品类型，支持取值：<br>    //<br>    // - <code>CVM</code>：云服务器<br>    // - <code>CDH</code>：专用宿主机<br>    // - <code>CPM2.0</code>：裸金属云服务器</p>
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

type ReplayComparison struct {
	// 扁平化的对比指标，Name 编码「<指标> <维度> <统计量>」，例如： "Output Tokens Diff P90"、"Latency Replay Mean"、"TTFT Reference Max" 指标：Output Tokens / Input Tokens / Latency / TTFT / TPOT / Cache Hit Rate 维度：Replay（回放）/ Reference（CLS 原始）/ Diff（差值） 统计量：Count / Mean / Min / Max / AbsMean（仅 Diff）/ P10 / P50 / P75 / P90 / P95 / P99
	// 注意：此字段可能返回 null，表示取不到有效值。
	Metrics []*JudgedMetric `json:"Metrics,omitnil,omitempty" name:"Metrics"`
}

type ResourceConf struct {
	// <p>cpu 处理器资源, 单位为1/1000核 (for预付费)</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Cpu *uint64 `json:"Cpu,omitnil,omitempty" name:"Cpu"`

	// <p>memory 内存资源, 单位为1M (for预付费)</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Memory *uint64 `json:"Memory,omitnil,omitempty" name:"Memory"`

	// <p>gpu Gpu卡资源，单位为1/100卡，例如GpuType=T4时，1 Gpu = 1/100 T4卡 (for预付费)</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Gpu *uint64 `json:"Gpu,omitnil,omitempty" name:"Gpu"`

	// <p>GpuType 卡类型，参考资源组上对应的卡类型。eg: H800,A800,A100,T4,P4,V100等 (for预付费)</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	GpuType *string `json:"GpuType,omitnil,omitempty" name:"GpuType"`

	// <p>计算规格 (for后付费)，可选值如下：<br>TI.S.LARGE.POST: 4C8G<br>TI.S.2XLARGE16.POST:  8C16G<br>TI.S.2XLARGE32.POST:  8C32G<br>TI.S.4XLARGE32.POST:  16C32G<br>TI.S.4XLARGE64.POST:  16C64G<br>TI.S.6XLARGE48.POST:  24C48G<br>TI.S.6XLARGE96.POST:  24C96G<br>TI.S.8XLARGE64.POST:  32C64G<br>TI.S.8XLARGE128.POST : 32C128G<br>TI.GN10.2XLARGE40.POST: 8C40G V100<em>1<br>TI.GN10.5XLARGE80.POST:  18C80G V100</em>2<br>TI.GN10.10XLARGE160.POST :  32C160G V100<em>4<br>TI.GN10.20XLARGE320.POST :  72C320G V100</em>8<br>TI.GN7.8XLARGE128.POST: 32C128G T4<em>1<br>TI.GN7.10XLARGE160.POST: 40C160G T4</em>2<br>TI.GN7.20XLARGE320.POST: 80C320G T4*4</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	InstanceType *string `json:"InstanceType,omitnil,omitempty" name:"InstanceType"`

	// <p>规格模版id</p>
	SpecTemplateId *string `json:"SpecTemplateId,omitnil,omitempty" name:"SpecTemplateId"`
}

type ResourceConfigInfo struct {
	// <p>角色，eg：PS、WORKER、DRIVER、EXECUTOR</p>
	Role *string `json:"Role,omitnil,omitempty" name:"Role"`

	// <p>cpu核数，使用资源组时需配置。单位：1/1000，即1000=1核</p>
	Cpu *uint64 `json:"Cpu,omitnil,omitempty" name:"Cpu"`

	// <p>内存，使用资源组时需配置。单位为MB</p>
	Memory *uint64 `json:"Memory,omitnil,omitempty" name:"Memory"`

	// <p>gpu卡类型，使用资源组时需配置</p>
	GpuType *string `json:"GpuType,omitnil,omitempty" name:"GpuType"`

	// <p>gpu卡数，使用资源组时需配置。单位：1/100，即100=1卡</p>
	Gpu *uint64 `json:"Gpu,omitnil,omitempty" name:"Gpu"`

	// <p>算力规格ID<br>计算规格 (for后付费)，可选值如下：<br>TI.S.LARGE.POST: 4C8G<br>TI.S.2XLARGE16.POST:  8C16G<br>TI.S.2XLARGE32.POST:  8C32G<br>TI.S.4XLARGE32.POST:  16C32G<br>TI.S.4XLARGE64.POST:  16C64G<br>TI.S.6XLARGE48.POST:  24C48G<br>TI.S.6XLARGE96.POST:  24C96G<br>TI.S.8XLARGE64.POST:  32C64G<br>TI.S.8XLARGE128.POST : 32C128G<br>TI.GN10.2XLARGE40.POST: 8C40G V100<em>1<br>TI.GN10.5XLARGE80.POST:  18C80G V100</em>2<br>TI.GN10.10XLARGE160.POST :  32C160G V100<em>4<br>TI.GN10.20XLARGE320.POST :  72C320G V100</em>8<br>TI.GN7.8XLARGE128.POST: 32C128G T4<em>1<br>TI.GN7.10XLARGE160.POST: 40C160G T4</em>2<br>TI.GN7.20XLARGE320.POST: 80C32</p>
	InstanceType *string `json:"InstanceType,omitnil,omitempty" name:"InstanceType"`

	// <p>计算节点数</p>
	InstanceNum *uint64 `json:"InstanceNum,omitnil,omitempty" name:"InstanceNum"`

	// <p>算力规格名称<br>计算规格 (for后付费)，可选值如下：<br>4C8G<br>8C16G<br>8C32G<br>16C32G<br>6C64G<br>24C48G<br>24C96G<br>32C64G<br>32C128G<br>8C40G V100<em>1<br>8C80G V100</em>2<br>32C160G V100<em>4<br>72C320G V100</em>8<br>32C128G T4<em>1<br>40C160G T4</em>2<br>80C32</p>
	InstanceTypeAlias *string `json:"InstanceTypeAlias,omitnil,omitempty" name:"InstanceTypeAlias"`

	// <p>RDMA配置</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RDMAConfig *RDMAConfig `json:"RDMAConfig,omitnil,omitempty" name:"RDMAConfig"`
}

type ResourceGroup struct {
	// <p>资源组id</p>
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// <p>资源组名称</p>
	ResourceGroupName *string `json:"ResourceGroupName,omitnil,omitempty" name:"ResourceGroupName"`

	// <p>可用节点个数(运行中的节点)</p>
	FreeInstance *uint64 `json:"FreeInstance,omitnil,omitempty" name:"FreeInstance"`

	// <p>总节点个数(所有节点)</p>
	TotalInstance *uint64 `json:"TotalInstance,omitnil,omitempty" name:"TotalInstance"`

	// <p>资源组已用的资源</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	UsedResource *GroupResource `json:"UsedResource,omitnil,omitempty" name:"UsedResource"`

	// <p>资源组总资源</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TotalResource *GroupResource `json:"TotalResource,omitnil,omitempty" name:"TotalResource"`

	// <p>节点信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	InstanceSet []*Instance `json:"InstanceSet,omitnil,omitempty" name:"InstanceSet"`

	// <p>标签列表</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TagSet []*Tag `json:"TagSet,omitnil,omitempty" name:"TagSet"`
}

type ResourceGroupAttachedWorkspace struct {
	// <p>工作空间ID</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>工作空间名</p>
	TiProjectName *string `json:"TiProjectName,omitnil,omitempty" name:"TiProjectName"`

	// <p>资源组在当前工作空间下占用资源的任务列表</p>
	RunningJobs []*JobBrief `json:"RunningJobs,omitnil,omitempty" name:"RunningJobs"`
}

type ResourceGroupInWorkspace struct {
	// <p>资源组ID</p>
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// <p>资源组名称</p>
	ResourceGroupName *string `json:"ResourceGroupName,omitnil,omitempty" name:"ResourceGroupName"`

	// <p>地域</p>
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// <p>是否有运行中的任务/服务占用</p>
	Occupied *bool `json:"Occupied,omitnil,omitempty" name:"Occupied"`
}

type ResourceGroupInfo struct {
	// 资源组 id
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// 资源组名称
	ResourceGroupName *string `json:"ResourceGroupName,omitnil,omitempty" name:"ResourceGroupName"`
}

type ResourceGroupJobInfo struct {
	// <p>任务类型</p>
	TaskType *string `json:"TaskType,omitnil,omitempty" name:"TaskType"`

	// <p>任务 ID</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>任务名称</p>
	TaskName *string `json:"TaskName,omitnil,omitempty" name:"TaskName"`

	// <p>任务运行实例ID</p>
	TaskInstanceId *string `json:"TaskInstanceId,omitnil,omitempty" name:"TaskInstanceId"`

	// <p>占用资源的时长，单位秒</p>
	RunningSeconds *int64 `json:"RunningSeconds,omitnil,omitempty" name:"RunningSeconds"`

	// <p>资源配置信息</p>
	TaskResourceInfos []*TaskResourceInfo `json:"TaskResourceInfos,omitnil,omitempty" name:"TaskResourceInfos"`

	// <p>排队序号</p>
	WaitingQueueIndex *uint64 `json:"WaitingQueueIndex,omitnil,omitempty" name:"WaitingQueueIndex"`

	// <p>任务开始排队时间</p>
	StartScheduleTime *string `json:"StartScheduleTime,omitnil,omitempty" name:"StartScheduleTime"`

	// <p>排队时长</p>
	PendingSeconds *int64 `json:"PendingSeconds,omitnil,omitempty" name:"PendingSeconds"`

	// <p>用户UIN</p>
	Uin *string `json:"Uin,omitnil,omitempty" name:"Uin"`

	// <p>子账号UIN</p>
	SubUin *string `json:"SubUin,omitnil,omitempty" name:"SubUin"`

	// <p>子账号名称</p>
	SubUinName *string `json:"SubUinName,omitnil,omitempty" name:"SubUinName"`

	// <p>资源组节点信息</p>
	InstanceSet []*ResourceInstanceInfo `json:"InstanceSet,omitnil,omitempty" name:"InstanceSet"`

	// <p>标签信息</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>工作空间信息</p>
	WorkspaceBriefInfo *WorkspaceBriefInfo `json:"WorkspaceBriefInfo,omitnil,omitempty" name:"WorkspaceBriefInfo"`

	// <p>源头任务ID</p>
	OriginalTaskId *string `json:"OriginalTaskId,omitnil,omitempty" name:"OriginalTaskId"`

	// <p>任务运行优先级 0-9（0 为最高），默认值为5</p>
	Priority *uint64 `json:"Priority,omitnil,omitempty" name:"Priority"`
}

type ResourceGroupRunningJobInfo struct {
	// <p>任务类型</p>
	TaskType *string `json:"TaskType,omitnil,omitempty" name:"TaskType"`

	// <p>任务 ID</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>任务名称</p>
	TaskName *string `json:"TaskName,omitnil,omitempty" name:"TaskName"`

	// <p>任务运行实例ID</p>
	TaskInstanceId *string `json:"TaskInstanceId,omitnil,omitempty" name:"TaskInstanceId"`

	// <p>占用资源的时长，单位秒</p>
	RunningSeconds *int64 `json:"RunningSeconds,omitnil,omitempty" name:"RunningSeconds"`

	// <p>资源配置信息</p>
	TaskResourceInfos []*TaskResourceInfo `json:"TaskResourceInfos,omitnil,omitempty" name:"TaskResourceInfos"`

	// <p>用户UIN</p>
	Uin *string `json:"Uin,omitnil,omitempty" name:"Uin"`

	// <p>子账号UIN</p>
	SubUin *string `json:"SubUin,omitnil,omitempty" name:"SubUin"`

	// <p>子账号名称</p>
	SubUinName *string `json:"SubUinName,omitnil,omitempty" name:"SubUinName"`

	// <p>GPU平均利用率</p>
	TaskGpuUtilizationAvg *int64 `json:"TaskGpuUtilizationAvg,omitnil,omitempty" name:"TaskGpuUtilizationAvg"`

	// <p>GPU最大利用率</p>
	TaskGpuUtilizationMax *int64 `json:"TaskGpuUtilizationMax,omitnil,omitempty" name:"TaskGpuUtilizationMax"`

	// <p>资源组节点信息</p>
	InstanceSet []*ResourceInstanceInfo `json:"InstanceSet,omitnil,omitempty" name:"InstanceSet"`

	// <p>任务创建时间</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>运行的pod的名称</p>
	PodNames []*string `json:"PodNames,omitnil,omitempty" name:"PodNames"`

	// <p>标签信息</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>任务所在的工作空间信息</p>
	WorkspaceBriefInfo *WorkspaceBriefInfo `json:"WorkspaceBriefInfo,omitnil,omitempty" name:"WorkspaceBriefInfo"`

	// <p>源头任务ID</p>
	OriginalTaskId *string `json:"OriginalTaskId,omitnil,omitempty" name:"OriginalTaskId"`

	// <p>任务运行优先级 0-9（0 为最高），默认值为5</p>
	Priority *uint64 `json:"Priority,omitnil,omitempty" name:"Priority"`
}

type ResourceInfo struct {
	// <p>处理器资源, 单位为1/1000核</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Cpu *uint64 `json:"Cpu,omitnil,omitempty" name:"Cpu"`

	// <p>内存资源, 单位为1M</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Memory *uint64 `json:"Memory,omitnil,omitempty" name:"Memory"`

	// <p>Gpu卡个数资源, 单位为0.01单位的GpuType.<br>Gpu=100表示使用了“一张”gpu卡, 但此处的“一张”卡有可能是虚拟化后的1/4卡, 也有可能是整张卡. 取决于实例的机型<br>例1 实例的机型带有1张虚拟gpu卡, 每张虚拟gpu卡对应1/4张实际T4卡, 则此时 GpuType=T4, Gpu=100, RealGpu=25.<br>例2 实例的机型带有4张gpu整卡, 每张卡对应1张实际T4卡, 则 此时 GpuType=T4, Gpu=400, RealGpu=400.</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Gpu *uint64 `json:"Gpu,omitnil,omitempty" name:"Gpu"`

	// <p>Gpu卡型号 T4或者V100。仅展示当前 GPU 卡型号，若存在多类型同时使用，则参考 RealGpuDetailSet 的值。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	GpuType *string `json:"GpuType,omitnil,omitempty" name:"GpuType"`

	// <p>创建或更新时无需填写，仅展示需要关注<br>后付费非整卡实例对应的实际的Gpu卡资源, 表示gpu资源对应实际的gpu卡个数.<br>RealGpu=100表示实际使用了一张gpu卡, 对应实际的实例机型, 有可能代表带有1/4卡的实例4个, 或者带有1/2卡的实例2个, 或者带有1卡的实力1个.</p>
	RealGpu *uint64 `json:"RealGpu,omitnil,omitempty" name:"RealGpu"`

	// <p>创建或更新时无需填写，仅展示需要关注。详细的GPU使用信息。</p>
	RealGpuDetailSet []*GpuDetail `json:"RealGpuDetailSet,omitnil,omitempty" name:"RealGpuDetailSet"`

	// <p>是否开启rdma</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	EnableRDMA *bool `json:"EnableRDMA,omitnil,omitempty" name:"EnableRDMA"`

	// <p>rdma number</p>
	RdmaNumber *uint64 `json:"RdmaNumber,omitnil,omitempty" name:"RdmaNumber"`

	// <p>root disk size(GB)</p>
	RootDisk *uint64 `json:"RootDisk,omitnil,omitempty" name:"RootDisk"`

	// <p>data disk size(GB)</p>
	DataDisk *uint64 `json:"DataDisk,omitnil,omitempty" name:"DataDisk"`

	// <p>rdma</p><p>取值范围：[0, 99]</p>
	Rdma *uint64 `json:"Rdma,omitnil,omitempty" name:"Rdma"`
}

type ResourceInstanceInfo struct {
	// <p>资源组节点ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>资源组节点名称</p>
	InstanceName *string `json:"InstanceName,omitnil,omitempty" name:"InstanceName"`
}

type ResourceInstanceRunningJobInfo struct {
	// <p>pod名称</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	PodName *string `json:"PodName,omitnil,omitempty" name:"PodName"`

	// <p>任务类型</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TaskType *string `json:"TaskType,omitnil,omitempty" name:"TaskType"`

	// <p>任务id</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>任务自定义名称</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TaskName *string `json:"TaskName,omitnil,omitempty" name:"TaskName"`
}

type ResourcePermission struct {
	// <p>资源类型</p>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>资源ID</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>权限值</p>
	Permission *string `json:"Permission,omitnil,omitempty" name:"Permission"`

	// <p>资源名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>创建者子账号</p>
	SubUin *string `json:"SubUin,omitnil,omitempty" name:"SubUin"`

	// <p>创建者昵称</p>
	SubUinName *string `json:"SubUinName,omitnil,omitempty" name:"SubUinName"`

	// <p>数据源简要信息</p>
	DataSourceBrief *DataSourceBrief `json:"DataSourceBrief,omitnil,omitempty" name:"DataSourceBrief"`
}

type ResourceReservationConfig struct {
	// <p>是否开启重启保留资源</p><p>默认值：false</p><p>开启后，任务自动重启时会为新任务保留原任务占用的节点资源，保留时长由 ReserveDurationInHours 指定；新任务开始调度后自动释放。</p>
	Enable *bool `json:"Enable,omitnil,omitempty" name:"Enable"`

	// <p>重启保留资源的保留时长</p><p>取值范围：[1, 9999]</p><p>单位：小时</p><p>仅在 Enable 为 true 时生效；Enable 为 true 时该值必须大于 0。</p>
	ReserveDurationInHours *uint64 `json:"ReserveDurationInHours,omitnil,omitempty" name:"ReserveDurationInHours"`
}

type ResourceSpec struct {
	// 规格简称
	// 注意：此字段可能返回 null，表示取不到有效值。
	SpecAlias *string `json:"SpecAlias,omitnil,omitempty" name:"SpecAlias"`

	// 规格Id
	// 注意：此字段可能返回 null，表示取不到有效值。
	SpecId *string `json:"SpecId,omitnil,omitempty" name:"SpecId"`

	// 规则名称
	// 注意：此字段可能返回 null，表示取不到有效值。
	SpecName *string `json:"SpecName,omitnil,omitempty" name:"SpecName"`
}

type ResourceSupplyAttribute struct {
	// <p>资源供应类型。TIDE:潮汐;SPOT:竞价;空:常规按量后付费</p>
	SupplyType *string `json:"SupplyType,omitnil,omitempty" name:"SupplyType"`

	// <p>集群类型</p><p>枚举值：</p><ul><li>DEFAULT： 默认集群</li><li>THIRD： 第三方集群</li></ul><p>默认值：DEFAULT</p>
	ClusterType *string `json:"ClusterType,omitnil,omitempty" name:"ClusterType"`
}

type ResponseScore struct {
	// model 1
	// 注意：此字段可能返回 null，表示取不到有效值。
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 回答
	// 注意：此字段可能返回 null，表示取不到有效值。
	Response *string `json:"Response,omitnil,omitempty" name:"Response"`

	// 是否打分
	// 注意：此字段可能返回 null，表示取不到有效值。
	IsScored *bool `json:"IsScored,omitnil,omitempty" name:"IsScored"`

	// 打分
	// 注意：此字段可能返回 null，表示取不到有效值。
	Score *float64 `json:"Score,omitnil,omitempty" name:"Score"`
}

type RoleBriefInfo struct {
	// <p>角色id</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RoleId *string `json:"RoleId,omitnil,omitempty" name:"RoleId"`

	// <p>角色名称</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RoleName *string `json:"RoleName,omitnil,omitempty" name:"RoleName"`
}

type RoleInfo struct {
	// <p>角色ID</p>
	RoleId *string `json:"RoleId,omitnil,omitempty" name:"RoleId"`

	// <p>名称</p>
	RoleName *string `json:"RoleName,omitnil,omitempty" name:"RoleName"`

	// <p>角色类型。&quot;SYSTEM&quot; 内置角色，&quot;CUSTOMER&quot; 自定义角色</p>
	RoleType *string `json:"RoleType,omitnil,omitempty" name:"RoleType"`

	// <p>描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>创建时间</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>绑定的用户数</p>
	UserCount *int64 `json:"UserCount,omitnil,omitempty" name:"UserCount"`
}

type RollingUpdate struct {
	// 滚动更新的最大不可用
	MaxUnavailable *NumOrPercent `json:"MaxUnavailable,omitnil,omitempty" name:"MaxUnavailable"`

	// 滚动更新的最大新增实例
	MaxSurge *NumOrPercent `json:"MaxSurge,omitnil,omitempty" name:"MaxSurge"`
}

type RuntimeLib struct {
	// <p>运行库名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>运行库版本号</p>
	Version *string `json:"Version,omitnil,omitempty" name:"Version"`
}

type SSHConfig struct {
	// <p>是否开启ssh</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Enable *bool `json:"Enable,omitnil,omitempty" name:"Enable"`

	// <p>公钥信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	PublicKey *string `json:"PublicKey,omitnil,omitempty" name:"PublicKey"`

	// <p>端口号</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Port *int64 `json:"Port,omitnil,omitempty" name:"Port"`

	// <p>登录命令</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	LoginCommand *string `json:"LoginCommand,omitnil,omitempty" name:"LoginCommand"`

	// <p>登录地址是否改变</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IsAddressChanged *bool `json:"IsAddressChanged,omitnil,omitempty" name:"IsAddressChanged"`

	// <p>POD访问信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	PodSSHInfo *PodSSHInfo `json:"PodSSHInfo,omitnil,omitempty" name:"PodSSHInfo"`

	// <p>VPC内访问信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	VpcSSHInfoList []*VpcSSHInfo `json:"VpcSSHInfoList,omitnil,omitempty" name:"VpcSSHInfoList"`

	// <p>SSH登陆时系统用户名称</p>
	SSHUserName *string `json:"SSHUserName,omitnil,omitempty" name:"SSHUserName"`

	// <p>共享网关SSH登陆IP</p>
	IP *string `json:"IP,omitnil,omitempty" name:"IP"`

	// <p>SSH凭证列表</p>
	UserCredentialIdList []*string `json:"UserCredentialIdList,omitnil,omitempty" name:"UserCredentialIdList"`

	// <p>是否关闭 SSH 共享公网访问。仅在 SSHConfig.Enable=true 时生效。false 或未传表示使用共享公网入口；true 表示只开启任务 SSH，不申请共享公网入口。</p><p>默认值：false</p>
	DisableSharedPublicAccess *bool `json:"DisableSharedPublicAccess,omitnil,omitempty" name:"DisableSharedPublicAccess"`
}

type SchedulePolicy struct {
	// <p>任务优先级，取值 p0~p9，p0 最高、p9 最低</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	PriorityClass *string `json:"PriorityClass,omitnil,omitempty" name:"PriorityClass"`

	// <p>异常重启次数</p><p>取值范围：[0, 100]</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BackOffLimit *int64 `json:"BackOffLimit,omitnil,omitempty" name:"BackOffLimit"`

	// <p>是否支持跨资源组调度</p><p>默认值：false</p><p>开启后，任务调度策略中会带上跨资源组调度标记</p>
	CrossResourceGroupScheduling *bool `json:"CrossResourceGroupScheduling,omitnil,omitempty" name:"CrossResourceGroupScheduling"`

	// <p>是否关闭任务失败作为重启触发条件</p><p>默认值：false</p><ul><li>取值含义：true 表示关闭任务失败触发，false 表示开启（默认，任务失败即重启）。</li><li>本字段单独为 true 不会关闭重启，仍为任务失败即重启。</li><li>只有与 CheckNodeFailureAsRestartTrigger 同时为 true，才改为节点故障触发（判定规则见该字段）。</li></ul>
	DisableTaskFailureAsRestartTrigger *bool `json:"DisableTaskFailureAsRestartTrigger,omitnil,omitempty" name:"DisableTaskFailureAsRestartTrigger"`

	// <p>是否开启节点故障作为重启触发条件</p><p>默认值：false</p><ul><li>取值含义：true 表示开启节点故障触发，false 表示关闭（默认）。</li><li>生效条件：需与 DisableTaskFailureAsRestartTrigger 同时为 true。</li><li>生效后行为：任务失败后先确认节点故障，确认后才重启，超时未确认则不重启。</li><li>未同时为 true 时（含本字段单独为 true）：任务失败即重启。</li></ul>
	CheckNodeFailureAsRestartTrigger *bool `json:"CheckNodeFailureAsRestartTrigger,omitnil,omitempty" name:"CheckNodeFailureAsRestartTrigger"`

	// <p>重启保留资源配置</p>
	ResourceReservationConfig *ResourceReservationConfig `json:"ResourceReservationConfig,omitnil,omitempty" name:"ResourceReservationConfig"`
}

type ScheduleStrategyForm struct {
	// <p>默认优先级 0-9</p>
	DefaultPriority *uint64 `json:"DefaultPriority,omitnil,omitempty" name:"DefaultPriority"`

	// <p>排队策略</p>
	QueuePolicy *string `json:"QueuePolicy,omitnil,omitempty" name:"QueuePolicy"`

	// <p>是否禁用抢占</p>
	DisablePreempt *bool `json:"DisablePreempt,omitnil,omitempty" name:"DisablePreempt"`

	// <p>可被抢占的任务类型</p>
	PreemptiveTaskTypes []*string `json:"PreemptiveTaskTypes,omitnil,omitempty" name:"PreemptiveTaskTypes"`
}

type ScheduledAction struct {
	// 是否要定时停止服务，true or false。true 则 ScheduleStopTime 必填， false 则 ScheduleStopTime 不生效
	ScheduleStop *bool `json:"ScheduleStop,omitnil,omitempty" name:"ScheduleStop"`

	// 要执行定时停止的时间，格式：“2022-01-26T19:46:22+08:00”
	ScheduleStopTime *string `json:"ScheduleStopTime,omitnil,omitempty" name:"ScheduleStopTime"`
}

type SchedulingPolicy struct {
	// 是否启用了跨资源组调度开关
	CrossResourceGroupScheduling *bool `json:"CrossResourceGroupScheduling,omitnil,omitempty" name:"CrossResourceGroupScheduling"`
}

type SchemaInfo struct {
	// 长度30字符内
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 数据类型
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`
}

type ScoreInfo struct {
	// 评测集的提示
	// 注意：此字段可能返回 null，表示取不到有效值。
	Prompt *string `json:"Prompt,omitnil,omitempty" name:"Prompt"`

	// 评测集的标准响应
	// 注意：此字段可能返回 null，表示取不到有效值。
	StandardResponse *string `json:"StandardResponse,omitnil,omitempty" name:"StandardResponse"`

	// 打分
	// 注意：此字段可能返回 null，表示取不到有效值。
	ResponseScores []*ResponseScore `json:"ResponseScores,omitnil,omitempty" name:"ResponseScores"`
}

type ScoringInput struct {
	// 数据集的一条输入
	Data *string `json:"Data,omitnil,omitempty" name:"Data"`

	// 该数据的推理结果
	Responses []*string `json:"Responses,omitnil,omitempty" name:"Responses"`
}

type Service struct {
	// <p>服务组id</p>
	ServiceGroupId *string `json:"ServiceGroupId,omitnil,omitempty" name:"ServiceGroupId"`

	// <p>服务id</p>
	ServiceId *string `json:"ServiceId,omitnil,omitempty" name:"ServiceId"`

	// <p>服务组名</p>
	ServiceGroupName *string `json:"ServiceGroupName,omitnil,omitempty" name:"ServiceGroupName"`

	// <p>服务描述</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ServiceDescription *string `json:"ServiceDescription,omitnil,omitempty" name:"ServiceDescription"`

	// <p>服务的详细信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ServiceInfo *ServiceInfo `json:"ServiceInfo,omitnil,omitempty" name:"ServiceInfo"`

	// <p>集群id</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`

	// <p>地域</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// <p>命名空间</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// <p>付费类型</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ChargeType *string `json:"ChargeType,omitnil,omitempty" name:"ChargeType"`

	// <p>包年包月服务的资源组id，按量计费的服务为空</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// <p>包年包月服务对应的资源组名字</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ResourceGroupName *string `json:"ResourceGroupName,omitnil,omitempty" name:"ResourceGroupName"`

	// <p>服务的标签</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>服务所在的 ingress 的 name</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IngressName *string `json:"IngressName,omitnil,omitempty" name:"IngressName"`

	// <p>创建者</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreatedBy *string `json:"CreatedBy,omitnil,omitempty" name:"CreatedBy"`

	// <p>创建时间</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>更新时间</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// <p>主账号</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Uin *string `json:"Uin,omitnil,omitempty" name:"Uin"`

	// <p>子账号</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SubUin *string `json:"SubUin,omitnil,omitempty" name:"SubUin"`

	// <p>app_id</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AppId *int64 `json:"AppId,omitnil,omitempty" name:"AppId"`

	// <p>服务的业务状态<br>CREATING 创建中<br>CREATE_FAILED 创建失败<br>CREATE_SUCCEED 创建成功<br>ARREARS_STOP 因欠费停止<br>WHITELIST_STOP 白名单额度不足<br>RELEASE_FAILED 资源释放失败<br>WHITELIST_RELEASE_FAILED 白名单资源释放失败<br>TIMEOUT_EXCEPTION 创建超时异常<br>BILLING 计费中<br>WHITELIST_USING 白名单试用中</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BusinessStatus *string `json:"BusinessStatus,omitnil,omitempty" name:"BusinessStatus"`

	// <p>已废弃,以ServiceInfo中的对应为准</p>
	//
	// Deprecated: ServiceLimit is deprecated.
	ServiceLimit *ServiceLimit `json:"ServiceLimit,omitnil,omitempty" name:"ServiceLimit"`

	// <p>已废弃,以ServiceInfo中的对应为准</p>
	//
	// Deprecated: ScheduledAction is deprecated.
	ScheduledAction *ScheduledAction `json:"ScheduledAction,omitnil,omitempty" name:"ScheduledAction"`

	// <p>服务创建失败的原因，创建成功后该字段为默认值 CREATE_SUCCEED</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreateFailedReason *string `json:"CreateFailedReason,omitnil,omitempty" name:"CreateFailedReason"`

	// <p>服务状态<br>CREATING 创建中<br>CREATE_FAILED 创建失败<br>TIMEOUT_EXCEPTION 创建超时异常<br>Normal 正常运行中<br>Stopped 已停止<br>Stopping 停止中<br>Abnormal 异常<br>Pending 启动中<br>Waiting 就绪中</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>费用信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BillingInfo *string `json:"BillingInfo,omitnil,omitempty" name:"BillingInfo"`

	// <p>模型权重</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Weight *int64 `json:"Weight,omitnil,omitempty" name:"Weight"`

	// <p>服务的创建来源<br>AUTO_ML: 来自自动学习的一键发布<br>DEFAULT: 其他来源</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreateSource *string `json:"CreateSource,omitnil,omitempty" name:"CreateSource"`

	// <p>版本号</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Version *string `json:"Version,omitnil,omitempty" name:"Version"`

	// <p>服务组下服务的最高版本号</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	LatestVersion *string `json:"LatestVersion,omitnil,omitempty" name:"LatestVersion"`

	// <p>资源组类别 托管 NORMAL，纳管 SW</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ResourceGroupSWType *string `json:"ResourceGroupSWType,omitnil,omitempty" name:"ResourceGroupSWType"`

	// <p>服务的归档状态  Waiting 等待归档中，Archived 已归档</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ArchiveStatus *string `json:"ArchiveStatus,omitnil,omitempty" name:"ArchiveStatus"`

	// <p>服务的部署类型 [STANDARD 标准部署，DIST 分布式多机部署] 默认STANDARD</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DeployType *string `json:"DeployType,omitnil,omitempty" name:"DeployType"`

	// <p>单副本下的实例数，仅在部署类型为DIST时生效，默认1</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	InstancePerReplicas *string `json:"InstancePerReplicas,omitnil,omitempty" name:"InstancePerReplicas"`

	// <p>用于监控查询的Source<br>枚举值，部分情况下与CreateSource不同，通过该字段兼容</p>
	MonitorSource *string `json:"MonitorSource,omitnil,omitempty" name:"MonitorSource"`

	// <p>服务创建者的子账号名称</p>
	SubUinName *string `json:"SubUinName,omitnil,omitempty" name:"SubUinName"`

	// <p>服务的调度策略</p>
	SchedulingPolicy *SchedulingPolicy `json:"SchedulingPolicy,omitnil,omitempty" name:"SchedulingPolicy"`

	// <p>外部的资源组信息，表示借调了哪些资源组的资源</p>
	ExternalResourceGroups []*ResourceGroupInfo `json:"ExternalResourceGroups,omitnil,omitempty" name:"ExternalResourceGroups"`

	// <p>服务所属的项目 id,0表示默认空间</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>变更服务的子账户</p>
	Changer *string `json:"Changer,omitnil,omitempty" name:"Changer"`

	// <p>变更服务的子账户名称</p>
	ChangerName *string `json:"ChangerName,omitnil,omitempty" name:"ChangerName"`

	// <p>资源供应属性(潮汐/竞价等供应模式);空表示常规按量后付费</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ResourceSupplyAttribute *ResourceSupplyAttribute `json:"ResourceSupplyAttribute,omitnil,omitempty" name:"ResourceSupplyAttribute"`
}

type ServiceCallInfo struct {
	// 服务组id
	// 注意：此字段可能返回 null，表示取不到有效值。
	ServiceGroupId *string `json:"ServiceGroupId,omitnil,omitempty" name:"ServiceGroupId"`

	// 内网http调用地址
	// 注意：此字段可能返回 null，表示取不到有效值。
	InnerHttpAddr *string `json:"InnerHttpAddr,omitnil,omitempty" name:"InnerHttpAddr"`

	// 内网https调用地址
	// 注意：此字段可能返回 null，表示取不到有效值。
	InnerHttpsAddr *string `json:"InnerHttpsAddr,omitnil,omitempty" name:"InnerHttpsAddr"`

	// 内网http调用地址
	// 注意：此字段可能返回 null，表示取不到有效值。
	OuterHttpAddr *string `json:"OuterHttpAddr,omitnil,omitempty" name:"OuterHttpAddr"`

	// 内网https调用地址
	// 注意：此字段可能返回 null，表示取不到有效值。
	OuterHttpsAddr *string `json:"OuterHttpsAddr,omitnil,omitempty" name:"OuterHttpsAddr"`

	// 调用key
	// 注意：此字段可能返回 null，表示取不到有效值。
	AppKey *string `json:"AppKey,omitnil,omitempty" name:"AppKey"`

	// 调用secret
	// 注意：此字段可能返回 null，表示取不到有效值。
	AppSecret *string `json:"AppSecret,omitnil,omitempty" name:"AppSecret"`

	// 鉴权是否开启
	// 注意：此字段可能返回 null，表示取不到有效值。
	AuthorizationEnable *bool `json:"AuthorizationEnable,omitnil,omitempty" name:"AuthorizationEnable"`
}

type ServiceCallInfoV2 struct {
	// 服务组id
	// 注意：此字段可能返回 null，表示取不到有效值。
	ServiceGroupId *string `json:"ServiceGroupId,omitnil,omitempty" name:"ServiceGroupId"`

	// 服务的公网调用地址
	// 注意：此字段可能返回 null，表示取不到有效值。
	InternetEndpoint *string `json:"InternetEndpoint,omitnil,omitempty" name:"InternetEndpoint"`

	// 鉴权是否开启
	// 注意：此字段可能返回 null，表示取不到有效值。
	AuthorizationEnable *bool `json:"AuthorizationEnable,omitnil,omitempty" name:"AuthorizationEnable"`

	// 鉴权token，仅当AuthorizationEnable为true时有效
	// 注意：此字段可能返回 null，表示取不到有效值。
	AuthToken *string `json:"AuthToken,omitnil,omitempty" name:"AuthToken"`

	// LLM token 列表
	AuthTokens []*AuthToken `json:"AuthTokens,omitnil,omitempty" name:"AuthTokens"`

	// 是否开启限流
	EnableLimit *bool `json:"EnableLimit,omitnil,omitempty" name:"EnableLimit"`

	// 访问grpc时需携带的虚拟Host
	GrpcHost *string `json:"GrpcHost,omitnil,omitempty" name:"GrpcHost"`

	// 网关相关配置
	GatewayConfig *GatewayConfig `json:"GatewayConfig,omitnil,omitempty" name:"GatewayConfig"`
}

type ServiceEIP struct {
	// 是否开启TIONE内网到外部的访问
	// 注意：此字段可能返回 null，表示取不到有效值。
	EnableEIP *bool `json:"EnableEIP,omitnil,omitempty" name:"EnableEIP"`

	// 用户VpcId
	// 注意：此字段可能返回 null，表示取不到有效值。
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// 用户subnetId
	// 注意：此字段可能返回 null，表示取不到有效值。
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`
}

type ServiceEIPInfo struct {
	// 服务ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	ServiceId *string `json:"ServiceId,omitnil,omitempty" name:"ServiceId"`

	// 用户VpcId
	// 注意：此字段可能返回 null，表示取不到有效值。
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// 用户子网Id
	// 注意：此字段可能返回 null，表示取不到有效值。
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`
}

type ServiceGroup struct {
	// <p>服务组id</p>
	ServiceGroupId *string `json:"ServiceGroupId,omitnil,omitempty" name:"ServiceGroupId"`

	// <p>服务组名</p>
	ServiceGroupName *string `json:"ServiceGroupName,omitnil,omitempty" name:"ServiceGroupName"`

	// <p>创建者</p>
	CreatedBy *string `json:"CreatedBy,omitnil,omitempty" name:"CreatedBy"`

	// <p>创建时间</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>更新时间</p>
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// <p>主账号</p>
	Uin *string `json:"Uin,omitnil,omitempty" name:"Uin"`

	// <p>服务组下服务总数</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ServiceCount *uint64 `json:"ServiceCount,omitnil,omitempty" name:"ServiceCount"`

	// <p>服务组下在运行的服务数量</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RunningServiceCount *uint64 `json:"RunningServiceCount,omitnil,omitempty" name:"RunningServiceCount"`

	// <p>服务描述</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Services []*Service `json:"Services,omitnil,omitempty" name:"Services"`

	// <p>服务组状态，与服务一致<br> CREATING 创建中<br>     CREATE_FAILED 创建失败<br>     Normal    正常运行中<br>     Stopped  已停止<br>     Stopping 停止中<br>     Abnormal 异常<br>     Pending 启动中<br>     Waiting 就绪中</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>服务组标签</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>服务组下最高版本</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	LatestVersion *string `json:"LatestVersion,omitnil,omitempty" name:"LatestVersion"`

	// <p>服务的业务状态<br>CREATING 创建中<br>     CREATE_FAILED 创建失败<br>     ARREARS_STOP 因欠费被强制停止<br>     BILLING 计费中<br>     WHITELIST_USING 白名单试用中<br>     WHITELIST_STOP 白名单额度不足</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BusinessStatus *string `json:"BusinessStatus,omitnil,omitempty" name:"BusinessStatus"`

	// <p>服务的计费信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BillingInfo *string `json:"BillingInfo,omitnil,omitempty" name:"BillingInfo"`

	// <p>服务的创建来源</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreateSource *string `json:"CreateSource,omitnil,omitempty" name:"CreateSource"`

	// <p>服务组的权重更新状态<br>UPDATING 更新中<br>     UPDATED 更新成功<br>     UPDATE_FAILED 更新失败</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	WeightUpdateStatus *string `json:"WeightUpdateStatus,omitnil,omitempty" name:"WeightUpdateStatus"`

	// <p>服务组下运行的pod数量</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ReplicasCount *uint64 `json:"ReplicasCount,omitnil,omitempty" name:"ReplicasCount"`

	// <p>服务组下期望的pod数</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AvailableReplicasCount *uint64 `json:"AvailableReplicasCount,omitnil,omitempty" name:"AvailableReplicasCount"`

	// <p>服务组的subuin</p>
	SubUin *string `json:"SubUin,omitnil,omitempty" name:"SubUin"`

	// <p>服务组的app_id</p>
	AppId *int64 `json:"AppId,omitnil,omitempty" name:"AppId"`

	// <p>是否开启鉴权</p>
	AuthorizationEnable *bool `json:"AuthorizationEnable,omitnil,omitempty" name:"AuthorizationEnable"`

	// <p>限流鉴权 token 列表</p>
	AuthTokens []*AuthToken `json:"AuthTokens,omitnil,omitempty" name:"AuthTokens"`

	// <p>用于监控的创建来源字段</p>
	MonitorSource *string `json:"MonitorSource,omitnil,omitempty" name:"MonitorSource"`

	// <p>子用户的 nickname</p>
	SubUinName *string `json:"SubUinName,omitnil,omitempty" name:"SubUinName"`

	// <p>网关日志投递相关配置</p>
	GatewayLogConfig *LogConfig `json:"GatewayLogConfig,omitnil,omitempty" name:"GatewayLogConfig"`

	// <p>网关路由相关配置</p>
	GatewayConfig *GatewayConfig `json:"GatewayConfig,omitnil,omitempty" name:"GatewayConfig"`

	// <p>变更服务的子账户</p>
	Changer *string `json:"Changer,omitnil,omitempty" name:"Changer"`

	// <p>变更服务的子账户名称</p>
	ChangerName *string `json:"ChangerName,omitnil,omitempty" name:"ChangerName"`

	// <p>智能路由（SmartRouter）配置与运行时状态。未开启时该字段为空</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SmartRouter *SmartRouter `json:"SmartRouter,omitnil,omitempty" name:"SmartRouter"`
}

type ServiceInfo struct {
	// <p>期望运行的Pod数量，停止状态是0<br>不同计费模式和调节模式下对应关系如下<br>PREPAID 和 POSTPAID_BY_HOUR:<br>手动调节模式下对应 实例数量<br>自动调节模式下对应 基于时间的默认策略的实例数量<br>HYBRID_PAID:<br>后付费实例手动调节模式下对应 实例数量<br>后付费实例自动调节模式下对应 时间策略的默认策略的实例数量</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Replicas *int64 `json:"Replicas,omitnil,omitempty" name:"Replicas"`

	// <p>镜像信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ImageInfo *ImageInfo `json:"ImageInfo,omitnil,omitempty" name:"ImageInfo"`

	// <p>环境变量</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Env []*EnvVar `json:"Env,omitnil,omitempty" name:"Env"`

	// <p>资源信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Resources *ResourceInfo `json:"Resources,omitnil,omitempty" name:"Resources"`

	// <p>后付费实例对应的机型规格</p>
	InstanceType *string `json:"InstanceType,omitnil,omitempty" name:"InstanceType"`

	// <p>模型信息</p>
	ModelInfo *ModelInfo `json:"ModelInfo,omitnil,omitempty" name:"ModelInfo"`

	// <p>是否启用日志</p>
	LogEnable *bool `json:"LogEnable,omitnil,omitempty" name:"LogEnable"`

	// <p>日志配置</p>
	LogConfig *LogConfig `json:"LogConfig,omitnil,omitempty" name:"LogConfig"`

	// <p>是否开启鉴权</p>
	AuthorizationEnable *bool `json:"AuthorizationEnable,omitnil,omitempty" name:"AuthorizationEnable"`

	// <p>hpa配置</p>
	HorizontalPodAutoscaler *HorizontalPodAutoscaler `json:"HorizontalPodAutoscaler,omitnil,omitempty" name:"HorizontalPodAutoscaler"`

	// <p>服务的状态描述</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Status *WorkloadStatus `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>权重</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Weight *uint64 `json:"Weight,omitnil,omitempty" name:"Weight"`

	// <p>资源总量</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ResourceTotal *ResourceInfo `json:"ResourceTotal,omitnil,omitempty" name:"ResourceTotal"`

	// <p>历史实例数</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	OldReplicas *int64 `json:"OldReplicas,omitnil,omitempty" name:"OldReplicas"`

	// <p>计费模式[HYBRID_PAID]时生效, 用于标识混合计费模式下的预付费实例数, 若不填则默认为1</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	HybridBillingPrepaidReplicas *int64 `json:"HybridBillingPrepaidReplicas,omitnil,omitempty" name:"HybridBillingPrepaidReplicas"`

	// <p>历史 HYBRID_PAID 时的实例数，用户恢复服务</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	OldHybridBillingPrepaidReplicas *int64 `json:"OldHybridBillingPrepaidReplicas,omitnil,omitempty" name:"OldHybridBillingPrepaidReplicas"`

	// <p>是否开启模型的热更新。默认不开启</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ModelHotUpdateEnable *bool `json:"ModelHotUpdateEnable,omitnil,omitempty" name:"ModelHotUpdateEnable"`

	// <p>服务的规格别名</p>
	InstanceAlias *string `json:"InstanceAlias,omitnil,omitempty" name:"InstanceAlias"`

	// <p>实例数量调节方式,默认为手动<br>支持：自动 - &quot;AUTO&quot;, 手动 - &quot;MANUAL&quot;</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ScaleMode *string `json:"ScaleMode,omitnil,omitempty" name:"ScaleMode"`

	// <p>定时伸缩任务</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CronScaleJobs []*CronScaleJob `json:"CronScaleJobs,omitnil,omitempty" name:"CronScaleJobs"`

	// <p>定时伸缩策略</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ScaleStrategy *string `json:"ScaleStrategy,omitnil,omitempty" name:"ScaleStrategy"`

	// <p>定时停止的配置</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ScheduledAction *ScheduledAction `json:"ScheduledAction,omitnil,omitempty" name:"ScheduledAction"`

	// <p>实例列表</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	//
	// Deprecated: PodList is deprecated.
	PodList []*string `json:"PodList,omitnil,omitempty" name:"PodList"`

	// <p>Pod列表信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	//
	// Deprecated: Pods is deprecated.
	Pods *Pod `json:"Pods,omitnil,omitempty" name:"Pods"`

	// <p>Pod列表信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	PodInfos []*Pod `json:"PodInfos,omitnil,omitempty" name:"PodInfos"`

	// <p>服务限速限流相关配置</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ServiceLimit *ServiceLimit `json:"ServiceLimit,omitnil,omitempty" name:"ServiceLimit"`

	// <p>是否开启模型的加速, 仅对StableDiffusion(动态加速)格式的模型有效。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ModelTurboEnable *bool `json:"ModelTurboEnable,omitnil,omitempty" name:"ModelTurboEnable"`

	// <p>挂载</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	VolumeMount *VolumeMount `json:"VolumeMount,omitnil,omitempty" name:"VolumeMount"`

	// <p>推理代码信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	InferCodeInfo *InferCodeInfo `json:"InferCodeInfo,omitnil,omitempty" name:"InferCodeInfo"`

	// <p>服务的启动命令</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Command *string `json:"Command,omitnil,omitempty" name:"Command"`

	// <p>开启TIONE内网访问外部设置</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ServiceEIP *ServiceEIP `json:"ServiceEIP,omitnil,omitempty" name:"ServiceEIP"`

	// <p>服务端口，默认为8501</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ServicePort *int64 `json:"ServicePort,omitnil,omitempty" name:"ServicePort"`

	// <p>服务的优雅退出时限。单位为秒，默认值为30，最小为1</p>
	TerminationGracePeriodSeconds *int64 `json:"TerminationGracePeriodSeconds,omitnil,omitempty" name:"TerminationGracePeriodSeconds"`

	// <p>服务实例停止前执行的命令，执行完毕或执行时间超过优雅退出时限后实例结束</p>
	PreStopCommand []*string `json:"PreStopCommand,omitnil,omitempty" name:"PreStopCommand"`

	// <p>是否启用grpc端口</p>
	GrpcEnable *bool `json:"GrpcEnable,omitnil,omitempty" name:"GrpcEnable"`

	// <p>健康探针</p>
	HealthProbe *HealthProbe `json:"HealthProbe,omitnil,omitempty" name:"HealthProbe"`

	// <p>滚动更新配置</p>
	RollingUpdate *RollingUpdate `json:"RollingUpdate,omitnil,omitempty" name:"RollingUpdate"`

	// <p>单副本下的实例数，仅在部署类型为DIST、ROLE时生效，默认1</p>
	InstancePerReplicas *int64 `json:"InstancePerReplicas,omitnil,omitempty" name:"InstancePerReplicas"`

	// <p>批量数据盘挂载配置</p>
	VolumeMounts []*VolumeMount `json:"VolumeMounts,omitnil,omitempty" name:"VolumeMounts"`

	// <p>调度策略 [binpack] 优先占满整机，尽量避免碎卡（默认值）[spread] 优先分散在各个节点，确保服务高可用</p>
	SchedulingStrategy *string `json:"SchedulingStrategy,omitnil,omitempty" name:"SchedulingStrategy"`

	// <p>服务实际运行的节点数</p>
	NodeCount *int64 `json:"NodeCount,omitnil,omitempty" name:"NodeCount"`

	// <p>推理模板Id</p><p>参数格式：推理模板 ID</p>
	InferTemplateId *string `json:"InferTemplateId,omitnil,omitempty" name:"InferTemplateId"`
}

type ServiceLimit struct {
	// 是否开启实例层面限流限速，true or false。true 则 InstanceRpsLimit 必填， false 则 InstanceRpsLimit 不生效
	EnableInstanceRpsLimit *bool `json:"EnableInstanceRpsLimit,omitnil,omitempty" name:"EnableInstanceRpsLimit"`

	// 每个服务实例的 request per second 限速, 0 为不限流
	InstanceRpsLimit *int64 `json:"InstanceRpsLimit,omitnil,omitempty" name:"InstanceRpsLimit"`

	// 是否开启单实例最大并发数限制，true or false。true 则 InstanceReqLimit 必填， false 则 InstanceReqLimit 不生效
	EnableInstanceReqLimit *bool `json:"EnableInstanceReqLimit,omitnil,omitempty" name:"EnableInstanceReqLimit"`

	// 每个服务实例的最大并发
	InstanceReqLimit *int64 `json:"InstanceReqLimit,omitnil,omitempty" name:"InstanceReqLimit"`
}

type SidecarSpec struct {
	// 镜像配置
	ImageInfo *ImageInfo `json:"ImageInfo,omitnil,omitempty" name:"ImageInfo"`
}

type SimpleCFSConfig struct {
	// <p>cfs的实例的ID</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>存储的路径</p>
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`

	// <p>评测集类型</p>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>评测集名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>本评测集使用时的推理参数</p>
	InferParam *string `json:"InferParam,omitnil,omitempty" name:"InferParam"`

	// <p>裁判模型打分代码环境变量</p>
	JudgingFrameworkEnvs []*EvaluationFrameworkEnv `json:"JudgingFrameworkEnvs,omitnil,omitempty" name:"JudgingFrameworkEnvs"`

	// <p>数据集-指标配置的ID（非内置评测集必传）</p>
	DatasetMetricsId *string `json:"DatasetMetricsId,omitnil,omitempty" name:"DatasetMetricsId"`

	// <p>本数据集已配置的指标的指标名：后端返回用</p>
	MetricNames []*string `json:"MetricNames,omitnil,omitempty" name:"MetricNames"`

	// <p>COS物料</p>
	CosPathInfo *CosPathInfo `json:"CosPathInfo,omitnil,omitempty" name:"CosPathInfo"`

	// <p>评测集包含推理结果的模型名称</p>
	InferredForModels []*string `json:"InferredForModels,omitnil,omitempty" name:"InferredForModels"`

	// <p>自定义评测任务配置</p>
	CustomSpec *EvaluationCustomSpec `json:"CustomSpec,omitnil,omitempty" name:"CustomSpec"`

	// <p>待评测的文件名，为空默认为评测目录下所有文件</p>
	FileRelativePaths []*string `json:"FileRelativePaths,omitnil,omitempty" name:"FileRelativePaths"`

	// <p>GooseFS配置</p>
	GooseFSSource *GooseFS `json:"GooseFSSource,omitnil,omitempty" name:"GooseFSSource"`

	// GooseFSx 配置
	GooseFSx *GooseFSx `json:"GooseFSx,omitnil,omitempty" name:"GooseFSx"`

	// GooseFSx 客户端集群 ID
	GooseFSxClientClusterId *string `json:"GooseFSxClientClusterId,omitnil,omitempty" name:"GooseFSxClientClusterId"`

	// CLS 日志数据拉取配置 【后端校验】Type = `CLS_LOG` 时必填；拉取结果保存到本 Input 的 CosPathInfo
	LogPullConfig *LogPullConfig `json:"LogPullConfig,omitnil,omitempty" name:"LogPullConfig"`

	// CLS 日志数据拉取目标存储类型 【后端校验】Type = `CLS_LOG` 时必填
	LogPullTargetStorageType *string `json:"LogPullTargetStorageType,omitnil,omitempty" name:"LogPullTargetStorageType"`
}

type SmartRouter struct {
	// 智能路由开关状态（true=已开启，false=未开启/已停止）
	Enabled *bool `json:"Enabled,omitnil,omitempty" name:"Enabled"`

	// 绑定的服务组 ID（一对一）
	ServiceGroupId *string `json:"ServiceGroupId,omitnil,omitempty" name:"ServiceGroupId"`

	// 组件列表（gateway + scheduler；repeated 为未来扩展预留）
	ComponentList []*SmartRouterComponent `json:"ComponentList,omitnil,omitempty" name:"ComponentList"`

	// 创建人
	Creator *string `json:"Creator,omitnil,omitempty" name:"Creator"`

	// 创建时间
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 更新时间
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`
}

type SmartRouterComponent struct {
	// <p>组件名称：{ServiceGroupId}-gateway / {ServiceGroupId}-scheduler</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>组件类型：&quot;Gateway&quot; / &quot;Scheduler&quot;</p>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>组件镜像（从 K8s Deployment 实时查询）</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ImageInfo *ImageInfo `json:"ImageInfo,omitnil,omitempty" name:"ImageInfo"`

	// <p>期望配置（Replicas/Cpu/Memory/Env）</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ResourceConfig *SmartRouterResourceConfig `json:"ResourceConfig,omitnil,omitempty" name:"ResourceConfig"`

	// <p>组件状态：CREATING 创建中 / CREATE_FAILED 创建失败 / Normal 正常运行中 / Stopped 已停止 / Stopping 停止中 / Abnormal 异常 / Pending 启动中 / Waiting 就绪中</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>资源规格（查询时回显用户创建/修改时的资源选择）。公有云场景展示：ChargeType / Zone / ResourceSupplyAttribute / ResourceGroupSWType；内网版场景展示：QueueId</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ResourceSpec *SmartRouterResourceSpec `json:"ResourceSpec,omitnil,omitempty" name:"ResourceSpec"`

	// <p>业务状态（组件级计费状态，Gateway/Scheduler 独立判定）：Billing 计费中 / Normal 正常（未计费或已停止计费）/ WhitelistUsing 白名单使用中（免计费）</p>
	BusinessStatus *string `json:"BusinessStatus,omitnil,omitempty" name:"BusinessStatus"`

	// <p>费用信息（组件级计费明细 JSON 字符串，格式与 Service.BillingInfo 一致，前端可复用同一渲染逻辑）</p>
	BillingInfo *string `json:"BillingInfo,omitnil,omitempty" name:"BillingInfo"`

	// <p>组件 Pod 列表。Gateway、Scheduler 各自返回未驱逐的实例，结构与 ServiceInfo.PodInfos 相同。IP 取 Pod 状态里的 PodIP，未调度时为空。只在查询响应里返回，创建和修改不读取本字段。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	PodInfos []*Pod `json:"PodInfos,omitnil,omitempty" name:"PodInfos"`
}

type SmartRouterResourceConfig struct {
	// <p>副本数，最小 1，建议 &gt;=2 以确保高可用；Scheduler（EPP）默认 2（保障 EPP 高可用与 Gossip 同步）</p>
	Replicas *uint64 `json:"Replicas,omitnil,omitempty" name:"Replicas"`

	// <p>处理器资源，单位为 1/1000 核（milliCPU），与 EMS 一致</p>
	Cpu *uint64 `json:"Cpu,omitnil,omitempty" name:"Cpu"`

	// <p>内存资源，单位为 1MB，与 EMS 一致</p>
	Memory *uint64 `json:"Memory,omitnil,omitempty" name:"Memory"`

	// <p>自定义环境变量，用于覆盖 Deployment 内置默认环境变量。Gateway 典型用途：覆盖 BACKEND_SERVICE_HOST 等；Scheduler 典型用途：覆盖 LRU_CAPACITY、BLOCK_SIZE_TOKENS 等</p>
	Env []*EnvVar `json:"Env,omitnil,omitempty" name:"Env"`

	// <p>实例类型/规格，用于指定组件运行的机器规格</p>
	InstanceType *string `json:"InstanceType,omitnil,omitempty" name:"InstanceType"`

	// <p>sidecar 容器配置，复用推理服务同款 SidecarSpec；未设置或 ImageInfo.ImageUrl 为空时不创建 sidecar 容器。sidecar 容器环境变量与组件主容器保持一致，不单独下发</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Sidecar *SidecarSpec `json:"Sidecar,omitnil,omitempty" name:"Sidecar"`
}

type SmartRouterResourceSpec struct {
	// <p>付费模式：PREPAID（预付费）/ POSTPAID_BY_HOUR（后付费）。不传则默认 POSTPAID_BY_HOUR</p>
	ChargeType *string `json:"ChargeType,omitnil,omitempty" name:"ChargeType"`

	// <p>预付费资源组 ID（ChargeType=PREPAID 时必填）</p>
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// <p>预付费资源组名称（output only，ChargeType=PREPAID 时有值，查询时回显）</p>
	ResourceGroupName *string `json:"ResourceGroupName,omitnil,omitempty" name:"ResourceGroupName"`

	// <p>可用区（如 ap-guangzhou-3），公有云场景用于指定机器来源</p>
	Zone *string `json:"Zone,omitnil,omitempty" name:"Zone"`

	// <p>资源队列 ID（内网版使用，标识任务所属的调度队列）</p>
	QueueId *string `json:"QueueId,omitnil,omitempty" name:"QueueId"`

	// <p>服务的优先级，可选范围 [0,9]，默认 0（内网版/私有化使用）</p>
	Priority *int64 `json:"Priority,omitnil,omitempty" name:"Priority"`

	// <p>资源供应属性（潮汐/竞价等供应模式），公有云场景用于指定机器来源类型。仅区分供应来源，计费/部署/伸缩仍按后付费处理（ChargeType 恒为 POSTPAID_BY_HOUR）</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ResourceSupplyAttribute *ResourceSupplyAttribute `json:"ResourceSupplyAttribute,omitnil,omitempty" name:"ResourceSupplyAttribute"`

	// <p>资源组类型（output only，查询时回显供前端区分资源组表单）。枚举值：NORMAL（托管资源组）/ SW（纳管资源组）。按量计费（ChargeType=POSTPAID_BY_HOUR）时为空；写入时仍以查询到的资源组实际类型为准，调用方无需传入</p>
	ResourceGroupSWType *string `json:"ResourceGroupSWType,omitnil,omitempty" name:"ResourceGroupSWType"`
}

type Spec struct {
	// <p>计费项标签</p>
	SpecId *string `json:"SpecId,omitnil,omitempty" name:"SpecId"`

	// <p>计费项名称</p>
	SpecName *string `json:"SpecName,omitnil,omitempty" name:"SpecName"`

	// <p>计费项显示名称</p>
	SpecAlias *string `json:"SpecAlias,omitnil,omitempty" name:"SpecAlias"`

	// <p>是否售罄</p>
	Available *bool `json:"Available,omitnil,omitempty" name:"Available"`

	// <p>当前资源售罄时，可用的区域有哪些</p>
	AvailableRegion []*string `json:"AvailableRegion,omitnil,omitempty" name:"AvailableRegion"`

	// <p>当前计费项支持的特性</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SpecFeatures []*string `json:"SpecFeatures,omitnil,omitempty" name:"SpecFeatures"`

	// <p>计费项类型</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SpecType *string `json:"SpecType,omitnil,omitempty" name:"SpecType"`

	// <p>GPU类型</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	GpuType *string `json:"GpuType,omitnil,omitempty" name:"GpuType"`

	// <p>计费项pid</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Pid *string `json:"Pid,omitnil,omitempty" name:"Pid"`

	// <p>计费项CategoryId</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CategoryId *string `json:"CategoryId,omitnil,omitempty" name:"CategoryId"`

	// <p>CPU核数; 单位为1/1000核，比如100表示0.1核</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Cpu *uint64 `json:"Cpu,omitnil,omitempty" name:"Cpu"`

	// <p>内存；单位为1MB</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Memory *uint64 `json:"Memory,omitnil,omitempty" name:"Memory"`

	// <p>总卡数；单位为1/100卡，比如100代表1卡</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Gpu *uint64 `json:"Gpu,omitnil,omitempty" name:"Gpu"`

	// <p>显存；单位为1/100GB，比如100代表1GB</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	GpuMemory *uint64 `json:"GpuMemory,omitnil,omitempty" name:"GpuMemory"`

	// <p>cvm类型</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CVMInstanceType *string `json:"CVMInstanceType,omitnil,omitempty" name:"CVMInstanceType"`

	// <p>是否被配额限制</p>
	QuotaAllowed *bool `json:"QuotaAllowed,omitnil,omitempty" name:"QuotaAllowed"`

	// <p>CVM机型实例族</p>
	InstanceFamily *string `json:"InstanceFamily,omitnil,omitempty" name:"InstanceFamily"`

	// <p>本地磁盘信息</p>
	LocalDiskTypeList []*LocalDiskType `json:"LocalDiskTypeList,omitnil,omitempty" name:"LocalDiskTypeList"`

	// <p>规格对应的额度(非精确)</p>
	Quota *uint64 `json:"Quota,omitnil,omitempty" name:"Quota"`

	// <p>支持的集群队列列表</p>
	SupportedClusterList []*ClusterRoomInfo `json:"SupportedClusterList,omitnil,omitempty" name:"SupportedClusterList"`

	// <p>可供货的可用区列表</p>
	AvailableZones []*ZoneInfo `json:"AvailableZones,omitnil,omitempty" name:"AvailableZones"`

	// <p>售罄原因</p>
	SoldOutReason *string `json:"SoldOutReason,omitnil,omitempty" name:"SoldOutReason"`
}

type SpecPrice struct {
	// 计费项名称
	SpecName *string `json:"SpecName,omitnil,omitempty" name:"SpecName"`

	// 原价，单位：分。最大值42亿，超过则返回0
	TotalCost *uint64 `json:"TotalCost,omitnil,omitempty" name:"TotalCost"`

	// 优惠后的价格，单位：分
	RealTotalCost *uint64 `json:"RealTotalCost,omitnil,omitempty" name:"RealTotalCost"`

	// 计费项数量
	SpecCount *uint64 `json:"SpecCount,omitnil,omitempty" name:"SpecCount"`
}

type SpecTemp struct {
	// 规格模版名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 默认取值1.0，范围0.0-10000.0，步长为0.1
	Cpu *float64 `json:"Cpu,omitnil,omitempty" name:"Cpu"`

	// 单位G，默认取值1.00，范围0.25-1024000.00，步长为0.25
	Memory *float64 `json:"Memory,omitnil,omitempty" name:"Memory"`

	// 规格模版id，新增可不传，修改必传
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// 卡型号
	GpuType *string `json:"GpuType,omitnil,omitempty" name:"GpuType"`

	// 默认取值0.0，范围0.0-1025，步长为0.1（取值在0-1之间时）和1（取值大于等于1时）
	Gpu *float64 `json:"Gpu,omitnil,omitempty" name:"Gpu"`

	// 规格模版是否资源充足
	// 注意：此字段可能返回 null，表示取不到有效值。
	Available *bool `json:"Available,omitnil,omitempty" name:"Available"`
}

type SpecUnit struct {
	// 计费项名称
	SpecName *string `json:"SpecName,omitnil,omitempty" name:"SpecName"`

	// 计费项数量,建议不超过100万
	SpecCount *uint64 `json:"SpecCount,omitnil,omitempty" name:"SpecCount"`
}

type SpotOptions struct {
	// 最高价格
	MaxPrice *string `json:"MaxPrice,omitnil,omitempty" name:"MaxPrice"`

	// 竞价类型
	SpotInstanceType *string `json:"SpotInstanceType,omitnil,omitempty" name:"SpotInstanceType"`
}

type SpotPaidNode struct {
	// <p>计费类型, 竞价默认写SPOTPAID</p>
	InstanceChargeType *string `json:"InstanceChargeType,omitnil,omitempty" name:"InstanceChargeType"`

	// <p>实例所属可用区</p>
	Placement *Placement `json:"Placement,omitnil,omitempty" name:"Placement"`

	// <p>实例机型, S5.LARGE4</p>
	InstanceType *string `json:"InstanceType,omitnil,omitempty" name:"InstanceType"`

	// <p>实例系统盘配置信息</p>
	SystemDisk *SystemDisk `json:"SystemDisk,omitnil,omitempty" name:"SystemDisk"`

	// <p>实例数据盘配置信息</p>
	DataDisks []*DataDisk `json:"DataDisks,omitnil,omitempty" name:"DataDisks"`

	// <p>私有网络相关信息配置</p>
	VirtualPrivateCloud *VirtualPrivateCloud `json:"VirtualPrivateCloud,omitnil,omitempty" name:"VirtualPrivateCloud"`

	// <p>网络带宽相关信息配置</p>
	InternetAccessible *InternetAccessible `json:"InternetAccessible,omitnil,omitempty" name:"InternetAccessible"`

	// <p>购买实例数量</p>
	InstanceCount *int64 `json:"InstanceCount,omitnil,omitempty" name:"InstanceCount"`

	// <p>实例计费参数</p>
	InstanceMarketOptions *InstanceMarketOptions `json:"InstanceMarketOptions,omitnil,omitempty" name:"InstanceMarketOptions"`

	// <p>高性能计算集群ID</p>
	HpcClusterId *string `json:"HpcClusterId,omitnil,omitempty" name:"HpcClusterId"`

	// <p>实例所属安全组</p>
	SecurityGroupIds []*string `json:"SecurityGroupIds,omitnil,omitempty" name:"SecurityGroupIds"`

	// <p>是否自动续买</p>
	AutoRenew *bool `json:"AutoRenew,omitnil,omitempty" name:"AutoRenew"`

	// <p>实例名称模板</p>
	InstanceName *string `json:"InstanceName,omitnil,omitempty" name:"InstanceName"`
}

type StartCmdInfo struct {
	// 启动命令
	StartCmd *string `json:"StartCmd,omitnil,omitempty" name:"StartCmd"`

	// ps启动命令
	PsStartCmd *string `json:"PsStartCmd,omitnil,omitempty" name:"PsStartCmd"`

	// worker启动命令
	WorkerStartCmd *string `json:"WorkerStartCmd,omitnil,omitempty" name:"WorkerStartCmd"`
}

// Predefined struct for user
type StartNotebookRequestParams struct {
	// notebook id
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

type StartNotebookRequest struct {
	*tchttp.BaseRequest
	
	// notebook id
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

func (r *StartNotebookRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *StartNotebookRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Id")
	delete(f, "TiProjectId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "StartNotebookRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type StartNotebookResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type StartNotebookResponse struct {
	*tchttp.BaseResponse
	Response *StartNotebookResponseParams `json:"Response"`
}

func (r *StartNotebookResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *StartNotebookResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type StartTrainingTaskRequestParams struct {
	// 训练任务ID
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

type StartTrainingTaskRequest struct {
	*tchttp.BaseRequest
	
	// 训练任务ID
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

func (r *StartTrainingTaskRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *StartTrainingTaskRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Id")
	delete(f, "TiProjectId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "StartTrainingTaskRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type StartTrainingTaskResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type StartTrainingTaskResponse struct {
	*tchttp.BaseResponse
	Response *StartTrainingTaskResponseParams `json:"Response"`
}

func (r *StartTrainingTaskResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *StartTrainingTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type StatefulSetCondition struct {
	// 信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	Message *string `json:"Message,omitnil,omitempty" name:"Message"`

	// 原因
	// 注意：此字段可能返回 null，表示取不到有效值。
	Reason *string `json:"Reason,omitnil,omitempty" name:"Reason"`

	// Status of the condition, one of True, False, Unknown.
	// 注意：此字段可能返回 null，表示取不到有效值。
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// 类型
	// 注意：此字段可能返回 null，表示取不到有效值。
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 上次更新的时间
	// 注意：此字段可能返回 null，表示取不到有效值。
	LastTransitionTime *string `json:"LastTransitionTime,omitnil,omitempty" name:"LastTransitionTime"`

	// 上次更新的时间
	// 注意：此字段可能返回 null，表示取不到有效值。
	LastUpdateTime *string `json:"LastUpdateTime,omitnil,omitempty" name:"LastUpdateTime"`
}

// Predefined struct for user
type StopModelAccelerateTaskRequestParams struct {
	// <p>模型加速任务ID</p>
	ModelAccTaskId *string `json:"ModelAccTaskId,omitnil,omitempty" name:"ModelAccTaskId"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

type StopModelAccelerateTaskRequest struct {
	*tchttp.BaseRequest
	
	// <p>模型加速任务ID</p>
	ModelAccTaskId *string `json:"ModelAccTaskId,omitnil,omitempty" name:"ModelAccTaskId"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

func (r *StopModelAccelerateTaskRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *StopModelAccelerateTaskRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ModelAccTaskId")
	delete(f, "TiProjectId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "StopModelAccelerateTaskRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type StopModelAccelerateTaskResponseParams struct {
	// <p>模型加速任务ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ModelAccTaskId *string `json:"ModelAccTaskId,omitnil,omitempty" name:"ModelAccTaskId"`

	// <p>异步任务ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AsyncTaskId *string `json:"AsyncTaskId,omitnil,omitempty" name:"AsyncTaskId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type StopModelAccelerateTaskResponse struct {
	*tchttp.BaseResponse
	Response *StopModelAccelerateTaskResponseParams `json:"Response"`
}

func (r *StopModelAccelerateTaskResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *StopModelAccelerateTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type StopNotebookRequestParams struct {
	// notebook id
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

type StopNotebookRequest struct {
	*tchttp.BaseRequest
	
	// notebook id
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

func (r *StopNotebookRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *StopNotebookRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Id")
	delete(f, "TiProjectId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "StopNotebookRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type StopNotebookResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type StopNotebookResponse struct {
	*tchttp.BaseResponse
	Response *StopNotebookResponseParams `json:"Response"`
}

func (r *StopNotebookResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *StopNotebookResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type StopObjectiveEvaluationRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 任务id
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`
}

type StopObjectiveEvaluationRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 任务id
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`
}

func (r *StopObjectiveEvaluationRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *StopObjectiveEvaluationRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "TaskId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "StopObjectiveEvaluationRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type StopObjectiveEvaluationResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type StopObjectiveEvaluationResponse struct {
	*tchttp.BaseResponse
	Response *StopObjectiveEvaluationResponseParams `json:"Response"`
}

func (r *StopObjectiveEvaluationResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *StopObjectiveEvaluationResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type StopPerformanceEvaluationRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>任务id</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`
}

type StopPerformanceEvaluationRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>任务id</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`
}

func (r *StopPerformanceEvaluationRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *StopPerformanceEvaluationRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "TaskId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "StopPerformanceEvaluationRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type StopPerformanceEvaluationResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type StopPerformanceEvaluationResponse struct {
	*tchttp.BaseResponse
	Response *StopPerformanceEvaluationResponseParams `json:"Response"`
}

func (r *StopPerformanceEvaluationResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *StopPerformanceEvaluationResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type StopSubjectiveEvaluationRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 任务id
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`
}

type StopSubjectiveEvaluationRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 任务id
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`
}

func (r *StopSubjectiveEvaluationRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *StopSubjectiveEvaluationRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "TaskId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "StopSubjectiveEvaluationRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type StopSubjectiveEvaluationResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type StopSubjectiveEvaluationResponse struct {
	*tchttp.BaseResponse
	Response *StopSubjectiveEvaluationResponseParams `json:"Response"`
}

func (r *StopSubjectiveEvaluationResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *StopSubjectiveEvaluationResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type StopTrainingTaskRequestParams struct {
	// 训练任务ID
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

type StopTrainingTaskRequest struct {
	*tchttp.BaseRequest
	
	// 训练任务ID
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

func (r *StopTrainingTaskRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *StopTrainingTaskRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Id")
	delete(f, "TiProjectId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "StopTrainingTaskRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type StopTrainingTaskResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type StopTrainingTaskResponse struct {
	*tchttp.BaseResponse
	Response *StopTrainingTaskResponseParams `json:"Response"`
}

func (r *StopTrainingTaskResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *StopTrainingTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type StoppingConditionItem struct {
	// 指标名，达到对应 Value 阈值后停止，常见取值： "MaxTTFT":              最大 TTFT（秒） "MaxTPOT":              最大 TPOT（秒） "MaxE2E":               最大 E2E（秒）
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 该指标对应的阈值
	Value *float64 `json:"Value,omitnil,omitempty" name:"Value"`
}

type StorageExtraConf struct {
	// <p>cfs的存储类型<br>  // HP:通用性能型<br>  // SD:通用标准型<br>  // TP:turbo性能型<br>  // TB:turbo标准型<br>  // THP:吞吐型</p>
	CFSStorageType *string `json:"CFSStorageType,omitnil,omitempty" name:"CFSStorageType"`

	// <p>cfs的协议</p>
	CFSProtocol *string `json:"CFSProtocol,omitnil,omitempty" name:"CFSProtocol"`
}

type SubAccountInfo struct {
	// 腾讯云主账号UIN
	Uin *string `json:"Uin,omitnil,omitempty" name:"Uin"`

	// 腾讯云子账号UIN
	SubUin *string `json:"SubUin,omitnil,omitempty" name:"SubUin"`

	// 子账号名称
	SubUinName *string `json:"SubUinName,omitnil,omitempty" name:"SubUinName"`

	// 子账号在Linux下的UID
	LinuxUid *int64 `json:"LinuxUid,omitnil,omitempty" name:"LinuxUid"`

	// 子账号在Linux下的GID
	LinuxGid *int64 `json:"LinuxGid,omitnil,omitempty" name:"LinuxGid"`

	// 子账号在Linux下的用户名
	LinuxUserName *string `json:"LinuxUserName,omitnil,omitempty" name:"LinuxUserName"`

	// 是否开启 root 登录
	EnableRootLogin *bool `json:"EnableRootLogin,omitnil,omitempty" name:"EnableRootLogin"`

	// 更新时间
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`
}

type SubevalCompMetric struct {
	// 当前数据是哪个任务评出来的（ID）
	// 注意：此字段可能返回 null，表示取不到有效值。
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 当前数据是哪个任务评出来的（任务名）
	// 注意：此字段可能返回 null，表示取不到有效值。
	TaskName *string `json:"TaskName,omitnil,omitempty" name:"TaskName"`

	// 当前数据是任务的哪个模型评出来的：行名
	// 注意：此字段可能返回 null，表示取不到有效值。
	Model *EvalModel `json:"Model,omitnil,omitempty" name:"Model"`

	// 当前数据是任务的哪个CFS的数据集评出来的：列名
	// 注意：此字段可能返回 null，表示取不到有效值。
	Dataset *SimpleCFSConfig `json:"Dataset,omitnil,omitempty" name:"Dataset"`

	// 当前数据的值
	// 注意：此字段可能返回 null，表示取不到有效值。
	Value *float64 `json:"Value,omitnil,omitempty" name:"Value"`
}

type SubevalCompResult struct {
	// 当前是哪个指标对应的数据
	// 注意：此字段可能返回 null，表示取不到有效值。
	MetricName *string `json:"MetricName,omitnil,omitempty" name:"MetricName"`

	// 主观评测对比表格数据点
	// 注意：此字段可能返回 null，表示取不到有效值。
	SubevalCompMetrics []*SubevalCompMetric `json:"SubevalCompMetrics,omitnil,omitempty" name:"SubevalCompMetrics"`
}

type SubjectiveEvaluation struct {
	// <p>任务ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>评测名称</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>进度</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Progress *float64 `json:"Progress,omitnil,omitempty" name:"Progress"`

	// <p>状态</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>失败原因</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	FailureReason *string `json:"FailureReason,omitnil,omitempty" name:"FailureReason"`

	// <p>创建时间</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>计费与资源</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ChargeType *string `json:"ChargeType,omitnil,omitempty" name:"ChargeType"`

	// <p>计费与资源</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// <p>计费与资源</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Resources *ResourceInfo `json:"Resources,omitnil,omitempty" name:"Resources"`

	// <p>资源类型</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	InstanceType *string `json:"InstanceType,omitnil,omitempty" name:"InstanceType"`

	// <p>资源组名称</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ResourceGroupName *string `json:"ResourceGroupName,omitnil,omitempty" name:"ResourceGroupName"`

	// <p>错误码</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	FailureCode *string `json:"FailureCode,omitnil,omitempty" name:"FailureCode"`

	// <p>计费信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BillingInfo *string `json:"BillingInfo,omitnil,omitempty" name:"BillingInfo"`

	// <p>计费状态</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BusinessStatus *string `json:"BusinessStatus,omitnil,omitempty" name:"BusinessStatus"`

	// <p>评测的模型列表</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Models []*EvalModel `json:"Models,omitnil,omitempty" name:"Models"`

	// <p>评测集</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Datasets []*SimpleCFSConfig `json:"Datasets,omitnil,omitempty" name:"Datasets"`

	// <p>标签</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>资源组类型</p>
	ResourceGroupSWType *string `json:"ResourceGroupSWType,omitnil,omitempty" name:"ResourceGroupSWType"`

	// <p>部署类型</p>
	DeployType *string `json:"DeployType,omitnil,omitempty" name:"DeployType"`

	// <p>单副本下的实例数，仅在部署类型为DIST时生效，默认1</p>
	InstancePerReplicas *int64 `json:"InstancePerReplicas,omitnil,omitempty" name:"InstancePerReplicas"`

	// <p>Uin</p>
	Uin *string `json:"Uin,omitnil,omitempty" name:"Uin"`

	// <p>SubUin</p>
	SubUin *string `json:"SubUin,omitnil,omitempty" name:"SubUin"`

	// <p>SubUinName</p>
	SubUinName *string `json:"SubUinName,omitnil,omitempty" name:"SubUinName"`

	// <p>Region</p>
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// <p>后付费资源信息</p>
	InstanceTypeAlias *string `json:"InstanceTypeAlias,omitnil,omitempty" name:"InstanceTypeAlias"`

	// <p>已运行时长（秒）</p>
	DurationInSeconds *int64 `json:"DurationInSeconds,omitnil,omitempty" name:"DurationInSeconds"`

	// <p>估算剩余时长<br>如果EndTime存在且不为空，则 DurationInSeconds := time.Now() - StartTime<br>否则为估算剩余时长</p>
	RemainingDurationInSeconds *int64 `json:"RemainingDurationInSeconds,omitnil,omitempty" name:"RemainingDurationInSeconds"`

	// <p>评测进度详情</p>
	Events []*ObjevalEvent `json:"Events,omitnil,omitempty" name:"Events"`

	// <p>模型第一个评测集完成的时间</p>
	FirstCompletionTime *string `json:"FirstCompletionTime,omitnil,omitempty" name:"FirstCompletionTime"`

	// 逻辑任务 ID；CAM / 标签资源 ID，规则与 TaskId 一致
	MainTaskId *string `json:"MainTaskId,omitnil,omitempty" name:"MainTaskId"`

	// 逻辑任务内的执行序号，从 1 开始
	ExecutionSeq *int64 `json:"ExecutionSeq,omitnil,omitempty" name:"ExecutionSeq"`

	// 本次 execution 进入终态的时间，RFC3339；未终态时为空
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 是否为该逻辑任务下最新 execution（冗余展示字段）
	IsLatest *bool `json:"IsLatest,omitnil,omitempty" name:"IsLatest"`

	// 同逻辑任务下全部 execution 摘要；仅当列表请求 DetailLevel 为 RECORD_BRIEF 时返回，按 ExecutionSeq 降序（最新在前）
	// 注意：此字段可能返回 null，表示取不到有效值。
	ExecutionRecords []*ExecutionRecord `json:"ExecutionRecords,omitnil,omitempty" name:"ExecutionRecords"`

	// <p>资源供应属性；SupplyType: TIDE 潮汐 / SPOT 竞价 / 空</p>
	ResourceSupplyAttribute *ResourceSupplyAttribute `json:"ResourceSupplyAttribute,omitnil,omitempty" name:"ResourceSupplyAttribute"`

	// 资源所属工作空间 ID，默认空间为 "0"
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

type SubjectiveEvaluationEvent struct {
	// <p>// Subject 事件主题：<br>// <code>MODEL_DEPLOYMENT</code>: 模型部署 -&gt; 列表页<br>// <code>MODEL</code>: 评测当前模型 -&gt; 结果页<br>// <code>MODEL_DATASET</code>: 评测当前数据集 -&gt; 列表页 + 结果页</p>
	Subject *string `json:"Subject,omitnil,omitempty" name:"Subject"`

	// <p>状态</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>关于哪个模型（从 1 开始）</p>
	ModelIndex *int64 `json:"ModelIndex,omitnil,omitempty" name:"ModelIndex"`

	// <p>关于哪个评测集（从 1 开始）</p>
	DatasetIndex *int64 `json:"DatasetIndex,omitnil,omitempty" name:"DatasetIndex"`

	// <p>进度的总量</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>进度的已完成量</p>
	FinishedCount *int64 `json:"FinishedCount,omitnil,omitempty" name:"FinishedCount"`

	// <p>事件开始时间</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>事件结束时间</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>已持续时长（秒）</p>
	DurationInSeconds *int64 `json:"DurationInSeconds,omitnil,omitempty" name:"DurationInSeconds"`

	// <p>预估剩余时长（秒）</p>
	RemainingDurationInSeconds *int64 `json:"RemainingDurationInSeconds,omitnil,omitempty" name:"RemainingDurationInSeconds"`

	// <p>评测时间附属信息</p>
	Attachments []*EvaluationEventAttachment `json:"Attachments,omitnil,omitempty" name:"Attachments"`

	// <p>评测集</p>
	Dataset *SimpleCFSConfig `json:"Dataset,omitnil,omitempty" name:"Dataset"`

	// <p>模型</p>
	Model *EvalModel `json:"Model,omitnil,omitempty" name:"Model"`

	// <p>任务模式</p>
	JobMode *string `json:"JobMode,omitnil,omitempty" name:"JobMode"`

	// <p>失败原因错误码；Status 为 PENDING 时可能承载排队原因对应的错误码；空字符串表示无</p>
	FailureCode *string `json:"FailureCode,omitnil,omitempty" name:"FailureCode"`

	// <p>失败原因；Status 为 PENDING 时可能承载排队原因；空字符串表示无</p>
	FailureReason *string `json:"FailureReason,omitnil,omitempty" name:"FailureReason"`
}

type SubjectiveMetric struct {
	// 指标值
	// 注意：此字段可能返回 null，表示取不到有效值。
	Value *float64 `json:"Value,omitnil,omitempty" name:"Value"`
}

// Predefined struct for user
type SubmitEvaluationScoreRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 任务id
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 总体的第几条
	Index *uint64 `json:"Index,omitnil,omitempty" name:"Index"`

	// 打分
	Scores []*float64 `json:"Scores,omitnil,omitempty" name:"Scores"`
}

type SubmitEvaluationScoreRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 任务id
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 总体的第几条
	Index *uint64 `json:"Index,omitnil,omitempty" name:"Index"`

	// 打分
	Scores []*float64 `json:"Scores,omitnil,omitempty" name:"Scores"`
}

func (r *SubmitEvaluationScoreRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *SubmitEvaluationScoreRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "TaskId")
	delete(f, "Index")
	delete(f, "Scores")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "SubmitEvaluationScoreRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type SubmitEvaluationScoreResponseParams struct {
	// 任务id
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 总体的第几条
	Index *uint64 `json:"Index,omitnil,omitempty" name:"Index"`

	// 打分
	Scores []*float64 `json:"Scores,omitnil,omitempty" name:"Scores"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type SubmitEvaluationScoreResponse struct {
	*tchttp.BaseResponse
	Response *SubmitEvaluationScoreResponseParams `json:"Response"`
}

func (r *SubmitEvaluationScoreResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *SubmitEvaluationScoreResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type Supplier struct {
	// 供应商名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 供应商服务地址
	URL *string `json:"URL,omitnil,omitempty" name:"URL"`

	// 调用对话补全的 Path 自1.9.9.4起本参数生效
	PathSuffix *string `json:"PathSuffix,omitnil,omitempty" name:"PathSuffix"`

	// 查询响应仅返回 Key，不返回 Value。 修改时 Key 非空且 Value 为空表示保留原 Value，Key 与 Value 都为空表示清空鉴权。
	AuthorizationHTTPHeader *AuthorizationHTTPHeader `json:"AuthorizationHTTPHeader,omitnil,omitempty" name:"AuthorizationHTTPHeader"`

	// 负责人列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	AdministratorList []*UserBriefInfo `json:"AdministratorList,omitnil,omitempty" name:"AdministratorList"`

	// 该供应商下的模型配置列表，至少一个元素
	// 注意：此字段可能返回 null，表示取不到有效值。
	ModelInfoList []*EvalModelInfo `json:"ModelInfoList,omitnil,omitempty" name:"ModelInfoList"`

	// 创建响应和查询响应返回；修改供应商时必填
	SupplierId *string `json:"SupplierId,omitnil,omitempty" name:"SupplierId"`

	// 创建者
	Creator *UserBriefInfo `json:"Creator,omitnil,omitempty" name:"Creator"`

	// 更新时间
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// 创建时间
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`
}

type SystemDisk struct {
	// 云硬盘大小
	// 注意：此字段可能返回 null，表示取不到有效值。
	DiskSize *uint64 `json:"DiskSize,omitnil,omitempty" name:"DiskSize"`

	// 云硬盘类型
	// 注意：此字段可能返回 null，表示取不到有效值。
	DiskType *string `json:"DiskType,omitnil,omitempty" name:"DiskType"`

	// 云硬盘ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	DiskId *string `json:"DiskId,omitnil,omitempty" name:"DiskId"`

	// 所属的独享集群ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	CdcId *string `json:"CdcId,omitnil,omitempty" name:"CdcId"`
}

type SystemDiskConfig struct {
	// <p>系统盘类型：1-云硬盘，0-临时存储</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SystemDiskType *uint64 `json:"SystemDiskType,omitnil,omitempty" name:"SystemDiskType"`

	// <p>云硬盘信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CBSDisk *CBSDisk `json:"CBSDisk,omitnil,omitempty" name:"CBSDisk"`
}

type TCPSocketAction struct {
	// 调用端口
	Port *int64 `json:"Port,omitnil,omitempty" name:"Port"`
}

type TJCallInfo struct {
	// 调用地址
	// 注意：此字段可能返回 null，表示取不到有效值。
	HttpAddr *string `json:"HttpAddr,omitnil,omitempty" name:"HttpAddr"`

	// token
	// 注意：此字段可能返回 null，表示取不到有效值。
	Token *string `json:"Token,omitnil,omitempty" name:"Token"`

	// 调用示例
	// 注意：此字段可能返回 null，表示取不到有效值。
	CallExample *string `json:"CallExample,omitnil,omitempty" name:"CallExample"`
}

type Tag struct {
	// <p>标签键</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TagKey *string `json:"TagKey,omitnil,omitempty" name:"TagKey"`

	// <p>标签值</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TagValue *string `json:"TagValue,omitnil,omitempty" name:"TagValue"`
}

type TagFilter struct {
	// <p>标签键</p>
	TagKey *string `json:"TagKey,omitnil,omitempty" name:"TagKey"`

	// <p>多个标签值</p>
	TagValues []*string `json:"TagValues,omitnil,omitempty" name:"TagValues"`
}

type TaskResourceInfo struct {
	// <p>单节点 CPU 资源，单位：1/1000 核</p>
	CpuNum *int64 `json:"CpuNum,omitnil,omitempty" name:"CpuNum"`

	// <p>单节点内存资源，单位：1 MB</p>
	Memory *int64 `json:"Memory,omitnil,omitempty" name:"Memory"`

	// <p>单节点 GPU 数量，单位：1/100 卡</p>
	GpuNum *int64 `json:"GpuNum,omitnil,omitempty" name:"GpuNum"`

	// <p>节点 GPU 类型</p>
	GpuType *string `json:"GpuType,omitnil,omitempty" name:"GpuType"`

	// <p>节点数量</p>
	InstanceCount *int64 `json:"InstanceCount,omitnil,omitempty" name:"InstanceCount"`

	// <p>是否开启 RDMA</p>
	EnableRDMA *bool `json:"EnableRDMA,omitnil,omitempty" name:"EnableRDMA"`
}

type ThirdPartyAPIInfo struct {
	// 第三方URL
	URL *string `json:"URL,omitnil,omitempty" name:"URL"`

	// 评测第三方服务鉴权HTTP Header信息
	AuthorizationHTTPHeader *AuthorizationHTTPHeader `json:"AuthorizationHTTPHeader,omitnil,omitempty" name:"AuthorizationHTTPHeader"`

	// 调用对话补全的 Path
	PathSuffix *string `json:"PathSuffix,omitnil,omitempty" name:"PathSuffix"`
}

type TrainParam struct {
	// 参数名
	// 注意：此字段可能返回 null，表示取不到有效值。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 默认参数值
	// 注意：此字段可能返回 null，表示取不到有效值。
	DefaultValue *string `json:"DefaultValue,omitnil,omitempty" name:"DefaultValue"`

	// 参数注释
	// 注意：此字段可能返回 null，表示取不到有效值。
	Comment *string `json:"Comment,omitnil,omitempty" name:"Comment"`

	// 参数类型
	// 注意：此字段可能返回 null，表示取不到有效值。
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 是否必选
	Required *bool `json:"Required,omitnil,omitempty" name:"Required"`

	// 参数值
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`

	// 参数范围
	Range []*string `json:"Range,omitnil,omitempty" name:"Range"`

	// 参数选项
	Enum []*string `json:"Enum,omitnil,omitempty" name:"Enum"`
}

type TrainToolConfig struct {
	// <p>是否开启 Hang 检测</p><p>默认值：false</p>
	EnableHangMonitor *bool `json:"EnableHangMonitor,omitnil,omitempty" name:"EnableHangMonitor"`

	// <p>Hang 检测的节点列表</p>
	HangMonitorNodes []*string `json:"HangMonitorNodes,omitnil,omitempty" name:"HangMonitorNodes"`

	// <p>Hang 超时时间</p><p>取值范围：[1, 14400]</p><p>单位：分</p>
	LogHangTimeoutInMinute *uint64 `json:"LogHangTimeoutInMinute,omitnil,omitempty" name:"LogHangTimeoutInMinute"`

	// <p>是否开启训练诊断</p><p>默认值：false</p><p>只能在创建任务时指定，运行中不可修改；任务重启沿用创建时的值。</p>
	EnableProfiling *bool `json:"EnableProfiling,omitnil,omitempty" name:"EnableProfiling"`
}

type TrainingModelVersionDTO struct {
	// 模型id
	TrainingModelId *string `json:"TrainingModelId,omitnil,omitempty" name:"TrainingModelId"`

	// 模型版本id
	TrainingModelVersionId *string `json:"TrainingModelVersionId,omitnil,omitempty" name:"TrainingModelVersionId"`

	// 模型版本
	TrainingModelVersion *string `json:"TrainingModelVersion,omitnil,omitempty" name:"TrainingModelVersion"`

	// 模型来源
	TrainingModelSource *string `json:"TrainingModelSource,omitnil,omitempty" name:"TrainingModelSource"`

	// 创建时间
	TrainingModelCreateTime *string `json:"TrainingModelCreateTime,omitnil,omitempty" name:"TrainingModelCreateTime"`

	// 创建人uin
	TrainingModelCreator *string `json:"TrainingModelCreator,omitnil,omitempty" name:"TrainingModelCreator"`

	// 算法框架
	AlgorithmFramework *string `json:"AlgorithmFramework,omitnil,omitempty" name:"AlgorithmFramework"`

	// 推理环境
	ReasoningEnvironment *string `json:"ReasoningEnvironment,omitnil,omitempty" name:"ReasoningEnvironment"`

	// 推理环境来源
	ReasoningEnvironmentSource *string `json:"ReasoningEnvironmentSource,omitnil,omitempty" name:"ReasoningEnvironmentSource"`

	// 模型指标
	TrainingModelIndex *string `json:"TrainingModelIndex,omitnil,omitempty" name:"TrainingModelIndex"`

	// 训练任务名称
	TrainingJobName *string `json:"TrainingJobName,omitnil,omitempty" name:"TrainingJobName"`

	// 模型cos路径
	TrainingModelCosPath *CosPathInfo `json:"TrainingModelCosPath,omitnil,omitempty" name:"TrainingModelCosPath"`

	// 模型名称
	TrainingModelName *string `json:"TrainingModelName,omitnil,omitempty" name:"TrainingModelName"`

	// 训练任务id
	TrainingJobId *string `json:"TrainingJobId,omitnil,omitempty" name:"TrainingJobId"`

	// 自定义推理环境
	ReasoningImageInfo *ImageInfo `json:"ReasoningImageInfo,omitnil,omitempty" name:"ReasoningImageInfo"`

	// 模型版本创建时间
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 模型处理状态
	// STATUS_SUCCESS：导入成功，STATUS_FAILED：导入失败 ，STATUS_RUNNING：导入中
	// 注意：此字段可能返回 null，表示取不到有效值。
	TrainingModelStatus *string `json:"TrainingModelStatus,omitnil,omitempty" name:"TrainingModelStatus"`

	// 模型处理进度
	// 注意：此字段可能返回 null，表示取不到有效值。
	TrainingModelProgress *uint64 `json:"TrainingModelProgress,omitnil,omitempty" name:"TrainingModelProgress"`

	// 模型错误信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	TrainingModelErrorMsg *string `json:"TrainingModelErrorMsg,omitnil,omitempty" name:"TrainingModelErrorMsg"`

	// 模型格式
	// 注意：此字段可能返回 null，表示取不到有效值。
	TrainingModelFormat *string `json:"TrainingModelFormat,omitnil,omitempty" name:"TrainingModelFormat"`

	// 模型版本类型
	// 注意：此字段可能返回 null，表示取不到有效值。
	VersionType *string `json:"VersionType,omitnil,omitempty" name:"VersionType"`

	// GPU类型
	// 注意：此字段可能返回 null，表示取不到有效值。
	GPUType *string `json:"GPUType,omitnil,omitempty" name:"GPUType"`

	// 模型自动清理开关
	// 注意：此字段可能返回 null，表示取不到有效值。
	AutoClean *string `json:"AutoClean,omitnil,omitempty" name:"AutoClean"`

	// 模型清理周期
	// 注意：此字段可能返回 null，表示取不到有效值。
	ModelCleanPeriod *uint64 `json:"ModelCleanPeriod,omitnil,omitempty" name:"ModelCleanPeriod"`

	// 模型数量保留上限
	// 注意：此字段可能返回 null，表示取不到有效值。
	MaxReservedModels *uint64 `json:"MaxReservedModels,omitnil,omitempty" name:"MaxReservedModels"`

	// 模型热更新目录
	// 注意：此字段可能返回 null，表示取不到有效值。
	ModelHotUpdatePath *CosPathInfo `json:"ModelHotUpdatePath,omitnil,omitempty" name:"ModelHotUpdatePath"`

	// 推理环境id
	// 注意：此字段可能返回 null，表示取不到有效值。
	ReasoningEnvironmentId *string `json:"ReasoningEnvironmentId,omitnil,omitempty" name:"ReasoningEnvironmentId"`

	// 训练任务版本
	// 注意：此字段可能返回 null，表示取不到有效值。
	TrainingJobVersion *string `json:"TrainingJobVersion,omitnil,omitempty" name:"TrainingJobVersion"`

	// 训练偏好
	// 注意：此字段可能返回 null，表示取不到有效值。
	TrainingPreference *string `json:"TrainingPreference,omitnil,omitempty" name:"TrainingPreference"`

	// 自动学习任务id
	// 注意：此字段可能返回 null，表示取不到有效值。
	AutoMLTaskId *string `json:"AutoMLTaskId,omitnil,omitempty" name:"AutoMLTaskId"`

	// 是否QAT模型
	// 注意：此字段可能返回 null，表示取不到有效值。
	IsQAT *bool `json:"IsQAT,omitnil,omitempty" name:"IsQAT"`
}

type TrainingTaskDetail struct {
	// <p>训练任务ID</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>训练任务名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>主账号uin</p>
	Uin *string `json:"Uin,omitnil,omitempty" name:"Uin"`

	// <p>子账号uin</p>
	SubUin *string `json:"SubUin,omitnil,omitempty" name:"SubUin"`

	// <p>创建者名称</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SubUinName *string `json:"SubUinName,omitnil,omitempty" name:"SubUinName"`

	// <p>地域</p>
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// <p>训练框架名称，eg：SPARK、PYSPARK、TENSORFLOW、PYTORCH</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	FrameworkName *string `json:"FrameworkName,omitnil,omitempty" name:"FrameworkName"`

	// <p>训练框架版本</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	FrameworkVersion *string `json:"FrameworkVersion,omitnil,omitempty" name:"FrameworkVersion"`

	// <p>框架运行环境</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	FrameworkEnvironment *string `json:"FrameworkEnvironment,omitnil,omitempty" name:"FrameworkEnvironment"`

	// <p>计费模式</p>
	ChargeType *string `json:"ChargeType,omitnil,omitempty" name:"ChargeType"`

	// <p>预付费专用资源组</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// <p>资源配置</p>
	ResourceConfigInfos []*ResourceConfigInfo `json:"ResourceConfigInfos,omitnil,omitempty" name:"ResourceConfigInfos"`

	// <p>标签</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>训练模式，eg：PS_WORKER、DDP、MPI、HOROVOD</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TrainingMode *string `json:"TrainingMode,omitnil,omitempty" name:"TrainingMode"`

	// <p>代码包</p>
	CodePackagePath *CosPathInfo `json:"CodePackagePath,omitnil,omitempty" name:"CodePackagePath"`

	// <p>启动命令信息</p>
	StartCmdInfo *StartCmdInfo `json:"StartCmdInfo,omitnil,omitempty" name:"StartCmdInfo"`

	// <p>数据来源，eg：DATASET、COS</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DataSource *string `json:"DataSource,omitnil,omitempty" name:"DataSource"`

	// <p>数据配置</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DataConfigs []*DataConfig `json:"DataConfigs,omitnil,omitempty" name:"DataConfigs"`

	// <p>调优参数</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TuningParameters *string `json:"TuningParameters,omitnil,omitempty" name:"TuningParameters"`

	// <p>训练输出</p>
	Output *CosPathInfo `json:"Output,omitnil,omitempty" name:"Output"`

	// <p>是否上报日志</p>
	LogEnable *bool `json:"LogEnable,omitnil,omitempty" name:"LogEnable"`

	// <p>日志配置</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	LogConfig *LogConfig `json:"LogConfig,omitnil,omitempty" name:"LogConfig"`

	// <p>VPC ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// <p>子网ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`

	// <p>自定义镜像信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ImageInfo *ImageInfo `json:"ImageInfo,omitnil,omitempty" name:"ImageInfo"`

	// <p>运行时长</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RuntimeInSeconds *uint64 `json:"RuntimeInSeconds,omitnil,omitempty" name:"RuntimeInSeconds"`

	// <p>创建时间</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>训练开始时间</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>计费状态，eg：BILLING计费中，ARREARS_STOP欠费停止，NOT_BILLING不在计费中</p>
	ChargeStatus *string `json:"ChargeStatus,omitnil,omitempty" name:"ChargeStatus"`

	// <p>最近一次实例ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	LatestInstanceId *string `json:"LatestInstanceId,omitnil,omitempty" name:"LatestInstanceId"`

	// <p>TensorBoard ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TensorBoardId *string `json:"TensorBoardId,omitnil,omitempty" name:"TensorBoardId"`

	// <p>备注</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Remark *string `json:"Remark,omitnil,omitempty" name:"Remark"`

	// <p>失败原因</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	FailureReason *string `json:"FailureReason,omitnil,omitempty" name:"FailureReason"`

	// <p>更新时间</p>
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// <p>训练结束时间</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>计费金额信息，eg：2.00元/小时 (按量计费)</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BillingInfo *string `json:"BillingInfo,omitnil,omitempty" name:"BillingInfo"`

	// <p>预付费专用资源组名称</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ResourceGroupName *string `json:"ResourceGroupName,omitnil,omitempty" name:"ResourceGroupName"`

	// <p>任务信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Message *string `json:"Message,omitnil,omitempty" name:"Message"`

	// <p>任务状态</p><p>枚举值：</p><ul><li>SUBMITTING： 提交中</li><li>PENDING： 排队中</li><li>STARTING： 启动中</li><li>RUNNING： 运行中</li><li>STOPPING： 停止中</li><li>STOPPED： 已停止</li><li>SUCCEED： 已完成</li><li>FAILED： 异常</li><li>SUBMIT_FAILED： 提交失败</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>回调地址</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CallbackUrl *string `json:"CallbackUrl,omitnil,omitempty" name:"CallbackUrl"`

	// <p>任务关联的代码仓库配置</p>
	CodeRepos []*CodeRepoConfig `json:"CodeRepos,omitnil,omitempty" name:"CodeRepos"`

	// <p>暴露网络配置</p>
	ExposeNetworkConfig *ExposeNetworkConfig `json:"ExposeNetworkConfig,omitnil,omitempty" name:"ExposeNetworkConfig"`

	// <p>操作者信息</p>
	OperatorInfo *OperatorInfo `json:"OperatorInfo,omitnil,omitempty" name:"OperatorInfo"`
}

type TrainingTaskSetItem struct {
	// <p>训练任务ID</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>训练任务名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>框架名称</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	FrameworkName *string `json:"FrameworkName,omitnil,omitempty" name:"FrameworkName"`

	// <p>训练框架版本</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	FrameworkVersion *string `json:"FrameworkVersion,omitnil,omitempty" name:"FrameworkVersion"`

	// <p>框架运行环境</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	FrameworkEnvironment *string `json:"FrameworkEnvironment,omitnil,omitempty" name:"FrameworkEnvironment"`

	// <p>计费模式</p>
	ChargeType *string `json:"ChargeType,omitnil,omitempty" name:"ChargeType"`

	// <p>计费状态，eg：BILLING计费中，ARREARS_STOP欠费停止，NOT_BILLING不在计费中</p>
	ChargeStatus *string `json:"ChargeStatus,omitnil,omitempty" name:"ChargeStatus"`

	// <p>预付费专用资源组</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`

	// <p>资源配置</p>
	ResourceConfigInfos []*ResourceConfigInfo `json:"ResourceConfigInfos,omitnil,omitempty" name:"ResourceConfigInfos"`

	// <p>训练模式eg：PS_WORKER、DDP、MPI、HOROVOD</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TrainingMode *string `json:"TrainingMode,omitnil,omitempty" name:"TrainingMode"`

	// <p>任务状态</p><p>枚举值：</p><ul><li>SUBMITTING： 提交中</li><li>PENDING： 排队中</li><li>STARTING： 启动中</li><li>RUNNING： 运行中</li><li>STOPPING： 停止中</li><li>STOPPED： 已停止</li><li>FAILED： 异常</li><li>SUCCEED： 已完成</li><li>SUBMIT_FAILED： 提交失败</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>运行时长</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RuntimeInSeconds *uint64 `json:"RuntimeInSeconds,omitnil,omitempty" name:"RuntimeInSeconds"`

	// <p>创建时间</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>训练开始时间</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>训练结束时间</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>训练输出</p>
	Output *CosPathInfo `json:"Output,omitnil,omitempty" name:"Output"`

	// <p>失败原因</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	FailureReason *string `json:"FailureReason,omitnil,omitempty" name:"FailureReason"`

	// <p>更新时间</p>
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// <p>计费金额信息，eg：2.00元/小时 (按量计费)</p>
	BillingInfo *string `json:"BillingInfo,omitnil,omitempty" name:"BillingInfo"`

	// <p>预付费专用资源组名称</p>
	ResourceGroupName *string `json:"ResourceGroupName,omitnil,omitempty" name:"ResourceGroupName"`

	// <p>自定义镜像信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ImageInfo *ImageInfo `json:"ImageInfo,omitnil,omitempty" name:"ImageInfo"`

	// <p>任务信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Message *string `json:"Message,omitnil,omitempty" name:"Message"`

	// <p>标签配置</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>回调地址</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CallbackUrl *string `json:"CallbackUrl,omitnil,omitempty" name:"CallbackUrl"`

	// <p>任务subUin信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SubUin *string `json:"SubUin,omitnil,omitempty" name:"SubUin"`

	// <p>任务创建者名称</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SubUinName *string `json:"SubUinName,omitnil,omitempty" name:"SubUinName"`

	// <p>任务AppId</p>
	AppId *string `json:"AppId,omitnil,omitempty" name:"AppId"`

	// <p>环境变量</p>
	Envs []*EnvVar `json:"Envs,omitnil,omitempty" name:"Envs"`

	// <p>操作者信息</p>
	LatestOperatorInfo *OperatorInfo `json:"LatestOperatorInfo,omitnil,omitempty" name:"LatestOperatorInfo"`

	// <p>训练任务最新实例ID</p>
	LatestInstanceId *string `json:"LatestInstanceId,omitnil,omitempty" name:"LatestInstanceId"`
}

// Predefined struct for user
type UpdateDataSourceRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>数据源ID</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>数据源名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>数据源权限，取值有RW RO</p>
	Permission *string `json:"Permission,omitnil,omitempty" name:"Permission"`

	// <p>数据源挂载配置</p>
	MountConfigure *MountConfigureInfo `json:"MountConfigure,omitnil,omitempty" name:"MountConfigure"`

	// <p>挂载数据源时默认填充的容器内路径</p>
	ContainerPath *string `json:"ContainerPath,omitnil,omitempty" name:"ContainerPath"`
}

type UpdateDataSourceRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>数据源ID</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>数据源名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>数据源权限，取值有RW RO</p>
	Permission *string `json:"Permission,omitnil,omitempty" name:"Permission"`

	// <p>数据源挂载配置</p>
	MountConfigure *MountConfigureInfo `json:"MountConfigure,omitnil,omitempty" name:"MountConfigure"`

	// <p>挂载数据源时默认填充的容器内路径</p>
	ContainerPath *string `json:"ContainerPath,omitnil,omitempty" name:"ContainerPath"`
}

func (r *UpdateDataSourceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateDataSourceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "Id")
	delete(f, "Name")
	delete(f, "Permission")
	delete(f, "MountConfigure")
	delete(f, "ContainerPath")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateDataSourceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateDataSourceResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateDataSourceResponse struct {
	*tchttp.BaseResponse
	Response *UpdateDataSourceResponseParams `json:"Response"`
}

func (r *UpdateDataSourceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateDataSourceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateMountLimitRequestParams struct {
	// 数据源类型英文名
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 存储实例ID
	StorageId *string `json:"StorageId,omitnil,omitempty" name:"StorageId"`

	// 限制开关是否开启，只有开启时才有限制，默认关闭
	LimitMount *bool `json:"LimitMount,omitnil,omitempty" name:"LimitMount"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

type UpdateMountLimitRequest struct {
	*tchttp.BaseRequest
	
	// 数据源类型英文名
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 存储实例ID
	StorageId *string `json:"StorageId,omitnil,omitempty" name:"StorageId"`

	// 限制开关是否开启，只有开启时才有限制，默认关闭
	LimitMount *bool `json:"LimitMount,omitnil,omitempty" name:"LimitMount"`

	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`
}

func (r *UpdateMountLimitRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateMountLimitRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Type")
	delete(f, "StorageId")
	delete(f, "LimitMount")
	delete(f, "TiProjectId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateMountLimitRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateMountLimitResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateMountLimitResponse struct {
	*tchttp.BaseResponse
	Response *UpdateMountLimitResponseParams `json:"Response"`
}

func (r *UpdateMountLimitResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateMountLimitResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateSubAccountLinuxUserInfoRequestParams struct {
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 子账号信息列表
	SubAccountList []*SubAccountInfo `json:"SubAccountList,omitnil,omitempty" name:"SubAccountList"`
}

type UpdateSubAccountLinuxUserInfoRequest struct {
	*tchttp.BaseRequest
	
	// <p>TI工作空间ID</p><p>使用非默认空间必须填写工作空间ID，使用默认空间无需填写工作空间ID。</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// 子账号信息列表
	SubAccountList []*SubAccountInfo `json:"SubAccountList,omitnil,omitempty" name:"SubAccountList"`
}

func (r *UpdateSubAccountLinuxUserInfoRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateSubAccountLinuxUserInfoRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TiProjectId")
	delete(f, "SubAccountList")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateSubAccountLinuxUserInfoRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateSubAccountLinuxUserInfoResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateSubAccountLinuxUserInfoResponse struct {
	*tchttp.BaseResponse
	Response *UpdateSubAccountLinuxUserInfoResponseParams `json:"Response"`
}

func (r *UpdateSubAccountLinuxUserInfoResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateSubAccountLinuxUserInfoResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type Usage struct {
	// 生成的token数目
	CompletionTokens *int64 `json:"CompletionTokens,omitnil,omitempty" name:"CompletionTokens"`

	// 输入的token数目
	PromptTokens *int64 `json:"PromptTokens,omitnil,omitempty" name:"PromptTokens"`

	// 总共token数目
	TotalTokens *int64 `json:"TotalTokens,omitnil,omitempty" name:"TotalTokens"`
}

type UserBriefInfo struct {
	// <p>子用户uin</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SubUin *string `json:"SubUin,omitnil,omitempty" name:"SubUin"`

	// <p>子用户名</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SubUinName *string `json:"SubUinName,omitnil,omitempty" name:"SubUinName"`
}

type UserLogConfig struct {
	// 拉取模式
	PullMode *string `json:"PullMode,omitnil,omitempty" name:"PullMode"`

	// 跨账号拉取配置 【后端校验】 PullMode == `CROSS_ACCOUNT` 时必填
	CrossAccountConfig *CrossAccountConfig `json:"CrossAccountConfig,omitnil,omitempty" name:"CrossAccountConfig"`

	// 跨账号拉取的 CLS 地域
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`
}

type UserRoleInfo struct {
	// <p>子账号</p>
	SubUin *string `json:"SubUin,omitnil,omitempty" name:"SubUin"`

	// <p>名称</p>
	NickName *string `json:"NickName,omitnil,omitempty" name:"NickName"`

	// <p>创建时间</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>角色列表</p>
	Roles []*RoleInfo `json:"Roles,omitnil,omitempty" name:"Roles"`
}

type VPCInfo struct {
	// vpc id
	// 注意：此字段可能返回 null，表示取不到有效值。
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// subnet id
	// 注意：此字段可能返回 null，表示取不到有效值。
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`

	// 内网IP地址
	// 注意：此字段可能返回 null，表示取不到有效值。
	PrivateIpAddresses []*string `json:"PrivateIpAddresses,omitnil,omitempty" name:"PrivateIpAddresses"`

	// 是否作为VPC网关
	// 注意：此字段可能返回 null，表示取不到有效值。
	AsVpcGateway *bool `json:"AsVpcGateway,omitnil,omitempty" name:"AsVpcGateway"`

	// ip v6地址数
	// 注意：此字段可能返回 null，表示取不到有效值。
	Ipv6AddressCount *uint64 `json:"Ipv6AddressCount,omitnil,omitempty" name:"Ipv6AddressCount"`
}

type VirtualPrivateCloud struct {
	// <p>vpcid</p>
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// <p>子网id</p>
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`

	// <p>是否是VpcGateway</p>
	AsVpcGateway *bool `json:"AsVpcGateway,omitnil,omitempty" name:"AsVpcGateway"`

	// <p>ip</p>
	PrivateIpAddresses []*string `json:"PrivateIpAddresses,omitnil,omitempty" name:"PrivateIpAddresses"`

	// <p>0</p>
	Ipv6AddressCount *int64 `json:"Ipv6AddressCount,omitnil,omitempty" name:"Ipv6AddressCount"`
}

type VolumeMount struct {
	// <p>cfs的配置信息</p>
	CFSConfig *CFSConfig `json:"CFSConfig,omitnil,omitempty" name:"CFSConfig"`

	// <p>挂载源类型，CFS、COS、PUBLIC_DATA_SOURCE，默认为CFS</p>
	VolumeSourceType *string `json:"VolumeSourceType,omitnil,omitempty" name:"VolumeSourceType"`

	// <p>自定义容器内挂载路径</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	MountPath *string `json:"MountPath,omitnil,omitempty" name:"MountPath"`

	// <p>挂载数据源时的配置信息</p>
	PublicDataSource *PublicDataSourceFS `json:"PublicDataSource,omitnil,omitempty" name:"PublicDataSource"`
}

type VpcSSHInfo struct {
	// vpc id
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// 子网Id
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`

	// 用户自定义映射域名
	MappingDomain *string `json:"MappingDomain,omitnil,omitempty" name:"MappingDomain"`

	// 终端节点VIP
	PrivateLinkVip *string `json:"PrivateLinkVip,omitnil,omitempty" name:"PrivateLinkVip"`

	// SSH端口
	Port *int64 `json:"Port,omitnil,omitempty" name:"Port"`

	// ssh访问命令
	LoginCommand *string `json:"LoginCommand,omitnil,omitempty" name:"LoginCommand"`
}

type WarmupConfig struct {
	// 预热时长（秒）
	WarmupDurationInSeconds *int64 `json:"WarmupDurationInSeconds,omitnil,omitempty" name:"WarmupDurationInSeconds"`

	// 预热并发数
	WarmupConcurrency *int64 `json:"WarmupConcurrency,omitnil,omitempty" name:"WarmupConcurrency"`

	// 预热数据集
	WarmupDataset *WarmupDataset `json:"WarmupDataset,omitnil,omitempty" name:"WarmupDataset"`
}

type WarmupDataset struct {
	// 预热数据来源，`INPUT` 使用 Dataset 字段，`EVALUATION_SET` 使用 EvaluationSet 字段，`RANDOM` 使用随机数据
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`

	// 预热数据集输入，Source 为 `INPUT` 时填写
	Dataset *SimpleCFSConfig `json:"Dataset,omitnil,omitempty" name:"Dataset"`

	// 预热使用的评测项，Source 为 `EVALUATION_SET` 时填写
	EvaluationSet *EvaluationSet `json:"EvaluationSet,omitnil,omitempty" name:"EvaluationSet"`
}

type Warning struct {
	// <p>warning原因</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Reason *string `json:"Reason,omitnil,omitempty" name:"Reason"`

	// <p>warning详细信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Message *string `json:"Message,omitnil,omitempty" name:"Message"`
}

type WeightEntry struct {
	// 服务id
	ServiceId *string `json:"ServiceId,omitnil,omitempty" name:"ServiceId"`

	// 流量权重值，ServiceGroup 下，不同服务版本根据权重比例分配流量
	Weight *uint64 `json:"Weight,omitnil,omitempty" name:"Weight"`
}

type WeightOfMetric struct {
	// 指标名
	MetricName *string `json:"MetricName,omitnil,omitempty" name:"MetricName"`

	// 指标的权重
	Weight *float64 `json:"Weight,omitnil,omitempty" name:"Weight"`
}

type WeightsOfDataset struct {
	// 评测集索引，从1开始
	DatasetIndex *uint64 `json:"DatasetIndex,omitnil,omitempty" name:"DatasetIndex"`

	// 该评测集分数占整体分数的权重
	Weight *float64 `json:"Weight,omitnil,omitempty" name:"Weight"`

	// 指标的名称和权重
	MetricsWeights []*WeightOfMetric `json:"MetricsWeights,omitnil,omitempty" name:"MetricsWeights"`
}

type WhichModel struct {
	// 指定选的这个模型是哪个任务评测的
	// 注意：此字段可能返回 null，表示取不到有效值。
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 指定选的这个模型是这个任务评测的第几个模型
	// 注意：此字段可能返回 null，表示取不到有效值。
	ModelIndex *uint64 `json:"ModelIndex,omitnil,omitempty" name:"ModelIndex"`
}

type WorkerConfig struct {
	// <p>开启</p>
	Enable *bool `json:"Enable,omitnil,omitempty" name:"Enable"`
}

type WorkloadStatus struct {
	// 当前实例数
	Replicas *int64 `json:"Replicas,omitnil,omitempty" name:"Replicas"`

	// 更新的实例数
	UpdatedReplicas *int64 `json:"UpdatedReplicas,omitnil,omitempty" name:"UpdatedReplicas"`

	// 就绪的实例数
	ReadyReplicas *int64 `json:"ReadyReplicas,omitnil,omitempty" name:"ReadyReplicas"`

	// 可用的实例数
	AvailableReplicas *int64 `json:"AvailableReplicas,omitnil,omitempty" name:"AvailableReplicas"`

	// 不可用的实例数
	UnavailableReplicas *int64 `json:"UnavailableReplicas,omitnil,omitempty" name:"UnavailableReplicas"`

	// Normal	正常运行中
	// Abnormal	服务异常，例如容器启动失败等
	// Waiting	服务等待中，例如容器下载镜像过程等
	// Stopped   已停止 
	// Pending 启动中
	// Stopping 停止中
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// 工作负载的状况信息
	//
	// Deprecated: StatefulSetCondition is deprecated.
	StatefulSetCondition []*StatefulSetCondition `json:"StatefulSetCondition,omitnil,omitempty" name:"StatefulSetCondition"`

	// 工作负载历史的状况信息
	Conditions []*StatefulSetCondition `json:"Conditions,omitnil,omitempty" name:"Conditions"`

	// 状态异常时，展示原因
	// 注意：此字段可能返回 null，表示取不到有效值。
	Reason *string `json:"Reason,omitnil,omitempty" name:"Reason"`
}

type Workspace struct {
	// <p>项目ID</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>创建时间</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>绑定的资源组信息</p>
	//
	// Deprecated: ResourceGroups is deprecated.
	ResourceGroups []*ResourceGroupInWorkspace `json:"ResourceGroups,omitnil,omitempty" name:"ResourceGroups"`

	// <p>当前用户对此空间拥有的权限</p>
	ActionType []*string `json:"ActionType,omitnil,omitempty" name:"ActionType"`

	// <p>工作空间状态</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`
}

type WorkspaceBriefInfo struct {
	// <p>工作空间ID</p>
	TiProjectId *string `json:"TiProjectId,omitnil,omitempty" name:"TiProjectId"`

	// <p>工作空间名</p>
	TiProjectName *string `json:"TiProjectName,omitnil,omitempty" name:"TiProjectName"`
}

type WorkspaceTaskInfo struct {
	// <p>任务ID</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>任务名称</p>
	TaskName *string `json:"TaskName,omitnil,omitempty" name:"TaskName"`

	// <p>地域</p>
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// <p>任务类型</p>
	ResourceTaskType *string `json:"ResourceTaskType,omitnil,omitempty" name:"ResourceTaskType"`

	// <p>任务所属资源组</p>
	ResourceGroupId *string `json:"ResourceGroupId,omitnil,omitempty" name:"ResourceGroupId"`
}

type ZoneInfo struct {
	// <p>可用区名</p>
	Zone *string `json:"Zone,omitnil,omitempty" name:"Zone"`

	// <p>可用区ID</p>
	ZoneId *int64 `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`
}