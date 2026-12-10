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

package v20210622

import (
    tcerr "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/errors"
    tchttp "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/http"
    "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/json"
)

type APMKV struct {
	// Key 值定义
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// Value 值定义
	Value *float64 `json:"Value,omitnil,omitempty" name:"Value"`
}

type APMKVItem struct {
	// Key 值定义
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// Value 值定义
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

type AgentOperationConfigView struct {
	// 当前接口配置是否开启了接口白名单配置
	// 注意：此字段可能返回 null，表示取不到有效值。
	RetentionValid *bool `json:"RetentionValid,omitnil,omitempty" name:"RetentionValid"`

	// RetentionValid为false时生效，接口配置中的黑名单配置，配置中的接口不采集
	// 注意：此字段可能返回 null，表示取不到有效值。
	IgnoreOperation *string `json:"IgnoreOperation,omitnil,omitempty" name:"IgnoreOperation"`

	// RetentionValid为true时生效，接口配置中的白名单配置，仅采集配置中的接口
	// 注意：此字段可能返回 null，表示取不到有效值。
	RetentionOperation *string `json:"RetentionOperation,omitnil,omitempty" name:"RetentionOperation"`
}

type ApmAgentInfo struct {
	// Agent 下载地址
	AgentDownloadURL *string `json:"AgentDownloadURL,omitnil,omitempty" name:"AgentDownloadURL"`

	// Collector 上报地址
	CollectorURL *string `json:"CollectorURL,omitnil,omitempty" name:"CollectorURL"`

	// Token 信息
	Token *string `json:"Token,omitnil,omitempty" name:"Token"`

	// 外网上报地址
	PublicCollectorURL *string `json:"PublicCollectorURL,omitnil,omitempty" name:"PublicCollectorURL"`

	// 自研 VPC 上报地址
	InnerCollectorURL *string `json:"InnerCollectorURL,omitnil,omitempty" name:"InnerCollectorURL"`

	// 内网上报地址( Private Link 上报地址)
	PrivateLinkCollectorURL *string `json:"PrivateLinkCollectorURL,omitnil,omitempty" name:"PrivateLinkCollectorURL"`
}

type ApmAppConfig struct {
	// <p>实例ID</p>
	InstanceKey *string `json:"InstanceKey,omitnil,omitempty" name:"InstanceKey"`

	// <p>服务名</p>
	ServiceName *string `json:"ServiceName,omitnil,omitempty" name:"ServiceName"`

	// <p>URL收敛开关</p>
	UrlConvergenceSwitch *int64 `json:"UrlConvergenceSwitch,omitnil,omitempty" name:"UrlConvergenceSwitch"`

	// <p>URL收敛阈值</p>
	UrlConvergenceThreshold *int64 `json:"UrlConvergenceThreshold,omitnil,omitempty" name:"UrlConvergenceThreshold"`

	// <p>URL收敛正则</p>
	UrlConvergence *string `json:"UrlConvergence,omitnil,omitempty" name:"UrlConvergence"`

	// <p>异常过滤正则</p>
	ExceptionFilter *string `json:"ExceptionFilter,omitnil,omitempty" name:"ExceptionFilter"`

	// <p>错误码过滤</p>
	ErrorCodeFilter *string `json:"ErrorCodeFilter,omitnil,omitempty" name:"ErrorCodeFilter"`

	// <p>服务组件类型</p>
	Components *string `json:"Components,omitnil,omitempty" name:"Components"`

	// <p>URL排除正则</p>
	UrlExclude *string `json:"UrlExclude,omitnil,omitempty" name:"UrlExclude"`

	// <p>日志来源</p>
	LogSource *string `json:"LogSource,omitnil,omitempty" name:"LogSource"`

	// <p>日志所在地域</p>
	LogRegion *string `json:"LogRegion,omitnil,omitempty" name:"LogRegion"`

	// <p>是否开启日志 0 关 1 开</p>
	IsRelatedLog *int64 `json:"IsRelatedLog,omitnil,omitempty" name:"IsRelatedLog"`

	// <p>日志主题ID</p>
	LogTopicID *string `json:"LogTopicID,omitnil,omitempty" name:"LogTopicID"`

	// <p>需过滤的接口名</p>
	IgnoreOperationName *string `json:"IgnoreOperationName,omitnil,omitempty" name:"IgnoreOperationName"`

	// <p>CLS日志集 | ES集群ID</p>
	LogSet *string `json:"LogSet,omitnil,omitempty" name:"LogSet"`

	// <p>探针每秒上报trace数</p>
	TraceRateLimit *int64 `json:"TraceRateLimit,omitnil,omitempty" name:"TraceRateLimit"`

	// <p>是否开启线程剖析</p>
	EnableSnapshot *bool `json:"EnableSnapshot,omitnil,omitempty" name:"EnableSnapshot"`

	// <p>线程剖析超时阈值</p>
	SnapshotTimeout *int64 `json:"SnapshotTimeout,omitnil,omitempty" name:"SnapshotTimeout"`

	// <p>是否开启agent</p>
	AgentEnable *bool `json:"AgentEnable,omitnil,omitempty" name:"AgentEnable"`

	// <p>组件列表</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	InstrumentList []*Instrument `json:"InstrumentList,omitnil,omitempty" name:"InstrumentList"`

	// <p>是否开启链路压缩</p>
	TraceSquash *bool `json:"TraceSquash,omitnil,omitempty" name:"TraceSquash"`

	// <p>是否开启应用诊断开关</p>
	EventEnable *bool `json:"EventEnable,omitnil,omitempty" name:"EventEnable"`

	// <p>探针接口相关配置</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AgentOperationConfigView *AgentOperationConfigView `json:"AgentOperationConfigView,omitnil,omitempty" name:"AgentOperationConfigView"`

	// <p>是否开启应用日志配置</p>
	EnableLogConfig *bool `json:"EnableLogConfig,omitnil,omitempty" name:"EnableLogConfig"`

	// <p>应用ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ServiceID *string `json:"ServiceID,omitnil,omitempty" name:"ServiceID"`

	// <p>应用是否开启dashboard配置： false 关（与业务系统保持一致）/true 开（应用级配置）</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	EnableDashboardConfig *bool `json:"EnableDashboardConfig,omitnil,omitempty" name:"EnableDashboardConfig"`

	// <p>是否关联dashboard： 0 关 1 开</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IsRelatedDashboard *int64 `json:"IsRelatedDashboard,omitnil,omitempty" name:"IsRelatedDashboard"`

	// <p>dashboard ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DashboardTopicID *string `json:"DashboardTopicID,omitnil,omitempty" name:"DashboardTopicID"`

	// <p>是否开启应用级别配置</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	EnableSecurityConfig *bool `json:"EnableSecurityConfig,omitnil,omitempty" name:"EnableSecurityConfig"`

	// <p>是否开启组件漏洞检测</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IsInstrumentationVulnerabilityScan *int64 `json:"IsInstrumentationVulnerabilityScan,omitnil,omitempty" name:"IsInstrumentationVulnerabilityScan"`

	// <p>是否开启SQL注入分析</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IsSqlInjectionAnalysis *int64 `json:"IsSqlInjectionAnalysis,omitnil,omitempty" name:"IsSqlInjectionAnalysis"`

	// <p>是否开启远程命令执行分析</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IsRemoteCommandExecutionAnalysis *int64 `json:"IsRemoteCommandExecutionAnalysis,omitnil,omitempty" name:"IsRemoteCommandExecutionAnalysis"`

	// <p>是否开启内存马检测分析</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IsMemoryHijackingAnalysis *int64 `json:"IsMemoryHijackingAnalysis,omitnil,omitempty" name:"IsMemoryHijackingAnalysis"`

	// <p>CLS索引类型(0=全文索引，1=键值索引)</p>
	LogIndexType *int64 `json:"LogIndexType,omitnil,omitempty" name:"LogIndexType"`

	// <p>traceId的索引key: 当CLS索引类型为键值索引时生效</p>
	LogTraceIdKey *string `json:"LogTraceIdKey,omitnil,omitempty" name:"LogTraceIdKey"`

	// <p>是否开启删除任意文件检测（0-关闭，1-开启）</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IsDeleteAnyFileAnalysis *int64 `json:"IsDeleteAnyFileAnalysis,omitnil,omitempty" name:"IsDeleteAnyFileAnalysis"`

	// <p>是否开启读取任意文件检测（0-关闭，1-开启）</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IsReadAnyFileAnalysis *int64 `json:"IsReadAnyFileAnalysis,omitnil,omitempty" name:"IsReadAnyFileAnalysis"`

	// <p>是否开启上传任意文件检测（0-关闭，1-开启）</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IsUploadAnyFileAnalysis *int64 `json:"IsUploadAnyFileAnalysis,omitnil,omitempty" name:"IsUploadAnyFileAnalysis"`

	// <p>是否开启包含任意文件检测（0-关闭，1-开启）</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IsIncludeAnyFileAnalysis *int64 `json:"IsIncludeAnyFileAnalysis,omitnil,omitempty" name:"IsIncludeAnyFileAnalysis"`

	// <p>是否开启目录遍历检测（0-关闭，1-开启）</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IsDirectoryTraversalAnalysis *int64 `json:"IsDirectoryTraversalAnalysis,omitnil,omitempty" name:"IsDirectoryTraversalAnalysis"`

	// <p>是否开启模板引擎注入检测（0-关闭，1-开启）</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IsTemplateEngineInjectionAnalysis *int64 `json:"IsTemplateEngineInjectionAnalysis,omitnil,omitempty" name:"IsTemplateEngineInjectionAnalysis"`

	// <p>是否开启脚本引擎注入检测（0-关闭，1-开启）</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IsScriptEngineInjectionAnalysis *int64 `json:"IsScriptEngineInjectionAnalysis,omitnil,omitempty" name:"IsScriptEngineInjectionAnalysis"`

	// <p>是否开启表达式注入检测（0-关闭，1-开启）</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IsExpressionInjectionAnalysis *int64 `json:"IsExpressionInjectionAnalysis,omitnil,omitempty" name:"IsExpressionInjectionAnalysis"`

	// <p>是否开启JNDI注入检测（0-关闭，1-开启）</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IsJNDIInjectionAnalysis *int64 `json:"IsJNDIInjectionAnalysis,omitnil,omitempty" name:"IsJNDIInjectionAnalysis"`

	// <p>是否开启JNI注入检测（0-关闭，1-开启）</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IsJNIInjectionAnalysis *int64 `json:"IsJNIInjectionAnalysis,omitnil,omitempty" name:"IsJNIInjectionAnalysis"`

	// <p>是否开启Webshell后门检测（0-关闭，1-开启）</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IsWebshellBackdoorAnalysis *int64 `json:"IsWebshellBackdoorAnalysis,omitnil,omitempty" name:"IsWebshellBackdoorAnalysis"`

	// <p>是否开启反序列化检测（0-关闭，1-开启）</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IsDeserializationAnalysis *int64 `json:"IsDeserializationAnalysis,omitnil,omitempty" name:"IsDeserializationAnalysis"`

	// <p>接口名称自动收敛开关（0-关闭，1-开启）</p>
	UrlAutoConvergenceEnable *bool `json:"UrlAutoConvergenceEnable,omitnil,omitempty" name:"UrlAutoConvergenceEnable"`

	// <p>URL长分段收敛阈值</p>
	UrlLongSegmentThreshold *int64 `json:"UrlLongSegmentThreshold,omitnil,omitempty" name:"UrlLongSegmentThreshold"`

	// <p>URL数字分段收敛阈值</p>
	UrlNumberSegmentThreshold *int64 `json:"UrlNumberSegmentThreshold,omitnil,omitempty" name:"UrlNumberSegmentThreshold"`

	// <p>探针熔断内存阈值</p>
	DisableMemoryUsed *int64 `json:"DisableMemoryUsed,omitnil,omitempty" name:"DisableMemoryUsed"`

	// <p>探针熔断CPU阈值</p>
	DisableCpuUsed *int64 `json:"DisableCpuUsed,omitnil,omitempty" name:"DisableCpuUsed"`

	// <p>是否开启SQL参数获取</p>
	DbStatementParametersEnabled *bool `json:"DbStatementParametersEnabled,omitnil,omitempty" name:"DbStatementParametersEnabled"`

	// <p>慢SQL阈值</p>
	SlowSQLThresholds []*ApmTag `json:"SlowSQLThresholds,omitnil,omitempty" name:"SlowSQLThresholds"`

	// <p>是否开启脱敏规则</p>
	EnableDesensitizationRule *int64 `json:"EnableDesensitizationRule,omitnil,omitempty" name:"EnableDesensitizationRule"`

	// <p>脱敏规则</p>
	DesensitizationRule *string `json:"DesensitizationRule,omitnil,omitempty" name:"DesensitizationRule"`

	// <p>spanId的索引key: 当CLS索引类型为键值索引时生效</p>
	LogSpanIdKey *string `json:"LogSpanIdKey,omitnil,omitempty" name:"LogSpanIdKey"`

	// <p>自动性能剖析配置</p>
	AutoProfilingConfig *AutoProfilingConfig `json:"AutoProfilingConfig,omitnil,omitempty" name:"AutoProfilingConfig"`

	// <p>阈值配置开关。true 表示使用应用级阈值；false 表示使用业务系统级阈值</p>
	EnableThresholdConfig *bool `json:"EnableThresholdConfig,omitnil,omitempty" name:"EnableThresholdConfig"`

	// <p>错误率阈值（%），用于判断应用健康状态为&quot;红色&quot;</p>
	ErrRateThreshold *int64 `json:"ErrRateThreshold,omitnil,omitempty" name:"ErrRateThreshold"`

	// <p>响应时间预警阈值（ms），用于判断应用健康状态为&quot;黄色&quot;</p>
	ResponseDurationWarningThreshold *int64 `json:"ResponseDurationWarningThreshold,omitnil,omitempty" name:"ResponseDurationWarningThreshold"`

	// <p>是否默认使用探针自带熔断阈值</p>
	UseDefaultFuseConfig *bool `json:"UseDefaultFuseConfig,omitnil,omitempty" name:"UseDefaultFuseConfig"`

	// <p>是否开启自动分析</p>
	AnalysisAutoEnable *bool `json:"AnalysisAutoEnable,omitnil,omitempty" name:"AnalysisAutoEnable"`

	// <p>头采样开关</p>
	EnableHeadSampler *bool `json:"EnableHeadSampler,omitnil,omitempty" name:"EnableHeadSampler"`

	// <p>头采样类型</p><p>枚举值：</p><ul><li>parentbased_traceidratio： 跟随父类型</li></ul>
	HeadSamplerType *string `json:"HeadSamplerType,omitnil,omitempty" name:"HeadSamplerType"`

	// <p>采样阈值，100等于关闭采样，0表示全采样</p>
	HeadSamplerArg *int64 `json:"HeadSamplerArg,omitnil,omitempty" name:"HeadSamplerArg"`

	// <p>是否为跨账号</p><p>枚举值：</p><ul><li>0： 否</li><li>1： 是</li></ul>
	CrossAccountStatus *int64 `json:"CrossAccountStatus,omitnil,omitempty" name:"CrossAccountStatus"`

	// <p>跨账号关联ID</p>
	CrossAccountPeerId *string `json:"CrossAccountPeerId,omitnil,omitempty" name:"CrossAccountPeerId"`

	// <p>自定义 Span 状态配置</p>
	SpanStatusConfig *SpanStatusConfig `json:"SpanStatusConfig,omitnil,omitempty" name:"SpanStatusConfig"`

	// <p>应用级自定义 Span 状态开关</p>
	EnableSpanStatusConfig *bool `json:"EnableSpanStatusConfig,omitnil,omitempty" name:"EnableSpanStatusConfig"`
}

type ApmApplicationConfigView struct {
	// <p>业务系统 ID</p>
	InstanceKey *string `json:"InstanceKey,omitnil,omitempty" name:"InstanceKey"`

	// <p>应用名</p>
	ServiceName *string `json:"ServiceName,omitnil,omitempty" name:"ServiceName"`

	// <p>接口过滤</p>
	OperationNameFilter *string `json:"OperationNameFilter,omitnil,omitempty" name:"OperationNameFilter"`

	// <p>错误类型过滤</p>
	ExceptionFilter *string `json:"ExceptionFilter,omitnil,omitempty" name:"ExceptionFilter"`

	// <p>HTTP 状态码过滤</p>
	ErrorCodeFilter *string `json:"ErrorCodeFilter,omitnil,omitempty" name:"ErrorCodeFilter"`

	// <p>应用诊断开关</p>
	EventEnable *bool `json:"EventEnable,omitnil,omitempty" name:"EventEnable"`

	// <p>URL 收敛开关 0 关 1 开</p>
	UrlConvergenceSwitch *int64 `json:"UrlConvergenceSwitch,omitnil,omitempty" name:"UrlConvergenceSwitch"`

	// <p>URL 收敛阈值</p>
	UrlConvergenceThreshold *int64 `json:"UrlConvergenceThreshold,omitnil,omitempty" name:"UrlConvergenceThreshold"`

	// <p>URL 收敛规则正则</p>
	UrlConvergence *string `json:"UrlConvergence,omitnil,omitempty" name:"UrlConvergence"`

	// <p>URL 排除规则正则</p>
	UrlExclude *string `json:"UrlExclude,omitnil,omitempty" name:"UrlExclude"`

	// <p>是否开启日志 0 关 1 开</p>
	IsRelatedLog *int64 `json:"IsRelatedLog,omitnil,omitempty" name:"IsRelatedLog"`

	// <p>日志源</p>
	LogSource *string `json:"LogSource,omitnil,omitempty" name:"LogSource"`

	// <p>日志集</p>
	LogSet *string `json:"LogSet,omitnil,omitempty" name:"LogSet"`

	// <p>日志主题</p>
	LogTopicID *string `json:"LogTopicID,omitnil,omitempty" name:"LogTopicID"`

	// <p>方法栈快照开关 true 开启 false 关闭</p>
	SnapshotEnable *bool `json:"SnapshotEnable,omitnil,omitempty" name:"SnapshotEnable"`

	// <p>慢调用监听触发阈值</p>
	SnapshotTimeout *int64 `json:"SnapshotTimeout,omitnil,omitempty" name:"SnapshotTimeout"`

	// <p>探针总开关</p>
	AgentEnable *bool `json:"AgentEnable,omitnil,omitempty" name:"AgentEnable"`

	// <p>组件列表开关</p>
	InstrumentList []*Instrument `json:"InstrumentList,omitnil,omitempty" name:"InstrumentList"`

	// <p>链路压缩开关</p>
	TraceSquash *bool `json:"TraceSquash,omitnil,omitempty" name:"TraceSquash"`

	// <p>链路过滤配置</p>
	AgentIgnoreOperation *string `json:"AgentIgnoreOperation,omitnil,omitempty" name:"AgentIgnoreOperation"`

	// <p>开启应用安全开关</p>
	EnableSecurityConfig *bool `json:"EnableSecurityConfig,omitnil,omitempty" name:"EnableSecurityConfig"`

	// <p>是否开启SQL注入检测</p>
	IsSqlInjectionAnalysis *int64 `json:"IsSqlInjectionAnalysis,omitnil,omitempty" name:"IsSqlInjectionAnalysis"`

	// <p>是否开启组件漏洞检测</p>
	IsInstrumentationVulnerabilityScan *int64 `json:"IsInstrumentationVulnerabilityScan,omitnil,omitempty" name:"IsInstrumentationVulnerabilityScan"`

	// <p>是否开启远程命令执行检测</p>
	IsRemoteCommandExecutionAnalysis *int64 `json:"IsRemoteCommandExecutionAnalysis,omitnil,omitempty" name:"IsRemoteCommandExecutionAnalysis"`

	// <p>是否开启内存泄漏检测</p>
	IsMemoryHijackingAnalysis *int64 `json:"IsMemoryHijackingAnalysis,omitnil,omitempty" name:"IsMemoryHijackingAnalysis"`

	// <p>是否开启删除任意文件检测</p>
	IsDeleteAnyFileAnalysis *int64 `json:"IsDeleteAnyFileAnalysis,omitnil,omitempty" name:"IsDeleteAnyFileAnalysis"`

	// <p>是否开启读取任意文件检测</p>
	IsReadAnyFileAnalysis *int64 `json:"IsReadAnyFileAnalysis,omitnil,omitempty" name:"IsReadAnyFileAnalysis"`

	// <p>是否开启上传任意文件检测</p>
	IsUploadAnyFileAnalysis *int64 `json:"IsUploadAnyFileAnalysis,omitnil,omitempty" name:"IsUploadAnyFileAnalysis"`

	// <p>是否开启包含任意文件检测</p>
	IsIncludeAnyFileAnalysis *int64 `json:"IsIncludeAnyFileAnalysis,omitnil,omitempty" name:"IsIncludeAnyFileAnalysis"`

	// <p>是否开启目录遍历检测</p>
	IsDirectoryTraversalAnalysis *int64 `json:"IsDirectoryTraversalAnalysis,omitnil,omitempty" name:"IsDirectoryTraversalAnalysis"`

	// <p>是否开启模板引擎注入检测</p>
	IsTemplateEngineInjectionAnalysis *int64 `json:"IsTemplateEngineInjectionAnalysis,omitnil,omitempty" name:"IsTemplateEngineInjectionAnalysis"`

	// <p>是否开启脚本引擎注入检测</p>
	IsScriptEngineInjectionAnalysis *int64 `json:"IsScriptEngineInjectionAnalysis,omitnil,omitempty" name:"IsScriptEngineInjectionAnalysis"`

	// <p>是否开启表达式注入检测</p>
	IsExpressionInjectionAnalysis *int64 `json:"IsExpressionInjectionAnalysis,omitnil,omitempty" name:"IsExpressionInjectionAnalysis"`

	// <p>是否开启JNDI注入检测</p>
	//
	// Deprecated: IsJndiInjectionAnalysis is deprecated.
	IsJndiInjectionAnalysis *int64 `json:"IsJndiInjectionAnalysis,omitnil,omitempty" name:"IsJndiInjectionAnalysis"`

	// <p>是否开启JNI注入检测</p>
	//
	// Deprecated: IsJniInjectionAnalysis is deprecated.
	IsJniInjectionAnalysis *int64 `json:"IsJniInjectionAnalysis,omitnil,omitempty" name:"IsJniInjectionAnalysis"`

	// <p>是否开启Webshell后门检测</p>
	IsWebshellBackdoorAnalysis *int64 `json:"IsWebshellBackdoorAnalysis,omitnil,omitempty" name:"IsWebshellBackdoorAnalysis"`

	// <p>是否开启反序列化检测</p>
	IsDeserializationAnalysis *int64 `json:"IsDeserializationAnalysis,omitnil,omitempty" name:"IsDeserializationAnalysis"`

	// <p>是否开启控制台开关</p>
	EnableDashboardConfig *bool `json:"EnableDashboardConfig,omitnil,omitempty" name:"EnableDashboardConfig"`

	// <p>是否关联Dashboard</p>
	IsRelatedDashboard *int64 `json:"IsRelatedDashboard,omitnil,omitempty" name:"IsRelatedDashboard"`

	// <p>Dashboard topic</p>
	DashboardTopicID *string `json:"DashboardTopicID,omitnil,omitempty" name:"DashboardTopicID"`

	// <p>探针熔断内存阈值</p>
	DisableMemoryUsed *int64 `json:"DisableMemoryUsed,omitnil,omitempty" name:"DisableMemoryUsed"`

	// <p>探针熔断CPU阈值</p>
	DisableCpuUsed *int64 `json:"DisableCpuUsed,omitnil,omitempty" name:"DisableCpuUsed"`

	// <p>是否开启SQL参数获取</p>
	DbStatementParametersEnabled *bool `json:"DbStatementParametersEnabled,omitnil,omitempty" name:"DbStatementParametersEnabled"`

	// <p>慢SQL阈值</p>
	SlowSQLThresholds []*ApmTag `json:"SlowSQLThresholds,omitnil,omitempty" name:"SlowSQLThresholds"`

	// <p>是否开启脱敏规则</p>
	EnableDesensitizationRule *int64 `json:"EnableDesensitizationRule,omitnil,omitempty" name:"EnableDesensitizationRule"`

	// <p>脱敏规则</p>
	DesensitizationRule *string `json:"DesensitizationRule,omitnil,omitempty" name:"DesensitizationRule"`

	// <p>自动性能剖析任务配置</p>
	AutoProfilingConfig *AutoProfilingConfig `json:"AutoProfilingConfig,omitnil,omitempty" name:"AutoProfilingConfig"`

	// <p>阈值配置开关</p>
	EnableThresholdConfig *bool `json:"EnableThresholdConfig,omitnil,omitempty" name:"EnableThresholdConfig"`

	// <p>错误率阈值</p><p>单位：%</p>
	ErrRateThreshold *int64 `json:"ErrRateThreshold,omitnil,omitempty" name:"ErrRateThreshold"`

	// <p>响应时间预警阈值</p><p>单位：ms</p>
	ResponseDurationWarningThreshold *int64 `json:"ResponseDurationWarningThreshold,omitnil,omitempty" name:"ResponseDurationWarningThreshold"`

	// <p>是否使用探针默认熔断阈值</p>
	UseDefaultFuseConfig *bool `json:"UseDefaultFuseConfig,omitnil,omitempty" name:"UseDefaultFuseConfig"`

	// <p>是否开启JNDI注入检测</p>
	IsJNDIInjectionAnalysis *string `json:"IsJNDIInjectionAnalysis,omitnil,omitempty" name:"IsJNDIInjectionAnalysis"`

	// <p>是否开启JNI注入检测</p>
	IsJNIInjectionAnalysis *string `json:"IsJNIInjectionAnalysis,omitnil,omitempty" name:"IsJNIInjectionAnalysis"`
}

type ApmAssociation struct {
	// <p>关联产品的实例ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	PeerId *string `json:"PeerId,omitnil,omitempty" name:"PeerId"`

	// <p>关联关系状态：1（启用）、2（不启用）、3（已失效）</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>CKafka消息主题</p>
	Topic *string `json:"Topic,omitnil,omitempty" name:"Topic"`

	// <p>Ckafka消费主题</p><p>用于Kafka指标投递</p>
	MetricTopic *string `json:"MetricTopic,omitnil,omitempty" name:"MetricTopic"`
}

type ApmField struct {
	// 指标名
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 指标数值
	Value *float64 `json:"Value,omitnil,omitempty" name:"Value"`

	// 指标所对应的单位
	Unit *string `json:"Unit,omitnil,omitempty" name:"Unit"`

	// 同比结果数组，推荐使用
	// 注意：此字段可能返回 null，表示取不到有效值。
	CompareVals []*APMKVItem `json:"CompareVals,omitnil,omitempty" name:"CompareVals"`

	// 同比上一个周期的具体指标数值
	// 注意：此字段可能返回 null，表示取不到有效值。
	LastPeriodValue []*APMKV `json:"LastPeriodValue,omitnil,omitempty" name:"LastPeriodValue"`

	// 同比指标值，已弃用，不建议使用
	CompareVal *string `json:"CompareVal,omitnil,omitempty" name:"CompareVal"`

	// 指标中文名
	NameCN *string `json:"NameCN,omitnil,omitempty" name:"NameCN"`

	// 指标英文名
	NameEN *string `json:"NameEN,omitnil,omitempty" name:"NameEN"`
}

type ApmInstanceDetail struct {
	// <p>业务系统 ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>业务系统名</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>业务系统描述信息</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>业务系统状态。{<br>1: 初始化中; 2: 运行中; 4: 限流}</p>
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>业务系统所属地域</p>
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// <p>业务系统 Tag 列表</p>
	Tags []*ApmTag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>AppID 信息</p>
	AppId *int64 `json:"AppId,omitnil,omitempty" name:"AppId"`

	// <p>创建人 Uin</p>
	CreateUin *string `json:"CreateUin,omitnil,omitempty" name:"CreateUin"`

	// <p>存储使用量(单位：MB)</p>
	AmountOfUsedStorage *float64 `json:"AmountOfUsedStorage,omitnil,omitempty" name:"AmountOfUsedStorage"`

	// <p>该业务系统服务端应用数量</p>
	ServiceCount *int64 `json:"ServiceCount,omitnil,omitempty" name:"ServiceCount"`

	// <p>日均上报 Span 数</p>
	CountOfReportSpanPerDay *int64 `json:"CountOfReportSpanPerDay,omitnil,omitempty" name:"CountOfReportSpanPerDay"`

	// <p>Trace 数据保存时长（单位：天）</p>
	TraceDuration *int64 `json:"TraceDuration,omitnil,omitempty" name:"TraceDuration"`

	// <p>业务系统上报额度</p>
	SpanDailyCounters *int64 `json:"SpanDailyCounters,omitnil,omitempty" name:"SpanDailyCounters"`

	// <p>业务系统是否已开通计费（0=未开通，1=已开通）</p>
	BillingInstance *int64 `json:"BillingInstance,omitnil,omitempty" name:"BillingInstance"`

	// <p>错误警示线（单位：%）</p>
	ErrRateThreshold *int64 `json:"ErrRateThreshold,omitnil,omitempty" name:"ErrRateThreshold"`

	// <p>采样率（单位：%）</p>
	SampleRate *int64 `json:"SampleRate,omitnil,omitempty" name:"SampleRate"`

	// <p>是否开启错误采样（0=关, 1=开）</p>
	ErrorSample *int64 `json:"ErrorSample,omitnil,omitempty" name:"ErrorSample"`

	// <p>采样慢调用保存阈值（单位：ms）</p>
	SlowRequestSavedThreshold *int64 `json:"SlowRequestSavedThreshold,omitnil,omitempty" name:"SlowRequestSavedThreshold"`

	// <p>CLS 日志所在地域</p>
	LogRegion *string `json:"LogRegion,omitnil,omitempty" name:"LogRegion"`

	// <p>日志源</p>
	LogSource *string `json:"LogSource,omitnil,omitempty" name:"LogSource"`

	// <p>日志功能开关（0=关， 1=开）</p>
	IsRelatedLog *int64 `json:"IsRelatedLog,omitnil,omitempty" name:"IsRelatedLog"`

	// <p>日志主题 ID</p>
	LogTopicID *string `json:"LogTopicID,omitnil,omitempty" name:"LogTopicID"`

	// <p>该业务系统客户端应用数量</p>
	ClientCount *int64 `json:"ClientCount,omitnil,omitempty" name:"ClientCount"`

	// <p>该业务系统最近2天活跃应用数量</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>CLS 日志集</p>
	LogSet *string `json:"LogSet,omitnil,omitempty" name:"LogSet"`

	// <p>Metric 数据保存时长（单位：天）</p>
	MetricDuration *int64 `json:"MetricDuration,omitnil,omitempty" name:"MetricDuration"`

	// <p>用户自定义展示标签列表</p>
	CustomShowTags []*string `json:"CustomShowTags,omitnil,omitempty" name:"CustomShowTags"`

	// <p>业务系统计费模式（1为预付费，0为按量付费）</p>
	PayMode *int64 `json:"PayMode,omitnil,omitempty" name:"PayMode"`

	// <p>业务系统计费模式是否生效</p>
	PayModeEffective *bool `json:"PayModeEffective,omitnil,omitempty" name:"PayModeEffective"`

	// <p>响应时间警示线（单位：ms）</p>
	ResponseDurationWarningThreshold *int64 `json:"ResponseDurationWarningThreshold,omitnil,omitempty" name:"ResponseDurationWarningThreshold"`

	// <p>是否免费（0=否，1=限额免费，2=完全免费），默认0</p>
	Free *int64 `json:"Free,omitnil,omitempty" name:"Free"`

	// <p>是否 TSF 默认业务系统（0=否，1=是）</p>
	DefaultTSF *int64 `json:"DefaultTSF,omitnil,omitempty" name:"DefaultTSF"`

	// <p>是否关联 Dashboard（0=关, 1=开）</p>
	IsRelatedDashboard *int64 `json:"IsRelatedDashboard,omitnil,omitempty" name:"IsRelatedDashboard"`

	// <p>关联的 Dashboard ID</p>
	DashboardTopicID *string `json:"DashboardTopicID,omitnil,omitempty" name:"DashboardTopicID"`

	// <p>是否开启组件漏洞检测（0=关， 1=开）</p>
	IsInstrumentationVulnerabilityScan *int64 `json:"IsInstrumentationVulnerabilityScan,omitnil,omitempty" name:"IsInstrumentationVulnerabilityScan"`

	// <p>是否开启 SQL 注入分析（0=关， 1=开）</p>
	IsSqlInjectionAnalysis *int64 `json:"IsSqlInjectionAnalysis,omitnil,omitempty" name:"IsSqlInjectionAnalysis"`

	// <p>限流原因。{<br>1: 正式版限额;<br>2: 试用版限额;<br>4: 试用版到期;<br>8: 账号欠费<br>}</p>
	StopReason *int64 `json:"StopReason,omitnil,omitempty" name:"StopReason"`

	// <p>是否开远程命令执行检测（0=关， 1=开）</p>
	IsRemoteCommandExecutionAnalysis *int64 `json:"IsRemoteCommandExecutionAnalysis,omitnil,omitempty" name:"IsRemoteCommandExecutionAnalysis"`

	// <p>是否开内存马执行检测（0=关， 1=开）</p>
	IsMemoryHijackingAnalysis *int64 `json:"IsMemoryHijackingAnalysis,omitnil,omitempty" name:"IsMemoryHijackingAnalysis"`

	// <p>CLS索引类型(0=全文索引，1=键值索引)</p>
	LogIndexType *int64 `json:"LogIndexType,omitnil,omitempty" name:"LogIndexType"`

	// <p>traceId的索引key: 当CLS索引类型为键值索引时生效</p>
	LogTraceIdKey *string `json:"LogTraceIdKey,omitnil,omitempty" name:"LogTraceIdKey"`

	// <p>是否开启删除任意文件检测（0-关闭，1-开启）</p>
	IsDeleteAnyFileAnalysis *int64 `json:"IsDeleteAnyFileAnalysis,omitnil,omitempty" name:"IsDeleteAnyFileAnalysis"`

	// <p>是否开启读取任意文件检测（0-关闭，1-开启）</p>
	IsReadAnyFileAnalysis *int64 `json:"IsReadAnyFileAnalysis,omitnil,omitempty" name:"IsReadAnyFileAnalysis"`

	// <p>是否开启上传任意文件检测（0-关闭，1-开启）</p>
	IsUploadAnyFileAnalysis *int64 `json:"IsUploadAnyFileAnalysis,omitnil,omitempty" name:"IsUploadAnyFileAnalysis"`

	// <p>是否开启包含任意文件检测（0-关闭，1-开启）</p>
	IsIncludeAnyFileAnalysis *int64 `json:"IsIncludeAnyFileAnalysis,omitnil,omitempty" name:"IsIncludeAnyFileAnalysis"`

	// <p>是否开启目录遍历检测（0-关闭，1-开启）</p>
	IsDirectoryTraversalAnalysis *int64 `json:"IsDirectoryTraversalAnalysis,omitnil,omitempty" name:"IsDirectoryTraversalAnalysis"`

	// <p>是否开启模板引擎注入检测（0-关闭，1-开启）</p>
	IsTemplateEngineInjectionAnalysis *int64 `json:"IsTemplateEngineInjectionAnalysis,omitnil,omitempty" name:"IsTemplateEngineInjectionAnalysis"`

	// <p>是否开启脚本引擎注入检测（0-关闭，1-开启）</p>
	IsScriptEngineInjectionAnalysis *int64 `json:"IsScriptEngineInjectionAnalysis,omitnil,omitempty" name:"IsScriptEngineInjectionAnalysis"`

	// <p>是否开启表达式注入检测（0-关闭，1-开启）</p>
	IsExpressionInjectionAnalysis *int64 `json:"IsExpressionInjectionAnalysis,omitnil,omitempty" name:"IsExpressionInjectionAnalysis"`

	// <p>是否开启JNDI注入检测（0-关闭，1-开启）</p>
	IsJNDIInjectionAnalysis *int64 `json:"IsJNDIInjectionAnalysis,omitnil,omitempty" name:"IsJNDIInjectionAnalysis"`

	// <p>是否开启JNI注入检测（0-关闭，1-开启）</p>
	IsJNIInjectionAnalysis *int64 `json:"IsJNIInjectionAnalysis,omitnil,omitempty" name:"IsJNIInjectionAnalysis"`

	// <p>是否开启Webshell后门检测（0-关闭，1-开启）</p>
	IsWebshellBackdoorAnalysis *int64 `json:"IsWebshellBackdoorAnalysis,omitnil,omitempty" name:"IsWebshellBackdoorAnalysis"`

	// <p>是否开启反序列化检测（0-关闭，1-开启）</p>
	IsDeserializationAnalysis *int64 `json:"IsDeserializationAnalysis,omitnil,omitempty" name:"IsDeserializationAnalysis"`

	// <p>业务系统鉴权 token</p>
	Token *string `json:"Token,omitnil,omitempty" name:"Token"`

	// <p>URL长分段收敛阈值</p>
	UrlLongSegmentThreshold *int64 `json:"UrlLongSegmentThreshold,omitnil,omitempty" name:"UrlLongSegmentThreshold"`

	// <p>URL数字分段收敛阈值</p>
	UrlNumberSegmentThreshold *int64 `json:"UrlNumberSegmentThreshold,omitnil,omitempty" name:"UrlNumberSegmentThreshold"`

	// <p>spanId的索引key: 当CLS索引类型为键值索引时生效</p>
	LogSpanIdKey *string `json:"LogSpanIdKey,omitnil,omitempty" name:"LogSpanIdKey"`

	// <p>是否禁用 AI 能力</p><p>单位：无</p>
	DisableAiAbility *int64 `json:"DisableAiAbility,omitnil,omitempty" name:"DisableAiAbility"`

	// <p>是否为跨账号</p><p>枚举值：</p><ul><li>0： 否</li><li>1： 是</li></ul>
	CrossAccountStatus *int64 `json:"CrossAccountStatus,omitnil,omitempty" name:"CrossAccountStatus"`

	// <p>跨账号关联ID</p>
	CrossAccountPeerId *string `json:"CrossAccountPeerId,omitnil,omitempty" name:"CrossAccountPeerId"`

	// <p>开启Token展示安全保护</p><p>单位：是、否</p>
	TokenDisplayProtection *int64 `json:"TokenDisplayProtection,omitnil,omitempty" name:"TokenDisplayProtection"`

	// <p>自定义 Span 状态配置</p>
	SpanStatusConfig *SpanStatusConfig `json:"SpanStatusConfig,omitnil,omitempty" name:"SpanStatusConfig"`
}

type ApmMetricRecord struct {
	// field数组，用于指标的查询结果
	Fields []*ApmField `json:"Fields,omitnil,omitempty" name:"Fields"`

	// tag数组，用于区分 Groupby 的对象
	Tags []*ApmTag `json:"Tags,omitnil,omitempty" name:"Tags"`
}

type ApmPrometheusRules struct {
	// <p>指标匹配规则ID</p>
	Id *int64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>指标匹配规则名</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>规则生效的应用。生效于全部应用就传空字符串</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ServiceName *string `json:"ServiceName,omitnil,omitempty" name:"ServiceName"`

	// <p>指标匹配规则状态：1(启用)、2（不启用）</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>指标匹配规则</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	MetricNameRule *string `json:"MetricNameRule,omitnil,omitempty" name:"MetricNameRule"`

	// <p>匹配类型：0精准匹配，1前缀匹配，2后缀匹配</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	MetricMatchType *int64 `json:"MetricMatchType,omitnil,omitempty" name:"MetricMatchType"`

	// <p>是否追加资源属性</p>
	AppendResourceAttributes *bool `json:"AppendResourceAttributes,omitnil,omitempty" name:"AppendResourceAttributes"`

	// 实际生效的关联记录 ID（存量 0 解析为默认关联）
	// 注意：此字段可能返回 null，表示取不到有效值。
	AssociationId *int64 `json:"AssociationId,omitnil,omitempty" name:"AssociationId"`
}

type ApmSampleConfig struct {
	// 实例ID
	InstanceKey *string `json:"InstanceKey,omitnil,omitempty" name:"InstanceKey"`

	// 服务名
	ServiceName *string `json:"ServiceName,omitnil,omitempty" name:"ServiceName"`

	// 采样名字
	SampleName *string `json:"SampleName,omitnil,omitempty" name:"SampleName"`

	// 接口名
	OperationName *string `json:"OperationName,omitnil,omitempty" name:"OperationName"`

	// 采样的span数
	SpanNum *int64 `json:"SpanNum,omitnil,omitempty" name:"SpanNum"`

	// 采样配置开关 0 关 1 开
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// tags数组
	// 注意：此字段可能返回 null，表示取不到有效值。
	Tags []*APMKVItem `json:"Tags,omitnil,omitempty" name:"Tags"`

	// 采样率
	SampleRate *int64 `json:"SampleRate,omitnil,omitempty" name:"SampleRate"`

	// 0=精确匹配（默认）；1=前缀匹配；2=后缀匹配
	// 注意：此字段可能返回 null，表示取不到有效值。
	OperationType *int64 `json:"OperationType,omitnil,omitempty" name:"OperationType"`

	// 配置Id
	// 注意：此字段可能返回 null，表示取不到有效值。
	Id *int64 `json:"Id,omitnil,omitempty" name:"Id"`
}

type ApmServiceMetric struct {
	// filed数组
	// 注意：此字段可能返回 null，表示取不到有效值。
	Fields []*ApmField `json:"Fields,omitnil,omitempty" name:"Fields"`

	// tag数组
	// 注意：此字段可能返回 null，表示取不到有效值。
	Tags []*ApmTag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// 应用信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	ServiceDetail *ServiceDetail `json:"ServiceDetail,omitnil,omitempty" name:"ServiceDetail"`
}

type ApmTag struct {
	// 维度Key(列名，标签Key)
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 维度值（标签值）
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

type ApmVulnerabilityServiceDetail struct {
	// 应用实例
	// 注意：此字段可能返回 null，表示取不到有效值。
	ServiceInstance *string `json:"ServiceInstance,omitnil,omitempty" name:"ServiceInstance"`

	// 漏洞所在jar包路径
	// 注意：此字段可能返回 null，表示取不到有效值。
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`

	// 最近发生时间
	// 注意：此字段可能返回 null，表示取不到有效值。
	LastOccurTime *int64 `json:"LastOccurTime,omitnil,omitempty" name:"LastOccurTime"`
}

type AutoProfilingConfig struct {
	// 自动CPU剖析任务开关
	CpuProfilingEnable *bool `json:"CpuProfilingEnable,omitnil,omitempty" name:"CpuProfilingEnable"`

	// 自动内存剖析任务开关
	MemoryProfilingEnable *bool `json:"MemoryProfilingEnable,omitnil,omitempty" name:"MemoryProfilingEnable"`

	// 自动CPU剖析任务阈值
	CpuProfilingThreshold *int64 `json:"CpuProfilingThreshold,omitnil,omitempty" name:"CpuProfilingThreshold"`

	// 自动内存剖析任务阈值
	MemoryProfilingThreshold *int64 `json:"MemoryProfilingThreshold,omitnil,omitempty" name:"MemoryProfilingThreshold"`

	// CPU自动剖析任务时长
	CpuProfilingDuration *int64 `json:"CpuProfilingDuration,omitnil,omitempty" name:"CpuProfilingDuration"`

	// 内存自动剖析任务时长
	MemoryProfilingDuration *int64 `json:"MemoryProfilingDuration,omitnil,omitempty" name:"MemoryProfilingDuration"`
}

type CVMMeta struct {
	// <p>地域</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// <p>业务系统ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	//
	// Deprecated: InstanceID is deprecated.
	InstanceID *string `json:"InstanceID,omitnil,omitempty" name:"InstanceID"`

	// <p>业务系统ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

type ChartData struct {
	// <p>接口参数id列表</p>
	Series []*Series `json:"Series,omitnil,omitempty" name:"Series"`

	// <p>接口参数列表</p>
	//
	// Deprecated: YAxis is deprecated.
	YAxis []*YAxis `json:"YAxis,omitnil,omitempty" name:"YAxis"`
}

type ComponentTopologyView struct {
	// 服务纬度的节点数量
	// 注意：此字段可能返回 null，表示取不到有效值。
	Service *int64 `json:"Service,omitnil,omitempty" name:"Service"`

	// 数据库节点数量
	// 注意：此字段可能返回 null，表示取不到有效值。
	Database *int64 `json:"Database,omitnil,omitempty" name:"Database"`

	// 消息队列节点数量
	// 注意：此字段可能返回 null，表示取不到有效值。
	MQ *int64 `json:"MQ,omitnil,omitempty" name:"MQ"`
}

// Predefined struct for user
type CreateApmInstanceRequestParams struct {
	// 业务系统名
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 业务系统描述信息
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// Trace 数据保存时长（单位：天，默认存储时长为3天）
	TraceDuration *int64 `json:"TraceDuration,omitnil,omitempty" name:"TraceDuration"`

	// 业务系统 Tag 列表
	Tags []*ApmTag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// 业务系统上报额度值，默认赋值为0表示不限制上报额度，已废弃
	//
	// Deprecated: SpanDailyCounters is deprecated.
	SpanDailyCounters *uint64 `json:"SpanDailyCounters,omitnil,omitempty" name:"SpanDailyCounters"`

	// 业务系统的计费模式（0=按量付费，1=预付费）
	PayMode *int64 `json:"PayMode,omitnil,omitempty" name:"PayMode"`

	// 是否为免费版业务系统（0=付费版；1=TSF 受限免费版；2=免费版）
	Free *int64 `json:"Free,omitnil,omitempty" name:"Free"`
}

type CreateApmInstanceRequest struct {
	*tchttp.BaseRequest
	
	// 业务系统名
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 业务系统描述信息
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// Trace 数据保存时长（单位：天，默认存储时长为3天）
	TraceDuration *int64 `json:"TraceDuration,omitnil,omitempty" name:"TraceDuration"`

	// 业务系统 Tag 列表
	Tags []*ApmTag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// 业务系统上报额度值，默认赋值为0表示不限制上报额度，已废弃
	SpanDailyCounters *uint64 `json:"SpanDailyCounters,omitnil,omitempty" name:"SpanDailyCounters"`

	// 业务系统的计费模式（0=按量付费，1=预付费）
	PayMode *int64 `json:"PayMode,omitnil,omitempty" name:"PayMode"`

	// 是否为免费版业务系统（0=付费版；1=TSF 受限免费版；2=免费版）
	Free *int64 `json:"Free,omitnil,omitempty" name:"Free"`
}

func (r *CreateApmInstanceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateApmInstanceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Name")
	delete(f, "Description")
	delete(f, "TraceDuration")
	delete(f, "Tags")
	delete(f, "SpanDailyCounters")
	delete(f, "PayMode")
	delete(f, "Free")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateApmInstanceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateApmInstanceResponseParams struct {
	// 业务系统 ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateApmInstanceResponse struct {
	*tchttp.BaseResponse
	Response *CreateApmInstanceResponseParams `json:"Response"`
}

func (r *CreateApmInstanceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateApmInstanceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateApmPrometheusRuleRequestParams struct {
	// <p>指标匹配规则名</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>规则生效的应用。作用全部应用就传空字符串</p>
	ServiceName *string `json:"ServiceName,omitnil,omitempty" name:"ServiceName"`

	// <p>指标匹配类型：0精准匹配，1前缀匹配，2后缀匹配</p>
	MetricMatchType *int64 `json:"MetricMatchType,omitnil,omitempty" name:"MetricMatchType"`

	// <p>客户定义的命中指标名规则。</p>
	MetricNameRule *string `json:"MetricNameRule,omitnil,omitempty" name:"MetricNameRule"`

	// <p>业务系统ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>是否追加资源属性</p>
	AppendResourceAttributes *bool `json:"AppendResourceAttributes,omitnil,omitempty" name:"AppendResourceAttributes"`

	// 归属的关联记录 ID，0 或不传表示跟随默认关联
	AssociationId *int64 `json:"AssociationId,omitnil,omitempty" name:"AssociationId"`
}

type CreateApmPrometheusRuleRequest struct {
	*tchttp.BaseRequest
	
	// <p>指标匹配规则名</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>规则生效的应用。作用全部应用就传空字符串</p>
	ServiceName *string `json:"ServiceName,omitnil,omitempty" name:"ServiceName"`

	// <p>指标匹配类型：0精准匹配，1前缀匹配，2后缀匹配</p>
	MetricMatchType *int64 `json:"MetricMatchType,omitnil,omitempty" name:"MetricMatchType"`

	// <p>客户定义的命中指标名规则。</p>
	MetricNameRule *string `json:"MetricNameRule,omitnil,omitempty" name:"MetricNameRule"`

	// <p>业务系统ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>是否追加资源属性</p>
	AppendResourceAttributes *bool `json:"AppendResourceAttributes,omitnil,omitempty" name:"AppendResourceAttributes"`

	// 归属的关联记录 ID，0 或不传表示跟随默认关联
	AssociationId *int64 `json:"AssociationId,omitnil,omitempty" name:"AssociationId"`
}

func (r *CreateApmPrometheusRuleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateApmPrometheusRuleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Name")
	delete(f, "ServiceName")
	delete(f, "MetricMatchType")
	delete(f, "MetricNameRule")
	delete(f, "InstanceId")
	delete(f, "AppendResourceAttributes")
	delete(f, "AssociationId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateApmPrometheusRuleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateApmPrometheusRuleResponseParams struct {
	// <p>指标匹配规则的ID</p>
	RuleId *int64 `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateApmPrometheusRuleResponse struct {
	*tchttp.BaseResponse
	Response *CreateApmPrometheusRuleResponseParams `json:"Response"`
}

func (r *CreateApmPrometheusRuleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateApmPrometheusRuleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateApmSampleConfigRequestParams struct {
	// 业务系统ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 采样率
	SampleRate *int64 `json:"SampleRate,omitnil,omitempty" name:"SampleRate"`

	// 应用名
	ServiceName *string `json:"ServiceName,omitnil,omitempty" name:"ServiceName"`

	// 采样规则名
	SampleName *string `json:"SampleName,omitnil,omitempty" name:"SampleName"`

	// 采样Tags
	Tags []*APMKVItem `json:"Tags,omitnil,omitempty" name:"Tags"`

	// 接口名
	OperationName *string `json:"OperationName,omitnil,omitempty" name:"OperationName"`

	// 0=精确匹配（默认）；1=前缀匹配；2=后缀匹配
	OperationType *int64 `json:"OperationType,omitnil,omitempty" name:"OperationType"`
}

type CreateApmSampleConfigRequest struct {
	*tchttp.BaseRequest
	
	// 业务系统ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 采样率
	SampleRate *int64 `json:"SampleRate,omitnil,omitempty" name:"SampleRate"`

	// 应用名
	ServiceName *string `json:"ServiceName,omitnil,omitempty" name:"ServiceName"`

	// 采样规则名
	SampleName *string `json:"SampleName,omitnil,omitempty" name:"SampleName"`

	// 采样Tags
	Tags []*APMKVItem `json:"Tags,omitnil,omitempty" name:"Tags"`

	// 接口名
	OperationName *string `json:"OperationName,omitnil,omitempty" name:"OperationName"`

	// 0=精确匹配（默认）；1=前缀匹配；2=后缀匹配
	OperationType *int64 `json:"OperationType,omitnil,omitempty" name:"OperationType"`
}

func (r *CreateApmSampleConfigRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateApmSampleConfigRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "SampleRate")
	delete(f, "ServiceName")
	delete(f, "SampleName")
	delete(f, "Tags")
	delete(f, "OperationName")
	delete(f, "OperationType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateApmSampleConfigRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateApmSampleConfigResponseParams struct {
	// 采样配置参数
	ApmSampleConfig *ApmSampleConfig `json:"ApmSampleConfig,omitnil,omitempty" name:"ApmSampleConfig"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateApmSampleConfigResponse struct {
	*tchttp.BaseResponse
	Response *CreateApmSampleConfigResponseParams `json:"Response"`
}

func (r *CreateApmSampleConfigResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateApmSampleConfigResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateProfileTaskRequestParams struct {
	// 应用名称
	ServiceName *string `json:"ServiceName,omitnil,omitempty" name:"ServiceName"`

	// APM业务系统ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 应用实例（在线）
	ServiceInstance *string `json:"ServiceInstance,omitnil,omitempty" name:"ServiceInstance"`

	// 事件类型（cpu、alloc）
	Event *string `json:"Event,omitnil,omitempty" name:"Event"`

	// 任务持续时长(单位：毫秒)，范围限制在5~180秒
	Duration *int64 `json:"Duration,omitnil,omitempty" name:"Duration"`

	// 执行次数，范围限制在1~100次
	AllTimes *int64 `json:"AllTimes,omitnil,omitempty" name:"AllTimes"`

	// 开始时间戳，0代表从当前开始(单位：秒)
	StartTime *int64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 任务执行间隔(单位：毫秒)，范围限制在10~600秒，不可小于1.5倍的Duration
	TaskInterval *int64 `json:"TaskInterval,omitnil,omitempty" name:"TaskInterval"`
}

type CreateProfileTaskRequest struct {
	*tchttp.BaseRequest
	
	// 应用名称
	ServiceName *string `json:"ServiceName,omitnil,omitempty" name:"ServiceName"`

	// APM业务系统ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 应用实例（在线）
	ServiceInstance *string `json:"ServiceInstance,omitnil,omitempty" name:"ServiceInstance"`

	// 事件类型（cpu、alloc）
	Event *string `json:"Event,omitnil,omitempty" name:"Event"`

	// 任务持续时长(单位：毫秒)，范围限制在5~180秒
	Duration *int64 `json:"Duration,omitnil,omitempty" name:"Duration"`

	// 执行次数，范围限制在1~100次
	AllTimes *int64 `json:"AllTimes,omitnil,omitempty" name:"AllTimes"`

	// 开始时间戳，0代表从当前开始(单位：秒)
	StartTime *int64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 任务执行间隔(单位：毫秒)，范围限制在10~600秒，不可小于1.5倍的Duration
	TaskInterval *int64 `json:"TaskInterval,omitnil,omitempty" name:"TaskInterval"`
}

func (r *CreateProfileTaskRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateProfileTaskRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ServiceName")
	delete(f, "InstanceId")
	delete(f, "ServiceInstance")
	delete(f, "Event")
	delete(f, "Duration")
	delete(f, "AllTimes")
	delete(f, "StartTime")
	delete(f, "TaskInterval")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateProfileTaskRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateProfileTaskResponseParams struct {
	// 任务ID
	TaskId *int64 `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateProfileTaskResponse struct {
	*tchttp.BaseResponse
	Response *CreateProfileTaskResponseParams `json:"Response"`
}

func (r *CreateProfileTaskResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateProfileTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteApmSampleConfigRequestParams struct {
	// 业务系统ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 采样规则名
	SampleName *string `json:"SampleName,omitnil,omitempty" name:"SampleName"`
}

type DeleteApmSampleConfigRequest struct {
	*tchttp.BaseRequest
	
	// 业务系统ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 采样规则名
	SampleName *string `json:"SampleName,omitnil,omitempty" name:"SampleName"`
}

func (r *DeleteApmSampleConfigRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteApmSampleConfigRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "SampleName")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteApmSampleConfigRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteApmSampleConfigResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteApmSampleConfigResponse struct {
	*tchttp.BaseResponse
	Response *DeleteApmSampleConfigResponseParams `json:"Response"`
}

func (r *DeleteApmSampleConfigResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteApmSampleConfigResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeApmAgentRequestParams struct {
	// 业务系统 ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 接入方式，现支持 skywalking, ot, ebpf 方式接入上报，不填默认为 ot
	AgentType *string `json:"AgentType,omitnil,omitempty" name:"AgentType"`

	// 上报环境，现支持 pl (内网上报), public (外网), inner (自研 VPC )环境上报，不传默认为 public
	NetworkMode *string `json:"NetworkMode,omitnil,omitempty" name:"NetworkMode"`

	// 语言，现支持 java, golang, php, python, dotNet, nodejs 语言上报，不传默认为 golang
	LanguageEnvironment *string `json:"LanguageEnvironment,omitnil,omitempty" name:"LanguageEnvironment"`

	// 上报方式，已弃用
	//
	// Deprecated: ReportMethod is deprecated.
	ReportMethod *string `json:"ReportMethod,omitnil,omitempty" name:"ReportMethod"`
}

type DescribeApmAgentRequest struct {
	*tchttp.BaseRequest
	
	// 业务系统 ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 接入方式，现支持 skywalking, ot, ebpf 方式接入上报，不填默认为 ot
	AgentType *string `json:"AgentType,omitnil,omitempty" name:"AgentType"`

	// 上报环境，现支持 pl (内网上报), public (外网), inner (自研 VPC )环境上报，不传默认为 public
	NetworkMode *string `json:"NetworkMode,omitnil,omitempty" name:"NetworkMode"`

	// 语言，现支持 java, golang, php, python, dotNet, nodejs 语言上报，不传默认为 golang
	LanguageEnvironment *string `json:"LanguageEnvironment,omitnil,omitempty" name:"LanguageEnvironment"`

	// 上报方式，已弃用
	ReportMethod *string `json:"ReportMethod,omitnil,omitempty" name:"ReportMethod"`
}

func (r *DescribeApmAgentRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeApmAgentRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "AgentType")
	delete(f, "NetworkMode")
	delete(f, "LanguageEnvironment")
	delete(f, "ReportMethod")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeApmAgentRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeApmAgentResponseParams struct {
	// Agent 信息
	ApmAgent *ApmAgentInfo `json:"ApmAgent,omitnil,omitempty" name:"ApmAgent"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeApmAgentResponse struct {
	*tchttp.BaseResponse
	Response *DescribeApmAgentResponseParams `json:"Response"`
}

func (r *DescribeApmAgentResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeApmAgentResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeApmAllVulCountRequestParams struct {
	// 秒级时间戳
	StartTime *int64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 秒级时间戳
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`
}

type DescribeApmAllVulCountRequest struct {
	*tchttp.BaseRequest
	
	// 秒级时间戳
	StartTime *int64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 秒级时间戳
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`
}

func (r *DescribeApmAllVulCountRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeApmAllVulCountRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "StartTime")
	delete(f, "EndTime")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeApmAllVulCountRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeApmAllVulCountResponseParams struct {
	// 包含漏洞指标以及业务系统个数	
	VulnerabilityList []*ApmMetricRecord `json:"VulnerabilityList,omitnil,omitempty" name:"VulnerabilityList"`

	// 总漏洞个数
	VulnerabilityCount *int64 `json:"VulnerabilityCount,omitnil,omitempty" name:"VulnerabilityCount"`

	// 严重漏洞个数
	ImportantVulnerabilityCount *int64 `json:"ImportantVulnerabilityCount,omitnil,omitempty" name:"ImportantVulnerabilityCount"`

	// 高危漏洞个数
	CriticalVulnerabilityCount *int64 `json:"CriticalVulnerabilityCount,omitnil,omitempty" name:"CriticalVulnerabilityCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeApmAllVulCountResponse struct {
	*tchttp.BaseResponse
	Response *DescribeApmAllVulCountResponseParams `json:"Response"`
}

func (r *DescribeApmAllVulCountResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeApmAllVulCountResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeApmApplicationConfigRequestParams struct {
	// 实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 服务名称
	ServiceName *string `json:"ServiceName,omitnil,omitempty" name:"ServiceName"`
}

type DescribeApmApplicationConfigRequest struct {
	*tchttp.BaseRequest
	
	// 实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 服务名称
	ServiceName *string `json:"ServiceName,omitnil,omitempty" name:"ServiceName"`
}

func (r *DescribeApmApplicationConfigRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeApmApplicationConfigRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "ServiceName")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeApmApplicationConfigRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeApmApplicationConfigResponseParams struct {
	// Apm应用配置
	// 注意：此字段可能返回 null，表示取不到有效值。
	ApmAppConfig *ApmAppConfig `json:"ApmAppConfig,omitnil,omitempty" name:"ApmAppConfig"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeApmApplicationConfigResponse struct {
	*tchttp.BaseResponse
	Response *DescribeApmApplicationConfigResponseParams `json:"Response"`
}

func (r *DescribeApmApplicationConfigResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeApmApplicationConfigResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeApmAssociationRequestParams struct {
	// 关联的产品名，当前只支持Prometheus
	ProductName *string `json:"ProductName,omitnil,omitempty" name:"ProductName"`

	// 业务系统名
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

type DescribeApmAssociationRequest struct {
	*tchttp.BaseRequest
	
	// 关联的产品名，当前只支持Prometheus
	ProductName *string `json:"ProductName,omitnil,omitempty" name:"ProductName"`

	// 业务系统名
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

func (r *DescribeApmAssociationRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeApmAssociationRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ProductName")
	delete(f, "InstanceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeApmAssociationRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeApmAssociationResponseParams struct {
	// 关联的产品实例ID
	ApmAssociation *ApmAssociation `json:"ApmAssociation,omitnil,omitempty" name:"ApmAssociation"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeApmAssociationResponse struct {
	*tchttp.BaseResponse
	Response *DescribeApmAssociationResponseParams `json:"Response"`
}

func (r *DescribeApmAssociationResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeApmAssociationResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeApmInstancesRequestParams struct {
	// <p>Tag 列表</p>
	Tags []*ApmTag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>按业务系统名过滤，支持模糊检索</p>
	InstanceName *string `json:"InstanceName,omitnil,omitempty" name:"InstanceName"`

	// <p>按业务系统 ID 过滤，支持模糊检索</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>按业务系统 ID 过滤</p>
	InstanceIds []*string `json:"InstanceIds,omitnil,omitempty" name:"InstanceIds"`

	// <p>是否查询官方 Demo 业务系统（0=非 Demo 业务系统，1=Demo 业务系统，默认为0）</p>
	DemoInstanceFlag *int64 `json:"DemoInstanceFlag,omitnil,omitempty" name:"DemoInstanceFlag"`

	// <p>是否查询全地域业务系统（0=不查询全地域，1=查询全地域，默认为0）</p>
	AllRegionsFlag *int64 `json:"AllRegionsFlag,omitnil,omitempty" name:"AllRegionsFlag"`

	// <p>页码，从1开始</p><p>单位：页</p>
	PageIndex *int64 `json:"PageIndex,omitnil,omitempty" name:"PageIndex"`

	// <p>每页数量，默认20，最大100</p><p>单位：个</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// <p>搜索参数（OR 匹配 Name / InstanceKey）</p>
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`

	// <p>排序类型：ASC | DESC</p>
	OrderDirection *string `json:"OrderDirection,omitnil,omitempty" name:"OrderDirection"`

	// <p>排序字段：ServiceCount / TotalCount</p>
	OrderBy *string `json:"OrderBy,omitnil,omitempty" name:"OrderBy"`
}

type DescribeApmInstancesRequest struct {
	*tchttp.BaseRequest
	
	// <p>Tag 列表</p>
	Tags []*ApmTag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>按业务系统名过滤，支持模糊检索</p>
	InstanceName *string `json:"InstanceName,omitnil,omitempty" name:"InstanceName"`

	// <p>按业务系统 ID 过滤，支持模糊检索</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>按业务系统 ID 过滤</p>
	InstanceIds []*string `json:"InstanceIds,omitnil,omitempty" name:"InstanceIds"`

	// <p>是否查询官方 Demo 业务系统（0=非 Demo 业务系统，1=Demo 业务系统，默认为0）</p>
	DemoInstanceFlag *int64 `json:"DemoInstanceFlag,omitnil,omitempty" name:"DemoInstanceFlag"`

	// <p>是否查询全地域业务系统（0=不查询全地域，1=查询全地域，默认为0）</p>
	AllRegionsFlag *int64 `json:"AllRegionsFlag,omitnil,omitempty" name:"AllRegionsFlag"`

	// <p>页码，从1开始</p><p>单位：页</p>
	PageIndex *int64 `json:"PageIndex,omitnil,omitempty" name:"PageIndex"`

	// <p>每页数量，默认20，最大100</p><p>单位：个</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// <p>搜索参数（OR 匹配 Name / InstanceKey）</p>
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`

	// <p>排序类型：ASC | DESC</p>
	OrderDirection *string `json:"OrderDirection,omitnil,omitempty" name:"OrderDirection"`

	// <p>排序字段：ServiceCount / TotalCount</p>
	OrderBy *string `json:"OrderBy,omitnil,omitempty" name:"OrderBy"`
}

func (r *DescribeApmInstancesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeApmInstancesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Tags")
	delete(f, "InstanceName")
	delete(f, "InstanceId")
	delete(f, "InstanceIds")
	delete(f, "DemoInstanceFlag")
	delete(f, "AllRegionsFlag")
	delete(f, "PageIndex")
	delete(f, "PageSize")
	delete(f, "Keyword")
	delete(f, "OrderDirection")
	delete(f, "OrderBy")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeApmInstancesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeApmInstancesResponseParams struct {
	// <p>APM 业务系统列表</p>
	Instances []*ApmInstanceDetail `json:"Instances,omitnil,omitempty" name:"Instances"`

	// <p>总数</p><p>单位：个</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>页码，从1开始 </p><p>单位：页</p>
	PageIndex *int64 `json:"PageIndex,omitnil,omitempty" name:"PageIndex"`

	// <p>每页数量，默认20，最大100</p><p>单位：个</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeApmInstancesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeApmInstancesResponseParams `json:"Response"`
}

func (r *DescribeApmInstancesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeApmInstancesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeApmPrometheusRuleRequestParams struct {
	// 业务系统ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 按有效关联过滤，0 或不传表示不过滤
	AssociationId *int64 `json:"AssociationId,omitnil,omitempty" name:"AssociationId"`
}

type DescribeApmPrometheusRuleRequest struct {
	*tchttp.BaseRequest
	
	// 业务系统ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 按有效关联过滤，0 或不传表示不过滤
	AssociationId *int64 `json:"AssociationId,omitnil,omitempty" name:"AssociationId"`
}

func (r *DescribeApmPrometheusRuleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeApmPrometheusRuleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "AssociationId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeApmPrometheusRuleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeApmPrometheusRuleResponseParams struct {
	// 指标匹配规则
	ApmPrometheusRules []*ApmPrometheusRules `json:"ApmPrometheusRules,omitnil,omitempty" name:"ApmPrometheusRules"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeApmPrometheusRuleResponse struct {
	*tchttp.BaseResponse
	Response *DescribeApmPrometheusRuleResponseParams `json:"Response"`
}

func (r *DescribeApmPrometheusRuleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeApmPrometheusRuleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeApmSQLInjectionDetailRequestParams struct {
	// 业务系统 ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 限制
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 偏移量
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 秒级时间戳
	StartTime *int64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 秒级时间戳
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 排序
	OrderBy *OrderBy `json:"OrderBy,omitnil,omitempty" name:"OrderBy"`

	// 查询过滤条件
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 聚合维度
	GroupBy []*string `json:"GroupBy,omitnil,omitempty" name:"GroupBy"`

	// 指标列表
	Metrics []*QueryMetricItem `json:"Metrics,omitnil,omitempty" name:"Metrics"`
}

type DescribeApmSQLInjectionDetailRequest struct {
	*tchttp.BaseRequest
	
	// 业务系统 ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 限制
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 偏移量
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 秒级时间戳
	StartTime *int64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 秒级时间戳
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 排序
	OrderBy *OrderBy `json:"OrderBy,omitnil,omitempty" name:"OrderBy"`

	// 查询过滤条件
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 聚合维度
	GroupBy []*string `json:"GroupBy,omitnil,omitempty" name:"GroupBy"`

	// 指标列表
	Metrics []*QueryMetricItem `json:"Metrics,omitnil,omitempty" name:"Metrics"`
}

func (r *DescribeApmSQLInjectionDetailRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeApmSQLInjectionDetailRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "OrderBy")
	delete(f, "Filters")
	delete(f, "GroupBy")
	delete(f, "Metrics")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeApmSQLInjectionDetailRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeApmSQLInjectionDetailResponseParams struct {
	// SQL相关维度信息
	Tags []*ApmTag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// 链路相关信息
	Records []*ApmMetricRecord `json:"Records,omitnil,omitempty" name:"Records"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeApmSQLInjectionDetailResponse struct {
	*tchttp.BaseResponse
	Response *DescribeApmSQLInjectionDetailResponseParams `json:"Response"`
}

func (r *DescribeApmSQLInjectionDetailResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeApmSQLInjectionDetailResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeApmSampleConfigRequestParams struct {
	// 业务系统ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 采样规则名
	SampleName *string `json:"SampleName,omitnil,omitempty" name:"SampleName"`
}

type DescribeApmSampleConfigRequest struct {
	*tchttp.BaseRequest
	
	// 业务系统ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 采样规则名
	SampleName *string `json:"SampleName,omitnil,omitempty" name:"SampleName"`
}

func (r *DescribeApmSampleConfigRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeApmSampleConfigRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "SampleName")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeApmSampleConfigRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeApmSampleConfigResponseParams struct {
	// 采样配置列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	ApmSampleConfigs []*ApmSampleConfig `json:"ApmSampleConfigs,omitnil,omitempty" name:"ApmSampleConfigs"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeApmSampleConfigResponse struct {
	*tchttp.BaseResponse
	Response *DescribeApmSampleConfigResponseParams `json:"Response"`
}

func (r *DescribeApmSampleConfigResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeApmSampleConfigResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeApmServiceMetricRequestParams struct {
	// 业务系统ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 应用名
	ServiceName *string `json:"ServiceName,omitnil,omitempty" name:"ServiceName"`

	// 应用ID
	ServiceID *string `json:"ServiceID,omitnil,omitempty" name:"ServiceID"`

	// 开始时间
	StartTime *int64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 结束时间
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 排序
	OrderBy *OrderBy `json:"OrderBy,omitnil,omitempty" name:"OrderBy"`

	// 是否demo模式
	Demo *bool `json:"Demo,omitnil,omitempty" name:"Demo"`

	// 应用状态筛选，可枚举的值为：health、warning、error。如果选中多个状态用逗号隔开，例如："warning,error"
	ServiceStatus *string `json:"ServiceStatus,omitnil,omitempty" name:"ServiceStatus"`

	// 标签列表
	Tags []*ApmTag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// 页码
	Page *int64 `json:"Page,omitnil,omitempty" name:"Page"`

	// 页大小
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// 过滤条件
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

type DescribeApmServiceMetricRequest struct {
	*tchttp.BaseRequest
	
	// 业务系统ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 应用名
	ServiceName *string `json:"ServiceName,omitnil,omitempty" name:"ServiceName"`

	// 应用ID
	ServiceID *string `json:"ServiceID,omitnil,omitempty" name:"ServiceID"`

	// 开始时间
	StartTime *int64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 结束时间
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 排序
	OrderBy *OrderBy `json:"OrderBy,omitnil,omitempty" name:"OrderBy"`

	// 是否demo模式
	Demo *bool `json:"Demo,omitnil,omitempty" name:"Demo"`

	// 应用状态筛选，可枚举的值为：health、warning、error。如果选中多个状态用逗号隔开，例如："warning,error"
	ServiceStatus *string `json:"ServiceStatus,omitnil,omitempty" name:"ServiceStatus"`

	// 标签列表
	Tags []*ApmTag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// 页码
	Page *int64 `json:"Page,omitnil,omitempty" name:"Page"`

	// 页大小
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// 过滤条件
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

func (r *DescribeApmServiceMetricRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeApmServiceMetricRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "ServiceName")
	delete(f, "ServiceID")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "OrderBy")
	delete(f, "Demo")
	delete(f, "ServiceStatus")
	delete(f, "Tags")
	delete(f, "Page")
	delete(f, "PageSize")
	delete(f, "Filters")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeApmServiceMetricRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeApmServiceMetricResponseParams struct {
	// 应用指标列表
	ServiceMetricList []*ApmServiceMetric `json:"ServiceMetricList,omitnil,omitempty" name:"ServiceMetricList"`

	// 符合筛选条件的应用数
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 警示异常应用数
	WarningErrorCount *int64 `json:"WarningErrorCount,omitnil,omitempty" name:"WarningErrorCount"`

	// 应用总数
	ApplicationCount *int64 `json:"ApplicationCount,omitnil,omitempty" name:"ApplicationCount"`

	// 页码
	Page *int64 `json:"Page,omitnil,omitempty" name:"Page"`

	// 页大小
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// 异常应用数
	ErrorCount *int64 `json:"ErrorCount,omitnil,omitempty" name:"ErrorCount"`

	// 警示应用数
	WarningCount *int64 `json:"WarningCount,omitnil,omitempty" name:"WarningCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeApmServiceMetricResponse struct {
	*tchttp.BaseResponse
	Response *DescribeApmServiceMetricResponseParams `json:"Response"`
}

func (r *DescribeApmServiceMetricResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeApmServiceMetricResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeApmVulnerabilityCountRequestParams struct {
	// APM业务系统ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// APM应用名称
	ServiceName *string `json:"ServiceName,omitnil,omitempty" name:"ServiceName"`

	// 秒级时间戳
	StartTime *int64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 秒级时间戳
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 查询的数据类型，攻击检测为“attack_detect”
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`
}

type DescribeApmVulnerabilityCountRequest struct {
	*tchttp.BaseRequest
	
	// APM业务系统ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// APM应用名称
	ServiceName *string `json:"ServiceName,omitnil,omitempty" name:"ServiceName"`

	// 秒级时间戳
	StartTime *int64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 秒级时间戳
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 查询的数据类型，攻击检测为“attack_detect”
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`
}

func (r *DescribeApmVulnerabilityCountRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeApmVulnerabilityCountRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "ServiceName")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "Type")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeApmVulnerabilityCountRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeApmVulnerabilityCountResponseParams struct {
	// 包含漏洞指标以及业务系统个数
	VulnerabilityList []*ApmMetricRecord `json:"VulnerabilityList,omitnil,omitempty" name:"VulnerabilityList"`

	// 总漏洞个数
	VulnerabilityCount *int64 `json:"VulnerabilityCount,omitnil,omitempty" name:"VulnerabilityCount"`

	// 严重漏洞个数
	ImportantVulnerabilityCount *int64 `json:"ImportantVulnerabilityCount,omitnil,omitempty" name:"ImportantVulnerabilityCount"`

	// 高危漏洞个数
	CriticalVulnerabilityCount *int64 `json:"CriticalVulnerabilityCount,omitnil,omitempty" name:"CriticalVulnerabilityCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeApmVulnerabilityCountResponse struct {
	*tchttp.BaseResponse
	Response *DescribeApmVulnerabilityCountResponseParams `json:"Response"`
}

func (r *DescribeApmVulnerabilityCountResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeApmVulnerabilityCountResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeApmVulnerabilityDetailRequestParams struct {
	// 秒级时间戳
	StartTime *int64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 秒级时间戳
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// APM业务系统ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 条件过滤，必填service.name, instrumentation.name, version, vul.id
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

type DescribeApmVulnerabilityDetailRequest struct {
	*tchttp.BaseRequest
	
	// 秒级时间戳
	StartTime *int64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 秒级时间戳
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// APM业务系统ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 条件过滤，必填service.name, instrumentation.name, version, vul.id
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

func (r *DescribeApmVulnerabilityDetailRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeApmVulnerabilityDetailRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "InstanceId")
	delete(f, "Filters")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeApmVulnerabilityDetailRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeApmVulnerabilityDetailResponseParams struct {
	// 漏洞详情
	Tags []*ApmTag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// 漏洞相关业务系统列表
	ServiceInstanceList []*ApmVulnerabilityServiceDetail `json:"ServiceInstanceList,omitnil,omitempty" name:"ServiceInstanceList"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeApmVulnerabilityDetailResponse struct {
	*tchttp.BaseResponse
	Response *DescribeApmVulnerabilityDetailResponseParams `json:"Response"`
}

func (r *DescribeApmVulnerabilityDetailResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeApmVulnerabilityDetailResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeGeneralApmApplicationConfigRequestParams struct {
	// <p>应用名</p>
	ServiceName *string `json:"ServiceName,omitnil,omitempty" name:"ServiceName"`

	// <p>业务系统ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

type DescribeGeneralApmApplicationConfigRequest struct {
	*tchttp.BaseRequest
	
	// <p>应用名</p>
	ServiceName *string `json:"ServiceName,omitnil,omitempty" name:"ServiceName"`

	// <p>业务系统ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

func (r *DescribeGeneralApmApplicationConfigRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeGeneralApmApplicationConfigRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ServiceName")
	delete(f, "InstanceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeGeneralApmApplicationConfigRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeGeneralApmApplicationConfigResponseParams struct {
	// <p>应用配置项</p>
	ApmApplicationConfigView *ApmApplicationConfigView `json:"ApmApplicationConfigView,omitnil,omitempty" name:"ApmApplicationConfigView"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeGeneralApmApplicationConfigResponse struct {
	*tchttp.BaseResponse
	Response *DescribeGeneralApmApplicationConfigResponseParams `json:"Response"`
}

func (r *DescribeGeneralApmApplicationConfigResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeGeneralApmApplicationConfigResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeGeneralMetricDataRequestParams struct {
	// 需要查询的指标名称，不可自定义输入，[详情请见。](https://cloud.tencent.com/document/product/248/101681)
	Metrics []*string `json:"Metrics,omitnil,omitempty" name:"Metrics"`

	// 业务系统 ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 视图名称，不可自定义输入。[详情请见。](https://cloud.tencent.com/document/product/248/101681)
	ViewName *string `json:"ViewName,omitnil,omitempty" name:"ViewName"`

	// 要过滤的维度信息，不同视图有对应的指标维度，[详情请见。](https://cloud.tencent.com/document/product/248/101681)
	Filters []*GeneralFilter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 聚合维度，不同视图有对应的指标维度，[详情请见。](https://cloud.tencent.com/document/product/248/101681)
	GroupBy []*string `json:"GroupBy,omitnil,omitempty" name:"GroupBy"`

	// 起始时间的时间戳，支持查询30天内的指标数据。（单位：秒）
	StartTime *int64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 结束时间的时间戳，支持查询30天内的指标数据。（单位：秒）
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 是否按固定时间跨度聚合，填入1及大于1的值按1处理，不填按0处理。
	// - 填入0，则计算开始时间到截止时间的指标数据。
	// - 填入1，则会按照开始时间到截止时间的时间跨度选择聚合粒度：
	//  - 时间跨度 (0,12) 小时，则按一分钟粒度聚合。
	//  - 时间跨度 [12,48] 小时，则按五分钟粒度聚合。
	//  - 时间跨度 (48, +∞) 小时，则按一小时粒度聚合。
	Period *int64 `json:"Period,omitnil,omitempty" name:"Period"`

	// 对查询指标进行排序：
	// Key 填写云 API 指标名称，[详情请见。](https://cloud.tencent.com/document/product/248/101681)
	// Value 填写排序方式：     
	// - asc：对查询指标进行升序排序
	// - desc：对查询指标进行降序排序
	OrderBy *OrderBy `json:"OrderBy,omitnil,omitempty" name:"OrderBy"`

	// 查询指标的限制条数，目前最多展示50条数据，PageSize取值为1-50，上送PageSize则根据PageSize的值展示限制条数。
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`
}

type DescribeGeneralMetricDataRequest struct {
	*tchttp.BaseRequest
	
	// 需要查询的指标名称，不可自定义输入，[详情请见。](https://cloud.tencent.com/document/product/248/101681)
	Metrics []*string `json:"Metrics,omitnil,omitempty" name:"Metrics"`

	// 业务系统 ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 视图名称，不可自定义输入。[详情请见。](https://cloud.tencent.com/document/product/248/101681)
	ViewName *string `json:"ViewName,omitnil,omitempty" name:"ViewName"`

	// 要过滤的维度信息，不同视图有对应的指标维度，[详情请见。](https://cloud.tencent.com/document/product/248/101681)
	Filters []*GeneralFilter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 聚合维度，不同视图有对应的指标维度，[详情请见。](https://cloud.tencent.com/document/product/248/101681)
	GroupBy []*string `json:"GroupBy,omitnil,omitempty" name:"GroupBy"`

	// 起始时间的时间戳，支持查询30天内的指标数据。（单位：秒）
	StartTime *int64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 结束时间的时间戳，支持查询30天内的指标数据。（单位：秒）
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 是否按固定时间跨度聚合，填入1及大于1的值按1处理，不填按0处理。
	// - 填入0，则计算开始时间到截止时间的指标数据。
	// - 填入1，则会按照开始时间到截止时间的时间跨度选择聚合粒度：
	//  - 时间跨度 (0,12) 小时，则按一分钟粒度聚合。
	//  - 时间跨度 [12,48] 小时，则按五分钟粒度聚合。
	//  - 时间跨度 (48, +∞) 小时，则按一小时粒度聚合。
	Period *int64 `json:"Period,omitnil,omitempty" name:"Period"`

	// 对查询指标进行排序：
	// Key 填写云 API 指标名称，[详情请见。](https://cloud.tencent.com/document/product/248/101681)
	// Value 填写排序方式：     
	// - asc：对查询指标进行升序排序
	// - desc：对查询指标进行降序排序
	OrderBy *OrderBy `json:"OrderBy,omitnil,omitempty" name:"OrderBy"`

	// 查询指标的限制条数，目前最多展示50条数据，PageSize取值为1-50，上送PageSize则根据PageSize的值展示限制条数。
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`
}

func (r *DescribeGeneralMetricDataRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeGeneralMetricDataRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Metrics")
	delete(f, "InstanceId")
	delete(f, "ViewName")
	delete(f, "Filters")
	delete(f, "GroupBy")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "Period")
	delete(f, "OrderBy")
	delete(f, "PageSize")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeGeneralMetricDataRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeGeneralMetricDataResponseParams struct {
	// 指标结果集
	Records []*Line `json:"Records,omitnil,omitempty" name:"Records"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeGeneralMetricDataResponse struct {
	*tchttp.BaseResponse
	Response *DescribeGeneralMetricDataResponseParams `json:"Response"`
}

func (r *DescribeGeneralMetricDataResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeGeneralMetricDataResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeGeneralOTSpanListRequestParams struct {
	// <p>业务系统 ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>Span 查询开始时间戳（单位：秒）</p>
	StartTime *int64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>Span 查询结束时间戳（单位：秒）</p>
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>通用过滤参数 支持的过滤key如service.name</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>排序<br>现支持的 Key 有：</p><ul><li>startTime(开始时间)</li><li>endTime(结束时间)</li><li>duration(响应时间)</li></ul><p>现支持的 Value 有：</p><ul><li>desc(降序排序)</li><li>asc(升序排序)</li></ul>
	OrderBy *OrderBy `json:"OrderBy,omitnil,omitempty" name:"OrderBy"`

	// <p>业务自身服务名，控制台用户请填写taw</p>
	BusinessName *string `json:"BusinessName,omitnil,omitempty" name:"BusinessName"`

	// <p>单页项目个数，默认为10000，合法取值范围为0～10000</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>分页</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`
}

type DescribeGeneralOTSpanListRequest struct {
	*tchttp.BaseRequest
	
	// <p>业务系统 ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>Span 查询开始时间戳（单位：秒）</p>
	StartTime *int64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>Span 查询结束时间戳（单位：秒）</p>
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>通用过滤参数 支持的过滤key如service.name</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>排序<br>现支持的 Key 有：</p><ul><li>startTime(开始时间)</li><li>endTime(结束时间)</li><li>duration(响应时间)</li></ul><p>现支持的 Value 有：</p><ul><li>desc(降序排序)</li><li>asc(升序排序)</li></ul>
	OrderBy *OrderBy `json:"OrderBy,omitnil,omitempty" name:"OrderBy"`

	// <p>业务自身服务名，控制台用户请填写taw</p>
	BusinessName *string `json:"BusinessName,omitnil,omitempty" name:"BusinessName"`

	// <p>单页项目个数，默认为10000，合法取值范围为0～10000</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>分页</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`
}

func (r *DescribeGeneralOTSpanListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeGeneralOTSpanListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "Filters")
	delete(f, "OrderBy")
	delete(f, "BusinessName")
	delete(f, "Limit")
	delete(f, "Offset")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeGeneralOTSpanListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeGeneralOTSpanListResponseParams struct {
	// <p>总数量</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>Spans字段中包含了链路数据的全部内容，由于数据经过了压缩，需要对结果进行如下三步转换，以还原始的文本。</p><ol><li>将Spans字段中的文本进行 Base64 解码，得到经过压缩后字节数组。</li><li>使用 gzip 对压缩后的字节数组进行解压，得到压缩前的字节数组。</li><li>使用 UTF-8 字符集，将压缩前的字节数组转换为文本。</li></ol>
	Spans *string `json:"Spans,omitnil,omitempty" name:"Spans"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeGeneralOTSpanListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeGeneralOTSpanListResponseParams `json:"Response"`
}

func (r *DescribeGeneralOTSpanListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeGeneralOTSpanListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeGeneralSpanListRequestParams struct {
	// <p>业务系统 ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>Span 查询开始时间戳（单位：秒）</p>
	StartTime *int64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>Span 查询结束时间戳（单位：秒）</p>
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>通用过滤参数 支持的过滤key如service.name</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>排序<br>现支持的 Key 有：</p><ul><li>startTime(开始时间)</li><li>endTime(结束时间)</li><li>duration(响应时间)</li></ul><p>现支持的 Value 有：</p><ul><li>desc(降序排序)</li><li>asc(升序排序)</li></ul>
	OrderBy *OrderBy `json:"OrderBy,omitnil,omitempty" name:"OrderBy"`

	// <p>业务自身服务名，控制台用户请填写taw</p>
	BusinessName *string `json:"BusinessName,omitnil,omitempty" name:"BusinessName"`

	// <p>单页项目个数，默认为1000，合法取值范围为1～1000</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>分页</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`
}

type DescribeGeneralSpanListRequest struct {
	*tchttp.BaseRequest
	
	// <p>业务系统 ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>Span 查询开始时间戳（单位：秒）</p>
	StartTime *int64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>Span 查询结束时间戳（单位：秒）</p>
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>通用过滤参数 支持的过滤key如service.name</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>排序<br>现支持的 Key 有：</p><ul><li>startTime(开始时间)</li><li>endTime(结束时间)</li><li>duration(响应时间)</li></ul><p>现支持的 Value 有：</p><ul><li>desc(降序排序)</li><li>asc(升序排序)</li></ul>
	OrderBy *OrderBy `json:"OrderBy,omitnil,omitempty" name:"OrderBy"`

	// <p>业务自身服务名，控制台用户请填写taw</p>
	BusinessName *string `json:"BusinessName,omitnil,omitempty" name:"BusinessName"`

	// <p>单页项目个数，默认为1000，合法取值范围为1～1000</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>分页</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`
}

func (r *DescribeGeneralSpanListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeGeneralSpanListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "Filters")
	delete(f, "OrderBy")
	delete(f, "BusinessName")
	delete(f, "Limit")
	delete(f, "Offset")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeGeneralSpanListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeGeneralSpanListResponseParams struct {
	// <p>总数量</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>Span 分页列表</p>
	Spans []*Span `json:"Spans,omitnil,omitempty" name:"Spans"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeGeneralSpanListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeGeneralSpanListResponseParams `json:"Response"`
}

func (r *DescribeGeneralSpanListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeGeneralSpanListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMetricRecordsRequestParams struct {
	// <p>业务系统 ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>指标列表</p>
	Metrics []*QueryMetricItem `json:"Metrics,omitnil,omitempty" name:"Metrics"`

	// <p>开始时间（单位为秒）</p>
	StartTime *uint64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>结束时间（单位为秒）</p>
	EndTime *uint64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>聚合维度</p>
	GroupBy []*string `json:"GroupBy,omitnil,omitempty" name:"GroupBy"`

	// <p>过滤条件</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>Or 过滤条件</p>
	OrFilters []*Filter `json:"OrFilters,omitnil,omitempty" name:"OrFilters"`

	// <p>排序<br>现支持的 Key 有：</p><ul><li>startTime(开始时间)</li><li>endTime(结束时间)</li><li>duration(响应时间)</li></ul><p>现支持的 Value 有：</p><ul><li>desc(降序排序)</li><li>asc(升序排序)</li></ul>
	OrderBy *OrderBy `json:"OrderBy,omitnil,omitempty" name:"OrderBy"`

	// <p>业务名称，控制台用户请填写taw。</p>
	BusinessName *string `json:"BusinessName,omitnil,omitempty" name:"BusinessName"`

	// <p>特殊处理查询结果</p>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>每页大小，默认为1000，合法取值范围为0~1000</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>分页起始点</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>页码</p>
	PageIndex *int64 `json:"PageIndex,omitnil,omitempty" name:"PageIndex"`

	// <p>页长</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// <p>应用Id</p>
	ServiceID *string `json:"ServiceID,omitnil,omitempty" name:"ServiceID"`
}

type DescribeMetricRecordsRequest struct {
	*tchttp.BaseRequest
	
	// <p>业务系统 ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>指标列表</p>
	Metrics []*QueryMetricItem `json:"Metrics,omitnil,omitempty" name:"Metrics"`

	// <p>开始时间（单位为秒）</p>
	StartTime *uint64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>结束时间（单位为秒）</p>
	EndTime *uint64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>聚合维度</p>
	GroupBy []*string `json:"GroupBy,omitnil,omitempty" name:"GroupBy"`

	// <p>过滤条件</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>Or 过滤条件</p>
	OrFilters []*Filter `json:"OrFilters,omitnil,omitempty" name:"OrFilters"`

	// <p>排序<br>现支持的 Key 有：</p><ul><li>startTime(开始时间)</li><li>endTime(结束时间)</li><li>duration(响应时间)</li></ul><p>现支持的 Value 有：</p><ul><li>desc(降序排序)</li><li>asc(升序排序)</li></ul>
	OrderBy *OrderBy `json:"OrderBy,omitnil,omitempty" name:"OrderBy"`

	// <p>业务名称，控制台用户请填写taw。</p>
	BusinessName *string `json:"BusinessName,omitnil,omitempty" name:"BusinessName"`

	// <p>特殊处理查询结果</p>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>每页大小，默认为1000，合法取值范围为0~1000</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>分页起始点</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>页码</p>
	PageIndex *int64 `json:"PageIndex,omitnil,omitempty" name:"PageIndex"`

	// <p>页长</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// <p>应用Id</p>
	ServiceID *string `json:"ServiceID,omitnil,omitempty" name:"ServiceID"`
}

func (r *DescribeMetricRecordsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMetricRecordsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "Metrics")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "GroupBy")
	delete(f, "Filters")
	delete(f, "OrFilters")
	delete(f, "OrderBy")
	delete(f, "BusinessName")
	delete(f, "Type")
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "PageIndex")
	delete(f, "PageSize")
	delete(f, "ServiceID")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMetricRecordsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMetricRecordsResponseParams struct {
	// <p>指标结果集</p>
	Records []*ApmMetricRecord `json:"Records,omitnil,omitempty" name:"Records"`

	// <p>查询指标结果集条数</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMetricRecordsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMetricRecordsResponseParams `json:"Response"`
}

func (r *DescribeMetricRecordsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMetricRecordsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeOPRAllVulCountRequestParams struct {
	// 秒级时间戳
	StartTime *int64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 秒级时间戳
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`
}

type DescribeOPRAllVulCountRequest struct {
	*tchttp.BaseRequest
	
	// 秒级时间戳
	StartTime *int64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 秒级时间戳
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`
}

func (r *DescribeOPRAllVulCountRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeOPRAllVulCountRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "StartTime")
	delete(f, "EndTime")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeOPRAllVulCountRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeOPRAllVulCountResponseParams struct {
	// 包含漏洞指标以及业务系统个数	
	VulnerabilityList []*ApmMetricRecord `json:"VulnerabilityList,omitnil,omitempty" name:"VulnerabilityList"`

	// 总漏洞个数
	VulnerabilityCount *int64 `json:"VulnerabilityCount,omitnil,omitempty" name:"VulnerabilityCount"`

	// 严重漏洞个数
	ImportantVulnerabilityCount *int64 `json:"ImportantVulnerabilityCount,omitnil,omitempty" name:"ImportantVulnerabilityCount"`

	// 高危漏洞个数
	CriticalVulnerabilityCount *int64 `json:"CriticalVulnerabilityCount,omitnil,omitempty" name:"CriticalVulnerabilityCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeOPRAllVulCountResponse struct {
	*tchttp.BaseResponse
	Response *DescribeOPRAllVulCountResponseParams `json:"Response"`
}

func (r *DescribeOPRAllVulCountResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeOPRAllVulCountResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRelatedServicesOnTraceRequestParams struct {
	// 业务系统 ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 查询开始时间
	StartTime *int64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 查询结束时间
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 应用名
	ServiceName *string `json:"ServiceName,omitnil,omitempty" name:"ServiceName"`

	// 是否为应用拓扑查询
	IsServiceTopology *bool `json:"IsServiceTopology,omitnil,omitempty" name:"IsServiceTopology"`
}

type DescribeRelatedServicesOnTraceRequest struct {
	*tchttp.BaseRequest
	
	// 业务系统 ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 查询开始时间
	StartTime *int64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 查询结束时间
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 应用名
	ServiceName *string `json:"ServiceName,omitnil,omitempty" name:"ServiceName"`

	// 是否为应用拓扑查询
	IsServiceTopology *bool `json:"IsServiceTopology,omitnil,omitempty" name:"IsServiceTopology"`
}

func (r *DescribeRelatedServicesOnTraceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRelatedServicesOnTraceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "ServiceName")
	delete(f, "IsServiceTopology")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeRelatedServicesOnTraceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRelatedServicesOnTraceResponseParams struct {
	// 查询的总链路数
	TotalTraces *int64 `json:"TotalTraces,omitnil,omitempty" name:"TotalTraces"`

	// 查询到的应用的数量
	TotalServices *int64 `json:"TotalServices,omitnil,omitempty" name:"TotalServices"`

	// 挑选的链路数量
	SelectedTraces *int64 `json:"SelectedTraces,omitnil,omitempty" name:"SelectedTraces"`

	// 相关的服务/应用名列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	ServiceRelations []*ServiceRelation `json:"ServiceRelations,omitnil,omitempty" name:"ServiceRelations"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeRelatedServicesOnTraceResponse struct {
	*tchttp.BaseResponse
	Response *DescribeRelatedServicesOnTraceResponseParams `json:"Response"`
}

func (r *DescribeRelatedServicesOnTraceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRelatedServicesOnTraceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeServiceOverviewRequestParams struct {
	// 业务系统 ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 指标列表
	Metrics []*QueryMetricItem `json:"Metrics,omitnil,omitempty" name:"Metrics"`

	// 开始时间（单位：秒）
	StartTime *uint64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 结束时间（单位：秒）
	EndTime *uint64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 聚合维度
	GroupBy []*string `json:"GroupBy,omitnil,omitempty" name:"GroupBy"`

	// 过滤条件
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 排序方式
	// Value 填写：
	// - asc：对查询指标进行升序排序
	// - desc：对查询指标进行降序排序
	OrderBy *OrderBy `json:"OrderBy,omitnil,omitempty" name:"OrderBy"`

	// 每页大小
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 分页起始点
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`
}

type DescribeServiceOverviewRequest struct {
	*tchttp.BaseRequest
	
	// 业务系统 ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 指标列表
	Metrics []*QueryMetricItem `json:"Metrics,omitnil,omitempty" name:"Metrics"`

	// 开始时间（单位：秒）
	StartTime *uint64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 结束时间（单位：秒）
	EndTime *uint64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 聚合维度
	GroupBy []*string `json:"GroupBy,omitnil,omitempty" name:"GroupBy"`

	// 过滤条件
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 排序方式
	// Value 填写：
	// - asc：对查询指标进行升序排序
	// - desc：对查询指标进行降序排序
	OrderBy *OrderBy `json:"OrderBy,omitnil,omitempty" name:"OrderBy"`

	// 每页大小
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 分页起始点
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`
}

func (r *DescribeServiceOverviewRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeServiceOverviewRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "Metrics")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "GroupBy")
	delete(f, "Filters")
	delete(f, "OrderBy")
	delete(f, "Limit")
	delete(f, "Offset")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeServiceOverviewRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeServiceOverviewResponseParams struct {
	// 指标结果集
	Records []*ApmMetricRecord `json:"Records,omitnil,omitempty" name:"Records"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeServiceOverviewResponse struct {
	*tchttp.BaseResponse
	Response *DescribeServiceOverviewResponseParams `json:"Response"`
}

func (r *DescribeServiceOverviewResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeServiceOverviewResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSpanTreeByIDRequestParams struct {
	// <p>业务系统 ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>TraceID</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>Span查询开始时间戳（单位:秒）</p>
	StartTime *int64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>Span查询结束时间戳（单位:秒）</p>
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>代表请求的是否为完整瀑布图</p>
	IsFold *bool `json:"IsFold,omitnil,omitempty" name:"IsFold"`

	// <p>开启关键调用视图</p>
	EntrySpanSelected *bool `json:"EntrySpanSelected,omitnil,omitempty" name:"EntrySpanSelected"`

	// <p>关注的SpanId</p>
	FocusSpanId *string `json:"FocusSpanId,omitnil,omitempty" name:"FocusSpanId"`

	// <p>过滤视图的Tag列表</p>
	FilterViewTagKeyList []*string `json:"FilterViewTagKeyList,omitnil,omitempty" name:"FilterViewTagKeyList"`

	// <p>是否开启云资源关联</p>
	EnableResourceLink *bool `json:"EnableResourceLink,omitnil,omitempty" name:"EnableResourceLink"`

	// <p>字符串数组，tagstag里面的key</p>
	FilterTagKeys []*string `json:"FilterTagKeys,omitnil,omitempty" name:"FilterTagKeys"`
}

type DescribeSpanTreeByIDRequest struct {
	*tchttp.BaseRequest
	
	// <p>业务系统 ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>TraceID</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>Span查询开始时间戳（单位:秒）</p>
	StartTime *int64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>Span查询结束时间戳（单位:秒）</p>
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>代表请求的是否为完整瀑布图</p>
	IsFold *bool `json:"IsFold,omitnil,omitempty" name:"IsFold"`

	// <p>开启关键调用视图</p>
	EntrySpanSelected *bool `json:"EntrySpanSelected,omitnil,omitempty" name:"EntrySpanSelected"`

	// <p>关注的SpanId</p>
	FocusSpanId *string `json:"FocusSpanId,omitnil,omitempty" name:"FocusSpanId"`

	// <p>过滤视图的Tag列表</p>
	FilterViewTagKeyList []*string `json:"FilterViewTagKeyList,omitnil,omitempty" name:"FilterViewTagKeyList"`

	// <p>是否开启云资源关联</p>
	EnableResourceLink *bool `json:"EnableResourceLink,omitnil,omitempty" name:"EnableResourceLink"`

	// <p>字符串数组，tagstag里面的key</p>
	FilterTagKeys []*string `json:"FilterTagKeys,omitnil,omitempty" name:"FilterTagKeys"`
}

func (r *DescribeSpanTreeByIDRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSpanTreeByIDRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "Filters")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "IsFold")
	delete(f, "EntrySpanSelected")
	delete(f, "FocusSpanId")
	delete(f, "FilterViewTagKeyList")
	delete(f, "EnableResourceLink")
	delete(f, "FilterTagKeys")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeSpanTreeByIDRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSpanTreeByIDResponseParams struct {
	// <p>树形图</p>
	SpanTreeView *SpanTreeView `json:"SpanTreeView,omitnil,omitempty" name:"SpanTreeView"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeSpanTreeByIDResponse struct {
	*tchttp.BaseResponse
	Response *DescribeSpanTreeByIDResponseParams `json:"Response"`
}

func (r *DescribeSpanTreeByIDResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSpanTreeByIDResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTagValuesRequestParams struct {
	// 业务系统 ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 维度名
	TagKey *string `json:"TagKey,omitnil,omitempty" name:"TagKey"`

	// 开始时间（单位为秒）
	StartTime *int64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 结束时间（单位为秒）
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 过滤条件
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// Or 过滤条件
	OrFilters []*Filter `json:"OrFilters,omitnil,omitempty" name:"OrFilters"`

	// 使用类型
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`
}

type DescribeTagValuesRequest struct {
	*tchttp.BaseRequest
	
	// 业务系统 ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 维度名
	TagKey *string `json:"TagKey,omitnil,omitempty" name:"TagKey"`

	// 开始时间（单位为秒）
	StartTime *int64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 结束时间（单位为秒）
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 过滤条件
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// Or 过滤条件
	OrFilters []*Filter `json:"OrFilters,omitnil,omitempty" name:"OrFilters"`

	// 使用类型
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`
}

func (r *DescribeTagValuesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTagValuesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "TagKey")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "Filters")
	delete(f, "OrFilters")
	delete(f, "Type")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeTagValuesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTagValuesResponseParams struct {
	// 维度值列表
	Values []*string `json:"Values,omitnil,omitempty" name:"Values"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeTagValuesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeTagValuesResponseParams `json:"Response"`
}

func (r *DescribeTagValuesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTagValuesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTopologyNewRequestParams struct {
	// <p>业务系统 ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>查询开始时间</p>
	StartTime *int64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>查询结束时间</p>
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>应用名</p>
	ServiceName *string `json:"ServiceName,omitnil,omitempty" name:"ServiceName"`

	// <p>上游层级</p>
	UpLevel *int64 `json:"UpLevel,omitnil,omitempty" name:"UpLevel"`

	// <p>应用实例信息</p>
	ServiceInstance *string `json:"ServiceInstance,omitnil,omitempty" name:"ServiceInstance"`

	// <p>下游层级</p>
	DownLevel *int64 `json:"DownLevel,omitnil,omitempty" name:"DownLevel"`

	// <p>视角</p>
	View *string `json:"View,omitnil,omitempty" name:"View"`

	// <p>过滤器</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>表示Topic（MQ拓扑图用）</p>
	Topic *string `json:"Topic,omitnil,omitempty" name:"Topic"`

	// <p>视图筛选列表</p>
	Selectors *Selectors `json:"Selectors,omitnil,omitempty" name:"Selectors"`

	// <p>视图ID</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>TraceID</p>
	TraceID *string `json:"TraceID,omitnil,omitempty" name:"TraceID"`

	// <p>查询top5慢响应节点</p>
	IsSlowTopFive *bool `json:"IsSlowTopFive,omitnil,omitempty" name:"IsSlowTopFive"`

	// <p>是否获取资源层信息</p>
	GetResource *bool `json:"GetResource,omitnil,omitempty" name:"GetResource"`

	// <p>根据应用标签过滤</p>
	Tags []*ApmTag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>不显示的节点类型</p>
	Hidden *Selectors `json:"Hidden,omitnil,omitempty" name:"Hidden"`

	// <p>是否开启云资源关联</p>
	EnableResourceLink *bool `json:"EnableResourceLink,omitnil,omitempty" name:"EnableResourceLink"`
}

type DescribeTopologyNewRequest struct {
	*tchttp.BaseRequest
	
	// <p>业务系统 ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>查询开始时间</p>
	StartTime *int64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>查询结束时间</p>
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>应用名</p>
	ServiceName *string `json:"ServiceName,omitnil,omitempty" name:"ServiceName"`

	// <p>上游层级</p>
	UpLevel *int64 `json:"UpLevel,omitnil,omitempty" name:"UpLevel"`

	// <p>应用实例信息</p>
	ServiceInstance *string `json:"ServiceInstance,omitnil,omitempty" name:"ServiceInstance"`

	// <p>下游层级</p>
	DownLevel *int64 `json:"DownLevel,omitnil,omitempty" name:"DownLevel"`

	// <p>视角</p>
	View *string `json:"View,omitnil,omitempty" name:"View"`

	// <p>过滤器</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>表示Topic（MQ拓扑图用）</p>
	Topic *string `json:"Topic,omitnil,omitempty" name:"Topic"`

	// <p>视图筛选列表</p>
	Selectors *Selectors `json:"Selectors,omitnil,omitempty" name:"Selectors"`

	// <p>视图ID</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>TraceID</p>
	TraceID *string `json:"TraceID,omitnil,omitempty" name:"TraceID"`

	// <p>查询top5慢响应节点</p>
	IsSlowTopFive *bool `json:"IsSlowTopFive,omitnil,omitempty" name:"IsSlowTopFive"`

	// <p>是否获取资源层信息</p>
	GetResource *bool `json:"GetResource,omitnil,omitempty" name:"GetResource"`

	// <p>根据应用标签过滤</p>
	Tags []*ApmTag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>不显示的节点类型</p>
	Hidden *Selectors `json:"Hidden,omitnil,omitempty" name:"Hidden"`

	// <p>是否开启云资源关联</p>
	EnableResourceLink *bool `json:"EnableResourceLink,omitnil,omitempty" name:"EnableResourceLink"`
}

func (r *DescribeTopologyNewRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTopologyNewRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "ServiceName")
	delete(f, "UpLevel")
	delete(f, "ServiceInstance")
	delete(f, "DownLevel")
	delete(f, "View")
	delete(f, "Filters")
	delete(f, "Topic")
	delete(f, "Selectors")
	delete(f, "Id")
	delete(f, "TraceID")
	delete(f, "IsSlowTopFive")
	delete(f, "GetResource")
	delete(f, "Tags")
	delete(f, "Hidden")
	delete(f, "EnableResourceLink")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeTopologyNewRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTopologyNewResponseParams struct {
	// <p>节点集合</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Nodes []*TopologyNode `json:"Nodes,omitnil,omitempty" name:"Nodes"`

	// <p>边集合</p>
	Edges []*TopologyEdgeNew `json:"Edges,omitnil,omitempty" name:"Edges"`

	// <p>拓扑图是否有修改</p><p>枚举值：</p><ul><li>0： 拓扑图未修改</li><li>1： 拓扑图已修改</li></ul>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TopologyModifyFlag *int64 `json:"TopologyModifyFlag,omitnil,omitempty" name:"TopologyModifyFlag"`

	// <p>节点数量</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Selectors *SelectorView `json:"Selectors,omitnil,omitempty" name:"Selectors"`

	// <p>节点状态</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	OverviewStats *OverviewStats `json:"OverviewStats,omitnil,omitempty" name:"OverviewStats"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeTopologyNewResponse struct {
	*tchttp.BaseResponse
	Response *DescribeTopologyNewResponseParams `json:"Response"`
}

func (r *DescribeTopologyNewResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTopologyNewResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ErrorSpan struct {
	// <p>异常SpanId</p>
	SpanID *string `json:"SpanID,omitnil,omitempty" name:"SpanID"`

	// <p>异常信息</p>
	ErrorMessage *string `json:"ErrorMessage,omitnil,omitempty" name:"ErrorMessage"`
}

type ErrorSpanConf struct {
	// <p>错误类型匹配规则列表</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ErrorObjectPatterns []*string `json:"ErrorObjectPatterns,omitnil,omitempty" name:"ErrorObjectPatterns"`

	// <p>错误码匹配规则列表</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ErrorCodes []*string `json:"ErrorCodes,omitnil,omitempty" name:"ErrorCodes"`
}

type Filter struct {
	// <p>过滤方式（=, !=, in）</p>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>过滤维度名</p><p>详情参考实际接口字段描述</p>
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// <p>过滤值，in过滤方式用逗号分割多个值</p>
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

type GeneralFilter struct {
	// 过滤维度名
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 过滤值
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

type Instrument struct {
	// 组件名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 组件开关
	Enable *bool `json:"Enable,omitnil,omitempty" name:"Enable"`
}

type Line struct {
	// 指标名
	MetricName *string `json:"MetricName,omitnil,omitempty" name:"MetricName"`

	// 指标中文名
	MetricNameCN *string `json:"MetricNameCN,omitnil,omitempty" name:"MetricNameCN"`

	// 时间序列
	TimeSerial []*int64 `json:"TimeSerial,omitnil,omitempty" name:"TimeSerial"`

	// 数据序列
	DataSerial []*float64 `json:"DataSerial,omitnil,omitempty" name:"DataSerial"`

	// 维度列表
	Tags []*ApmTag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// 指标数据单位
	MetricUnit *string `json:"MetricUnit,omitnil,omitempty" name:"MetricUnit"`
}

// Predefined struct for user
type ModifyApmApplicationConfigRequestParams struct {
	// <p>业务系统 ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>应用名</p>
	ServiceName *string `json:"ServiceName,omitnil,omitempty" name:"ServiceName"`

	// <p>URL收敛开关,0 关 | 1 开</p>
	UrlConvergenceSwitch *int64 `json:"UrlConvergenceSwitch,omitnil,omitempty" name:"UrlConvergenceSwitch"`

	// <p>URL收敛阈值</p>
	UrlConvergenceThreshold *int64 `json:"UrlConvergenceThreshold,omitnil,omitempty" name:"UrlConvergenceThreshold"`

	// <p>异常过滤正则规则，逗号分隔</p>
	ExceptionFilter *string `json:"ExceptionFilter,omitnil,omitempty" name:"ExceptionFilter"`

	// <p>URL收敛正则规则，逗号分隔</p>
	UrlConvergence *string `json:"UrlConvergence,omitnil,omitempty" name:"UrlConvergence"`

	// <p>错误码过滤，逗号分隔</p>
	ErrorCodeFilter *string `json:"ErrorCodeFilter,omitnil,omitempty" name:"ErrorCodeFilter"`

	// <p>URL排除正则规则，逗号分隔</p>
	UrlExclude *string `json:"UrlExclude,omitnil,omitempty" name:"UrlExclude"`

	// <p>日志开关 0 关 1 开</p>
	IsRelatedLog *int64 `json:"IsRelatedLog,omitnil,omitempty" name:"IsRelatedLog"`

	// <p>日志地域</p>
	LogRegion *string `json:"LogRegion,omitnil,omitempty" name:"LogRegion"`

	// <p>日志主题ID</p>
	LogTopicID *string `json:"LogTopicID,omitnil,omitempty" name:"LogTopicID"`

	// <p>CLS 日志集 | ES 集群ID</p>
	LogSet *string `json:"LogSet,omitnil,omitempty" name:"LogSet"`

	// <p>日志来源 CLS | ES</p>
	LogSource *string `json:"LogSource,omitnil,omitempty" name:"LogSource"`

	// <p>需过滤的接口</p>
	IgnoreOperationName *string `json:"IgnoreOperationName,omitnil,omitempty" name:"IgnoreOperationName"`

	// <p>是否开启线程剖析</p>
	EnableSnapshot *bool `json:"EnableSnapshot,omitnil,omitempty" name:"EnableSnapshot"`

	// <p>线程剖析超时阈值</p>
	SnapshotTimeout *int64 `json:"SnapshotTimeout,omitnil,omitempty" name:"SnapshotTimeout"`

	// <p>是否开启agent</p>
	AgentEnable *bool `json:"AgentEnable,omitnil,omitempty" name:"AgentEnable"`

	// <p>是否开启链路压缩</p>
	TraceSquash *bool `json:"TraceSquash,omitnil,omitempty" name:"TraceSquash"`

	// <p>是否开启应用诊断的开关</p>
	EventEnable *bool `json:"EventEnable,omitnil,omitempty" name:"EventEnable"`

	// <p>组件列表</p>
	InstrumentList []*Instrument `json:"InstrumentList,omitnil,omitempty" name:"InstrumentList"`

	// <p>探针接口相关配置</p>
	AgentOperationConfigView *AgentOperationConfigView `json:"AgentOperationConfigView,omitnil,omitempty" name:"AgentOperationConfigView"`

	// <p>是否开启应用日志配置</p>
	EnableLogConfig *bool `json:"EnableLogConfig,omitnil,omitempty" name:"EnableLogConfig"`

	// <p>应用是否开启dashboard配置： false 关（与业务系统保持一致）/true 开（应用级配置）</p>
	EnableDashboardConfig *bool `json:"EnableDashboardConfig,omitnil,omitempty" name:"EnableDashboardConfig"`

	// <p>是否关联dashboard： 0 关 1 开</p>
	IsRelatedDashboard *int64 `json:"IsRelatedDashboard,omitnil,omitempty" name:"IsRelatedDashboard"`

	// <p>dashboard ID</p>
	DashboardTopicID *string `json:"DashboardTopicID,omitnil,omitempty" name:"DashboardTopicID"`

	// <p>CLS索引类型(0=全文索引，1=键值索引)</p>
	LogIndexType *int64 `json:"LogIndexType,omitnil,omitempty" name:"LogIndexType"`

	// <p>traceId的索引key: 当CLS索引类型为键值索引时生效</p>
	LogTraceIdKey *string `json:"LogTraceIdKey,omitnil,omitempty" name:"LogTraceIdKey"`

	// <p>是否开启应用安全配置</p>
	EnableSecurityConfig *bool `json:"EnableSecurityConfig,omitnil,omitempty" name:"EnableSecurityConfig"`

	// <p>是否开启SQL注入分析</p>
	IsSqlInjectionAnalysis *int64 `json:"IsSqlInjectionAnalysis,omitnil,omitempty" name:"IsSqlInjectionAnalysis"`

	// <p>是否开启组件漏洞检测</p>
	IsInstrumentationVulnerabilityScan *int64 `json:"IsInstrumentationVulnerabilityScan,omitnil,omitempty" name:"IsInstrumentationVulnerabilityScan"`

	// <p>是否开启远程命令检测</p>
	IsRemoteCommandExecutionAnalysis *int64 `json:"IsRemoteCommandExecutionAnalysis,omitnil,omitempty" name:"IsRemoteCommandExecutionAnalysis"`

	// <p>是否开启内存马检测</p>
	IsMemoryHijackingAnalysis *int64 `json:"IsMemoryHijackingAnalysis,omitnil,omitempty" name:"IsMemoryHijackingAnalysis"`

	// <p>是否开启删除任意文件检测（0-关闭，1-开启）</p>
	IsDeleteAnyFileAnalysis *int64 `json:"IsDeleteAnyFileAnalysis,omitnil,omitempty" name:"IsDeleteAnyFileAnalysis"`

	// <p>是否开启读取任意文件检测（0-关闭，1-开启）</p>
	IsReadAnyFileAnalysis *int64 `json:"IsReadAnyFileAnalysis,omitnil,omitempty" name:"IsReadAnyFileAnalysis"`

	// <p>是否开启上传任意文件检测（0-关闭，1-开启）</p>
	IsUploadAnyFileAnalysis *int64 `json:"IsUploadAnyFileAnalysis,omitnil,omitempty" name:"IsUploadAnyFileAnalysis"`

	// <p>是否开启包含任意文件检测（0-关闭，1-开启）</p>
	IsIncludeAnyFileAnalysis *int64 `json:"IsIncludeAnyFileAnalysis,omitnil,omitempty" name:"IsIncludeAnyFileAnalysis"`

	// <p>是否开启目录遍历检测（0-关闭，1-开启）</p>
	IsDirectoryTraversalAnalysis *int64 `json:"IsDirectoryTraversalAnalysis,omitnil,omitempty" name:"IsDirectoryTraversalAnalysis"`

	// <p>是否开启模板引擎注入检测（0-关闭，1-开启）</p>
	IsTemplateEngineInjectionAnalysis *int64 `json:"IsTemplateEngineInjectionAnalysis,omitnil,omitempty" name:"IsTemplateEngineInjectionAnalysis"`

	// <p>是否开启脚本引擎注入检测（0-关闭，1-开启）</p>
	IsScriptEngineInjectionAnalysis *int64 `json:"IsScriptEngineInjectionAnalysis,omitnil,omitempty" name:"IsScriptEngineInjectionAnalysis"`

	// <p>是否开启表达式注入检测（0-关闭，1-开启）</p>
	IsExpressionInjectionAnalysis *int64 `json:"IsExpressionInjectionAnalysis,omitnil,omitempty" name:"IsExpressionInjectionAnalysis"`

	// <p>是否开启JNDI注入检测（0-关闭，1-开启）</p>
	IsJNDIInjectionAnalysis *int64 `json:"IsJNDIInjectionAnalysis,omitnil,omitempty" name:"IsJNDIInjectionAnalysis"`

	// <p>是否开启JNI注入检测（0-关闭，1-开启）</p>
	IsJNIInjectionAnalysis *int64 `json:"IsJNIInjectionAnalysis,omitnil,omitempty" name:"IsJNIInjectionAnalysis"`

	// <p>是否开启Webshell后门检测（0-关闭，1-开启）</p>
	IsWebshellBackdoorAnalysis *int64 `json:"IsWebshellBackdoorAnalysis,omitnil,omitempty" name:"IsWebshellBackdoorAnalysis"`

	// <p>是否开启反序列化检测（0-关闭，1-开启）</p>
	IsDeserializationAnalysis *int64 `json:"IsDeserializationAnalysis,omitnil,omitempty" name:"IsDeserializationAnalysis"`

	// <p>接口自动收敛开关,0 关 | 1 开</p>
	UrlAutoConvergenceEnable *bool `json:"UrlAutoConvergenceEnable,omitnil,omitempty" name:"UrlAutoConvergenceEnable"`

	// <p>URL长分段收敛阈值</p>
	UrlLongSegmentThreshold *int64 `json:"UrlLongSegmentThreshold,omitnil,omitempty" name:"UrlLongSegmentThreshold"`

	// <p>URL数字分段收敛阈值</p>
	UrlNumberSegmentThreshold *int64 `json:"UrlNumberSegmentThreshold,omitnil,omitempty" name:"UrlNumberSegmentThreshold"`

	// <p>探针熔断内存阈值</p>
	DisableMemoryUsed *int64 `json:"DisableMemoryUsed,omitnil,omitempty" name:"DisableMemoryUsed"`

	// <p>探针熔断CPU阈值</p>
	DisableCpuUsed *int64 `json:"DisableCpuUsed,omitnil,omitempty" name:"DisableCpuUsed"`

	// <p>是否开启SQL参数获取</p>
	DbStatementParametersEnabled *bool `json:"DbStatementParametersEnabled,omitnil,omitempty" name:"DbStatementParametersEnabled"`

	// <p>慢SQL阈值</p>
	SlowSQLThresholds []*ApmTag `json:"SlowSQLThresholds,omitnil,omitempty" name:"SlowSQLThresholds"`

	// <p>是否开启脱敏规则</p>
	EnableDesensitizationRule *int64 `json:"EnableDesensitizationRule,omitnil,omitempty" name:"EnableDesensitizationRule"`

	// <p>脱敏规则</p>
	DesensitizationRule *string `json:"DesensitizationRule,omitnil,omitempty" name:"DesensitizationRule"`

	// <p>spanId的索引key: 当CLS索引类型为键值索引时生效</p>
	LogSpanIdKey *string `json:"LogSpanIdKey,omitnil,omitempty" name:"LogSpanIdKey"`

	// <p>自动性能剖析任务配置</p>
	AutoProfilingConfig *AutoProfilingConfig `json:"AutoProfilingConfig,omitnil,omitempty" name:"AutoProfilingConfig"`

	// <p>阈值配置开关。true 表示使用应用级阈值；false 表示使用业务系统级阈值</p>
	EnableThresholdConfig *bool `json:"EnableThresholdConfig,omitnil,omitempty" name:"EnableThresholdConfig"`

	// <p>错误率阈值（%），用于判断应用健康状态为&quot;红色&quot;</p>
	ErrRateThreshold *int64 `json:"ErrRateThreshold,omitnil,omitempty" name:"ErrRateThreshold"`

	// <p>响应时间预警阈值（ms），用于判断应用健康状态为&quot;黄色&quot;</p>
	ResponseDurationWarningThreshold *int64 `json:"ResponseDurationWarningThreshold,omitnil,omitempty" name:"ResponseDurationWarningThreshold"`

	// <p>是否使用探针默认熔断阈值</p>
	UseDefaultFuseConfig *bool `json:"UseDefaultFuseConfig,omitnil,omitempty" name:"UseDefaultFuseConfig"`

	// <p>是否开启探针头采样</p><p>（受限）</p>
	EnableHeadSampler *bool `json:"EnableHeadSampler,omitnil,omitempty" name:"EnableHeadSampler"`

	// <p>头采样类型</p><p>枚举值：</p><ul><li>parentbased_traceidratio： 跟随parent</li></ul><p>（受限）</p>
	HeadSamplerType *string `json:"HeadSamplerType,omitnil,omitempty" name:"HeadSamplerType"`

	// <p>采样率</p><p>取值范围：[0, 100]</p><p>默认值：100</p><p>（受限）</p>
	HeadSamplerArg *int64 `json:"HeadSamplerArg,omitnil,omitempty" name:"HeadSamplerArg"`

	// <p>是否为跨账号</p><p>枚举值：</p><ul><li>0： 否</li><li>1： 是</li></ul>
	CrossAccountStatus *int64 `json:"CrossAccountStatus,omitnil,omitempty" name:"CrossAccountStatus"`

	// <p>跨账号关联ID</p>
	CrossAccountPeerId *string `json:"CrossAccountPeerId,omitnil,omitempty" name:"CrossAccountPeerId"`

	// <p>应用级自定义 Span 状态开关</p>
	EnableSpanStatusConfig *bool `json:"EnableSpanStatusConfig,omitnil,omitempty" name:"EnableSpanStatusConfig"`

	// <p>自定义 Span 状态配置</p>
	SpanStatusConfig *SpanStatusConfig `json:"SpanStatusConfig,omitnil,omitempty" name:"SpanStatusConfig"`
}

type ModifyApmApplicationConfigRequest struct {
	*tchttp.BaseRequest
	
	// <p>业务系统 ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>应用名</p>
	ServiceName *string `json:"ServiceName,omitnil,omitempty" name:"ServiceName"`

	// <p>URL收敛开关,0 关 | 1 开</p>
	UrlConvergenceSwitch *int64 `json:"UrlConvergenceSwitch,omitnil,omitempty" name:"UrlConvergenceSwitch"`

	// <p>URL收敛阈值</p>
	UrlConvergenceThreshold *int64 `json:"UrlConvergenceThreshold,omitnil,omitempty" name:"UrlConvergenceThreshold"`

	// <p>异常过滤正则规则，逗号分隔</p>
	ExceptionFilter *string `json:"ExceptionFilter,omitnil,omitempty" name:"ExceptionFilter"`

	// <p>URL收敛正则规则，逗号分隔</p>
	UrlConvergence *string `json:"UrlConvergence,omitnil,omitempty" name:"UrlConvergence"`

	// <p>错误码过滤，逗号分隔</p>
	ErrorCodeFilter *string `json:"ErrorCodeFilter,omitnil,omitempty" name:"ErrorCodeFilter"`

	// <p>URL排除正则规则，逗号分隔</p>
	UrlExclude *string `json:"UrlExclude,omitnil,omitempty" name:"UrlExclude"`

	// <p>日志开关 0 关 1 开</p>
	IsRelatedLog *int64 `json:"IsRelatedLog,omitnil,omitempty" name:"IsRelatedLog"`

	// <p>日志地域</p>
	LogRegion *string `json:"LogRegion,omitnil,omitempty" name:"LogRegion"`

	// <p>日志主题ID</p>
	LogTopicID *string `json:"LogTopicID,omitnil,omitempty" name:"LogTopicID"`

	// <p>CLS 日志集 | ES 集群ID</p>
	LogSet *string `json:"LogSet,omitnil,omitempty" name:"LogSet"`

	// <p>日志来源 CLS | ES</p>
	LogSource *string `json:"LogSource,omitnil,omitempty" name:"LogSource"`

	// <p>需过滤的接口</p>
	IgnoreOperationName *string `json:"IgnoreOperationName,omitnil,omitempty" name:"IgnoreOperationName"`

	// <p>是否开启线程剖析</p>
	EnableSnapshot *bool `json:"EnableSnapshot,omitnil,omitempty" name:"EnableSnapshot"`

	// <p>线程剖析超时阈值</p>
	SnapshotTimeout *int64 `json:"SnapshotTimeout,omitnil,omitempty" name:"SnapshotTimeout"`

	// <p>是否开启agent</p>
	AgentEnable *bool `json:"AgentEnable,omitnil,omitempty" name:"AgentEnable"`

	// <p>是否开启链路压缩</p>
	TraceSquash *bool `json:"TraceSquash,omitnil,omitempty" name:"TraceSquash"`

	// <p>是否开启应用诊断的开关</p>
	EventEnable *bool `json:"EventEnable,omitnil,omitempty" name:"EventEnable"`

	// <p>组件列表</p>
	InstrumentList []*Instrument `json:"InstrumentList,omitnil,omitempty" name:"InstrumentList"`

	// <p>探针接口相关配置</p>
	AgentOperationConfigView *AgentOperationConfigView `json:"AgentOperationConfigView,omitnil,omitempty" name:"AgentOperationConfigView"`

	// <p>是否开启应用日志配置</p>
	EnableLogConfig *bool `json:"EnableLogConfig,omitnil,omitempty" name:"EnableLogConfig"`

	// <p>应用是否开启dashboard配置： false 关（与业务系统保持一致）/true 开（应用级配置）</p>
	EnableDashboardConfig *bool `json:"EnableDashboardConfig,omitnil,omitempty" name:"EnableDashboardConfig"`

	// <p>是否关联dashboard： 0 关 1 开</p>
	IsRelatedDashboard *int64 `json:"IsRelatedDashboard,omitnil,omitempty" name:"IsRelatedDashboard"`

	// <p>dashboard ID</p>
	DashboardTopicID *string `json:"DashboardTopicID,omitnil,omitempty" name:"DashboardTopicID"`

	// <p>CLS索引类型(0=全文索引，1=键值索引)</p>
	LogIndexType *int64 `json:"LogIndexType,omitnil,omitempty" name:"LogIndexType"`

	// <p>traceId的索引key: 当CLS索引类型为键值索引时生效</p>
	LogTraceIdKey *string `json:"LogTraceIdKey,omitnil,omitempty" name:"LogTraceIdKey"`

	// <p>是否开启应用安全配置</p>
	EnableSecurityConfig *bool `json:"EnableSecurityConfig,omitnil,omitempty" name:"EnableSecurityConfig"`

	// <p>是否开启SQL注入分析</p>
	IsSqlInjectionAnalysis *int64 `json:"IsSqlInjectionAnalysis,omitnil,omitempty" name:"IsSqlInjectionAnalysis"`

	// <p>是否开启组件漏洞检测</p>
	IsInstrumentationVulnerabilityScan *int64 `json:"IsInstrumentationVulnerabilityScan,omitnil,omitempty" name:"IsInstrumentationVulnerabilityScan"`

	// <p>是否开启远程命令检测</p>
	IsRemoteCommandExecutionAnalysis *int64 `json:"IsRemoteCommandExecutionAnalysis,omitnil,omitempty" name:"IsRemoteCommandExecutionAnalysis"`

	// <p>是否开启内存马检测</p>
	IsMemoryHijackingAnalysis *int64 `json:"IsMemoryHijackingAnalysis,omitnil,omitempty" name:"IsMemoryHijackingAnalysis"`

	// <p>是否开启删除任意文件检测（0-关闭，1-开启）</p>
	IsDeleteAnyFileAnalysis *int64 `json:"IsDeleteAnyFileAnalysis,omitnil,omitempty" name:"IsDeleteAnyFileAnalysis"`

	// <p>是否开启读取任意文件检测（0-关闭，1-开启）</p>
	IsReadAnyFileAnalysis *int64 `json:"IsReadAnyFileAnalysis,omitnil,omitempty" name:"IsReadAnyFileAnalysis"`

	// <p>是否开启上传任意文件检测（0-关闭，1-开启）</p>
	IsUploadAnyFileAnalysis *int64 `json:"IsUploadAnyFileAnalysis,omitnil,omitempty" name:"IsUploadAnyFileAnalysis"`

	// <p>是否开启包含任意文件检测（0-关闭，1-开启）</p>
	IsIncludeAnyFileAnalysis *int64 `json:"IsIncludeAnyFileAnalysis,omitnil,omitempty" name:"IsIncludeAnyFileAnalysis"`

	// <p>是否开启目录遍历检测（0-关闭，1-开启）</p>
	IsDirectoryTraversalAnalysis *int64 `json:"IsDirectoryTraversalAnalysis,omitnil,omitempty" name:"IsDirectoryTraversalAnalysis"`

	// <p>是否开启模板引擎注入检测（0-关闭，1-开启）</p>
	IsTemplateEngineInjectionAnalysis *int64 `json:"IsTemplateEngineInjectionAnalysis,omitnil,omitempty" name:"IsTemplateEngineInjectionAnalysis"`

	// <p>是否开启脚本引擎注入检测（0-关闭，1-开启）</p>
	IsScriptEngineInjectionAnalysis *int64 `json:"IsScriptEngineInjectionAnalysis,omitnil,omitempty" name:"IsScriptEngineInjectionAnalysis"`

	// <p>是否开启表达式注入检测（0-关闭，1-开启）</p>
	IsExpressionInjectionAnalysis *int64 `json:"IsExpressionInjectionAnalysis,omitnil,omitempty" name:"IsExpressionInjectionAnalysis"`

	// <p>是否开启JNDI注入检测（0-关闭，1-开启）</p>
	IsJNDIInjectionAnalysis *int64 `json:"IsJNDIInjectionAnalysis,omitnil,omitempty" name:"IsJNDIInjectionAnalysis"`

	// <p>是否开启JNI注入检测（0-关闭，1-开启）</p>
	IsJNIInjectionAnalysis *int64 `json:"IsJNIInjectionAnalysis,omitnil,omitempty" name:"IsJNIInjectionAnalysis"`

	// <p>是否开启Webshell后门检测（0-关闭，1-开启）</p>
	IsWebshellBackdoorAnalysis *int64 `json:"IsWebshellBackdoorAnalysis,omitnil,omitempty" name:"IsWebshellBackdoorAnalysis"`

	// <p>是否开启反序列化检测（0-关闭，1-开启）</p>
	IsDeserializationAnalysis *int64 `json:"IsDeserializationAnalysis,omitnil,omitempty" name:"IsDeserializationAnalysis"`

	// <p>接口自动收敛开关,0 关 | 1 开</p>
	UrlAutoConvergenceEnable *bool `json:"UrlAutoConvergenceEnable,omitnil,omitempty" name:"UrlAutoConvergenceEnable"`

	// <p>URL长分段收敛阈值</p>
	UrlLongSegmentThreshold *int64 `json:"UrlLongSegmentThreshold,omitnil,omitempty" name:"UrlLongSegmentThreshold"`

	// <p>URL数字分段收敛阈值</p>
	UrlNumberSegmentThreshold *int64 `json:"UrlNumberSegmentThreshold,omitnil,omitempty" name:"UrlNumberSegmentThreshold"`

	// <p>探针熔断内存阈值</p>
	DisableMemoryUsed *int64 `json:"DisableMemoryUsed,omitnil,omitempty" name:"DisableMemoryUsed"`

	// <p>探针熔断CPU阈值</p>
	DisableCpuUsed *int64 `json:"DisableCpuUsed,omitnil,omitempty" name:"DisableCpuUsed"`

	// <p>是否开启SQL参数获取</p>
	DbStatementParametersEnabled *bool `json:"DbStatementParametersEnabled,omitnil,omitempty" name:"DbStatementParametersEnabled"`

	// <p>慢SQL阈值</p>
	SlowSQLThresholds []*ApmTag `json:"SlowSQLThresholds,omitnil,omitempty" name:"SlowSQLThresholds"`

	// <p>是否开启脱敏规则</p>
	EnableDesensitizationRule *int64 `json:"EnableDesensitizationRule,omitnil,omitempty" name:"EnableDesensitizationRule"`

	// <p>脱敏规则</p>
	DesensitizationRule *string `json:"DesensitizationRule,omitnil,omitempty" name:"DesensitizationRule"`

	// <p>spanId的索引key: 当CLS索引类型为键值索引时生效</p>
	LogSpanIdKey *string `json:"LogSpanIdKey,omitnil,omitempty" name:"LogSpanIdKey"`

	// <p>自动性能剖析任务配置</p>
	AutoProfilingConfig *AutoProfilingConfig `json:"AutoProfilingConfig,omitnil,omitempty" name:"AutoProfilingConfig"`

	// <p>阈值配置开关。true 表示使用应用级阈值；false 表示使用业务系统级阈值</p>
	EnableThresholdConfig *bool `json:"EnableThresholdConfig,omitnil,omitempty" name:"EnableThresholdConfig"`

	// <p>错误率阈值（%），用于判断应用健康状态为&quot;红色&quot;</p>
	ErrRateThreshold *int64 `json:"ErrRateThreshold,omitnil,omitempty" name:"ErrRateThreshold"`

	// <p>响应时间预警阈值（ms），用于判断应用健康状态为&quot;黄色&quot;</p>
	ResponseDurationWarningThreshold *int64 `json:"ResponseDurationWarningThreshold,omitnil,omitempty" name:"ResponseDurationWarningThreshold"`

	// <p>是否使用探针默认熔断阈值</p>
	UseDefaultFuseConfig *bool `json:"UseDefaultFuseConfig,omitnil,omitempty" name:"UseDefaultFuseConfig"`

	// <p>是否开启探针头采样</p><p>（受限）</p>
	EnableHeadSampler *bool `json:"EnableHeadSampler,omitnil,omitempty" name:"EnableHeadSampler"`

	// <p>头采样类型</p><p>枚举值：</p><ul><li>parentbased_traceidratio： 跟随parent</li></ul><p>（受限）</p>
	HeadSamplerType *string `json:"HeadSamplerType,omitnil,omitempty" name:"HeadSamplerType"`

	// <p>采样率</p><p>取值范围：[0, 100]</p><p>默认值：100</p><p>（受限）</p>
	HeadSamplerArg *int64 `json:"HeadSamplerArg,omitnil,omitempty" name:"HeadSamplerArg"`

	// <p>是否为跨账号</p><p>枚举值：</p><ul><li>0： 否</li><li>1： 是</li></ul>
	CrossAccountStatus *int64 `json:"CrossAccountStatus,omitnil,omitempty" name:"CrossAccountStatus"`

	// <p>跨账号关联ID</p>
	CrossAccountPeerId *string `json:"CrossAccountPeerId,omitnil,omitempty" name:"CrossAccountPeerId"`

	// <p>应用级自定义 Span 状态开关</p>
	EnableSpanStatusConfig *bool `json:"EnableSpanStatusConfig,omitnil,omitempty" name:"EnableSpanStatusConfig"`

	// <p>自定义 Span 状态配置</p>
	SpanStatusConfig *SpanStatusConfig `json:"SpanStatusConfig,omitnil,omitempty" name:"SpanStatusConfig"`
}

func (r *ModifyApmApplicationConfigRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyApmApplicationConfigRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "ServiceName")
	delete(f, "UrlConvergenceSwitch")
	delete(f, "UrlConvergenceThreshold")
	delete(f, "ExceptionFilter")
	delete(f, "UrlConvergence")
	delete(f, "ErrorCodeFilter")
	delete(f, "UrlExclude")
	delete(f, "IsRelatedLog")
	delete(f, "LogRegion")
	delete(f, "LogTopicID")
	delete(f, "LogSet")
	delete(f, "LogSource")
	delete(f, "IgnoreOperationName")
	delete(f, "EnableSnapshot")
	delete(f, "SnapshotTimeout")
	delete(f, "AgentEnable")
	delete(f, "TraceSquash")
	delete(f, "EventEnable")
	delete(f, "InstrumentList")
	delete(f, "AgentOperationConfigView")
	delete(f, "EnableLogConfig")
	delete(f, "EnableDashboardConfig")
	delete(f, "IsRelatedDashboard")
	delete(f, "DashboardTopicID")
	delete(f, "LogIndexType")
	delete(f, "LogTraceIdKey")
	delete(f, "EnableSecurityConfig")
	delete(f, "IsSqlInjectionAnalysis")
	delete(f, "IsInstrumentationVulnerabilityScan")
	delete(f, "IsRemoteCommandExecutionAnalysis")
	delete(f, "IsMemoryHijackingAnalysis")
	delete(f, "IsDeleteAnyFileAnalysis")
	delete(f, "IsReadAnyFileAnalysis")
	delete(f, "IsUploadAnyFileAnalysis")
	delete(f, "IsIncludeAnyFileAnalysis")
	delete(f, "IsDirectoryTraversalAnalysis")
	delete(f, "IsTemplateEngineInjectionAnalysis")
	delete(f, "IsScriptEngineInjectionAnalysis")
	delete(f, "IsExpressionInjectionAnalysis")
	delete(f, "IsJNDIInjectionAnalysis")
	delete(f, "IsJNIInjectionAnalysis")
	delete(f, "IsWebshellBackdoorAnalysis")
	delete(f, "IsDeserializationAnalysis")
	delete(f, "UrlAutoConvergenceEnable")
	delete(f, "UrlLongSegmentThreshold")
	delete(f, "UrlNumberSegmentThreshold")
	delete(f, "DisableMemoryUsed")
	delete(f, "DisableCpuUsed")
	delete(f, "DbStatementParametersEnabled")
	delete(f, "SlowSQLThresholds")
	delete(f, "EnableDesensitizationRule")
	delete(f, "DesensitizationRule")
	delete(f, "LogSpanIdKey")
	delete(f, "AutoProfilingConfig")
	delete(f, "EnableThresholdConfig")
	delete(f, "ErrRateThreshold")
	delete(f, "ResponseDurationWarningThreshold")
	delete(f, "UseDefaultFuseConfig")
	delete(f, "EnableHeadSampler")
	delete(f, "HeadSamplerType")
	delete(f, "HeadSamplerArg")
	delete(f, "CrossAccountStatus")
	delete(f, "CrossAccountPeerId")
	delete(f, "EnableSpanStatusConfig")
	delete(f, "SpanStatusConfig")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyApmApplicationConfigRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyApmApplicationConfigResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyApmApplicationConfigResponse struct {
	*tchttp.BaseResponse
	Response *ModifyApmApplicationConfigResponseParams `json:"Response"`
}

func (r *ModifyApmApplicationConfigResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyApmApplicationConfigResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyApmAssociationRequestParams struct {
	// <p>关联的产品名，当前只支持Prometheus、CKafka</p>
	ProductName *string `json:"ProductName,omitnil,omitempty" name:"ProductName"`

	// <p>关联关系的状态：// 关联关系状态：1（启用）、2（不启用）</p>
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>业务系统ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>关联的产品实例ID</p>
	PeerId *string `json:"PeerId,omitnil,omitempty" name:"PeerId"`

	// <p>关联产品所在地域，如 TDEM 业务系统所在地域（例如 ap-shanghai）。该值写入关联记录，并决定 APM 回查该关联产品时请求的地域；为空时取公共参数 Region。ProductName 为 TDEM 时必填</p>
	PeerRegion *string `json:"PeerRegion,omitnil,omitempty" name:"PeerRegion"`

	// <p>CKafka消息主题</p>
	Topic *string `json:"Topic,omitnil,omitempty" name:"Topic"`

	// <p>Ckafka消息主题</p>
	MetricTopic *string `json:"MetricTopic,omitnil,omitempty" name:"MetricTopic"`
}

type ModifyApmAssociationRequest struct {
	*tchttp.BaseRequest
	
	// <p>关联的产品名，当前只支持Prometheus、CKafka</p>
	ProductName *string `json:"ProductName,omitnil,omitempty" name:"ProductName"`

	// <p>关联关系的状态：// 关联关系状态：1（启用）、2（不启用）</p>
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>业务系统ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>关联的产品实例ID</p>
	PeerId *string `json:"PeerId,omitnil,omitempty" name:"PeerId"`

	// <p>关联产品所在地域，如 TDEM 业务系统所在地域（例如 ap-shanghai）。该值写入关联记录，并决定 APM 回查该关联产品时请求的地域；为空时取公共参数 Region。ProductName 为 TDEM 时必填</p>
	PeerRegion *string `json:"PeerRegion,omitnil,omitempty" name:"PeerRegion"`

	// <p>CKafka消息主题</p>
	Topic *string `json:"Topic,omitnil,omitempty" name:"Topic"`

	// <p>Ckafka消息主题</p>
	MetricTopic *string `json:"MetricTopic,omitnil,omitempty" name:"MetricTopic"`
}

func (r *ModifyApmAssociationRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyApmAssociationRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ProductName")
	delete(f, "Status")
	delete(f, "InstanceId")
	delete(f, "PeerId")
	delete(f, "PeerRegion")
	delete(f, "Topic")
	delete(f, "MetricTopic")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyApmAssociationRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyApmAssociationResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyApmAssociationResponse struct {
	*tchttp.BaseResponse
	Response *ModifyApmAssociationResponseParams `json:"Response"`
}

func (r *ModifyApmAssociationResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyApmAssociationResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyApmInstanceRequestParams struct {
	// <p>业务系统 ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>业务系统名</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Tag 列表</p>
	Tags []*ApmTag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>业务系统描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>Trace 数据保存时长（单位：天）</p>
	TraceDuration *int64 `json:"TraceDuration,omitnil,omitempty" name:"TraceDuration"`

	// <p>是否开启计费</p>
	OpenBilling *bool `json:"OpenBilling,omitnil,omitempty" name:"OpenBilling"`

	// <p>业务系统上报额度</p>
	SpanDailyCounters *uint64 `json:"SpanDailyCounters,omitnil,omitempty" name:"SpanDailyCounters"`

	// <p>错误率警示线，当应用的平均错误率超出该阈值时，系统会给出异常提示。</p>
	ErrRateThreshold *int64 `json:"ErrRateThreshold,omitnil,omitempty" name:"ErrRateThreshold"`

	// <p>采样率（单位：%）</p>
	SampleRate *int64 `json:"SampleRate,omitnil,omitempty" name:"SampleRate"`

	// <p>是否开启错误采样（0=关, 1=开）</p>
	ErrorSample *int64 `json:"ErrorSample,omitnil,omitempty" name:"ErrorSample"`

	// <p>采样慢调用保存阈值（单位：ms）</p>
	SlowRequestSavedThreshold *int64 `json:"SlowRequestSavedThreshold,omitnil,omitempty" name:"SlowRequestSavedThreshold"`

	// <p>是否开启日志功能（0=关, 1=开）</p>
	IsRelatedLog *int64 `json:"IsRelatedLog,omitnil,omitempty" name:"IsRelatedLog"`

	// <p>日志地域，开启日志功能后才会生效</p>
	LogRegion *string `json:"LogRegion,omitnil,omitempty" name:"LogRegion"`

	// <p>CLS 日志主题 ID，开启日志功能后才会生效</p>
	LogTopicID *string `json:"LogTopicID,omitnil,omitempty" name:"LogTopicID"`

	// <p>日志集，开启日志功能后才会生效</p>
	LogSet *string `json:"LogSet,omitnil,omitempty" name:"LogSet"`

	// <p>日志源，开启日志功能后才会生效</p>
	LogSource *string `json:"LogSource,omitnil,omitempty" name:"LogSource"`

	// <p>用户自定义展示标签列表</p>
	CustomShowTags []*string `json:"CustomShowTags,omitnil,omitempty" name:"CustomShowTags"`

	// <p>修改计费模式（1为预付费，0为按量付费）</p>
	PayMode *int64 `json:"PayMode,omitnil,omitempty" name:"PayMode"`

	// <p>响应时间警示线</p>
	ResponseDurationWarningThreshold *int64 `json:"ResponseDurationWarningThreshold,omitnil,omitempty" name:"ResponseDurationWarningThreshold"`

	// <p>是否免费（0=付费版；1=TSF 受限免费版；2=免费版），默认0</p>
	Free *int64 `json:"Free,omitnil,omitempty" name:"Free"`

	// <p>是否关联 Dashboard（0=关,1=开）</p>
	IsRelatedDashboard *int64 `json:"IsRelatedDashboard,omitnil,omitempty" name:"IsRelatedDashboard"`

	// <p>关联的 Dashboard ID，开启关联 Dashboard 后才会生效</p>
	DashboardTopicID *string `json:"DashboardTopicID,omitnil,omitempty" name:"DashboardTopicID"`

	// <p>是否开启 SQL 注入检测（0=关,1=开）</p>
	IsSqlInjectionAnalysis *int64 `json:"IsSqlInjectionAnalysis,omitnil,omitempty" name:"IsSqlInjectionAnalysis"`

	// <p>是否开启组件漏洞检测（0=关,1=开）</p>
	IsInstrumentationVulnerabilityScan *int64 `json:"IsInstrumentationVulnerabilityScan,omitnil,omitempty" name:"IsInstrumentationVulnerabilityScan"`

	// <p>是否开启远程命令攻击检测</p>
	IsRemoteCommandExecutionAnalysis *int64 `json:"IsRemoteCommandExecutionAnalysis,omitnil,omitempty" name:"IsRemoteCommandExecutionAnalysis"`

	// <p>是否开启内存马检测</p>
	IsMemoryHijackingAnalysis *int64 `json:"IsMemoryHijackingAnalysis,omitnil,omitempty" name:"IsMemoryHijackingAnalysis"`

	// <p>CLS索引类型(0=全文索引，1=键值索引)</p>
	LogIndexType *int64 `json:"LogIndexType,omitnil,omitempty" name:"LogIndexType"`

	// <p>traceId的索引key: 当CLS索引类型为键值索引时生效</p>
	LogTraceIdKey *string `json:"LogTraceIdKey,omitnil,omitempty" name:"LogTraceIdKey"`

	// <p>是否开启删除任意文件检测（0-关闭，1-开启）</p>
	IsDeleteAnyFileAnalysis *int64 `json:"IsDeleteAnyFileAnalysis,omitnil,omitempty" name:"IsDeleteAnyFileAnalysis"`

	// <p>是否开启读取任意文件检测（0-关闭，1-开启）</p>
	IsReadAnyFileAnalysis *int64 `json:"IsReadAnyFileAnalysis,omitnil,omitempty" name:"IsReadAnyFileAnalysis"`

	// <p>是否开启上传任意文件检测（0-关闭，1-开启）</p>
	IsUploadAnyFileAnalysis *int64 `json:"IsUploadAnyFileAnalysis,omitnil,omitempty" name:"IsUploadAnyFileAnalysis"`

	// <p>是否开启包含任意文件检测（0-关闭，1-开启）</p>
	IsIncludeAnyFileAnalysis *int64 `json:"IsIncludeAnyFileAnalysis,omitnil,omitempty" name:"IsIncludeAnyFileAnalysis"`

	// <p>是否开启目录遍历检测（0-关闭，1-开启）</p>
	IsDirectoryTraversalAnalysis *int64 `json:"IsDirectoryTraversalAnalysis,omitnil,omitempty" name:"IsDirectoryTraversalAnalysis"`

	// <p>是否开启模板引擎注入检测（0-关闭，1-开启）</p>
	IsTemplateEngineInjectionAnalysis *int64 `json:"IsTemplateEngineInjectionAnalysis,omitnil,omitempty" name:"IsTemplateEngineInjectionAnalysis"`

	// <p>是否开启脚本引擎注入检测（0-关闭，1-开启）</p>
	IsScriptEngineInjectionAnalysis *int64 `json:"IsScriptEngineInjectionAnalysis,omitnil,omitempty" name:"IsScriptEngineInjectionAnalysis"`

	// <p>是否开启表达式注入检测（0-关闭，1-开启）</p>
	IsExpressionInjectionAnalysis *int64 `json:"IsExpressionInjectionAnalysis,omitnil,omitempty" name:"IsExpressionInjectionAnalysis"`

	// <p>是否开启JNDI注入检测（0-关闭，1-开启）</p>
	IsJNDIInjectionAnalysis *int64 `json:"IsJNDIInjectionAnalysis,omitnil,omitempty" name:"IsJNDIInjectionAnalysis"`

	// <p>是否开启JNI注入检测（0-关闭，1-开启）</p>
	IsJNIInjectionAnalysis *int64 `json:"IsJNIInjectionAnalysis,omitnil,omitempty" name:"IsJNIInjectionAnalysis"`

	// <p>是否开启Webshell后门检测（0-关闭，1-开启）</p>
	IsWebshellBackdoorAnalysis *int64 `json:"IsWebshellBackdoorAnalysis,omitnil,omitempty" name:"IsWebshellBackdoorAnalysis"`

	// <p>是否开启反序列化检测（0-关闭，1-开启）</p>
	IsDeserializationAnalysis *int64 `json:"IsDeserializationAnalysis,omitnil,omitempty" name:"IsDeserializationAnalysis"`

	// <p>URL长分段收敛阈值</p>
	UrlLongSegmentThreshold *int64 `json:"UrlLongSegmentThreshold,omitnil,omitempty" name:"UrlLongSegmentThreshold"`

	// <p>URL数字分段收敛阈值</p>
	UrlNumberSegmentThreshold *int64 `json:"UrlNumberSegmentThreshold,omitnil,omitempty" name:"UrlNumberSegmentThreshold"`

	// <p>spanId的索引key: 当CLS索引类型为键值索引时生效</p>
	LogSpanIdKey *string `json:"LogSpanIdKey,omitnil,omitempty" name:"LogSpanIdKey"`

	// <p>是否开启探针头采样</p><p>（受限）</p>
	EnableHeadSampler *bool `json:"EnableHeadSampler,omitnil,omitempty" name:"EnableHeadSampler"`

	// <p>头采类型</p><p>枚举值：</p><ul><li>parentbased_traceidratio： 默认</li></ul><p>（受限）</p>
	HeadSamplerType *string `json:"HeadSamplerType,omitnil,omitempty" name:"HeadSamplerType"`

	// <p>头采采样率</p><p>取值范围：[0, 100]</p><p>（受限）</p>
	HeadSamplerArg *int64 `json:"HeadSamplerArg,omitnil,omitempty" name:"HeadSamplerArg"`

	// <p>是否禁用 AI 能力</p><p>单位：无</p>
	DisableAiAbility *int64 `json:"DisableAiAbility,omitnil,omitempty" name:"DisableAiAbility"`

	// <p>是否为跨账号</p><p>枚举值：</p><ul><li>0： 否</li><li>1： 是</li></ul>
	CrossAccountStatus *int64 `json:"CrossAccountStatus,omitnil,omitempty" name:"CrossAccountStatus"`

	// <p>跨账号关联ID</p>
	CrossAccountPeerId *string `json:"CrossAccountPeerId,omitnil,omitempty" name:"CrossAccountPeerId"`

	// <p>是否开启Token 展示安全保护</p><p>单位：0：不开启，1：开启</p><p>默认值：0</p>
	TokenDisplayProtection *int64 `json:"TokenDisplayProtection,omitnil,omitempty" name:"TokenDisplayProtection"`

	// <p>自定义 Span 状态配置</p>
	SpanStatusConfig *SpanStatusConfig `json:"SpanStatusConfig,omitnil,omitempty" name:"SpanStatusConfig"`
}

type ModifyApmInstanceRequest struct {
	*tchttp.BaseRequest
	
	// <p>业务系统 ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>业务系统名</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Tag 列表</p>
	Tags []*ApmTag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>业务系统描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>Trace 数据保存时长（单位：天）</p>
	TraceDuration *int64 `json:"TraceDuration,omitnil,omitempty" name:"TraceDuration"`

	// <p>是否开启计费</p>
	OpenBilling *bool `json:"OpenBilling,omitnil,omitempty" name:"OpenBilling"`

	// <p>业务系统上报额度</p>
	SpanDailyCounters *uint64 `json:"SpanDailyCounters,omitnil,omitempty" name:"SpanDailyCounters"`

	// <p>错误率警示线，当应用的平均错误率超出该阈值时，系统会给出异常提示。</p>
	ErrRateThreshold *int64 `json:"ErrRateThreshold,omitnil,omitempty" name:"ErrRateThreshold"`

	// <p>采样率（单位：%）</p>
	SampleRate *int64 `json:"SampleRate,omitnil,omitempty" name:"SampleRate"`

	// <p>是否开启错误采样（0=关, 1=开）</p>
	ErrorSample *int64 `json:"ErrorSample,omitnil,omitempty" name:"ErrorSample"`

	// <p>采样慢调用保存阈值（单位：ms）</p>
	SlowRequestSavedThreshold *int64 `json:"SlowRequestSavedThreshold,omitnil,omitempty" name:"SlowRequestSavedThreshold"`

	// <p>是否开启日志功能（0=关, 1=开）</p>
	IsRelatedLog *int64 `json:"IsRelatedLog,omitnil,omitempty" name:"IsRelatedLog"`

	// <p>日志地域，开启日志功能后才会生效</p>
	LogRegion *string `json:"LogRegion,omitnil,omitempty" name:"LogRegion"`

	// <p>CLS 日志主题 ID，开启日志功能后才会生效</p>
	LogTopicID *string `json:"LogTopicID,omitnil,omitempty" name:"LogTopicID"`

	// <p>日志集，开启日志功能后才会生效</p>
	LogSet *string `json:"LogSet,omitnil,omitempty" name:"LogSet"`

	// <p>日志源，开启日志功能后才会生效</p>
	LogSource *string `json:"LogSource,omitnil,omitempty" name:"LogSource"`

	// <p>用户自定义展示标签列表</p>
	CustomShowTags []*string `json:"CustomShowTags,omitnil,omitempty" name:"CustomShowTags"`

	// <p>修改计费模式（1为预付费，0为按量付费）</p>
	PayMode *int64 `json:"PayMode,omitnil,omitempty" name:"PayMode"`

	// <p>响应时间警示线</p>
	ResponseDurationWarningThreshold *int64 `json:"ResponseDurationWarningThreshold,omitnil,omitempty" name:"ResponseDurationWarningThreshold"`

	// <p>是否免费（0=付费版；1=TSF 受限免费版；2=免费版），默认0</p>
	Free *int64 `json:"Free,omitnil,omitempty" name:"Free"`

	// <p>是否关联 Dashboard（0=关,1=开）</p>
	IsRelatedDashboard *int64 `json:"IsRelatedDashboard,omitnil,omitempty" name:"IsRelatedDashboard"`

	// <p>关联的 Dashboard ID，开启关联 Dashboard 后才会生效</p>
	DashboardTopicID *string `json:"DashboardTopicID,omitnil,omitempty" name:"DashboardTopicID"`

	// <p>是否开启 SQL 注入检测（0=关,1=开）</p>
	IsSqlInjectionAnalysis *int64 `json:"IsSqlInjectionAnalysis,omitnil,omitempty" name:"IsSqlInjectionAnalysis"`

	// <p>是否开启组件漏洞检测（0=关,1=开）</p>
	IsInstrumentationVulnerabilityScan *int64 `json:"IsInstrumentationVulnerabilityScan,omitnil,omitempty" name:"IsInstrumentationVulnerabilityScan"`

	// <p>是否开启远程命令攻击检测</p>
	IsRemoteCommandExecutionAnalysis *int64 `json:"IsRemoteCommandExecutionAnalysis,omitnil,omitempty" name:"IsRemoteCommandExecutionAnalysis"`

	// <p>是否开启内存马检测</p>
	IsMemoryHijackingAnalysis *int64 `json:"IsMemoryHijackingAnalysis,omitnil,omitempty" name:"IsMemoryHijackingAnalysis"`

	// <p>CLS索引类型(0=全文索引，1=键值索引)</p>
	LogIndexType *int64 `json:"LogIndexType,omitnil,omitempty" name:"LogIndexType"`

	// <p>traceId的索引key: 当CLS索引类型为键值索引时生效</p>
	LogTraceIdKey *string `json:"LogTraceIdKey,omitnil,omitempty" name:"LogTraceIdKey"`

	// <p>是否开启删除任意文件检测（0-关闭，1-开启）</p>
	IsDeleteAnyFileAnalysis *int64 `json:"IsDeleteAnyFileAnalysis,omitnil,omitempty" name:"IsDeleteAnyFileAnalysis"`

	// <p>是否开启读取任意文件检测（0-关闭，1-开启）</p>
	IsReadAnyFileAnalysis *int64 `json:"IsReadAnyFileAnalysis,omitnil,omitempty" name:"IsReadAnyFileAnalysis"`

	// <p>是否开启上传任意文件检测（0-关闭，1-开启）</p>
	IsUploadAnyFileAnalysis *int64 `json:"IsUploadAnyFileAnalysis,omitnil,omitempty" name:"IsUploadAnyFileAnalysis"`

	// <p>是否开启包含任意文件检测（0-关闭，1-开启）</p>
	IsIncludeAnyFileAnalysis *int64 `json:"IsIncludeAnyFileAnalysis,omitnil,omitempty" name:"IsIncludeAnyFileAnalysis"`

	// <p>是否开启目录遍历检测（0-关闭，1-开启）</p>
	IsDirectoryTraversalAnalysis *int64 `json:"IsDirectoryTraversalAnalysis,omitnil,omitempty" name:"IsDirectoryTraversalAnalysis"`

	// <p>是否开启模板引擎注入检测（0-关闭，1-开启）</p>
	IsTemplateEngineInjectionAnalysis *int64 `json:"IsTemplateEngineInjectionAnalysis,omitnil,omitempty" name:"IsTemplateEngineInjectionAnalysis"`

	// <p>是否开启脚本引擎注入检测（0-关闭，1-开启）</p>
	IsScriptEngineInjectionAnalysis *int64 `json:"IsScriptEngineInjectionAnalysis,omitnil,omitempty" name:"IsScriptEngineInjectionAnalysis"`

	// <p>是否开启表达式注入检测（0-关闭，1-开启）</p>
	IsExpressionInjectionAnalysis *int64 `json:"IsExpressionInjectionAnalysis,omitnil,omitempty" name:"IsExpressionInjectionAnalysis"`

	// <p>是否开启JNDI注入检测（0-关闭，1-开启）</p>
	IsJNDIInjectionAnalysis *int64 `json:"IsJNDIInjectionAnalysis,omitnil,omitempty" name:"IsJNDIInjectionAnalysis"`

	// <p>是否开启JNI注入检测（0-关闭，1-开启）</p>
	IsJNIInjectionAnalysis *int64 `json:"IsJNIInjectionAnalysis,omitnil,omitempty" name:"IsJNIInjectionAnalysis"`

	// <p>是否开启Webshell后门检测（0-关闭，1-开启）</p>
	IsWebshellBackdoorAnalysis *int64 `json:"IsWebshellBackdoorAnalysis,omitnil,omitempty" name:"IsWebshellBackdoorAnalysis"`

	// <p>是否开启反序列化检测（0-关闭，1-开启）</p>
	IsDeserializationAnalysis *int64 `json:"IsDeserializationAnalysis,omitnil,omitempty" name:"IsDeserializationAnalysis"`

	// <p>URL长分段收敛阈值</p>
	UrlLongSegmentThreshold *int64 `json:"UrlLongSegmentThreshold,omitnil,omitempty" name:"UrlLongSegmentThreshold"`

	// <p>URL数字分段收敛阈值</p>
	UrlNumberSegmentThreshold *int64 `json:"UrlNumberSegmentThreshold,omitnil,omitempty" name:"UrlNumberSegmentThreshold"`

	// <p>spanId的索引key: 当CLS索引类型为键值索引时生效</p>
	LogSpanIdKey *string `json:"LogSpanIdKey,omitnil,omitempty" name:"LogSpanIdKey"`

	// <p>是否开启探针头采样</p><p>（受限）</p>
	EnableHeadSampler *bool `json:"EnableHeadSampler,omitnil,omitempty" name:"EnableHeadSampler"`

	// <p>头采类型</p><p>枚举值：</p><ul><li>parentbased_traceidratio： 默认</li></ul><p>（受限）</p>
	HeadSamplerType *string `json:"HeadSamplerType,omitnil,omitempty" name:"HeadSamplerType"`

	// <p>头采采样率</p><p>取值范围：[0, 100]</p><p>（受限）</p>
	HeadSamplerArg *int64 `json:"HeadSamplerArg,omitnil,omitempty" name:"HeadSamplerArg"`

	// <p>是否禁用 AI 能力</p><p>单位：无</p>
	DisableAiAbility *int64 `json:"DisableAiAbility,omitnil,omitempty" name:"DisableAiAbility"`

	// <p>是否为跨账号</p><p>枚举值：</p><ul><li>0： 否</li><li>1： 是</li></ul>
	CrossAccountStatus *int64 `json:"CrossAccountStatus,omitnil,omitempty" name:"CrossAccountStatus"`

	// <p>跨账号关联ID</p>
	CrossAccountPeerId *string `json:"CrossAccountPeerId,omitnil,omitempty" name:"CrossAccountPeerId"`

	// <p>是否开启Token 展示安全保护</p><p>单位：0：不开启，1：开启</p><p>默认值：0</p>
	TokenDisplayProtection *int64 `json:"TokenDisplayProtection,omitnil,omitempty" name:"TokenDisplayProtection"`

	// <p>自定义 Span 状态配置</p>
	SpanStatusConfig *SpanStatusConfig `json:"SpanStatusConfig,omitnil,omitempty" name:"SpanStatusConfig"`
}

func (r *ModifyApmInstanceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyApmInstanceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "Name")
	delete(f, "Tags")
	delete(f, "Description")
	delete(f, "TraceDuration")
	delete(f, "OpenBilling")
	delete(f, "SpanDailyCounters")
	delete(f, "ErrRateThreshold")
	delete(f, "SampleRate")
	delete(f, "ErrorSample")
	delete(f, "SlowRequestSavedThreshold")
	delete(f, "IsRelatedLog")
	delete(f, "LogRegion")
	delete(f, "LogTopicID")
	delete(f, "LogSet")
	delete(f, "LogSource")
	delete(f, "CustomShowTags")
	delete(f, "PayMode")
	delete(f, "ResponseDurationWarningThreshold")
	delete(f, "Free")
	delete(f, "IsRelatedDashboard")
	delete(f, "DashboardTopicID")
	delete(f, "IsSqlInjectionAnalysis")
	delete(f, "IsInstrumentationVulnerabilityScan")
	delete(f, "IsRemoteCommandExecutionAnalysis")
	delete(f, "IsMemoryHijackingAnalysis")
	delete(f, "LogIndexType")
	delete(f, "LogTraceIdKey")
	delete(f, "IsDeleteAnyFileAnalysis")
	delete(f, "IsReadAnyFileAnalysis")
	delete(f, "IsUploadAnyFileAnalysis")
	delete(f, "IsIncludeAnyFileAnalysis")
	delete(f, "IsDirectoryTraversalAnalysis")
	delete(f, "IsTemplateEngineInjectionAnalysis")
	delete(f, "IsScriptEngineInjectionAnalysis")
	delete(f, "IsExpressionInjectionAnalysis")
	delete(f, "IsJNDIInjectionAnalysis")
	delete(f, "IsJNIInjectionAnalysis")
	delete(f, "IsWebshellBackdoorAnalysis")
	delete(f, "IsDeserializationAnalysis")
	delete(f, "UrlLongSegmentThreshold")
	delete(f, "UrlNumberSegmentThreshold")
	delete(f, "LogSpanIdKey")
	delete(f, "EnableHeadSampler")
	delete(f, "HeadSamplerType")
	delete(f, "HeadSamplerArg")
	delete(f, "DisableAiAbility")
	delete(f, "CrossAccountStatus")
	delete(f, "CrossAccountPeerId")
	delete(f, "TokenDisplayProtection")
	delete(f, "SpanStatusConfig")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyApmInstanceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyApmInstanceResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyApmInstanceResponse struct {
	*tchttp.BaseResponse
	Response *ModifyApmInstanceResponseParams `json:"Response"`
}

func (r *ModifyApmInstanceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyApmInstanceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyApmPrometheusRuleRequestParams struct {
	// <p>规则ID</p>
	Id *int64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>业务系统ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>所要修改的规则名</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>规则状态：1(启用)、2（不启用）、3（删除）</p>
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>规则生效的应用。生效于全部应用就传空（这个如果不修改也要传旧的规则）</p>
	ServiceName *string `json:"ServiceName,omitnil,omitempty" name:"ServiceName"`

	// <p>匹配类型：0精准匹配，1前缀匹配，2后缀匹配（这个如果不修改也要传旧的规则）</p>
	MetricMatchType *int64 `json:"MetricMatchType,omitnil,omitempty" name:"MetricMatchType"`

	// <p>客户定义的命中指标名规则。</p>
	MetricNameRule *string `json:"MetricNameRule,omitnil,omitempty" name:"MetricNameRule"`

	// <p>是否追加资源属性</p>
	AppendResourceAttributes *bool `json:"AppendResourceAttributes,omitnil,omitempty" name:"AppendResourceAttributes"`

	// 修改归属目标 ID，0 或不传表示不改变原归属
	AssociationId *int64 `json:"AssociationId,omitnil,omitempty" name:"AssociationId"`
}

type ModifyApmPrometheusRuleRequest struct {
	*tchttp.BaseRequest
	
	// <p>规则ID</p>
	Id *int64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>业务系统ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>所要修改的规则名</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>规则状态：1(启用)、2（不启用）、3（删除）</p>
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>规则生效的应用。生效于全部应用就传空（这个如果不修改也要传旧的规则）</p>
	ServiceName *string `json:"ServiceName,omitnil,omitempty" name:"ServiceName"`

	// <p>匹配类型：0精准匹配，1前缀匹配，2后缀匹配（这个如果不修改也要传旧的规则）</p>
	MetricMatchType *int64 `json:"MetricMatchType,omitnil,omitempty" name:"MetricMatchType"`

	// <p>客户定义的命中指标名规则。</p>
	MetricNameRule *string `json:"MetricNameRule,omitnil,omitempty" name:"MetricNameRule"`

	// <p>是否追加资源属性</p>
	AppendResourceAttributes *bool `json:"AppendResourceAttributes,omitnil,omitempty" name:"AppendResourceAttributes"`

	// 修改归属目标 ID，0 或不传表示不改变原归属
	AssociationId *int64 `json:"AssociationId,omitnil,omitempty" name:"AssociationId"`
}

func (r *ModifyApmPrometheusRuleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyApmPrometheusRuleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Id")
	delete(f, "InstanceId")
	delete(f, "Name")
	delete(f, "Status")
	delete(f, "ServiceName")
	delete(f, "MetricMatchType")
	delete(f, "MetricNameRule")
	delete(f, "AppendResourceAttributes")
	delete(f, "AssociationId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyApmPrometheusRuleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyApmPrometheusRuleResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyApmPrometheusRuleResponse struct {
	*tchttp.BaseResponse
	Response *ModifyApmPrometheusRuleResponseParams `json:"Response"`
}

func (r *ModifyApmPrometheusRuleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyApmPrometheusRuleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyApmSampleConfigRequestParams struct {
	// 业务系统ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 采样规则名
	SampleName *string `json:"SampleName,omitnil,omitempty" name:"SampleName"`

	// 采样率
	SampleRate *int64 `json:"SampleRate,omitnil,omitempty" name:"SampleRate"`

	// 应用名，生效于所有应用则填空
	ServiceName *string `json:"ServiceName,omitnil,omitempty" name:"ServiceName"`

	// 接口名
	OperationName *string `json:"OperationName,omitnil,omitempty" name:"OperationName"`

	// 采样tag
	Tags []*APMKVItem `json:"Tags,omitnil,omitempty" name:"Tags"`

	// 采样开关 0关 1开 2删除
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 配置Id
	Id *int64 `json:"Id,omitnil,omitempty" name:"Id"`

	// 0=精确匹配（默认）；1=前缀匹配；2=后缀匹配
	OperationType *int64 `json:"OperationType,omitnil,omitempty" name:"OperationType"`
}

type ModifyApmSampleConfigRequest struct {
	*tchttp.BaseRequest
	
	// 业务系统ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 采样规则名
	SampleName *string `json:"SampleName,omitnil,omitempty" name:"SampleName"`

	// 采样率
	SampleRate *int64 `json:"SampleRate,omitnil,omitempty" name:"SampleRate"`

	// 应用名，生效于所有应用则填空
	ServiceName *string `json:"ServiceName,omitnil,omitempty" name:"ServiceName"`

	// 接口名
	OperationName *string `json:"OperationName,omitnil,omitempty" name:"OperationName"`

	// 采样tag
	Tags []*APMKVItem `json:"Tags,omitnil,omitempty" name:"Tags"`

	// 采样开关 0关 1开 2删除
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 配置Id
	Id *int64 `json:"Id,omitnil,omitempty" name:"Id"`

	// 0=精确匹配（默认）；1=前缀匹配；2=后缀匹配
	OperationType *int64 `json:"OperationType,omitnil,omitempty" name:"OperationType"`
}

func (r *ModifyApmSampleConfigRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyApmSampleConfigRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "SampleName")
	delete(f, "SampleRate")
	delete(f, "ServiceName")
	delete(f, "OperationName")
	delete(f, "Tags")
	delete(f, "Status")
	delete(f, "Id")
	delete(f, "OperationType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyApmSampleConfigRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyApmSampleConfigResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyApmSampleConfigResponse struct {
	*tchttp.BaseResponse
	Response *ModifyApmSampleConfigResponseParams `json:"Response"`
}

func (r *ModifyApmSampleConfigResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyApmSampleConfigResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyApmServiceRequestParams struct {
	// <p>应用ID</p>
	ServiceID *string `json:"ServiceID,omitnil,omitempty" name:"ServiceID"`

	// <p>应用描述</p>
	ServiceDescription *string `json:"ServiceDescription,omitnil,omitempty" name:"ServiceDescription"`

	// <p>标签列表</p>
	Tags []*ApmTag `json:"Tags,omitnil,omitempty" name:"Tags"`
}

type ModifyApmServiceRequest struct {
	*tchttp.BaseRequest
	
	// <p>应用ID</p>
	ServiceID *string `json:"ServiceID,omitnil,omitempty" name:"ServiceID"`

	// <p>应用描述</p>
	ServiceDescription *string `json:"ServiceDescription,omitnil,omitempty" name:"ServiceDescription"`

	// <p>标签列表</p>
	Tags []*ApmTag `json:"Tags,omitnil,omitempty" name:"Tags"`
}

func (r *ModifyApmServiceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyApmServiceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ServiceID")
	delete(f, "ServiceDescription")
	delete(f, "Tags")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyApmServiceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyApmServiceResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyApmServiceResponse struct {
	*tchttp.BaseResponse
	Response *ModifyApmServiceResponseParams `json:"Response"`
}

func (r *ModifyApmServiceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyApmServiceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyGeneralApmApplicationConfigRequestParams struct {
	// 业务系统Id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 需要修改的字段key value分别指定字段名、字段值
	// [具体字段请见](https://cloud.tencent.com/document/product/248/111241)
	Tags []*ApmTag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// 需要修改配置的应用列表名称	
	ServiceNames []*string `json:"ServiceNames,omitnil,omitempty" name:"ServiceNames"`
}

type ModifyGeneralApmApplicationConfigRequest struct {
	*tchttp.BaseRequest
	
	// 业务系统Id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 需要修改的字段key value分别指定字段名、字段值
	// [具体字段请见](https://cloud.tencent.com/document/product/248/111241)
	Tags []*ApmTag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// 需要修改配置的应用列表名称	
	ServiceNames []*string `json:"ServiceNames,omitnil,omitempty" name:"ServiceNames"`
}

func (r *ModifyGeneralApmApplicationConfigRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyGeneralApmApplicationConfigRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "Tags")
	delete(f, "ServiceNames")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyGeneralApmApplicationConfigRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyGeneralApmApplicationConfigResponseParams struct {
	// 返回值描述
	Message *string `json:"Message,omitnil,omitempty" name:"Message"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyGeneralApmApplicationConfigResponse struct {
	*tchttp.BaseResponse
	Response *ModifyGeneralApmApplicationConfigResponseParams `json:"Response"`
}

func (r *ModifyGeneralApmApplicationConfigResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyGeneralApmApplicationConfigResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type OpenApmPaidVersionRequestParams struct {

}

type OpenApmPaidVersionRequest struct {
	*tchttp.BaseRequest
	
}

func (r *OpenApmPaidVersionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *OpenApmPaidVersionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "OpenApmPaidVersionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type OpenApmPaidVersionResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type OpenApmPaidVersionResponse struct {
	*tchttp.BaseResponse
	Response *OpenApmPaidVersionResponseParams `json:"Response"`
}

func (r *OpenApmPaidVersionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *OpenApmPaidVersionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type OrderBy struct {
	// 需要排序的字段，现支持 startTIme, endTime, duration
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// asc 顺序排序 / desc 倒序排序
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

type OverviewStats struct {
	// 应用节点状态
	ServiceStats *TopologyNodeStats `json:"ServiceStats,omitnil,omitempty" name:"ServiceStats"`

	// 数据库节点状态
	DatabaseStats *TopologyNodeStats `json:"DatabaseStats,omitnil,omitempty" name:"DatabaseStats"`

	// 消息队列节点状态
	MQStats *TopologyNodeStats `json:"MQStats,omitnil,omitempty" name:"MQStats"`

	// 节点总数
	TotalNodes *int64 `json:"TotalNodes,omitnil,omitempty" name:"TotalNodes"`

	// 健康节点总数
	HealthyNodes *int64 `json:"HealthyNodes,omitnil,omitempty" name:"HealthyNodes"`

	// 警告节点总数
	WarningNodes *int64 `json:"WarningNodes,omitnil,omitempty" name:"WarningNodes"`

	// 错误节点总数
	ErrorNodes *int64 `json:"ErrorNodes,omitnil,omitempty" name:"ErrorNodes"`
}

type Position struct {
	// 节点位置横坐标
	// 注意：此字段可能返回 null，表示取不到有效值。
	X *float64 `json:"X,omitnil,omitempty" name:"X"`

	// 节点位置纵坐标
	// 注意：此字段可能返回 null，表示取不到有效值。
	Y *float64 `json:"Y,omitnil,omitempty" name:"Y"`
}

type QueryMetricItem struct {
	// <p>指标名</p>
	MetricName *string `json:"MetricName,omitnil,omitempty" name:"MetricName"`

	// <p>同比，现支持 CompareByYesterday (与昨天相比)和CompareByLastWeek (与上周相比)</p>
	Compares []*string `json:"Compares,omitnil,omitempty" name:"Compares"`

	// <p>同比，已弃用，不建议使用</p>
	Compare *string `json:"Compare,omitnil,omitempty" name:"Compare"`
}

type Resource struct {
	// 资源类型
	// 注意：此字段可能返回 null，表示取不到有效值。
	Type []*string `json:"Type,omitnil,omitempty" name:"Type"`

	// tke资源层信息
	TKEMeta []*TkeMeta `json:"TKEMeta,omitnil,omitempty" name:"TKEMeta"`

	// cvm资源信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	CVMMeta []*CVMMeta `json:"CVMMeta,omitnil,omitempty" name:"CVMMeta"`
}

type SelectorView struct {
	// 组件数量
	// 注意：此字段可能返回 null，表示取不到有效值。
	Component *ComponentTopologyView `json:"Component,omitnil,omitempty" name:"Component"`
}

type Selectors struct {
	// <p>组件勾选情况</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Component []*string `json:"Component,omitnil,omitempty" name:"Component"`
}

type Series struct {
	// 耗时列表信息
	Data []*int64 `json:"Data,omitnil,omitempty" name:"Data"`

	// 描述
	Stack *string `json:"Stack,omitnil,omitempty" name:"Stack"`

	// 字段名
	// 注意：此字段可能返回 null，表示取不到有效值。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`
}

type ServiceDetail struct {
	// <p>应用ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ServiceID *string `json:"ServiceID,omitnil,omitempty" name:"ServiceID"`

	// <p>业务系统ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	InstanceKey *string `json:"InstanceKey,omitnil,omitempty" name:"InstanceKey"`

	// <p>用户appid</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	//
	// Deprecated: AppID is deprecated.
	AppID *int64 `json:"AppID,omitnil,omitempty" name:"AppID"`

	// <p>主账号uin</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	//
	// Deprecated: CreateUIN is deprecated.
	CreateUIN *string `json:"CreateUIN,omitnil,omitempty" name:"CreateUIN"`

	// <p>应用名</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ServiceName *string `json:"ServiceName,omitnil,omitempty" name:"ServiceName"`

	// <p>应用描述</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ServiceDescription *string `json:"ServiceDescription,omitnil,omitempty" name:"ServiceDescription"`

	// <p>地域</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// <p>标签</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Tags []*ApmTag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>业务系统名称</p>
	InstanceName *string `json:"InstanceName,omitnil,omitempty" name:"InstanceName"`

	// <p>阈值配置开关。true 表示使用应用级阈值；false 表示使用业务系统级阈值</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	EnableThresholdConfig *bool `json:"EnableThresholdConfig,omitnil,omitempty" name:"EnableThresholdConfig"`

	// <p>错误率阈值（%），用于判断应用健康状态为&quot;红色&quot;</p><p>单位：%</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ErrRateThreshold *int64 `json:"ErrRateThreshold,omitnil,omitempty" name:"ErrRateThreshold"`

	// <p>响应时间预警阈值（ms），用于判断应用健康状态为&quot;黄色&quot;</p><p>单位：ms</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ResponseDurationWarningThreshold *int64 `json:"ResponseDurationWarningThreshold,omitnil,omitempty" name:"ResponseDurationWarningThreshold"`

	// <p>用户appid</p>
	AppId *string `json:"AppId,omitnil,omitempty" name:"AppId"`

	// <p>主账号uin</p>
	CreateUin *string `json:"CreateUin,omitnil,omitempty" name:"CreateUin"`
}

type ServiceRelation struct {
	// 应用名
	ServiceName *string `json:"ServiceName,omitnil,omitempty" name:"ServiceName"`

	// 上游应用集合
	UpstreamServices []*string `json:"UpstreamServices,omitnil,omitempty" name:"UpstreamServices"`

	// 下游应用集合
	DownstreamServices []*string `json:"DownstreamServices,omitnil,omitempty" name:"DownstreamServices"`
}

type Span struct {
	// Trace ID
	TraceID *string `json:"TraceID,omitnil,omitempty" name:"TraceID"`

	// 日志
	Logs []*SpanLog `json:"Logs,omitnil,omitempty" name:"Logs"`

	// 标签
	Tags []*SpanTag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// 上报应用服务信息
	Process *SpanProcess `json:"Process,omitnil,omitempty" name:"Process"`

	// 产生时间戳(毫秒)
	Timestamp *int64 `json:"Timestamp,omitnil,omitempty" name:"Timestamp"`

	// Span 名称
	OperationName *string `json:"OperationName,omitnil,omitempty" name:"OperationName"`

	// 关联关系
	References []*SpanReference `json:"References,omitnil,omitempty" name:"References"`

	// 产生时间戳(微秒)
	StartTime *int64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 持续耗时(微妙)
	Duration *int64 `json:"Duration,omitnil,omitempty" name:"Duration"`

	// Span ID
	SpanID *string `json:"SpanID,omitnil,omitempty" name:"SpanID"`

	// 产生时间戳(毫秒)
	StartTimeMillis *int64 `json:"StartTimeMillis,omitnil,omitempty" name:"StartTimeMillis"`

	// Parent Span ID
	ParentSpanID *string `json:"ParentSpanID,omitnil,omitempty" name:"ParentSpanID"`
}

type SpanLog struct {
	// 日志时间戳
	Timestamp *int64 `json:"Timestamp,omitnil,omitempty" name:"Timestamp"`

	// 标签
	Fields []*SpanTag `json:"Fields,omitnil,omitempty" name:"Fields"`
}

type SpanProcess struct {
	// 应用服务名称
	ServiceName *string `json:"ServiceName,omitnil,omitempty" name:"ServiceName"`

	// Tags 标签数组
	Tags []*SpanTag `json:"Tags,omitnil,omitempty" name:"Tags"`
}

type SpanReference struct {
	// 关联关系类型
	RefType *string `json:"RefType,omitnil,omitempty" name:"RefType"`

	// Span ID
	SpanID *string `json:"SpanID,omitnil,omitempty" name:"SpanID"`

	// Trace ID
	TraceID *string `json:"TraceID,omitnil,omitempty" name:"TraceID"`
}

type SpanStatusConfig struct {
	// <p>标记为错误规则组</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	MarkAsError *ErrorSpanConf `json:"MarkAsError,omitnil,omitempty" name:"MarkAsError"`

	// <p>标记为正常规则组</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	MarkAsOk *ErrorSpanConf `json:"MarkAsOk,omitnil,omitempty" name:"MarkAsOk"`
}

type SpanTag struct {
	// 标签类型
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 标签Key
	// 注意：此字段可能返回 null，表示取不到有效值。
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 标签值
	// 注意：此字段可能返回 null，表示取不到有效值。
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

type SpanTreeView struct {
	// 树结构json串
	TreeData *string `json:"TreeData,omitnil,omitempty" name:"TreeData"`

	// 列表
	ChartData *ChartData `json:"ChartData,omitnil,omitempty" name:"ChartData"`

	// Trace概览信息
	TraceOverview *TraceOverview `json:"TraceOverview,omitnil,omitempty" name:"TraceOverview"`

	// 压缩编码后的树结构json串
	CompressedTreeData *string `json:"CompressedTreeData,omitnil,omitempty" name:"CompressedTreeData"`

	// 整条链路的 span 数量是否超过限制
	CntExceeded *bool `json:"CntExceeded,omitnil,omitempty" name:"CntExceeded"`

	// 是否有内部查询超时
	QueryTimeout *bool `json:"QueryTimeout,omitnil,omitempty" name:"QueryTimeout"`

	// 链路中 span 总数量
	SpanTotalCnt *int64 `json:"SpanTotalCnt,omitnil,omitempty" name:"SpanTotalCnt"`

	// 过滤视图的标签值列表
	FilterViewTagValues []*TagValues `json:"FilterViewTagValues,omitnil,omitempty" name:"FilterViewTagValues"`
}

type TagValues struct {
	// 维度键
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 维度值
	Values []*string `json:"Values,omitnil,omitempty" name:"Values"`
}

// Predefined struct for user
type TerminateApmInstanceRequestParams struct {
	// 业务系统ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

type TerminateApmInstanceRequest struct {
	*tchttp.BaseRequest
	
	// 业务系统ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

func (r *TerminateApmInstanceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *TerminateApmInstanceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "TerminateApmInstanceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type TerminateApmInstanceResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type TerminateApmInstanceResponse struct {
	*tchttp.BaseResponse
	Response *TerminateApmInstanceResponseParams `json:"Response"`
}

func (r *TerminateApmInstanceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *TerminateApmInstanceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type TkeMeta struct {
	// <p>地域</p>
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// <p>集群ID</p>
	ClusterID *string `json:"ClusterID,omitnil,omitempty" name:"ClusterID"`

	// <p>pod name</p>
	PodName *string `json:"PodName,omitnil,omitempty" name:"PodName"`

	// <p>命名空间</p>
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// <p>工作负载</p>
	Deployment *string `json:"Deployment,omitnil,omitempty" name:"Deployment"`

	// <p>pod ip</p>
	PodIP *string `json:"PodIP,omitnil,omitempty" name:"PodIP"`

	// <p>node ip</p>
	NodeIP *string `json:"NodeIP,omitnil,omitempty" name:"NodeIP"`
}

type TopologyEdgeNew struct {
	// 源节点
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`

	// 边ID
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// 边权重
	// 注意：此字段可能返回 null，表示取不到有效值。
	Weight *float64 `json:"Weight,omitnil,omitempty" name:"Weight"`

	// 目标节点
	Target *string `json:"Target,omitnil,omitempty" name:"Target"`

	// 响应时间
	// 注意：此字段可能返回 null，表示取不到有效值。
	Duration *float64 `json:"Duration,omitnil,omitempty" name:"Duration"`

	// 错误率
	// 注意：此字段可能返回 null，表示取不到有效值。
	ErrRate *float64 `json:"ErrRate,omitnil,omitempty" name:"ErrRate"`

	// 吞吐量
	// 注意：此字段可能返回 null，表示取不到有效值。
	Qps *float64 `json:"Qps,omitnil,omitempty" name:"Qps"`

	// 边类型
	// 注意：此字段可能返回 null，表示取不到有效值。
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 边颜色
	// 注意：此字段可能返回 null，表示取不到有效值。
	Color *string `json:"Color,omitnil,omitempty" name:"Color"`

	// Sql调用数
	// 注意：此字段可能返回 null，表示取不到有效值。
	SqlRequestCount *float64 `json:"SqlRequestCount,omitnil,omitempty" name:"SqlRequestCount"`

	// Sql调用错误数
	// 注意：此字段可能返回 null，表示取不到有效值。
	SqlErrorRequestCount *float64 `json:"SqlErrorRequestCount,omitnil,omitempty" name:"SqlErrorRequestCount"`

	// 边上源节点类型 应用/MQ/DB
	SourceComp *string `json:"SourceComp,omitnil,omitempty" name:"SourceComp"`

	// 边上目标节点类型 应用/MQ/DB
	TargetComp *string `json:"TargetComp,omitnil,omitempty" name:"TargetComp"`

	// 组件间调用次数
	ReqCnt *int64 `json:"ReqCnt,omitnil,omitempty" name:"ReqCnt"`
}

type TopologyNode struct {
	// <p>错误率</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ErrRate *float64 `json:"ErrRate,omitnil,omitempty" name:"ErrRate"`

	// <p>节点类型</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Kind *string `json:"Kind,omitnil,omitempty" name:"Kind"`

	// <p>节点名</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>节点权重</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Weight *float64 `json:"Weight,omitnil,omitempty" name:"Weight"`

	// <p>节点颜色</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Color *string `json:"Color,omitnil,omitempty" name:"Color"`

	// <p>响应时间</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Duration *float64 `json:"Duration,omitnil,omitempty" name:"Duration"`

	// <p>吞吐量</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Qps *float64 `json:"Qps,omitnil,omitempty" name:"Qps"`

	// <p>节点类型</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>节点ID</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>节点大小</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Size *string `json:"Size,omitnil,omitempty" name:"Size"`

	// <p>节点是否为组件类型</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IsModule *bool `json:"IsModule,omitnil,omitempty" name:"IsModule"`

	// <p>节点位置信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Position *Position `json:"Position,omitnil,omitempty" name:"Position"`

	// <p>节点标签</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Tags []*ApmTag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>节点是否可以下钻</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CanDrillDown *bool `json:"CanDrillDown,omitnil,omitempty" name:"CanDrillDown"`

	// <p>资源层信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Resource *Resource `json:"Resource,omitnil,omitempty" name:"Resource"`

	// <p>拓扑节点视图名字</p>
	NodeView *string `json:"NodeView,omitnil,omitempty" name:"NodeView"`

	// <p>MQ 消费者视角的响应时间 ms</p>
	ConsumerDuration *float64 `json:"ConsumerDuration,omitnil,omitempty" name:"ConsumerDuration"`

	// <p>MQ 消费者视角的错误率 %</p>
	ConsumerErrRate *float64 `json:"ConsumerErrRate,omitnil,omitempty" name:"ConsumerErrRate"`

	// <p>MQ 消费者视角的吞吐量</p>
	ConsumerQps *float64 `json:"ConsumerQps,omitnil,omitempty" name:"ConsumerQps"`

	// <p>应用 ID</p>
	//
	// Deprecated: ServiceId is deprecated.
	ServiceId *string `json:"ServiceId,omitnil,omitempty" name:"ServiceId"`

	// <p>调用次数</p>
	ReqCnt *int64 `json:"ReqCnt,omitnil,omitempty" name:"ReqCnt"`

	// <p>消息队列消费者视角的调用次数</p>
	ConsumerReqCnt *int64 `json:"ConsumerReqCnt,omitnil,omitempty" name:"ConsumerReqCnt"`

	// <p>应用 ID</p>
	ServiceID *string `json:"ServiceID,omitnil,omitempty" name:"ServiceID"`
}

type TopologyNodeStats struct {
	// 节点总数
	Total *int64 `json:"Total,omitnil,omitempty" name:"Total"`

	// 健康节点数量
	Healthy *int64 `json:"Healthy,omitnil,omitempty" name:"Healthy"`

	// 警告节点数量
	Warning *int64 `json:"Warning,omitnil,omitempty" name:"Warning"`

	// 异常节点数量
	Error *int64 `json:"Error,omitnil,omitempty" name:"Error"`
}

type TraceOverview struct {
	// <p>traceID调用状态</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>TraceId查询</p>
	TraceID *string `json:"TraceID,omitnil,omitempty" name:"TraceID"`

	// <p>错误信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ErrorMsg *string `json:"ErrorMsg,omitnil,omitempty" name:"ErrorMsg"`

	// <p>服务名</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ServiceName *string `json:"ServiceName,omitnil,omitempty" name:"ServiceName"`

	// <p>耗时</p>
	Duration *uint64 `json:"Duration,omitnil,omitempty" name:"Duration"`

	// <p>接口名</p>
	Operation *string `json:"Operation,omitnil,omitempty" name:"Operation"`

	// <p>开始时间（微秒）</p>
	StartTime *uint64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>应用数</p>
	ApplicationCount *int64 `json:"ApplicationCount,omitnil,omitempty" name:"ApplicationCount"`

	// <p>异常Span列表</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ErrorSpans []*ErrorSpan `json:"ErrorSpans,omitnil,omitempty" name:"ErrorSpans"`
}

type YAxis struct {
	// <p>接口列表</p>
	Keys []*string `json:"Keys,omitnil,omitempty" name:"Keys"`

	// <p>接口列表</p>
	Data []*string `json:"Data,omitnil,omitempty" name:"Data"`
}